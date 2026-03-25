# Exercício 01 — Definir SLOs para E-commerce

**Dificuldade:** Médio
**Tempo estimado:** 45 minutos

---

## Contexto

Você é SRE responsável por um serviço de e-commerce com os seguintes endpoints:

| Endpoint | Descrição | Volume | Criticidade |
|----------|-----------|--------|-------------|
| `POST /checkout` | Finaliza uma compra | 500 req/min | Máxima (revenue direto) |
| `GET /catalog` | Lista produtos com filtros | 5.000 req/min | Alta (impacto em conversão) |
| `GET /health` | Health check interno | 200 req/min | Baixa (não vê usuário) |

O serviço processa R$ 50.000/hora em horário de pico.

---

## Requisitos

### Parte 1 — Definir SLIs

Para cada endpoint (exceto `/health`), defina:
1. **Tipo de SLI** (disponibilidade, latência ou ambos)
2. **Métrica PromQL** que implementa o SLI
3. **Justificativa** de por que essa métrica representa a experiência do usuário

### Parte 2 — Definir SLOs

Para cada SLI definido:
1. **Target** (ex: 99.9%)
2. **Janela de avaliação** (ex: 28 dias rolling)
3. **Justificativa** para o nível escolhido (por que 99.9% e não 99.99% ou 99.5%?)

### Parte 3 — Calcular Error Budgets

Para cada SLO, calcule:
1. Error budget em percentual
2. Error budget em minutos por período (use 30 dias = 43.200 minutos)
3. O que isso significa operacionalmente (ex: quantos deploys ruins você pode ter antes de violar o SLO, assumindo que cada deploy ruim causa 5 minutos de degradação)

### Parte 4 — Error Budget Policy

Escreva uma política de 3 parágrafos definindo:
- O que acontece quando o budget está > 50% restante
- O que acontece quando o budget está < 20% restante
- O que acontece quando o budget está esgotado

---

## Template de Resposta

```markdown
## /checkout

### SLI de Disponibilidade
- Métrica: [sua definição]
- PromQL:
  ```promql
  [sua query]
  ```
- Justificativa: [por que essa métrica]

### SLI de Latência
- Métrica: [sua definição]
- PromQL:
  ```promql
  [sua query]
  ```
- Threshold: [ex: requests com latência < Xms]
- Justificativa: [por que esse threshold]

### SLO de Disponibilidade
- Target: X.XX%
- Janela: 28 dias rolling
- Error budget: X.XX% = XXX minutos/mês
- Justificativa: [por que esse nível]

### SLO de Latência
- Target: XX.X% das requests abaixo de XXXms
- Janela: 28 dias rolling
- Error budget: X.XX% = XXX minutos/mês
- Justificativa: [por que esse threshold e nível]

## /catalog
[mesma estrutura]

## Error Budget Policy
[seus 3 parágrafos]
```

---

## Critérios de Avaliação

| Critério | Pontos |
|----------|--------|
| SLIs medem experiência do usuário (não CPU/memória) | 20 |
| SLOs diferentes para `/checkout` vs `/catalog` com justificativa | 20 |
| Cálculo correto de error budget em minutos | 20 |
| Policy com ações concretas e mensuráveis (não genéricas) | 20 |
| PromQL sintaticamente correto | 20 |

**Total: 100 pontos. Mínimo para aprovação: 80.**

---

## Dica

Antes de definir o SLO, responda: "O usuário percebe a diferença entre 99.9% e 99.99%?" Para `/checkout`, 1 falha em 10.000 pode significar uma compra perdida. Para `/catalog`, pode ser tolerável retentar. Isso deve guiar o nível de exigência.
