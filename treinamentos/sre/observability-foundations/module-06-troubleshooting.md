# Módulo 6 — Troubleshooting (10 min)

| Cenário | Métrica → trace → log | Ação inicial |
|---|---|---|
| API lenta | p95 sobe → trace lento tem `payment.authorize` dominante → log confirma timeout | Mitigue dependência; compare método/região; não aumente timeout cegamente. |
| 500s | erro rate sobe → Loki filtra status 500 → trace mostra span Error | Rollback/correção; meça classe de erro, não mensagem como label. |
| Memory leak / OOMKilled | working set e restarts sobem → log anterior ao restart → endpoint alocador | Heap profile fora do lab; corrija retenção e requests/limits. |
| CPU spike | CPU + latência → RPS/inflight → trace mostra endpoint caro | Separe carga legítima de loop; escale após achar gargalo. |
| Database lento | p95 API → span SQL domina → pool timeout em log → USE confirma | Otimize query/índice ou limite concorrência. |
| Pod restart | restart metric → evento/log anterior → trace da falha | Diferencie OOM, probe, crash e configuração. |

Fluxo mental: **sintoma (métrica) → exemplo representativo (trace) → evidência detalhada (log) → hipótese → mitigação → prevenção**. Não comece por milhões de linhas de log; o trace reduz o espaço de busca.

Prática: execute `scenario=slow`, copie `trace_id` de Loki e abra Tempo pelo link derivado. Explique qual span consome o orçamento e qual métrica detectaria o incidente antes do cliente reclamar.
