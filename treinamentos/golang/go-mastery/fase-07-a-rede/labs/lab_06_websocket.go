// Lab 06 — WebSocket
// Objetivo: Servidor WebSocket com gorilla/websocket — upgrade HTTP,
//           leitura/escrita de mensagens, broadcast e gerenciamento de conexões
//
// Execute: go run lab_06_websocket.go
// Teste:
//   1. Abra http://localhost:8086 no browser (página HTML de teste)
//   2. Abra várias abas para simular múltiplos clientes
//   3. Envie mensagens em uma aba e veja o broadcast nas outras
//   4. Feche uma aba e observe o log de desconexão
//
// DEPENDÊNCIA:
//   go get github.com/gorilla/websocket

package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// ============================================================
// 1. Upgrader — Promovendo HTTP para WebSocket
// ============================================================
//
// Analogia Feynman:
// HTTP é como enviar cartas — você manda uma pergunta, recebe uma resposta,
// e a conversa acaba. WebSocket é como uma ligação telefônica: uma vez
// conectado, ambos os lados podem falar a qualquer momento, sem precisar
// "discar" de novo. O Upgrader é quem "atende o telefone" — transforma
// um request HTTP normal em uma conexão persistente bidirecional.

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	// CheckOrigin permite conexões de qualquer origem (apenas para dev!)
	// Em produção, valide a origem para evitar ataques CSRF.
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

// ============================================================
// 2. Mensagem — Estrutura de dados trocada via WebSocket
// ============================================================

// Message representa uma mensagem trocada entre cliente e servidor.
// Ter um formato padronizado facilita a vida: o campo Type permite
// distinguir diferentes tipos de evento no mesmo canal.
type Message struct {
	Type      string `json:"type"`      // "chat", "join", "leave", "system"
	Username  string `json:"username"`  // quem enviou
	Content   string `json:"content"`   // conteúdo da mensagem
	Timestamp string `json:"timestamp"` // quando foi enviada
}

// ============================================================
// 3. Client — Representa uma conexão WebSocket ativa
// ============================================================
//
// Cada cliente conectado ganha uma struct Client. Ela guarda a conexão
// WebSocket e um channel de envio. Separamos leitura e escrita em
// goroutines diferentes para evitar bloqueio — exatamente como um
// telefone com fones separados para ouvir e falar.

// Client representa um cliente WebSocket conectado
type Client struct {
	hub      *Hub
	conn     *websocket.Conn
	send     chan []byte // channel bufferizado para mensagens de saída
	username string
}

// readPump lê mensagens do WebSocket e envia para o hub.
// Roda em uma goroutine dedicada por cliente.
// Quando a leitura falha (cliente desconectou), limpa tudo.
func (c *Client) readPump() {
	defer func() {
		c.hub.unregister <- c
		c.conn.Close()
	}()

	// Configurar limites de leitura
	c.conn.SetReadLimit(512) // max 512 bytes por mensagem
	c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))

	// Pong handler — quando o cliente responde ao ping, renova o deadline
	c.conn.SetPongHandler(func(string) error {
		c.conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		_, rawMsg, err := c.conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err,
				websocket.CloseGoingAway,
				websocket.CloseNormalClosure) {
				log.Printf("[WS] Erro inesperado: %v", err)
			}
			break
		}

		// Decodificar a mensagem recebida
		var msg Message
		if err := json.Unmarshal(rawMsg, &msg); err != nil {
			log.Printf("[WS] Mensagem inválida de %s: %v", c.username, err)
			continue
		}

		// Preencher campos do servidor
		msg.Username = c.username
		msg.Timestamp = time.Now().Format(time.RFC3339)
		msg.Type = "chat"

		// Serializar e enviar para o hub fazer broadcast
		data, _ := json.Marshal(msg)
		c.hub.broadcast <- data
	}
}

