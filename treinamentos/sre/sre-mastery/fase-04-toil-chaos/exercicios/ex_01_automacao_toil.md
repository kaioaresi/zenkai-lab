# Exercício 01 — Automação de Toil: On-Call Checker

**Dificuldade:** Médio
**Tempo estimado:** 60 minutos

---

## Contexto

O time de on-call gasta toda segunda-feira de manhã executando os seguintes checks manualmente:

1. Verificar se 5 URLs críticas respondem com 2xx
2. Verificar disk usage em `/var/log` (alerta se > 80%)
3. Verificar certificados SSL que expiram em < 30 dias

Você precisa automatizar esse processo em um único script Python que:
- Execute todos os checks sem intervenção humana
- Retorne exit code `0` se tudo ok, `1` se há algum problema
- Gere relatório JSON estruturado no stdout
- Possa ser usado como health exporter (bônus)

---

## Requisitos Obrigatórios

### 1. Check de URLs

```python
URLS_TO_CHECK = [
    {"name": "prometheus", "url": "http://localhost:9090/-/healthy"},
    {"name": "grafana", "url": "http://localhost:3000/api/health"},
    {"name": "alertmanager", "url": "http://localhost:9093/-/healthy"},
    {"name": "sample-app", "url": "http://localhost:8080/"},
    {"name": "prometheus-metrics", "url": "http://localhost:9090/metrics"},
]
```

Para cada URL:
- Status code deve ser 2xx
- Latência deve ser < 5s (timeout)
- Registrar: `name`, `url`, `status_code`, `latency_ms`, `healthy: bool`

### 2. Check de Disk Usage

```python
DISK_PATHS = [
    {"path": "/var/log", "threshold_pct": 80},
    {"path": "/tmp", "threshold_pct": 90},
]
```

Use `shutil.disk_usage(path)` para verificar. Registrar: `path`, `used_pct`, `free_gb`, `healthy: bool`.

### 3. Check de Certificados SSL

```python
DOMAINS_TO_CHECK = [
    {"host": "google.com", "port": 443},
    {"host": "github.com", "port": 443},
]
CERT_EXPIRY_WARN_DAYS = 30
```

Use `ssl` e `socket` da stdlib para conectar e obter a data de expiração. Registrar: `host`, `days_until_expiry`, `expiry_date`, `healthy: bool`.

---

## Formato do Relatório

O script deve imprimir no stdout um JSON com esta estrutura:

```json
{
  "timestamp": "2026-03-25T14:00:00Z",
  "overall_healthy": false,
  "summary": {
    "total_checks": 12,
    "passed": 10,
    "failed": 2
  },
  "checks": {
    "urls": [...],
    "disk": [...],
    "ssl_certs": [...]
  }
}
```

---

## Critérios de Aceitação

| Critério | Obrigatório |
|----------|-------------|
| Script executa sem erros quando todos os checks passam | Sim |
| Exit code `0` quando tudo ok, `1` quando há falha | Sim |
| JSON estruturado no stdout com todas as seções | Sim |
| Sem dependências externas (somente stdlib Python 3.8+) | Sim |
| `shutil.disk_usage` usado para disk check | Sim |
| SSL check usa `ssl.create_default_context()` | Sim |
| Timeout configurável via constante no topo do script | Sim |

---

## Bônus: Prometheus Exporter

Se quiser expor os resultados como métricas Prometheus (para eliminar o script de on-call totalmente e alertar automaticamente), adicione ao script:

```python
def generate_prometheus_metrics(results: dict) -> str:
    """
    Gera texto em formato Prometheus text exposition format.
    https://prometheus.io/docs/instrumenting/exposition_formats/
    """
    lines = []
    lines.append("# HELP sre_check_healthy 1 if check passed, 0 if failed")
    lines.append("# TYPE sre_check_healthy gauge")

    for check in results["checks"]["urls"]:
        labels = f'type="url",name="{check["name"]}"'
        value = 1 if check["healthy"] else 0
        lines.append(f'sre_check_healthy{{{labels}}} {value}')

    # ... adicione disk e ssl

    return "\n".join(lines) + "\n"
```

Servindo esse output em `/metrics`, você pode scrapeá-lo com Prometheus e criar alertas baseados nas métricas — eliminando completamente o toil manual.
