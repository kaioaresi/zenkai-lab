# Semana 03 — Alertas e Reducao de Ruido

> Se todo alerta e urgente, nenhum alerta e urgente. Alert fatigue mata a operacao mais rapido que qualquer bug.

---

## Objetivo Mensuravel

Ao final desta semana, voce sera capaz de:

- Calcular alert-to-incident ratio e classificar alertas como sintoma vs. causa raiz
- Configurar Alertmanager com routing, grouping, inhibition e silencing
- Reduzir ruido de alertas em 40% ou mais sem perder alertas de incidentes reais
- Simular tempestade de alertas (cascading failure) e medir signal-to-noise
- Integrar alertas com sistemas de incident management (PagerDuty/Opsgenie mock)

---

## Input Minimo (Leitura Pre-Lab)

| PDF | Secao | Ideias a Extrair |
|-----|-------|-----------------|
| `observability-engineering.pdf` | Part I — Observability + DevOps/SRE (p.43) | (1) Alertas que exigem acao vs. telemetria (2) Observability-driven alerting |
| `deep-learning-applications-in-operations-research.pdf` | Cap. 9 (p.182) primeiras 8p | (1) Anomaly-based + signature-based (2) Reducao de falsos positivos |
| Google SRE Book | Cap. 6 — Monitoring Distributed Systems | (1) Alertar no sintoma, debugar a causa (2) Pages que exigem acao imediata |

**Localizacao:**
- `~/Documentos/livros/livros/devops-e-sre/observability-engineering.pdf`
- `~/Documentos/livros/livros/ia-llms-e-agentes/deep-learning-applications-in-operations-research.pdf`
- Google SRE Book: https://sre.google/sre-book/monitoring-distributed-systems/

**Docs oficiais (consultar durante labs):**
- Alertmanager Configuration: https://prometheus.io/docs/alerting/latest/configuration/
- Alertmanager API: https://prometheus.io/docs/alerting/latest/management_api/
- PagerDuty Events API: https://developer.pagerduty.com/docs/ZG9jOjExMDI5NTYz-send-an-alert-event

---

## Infraestrutura Base

Estenda o stack da Semana 01 adicionando o Alertmanager.

```bash
mkdir -p ~/aiops-labs/semana-03/{configs,scripts,data}
cd ~/aiops-labs/semana-03
```

### docker-compose.yml

```yaml
version: "3.8"

services:
  prometheus:
    image: prom/prometheus:v2.51.0
    ports:
      - "9090:9090"
    volumes:
      - ./configs/prometheus.yml:/etc/prometheus/prometheus.yml
      - ./configs/alert-rules.yml:/etc/prometheus/alert-rules.yml
    command:
      - "--config.file=/etc/prometheus/prometheus.yml"
      - "--web.enable-lifecycle"
    networks:
      - alerting

  alertmanager:
    image: prom/alertmanager:v0.27.0
    ports:
      - "9093:9093"
    volumes:
      - ./configs/alertmanager.yml:/etc/alertmanager/alertmanager.yml
    command:
      - "--config.file=/etc/alertmanager/alertmanager.yml"
      - "--log.level=debug"
    networks:
      - alerting

  grafana:
    image: grafana/grafana:10.4.0
    ports:
      - "3000:3000"
    environment:
      - GF_SECURITY_ADMIN_PASSWORD=aiops2024
    networks:
      - alerting

  # Webhook receiver para simular PagerDuty/Opsgenie
  webhook-receiver:
    build: ./webhook-receiver
    ports:
      - "5001:5001"
    networks:
      - alerting

  # App simulada que gera metricas
  app:
    build: ../semana-01/app
    ports:
      - "8000:8000"
    networks:
      - alerting

networks:
  alerting:
    driver: bridge
```

### configs/prometheus.yml

```yaml
global:
  scrape_interval: 15s
  evaluation_interval: 15s

alerting:
  alertmanagers:
    - static_configs:
        - targets: ["alertmanager:9093"]

rule_files:
  - "alert-rules.yml"

scrape_configs:
  - job_name: "prometheus"
    static_configs:
      - targets: ["localhost:9090"]

  - job_name: "app"
    static_configs:
      - targets: ["app:8000"]

  - job_name: "alertmanager"
    static_configs:
      - targets: ["alertmanager:9093"]
```

---

## Dia 1 — Analise de Alertas: Sintoma vs. Causa Raiz

### READ (20 min)

Ler Google SRE Book, Cap. 6: https://sre.google/sre-book/monitoring-distributed-systems/

**Extrair:**
1. Regra: alertar no sintoma, debugar pela causa
2. O que e um alerta "acionavel"?
3. Por que a maioria dos alertas nao deveria ser page

### BUILD (40 min)

**Objetivo:** Exportar historico de alertas, calcular alert-to-incident ratio e classificar alertas.

**Passo 1:** Criar dataset de historico de alertas simulado.

Crie `scripts/alert_history.py`:

