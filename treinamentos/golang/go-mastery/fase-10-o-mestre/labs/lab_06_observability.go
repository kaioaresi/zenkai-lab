// Lab 06 — Observabilidade com OpenTelemetry
// Objetivo: Demonstrar tracing, metricas e logging estruturado
// com OpenTelemetry para aplicacoes Go em producao.
//
// Execute: go run lab_06_observability.go

package main

import (
	"context"
	"fmt"
	"math/rand"
	"strings"
	"time"
)

// ============================================================
// 1. SIMULACAO DE TRACING (sem dependencia externa)
// ============================================================

// Span representa um span de tracing (simplificado)
type Span struct {
	TraceID   string
	SpanID    string
	ParentID  string
	Name      string
	StartTime time.Time
	EndTime   time.Time
	Attrs     map[string]string
	Status    string
}

// Tracer cria spans
type Tracer struct {
	serviceName string
	spans       []Span
}

// NewTracer cria um tracer
func NewTracer(serviceName string) *Tracer {
	return &Tracer{
		serviceName: serviceName,
	}
}

// generateID gera ID aleatorio (simulacao)
func generateID() string {
	const chars = "abcdef0123456789"
	b := make([]byte, 16)
	for i := range b {
		b[i] = chars[rand.Intn(len(chars))]
	}
	return string(b)
}

// StartSpan inicia um novo span
func (t *Tracer) StartSpan(ctx context.Context, name string) (context.Context, *Span) {
	span := &Span{
		TraceID:   generateID(),
		SpanID:    generateID()[:8],
		Name:      name,
		StartTime: time.Now(),
		Attrs:     make(map[string]string),
		Status:    "OK",
	}

	// Se tem span pai no contexto, herdar traceID
	if parent, ok := ctx.Value(spanKey{}).(*Span); ok {
		span.TraceID = parent.TraceID
		span.ParentID = parent.SpanID
	}

	return context.WithValue(ctx, spanKey{}, span), span
}

type spanKey struct{}

// EndSpan finaliza o span e registra
func (t *Tracer) EndSpan(span *Span) {
	span.EndTime = time.Now()
	t.spans = append(t.spans, *span)

	duration := span.EndTime.Sub(span.StartTime)
	indent := ""
	if span.ParentID != "" {
		indent = "    "
	}
	fmt.Printf("%s  [SPAN] %s | trace=%s span=%s parent=%s | %v | %s\n",
		indent, span.Name, span.TraceID[:8], span.SpanID[:6],
		truncate(span.ParentID, 6), duration.Round(time.Microsecond), span.Status)

	for k, v := range span.Attrs {
		fmt.Printf("%s         attr: %s=%s\n", indent, k, v)
	}
}

func truncate(s string, n int) string {
	if len(s) <= n {
		if s == "" {
			return "root"
		}
		return s
	}
	return s[:n]
}

// ============================================================
// 2. SIMULACAO DE METRICAS
// ============================================================

// Counter simula um contador de metricas
type Counter struct {
	name   string
	value  int64
	labels map[string]string
}

// Histogram simula um histograma
type Histogram struct {
	name   string
	values []float64
	labels map[string]string
}

// Meter cria metricas
type Meter struct {
	counters   map[string]*Counter
	histograms map[string]*Histogram
}

// NewMeter cria um meter
func NewMeter() *Meter {
	return &Meter{
		counters:   make(map[string]*Counter),
		histograms: make(map[string]*Histogram),
	}
}

func (m *Meter) Counter(name string) *Counter {
	if c, ok := m.counters[name]; ok {
		return c
	}
	c := &Counter{name: name, labels: make(map[string]string)}
	m.counters[name] = c
	return c
}

func (c *Counter) Add(value int64, labels map[string]string) {
	c.value += value
	for k, v := range labels {
		c.labels[k] = v
	}
}

func (m *Meter) Histogram(name string) *Histogram {
	if h, ok := m.histograms[name]; ok {
		return h
	}
	h := &Histogram{name: name, labels: make(map[string]string)}
	m.histograms[name] = h
	return h
}

