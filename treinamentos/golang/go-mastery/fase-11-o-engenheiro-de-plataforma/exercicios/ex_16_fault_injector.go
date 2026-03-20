// Exercício 16 — Fault Injector
// Dificuldade: Fácil
//
// OBJETIVO:
// Criar um middleware HTTP que injeta falhas controladas (latência e erros)
// com configuração dinamica via API.
//
// REQUISITOS:
// 1. Implementar struct FaultInjector com configuração:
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
//    - Injeta latência aleatória entre LatencyMin e LatencyMax
//    - Retorna erro com o ErrorCode configurado
//
// 3. Implementar endpoints de controle:
//    - POST /chaos/enable — habilitar fault injection
//    - POST /chaos/disable — desabilitar
//    - GET  /chaos/status — retornar configuração atual
//    - PUT  /chaos/config — atualizar configuração via JSON
//
// 4. Implementar métricas:
//    - chaos_latency_injected_total (Counter)
//    - chaos_errors_injected_total (Counter)
//    - chaos_requests_affected_total (Counter)
//
// DICA:
// - Use sync.RWMutex para acesso concorrente a configuração
// - rand.Float64() retorna um número entre 0.0 e 1.0
// - Use math/rand para latência aleatória no range min-max
// - strings.HasPrefix para verificar path targets
//
// REFERENCIA:
// Veja lab_05_chaos.go (FaultInjector) para o exemplo básico.

package main

import "fmt"

func main() {
	fmt.Println("Exercício 16 — Implemente o Fault Injector!")
	fmt.Println("Veja os comentarios no código para instruções.")

	// TODO: Definir struct FaultInjector com configuração
	// TODO: Implementar middleware HTTP
	// TODO: Implementar endpoints de controle (/chaos/*)
	// TODO: Implementar métricas de falhas injetadas
	// TODO: Demonstrar com servidor HTTP de exemplo
}
