# Lab 01 — Toil Identification & Automation

## Objetivo

Identificar toil real, calcular seu custo anual em horas, e automatizar com um script Python funcional que executa sem intervenção humana e gera log JSON estruturado.

**Resultado esperado**: script que roda via systemd timer ou cron, executa healthcheck + restart automático, e registra tudo em JSON estruturado.

---

## Exercício 1: Mapeamento de Toil

Antes de automatizar, é necessário identificar e quantificar o toil. O que não é medido não pode ser eliminado.

### O processo manual a ser analisado

Considere que você herdou um ambiente com as seguintes tarefas operacionais recorrentes que você faz manualmente hoje:

**Processo A: Restart de pods/serviços que falham**
- Você recebe alerta que o serviço `worker-queue` ficou down
- Você verifica o status manualmente: `systemctl status worker-queue`
- Você reinicia: `systemctl restart worker-queue`
- Você verifica que voltou: `curl http://localhost:8082/health`
- Frequência: 4x por semana
- Tempo médio: 12 minutos por ocorrência (inclui diagnóstico básico e confirmação)

**Processo B: Rotação de logs**
- Todo domingo você verifica: `du -sh /var/log/app/*.log`
- Se > 1GB, você comprime os logs antigos: `gzip /var/log/app/*.log.1`
- Você move para o diretório de arquivo: `mv /var/log/app/*.log.1.gz /archive/`
- Frequência: 1x por semana
- Tempo médio: 15 minutos

**Processo C: Verificação de certificados SSL**
- Toda segunda-feira você verifica 8 domínios manualmente
- Para cada domínio: `echo | openssl s_client -connect domain.com:443 2>/dev/null | openssl x509 -noout -dates`
- Você anota os que vencem em < 30 dias no Slack
- Frequência: 1x por semana
- Tempo médio: 25 minutos (8 domínios × ~3 min cada)

### Calcular custo anual

Preencha a tabela abaixo e depois confira com o gabarito:

| Processo | Tempo/ocorrência | Frequência | Horas/semana | Horas/ano |
|----------|-----------------|------------|--------------|-----------|
| Restart de serviço (Processo A) | 12 min | 4x/semana | ? | ? |
| Rotação de logs (Processo B) | 15 min | 1x/semana | ? | ? |
| Verificação de certificados (Processo C) | 25 min | 1x/semana | ? | ? |
| **Total** | — | — | **?** | **?** |

**Gabarito:**
```
Processo A: 4 × 12 / 60 = 0.8 horas/semana → 0.8 × 52 = 41.6 horas/ano
Processo B: 1 × 15 / 60 = 0.25 horas/semana → 0.25 × 52 = 13 horas/ano
Processo C: 1 × 25 / 60 = 0.42 horas/semana → 0.42 × 52 = 21.8 horas/ano
Total: 76.4 horas/ano ≈ 9.5 dias úteis de trabalho
```

### Calcular ROI da automação

```python
#!/usr/bin/env python3
# Executar para calcular ROI: python3 roi_calc.py

toil_anual_horas = 76.4
custo_hora_engineer = 150  # R$/hora (estimativa conservadora)
custo_toil_anual = toil_anual_horas * custo_hora_engineer

tempo_automacao_horas = 8  # horas para automatizar os três processos
custo_automacao = tempo_automacao_horas * custo_hora_engineer

roi = custo_toil_anual / custo_automacao
break_even_semanas = (tempo_automacao_horas / toil_anual_horas) * 52

print(f"Custo anual do toil:  R$ {custo_toil_anual:>10,.0f}")
print(f"Custo da automação:   R$ {custo_automacao:>10,.0f}")
print(f"ROI:                  {roi:.1f}x")
print(f"Break even:           {break_even_semanas:.1f} semanas")

# Saída esperada:
# Custo anual do toil:  R$     11.460
# Custo da automação:   R$      1.200
# ROI:                  9.6x
# Break even:           5.4 semanas
```

---

## Exercício 2: Script de Automação — Healthcheck e Restart Automático

Este script automatiza o Processo A: verificar se serviços estão saudáveis e reiniciá-los se necessário.

### Instalar dependências

