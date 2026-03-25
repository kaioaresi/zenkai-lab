# Lab 01 — Incident Simulation com Toxiproxy

## Objetivo

Conduzir uma resposta estruturada a um incidente real simulado: API de pagamentos com latência p99 escalando de 100ms para 3s. Ao final, você terá uma timeline completa do incidente e o root cause identificado.

Este lab simula o que acontece na vida real: você não sabe o que está errado — precisa detectar, triar, mitigar, e resolver com as ferramentas e métricas disponíveis.

**Resultado esperado**: timeline preenchida com >= 5 entradas e root cause documentado.

---

## Pré-requisitos

- Docker instalado e rodando
- `curl` disponível
- Acesso ao Prometheus/Grafana do Lab da Fase 01 (ou stack local)
- 90 minutos sem interrupção

---

## Setup do Ambiente de Falha

### Passo 1: Subir Toxiproxy

Toxiproxy é um proxy de rede que permite injetar falhas de latência, timeout, e packet loss de forma programática via API HTTP.

```bash
# Subir Toxiproxy
docker run -d \
  --name toxiproxy \
  -p 8474:8474 \
  -p 8080:8080 \
  ghcr.io/shopify/toxiproxy:2.9.0

# Verificar que está rodando
curl -s http://localhost:8474/version
# Esperado: {"version":"2.9.0"}
```

### Passo 2: Criar Proxy para a API de Pagamentos

O Toxiproxy vai interceptar o tráfego entre seu cliente e o backend. Aqui simulamos que a API de pagamentos fica em `localhost:8080`, e o backend real fica em `localhost:9090`.

```bash
# Criar o proxy
curl -s -X POST http://localhost:8474/proxies \
  -H "Content-Type: application/json" \
  -d '{
    "name": "payment-api",
    "listen": "0.0.0.0:8080",
    "upstream": "localhost:9090",
    "enabled": true
  }'

# Verificar proxy criado
curl -s http://localhost:8474/proxies | python3 -m json.tool
```

### Passo 3: Subir um Backend Simples de Pagamentos

Para ter algo para testar, suba um servidor HTTP simples:

```bash
# Servidor Python simples que simula API de pagamentos
cat > /tmp/payment_api.py << 'EOF'
from http.server import HTTPServer, BaseHTTPRequestHandler
import json
import time
import random

class PaymentHandler(BaseHTTPRequestHandler):
    def do_GET(self):
        if self.path == '/health':
            self.send_response(200)
            self.send_header('Content-Type', 'application/json')
            self.end_headers()
            self.wfile.write(json.dumps({"status": "ok"}).encode())
        elif self.path == '/payment':
            # Simula processamento de pagamento
            time.sleep(random.uniform(0.05, 0.15))  # 50-150ms normal
            self.send_response(200)
            self.send_header('Content-Type', 'application/json')
            self.end_headers()
            response = {
                "transaction_id": f"txn_{int(time.time())}",
                "status": "approved",
                "amount": 99.90
            }
            self.wfile.write(json.dumps(response).encode())
        else:
            self.send_response(404)
            self.end_headers()

    def log_message(self, format, *args):
        pass  # Silenciar logs do servidor

if __name__ == '__main__':
    server = HTTPServer(('localhost', 9090), PaymentHandler)
    print("Payment API rodando em localhost:9090")
    server.serve_forever()
EOF

python3 /tmp/payment_api.py &
BACKEND_PID=$!
echo "Backend PID: $BACKEND_PID"
```

### Passo 4: Verificar que o Ambiente Está Funcionando (Baseline)

```bash
# Teste de baseline — deve responder em ~100ms
time curl -s http://localhost:8080/payment | python3 -m json.tool

# Rode 10 requests para estabelecer baseline
for i in $(seq 1 10); do
  start=$(date +%s%N)
  curl -s http://localhost:8080/payment > /dev/null
  end=$(date +%s%N)
  echo "Request $i: $(( (end - start) / 1000000 ))ms"
done
```

Saída esperada no baseline:
```
Request 1: 87ms
Request 2: 112ms
Request 3: 93ms
...
```

---

## Cenário do Incidente

**Contexto**: São 14:23 de uma sexta-feira. O time de SRE recebe um alerta:

```
ALERTA: PaymentAPILatencyHigh
Severidade: SEV2
Métrica: payment_request_duration_seconds{quantile="0.99"} > 2.0
Valor atual: 3.2s (threshold: 2.0s)
Janela: 5 minutos
```

A latência p99 da API de pagamentos subiu de ~100ms para ~3.2 segundos. O time de negócios está reportando clientes reclamando de timeout no checkout.

### Injetar a Falha (Simula o que já aconteceu em produção)

**IMPORTANTE**: Em um lab real, o instrutor injeta a falha sem dizer ao aluno o que é. Para autoestudo, injete a falha e tente esquecer o que fez — ou peça para alguém injetar para você.

