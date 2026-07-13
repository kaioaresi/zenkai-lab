# Resposta Desafio 06: Diagnostico de Cache e Performance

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

| Cenario | Requests | Duracao | Throughput | Latencia media | p99 | DB reads | Hit ratio |
|---|---:|---:|---:|---:|---:|---:|---:|
| Sem cache |  |  |  |  |  |  |  |
| Cache-aside |  |  |  |  |  |  |  |
| Write-through |  |  |  |  |  |  |  |

Fonte dos dados:

```text

```

## 2. Diagnostico

Cache ajudou?

```text

```

Evidencias:

- 
- 
- 

Classificacao:

| Risco | Sim/Nao | Justificativa |
|---|---|---|
| Stale data |  |  |
| Cache avalanche |  |  |
| Cache breakdown |  |  |
| Cache penetration |  |  |
| Eviction excessiva |  |  |

## 3. Estrategia de Cache

Estrategia escolhida:

```text

```

TTL:

```text

```

Evicao:

```text

```

Invalidacao:

```text

```

Metricas e alertas:

- 
- 
- 
- 

## 4. Trade-offs

- 
- 
- 

## 5. Reflexao Feynman

```text

```

## 6. Versao de Entrevista (20-40 segundos)

Fale como se estivesse em entrevista internacional. Precisa conter contexto, escala,
decisao e trade-off.

```text

```
