// =============================================================================
// Lab 09 — Prometheus client_golang: Métricas e Observabilidade
// =============================================================================
//
// Neste lab guiado você aprenderá a instrumentar uma aplicação Go com
// Prometheus, cobrindo:
//   1. Tipos de métricas: Counter, Gauge, Histogram
//   2. Middleware HTTP para coletar métricas automaticamente
//   3. Exposição do endpoint /metrics
//   4. Custom Collector para métricas dinâmicas
//
// Dependências:
//   go get github.com/prometheus/client_golang/prometheus
//   go get github.com/prometheus/client_golang/prometheus/promhttp
//   go get github.com/prometheus/client_golang/prometheus/promauto
//
// Execução:
//   go run lab_09_prometheus.go
//   curl http://localhost:8080/metrics
//   curl http://localhost:8080/api/hello
//   curl http://localhost:8080/api/error
//
// =============================================================================

package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"runtime"
	"sync"
	"time"

	// Pacote principal do Prometheus para Go.
	// Fornece os tipos de métricas e o registro global.
	"github.com/prometheus/client_golang/prometheus"

	// promauto registra métricas automaticamente no registro global.
	// Útil para declarar métricas como variáveis globais de forma concisa.
	"github.com/prometheus/client_golang/prometheus/promauto"

	// promhttp fornece handlers HTTP para expor métricas.
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// =============================================================================
// Seção 1: Definindo Métricas
// =============================================================================
//
// O Prometheus trabalha com 4 tipos de métricas:
//
// 1. Counter: valor que só cresce (ex: total de requisições, erros)
//    - Use Inc() para incrementar em 1
//    - Use Add(n) para incrementar em n (n > 0)
//    - NUNCA decremente um counter
//
// 2. Gauge: valor que pode subir e descer (ex: temperatura, goroutines ativas)
//    - Use Set(n) para definir o valor
//    - Use Inc()/Dec() para incrementar/decrementar
//    - Use Add(n)/Sub(n) para somar/subtrair
//
// 3. Histogram: distribuição de valores em buckets (ex: latência de requisições)
//    - Observe(n) registra um valor
//    - Gera automaticamente: _bucket, _sum, _count
//    - Buckets padrão: .005, .01, .025, .05, .1, .25, .5, 1, 2.5, 5, 10
//
// 4. Summary: similar ao Histogram, mas calcula quantis no cliente
//    - Menos flexível que Histogram para agregação no servidor
//    - Geralmente prefira Histogram
//
// =============================================================================

// --- Counter ---
// Conta o número total de requisições HTTP recebidas.
// Labels permitem particionar a métrica por dimensões (método, path, código).
var httpRequestsTotal = promauto.NewCounterVec(
	prometheus.CounterOpts{
		// Namespace e Subsystem são prefixos opcionais para organização.
		// Nome final: myapp_http_requests_total
		Namespace: "myapp",
		Subsystem: "http",
		Name:      "requests_total",
		Help:      "Número total de requisições HTTP recebidas.",
	},
	// Labels: cada combinação única de valores cria uma série temporal.
	// CUIDADO: muitas combinações (alta cardinalidade) podem sobrecarregar
	// o Prometheus. Evite usar IDs de usuário, URLs completas, etc.
	[]string{"method", "path", "status_code"},
)

// --- Gauge ---
// Registra o número de requisições sendo processadas neste momento.
var httpRequestsInFlight = promauto.NewGauge(
	prometheus.GaugeOpts{
		Namespace: "myapp",
		Subsystem: "http",
		Name:      "requests_in_flight",
		Help:      "Número de requisições HTTP sendo processadas agora.",
	},
)

// --- Histogram ---
// Mede a duração das requisições HTTP em segundos.
// Buckets customizados para latências típicas de APIs.
var httpRequestDuration = promauto.NewHistogramVec(
	prometheus.HistogramOpts{
		Namespace: "myapp",
		Subsystem: "http",
		Name:      "request_duration_seconds",
		Help:      "Duração das requisições HTTP em segundos.",
		// Buckets customizados: ajuste conforme o SLA da sua aplicação.
		// Estes buckets cobrem de 1ms a 10s.
		Buckets: []float64{0.001, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1.0, 2.5, 5.0, 10.0},
	},
	[]string{"method", "path"},
)

// --- Histogram para tamanho de resposta ---
var httpResponseSize = promauto.NewHistogramVec(
	prometheus.HistogramOpts{
		Namespace: "myapp",
		Subsystem: "http",
		Name:      "response_size_bytes",
		Help:      "Tamanho das respostas HTTP em bytes.",
		Buckets:   prometheus.ExponentialBuckets(100, 2, 10), // 100, 200, 400, ..., 51200
	},
	[]string{"method", "path"},
)

// =============================================================================
// Seção 2: Middleware HTTP para Coleta de Métricas
// =============================================================================

// responseWriter é um wrapper do http.ResponseWriter que captura
// o status code e o tamanho da resposta para registro em métricas.
type responseWriter struct {
	http.ResponseWriter
	statusCode    int
	bytesWritten  int
	headerWritten bool
}