// writePump envia mensagens do channel para o WebSocket.
// Também envia pings periódicos para detectar conexões mortas.
func (c *Client) writePump() {
	ticker := time.NewTicker(54 * time.Second) // ping a cada 54s
	defer func() {
		ticker.Stop()
		c.conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.send:
			// Dar 10s para escrever
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))

			if !ok {
				// Hub fechou o channel — enviar close frame
				c.conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			// Escrever a mensagem como texto
			w, err := c.conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			w.Write(message)

			// Drenar mensagens pendentes no channel (batching)
			n := len(c.send)
			for i := 0; i < n; i++ {
				w.Write([]byte("\n"))
				w.Write(<-c.send)
			}

			if err := w.Close(); err != nil {
				return
			}

		case <-ticker.C:
			// Enviar ping para manter conexão viva
			c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// ============================================================
// 4. Hub — Centro de Gerenciamento de Conexões
// ============================================================
//
// Analogia Feynman:
// O Hub é como uma central telefônica antiga. Quando alguém liga
// (register), a telefonista conecta o fio. Quando alguém desliga
// (unregister), ela remove o fio. Quando alguém fala (broadcast),
// a telefonista replica a mensagem para todos os fios conectados.
// Tudo passa por channels, garantindo thread-safety sem mutexes.

// Hub gerencia todas as conexões ativas e distribui mensagens
type Hub struct {
	clients    map[*Client]bool // clientes registrados
	broadcast  chan []byte      // mensagens para broadcast
	register   chan *Client     // pedidos de registro
	unregister chan *Client     // pedidos de remoção
	mu         sync.RWMutex    // protege leitura de clients para contagem
}

// newHub cria um novo Hub
func newHub() *Hub {
	return &Hub{
		clients:    make(map[*Client]bool),
		broadcast:  make(chan []byte),
		register:   make(chan *Client),
		unregister: make(chan *Client),
	}
}

// run é o loop principal do Hub — deve rodar em sua própria goroutine.
// Processa registros, remoções e broadcasts sequencialmente,
// garantindo acesso seguro ao mapa de clientes sem race conditions.
func (h *Hub) run() {
	for {
		select {
		case client := <-h.register:
			h.clients[client] = true
			log.Printf("[HUB] Cliente conectado: %s (total: %d)", client.username, len(h.clients))

			// Notificar todos que alguém entrou
			msg := Message{
				Type:      "system",
				Content:   fmt.Sprintf("%s entrou no chat", client.username),
				Timestamp: time.Now().Format(time.RFC3339),
			}
			data, _ := json.Marshal(msg)
			h.broadcastToAll(data)

		case client := <-h.unregister:
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.send)
				log.Printf("[HUB] Cliente desconectado: %s (total: %d)", client.username, len(h.clients))

				// Notificar todos que alguém saiu
				msg := Message{
					Type:      "system",
					Content:   fmt.Sprintf("%s saiu do chat", client.username),
					Timestamp: time.Now().Format(time.RFC3339),
				}
				data, _ := json.Marshal(msg)
				h.broadcastToAll(data)
			}

		case message := <-h.broadcast:
			h.broadcastToAll(message)
		}
	}
}

// broadcastToAll envia uma mensagem para todos os clientes conectados.
// Se o channel de envio de um cliente estiver cheio, desconecta-o
// (cliente lento demais para consumir mensagens).
func (h *Hub) broadcastToAll(message []byte) {
	for client := range h.clients {
		select {
		case client.send <- message:
		default:
			// Cliente lento — desconectar para não bloquear os outros
			close(client.send)
			delete(h.clients, client)
			log.Printf("[HUB] Cliente removido (buffer cheio): %s", client.username)
		}
	}
}

// ============================================================
// 5. Handler HTTP → WebSocket Upgrade
// ============================================================
//
// Este é o ponto de entrada: um request HTTP normal chega e o
// Upgrader transforma a conexão em WebSocket. A partir daqui,
// o cliente é registrado no Hub e duas goroutines são lançadas
// (uma para ler, outra para escrever).

func serveWs(hub *Hub, w http.ResponseWriter, r *http.Request) {
	// Pegar username do query param (simplificação para o lab)
	username := r.URL.Query().Get("username")
	if username == "" {
		username = fmt.Sprintf("anon-%d", time.Now().UnixNano()%10000)
	}

	// Fazer o upgrade de HTTP → WebSocket
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("[WS] Erro no upgrade: %v", err)
		return
	}

	// Criar o client e registrar no hub
	client := &Client{
		hub:      hub,
		conn:     conn,
		send:     make(chan []byte, 256),
		username: username,
	}
	hub.register <- client

	// Lançar goroutines de leitura e escrita
	// writePump DEVE ser lançada antes de readPump retornar
	go client.writePump()
	go client.readPump()
}

