# Resposta Desafio 07: Diagnostico de Latencia Global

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

| Edge | Hits | Misses | Total | Hit ratio | Latencia HIT | Latencia MISS |
|---|---:|---:|---:|---:|---:|---:|
|  |  |  |  |  |  |  |

Origem:

```text

```

## 2. Diagnostico

Sintoma principal:

```text

```

Evidencias:

- 
- 
- 

## 3. Classificacao de Conteudo

| Rota/conteudo | Pode cachear? | TTL | Controle |
|---|---|---|---|
| Asset estatico |  |  |  |
| Pagina semi-estatica |  |  |  |
| API de preco |  |  |  |
| Dados de usuario |  |  |  |

## 4. Proposta

Cache-Control:

```text

```

Invalidacao:

```text

```

Protecao da origem:

```text

```

Quando multi-regiao entra:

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
