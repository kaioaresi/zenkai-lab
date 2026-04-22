# Rubrica: Desafio 07

Use esta rubrica para avaliar a resposta em 100 pontos.

## 1. Evidencias de CDN - 25 pontos

| Pontos | Criterio |
|---:|---|
| 5 | Calcula hit ratio |
| 5 | Compara HIT vs MISS |
| 5 | Mede reducao de carga na origem |
| 5 | Analisa TTL/invalidacao |
| 5 | Observa diferenca por edge/regiao |

## 2. Classificacao de Conteudo - 25 pontos

| Pontos | Criterio |
|---:|---|
| 6 | Classifica assets estaticos |
| 5 | Classifica conteudo semi-estatico |
| 5 | Protege dados personalizados |
| 5 | Usa Cache-Control/Vary corretamente |
| 4 | Evita cache privado indevido |

## 3. Proposta Tecnica - 30 pontos

| Pontos | Criterio |
|---:|---|
| 6 | Define TTL coerente |
| 6 | Define invalidacao |
| 5 | Considera stale-while-revalidate/stale-if-error |
| 5 | Considera rate limit no edge |
| 4 | Explica quando CDN basta |
| 4 | Explica quando multi-regiao entra |

## 4. Trade-offs - 10 pontos

| Pontos | Criterio |
|---:|---|
| 5 | Explica performance vs freshness |
| 5 | Explica custo/complexidade de distribuicao |

## 5. Reflexao Feynman - 10 pontos

| Pontos | Criterio |
|---:|---|
| 5 | Linguagem simples |
| 3 | Ideia tecnica correta |
| 2 | Ate 5 frases |
