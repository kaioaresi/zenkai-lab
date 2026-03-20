// Exercicio 17 — Resilience Patterns
// Dificuldade: Medio
//
// OBJETIVO:
// Implementar um cliente HTTP resiliente que combina circuit breaker,
// retry com backoff, bulkhead e timeout em uma unica abstracoes reutilizavel.
//
// REQUISITOS:
// 1. Criar struct ResilientClient que encapsula:
//    - http.Client com timeout
//    - Circuit breaker (gobreaker)
//    - Configuracao de retry (max retries, backoff)
//    - Bulkhead (semaforo de concorrencia)
//
// 2. Implementar metodo Do(req *http.Request) (*http.Response, error) que:
//    a) Verifica o bulkhead (limitar concorrencia)
//    b) Passa pelo circuit breaker
//    c) Executa o request com retry automatico
//    d) Respeita o timeout do context
//
// 3. A ordem de aplicacao deve ser:
//    Bulkhead → Circuit Breaker → Retry → HTTP Request
//
// 4. Implementar configuracao via builder pattern:
//    client := NewResilientClient().
//        WithTimeout(5*time.Second).
//        WithCircuitBreaker("api", 5, 0.5, 30*time.Second).
//        WithRetry(3, 100*time.Millisecond, 5*time.Second).
//        WithBulkhead(10, 2*time.Second).
//        Build()
//
// 5. Expor metricas Prometheus:
//    - resilient_requests_total (Counter) {status="success|failure|circuit_open|bulkhead_rejected"}
//    - resilient_request_duration_seconds (Histogram)
//    - resilient_retry_total (Counter)
//
// 6. Implementar fallback:
//    - Se todas as tentativas falharem, chamar funcao de fallback
//    - client.DoWithFallback(req, fallbackFn)
//
// DICA:
// - Use context.WithTimeout para controlar timeout por request
// - O circuit breaker retorna ErrOpenState quando aberto
// - O bulkhead pode usar channel como semaforo
// - Para o builder, retorne o proprio struct a cada metodo
//
// REFERENCIA:
// Veja lab_05_chaos.go para circuit breaker, retry e bulkhead separados.

package main

import "fmt"

func main() {
	fmt.Println("Exercicio 17 — Implemente os Resilience Patterns!")
	fmt.Println("Veja os comentarios no codigo para instrucoes.")

	// TODO: Definir struct ResilientClient
	// TODO: Implementar builder pattern (WithTimeout, WithCircuitBreaker, etc.)
	// TODO: Implementar Do() com a cadeia completa
	// TODO: Implementar DoWithFallback()
	// TODO: Implementar metricas Prometheus
	// TODO: Demonstrar com servidor que falha intermitentemente
}
