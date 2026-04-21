package main

import (
	"fmt"
	"math/rand"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"
)

type metrics struct {
	mu        sync.Mutex
	requests  map[string]int
	errors    int
	inFlight  int
	durations []float64
}

func newMetrics() *metrics {
	return &metrics{requests: map[string]int{}}
}

func (m *metrics) record(route string, status int, duration time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.requests[fmt.Sprintf("%s:%d", route, status)]++
	if status >= 500 {
		m.errors++
	}
	m.durations = append(m.durations, duration.Seconds())
}

func (m *metrics) prometheus() string {
	m.mu.Lock()
	defer m.mu.Unlock()

	var b strings.Builder
	b.WriteString("# HELP http_requests_total Total de requests por rota e status.\n")
	b.WriteString("# TYPE http_requests_total counter\n")
	for key, value := range m.requests {
		parts := strings.Split(key, ":")
		fmt.Fprintf(&b, "http_requests_total{route=%q,status=%q} %d\n", parts[0], parts[1], value)
	}

	b.WriteString("# HELP http_request_duration_seconds Latencia observada por request.\n")
	b.WriteString("# TYPE http_request_duration_seconds histogram\n")
	buckets := []float64{0.05, 0.1, 0.2, 0.5, 1.0}
	for _, bucket := range buckets {
		count := 0
		for _, d := range m.durations {
			if d <= bucket {
				count++
			}
		}
		fmt.Fprintf(&b, "http_request_duration_seconds_bucket{le=\"%.2f\"} %d\n", bucket, count)
	}
	fmt.Fprintf(&b, "app_in_flight_requests %d\n", m.inFlight)
	fmt.Fprintf(&b, "app_error_total %d\n", m.errors)
	fmt.Fprintf(&b, "app_latency_p95_seconds %.3f\n", percentile(m.durations, 0.95))
	fmt.Fprintf(&b, "app_latency_p99_seconds %.3f\n", percentile(m.durations, 0.99))
	return b.String()
}

func percentile(values []float64, p float64) float64 {
	if len(values) == 0 {
		return 0
	}
	cp := append([]float64(nil), values...)
	sort.Float64s(cp)
	idx := int(float64(len(cp)-1) * p)
	return cp[idx]
}

func main() {
	rand.Seed(time.Now().UnixNano())
	m := newMetrics()

	mux := http.NewServeMux()
	mux.HandleFunc("/produtos", instrument(m, "/produtos", func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(time.Duration(20+rand.Intn(120)) * time.Millisecond)
		if rand.Intn(20) == 0 {
			http.Error(w, "erro simulado", http.StatusInternalServerError)
			return
		}
		fmt.Fprintln(w, `[{"id":"p1","nome":"Notebook"}]`)
	}))
	mux.HandleFunc("/metrics", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; version=0.0.4")
		fmt.Fprint(w, m.prometheus())
	})

	fmt.Println("=== Lab 09: Metricas Prometheus ===")
	fmt.Println("Servidor em http://localhost:8091")
	fmt.Println("Teste: curl http://localhost:8091/produtos && curl http://localhost:8091/metrics")
	if err := http.ListenAndServe(":8091", mux); err != nil {
		panic(err)
	}
}

func instrument(m *metrics, route string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		m.mu.Lock()
		m.inFlight++
		m.mu.Unlock()
		next(rec, r)
		m.mu.Lock()
		m.inFlight--
		m.mu.Unlock()
		m.record(route, rec.status, time.Since(start))
	}
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(status int) {
	s.status = status
	s.ResponseWriter.WriteHeader(status)
}
