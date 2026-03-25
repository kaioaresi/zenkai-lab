# Exercício 03 — Projeto da Fase: Cascade Failure Simulation

## Objetivo

Integrar tudo que foi aprendido na Fase 03: conduzir uma resposta completa a um incidente de cascade failure simulado, do alerta ao postmortem finalizado.

Este é o projeto de encerramento da fase. Ele avalia sua capacidade de:
- Detectar e triar um incidente com causa raiz não óbvia
- Executar resposta estruturada com roles definidos
- Manter timeline precisa durante a resposta
- Escrever postmortem blameless completo com qualidade de produção

**Entregável**: timeline com >= 7 entradas + postmortem completo com todos os critérios de aceitação atingidos.

---

## Pré-requisitos

- Lab 01 concluído (ambiente Toxiproxy funcionando)
- Lab 02 concluído (familiar com o template de postmortem)
- Ex 01 concluído (familiar com runbooks)
- Docker rodando na máquina

---

## Setup do Ambiente de Cascade Failure

Este cenário simula um sistema com três camadas:
- **Serviço A** (`user-api`): API de usuários que chama o `profile-service`
- **Serviço B** (`profile-service`): serviço de perfil que acessa o banco via Toxiproxy
- **Banco de dados** (`postgres`): dependência final da cadeia

A falha será injetada no banco de dados via Toxiproxy, causando latência que se propaga: banco lento → profile-service lento → user-api lento → usuários veem 503.

### Step 1: Subir a stack completa

```bash
# Criar network para comunicação entre containers
docker network create cascade-lab

# Subir Toxiproxy
docker run -d \
  --name toxiproxy \
  --network cascade-lab \
  -p 8474:8474 \
  -p 5432:5432 \
  ghcr.io/shopify/toxiproxy:2.9.0

# Subir PostgreSQL como banco de destino (sem proxy)
docker run -d \
  --name postgres-real \
  --network cascade-lab \
  -e POSTGRES_PASSWORD=sre123 \
  -e POSTGRES_DB=cascade_lab \
  -p 5433:5432 \
  postgres:15-alpine

# Aguardar PostgreSQL iniciar
sleep 5
docker exec postgres-real pg_isready -U postgres
```

### Step 2: Configurar Toxiproxy para proxiar o banco

```bash
# Criar proxy no Toxiproxy: porta 5432 → postgres-real:5432
curl -s -X POST http://localhost:8474/proxies \
  -H "Content-Type: application/json" \
  -d '{
    "name": "postgres-proxy",
    "listen": "0.0.0.0:5432",
    "upstream": "postgres-real:5432",
    "enabled": true
  }'

# Verificar proxy criado
curl -s http://localhost:8474/proxies | python3 -m json.tool
```

### Step 3: Criar os serviços da cadeia

```bash
# Profile Service (Serviço B) — conecta ao banco via Toxiproxy
cat > /tmp/profile_service.py << 'EOF'
from http.server import HTTPServer, BaseHTTPRequestHandler
import json
import time
import psycopg2
import os

DB_HOST = os.getenv('DB_HOST', 'localhost')
DB_PORT = int(os.getenv('DB_PORT', '5432'))

def get_db_connection():
    return psycopg2.connect(
        host=DB_HOST,
        port=DB_PORT,
        database='cascade_lab',
        user='postgres',
        password='sre123',
        connect_timeout=10
    )

class ProfileHandler(BaseHTTPRequestHandler):
    def do_GET(self):
        if self.path == '/health':
            self.send_response(200)
            self.send_header('Content-Type', 'application/json')
            self.end_headers()
            self.wfile.write(json.dumps({"status": "ok", "service": "profile-service"}).encode())
            return

        if self.path.startswith('/profile/'):
            try:
                conn = get_db_connection()
                cur = conn.cursor()
                cur.execute("SELECT 1 as id, 'Test User' as name, NOW() as created_at")
                row = cur.fetchone()
                cur.close()
                conn.close()

                self.send_response(200)
                self.send_header('Content-Type', 'application/json')
                self.end_headers()
                response = {"id": row[0], "name": row[1], "created_at": str(row[2])}
                self.wfile.write(json.dumps(response).encode())
            except Exception as e:
                self.send_response(503)
                self.send_header('Content-Type', 'application/json')
                self.end_headers()
                error = {"error": "upstream_unavailable", "detail": str(e)}
                self.wfile.write(json.dumps(error).encode())
        else:
            self.send_response(404)
            self.end_headers()

    def log_message(self, format, *args):
        import sys
        sys.stderr.write(f"[profile-service] {format % args}\n")

if __name__ == '__main__':
    server = HTTPServer(('localhost', 9091), ProfileHandler)
    print("Profile Service rodando em localhost:9091")
    server.serve_forever()
EOF

# Instalar psycopg2 se necessário
pip3 install psycopg2-binary -q 2>/dev/null || pip install psycopg2-binary -q

python3 /tmp/profile_service.py &
PROFILE_PID=$!
echo "Profile Service PID: $PROFILE_PID"
```

