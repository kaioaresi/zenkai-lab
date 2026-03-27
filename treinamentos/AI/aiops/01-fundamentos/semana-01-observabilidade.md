# Semana 01 — Observabilidade: A Fundacao

> Observabilidade nao e monitoramento com nome bonito. E a capacidade de fazer perguntas novas ao sistema sem precisar instrumentar de novo.

---

## Objetivo Mensuravel

Ao final desta semana, voce sera capaz de:

- Operar stack completo de observabilidade (Prometheus + Grafana + Loki + Promtail + OTel Collector)
- Operar stack completo de observabilidade (Prometheus + Grafana + Loki + Promtail + Tempo + OTel Collector)
- Instrumentar aplicacao Python com OpenTelemetry (metricas + traces + logs unificados)
- Correlacionar trace + log + metrica do mesmo request em dashboard unico
- Criar SLOs funcionais e diagnosticar violacoes
- Diagnosticar e corrigir cardinality explosion no Prometheus

---

## Input Minimo (Leitura Pre-Lab)

| PDF | Secao | Ideias a Extrair |
|-----|-------|-----------------|
| `observability-engineering.pdf` | Cap. 1, 2, 4 | (1) Observabilidade != monitoramento (2) Queries ad-hoc como diferencial (3) Relacao com DevOps/SRE |
| `observability-engineering.pdf` | Cap. 5, 6, 7 | (1) Eventos estruturados como unidade (2) Traces como narrativa (3) OTel como padrao |

**Localizacao:** `~/Documentos/livros/livros/devops-e-sre/observability-engineering.pdf`

**Docs oficiais (consultar durante labs, nao antes):**
- Prometheus Data Model: https://prometheus.io/docs/concepts/data_model/
- Loki Labels: https://grafana.com/docs/loki/latest/get-started/labels/
- OTel Python SDK: https://opentelemetry.io/docs/languages/python/

---

## Infraestrutura Base

Este Docker Compose sera usado ao longo de toda a semana. Crie o diretorio de trabalho:

```bash
mkdir -p ~/aiops-labs/semana-01/{configs,app,dashboards}
cd ~/aiops-labs/semana-01
```

### docker-compose.yml

```yaml
version: "3.8"

services:
  # --- App simulada ---
  app:
    build: ./app
    ports:
      - "8000:8000"
    environment:
      - OTEL_EXPORTER_OTLP_ENDPOINT=http://otel-collector:4317
      - OTEL_SERVICE_NAME=aiops-demo-app
      - OTEL_RESOURCE_ATTRIBUTES=service.version=1.0.0,deployment.environment=lab
    depends_on:
      - otel-collector
    networks:
      - observability

  # --- Prometheus ---
  prometheus:
    image: prom/prometheus:v2.51.0
    ports:
      - "9090:9090"
    volumes:
      - ./configs/prometheus.yml:/etc/prometheus/prometheus.yml
      - ./configs/alert-rules.yml:/etc/prometheus/alert-rules.yml
      - prometheus-data:/prometheus
    command:
      - "--config.file=/etc/prometheus/prometheus.yml"
      - "--storage.tsdb.retention.time=7d"
      - "--web.enable-lifecycle"
    networks:
      - observability

  # --- Grafana ---
  grafana:
    image: grafana/grafana:10.4.0
    ports:
      - "3000:3000"
    environment:
      - GF_SECURITY_ADMIN_PASSWORD=aiops2024
      - GF_AUTH_ANONYMOUS_ENABLED=true
      - GF_AUTH_ANONYMOUS_ORG_ROLE=Admin
    volumes:
      - grafana-data:/var/lib/grafana
    depends_on:
      - prometheus
      - loki
    networks:
      - observability

  # --- Loki ---
  loki:
    image: grafana/loki:2.9.6
    ports:
      - "3100:3100"
    volumes:
      - ./configs/loki-config.yml:/etc/loki/local-config.yaml
      - loki-data:/loki
    command: -config.file=/etc/loki/local-config.yaml
    networks:
      - observability

  # --- Promtail ---
  promtail:
    image: grafana/promtail:2.9.6
    volumes:
      - ./configs/promtail-config.yml:/etc/promtail/config.yml
      - /var/log:/var/log:ro
      - promtail-positions:/tmp
    command: -config.file=/etc/promtail/config.yml
    depends_on:
      - loki
    networks:
      - observability

  # --- OTel Collector ---
  otel-collector:
    image: otel/opentelemetry-collector-contrib:0.96.0
    ports:
      - "4317:4317"   # gRPC OTLP
      - "4318:4318"   # HTTP OTLP
      - "8889:8889"   # Prometheus metrics exporter
    volumes:
      - ./configs/otel-collector-config.yml:/etc/otelcol/config.yaml
    command: ["--config", "/etc/otelcol/config.yaml"]
    depends_on:
      - prometheus
      - loki
    networks:
      - observability

volumes:
  prometheus-data:
  grafana-data:
  loki-data:
  promtail-positions:

networks:
  observability:
    driver: bridge
```

---

## Configuracoes Base

### configs/prometheus.yml

```yaml
global:
  scrape_interval: 15s
  evaluation_interval: 15s

rule_files:
  - "alert-rules.yml"

scrape_configs:
  - job_name: "prometheus"
    static_configs:
      - targets: ["localhost:9090"]

  - job_name: "otel-collector"
    static_configs:
      - targets: ["otel-collector:8889"]

  - job_name: "app"
    static_configs:
      - targets: ["app:8000"]
```

### configs/loki-config.yml

```yaml
auth_enabled: false

server:
  http_listen_port: 3100

common:
  path_prefix: /loki
  storage:
    filesystem:
      chunks_directory: /loki/chunks
      rules_directory: /loki/rules
  replication_factor: 1
  ring:
    kvstore:
      store: inmemory

schema_config:
  configs:
    - from: 2020-10-24
      store: tsdb
      object_store: filesystem
      schema: v13
      index:
        prefix: index_
        period: 24h

limits_config:
  reject_old_samples: true
  reject_old_samples_max_age: 168h
  max_entries_limit_per_query: 5000
```