// ============================================================
// 6. Página HTML de Teste
// ============================================================

// Página HTML simples para testar o WebSocket direto no browser.
// Em um projeto real, o frontend seria separado.
var htmlPage = `<!DOCTYPE html>
<html>
<head>
    <title>WebSocket Lab — Go</title>
    <style>
        body { font-family: monospace; max-width: 600px; margin: 50px auto; background: #1a1a2e; color: #e0e0e0; }
        #messages { border: 1px solid #333; height: 300px; overflow-y: auto; padding: 10px; margin: 10px 0; background: #16213e; }
        .msg { margin: 4px 0; }
        .system { color: #e94560; font-style: italic; }
        .chat { color: #0f3460; }
        .user { color: #e94560; font-weight: bold; }
        input, button { padding: 8px; margin: 2px; font-family: monospace; }
        input { background: #16213e; color: #e0e0e0; border: 1px solid #333; }
        button { background: #e94560; color: white; border: none; cursor: pointer; }
        h1 { color: #e94560; }
    </style>
</head>
<body>
    <h1>WebSocket Lab</h1>
    <div>
        <input id="username" placeholder="Seu nome" value="">
        <button onclick="connect()">Conectar</button>
    </div>
    <div id="messages"></div>
    <div>
        <input id="msg" placeholder="Digite uma mensagem..." onkeypress="if(event.key==='Enter')send()" disabled>
        <button onclick="send()" id="sendBtn" disabled>Enviar</button>
    </div>

    <script>
        var ws;
        function connect() {
            var username = document.getElementById('username').value || 'anon';
            ws = new WebSocket('ws://' + window.location.host + '/ws?username=' + username);

            ws.onopen = function() {
                addMessage('Conectado como ' + username, 'system');
                document.getElementById('msg').disabled = false;
                document.getElementById('sendBtn').disabled = false;
            };
            ws.onmessage = function(e) {
                var data = JSON.parse(e.data);
                if (data.type === 'system') {
                    addMessage(data.content, 'system');
                } else {
                    addMessage(data.username + ': ' + data.content, 'chat');
                }
            };
            ws.onclose = function() {
                addMessage('Desconectado', 'system');
                document.getElementById('msg').disabled = true;
                document.getElementById('sendBtn').disabled = true;
            };
        }
        function send() {
            var input = document.getElementById('msg');
            if (input.value && ws) {
                ws.send(JSON.stringify({content: input.value}));
                input.value = '';
            }
        }
        function addMessage(text, cls) {
            var div = document.getElementById('messages');
            var p = document.createElement('div');
            p.className = 'msg ' + cls;
            p.textContent = text;
            div.appendChild(p);
            div.scrollTop = div.scrollHeight;
        }
    </script>
</body>
</html>`

// ============================================================
// 7. Main
// ============================================================

func main() {
	fmt.Println("=== WebSocket Lab ===")
	fmt.Println()

	// Criar e iniciar o Hub
	hub := newHub()
	go hub.run()

	// Rotas
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, htmlPage)
	})

	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		serveWs(hub, w, r)
	})

	fmt.Println("Conceitos demonstrados:")
	fmt.Println("  1. Upgrade HTTP → WebSocket (gorilla/websocket)")
	fmt.Println("  2. Leitura/escrita de mensagens JSON")
	fmt.Println("  3. Hub pattern para broadcast")
	fmt.Println("  4. Gerenciamento de conexões (register/unregister)")
	fmt.Println("  5. Ping/pong para detectar conexões mortas")
	fmt.Println("  6. Goroutines separadas para read/write por cliente")
	fmt.Println()
	fmt.Println("Rotas:")
	fmt.Println("  GET /     → Página HTML de teste")
	fmt.Println("  GET /ws   → Endpoint WebSocket (upgrade)")
	fmt.Println()

	addr := ":8086"
	fmt.Printf("Servidor rodando em http://localhost%s\n", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}
