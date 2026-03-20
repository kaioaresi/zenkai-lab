// Exercício 18 — Gameday Runner
// Dificuldade: Difícil
//
// OBJETIVO:
// Criar um framework de Gameday (simulação de incidentes) que define cenários
// de chaos, executa experimentos e gera relatórios de resiliência.
//
// REQUISITOS:
// 1. Definir formato YAML para cenários de gameday:
//    gameday:
//      name: "Gameday Q1 2025 — Resiliencia do Pagamento"
//      hypothesis: "O sistema continua processando pedidos mesmo com o serviço de pagamento fora"
//      steady_state:
//        - metric: "orders_per_minute"
//          condition: "> 100"
//        - metric: "error_rate"
//          condition: "< 0.05"
//      experiments:
//        - name: "Kill Payment Service"
//          type: "pod_kill"
//          target: "payment-service"
//          namespace: "production"
//          duration: "5m"
//        - name: "Network Latency"
//          type: "latency_injection"
//          target: "payment-service"
//          latency: "2s"
//          percent: 50
//          duration: "10m"
//      rollback:
//        - command: "kubectl rollout restart deployment/payment-service -n production"
//      observers:
//        - type: "prometheus"
//          query: "rate(http_requests_total{service='orders'}[1m])"
//        - type: "log"
//          service: "orders-service"
//          pattern: "payment.*error"
//
// 2. Implementar tipos de experimento:
//    - pod_kill: deletar pods de um deployment
//    - latency_injection: injetar latência via middleware
//    - resource_stress: consumir CPU/memória
//    - network_partition: simular perda de pacotes
//
// 3. Implementar o runner que:
//    a) Valida o steady state antes do experimento
//    b) Executa os experimentos na ordem
//    c) Monitora métricas durante a execução
//    d) Valida o steady state depois do experimento
//    e) Executa rollback se necessário
//
// 4. Gerar relatório completo:
//    - Hipótese: confirmada/refutada
//    - Timeline de eventos
//    - Metricas antes/durante/depois
//    - Tempo de recuperação (MTTR)
//    - Recomendações
//
// 5. Implementar safety checks:
//    - Parar automaticamente se error_rate > threshold
//    - Timeout máximo para cada experimento
//    - Botao de pânico (endpoint /abort)
//
// DICA:
// - Use context com cancel para permitir abortar experimentos
// - Goroutines para rodar experimento + observadores em paralelo
// - MTTR = tempo entre a injeção da falha e a recuperação ao steady state
// - Para pod_kill, use client-go: clientset.CoreV1().Pods(ns).Delete()
// - Mantenha um timeline com timestamps de cada evento
//
// REFERENCIA:
// Veja lab_05_chaos.go e lab_00_client_go.go

package main

import "fmt"

func main() {
	fmt.Println("Exercício 18 — Implemente o Gameday Runner!")
	fmt.Println("Veja os comentarios no código para instruções.")

	// TODO: Definir structs para Gameday, Experiment, SteadyState, Observer
	// TODO: Implementar parser YAML
	// TODO: Implementar tipos de experimento
	// TODO: Implementar runner com pre/pos validação
	// TODO: Implementar observadores (Prometheus query, log grep)
	// TODO: Implementar safety checks e abort
	// TODO: Gerar relatório com timeline e MTTR
}
