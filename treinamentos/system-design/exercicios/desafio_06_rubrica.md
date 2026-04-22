# Rubrica: Desafio 06

Use esta rubrica para avaliar a resposta em 100 pontos.

## 1. Evidencias de Performance - 25 pontos

| Pontos | Criterio |
|---:|---|
| 5 | Compara sem cache vs com cache |
| 5 | Usa p99, nao apenas media |
| 5 | Mede DB reads |
| 5 | Mede hit ratio |
| 5 | Explica evolucao cold/warm cache |

## 2. Diagnostico - 25 pontos

| Pontos | Criterio |
|---:|---|
| 6 | Identifica se workload tem localidade |
| 5 | Explica se cache ajudou e por que |
| 4 | Analisa stale data |
| 4 | Analisa eviction/capacidade |
| 3 | Cita avalanche/breakdown/penetration |
| 3 | Evita cache como resposta generica |

## 3. Estrategia - 30 pontos

| Pontos | Criterio |
|---:|---|
| 6 | Escolhe estrategia coerente |
| 6 | Define TTL |
| 5 | Define politica de evicao |
| 5 | Define invalidacao |
| 4 | Define metricas |
| 4 | Define alertas |

## 4. Trade-offs - 10 pontos

| Pontos | Criterio |
|---:|---|
| 5 | Explica custo de memoria/operacao |
| 5 | Explica custo de consistencia/fallback |

## 5. Reflexao Feynman - 10 pontos

| Pontos | Criterio |
|---:|---|
| 5 | Linguagem simples |
| 3 | Ideia tecnica correta |
| 2 | Ate 5 frases |
