# Semana 02 — Qualidade de Dados Operacionais

> Dados ruins treinando modelos produzem decisoes ruins com confianca alta. Qualidade de dados e o gargalo invisivel de todo projeto AIOps.

---

## Objetivo Mensuravel

Ao final desta semana, voce sera capaz de:

- Normalizar eventos de 3 fontes distintas para schema unico em menos de 20 minutos
- Implementar deduplicacao por janela temporal + fingerprint com taxa mensuravel
- Construir pipeline de validacao que rejeita dados corrompidos automaticamente
- Detectar silencio (fonte que parou de emitir) em menos de 5 minutos
- Aplicar OTel Semantic Conventions como contrato de schema

---

## Input Minimo (Leitura Pre-Lab)

| PDF | Secao | Ideias a Extrair |
|-----|-------|-----------------|
| `observability-engineering.pdf` | Part II — Structured Events (p.51), Traces and Spans (p.61) | (1) Evento estruturado vs. log livre (2) Enriquecimento de contexto (3) Schema como contrato |
| `deep-learning-applications-in-operations-research.pdf` | Cap. 4 (p.71) | (1) Qualidade de dados como gargalo (2) Impacto em modelos downstream |

**Localizacao:**
- `~/Documentos/livros/livros/devops-e-sre/observability-engineering.pdf`
- `~/Documentos/livros/livros/ia-llms-e-agentes/deep-learning-applications-in-operations-research.pdf`

**Docs oficiais (consultar durante labs):**
- OTel Semantic Conventions: https://opentelemetry.io/docs/concepts/semantic-conventions/

---

## Infraestrutura Base

Crie o diretorio de trabalho para esta semana:

```bash
mkdir -p ~/aiops-labs/semana-02/{data,pipeline,tests}
cd ~/aiops-labs/semana-02
```

### requirements.txt

```
pandas==2.2.1
numpy==1.26.4
jsonschema==4.21.1
python-dateutil==2.9.0
requests==2.31.0
matplotlib==3.8.3
prometheus-client==0.20.0
```

```bash
cd ~/aiops-labs/semana-02
python3 -m venv .venv
source .venv/bin/activate
pip install -r requirements.txt
```

---

## Dia 1 — Exploracao de Dados Operacionais com Pandas

### READ (20 min)

Ler `observability-engineering.pdf` Part II, secao sobre Structured Events.

**Extrair:**
1. O que torna um evento "estruturado" vs. "livre"?
2. Por que wide events sao melhores que logs tradicionais?
3. Qual o papel do schema na qualidade de dados?

### BUILD (40 min)

**Objetivo:** Exportar series temporais do Prometheus para pandas. Plotar e identificar sazonalidade manualmente.

**Passo 1:** Criar script para extrair metricas do Prometheus.

Crie `pipeline/prometheus_exporter.py`:

```python
"""
Exporta series temporais do Prometheus para pandas DataFrame.
Requer: Prometheus rodando na porta 9090 (stack da Semana 01).
"""
import requests
import pandas as pd
import numpy as np
from datetime import datetime, timedelta
import matplotlib.pyplot as plt
import json
import sys


def query_prometheus_range(query: str, start: datetime, end: datetime,
                           step: str = "60s",
                           base_url: str = "http://localhost:9090") -> pd.DataFrame:
    """Executa range query no Prometheus e retorna DataFrame."""
    params = {
        "query": query,
        "start": start.isoformat() + "Z",
        "end": end.isoformat() + "Z",
        "step": step,
    }

    response = requests.get(f"{base_url}/api/v1/query_range", params=params)
    data = response.json()

    if data["status"] != "success":
        raise ValueError(f"Query falhou: {data.get('error', 'unknown')}")

    results = data["data"]["result"]
    if not results:
        print(f"[AVISO] Query retornou 0 resultados: {query}")
        return pd.DataFrame()

    frames = []
    for result in results:
        metric_labels = result["metric"]
        values = result["values"]

        df = pd.DataFrame(values, columns=["timestamp", "value"])
        df["timestamp"] = pd.to_datetime(df["timestamp"], unit="s")
        df["value"] = df["value"].astype(float)

        # Adicionar labels como colunas
        for key, val in metric_labels.items():
            df[key] = val

        frames.append(df)

    return pd.concat(frames, ignore_index=True)


def generate_synthetic_metrics(hours: int = 24,
                               interval_seconds: int = 60) -> pd.DataFrame:
    """
    Gera metricas sinteticas com sazonalidade e anomalias para lab.
    Usar quando Prometheus nao tem dados suficientes.
    """
    np.random.seed(42)
    n_points = (hours * 3600) // interval_seconds

    timestamps = pd.date_range(
        start=datetime.utcnow() - timedelta(hours=hours),
        periods=n_points,
        freq=f"{interval_seconds}s"
    )

    # Base: sazonalidade diaria (mais trafego de dia)
    hour_of_day = timestamps.hour + timestamps.minute / 60.0
    seasonality = 50 + 30 * np.sin(2 * np.pi * (hour_of_day - 6) / 24)

    # Ruido normal
    noise = np.random.normal(0, 5, n_points)

    # Requests por segundo
    rps = seasonality + noise
    rps = np.maximum(rps, 0)  # Sem valores negativos

    # Latencia (correlacionada com carga)
    latency_base = 0.05 + 0.002 * rps
    latency_noise = np.random.exponential(0.01, n_points)
    latency = latency_base + latency_noise

    # Injetar anomalias
    # Anomalia 1: spike subito (hora 8)
    spike_start = int(8 * 3600 / interval_seconds)
    spike_end = spike_start + 15
    rps[spike_start:spike_end] *= 3
    latency[spike_start:spike_end] *= 4

    # Anomalia 2: drift gradual (horas 14-18)
    drift_start = int(14 * 3600 / interval_seconds)
    drift_end = int(18 * 3600 / interval_seconds)
    drift = np.linspace(0, 50, drift_end - drift_start)
    rps[drift_start:drift_end] += drift

    # Anomalia 3: flatline (hora 20-21 — servico caiu)
    flat_start = int(20 * 3600 / interval_seconds)
    flat_end = int(21 * 3600 / interval_seconds)
    rps[flat_start:flat_end] = 0
    latency[flat_start:flat_end] = 0

    # Taxa de erro (normalmente ~2%, sobe com carga)
    error_rate = 0.02 + 0.001 * (rps / 50)
    error_rate[spike_start:spike_end] = 0.15  # Erros durante spike

    df = pd.DataFrame({
        "timestamp": timestamps,
        "rps": rps,
        "latency_p99": latency,
        "error_rate": error_rate,
    })

    return df


def plot_metrics(df: pd.DataFrame, output_file: str = "metrics_overview.png"):
    """Plota overview das metricas com anomalias visiveis."""
    fig, axes = plt.subplots(3, 1, figsize=(14, 10), sharex=True)

    axes[0].plot(df["timestamp"], df["rps"], linewidth=0.8, color="steelblue")
    axes[0].set_ylabel("Requests/s")
    axes[0].set_title("RPS com Sazonalidade e Anomalias")
    axes[0].axhline(y=df["rps"].mean(), color="red", linestyle="--",
                     alpha=0.5, label=f"Media: {df['rps'].mean():.1f}")
    axes[0].legend()

    axes[1].plot(df["timestamp"], df["latency_p99"], linewidth=0.8, color="orange")
    axes[1].set_ylabel("Latencia P99 (s)")
    axes[1].set_title("Latencia P99")
    axes[1].axhline(y=1.0, color="red", linestyle="--", alpha=0.5, label="SLO: 1s")
    axes[1].legend()

    axes[2].plot(df["timestamp"], df["error_rate"] * 100, linewidth=0.8, color="red")
    axes[2].set_ylabel("Error Rate (%)")
    axes[2].set_title("Taxa de Erro")
    axes[2].axhline(y=5.0, color="red", linestyle="--", alpha=0.5, label="Threshold: 5%")
    axes[2].legend()

    plt.tight_layout()
    plt.savefig(output_file, dpi=100)
    print(f"Grafico salvo em: {output_file}")
    plt.close()


if __name__ == "__main__":
    print("=== Gerando metricas sinteticas ===")
    df = generate_synthetic_metrics(hours=24)
    print(f"Gerados {len(df)} pontos de dados")
    print(f"Periodo: {df['timestamp'].min()} a {df['timestamp'].max()}")
    print(f"\nEstatisticas:")
    print(df[["rps", "latency_p99", "error_rate"]].describe())

    plot_metrics(df)

    # Salvar para uso nos labs seguintes
    df.to_csv("data/synthetic_metrics.csv", index=False)
    print("\nDados salvos em: data/synthetic_metrics.csv")

    # Identificacao manual de anomalias
    print("\n=== Identificacao de Anomalias ===")
    mean_rps = df["rps"].mean()
    std_rps = df["rps"].std()

    anomalies = df[
        (df["rps"] > mean_rps + 3 * std_rps) |
        (df["rps"] < mean_rps - 3 * std_rps) |
        (df["rps"] == 0)
    ]
    print(f"Pontos anomalos (3-sigma ou zero): {len(anomalies)}")
    if len(anomalies) > 0:
        print(anomalies[["timestamp", "rps", "latency_p99", "error_rate"]].head(10))
```

