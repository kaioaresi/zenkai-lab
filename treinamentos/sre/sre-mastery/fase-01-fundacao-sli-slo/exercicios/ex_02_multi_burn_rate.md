# Exercício 02 — Debug: Alert de Burn Rate Quebrado

**Dificuldade:** Médio
**Tempo estimado:** 30 minutos

---

## Contexto

Um colega configurou os alertas de SLO abaixo. A configuração passou no CI mas os alertas nunca disparam — mesmo quando há erros claros no serviço. Encontre e corrija todos os problemas.

---

## Configuração com Bugs

```yaml
# ATENÇÃO: esta configuração tem 3 bugs. Encontre todos.
groups:
  - name: slo_alerts
    rules:

      - alert: HighErrorRate
        expr: |
          http_error_rate > 0.005
        for: 5m
        labels:
          severity: page
        annotations:
          summary: "High error rate detected"

      - alert: SlowBurnBudget
        expr: |
          (
            (1 - sum(rate(http_requests_total{status=~"2.."}[6h]))
                 / sum(rate(http_requests_total[6h])))
            / (1 - 0.995)
          ) > 6
        for: 15m
        labels:
          severity: ticket
        annotations:
          summary: "Slow error budget burn"

      - alert: FastBurnBudget
        expr: |
          (
            (1 - sum(rate(http_requests_total{status=~"2.."}[1h]))
                 / sum(rate(http_requests_total[1h])))
            / (1 - 0.995)
          ) > 14.4
        for: 2m
        labels:
          severity: page
        annotations:
          summary: "Fast error budget burn"
```

---

## Tarefas

### 1. Identifique os 3 bugs

Para cada bug, descreva:
- **Onde está** (qual alert, qual linha)
- **O que está errado** (o problema técnico)
- **Por que é um problema** (o impacto operacional)
- **Como corrigir** (a versão correta)

### 2. Escreva a versão corrigida completa

Reescreva o YAML inteiro com todos os bugs corrigidos.

### 3. Explique o princípio violado

Para cada bug, cite o princípio do SRE Book ou SRE Workbook que ele viola.

---

## Template de Resposta

```
### Bug 1
- Localização: [alert X, campo Y]
- Problema: [descrição técnica]
- Impacto: [o que acontece na prática]
- Correção: [o que deve ser]
- Princípio violado: [referência ao SRE Book/Workbook]

### Bug 2
[idem]

### Bug 3
[idem]

### YAML corrigido
```yaml
[configuração completa e correta]
```
```

---

<details>
<summary>Gabarito (abra só após tentar resolver)</summary>

**Bug 1 — `HighErrorRate` usa métrica inexistente**

`http_error_rate` não existe no Prometheus por padrão. O Prometheus não cria métricas derivadas automaticamente. Esta expressão sempre retorna "no data" — o alert nunca dispara.

Correção:
```promql
sum(rate(http_requests_total{job="sample-app",status=~"5.."}[5m]))
/
sum(rate(http_requests_total{job="sample-app"}[5m]))
> 0.005
```

Princípio violado: SLI deve ser calculado a partir de métricas primárias (counters), não de métricas derivadas inexistentes.

---

**Bug 2 — `SlowBurnBudget` e `FastBurnBudget` não têm duas janelas**

Multi-burn-rate alerting requer **duas** janelas para cada alert: uma longa (detecta tendência) e uma curta (confirma que o problema persiste). Usar apenas uma janela gera alertas que ficam ativos mesmo depois que o problema passou.

Correção para FastBurn:
```promql
(
  (1 - sum(rate(http_requests_total{job="sample-app",status=~"2.."}[1h]))
       / sum(rate(http_requests_total{job="sample-app"}[1h])))
  / (1 - 0.995)
) > 14.4
and
(
  (1 - sum(rate(http_requests_total{job="sample-app",status=~"2.."}[5m]))
       / sum(rate(http_requests_total{job="sample-app"}[5m])))
  / (1 - 0.995)
) > 14.4
```

Princípio violado: SRE Workbook Ch.5 — "Alerting on SLOs", seção "Multiwindow, Multi-Burn-Rate Alerts".

---

**Bug 3 — Falta label `job` nos seletores**

Sem o label `job="sample-app"`, as queries somam métricas de **todos** os jobs (incluindo o próprio Prometheus). Isso dilui os erros reais e torna o burn rate impreciso.

Correção: adicionar `job="sample-app"` em todos os seletores de `http_requests_total`.

Princípio violado: SLI deve ser específico ao serviço medido — não uma média de toda a stack.

</details>