```bash
# Criar estrutura de diretórios
mkdir -p /opt/sre-automation
mkdir -p /var/log/sre-automation

# Sem dependências externas — usa somente stdlib do Python 3.8+
python3 --version
```

### Script completo: service_healthcheck.py

```python
#!/usr/bin/env python3
"""
/opt/sre-automation/service_healthcheck.py

Healthcheck automático com restart de serviço.
Elimina toil de verificação manual e restart de containers/systemd services.

Uso: python3 service_healthcheck.py
Exit code: 0 = todos healthy, 1 = um ou mais com problema

Formato de log: JSON Lines (um objeto JSON por linha) para fácil ingestão
em Loki, Splunk, ou CloudWatch Logs.
"""

import json
import os
import subprocess
import sys
import time
import urllib.request
import urllib.error
from dataclasses import dataclass
from datetime import datetime, timezone
from typing import Optional


# ─── Configuração ────────────────────────────────────────────────────────────

SERVICES = [
    {
        "name": "prometheus",
        "health_url": "http://localhost:9090/-/healthy",
        "restart_method": "docker",
        "restart_target": "prometheus",
        "timeout_seconds": 5,
        "max_restarts_per_hour": 3,
    },
    {
        "name": "grafana",
        "health_url": "http://localhost:3000/api/health",
        "restart_method": "docker",
        "restart_target": "grafana",
        "timeout_seconds": 5,
        "max_restarts_per_hour": 3,
    },
    {
        "name": "alertmanager",
        "health_url": "http://localhost:9093/-/healthy",
        "restart_method": "docker",
        "restart_target": "alertmanager",
        "timeout_seconds": 5,
        "max_restarts_per_hour": 3,
    },
    {
        "name": "sample-app",
        "health_url": "http://localhost:8080/health",
        "restart_method": "docker",
        "restart_target": "sample-app",
        "timeout_seconds": 5,
        "max_restarts_per_hour": 2,
    },
]

LOG_FILE = "/var/log/sre-automation/healthcheck.jsonl"
RESTART_HISTORY_FILE = "/tmp/sre_restart_history.json"


# ─── Logging estruturado em JSON ────────────────────────────────────────────

def log(level: str, message: str, **fields) -> None:
    """Emite linha de log em formato JSON para stdout e arquivo."""
    entry = {
        "timestamp": datetime.now(timezone.utc).isoformat(),
        "level": level.upper(),
        "message": message,
        **{k: v for k, v in fields.items() if v is not None},
    }
    line = json.dumps(entry)
    print(line)

    try:
        os.makedirs(os.path.dirname(LOG_FILE), exist_ok=True)
        with open(LOG_FILE, "a") as f:
            f.write(line + "\n")
    except IOError as e:
        print(json.dumps({
            "timestamp": datetime.now(timezone.utc).isoformat(),
            "level": "ERROR",
            "message": f"Failed to write to log file: {e}",
        }))


# ─── Gerenciamento de histórico de restarts ──────────────────────────────────

def load_restart_history() -> dict:
    if not os.path.exists(RESTART_HISTORY_FILE):
        return {}
    try:
        with open(RESTART_HISTORY_FILE) as f:
            return json.load(f)
    except (json.JSONDecodeError, IOError):
        return {}


def save_restart_history(history: dict) -> None:
    try:
        with open(RESTART_HISTORY_FILE, "w") as f:
            json.dump(history, f)
    except IOError as e:
        log("error", f"Failed to save restart history: {e}")


def get_restarts_in_last_hour(service_name: str, history: dict) -> int:
    now = time.time()
    one_hour_ago = now - 3600
    timestamps = history.get(service_name, [])
    return sum(1 for ts in timestamps if ts > one_hour_ago)


def record_restart(service_name: str, history: dict) -> dict:
    now = time.time()
    one_hour_ago = now - 3600
    timestamps = history.get(service_name, [])
    # Manter somente última hora para não crescer indefinidamente
    timestamps = [ts for ts in timestamps if ts > one_hour_ago]
    timestamps.append(now)
    history[service_name] = timestamps
    return history


# ─── Healthcheck HTTP ────────────────────────────────────────────────────────

@dataclass
class CheckResult:
    service_name: str
    healthy: bool
    http_status: Optional[int] = None
    response_time_ms: Optional[float] = None
    error: Optional[str] = None


def check_health(service: dict) -> CheckResult:
    start = time.monotonic()
    try:
        req = urllib.request.Request(
            service["health_url"],
            headers={"User-Agent": "sre-healthcheck/1.0"},
        )
        with urllib.request.urlopen(req, timeout=service["timeout_seconds"]) as resp:
            elapsed_ms = (time.monotonic() - start) * 1000
            healthy = 200 <= resp.status < 300
            return CheckResult(
                service_name=service["name"],
                healthy=healthy,
                http_status=resp.status,
                response_time_ms=round(elapsed_ms, 2),
                error=None if healthy else f"HTTP {resp.status}",
            )
    except urllib.error.HTTPError as e:
        elapsed_ms = (time.monotonic() - start) * 1000
        return CheckResult(
            service_name=service["name"],
            healthy=False,
            http_status=e.code,
            response_time_ms=round(elapsed_ms, 2),
            error=f"HTTP {e.code}: {e.reason}",
        )
    except urllib.error.URLError as e:
        elapsed_ms = (time.monotonic() - start) * 1000
        return CheckResult(
            service_name=service["name"],
            healthy=False,
            response_time_ms=round(elapsed_ms, 2),
            error=f"Connection failed: {e.reason}",
        )
    except Exception as e:
        elapsed_ms = (time.monotonic() - start) * 1000
        return CheckResult(
            service_name=service["name"],
            healthy=False,
            response_time_ms=round(elapsed_ms, 2),
            error=str(e),
        )


# ─── Restart de serviço ──────────────────────────────────────────────────────

def restart_service(method: str, target: str) -> tuple:
    """
    Reinicia serviço pelo método configurado.
    Retorna (sucesso: bool, mensagem: str).
    """
    if method == "docker":
        try:
            result = subprocess.run(
                ["docker", "restart", target],
                capture_output=True,
                text=True,
                timeout=30,
            )
            if result.returncode == 0:
                return True, f"docker restart {target}: ok"
            return False, f"docker restart failed: {result.stderr.strip()}"
        except subprocess.TimeoutExpired:
            return False, "docker restart timed out after 30s"
        except FileNotFoundError:
            return False, "docker not found in PATH"

    elif method == "systemd":
        try:
            result = subprocess.run(
                ["systemctl", "restart", target],
                capture_output=True,
                text=True,
                timeout=30,
            )
            if result.returncode == 0:
                return True, f"systemctl restart {target}: ok"
            return False, f"systemctl restart failed: {result.stderr.strip()}"
        except subprocess.TimeoutExpired:
            return False, "systemctl restart timed out after 30s"
        except FileNotFoundError:
            return False, "systemctl not found"
        except PermissionError:
            return False, "Permission denied — run as root or with sudo"

    else:
        return False, f"Unknown restart method: {method}"


def wait_for_healthy(service: dict, max_wait_seconds: int = 30) -> bool:
    """Aguarda o serviço ficar healthy após restart. Polling a cada 5s."""
    deadline = time.monotonic() + max_wait_seconds
    attempt = 0
    while time.monotonic() < deadline:
        time.sleep(5)
        attempt += 1
        result = check_health(service)
        if result.healthy:
            log("info", f"Service healthy after restart",
                service=service["name"],
                attempt=attempt,
                response_time_ms=result.response_time_ms)
            return True
        log("debug", f"Still waiting for service to become healthy",
            service=service["name"],
            attempt=attempt,
            error=result.error)
    return False


# ─── Lógica principal por serviço ────────────────────────────────────────────

def process_service(service: dict, history: dict) -> tuple:
    """
    Verifica e opcionalmente reinicia um serviço.
    Retorna (any_issue: bool, history atualizado).
    """
    result = check_health(service)

    if result.healthy:
        log("info", "healthcheck ok",
            service=service["name"],
            http_status=result.http_status,
            response_time_ms=result.response_time_ms)
        return False, history

    # Serviço unhealthy
    log("warning", "service unhealthy",
        service=service["name"],
        http_status=result.http_status,
        error=result.error)

    # Verificar limite de restarts
    restarts_last_hour = get_restarts_in_last_hour(service["name"], history)
    max_restarts = service.get("max_restarts_per_hour", 3)

    if restarts_last_hour >= max_restarts:
        log("error",
            "restart limit reached — manual intervention required",
            service=service["name"],
            restarts_last_hour=restarts_last_hour,
            max_allowed=max_restarts)
        return True, history

    # Executar restart
    log("info", "attempting restart",
        service=service["name"],
        method=service["restart_method"],
        target=service["restart_target"],
        restart_number=restarts_last_hour + 1,
        max_allowed=max_restarts)

    success, message = restart_service(
        service["restart_method"],
        service["restart_target"],
    )

    history = record_restart(service["name"], history)
    save_restart_history(history)

    if not success:
        log("error", "restart failed",
            service=service["name"],
            error=message)
        return True, history

    log("info", "restart executed, waiting for health",
        service=service["name"],
        message=message)

    recovered = wait_for_healthy(service)

    if recovered:
        log("info", "service recovered after restart", service=service["name"])
        return False, history
    else:
        log("error", "service still unhealthy after restart",
            service=service["name"])
        return True, history


def main() -> int:
    log("info", "healthcheck cycle started", service_count=len(SERVICES))

    history = load_restart_history()
    any_issues = False

    for service in SERVICES:
        try:
            has_issue, history = process_service(service, history)
            if has_issue:
                any_issues = True
        except Exception as e:
            log("error", "unexpected error processing service",
                service=service["name"], error=str(e))
            any_issues = True

    # Sumário final
    log("info", "healthcheck cycle completed",
        result="issues_found" if any_issues else "all_healthy")

    return 1 if any_issues else 0


if __name__ == "__main__":
    sys.exit(main())
```

