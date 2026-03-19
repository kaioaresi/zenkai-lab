# Fase 4: Produção

> **Pergunta Gatilho:** Seu servidor MCP funciona no localhost.
> Como você faz ele funcionar em produção, com auth, HTTPS, múltiplos clientes
> e sem cair quando algo dá errado?

---

## A Analogia Feynman: Servidor de Restaurante vs. Barraca de Rua

Barraca de rua (stdio):
- Um cliente por vez
- Sem autenticação (você vê quem está pedindo)
- Simples, rápido, sem overhead

Restaurante (HTTP/SSE):
- Múltiplos clientes simultâneos
- Precisa de autenticação (qualquer um pode entrar)
- Precisa de HTTPS (conversas são privadas)
- Mais complexo, mas escala

---

## Conceito Core: HTTP+SSE Transport

```go
// Diferença fundamental entre stdio e SSE:

// STDIO: processo filho, 1 cliente, comunicação via stdin/stdout
server.ServeStdio(s)

// SSE: servidor HTTP, N clientes, comunicação via HTTP + Server-Sent Events
// ATENÇÃO: WithPort NÃO existe na API do mcp-go. Use WithBaseURL + Start(":port")
sseServer := server.NewSSEServer(s,
    server.WithBaseURL("https://meu-servidor.com"),
    server.WithKeepAlive(true),
    server.WithKeepAliveInterval(15 * time.Second),
)

// .Start() bloqueia — use em goroutine se precisar de graceful shutdown
if err := sseServer.Start(":8080"); err != nil {
    log.Fatalf("SSE server error: %v", err)
}
```

### Session Binding — O Mecanismo Central do SSE

Diferente do stdio (canal único, um cliente), o SSE suporta múltiplos clientes.
O servidor precisa saber QUAL cliente enviou cada mensagem.

1. Cliente conecta em `GET /sse`
2. Servidor retorna evento SSE imediato:
   ```
   event: endpoint
   data: /message?sessionId=abc123
   ```
3. Cliente USA ESSA URL específica para POSTar mensagens
4. Nunca use `POST /message` diretamente — sempre use a URL do evento `endpoint`

Por isso o curl de teste **NUNCA funciona** com `/message` sem sessionId.
Use o **MCP Inspector** para testar SSE.

### Configuração no Claude Code (servidor remoto)

```json
{
  "mcpServers": {
    "meu-servidor": {
      "url": "https://meu-servidor.com/sse",
      "headers": {
        "Authorization": "Bearer ${MEU_TOKEN}"
      }
    }
  }
}
```

### Auth Flow

MCP não define auth — você implementa na camada HTTP:

```go
func authMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        token := r.Header.Get("Authorization")
        if !validarToken(token) {
            http.Error(w, "Unauthorized", http.StatusUnauthorized)
            return
        }
        next.ServeHTTP(w, r)
    })
}
```

Para usar auth com SSE, monte o SSEServer em um mux com middleware:

```go
mux := http.NewServeMux()
mux.HandleFunc("/health", healthHandler)          // público
mux.Handle("/", authMiddleware(sseServer))        // protegido

httpServer := &http.Server{
    Addr:    ":8080",
    Handler: mux,
}
```

### Timeouts para SSE

SSE usa conexões longas — `WriteTimeout=0` desabilita proteção global.
Configure assim:

```go
httpServer := &http.Server{
    ReadHeaderTimeout: 10 * time.Second,  // protege contra slow headers
    IdleTimeout:       120 * time.Second, // fecha conexões idle
    // WriteTimeout: NÃO defina — SSE precisa de writes sem timeout
}
```

---

## TLS em Produção

### Opção 1: Certificado autoassinado (desenvolvimento)

```bash
openssl req -x509 -newkey rsa:4096 -keyout key.pem -out cert.pem -days 365 -nodes -subj '/CN=localhost'
```
```go
if err := httpServer.ListenAndServeTLS("cert.pem", "key.pem"); err != nil {
    log.Fatal(err)
}
```

### Opção 2: Proxy reverso (recomendado para produção)

Use Caddy ou nginx com Let's Encrypt — eles terminam TLS antes de chegar ao Go.

```caddyfile
meu-servidor.com {
    reverse_proxy localhost:8080
}
```

### Opção 3: Let's Encrypt via autocert (Go nativo)

```go
m := &autocert.Manager{
    Cache:      autocert.DirCache("certs"),
    Prompt:     autocert.AcceptTOS,
    HostPolicy: autocert.HostWhitelist("meu-servidor.com"),
}
server.TLSConfig = m.TLSConfig()
server.ListenAndServeTLS("", "")
```

---

## Labs desta Fase

| Lab | Objetivo | Linguagem |
|-----|---------|-----------|
| [lab_04_sse_server](./labs-golang/lab_04_sse_server.go) | Servidor MCP via HTTP+SSE | Go |
| [lab_04b_fastmcp_python](./labs/lab_04b_fastmcp_python.py) | Mesmo servidor SSE em Python com FastMCP | Python |

## Exercícios desta Fase

| Exercício | Desafio |
|-----------|---------|
| [ex_04_server_producao](./exercicios-golang/ex_04_server_producao.go) | Server SSE com auth + health check |

---

## .mcp.json de Referência

```json
{
  "mcpServers": {
    "local-stdio": {
      "command": "go",
      "args": ["run", "/caminho/servidor.go"],
      "env": {}
    },
    "remoto-sse": {
      "url": "https://api.exemplo.com/mcp/sse",
      "headers": {
        "Authorization": "Bearer ${MCP_TOKEN}"
      }
    }
  }
}
```

---

## Testando SSE

### Verificar que o servidor está UP (sem sessionId)

```bash
# Abre a conexão SSE — você VERÁ o evento endpoint com sessionId
curl -N http://localhost:8080/sse
# Saída esperada:
# event: endpoint
# data: /message?sessionId=abc123
```

**IMPORTANTE:** O POST `/message` sem `sessionId` retorna erro.
Copie a URL do evento `endpoint` e use ela para enviar mensagens.
Para testes completos de protocolo, use o **MCP Inspector**:

```bash
npx @modelcontextprotocol/inspector http://localhost:8080/sse
```

---

## Checkpoint Feynman (Validação Final do Treinamento)

1. Explique o lifecycle completo: stdin start → initialize → tools/list → tools/call
2. Por que `initialize` deve ser o primeiro método chamado?
3. Diferença entre Tool, Resource e Prompt — caso de uso real para cada
4. Quando usar stdio vs SSE transport?
5. O que acontece se o server retorna error code -32601?
6. Por que o handler não deve chamar `log.Fatal`?
7. Por que o curl `POST /message` falha sem sessionId? (Session Binding)
8. Por que `WithPort` não existe na API do mcp-go?
