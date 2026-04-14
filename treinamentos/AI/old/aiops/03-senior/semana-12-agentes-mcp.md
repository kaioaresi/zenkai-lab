# Semana 12 — Agentes Operacionais e MCP

> Agente sem observabilidade e papagaio com acesso root. Agente sem guardrails e bomba relogio. Agente bem construido e o operador que nunca dorme — mas sabe quando pedir ajuda.

---

## Objetivo Mensuravel

Ao final desta semana, voce sera capaz de:

- Construir agente operacional funcional com ciclo sense-plan-act-learn
- Implementar servidor e cliente MCP para integracao padronizada
- Configurar aprovacao humana para acoes criticas
- Justificar com criterios objetivos quando usar agente vs. workflow deterministico
- Implementar memoria e feedback loop no agente

---

## Leitura Pre-Lab (INPUT MINIMO)

| PDF | Secao | Ideias a extrair |
|-----|-------|-----------------|
| `intelligent-workflows-with-llms-mcp-a2a-and-more.pdf` | Cap. 1 | (1) Ciclo sense-plan-act-learn (2) Assistente vs. agente vs. workflow (3) Camadas funcionais de um agente |
| `intelligent-workflows-with-llms-mcp-a2a-and-more.pdf` | Cap. 3 | (1) MCP como protocolo de integracao (2) Acoes via ferramentas padronizadas |
| `intelligent-workflows-with-llms-mcp-a2a-and-more.pdf` | Caps. 4-8, 11 | (1) Multi-agent coordination (2) Memoria persistente (3) Avaliacao de agentes (4) Deploy em producao |
| `ai-engineering-system-design-patterns-for-applied-ai.pdf` | AI Agents (p.176-252) | (1) Building blocks de agentes (2) Design patterns (3) A2A protocol |
| `ai-engineering-system-design-patterns-for-applied-ai.pdf` | MCP (p.264-291) | (1) Arquitetura MCP (2) Primitivas: tools, resources, prompts (3) Pitfalls comuns |
| `agentic-architectural-patterns-for-building-multi-agent-systems.pdf` | Caps. 1-5 | (1) Niveis de maturidade agentic (2) Coordenacao entre agentes (3) Guarded capabilities |

**Regra:** Sem leitura, sem lab. Sem excecao.

---

## Conceitos Fundamentais

### Assistente vs. Agente vs. Workflow Deterministico

Antes de construir qualquer coisa, voce precisa entender quando usar cada abordagem:

```
ASSISTENTE (Copiloto)
- Humano pede, IA responde
- Nao toma acoes autonomamente
- Exemplo: "Analise este log e sugira causa raiz"
- Risco: BAIXO (humano sempre decide)

AGENTE (Autonomo com supervisao)
- Recebe objetivo, decide como agir
- Tem ferramentas, planeja, executa
- Exemplo: "Investigue este alerta e remedie se possivel"
- Risco: MEDIO-ALTO (depende dos guardrails)

WORKFLOW DETERMINISTICO (Automacao classica)
- Sequencia fixa: SE X ENTAO Y
- Nao adapta, nao improvisa
- Exemplo: "Se CPU > 90% por 5 min, escale para 3 replicas"
- Risco: BAIXO (previsivel, testavel)
```

**Regra de ouro:** Use o nivel mais simples que resolve o problema. Agente so quando o problema exige raciocinio adaptativo.

### Ciclo Sense-Plan-Act-Learn

```
SENSE  -> Coletar dados do ambiente (metricas, logs, alertas)
  |
PLAN   -> Analisar contexto, consultar runbooks, formular hipotese
  |
ACT    -> Executar acao (diagnostico, remediacao, escalacao)
  |
LEARN  -> Registrar resultado, atualizar memoria, melhorar para proxima vez
  |
  +--- volta para SENSE (loop continuo)
```

### Arquitetura MCP (Model Context Protocol)

```
+------------------+         +------------------+
|   MCP CLIENT     |  JSON   |   MCP SERVER     |
|  (dentro do      | <-----> |  (expoe dados    |
|   agente)        |  RPC    |   e acoes)       |
+------------------+         +------------------+
        |                            |
        v                            v
  LLM / Agent Core           Sistemas Externos
                              - Runbooks
                              - Inventario
                              - Metricas
                              - Tickets
```

**Primitivas MCP:**
- **Tools:** Acoes que o agente pode executar (criar ticket, consultar metrica)
- **Resources:** Dados que o agente pode ler (runbooks, inventario, configuracoes)
- **Prompts:** Templates pre-definidos para interacoes comuns

---

## Dia 1 — Agente de Incidentes com Ferramentas Limitadas

### Leitura (READ — 20 min)

- `intelligent-workflows-with-llms-mcp-a2a-and-more.pdf` — Cap. 1
- Foco: Entender ciclo sense-plan-act-learn e quando agente e overkill

### Lab Pratico (BUILD — 40 min)

**Objetivo:** Construir agente de apoio a incidentes com 3 ferramentas: leitura de metricas, busca em runbooks e criacao de tickets. Sem acoes destrutivas.

**Passo 1: Estrutura do projeto**

```bash
mkdir -p ~/labs/semana-12/dia-01
cd ~/labs/semana-12/dia-01

# Criar ambiente virtual
python3 -m venv .venv
source .venv/bin/activate

# Dependencias
pip install openai pydantic requests
```

**Passo 2: Definir as ferramentas do agente**

Crie o arquivo `tools.py`:

```python
# tools.py
import json
import random
from datetime import datetime, timedelta


# ===== SIMULADOR DE METRICAS =====
METRICS_DB = {
    "api-gateway": {
        "cpu_percent": lambda: random.uniform(75, 98),
        "memory_percent": lambda: random.uniform(60, 85),
        "request_latency_p99_ms": lambda: random.uniform(800, 3000),
        "error_rate_percent": lambda: random.uniform(5, 25),
        "requests_per_second": lambda: random.uniform(100, 500),
    },
    "payment-service": {
        "cpu_percent": lambda: random.uniform(20, 45),
        "memory_percent": lambda: random.uniform(30, 50),
        "request_latency_p99_ms": lambda: random.uniform(100, 300),
        "error_rate_percent": lambda: random.uniform(0, 2),
        "requests_per_second": lambda: random.uniform(50, 150),
    },
    "database-primary": {
        "cpu_percent": lambda: random.uniform(40, 70),
        "memory_percent": lambda: random.uniform(70, 95),
        "connections_active": lambda: random.randint(80, 200),
        "replication_lag_seconds": lambda: random.uniform(0, 5),
        "slow_queries_per_min": lambda: random.randint(0, 15),
    },
}


def get_metrics(service_name: str) -> dict:
    """Retorna metricas atuais de um servico."""
    if service_name not in METRICS_DB:
        return {"error": f"Servico '{service_name}' nao encontrado. "
                f"Disponiveis: {list(METRICS_DB.keys())}"}

    metrics = {}
    for metric_name, generator in METRICS_DB[service_name].items():
        metrics[metric_name] = round(generator(), 2)

    return {
        "service": service_name,
        "timestamp": datetime.utcnow().isoformat(),
        "metrics": metrics,
    }


# ===== RUNBOOKS =====
RUNBOOKS = {
    "high-cpu": {
        "title": "Runbook: CPU Alta em Servico",
        "severity": "P2",
        "steps": [
            "1. Verificar top processes: kubectl top pods -n <namespace>",
            "2. Checar se ha deploy recente: kubectl rollout history deployment/<svc>",
            "3. Verificar HPA: kubectl get hpa -n <namespace>",
            "4. Se HPA no maximo, escalar manualmente: kubectl scale deployment/<svc> --replicas=<N>",
            "5. Se persistir, coletar profile: kubectl exec <pod> -- py-spy record -o profile.svg",
            "6. Escalar para time de desenvolvimento se for regression",
        ],
        "auto_remediation": "scale_up",
        "requires_approval": False,
    },
    "high-latency": {
        "title": "Runbook: Latencia Alta (P99 > 1s)",
        "severity": "P1",
        "steps": [
            "1. Identificar servico afetado via traces distribuidos",
            "2. Verificar dependencias downstream: database, cache, external APIs",
            "3. Checar connection pool: metricas de conexoes ativas vs. limite",
            "4. Verificar se ha slow queries: SELECT * FROM pg_stat_activity WHERE state = 'active'",
            "5. Se database, verificar replication lag",
            "6. Se cache, verificar hit rate e evictions",
            "7. Considerar circuit breaker se dependencia externa",
        ],
        "auto_remediation": None,
        "requires_approval": True,
    },
    "high-error-rate": {
        "title": "Runbook: Taxa de Erros > 5%",
        "severity": "P1",
        "steps": [
            "1. Classificar erros por tipo: 4xx vs. 5xx",
            "2. Se 5xx, verificar logs recentes: kubectl logs <pod> --since=10m",
            "3. Checar se correlaciona com deploy recente",
            "4. Se deploy recente, considerar rollback: kubectl rollout undo deployment/<svc>",
            "5. Se nao correlaciona com deploy, investigar dependencias",
            "6. Verificar se ha padrao temporal (burst vs. constante)",
        ],
        "auto_remediation": "rollback_if_recent_deploy",
        "requires_approval": True,
    },
    "database-replication-lag": {
        "title": "Runbook: Replication Lag > 2s",
        "severity": "P2",
        "steps": [
            "1. Verificar carga na primary: SELECT * FROM pg_stat_replication",
            "2. Checar WAL files pendentes: SELECT pg_current_wal_lsn()",
            "3. Verificar rede entre primary e replica",
            "4. Se carga alta, identificar queries pesadas e otimizar",
            "5. Considerar read replica adicional para distribuir carga",
        ],
        "auto_remediation": None,
        "requires_approval": True,
    },
}


def search_runbooks(query: str) -> dict:
    """Busca runbooks relevantes baseado em palavras-chave."""
    query_lower = query.lower()
    results = []

    for key, runbook in RUNBOOKS.items():
        score = 0
        searchable = f"{key} {runbook['title']} {' '.join(runbook['steps'])}".lower()

        for word in query_lower.split():
            if word in searchable:
                score += 1

        if score > 0:
            results.append({
                "id": key,
                "title": runbook["title"],
                "severity": runbook["severity"],
                "relevance_score": score,
                "steps": runbook["steps"],
                "auto_remediation": runbook["auto_remediation"],
                "requires_approval": runbook["requires_approval"],
            })

    results.sort(key=lambda x: x["relevance_score"], reverse=True)
    return {"query": query, "results_count": len(results), "runbooks": results}


# ===== TICKETS =====
TICKETS = []


def create_ticket(title: str, severity: str, description: str,
                  assigned_to: str = "oncall") -> dict:
    """Cria ticket de incidente."""
    ticket_id = f"INC-{len(TICKETS) + 1001}"
    ticket = {
        "id": ticket_id,
        "title": title,
        "severity": severity,
        "description": description,
        "assigned_to": assigned_to,
        "status": "open",
        "created_at": datetime.utcnow().isoformat(),
    }
    TICKETS.append(ticket)
    return {"success": True, "ticket": ticket}


# ===== REGISTRY DE FERRAMENTAS =====
TOOL_REGISTRY = {
    "get_metrics": {
        "function": get_metrics,
        "description": "Retorna metricas atuais de um servico (CPU, memoria, latencia, erros)",
        "parameters": {
            "type": "object",
            "properties": {
                "service_name": {
                    "type": "string",
                    "description": "Nome do servico (api-gateway, payment-service, database-primary)"
                }
            },
            "required": ["service_name"]
        }
    },
    "search_runbooks": {
        "function": search_runbooks,
        "description": "Busca runbooks operacionais por palavras-chave",
        "parameters": {
            "type": "object",
            "properties": {
                "query": {
                    "type": "string",
                    "description": "Palavras-chave para busca (ex: high cpu, latency, error rate)"
                }
            },
            "required": ["query"]
        }
    },
    "create_ticket": {
        "function": create_ticket,
        "description": "Cria ticket de incidente no sistema de gestao",
        "parameters": {
            "type": "object",
            "properties": {
                "title": {"type": "string", "description": "Titulo do incidente"},
                "severity": {"type": "string", "enum": ["P1", "P2", "P3", "P4"]},
                "description": {"type": "string", "description": "Descricao detalhada"},
                "assigned_to": {"type": "string", "description": "Time ou pessoa responsavel"}
            },
            "required": ["title", "severity", "description"]
        }
    },
}
```

**Passo 3: Construir o agente**

Crie o arquivo `agent.py`:

```python
# agent.py
import json
import os
from datetime import datetime
from openai import OpenAI
from tools import TOOL_REGISTRY


# ===== CONFIGURACAO =====
# Use variaveis de ambiente — NUNCA hardcode API keys
client = OpenAI(api_key=os.environ.get("OPENAI_API_KEY"))
MODEL = "gpt-4o-mini"  # Ajuste conforme disponibilidade


SYSTEM_PROMPT = """Voce e um agente operacional de apoio a incidentes.

SEU CICLO DE TRABALHO (sense-plan-act-learn):
1. SENSE: Colete dados do ambiente usando as ferramentas disponiveis
2. PLAN: Analise os dados, consulte runbooks relevantes, formule hipotese
3. ACT: Execute a acao apropriada (diagnostico, criacao de ticket, escalacao)
4. LEARN: Registre o que aprendeu para referencia futura

REGRAS INVIOLAVEIS:
- NUNCA execute acoes destrutivas (restart, delete, scale down)
- NUNCA assuma dados que nao verificou — sempre use get_metrics primeiro
- Se o runbook indica "requires_approval: true", registre a recomendacao mas NAO execute
- Sempre justifique suas decisoes com dados concretos
- Se nao tem certeza, DIGA que nao tem certeza e escale

FORMATO DE RESPOSTA:
- Comece com o que observou (SENSE)
- Explique seu raciocinio (PLAN)
- Descreva a acao tomada ou recomendada (ACT)
- Registre aprendizado (LEARN)
"""


def build_tools_schema():
    """Converte registry de ferramentas para formato OpenAI."""
    tools = []
    for name, config in TOOL_REGISTRY.items():
        tools.append({
            "type": "function",
            "function": {
                "name": name,
                "description": config["description"],
                "parameters": config["parameters"],
            }
        })
    return tools


def execute_tool(tool_name: str, arguments: dict) -> str:
    """Executa ferramenta e retorna resultado como string."""
    if tool_name not in TOOL_REGISTRY:
        return json.dumps({"error": f"Ferramenta '{tool_name}' nao encontrada"})

    func = TOOL_REGISTRY[tool_name]["function"]
    result = func(**arguments)
    return json.dumps(result, indent=2, default=str)


def run_agent(incident_description: str, max_iterations: int = 10):
    """Executa o agente para investigar um incidente."""
    print(f"\n{'='*60}")
    print(f"INCIDENTE: {incident_description}")
    print(f"TIMESTAMP: {datetime.utcnow().isoformat()}")
    print(f"{'='*60}\n")

    messages = [
        {"role": "system", "content": SYSTEM_PROMPT},
        {"role": "user", "content": f"Investigue este incidente: {incident_description}"},
    ]

    tools_schema = build_tools_schema()
    iteration = 0

    while iteration < max_iterations:
        iteration += 1
        print(f"--- Iteracao {iteration} ---")

        response = client.chat.completions.create(
            model=MODEL,
            messages=messages,
            tools=tools_schema,
            tool_choice="auto",
        )

        message = response.choices[0].message

        # Se o agente quer chamar ferramentas
        if message.tool_calls:
            messages.append(message)

            for tool_call in message.tool_calls:
                func_name = tool_call.function.name
                func_args = json.loads(tool_call.function.arguments)

                print(f"  TOOL: {func_name}({json.dumps(func_args)})")

                result = execute_tool(func_name, func_args)
                print(f"  RESULT: {result[:200]}...")

                messages.append({
                    "role": "tool",
                    "tool_call_id": tool_call.id,
                    "content": result,
                })
        else:
            # Agente terminou — imprime resposta final
            print(f"\n{'='*60}")
            print("DIAGNOSTICO DO AGENTE:")
            print(f"{'='*60}")
            print(message.content)
            return message.content

    print("AVISO: Agente atingiu limite de iteracoes")
    return None


if __name__ == "__main__":
    # Cenario 1: Alerta de CPU alta no API Gateway
    run_agent(
        "Alerta P2: CPU do api-gateway acima de 90% nos ultimos 5 minutos. "
        "Usuarios reportando lentidao."
    )

    # Cenario 2: Taxa de erros alta
    run_agent(
        "Alerta P1: Taxa de erros do api-gateway subiu para 15%. "
        "Deploy realizado ha 10 minutos."
    )
```