### Testar o script

```bash
# Salvar o script
cat > /opt/sre-automation/service_healthcheck.py << 'SCRIPT'
# [conteúdo do script acima]
SCRIPT

chmod +x /opt/sre-automation/service_healthcheck.py

# Testar execução — deve verificar todos os serviços configurados
python3 /opt/sre-automation/service_healthcheck.py
echo "Exit code: $?"

# Verificar log estruturado
cat /var/log/sre-automation/healthcheck.jsonl

# Pretty print do log para leitura
cat /var/log/sre-automation/healthcheck.jsonl \
  | while IFS= read -r line; do
      echo "$line" | python3 -m json.tool
      echo "---"
    done

# Testar comportamento com serviço down: parar um container e rodar o script
docker stop grafana 2>/dev/null || echo "grafana não está rodando (ok para o teste)"
python3 /opt/sre-automation/service_healthcheck.py
echo "Exit code após falha: $?"
# Esperado: 1 (issues found) e log com level=warning/error para grafana
```

---

## Exercício 3: Agendar a Execução Automática

### Abordagem 1: systemd Timer (Recomendado para Linux moderno)

```bash
# Service unit — define O QUE executar
sudo tee /etc/systemd/system/sre-healthcheck.service << 'EOF'
[Unit]
Description=SRE Service Healthcheck and Auto-Restart
Documentation=https://wiki.internal/sre/runbooks/healthcheck-automation
After=network.target docker.service

[Service]
Type=oneshot
User=root
ExecStart=/usr/bin/python3 /opt/sre-automation/service_healthcheck.py
StandardOutput=journal
StandardError=journal
SyslogIdentifier=sre-healthcheck
Environment="LOG_LEVEL=INFO"
TimeoutStartSec=120

[Install]
WantedBy=multi-user.target
EOF

# Timer unit — define QUANDO executar
sudo tee /etc/systemd/system/sre-healthcheck.timer << 'EOF'
[Unit]
Description=SRE Service Healthcheck — a cada 2 minutos
Requires=sre-healthcheck.service

[Timer]
# Executa a cada 2 minutos, em qualquer hora e dia
OnCalendar=*:0/2
# Aguarda 30s após boot (serviços precisam de tempo para iniciar)
OnBootSec=30s
# Se o sistema ficou offline durante o horário agendado, executa assim que voltar
Persistent=true
# Jitter aleatório de até 30s para evitar thundering herd em múltiplos hosts
RandomizedDelaySec=30

[Install]
WantedBy=timers.target
EOF

# Ativar
sudo systemctl daemon-reload
sudo systemctl enable sre-healthcheck.timer
sudo systemctl start sre-healthcheck.timer

# Verificar status
sudo systemctl status sre-healthcheck.timer
sudo systemctl list-timers sre-healthcheck.timer --no-pager

# Saída esperada:
# NEXT                        LEFT     LAST                        PASSED UNIT
# Thu 2026-03-26 14:02:00 UTC 1min 42s Thu 2026-03-26 14:00:00 UTC 18s ago sre-healthcheck.timer

# Executar manualmente para testar
sudo systemctl start sre-healthcheck.service

# Ver logs via journalctl
sudo journalctl -u sre-healthcheck.service -f
sudo journalctl -u sre-healthcheck.service --since "30 minutes ago" --no-pager
```