```bash
# Injetar latência de 3000ms na resposta (simula dependência lenta)
curl -s -X POST http://localhost:8474/proxies/payment-api/toxics \
  -H "Content-Type: application/json" \
  -d '{
    "name": "payment-latency",
    "type": "latency",
    "stream": "downstream",
    "toxicity": 1.0,
    "attributes": {
      "latency": 3000,
      "jitter": 200
    }
  }'

# Confirmar que o toxic foi aplicado
curl -s http://localhost:8474/proxies/payment-api/toxics | python3 -m json.tool
```

---

## Resposta ao Incidente — Passo a Passo

### Fase 1: Detection (Detecção)

Você recebeu o alerta acima. Registre na sua timeline:

```
[14:23:00 UTC] ALERTA disparado: PaymentAPILatencyHigh — p99 = 3.2s (threshold: 2.0s)
[14:23:00 UTC] IC designado: [seu nome/role]
[14:23:00 UTC] Incidente aberto. Severidade inicial: SEV2
```

**Ação imediata — confirmar o alerta:**

```bash
# Verificar se o alerta é real, não um falso positivo
time curl -s http://localhost:8080/payment

# Rodar 5 requests e medir latência
for i in $(seq 1 5); do
  start=$(date +%s%N)
  status=$(curl -s -o /dev/null -w "%{http_code}" http://localhost:8080/payment)
  end=$(date +%s%N)
  latency=$(( (end - start) / 1000000 ))
  echo "[$(date -u +%H:%M:%S)] Request $i: ${latency}ms — HTTP $status"
done
```

Saída esperada após injeção:
```
[14:23:15 UTC] Request 1: 3187ms — HTTP 200
[14:23:18 UTC] Request 2: 3241ms — HTTP 200
[14:23:21 UTC] Request 3: 3098ms — HTTP 200
```

Registre na timeline: **alerta confirmado, serviço está respondendo mas com alta latência**.

---

### Fase 2: Triage (Triagem)

Objetivo: determinar escopo e severidade real.

**Verificar se é somente o endpoint de payment ou toda a API:**

```bash
# Testar endpoint de health (não deve ter latência)
time curl -s http://localhost:8080/health

# Resultado esperado: rápido — problema é específico do endpoint /payment
```

**Perguntas de triage que você deve responder:**

```bash
# 1. O problema é em todos os requests ou parcial?
echo "=== Testando 10 requests ==="
success=0; failure=0; total_latency=0
for i in $(seq 1 10); do
  start=$(date +%s%N)
  status=$(curl -s -o /dev/null -w "%{http_code}" http://localhost:8080/payment)
  end=$(date +%s%N)
  latency=$(( (end - start) / 1000000 ))
  total_latency=$((total_latency + latency))
  if [ "$status" = "200" ]; then
    ((success++))
  else
    ((failure++))
  fi
  echo "  Request $i: ${latency}ms HTTP $status"
done
echo "=== Resumo: $success ok, $failure erros, avg: $((total_latency/10))ms ==="
```

**Determinar escopo de impacto:**
- O endpoint `/health` responde normalmente → infraestrutura básica OK
- O endpoint `/payment` está com 3s de latência em 100% dos requests → problema específico

```
[14:25:00 UTC] Triage completa: latência afeta 100% dos requests /payment, /health OK
[14:25:00 UTC] Escopo: endpoint de pagamento. Estimativa: todos os usuários tentando checkout
[14:25:00 UTC] Severidade ajustada para SEV1 (checkout inoperável para todos os usuários)
[14:25:00 UTC] Escalação: notificar Comms Lead para atualizar status page
```

---

### Fase 3: Mitigation (Mitigação)

Objetivo: parar o sangramento imediatamente, mesmo sem saber a causa raiz.

**Opção 1 — Rollback do último deploy (se houve deploy recente):**

```bash
# Verificar se houve deploy recente (em produção real: checar CI/CD history)
# kubectl rollout history deployment/payment-api -n production
# Se houve deploy há < 1 hora: rollback imediato
# kubectl rollout undo deployment/payment-api -n production
```

**Opção 2 — Feature flag / circuit breaker:**

```bash
# Em produção real: desabilitar feature nova via feature flag
# curl -X POST https://featureflags.internal/api/flags/new-payment-flow/disable

# Para este lab: verificar se remover o toxic resolve
# (não faça isso ainda — primeiro investigue)
```

**Opção 3 — Investigar dependências externas:**

```bash
# Verificar se a latência vem de uma dependência downstream
# No Toxiproxy, podemos ver as métricas do proxy
curl -s http://localhost:8474/proxies/payment-api | python3 -m json.tool

# Verificar toxics ativos
curl -s http://localhost:8474/proxies/payment-api/toxics | python3 -m json.tool
```

Ao rodar o último comando, você verá o toxic de latência ativo — esta é sua descoberta de mitigation!

```
[14:27:00 UTC] Investigação: toxiproxy mostra latency toxic ativo em downstream
[14:27:00 UTC] Hipótese: dependência downstream (upstream service ou banco) está lento
[14:27:30 UTC] Ação de mitigação: investigar e remover gargalo na dependência
```

**Executar a mitigação:**