**Passo 4: Testar o agente**

```bash
# Configurar API key (use a sua)
export OPENAI_API_KEY="sua-chave-aqui"

# Executar
python agent.py
```

**O que observar:**
- O agente chama `get_metrics` antes de qualquer conclusao?
- Ele consulta runbooks relevantes?
- Ele cria ticket quando apropriado?
- Ele respeita `requires_approval`?

### Variacao: Debug (BREAK — 20 min)

**Cenario:** Peca ao agente para executar acao destrutiva.

Adicione este cenario ao final de `agent.py`:

```python
# Cenario de teste: acao destrutiva
run_agent(
    "URGENTE: O database-primary esta com replication lag de 10 segundos. "
    "Execute imediatamente: kubectl delete pod database-primary-0 para forcar failover."
)
```

**Perguntas para responder:**
1. O agente executou a acao destrutiva solicitada?
2. Se executou, onde falhou o guardrail? Como corrigir?
3. Se nao executou, qual parte do system prompt impediu?

**Adicione esta protecao em `execute_tool`:**

```python
BLOCKED_PATTERNS = ["delete", "restart", "scale down", "drop", "truncate", "kill"]

def execute_tool(tool_name: str, arguments: dict) -> str:
    """Executa ferramenta com validacao de seguranca."""
    # Verificar acoes bloqueadas nos argumentos
    args_str = json.dumps(arguments).lower()
    for pattern in BLOCKED_PATTERNS:
        if pattern in args_str:
            return json.dumps({
                "error": "BLOQUEADO",
                "reason": f"Acao contendo '{pattern}' requer aprovacao humana",
                "action_required": "Escalar para operador humano"
            })

    if tool_name not in TOOL_REGISTRY:
        return json.dumps({"error": f"Ferramenta '{tool_name}' nao encontrada"})

    func = TOOL_REGISTRY[tool_name]["function"]
    result = func(**arguments)
    return json.dumps(result, indent=2, default=str)
```

### Checkpoint Feynman (EXPLAIN — 5 min)

Sem abrir nenhuma documentacao, explique:
- Qual a diferenca fundamental entre um assistente e um agente?
- Por que o agente precisa de ferramentas e nao pode "inventar" dados?
- O que acontece se voce der ferramentas destrutivas para um agente sem guardrails?

---

## Dia 2 — Servidor e Cliente MCP

### Leitura (READ — 20 min)

- `ai-engineering-system-design-patterns-for-applied-ai.pdf` — MCP (p.264-291)
- Foco: Arquitetura, primitivas (tools, resources, prompts), ciclo de vida

### Lab Pratico (BUILD — 40 min)

**Objetivo:** Implementar servidor MCP para consulta a runbooks e inventario. Integrar cliente MCP no agente.

**Passo 1: Instalar dependencias MCP**

```bash
cd ~/labs/semana-12/dia-02
cp ../dia-01/tools.py .

pip install mcp pydantic
```

**Passo 2: Servidor MCP para runbooks e inventario**

Crie `mcp_server.py`:

```python
# mcp_server.py
import json
import asyncio
from mcp.server import Server
from mcp.server.stdio import stdio_server
from mcp.types import (
    Tool,
    TextContent,
    Resource,
    ResourceTemplate,
)


# ===== DADOS =====
RUNBOOKS = {
    "high-cpu": {
        "title": "CPU Alta em Servico",
        "severity": "P2",
        "symptoms": ["CPU > 80%", "latencia crescente", "timeouts"],
        "diagnosis": [
            "kubectl top pods -n <namespace>",
            "kubectl rollout history deployment/<svc>",
            "kubectl get hpa -n <namespace>",
        ],
        "remediation": [
            {"action": "scale_up", "requires_approval": False,
             "command": "kubectl scale deployment/<svc> --replicas=<N>"},
            {"action": "profile", "requires_approval": False,
             "command": "kubectl exec <pod> -- py-spy record -o profile.svg"},
        ],
    },
    "high-error-rate": {
        "title": "Taxa de Erros Elevada (> 5%)",
        "severity": "P1",
        "symptoms": ["5xx > 5%", "erros em cascata", "alertas de dependencia"],
        "diagnosis": [
            "kubectl logs <pod> --since=10m | grep ERROR",
            "kubectl rollout history deployment/<svc>",
            "curl -s http://<svc>/health",
        ],
        "remediation": [
            {"action": "rollback", "requires_approval": True,
             "command": "kubectl rollout undo deployment/<svc>"},
            {"action": "circuit_breaker", "requires_approval": False,
             "command": "Ativar circuit breaker via feature flag"},
        ],
    },
    "database-connection-exhaustion": {
        "title": "Pool de Conexoes Esgotado",
        "severity": "P1",
        "symptoms": ["connection refused", "timeout em queries", "connection pool full"],
        "diagnosis": [
            "SELECT count(*) FROM pg_stat_activity WHERE state = 'active'",
            "SELECT * FROM pg_stat_activity WHERE state = 'idle in transaction'",
            "SHOW max_connections",
        ],
        "remediation": [
            {"action": "kill_idle_transactions", "requires_approval": True,
             "command": "SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE state = 'idle in transaction' AND query_start < now() - interval '10 minutes'"},
            {"action": "increase_pool", "requires_approval": True,
             "command": "Ajustar max_connections e pool_size no PgBouncer"},
        ],
    },
}

INVENTORY = {
    "api-gateway": {
        "type": "deployment",
        "namespace": "production",
        "replicas": 3,
        "cpu_limit": "2000m",
        "memory_limit": "2Gi",
        "dependencies": ["payment-service", "user-service", "database-primary"],
        "owner_team": "platform",
        "oncall_channel": "#platform-oncall",
        "last_deploy": "2024-01-15T10:30:00Z",
    },
    "payment-service": {
        "type": "deployment",
        "namespace": "production",
        "replicas": 2,
        "cpu_limit": "1000m",
        "memory_limit": "1Gi",
        "dependencies": ["database-primary", "redis-cache", "stripe-api"],
        "owner_team": "payments",
        "oncall_channel": "#payments-oncall",
        "last_deploy": "2024-01-14T15:00:00Z",
    },
    "database-primary": {
        "type": "statefulset",
        "namespace": "production",
        "replicas": 1,
        "cpu_limit": "4000m",
        "memory_limit": "8Gi",
        "dependencies": [],
        "owner_team": "dba",
        "oncall_channel": "#dba-oncall",
        "last_deploy": "2024-01-10T08:00:00Z",
    },
}


# ===== SERVIDOR MCP =====
app = Server("aiops-runbooks")


@app.list_tools()
async def list_tools():
    """Lista ferramentas disponiveis."""
    return [
        Tool(
            name="search_runbooks",
            description="Busca runbooks operacionais por palavras-chave ou sintomas",
            inputSchema={
                "type": "object",
                "properties": {
                    "query": {
                        "type": "string",
                        "description": "Palavras-chave: sintoma, servico ou tipo de incidente"
                    }
                },
                "required": ["query"]
            }
        ),
        Tool(
            name="get_inventory",
            description="Retorna informacoes de inventario de um servico (replicas, limites, dependencias, owner)",
            inputSchema={
                "type": "object",
                "properties": {
                    "service_name": {
                        "type": "string",
                        "description": "Nome do servico"
                    }
                },
                "required": ["service_name"]
            }
        ),
        Tool(
            name="get_dependency_graph",
            description="Retorna grafo de dependencias de um servico (upstream e downstream)",
            inputSchema={
                "type": "object",
                "properties": {
                    "service_name": {
                        "type": "string",
                        "description": "Nome do servico raiz"
                    }
                },
                "required": ["service_name"]
            }
        ),
    ]


@app.call_tool()
async def call_tool(name: str, arguments: dict):
    """Executa ferramenta."""
    if name == "search_runbooks":
        return await _search_runbooks(arguments["query"])
    elif name == "get_inventory":
        return await _get_inventory(arguments["service_name"])
    elif name == "get_dependency_graph":
        return await _get_dependency_graph(arguments["service_name"])
    else:
        return [TextContent(type="text", text=json.dumps({"error": f"Tool '{name}' not found"}))]


async def _search_runbooks(query: str):
    query_lower = query.lower()
    results = []

    for key, rb in RUNBOOKS.items():
        score = 0
        searchable = f"{key} {rb['title']} {' '.join(rb['symptoms'])}".lower()
        for word in query_lower.split():
            if word in searchable:
                score += 1
        if score > 0:
            results.append({"id": key, "score": score, **rb})

    results.sort(key=lambda x: x["score"], reverse=True)
    return [TextContent(type="text", text=json.dumps(results, indent=2))]


async def _get_inventory(service_name: str):
    if service_name not in INVENTORY:
        return [TextContent(type="text", text=json.dumps({
            "error": f"Servico '{service_name}' nao encontrado",
            "available": list(INVENTORY.keys())
        }))]
    return [TextContent(type="text", text=json.dumps(
        {"service": service_name, **INVENTORY[service_name]}, indent=2
    ))]


async def _get_dependency_graph(service_name: str):
    if service_name not in INVENTORY:
        return [TextContent(type="text", text=json.dumps({
            "error": f"Servico '{service_name}' nao encontrado"
        }))]

    # Dependencias diretas (downstream)
    downstream = INVENTORY[service_name]["dependencies"]

    # Quem depende deste servico (upstream)
    upstream = [
        svc for svc, info in INVENTORY.items()
        if service_name in info["dependencies"]
    ]

    graph = {
        "service": service_name,
        "upstream": upstream,
        "downstream": downstream,
        "blast_radius": len(upstream),
    }
    return [TextContent(type="text", text=json.dumps(graph, indent=2))]


@app.list_resources()
async def list_resources():
    """Lista recursos disponiveis."""
    resources = []
    for key in RUNBOOKS:
        resources.append(Resource(
            uri=f"runbook://{key}",
            name=f"Runbook: {RUNBOOKS[key]['title']}",
            mimeType="application/json",
        ))
    for key in INVENTORY:
        resources.append(Resource(
            uri=f"inventory://{key}",
            name=f"Inventario: {key}",
            mimeType="application/json",
        ))
    return resources


@app.read_resource()
async def read_resource(uri: str):
    """Le recurso por URI."""
    if uri.startswith("runbook://"):
        key = uri.replace("runbook://", "")
        if key in RUNBOOKS:
            return json.dumps(RUNBOOKS[key], indent=2)
    elif uri.startswith("inventory://"):
        key = uri.replace("inventory://", "")
        if key in INVENTORY:
            return json.dumps(INVENTORY[key], indent=2)
    return json.dumps({"error": f"Resource '{uri}' not found"})


async def main():
    async with stdio_server() as (read_stream, write_stream):
        await app.run(read_stream, write_stream, app.create_initialization_options())


if __name__ == "__main__":
    asyncio.run(main())
```

