// Exercício 10 — Sistema de Notificações em Tempo Real com WebSocket
// Dificuldade: Difícil
//
// OBJETIVO:
// Implementar um sistema de notificações em tempo real usando WebSocket:
// - Servidor WebSocket que aceita conexões de clientes
// - API REST para enviar notificações (POST)
// - Clientes recebem notificações instantaneamente via WebSocket
// - Suporte a "tópicos" — clientes se inscrevem em tópicos específicos
//
// ENDPOINTS:
//   GET  /ws?topics=deploy,alerts    → Conexão WebSocket (inscreve nos tópicos)
//   POST /api/notify                 → Envia notificação para um tópico
//   GET  /api/stats                  → Retorna clientes conectados por tópico
//
// ESTRUTURAS:
//   type Notification struct {
//       Topic   string `json:"topic"`    // "deploy", "alerts", "metrics"
//       Title   string `json:"title"`    // título da notificação
//       Message string `json:"message"`  // corpo da notificação
//       Level   string `json:"level"`    // "info", "warning", "error"
//   }
//
// REQUISITOS:
// - Usar gorilla/websocket para WebSocket
// - Hub que gerencia clientes organizados por tópicos
// - POST /api/notify envia notificação apenas para clientes inscritos no tópico
// - Clientes podem se inscrever em múltiplos tópicos (query param: ?topics=a,b,c)
// - Se topics estiver vazio, inscrever no tópico "general"
// - GET /api/stats retorna JSON com contagem de clientes por tópico
// - Ping/pong para detectar conexões mortas (timeout de 60s)
// - Porta: 9010
//
// EXEMPLO:
//   # Terminal 1 — conectar cliente WebSocket (use wscat ou browser)
//   wscat -c "ws://localhost:9010/ws?topics=deploy,alerts"
//
//   # Terminal 2 — enviar notificação
//   curl -X POST http://localhost:9010/api/notify \
//     -H "Content-Type: application/json" \
//     -d '{"topic":"deploy","title":"Deploy v2.1","message":"Deploy iniciado no ambiente staging","level":"info"}'
//
//   # Terminal 1 recebe:
//   {"topic":"deploy","title":"Deploy v2.1","message":"Deploy iniciado no ambiente staging","level":"info","timestamp":"2025-01-01T12:00:00Z"}
//
//   # Notificação para outro tópico — Terminal 1 NÃO recebe
//   curl -X POST http://localhost:9010/api/notify \
//     -d '{"topic":"metrics","title":"CPU alta","message":"CPU acima de 90%","level":"warning"}'
//
//   # Ver estatísticas
//   curl http://localhost:9010/api/stats
//   {"topics":{"alerts":1,"deploy":1},"total_clients":1}
//
// DICAS:
// - Use map[string]map[*Client]bool para organizar clientes por tópico
// - strings.Split(topicsParam, ",") para parsear os tópicos
// - O Hub pode ter um channel dedicado para notificações (diferente do broadcast)
// - Reutilize o pattern de readPump/writePump do lab_06_websocket.go
// - Lembre-se: acesso ao mapa de clientes deve ser thread-safe
// - Veja lab_06_websocket.go como referência

package main

func main() {
	// TODO: Implemente aqui
}
