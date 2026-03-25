# Fase 01 — Fundação: SLI / SLO / Error Budget

> **Pergunta Gatilho:** "Como você sabe se seu sistema é confiável o suficiente — e confiável para quem?"

## Analogia Feynman

SLI é o termômetro: mede o que está acontecendo agora (ex: 98.7% das requisições respondendo com sucesso).

SLO é a temperatura alvo: o que você prometeu manter (ex: ≥ 99.5% de sucesso em 28 dias).

Error Budget é o quanto você pode errar antes de precisar ir ao pronto-socorro: a diferença entre 100% e o SLO. Com SLO de 99.5%, seu budget é 0.5% — o equivalente a 3h36min de falha por mês. Cada falha consome esse budget. Quando acaba, nenhum novo risco é aceitável.

## Conceitos Fundamentais

### SLI — Service Level Indicator

Um SLI é uma métrica quantitativa que representa a qualidade do serviço do ponto de vista do usuário.

**Formato canônico:** proporção de eventos "bons" sobre total de eventos.

```
SLI = eventos_bons / total_eventos
```

**Exemplos concretos:**

| Tipo de SLI | O que medir | Evento "bom" |
|-------------|------------|--------------|
| Disponibilidade | Requisições HTTP | Status 2xx ou 3xx |
| Latência | Tempo de resposta | Response time < 200ms |
| Qualidade | Resultados de busca | Resultado sem erro de dados |
| Frescor | Pipeline de dados | Dados com menos de 1h de atraso |

**PromQL para SLI de disponibilidade:**
```promql
sum(rate(http_requests_total{status=~"2..",job="api"}[5m]))
/
sum(rate(http_requests_total{job="api"}[5m]))
```

**PromQL para SLI de latência (% de requests < 200ms):**
```promql
sum(rate(http_request_duration_seconds_bucket{le="0.2",job="api"}[5m]))
/
sum(rate(http_request_duration_seconds_count{job="api"}[5m]))
```

### SLO — Service Level Objective

Um SLO é o target de confiabilidade medido pelo SLI ao longo de uma janela de tempo.

```
SLO: SLI de disponibilidade ≥ 99.5% no rolling window de 28 dias
```

**Anatomia de um SLO bem definido:**
- **Métrica:** qual SLI (disponibilidade, latência, etc.)
- **Target:** o número (ex: 99.5%)
- **Janela:** período de avaliação (ex: 28 dias rolling)

**Regra de ouro:** SLO abaixo de 100% é intencional. Um SLO de 100% é mentira ou imobilismo — você nunca pode fazer deploy.

### Error Budget

```
Error Budget = 1 - SLO
```

Para SLO de 99.5%:
```
Error Budget = 0.5% = 0.005

Em minutos por mês (30 dias × 24h × 60min = 43.200 min):
43.200 × 0.005 = 216 minutos = 3h36min
```

**Error budget como ferramenta de decisão:**

| Situação | Decisão |
|----------|---------|
| Budget > 50% restante | Deploy liberado, features novas OK |
| Budget 10-50% restante | Aumentar cobertura de testes antes de novos deploys |
| Budget < 10% restante | Freeze de features; foco em confiabilidade |
| Budget esgotado | Nenhum deploy de feature até próximo período |

### Error Budget Burn Rate

Burn rate mede a velocidade de consumo do budget em relação ao ritmo sustentável.

```
Burn Rate = 1 = consumindo exatamente na taxa que permite cumprir o SLO
Burn Rate = 2 = consumindo 2x mais rápido que o sustentável
Burn Rate = 14.4 = em 1 hora, você consumiu o que deveria consumir em 14.4 horas
```

**Por que alertar em burn rate, não em SLI instantâneo:**
- SLI pontual tem muito ruído
- Burn rate detecta tendências antes que o SLO seja violado
- Permite tempo de reação

**Multi-burn-rate alerting (do SRE Workbook Ch.5):**

| Tipo | Janela longa | Janela curta | Burn rate | Severidade |
|------|-------------|-------------|-----------|-----------|
| Fast burn | 1h | 5min | 14.4x | page (acorda alguém) |
| Slow burn | 6h | 30min | 6x | ticket (ação no dia útil) |

## Labs

| # | Lab | Arquivo | Conceito |
|---|-----|---------|----------|
| 01 | Setup do Ambiente | [lab_01_ambiente.md](labs/lab_01_ambiente.md) | Docker Compose, Prometheus, Grafana |
| 02 | SLI com PromQL | [lab_02_sli_promql.md](labs/lab_02_sli_promql.md) | Queries de disponibilidade e latência |
| 03 | Error Budget Alert | [lab_03_error_budget_alert.md](labs/lab_03_error_budget_alert.md) | Multi-burn-rate alerting |

## Exercícios

| # | Exercício | Arquivo | Dificuldade |
|---|-----------|---------|-------------|
| 01 | Definir SLOs para E-commerce | [ex_01_definir_slo.md](exercicios/ex_01_definir_slo.md) | Médio |
| 02 | Debug Alert Quebrado | [ex_02_multi_burn_rate.md](exercicios/ex_02_multi_burn_rate.md) | Médio |
| 03 | **Projeto: SLO Completo para API REST** | [ex_03_projeto_fase.md](exercicios/ex_03_projeto_fase.md) | Desafio |

## Critérios de Conclusão

- [ ] Ambiente Prometheus + Grafana rodando localmente via Docker Compose
- [ ] Query PromQL de SLI de disponibilidade retornando valor entre 0 e 1
- [ ] Query PromQL de SLI de latência (p99) retornando valor em segundos
- [ ] Error budget calculado corretamente para SLO de 99.5%
- [ ] Multi-burn-rate alert disparando durante injeção de erros
- [ ] Completar todos os 3 exercícios
- [ ] Conseguir explicar error budget para alguém não-técnico sem usar jargão

## Próximo Passo

Quando completar todos os exercícios, avance para a [Fase 02 — Monitoring e Alerting](../fase-02-monitoring-alerting/).

---

*Referência oficial: https://sre.google/workbook/implementing-slos/*