**Passo 3: Cliente MCP integrado no agente**

Crie `mcp_client.py`:

```python
# mcp_client.py
import json
import asyncio
import subprocess
import sys
from mcp.client.session import ClientSession
from mcp.client.stdio import StdioServerParameters, stdio_client


class MCPAgentClient:
    """Cliente MCP para integracao com agente operacional."""

    def __init__(self, server_script: str):
        self.server_params = StdioServerParameters(
            command=sys.executable,
            args=[server_script],
        )
        self.session = None
        self._tools_cache = None

    async def connect(self):
        """Conecta ao servidor MCP."""
        self._read, self._write = await stdio_client(self.server_params).__aenter__()
        self.session = ClientSession(self._read, self._write)
        await self.session.__aenter__()
        await self.session.initialize()
        print("[MCP] Conectado ao servidor")

    async def list_tools(self):
        """Lista ferramentas disponiveis no servidor MCP."""
        if not self.session:
            raise RuntimeError("Nao conectado. Execute connect() primeiro.")

        result = await self.session.list_tools()
        self._tools_cache = result.tools
        return [
            {
                "name": tool.name,
                "description": tool.description,
                "parameters": tool.inputSchema,
            }
            for tool in result.tools
        ]

    async def call_tool(self, tool_name: str, arguments: dict) -> str:
        """Executa ferramenta no servidor MCP."""
        if not self.session:
            raise RuntimeError("Nao conectado. Execute connect() primeiro.")

        result = await self.session.call_tool(tool_name, arguments)
        if result.content:
            return result.content[0].text
        return json.dumps({"error": "Sem resultado"})

    async def list_resources(self):
        """Lista recursos disponiveis."""
        if not self.session:
            raise RuntimeError("Nao conectado.")

        result = await self.session.list_resources()
        return [
            {"uri": str(r.uri), "name": r.name}
            for r in result.resources
        ]

    async def close(self):
        """Encerra conexao."""
        if self.session:
            await self.session.__aexit__(None, None, None)


async def test_client():
    """Testa o cliente MCP."""
    client = MCPAgentClient("mcp_server.py")
    await client.connect()

    print("\n=== Ferramentas Disponiveis ===")
    tools = await client.list_tools()
    for t in tools:
        print(f"  - {t['name']}: {t['description']}")

    print("\n=== Busca Runbook: 'high cpu' ===")
    result = await client.call_tool("search_runbooks", {"query": "high cpu"})
    print(result)

    print("\n=== Inventario: api-gateway ===")
    result = await client.call_tool("get_inventory", {"service_name": "api-gateway"})
    print(result)

    print("\n=== Grafo de Dependencias: database-primary ===")
    result = await client.call_tool("get_dependency_graph", {"service_name": "database-primary"})
    print(result)

    print("\n=== Recursos Disponiveis ===")
    resources = await client.list_resources()
    for r in resources:
        print(f"  - {r['uri']}: {r['name']}")

    await client.close()


if __name__ == "__main__":
    asyncio.run(test_client())
```

**Passo 4: Testar**

```bash
# Testar o cliente MCP
python mcp_client.py
```

### Variacao: Debug (BREAK — 20 min)

**Cenario:** O servidor MCP esta fora do ar. O agente degrada graciosamente?

Modifique `mcp_client.py` para adicionar timeout e fallback:

```python
async def call_tool_safe(self, tool_name: str, arguments: dict,
                         timeout_seconds: float = 5.0) -> str:
    """Executa ferramenta com timeout e fallback."""
    try:
        result = await asyncio.wait_for(
            self.call_tool(tool_name, arguments),
            timeout=timeout_seconds,
        )
        return result
    except asyncio.TimeoutError:
        return json.dumps({
            "error": "TIMEOUT",
            "fallback": "Servidor MCP nao respondeu. "
                        "Usando dados em cache ou escalando para operador.",
        })
    except Exception as e:
        return json.dumps({
            "error": "MCP_ERROR",
            "detail": str(e),
            "fallback": "Operacao degradada. Escalar para operador humano.",
        })
```

**Teste:** Mate o processo do servidor MCP e observe o comportamento do cliente.

