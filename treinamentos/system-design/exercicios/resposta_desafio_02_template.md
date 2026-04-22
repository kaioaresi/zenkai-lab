# Resposta Desafio 02: Diagnostico de Inconsistencia

## 1. Evidencias Coletadas

| Modo | Escritas | Throughput | Latencia media | p99 | Leituras corretas | Leituras stale |
|---|---:|---:|---:|---:|---:|---:|
| Strong |  |  |  |  |  |  |
| Eventual |  |  |  |  |  |  |

Fonte dos dados:

```text

```

## 2. Diagnostico

Sintoma principal:

```text

```

Classificacao:

| Sintoma | Sim/Nao | Evidencia |
|---|---|---|
| Replication lag |  |  |
| Duplicidade por retry |  |  |
| Lost update |  |  |
| Hot partition |  |  |
| Indice ausente |  |  |

Metricas que faltaram:

- 
- 
- 

## 3. Decisao de Consistencia

| Dado/fluxo | Consistencia exigida | Justificativa |
|---|---|---|
| Pagamento/saldo |  |  |
| Status de pedido |  |  |
| Historico/auditoria |  |  |
| Feed/listagem |  |  |

## 4. Proposta de Correcao

Idempotency key:

```text

```

Versionamento/optimistic locking:

```text

```

Reconciliacao:

```text

```

Partition key e indices:

```text

```

## 5. Trade-offs

- 
- 
- 

## 6. Reflexao Feynman

```text

```