// newResponseWriter cria um wrapper com status code padrão 200.
func newResponseWriter(w http.ResponseWriter) *responseWriter {
	return &responseWriter{
		ResponseWriter: w,
		statusCode:     http.StatusOK,
	}
}

// WriteHeader captura o status code antes de escrevê-lo.
func (rw *responseWriter) WriteHeader(code int) {
	if !rw.headerWritten {
		rw.statusCode = code
		rw.headerWritten = true
		rw.ResponseWriter.WriteHeader(code)
	}
}

// Write captura o tamanho da resposta.
func (rw *responseWriter) Write(b []byte) (int, error) {
	if !rw.headerWritten {
		rw.headerWritten = true
	}
	n, err := rw.ResponseWriter.Write(b)
	rw.bytesWritten += n
	return n, err
}

// metricsMiddleware é o middleware principal que instrumenta cada requisição.
// Ele deve ser o PRIMEIRO middleware na cadeia para capturar todas as requisições.
func metricsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Incrementa o gauge de requisições em andamento.
		httpRequestsInFlight.Inc()
		defer httpRequestsInFlight.Dec()

		// Inicia o timer para medir a duração.
		startTime := time.Now()

		// Encapsula o ResponseWriter para capturar status e tamanho.
		wrapped := newResponseWriter(w)

		// Chama o próximo handler na cadeia.
		next.ServeHTTP(wrapped, r)

		// Calcula a duração em segundos.
		duration := time.Since(startTime).Seconds()

		// Registra as métricas.
		// O path é normalizado para evitar alta cardinalidade.
		// Em produção, use o padrão da rota (ex: /api/users/:id) em vez
		// do path real (ex: /api/users/12345).
		statusCode := fmt.Sprintf("%d", wrapped.statusCode)

		httpRequestsTotal.WithLabelValues(r.Method, r.URL.Path, statusCode).Inc()
		httpRequestDuration.WithLabelValues(r.Method, r.URL.Path).Observe(duration)
		httpResponseSize.WithLabelValues(r.Method, r.URL.Path).Observe(float64(wrapped.bytesWritten))
	})
}

// =============================================================================
// Seção 3: Custom Collector
// =============================================================================
//
// Às vezes você precisa coletar métricas que não se encaixam nos tipos
// padrão ou que vêm de fontes externas. O Custom Collector permite
// gerar métricas dinamicamente no momento do scrape.
//
// Casos de uso:
//   - Métricas de sistemas externos (banco de dados, cache)
//   - Métricas que requerem cálculos complexos
//   - Adaptação de sistemas de métricas legados
//
// =============================================================================

// RuntimeCollector coleta métricas do runtime do Go.
// Implementa a interface prometheus.Collector.
type RuntimeCollector struct {
	// Descriptors descrevem as métricas que este collector produz.
	// Eles são usados pelo Prometheus para validação e documentação.
	goroutinesDesc *prometheus.Desc
	memAllocDesc   *prometheus.Desc
	memSysDesc     *prometheus.Desc
	gcPauseDesc    *prometheus.Desc
}

// NewRuntimeCollector cria uma nova instância do collector.
func NewRuntimeCollector() *RuntimeCollector {
	return &RuntimeCollector{
		goroutinesDesc: prometheus.NewDesc(
			// Nome completo da métrica.
			"myapp_runtime_goroutines_count",
			// Help text: descrição da métrica.
			"Número atual de goroutines.",
			// Labels variáveis (nil = sem labels variáveis).
			nil,
			// Labels constantes (aplicadas a todas as séries).
			prometheus.Labels{"source": "runtime"},
		),
		memAllocDesc: prometheus.NewDesc(
			"myapp_runtime_memory_alloc_bytes",
			"Bytes de memória alocados e ainda em uso.",
			nil,
			prometheus.Labels{"source": "runtime"},
		),
		memSysDesc: prometheus.NewDesc(
			"myapp_runtime_memory_sys_bytes",
			"Bytes totais de memória obtidos do sistema operacional.",
			nil,
			prometheus.Labels{"source": "runtime"},
		),
		gcPauseDesc: prometheus.NewDesc(
			"myapp_runtime_gc_pause_seconds",
			"Duração da última pausa do garbage collector em segundos.",
			nil,
			prometheus.Labels{"source": "runtime"},
		),
	}
}

// Describe envia os descriptors de todas as métricas produzidas.
// Este método é chamado uma vez durante o registro do collector.
// É OBRIGATÓRIO declarar todas as métricas aqui.
func (c *RuntimeCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- c.goroutinesDesc
	ch <- c.memAllocDesc
	ch <- c.memSysDesc
	ch <- c.gcPauseDesc
}

