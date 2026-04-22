# Evidencias Exemplo: Desafio 01

## Contexto

```text
Fluxo sincrono: request fica bloqueado ate a pizza ficar pronta.
Fluxo assincrono: request aceita pedido rapido e workers processam em segundo plano.
```

## Resultado Comparativo

| Modo | Requests | Sucesso | Falha | Taxa de erro | Throughput | Latencia media | Latencia maxima/p99 |
|---|---:|---:|---:|---:|---:|---:|---:|
| Sincrono | 250 | 82 | 168 | 67.2% | 2.5 req/s | 8900ms | 10000ms |
| Assincrono | 250 | 250 | 0 | 0.0% | 480 req/s | 18ms | 45ms |

## Leitura

No modo sincrono, o caller fica preso aguardando o processamento lento. Quando muitos clientes
chegam juntos, os requests acumulam ate bater timeout. Se o cliente ou outro servico fizer retry
imediato, a carga aumenta no momento em que o sistema ja esta saturado.

No modo assincrono, o endpoint responde rapido porque apenas valida e enfileira o pedido. O custo
e que o pedido passa por consistencia eventual: "aceito" nao significa "finalizado".

## Diagnostico Provavel

```text
Gargalo principal: acoplamento temporal por comunicacao sincrona no caminho critico.
```

## Metricas Que Faltaram

- `http_request_duration_seconds` por endpoint
- `dependency_duration_seconds`
- `queue_depth`
- `worker_processing_duration_seconds`
- `retry_total`
- `dlq_messages_total`
- `idempotency_conflict_total`

## Evolucao Recomendada

```text
Cliente
  |
  v
[API Pedidos]
  |
  +--> valida e grava pedido como ACEITO
  |
  v
[Fila de Pedidos]
  |
  v
[Workers idempotentes]
  |
  v
[Atualiza status / notifica]
```

Controles minimos:

- timeout curto no caller
- retry limitado com exponential backoff e jitter
- idempotency key por pedido
- DLQ para mensagens com falha persistente
- dashboard de latencia, erro, fila e retries
