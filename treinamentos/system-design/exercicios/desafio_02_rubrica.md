# Rubrica: Desafio 02

Use esta rubrica para avaliar a resposta em 100 pontos.

## Gate Obrigatorio

Antes de pontuar, aplique estes limites:

- Sem contexto de sistema real: nota maxima 70.
- Sem numeros ou estimativas: nota maxima 75.
- Sem decisao arquitetural clara: nota maxima 65.
- Sem trade-off no formato `Estou aceitando [custo] em troca de [beneficio]`: nota maxima 80.
- Apenas lista de ferramentas sem justificar problema, escala e restricao: nota maxima 60.
- Sem versao de entrevista de 20-40 segundos: nota maxima 90.

## 1. Evidencias e Comparacao - 25 pontos

| Pontos | Criterio |
|---:|---|
| 6 | Compara latencia de escrita |
| 5 | Compara throughput |
| 5 | Mede ou usa taxa de stale reads |
| 5 | Explica read-after-write |
| 4 | Cita metricas que faltaram |

## 2. Diagnostico de Consistencia - 25 pontos

| Pontos | Criterio |
|---:|---|
| 6 | Diferencia replication lag de duplicidade |
| 5 | Identifica necessidade de idempotencia |
| 5 | Cita lost update/versionamento quando relevante |
| 5 | Classifica forte vs eventual por fluxo |
| 4 | Evita exigir consistencia forte para tudo |

## 3. Proposta Tecnica - 30 pontos

| Pontos | Criterio |
|---:|---|
| 6 | Propoe idempotency key |
| 6 | Propoe optimistic locking/versionamento |
| 6 | Propoe reconciliacao |
| 6 | Considera partition key/hot partition |
| 6 | Considera indices/access patterns |

## 4. Trade-offs - 10 pontos

| Pontos | Criterio |
|---:|---|
| 5 | Explica latencia vs consistencia |
| 5 | Explica complexidade operacional |

## 5. Reflexao Feynman - 10 pontos

| Pontos | Criterio |
|---:|---|
| 5 | Linguagem simples |
| 3 | Ideia tecnica correta |
| 2 | Ate 5 frases |
