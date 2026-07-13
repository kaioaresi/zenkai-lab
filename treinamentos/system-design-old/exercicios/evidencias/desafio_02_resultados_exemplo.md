# Evidencias Exemplo: Desafio 02

## Resultado Comparativo

| Modo | Escritas | Throughput | Latencia media | p99 | Leituras corretas | Leituras stale | Taxa stale |
|---|---:|---:|---:|---:|---:|---:|---:|
| Strong | 200 | 38 writes/s | 26ms | 55ms | 50/50 | 0/50 | 0.0% |
| Eventual | 200 | 310 writes/s | 3ms | 9ms | 34/50 | 16/50 | 32.0% |

## Leitura

Strong consistency tem escrita mais lenta porque espera replicacao/coordenacao antes de confirmar.
Eventual consistency confirma rapido, mas uma leitura logo apos a escrita pode cair em replica
atrasada e retornar valor antigo.

## Diagnostico Provavel

```text
O sistema eventual tem replication lag observavel em read-after-write.
Isso nao significa que eventual consistency seja errada; significa que nao serve para todos os fluxos.
```

## Classificacao Recomendada

| Fluxo | Consistencia | Motivo |
|---|---|---|
| Captura de pagamento | Forte/idempotente | evita dupla cobranca e saldo incorreto |
| Status visual do pedido | Eventual com reconciliacao | pode atrasar poucos segundos |
| Historico/auditoria | Append-only forte no write path | precisa rastreabilidade |
| Listagem/feed | Eventual | leitura stale e aceitavel por curto periodo |

## Mecanismos Recomendados

- idempotency key para comandos de escrita com retry
- versao do registro para evitar lost update
- reconciliacao periodica para corrigir divergencias
- partition key com alta cardinalidade
- indices baseados nos access patterns reais

## Metricas Que Faltaram

- `replication_lag_seconds`
- `stale_read_total`
- `idempotency_duplicate_total`
- `optimistic_lock_conflict_total`
- `partition_hot_key_total`
- `query_duration_seconds` por access pattern
