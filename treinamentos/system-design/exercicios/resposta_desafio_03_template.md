# Resposta Desafio 03: Diagnostico de Falha Parcial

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

| Cenario | Requests | Sucesso | Falha | Disponibilidade | Eventos de failover |
|---|---:|---:|---:|---:|---:|
| Servidor unico |  |  |  |  |  |
| Redundancia + failover |  |  |  |  |  |
| Failover + recovery |  |  |  |  |  |

Fonte dos dados:

```text

```

## 2. Diagnostico de Falha Parcial

Sintoma principal:

```text

```

Liveness:

```text

```

Readiness:

```text

```

SPOFs restantes:

- 
- 
- 

Blast radius:

```text

```

## 3. RTO/RPO

| Modelo | RTO estimado | RPO estimado | Justificativa |
|---|---|---|---|
| Servidor unico |  |  |  |
| Failover automatico |  |  |  |
| Banco local |  |  |  |
| Banco replicado |  |  |  |

## 4. Proposta de Protecao

Health checks:

```text

```

Failover:

```text

```

Circuit breaker/bulkhead:

```text

```

Metricas e alertas:

- 
- 
- 
- 

Runbook inicial:

1. 
2. 
3. 

## 5. Reflexao Feynman

```text

```

## 6. Versao de Entrevista (20-40 segundos)

Fale como se estivesse em entrevista internacional. Precisa conter contexto, escala,
decisao e trade-off.

```text

```
