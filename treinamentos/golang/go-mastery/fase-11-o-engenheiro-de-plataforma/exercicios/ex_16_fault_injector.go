// Exercicio 16 — Fault Injector
// Dificuldade: Facil
//
// OBJETIVO:
// Criar um middleware HTTP que injeta falhas controladas (latencia e erros)
// com configuracao dinamica via API.
//
// REQUISITOS:
// 1. Implementar struct FaultInjector com configuracao:
//    - Enabled bool
//    - LatencyPercent float64 (0.0-1.0)
//    - LatencyMin time.Duration
//    - LatencyMax time.Duration
//    - ErrorPercent float64 (0.0-1.0)
//    - ErrorCode int (status HTTP a retornar)
//    - TargetPaths []string (paths afetados, vazio = todos)
//
// 2. Implementar o middleware HTTP que:
//    - Verifica se esta habilitado
//    - Verifica se o path esta na lista de targets
//    - Injeta latencia aleatoria entre LatencyMin e LatencyMax
//    - Retorna erro com o ErrorCode configurado
//
// 3. Implementar endpoints de controle:
//    - POST /chaos/enable — habilitar fault injection
//    - POST /chaos/disable — desabilitar
//    - GET  /chaos/status — retornar configuracao atual
//    - PUT  /chaos/config — atualizar configuracao via JSON
//
// 4. Implementar metricas:
//    - chaos_latency_injected_total (Counter)
//    - chaos_errors_injected_total (Counter)
//    - chaos_requests_affected_total (Counter)
//
// DICA:
// - Use sync.RWMutex para acesso concorrente a configuracao
// - rand.Float64() retorna um numero entre 0.0 e 1.0
// - Use math/rand para latencia aleatoria no range min-max
// - strings.HasPrefix para verificar path targets
//
// REFERENCIA:
// Veja lab_05_chaos.go (FaultInjector) para o exemplo basico.

package main

import "fmt"

func main() {
	fmt.Println("Exercicio 16 — Implemente o Fault Injector!")
	fmt.Println("Veja os comentarios no codigo para instrucoes.")

	// TODO: Definir struct FaultInjector com configuracao
	// TODO: Implementar middleware HTTP
	// TODO: Implementar endpoints de controle (/chaos/*)
	// TODO: Implementar metricas de falhas injetadas
	// TODO: Demonstrar com servidor HTTP de exemplo
}
