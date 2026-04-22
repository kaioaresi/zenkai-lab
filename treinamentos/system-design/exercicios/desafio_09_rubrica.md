# Rubrica: Desafio 09

Use esta rubrica para avaliar a resposta em 100 pontos.

## Gate Obrigatorio

Antes de pontuar, aplique estes limites:

- Sem contexto de sistema real: nota maxima 70.
- Sem numeros ou estimativas: nota maxima 75.
- Sem decisao arquitetural clara: nota maxima 65.
- Sem trade-off no formato `Estou aceitando [custo] em troca de [beneficio]`: nota maxima 80.
- Apenas lista de ferramentas sem justificar problema, escala e restricao: nota maxima 60.
- Sem versao de entrevista de 20-40 segundos: nota maxima 90.

## 1. Sinais - 25 pontos

| Pontos | Criterio |
|---:|---|
| 6 | Usa metricas de latencia/erro |
| 5 | Usa logs estruturados/correlation_id |
| 5 | Usa tracing para achar gargalo |
| 5 | Diferencia media de p95/p99 |
| 4 | Considera sintoma do usuario |

## 2. Diagnostico - 25 pontos

| Pontos | Criterio |
|---:|---|
| 7 | Identifica servico/span gargalo |
| 5 | Explica degradacao antes de erro |
| 5 | Cita lacunas de observabilidade |
| 4 | Evita diagnostico vago |
| 4 | Relaciona sinais entre si |

## 3. SLI/SLO e Alertas - 25 pontos

| Pontos | Criterio |
|---:|---|
| 5 | Define SLI de disponibilidade |
| 5 | Define SLI de latencia |
| 5 | Define SLO inicial |
| 5 | Explica error budget |
| 5 | Define alertas acionaveis |

## 4. Runbook - 15 pontos

| Pontos | Criterio |
|---:|---|
| 5 | Passos objetivos |
| 5 | Separa dashboard de alerta |
| 5 | Inclui mitigacao inicial |

## 5. Reflexao Feynman - 10 pontos

| Pontos | Criterio |
|---:|---|
| 5 | Linguagem simples |
| 3 | Ideia tecnica correta |
| 2 | Ate 5 frases |
