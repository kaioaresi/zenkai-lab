# Módulo 5 — Dashboards de produção (15 min)

| Método | O que mede | Uso |
|---|---|---|
| Four Golden Signals | latência, tráfego, erros, saturação | experiência do usuário/serviço |
| RED | request rate, errors, duration | APIs orientadas a request |
| USE | utilization, saturation, errors | recursos: CPU, disco, pool, fila |

| Domínio | Métricas que importam / por que | Limiar inicial |
|---|---|---|
| API | RPS, 5xx, p95/p99, inflight | 5xx > 2% por 10 min; p95 acima do orçamento SLO |
| Infra/K8s | throttling CPU, memory working set, restart, OOMKilled, pending | impacto/saturação sustentada, não CPU isolada |
| Database | p95 query, pool, locks, lag | pool esgotado ou SQL viola orçamento |
| Cache | hit ratio, eviction, latência | queda de hit ratio com backend mais lento |
| Queue | depth, idade, throughput, DLQ, consumers | idade/lag acima do SLA |
| Negócio | pedidos aprovados, falhas por método, receita | mudança anormal versus baseline, com owner produto |

> **Escopo honesto:** este lab entrega métricas HTTP/checkout, logs e traces. OOMKilled, working set, CPU, database, cache e fila são mapa de produção; precisam de fontes adicionais, não instaladas pela restrição de stack. Use `kubectl get events`, status de Pods e `kubectl top` (quando disponível) como evidência complementar.

```promql
# taxa de erro HTTP em cinco minutos
sum(rate(http_server_requests_total{status=~"5.."}[5m])) / sum(rate(http_server_requests_total[5m]))

# p95 por rota; histogram permite agregar entre réplicas
histogram_quantile(0.95, sum by (le, route) (rate(http_server_request_duration_seconds_bucket[5m])))
```

Todo painel precisa de unidade, período, owner, visão de serviço e drill-down. Todo alerta precisa de sintoma, janela (`for`), severidade, runbook e ação. Anti-padrões: média como latência de usuário, alerta por pod, alertar CPU em vez de erro/latência, e dashboard sem objetivo/SLO.