### configs/promtail-config.yml

```yaml
server:
  http_listen_port: 9080
  grpc_listen_port: 0

positions:
  filename: /tmp/positions.yaml

clients:
  - url: http://loki:3100/loki/api/v1/push

scrape_configs:
  - job_name: system
    static_configs:
      - targets:
          - localhost
        labels:
          job: varlogs
          __path__: /var/log/*log

  - job_name: app
    static_configs:
      - targets:
          - localhost
        labels:
          job: aiops-app
          environment: lab
          __path__: /var/log/app/*.log
```

### configs/otel-collector-config.yml

```yaml
receivers:
  otlp:
    protocols:
      grpc:
        endpoint: 0.0.0.0:4317
      http:
        endpoint: 0.0.0.0:4318

processors:
  batch:
    timeout: 5s
    send_batch_size: 1024

  resource:
    attributes:
      - key: environment
        value: lab
        action: upsert

exporters:
  prometheusremotewrite:
    endpoint: "http://prometheus:9090/api/v1/write"

  loki:
    endpoint: "http://loki:3100/loki/api/v1/push"

  debug:
    verbosity: detailed

service:
  pipelines:
    metrics:
      receivers: [otlp]
      processors: [batch, resource]
      exporters: [prometheusremotewrite, debug]
    logs:
      receivers: [otlp]
      processors: [batch, resource]
      exporters: [loki, debug]
    traces:
      receivers: [otlp]
      processors: [batch, resource]
      exporters: [debug]
```

---

## Aplicacao Python Instrumentada

### app/Dockerfile

```dockerfile
FROM python:3.11-slim

WORKDIR /app
COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt
COPY . .

EXPOSE 8000
CMD ["python", "main.py"]
```

### app/requirements.txt

```
flask==3.0.2
opentelemetry-api==1.23.0
opentelemetry-sdk==1.23.0
opentelemetry-exporter-otlp==1.23.0
opentelemetry-instrumentation-flask==0.44b0
opentelemetry-instrumentation-requests==0.44b0
prometheus-client==0.20.0
requests==2.31.0
```

### app/main.py

```python
import time
import random
import logging
import json
from datetime import datetime

from flask import Flask, request, jsonify
from prometheus_client import (
    Counter, Histogram, Gauge,
    generate_latest, CONTENT_TYPE_LATEST
)

from opentelemetry import trace
from opentelemetry.sdk.trace import TracerProvider
from opentelemetry.sdk.trace.export import BatchSpanProcessor
from opentelemetry.exporter.otlp.proto.grpc.trace_exporter import OTLPSpanExporter
from opentelemetry.sdk.resources import Resource
from opentelemetry.instrumentation.flask import FlaskInstrumentor
from opentelemetry.trace import StatusCode

import os

# --- Configuracao de Logging Estruturado ---
class StructuredFormatter(logging.Formatter):
    def format(self, record):
        log_entry = {
            "timestamp": datetime.utcnow().isoformat() + "Z",
            "level": record.levelname,
            "message": record.getMessage(),
            "service": "aiops-demo-app",
            "module": record.module,
        }
        # Adicionar trace context se disponivel
        span = trace.get_current_span()
        if span.is_recording():
            ctx = span.get_span_context()
            log_entry["trace_id"] = format(ctx.trace_id, "032x")
            log_entry["span_id"] = format(ctx.span_id, "016x")
        return json.dumps(log_entry)

handler = logging.StreamHandler()
handler.setFormatter(StructuredFormatter())
logger = logging.getLogger("aiops-app")
logger.addHandler(handler)
logger.setLevel(logging.INFO)

# --- Configuracao OTel ---
resource = Resource.create({
    "service.name": os.getenv("OTEL_SERVICE_NAME", "aiops-demo-app"),
    "service.version": "1.0.0",
    "deployment.environment": "lab",
})

tracer_provider = TracerProvider(resource=resource)
otlp_exporter = OTLPSpanExporter(
    endpoint=os.getenv("OTEL_EXPORTER_OTLP_ENDPOINT", "http://localhost:4317"),
    insecure=True
)
tracer_provider.add_span_processor(BatchSpanProcessor(otlp_exporter))
trace.set_tracer_provider(tracer_provider)
tracer = trace.get_tracer(__name__)

# --- Metricas Prometheus ---
REQUEST_COUNT = Counter(
    "app_requests_total",
    "Total de requests",
    ["method", "endpoint", "status"]
)

REQUEST_LATENCY = Histogram(
    "app_request_duration_seconds",
    "Latencia dos requests em segundos",
    ["endpoint"],
    buckets=[0.01, 0.05, 0.1, 0.25, 0.5, 1.0, 2.5, 5.0]
)

ACTIVE_REQUESTS = Gauge(
    "app_active_requests",
    "Requests ativos no momento"
)

ERROR_COUNT = Counter(
    "app_errors_total",
    "Total de erros",
    ["endpoint", "error_type"]
)

# --- Flask App ---
app = Flask(__name__)
FlaskInstrumentor().instrument_app(app)


@app.route("/health")
def health():
    return jsonify({"status": "healthy", "timestamp": datetime.utcnow().isoformat()})


@app.route("/api/orders", methods=["POST"])
def create_order():
    ACTIVE_REQUESTS.inc()
    start_time = time.time()

    with tracer.start_as_current_span("create_order") as span:
        try:
            # Simular processamento
            processing_time = random.uniform(0.01, 0.5)

            # 10% de chance de latencia alta
            if random.random() < 0.10:
                processing_time = random.uniform(2.0, 5.0)
                span.set_attribute("slow_request", True)
                logger.warning("Latencia alta detectada no processamento de pedido")

            time.sleep(processing_time)

            # 5% de chance de erro
            if random.random() < 0.05:
                raise ValueError("Falha na validacao do pedido")

            order_id = f"ORD-{random.randint(1000, 9999)}"
            span.set_attribute("order.id", order_id)
            logger.info(f"Pedido criado com sucesso: {order_id}")

            REQUEST_COUNT.labels(
                method="POST", endpoint="/api/orders", status="200"
            ).inc()

            return jsonify({"order_id": order_id, "status": "created"}), 201

        except ValueError as e:
            span.set_status(StatusCode.ERROR, str(e))
            span.record_exception(e)
            ERROR_COUNT.labels(endpoint="/api/orders", error_type="validation").inc()
            REQUEST_COUNT.labels(
                method="POST", endpoint="/api/orders", status="400"
            ).inc()
            logger.error(f"Erro de validacao: {e}")
            return jsonify({"error": str(e)}), 400

        except Exception as e:
            span.set_status(StatusCode.ERROR, str(e))
            span.record_exception(e)
            ERROR_COUNT.labels(endpoint="/api/orders", error_type="internal").inc()
            REQUEST_COUNT.labels(
                method="POST", endpoint="/api/orders", status="500"
            ).inc()
            logger.error(f"Erro interno: {e}")
            return jsonify({"error": "Internal server error"}), 500

        finally:
            duration = time.time() - start_time
            REQUEST_LATENCY.labels(endpoint="/api/orders").observe(duration)
            ACTIVE_REQUESTS.dec()


@app.route("/api/orders/<order_id>", methods=["GET"])
def get_order(order_id):
    ACTIVE_REQUESTS.inc()
    start_time = time.time()

    with tracer.start_as_current_span("get_order") as span:
        try:
            span.set_attribute("order.id", order_id)
            time.sleep(random.uniform(0.005, 0.1))

            # 3% de chance de nao encontrar
            if random.random() < 0.03:
                logger.warning(f"Pedido nao encontrado: {order_id}")
                REQUEST_COUNT.labels(
                    method="GET", endpoint="/api/orders", status="404"
                ).inc()
                return jsonify({"error": "Order not found"}), 404

            logger.info(f"Pedido consultado: {order_id}")
            REQUEST_COUNT.labels(
                method="GET", endpoint="/api/orders", status="200"
            ).inc()

            return jsonify({
                "order_id": order_id,
                "status": "completed",
                "total": round(random.uniform(10.0, 500.0), 2)
            })

        finally:
            duration = time.time() - start_time
            REQUEST_LATENCY.labels(endpoint="/api/orders").observe(duration)
            ACTIVE_REQUESTS.dec()


@app.route("/metrics")
def metrics():
    return generate_latest(), 200, {"Content-Type": CONTENT_TYPE_LATEST}


if __name__ == "__main__":
    logger.info("Iniciando aiops-demo-app na porta 8000")
    app.run(host="0.0.0.0", port=8000, debug=False)
```