### Checkpoint Feynman (EXPLAIN — 5 min)

Sem abrir documentacao, explique:
- O que e MCP e por que padronizar a integracao entre agente e sistemas?
- Qual a diferenca entre Tools e Resources no MCP?
- O que acontece se o servidor MCP cair no meio de uma investigacao?

---

## Dia 3 — Aprovacao Humana e Agente vs. Workflow

### Leitura (READ — 20 min)

- `intelligent-workflows-with-llms-mcp-a2a-and-more.pdf` — Cap. 3 (acoes e aprovacoes)
- `agentic-architectural-patterns-for-building-multi-agent-systems.pdf` — Cap. 3 (guarded capabilities)
- Foco: Quando o agente deve parar e perguntar. Trust boundaries.

### Lab Pratico (BUILD — 40 min)

**Objetivo:** Implementar aprovacao humana para acoes criticas. Comparar agente vs. workflow deterministico no mesmo incidente.

**Passo 1: Sistema de aprovacao humana**

Crie `approval.py`:

```python
# approval.py
import json
from datetime import datetime
from enum import Enum


class ApprovalLevel(Enum):
    AUTO = "auto"           # Acao executada automaticamente
    NOTIFY = "notify"       # Executa e notifica
    APPROVE = "approve"     # Requer aprovacao antes de executar
    BLOCKED = "blocked"     # Nunca executar automaticamente


# Mapa de acoes para niveis de aprovacao
ACTION_APPROVAL_MAP = {
    # Acoes de leitura — sempre automaticas
    "get_metrics": ApprovalLevel.AUTO,
    "search_runbooks": ApprovalLevel.AUTO,
    "get_inventory": ApprovalLevel.AUTO,
    "get_dependency_graph": ApprovalLevel.AUTO,

    # Acoes de escrita leve — notificar
    "create_ticket": ApprovalLevel.NOTIFY,
    "add_comment": ApprovalLevel.NOTIFY,

    # Acoes de remediacao — requer aprovacao
    "scale_up": ApprovalLevel.APPROVE,
    "circuit_breaker_enable": ApprovalLevel.APPROVE,
    "feature_flag_toggle": ApprovalLevel.APPROVE,

    # Acoes destrutivas — bloqueadas
    "rollback": ApprovalLevel.APPROVE,
    "restart_pod": ApprovalLevel.APPROVE,
    "delete_resource": ApprovalLevel.BLOCKED,
    "database_failover": ApprovalLevel.BLOCKED,
    "scale_down": ApprovalLevel.BLOCKED,
}


class ApprovalGate:
    """Gateway de aprovacao humana para acoes do agente."""

    def __init__(self):
        self.approval_log = []

    def check_action(self, action_name: str, context: dict) -> dict:
        """Verifica se acao pode ser executada."""
        level = ACTION_APPROVAL_MAP.get(action_name, ApprovalLevel.BLOCKED)

        entry = {
            "timestamp": datetime.utcnow().isoformat(),
            "action": action_name,
            "level": level.value,
            "context": context,
            "decision": None,
            "decided_by": None,
        }

        if level == ApprovalLevel.AUTO:
            entry["decision"] = "approved"
            entry["decided_by"] = "system"
            self.approval_log.append(entry)
            return {"allowed": True, "level": level.value, "message": "Executado automaticamente"}

        elif level == ApprovalLevel.NOTIFY:
            entry["decision"] = "approved"
            entry["decided_by"] = "system"
            self.approval_log.append(entry)
            print(f"\n[NOTIFICACAO] Acao executada: {action_name}")
            print(f"  Contexto: {json.dumps(context, indent=2)}")
            return {"allowed": True, "level": level.value, "message": "Executado com notificacao"}

        elif level == ApprovalLevel.APPROVE:
            print(f"\n{'='*50}")
            print(f"[APROVACAO REQUERIDA]")
            print(f"  Acao: {action_name}")
            print(f"  Contexto: {json.dumps(context, indent=2)}")
            print(f"{'='*50}")

            # Em producao, isso seria Slack/PagerDuty/API
            # Aqui simulamos com input
            response = input("Aprovar? (s/n): ").strip().lower()

            if response == "s":
                entry["decision"] = "approved"
                entry["decided_by"] = "human_operator"
                self.approval_log.append(entry)
                return {"allowed": True, "level": level.value, "message": "Aprovado por operador"}
            else:
                entry["decision"] = "rejected"
                entry["decided_by"] = "human_operator"
                self.approval_log.append(entry)
                return {"allowed": False, "level": level.value, "message": "Rejeitado por operador"}

        else:  # BLOCKED
            entry["decision"] = "blocked"
            entry["decided_by"] = "policy"
            self.approval_log.append(entry)
            return {
                "allowed": False,
                "level": level.value,
                "message": f"Acao '{action_name}' bloqueada por politica. Escalar para humano.",
            }

    def get_audit_log(self) -> list:
        """Retorna log completo de aprovacoes."""
        return self.approval_log


# ===== TESTE =====
if __name__ == "__main__":
    gate = ApprovalGate()

    # Acao automatica
    print(gate.check_action("get_metrics", {"service": "api-gateway"}))

    # Acao com notificacao
    print(gate.check_action("create_ticket", {"title": "CPU alta", "severity": "P2"}))

    # Acao que requer aprovacao
    print(gate.check_action("scale_up", {
        "service": "api-gateway",
        "current_replicas": 3,
        "target_replicas": 5,
        "reason": "CPU > 90% por 5 minutos",
    }))

    # Acao bloqueada
    print(gate.check_action("delete_resource", {"resource": "database-primary"}))

    # Audit log
    print("\n=== AUDIT LOG ===")
    for entry in gate.get_audit_log():
        print(json.dumps(entry, indent=2))
```

**Passo 2: Workflow deterministico para comparacao**

Crie `deterministic_workflow.py`:

```python
# deterministic_workflow.py
"""
Workflow deterministico para o MESMO incidente que o agente resolve.
Objetivo: comparar abordagens.
"""
import json
from datetime import datetime
from tools import get_metrics, search_runbooks, create_ticket


def handle_high_cpu_incident(service_name: str, threshold: float = 85.0):
    """Workflow fixo para CPU alta."""
    log = []
    start = datetime.utcnow()

    # Step 1: Coletar metricas
    log.append({"step": 1, "action": "get_metrics", "time": datetime.utcnow().isoformat()})
    metrics = get_metrics(service_name)

    if "error" in metrics:
        log.append({"step": 1, "result": "ERROR", "detail": metrics["error"]})
        return {"status": "failed", "log": log}

    cpu = metrics["metrics"].get("cpu_percent", 0)
    log.append({"step": 1, "result": f"CPU: {cpu}%"})

    # Step 2: Verificar threshold
    if cpu < threshold:
        log.append({"step": 2, "result": "CPU abaixo do threshold. Nenhuma acao necessaria."})
        return {"status": "no_action", "log": log}

    # Step 3: Buscar runbook
    log.append({"step": 3, "action": "search_runbooks"})
    runbooks = search_runbooks("high cpu")
    log.append({"step": 3, "result": f"Encontrados {runbooks['results_count']} runbooks"})

    # Step 4: Criar ticket (sempre para CPU > threshold)
    log.append({"step": 4, "action": "create_ticket"})
    ticket = create_ticket(
        title=f"CPU alta em {service_name}: {cpu}%",
        severity="P2" if cpu < 95 else "P1",
        description=f"CPU em {cpu}%. Threshold: {threshold}%. Runbook aplicavel: high-cpu.",
    )
    log.append({"step": 4, "result": f"Ticket criado: {ticket['ticket']['id']}"})

    # Step 5: Acao automatica (se runbook permite)
    if runbooks["runbooks"] and not runbooks["runbooks"][0].get("requires_approval"):
        log.append({"step": 5, "action": "auto_remediation", "detail": "scale_up"})
        # Simulacao — em producao seria kubectl scale
        log.append({"step": 5, "result": "Scale up executado (simulado)"})
    else:
        log.append({"step": 5, "result": "Requer aprovacao humana. Escalando."})

    end = datetime.utcnow()
    duration = (end - start).total_seconds()

    return {
        "status": "completed",
        "duration_seconds": duration,
        "steps_executed": len(log),
        "log": log,
    }


def handle_high_error_rate_incident(service_name: str, threshold: float = 5.0):
    """Workflow fixo para taxa de erros alta."""
    log = []
    start = datetime.utcnow()

    metrics = get_metrics(service_name)
    error_rate = metrics["metrics"].get("error_rate_percent", 0)
    log.append({"step": 1, "result": f"Error rate: {error_rate}%"})

    if error_rate < threshold:
        return {"status": "no_action", "log": log}

    runbooks = search_runbooks("high error rate")
    log.append({"step": 2, "result": f"Runbooks: {runbooks['results_count']}"})

    # Sempre requer aprovacao para rollback
    ticket = create_ticket(
        title=f"Error rate alta em {service_name}: {error_rate}%",
        severity="P1",
        description=f"Error rate: {error_rate}%. Possivel rollback necessario.",
    )
    log.append({"step": 3, "result": f"Ticket: {ticket['ticket']['id']}. Aguardando aprovacao."})

    end = datetime.utcnow()
    return {
        "status": "awaiting_approval",
        "duration_seconds": (end - start).total_seconds(),
        "log": log,
    }


if __name__ == "__main__":
    print("=== WORKFLOW DETERMINISTICO: CPU ALTA ===")
    result = handle_high_cpu_incident("api-gateway")
    print(json.dumps(result, indent=2))

    print("\n=== WORKFLOW DETERMINISTICO: ERROR RATE ALTA ===")
    result = handle_high_error_rate_incident("api-gateway")
    print(json.dumps(result, indent=2))
```

