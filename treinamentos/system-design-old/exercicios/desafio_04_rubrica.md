# Rubrica: Desafio 04

Use esta rubrica para avaliar a resposta em 100 pontos.

## Gate Obrigatorio

Antes de pontuar, aplique estes limites:

- Sem contexto de sistema real: nota maxima 70.
- Sem numeros ou estimativas: nota maxima 75.
- Sem decisao arquitetural clara: nota maxima 65.
- Sem trade-off no formato `Estou aceitando [custo] em troca de [beneficio]`: nota maxima 80.
- Apenas lista de ferramentas sem justificar problema, escala e restricao: nota maxima 60.
- Sem versao de entrevista de 20-40 segundos: nota maxima 90.

## 1. Evidencias de Escala - 25 pontos

| Pontos | Criterio |
|---:|---|
| 6 | Compara throughput single vs scaled |
| 6 | Usa p95/p99, nao apenas media |
| 5 | Analisa distribuicao por instancia |
| 4 | Observa CPU/memoria dos containers |
| 4 | Cita limites dos dados coletados |

## 2. Diagnostico - 25 pontos

| Pontos | Criterio |
|---:|---|
| 6 | Classifica se o gargalo e CPU-bound |
| 5 | Explica por que o ganho nao e perfeito |
| 5 | Verifica se a app e stateless |
| 5 | Identifica dependencia compartilhada potencial |
| 4 | Evita "colocar Kubernetes" como diagnostico |

## 3. Proposta Tecnica - 30 pontos

| Pontos | Criterio |
|---:|---|
| 6 | Mantem app stateless |
| 5 | Inclui health checks |
| 5 | Define metrica de autoscaling coerente |
| 5 | Inclui capacity planning |
| 5 | Externaliza estado quando necessario |
| 4 | Explica quando ECS/Kubernetes faria sentido |

## 4. Trade-offs - 10 pontos

| Pontos | Criterio |
|---:|---|
| 5 | Explica custo de mais replicas/LB |
| 5 | Explica necessidade de observabilidade por instancia |

## 5. Reflexao Feynman - 10 pontos

| Pontos | Criterio |
|---:|---|
| 5 | Linguagem simples |
| 3 | Ideia tecnica correta |
| 2 | Ate 5 frases |