func (h *Histogram) Record(value float64, labels map[string]string) {
	h.values = append(h.values, value)
	for k, v := range labels {
		h.labels[k] = v
	}
}

func (m *Meter) Print() {
	fmt.Println("\n  [METRICAS]")
	for _, c := range m.counters {
		fmt.Printf("    counter %s = %d %v\n", c.name, c.value, c.labels)
	}
	for _, h := range m.histograms {
		var sum float64
		for _, v := range h.values {
			sum += v
		}
		avg := sum / float64(len(h.values))
		fmt.Printf("    histogram %s: count=%d avg=%.2fms %v\n",
			h.name, len(h.values), avg, h.labels)
	}
}

// ============================================================
// 3. STRUCTURED LOGGING com Trace ID
// ============================================================

// StructuredLog simula log estruturado correlacionado com traces
func StructuredLog(ctx context.Context, level, msg string, fields map[string]string) {
	traceID := "unknown"
	spanID := "unknown"

	if span, ok := ctx.Value(spanKey{}).(*Span); ok {
		traceID = span.TraceID[:8]
		spanID = span.SpanID[:6]
	}

	var parts []string
	for k, v := range fields {
		parts = append(parts, fmt.Sprintf("%s=%s", k, v))
	}

	fmt.Printf("  [LOG] %s | trace=%s span=%s | %s | %s\n",
		level, traceID, spanID, msg, strings.Join(parts, " "))
}

// ============================================================
// 4. APLICACAO SIMULADA COM OBSERVABILIDADE
// ============================================================

