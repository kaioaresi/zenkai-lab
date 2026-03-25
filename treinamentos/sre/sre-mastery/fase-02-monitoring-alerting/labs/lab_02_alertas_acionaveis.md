# Lab 02 — Alertas Acionáveis vs. Ruidosos

**Objetivo:** Configurar alertas baseados em sintomas que disparam apenas quando um usuário real está sendo impactado.

**Tempo estimado:** 75 minutos

---

## Parte 1 — O Anti-padrão: Alertas em Causa

Este alerta parece razoável mas é um problema:

```yaml
# ANTI-PADRÃO — não faça isso
- alert: HighCPU
  expr: avg(rate(node_cpu_seconds_total{mode="idle"}[5m])) < 0.2
  for: 5m
  labels:
    severity: page
  annotations:
    summary: "CPU above 80%"
```

**Por que é um problema:**
1. CPU alta pode não impactar nenhum usuário (job batch em background)
2. CPU alta pode ser esperada durante deploy (processo de build)
3. Você acorda alguém que vai olhar para o dashboard e não saber o que fazer
4. Não há ação clara: "CPU alta" não tem remediação óbvia sem contexto

**A regra:** o alert deve incluir implicitamente a resposta para "o que eu faço agora?". Se a resposta for "vou verificar se há impacto", o alert está em causa.

---

## Parte 2 — Alertas em Sintoma (o que fazer)

Crie o arquivo `prometheus/rules/symptom_alerts.yml`:

```yaml
groups:
  - name: symptom_alerts
    rules:

      # Sintoma: latência p99 alta — usuários estão esperando muito
      - alert: HighLatencyP99
        expr: |
          histogram_quantile(0.99,
            sum by(le) (
              rate(http_request_duration_seconds_bucket{job="sample-app"}[5m])
            )
          ) > 0.5
        for: 5m
        labels:
          severity: page
          team: backend
        annotations:
          summary: "p99 latency above 500ms"
          description: "p99 latency is {{ $value | humanizeDuration }} for job {{ $labels.job }}. SLO threshold is 200ms. Users are experiencing slow responses."
          runbook: "https://wiki.interno/runbooks/high-latency"

      # Sintoma: error rate alta — usuários estão recebendo erros
      - alert: HighErrorRate
        expr: |
          sum(rate(http_requests_total{job="sample-app",status=~"5.."}[5m]))
          /
          sum(rate(http_requests_total{job="sample-app"}[5m]))
          > 0.01
        for: 2m
        labels:
          severity: page
          team: backend
        annotations:
          summary: "Error rate above 1%"
          description: "Error rate is {{ $value | humanizePercentage }} for job {{ $labels.job }}. This is consuming error budget at an elevated rate."
          runbook: "https://wiki.interno/runbooks/high-error-rate"

      # Sintoma: saturation iminente — sistema vai degradar em breve
      # (Note: este é o ÚNICO caso onde saturation pode gerar page, mas com contexto)
      - alert: SaturationWarning
        expr: |
          (
            (1 - (node_memory_MemAvailable_bytes / node_memory_MemTotal_bytes)) > 0.90
          )
          and
          (
            sum(rate(http_requests_total{job="sample-app",status=~"5.."}[5m]))
            /
            sum(rate(http_requests_total{job="sample-app"}[5m]))
            > 0.001
          )
        for: 10m
        labels:
          severity: page
          team: backend
        annotations:
          summary: "Memory saturation with elevated error rate"
          description: "Memory is above 90% AND error rate is elevated. Probable OOM-related failures imminent. Node: {{ $labels.instance }}"
          runbook: "https://wiki.interno/runbooks/saturation-with-errors"

      # Ticket (não page): degradação lenta, sem urgência imediata
      - alert: SlowResponseTrend
        expr: |
          histogram_quantile(0.95,
            sum by(le) (
              rate(http_request_duration_seconds_bucket{job="sample-app"}[30m])
            )
          ) > 0.3
        for: 30m
        labels:
          severity: ticket
          team: backend
        annotations:
          summary: "p95 latency trending up over 30 minutes"
          description: "p95 latency is {{ $value | humanizeDuration }} sustained for 30m. Investigate before this becomes a page."
```

---

## Parte 3 — Carregar e Validar

```bash
# Recarregar regras
curl -X POST http://localhost:9090/-/reload

# Verificar sem erros de sintaxe
curl -s http://localhost:9090/api/v1/rules | python3 -c "
import json, sys
data = json.load(sys.stdin)
for g in data['data']['groups']:
    for r in g['rules']:
        if r['type'] == 'alerting':
            print(f\"{r['name']}: {r['state']}\")
"
```

---

## Parte 4 — Testar Cada Alert

### Testar HighErrorRate

```bash
# Gere tráfego no Toxiproxy com erros
curl -s -X POST http://localhost:8474/proxies/sample-app/toxics \
  -H "Content-Type: application/json" \
  -d '{"name":"error_inject","type":"reset_peer","attributes":{"rate":0.5}}'

# Aguarde 2 minutos e verifique no Prometheus
# Status > Alerts → HighErrorRate deve estar "firing"

# Remover
curl -s -X DELETE http://localhost:8474/proxies/sample-app/toxics/error_inject
```

### Testar HighLatencyP99

```bash
# Adicione latência alta
curl -s -X POST http://localhost:8474/proxies/sample-app/toxics \
  -H "Content-Type: application/json" \
  -d '{"name":"latency_high","type":"latency","attributes":{"latency":600,"jitter":50}}'

# Gere tráfego para popular o histogram
while true; do curl -s http://localhost:8081/ > /dev/null; sleep 0.05; done &

# Aguarde 5 minutos → HighLatencyP99 deve disparar

# Limpar
curl -s -X DELETE http://localhost:8474/proxies/sample-app/toxics/latency_high
kill %1  # para o loop de curl
```

---

## Comparativo: Before vs. After

| Antes (anti-padrão) | Depois (correto) |
|--------------------|-----------------|
| Alert em CPU > 80% | Alert em latência p99 > 500ms |
| Alert em memória > 80% | Alert em saturation + error rate combinados |
| Alert em disco > 70% | Alert em disco com projeção < 4h (se necessário) |
| 20 alertas por noite | 0-2 alertas por noite, todos acionáveis |

---

## Critério de Sucesso

- [ ] 4 alertas carregados sem erros em `Status > Rules`
- [ ] `HighErrorRate` dispara após injeção de erros em < 3 minutos
- [ ] `HighLatencyP99` dispara após injeção de 600ms em < 6 minutos
- [ ] Nenhum alert em CPU pura ou memória pura está configurado
- [ ] `SaturationWarning` requer **ambos**: memória alta E error rate elevado