**Passo 2:** Executar e analisar.

```bash
cd ~/aiops-labs/semana-02
mkdir -p data
source .venv/bin/activate
python3 pipeline/prometheus_exporter.py
```

**Passo 3:** Analisar sazonalidade.

```python
# Em um script ou notebook
import pandas as pd
import numpy as np

df = pd.read_csv("data/synthetic_metrics.csv", parse_dates=["timestamp"])

# Agrupar por hora para ver padrao diario
hourly = df.set_index("timestamp").resample("1h").mean()
print("Media por hora:")
print(hourly[["rps", "latency_p99"]].to_string())

# Correlacao entre metricas
print(f"\nCorrelacao RPS vs Latencia: {df['rps'].corr(df['latency_p99']):.3f}")
print(f"Correlacao RPS vs Error Rate: {df['rps'].corr(df['error_rate']):.3f}")
```

### BREAK (20 min)

**Cenario:** Injetar outliers artificiais e verificar se detecta visualmente.

1. Adicione 20 pontos com RPS = 999 em horarios aleatorios
2. Adicione 10 pontos com latencia negativa (dado corrompido)
3. Plote novamente e tente identificar quais sao injetados vs. anomalias reais

```python
import pandas as pd
import numpy as np

df = pd.read_csv("data/synthetic_metrics.csv", parse_dates=["timestamp"])

# Injetar outliers
rng = np.random.default_rng(123)
outlier_indices = rng.choice(len(df), size=20, replace=False)
df.loc[outlier_indices, "rps"] = 999.0

# Injetar dados corrompidos
corrupt_indices = rng.choice(len(df), size=10, replace=False)
df.loc[corrupt_indices, "latency_p99"] = -0.5  # Latencia negativa = impossivel

# Salvar versao corrompida
df.to_csv("data/corrupted_metrics.csv", index=False)

# Quantos dados invalidos existem?
negative_latency = df[df["latency_p99"] < 0]
print(f"Latencias negativas: {len(negative_latency)}")

extreme_rps = df[df["rps"] > 500]
print(f"RPS extremos (>500): {len(extreme_rps)}")
```

### EXPLAIN (5 min)

Sem abrir docs:

- O que e sazonalidade e por que importa para AIOps?
- Se voce treinar um modelo de anomalia sem remover eventos planejados (deploys), o que acontece?
- Qual a diferenca entre outlier e anomalia?

### REFINE (15 min)

Implemente deteccao automatica de dados corrompidos:

```python
def detect_corruption(df: pd.DataFrame) -> pd.DataFrame:
    """Identifica registros com dados invalidos."""
    issues = []

    # Latencia negativa
    mask_neg = df["latency_p99"] < 0
    if mask_neg.any():
        issues.append({"check": "latencia_negativa", "count": mask_neg.sum()})

    # RPS negativo
    mask_neg_rps = df["rps"] < 0
    if mask_neg_rps.any():
        issues.append({"check": "rps_negativo", "count": mask_neg_rps.sum()})

    # Timestamps fora de ordem
    mask_order = df["timestamp"].diff().dt.total_seconds() < 0
    if mask_order.any():
        issues.append({"check": "timestamp_fora_de_ordem", "count": mask_order.sum()})

    # NaN/null
    null_count = df.isnull().sum().sum()
    if null_count > 0:
        issues.append({"check": "valores_nulos", "count": null_count})

    return pd.DataFrame(issues)
```

---

## Dia 2 — Normalizacao com OTel Semantic Conventions

### READ (20 min)

Ler OTel Semantic Conventions: https://opentelemetry.io/docs/concepts/semantic-conventions/

**Extrair:**
1. O que sao semantic conventions e por que existem?
2. Quais sao os atributos obrigatorios para HTTP?
3. Como convencoes permitem correlacao entre ferramentas diferentes?

