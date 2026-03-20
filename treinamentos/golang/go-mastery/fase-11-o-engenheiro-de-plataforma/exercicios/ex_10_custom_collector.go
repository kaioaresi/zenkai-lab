// Exercício 10 — Custom Prometheus Collector
// Dificuldade: Fácil
//
// OBJETIVO:
// Criar um custom collector que expõe métricas sobre um "pool de conexões"
// fictício, práticando os métodos Describe() e Collect().
//
// REQUISITOS:
// 1. Criar struct ConnectionPoolCollector com campos:
//    - pool *ConnectionPool (o pool que vamos monitorar)
//    - Descritores para cada métrica
//
// 2. Expor as seguintes métricas:
//    - connection_pool_active (Gauge) — conexões ativas
//    - connection_pool_idle (Gauge) — conexões ociosas
//    - connection_pool_max (Gauge) — limite máximo de conexões
//    - connection_pool_wait_total (Counter) — total de vezes que alguém esperou
//    - connection_pool_wait_duration_seconds (Histogram) — tempo de espera
//
// 3. Implementar Describe() enviando todos os descritores
//
// 4. Implementar Collect() que le os valores do pool e envia métricas
//
// 5. Criar um ConnectionPool simulado que gera valores aleatórios
//
// 6. Registrar o collector e servir /metrics na porta 9090
//
// DICA:
// - prometheus.NewDesc() cria descritores
// - prometheus.MustNewConstMetric() cria métricas no Collect()
// - O segundo parâmetro de MustNewConstMetric é o tipo (GaugeValue, CounterValue)
// - Para histogram, use prometheus.MustNewConstHistogram()
//
// REFERENCIA:
// Veja lab_03_prometheus.go (SystemCollector) para o padrão completo.

package main

import "fmt"

func main() {
	fmt.Println("Exercício 10 — Implemente o Custom Prometheus Collector!")
	fmt.Println("Veja os comentarios no código para instruções.")

	// TODO: Definir struct ConnectionPool com métricas simuladas
	// TODO: Definir struct ConnectionPoolCollector com descritores
	// TODO: Implementar Describe()
	// TODO: Implementar Collect()
	// TODO: Registrar collector e servir /metrics
}