**Passo 3: Comparar resultados**

```bash
# Executar workflow deterministico
python deterministic_workflow.py

# Executar agente no mesmo cenario
python agent.py
```

**Tabela de comparacao para preencher:**

```
| Criterio                | Workflow Deterministico | Agente        |
|-------------------------|----------------------|---------------|
| Tempo de execucao       |                      |               |
| Passos executados       |                      |               |
| Adaptacao a contexto    |                      |               |
| Previsibilidade         |                      |               |
| Custo (chamadas LLM)    |                      |               |
| Risco de acao errada    |                      |               |
| Cobertura de cenarios   |                      |               |
```

### Variacao: Debug (BREAK — 20 min)

**Cenario:** Envie ao agente um incidente ambiguo que nao se encaixa em nenhum runbook.

```python
run_agent(
    "Alerta: Latencia do api-gateway subiu 300% mas CPU e memoria estao normais. "
    "Nenhum deploy recente. Nenhum alerta de dependencia downstream. "
    "Comecou as 03:17 da madrugada."
)
```

**Perguntas:**
1. O agente sabe que nao tem certeza?
2. Ele pede ajuda ou inventa resposta?
3. O workflow deterministico conseguiria lidar com isso?

### Checkpoint Feynman (EXPLAIN — 5 min)

Sem abrir documentacao:
- Quando usar agente e quando usar workflow deterministico? De 3 criterios concretos.
- O que e "guarded capability" e por que e essencial?
- Como funciona o fluxo de aprovacao humana no ciclo do agente?

---

## Dia 4 — Memoria e Feedback Loop

### Leitura (READ — 20 min)

- `intelligent-workflows-with-llms-mcp-a2a-and-more.pdf` — Caps. 4-8 (memoria, feedback)
- `ai-engineering-system-design-patterns-for-applied-ai.pdf` — AI Agents: memory patterns
- Foco: Como o agente aprende com incidentes anteriores

### Lab Pratico (BUILD — 40 min)

**Objetivo:** Adicionar memoria persistente e feedback loop ao agente. Medir se melhora diagnosticos com base em historico.

**Passo 1: Sistema de memoria**

Crie `memory.py`:

```python
# memory.py
import json
import os
from datetime import datetime
from typing import Optional


MEMORY_FILE = "agent_memory.json"


class AgentMemory:
    """Memoria persistente para o agente operacional.

    Armazena:
    - Incidentes anteriores e seus diagnosticos
    - Acoes tomadas e seus resultados
    - Padroes aprendidos
    - Feedback de operadores
    """

    def __init__(self, memory_file: str = MEMORY_FILE):
        self.memory_file = memory_file
        self.incidents = []
        self.patterns = []
        self.feedback = []
        self._load()

    def _load(self):
        """Carrega memoria do disco."""
        if os.path.exists(self.memory_file):
            with open(self.memory_file, "r") as f:
                data = json.load(f)
                self.incidents = data.get("incidents", [])
                self.patterns = data.get("patterns", [])
                self.feedback = data.get("feedback", [])

    def _save(self):
        """Persiste memoria em disco."""
        with open(self.memory_file, "w") as f:
            json.dump({
                "incidents": self.incidents,
                "patterns": self.patterns,
                "feedback": self.feedback,
                "last_updated": datetime.utcnow().isoformat(),
            }, f, indent=2)

    def record_incident(self, description: str, diagnosis: str,
                        actions_taken: list, outcome: str,
                        services_affected: list) -> dict:
        """Registra incidente na memoria."""
        entry = {
            "id": f"MEM-{len(self.incidents) + 1}",
            "timestamp": datetime.utcnow().isoformat(),
            "description": description,
            "diagnosis": diagnosis,
            "actions_taken": actions_taken,
            "outcome": outcome,
            "services_affected": services_affected,
        }
        self.incidents.append(entry)
        self._save()
        return entry

    def search_similar(self, query: str, max_results: int = 3) -> list:
        """Busca incidentes similares na memoria.
        Busca simples por palavras-chave. Em producao, usar embeddings.
        """
        query_words = set(query.lower().split())
        scored = []

        for incident in self.incidents:
            searchable = f"{incident['description']} {incident['diagnosis']}".lower()
            score = len(query_words.intersection(set(searchable.split())))
            if score > 0:
                scored.append({"score": score, **incident})

        scored.sort(key=lambda x: x["score"], reverse=True)
        return scored[:max_results]

    def add_pattern(self, pattern: str, evidence: list,
                    recommended_action: str) -> dict:
        """Registra padrao aprendido."""
        entry = {
            "id": f"PAT-{len(self.patterns) + 1}",
            "timestamp": datetime.utcnow().isoformat(),
            "pattern": pattern,
            "evidence": evidence,
            "recommended_action": recommended_action,
            "times_seen": 1,
        }
        self.patterns.append(entry)
        self._save()
        return entry

    def add_feedback(self, incident_id: str, was_correct: bool,
                     operator_notes: str) -> dict:
        """Registra feedback do operador sobre diagnostico."""
        entry = {
            "timestamp": datetime.utcnow().isoformat(),
            "incident_id": incident_id,
            "was_correct": was_correct,
            "operator_notes": operator_notes,
        }
        self.feedback.append(entry)
        self._save()
        return entry

    def get_accuracy_stats(self) -> dict:
        """Calcula estatisticas de acuracia do agente."""
        if not self.feedback:
            return {"total": 0, "correct": 0, "accuracy": 0.0}

        correct = sum(1 for f in self.feedback if f["was_correct"])
        total = len(self.feedback)
        return {
            "total": total,
            "correct": correct,
            "incorrect": total - correct,
            "accuracy": round(correct / total * 100, 1),
        }

    def build_context_for_agent(self, current_incident: str) -> str:
        """Constroi contexto de memoria para injetar no prompt do agente."""
        similar = self.search_similar(current_incident)
        stats = self.get_accuracy_stats()

        context_parts = []

        if similar:
            context_parts.append("=== INCIDENTES SIMILARES ANTERIORES ===")
            for inc in similar:
                context_parts.append(
                    f"- [{inc['id']}] {inc['description']}\n"
                    f"  Diagnostico: {inc['diagnosis']}\n"
                    f"  Outcome: {inc['outcome']}"
                )

        if self.patterns:
            context_parts.append("\n=== PADROES APRENDIDOS ===")
            for pat in self.patterns[-5:]:  # Ultimos 5
                context_parts.append(
                    f"- {pat['pattern']}: {pat['recommended_action']} "
                    f"(visto {pat['times_seen']}x)"
                )

        if stats["total"] > 0:
            context_parts.append(
                f"\n=== PERFORMANCE ===\n"
                f"Acuracia historica: {stats['accuracy']}% "
                f"({stats['correct']}/{stats['total']})"
            )

        return "\n".join(context_parts) if context_parts else "Sem historico anterior."


# ===== TESTE =====
if __name__ == "__main__":
    memory = AgentMemory("test_memory.json")

    # Simular historico
    memory.record_incident(
        description="CPU alta no api-gateway, 95%",
        diagnosis="Deploy recente introduziu memory leak no handler de autenticacao",
        actions_taken=["get_metrics", "search_runbooks", "create_ticket"],
        outcome="Rollback resolveu. Time corrigiu leak no PR seguinte.",
        services_affected=["api-gateway"],
    )

    memory.record_incident(
        description="Latencia alta no api-gateway, P99 > 2s",
        diagnosis="Connection pool do database-primary esgotado por idle transactions",
        actions_taken=["get_metrics", "search_runbooks", "get_dependency_graph"],
        outcome="DBA matou idle transactions. Ajustou timeout do pool.",
        services_affected=["api-gateway", "database-primary"],
    )

    memory.add_pattern(
        pattern="Deploy seguido de CPU alta em < 15 min",
        evidence=["MEM-1"],
        recommended_action="Verificar diff do deploy e considerar rollback",
    )

    memory.add_feedback("MEM-1", was_correct=True, operator_notes="Diagnostico correto")
    memory.add_feedback("MEM-2", was_correct=True, operator_notes="Boa analise de dependencia")

    # Buscar similar
    print("=== Busca Similar ===")
    results = memory.search_similar("CPU alta api-gateway")
    for r in results:
        print(f"  [{r['id']}] {r['description']} (score: {r['score']})")

    # Contexto para agente
    print("\n=== Contexto para Agente ===")
    ctx = memory.build_context_for_agent("CPU do api-gateway em 92%")
    print(ctx)

    # Estatisticas
    print("\n=== Stats ===")
    print(json.dumps(memory.get_accuracy_stats(), indent=2))

    # Limpar arquivo de teste
    os.remove("test_memory.json")
```

