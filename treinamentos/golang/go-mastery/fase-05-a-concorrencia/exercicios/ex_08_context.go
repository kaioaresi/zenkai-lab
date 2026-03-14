// Exercício 08 — Context com Timeout
// Dificuldade: Médio
//
// OBJETIVO:
// Implementar uma operação "HTTP-like" com context timeout:
//
// 1. Simular uma chamada de API que pode demorar 1-5 segundos
// 2. Usar context.WithTimeout com limite de 3 segundos
// 3. Se a operação demorar mais que 3s, cancelar e retornar erro
// 4. Se terminar a tempo, retornar o resultado
//
// REQUISITOS TÉCNICOS:
// - context.WithTimeout para o timeout
// - defer cancel() sempre após criar o context
// - select com ctx.Done() para detectar cancelamento
// - Simular 10 chamadas para ver mix de sucesso/timeout
// - Mostrar tempo de cada operação
// - DEVE passar "go run -race" sem warnings
//
// STRUCTS SUGERIDOS:
//
// type APIResponse struct {
//     StatusCode int
//     Body       string
//     Duration   time.Duration
// }
//
// type APIError struct {
//     Message  string
//     Timeout  bool
// }
//
// FUNÇÕES SUGERIDAS:
//
// func chamadaAPI(ctx context.Context, endpoint string) (*APIResponse, error) { ... }
// func chamarComTimeout(endpoint string, timeout time.Duration) (*APIResponse, error) { ... }
//
// EXEMPLO DE SAÍDA:
// === Context com Timeout ===
// Timeout configurado: 3s
//
// [1] GET /api/users     → 200 OK (1.2s)
// [2] GET /api/products  → TIMEOUT (> 3s) — context deadline exceeded
// [3] GET /api/orders    → 200 OK (2.8s)
// [4] GET /api/payments  → TIMEOUT (> 3s) — context deadline exceeded
// ...
//
// Resumo: 7 sucesso, 3 timeout (de 10 chamadas)
//
// Execute: go run ex_08_context.go

package main

func main() {
	// TODO: Implemente aqui
	//
	// 1. Implemente chamadaAPI() que simula trabalho com duração aleatória
	// 2. Use select com ctx.Done() e channel de resultado
	// 3. Implemente chamarComTimeout() que cria context com timeout
	// 4. Faça 10 chamadas e colete estatísticas
	// 5. Exiba resumo de sucesso/timeout
}
