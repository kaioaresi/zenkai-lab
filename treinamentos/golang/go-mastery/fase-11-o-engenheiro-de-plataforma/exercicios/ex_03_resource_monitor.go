// Exercício 03 — Resource Monitor
// Dificuldade: Difícil
//
// OBJETIVO:
// Criar um monitor de recursos do cluster Kubernetes que exibe um resumo
// periódico de CPU, memória e status dos nodes e pods, similar ao "kubectl top".
//
// REQUISITOS:
// 1. Usar metrics-server API (metrics.k8s.io) para obter métricas de CPU e memória
//    OU ler do status dos nodes (Allocatable vs Capacity)
// 2. A cada 10 segundos, exibir:
//    a) Status dos Nodes:
//       - Nome, status (Ready/NotReady), CPU capacity, memória capacity
//    b) Resumo dos Pods por namespace:
//       - Total de pods, running, pending, failed
//    c) Top 5 pods com maior uso de memória (se metrics disponível)
//    d) Deployments com réplicas abaixo do desejado
// 3. Implementar usando informers (cache local) em vez de polling direto
// 4. Expor as métricas coletadas via Prometheus (endpoint /metrics)
// 5. Suportar output em formato tabela e JSON (flag --output table|json)
//
// DICA:
// - Para nodes: clientset.CoreV1().Nodes().List()
// - Node conditions estão em node.Status.Conditions (tipo Ready)
// - Para metrics-server: use k8s.io/metrics/pkg/client/clientset
// - Combine informers de Pods, Nodes e Deployments
// - Use sync.Map ou mutex para armazenar estado entre informer callbacks
// - Para formato tabela, use text/tabwriter
//
// REFERENCIA:
// Veja lab_00_client_go.go e lab_03_prometheus.go

package main

import "fmt"

func main() {
	fmt.Println("Exercício 03 — Implemente o Resource Monitor!")
	fmt.Println("Veja os comentarios no código para instruções.")

	// TODO: Conectar ao cluster
	// TODO: Criar informers para Nodes, Pods e Deployments
	// TODO: Implementar lógica de coleta e agregação
	// TODO: Exibir resumo periódico (a cada 10s)
	// TODO: Expor métricas Prometheus
	// TODO: Suportar flag --output table|json
}