### BUILD (40 min)

**Objetivo:** Simular ingestao de 3 fontes diferentes e normalizar para schema unico usando OTel Semantic Conventions.

**Passo 1:** Criar simuladores de 3 fontes diferentes.

Crie `pipeline/event_sources.py`:

```python
"""
Simuladores de 3 fontes de eventos operacionais com formatos diferentes.
Cada fonte emite dados em formato proprio — o desafio e normalizar.
"""
import json
import random
import time
from datetime import datetime, timedelta
from typing import Generator


def prometheus_alert_source() -> Generator[dict, None, None]:
    """Simula alertas vindos do Prometheus Alertmanager."""
    severities = ["critical", "warning", "info"]
    alerts = [
        {"alertname": "HighErrorRate", "service": "api-gateway"},
        {"alertname": "HighLatency", "service": "payment-svc"},
        {"alertname": "DiskAlmostFull", "service": "db-primary"},
        {"alertname": "PodCrashLooping", "service": "inventory-svc"},
        {"alertname": "MemoryPressure", "service": "cache-redis"},
    ]

    while True:
        alert = random.choice(alerts)
        yield {
            "version": "4",
            "groupKey": f"alertmanager/{alert['alertname']}",
            "status": random.choice(["firing", "resolved"]),
            "receiver": "platform-team",
            "alerts": [{
                "status": "firing",
                "labels": {
                    "alertname": alert["alertname"],
                    "severity": random.choice(severities),
                    "service": alert["service"],
                    "namespace": "production",
                    "instance": f"{alert['service']}:8080",
                },
                "annotations": {
                    "summary": f"{alert['alertname']} em {alert['service']}",
                    "description": f"Alerta disparado para {alert['service']}",
                },
                "startsAt": datetime.utcnow().isoformat() + "Z",
                "endsAt": "0001-01-01T00:00:00Z",
                "fingerprint": f"fp-{random.randint(10000, 99999)}",
            }],
        }
        time.sleep(random.uniform(0.1, 0.5))


def github_deploy_source() -> Generator[dict, None, None]:
    """Simula webhooks de deploy do GitHub Actions."""
    repos = ["api-gateway", "payment-svc", "inventory-svc", "frontend", "auth-svc"]
    statuses = ["success", "failure", "in_progress"]

    while True:
        repo = random.choice(repos)
        yield {
            "action": "completed",
            "workflow_run": {
                "id": random.randint(100000, 999999),
                "name": "Deploy to Production",
                "head_branch": "main",
                "head_sha": f"{random.randint(0, 0xFFFFFF):06x}abc123",
                "status": "completed",
                "conclusion": random.choice(statuses),
                "created_at": (datetime.utcnow() - timedelta(minutes=random.randint(5, 30))).isoformat() + "Z",
                "updated_at": datetime.utcnow().isoformat() + "Z",
            },
            "repository": {
                "full_name": f"myorg/{repo}",
                "name": repo,
            },
            "sender": {
                "login": random.choice(["dev-alice", "dev-bob", "dev-carol", "bot-ci"]),
            },
        }
        time.sleep(random.uniform(0.1, 0.5))


def jira_ticket_source() -> Generator[dict, None, None]:
    """Simula webhooks de tickets Jira relacionados a incidentes."""
    priorities = ["Critical", "High", "Medium", "Low"]
    types = ["Incident", "Problem", "Task"]
    services = ["api-gateway", "payment-svc", "inventory-svc", "db-primary"]

    while True:
        service = random.choice(services)
        yield {
            "webhookEvent": "jira:issue_created",
            "issue": {
                "id": str(random.randint(10000, 99999)),
                "key": f"OPS-{random.randint(100, 999)}",
                "fields": {
                    "summary": f"Incidente em {service}: performance degradada",
                    "issuetype": {"name": random.choice(types)},
                    "priority": {"name": random.choice(priorities)},
                    "status": {"name": "Open"},
                    "created": datetime.utcnow().isoformat() + ".000+0000",
                    "labels": [service, "production", "auto-created"],
                    "customfield_10001": service,  # Campo custom: servico afetado
                },
            },
        }
        time.sleep(random.uniform(0.1, 0.5))


def generate_batch(source_fn, count: int = 10) -> list:
    """Gera um batch de eventos de uma fonte."""
    gen = source_fn()
    return [next(gen) for _ in range(count)]
```

**Passo 2:** Criar o normalizador baseado em OTel Semantic Conventions.

Crie `pipeline/normalizer.py`:

```python
"""
Normaliza eventos de diferentes fontes para schema unico
baseado em OTel Semantic Conventions.

Schema normalizado:
{
    "timestamp": "ISO8601",
    "event.name": "string",
    "event.domain": "ops",
    "event.severity": "critical|warning|info",
    "service.name": "string",
    "service.namespace": "string",
    "source.type": "alert|deploy|ticket",
    "source.system": "prometheus|github|jira",
    "attributes": { ... campos especificos ... },
    "fingerprint": "hash para deduplicacao",
    "raw": { ... evento original ... }
}
"""
import hashlib
import json
from datetime import datetime
from typing import Optional


def normalize_prometheus_alert(event: dict) -> list[dict]:
    """Normaliza alerta do Prometheus Alertmanager."""
    normalized = []

    for alert in event.get("alerts", []):
        labels = alert.get("labels", {})
        annotations = alert.get("annotations", {})

        # Mapear severidade
        sev_map = {"critical": "critical", "warning": "warning", "info": "info"}
        severity = sev_map.get(labels.get("severity", ""), "info")

        n = {
            "timestamp": alert.get("startsAt", datetime.utcnow().isoformat() + "Z"),
            "event.name": labels.get("alertname", "unknown"),
            "event.domain": "ops",
            "event.severity": severity,
            "event.status": alert.get("status", "firing"),
            "service.name": labels.get("service", "unknown"),
            "service.namespace": labels.get("namespace", "default"),
            "source.type": "alert",
            "source.system": "prometheus",
            "attributes": {
                "alert.fingerprint": alert.get("fingerprint", ""),
                "alert.summary": annotations.get("summary", ""),
                "alert.description": annotations.get("description", ""),
                "alert.instance": labels.get("instance", ""),
            },
            "raw": event,
        }

        # Gerar fingerprint para deduplicacao
        fp_string = f"{n['event.name']}|{n['service.name']}|{n['event.severity']}"
        n["fingerprint"] = hashlib.sha256(fp_string.encode()).hexdigest()[:16]

        normalized.append(n)

    return normalized


def normalize_github_deploy(event: dict) -> list[dict]:
    """Normaliza webhook de deploy do GitHub."""
    workflow = event.get("workflow_run", {})
    repo = event.get("repository", {})

    # Mapear conclusion para severidade
    conclusion = workflow.get("conclusion", "unknown")
    sev_map = {"failure": "critical", "in_progress": "info", "success": "info"}
    severity = sev_map.get(conclusion, "info")

    n = {
        "timestamp": workflow.get("updated_at", datetime.utcnow().isoformat() + "Z"),
        "event.name": "deploy",
        "event.domain": "ops",
        "event.severity": severity,
        "event.status": conclusion,
        "service.name": repo.get("name", "unknown"),
        "service.namespace": "production",
        "source.type": "deploy",
        "source.system": "github",
        "attributes": {
            "deploy.id": str(workflow.get("id", "")),
            "deploy.branch": workflow.get("head_branch", ""),
            "deploy.commit": workflow.get("head_sha", ""),
            "deploy.author": event.get("sender", {}).get("login", ""),
            "deploy.workflow": workflow.get("name", ""),
        },
        "raw": event,
    }

    fp_string = f"deploy|{n['service.name']}|{workflow.get('id', '')}"
    n["fingerprint"] = hashlib.sha256(fp_string.encode()).hexdigest()[:16]

    return [n]


def normalize_jira_ticket(event: dict) -> list[dict]:
    """Normaliza webhook de ticket Jira."""
    issue = event.get("issue", {})
    fields = issue.get("fields", {})

    # Mapear prioridade para severidade
    priority = fields.get("priority", {}).get("name", "Medium")
    sev_map = {"Critical": "critical", "High": "warning", "Medium": "info", "Low": "info"}
    severity = sev_map.get(priority, "info")

    service_name = fields.get("customfield_10001", "unknown")
    if service_name == "unknown":
        # Tentar extrair do summary
        labels = fields.get("labels", [])
        for label in labels:
            if label not in ["production", "auto-created"]:
                service_name = label
                break

    n = {
        "timestamp": fields.get("created", datetime.utcnow().isoformat() + "Z"),
        "event.name": f"ticket.{fields.get('issuetype', {}).get('name', 'unknown').lower()}",
        "event.domain": "ops",
        "event.severity": severity,
        "event.status": fields.get("status", {}).get("name", "unknown"),
        "service.name": service_name,
        "service.namespace": "production",
        "source.type": "ticket",
        "source.system": "jira",
        "attributes": {
            "ticket.key": issue.get("key", ""),
            "ticket.id": issue.get("id", ""),
            "ticket.summary": fields.get("summary", ""),
            "ticket.type": fields.get("issuetype", {}).get("name", ""),
            "ticket.priority": priority,
        },
        "raw": event,
    }

    fp_string = f"ticket|{issue.get('key', '')}|{n['service.name']}"
    n["fingerprint"] = hashlib.sha256(fp_string.encode()).hexdigest()[:16]

    return [n]


NORMALIZERS = {
    "prometheus": normalize_prometheus_alert,
    "github": normalize_github_deploy,
    "jira": normalize_jira_ticket,
}


def normalize_event(event: dict, source: str) -> list[dict]:
    """Normaliza evento de qualquer fonte suportada."""
    normalizer = NORMALIZERS.get(source)
    if not normalizer:
        raise ValueError(f"Fonte desconhecida: {source}. Suportadas: {list(NORMALIZERS.keys())}")
    return normalizer(event)


if __name__ == "__main__":
    from event_sources import generate_batch

    import event_sources

    print("=== Normalizacao de Eventos ===\n")

    # Gerar e normalizar de cada fonte
    for source_name, source_fn in [
        ("prometheus", event_sources.prometheus_alert_source),
        ("github", event_sources.github_deploy_source),
        ("jira", event_sources.jira_ticket_source),
    ]:
        events = generate_batch(source_fn, count=3)
        print(f"--- Fonte: {source_name} ---")

        for event in events:
            normalized = normalize_event(event, source_name)
            for n in normalized:
                print(json.dumps({
                    "timestamp": n["timestamp"],
                    "event.name": n["event.name"],
                    "event.severity": n["event.severity"],
                    "service.name": n["service.name"],
                    "source.system": n["source.system"],
                    "fingerprint": n["fingerprint"],
                }, indent=2))
                print()
```

**Passo 3:** Executar e verificar a normalizacao.

```bash
cd ~/aiops-labs/semana-02/pipeline
python3 normalizer.py
```

Verifique que todos os eventos saem com o mesmo schema, independente da fonte.

### BREAK (20 min)

**Cenario:** Enviar eventos sem campo obrigatorio e verificar pipeline.

1. Crie eventos malformados:

```python
# Evento Prometheus sem labels
broken_alert = {
    "version": "4",
    "alerts": [{
        "status": "firing",
        "labels": {},  # Sem alertname, sem service
        "annotations": {},
        "startsAt": "2024-01-01T00:00:00Z",
    }]
}

# Evento GitHub sem workflow_run
broken_deploy = {
    "action": "completed",
    "repository": {"name": "unknown"},
}

# Evento Jira sem fields
broken_ticket = {
    "issue": {"id": "99999", "key": "OPS-999"},
}
```

2. Passe pelo normalizador e observe o que acontece. Campos ficam "unknown"? Da excecao? O resultado e utilizavel?

3. Implemente validacao pos-normalizacao.

### EXPLAIN (5 min)

Sem abrir docs:

- Por que normalizacao e pre-requisito para correlacao?
- O que sao OTel Semantic Conventions e qual problema resolvem?
- Se cada time usa seus proprios nomes de campo, o que acontece com a capacidade de correlacao?

### REFINE (15 min)

Adicione validacao ao normalizador que rejeita eventos onde `service.name` e "unknown" ou `timestamp` e nulo. Conte quantos eventos foram rejeitados.

---

## Dia 3 — Deduplicacao por Janela Temporal + Fingerprint

### READ (20 min)

Reler `observability-engineering.pdf` sobre eventos estruturados e correlacao.

**Extrair:**
1. Por que eventos duplicados corrompem metricas e analises?
2. Qual a diferenca entre deduplicacao e correlacao?
3. Quando dois eventos "parecem iguais" mas nao sao?

### BUILD (40 min)

**Objetivo:** Implementar deduplicacao por janela temporal + fingerprint. Medir taxa de eliminacao.

Crie `pipeline/deduplicator.py`:

```python
"""
Deduplicador de eventos operacionais usando janela temporal + fingerprint.

Estrategia:
1. Calcular fingerprint do evento (campos-chave)
2. Manter cache de fingerprints vistos por janela temporal
3. Se fingerprint ja existe na janela -> duplicata -> descartar
4. Se fingerprint e novo ou janela expirou -> aceitar
"""
import hashlib
import json
import time
from datetime import datetime, timedelta
from collections import defaultdict
from typing import Optional


class EventDeduplicator:
    """Deduplicador de eventos com janela temporal deslizante."""

    def __init__(self, window_seconds: int = 300, max_cache_size: int = 10000):
        """
        Args:
            window_seconds: Tamanho da janela de deduplicacao em segundos.
            max_cache_size: Limite do cache para evitar memory leak.
        """
        self.window_seconds = window_seconds
        self.max_cache_size = max_cache_size
        self.cache: dict[str, datetime] = {}
        self.stats = {
            "total_received": 0,
            "duplicates_removed": 0,
            "unique_passed": 0,
            "cache_evictions": 0,
        }

    def compute_fingerprint(self, event: dict) -> str:
        """
        Calcula fingerprint baseado em campos-chave do evento normalizado.
        Dois eventos sao considerados duplicatas se tem mesmo fingerprint
        dentro da janela temporal.
        """
        # Campos que definem a identidade do evento
        key_fields = [
            event.get("event.name", ""),
            event.get("service.name", ""),
            event.get("event.severity", ""),
            event.get("source.system", ""),
        ]

        # Para alertas: incluir status
        if event.get("source.type") == "alert":
            key_fields.append(event.get("event.status", ""))

        # Para deploys: incluir deploy ID
        if event.get("source.type") == "deploy":
            key_fields.append(
                event.get("attributes", {}).get("deploy.id", "")
            )

        # Para tickets: incluir ticket key
        if event.get("source.type") == "ticket":
            key_fields.append(
                event.get("attributes", {}).get("ticket.key", "")
            )

        fp_string = "|".join(str(f) for f in key_fields)
        return hashlib.sha256(fp_string.encode()).hexdigest()[:16]

    def _cleanup_expired(self, now: datetime):
        """Remove entradas expiradas do cache."""
        cutoff = now - timedelta(seconds=self.window_seconds)
        expired = [fp for fp, ts in self.cache.items() if ts < cutoff]
        for fp in expired:
            del self.cache[fp]
            self.stats["cache_evictions"] += 1

    def _enforce_cache_limit(self):
        """Evicta entradas mais antigas se cache exceder limite."""
        if len(self.cache) > self.max_cache_size:
            # Remover 20% mais antigo
            sorted_entries = sorted(self.cache.items(), key=lambda x: x[1])
            to_remove = len(self.cache) - int(self.max_cache_size * 0.8)
            for fp, _ in sorted_entries[:to_remove]:
                del self.cache[fp]
                self.stats["cache_evictions"] += 1

    def is_duplicate(self, event: dict) -> bool:
        """
        Verifica se evento e duplicata.
        Retorna True se ja visto na janela temporal.
        """
        self.stats["total_received"] += 1
        now = datetime.utcnow()

        # Limpeza periodica
        if self.stats["total_received"] % 100 == 0:
            self._cleanup_expired(now)
            self._enforce_cache_limit()

        fp = self.compute_fingerprint(event)

        if fp in self.cache:
            last_seen = self.cache[fp]
            if (now - last_seen).total_seconds() < self.window_seconds:
                self.stats["duplicates_removed"] += 1
                self.cache[fp] = now  # Atualizar timestamp
                return True

        # Novo evento ou janela expirada
        self.cache[fp] = now
        self.stats["unique_passed"] += 1
        return False

    def process(self, event: dict) -> Optional[dict]:
        """Processa evento: retorna o evento se unico, None se duplicata."""
        if self.is_duplicate(event):
            return None
        return event

    def get_stats(self) -> dict:
        """Retorna estatisticas de deduplicacao."""
        total = self.stats["total_received"]
        return {
            **self.stats,
            "dedup_rate": (
                self.stats["duplicates_removed"] / total * 100
                if total > 0 else 0
            ),
            "cache_size": len(self.cache),
        }


if __name__ == "__main__":
    from event_sources import generate_batch, prometheus_alert_source
    from normalizer import normalize_event

    print("=== Teste de Deduplicacao ===\n")

    dedup = EventDeduplicator(window_seconds=60)

    # Gerar 50 alertas (muitos serao do mesmo tipo -> duplicatas)
    events = generate_batch(prometheus_alert_source, count=50)
    results = []

    for event in events:
        normalized = normalize_event(event, "prometheus")
        for n in normalized:
            result = dedup.process(n)
            if result:
                results.append(result)

    stats = dedup.get_stats()
    print(f"Total recebidos:    {stats['total_received']}")
    print(f"Duplicatas removidas: {stats['duplicates_removed']}")
    print(f"Unicos passaram:    {stats['unique_passed']}")
    print(f"Taxa de dedup:      {stats['dedup_rate']:.1f}%")
    print(f"Cache size:         {stats['cache_size']}")

    # Teste: enviar o mesmo evento 10 vezes
    print("\n--- Teste: mesmo evento 10x ---")
    dedup2 = EventDeduplicator(window_seconds=60)
    test_event = {
        "event.name": "HighErrorRate",
        "service.name": "api-gateway",
        "event.severity": "critical",
        "source.type": "alert",
        "source.system": "prometheus",
        "event.status": "firing",
        "attributes": {},
    }

    accepted = 0
    for i in range(10):
        if dedup2.process(test_event):
            accepted += 1

    print(f"Enviados: 10, Aceitos: {accepted} (esperado: 1)")
    print(f"Stats: {dedup2.get_stats()}")
```

**Passo 2:** Executar e validar.

```bash
cd ~/aiops-labs/semana-02/pipeline
python3 deduplicator.py
```

### BREAK (20 min)

**Cenario:** Injetar duplicatas com timestamps levemente diferentes.

```python
# Dois alertas "iguais" mas com timestamps diferentes de 2 segundos
event_1 = {
    "event.name": "HighErrorRate",
    "service.name": "api-gateway",
    "event.severity": "critical",
    "source.type": "alert",
    "source.system": "prometheus",
    "event.status": "firing",
    "timestamp": "2024-01-15T10:00:00Z",
    "attributes": {"alert.fingerprint": "fp-12345"},
}

event_2 = {
    **event_1,
    "timestamp": "2024-01-15T10:00:02Z",  # 2s depois
    "attributes": {"alert.fingerprint": "fp-12346"},  # Fingerprint diferente!
}
```

