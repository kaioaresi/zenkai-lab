// Exercício 07 — Graceful Shutdown
// Dificuldade: Médio
//
// OBJETIVO:
// Implementar um servidor com graceful shutdown completo:
// - Escutar SIGINT e SIGTERM
// - Drenar conexões com timeout de 30 segundos
// - Logar progresso do shutdown
//
// REQUISITOS:
// - Servidor com pelo menos 2 rotas (uma rápida, uma lenta de 10s)
// - Usar signal.Notify para capturar sinais
// - Iniciar servidor em goroutine
// - Usar srv.Shutdown(ctx) com context.WithTimeout
// - Logar as etapas do shutdown:
//   1. "Sinal recebido, iniciando shutdown..."
//   2. "Aguardando requests em andamento (timeout: 30s)..."
//   3. "Shutdown completo" ou "Shutdown forçado por timeout"
// - Porta: 9007
//
// FLUXO DE TESTE:
//   1. Inicie o servidor: go run ex_07_graceful.go
//   2. Em outro terminal: curl http://localhost:9007/slow
//   3. Enquanto /slow processa, pressione Ctrl+C no servidor
//   4. Observe que o request /slow termina antes do shutdown
//
// STRUCT SUGERIDO:
// srv := &http.Server{
//     Addr:         ":9007",
//     Handler:      mux,
//     ReadTimeout:  15 * time.Second,
//     WriteTimeout: 30 * time.Second,
//     IdleTimeout:  60 * time.Second,
// }
//
// EXEMPLO DE SAÍDA:
//   Servidor rodando em :9007
//   [SLOW] Request iniciado, processando por 10s...
//   ^C
//   Sinal recebido: interrupt
//   Aguardando requests em andamento (timeout: 30s)...
//   [SLOW] Request concluído
//   Shutdown completo!
//
// DICAS:
// - quit := make(chan os.Signal, 1) — buffer 1 para não perder sinal
// - signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
// - select { case <-time.After(10s): ... case <-r.Context().Done(): ... }

package main

func main() {
	// TODO: Implemente aqui
}