```python
"""
Gera historico de alertas simulado para analise.
Simula 7 dias de alertas com padroes realistas de ruido.
"""
import json
import random
import csv
from datetime import datetime, timedelta


def generate_alert_history(days: int = 7, alerts_per_day: int = 50) -> list[dict]:
    """
    Gera historico de alertas com distribuicao realista.
    ~60% dos alertas sao ruido (resolvem sozinhos, nao geram incidente).
    ~25% sao sintomas de incidentes reais.
    ~15% sao causa raiz de incidentes.
    """
    alert_templates = [
        # Ruido: alertas que resolvem sozinhos
        {"name": "HighCPU", "service": "web-frontend", "severity": "warning",
         "category": "noise", "description": "CPU acima de 80%",
         "avg_duration_min": 3, "is_actionable": False},
        {"name": "HighMemory", "service": "cache-redis", "severity": "warning",
         "category": "noise", "description": "Memoria acima de 75%",
         "avg_duration_min": 5, "is_actionable": False},
        {"name": "PodRestart", "service": "worker-queue", "severity": "info",
         "category": "noise", "description": "Pod reiniciou",
         "avg_duration_min": 1, "is_actionable": False},
        {"name": "HighConnections", "service": "db-primary", "severity": "warning",
         "category": "noise", "description": "Conexoes acima de 70%",
         "avg_duration_min": 8, "is_actionable": False},
        {"name": "GCPauseLong", "service": "api-gateway", "severity": "info",
         "category": "noise", "description": "GC pause > 200ms",
         "avg_duration_min": 1, "is_actionable": False},

        # Sintomas: indicam problema mas nao sao a causa
        {"name": "HighLatencyP99", "service": "api-gateway", "severity": "warning",
         "category": "symptom", "description": "P99 > 2s",
         "avg_duration_min": 15, "is_actionable": True},
        {"name": "HighErrorRate", "service": "api-gateway", "severity": "critical",
         "category": "symptom", "description": "Error rate > 5%",
         "avg_duration_min": 20, "is_actionable": True},
        {"name": "SLOBudgetBurning", "service": "payment-svc", "severity": "critical",
         "category": "symptom", "description": "Error budget consumindo rapido",
         "avg_duration_min": 30, "is_actionable": True},
        {"name": "QueueBacklog", "service": "worker-queue", "severity": "warning",
         "category": "symptom", "description": "Fila com mais de 10k mensagens",
         "avg_duration_min": 25, "is_actionable": True},

        # Causa raiz: a origem do problema
        {"name": "DBConnectionPoolExhausted", "service": "db-primary", "severity": "critical",
         "category": "root_cause", "description": "Connection pool esgotado",
         "avg_duration_min": 45, "is_actionable": True},
        {"name": "DiskFull", "service": "db-primary", "severity": "critical",
         "category": "root_cause", "description": "Disco > 95%",
         "avg_duration_min": 60, "is_actionable": True},
        {"name": "OOMKilled", "service": "payment-svc", "severity": "critical",
         "category": "root_cause", "description": "Processo morto por OOM",
         "avg_duration_min": 10, "is_actionable": True},
    ]

    history = []
    base_time = datetime.utcnow() - timedelta(days=days)

    for day in range(days):
        n_alerts = alerts_per_day + random.randint(-15, 15)

        for _ in range(n_alerts):
            # Distribuicao: 60% noise, 25% symptom, 15% root_cause
            r = random.random()
            if r < 0.60:
                template = random.choice(
                    [t for t in alert_templates if t["category"] == "noise"]
                )
            elif r < 0.85:
                template = random.choice(
                    [t for t in alert_templates if t["category"] == "symptom"]
                )
            else:
                template = random.choice(
                    [t for t in alert_templates if t["category"] == "root_cause"]
                )

            fired_at = base_time + timedelta(
                days=day,
                hours=random.randint(0, 23),
                minutes=random.randint(0, 59),
            )

            duration_min = max(1, template["avg_duration_min"] +
                               random.randint(-5, 10))
            resolved_at = fired_at + timedelta(minutes=duration_min)

            # Incidente associado?
            incident_id = None
            if template["category"] in ("symptom", "root_cause"):
                if random.random() < 0.7:
                    incident_id = f"INC-{random.randint(1000, 9999)}"

            history.append({
                "alert_name": template["name"],
                "service": template["service"],
                "severity": template["severity"],
                "category": template["category"],
                "description": template["description"],
                "is_actionable": template["is_actionable"],
                "fired_at": fired_at.isoformat() + "Z",
                "resolved_at": resolved_at.isoformat() + "Z",
                "duration_minutes": duration_min,
                "incident_id": incident_id,
                "acknowledged": random.random() < 0.3,
            })

    return sorted(history, key=lambda x: x["fired_at"])


def analyze_alert_history(history: list[dict]) -> dict:
    """Calcula metricas de qualidade de alertas."""
    total = len(history)
    by_category = {}
    by_severity = {}
    by_service = {}
    with_incident = 0
    acknowledged = 0

    for alert in history:
        cat = alert["category"]
        by_category[cat] = by_category.get(cat, 0) + 1

        sev = alert["severity"]
        by_severity[sev] = by_severity.get(sev, 0) + 1

        svc = alert["service"]
        by_service[svc] = by_service.get(svc, 0) + 1

        if alert["incident_id"]:
            with_incident += 1
        if alert["acknowledged"]:
            acknowledged += 1

    # Contar incidentes unicos
    unique_incidents = len(set(
        a["incident_id"] for a in history if a["incident_id"]
    ))

    return {
        "total_alerts": total,
        "by_category": by_category,
        "by_severity": by_severity,
        "by_service": by_service,
        "alerts_with_incident": with_incident,
        "unique_incidents": unique_incidents,
        "alert_to_incident_ratio": (
            round(total / unique_incidents, 1) if unique_incidents > 0 else float("inf")
        ),
        "noise_percentage": round(by_category.get("noise", 0) / total * 100, 1),
        "ack_rate": round(acknowledged / total * 100, 1),
    }


if __name__ == "__main__":
    print("=== Gerando Historico de Alertas (7 dias) ===\n")

    history = generate_alert_history(days=7, alerts_per_day=50)
    print(f"Total de alertas gerados: {len(history)}")

    # Salvar CSV
    with open("../data/alert_history.csv", "w", newline="") as f:
        writer = csv.DictWriter(f, fieldnames=history[0].keys())
        writer.writeheader()
        writer.writerows(history)
    print("Salvo em: data/alert_history.csv")

    # Analise
    analysis = analyze_alert_history(history)
    print(f"\n=== Analise ===")
    print(f"Total alertas:         {analysis['total_alerts']}")
    print(f"Incidentes unicos:     {analysis['unique_incidents']}")
    print(f"Alert-to-incident:     {analysis['alert_to_incident_ratio']}:1")
    print(f"Ruido:                 {analysis['noise_percentage']}%")
    print(f"Taxa de ack:           {analysis['ack_rate']}%")

    print(f"\nPor categoria:")
    for cat, count in analysis["by_category"].items():
        pct = count / analysis["total_alerts"] * 100
        print(f"  {cat}: {count} ({pct:.1f}%)")

    print(f"\nPor severidade:")
    for sev, count in analysis["by_severity"].items():
        pct = count / analysis["total_alerts"] * 100
        print(f"  {sev}: {count} ({pct:.1f}%)")

    print(f"\nTop servicos por volume de alertas:")
    sorted_services = sorted(
        analysis["by_service"].items(), key=lambda x: x[1], reverse=True
    )
    for svc, count in sorted_services:
        print(f"  {svc}: {count}")
```

