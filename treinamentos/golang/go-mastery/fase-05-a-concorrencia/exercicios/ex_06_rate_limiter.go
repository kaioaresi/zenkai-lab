// Exercício 06 — Rate Limiter
// Dificuldade: Difícil
//
// OBJETIVO:
// Implementar um rate limiter que:
//
// 1. Limite requisições a N por segundo usando time.Ticker
// 2. Use channel como token bucket
// 3. Requisições excedentes ficam em fila (channel buffered)
// 4. Mostre quais requisições foram processadas e quais aguardaram
//
// REQUISITOS TÉCNICOS:
// - time.NewTicker para controlar a taxa
// - Channel como semáforo/token bucket
// - Suporte a burst (permitir N requisições instantâneas)
// - Mostrar tempo de espera de cada requisição
// - DEVE passar "go run -race" sem warnings
//
// STRUCTS SUGERIDOS:
//
// type RateLimiter struct {
//     rate     int           // requisições por segundo
//     burst    int           // tamanho do burst
//     tokens   chan struct{} // token bucket
//     ticker   *time.Ticker
//     stopCh   chan struct{}
// }
//
// type Request struct {
//     ID        int
//     CreatedAt time.Time
// }
//
// FUNÇÕES SUGERIDAS:
//
// func NewRateLimiter(rate, burst int) *RateLimiter { ... }
// func (rl *RateLimiter) Allow() bool { ... }
// func (rl *RateLimiter) Wait(ctx context.Context) error { ... }
// func (rl *RateLimiter) Stop() { ... }
//
// EXEMPLO DE SAÍDA:
// === Rate Limiter ===
// Config: 5 req/s, burst=3
//
// [00ms] Request 1 → permitido (burst)
// [00ms] Request 2 → permitido (burst)
// [00ms] Request 3 → permitido (burst)
// [00ms] Request 4 → aguardando...
// [200ms] Request 4 → permitido (após 200ms de espera)
// [200ms] Request 5 → aguardando...
// [400ms] Request 5 → permitido (após 200ms de espera)
// ...
//
// Total: 15 requests em 2.4s
// Taxa efetiva: 5.0 req/s
//
// Execute: go run ex_06_rate_limiter.go

package main

func main() {
	// TODO: Implemente aqui
	//
	// 1. Implemente a struct RateLimiter com token bucket
	// 2. Use time.NewTicker para reabastecer tokens
	// 3. Preencha o bucket com tokens iniciais (burst)
	// 4. Implemente Allow() (non-blocking) e Wait() (blocking)
	// 5. Simule 15 requisições chegando rápido
	// 6. Mostre o rate limiting em ação
}
