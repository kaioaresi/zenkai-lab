# Lab 03 — Error Budget e Multi-Burn-Rate Alerting

**Objetivo:** Calcular error budget em PromQL e configurar multi-burn-rate alerts que disparam antes da violação do SLO.

**Tempo estimado:** 90 minutos

**Pré-requisito:** Labs 01 e 02 concluídos.

---

## Parte 1 — Calculando o Error Budget Consumido

### Definição do SLO para este lab

```
SLO de disponibilidade: 99.5% em rolling window de 28 dias
Error Budget: 0.5% = 3h36min por mês
```

### Query: Error Budget Restante

```promql
# Quanto do error budget foi consumido (0 = nada consumido, 1 = tudo consumido)
1 - (
  sum(rate(http_requests_total{job="sample-app",status=~"2.."}[7d]))
  /
  sum(rate(http_requests_total{job="sample-app"}[7d]))
) / (1 - 0.995)
```

**Interpretação:**
- `0.0` = 0% do budget consumido (perfeito)
- `0.5` = 50% consumido (atenção)
- `1.0` = budget esgotado (SLO violado)
- `> 1.0` = SLO já foi violado no período

---

## Parte 2 — Burn Rate

### Conceito

Burn rate = velocidade atual de consumo / velocidade sustentável

```promql
# Burn rate atual (janela de 1h)
(1 - sum(rate(http_requests_total{job="sample-app",status=~"2.."}[1h]))
     / sum(rate(http_requests_total{job="sample-app"}[1h])))
/
(1 - 0.995)
```

**Exemplos:**
- Burn rate = 1.0 → você vai exatamente cumprir o SLO
- Burn rate = 14.4 → em 1 hora você consumiu o budget de 14.4 horas → em 2 dias você viola o SLO

### Por que 14.4x?

```
Janela do SLO: 28 dias = 672 horas
Alertando em 1 hora
14.4 = 672 / (1 hora × (5% × 100)) ÷ (1 hora / 672 horas)

Simplificando: burn rate de 14.4 em 1h significa que você vai consumir
5% do budget total em 1h — o que justifica acordar alguém.
```

---

## Parte 3 — Configurar Multi-Burn-Rate Alerts

Crie o arquivo de regras:

```yaml
# prometheus/rules/slo_alerts.yml
groups:
  - name: slo_availability
    rules:

      # Fast burn: consome muito budget rapidamente → page imediato
      - alert: AvailabilityFastBurn
        expr: |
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
        for: 2m
        labels:
          severity: page
          slo: availability
        annotations:
          summary: "Burning error budget 14.4x faster than sustainable"
          description: "Service {{ $labels.job }} is burning error budget at {{ $value | humanize }}x the sustainable rate. At this rate, the monthly SLO will be violated in less than 2 days."
          runbook: "https://wiki.interno/runbooks/availability-fast-burn"

      # Slow burn: consome budget de forma constante → ticket para o dia seguinte
      - alert: AvailabilitySlowBurn
        expr: |
          (
            (1 - sum(rate(http_requests_total{job="sample-app",status=~"2.."}[6h]))
                 / sum(rate(http_requests_total{job="sample-app"}[6h])))
            / (1 - 0.995)
          ) > 6
          and
          (
            (1 - sum(rate(http_requests_total{job="sample-app",status=~"2.."}[30m]))
                 / sum(rate(http_requests_total{job="sample-app"}[30m])))
            / (1 - 0.995)
          ) > 6
        for: 15m
        labels:
          severity: ticket
          slo: availability
        annotations:
          summary: "Slow error budget burn rate detected"
          description: "Service {{ $labels.job }} is burning error budget at {{ $value | humanize }}x the sustainable rate. Investigate within business hours."
```

---

## Parte 4 — Recarregar Configuração e Testar

```bash
# Recarregar regras sem reiniciar o Prometheus
curl -X POST http://localhost:9090/-/reload

# Verificar se as regras foram carregadas
curl http://localhost:9090/api/v1/rules | python3 -m json.tool | grep -A5 "AvailabilityFastBurn"
```

### Testar o Alert Disparando

Para disparar o fast burn alert, você precisa de uma taxa de erro alta:

```bash
# Opção 1: se o sample-app expõe endpoint que retorna erro
# Gere tráfego de erro enquanto monitora no Prometheus
for i in $(seq 1 1000); do curl -s http://localhost:8080/error > /dev/null; done

# Opção 2: via toxiproxy (ver Fase 2 para setup completo)
# Configurar toxic que introduz erros de conexão
```

**No Prometheus UI:**
- Acesse `Alerts` — você verá `AvailabilityFastBurn` em estado `pending` (aguarda `for: 2m`)
- Após 2 minutos, muda para `firing`

---

## Por que Duas Janelas por Alert?

O multi-window é necessário para evitar falsos positivos:

```
Uma janela longa detecta tendência sustentada
Uma janela curta confirma que o problema ainda está acontecendo

Se só janela longa: alerta dispara mas problema pode ter passado
Se só janela curta: muito ruído, alerta para spikes normais
Ambas: confiável e acionável
```

---

## Critério de Sucesso

- [ ] Query de error budget consumido retorna valor entre 0 e 1 (sem falhas ativas)
- [ ] Query de burn rate retorna valor próximo de 1.0 (estado saudável)
- [ ] Arquivo `slo_alerts.yml` carregado sem erros (verificar em Prometheus UI → `Status > Rules`)
- [ ] Alert `AvailabilityFastBurn` aparece em `Alerts` como `inactive` (ambiente saudável)
- [ ] Ao gerar erros, alert muda para `pending` e depois `firing` em < 5 minutos