**Passo 2:** Executar e analisar.

```bash
cd ~/aiops-labs/semana-03/scripts
python3 alert_history.py
```

**Passo 3:** Analise aprofundada com pandas.

```python
import pandas as pd

df = pd.read_csv("../data/alert_history.csv")

# Quais alertas geram mais ruido?
noise = df[df["category"] == "noise"]
print("Top 5 alertas de ruido:")
print(noise["alert_name"].value_counts().head())

# Quais alertas tem maior duracao media?
print("\nDuracao media por alerta:")
print(df.groupby("alert_name")["duration_minutes"].mean().sort_values(ascending=False))

# Alertas criticos que NUNCA geraram incidente -> candidatos a rebaixamento
critical_no_incident = df[
    (df["severity"] == "critical") & (df["incident_id"].isna())
]
print(f"\nAlertas criticos sem incidente: {len(critical_no_incident)}")
print(critical_no_incident["alert_name"].value_counts())
```

### BREAK (20 min)

**Cenario:** Inserir alertas ambiguos que nao se encaixam em nenhuma categoria clara.

1. Adicione ao historico alertas como:
   - `HighCPU` que dura 45 minutos (ruido normalmente dura 3 min -- e realmente ruido?)
   - `HighErrorRate` que resolve em 1 minuto (sintoma ou transiente?)
   - `PodRestart` que ocorre 20 vezes no mesmo minuto (ruido ou cascading?)

2. Recalcule as metricas. A classificacao automatica funciona?

3. Defina regras para quando um alerta muda de categoria baseado em frequencia e duracao.

### EXPLAIN (5 min)

Sem abrir docs:

- O que e alert-to-incident ratio e por que importa?
- Qual a diferenca entre sintoma e causa raiz no contexto de alertas?
- Por que alertar no sintoma e melhor que alertar na causa raiz para notificacao?

### REFINE (15 min)

Implemente um classificador automatico de alertas:

```python
def classify_alert(alert: dict, history_for_alert: list[dict]) -> str:
    """
    Classifica alerta baseado em historico.
    - Se media de duracao < 5 min e nunca gerou incidente -> noise
    - Se correlacionado com incidente > 50% das vezes -> symptom ou root_cause
    """
    # Implementar
    pass
```

---

## Dia 2 — Alertmanager: Routing, Grouping e Deduplicacao

### READ (20 min)

Ler docs do Alertmanager: https://prometheus.io/docs/alerting/latest/configuration/

**Extrair:**
1. Como funciona o grouping de alertas?
2. O que e inhibition e quando usar?
3. Como funciona o routing tree?

### BUILD (40 min)

**Objetivo:** Configurar Alertmanager com routing por severidade e equipe, grouping e deduplicacao.

**Passo 1:** Criar o webhook receiver simulado.

Crie `webhook-receiver/Dockerfile`:

```dockerfile
FROM python:3.11-slim
WORKDIR /app
COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt
COPY server.py .
EXPOSE 5001
CMD ["python", "server.py"]
```

Crie `webhook-receiver/requirements.txt`:

```
flask==3.0.2
```

Crie `webhook-receiver/server.py`:

```python
"""
Webhook receiver que simula PagerDuty/Opsgenie.
Recebe alertas do Alertmanager e registra em arquivo.
"""
import json
import os
from datetime import datetime
from flask import Flask, request, jsonify

app = Flask(__name__)

ALERT_LOG_FILE = "/tmp/received_alerts.jsonl"
stats = {
    "total_received": 0,
    "by_severity": {},
    "by_team": {},
    "by_status": {},
}


@app.route("/webhook/pagerduty", methods=["POST"])
def pagerduty_webhook():
    """Simula endpoint PagerDuty."""
    data = request.json
    _process_alerts(data, "pagerduty")
    return jsonify({"status": "ok", "message": "PagerDuty mock: alerta recebido"})


@app.route("/webhook/opsgenie", methods=["POST"])
def opsgenie_webhook():
    """Simula endpoint Opsgenie."""
    data = request.json
    _process_alerts(data, "opsgenie")
    return jsonify({"status": "ok", "message": "Opsgenie mock: alerta recebido"})


@app.route("/webhook/slack", methods=["POST"])
def slack_webhook():
    """Simula endpoint Slack."""
    data = request.json
    _process_alerts(data, "slack")
    return jsonify({"status": "ok", "message": "Slack mock: alerta recebido"})


def _process_alerts(data: dict, receiver: str):
    """Processa e registra alertas recebidos."""
    alerts = data.get("alerts", [])
    for alert in alerts:
        labels = alert.get("labels", {})
        entry = {
            "timestamp": datetime.utcnow().isoformat() + "Z",
            "receiver": receiver,
            "status": alert.get("status", "unknown"),
            "alertname": labels.get("alertname", "unknown"),
            "severity": labels.get("severity", "unknown"),
            "team": labels.get("team", "unknown"),
            "service": labels.get("service", "unknown"),
            "summary": alert.get("annotations", {}).get("summary", ""),
        }

        # Atualizar stats
        stats["total_received"] += 1
        stats["by_severity"][entry["severity"]] = \
            stats["by_severity"].get(entry["severity"], 0) + 1
        stats["by_team"][entry["team"]] = \
            stats["by_team"].get(entry["team"], 0) + 1
        stats["by_status"][entry["status"]] = \
            stats["by_status"].get(entry["status"], 0) + 1

        # Log para arquivo
        with open(ALERT_LOG_FILE, "a") as f:
            f.write(json.dumps(entry) + "\n")

        print(f"[{receiver.upper()}] {entry['status']} | "
              f"{entry['alertname']} | {entry['severity']} | "
              f"{entry['team']} | {entry['service']}")


@app.route("/stats", methods=["GET"])
def get_stats():
    """Retorna estatisticas dos alertas recebidos."""
    return jsonify(stats)


@app.route("/health", methods=["GET"])
def health():
    return jsonify({"status": "healthy"})


if __name__ == "__main__":
    print("Webhook receiver iniciado na porta 5001")
    print("Endpoints:")
    print("  POST /webhook/pagerduty")
    print("  POST /webhook/opsgenie")
    print("  POST /webhook/slack")
    print("  GET  /stats")
    app.run(host="0.0.0.0", port=5001, debug=False)
```

**Passo 2:** Configurar o Alertmanager.

Crie `configs/alertmanager.yml`:

```yaml
global:
  resolve_timeout: 5m

# Template para notificacoes
templates: []

# Routing tree
route:
  # Agrupamento padrao
  group_by: ["alertname", "service"]
  group_wait: 30s       # Esperar 30s antes de enviar primeiro grupo
  group_interval: 5m    # Intervalo entre notificacoes do mesmo grupo
  repeat_interval: 4h   # Intervalo para re-enviar alertas nao resolvidos

  # Receiver padrao
  receiver: slack-general

  # Rotas filhas (mais especificas primeiro)
  routes:
    # Critical -> PagerDuty (page imediata)
    - match:
        severity: critical
      receiver: pagerduty-critical
      group_wait: 10s
      repeat_interval: 1h
      continue: false   # Para aqui, nao avalia rotas seguintes

    # Warning para equipe especifica
    - match:
        severity: warning
        team: platform
      receiver: opsgenie-platform
      group_wait: 1m
      repeat_interval: 4h

    - match:
        severity: warning
        team: backend
      receiver: opsgenie-backend
      group_wait: 1m
      repeat_interval: 4h

    # Info -> apenas Slack
    - match:
        severity: info
      receiver: slack-general
      group_wait: 5m
      repeat_interval: 12h

# Inhibicao: suprimir sintomas quando causa raiz esta ativa
inhibit_rules:
  # Se DBConnectionPoolExhausted esta firing, suprimir HighLatency e HighErrorRate
  - source_match:
      alertname: DBConnectionPoolExhausted
    target_match_re:
      alertname: "HighLatency.*|HighErrorRate"
    equal: ["service"]

  # Se AppDown esta firing, suprimir qualquer warning do mesmo servico
  - source_match:
      alertname: AppDown
    target_match:
      severity: warning
    equal: ["service"]

  # Se DiskFull esta firing, suprimir HighMemory
  - source_match:
      alertname: DiskFull
    target_match:
      alertname: HighMemory
    equal: ["instance"]

# Receivers
receivers:
  - name: slack-general
    webhook_configs:
      - url: "http://webhook-receiver:5001/webhook/slack"
        send_resolved: true

  - name: pagerduty-critical
    webhook_configs:
      - url: "http://webhook-receiver:5001/webhook/pagerduty"
        send_resolved: true

  - name: opsgenie-platform
    webhook_configs:
      - url: "http://webhook-receiver:5001/webhook/opsgenie"
        send_resolved: true

  - name: opsgenie-backend
    webhook_configs:
      - url: "http://webhook-receiver:5001/webhook/opsgenie"
        send_resolved: true
```

**Passo 3:** Criar regras de alerta completas.

Crie `configs/alert-rules.yml`:

```yaml
groups:
  - name: app_alerts
    rules:
      - alert: HighErrorRate
        expr: |
          (
            sum(rate(app_requests_total{status=~"5.."}[5m]))
            /
            sum(rate(app_requests_total[5m]))
          ) > 0.05
        for: 2m
        labels:
          severity: critical
          team: platform
          service: api-gateway
        annotations:
          summary: "Taxa de erro acima de 5%"
          description: "Taxa atual: {{ $value | humanizePercentage }}"

      - alert: HighLatencyP99
        expr: |
          histogram_quantile(0.99,
            sum(rate(app_request_duration_seconds_bucket[5m])) by (le)
          ) > 2.0
        for: 3m
        labels:
          severity: warning
          team: platform
          service: api-gateway
        annotations:
          summary: "Latencia P99 acima de 2s"

      - alert: AppDown
        expr: up{job="app"} == 0
        for: 30s
        labels:
          severity: critical
          team: platform
          service: api-gateway
        annotations:
          summary: "Aplicacao fora do ar"

      - alert: HighActiveRequests
        expr: app_active_requests > 50
        for: 1m
        labels:
          severity: warning
          team: backend
        annotations:
          summary: "Mais de 50 requests ativos"

      - alert: NoTraffic
        expr: sum(rate(app_requests_total[5m])) == 0
        for: 5m
        labels:
          severity: info
          team: platform
        annotations:
          summary: "Nenhum trafego nos ultimos 5 minutos"
```