Perguntas:
1. O deduplicador trata como duplicata? Deveria?
2. E se o fingerprint do Alertmanager for diferente mas o conteudo logico for igual?
3. Ajuste os campos usados no compute_fingerprint para cobrir este caso.

### EXPLAIN (5 min)

Sem abrir docs:

- Qual a diferenca entre deduplicacao e correlacao?
- Por que janela temporal e necessaria (por que nao deduplicar para sempre)?
- O que acontece se a janela for curta demais? E se for longa demais?

### REFINE (15 min)

Adicione metricas Prometheus ao deduplicador:

```python
from prometheus_client import Counter, Gauge

EVENTS_RECEIVED = Counter("dedup_events_received_total", "Total eventos recebidos")
EVENTS_DEDUPED = Counter("dedup_events_removed_total", "Eventos duplicados removidos")
CACHE_SIZE = Gauge("dedup_cache_size", "Tamanho atual do cache")
```

---

## Dia 4 — Pipeline de Validacao e Rejeicao

### READ (20 min)

Reler `deep-learning-applications-in-operations-research.pdf` Cap. 4 sobre qualidade de dados.

**Extrair:**
1. Tipos comuns de corrupcao em dados operacionais
2. Impacto de dados corrompidos em modelos ML
3. Quando rejeitar vs. quando corrigir dados

### BUILD (40 min)

**Objetivo:** Construir pipeline de validacao que rejeita dados corrompidos (timestamp errado, null, labels faltando).

Crie `pipeline/validator.py`:

```python
"""
Validador de eventos operacionais normalizados.
Rejeita eventos que nao atendem criterios minimos de qualidade.
"""
import json
from datetime import datetime, timedelta
from typing import Optional
from dataclasses import dataclass, field


@dataclass
class ValidationResult:
    """Resultado de validacao de um evento."""
    is_valid: bool
    event: dict
    errors: list[str] = field(default_factory=list)
    warnings: list[str] = field(default_factory=list)


class EventValidator:
    """Valida eventos normalizados contra regras de qualidade."""

    REQUIRED_FIELDS = [
        "timestamp",
        "event.name",
        "event.severity",
        "service.name",
        "source.type",
        "source.system",
    ]

    VALID_SEVERITIES = {"critical", "warning", "info"}
    VALID_SOURCE_TYPES = {"alert", "deploy", "ticket", "metric", "log"}
    VALID_SOURCE_SYSTEMS = {"prometheus", "github", "jira", "grafana", "otel", "custom"}

    def __init__(self, max_age_hours: int = 24, strict_mode: bool = False):
        """
        Args:
            max_age_hours: Eventos mais antigos que isso sao rejeitados.
            strict_mode: Se True, warnings tambem causam rejeicao.
        """
        self.max_age_hours = max_age_hours
        self.strict_mode = strict_mode
        self.stats = {
            "total_validated": 0,
            "accepted": 0,
            "rejected": 0,
            "errors_by_type": {},
        }

    def validate(self, event: dict) -> ValidationResult:
        """Valida um evento e retorna resultado detalhado."""
        self.stats["total_validated"] += 1
        errors = []
        warnings = []

        # --- Campos obrigatorios ---
        for field_name in self.REQUIRED_FIELDS:
            value = event.get(field_name)
            if value is None or value == "":
                errors.append(f"Campo obrigatorio ausente ou vazio: {field_name}")
            elif value == "unknown":
                warnings.append(f"Campo com valor generico 'unknown': {field_name}")

        # --- Validacao de timestamp ---
        ts_raw = event.get("timestamp")
        if ts_raw:
            try:
                if isinstance(ts_raw, str):
                    # Tentar parse ISO
                    ts = datetime.fromisoformat(ts_raw.replace("Z", "+00:00"))
                    now = datetime.now(ts.tzinfo) if ts.tzinfo else datetime.utcnow()

                    # Evento no futuro?
                    if ts > now + timedelta(minutes=5):
                        errors.append(
                            f"Timestamp no futuro: {ts_raw} "
                            f"(agora: {now.isoformat()})"
                        )

                    # Evento muito antigo?
                    if ts < now - timedelta(hours=self.max_age_hours):
                        warnings.append(
                            f"Timestamp muito antigo: {ts_raw} "
                            f"(limite: {self.max_age_hours}h)"
                        )
                else:
                    errors.append(f"Timestamp nao e string: {type(ts_raw)}")
            except (ValueError, TypeError) as e:
                errors.append(f"Timestamp invalido: {ts_raw} ({e})")

        # --- Validacao de enums ---
        severity = event.get("event.severity")
        if severity and severity not in self.VALID_SEVERITIES:
            errors.append(
                f"Severidade invalida: '{severity}'. "
                f"Validas: {self.VALID_SEVERITIES}"
            )

        source_type = event.get("source.type")
        if source_type and source_type not in self.VALID_SOURCE_TYPES:
            warnings.append(f"Tipo de fonte nao reconhecido: '{source_type}'")

        source_system = event.get("source.system")
        if source_system and source_system not in self.VALID_SOURCE_SYSTEMS:
            warnings.append(f"Sistema fonte nao reconhecido: '{source_system}'")

        # --- Validacao de service.name ---
        service = event.get("service.name", "")
        if service and len(service) > 253:
            errors.append(f"service.name muito longo: {len(service)} chars (max 253)")
        if service and not service.replace("-", "").replace("_", "").replace(".", "").isalnum():
            warnings.append(f"service.name com caracteres incomuns: '{service}'")

        # --- Resultado ---
        is_valid = len(errors) == 0
        if self.strict_mode and warnings:
            is_valid = False

        if is_valid:
            self.stats["accepted"] += 1
        else:
            self.stats["rejected"] += 1
            for error in errors:
                error_type = error.split(":")[0]
                self.stats["errors_by_type"][error_type] = (
                    self.stats["errors_by_type"].get(error_type, 0) + 1
                )

        return ValidationResult(
            is_valid=is_valid,
            event=event,
            errors=errors,
            warnings=warnings,
        )

    def get_stats(self) -> dict:
        """Retorna estatisticas de validacao."""
        total = self.stats["total_validated"]
        return {
            **self.stats,
            "rejection_rate": (
                self.stats["rejected"] / total * 100 if total > 0 else 0
            ),
        }


if __name__ == "__main__":
    validator = EventValidator(max_age_hours=24)

    # Eventos bons
    good_events = [
        {
            "timestamp": datetime.utcnow().isoformat() + "Z",
            "event.name": "HighErrorRate",
            "event.severity": "critical",
            "service.name": "api-gateway",
            "source.type": "alert",
            "source.system": "prometheus",
        },
        {
            "timestamp": datetime.utcnow().isoformat() + "Z",
            "event.name": "deploy",
            "event.severity": "info",
            "service.name": "payment-svc",
            "source.type": "deploy",
            "source.system": "github",
        },
    ]

    # Eventos ruins
    bad_events = [
        {
            # Sem timestamp
            "event.name": "test",
            "event.severity": "critical",
            "service.name": "svc",
            "source.type": "alert",
            "source.system": "prometheus",
        },
        {
            # Timestamp no futuro
            "timestamp": "2030-01-01T00:00:00Z",
            "event.name": "test",
            "event.severity": "critical",
            "service.name": "svc",
            "source.type": "alert",
            "source.system": "prometheus",
        },
        {
            # Severidade invalida
            "timestamp": datetime.utcnow().isoformat() + "Z",
            "event.name": "test",
            "event.severity": "SUPER_CRITICAL",
            "service.name": "svc",
            "source.type": "alert",
            "source.system": "prometheus",
        },
        {
            # Campos vazios
            "timestamp": "",
            "event.name": "",
            "event.severity": "",
            "service.name": "",
            "source.type": "",
            "source.system": "",
        },
    ]

    print("=== Eventos Validos ===")
    for event in good_events:
        result = validator.validate(event)
        print(f"  {event['event.name']}: valid={result.is_valid}")
        if result.warnings:
            print(f"    Warnings: {result.warnings}")

    print("\n=== Eventos Invalidos ===")
    for event in bad_events:
        result = validator.validate(event)
        print(f"  valid={result.is_valid}")
        for error in result.errors:
            print(f"    ERRO: {error}")
        for warning in result.warnings:
            print(f"    WARN: {warning}")

    print(f"\n=== Estatisticas ===")
    stats = validator.get_stats()
    print(f"Total: {stats['total_validated']}")
    print(f"Aceitos: {stats['accepted']}")
    print(f"Rejeitados: {stats['rejected']}")
    print(f"Taxa rejeicao: {stats['rejection_rate']:.1f}%")
    print(f"Erros por tipo: {stats['errors_by_type']}")
```