// Collect é chamado a cada scrape do Prometheus.
// Aqui coletamos os valores atuais e os enviamos como métricas.
func (c *RuntimeCollector) Collect(ch chan<- prometheus.Metric) {
	// Obtemos as estatísticas de memória do runtime.
	var memStats runtime.MemStats
	runtime.ReadMemStats(&memStats)

	// Enviamos cada métrica com seu valor atual.
	// MustNewConstMetric cria uma métrica imutável (snapshot no tempo).

	// Goroutines: tipo Gauge (valor pontual).
	ch <- prometheus.MustNewConstMetric(
		c.goroutinesDesc,
		prometheus.GaugeValue,
		float64(runtime.NumGoroutine()),
	)

	// Memória alocada: tipo Gauge.
	ch <- prometheus.MustNewConstMetric(
		c.memAllocDesc,
		prometheus.GaugeValue,
		float64(memStats.Alloc),
	)

	// Memória do sistema: tipo Gauge.
	ch <- prometheus.MustNewConstMetric(
		c.memSysDesc,
		prometheus.GaugeValue,
		float64(memStats.Sys),
	)

	// Pausa do GC: tipo Gauge (última pausa).
	// PauseNs é um buffer circular; PauseNs[(NumGC+255)%256] é a última pausa.
	lastPauseNs := memStats.PauseNs[(memStats.NumGC+255)%256]
	ch <- prometheus.MustNewConstMetric(
		c.gcPauseDesc,
		prometheus.GaugeValue,
		float64(lastPauseNs)/1e9, // Converte nanosegundos para segundos.
	)
}

// =============================================================================
// Seção 4: Handlers da Aplicação
// =============================================================================

// helloHandler simula um endpoint de API com latência variável.
func helloHandler(w http.ResponseWriter, r *http.Request) {
	// Simula latência aleatória entre 10ms e 500ms.
	delay := time.Duration(10+rand.Intn(490)) * time.Millisecond
	time.Sleep(delay)

	response := map[string]interface{}{
		"message":   "Olá, mundo!",
		"timestamp": time.Now().Format(time.RFC3339),
		"delay_ms":  delay.Milliseconds(),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// errorHandler simula um endpoint que retorna erros aleatoriamente.
func errorHandler(w http.ResponseWriter, r *http.Request) {
	// 30% de chance de erro.
	if rand.Float64() < 0.3 {
		http.Error(w, `{"error": "Erro interno simulado"}`, http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"status":  "ok",
		"message": "Operação concluída com sucesso",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// heavyHandler simula um endpoint que faz processamento pesado.
func heavyHandler(w http.ResponseWriter, r *http.Request) {
	// Simula processamento pesado com goroutines temporárias.
	var wg sync.WaitGroup
	results := make([]int, 10)

	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			time.Sleep(time.Duration(50+rand.Intn(200)) * time.Millisecond)
			results[idx] = rand.Intn(1000)
		}(i)
	}

	wg.Wait()

	response := map[string]interface{}{
		"message":    "Processamento pesado concluído",
		"results":    results,
		"goroutines": runtime.NumGoroutine(),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// =============================================================================
// Função Principal
// =============================================================================

func main() {
	// Registra o custom collector no registro global do Prometheus.
	// O registro global é o padrão usado pelo promhttp.Handler().
	prometheus.MustRegister(NewRuntimeCollector())

	// Cria o mux (roteador) HTTP.
	mux := http.NewServeMux()

	// Registra os handlers da aplicação.
	mux.HandleFunc("/api/hello", helloHandler)
	mux.HandleFunc("/api/error", errorHandler)
	mux.HandleFunc("/api/heavy", heavyHandler)

	// Registra o endpoint /metrics.
	// Este é o endpoint que o Prometheus irá consultar (scrape).
	// promhttp.Handler() serializa todas as métricas registradas no formato
	// de exposição do Prometheus (text/plain ou protobuf).
	mux.Handle("/metrics", promhttp.Handler())

	// Handler raiz com informações.
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"service": "lab-09-prometheus",
			"endpoints": []string{
				"/metrics    — Métricas do Prometheus",
				"/api/hello  — Endpoint com latência variável",
				"/api/error  — Endpoint com erros aleatórios",
				"/api/heavy  — Endpoint com processamento pesado",
			},
		})
	})

	// Aplica o middleware de métricas a TODAS as rotas.
	handler := metricsMiddleware(mux)

	// Inicia o servidor.
	addr := ":8080"
	fmt.Println("=== Lab 09: Prometheus client_golang ===")
	fmt.Printf("[INFO] Servidor iniciado em http://localhost%s\n", addr)
	fmt.Println("[INFO] Endpoints disponíveis:")
	fmt.Println("  GET /metrics    — Métricas do Prometheus")
	fmt.Println("  GET /api/hello  — Endpoint com latência variável")
	fmt.Println("  GET /api/error  — Endpoint com erros aleatórios")
	fmt.Println("  GET /api/heavy  — Endpoint com processamento pesado")
	fmt.Println()
	fmt.Println("[DICA] Configure o Prometheus para fazer scrape em http://localhost:8080/metrics")
	fmt.Println("[DICA] Use 'curl http://localhost:8080/api/hello' para gerar tráfego")

	log.Fatal(http.ListenAndServe(addr, handler))
}