```bash
# User API (Serviço A) — chama o profile-service
cat > /tmp/user_api.py << 'EOF'
from http.server import HTTPServer, BaseHTTPRequestHandler
import json
import time
import urllib.request
import urllib.error
import os

PROFILE_SERVICE = os.getenv('PROFILE_SERVICE', 'http://localhost:9091')
TIMEOUT = float(os.getenv('REQUEST_TIMEOUT', '5.0'))

class UserHandler(BaseHTTPRequestHandler):
    def do_GET(self):
        if self.path == '/health':
            self.send_response(200)
            self.send_header('Content-Type', 'application/json')
            self.end_headers()
            self.wfile.write(json.dumps({"status": "ok", "service": "user-api"}).encode())
            return

        if self.path.startswith('/user/'):
            user_id = self.path.split('/')[-1]
            try:
                start = time.time()
                req = urllib.request.Request(f"{PROFILE_SERVICE}/profile/{user_id}")
                with urllib.request.urlopen(req, timeout=TIMEOUT) as resp:
                    profile_data = json.loads(resp.read().decode())
                    elapsed = time.time() - start

                    self.send_response(200)
                    self.send_header('Content-Type', 'application/json')
                    self.end_headers()
                    response = {
                        "user_id": user_id,
                        "profile": profile_data,
                        "response_time_ms": round(elapsed * 1000, 2)
                    }
                    self.wfile.write(json.dumps(response).encode())
            except urllib.error.URLError as e:
                self.send_response(503)
                self.send_header('Content-Type', 'application/json')
                self.end_headers()
                error = {
                    "error": "service_unavailable",
                    "detail": f"profile-service unavailable: {str(e)}"
                }
                self.wfile.write(json.dumps(error).encode())
            except Exception as e:
                self.send_response(500)
                self.send_header('Content-Type', 'application/json')
                self.end_headers()
                self.wfile.write(json.dumps({"error": str(e)}).encode())
        else:
            self.send_response(404)
            self.end_headers()

    def log_message(self, format, *args):
        import sys
        sys.stderr.write(f"[user-api] {format % args}\n")

if __name__ == '__main__':
    server = HTTPServer(('localhost', 8080), UserHandler)
    print("User API rodando em localhost:8080")
    server.serve_forever()
EOF

python3 /tmp/user_api.py &
USER_PID=$!
echo "User API PID: $USER_PID"
```

### Step 4: Verificar baseline

```bash
# Aguardar serviços iniciarem
sleep 3

# Testar health de ambos
curl -s http://localhost:8080/health | python3 -m json.tool
curl -s http://localhost:9091/health | python3 -m json.tool

# Testar fluxo completo (user-api → profile-service → banco via toxiproxy)
time curl -s http://localhost:8080/user/123 | python3 -m json.tool

# Baseline: resposta deve ser < 200ms
for i in $(seq 1 5); do
  start=$(date +%s%N)
  status=$(curl -s -o /dev/null -w "%{http_code}" http://localhost:8080/user/123)
  end=$(date +%s%N)
  echo "Request $i: $(( (end - start) / 1000000 ))ms — HTTP $status"
done
```

---

## O Incidente: Cascade Failure

### Cenário

