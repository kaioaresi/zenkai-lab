# Rubrica: Desafio 08

Use esta rubrica para avaliar a resposta em 100 pontos.

## 1. AuthN/AuthZ - 25 pontos

| Pontos | Criterio |
|---:|---|
| 5 | Diferencia autenticacao de autorizacao |
| 5 | Testa token valido/expirado/ausente |
| 5 | Testa role insuficiente |
| 5 | Exige validacao no backend |
| 5 | Evita confiar no frontend |

## 2. Multi-Tenancy - 25 pontos

| Pontos | Criterio |
|---:|---|
| 8 | Identifica vazamento sem tenant_id |
| 6 | Usa tenant_id do token/contexto confiavel |
| 5 | Exige filtro em toda query |
| 3 | Considera logs/auditoria por tenant |
| 3 | Evita tenant_id livre no payload |

## 3. Rate Limit e Secrets - 20 pontos

| Pontos | Criterio |
|---:|---|
| 5 | Compara token bucket |
| 5 | Compara sliding window |
| 5 | Aplica rate limit em fronteira correta |
| 5 | Considera secret management |

## 4. Proposta - 20 pontos

| Pontos | Criterio |
|---:|---|
| 5 | Define policies por role |
| 5 | Define isolamento por tenant |
| 5 | Define auditoria |
| 5 | Explica trade-offs operacionais |

## 5. Reflexao Feynman - 10 pontos

| Pontos | Criterio |
|---:|---|
| 5 | Linguagem simples |
| 3 | Ideia tecnica correta |
| 2 | Ate 5 frases |
