package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.26.0"
	oteltrace "go.opentelemetry.io/otel/trace"
)

var (
	requests = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "http_server_requests_total", Help: "HTTP requests completed."}, []string{"route", "status"})
	duration = prometheus.NewHistogramVec(prometheus.HistogramOpts{Name: "http_server_request_duration_seconds", Help: "HTTP request duration.", Buckets: []float64{.05, .1, .25, .5, 1, 2.5, 5}}, []string{"route", "status"})
	inFlight = prometheus.NewGauge(prometheus.GaugeOpts{Name: "http_requests_in_flight", Help: "HTTP requests currently in flight."})
	orders   = prometheus.NewCounterVec(prometheus.CounterOpts{Name: "checkout_orders_total", Help: "Checkout attempts by outcome."}, []string{"outcome"})
	logger   *jsonLogger
)

type jsonLogger struct {
	mu  sync.Mutex
	out *os.File
}

func (l *jsonLogger) write(v map[string]any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	b, _ := json.Marshal(v)
	log.Println(string(b))
	if l.out != nil {
		_, _ = l.out.Write(append(b, '\n'))
	}
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func main() {
	var file *os.File
	if path := os.Getenv("LOG_FILE"); path != "" {
		var err error
		file, err = os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
		if err != nil {
			log.Printf("log file unavailable: %v", err)
		}
	}
	logger = &jsonLogger{out: file}
	if file != nil {
		defer file.Close()
	}
	shutdown := initTracer(context.Background())
	defer shutdown(context.Background())
	prometheus.MustRegister(requests, duration, inFlight, orders)
	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.Handler())
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	mux.HandleFunc("/readyz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	mux.HandleFunc("/checkout", checkout)
	log.Fatal(http.ListenAndServe(":8080", observe(mux)))
}

func initTracer(ctx context.Context) func(context.Context) error {
	endpoint := os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT")
	if endpoint == "" {
		endpoint = "localhost:4317"
	}
	exporter, err := otlptracegrpc.New(ctx, otlptracegrpc.WithEndpoint(endpoint), otlptracegrpc.WithInsecure())
	if err != nil {
		log.Printf("trace exporter unavailable: %v", err)
		return func(context.Context) error { return nil }
	}
	tp := sdktrace.NewTracerProvider(sdktrace.WithBatcher(exporter), sdktrace.WithResource(resource.NewWithAttributes(semconv.SchemaURL, semconv.ServiceName("checkout-api"), semconv.ServiceVersion("1.0.0"), attribute.String("deployment.environment", "lab"))))
	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(propagation.TraceContext{})
	return tp.Shutdown
}

func observe(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/metrics" || r.URL.Path == "/healthz" || r.URL.Path == "/readyz" {
			next.ServeHTTP(w, r)
			return
		}
		requestID := r.Header.Get("X-Request-ID")
		if requestID == "" {
			requestID = newID()
		}
		w.Header().Set("X-Request-ID", requestID)
		parent := otel.GetTextMapPropagator().Extract(r.Context(), propagation.HeaderCarrier(r.Header))
		ctx, span := otel.Tracer("checkout-api/http").Start(parent, "checkout.request", oteltrace.WithSpanKind(oteltrace.SpanKindServer), oteltrace.WithAttributes(attribute.String("http.request.method", r.Method), attribute.String("http.route", r.URL.Path)))
		defer span.End()
		r = r.WithContext(ctx)
		inFlight.Inc()
		started := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(sw, r)
		inFlight.Dec()
		status := strconv.Itoa(sw.status)
		requests.WithLabelValues(r.URL.Path, status).Inc()
		duration.WithLabelValues(r.URL.Path, status).Observe(time.Since(started).Seconds())
		span.SetAttributes(attribute.Int("http.response.status_code", sw.status))
		if sw.status >= http.StatusInternalServerError {
			span.SetStatus(codes.Error, http.StatusText(sw.status))
		}
		sc := span.SpanContext()
		logger.write(map[string]any{"level": "info", "msg": "request completed", "route": r.URL.Path, "status": sw.status, "request_id": requestID, "trace_id": sc.TraceID().String(), "span_id": sc.SpanID().String(), "duration_ms": time.Since(started).Milliseconds()})
	})
}

func checkout(w http.ResponseWriter, r *http.Request) {
	_, span := otel.Tracer("checkout-api/business").Start(r.Context(), "payment.authorize", oteltrace.WithSpanKind(oteltrace.SpanKindClient))
	defer span.End()
	span.SetAttributes(attribute.String("payment.method", "card"))
	switch r.URL.Query().Get("scenario") {
	case "slow":
		time.Sleep(1200 * time.Millisecond)
		span.SetAttributes(attribute.Bool("simulated.slow", true))
	case "error":
		orders.WithLabelValues("failed").Inc()
		span.RecordError(context.DeadlineExceeded)
		span.SetStatus(codes.Error, "payment authorization failed")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error":"payment authorization failed"}`))
		return
	}
	orders.WithLabelValues("success").Inc()
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(`{"status":"approved"}`))
}
func newID() string { b := make([]byte, 8); _, _ = rand.Read(b); return hex.EncodeToString(b) }