### app/load_generator.py

Script para gerar carga e simular trafego real:

```python
"""
Gerador de carga para a app demo.
Uso: python load_generator.py
"""
import requests
import random
import time
import sys

BASE_URL = "http://localhost:8000"

def generate_normal_traffic():
    """Trafego normal: mix de POST e GET."""
    if random.random() < 0.6:
        requests.post(f"{BASE_URL}/api/orders", timeout=10)
    else:
        order_id = f"ORD-{random.randint(1000, 9999)}"
        requests.get(f"{BASE_URL}/api/orders/{order_id}", timeout=10)

def generate_spike():
    """Spike de trafego: 20 requests rapidos."""
    print("[SPIKE] Gerando spike de trafego...")
    for _ in range(20):
        requests.post(f"{BASE_URL}/api/orders", timeout=10)
        time.sleep(0.05)

def main():
    print("Iniciando gerador de carga...")
    print(f"Target: {BASE_URL}")
    print("Ctrl+C para parar\n")

    request_count = 0
    while True:
        try:
            generate_normal_traffic()
            request_count += 1

            # A cada 100 requests, 20% de chance de spike
            if request_count % 100 == 0 and random.random() < 0.2:
                generate_spike()

            # Intervalo entre requests: 0.1 a 1.0s
            time.sleep(random.uniform(0.1, 1.0))

            if request_count % 50 == 0:
                print(f"[INFO] {request_count} requests enviados")

        except requests.exceptions.ConnectionError:
            print("[ERRO] App nao disponivel. Tentando novamente em 5s...")
            time.sleep(5)
        except KeyboardInterrupt:
            print(f"\nParado. Total: {request_count} requests.")
            sys.exit(0)

if __name__ == "__main__":
    main()
```

---

## Dia 1 — Prometheus + Grafana: Metricas e Alertas

### READ (20 min)

Ler `observability-engineering.pdf` Cap. 1 e 2.

**Extrair:**
1. Qual a diferenca entre monitoramento e observabilidade?
2. Por que dashboards pre-definidos sao insuficientes?
3. O que significa "fazer perguntas que voce nao sabia que ia fazer"?

### BUILD (40 min)

**Objetivo:** Subir Prometheus + Grafana, conectar a app e criar 5 alertas com thresholds reais.

**Passo 1:** Criar a estrutura de arquivos descrita acima.

```bash
mkdir -p ~/aiops-labs/semana-01/{configs,app}
cd ~/aiops-labs/semana-01
```

Copie todos os arquivos de configuracao listados nas secoes anteriores.

**Passo 2:** Criar as regras de alerta.

Crie `configs/alert-rules.yml`:

```yaml
groups:
  - name: app_alerts
    rules:
      # Alerta 1: Taxa de erro alta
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
        annotations:
          summary: "Taxa de erro acima de 5%"
          description: "Taxa atual: {{ $value | humanizePercentage }}"
          runbook: "https://wiki.internal/runbooks/high-error-rate"

      # Alerta 2: Latencia P99 alta
      - alert: HighLatencyP99
        expr: |
          histogram_quantile(0.99,
            sum(rate(app_request_duration_seconds_bucket[5m])) by (le, endpoint)
          ) > 2.0
        for: 3m
        labels:
          severity: warning
          team: platform
        annotations:
          summary: "Latencia P99 acima de 2s"
          description: "P99 atual: {{ $value }}s no endpoint {{ $labels.endpoint }}"

      # Alerta 3: Requests ativos acumulando
      - alert: HighActiveRequests
        expr: app_active_requests > 50
        for: 1m
        labels:
          severity: warning
          team: platform
        annotations:
          summary: "Mais de 50 requests ativos simultaneos"

      # Alerta 4: App down
      - alert: AppDown
        expr: up{job="app"} == 0
        for: 30s
        labels:
          severity: critical
          team: platform
        annotations:
          summary: "Aplicacao fora do ar"
          description: "O target {{ $labels.instance }} nao esta respondendo"

      # Alerta 5: Sem requests (possivel problema de rede/deploy)
      - alert: NoTraffic
        expr: |
          sum(rate(app_requests_total[5m])) == 0
        for: 5m
        labels:
          severity: warning
          team: platform
        annotations:
          summary: "Nenhum trafego nos ultimos 5 minutos"
```

**Passo 3:** Subir o stack.

```bash
cd ~/aiops-labs/semana-01
docker compose up -d
```

**Passo 4:** Verificar que tudo subiu.

```bash
# Verificar containers
docker compose ps

# Testar Prometheus
curl -s http://localhost:9090/-/healthy

# Testar Grafana
curl -s http://localhost:3000/api/health

# Testar app
curl -s http://localhost:8000/health

# Gerar algum trafego
for i in $(seq 1 20); do
  curl -s -X POST http://localhost:8000/api/orders > /dev/null
  sleep 0.2
done
```

**Passo 5:** Configurar Grafana.

1. Acesse http://localhost:3000 (admin / aiops2024)
2. Va em Connections > Data Sources > Add data source
3. Adicione Prometheus: URL `http://prometheus:9090`
4. Teste e salve

**Passo 6:** Explorar metricas no Prometheus.

Acesse http://localhost:9090 e execute estas queries PromQL:

```promql
# Taxa de requests por segundo
rate(app_requests_total[5m])

# Taxa de erro como percentual
sum(rate(app_requests_total{status=~"5.."}[5m])) / sum(rate(app_requests_total[5m]))

# Latencia P50 e P99
histogram_quantile(0.50, sum(rate(app_request_duration_seconds_bucket[5m])) by (le))
histogram_quantile(0.99, sum(rate(app_request_duration_seconds_bucket[5m])) by (le))

# Requests ativos agora
app_active_requests
```

**Passo 7:** Verificar que os alertas estao carregados.

```bash
curl -s http://localhost:9090/api/v1/rules | python3 -m json.tool | head -50
```

### BREAK (20 min)

**Cenario:** Corrompa um alerta e diagnostique.

1. Edite `configs/alert-rules.yml` e introduza um erro de sintaxe no alerta `HighErrorRate`:

```yaml
      # Mude a expressao para algo invalido
      - alert: HighErrorRate
        expr: sum(rate(app_requests_total{status=~"5.."}[5m]) /   # parentese faltando
```

2. Recarregue o Prometheus:

```bash
curl -X POST http://localhost:9090/-/reload
```

3. Verifique o status:

```bash
# Verificar se ha erro nas rules
curl -s http://localhost:9090/api/v1/rules | python3 -c "
import json, sys
data = json.load(sys.stdin)
for group in data.get('data', {}).get('groups', []):
    print(f\"Group: {group['name']}, Rules: {len(group.get('rules', []))}\")
    if group.get('lastError'):
        print(f\"  ERRO: {group['lastError']}\")
"
```

4. Verifique os logs do Prometheus:

```bash
docker compose logs prometheus | tail -20
```

5. Corrija o erro e recarregue novamente. Confirme que todos os 5 alertas voltaram.

### EXPLAIN (5 min)

Sem abrir documentacao, responda por escrito:

- O que e um SLO e por que e diferente de SLA?
- Por que `rate()` precisa de um range vector e nao funciona com instant vector?
- Qual o risco de usar `for: 0s` em um alerta critico?

### REFINE (15 min)

Adicione um sexto alerta que monitore o error budget:

```yaml
      # Alerta 6: Error budget consumido
      - alert: ErrorBudgetBurnRateHigh
        expr: |
          (
            1 - (
              sum(rate(app_requests_total{status=~"2.."}[1h]))
              /
              sum(rate(app_requests_total[1h]))
            )
          ) > (1 - 0.999) * 14.4
        for: 5m
        labels:
          severity: critical
          team: platform
        annotations:
          summary: "Error budget sendo consumido rapidamente"
          description: "Burn rate atual indica violacao de SLO de 99.9% em 1h"
```

---

## Dia 2 — Loki + Promtail: Logs Estruturados

### READ (20 min)

Ler `observability-engineering.pdf` Cap. 5 (Structured Events).

**Extrair:**
1. Por que eventos estruturados superam logs em texto livre?
2. Qual o papel de labels no Loki vs. campos no evento?
3. Trade-off: muitos labels vs. poucos labels no Loki?

### BUILD (40 min)

**Objetivo:** Configurar Loki + Promtail, agregar logs de 3 servicos com labels corretos.

**Passo 1:** Verificar que Loki esta operacional.

```bash
curl -s http://localhost:3100/ready
# Deve retornar "ready"
```

**Passo 2:** Adicionar Loki como data source no Grafana.

1. Grafana > Connections > Data Sources > Add
2. Selecione Loki, URL: `http://loki:3100`
3. Teste e salve

**Passo 3:** Criar 2 servicos adicionais simulados para ter 3 fontes de log.

Crie `app/svc_payment.py`:

```python
"""Servico simulado de pagamento que gera logs estruturados."""
import json
import time
import random
import logging
from datetime import datetime

logger = logging.getLogger("payment-svc")
handler = logging.StreamHandler()
logger.addHandler(handler)
logger.setLevel(logging.INFO)

def structured_log(level, message, **kwargs):
    entry = {
        "timestamp": datetime.utcnow().isoformat() + "Z",
        "level": level,
        "service": "payment-svc",
        "message": message,
        **kwargs
    }
    print(json.dumps(entry), flush=True)

def main():
    structured_log("INFO", "Payment service iniciado")
    while True:
        tx_id = f"TX-{random.randint(10000, 99999)}"
        amount = round(random.uniform(5.0, 1000.0), 2)

        structured_log("INFO", "Processando pagamento",
                       transaction_id=tx_id, amount=amount)

        time.sleep(random.uniform(0.1, 0.5))

        if random.random() < 0.08:
            structured_log("ERROR", "Falha no gateway de pagamento",
                           transaction_id=tx_id, error_code="GW_TIMEOUT",
                           amount=amount)
        elif random.random() < 0.03:
            structured_log("ERROR", "Cartao recusado",
                           transaction_id=tx_id, error_code="CARD_DECLINED",
                           amount=amount)
        else:
            structured_log("INFO", "Pagamento aprovado",
                           transaction_id=tx_id, amount=amount,
                           processing_time_ms=random.randint(50, 300))

        time.sleep(random.uniform(1.0, 3.0))

if __name__ == "__main__":
    main()
```

Crie `app/svc_inventory.py`:

```python
"""Servico simulado de inventario que gera logs estruturados."""
import json
import time
import random
from datetime import datetime

def structured_log(level, message, **kwargs):
    entry = {
        "timestamp": datetime.utcnow().isoformat() + "Z",
        "level": level,
        "service": "inventory-svc",
        "message": message,
        **kwargs
    }
    print(json.dumps(entry), flush=True)

def main():
    structured_log("INFO", "Inventory service iniciado")
    products = [f"PROD-{i:04d}" for i in range(1, 51)]

    while True:
        product = random.choice(products)
        action = random.choice(["reserve", "release", "check"])
        quantity = random.randint(1, 20)

        structured_log("INFO", f"Operacao de inventario: {action}",
                       product_id=product, action=action, quantity=quantity)

        time.sleep(random.uniform(0.05, 0.2))

        if action == "reserve" and random.random() < 0.05:
            structured_log("WARNING", "Estoque insuficiente",
                           product_id=product, requested=quantity,
                           available=random.randint(0, quantity - 1))
        elif random.random() < 0.02:
            structured_log("ERROR", "Falha de acesso ao banco de dados",
                           product_id=product, error="connection_timeout")

        time.sleep(random.uniform(0.5, 2.0))

if __name__ == "__main__":
    main()
```

**Passo 4:** Adicionar os servicos ao Docker Compose. Adicione ao `docker-compose.yml`:

```yaml
  payment-svc:
    image: python:3.11-slim
    volumes:
      - ./app:/app
    command: python /app/svc_payment.py
    labels:
      - "logging=structured"
      - "service=payment-svc"
    networks:
      - observability

  inventory-svc:
    image: python:3.11-slim
    volumes:
      - ./app:/app
    command: python /app/svc_inventory.py
    labels:
      - "logging=structured"
      - "service=inventory-svc"
    networks:
      - observability
```

**Passo 5:** Atualizar Promtail para capturar logs dos containers Docker.

Atualize `configs/promtail-config.yml`:

```yaml
server:
  http_listen_port: 9080
  grpc_listen_port: 0

positions:
  filename: /tmp/positions.yaml

clients:
  - url: http://loki:3100/loki/api/v1/push

scrape_configs:
  - job_name: docker
    docker_sd_configs:
      - host: unix:///var/run/docker.sock
        refresh_interval: 5s
    relabel_configs:
      - source_labels: ["__meta_docker_container_name"]
        target_label: "container"
      - source_labels: ["__meta_docker_container_label_service"]
        target_label: "service"
      - source_labels: ["__meta_docker_container_label_logging"]
        target_label: "logging_type"
```

Atualize o Promtail no compose para montar o socket Docker:

```yaml
  promtail:
    image: grafana/promtail:2.9.6
    volumes:
      - ./configs/promtail-config.yml:/etc/promtail/config.yml
      - /var/run/docker.sock:/var/run/docker.sock:ro
      - promtail-positions:/tmp
    command: -config.file=/etc/promtail/config.yml
    depends_on:
      - loki
    networks:
      - observability
```

**Passo 6:** Reiniciar stack e verificar logs no Grafana.

```bash
docker compose up -d
sleep 10

# Verificar que Loki esta recebendo logs
curl -s "http://localhost:3100/loki/api/v1/query?query={job=\"docker\"}" | python3 -m json.tool | head -30
```

**Passo 7:** Queries LogQL no Grafana Explore.

```logql
# Todos os logs do payment service
{service="payment-svc"}

# Apenas erros
{service="payment-svc"} |= "ERROR"

# Logs estruturados parseados
{service="payment-svc"} | json | level="ERROR"

# Contar erros por servico nos ultimos 5 min
sum by (service) (count_over_time({logging_type="structured"} | json | level="ERROR" [5m]))

# Filtrar por transaction_id especifico
{service="payment-svc"} | json | transaction_id="TX-12345"
```

### BREAK (20 min)

**Cenario:** Introduzir labels errados e observar o impacto.

1. Modifique o `svc_payment.py` para emitir labels dinamicos (alta cardinalidade):

```python
# ERRADO: label com valor unico por transacao
structured_log("INFO", "Processando pagamento",
               transaction_id=tx_id,  # Isso vira label no Loki se indexado
               unique_request_id=str(random.randint(1, 1000000)))  # Explosao
```

2. Observe o consumo de memoria do Loki:

```bash
docker stats loki --no-stream
```

3. Tente fazer uma query e observe a lentidao.

4. Corrija: mova valores de alta cardinalidade para dentro do log JSON (campos filtrados via `| json`), nao como labels do stream.

### EXPLAIN (5 min)

Sem abrir docs, responda:

- Por que logs como streams (Loki) e diferente de logs como documentos (Elasticsearch)?
- Qual a regra para decidir o que e label vs. o que e campo no body?
- O que acontece se voce indexar `request_id` como label no Loki?

