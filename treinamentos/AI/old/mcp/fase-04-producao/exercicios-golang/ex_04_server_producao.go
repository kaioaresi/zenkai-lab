/*
EXERCÍCIO 4: Servidor MCP de Produção (Go)
===========================================
Desafio: Construa um servidor MCP HTTP+SSE pronto para produção com:

1. Auth via Bearer token (middleware HTTP)
   - Token configurável via variável de ambiente MCP_TOKEN
   - Retorna 401 se token ausente ou inválido
   - Exclui /health do auth (health check público)

2. Health check endpoint
   - GET /health → retorna JSON com status, uptime, versão
   - Útil para load balancers e monitoramento

3. Rate limiting simples
   - Máximo de N requests por minuto por IP
   - Retorna 429 se exceder

4. Logging estruturado
   - Log em JSON: timestamp, method, ip, latency, status
   - Log para stderr (stdout é reservado para stdio; aqui usamos SSE então
     ambos os logs podem ir para stderr)

5. Pelo menos 2 tools relacionadas ao seu domínio de escolha

6. Graceful shutdown (já demonstrado no lab)

Critérios de validação:
  - Testa o /health sem token e confirma 200
  - Testa uma tool sem token e confirma 401
  - Testa com token inválido e confirma 401
  - Testa com token correto e confirma que a tool funciona
  - Conecta ao Claude Code via .mcp.json com o token

Checkpoint Feynman:
  - Por que /health deve ser público?
  - O middleware de auth deve vir antes ou depois do SSEServer?
  - Por que rate limiting por IP pode falhar em produção com load balancer?
    (Dica: X-Forwarded-For — o IP real está no header, não em r.RemoteAddr)

Setup:
  go mod init mcp-ex04
  go get github.com/mark3labs/mcp-go@latest

Rodar:
  MCP_TOKEN=meu-token-secreto go run ex_04_server_producao.go
*/
package main

// TODO: implemente aqui
//
// Imports sugeridos:
//
// import (
//     "context"
//     "encoding/json"
//     "log"
//     "net/http"
//     "os"
//     "os/signal"
//     "strings"
//     "sync"
//     "syscall"
//     "time"
//
//     "github.com/mark3labs/mcp-go/mcp"
//     "github.com/mark3labs/mcp-go/server"
// )
//
// Estrutura sugerida:
//
// func main() {
//     startTime := time.Now()
//     token := os.Getenv("MCP_TOKEN")
//     if token == "" {
//         log.Fatal("MCP_TOKEN não definido")
//     }
//
//     s := criarServidorMCP()
//     sseServer := server.NewSSEServer(s,
//         server.WithBaseURL("http://localhost:8080"),
//         server.WithKeepAlive(true),
//         server.WithKeepAliveInterval(15*time.Second),
//     )
//
//     mux := http.NewServeMux()
//     mux.HandleFunc("/health", healthHandler(startTime))
//     mux.Handle("/", authMiddleware(token, loggingMiddleware(sseServer)))
//
//     httpServer := &http.Server{
//         Addr:              ":8080",
//         Handler:           mux,
//         ReadHeaderTimeout: 10 * time.Second,
//         IdleTimeout:       120 * time.Second,
//         // WriteTimeout: NÃO defina — SSE precisa de writes sem timeout
//     }
//
//     quit := make(chan os.Signal, 1)
//     signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
//
//     go func() {
//         log.Printf("Servidor iniciado em :8080")
//         if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
//             log.Fatalf("ListenAndServe: %v", err)
//         }
//     }()
//
//     <-quit
//     ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
//     defer cancel()
//     httpServer.Shutdown(ctx)
// }
//
// // authMiddleware valida o Bearer token.
// // Importante: exclui /health da verificação.
// func authMiddleware(token string, next http.Handler) http.Handler {
//     return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
//         if r.URL.Path == "/health" {
//             next.ServeHTTP(w, r)
//             return
//         }
//         auth := r.Header.Get("Authorization")
//         if !strings.HasPrefix(auth, "Bearer ") || strings.TrimPrefix(auth, "Bearer ") != token {
//             http.Error(w, "Unauthorized", http.StatusUnauthorized)
//             return
//         }
//         next.ServeHTTP(w, r)
//     })
// }
//
// // healthHandler retorna JSON com status e uptime.
// func healthHandler(start time.Time) http.HandlerFunc {
//     return func(w http.ResponseWriter, r *http.Request) {
//         w.Header().Set("Content-Type", "application/json")
//         json.NewEncoder(w).Encode(map[string]any{
//             "status":  "ok",
//             "uptime":  time.Since(start).String(),
//             "version": "1.0.0",
//         })
//     }
// }
//
// // Rate limiting: cuidado com X-Forwarded-For em produção com proxy/load balancer.
// // r.RemoteAddr contém o IP do proxy, não do cliente real.
// // Use r.Header.Get("X-Forwarded-For") para o IP real (valide a origem antes de confiar).
