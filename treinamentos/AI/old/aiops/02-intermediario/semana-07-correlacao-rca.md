# Semana 7 — Correlacao de Eventos e Root Cause Analysis (RCA)

> **Objetivo mensuravel:** Identificar causa raiz em grafo de dependencias com conjunto de alertas em < 5 min. Implementar scoring de hipoteses com audit trail.

---

## Indice

1. [Leitura Pre-Lab](#1-leitura-pre-lab)
2. [Conceitos Fundamentais](#2-conceitos-fundamentais)
3. [Lab Dia 1 — Grafo de Dependencias com NetworkX](#3-lab-dia-1--grafo-de-dependencias-com-networkx)
4. [Lab Dia 2 — Correlacao Temporal](#4-lab-dia-2--correlacao-temporal)
5. [Lab Dia 3 — Correlacao com Eventos de Deploy](#5-lab-dia-3--correlacao-com-eventos-de-deploy)
6. [Lab Dia 4 — Cascading Failure e RCA](#6-lab-dia-4--cascading-failure-e-rca)
7. [Lab Dia 5 — Scoring de Hipoteses e Integracao ITSM](#7-lab-dia-5--scoring-de-hipoteses-e-integracao-itsm)
8. [Checkpoint de Validacao](#8-checkpoint-de-validacao)

---

## 1. Leitura Pre-Lab

| PDF | Secao | Ideias a extrair |
|-----|-------|-----------------|
| `deep-learning-applications-in-operations-research.pdf` | Cap. 8 (p.150) | (1) Decisoes real-time com dados distribuidos (2) Correlacao heterogenea |
| `deep-learning-applications-in-operations-research.pdf` | Cap. 12 (p.251-260) | (1) Knowledge graphs dinamicos (2) ML para manter CMDB atualizado |
| `observability-engineering.pdf` | Cap. 8, 9 | (1) Core analysis loop (2) Limites do AIOps tradicional |

**Docs oficiais (consultar durante labs):**
- [NetworkX — Documentacao](https://networkx.org/documentation/stable/)
- [Grafana Correlations](https://grafana.com/docs/grafana/latest/correlations/)

---

## 2. Conceitos Fundamentais

### Tres tipos de correlacao

| Tipo | O que faz | Quando usar | Limitacao |
|------|-----------|-------------|-----------|
| **Temporal** | Eventos que ocorrem proximos no tempo | Primeiro filtro rapido | Correlacao != causacao. Dois servicos podem falhar juntos por coincidencia |
| **Topologica** | Eventos em servicos conectados no grafo | Quando voce tem mapa de dependencias | Grafo desatualizado gera falsos negativos |
| **Causal** | Eventos onde A causa B (evidencia direcional) | RCA profundo | Requer modelo causal explicito ou traces |

### Por que RCA automatizado falha

1. **Grafo desatualizado:** A depende de B, mas o CMDB diz que nao.
2. **Clock skew:** Timestamps de servicos diferentes nao estao sincronizados.
3. **Efeito observador:** O alerta no servico C dispara primeiro, mas a causa esta em A.
4. **Correlacao espuria:** Dois servicos falham juntos porque compartilham o mesmo disco, nao porque um depende do outro.

### Scoring de hipoteses

Em vez de dizer "a causa e X", um bom sistema de RCA ranqueia hipoteses:

```
Hipotese 1: database-primary (score: 0.85)
  Evidencia: timeout em 3 servicos downstream, deploy as 14:32
Hipotese 2: network-switch-az1 (score: 0.60)
  Evidencia: packet loss correlacionado, mas afeta so 1 AZ
Hipotese 3: memory-leak-in-api (score: 0.30)
  Evidencia: OOM crescente, mas nao explica timeout em outros servicos
```

---

## 3. Lab Dia 1 — Grafo de Dependencias com NetworkX

### Objetivo

Construir grafo de dependencias de microservicos. Dado alerta em servico X, listar todos os upstream suspeitos.

### BUILD (40 min)

**Passo 1 — Instalar dependencias:**

```bash
pip install networkx matplotlib
```

**Passo 2 — Modelar arquitetura de microservicos:**

```python
# dependency_graph.py
"""
Grafo de dependencias de uma arquitetura de microservicos.
Aresta A -> B significa: A depende de B (A chama B).
"""
import networkx as nx
import matplotlib
matplotlib.use('Agg')
import matplotlib.pyplot as plt

# Definir dependencias
# formato: (servico_origem, servico_destino, metadata)
dependencies = [
    ("frontend", "api-gateway", {"protocol": "http", "criticality": "high"}),
    ("api-gateway", "auth-service", {"protocol": "http", "criticality": "high"}),
    ("api-gateway", "order-service", {"protocol": "http", "criticality": "high"}),
    ("api-gateway", "search-service", {"protocol": "http", "criticality": "medium"}),
    ("order-service", "payment-service", {"protocol": "http", "criticality": "high"}),
    ("order-service", "inventory-service", {"protocol": "grpc", "criticality": "high"}),
    ("order-service", "notification-service", {"protocol": "amqp", "criticality": "low"}),
    ("payment-service", "database-primary", {"protocol": "tcp", "criticality": "critical"}),
    ("inventory-service", "database-primary", {"protocol": "tcp", "criticality": "critical"}),
    ("auth-service", "redis-cache", {"protocol": "tcp", "criticality": "high"}),
    ("auth-service", "database-primary", {"protocol": "tcp", "criticality": "high"}),
    ("search-service", "elasticsearch", {"protocol": "http", "criticality": "medium"}),
    ("notification-service", "smtp-relay", {"protocol": "smtp", "criticality": "low"}),
    ("notification-service", "kafka", {"protocol": "tcp", "criticality": "medium"}),
]

G = nx.DiGraph()

for src, dst, meta in dependencies:
    G.add_edge(src, dst, **meta)

print(f"Servicos: {G.number_of_nodes()}")
print(f"Dependencias: {G.number_of_edges()}")

# Dado um alerta em um servico, quais sao os upstream suspeitos?
def find_upstream_suspects(graph, failing_service):
    """
    Encontra todos os servicos dos quais failing_service depende
    (direta e indiretamente).
    """
    # Successors no DiGraph = servicos que failing_service chama
    suspects = []
    visited = set()

    def dfs(node, depth=0):
        if node in visited:
            return
        visited.add(node)
        for successor in graph.successors(node):
            suspects.append({
                "service": successor,
                "depth": depth + 1,
                "criticality": graph[node][successor].get("criticality", "unknown"),
                "protocol": graph[node][successor].get("protocol", "unknown"),
            })
            dfs(successor, depth + 1)

    dfs(failing_service)
    return sorted(suspects, key=lambda s: s["depth"])

# Teste: alerta no frontend
print("\n--- Alerta no frontend: upstream suspeitos ---")
suspects = find_upstream_suspects(G, "frontend")
for s in suspects:
    print(f"  depth={s['depth']} | {s['service']} ({s['criticality']}, {s['protocol']})")

# Teste: alerta no order-service
print("\n--- Alerta no order-service: upstream suspeitos ---")
suspects = find_upstream_suspects(G, "order-service")
for s in suspects:
    print(f"  depth={s['depth']} | {s['service']} ({s['criticality']}, {s['protocol']})")

# Encontrar servicos criticos (mais dependentes)
print("\n--- Servicos mais criticos (in-degree) ---")
in_degrees = sorted(G.in_degree(), key=lambda x: -x[1])
for node, degree in in_degrees[:5]:
    print(f"  {node}: {degree} servicos dependem dele")

# Visualizar
plt.figure(figsize=(16, 10))
pos = nx.spring_layout(G, seed=42, k=2)

# Colorir por criticidade
colors = []
for node in G.nodes():
    in_deg = G.in_degree(node)
    if in_deg >= 3:
        colors.append('#ff4444')  # vermelho: muito critico
    elif in_deg >= 1:
        colors.append('#ffaa00')  # amarelo: medio
    else:
        colors.append('#44bb44')  # verde: baixo impacto

nx.draw(G, pos, with_labels=True, node_color=colors, node_size=2000,
        font_size=8, font_weight='bold', arrowsize=20, edge_color='#666666')
plt.title("Grafo de Dependencias - Microservicos")
plt.savefig("dependency_graph.png", dpi=150, bbox_inches='tight')
print("\nGrafo salvo em dependency_graph.png")
```

```bash
python3 dependency_graph.py
```

**Passo 3 — Impact analysis (quem e afetado se X cair):**

```python
# impact_analysis.py
import networkx as nx

# Mesmo grafo do passo anterior
G = nx.DiGraph()
dependencies = [
    ("frontend", "api-gateway"), ("api-gateway", "auth-service"),
    ("api-gateway", "order-service"), ("api-gateway", "search-service"),
    ("order-service", "payment-service"), ("order-service", "inventory-service"),
    ("order-service", "notification-service"),
    ("payment-service", "database-primary"), ("inventory-service", "database-primary"),
    ("auth-service", "redis-cache"), ("auth-service", "database-primary"),
    ("search-service", "elasticsearch"),
    ("notification-service", "smtp-relay"), ("notification-service", "kafka"),
]
G.add_edges_from(dependencies)

def impact_analysis(graph, failing_service):
    """
    Quem e afetado se failing_service cair?
    Percorre predecessors (quem depende deste servico).
    """
    affected = []
    visited = set()

    def dfs_reverse(node, depth=0):
        if node in visited:
            return
        visited.add(node)
        for predecessor in graph.predecessors(node):
            affected.append({"service": predecessor, "depth": depth + 1})
            dfs_reverse(predecessor, depth + 1)

    dfs_reverse(failing_service)
    return sorted(affected, key=lambda a: a["depth"])

# Teste: se database-primary cair
print("--- Impact Analysis: database-primary fora ---")
affected = impact_analysis(G, "database-primary")
for a in affected:
    print(f"  depth={a['depth']} | {a['service']} afetado")

print(f"\nTotal de servicos afetados: {len(affected)}")

# Teste: se kafka cair
print("\n--- Impact Analysis: kafka fora ---")
affected = impact_analysis(G, "kafka")
for a in affected:
    print(f"  depth={a['depth']} | {a['service']} afetado")
print(f"\nTotal de servicos afetados: {len(affected)}")
```

```bash
python3 impact_analysis.py
```

### BREAK (20 min)

Adicione uma dependencia circular e observe o impacto:

```python
# break_circular.py
import networkx as nx

G = nx.DiGraph()
dependencies = [
    ("frontend", "api-gateway"), ("api-gateway", "auth-service"),
    ("api-gateway", "order-service"), ("order-service", "payment-service"),
    ("payment-service", "database-primary"),
    # DEPENDENCIA CIRCULAR: database envia evento para notification que chama order
    ("database-primary", "notification-service"),
    ("notification-service", "order-service"),  # CICLO!
]
G.add_edges_from(dependencies)

# Detectar ciclos
cycles = list(nx.simple_cycles(G))
print(f"Ciclos encontrados: {len(cycles)}")
for cycle in cycles:
    print(f"  {' -> '.join(cycle)} -> {cycle[0]}")

# O que acontece com o DFS de upstream suspects?
# Sem protecao contra ciclos, entra em loop infinito.
print("\nSem protecao contra ciclos, a funcao find_upstream_suspects")
print("entraria em loop infinito. O set 'visited' previne isso.")
```

```bash
python3 break_circular.py
```

### EXPLAIN (5 min)

Responda sem abrir docs:
- Qual a diferenca entre correlacao temporal, topologica e causal?
- Por que dependencia circular e um problema para RCA?
- Como voce manteria o grafo de dependencias atualizado automaticamente?

---

## 4. Lab Dia 2 — Correlacao Temporal

### Objetivo

Correlacionar metricas + logs + traces de um incidente simulado usando timestamps. Entender os limites da correlacao temporal.

### BUILD (40 min)

**Passo 1 — Simular incidente com dados de multiplas fontes:**

```python
# simular_incidente.py
"""
Simula um incidente onde database-primary fica lento,
causando cascata de timeouts em servicos downstream.
Gera dados de metricas, logs e alertas com timestamps.
"""
import json
from datetime import datetime, timedelta
import random

BASE_TIME = datetime(2025, 3, 21, 14, 30, 0)  # incidente comeca as 14:30

# Timeline do incidente:
# 14:30 - Database comeca a ficar lento (query_duration sobe)
# 14:31 - payment-service comeca a dar timeout
# 14:32 - order-service comeca a dar timeout
# 14:33 - api-gateway comeca a retornar 503
# 14:34 - frontend mostra erros para usuarios
# 14:35 - Alerta de SLO dispara

events = []

# Metricas do database
for i in range(20):
    ts = BASE_TIME + timedelta(minutes=i-5)  # comeca 5min antes
    query_ms = 50 if i < 5 else 50 + (i-5) * 200  # degradacao gradual
    events.append({
        "type": "metric",
        "source": "database-primary",
        "timestamp": ts.isoformat(),
        "metric": "query_duration_ms",
        "value": query_ms + random.randint(-10, 10),
    })

# Logs do payment-service
for i in range(15):
    ts = BASE_TIME + timedelta(minutes=i-4, seconds=random.randint(0, 59))
    if i >= 6:  # apos 1 min de degradacao do DB
        events.append({
            "type": "log",
            "source": "payment-service",
            "timestamp": ts.isoformat(),
            "level": "ERROR",
            "message": f"Timeout waiting for database response after 30000ms",
        })
    else:
        events.append({
            "type": "log",
            "source": "payment-service",
            "timestamp": ts.isoformat(),
            "level": "INFO",
            "message": f"Payment processed in {random.randint(100, 300)}ms",
        })

# Alertas
alertas = [
    {"type": "alert", "source": "payment-service", "timestamp": (BASE_TIME + timedelta(minutes=1, seconds=30)).isoformat(),
     "alert_name": "HighErrorRate", "severity": "warning"},
    {"type": "alert", "source": "order-service", "timestamp": (BASE_TIME + timedelta(minutes=2, seconds=15)).isoformat(),
     "alert_name": "HighLatency", "severity": "warning"},
    {"type": "alert", "source": "api-gateway", "timestamp": (BASE_TIME + timedelta(minutes=3, seconds=0)).isoformat(),
     "alert_name": "HTTP5xxRate", "severity": "critical"},
    {"type": "alert", "source": "frontend", "timestamp": (BASE_TIME + timedelta(minutes=4, seconds=0)).isoformat(),
     "alert_name": "UserFacingErrors", "severity": "critical"},
    {"type": "alert", "source": "database-primary", "timestamp": (BASE_TIME + timedelta(minutes=5, seconds=0)).isoformat(),
     "alert_name": "SLOBurnRate", "severity": "critical"},
]
events.extend(alertas)

# Deploy event (pista para correlacao)
events.append({
    "type": "deploy",
    "source": "database-primary",
    "timestamp": (BASE_TIME - timedelta(minutes=2)).isoformat(),
    "version": "db-optimizer-v2.3.1",
    "change": "New query optimizer enabled",
})

# Ordenar por timestamp
events.sort(key=lambda e: e["timestamp"])

with open("incident_data.json", "w") as f:
    json.dump(events, f, indent=2)

print(f"Incidente simulado: {len(events)} eventos em incident_data.json")
```

```bash
python3 simular_incidente.py
```

**Passo 2 — Correlacionar eventos por janela temporal:**

```python
# correlacao_temporal.py
"""
Correlacao temporal: agrupa eventos que ocorrem dentro de uma janela de tempo.
"""
import json
from datetime import datetime, timedelta
from collections import defaultdict

with open("incident_data.json") as f:
    events = json.load(f)

JANELA = timedelta(minutes=2)  # eventos dentro de 2 min sao correlacionados

def correlacionar_por_janela(events, janela):
    """
    Agrupa eventos em janelas temporais.
    Retorna grupos de eventos correlacionados.
    """
    if not events:
        return []

    sorted_events = sorted(events, key=lambda e: e["timestamp"])
    grupos = []
    grupo_atual = [sorted_events[0]]

    for event in sorted_events[1:]:
        ts_atual = datetime.fromisoformat(event["timestamp"])
        ts_ultimo = datetime.fromisoformat(grupo_atual[-1]["timestamp"])

        if ts_atual - ts_ultimo <= janela:
            grupo_atual.append(event)
        else:
            grupos.append(grupo_atual)
            grupo_atual = [event]

    grupos.append(grupo_atual)
    return grupos

grupos = correlacionar_por_janela(events, JANELA)

print(f"Eventos totais: {len(events)}")
print(f"Grupos correlacionados: {len(grupos)}")
print()

for i, grupo in enumerate(grupos):
    ts_inicio = grupo[0]["timestamp"]
    ts_fim = grupo[-1]["timestamp"]
    sources = set(e["source"] for e in grupo)
    types = set(e["type"] for e in grupo)

    print(f"--- Grupo {i+1} ({len(grupo)} eventos) ---")
    print(f"  Periodo: {ts_inicio} -> {ts_fim}")
    print(f"  Servicos: {', '.join(sources)}")
    print(f"  Tipos: {', '.join(types)}")

    # Mostrar timeline do grupo
    for e in grupo:
        tipo = e["type"].upper()
        src = e["source"]
        ts = e["timestamp"][11:19]  # so hora
        detail = ""
        if tipo == "ALERT":
            detail = f" [{e.get('severity', '')}] {e.get('alert_name', '')}"
        elif tipo == "LOG":
            detail = f" [{e.get('level', '')}] {e.get('message', '')[:60]}"
        elif tipo == "METRIC":
            detail = f" {e.get('metric', '')}={e.get('value', '')}"
        elif tipo == "DEPLOY":
            detail = f" {e.get('version', '')} - {e.get('change', '')}"
        print(f"  {ts} | {tipo:8} | {src:25} |{detail}")
    print()
```

```bash
python3 correlacao_temporal.py
```

### BREAK (20 min)

Introduza clock skew entre servicos:

```python
# break_clock_skew.py
"""
Simula clock skew: o relogio do database-primary esta 30s adiantado.
Isso faz com que a causa (database) pareca ter acontecido DEPOIS do efeito.
"""
import json
from datetime import datetime, timedelta

with open("incident_data.json") as f:
    events = json.load(f)

# Adicionar 30s ao timestamp de todos os eventos do database-primary
for event in events:
    if event["source"] == "database-primary":
        ts = datetime.fromisoformat(event["timestamp"])
        ts_skewed = ts + timedelta(seconds=30)
        event["timestamp"] = ts_skewed.isoformat()

with open("incident_data_skewed.json", "w") as f:
    json.dump(events, f, indent=2)

print("Clock skew de +30s aplicado ao database-primary")
print("Execute: python3 correlacao_temporal.py")
print("(modifique para ler incident_data_skewed.json)")
print("Observe: a causa agora parece posterior ao efeito!")
```

```bash
python3 break_clock_skew.py
```

**Questao:** Se o timestamp do database-primary esta 30s adiantado, o sistema de correlacao coloca o alerta do database DEPOIS dos alertas dos servicos downstream. Isso inverte a cadeia causal. Como resolver?

### EXPLAIN (5 min)

- Por que timestamps sao frageis para correlacao?
- Cite 3 estrategias para mitigar clock skew.
- Quando correlacao temporal da resposta errada?

---

## 5. Lab Dia 3 — Correlacao com Eventos de Deploy

### Objetivo

Injetar eventos de deploy no grafo de correlacao. Correlacionar alertas que ocorrem < 5 min apos deploy.

### BUILD (40 min)

```python
# correlacao_deploy.py
"""
Correlaciona alertas com deploys recentes.
Se um alerta ocorre < N minutos apos um deploy no mesmo servico
ou em um servico upstream, o deploy e suspeito.
"""
import json
import networkx as nx
from datetime import datetime, timedelta

# Grafo de dependencias
G = nx.DiGraph()
deps = [
    ("frontend", "api-gateway"), ("api-gateway", "auth-service"),
    ("api-gateway", "order-service"), ("api-gateway", "search-service"),
    ("order-service", "payment-service"), ("order-service", "inventory-service"),
    ("payment-service", "database-primary"), ("inventory-service", "database-primary"),
    ("auth-service", "redis-cache"), ("auth-service", "database-primary"),
]
G.add_edges_from(deps)

# Dados do incidente
with open("incident_data.json") as f:
    events = json.load(f)

deploys = [e for e in events if e["type"] == "deploy"]
alertas = [e for e in events if e["type"] == "alert"]

JANELA_DEPLOY = timedelta(minutes=5)

def get_all_upstreams(graph, service):
    """Retorna todos os servicos dos quais service depende (transitivo)."""
    visited = set()
    def dfs(node):
        for succ in graph.successors(node):
            if succ not in visited:
                visited.add(succ)
                dfs(succ)
    dfs(service)
    return visited

def correlacionar_com_deploys(alertas, deploys, graph, janela):
    """
    Para cada alerta, verifica se houve deploy recente no mesmo servico
    ou em um upstream.
    """
    resultados = []

    for alerta in alertas:
        alerta_ts = datetime.fromisoformat(alerta["timestamp"])
        alerta_svc = alerta["source"]
        upstreams = get_all_upstreams(graph, alerta_svc)

        for deploy in deploys:
            deploy_ts = datetime.fromisoformat(deploy["timestamp"])
            deploy_svc = deploy["source"]

            delta = alerta_ts - deploy_ts

            if timedelta(0) < delta <= janela:
                relation = "mesmo servico" if deploy_svc == alerta_svc else "upstream"
                if deploy_svc == alerta_svc or deploy_svc in upstreams:
                    resultados.append({
                        "alerta": alerta["alert_name"],
                        "alerta_servico": alerta_svc,
                        "alerta_ts": alerta["timestamp"],
                        "deploy_servico": deploy_svc,
                        "deploy_version": deploy["version"],
                        "deploy_ts": deploy["timestamp"],
                        "delta_minutos": delta.total_seconds() / 60,
                        "relacao": relation,
                        "score": 0.9 if relation == "mesmo servico" else 0.7,
                    })

    return sorted(resultados, key=lambda r: -r["score"])

correlacoes = correlacionar_com_deploys(alertas, deploys, G, JANELA_DEPLOY)

print(f"Alertas: {len(alertas)}")
print(f"Deploys: {len(deploys)}")
print(f"Correlacoes alerta<->deploy: {len(correlacoes)}")
print()

for c in correlacoes:
    print(f"  ALERTA: {c['alerta']} em {c['alerta_servico']} ({c['alerta_ts'][11:19]})")
    print(f"  DEPLOY: {c['deploy_version']} em {c['deploy_servico']} ({c['deploy_ts'][11:19]})")
    print(f"  Delta: {c['delta_minutos']:.1f} min | Relacao: {c['relacao']} | Score: {c['score']}")
    print()
```

```bash
python3 correlacao_deploy.py
```

### BREAK (20 min)

Simule um deploy que nao causa problema — o sistema gera falso positivo?

```python
# break_deploy_fp.py
import json
from datetime import datetime, timedelta

with open("incident_data.json") as f:
    events = json.load(f)

# Adicionar deploy inocente 3 min antes do incidente
events.append({
    "type": "deploy",
    "source": "search-service",
    "timestamp": (datetime(2025, 3, 21, 14, 27, 0)).isoformat(),
    "version": "search-v1.0.1",
    "change": "Updated search index config (cosmetic)",
})

with open("incident_data_fp.json", "w") as f:
    json.dump(events, f, indent=2)

print("Deploy inocente adicionado. Verifique se gera falso positivo.")
```

```bash
python3 break_deploy_fp.py
```

### EXPLAIN (5 min)

- Quando correlacao com deploy e enganosa?
- Como reduzir falsos positivos de correlacao temporal com deploys?
- Qual o papel do grafo de dependencias na filtragem?

---

## 6. Lab Dia 4 — Cascading Failure e RCA

### Objetivo

Simular cascading failure (A causa B causa C). O sistema deve identificar A como root cause, nao C (que disparou alerta primeiro para o operador).

### BUILD (40 min)

```python
# cascading_rca.py
"""
Root Cause Analysis com grafo de dependencias e scoring de hipoteses.

Cenario: database-primary degrada -> payment-service timeout ->
         order-service timeout -> api-gateway 503 -> frontend erros

O operador ve o alerta do frontend primeiro. O sistema deve
identificar database-primary como causa raiz.
"""
import networkx as nx
from datetime import datetime, timedelta
import json

# Grafo de dependencias
G = nx.DiGraph()
deps = [
    ("frontend", "api-gateway"),
    ("api-gateway", "order-service"),
    ("order-service", "payment-service"),
    ("payment-service", "database-primary"),
    ("order-service", "inventory-service"),
    ("inventory-service", "database-primary"),
    ("api-gateway", "auth-service"),
    ("auth-service", "database-primary"),
]
G.add_edges_from(deps)

# Alertas recebidos (ordem de chegada ao operador)
alertas = [
    {"service": "frontend", "alert": "UserFacingErrors", "ts": "2025-03-21T14:34:00", "severity": "critical"},
    {"service": "api-gateway", "alert": "HTTP5xxRate", "ts": "2025-03-21T14:33:00", "severity": "critical"},
    {"service": "order-service", "alert": "HighLatency", "ts": "2025-03-21T14:32:15", "severity": "warning"},
    {"service": "payment-service", "alert": "Timeout", "ts": "2025-03-21T14:31:30", "severity": "warning"},
    {"service": "database-primary", "alert": "SlowQueries", "ts": "2025-03-21T14:30:00", "severity": "warning"},
    {"service": "auth-service", "alert": "HighLatency", "ts": "2025-03-21T14:31:45", "severity": "warning"},
    {"service": "inventory-service", "alert": "Timeout", "ts": "2025-03-21T14:32:00", "severity": "warning"},
]

# Deploy recente
deploys = [
    {"service": "database-primary", "ts": "2025-03-21T14:28:00", "version": "db-optimizer-v2.3.1"},
]

def rca_score(graph, alertas, deploys, janela_deploy_min=10):
    """
    Calcula score de RCA para cada servico com alerta.

    Criterios de scoring:
    1. Posicao no grafo (downstream = mais provavel ser causa)
    2. Timestamp (primeiro a falhar = mais provavel)
    3. Numero de servicos afetados downstream
    4. Deploy recente no servico
    """
    alerting_services = {a["service"] for a in alertas}
    hipoteses = []

    for alerta in alertas:
        svc = alerta["service"]
        ts = datetime.fromisoformat(alerta["ts"])
        score = 0.0
        evidencias = []

        # Criterio 1: Quantos servicos alertando dependem deste?
        affected_count = 0
        for other in alertas:
            if other["service"] == svc:
                continue
            # Verificar se other depende (direta ou indiretamente) de svc
            try:
                path = nx.has_path(G, other["service"], svc)
                if path:
                    affected_count += 1
            except nx.NetworkXError:
                pass

        if affected_count > 0:
            score += affected_count * 0.15
            evidencias.append(f"{affected_count} servicos alertando dependem deste")

        # Criterio 2: Timestamp (primeiro a falhar = bonus)
        all_ts = [datetime.fromisoformat(a["ts"]) for a in alertas]
        earliest = min(all_ts)
        delta_from_first = (ts - earliest).total_seconds()
        if delta_from_first == 0:
            score += 0.25
            evidencias.append("Primeiro servico a alertar")
        elif delta_from_first < 60:
            score += 0.15
            evidencias.append(f"Alertou {delta_from_first:.0f}s apos o primeiro")

        # Criterio 3: In-degree no grafo (muitos dependem = mais impacto)
        in_degree = G.in_degree(svc)
        score += min(in_degree * 0.05, 0.20)
        if in_degree > 0:
            evidencias.append(f"{in_degree} servicos dependem diretamente")

        # Criterio 4: Deploy recente
        for deploy in deploys:
            if deploy["service"] == svc:
                deploy_ts = datetime.fromisoformat(deploy["ts"])
                delta_deploy = (ts - deploy_ts).total_seconds() / 60
                if 0 < delta_deploy < janela_deploy_min:
                    score += 0.25
                    evidencias.append(f"Deploy {deploy['version']} ha {delta_deploy:.0f} min")

        # Criterio 5: Severidade do alerta
        if alerta["severity"] == "critical":
            score += 0.05

        hipoteses.append({
            "service": svc,
            "score": round(min(score, 1.0), 2),
            "evidencias": evidencias,
            "alert": alerta["alert"],
            "timestamp": alerta["ts"],
        })

    return sorted(hipoteses, key=lambda h: -h["score"])

# Executar RCA
hipoteses = rca_score(G, alertas, deploys)

print("=" * 60)
print("ROOT CAUSE ANALYSIS — Hipoteses Ranqueadas")
print("=" * 60)
print()

for i, h in enumerate(hipoteses):
    print(f"  #{i+1} {h['service']} (score: {h['score']})")
    print(f"     Alerta: {h['alert']} as {h['timestamp'][11:19]}")
    for ev in h["evidencias"]:
        print(f"     - {ev}")
    print()

# Audit trail
print("=" * 60)
print("AUDIT TRAIL")
print("=" * 60)
audit = {
    "timestamp": datetime.now().isoformat(),
    "incident_id": "INC-2025-0321-001",
    "alertas_recebidos": len(alertas),
    "hipotese_principal": hipoteses[0]["service"] if hipoteses else "unknown",
    "score_principal": hipoteses[0]["score"] if hipoteses else 0,
    "todas_hipoteses": [{"service": h["service"], "score": h["score"]} for h in hipoteses],
    "deploys_correlacionados": [d["version"] for d in deploys],
}
print(json.dumps(audit, indent=2))

with open("rca_audit.json", "w") as f:
    json.dump(audit, f, indent=2)
print("\nAudit trail salvo em rca_audit.json")
```

```bash
python3 cascading_rca.py
```

### BREAK (20 min)

Crie cenario onde B e a causa real, nao A:

```python
# break_wrong_root.py
"""
Cenario: payment-service tem bug interno (nao e culpa do database).
O database esta saudavel, mas o RCA o culpa porque e upstream.
"""
import json

alertas_enganosos = [
    {"service": "frontend", "alert": "UserFacingErrors", "ts": "2025-03-21T15:04:00", "severity": "critical"},
    {"service": "api-gateway", "alert": "HTTP5xxRate", "ts": "2025-03-21T15:03:00", "severity": "critical"},
    {"service": "order-service", "alert": "HighLatency", "ts": "2025-03-21T15:02:15", "severity": "warning"},
    {"service": "payment-service", "alert": "InternalError", "ts": "2025-03-21T15:01:00", "severity": "critical"},
    # database NAO esta alertando - esta saudavel!
]

# Sem deploy recente
deploys_vazio = []

with open("incident_enganoso.json", "w") as f:
    json.dump({"alertas": alertas_enganosos, "deploys": deploys_vazio}, f, indent=2)

print("Cenario: payment-service com bug interno.")
print("Database NAO esta alertando.")
print("O RCA consegue identificar payment-service como causa?")
```

```bash
python3 break_wrong_root.py
```

### EXPLAIN (5 min)

- Qual a diferenca entre correlation-based RCA e causation-based RCA?
- Quando o servico que alerta primeiro NAO e a causa raiz?
- Quais dados alem de alertas e grafos melhorariam o RCA?

---

## 7. Lab Dia 5 — Scoring de Hipoteses e Integracao ITSM

### Objetivo

Implementar sistema completo de scoring com 3 hipoteses ranqueadas por evidencia. Integrar com ITSM mock (Jira API).

### BUILD (40 min)

**Passo 1 — Mock de Jira API com Flask:**

```python
# jira_mock.py
"""
Mock simples de Jira API para criar e atualizar tickets de incidente.
"""
from flask import Flask, request, jsonify
from datetime import datetime
import uuid

app = Flask(__name__)
tickets = {}

@app.route("/rest/api/2/issue", methods=["POST"])
def create_issue():
    data = request.json
    ticket_id = f"INC-{len(tickets)+1:04d}"
    ticket = {
        "key": ticket_id,
        "fields": data.get("fields", {}),
        "created": datetime.now().isoformat(),
        "status": "Open",
        "rca_hipoteses": [],
    }
    tickets[ticket_id] = ticket
    return jsonify({"key": ticket_id, "self": f"/rest/api/2/issue/{ticket_id}"}), 201

@app.route("/rest/api/2/issue/<ticket_id>", methods=["GET"])
def get_issue(ticket_id):
    if ticket_id in tickets:
        return jsonify(tickets[ticket_id])
    return jsonify({"error": "Not found"}), 404

@app.route("/rest/api/2/issue/<ticket_id>", methods=["PUT"])
def update_issue(ticket_id):
    if ticket_id not in tickets:
        return jsonify({"error": "Not found"}), 404
    data = request.json
    tickets[ticket_id].update(data)
    return jsonify(tickets[ticket_id])

@app.route("/rest/api/2/issue/<ticket_id>/comment", methods=["POST"])
def add_comment(ticket_id):
    if ticket_id not in tickets:
        return jsonify({"error": "Not found"}), 404
    comment = request.json.get("body", "")
    if "comments" not in tickets[ticket_id]:
        tickets[ticket_id]["comments"] = []
    tickets[ticket_id]["comments"].append({
        "body": comment,
        "created": datetime.now().isoformat(),
    })
    return jsonify({"ok": True}), 201

@app.route("/tickets", methods=["GET"])
def list_tickets():
    return jsonify(list(tickets.values()))

if __name__ == "__main__":
    app.run(port=5050, debug=True)
```

```bash
pip install flask
python3 jira_mock.py &
```

**Passo 2 — Pipeline RCA completo com integracao ITSM:**

```python
# rca_pipeline.py
"""
Pipeline completo:
1. Receber alertas
2. Construir contexto (grafo + deploy + metricas)
3. Correlacionar e pontuar hipoteses
4. Criar ticket no ITSM com audit trail
5. Atualizar ticket com hipoteses ranqueadas
"""
import requests
import json
import networkx as nx
from datetime import datetime, timedelta

JIRA_URL = "http://localhost:5050"

# ============================================================
# FASE 1: Definir grafo e dados
# ============================================================

G = nx.DiGraph()
deps = [
    ("frontend", "api-gateway"), ("api-gateway", "auth-service"),
    ("api-gateway", "order-service"), ("api-gateway", "search-service"),
    ("order-service", "payment-service"), ("order-service", "inventory-service"),
    ("payment-service", "database-primary"), ("inventory-service", "database-primary"),
    ("auth-service", "redis-cache"), ("auth-service", "database-primary"),
]
G.add_edges_from(deps)

# Simular dados recebidos
alertas = [
    {"service": "frontend", "alert": "UserFacingErrors", "ts": "2025-03-21T14:34:00", "severity": "critical"},
    {"service": "api-gateway", "alert": "HTTP5xxRate", "ts": "2025-03-21T14:33:00", "severity": "critical"},
    {"service": "order-service", "alert": "HighLatency", "ts": "2025-03-21T14:32:15", "severity": "warning"},
    {"service": "payment-service", "alert": "Timeout", "ts": "2025-03-21T14:31:30", "severity": "warning"},
    {"service": "database-primary", "alert": "SlowQueries", "ts": "2025-03-21T14:30:00", "severity": "warning"},
]

deploys = [
    {"service": "database-primary", "ts": "2025-03-21T14:28:00", "version": "db-optimizer-v2.3.1"},
]

# ============================================================
# FASE 2: Scoring (mesmo algoritmo do dia 4)
# ============================================================

def score_hipoteses(graph, alertas, deploys):
    alerting_services = {a["service"] for a in alertas}
    hipoteses = []

    for alerta in alertas:
        svc = alerta["service"]
        ts = datetime.fromisoformat(alerta["ts"])
        score = 0.0
        evidencias = []

        affected_count = sum(
            1 for other in alertas
            if other["service"] != svc
            and nx.has_path(graph, other["service"], svc)
        )

        if affected_count > 0:
            score += affected_count * 0.15
            evidencias.append(f"{affected_count} servicos downstream alertando")

        all_ts = [datetime.fromisoformat(a["ts"]) for a in alertas]
        earliest = min(all_ts)
        delta = (ts - earliest).total_seconds()
        if delta == 0:
            score += 0.25
            evidencias.append("Primeiro a alertar")

        in_degree = graph.in_degree(svc)
        score += min(in_degree * 0.05, 0.20)

        for deploy in deploys:
            if deploy["service"] == svc:
                deploy_ts = datetime.fromisoformat(deploy["ts"])
                delta_deploy = (ts - deploy_ts).total_seconds() / 60
                if 0 < delta_deploy < 10:
                    score += 0.25
                    evidencias.append(f"Deploy {deploy['version']} ha {delta_deploy:.0f}min")

        hipoteses.append({
            "service": svc,
            "score": round(min(score, 1.0), 2),
            "evidencias": evidencias,
        })

    return sorted(hipoteses, key=lambda h: -h["score"])

hipoteses = score_hipoteses(G, alertas, deploys)

# ============================================================
# FASE 3: Criar ticket no ITSM
# ============================================================

print("Criando ticket no ITSM...")

issue_data = {
    "fields": {
        "summary": f"[AUTO-RCA] Incidente detectado - {len(alertas)} alertas correlacionados",
        "description": f"Incidente detectado automaticamente.\n"
                      f"Alertas: {len(alertas)}\n"
                      f"Servicos afetados: {', '.join(a['service'] for a in alertas)}\n"
                      f"Hipotese principal: {hipoteses[0]['service']} (score: {hipoteses[0]['score']})",
        "issuetype": {"name": "Incident"},
        "priority": {"name": "Critical"},
    }
}

resp = requests.post(f"{JIRA_URL}/rest/api/2/issue", json=issue_data)
if resp.status_code == 201:
    ticket_key = resp.json()["key"]
    print(f"Ticket criado: {ticket_key}")
else:
    print(f"Erro ao criar ticket: {resp.status_code}")
    ticket_key = None

# ============================================================
# FASE 4: Adicionar hipoteses como comentarios
# ============================================================

if ticket_key:
    comment_body = "## Hipoteses de Root Cause (Auto-RCA)\n\n"
    for i, h in enumerate(hipoteses[:3]):
        comment_body += f"### #{i+1} {h['service']} (score: {h['score']})\n"
        for ev in h["evidencias"]:
            comment_body += f"- {ev}\n"
        comment_body += "\n"

    comment_body += f"\n---\nGerado automaticamente em {datetime.now().isoformat()}"

    resp = requests.post(
        f"{JIRA_URL}/rest/api/2/issue/{ticket_key}/comment",
        json={"body": comment_body}
    )
    print(f"Comentario com hipoteses adicionado: {resp.status_code}")

    # Verificar ticket
    resp = requests.get(f"{JIRA_URL}/rest/api/2/issue/{ticket_key}")
    print(f"\nTicket final:")
    print(json.dumps(resp.json(), indent=2))
```

```bash
python3 rca_pipeline.py
```

**Passo 3 — Verificar todos os tickets:**

```bash
curl -s http://localhost:5050/tickets | python3 -m json.tool
```

### BREAK (20 min)

Envie um incidente com multiplas causas raiz possiveis (nao uma cascata simples):

```python
# break_multi_root.py
"""
Cenario: dois problemas simultaneos, nao relacionados.
1. database-primary lento (afeta payment e inventory)
2. redis-cache down (afeta auth)
O sistema consegue identificar DUAS causas raiz?
"""
alertas_multi = [
    {"service": "payment-service", "alert": "Timeout", "ts": "2025-03-21T16:01:00", "severity": "warning"},
    {"service": "inventory-service", "alert": "Timeout", "ts": "2025-03-21T16:01:30", "severity": "warning"},
    {"service": "database-primary", "alert": "SlowQueries", "ts": "2025-03-21T16:00:00", "severity": "warning"},
    {"service": "auth-service", "alert": "ConnectionError", "ts": "2025-03-21T16:00:30", "severity": "critical"},
    {"service": "redis-cache", "alert": "Down", "ts": "2025-03-21T16:00:00", "severity": "critical"},
    {"service": "api-gateway", "alert": "MixedErrors", "ts": "2025-03-21T16:02:00", "severity": "critical"},
]

import json
with open("incident_multi_root.json", "w") as f:
    json.dump(alertas_multi, f, indent=2)

print("Cenario com duas causas raiz independentes salvo.")
print("O sistema identifica ambas ou so a principal?")
```

### EXPLAIN (5 min)

- Quais sao os limites do RCA automatizado?
- Quando o sistema deve escalar para um humano?
- Como o audit trail ajuda na pos-mortem?

---

## Checkpoint de Validacao — Semana 07

- [ ] Grafo de dependencias funcional com traversal upstream/downstream
- [ ] Correlacao temporal com janela configuravel
- [ ] Correlacao com eventos de deploy (falsos positivos identificados)
- [ ] RCA com scoring de hipoteses ranqueadas
- [ ] Integracao com ITSM (mock Jira) funcional
- [ ] Cenario de cascading failure resolvido corretamente (A identificado, nao C)
- [ ] Audit trail completo em JSON
- [ ] Explicacao Feynman: 3 tipos de correlacao e quando cada um falha
