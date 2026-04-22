# Resposta Desafio 01: Diagnostico de Cascading Failure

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

| Modo | Requests | Sucesso | Falha | Throughput | Latencia media | Latencia maxima/p99 |
|---|---:|---:|---:|---:|---:|---:|
| Sincrono |  |  |  |  |  |  |
| Assincrono |  |  |  |  |  |  |

Fonte dos dados:

```text

```

## 2. Diagnostico do Fluxo Sincrono

Sintoma principal:

```text

```

Evidencias:

- 
- 
- 

Acoplamento temporal identificado:

```text

```

Risco de cascading failure:

```text

```

## 3. Comparacao Sync vs Async

| Criterio | Sincrono | Assincrono | Interpretacao |
|---|---|---|---|
| Latencia percebida pelo caller |  |  |  |
| Throughput |  |  |  |
| Taxa de erro |  |  |  |
| Consistencia |  |  |  |
| Complexidade operacional |  |  |  |

## 4. Confiabilidade da Comunicacao

Timeout proposto:

```text

```

Retry/backoff/jitter:

```text

```

Idempotencia:

```text

```

DLQ:

```text

```

Metricas necessarias:

- 
- 
- 
- 

## 5. Proposta de Evolucao

```text

```

Primeira mudanca:

```text

```

Trade-offs:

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