**Passo 4:** Subir o stack e verificar.

```bash
cd ~/aiops-labs/semana-03
docker compose up -d
sleep 10

# Verificar Alertmanager
curl -s http://localhost:9093/-/healthy
curl -s http://localhost:9093/api/v2/status | python3 -m json.tool

# Verificar webhook receiver
curl -s http://localhost:5001/health

# Ver alertas ativos
curl -s http://localhost:9093/api/v2/alerts | python3 -m json.tool
```

**Passo 5:** Forcar um alerta e verificar routing.

```bash
# Parar a app para disparar AppDown
docker compose stop app
sleep 45

# Verificar alertas no Alertmanager
curl -s http://localhost:9093/api/v2/alerts | python3 -m json.tool

# Verificar o que o webhook receiver recebeu
curl -s http://localhost:5001/stats | python3 -m json.tool

# Reiniciar a app
docker compose start app
```

### BREAK (20 min)

**Cenario:** Simular alertas que parecem duplicados mas nao sao.

1. Crie dois alertas com o mesmo nome mas servicos diferentes
2. Verifique se o Alertmanager agrupa corretamente ou incorretamente
3. Ajuste `group_by` e observe a diferenca

```bash
# Enviar alerta manualmente ao Alertmanager via API
curl -X POST http://localhost:9093/api/v2/alerts \
  -H "Content-Type: application/json" \
  -d '[
    {
      "labels": {
        "alertname": "HighErrorRate",
        "severity": "critical",
        "service": "payment-svc",
        "team": "platform"
      },
      "annotations": {
        "summary": "Error rate alto em payment-svc"
      }
    },
    {
      "labels": {
        "alertname": "HighErrorRate",
        "severity": "critical",
        "service": "inventory-svc",
        "team": "backend"
      },
      "annotations": {
        "summary": "Error rate alto em inventory-svc"
      }
    }
  ]'
```

Perguntas: foram agrupados juntos ou separados? O routing mandou para o receiver correto?

### EXPLAIN (5 min)

Sem abrir docs:

- Diferenca entre deduplication, correlation e suppression no contexto de alertas?
- O que e `group_wait` e por que nao deve ser zero?
- O que acontece se `continue: false` for trocado por `continue: true` na rota critical?

### REFINE (15 min)

Adicione uma regra de inhibition: quando `NoTraffic` esta ativo para um servico, inibir `HighLatencyP99` e `HighErrorRate` para o mesmo servico (se nao ha trafego, nao ha sentido alertar sobre latencia).

---

## Dia 3 — Routing Avancado e Integracao com Incident Management

### READ (20 min)

Ler PagerDuty Event API docs: https://developer.pagerduty.com/docs/ZG9jOjExMDI5NTYz-send-an-alert-event

**Extrair:**
1. Diferenca entre alert e incident no PagerDuty
2. Como dedup_key funciona para correlacionar alertas
3. O que sao event actions: trigger, acknowledge, resolve

### BUILD (40 min)

**Objetivo:** Configurar routing por severidade e equipe com integracao PagerDuty/Opsgenie mock.

**Passo 1:** Implementar client PagerDuty mock.

Crie `scripts/pagerduty_client.py`:

```python
"""
Client mock para PagerDuty Events API v2.
Envia alertas formatados como PagerDuty esperaria.
"""
import json
import hashlib
import requests
from datetime import datetime
from typing import Optional


class PagerDutyMockClient:
    """Client que envia eventos formatados como PagerDuty Events API v2."""

    def __init__(self, webhook_url: str = "http://localhost:5001/webhook/pagerduty",
                 routing_key: str = "mock-routing-key-aiops-lab"):
        self.webhook_url = webhook_url
        self.routing_key = routing_key

    def trigger(self, summary: str, source: str, severity: str,
                component: Optional[str] = None,
                group: Optional[str] = None,
                custom_details: Optional[dict] = None) -> dict:
        """Envia evento trigger (cria novo alerta/incidente)."""
        dedup_key = self._generate_dedup_key(summary, source)

        payload = {
            "routing_key": self.routing_key,
            "event_action": "trigger",
            "dedup_key": dedup_key,
            "payload": {
                "summary": summary,
                "source": source,
                "severity": severity,
                "component": component,
                "group": group,
                "timestamp": datetime.utcnow().isoformat() + "Z",
                "custom_details": custom_details or {},
            },
        }

        return self._send(payload)

    def acknowledge(self, dedup_key: str) -> dict:
        """Envia evento acknowledge."""
        payload = {
            "routing_key": self.routing_key,
            "event_action": "acknowledge",
            "dedup_key": dedup_key,
        }
        return self._send(payload)

    def resolve(self, dedup_key: str) -> dict:
        """Envia evento resolve."""
        payload = {
            "routing_key": self.routing_key,
            "event_action": "resolve",
            "dedup_key": dedup_key,
        }
        return self._send(payload)

    def _generate_dedup_key(self, summary: str, source: str) -> str:
        """Gera chave de dedup baseada em summary + source."""
        raw = f"{summary}|{source}"
        return hashlib.sha256(raw.encode()).hexdigest()[:32]

    def _send(self, payload: dict) -> dict:
        """Envia payload para webhook."""
        # Formatar como Alertmanager faria
        alertmanager_format = {
            "alerts": [{
                "status": "firing" if payload["event_action"] == "trigger" else "resolved",
                "labels": {
                    "alertname": payload.get("payload", {}).get("summary", "unknown"),
                    "severity": payload.get("payload", {}).get("severity", "info"),
                    "service": payload.get("payload", {}).get("source", "unknown"),
                    "team": payload.get("payload", {}).get("group", "default"),
                },
                "annotations": {
                    "summary": payload.get("payload", {}).get("summary", ""),
                },
            }]
        }

        try:
            resp = requests.post(self.webhook_url, json=alertmanager_format, timeout=5)
            return {
                "status": "success",
                "dedup_key": payload.get("dedup_key", ""),
                "http_status": resp.status_code,
            }
        except Exception as e:
            return {"status": "error", "message": str(e)}


if __name__ == "__main__":
    client = PagerDutyMockClient()

    # Simular fluxo de incidente
    print("=== Simulacao de Fluxo PagerDuty ===\n")

    # 1. Trigger
    result = client.trigger(
        summary="HighErrorRate em api-gateway: 15% de erros",
        source="api-gateway",
        severity="critical",
        component="api",
        group="platform",
        custom_details={
            "error_rate": "15%",
            "affected_endpoints": ["/api/orders", "/api/payments"],
            "started_at": datetime.utcnow().isoformat(),
        }
    )
    print(f"TRIGGER: {result}")
    dedup_key = result["dedup_key"]

    # 2. Acknowledge
    ack_result = client.acknowledge(dedup_key)
    print(f"ACK:     {ack_result}")

    # 3. Resolve
    resolve_result = client.resolve(dedup_key)
    print(f"RESOLVE: {resolve_result}")

    print(f"\nVerifique stats: curl http://localhost:5001/stats")
```