### BREAK (20 min)

**Cenario:** Injetar 10% de dados corrompidos e medir taxa de rejeicao.

```python
import random
from datetime import datetime

def corrupt_event(event: dict, corruption_type: str) -> dict:
    """Corrompe um evento de forma especifica."""
    corrupted = event.copy()

    if corruption_type == "null_timestamp":
        corrupted["timestamp"] = None
    elif corruption_type == "future_timestamp":
        corrupted["timestamp"] = "2035-06-15T00:00:00Z"
    elif corruption_type == "empty_service":
        corrupted["service.name"] = ""
    elif corruption_type == "invalid_severity":
        corrupted["event.severity"] = "banana"
    elif corruption_type == "missing_fields":
        del corrupted["event.name"]

    return corrupted
```

Gere 100 eventos, corrompa 10 de formas diferentes e passe pelo validador. A taxa de rejeicao deve ser ~10%.

### EXPLAIN (5 min)

Sem abrir docs:

- Quais sao os 3 maiores riscos de qualidade de dados no seu ambiente?
- Quando voce deve rejeitar um evento vs. corrigir e aceitar?
- O que acontece com um modelo de anomalia treinado com 10% de dados corrompidos?

### REFINE (15 min)

Adicione uma regra de validacao que detecta "campos fantasma" -- campos que existem no evento mas nao fazem parte do schema esperado. Isso ajuda a detectar misconfiguracao de fontes.

---

## Dia 5 — Pipeline Completo: Ingestao -> Validacao -> Normalizacao -> Deduplicacao

### READ (20 min)

Reler secoes sobre pipelines de dados nos PDFs ja lidos. Focar em como falhas em cada estagio propagam.

**Extrair:**
1. Como pipeline stages se conectam?
2. O que acontece quando um stage falha silenciosamente?
3. Como detectar degradacao de qualidade em tempo real?

### BUILD (40 min)

**Objetivo:** Integrar todos os componentes em pipeline completo end-to-end.

Crie `pipeline/pipeline.py`:

```python
"""
Pipeline completo de ingestao de eventos operacionais.
Fluxo: Ingestao -> Validacao -> Normalizacao -> Deduplicacao -> Output

Cada estagio pode falhar independentemente.
Todas as falhas sao registradas, nao silenciadas.
"""
import json
import time
from datetime import datetime
from typing import Optional
from dataclasses import dataclass, field

from event_sources import (
    prometheus_alert_source,
    github_deploy_source,
    jira_ticket_source,
    generate_batch,
)
from normalizer import normalize_event
from validator import EventValidator
from deduplicator import EventDeduplicator


@dataclass
class PipelineStats:
    """Estatisticas consolidadas do pipeline."""
    total_ingested: int = 0
    normalization_errors: int = 0
    validation_rejected: int = 0
    duplicates_removed: int = 0
    output_accepted: int = 0
    stage_errors: dict = field(default_factory=dict)

    def summary(self) -> str:
        total = self.total_ingested or 1
        return (
            f"\n{'='*50}\n"
            f"PIPELINE STATS\n"
            f"{'='*50}\n"
            f"Total ingeridos:       {self.total_ingested}\n"
            f"Erros normalizacao:    {self.normalization_errors} "
            f"({self.normalization_errors/total*100:.1f}%)\n"
            f"Rejeitados validacao:  {self.validation_rejected} "
            f"({self.validation_rejected/total*100:.1f}%)\n"
            f"Duplicatas removidas:  {self.duplicates_removed} "
            f"({self.duplicates_removed/total*100:.1f}%)\n"
            f"Output aceitos:        {self.output_accepted} "
            f"({self.output_accepted/total*100:.1f}%)\n"
            f"{'='*50}"
        )


class EventPipeline:
    """Pipeline de processamento de eventos operacionais."""

    def __init__(self,
                 dedup_window_seconds: int = 300,
                 max_age_hours: int = 24,
                 strict_validation: bool = False):
        self.validator = EventValidator(
            max_age_hours=max_age_hours,
            strict_mode=strict_validation
        )
        self.deduplicator = EventDeduplicator(
            window_seconds=dedup_window_seconds
        )
        self.stats = PipelineStats()
        self.output_buffer: list[dict] = []

    def process_raw_event(self, raw_event: dict, source: str) -> list[dict]:
        """
        Processa um evento raw completo pelo pipeline.
        Retorna lista de eventos aceitos (pode ser 0 ou mais).
        """
        self.stats.total_ingested += 1
        accepted = []

        # Stage 1: Normalizacao
        try:
            normalized_events = normalize_event(raw_event, source)
        except Exception as e:
            self.stats.normalization_errors += 1
            self.stats.stage_errors.setdefault("normalization", []).append(str(e))
            return []

        for event in normalized_events:
            # Stage 2: Validacao
            validation_result = self.validator.validate(event)
            if not validation_result.is_valid:
                self.stats.validation_rejected += 1
                continue

            # Stage 3: Deduplicacao
            deduped = self.deduplicator.process(event)
            if deduped is None:
                self.stats.duplicates_removed += 1
                continue

            # Stage 4: Output
            self.stats.output_accepted += 1
            self.output_buffer.append(deduped)
            accepted.append(deduped)

        return accepted

    def flush_output(self) -> list[dict]:
        """Retorna e limpa o buffer de output."""
        output = self.output_buffer.copy()
        self.output_buffer.clear()
        return output

    def get_stats(self) -> PipelineStats:
        return self.stats


class SilenceDetector:
    """Detecta quando uma fonte para de emitir eventos."""

    def __init__(self, max_silence_seconds: int = 300):
        self.max_silence_seconds = max_silence_seconds
        self.last_seen: dict[str, datetime] = {}

    def register_event(self, source: str):
        """Registra que uma fonte emitiu evento."""
        self.last_seen[source] = datetime.utcnow()

    def check_silence(self) -> list[dict]:
        """Verifica se alguma fonte esta em silencio."""
        now = datetime.utcnow()
        alerts = []

        for source, last in self.last_seen.items():
            silence_seconds = (now - last).total_seconds()
            if silence_seconds > self.max_silence_seconds:
                alerts.append({
                    "source": source,
                    "silent_seconds": silence_seconds,
                    "last_seen": last.isoformat(),
                    "alert": f"Fonte '{source}' silenciosa ha "
                             f"{silence_seconds:.0f}s "
                             f"(limite: {self.max_silence_seconds}s)",
                })

        return alerts


def run_pipeline_demo():
    """Demonstracao completa do pipeline."""
    print("=== Pipeline de Ingestao de Eventos ===\n")

    pipeline = EventPipeline(
        dedup_window_seconds=60,
        max_age_hours=24,
        strict_validation=False,
    )
    silence_detector = SilenceDetector(max_silence_seconds=10)

    # Gerar eventos de cada fonte
    sources = {
        "prometheus": generate_batch(prometheus_alert_source, count=30),
        "github": generate_batch(github_deploy_source, count=15),
        "jira": generate_batch(jira_ticket_source, count=15),
    }

    # Processar todos os eventos
    for source_name, events in sources.items():
        print(f"\nProcessando {len(events)} eventos de {source_name}...")
        silence_detector.register_event(source_name)

        for event in events:
            accepted = pipeline.process_raw_event(event, source_name)
            for a in accepted:
                print(f"  ACEITO: {a['event.name']} | "
                      f"{a['service.name']} | "
                      f"{a['event.severity']}")

    # Estatisticas
    print(pipeline.get_stats().summary())

    # Output final
    output = pipeline.flush_output()
    print(f"\nEventos no output: {len(output)}")

    # Breakdown por fonte
    by_source = {}
    for event in output:
        src = event.get("source.system", "unknown")
        by_source[src] = by_source.get(src, 0) + 1
    print(f"Por fonte: {by_source}")

    # Breakdown por severidade
    by_severity = {}
    for event in output:
        sev = event.get("event.severity", "unknown")
        by_severity[sev] = by_severity.get(sev, 0) + 1
    print(f"Por severidade: {by_severity}")

    # Verificar silencio (simular fonte que parou)
    print("\n--- Deteccao de Silencio ---")
    time.sleep(1)
    # Registrar apenas 2 das 3 fontes como "ativas"
    silence_detector.register_event("prometheus")
    silence_detector.register_event("github")
    # jira nao emitiu -> sera detectada apos timeout
    # (neste demo o timeout e curto)

    silences = silence_detector.check_silence()
    if silences:
        for s in silences:
            print(f"  ALERTA: {s['alert']}")
    else:
        print("  Todas as fontes ativas.")


if __name__ == "__main__":
    run_pipeline_demo()
```

**Passo 2:** Executar o pipeline completo.

```bash
cd ~/aiops-labs/semana-02/pipeline
python3 pipeline.py
```

### BREAK (20 min)

**Cenario:** Simular fonte que para de emitir dados e detectar o silencio.

1. Modifique o demo para que a fonte Jira pare apos 5 eventos
2. Continue processando Prometheus e GitHub por mais 30 segundos
3. Verifique que o SilenceDetector alerta sobre Jira

Perguntas:
- O pipeline continua funcionando quando uma fonte morre?
- A falta de dados e diferente de dados corrompidos? Como tratar cada caso?
- O que acontece se o SilenceDetector tambem falhar?

### EXPLAIN (5 min)

Sem abrir docs:

- Como detectaria degradacao de qualidade automaticamente sem interromper o pipeline?
- Qual a diferenca entre uma fonte silenciosa e uma fonte emitindo lixo?
- Se voce precisasse adicionar uma quarta fonte (ex: PagerDuty), o que precisaria mudar?

### REFINE (15 min)

Adicione metricas ao pipeline:

```python
# No pipeline.py, apos cada stage, emitir metrica
# Taxa de rejeicao por fonte nos ultimos 5 minutos
# Latencia de processamento por stage
# Alerta se taxa de rejeicao > 20% para qualquer fonte
```

Implemente as metricas e crie uma funcao `health_check()` que retorna o status consolidado do pipeline.

---

## Checkpoint de Validacao — Semana 02

Antes de avancar para a Semana 03, confirme:

- [ ] 3 fontes de eventos simuladas (Prometheus, GitHub, Jira) emitindo dados diferentes
- [ ] Normalizador que converte qualquer fonte para schema unico baseado em OTel Semantic Conventions
- [ ] Deduplicador funcional com janela temporal e taxa de dedup mensuravel
- [ ] Validador que rejeita dados corrompidos com estatisticas detalhadas
- [ ] Pipeline completo integrando todos os componentes
- [ ] Detector de silencio funcional
- [ ] Responder sem docs: "Por que normalizacao e pre-requisito para correlacao?"
- [ ] Responder sem docs: "Qual a diferenca entre deduplicacao e correlacao?"

**Se faltou algum item:** repita o lab correspondente antes de prosseguir.