```bash
# Remover o toxic (simula resolver o problema na dependência)
curl -s -X DELETE \
  http://localhost:8474/proxies/payment-api/toxics/payment-latency

# Verificar que o toxic foi removido
curl -s http://localhost:8474/proxies/payment-api/toxics
# Deve retornar: []
```

---

### Fase 4: Resolution (Resolução)

Verificar que o serviço está de volta ao normal:

```bash
# Validar resolução — latência deve voltar ao baseline
echo "=== Validação pós-mitigação ==="
for i in $(seq 1 5); do
  start=$(date +%s%N)
  status=$(curl -s -o /dev/null -w "%{http_code}" http://localhost:8080/payment)
  end=$(date +%s%N)
  latency=$(( (end - start) / 1000000 ))
  echo "[$(date -u +%H:%M:%S)] Request $i: ${latency}ms — HTTP $status"
done
```

Saída esperada:
```
[14:29:00 UTC] Request 1: 98ms — HTTP 200
[14:29:00 UTC] Request 2: 112ms — HTTP 200
[14:29:00 UTC] Request 3: 87ms — HTTP 200
```

```
[14:29:00 UTC] Resolução confirmada: latência voltou ao baseline (~100ms)
[14:29:00 UTC] Incidente resolvido. Status page atualizado.
[14:29:00 UTC] Postmortem agendado para segunda-feira 10:00 UTC
[14:29:00 UTC] Incidente fechado. Duração total: 6 minutos. MTTR: 6 min
```

---

## Template de Timeline do Incidente

Preencha este template durante o incidente. Cada linha é uma entrada.

```markdown
# Incident Timeline — [Título do Incidente]

**Incidente ID**: INC-[numero]
**Data**: [YYYY-MM-DD]
**Severidade**: SEV[1-4]
**IC (Incident Commander)**: [role]
**Comms Lead**: [role]
**Ops Lead**: [role]

---

| Timestamp (UTC) | Quem   | Ação/Descoberta                                              | Tipo       |
|-----------------|--------|--------------------------------------------------------------|------------|
| 14:23:00        | Alerta | PaymentAPILatencyHigh disparou — p99=3.2s                   | DETECTION  |
| 14:23:15        | IC     | Alerta confirmado manualmente, latência real > 3s            | DETECTION  |
| 14:23:20        | IC     | Incidente aberto SEV2, Ops Lead acionado                     | ACTION     |
| 14:24:00        | Ops    | /health OK, /payment com 3s — problema isolado ao endpoint   | DISCOVERY  |
| 14:25:00        | IC     | Severity escalada para SEV1, Comms Lead acionado             | ACTION     |
| 14:25:30        | Comms  | Status page atualizado: "Investigando lentidão no checkout"  | COMMS      |
| 14:26:00        | Ops    | toxiproxy mostra latency toxic ativo — dependência downstream| DISCOVERY  |
| 14:27:00        | IC     | Hipótese: upstream service com latência, ação de mitigação   | ACTION     |
| 14:27:30        | Ops    | Toxic removido — dependência restaurada                      | ACTION     |
| 14:29:00        | Ops    | Validação: latência voltou para ~100ms, sem erros            | RESOLUTION |
| 14:29:30        | IC     | Incidente resolvido. Duração: 6min. Postmortem agendado.     | RESOLUTION |
| 14:30:00        | Comms  | Status page atualizado: "Serviço normalizado"                | COMMS      |

---

**MTTR**: 6 minutos
**Root Cause preliminar**: Latência em dependência downstream (identificar serviço exato no postmortem)
**Usuários afetados**: Todos os usuários tentando checkout durante 6 minutos
**Próximos passos**: Postmortem em 2026-03-27 10:00 UTC
```

---

## Limpeza do Ambiente

```bash
# Remover container do Toxiproxy
docker stop toxiproxy && docker rm toxiproxy

# Parar o backend Python
kill $BACKEND_PID 2>/dev/null || pkill -f payment_api.py

# Remover arquivo temporário
rm -f /tmp/payment_api.py
```

---

## Critério de Sucesso

Para considerar este lab completo:

- [ ] Timeline preenchida com >= 5 entradas com timestamps reais (não inventados)
- [ ] Cada entrada tem: timestamp, quem, ação/descoberta, e tipo (DETECTION/DISCOVERY/ACTION/COMMS/RESOLUTION)
- [ ] Root cause preliminar identificado (latência em dependência downstream via toxic)
- [ ] Mitigation executada e validada com métricas (latência voltou ao baseline)
- [ ] Você consegue explicar a diferença entre a ação de mitigação (remover toxic) e o root cause real (por que o toxic estava lá — pergunta para o postmortem)

**Reflexão após o lab:**

Responda estas perguntas por escrito antes de continuar para o Lab 02:

1. Qual foi o MTTD (detecção ao confirmar)? Qual foi o MTTR (detecção à resolução)?
2. Se o incidente fosse real, o que você ainda não sabe que precisaria investigar no postmortem?
3. Em que momento você escalaria a severidade de SEV2 para SEV1? O que mudou na triage?
4. O que poderia ter reduzido o MTTD para menos de 1 minuto?