### Abordagem 2: Cron (Compatível com qualquer Unix)

```bash
# Wrapper para cron com lock (evita sobreposição de execuções)
sudo tee /opt/sre-automation/run_healthcheck.sh << 'SCRIPT'
#!/bin/bash
# Wrapper para cron — gerencia lock e log

LOCKFILE="/tmp/sre-healthcheck.lock"
LOG_FILE="/var/log/sre-automation/healthcheck.jsonl"

# Evitar execuções sobrepostas
if [ -f "$LOCKFILE" ]; then
    PID=$(cat "$LOCKFILE")
    if kill -0 "$PID" 2>/dev/null; then
        echo "{\"timestamp\":\"$(date -u +%Y-%m-%dT%H:%M:%SZ)\",\"level\":\"WARN\",\"message\":\"Already running (PID $PID), skipping\"}" >> "$LOG_FILE"
        exit 0
    fi
fi

echo $$ > "$LOCKFILE"
trap "rm -f $LOCKFILE" EXIT INT TERM

/usr/bin/python3 /opt/sre-automation/service_healthcheck.py
EXIT_CODE=$?

echo "{\"timestamp\":\"$(date -u +%Y-%m-%dT%H:%M:%SZ)\",\"level\":\"INFO\",\"message\":\"cron run completed\",\"exit_code\":$EXIT_CODE}" >> "$LOG_FILE"
exit $EXIT_CODE
SCRIPT

chmod +x /opt/sre-automation/run_healthcheck.sh

# Configurar crontab para rodar a cada 2 minutos
# Adicionar via here-doc (não precisa abrir editor):
(crontab -l 2>/dev/null; echo "*/2 * * * * /opt/sre-automation/run_healthcheck.sh") | crontab -

# Verificar
crontab -l

# Monitorar próxima execução
tail -f /var/log/sre-automation/healthcheck.jsonl
```