### REFINE (15 min)

Crie um dashboard no Grafana com 3 paineis:
1. Volume de logs por servico (grafico de barras)
2. Taxa de erros por servico (time series)
3. Tabela com os ultimos 20 erros de todos os servicos

---

## Dia 3 — OpenTelemetry: Instrumentacao Unificada

### READ (20 min)

Ler `observability-engineering.pdf` Cap. 6 e 7.

**Extrair:**
1. O que e um span e como ele se relaciona com um trace?
2. Por que propagacao de contexto e essencial?
3. Qual o papel do OTel Collector na arquitetura?

### BUILD (40 min)

**Objetivo:** Instrumentar a app com OTel para emitir metricas + traces + logs unificados.

A app `main.py` ja esta instrumentada. Agora vamos validar e expandir.

**Passo 1:** Gerar trafego e verificar traces.

```bash
# Gerar 50 requests
for i in $(seq 1 50); do
  curl -s -X POST http://localhost:8000/api/orders > /dev/null
  sleep 0.1
done
```

**Passo 2:** Verificar que o OTel Collector esta recebendo dados.

```bash
docker compose logs otel-collector | tail -30
```

**Passo 3:** Adicionar spans customizados para simular chamadas entre servicos.

Crie `app/service_calls.py`:

```python
"""
Simulador de chamadas entre servicos com propagacao de contexto OTel.
"""
import time
import random

from opentelemetry import trace
from opentelemetry.trace import StatusCode

tracer = trace.get_tracer("service-calls")


def call_payment_service(order_id: str, amount: float) -> dict:
    """Simula chamada ao servico de pagamento com span filho."""
    with tracer.start_as_current_span("payment.process") as span:
        span.set_attribute("payment.order_id", order_id)
        span.set_attribute("payment.amount", amount)
        span.set_attribute("payment.currency", "BRL")

        # Simular latencia de rede
        time.sleep(random.uniform(0.05, 0.3))

        # 8% de chance de timeout
        if random.random() < 0.08:
            span.set_status(StatusCode.ERROR, "Payment gateway timeout")
            span.set_attribute("payment.error", "GW_TIMEOUT")
            raise TimeoutError("Payment gateway timeout")

        tx_id = f"TX-{random.randint(10000, 99999)}"
        span.set_attribute("payment.transaction_id", tx_id)
        return {"transaction_id": tx_id, "status": "approved"}


def call_inventory_service(product_id: str, quantity: int) -> dict:
    """Simula chamada ao servico de inventario com span filho."""
    with tracer.start_as_current_span("inventory.reserve") as span:
        span.set_attribute("inventory.product_id", product_id)
        span.set_attribute("inventory.quantity", quantity)

        time.sleep(random.uniform(0.02, 0.1))

        # 5% de chance de estoque insuficiente
        if random.random() < 0.05:
            available = random.randint(0, quantity - 1)
            span.set_attribute("inventory.available", available)
            span.set_status(StatusCode.ERROR, "Insufficient stock")
            raise ValueError(f"Estoque insuficiente: pedido {quantity}, disponivel {available}")

        return {"reserved": True, "product_id": product_id}


def process_order_with_dependencies(order_id: str) -> dict:
    """Orquestra chamadas a multiplos servicos com trace completo."""
    with tracer.start_as_current_span("order.process_full") as span:
        span.set_attribute("order.id", order_id)

        # Passo 1: Verificar inventario
        product_id = f"PROD-{random.randint(1, 50):04d}"
        inventory_result = call_inventory_service(product_id, random.randint(1, 5))

        # Passo 2: Processar pagamento
        amount = round(random.uniform(10.0, 500.0), 2)
        payment_result = call_payment_service(order_id, amount)

        span.set_attribute("order.status", "completed")
        return {
            "order_id": order_id,
            "inventory": inventory_result,
            "payment": payment_result
        }
```

**Passo 4:** Integrar no endpoint da app. Adicione ao `main.py` no endpoint `/api/orders`:

```python
from service_calls import process_order_with_dependencies

# Dentro do create_order(), substitua o sleep por:
result = process_order_with_dependencies(order_id)
```

**Passo 5:** Rebuild e verificar traces completos.

```bash
docker compose build app
docker compose up -d app
sleep 5

# Gerar trafego
for i in $(seq 1 30); do
  curl -s -X POST http://localhost:8000/api/orders > /dev/null
  sleep 0.3
done

# Verificar logs do collector para ver spans
docker compose logs otel-collector --tail 50 | grep -i "span"
```

### BREAK (20 min)

**Cenario:** Desligar o OTel Collector e observar o que acontece.

```bash
# Parar o collector
docker compose stop otel-collector

# Gerar trafego
for i in $(seq 1 20); do
  curl -s -X POST http://localhost:8000/api/orders > /dev/null
  sleep 0.2
done

# A app continua funcionando? (deve continuar)
curl -s http://localhost:8000/health

# O que se perde? Verifique:
# - Metricas no Prometheus: ainda chegam? (sim, via scrape direto)
# - Traces: perdidos (sem collector, sem export)
# - Logs: dependem do pipeline

# Reiniciar collector
docker compose start otel-collector

# Os traces perdidos voltam? (nao — dados de telemetria em transito sao perdidos)
```

Documente: o que foi perdido, o que sobreviveu, por que.

### EXPLAIN (5 min)

Sem abrir docs:

- Qual a diferenca entre span, trace e evento estruturado?
- Se o collector cair, a app deve falhar junto? Por que nao?
- O que e propagacao de contexto e por que e essencial para traces distribuidos?

### REFINE (15 min)

Adicione atributos de recurso ao OTel SDK para incluir `host.name`, `os.type` e `process.pid`. Verifique que aparecem nos spans exportados.

---

## Dia 4 — SLOs e Burn Rate Alerts

### READ (20 min)

Ler Google SRE Book, Cap. 4 (SLOs): https://sre.google/sre-book/service-level-objectives/

