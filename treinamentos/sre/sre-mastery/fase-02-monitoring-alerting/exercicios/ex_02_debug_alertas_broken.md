# Exercício 02 — Debug: Alertas com Anti-padrões

**Dificuldade:** Médio
**Tempo estimado:** 45 minutos

---

## Contexto

Você herdou a configuração de alertas de um time que foi reorganizado. O on-call está inundado de notificações toda noite, mas os incidentes reais chegam atrasados. Encontre e explique todos os problemas.

---

## Configuração a Analisar

```yaml
groups:
  - name: production_alerts
    rules:

      # Alert 1
      - alert: HighCPU
        expr: node_cpu_seconds_total{mode="user"} > 0.8
        for: 1m
        labels:
          severity: page
        annotations:
          summary: "CPU too high"

      # Alert 2
      - alert: MemoryPressure
        expr: |
          (node_memory_MemTotal_bytes - node_memory_MemFree_bytes)
          / node_memory_MemTotal_bytes > 0.75
        for: 5m
        labels:
          severity: page
        annotations:
          summary: "Memory above 75%"

      # Alert 3
      - alert: APIDown
        expr: up{job="sample-app"} == 0
        for: 0m
        labels:
          severity: page
        annotations:
          summary: "API is down"

      # Alert 4
      - alert: SlowRequests
        expr: |
          rate(http_request_duration_seconds_sum{job="sample-app"}[5m])
          /
          rate(http_request_duration_seconds_count{job="sample-app"}[5m])
          > 0.2
        for: 5m
        labels:
          severity: page
        annotations:
          summary: "Requests are slow"

      # Alert 5
      - alert: HighErrorCount
        expr: |
          http_requests_total{job="sample-app",status=~"5.."} > 100
        for: 5m
        labels:
          severity: page
        annotations:
          summary: "Too many errors"
```

---

## Tarefas

### 1. Analise cada alert (5 no total)

Para cada um, responda:
- **Está correto, tem problema, ou deve ser removido?**
- **Se tem problema:** descreva o problema técnico com precisão
- **Qual o impacto operacional** do problema (falsos positivos? alertas perdidos?)
- **Como corrigir** (ou se deve ser removido, justifique por quê)

### 2. Reescreva a configuração completa

Produza uma versão corrigida de todos os 5 alerts. Mantenha a intenção original onde fizer sentido; substitua por sintoma onde necessário.

### 3. Responda: Quantos desses alerts deveriam gerar page?

Após as correções, quantos alerts justificam acordar alguém às 3h? Justifique.

---

<details>
<summary>Gabarito (abra só após tentar)</summary>

**Alert 1 — HighCPU**

Problema: `node_cpu_seconds_total` é um counter acumulado, não uma porcentagem instantânea. Comparar um counter com `0.8` não tem sentido semântico — o valor cresce indefinidamente. Além disso, alertar em CPU pura sem correlação com impacto no usuário é um anti-padrão.

Correção: remover como alert de page. Se quiser monitorar CPU, use como métrica de contexto no dashboard. Se quiser alertar em saturation com impacto, combine com error rate.

---

**Alert 2 — MemoryPressure**

Problema: `node_memory_MemFree_bytes` não inclui page cache, que o kernel usa de forma oportunista mas libera sob pressão. O correto é `node_memory_MemAvailable_bytes`. O alerta atual dispara mesmo quando há memória disponível sendo usada como cache.

Além disso, alertar em memória pura sem contexto de impacto é anti-padrão — igual ao CPU.

Correção:
```promql
1 - (node_memory_MemAvailable_bytes / node_memory_MemTotal_bytes) > 0.90
```
E mude severity para `ticket` — monitore mas não acorde alguém às 3h por isso.

---

**Alert 3 — APIDown**

Problema: `for: 0m` significa que o alert dispara imediatamente no primeiro scrape com `up == 0`. Um único scrape falhado (timeout de rede, restart momentâneo) vai gerar page. Isso é fonte de falsos positivos.

Correção:
```yaml
for: 2m
```
2 minutos de `down` é evidência de problema real. Menos que isso é ruído.

---

**Alert 4 — SlowRequests**

Problema: está calculando a **latência média**, não um percentil. A média é enganosa: 99% dos requests em 50ms e 1% em 10s produz uma média de ~150ms que parece aceitável. Os 1% lentos (os usuários que mais sofrem) ficam invisíveis.

Correção:
```promql
histogram_quantile(0.99,
  sum by(le) (
    rate(http_request_duration_seconds_bucket{job="sample-app"}[5m])
  )
) > 0.5
```

---

**Alert 5 — HighErrorCount**

Problema: `http_requests_total` é um counter — nunca vai ser `> 100` (já começa em 0 e cresce infinitamente). Além disso, comparar contagem absoluta com threshold fixo ignora o volume de tráfego. 100 erros com 100 req/s é 100% de error rate. 100 erros com 100.000 req/s é 0.1%.

Correção:
```promql
sum(rate(http_requests_total{job="sample-app",status=~"5.."}[5m]))
/
sum(rate(http_requests_total{job="sample-app"}[5m]))
> 0.01
```

---

**Quantos devem gerar page?** 2 de 5:
- HighErrorRate (corrigido): sim — impacto direto no usuário
- SlowRequests (corrigido para p99): sim — impacto direto no usuário
- MemoryPressure: não (ticket no máximo, só se combinado com impacto)
- HighCPU: remover
- APIDown: sim, mas com `for: 2m`

</details>
