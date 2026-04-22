# Rubrica: Desafio 03

Use esta rubrica para avaliar a resposta em 100 pontos.

## Gate Obrigatorio

Antes de pontuar, aplique estes limites:

- Sem contexto de sistema real: nota maxima 70.
- Sem numeros ou estimativas: nota maxima 75.
- Sem decisao arquitetural clara: nota maxima 65.
- Sem trade-off no formato `Estou aceitando [custo] em troca de [beneficio]`: nota maxima 80.
- Apenas lista de ferramentas sem justificar problema, escala e restricao: nota maxima 60.
- Sem versao de entrevista de 20-40 segundos: nota maxima 90.

## 1. Comparacao dos Cenarios - 25 pontos

| Pontos | Criterio |
|---:|---|
| 6 | Compara servidor unico vs redundancia |
| 6 | Usa disponibilidade ou sucesso/falha como evidencia |
| 5 | Explica failover e recovery |
| 4 | Identifica capacidade reduzida durante falha |
| 4 | Cita limites dos dados coletados |

## 2. Falha Parcial e Health Checks - 25 pontos

| Pontos | Criterio |
|---:|---|
| 7 | Diferencia liveness de readiness |
| 6 | Explica processo vivo vs servico pronto |
| 5 | Identifica SPOF compartilhado |
| 4 | Analisa blast radius |
| 3 | Evita confiar apenas em "tem replicas" |

## 3. RTO/RPO - 20 pontos

| Pontos | Criterio |
|---:|---|
| 5 | Estima RTO do servidor unico |
| 5 | Estima RTO com failover automatico |
| 5 | Estima RPO com estado local |
| 5 | Estima RPO com banco replicado |

## 4. Protecao Operacional - 20 pontos

| Pontos | Criterio |
|---:|---|
| 5 | Propoe health checks corretos |
| 4 | Propoe remocao automatica do pool |
| 4 | Propoe circuit breaker/bulkhead quando aplicavel |
| 4 | Define metricas e alertas acionaveis |
| 3 | Inclui runbook inicial |

## 5. Reflexao Feynman - 10 pontos

| Pontos | Criterio |
|---:|---|
| 5 | Linguagem simples |
| 3 | Ideia tecnica correta |
| 2 | Ate 5 frases |
