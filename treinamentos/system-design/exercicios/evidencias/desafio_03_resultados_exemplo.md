# Evidencias Exemplo: Desafio 03

## Resultado dos Cenarios

| Cenario | Requests | Sucesso | Falha | Disponibilidade | Eventos de failover |
|---|---:|---:|---:|---:|---:|
| Servidor unico | 60 | 30 | 30 | 50.0% | 1 |
| 3 servidores com failover | 90 | 88 | 2 | 97.8% | 2 |
| 3 servidores com failover + recovery | 60 | 60 | 0 | 100.0% | 1 |

## Leitura

No servidor unico, uma falha vira downtime total. Com tres servidores e health check, o balanceador
remove instancias ruins e continua roteando para as saudaveis. Com recovery, a instancia volta ao
pool e a capacidade e recuperada.

## Diagnostico Provavel

```text
Redundancia so melhora disponibilidade quando existe deteccao de falha e failover automatico.
Health check que mede apenas processo pode deixar uma instancia quebrada recebendo trafego.
```

## Riscos Restantes

- todas as replicas podem depender do mesmo banco
- health check pode nao validar readiness real
- failover pode demorar conforme intervalo e thresholds
- estado local pode gerar RPO indefinido
- recovery manual aumenta RTO

## Metricas Que Faltaram

- `healthy_instances`
- `load_balancer_5xx_total`
- `failover_events_total`
- `health_check_duration_seconds`
- `readiness_failures_total`
- `dependency_health_status`
- `rto_seconds` medido em game day

## Protecao Recomendada

- `/healthz`: processo vivo
- `/readyz`: valida banco, fila e dependencias essenciais
- remover instancia do pool quando readiness falhar
- circuit breaker para dependencia lenta
- bulkhead para isolar pools criticos
- alerta quando instancias saudaveis ficarem abaixo do minimo
- runbook com passos de failover e rollback
