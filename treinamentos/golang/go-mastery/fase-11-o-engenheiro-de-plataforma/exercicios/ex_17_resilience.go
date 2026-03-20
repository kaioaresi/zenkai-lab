// Exercício 17 — Resilience Patterns
// Dificuldade: Médio
//
// OBJETIVO:
// Implementar um cliente HTTP resiliente que combina circuit breaker,
// retry com backoff, bulkhead e timeout em uma única abstrações reutilizável.
//
// REQUISITOS:
// 1. Criar struct ResilientClient que encapsula:
//    - http.Client com timeout
//    - Circuit breaker (gobreaker)
//    - Configuração de retry (max retries, backoff)
//    - Bulkhead (semaforo de concorrência)
//
// 2. Implementar método Do(req *http.Request) (*http.Response, error) que:
//    a) Verifica o bulkhead (limitar concorrência)
//    b) Passa pelo circuit breaker
//    c) Executa o request com retry automatico
//    d) Respeita o timeout do context
//
// 3. A ordem de aplicação deve ser:
//    Bulkhead → Circuit Breaker → Retry → HTTP Request
//
// 4. Implementar configuração via builder pattern:
//    client := NewResilientClient().
//        WithTimeout(5*time.Second).
//        WithCircuitBreaker("api", 5, 0.5, 30*time.Second).
//        WithRetry(3, 100*time.Millisecond, 5*time.Second).
//        WithBulkhead(10, 2*time.Second).
//        Build()
//
// 5. Expor métricas Prometheus:
//    - resilient_requests_total (Counter) {status="success|failure|circuit_open|bulkhead_rejected"}
//    - resilient_request_duration_seconds (Histogram)
//    - resilient_retry_total (Counter)
//
// 6. Implementar fallback:
//    - Se todas as tentativas falharem, chamar função de fallback
//    - client.DoWithFallback(req, fallbackFn)
//
// DICA:
// - Use context.WithTimeout para controlar timeout por request
// - O circuit breaker retorna ErrOpenState quando aberto
// - O bulkhead pode usar channel como semaforo
// - Para o builder, retorne o próprio struct a cada método
//
// REFERENCIA:
// Veja lab_05_chaos.go para circuit breaker, retry e bulkhead separados.

package main

import "fmt"

func main() {
	fmt.Println("Exercício 17 — Implemente os Resilience Patterns!")
	fmt.Println("Veja os comentarios no código para instruções.")

	// TODO: Definir struct ResilientClient
	// TODO: Implementar builder pattern (WithTimeout, WithCircuitBreaker, etc.)
	// TODO: Implementar Do() com a cadeia completa
	// TODO: Implementar DoWithFallback()
	// TODO: Implementar métricas Prometheus
	// TODO: Demonstrar com servidor que falha intermitentemente
}