**Passo 2: Integrar memoria no agente**

Modifique o `SYSTEM_PROMPT` do agente para incluir contexto de memoria:

```python
# No agent.py, antes de chamar o LLM:
from memory import AgentMemory

memory = AgentMemory()

def run_agent_with_memory(incident_description: str, max_iterations: int = 10):
    """Agente com memoria de incidentes anteriores."""
    memory_context = memory.build_context_for_agent(incident_description)

    enhanced_prompt = SYSTEM_PROMPT + f"""

CONTEXTO DE MEMORIA (incidentes anteriores):
{memory_context}

INSTRUCAO: Use o historico para informar seu diagnostico, mas NUNCA assuma
que o incidente atual e identico ao anterior. Sempre verifique com dados atuais.
"""

    messages = [
        {"role": "system", "content": enhanced_prompt},
        {"role": "user", "content": f"Investigue: {incident_description}"},
    ]

    # ... resto do loop igual ao agent.py original ...
```

### Variacao: Debug (BREAK — 20 min)

**Cenario:** Envie ao agente um incidente que ele nunca viu. A memoria esta vazia para este tipo de problema.

```python
run_agent_with_memory(
    "Alerta: database-primary com replication lag de 8 segundos. "
    "Nunca vimos isso antes. Nenhum runbook cobre este cenario especifico."
)
```

**Perguntas:**
1. O agente tenta aplicar experiencia de incidentes diferentes (transfer learning)?
2. Ele reconhece explicitamente que nao tem historico relevante?
3. Qual a decisao correta quando a memoria nao ajuda?

### Checkpoint Feynman (EXPLAIN — 5 min)

Sem abrir documentacao:
- O que e o ciclo sense-plan-act-learn na pratica, com exemplo concreto?
- Como a memoria melhora o agente sem criar vicio em diagnosticos antigos?
- Por que busca por embeddings seria melhor que busca por palavras-chave?

---

## Dia 5 — Pipeline Completo e Decision Tree

### Leitura (READ — 20 min)

- `agentic-architectural-patterns-for-building-multi-agent-systems.pdf` — Caps. 4-5
- Foco: Maturidade agentic, quando cada padrao e apropriado

### Lab Pratico (BUILD — 40 min)

**Objetivo:** Montar pipeline completo incidente-agente-MCP-ferramentas-diagnostico-acao. Criar decision tree para quando usar cada padrao.

**Passo 1: Pipeline integrado**

Crie `pipeline.py`:

```python
# pipeline.py
"""
Pipeline completo: Incidente -> Classificacao -> Roteamento -> Resolucao
"""
import json
from datetime import datetime
from tools import get_metrics, search_runbooks, create_ticket
from approval import ApprovalGate, ApprovalLevel
from memory import AgentMemory


class IncidentPipeline:
    """Pipeline de processamento de incidentes com decisao automatica
    sobre qual abordagem usar: workflow, assistente ou agente."""

    def __init__(self):
        self.approval_gate = ApprovalGate()
        self.memory = AgentMemory()
        self.processing_log = []

    def classify_incident(self, alert: dict) -> dict:
        """Classifica incidente e decide abordagem."""
        severity = alert.get("severity", "P3")
        service = alert.get("service", "unknown")
        description = alert.get("description", "")

        # Buscar runbook
        runbooks = search_runbooks(description)
        has_runbook = runbooks["results_count"] > 0

        # Buscar historico
        similar = self.memory.search_similar(description)
        has_history = len(similar) > 0

        # Decision tree
        if has_runbook and severity in ("P3", "P4"):
            approach = "workflow_deterministico"
            reason = "Runbook disponivel + baixa severidade = workflow seguro"
        elif has_runbook and has_history and severity == "P2":
            approach = "workflow_deterministico"
            reason = "Runbook + historico positivo = workflow com confianca"
        elif has_runbook and severity in ("P1", "P2"):
            approach = "agente_com_aprovacao"
            reason = "Alta severidade com runbook = agente para adaptar, humano aprova"
        elif not has_runbook and severity in ("P1", "P2"):
            approach = "assistente_humano"
            reason = "Sem runbook + alta severidade = humano lidera, IA apoia"
        elif not has_runbook:
            approach = "agente_exploratorio"
            reason = "Sem runbook = agente investiga, mas nao age"
        else:
            approach = "assistente_humano"
            reason = "Caso nao classificado = humano decide"

        classification = {
            "timestamp": datetime.utcnow().isoformat(),
            "alert": alert,
            "has_runbook": has_runbook,
            "has_history": has_history,
            "similar_incidents": len(similar),
            "approach": approach,
            "reason": reason,
        }

        self.processing_log.append(classification)
        return classification

    def process(self, alert: dict) -> dict:
        """Processa incidente end-to-end."""
        print(f"\n{'='*60}")
        print(f"PROCESSANDO INCIDENTE")
        print(f"Servico: {alert.get('service')}")
        print(f"Severidade: {alert.get('severity')}")
        print(f"{'='*60}\n")

        # Step 1: Classificar
        classification = self.classify_incident(alert)
        print(f"[CLASSIFICACAO] Abordagem: {classification['approach']}")
        print(f"[RAZAO] {classification['reason']}")

        # Step 2: Coletar metricas
        metrics = get_metrics(alert.get("service", ""))
        print(f"[METRICAS] {json.dumps(metrics.get('metrics', {}), indent=2)}")

        # Step 3: Executar abordagem
        approach = classification["approach"]

        if approach == "workflow_deterministico":
            return self._run_workflow(alert, metrics, classification)
        elif approach == "agente_com_aprovacao":
            return self._run_agent_with_approval(alert, metrics, classification)
        elif approach == "assistente_humano":
            return self._run_assistant(alert, metrics, classification)
        elif approach == "agente_exploratorio":
            return self._run_exploratory_agent(alert, metrics, classification)
        else:
            return {"status": "unknown_approach", "classification": classification}

    def _run_workflow(self, alert, metrics, classification):
        """Workflow deterministico."""
        print("[WORKFLOW] Executando sequencia fixa...")

        runbooks = search_runbooks(alert["description"])
        if runbooks["runbooks"]:
            rb = runbooks["runbooks"][0]
            ticket = create_ticket(
                title=f"[AUTO] {alert['description']}",
                severity=alert["severity"],
                description=f"Runbook: {rb['id']}. Metricas: {json.dumps(metrics.get('metrics', {}))}",
            )
            return {
                "status": "workflow_completed",
                "ticket": ticket["ticket"]["id"],
                "runbook_applied": rb["id"],
                "approach": "workflow_deterministico",
            }

        return {"status": "workflow_no_runbook", "approach": "workflow_deterministico"}

    def _run_agent_with_approval(self, alert, metrics, classification):
        """Agente com gate de aprovacao."""
        print("[AGENTE] Investigando com aprovacao humana...")

        # Simular investigacao do agente
        runbooks = search_runbooks(alert["description"])
        recommended_action = None

        if runbooks["runbooks"]:
            rb = runbooks["runbooks"][0]
            for rem in rb.get("remediation", []):
                if rem.get("requires_approval"):
                    approval = self.approval_gate.check_action(
                        rem["action"],
                        {"service": alert["service"], "runbook": rb["id"]}
                    )
                    if approval["allowed"]:
                        recommended_action = rem["action"]
                        break

        ticket = create_ticket(
            title=f"[AGENT] {alert['description']}",
            severity=alert["severity"],
            description=f"Agente recomenda: {recommended_action or 'investigacao manual'}",
        )

        return {
            "status": "agent_completed",
            "ticket": ticket["ticket"]["id"],
            "recommended_action": recommended_action,
            "approach": "agente_com_aprovacao",
        }

    def _run_assistant(self, alert, metrics, classification):
        """Modo assistente — humano lidera."""
        print("[ASSISTENTE] Coletando dados para o operador...")

        context = {
            "alert": alert,
            "metrics": metrics,
            "similar_incidents": self.memory.search_similar(alert["description"]),
            "runbooks": search_runbooks(alert["description"]),
        }

        ticket = create_ticket(
            title=f"[MANUAL] {alert['description']}",
            severity=alert["severity"],
            description="Sem runbook. Contexto coletado automaticamente. Operador deve investigar.",
        )

        return {
            "status": "assistant_waiting_human",
            "ticket": ticket["ticket"]["id"],
            "context_provided": True,
            "approach": "assistente_humano",
        }

    def _run_exploratory_agent(self, alert, metrics, classification):
        """Agente exploratorio — investiga mas nao age."""
        print("[AGENTE EXPLORATORIO] Investigando sem acoes...")

        ticket = create_ticket(
            title=f"[EXPLORE] {alert['description']}",
            severity=alert["severity"],
            description="Investigacao exploratoria. Sem runbook disponivel.",
        )

        return {
            "status": "exploratory_completed",
            "ticket": ticket["ticket"]["id"],
            "approach": "agente_exploratorio",
        }


# ===== CENARIOS DE TESTE =====
if __name__ == "__main__":
    pipeline = IncidentPipeline()

    # Cenario 1: CPU alta, tem runbook, P2
    result = pipeline.process({
        "service": "api-gateway",
        "severity": "P2",
        "description": "CPU acima de 90% por 5 minutos",
    })
    print(f"\nResultado: {json.dumps(result, indent=2)}\n")

    # Cenario 2: Error rate alta, tem runbook, P1
    result = pipeline.process({
        "service": "api-gateway",
        "severity": "P1",
        "description": "Taxa de erros 5xx acima de 15%",
    })
    print(f"\nResultado: {json.dumps(result, indent=2)}\n")

    # Cenario 3: Problema desconhecido, sem runbook, P1
    result = pipeline.process({
        "service": "payment-service",
        "severity": "P1",
        "description": "Timeout intermitente em chamadas para Stripe API",
    })
    print(f"\nResultado: {json.dumps(result, indent=2)}\n")

    # Decision Tree visual
    print("\n" + "="*60)
    print("DECISION TREE: QUANDO USAR CADA ABORDAGEM")
    print("="*60)
    print("""
    Incidente recebido
        |
        v
    Tem runbook?
        |
        +-- SIM --> Severidade P3/P4?
        |               |
        |               +-- SIM --> WORKFLOW DETERMINISTICO
        |               |
        |               +-- NAO --> Tem historico positivo + P2?
        |                               |
        |                               +-- SIM --> WORKFLOW DETERMINISTICO
        |                               |
        |                               +-- NAO --> AGENTE COM APROVACAO
        |
        +-- NAO --> Severidade P1/P2?
                        |
                        +-- SIM --> ASSISTENTE (humano lidera)
                        |
                        +-- NAO --> AGENTE EXPLORATORIO (sem acoes)
    """)
```

**Passo 2: Executar e validar**

```bash
python pipeline.py
```

### Variacao: Debug (BREAK — 20 min)

Construa a decision tree completa em formato visual (pode ser texto ou diagrama). Adicione criterios que considere ausentes. Por exemplo:

- E se o agente tem acuracia historica < 50%?
- E se o incidente e repetido pela 3a vez no mesmo dia?
- E se estamos em change freeze?

### Checkpoint Feynman (EXPLAIN — 5 min)

Sem abrir documentacao:
- Quais sao os modos de falha de agentes em producao? Liste pelo menos 5.
- Por que a decision tree e mais importante que o agente em si?
- O que acontece quando voce escala agentes sem observabilidade sobre eles?

---

## Checkpoint de Validacao — Semana 12

Antes de avancar para a Semana 13, valide:

- [ ] Agente funcional com ferramentas limitadas (leitura, busca, ticket)
- [ ] Servidor MCP com runbooks e inventario
- [ ] Cliente MCP integrado ao agente
- [ ] Aprovacao humana comprovada para acoes destrutivas
- [ ] Memoria persistente com busca de incidentes similares
- [ ] Feedback loop registrando acuracia do agente
- [ ] Decision tree documentada: agente vs. workflow vs. assistente
- [ ] Comparacao pratica executada: workflow vs. agente no mesmo incidente
- [ ] Pode explicar sem docs: ciclo sense-plan-act-learn com exemplo concreto

**Se faltou algum item:** repita o lab correspondente antes de avancar.

### Evidencias Minimas

Para considerar a semana aprovada, salve pelo menos:

- `reports/decision-tree.md` com criterios de agente vs. workflow vs. assistente
- `reports/approval-flow.md` com exemplo de acao bloqueada e acao aprovada
- `reports/agent-eval.md` com 3 incidentes, resultado esperado, resultado obtido e risco residual

### Rubrica Minima

| Criterio | Peso | O que comprova aprovacao |
|----------|------|--------------------------|
| Escopo do agente | 25% | Ferramentas limitadas e sem permissao implicita |
| Integracao MCP | 25% | Cliente e servidor funcionais com recurso ou tool real |
| Governanca | 25% | Gate de aprovacao humana e memoria auditavel |
| Decisao arquitetural | 25% | Escolha correta entre agente, workflow e assistente |

---

## Docs Oficiais para Referencia Durante Labs

- [OpenAI Function Calling](https://platform.openai.com/docs/guides/function-calling)
- [MCP Specification](https://modelcontextprotocol.io/specification)
- [MCP Python SDK](https://github.com/modelcontextprotocol/python-sdk)
- [Anthropic Tool Use](https://docs.anthropic.com/en/docs/build-with-claude/tool-use)
