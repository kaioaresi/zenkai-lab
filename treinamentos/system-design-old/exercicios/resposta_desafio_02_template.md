# Resposta Desafio 02: Diagnostico de Inconsistencia

## Contrato de Resposta Guiada

Antes de concluir, garanta que sua resposta tenha:

| Item | Resposta curta |
|---|---|
| Sistema real usado como contexto |  |
| Escala assumida | usuarios: / QPS: / dados:  |
| Restricao dominante | latencia / consistencia / disponibilidade / custo / seguranca / operacao |
| Decisao arquitetural principal |  |
| Alternativa rejeitada |  |
| Trade-off explicito | Estou aceitando [custo] em troca de [beneficio]. |
| Gargalo ou falha provavel |  |
| Metrica que valida a decisao |  |

Resposta sem numeros, decisao e trade-off explicito ainda esta conceitual.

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

## 7. Versao de Entrevista (20-40 segundos)

Fale como se estivesse em entrevista internacional. Precisa conter contexto, escala,
decisao e trade-off.

```text

```
