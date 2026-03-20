// =============================================================================
// Exercício 11 — Middleware Prometheus: Latência, Erros e Goroutines
// =============================================================================
//
// Dificuldade: Difícil ⭐⭐⭐
//
// Objetivo:
//   Construir um middleware HTTP que expõe métricas detalhadas de
//   observabilidade via Prometheus, incluindo latência, taxa de erros
//   e monitoramento de goroutines.
//
// Comportamento esperado:
//   $ go run ex_11_prometheus.go
//   [INFO] Servidor iniciado em http://localhost:8080
//
//   $ curl http://localhost:8080/api/test     # Gera métricas
//   $ curl http://localhost:8080/metrics      # Visualiza métricas
//
//   # Métricas esperadas no /metrics:
//   app_http_request_duration_seconds_bucket{method="GET",path="/api/test",le="0.01"} 5
//   app_http_request_duration_seconds_sum{method="GET",path="/api/test"} 0.234
//   app_http_request_duration_seconds_count{method="GET",path="/api/test"} 10
//   app_http_errors_total{method="GET",path="/api/test",error_type="5xx"} 2
//   app_goroutines_current 8
//
// Requisitos:
//   1. Histogram para latência: app_http_request_duration_seconds
//      - Labels: method, path
//      - Buckets: 1ms, 5ms, 10ms, 25ms, 50ms, 100ms, 250ms, 500ms, 1s, 5s
//   2. Counter para erros: app_http_errors_total
//      - Labels: method, path, error_type ("4xx", "5xx")
//   3. Gauge para goroutines: app_goroutines_current
//      - Atualizado a cada requisição
//   4. O middleware deve capturar status code e tamanho da resposta
//   5. Endpoint /metrics expondo todas as métricas
//
// Dicas:
//   1. Use promauto.NewHistogramVec para criar o histogram
//   2. Crie um responseWriter wrapper para capturar o status code
//   3. Use runtime.NumGoroutine() para contar goroutines
//   4. Classifique erros: 400-499 → "4xx", 500-599 → "5xx"
//   5. Use promhttp.Handler() para o endpoint /metrics
//
// Dependências:
//   go get github.com/prometheus/client_golang/prometheus
//   go get github.com/prometheus/client_golang/prometheus/promhttp
//   go get github.com/prometheus/client_golang/prometheus/promauto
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
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// =============================================================================
// Seção 1: Definição das Métricas
// =============================================================================

// TODO: Defina o Histogram para latência de requisições HTTP.
// Nome: app_http_request_duration_seconds
// Labels: method, path
// Buckets customizados: 0.001, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1.0, 5.0
//
// var requestDuration = promauto.NewHistogramVec(
//     prometheus.HistogramOpts{
//         Namespace: "app",
//         Subsystem: "http",
//         Name:      "request_duration_seconds",
//         Help:      "...",
//         Buckets:   []float64{...},
//     },
//     []string{"method", "path"},
// )

// TODO: Defina o Counter para erros HTTP.
// Nome: app_http_errors_total
// Labels: method, path, error_type
//
// var errorCounter = promauto.NewCounterVec(...)

// TODO: Defina o Gauge para goroutines ativas.
// Nome: app_goroutines_current
//
// var goroutineGauge = promauto.NewGauge(...)

// =============================================================================
// Seção 2: Response Writer Wrapper
// =============================================================================

// TODO: Implemente o statusResponseWriter que encapsula http.ResponseWriter
// para capturar o status code da resposta.
//
// type statusResponseWriter struct {
//     http.ResponseWriter
//     statusCode int
// }
//
// func newStatusResponseWriter(w http.ResponseWriter) *statusResponseWriter { ... }
// func (srw *statusResponseWriter) WriteHeader(code int) { ... }

// =============================================================================
// Seção 3: Middleware de Métricas
// =============================================================================

// TODO: Implemente o metricsMiddleware que:
// 1. Registra o tempo de início (time.Now())
// 2. Encapsula o ResponseWriter com o statusResponseWriter
// 3. Chama next.ServeHTTP(wrapped, r)
// 4. Após o handler:
//    a. Observa a duração no Histogram
//    b. Atualiza o Gauge de goroutines
//    c. Se status >= 400, incrementa o Counter de erros
//       - 400-499 → error_type = "4xx"
//       - 500-599 → error_type = "5xx"
//
// func metricsMiddleware(next http.Handler) http.Handler {
//     return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
//         // TODO: Implementar
//     })
// }

// =============================================================================
// Seção 4: Handlers de Teste
// =============================================================================

// testHandler simula um endpoint com latência variável e erros ocasionais.
func testHandler(w http.ResponseWriter, r *http.Request) {
	// Simula latência entre 10ms e 300ms.
	delay := time.Duration(10+rand.Intn(290)) * time.Millisecond
	time.Sleep(delay)

	// 20% de chance de erro 500, 10% de chance de erro 400.
	roll := rand.Float64()
	if roll < 0.2 {
		http.Error(w, `{"error":"erro interno simulado"}`, http.StatusInternalServerError)
		return
	}
	if roll < 0.3 {
		http.Error(w, `{"error":"requisição inválida simulada"}`, http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":     "ok",
		"delay_ms":   delay.Milliseconds(),
		"goroutines": runtime.NumGoroutine(),
	})
}

// heavyHandler simula processamento que cria goroutines temporárias.
func heavyHandler(w http.ResponseWriter, r *http.Request) {
	done := make(chan struct{}, 5)
	for i := 0; i < 5; i++ {
		go func() {
			time.Sleep(time.Duration(100+rand.Intn(400)) * time.Millisecond)
			done <- struct{}{}
		}()
	}
	for i := 0; i < 5; i++ {
		<-done
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":     "processamento concluído",
		"goroutines": runtime.NumGoroutine(),
	})
}

// =============================================================================
// Função Principal
// =============================================================================

func main() {
	mux := http.NewServeMux()

	// Handlers da aplicação.
	mux.HandleFunc("/api/test", testHandler)
	mux.HandleFunc("/api/heavy", heavyHandler)

	// Endpoint de métricas do Prometheus.
	mux.Handle("/metrics", promhttp.Handler())

	// TODO: Aplique o middleware de métricas ao mux.
	// handler := metricsMiddleware(mux)
	handler := http.Handler(mux) // Substitua esta linha pelo middleware

	addr := ":8080"
	fmt.Println("=== Exercício 11: Prometheus Middleware ===")
	fmt.Printf("[INFO] Servidor iniciado em http://localhost%s\n", addr)
	fmt.Println("[INFO] Endpoints:")
	fmt.Println("  GET /api/test   — Endpoint com latência variável e erros")
	fmt.Println("  GET /api/heavy  — Endpoint com goroutines temporárias")
	fmt.Println("  GET /metrics    — Métricas do Prometheus")

	// Variáveis usadas nos imports para evitar erro de compilação.
	_ = prometheus.CounterOpts{}
	_ = promauto.NewGauge
	_ = runtime.NumGoroutine

	log.Fatal(http.ListenAndServe(addr, handler))
}
