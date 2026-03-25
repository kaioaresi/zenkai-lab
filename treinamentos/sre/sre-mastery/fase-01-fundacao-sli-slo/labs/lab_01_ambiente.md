# Lab 01 — Setup do Ambiente SRE

**Objetivo:** Ter um ambiente local funcional com Prometheus, Grafana, Alertmanager e uma aplicação de exemplo gerando métricas reais.

**Tempo estimado:** 45 minutos

---

## Pré-requisito

```bash
docker --version   # >= 24.0
docker compose version  # >= 2.x
```

---

## Estrutura do Ambiente

```
sre-lab/
├── docker-compose.yml
├── prometheus/
│   ├── prometheus.yml
│   └── rules/
│       └── slo_alerts.yml
└── alertmanager/
    └── alertmanager.yml
```

---

## Passo 1 — Criar o docker-compose.yml

```yaml
# docker-compose.yml
version: "3.8"

networks:
  sre-net:

volumes:
  prometheus_data:
  grafana_data:

services:

  # Aplicação de exemplo que expõe métricas HTTP
  sample-app:
    image: prom/prometheus-example-app:latest
    ports:
      - "8080:8080"
    networks:
      - sre-net

  # Prometheus — coleta e armazena métricas
  prometheus:
    image: prom/prometheus:v2.51.0
    ports:
      - "9090:9090"
    volumes:
      - ./prometheus:/etc/prometheus
      - prometheus_data:/prometheus
    command:
      - "--config.file=/etc/prometheus/prometheus.yml"
      - "--storage.tsdb.path=/prometheus"
      - "--storage.tsdb.retention.time=7d"
      - "--web.enable-lifecycle"
    networks:
      - sre-net

  # Alertmanager — roteamento de alertas
  alertmanager:
    image: prom/alertmanager:v0.27.0
    ports:
      - "9093:9093"
    volumes:
      - ./alertmanager:/etc/alertmanager
    command:
      - "--config.file=/etc/alertmanager/alertmanager.yml"
    networks:
      - sre-net

  # Grafana — dashboards
  grafana:
    image: grafana/grafana:10.4.0
    ports:
      - "3000:3000"
    environment:
      - GF_SECURITY_ADMIN_PASSWORD=admin
      - GF_USERS_ALLOW_SIGN_UP=false
    volumes:
      - grafana_data:/var/lib/grafana
    networks:
      - sre-net
```

---

## Passo 2 — Configurar o Prometheus

```yaml
# prometheus/prometheus.yml
global:
  scrape_interval: 15s
  evaluation_interval: 15s

alerting:
  alertmanagers:
    - static_configs:
        - targets:
            - alertmanager:9093

rule_files:
  - "rules/*.yml"

scrape_configs:
  - job_name: "prometheus"
    static_configs:
      - targets: ["localhost:9090"]

  - job_name: "sample-app"
    static_configs:
      - targets: ["sample-app:8080"]
    metrics_path: "/metrics"
```

---

## Passo 3 — Configurar o Alertmanager

```yaml
# alertmanager/alertmanager.yml
route:
  group_by: ["alertname", "severity"]
  group_wait: 30s
  group_interval: 5m
  repeat_interval: 4h
  receiver: "default"

receivers:
  - name: "default"
    # Para labs, apenas log — não precisa de webhook real
```

---

## Passo 4 — Subir o Ambiente

```bash
# Crie a estrutura de diretórios
mkdir -p sre-lab/prometheus/rules sre-lab/alertmanager

# Suba os containers
cd sre-lab
docker compose up -d

# Verifique se todos estão saudáveis
docker compose ps
```

---

## Passo 5 — Verificar o Ambiente

**Prometheus UI:** http://localhost:9090
- Acesse `Status > Targets` — `sample-app` deve estar `UP`

**Grafana:** http://localhost:3000
- Login: `admin` / `admin`
- Adicione data source: `Prometheus` → URL `http://prometheus:9090`

**Alertmanager:** http://localhost:9093

---

## Passo 6 — Validar as Métricas

No Prometheus UI (http://localhost:9090/graph), execute:

```promql
# Verificar se o app está expondo métricas
http_requests_total

# Verificar número de time series disponíveis
count({job="sample-app"})
```

Se retornar resultados, o ambiente está pronto.

---

## Troubleshooting

**Container não sobe:**
```bash
docker compose logs sample-app
docker compose logs prometheus
```

**Prometheus não coleta do sample-app:**
```bash
# Verifique conectividade entre containers
docker compose exec prometheus wget -qO- http://sample-app:8080/metrics | head -20
```

**Grafana não conecta ao Prometheus:**
- Certifique-se de usar `http://prometheus:9090` (nome do serviço, não localhost)

---

## Critério de Sucesso

- [ ] `docker compose ps` mostra todos os 4 containers `running`
- [ ] Prometheus UI mostra `sample-app` como `UP` em `Status > Targets`
- [ ] Query `http_requests_total` retorna dados no Prometheus
- [ ] Grafana acessa Prometheus como data source (status verde)
