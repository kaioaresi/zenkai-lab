# Rubrica: Desafio 05

Use esta rubrica para avaliar a resposta em 100 pontos.

## Gate Obrigatorio

Antes de pontuar, aplique estes limites:

- Sem contexto de sistema real: nota maxima 70.
- Sem numeros ou estimativas: nota maxima 75.
- Sem decisao arquitetural clara: nota maxima 65.
- Sem trade-off no formato `Estou aceitando [custo] em troca de [beneficio]`: nota maxima 80.
- Apenas lista de ferramentas sem justificar problema, escala e restricao: nota maxima 60.
- Sem versao de entrevista de 20-40 segundos: nota maxima 90.

## 1. Requisitos e Premissas - 25 pontos

| Pontos | Criterio |
|---:|---|
| 5 | Declara requisito funcional |
| 5 | Declara requisitos nao-funcionais |
| 5 | Faz estimativa de QPS/storage |
| 5 | Define tolerancia a stale data |
| 5 | Considera RTO/RPO ou impacto de indisponibilidade |

## 2. Trade-off CP/AP - 25 pontos

| Pontos | Criterio |
|---:|---|
| 7 | Explica comportamento CP durante partition |
| 7 | Explica comportamento AP durante partition |
| 5 | Relaciona decisao ao impacto de negocio |
| 3 | Diferencia CAP de operacao normal/PACELC |
| 3 | Evita resposta absoluta |

## 3. Alternativas e Decisao - 30 pontos

| Pontos | Criterio |
|---:|---|
| 8 | Compara pelo menos 3 alternativas |
| 6 | Declara decisao clara |
| 6 | Explica trade-off aceito |
| 5 | Explica o que nao fazer agora |
| 5 | Considera maturidade operacional do time |

## 4. Clareza de Design Review - 10 pontos

| Pontos | Criterio |
|---:|---|
| 5 | Argumentacao estruturada |
| 5 | Evita escolher tecnologia antes do problema |

## 5. Reflexao Feynman - 10 pontos

| Pontos | Criterio |
|---:|---|
| 5 | Linguagem simples |
| 3 | Ideia tecnica correta |
| 2 | Ate 5 frases |
