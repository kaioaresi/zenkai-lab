// Exercício 04 — Rate Limiter Middleware
// Dificuldade: Difícil
//
// OBJETIVO:
// Implementar um middleware de rate limiting usando Token Bucket:
// - Máximo 10 requests por segundo por IP
// - Retorna 429 (Too Many Requests) quando excedido
// - Header Retry-After com segundos para próxima janela
//
// ALGORITMO TOKEN BUCKET:
// - Cada IP tem um bucket com N tokens (capacidade = 10)
// - A cada request, consome 1 token
// - Tokens são reabastecidos a uma taxa fixa (10/segundo)
// - Se bucket vazio → 429
//
// STRUCT SUGERIDO:
// type TokenBucket struct {
//     tokens     float64
//     capacity   float64
//     refillRate float64    // tokens por segundo
//     lastRefill time.Time
// }
//
// type RateLimiter struct {
//     mu      sync.Mutex
//     buckets map[string]*TokenBucket
// }
//
// REQUISITOS:
// - Implementar func (rl *RateLimiter) Allow(ip string) bool
// - Middleware que extrai IP de r.RemoteAddr
// - Goroutine de cleanup para remover buckets inativos (> 5min)
// - Testar com loop: for i in {1..15}; do curl -s localhost:9004/; done
// - Porta: 9004
//
// EXEMPLO DE SAÍDA:
//   curl http://localhost:9004/    → 200 {"message":"ok","remaining":9}
//   (após 10 requests rápidos)
//   curl http://localhost:9004/    → 429 {"error":"rate limit exceeded","retry_after":1}
//
// DICAS:
// - time.Since(lastRefill).Seconds() * refillRate = tokens a adicionar
// - math.Min(tokens + newTokens, capacity) para não exceder
// - strings.LastIndex(remoteAddr, ":") para separar IP da porta

package main

func main() {
	// TODO: Implemente aqui
}