### Comparação: systemd Timer vs Cron

| Critério | systemd Timer | Cron |
|----------|--------------|------|
| Disponibilidade | Linux moderno (systemd) | Universal (Unix/Linux/macOS) |
| Logging | Integrado com journald (`journalctl`) | Separado, manual |
| Catch-up após downtime | Sim (`Persistent=true`) | Não (perde execuções) |
| Lock automático | Via systemd (Type=oneshot) | Manual (lockfile necessário) |
| Monitoramento | `systemctl status`, `list-timers` | `crontab -l`, checar logs |
| Dependências | Suporta `After=docker.service` | Não |
| Recomendação | Ambientes Linux modernos | Portabilidade máxima |

---

## Critério de Sucesso

Para considerar este lab completo:

- [ ] Calculou custo anual dos 3 processos de toil (resposta: 76.4 horas/ano)
- [ ] Calculou ROI da automação (resposta: ~9.6x com break even em ~5.4 semanas)
- [ ] Script executa sem erros (`python3 service_healthcheck.py` roda e finaliza com exit 0 quando todos healthy)
- [ ] Cada ação do script gera entrada JSON no log com: timestamp, level, message, service
- [ ] Script detecta serviço down e tenta restart (teste: pare um container e rode o script)
- [ ] Script respeita `max_restarts_per_hour` e emite `level=error` quando limite atingido
- [ ] Configurou systemd timer OU cron — `systemctl list-timers` ou `crontab -l` confirma
- [ ] `journalctl -u sre-healthcheck.service` mostra execuções automáticas
- [ ] Você consegue explicar por que `Persistent=true` no systemd timer é importante para um healthcheck
