// Exercicio 18 — Gameday Runner
// Dificuldade: Dificil
//
// OBJETIVO:
// Criar um framework de Gameday (simulacao de incidentes) que define cenarios
// de chaos, executa experimentos e gera relatorios de resiliencia.
//
// REQUISITOS:
// 1. Definir formato YAML para cenarios de gameday:
//    gameday:
//      name: "Gameday Q1 2025 — Resiliencia do Pagamento"
//      hypothesis: "O sistema continua processando pedidos mesmo com o servico de pagamento fora"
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
//    - latency_injection: injetar latencia via middleware
//    - resource_stress: consumir CPU/memoria
//    - network_partition: simular perda de pacotes
//
// 3. Implementar o runner que:
//    a) Valida o steady state antes do experimento
//    b) Executa os experimentos na ordem
//    c) Monitora metricas durante a execucao
//    d) Valida o steady state depois do experimento
//    e) Executa rollback se necessario
//
// 4. Gerar relatorio completo:
//    - Hipotese: confirmada/refutada
//    - Timeline de eventos
//    - Metricas antes/durante/depois
//    - Tempo de recuperacao (MTTR)
//    - Recomendacoes
//
// 5. Implementar safety checks:
//    - Parar automaticamente se error_rate > threshold
//    - Timeout maximo para cada experimento
//    - Botao de panico (endpoint /abort)
//
// DICA:
// - Use context com cancel para permitir abortar experimentos
// - Goroutines para rodar experimento + observadores em paralelo
// - MTTR = tempo entre a injecao da falha e a recuperacao ao steady state
// - Para pod_kill, use client-go: clientset.CoreV1().Pods(ns).Delete()
// - Mantenha um timeline com timestamps de cada evento
//
// REFERENCIA:
// Veja lab_05_chaos.go e lab_00_client_go.go

package main

import "fmt"

func main() {
	fmt.Println("Exercicio 18 — Implemente o Gameday Runner!")
	fmt.Println("Veja os comentarios no codigo para instrucoes.")

	// TODO: Definir structs para Gameday, Experiment, SteadyState, Observer
	// TODO: Implementar parser YAML
	// TODO: Implementar tipos de experimento
	// TODO: Implementar runner com pre/pos validacao
	// TODO: Implementar observadores (Prometheus query, log grep)
	// TODO: Implementar safety checks e abort
	// TODO: Gerar relatorio com timeline e MTTR
}