**Passo 2:** Executar o client.

```bash
cd ~/aiops-labs/semana-03/scripts
python3 pagerduty_client.py
```

**Passo 3:** Verificar stats do webhook receiver.

```bash
curl -s http://localhost:5001/stats | python3 -m json.tool
```

### BREAK (20 min)

**Cenario:** Enviar alerta critico para equipe errada e diagnosticar.

1. Envie manualmente um alerta com `team: backend` mas `severity: critical`
2. Verifique qual receiver recebeu (deveria ser `pagerduty-critical` por causa do severity match primeiro)
3. Mude a ordem das rotas no Alertmanager para que `team` tenha prioridade sobre `severity`
4. Recarregue e teste novamente

```bash
# Recarregar Alertmanager apos mudar config
curl -X POST http://localhost:9093/-/reload
```

### EXPLAIN (5 min)

Sem abrir docs:

- Como routing errado causa alert fatigue?
- Qual a ordem de avaliacao de rotas no Alertmanager?
- O que e `continue` e quando usar true vs. false?

### REFINE (15 min)

Adicione um receiver especifico para alertas de SLO que envia tanto para PagerDuty quanto para Slack (usando `continue: true`).

---

## Dia 4 — Tempestade de Alertas: Simulacao e Defesa

### READ (20 min)

Reler `deep-learning-applications-in-operations-research.pdf` Cap. 9 sobre deteccao baseada em anomalia.

**Extrair:**
1. O que e uma tempestade de alertas (alert storm)?
2. Como cascading failures geram explosao de alertas?
3. Tecnicas para separar sinal de ruido durante storm

### BUILD (40 min)

**Objetivo:** Simular tempestade de alertas (cascading failure) e medir signal-to-noise.

**Passo 1:** Criar simulador de alert storm.

Crie `scripts/alert_storm.py`:

```python
"""
Simulador de tempestade de alertas causada por cascading failure.

Cenario: banco de dados primario fica lento, causando:
1. DBConnectionPoolExhausted (causa raiz)
2. HighLatencyP99 em todos os servicos que dependem (sintoma)
3. HighErrorRate em servicos upstream (sintoma)
4. QueueBacklog em workers (sintoma)
5. SLOBudgetBurning (sintoma)
6. HighCPU em servicos tentando retry (ruido)
7. HighMemory em servicos acumulando requests (ruido)
"""
import requests
import time
import json
from datetime import datetime


ALERTMANAGER_URL = "http://localhost:9093/api/v2/alerts"


def send_alert(alertname: str, severity: str, service: str,
               team: str, summary: str, extra_labels: dict = None):
    """Envia um alerta diretamente ao Alertmanager."""
    labels = {
        "alertname": alertname,
        "severity": severity,
        "service": service,
        "team": team,
    }
    if extra_labels:
        labels.update(extra_labels)

    alert = {
        "labels": labels,
        "annotations": {
            "summary": summary,
            "description": f"Alerta simulado para lab de alert storm",
        },
        "startsAt": datetime.utcnow().isoformat() + "Z",
    }

    try:
        resp = requests.post(ALERTMANAGER_URL, json=[alert], timeout=5)
        return resp.status_code == 200
    except Exception as e:
        print(f"Erro enviando alerta: {e}")
        return False


def simulate_cascading_failure():
    """Simula cascading failure com timeline realista."""
    print("=== SIMULACAO: Cascading Failure ===\n")

    timeline = [
        # T+0: Causa raiz
        (0, "DBConnectionPoolExhausted", "critical", "db-primary", "platform",
         "Connection pool esgotado no DB primario"),

        # T+15s: Primeiros sintomas
        (15, "HighLatencyP99", "warning", "api-gateway", "platform",
         "P99 > 5s no api-gateway"),
        (15, "HighLatencyP99", "warning", "payment-svc", "backend",
         "P99 > 3s no payment-svc"),

        # T+30s: Erros comecam
        (30, "HighErrorRate", "critical", "api-gateway", "platform",
         "Error rate 25% no api-gateway"),
        (30, "HighErrorRate", "critical", "payment-svc", "backend",
         "Error rate 15% no payment-svc"),

        # T+45s: Efeitos secundarios
        (45, "QueueBacklog", "warning", "worker-queue", "backend",
         "Fila com 50k mensagens pendentes"),
        (45, "SLOBudgetBurning", "critical", "api-gateway", "platform",
         "Error budget sendo consumido 20x"),
        (45, "HighCPU", "warning", "api-gateway", "platform",
         "CPU 95% no api-gateway (retries)"),

        # T+60s: Mais ruido
        (60, "HighMemory", "warning", "api-gateway", "platform",
         "Memoria 88% (requests acumulando)"),
        (60, "HighMemory", "warning", "payment-svc", "backend",
         "Memoria 82% (connections acumulando)"),
        (60, "PodRestart", "info", "worker-queue", "backend",
         "Pod worker reiniciou por timeout"),
        (60, "HighCPU", "warning", "payment-svc", "backend",
         "CPU 90% no payment-svc"),

        # T+90s: Cascading continua
        (90, "HighErrorRate", "critical", "inventory-svc", "backend",
         "Error rate 30% no inventory-svc"),
        (90, "PodRestart", "info", "inventory-svc", "backend",
         "Pod inventory reiniciou por OOM"),
        (90, "HighLatencyP99", "warning", "inventory-svc", "backend",
         "P99 > 8s no inventory-svc"),

        # T+120s: Mais pods caindo
        (120, "PodRestart", "info", "api-gateway", "platform",
         "Pod api-gateway reiniciou"),
        (120, "AppDown", "critical", "inventory-svc", "backend",
         "inventory-svc completamente fora"),
    ]

    total_alerts = len(timeline)
    sent = 0
    start_time = time.time()

    for delay, alertname, severity, service, team, summary in timeline:
        # Esperar ate o momento correto
        elapsed = time.time() - start_time
        if elapsed < delay:
            time.sleep(delay - elapsed)

        success = send_alert(alertname, severity, service, team, summary)
        sent += 1
        status = "OK" if success else "FAIL"
        print(f"  T+{delay:3d}s [{status}] {severity:8s} | {alertname:30s} | {service}")

    print(f"\n=== Tempestade completa: {sent}/{total_alerts} alertas enviados ===")

    # Analise
    print(f"\n=== Analise da Tempestade ===")
    root_cause = [t for t in timeline if "Pool" in t[1] or "DiskFull" in t[1]]
    symptoms = [t for t in timeline if "HighError" in t[1] or "HighLatency" in t[1]
                or "SLO" in t[1] or "Queue" in t[1]]
    noise = [t for t in timeline if "CPU" in t[1] or "Memory" in t[1]
             or "Restart" in t[1]]

    print(f"  Causa raiz:   {len(root_cause)} alertas")
    print(f"  Sintomas:     {len(symptoms)} alertas")
    print(f"  Ruido:        {len(noise)} alertas")
    print(f"  Signal-to-noise: {len(root_cause)}/{total_alerts} = "
          f"{len(root_cause)/total_alerts*100:.0f}%")
    print(f"\n  Para operador: dos {total_alerts} alertas recebidos, "
          f"apenas {len(root_cause)} indicam a causa real.")


if __name__ == "__main__":
    simulate_cascading_failure()

    print(f"\nVerifique:")
    print(f"  Alertmanager: http://localhost:9093")
    print(f"  Webhook stats: curl http://localhost:5001/stats")
```

**Passo 2:** Executar a simulacao.

```bash
cd ~/aiops-labs/semana-03/scripts
python3 alert_storm.py
```

**Passo 3:** Analisar o que chegou ao webhook receiver.

```bash
# Stats gerais
curl -s http://localhost:5001/stats | python3 -m json.tool

# Alertas detalhados
cat /tmp/received_alerts.jsonl 2>/dev/null | python3 -c "
import json, sys
alerts = [json.loads(line) for line in sys.stdin]
print(f'Total alertas recebidos pelo receiver: {len(alerts)}')
print()
by_receiver = {}
for a in alerts:
    r = a['receiver']
    by_receiver[r] = by_receiver.get(r, 0) + 1
print('Por receiver:')
for r, c in by_receiver.items():
    print(f'  {r}: {c}')
print()
by_severity = {}
for a in alerts:
    s = a['severity']
    by_severity[s] = by_severity.get(s, 0) + 1
print('Por severidade:')
for s, c in by_severity.items():
    print(f'  {s}: {c}')
"
```

**Passo 4:** Verificar se as regras de inhibition funcionaram.

Com a configuracao de inhibition que criamos:
- `DBConnectionPoolExhausted` deve suprimir `HighLatency` e `HighErrorRate` do mesmo servico
- `AppDown` deve suprimir warnings do mesmo servico

Verifique quantos alertas foram suprimidos vs. quantos chegaram ao receiver.

### BREAK (20 min)

**Cenario:** Verificar se alertas criticos se perdem na tempestade.

1. Verifique se `DBConnectionPoolExhausted` chegou ao PagerDuty mock
2. Se as inhibitions estiverem erradas, todos os alertas chegam sem filtragem
3. Conte quantos alertas o on-call receberia sem vs. com inhibition

```bash
# Alertas ativos no Alertmanager agora
curl -s http://localhost:9093/api/v2/alerts | python3 -c "
import json, sys
alerts = json.load(sys.stdin)
print(f'Alertas ativos: {len(alerts)}')
for a in alerts:
    labels = a.get('labels', {})
    inhibited = a.get('status', {}).get('inhibitedBy', [])
    state = 'INHIBITED' if inhibited else 'ACTIVE'
    print(f'  [{state}] {labels.get(\"alertname\", \"?\")} | '
          f'{labels.get(\"service\", \"?\")} | {labels.get(\"severity\", \"?\")}')
"
```

### EXPLAIN (5 min)

Sem abrir docs:

