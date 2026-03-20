// Lab 03 — Prometheus Instrumentation
// Objetivo: Aprender a instrumentar uma aplicacao Go com metricas Prometheus.
// Vamos criar metricas customizadas, um custom collector e expor tudo via /metrics.
//
// Pre-requisitos:
//   - go get github.com/prometheus/client_golang/prometheus
//   - go get github.com/prometheus/client_golang/prometheus/promhttp
//
// Execute: go run lab_03_prometheus.go
// Depois acesse: http://localhost:9090/metrics

package main

import (
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// ============================================================
// PASSO 1: Definir metricas com os 4 tipos fundamentais
// ============================================================

var (
	// COUNTER — so sobe, nunca desce
	// Uso: total de requests, total de erros, bytes transferidos
	httpRequestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace: "myapp",
			Subsystem: "http",
			Name:      "requests_total",
			Help:      "Total de requests HTTP recebidos",
		},
		[]string{"method", "path", "status"}, // variableLabels
	)

	// GAUGE — sobe e desce
	// Uso: temperatura, goroutines ativas, conexoes abertas
	activeConnections = prometheus.NewGauge(
		prometheus.GaugeOpts{
			Namespace: "myapp",
			Name:      "active_connections",
			Help:      "Numero de conexoes ativas no momento",
		},
	)

	// HISTOGRAM — distribuicao de valores em buckets
	// Uso: latencia de requests, tamanho de payloads
	// Gera automaticamente: _bucket, _sum, _count
	httpRequestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace: "myapp",
			Subsystem: "http",
			Name:      "request_duration_seconds",
			Help:      "Duracao dos requests HTTP em segundos",
			Buckets:   []float64{0.001, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5},
		},
		[]string{"method", "path"},
	)

	// SUMMARY — quantis calculados no lado do cliente
	// Similar ao histogram, mas calcula percentis diretamente
	responseSize = prometheus.NewSummary(
		prometheus.SummaryOpts{
			Namespace:  "myapp",
			Name:       "response_size_bytes",
			Help:       "Tamanho das respostas HTTP em bytes",
			Objectives: map[float64]float64{0.5: 0.05, 0.9: 0.01, 0.99: 0.001},
		},
	)
)

// ============================================================
// PASSO 2: Registrar metricas
// ============================================================

func init() {
	// MustRegister faz panic se a metrica ja esta registrada
	prometheus.MustRegister(
		httpRequestsTotal,
		activeConnections,
		httpRequestDuration,
		responseSize,
	)
}

// ============================================================
// PASSO 3: Middleware de instrumentacao
// ============================================================
// Toda request HTTP passa por aqui, coletando metricas automaticamente.

func instrumentHandler(path string, handler http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Iniciar timer para medir duracao
		timer := prometheus.NewTimer(httpRequestDuration.WithLabelValues(r.Method, path))
		defer timer.ObserveDuration()

		// Incrementar conexoes ativas
		activeConnections.Inc()
		defer activeConnections.Dec()

		// Chamar o handler real
		handler(w, r)

		// Incrementar counter de requests
		httpRequestsTotal.WithLabelValues(r.Method, path, "200").Inc()

		// Registrar tamanho da resposta (simulado)
		responseSize.Observe(float64(rand.Intn(10000)))
	})
}

// ============================================================
// PASSO 4: Custom Collector
// ============================================================
// Para metricas que nao se encaixam nos tipos padrao ou
// que precisam ser coletadas sob demanda (ex: metricas de banco).

// SystemCollector coleta metricas do "sistema" sob demanda
type SystemCollector struct {
	mu sync.Mutex

	// Descritores — definem o "schema" de cada metrica
	cpuUsage    *prometheus.Desc
	memoryUsage *prometheus.Desc
	diskUsage   *prometheus.Desc
	uptime      *prometheus.Desc
}

func NewSystemCollector() *SystemCollector {
	return &SystemCollector{
		cpuUsage: prometheus.NewDesc(
			"system_cpu_usage_percent",
			"Uso de CPU em porcentagem",
			[]string{"core"}, // variableLabels
			nil,              // constLabels
		),
		memoryUsage: prometheus.NewDesc(
			"system_memory_usage_bytes",
			"Uso de memoria em bytes",
			[]string{"type"}, // variableLabels: used, cached, free
			nil,
		),
		diskUsage: prometheus.NewDesc(
			"system_disk_usage_bytes",
			"Uso de disco em bytes",
			[]string{"mountpoint", "filesystem"},
			nil,
		),
		uptime: prometheus.NewDesc(
			"system_uptime_seconds",
			"Tempo desde o ultimo boot em segundos",
			nil, // sem labels variaveis
			prometheus.Labels{"hostname": "lab-server"}, // constLabel
		),
	}
}

// Describe envia os descritores para o registry
// Chamado UMA vez durante o registro
func (c *SystemCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- c.cpuUsage
	ch <- c.memoryUsage
	ch <- c.diskUsage
	ch <- c.uptime
}

