// Exercício 03 — Logging Middleware
// Dificuldade: Médio
//
// OBJETIVO:
// Implementar um middleware de logging estruturado que capture:
// - Método HTTP (GET, POST, etc.)
// - Path da requisição
// - Status code da resposta
// - Tempo de resposta (duração)
// - Tamanho do request body (Content-Length)
//
// REQUISITOS:
// - Crie um ResponseWriter wrapper para capturar status code
// - Formate o log como structured log (chave=valor):
//   method=GET path=/api/users status=200 duration=1.23ms size=0
// - O middleware deve funcionar com qualquer handler
// - Crie pelo menos 2 rotas para testar
// - Porta: 9003
//
// STRUCT SUGERIDO:
// type loggingWriter struct {
//     http.ResponseWriter
//     statusCode int
//     written    bool
// }
//
// EXEMPLO DE SAÍDA no terminal:
//   [2025-01-15 14:30:00] method=GET path=/ status=200 duration=0.12ms size=0
//   [2025-01-15 14:30:01] method=POST path=/api/data status=201 duration=0.45ms size=128
//
// DICAS:
// - time.Since(start) retorna a duração
// - r.ContentLength retorna o tamanho do body (ou -1 se desconhecido)
// - Implemente WriteHeader no wrapper para capturar o status
// - time.Now().Format("2006-01-02 15:04:05") para timestamp formatado

package main

func main() {
	// TODO: Implemente aqui
}