- O que separa um bom alert design de um ruim?
- Em uma cascading failure com 17 alertas, quantos o on-call deveria ver?
- Como inhibition reduz ruido sem perder informacao?

### REFINE (15 min)

Adicione silencing temporario para alertas de deploy: quando um deploy esta em andamento (webhook do GitHub), silenciar alertas info e warning por 10 minutos.

---

## Dia 5 — Redesign Completo: Atingir 40% de Reducao

### READ (20 min)

Reler notas dos dias anteriores. Consolidar aprendizado.

**Extrair:**
1. Quais alertas do historico sao puro ruido e podem ser eliminados?
2. Quais thresholds estao errados e geram falsos positivos?
3. Quais alertas faltam (gaps na cobertura)?

### BUILD (40 min)

**Objetivo:** Redesenhar alertas para atingir 40% ou mais de reducao de ruido.

**Passo 1:** Calcular baseline.

```python
"""
Calcular baseline e propor redesign de alertas.
"""
import pandas as pd

# Carregar historico
df = pd.read_csv("../data/alert_history.csv")

# Baseline
total = len(df)
noise = df[df["category"] == "noise"]
actionable = df[df["is_actionable"]]
incidents = df[df["incident_id"].notna()]

print("=== BASELINE ===")
print(f"Total alertas (7 dias): {total}")
print(f"Ruido:                   {len(noise)} ({len(noise)/total*100:.0f}%)")
print(f"Acionaveis:              {len(actionable)} ({len(actionable)/total*100:.0f}%)")
print(f"Com incidente:           {len(incidents)} ({len(incidents)/total*100:.0f}%)")

unique_incidents = df["incident_id"].dropna().nunique()
print(f"Alert-to-incident:       {total}:{unique_incidents} = "
      f"{total/unique_incidents:.1f}:1")

# Proposta de redesign
print("\n=== PROPOSTA DE REDESIGN ===")
proposals = []

# 1. Eliminar alertas de ruido que NUNCA geram incidente
noise_never_incident = noise.groupby("alert_name").apply(
    lambda g: g["incident_id"].isna().all()
)
pure_noise = noise_never_incident[noise_never_incident].index.tolist()
pure_noise_count = noise[noise["alert_name"].isin(pure_noise)].shape[0]
print(f"\n1. Eliminar alertas de ruido puro: {pure_noise}")
print(f"   Reducao: {pure_noise_count} alertas ({pure_noise_count/total*100:.0f}%)")
proposals.append(pure_noise_count)

# 2. Aumentar thresholds de alertas com muitos falsos positivos
for name in df["alert_name"].unique():
    subset = df[df["alert_name"] == name]
    fp_rate = subset["incident_id"].isna().sum() / len(subset)
    if fp_rate > 0.8 and len(subset) > 10:
        potential_reduction = int(len(subset) * 0.5)
        print(f"\n2. Ajustar threshold de '{name}' "
              f"(FP rate: {fp_rate:.0%}, volume: {len(subset)})")
        print(f"   Reducao estimada: {potential_reduction} alertas")
        proposals.append(potential_reduction)

# Total
total_reduction = sum(proposals)
print(f"\n=== RESULTADO ===")
print(f"Reducao total estimada: {total_reduction} alertas "
      f"({total_reduction/total*100:.0f}%)")
print(f"Meta: >= 40%")
print(f"Atingiu? {'SIM' if total_reduction/total >= 0.4 else 'NAO - ajustar proposta'}")
```

**Passo 2:** Implementar o redesign nas regras de alerta.

Atualize `configs/alert-rules.yml` com:
- Remocao de alertas de ruido puro (ex: `GCPauseLong`)
- Aumento de thresholds (ex: `HighCPU` de 80% para 95%)
- Addicao de `for:` mais longo para alertas transientes
- Inhibition rules mais especificas

**Passo 3:** Medir o resultado.

Simule novamente 7 dias com o novo design e compare:

```python
# Antes: X alertas, Y% ruido, Z:1 ratio
# Depois: X' alertas, Y'% ruido, Z':1 ratio
# Reducao: (X - X') / X * 100 >= 40%?
```

### BREAK (20 min)

**Cenario:** Verificar que incidentes reais ainda sao detectados.

1. Simule cada tipo de incidente real (DB down, OOM, disk full)
2. Verifique que todos geram alerta
3. Se algum foi perdido pelo redesign, corrija

### EXPLAIN (5 min)

Sem abrir docs, explique para um gestor nao tecnico:

- Por que menos alertas significa melhor operacao?
- O que e o custo de um falso positivo em termos humanos?
- Como voce garante que reducao de ruido nao significa ignorar problemas?

### REFINE (15 min)

Crie um relatorio automatizado de qualidade de alertas que roda semanalmente:

```python
def weekly_alert_quality_report(history: list[dict]) -> str:
    """
    Gera relatorio semanal de qualidade de alertas.
    Metricas: alert-to-incident ratio, FPR, top 5 noisiest alerts,
    alerts sem acao em > 30 dias.
    """
    # Implementar
    pass
```

---

## Checkpoint de Validacao — Semana 03

Antes de avancar para a Semana 04, confirme:

- [ ] Alertmanager operacional com routing, grouping e inhibition configurados
- [ ] Webhook receiver mock funcionando como substituto de PagerDuty/Opsgenie
- [ ] Alert-to-incident ratio calculado e documentado
- [ ] Simulacao de alert storm executada e analisada
- [ ] Redesign de alertas atingindo 40% ou mais de reducao de ruido
- [ ] Zero incidentes reais perdidos apos redesign
- [ ] Responder sem docs: "O que e alert-to-incident ratio e por que importa?"
- [ ] Responder sem docs: "Diferenca entre deduplication, correlation e suppression?"

**Se faltou algum item:** repita o lab correspondente antes de prosseguir.
