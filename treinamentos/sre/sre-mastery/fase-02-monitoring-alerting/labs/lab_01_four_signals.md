# Lab 01 — Four Golden Signals Dashboard

**Objetivo:** Implementar um dashboard completo com os quatro sinais e verificar que ele detecta anomalias em tempo real.

**Tempo estimado:** 90 minutos

**Pré-requisito:** Ambiente da Fase 01 rodando (`docker compose up -d`).

---

## Parte 1 — Queries PromQL por Sinal

### Latência

```promql
# p50
histogram_quantile(0.50,
  sum by(le) (rate(http_request_duration_seconds_bucket{job="sample-app"}[5m]))
)

# p95
histogram_quantile(0.95,
  sum by(le) (rate(http_request_duration_seconds_bucket{job="sample-app"}[5m]))
)

# p99 — use este para alertar
histogram_quantile(0.99,
  sum by(le) (rate(http_request_duration_seconds_bucket{job="sample-app"}[5m]))
)
```

### Traffic

```promql
# Total de requests por segundo
sum(rate(http_requests_total{job="sample-app"}[5m]))

# Breakdown por status code
sum by(status) (rate(http_requests_total{job="sample-app"}[5m]))
```

### Errors

```promql
# Taxa de erro (use em alertas)
sum(rate(http_requests_total{job="sample-app",status=~"5.."}[5m]))
/
sum(rate(http_requests_total{job="sample-app"}[5m]))

# Erros absolutos (útil para correlação com traffic)
sum(rate(http_requests_total{job="sample-app",status=~"5.."}[5m]))
```

### Saturation

```promql
# CPU do host (se usando node_exporter)
100 - (avg by(instance) (rate(node_cpu_seconds_total{mode="idle"}[5m])) * 100)

# Memória usada (%)
(1 - (node_memory_MemAvailable_bytes / node_memory_MemTotal_bytes)) * 100

# Goroutines (para apps Go — indicador de saturation de concorrência)
go_goroutines{job="sample-app"}
```

---

## Parte 2 — Criar o Dashboard no Grafana

Acesse http://localhost:3000 → Dashboards → New → New Dashboard.

### Panel 1: Latência p99 (Stat)

- Query: `histogram_quantile(0.99, sum by(le) (rate(http_request_duration_seconds_bucket{job="sample-app"}[5m])))`
- Visualization: **Stat**
- Unit: `seconds (s)` ou `milliseconds (ms)`
- Thresholds:
  - Verde: 0 - 0.2s
  - Amarelo: 0.2s - 0.5s
  - Vermelho: > 0.5s

### Panel 2: Error Rate (Time series)

- Query: `sum(rate(http_requests_total{job="sample-app",status=~"5.."}[5m])) / sum(rate(http_requests_total{job="sample-app"}[5m]))`
- Visualization: **Time series**
- Unit: `percent (0.0-1.0)`
- Adicione linha de threshold em 0.005 (0.5% = SLO limit)

### Panel 3: Traffic (Time series)

- Query: `sum by(status) (rate(http_requests_total{job="sample-app"}[5m]))`
- Visualization: **Time series**
- Legend: `{{status}}`
- Stack: enabled (para ver breakdown por status)

### Panel 4: Saturation — CPU (Gauge)

- Query: `100 - (avg(rate(node_cpu_seconds_total{mode="idle"}[5m])) * 100)`
- Visualization: **Gauge**
- Unit: `percent (0-100)`
- Thresholds: Verde < 70%, Amarelo < 85%, Vermelho > 85%

### Panel 5: Latência por Percentil (Time series)

- Três queries no mesmo panel:
  - `histogram_quantile(0.50, ...)` — legend: `p50`
  - `histogram_quantile(0.95, ...)` — legend: `p95`
  - `histogram_quantile(0.99, ...)` — legend: `p99`
- Unit: `milliseconds (ms)`

---

## Parte 3 — Injetar Anomalias para Validar o Dashboard

### Opção A: tc netem (Linux kernel, sem container extra)

```bash
# Injeta 500ms de latência nas respostas do container
# Execute no host, não dentro do container
docker exec -it sre-lab-sample-app-1 sh -c \
  "tc qdisc add dev eth0 root netem delay 500ms 100ms"

# Remover injeção
docker exec -it sre-lab-sample-app-1 sh -c \
  "tc qdisc del dev eth0 root"
```

### Opção B: Toxiproxy (recomendado — mais controlável)

```bash
# Subir toxiproxy como proxy na frente do sample-app
docker run -d \
  --name toxiproxy \
  --network sre-lab_sre-net \
  -p 8474:8474 \
  -p 8081:8081 \
  ghcr.io/shopify/toxiproxy

# Criar proxy para o sample-app
curl -s -X POST http://localhost:8474/proxies \
  -H "Content-Type: application/json" \
  -d '{"name":"sample-app","listen":"0.0.0.0:8081","upstream":"sample-app:8080","enabled":true}'

# Adicionar latência de 800ms
curl -s -X POST http://localhost:8474/proxies/sample-app/toxics \
  -H "Content-Type: application/json" \
  -d '{"name":"latency","type":"latency","attributes":{"latency":800,"jitter":100}}'

# Verificar: requests para localhost:8081 agora têm 800ms de latência
curl -w "\nTotal: %{time_total}s\n" http://localhost:8081/

# Remover a toxicidade
curl -s -X DELETE http://localhost:8474/proxies/sample-app/toxics/latency
```

---

## Parte 4 — Validação

Após injetar latência de 800ms:

1. No Prometheus (http://localhost:9090/graph), execute:
   ```promql
   histogram_quantile(0.99, sum by(le) (rate(http_request_duration_seconds_bucket{job="sample-app"}[1m])))
   ```
   Deve retornar valor próximo a `0.8` (800ms).

2. No dashboard Grafana, o panel de Latência p99 deve mudar de cor para vermelho.

3. O tempo de detecção (da injeção até a mudança visual) deve ser < 30 segundos.

---

## Critério de Sucesso

- [ ] 5 panels criados com dados reais visíveis
- [ ] Após injeção de 800ms, Latência p99 mostra > 500ms em < 30s
- [ ] Error Rate panel mostra 0% quando não há erros artificiais
- [ ] Toxiproxy remove a latência sem necessidade de reiniciar containers