**Extrair:**
1. Diferenca entre SLI, SLO e SLA
2. Como calcular error budget
3. O que e burn rate e por que e melhor que threshold simples

### BUILD (40 min)

**Objetivo:** Criar SLOs no Grafana e configurar alertas de burn rate.

**Passo 1:** Definir SLOs para a app.

| SLO | SLI (indicador) | Target | Janela |
|-----|-----------------|--------|--------|
| Disponibilidade | % de requests com status < 500 | 99.9% | 30 dias |
| Latencia | % de requests com P99 < 1s | 99.0% | 30 dias |

**Passo 2:** Criar recording rules para SLIs.

Adicione ao `configs/alert-rules.yml`:

```yaml
  - name: slo_recording_rules
    rules:
      # SLI: Disponibilidade
      - record: sli:availability:ratio_rate5m
        expr: |
          sum(rate(app_requests_total{status=~"[23].."}[5m]))
          /
          sum(rate(app_requests_total[5m]))

      - record: sli:availability:ratio_rate1h
        expr: |
          sum(rate(app_requests_total{status=~"[23].."}[1h]))
          /
          sum(rate(app_requests_total[1h]))

      - record: sli:availability:ratio_rate6h
        expr: |
          sum(rate(app_requests_total{status=~"[23].."}[6h]))
          /
          sum(rate(app_requests_total[6h]))

      # SLI: Latencia P99
      - record: sli:latency_p99:seconds
        expr: |
          histogram_quantile(0.99,
            sum(rate(app_request_duration_seconds_bucket[5m])) by (le)
          )

  - name: slo_burn_rate_alerts
    rules:
      # Alerta multi-window burn rate
      # Se 14.4x do budget esta sendo consumido na ultima hora
      # E 6x na ultima 6h -> alerta critico
      - alert: SLOAvailabilityBurnRateCritical
        expr: |
          (1 - sli:availability:ratio_rate1h) > (14.4 * (1 - 0.999))
          and
          (1 - sli:availability:ratio_rate6h) > (6 * (1 - 0.999))
        for: 2m
        labels:
          severity: critical
          slo: availability
        annotations:
          summary: "SLO de disponibilidade: burn rate critico"
          description: "Error budget sendo consumido 14.4x mais rapido. SLO 99.9% sera violado em ~1h."

      # Alerta de burn rate moderado (janela mais longa)
      - alert: SLOAvailabilityBurnRateWarning
        expr: |
          (1 - sli:availability:ratio_rate6h) > (3 * (1 - 0.999))
        for: 10m
        labels:
          severity: warning
          slo: availability
        annotations:
          summary: "SLO de disponibilidade: burn rate elevado"
          description: "Error budget sendo consumido 3x mais rapido que o normal."
```

**Passo 3:** Recarregar Prometheus e verificar.

```bash
curl -X POST http://localhost:9090/-/reload
sleep 2

# Verificar recording rules
curl -s http://localhost:9090/api/v1/query?query=sli:availability:ratio_rate5m | python3 -m json.tool
```

**Passo 4:** Criar dashboard de SLO no Grafana.

Crie um dashboard com estes paineis:

1. **Disponibilidade atual (Stat)**:
   ```promql
   sli:availability:ratio_rate1h * 100
   ```

2. **Error budget restante (Gauge)**:
   ```promql
   1 - ((1 - sli:availability:ratio_rate1h) / (1 - 0.999))
   ```
   Thresholds: verde > 0.5, amarelo > 0.2, vermelho <= 0.2

3. **Burn rate (Time Series)**:
   ```promql
   (1 - sli:availability:ratio_rate1h) / (1 - 0.999)
   ```

4. **Latencia P99 (Time Series)**:
   ```promql
   sli:latency_p99:seconds
   ```
   Threshold: linha vermelha em 1.0s

### BREAK (20 min)

**Cenario:** Quebrar o SLO propositalmente e diagnosticar.

Crie `app/chaos.py`:

```python
"""Injeta erros para violar SLO."""
import requests
import time
import random

BASE_URL = "http://localhost:8000"

def inject_errors():
    """Gera requests que forcam erros 500."""
    print("Injetando falhas para violar SLO...")
    for i in range(200):
        try:
            # Enviar requests rapidos para saturar
            requests.post(f"{BASE_URL}/api/orders", timeout=1)
        except:
            pass
        time.sleep(0.05)
    print("Injecao completa. Observe o dashboard de SLO.")

if __name__ == "__main__":
    inject_errors()
```

```bash
python3 app/chaos.py
```

Depois observe:
1. O SLI de disponibilidade caiu?
2. O burn rate subiu?
3. O alerta de SLO disparou?

### EXPLAIN (5 min)

Sem abrir docs:

- O que acontece com seus SLOs se o Loki cair? E se o Prometheus cair?
- Qual a diferenca entre alertar no threshold fixo vs. burn rate?
- Por que multi-window burn rate reduz falsos positivos?

### REFINE (15 min)

Implemente um SLO de latencia: alerte se mais de 1% dos requests excedem 1 segundo de P99 nos ultimos 30 minutos.

---

## Dia 5 — Correlacao e Cardinality Explosion

### READ (20 min)

Ler `observability-engineering.pdf` Cap. 4 e releitura do Cap. 7.

**Extrair:**
1. Como correlacionar sinais de diferentes fontes?
2. O que e cardinality explosion e como detectar?
3. Por que labels de alta cardinalidade destroem o Prometheus?

### BUILD (40 min)

**Objetivo:** Conectar trace + log + metrica do mesmo request em dashboard unico. Diagnosticar cardinality explosion.

**Passo 1:** Criar dashboard de correlacao no Grafana.

O dashboard deve ter:

1. **Painel 1 - Metricas (Prometheus):**
   ```promql
   rate(app_requests_total[5m])
   ```

2. **Painel 2 - Logs correlacionados (Loki):**
   ```logql
   {service="aiops-demo-app"} | json | trace_id != ""
   ```

