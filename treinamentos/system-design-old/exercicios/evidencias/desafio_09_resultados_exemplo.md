# Evidencias Exemplo: Desafio 09

## Metricas

```text
http_requests_total{route="/produtos",status="200"} 95
http_requests_total{route="/produtos",status="500"} 5
app_error_total 5
app_latency_p95_seconds 0.132
app_latency_p99_seconds 0.139
app_in_flight_requests 0
```

## Logs Estruturados

```json
{"level":"info","service":"checkout","correlation_id":"req-7f3a","operation":"checkout.start","message":"checkout iniciado"}
{"level":"warn","service":"checkout","correlation_id":"req-7f3a","operation":"payment.capture","duration_ms":120,"retryable":true,"error":"gateway timeout"}
{"level":"error","service":"checkout","correlation_id":"req-7f3a","operation":"checkout.finish","retryable":true,"error":"payment capture pending"}
```

## Trace

```text
trace_id=trace-123
api-gateway      HTTP GET /checkout      duration=12ms
auth-service     validate token          duration=35ms
catalog-service  load cart items         duration=80ms
pricing-service  calculate total         duration=420ms  <-- gargalo
payment-service  authorize payment       duration=110ms
```

## Diagnostico Provavel

```text
O incidente e de latencia no caminho de checkout, com gargalo no pricing-service.
A taxa de erro ainda e baixa, mas p99 e warnings de timeout indicam degradacao antes da falha ampla.
```

## SLI/SLO Inicial

| Item | Definicao |
|---|---|
| SLI disponibilidade | porcentagem de requests 2xx/3xx no checkout |
| SLI latencia | porcentagem de requests do checkout abaixo de 500ms |
| SLO | 99.5% dos checkouts com sucesso e 95% abaixo de 500ms |
| Error budget | 0.5% de falhas no periodo |

## Alertas Recomendados

- p95 checkout > 500ms por 10 minutos
- taxa de 5xx > 1% por 5 minutos
- payment/pricing timeout crescente
- ausencia de logs ou metricas de uma instancia ativa

## Runbook Inicial

1. Confirmar sintoma em p95/p99 e taxa de erro.
2. Filtrar logs por correlation_id de request lenta.
3. Abrir trace e identificar span dominante.
4. Verificar deploy recente ou dependencia do servico gargalo.
5. Mitigar com rollback, feature flag, cache temporario ou degradacao controlada.
