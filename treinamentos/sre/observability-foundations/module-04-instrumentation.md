# Módulo 4 — Instrumentar uma aplicação (20 min)

Leia [`lab/app/main.go`](lab/app/main.go). O exemplo deliberadamente mostra as quatro partes da instrumentação:

- **Métricas:** `checkout_orders_total` é métrica de negócio; counter HTTP, histogram de duração e gauge de inflight descrevem serviço. Prometheus coleta `/metrics`.
- **Logs:** JSON vai a stdout e arquivo compartilhado. Inclui rota, status, `request_id`, `trace_id`, `span_id` e duração.
- **Traces:** SDK OpenTelemetry cria raiz `checkout.request`, filho `payment.authorize` e exporta OTLP/gRPC ao Alloy.
- **Operação:** `/healthz` é liveness, `/readyz` é readiness. Health não mede a experiência real do usuário.

O middleware aceita `X-Request-ID` ou gera um e o devolve no header de resposta. `request_id` identifica a borda e suporte; `trace_id` une serviços e spans. A app extrai `traceparent` W3C recebido antes de iniciar o span. Não são substitutos.

O span de entrada é `Server`, o de pagamento simulado é `Client`; método, rota, status HTTP e status de erro tornam buscas confiáveis. A extensão com segunda API demonstra injeção de `traceparent`; não é requisito do núcleo de duas horas.

**Exercício:** adicione `payment.method` com valores finitos `card` e `pix` ao span. Gere cinco chamadas e encontre o atributo em Tempo. Não use CPF, e-mail, token ou `order.id`: PII ou cardinalidade alta.

Boas práticas: use nomes semânticos, atributos com tipo consistente, valores de enum finitos, erros como status/exception no span e propagação W3C nas chamadas HTTP/gRPC. Instrumente primeiro fronteiras (entrada HTTP, DB, fila e dependência externa), depois métricas de negócio.