São 10:15 de uma segunda-feira. Você está de plantão. O seguinte alerta chega:

```
ALERTA: UserAPIHighErrorRate
Severidade: SEV2 → escalado para SEV1
Métrica: http_requests_total{job="user-api", status="503"} / http_requests_total{job="user-api"} > 0.05
Valor: 0.32 (32% de requests com 503)
Janela: 3 minutos
```

Ao mesmo tempo, o time de suporte reporta que usuários não conseguem carregar seu perfil na aplicação.

### Injetar o Cascade Failure

**Nota para estudo solo**: injete a falha e force-se a investigar como se não soubesse a causa.

```bash
# Injetar latência de 8000ms no proxy do banco de dados
# Isso vai fazer: banco lento → profile-service lento/timeout → user-api retorna 503
curl -s -X POST http://localhost:8474/proxies/postgres-proxy/toxics \
  -H "Content-Type: application/json" \
  -d '{
    "name": "db-latency",
    "type": "latency",
    "stream": "downstream",
    "toxicity": 1.0,
    "attributes": {
      "latency": 8000,
      "jitter": 500
    }
  }'

echo "Cascade failure injetado. Aguardar 30s para propagação..."
sleep 30
```

---

## Sua Missão

### 1. Conduzir a Resposta ao Incidente

Siga o processo completo:

**Detection**: confirme o alerta com comandos reais:

```bash
# Confirmar o problema
for i in $(seq 1 10); do
  start=$(date +%s%N)
  status=$(curl -s -o /dev/null -w "%{http_code}" http://localhost:8080/user/123)
  end=$(date +%s%N)
  echo "[$(date -u +%H:%M:%S UTC)] Request $i: $(( (end - start) / 1000000 ))ms — HTTP $status"
done
```

**Triage**: determine o escopo. Responda com evidências:
- Qual layer está falhando? (user-api, profile-service, banco, ou todos?)
- É 100% dos requests ou parcial?
- O `/health` de cada serviço responde?

```bash
# Investigar cada camada
echo "=== user-api health ==="
time curl -s http://localhost:8080/health

echo "=== profile-service health ==="
time curl -s http://localhost:9091/health

echo "=== profile-service direct (bypass user-api) ==="
time curl -s http://localhost:9091/profile/123

echo "=== Toxiproxy status ==="
curl -s http://localhost:8474/proxies | python3 -m json.tool
curl -s http://localhost:8474/proxies/postgres-proxy/toxics | python3 -m json.tool
```

**Mitigation**: identifique a causa e mitigue:

```bash
# Após identificar o toxic, remover a falha
curl -s -X DELETE \
  http://localhost:8474/proxies/postgres-proxy/toxics/db-latency

echo "Toxic removido. Validando recuperação..."
sleep 5

for i in $(seq 1 5); do
  start=$(date +%s%N)
  status=$(curl -s -o /dev/null -w "%{http_code}" http://localhost:8080/user/123)
  end=$(date +%s%N)
  echo "Validação $i: $(( (end - start) / 1000000 ))ms — HTTP $status"
done
```

**Resolution**: valide que está resolvido com 5 minutos de estabilidade.

### 2. Preencher a Timeline

Use o template abaixo. Preencha com os timestamps e eventos reais do seu lab:

```markdown
# Incident Timeline — Cascade Failure: User API 503s

**Incidente ID**: INC-2026-043
**Data**: 2026-03-25
**Severidade**: SEV1
**IC**: [você]
**Ops Lead**: [você]
**Comms Lead**: [você — em lab solo os papéis são acumulados, documente assim]

| Timestamp (UTC) | Role | Evento | Tipo |
|-----------------|------|--------|------|
| [preencha] | Alerta | UserAPIHighErrorRate disparado — 32% dos requests com 503 | DETECTION |
| [preencha] | IC | Alerta confirmado manualmente | DETECTION |
| [preencha] | IC | Incidente aberto SEV2→SEV1 | ACTION |
| [preencha] | Ops | [o que você descobriu primeiro?] | DISCOVERY |
| [preencha] | Ops | [qual hipótese foi testada?] | DISCOVERY |
| [preencha] | Ops | [o que descartou?] | DISCOVERY |
| [preencha] | Ops | [qual a causa encontrada?] | DISCOVERY |
| [preencha] | Ops | [ação de mitigação executada] | ACTION |
| [preencha] | Ops | [validação: métricas voltaram ao normal] | RESOLUTION |
| [preencha] | IC | Incidente fechado. Postmortem agendado. | RESOLUTION |

**MTTR calculado**: [X minutos]
```

