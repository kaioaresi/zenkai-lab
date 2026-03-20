// Exercício 11 — Prometheus Exporter
// Dificuldade: Médio
//
// OBJETIVO:
// Criar um exporter Prometheus completo que monitora um serviço HTTP externo,
// coletando métricas de disponibilidade, latência e tamanho de resposta.
//
// REQUISITOS:
// 1. Criar um "probe" que faz requests HTTP periódicos para uma lista de URLs
//
// 2. Expor as seguintes métricas por URL:
//    - probe_success (Gauge, 0 ou 1) — se o último probe foi bem sucedido
//    - probe_duration_seconds (Gauge) — duração do último probe
//    - probe_http_status_code (Gauge) — status code da resposta
//    - probe_content_length_bytes (Gauge) — tamanho da resposta
//    - probe_ssl_earliest_cert_expiry (Gauge) — quando o certificado expira
//    - probe_total (Counter) — total de probes realizados
//    - probe_failures_total (Counter) — total de probes que falharam
//
// 3. Labels para cada métrica: "target" (URL) e "method" (GET/HEAD)
//
// 4. Fazer probe a cada 15 segundos em background (goroutine)
//
// 5. Configurar os targets via arquivo YAML:
//    targets:
//      - url: "https://google.com"
//        method: GET
//        timeout: 5s
//      - url: "https://github.com"
//        method: HEAD
//        timeout: 3s
//
// 6. Servir métricas em /metrics na porta 9100
//
// DICA:
// - Use http.Client com timeout configurável
// - Para SSL expiry: resp.TLS.PeerCertificates[0].NotAfter
// - Use goroutines para fazer probes em paralelo
// - NewGaugeVec e NewCounterVec para métricas com labels
//
// REFERENCIA:
// Veja lab_03_prometheus.go e o projeto blackbox_exporter do Prometheus.

package main

import "fmt"

func main() {
	fmt.Println("Exercício 11 — Implemente o Prometheus Exporter!")
	fmt.Println("Veja os comentarios no código para instruções.")

	// TODO: Definir struct ProbeTarget (url, method, timeout)
	// TODO: Definir métricas (gauges e counters com labels)
	// TODO: Implementar função probe() que faz o request e atualiza métricas
	// TODO: Implementar loop de probing em background
	// TODO: Carregar configuração de targets (pode ser hardcoded para comecar)
	// TODO: Servir /metrics
}
