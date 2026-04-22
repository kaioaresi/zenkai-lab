# Rubrica: Desafio 01

Use esta rubrica para avaliar a resposta em 100 pontos.

## 1. Diagnostico do Fluxo Sincrono - 25 pontos

| Pontos | Criterio |
|---:|---|
| 6 | Identifica acoplamento temporal no request |
| 6 | Usa evidencias de latencia, erro ou throughput |
| 5 | Explica risco de cascading failure |
| 4 | Diferencia dependencia lenta de falta generica de escala |
| 4 | Cita metricas ausentes para confirmar melhor |

## 2. Comparacao Sync vs Async - 20 pontos

| Pontos | Criterio |
|---:|---|
| 5 | Compara throughput |
| 5 | Compara latencia percebida pelo caller |
| 4 | Compara taxa de erro |
| 3 | Explica consistencia eventual no async |
| 3 | Explica nova complexidade operacional |

## 3. Confiabilidade - 25 pontos

| Pontos | Criterio |
|---:|---|
| 5 | Define timeout claro |
| 5 | Define retry com limite, backoff e jitter |
| 5 | Exige idempotencia no consumer |
| 5 | Usa DLQ para falha persistente |
| 5 | Define metricas de fila, erro, latencia e retry |

## 4. Arquitetura e Trade-offs - 20 pontos

| Pontos | Criterio |
|---:|---|
| 5 | Remove trabalho lento do request |
| 4 | Mantem proposta simples, sem Kafka desnecessario |
| 4 | Inclui observabilidade operacional |
| 4 | Explica custo de consistencia eventual |
| 3 | Evita resposta vaga como "usar microservicos" |

## 5. Reflexao Feynman - 10 pontos

| Pontos | Criterio |
|---:|---|
| 5 | Linguagem simples |
| 3 | Ideia tecnica correta |
| 2 | Ate 5 frases |