### 3. Escrever o Postmortem Completo

Use o template do Lab 02. O postmortem deve conter:

- **Summary**: 2-3 frases descrevendo o cascade failure
- **Impact**: quantificado com usuários, requests, duração, error budget
- **Timeline**: >= 7 entradas com timestamps e tipos
- **Root Cause**: 5 Whys com >= 4 níveis chegando à causa sistêmica
  - Por que: user-api retornava 503
  - Por que: profile-service estava com timeout
  - Por que: queries ao banco demoravam > 5s (timeout do service)
  - Por que: banco (via proxy) tinha latência de 8s injetada
  - Por que: [aqui entra a causa sistêmica — por que não havia circuit breaker? Por que a latência não foi detectada antes de causar 503? Por que o timeout de 5s não tinha fallback?)
- **Contributing Factors**: pelo menos 2 fatores
- **Action Items**: mínimo 3, todos sistêmicos
- **Lessons Learned**: específicas e acionáveis

---

## Critérios de Aceitação

### Obrigatórios (bloqueantes)

- [ ] Timeline tem >= 7 entradas com timestamps reais (HH:MM:SS UTC)
- [ ] 5 Whys tem >= 4 níveis de profundidade
- [ ] 100% dos action items são sistêmicos (zero mencionam nome de pessoa)
- [ ] Impact inclui duração exata, estimativa de usuários afetados, e error budget consumido
- [ ] Root cause identifica a causa sistêmica (não apenas "banco estava lento")
- [ ] Cada action item tem: ação específica, owner (role), deadline, e como previne recorrência

### Qualidade (pontuados na rubrica)

- [ ] Summary é compreensível por stakeholder não-técnico
- [ ] Timeline inclui hipóteses descartadas (não apenas o caminho de sucesso)
- [ ] Contributing Factors são distintos da root cause
- [ ] Lessons Learned tem pelo menos 1 achado surpreendente
- [ ] Action items endereçam: observabilidade, resiliência, e processo

---

## Rubrica de Avaliação

| Critério | Peso | Notas |
|----------|------|-------|
| Timeline >= 7 entradas com timestamps reais | 15% | 0 pts se timestamps inventados |
| 5 Whys >= 4 níveis com evidências | 25% | -5% por nível faltante |
| 100% action items sistêmicos | 20% | 0 pts nesta categoria se há item individual |
| Impact quantificado | 15% | Parcial se faltam métricas |
| Root cause sistêmica (não sintoma) | 15% | "banco lento" = 0 pts |
| Lessons Learned específicas | 10% | "melhorar monitoramento" = 0 pts |

**Aprovado**: >= 80%

---

## Reflexões Finais da Fase 03

Após concluir o projeto, responda estas perguntas por escrito:

1. Qual foi o ponto mais difícil da investigação? O que te fez encontrar a causa raiz?

2. Se este fosse um incidente real em produção, qual teria sido o impacto de não ter:
   - Circuit breaker no profile-service
   - Timeout curto com fallback no user-api
   - Alerta de latência no banco ANTES do 503

3. Quais dos action items que você escreveu você acha que teriam maior ROI? Por quê?

4. O que você faria diferente se enfrentasse um cascade failure com 5 camadas em vez de 3?

---

## Limpeza do Ambiente

```bash
# Parar serviços Python
kill $USER_PID $PROFILE_PID 2>/dev/null || pkill -f "user_api.py\|profile_service.py"

# Remover containers
docker stop toxiproxy postgres-real 2>/dev/null
docker rm toxiproxy postgres-real 2>/dev/null

# Remover network
docker network rm cascade-lab 2>/dev/null

# Remover arquivos temporários
rm -f /tmp/user_api.py /tmp/profile_service.py
```