3. **Painel 3 - Erros com trace_id (Loki):**
   ```logql
   {service="aiops-demo-app"} | json | level="ERROR" | line_format "trace={{.trace_id}} error={{.message}}"
   ```

**Passo 2:** Testar correlacao end-to-end.

```bash
# Fazer um request e capturar o trace_id do log
curl -s -X POST http://localhost:8000/api/orders

# Nos logs, procurar o trace_id
docker compose logs app --tail 5
```

Copie o `trace_id` de um log e busque no Loki:

```logql
{service="aiops-demo-app"} | json | trace_id="<COLE_O_TRACE_ID>"
```

Voce deve ver todos os logs daquele request especifico.

**Passo 3:** Simular cardinality explosion.

Crie `app/cardinality_bomb.py`:

```python
"""
Gera metricas com alta cardinalidade para demonstrar o problema.
NUNCA faca isso em producao.
"""
from prometheus_client import Counter, start_http_server
import random
import time
import uuid

# ERRADO: label com valor unico por request
bad_counter = Counter(
    "bad_requests_total",
    "Metricas com cardinalidade explosiva",
    ["method", "endpoint", "request_id", "user_agent", "session_id"]
)

# CORRETO: labels com cardinalidade controlada
good_counter = Counter(
    "good_requests_total",
    "Metricas com cardinalidade controlada",
    ["method", "endpoint", "status_class"]
)

def main():
    start_http_server(8001)
    print("Servidor de metricas iniciado na porta 8001")
    print("Gerando metricas... (Ctrl+C para parar)")

    i = 0
    while True:
        # Metrica RUIM: cada request cria nova serie temporal
        bad_counter.labels(
            method="POST",
            endpoint="/api/orders",
            request_id=str(uuid.uuid4()),      # Unico por request!
            user_agent=f"agent-{random.randint(1, 10000)}",
            session_id=str(uuid.uuid4())        # Unico por sessao!
        ).inc()

        # Metrica BOA: cardinalidade finita e previsivel
        good_counter.labels(
            method=random.choice(["GET", "POST", "PUT"]),
            endpoint=random.choice(["/api/orders", "/api/users", "/health"]),
            status_class=random.choice(["2xx", "4xx", "5xx"])
        ).inc()

        i += 1
        if i % 100 == 0:
            print(f"Geradas {i} iteracoes")
            # Verificar quantas series a metrica ruim criou
            print(f"  bad_requests_total: ~{i} series (cada request = serie nova)")
            print(f"  good_requests_total: ~27 series (3 methods * 3 endpoints * 3 status)")

        time.sleep(0.1)

if __name__ == "__main__":
    main()
```

**Passo 4:** Observe o impacto.

```bash
python3 app/cardinality_bomb.py &

# Apos 30 segundos, verificar quantas series temporais existem
sleep 30
curl -s http://localhost:8001/metrics | grep "bad_requests_total" | wc -l
curl -s http://localhost:8001/metrics | grep "good_requests_total" | wc -l

# Matar o processo
kill %1
```

**Passo 5:** Diagnosticar cardinalidade no Prometheus.

```promql
# Contar series por metrica
count by (__name__) ({__name__=~".+"})

# Top 10 metricas por numero de series
topk(10, count by (__name__) ({__name__=~".+"}))

# Verificar labels de alta cardinalidade em uma metrica
count by (endpoint) (app_requests_total)
```

### BREAK (20 min)

**Cenario:** Corromper labels do Prometheus e causar cardinality explosion.

1. Modifique `main.py` para adicionar um label dinamico:

```python
# ERRADO: adicionar request_id como label
REQUEST_COUNT = Counter(
    "app_requests_total",
    "Total de requests",
    ["method", "endpoint", "status", "request_id"]  # request_id = bomba
)
```

2. Gere trafego e observe o Prometheus crescer em memoria.

3. Use a API TSDB do Prometheus para diagnosticar:

```bash
curl -s http://localhost:9090/api/v1/status/tsdb | python3 -c "
import json, sys
data = json.load(sys.stdin)['data']
print(f\"Total series: {data['headStats']['numSeries']}\")
print(f\"Num label pairs: {data['headStats']['numLabelPairs']}\")
print()
print('Top 10 labels por cardinalidade:')
for item in data.get('seriesCountByMetricName', [])[:10]:
    print(f\"  {item['name']}: {item['value']}\")
"
```

4. Corrija removendo o label `request_id` e observe a estabilizacao.

### EXPLAIN (5 min)

Sem abrir docs:

- Desenhe o pipeline completo de telemetria. Onde cada peca pode falhar?
- Como voce detectaria cardinality explosion ANTES de causar OOM no Prometheus?
- Qual e a relacao entre labels no Prometheus e labels no Loki? Sao a mesma coisa?

### REFINE (15 min)

Adicione uma recording rule que monitora o numero de series temporais por metrica e alerta se qualquer metrica exceder 1000 series:

```yaml
      - alert: HighCardinalityDetected
        expr: count by (__name__) ({__name__=~"app_.+"}) > 1000
        for: 5m
        labels:
          severity: warning
          team: platform
        annotations:
          summary: "Alta cardinalidade detectada na metrica {{ $labels.__name__ }}"
          description: "{{ $value }} series ativas. Investigar labels."
```

---

## Checkpoint de Validacao — Semana 01

Antes de avancar para a Semana 02, confirme:

- [ ] Stack completo operacional: Prometheus + Grafana + Loki + Promtail + OTel Collector
- [ ] App instrumentada com OTel emitindo metricas, traces e logs com trace_id
- [ ] 5+ alertas funcionais com regras em YAML
- [ ] SLO funcional que demonstra violacao com burn rate alert
- [ ] Trace correlacionado com log e metrica do mesmo request
- [ ] Capaz de diagnosticar cardinality explosion usando API TSDB
- [ ] Responder sem docs: "Por que alta cardinalidade destroi o Prometheus?"
- [ ] Responder sem docs: "Qual a diferenca entre monitoramento e observabilidade?"

**Se faltou algum item:** repita o lab correspondente antes de prosseguir.
