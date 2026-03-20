// Exercicio 10 — Custom Prometheus Collector
// Dificuldade: Facil
//
// OBJETIVO:
// Criar um custom collector que expoe metricas sobre um "pool de conexoes"
// ficticio, praticando os metodos Describe() e Collect().
//
// REQUISITOS:
// 1. Criar struct ConnectionPoolCollector com campos:
//    - pool *ConnectionPool (o pool que vamos monitorar)
//    - Descritores para cada metrica
//
// 2. Expor as seguintes metricas:
//    - connection_pool_active (Gauge) — conexoes ativas
//    - connection_pool_idle (Gauge) — conexoes ociosas
//    - connection_pool_max (Gauge) — limite maximo de conexoes
//    - connection_pool_wait_total (Counter) — total de vezes que alguem esperou
//    - connection_pool_wait_duration_seconds (Histogram) — tempo de espera
//
// 3. Implementar Describe() enviando todos os descritores
//
// 4. Implementar Collect() que le os valores do pool e envia metricas
//
// 5. Criar um ConnectionPool simulado que gera valores aleatorios
//
// 6. Registrar o collector e servir /metrics na porta 9090
//
// DICA:
// - prometheus.NewDesc() cria descritores
// - prometheus.MustNewConstMetric() cria metricas no Collect()
// - O segundo parametro de MustNewConstMetric e o tipo (GaugeValue, CounterValue)
// - Para histogram, use prometheus.MustNewConstHistogram()
//
// REFERENCIA:
// Veja lab_03_prometheus.go (SystemCollector) para o padrao completo.

package main

import "fmt"

func main() {
	fmt.Println("Exercicio 10 — Implemente o Custom Prometheus Collector!")
	fmt.Println("Veja os comentarios no codigo para instrucoes.")

	// TODO: Definir struct ConnectionPool com metricas simuladas
	// TODO: Definir struct ConnectionPoolCollector com descritores
	// TODO: Implementar Describe()
	// TODO: Implementar Collect()
	// TODO: Registrar collector e servir /metrics
}
