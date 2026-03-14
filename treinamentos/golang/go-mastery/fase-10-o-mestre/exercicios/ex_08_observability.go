// Exercicio 08 — Observabilidade com OpenTelemetry
// Dificuldade: Dificil
//
// OBJETIVO:
// Adicionar tracing e metricas a um HTTP handler usando
// os conceitos do OpenTelemetry.
//
// REQUISITOS:
//
// 1. Implementar Tracer e Span (simulados, sem dependencia externa):
//    - Span: TraceID, SpanID, ParentID, Name, StartTime, EndTime,
//            Attributes (map[string]string), Status
//    - Tracer: StartSpan(ctx, name) (ctx, *Span)
//    - Span.End(): finaliza e imprime span formatado
//    - Span.SetAttribute(key, value): adiciona atributo
//    - Span.SetError(err): marca como erro
//
// 2. Implementar Meter (simulado):
//    - Counter: nome, valor int64
//      * Add(value, labels)
//    - Histogram: nome, valores []float64
//      * Record(value, labels)
//    - Meter.Report(): imprime todas as metricas
//
// 3. Implementar StructuredLogger:
//    - Log(ctx, level, msg, fields): extrai trace_id e span_id do contexto
//    - Formato: [LEVEL] trace=xxx span=yyy | msg | field1=val1
//
// 4. Instrumentar o handler HTTP abaixo:
//    - Span raiz: "HTTP {method} {path}"
//    - Span filho: "validate-request"
//    - Span filho: "process-data" (simular 10-50ms)
//    - Span filho: "store-result" (simular 5-20ms)
//    - Em cada span: adicionar atributos relevantes
//    - Metricas: http_requests_total (counter), http_duration_ms (histogram)
//    - Logs estruturados em cada etapa
//
// 5. No main():
//    - Simular 10 requests
//    - Imprimir metricas agregadas no final
//    - Mostrar correlacao trace_id nos logs
//
// DESAFIO EXTRA:
// - Simular propagacao de contexto entre 2 servicos
// - Adicionar metrica de erro rate
// - Implementar sampling (nem toda request gera trace)

package main

import "fmt"

func main() {
	fmt.Println("Exercicio 08 — Implemente observabilidade!")
	fmt.Println("Veja os comentarios no codigo para requisitos.")
}