func main() {
	fmt.Println("=== Observabilidade com OpenTelemetry ===\n")

	tracer := NewTracer("order-service")
	meter := NewMeter()

	reqCounter := meter.Counter("http_requests_total")
	latencyHist := meter.Histogram("http_request_duration_ms")

	// Simular processamento de pedido com tracing completo
	fmt.Println("--- Processando pedido (com tracing) ---")

	ctx := context.Background()

	// Span raiz: HTTP handler
	ctx, rootSpan := tracer.StartSpan(ctx, "POST /api/orders")
	rootSpan.Attrs["http.method"] = "POST"
	rootSpan.Attrs["http.url"] = "/api/orders"
	rootSpan.Attrs["http.status_code"] = "201"

	start := time.Now()

	// Span filho: validacao
	ctx2, validateSpan := tracer.StartSpan(ctx, "validate-order")
	time.Sleep(2 * time.Millisecond)
	StructuredLog(ctx2, "INFO", "Pedido validado", map[string]string{
		"order_id": "ord-123",
		"items":    "3",
	})
	tracer.EndSpan(validateSpan)

	// Span filho: banco de dados
	ctx3, dbSpan := tracer.StartSpan(ctx, "db.insert-order")
	dbSpan.Attrs["db.system"] = "postgresql"
	dbSpan.Attrs["db.statement"] = "INSERT INTO orders ..."
	time.Sleep(5 * time.Millisecond)
	StructuredLog(ctx3, "INFO", "Pedido salvo no banco", map[string]string{
		"order_id": "ord-123",
		"duration": "5ms",
	})
	tracer.EndSpan(dbSpan)

	// Span filho: notificacao
	ctx4, notifySpan := tracer.StartSpan(ctx, "notify-customer")
	notifySpan.Attrs["notification.type"] = "email"
	notifySpan.Attrs["notification.to"] = "cliente@email.com"
	time.Sleep(10 * time.Millisecond)
	StructuredLog(ctx4, "INFO", "Email enviado", map[string]string{
		"to": "cliente@email.com",
	})
	tracer.EndSpan(notifySpan)

	// Finalizar span raiz
	duration := time.Since(start)
	tracer.EndSpan(rootSpan)

	// Registrar metricas
	reqCounter.Add(1, map[string]string{"method": "POST", "path": "/api/orders", "status": "201"})
	latencyHist.Record(float64(duration.Milliseconds()), map[string]string{"method": "POST"})

	// Simular mais requests para metricas
	for i := 0; i < 5; i++ {
		reqCounter.Add(1, map[string]string{"method": "GET", "status": "200"})
		latencyHist.Record(float64(rand.Intn(50)+5), map[string]string{"method": "GET"})
	}

	// Imprimir metricas
	meter.Print()

	// ============================================================
	// SETUP REAL DO OPENTELEMETRY
	// ============================================================
	fmt.Println("\n--- Setup Real do OpenTelemetry ---")
	fmt.Println(`
  // Dependencias:
  // go get go.opentelemetry.io/otel
  // go get go.opentelemetry.io/otel/sdk
  // go get go.opentelemetry.io/otel/exporters/otlp/otlptrace

  import (
      "go.opentelemetry.io/otel"
      "go.opentelemetry.io/otel/attribute"
      "go.opentelemetry.io/otel/sdk/resource"
      sdktrace "go.opentelemetry.io/otel/sdk/trace"
      "go.opentelemetry.io/otel/exporters/stdout/stdouttrace"
  )

  // 1. Configurar Exporter (para onde enviar os traces)
  exporter, err := stdouttrace.New(stdouttrace.WithPrettyPrint())
  // ou: otlptrace para Jaeger/Tempo/etc

  // 2. Configurar TracerProvider
  tp := sdktrace.NewTracerProvider(
      sdktrace.WithBatcher(exporter),
      sdktrace.WithResource(resource.NewWithAttributes(
          semconv.SchemaURL,
          semconv.ServiceName("meu-servico"),
          semconv.ServiceVersion("v1.0.0"),
      )),
  )
  defer tp.Shutdown(ctx)
  otel.SetTracerProvider(tp)

  // 3. Criar spans no codigo
  tracer := otel.Tracer("meu-servico")
  ctx, span := tracer.Start(ctx, "processar-pedido")
  defer span.End()
  span.SetAttributes(
      attribute.String("order.id", orderID),
      attribute.Int("order.items", len(items)),
  )

  // 4. Metricas
  meter := otel.Meter("meu-servico")
  counter, _ := meter.Int64Counter("requests_total")
  counter.Add(ctx, 1, metric.WithAttributes(
      attribute.String("method", "POST"),
  ))

  histogram, _ := meter.Float64Histogram("request_duration_ms")
  histogram.Record(ctx, float64(duration.Milliseconds()))
`)

	// ============================================================
	// TRES PILARES
	// ============================================================
	fmt.Println("--- Os 3 Pilares da Observabilidade ---")
	fmt.Println(`
  1. TRACES (rastreamento distribuido):
     - Acompanha uma requisicao entre servicos
     - Spans formam uma arvore (pai -> filhos)
     - Cada span tem: nome, duracao, atributos, status
     - Ferramentas: Jaeger, Tempo, Zipkin

  2. METRICS (metricas):
     - Contadores (requests_total, errors_total)
     - Histogramas (request_duration, response_size)
     - Gauges (goroutines_active, connections_open)
     - Ferramentas: Prometheus, Grafana

  3. LOGS (estruturados):
     - JSON com campos padrao (trace_id, span_id, level)
     - Correlacionados com traces via trace_id
     - Ferramentas: Loki, ELK Stack
     - Em Go: slog (stdlib), zap, zerolog

  OpenTelemetry (OTel) unifica os 3!
`)

	fmt.Println("---------------------------------------------")
	fmt.Println("PONTO CHAVE:")
	fmt.Println("  OpenTelemetry = padrao unico para traces + metricas + logs")
	fmt.Println("  Traces mostram o CAMINHO da requisicao")
	fmt.Println("  Metricas mostram TENDENCIAS (quantos, quanto tempo)")
	fmt.Println("  Logs mostram DETALHES (o que aconteceu)")
	fmt.Println("  trace_id correlaciona tudo!")
}