// Collect e chamado a cada scrape do Prometheus
// Aqui voce coleta os dados reais do sistema
func (c *SystemCollector) Collect(ch chan<- prometheus.Metric) {
	c.mu.Lock()
	defer c.mu.Unlock()

	// Simular coleta de metricas do sistema
	// Em producao, voce leria /proc/stat, /proc/meminfo, etc.

	// CPU por core
	for i := 0; i < 4; i++ {
		usage := rand.Float64() * 100
		ch <- prometheus.MustNewConstMetric(
			c.cpuUsage,
			prometheus.GaugeValue,
			usage,
			fmt.Sprintf("cpu%d", i), // label "core"
		)
	}

	// Memoria
	ch <- prometheus.MustNewConstMetric(
		c.memoryUsage, prometheus.GaugeValue,
		float64(4*1024*1024*1024), // 4 GB usado
		"used",
	)
	ch <- prometheus.MustNewConstMetric(
		c.memoryUsage, prometheus.GaugeValue,
		float64(2*1024*1024*1024), // 2 GB cache
		"cached",
	)
	ch <- prometheus.MustNewConstMetric(
		c.memoryUsage, prometheus.GaugeValue,
		float64(10*1024*1024*1024), // 10 GB livre
		"free",
	)

	// Disco
	ch <- prometheus.MustNewConstMetric(
		c.diskUsage, prometheus.GaugeValue,
		float64(50*1024*1024*1024), // 50 GB
		"/", "ext4",
	)
	ch <- prometheus.MustNewConstMetric(
		c.diskUsage, prometheus.GaugeValue,
		float64(200*1024*1024*1024), // 200 GB
		"/data", "xfs",
	)

	// Uptime (simulado)
	ch <- prometheus.MustNewConstMetric(
		c.uptime, prometheus.CounterValue,
		float64(time.Since(startTime).Seconds()),
	)
}

var startTime = time.Now()

// ============================================================
// PASSO 5: Handlers HTTP de exemplo
// ============================================================

func homeHandler(w http.ResponseWriter, r *http.Request) {
	// Simular algum processamento
	time.Sleep(time.Duration(rand.Intn(50)) * time.Millisecond)
	w.Write([]byte("Bem-vindo ao Lab 03 — Prometheus Instrumentation!"))
}

func apiHandler(w http.ResponseWriter, r *http.Request) {
	// Simular processamento mais pesado
	time.Sleep(time.Duration(rand.Intn(200)) * time.Millisecond)
	w.Header().Set("Content-Type", "application/json")
	w.Write([]byte(`{"status": "ok", "data": "metricas funcionando!"}`))
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("healthy"))
}

// ============================================================
// PASSO 6: Iniciar o servidor
// ============================================================

func main() {
	fmt.Println("=== Lab 03: Prometheus Instrumentation ===\n")

	// Registrar o custom collector
	collector := NewSystemCollector()
	prometheus.MustRegister(collector)

	// Rotas da aplicacao (com instrumentacao)
	http.Handle("/", instrumentHandler("/", homeHandler))
	http.Handle("/api/data", instrumentHandler("/api/data", apiHandler))
	http.Handle("/health", instrumentHandler("/health", healthHandler))

	// Rota de metricas Prometheus (expoe TODAS as metricas registradas)
	http.Handle("/metrics", promhttp.Handler())

	fmt.Println("Metricas disponiveis:")
	fmt.Println("  Counter:   myapp_http_requests_total")
	fmt.Println("  Gauge:     myapp_active_connections")
	fmt.Println("  Histogram: myapp_http_request_duration_seconds")
	fmt.Println("  Summary:   myapp_response_size_bytes")
	fmt.Println("  Custom:    system_cpu_usage_percent, system_memory_usage_bytes, etc.")
	fmt.Println()
	fmt.Println("Endpoints:")
	fmt.Println("  http://localhost:9090/         — Pagina principal")
	fmt.Println("  http://localhost:9090/api/data — API de exemplo")
	fmt.Println("  http://localhost:9090/health   — Health check")
	fmt.Println("  http://localhost:9090/metrics  — Metricas Prometheus")
	fmt.Println()
	fmt.Println("Dica: Faca varias requests e depois olhe /metrics para ver as metricas")
	fmt.Println("  curl http://localhost:9090/")
	fmt.Println("  curl http://localhost:9090/api/data")
	fmt.Println("  curl http://localhost:9090/metrics | grep myapp")

	// Gerar trafego simulado em background
	go func() {
		endpoints := []string{"/", "/api/data", "/health"}
		for {
			endpoint := endpoints[rand.Intn(len(endpoints))]
			http.Get("http://localhost:9090" + endpoint)
			time.Sleep(time.Duration(100+rand.Intn(400)) * time.Millisecond)
		}
	}()

	fmt.Println("\nIniciando servidor na porta 9090...")
	log.Fatal(http.ListenAndServe(":9090", nil))
}
