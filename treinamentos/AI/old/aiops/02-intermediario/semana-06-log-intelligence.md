# Semana 6 — Log Intelligence

> **Objetivo mensuravel:** Identificar padroes de erro dominantes em dump de logs desconhecido em < 15 min. Pipeline completo de parsing adaptativo + clustering + deteccao de gap.

---

## Indice

1. [Leitura Pre-Lab](#1-leitura-pre-lab)
2. [Conceitos Fundamentais](#2-conceitos-fundamentais)
3. [Lab Dia 1 — Parsing com Regex e Limites](#3-lab-dia-1--parsing-com-regex-e-limites)
4. [Lab Dia 2 — Drain3 para Parsing Adaptativo](#4-lab-dia-2--drain3-para-parsing-adaptativo)
5. [Lab Dia 3 — TF-IDF e Clustering de Logs](#5-lab-dia-3--tf-idf-e-clustering-de-logs)
6. [Lab Dia 4 — LogQL Avancado e Deteccao de Gap](#6-lab-dia-4--logql-avancado-e-deteccao-de-gap)
7. [Lab Dia 5 — Pipeline Completo de Log Intelligence](#7-lab-dia-5--pipeline-completo-de-log-intelligence)
8. [Checkpoint de Validacao](#8-checkpoint-de-validacao)

---

## 1. Leitura Pre-Lab

| PDF | Secao | Ideias a extrair |
|-----|-------|-----------------|
| `deep-learning-applications-in-operations-research.pdf` | Cap. 9 (p.182) completo | (1) Anomaly-based + signature-based para logs (2) Reducao de FPR (3) Diferenca entre parsing sintatico e semantico |

**Leitura complementar (docs oficiais — consultar durante labs):**
- [Drain3 — GitHub](https://github.com/logpai/Drain3)
- [LogQL — Grafana Docs](https://grafana.com/docs/loki/latest/query/)
- [scikit-learn TF-IDF](https://scikit-learn.org/stable/modules/generated/sklearn.feature_extraction.text.TfidfVectorizer.html)

---

## 2. Conceitos Fundamentais

### Por que log intelligence e diferente de "grep no log"

Logs em producao tem 3 problemas que grep nao resolve:

1. **Volume:** milhoes de linhas por hora. Ninguem le tudo.
2. **Variedade:** formatos mudam entre versoes, servicos e linguagens.
3. **Velocidade:** o incidente nao espera voce terminar de parsear.

Log intelligence transforma texto nao estruturado em sinais acionaveis:

```
Logs brutos -> Templates (Drain3) -> Vetores (TF-IDF) -> Clusters -> Alertas
```

### Parsing sintatico vs. semantico

- **Sintatico (regex):** depende de formato fixo. Quebra quando o formato muda.
- **Semantico (Drain3):** identifica variaveis automaticamente. Adapta-se a formatos novos.

### O silencio como sinal

Quando um servico para de emitir logs, nao significa que esta funcionando. Log gap detection trata ausencia de logs como anomalia.

---

## 3. Lab Dia 1 — Parsing com Regex e Limites

### Objetivo

Parsear 10.000 linhas de log com regex. Calcular taxa de erro por endpoint e por hora. Descobrir os limites do regex.

### BUILD (40 min)

**Passo 1 — Gerar logs sinteticos para o lab:**

```python
# gerar_logs.py
import random
import datetime
import json

ENDPOINTS = ["/api/users", "/api/orders", "/api/payments", "/api/health", "/api/search"]
LEVELS = ["INFO", "WARN", "ERROR", "DEBUG"]
ERRORS = [
    "Connection refused to database pool",
    "Timeout after 30000ms waiting for response",
    "NullPointerException in UserService.getProfile",
    "OutOfMemoryError: Java heap space",
    "Permission denied: insufficient privileges",
]

def gerar_log_line(ts):
    level = random.choices(LEVELS, weights=[60, 15, 20, 5])[0]
    endpoint = random.choice(ENDPOINTS)
    latency = random.randint(1, 5000) if level != "ERROR" else random.randint(5000, 30000)
    msg = random.choice(ERRORS) if level == "ERROR" else f"Request processed in {latency}ms"
    pod = f"app-{random.choice(['abc12', 'def34', 'ghi56'])}-{random.randint(1000,9999)}"

    return f'{ts.isoformat()} {level} [{pod}] {endpoint} - {msg}'

logs = []
base_time = datetime.datetime(2025, 3, 20, 0, 0, 0)

for i in range(10000):
    ts = base_time + datetime.timedelta(seconds=random.randint(0, 86400))
    logs.append(gerar_log_line(ts))

logs.sort()

with open("app_logs.txt", "w") as f:
    for line in logs:
        f.write(line + "\n")

print(f"Geradas {len(logs)} linhas em app_logs.txt")
```

```bash
python3 gerar_logs.py
```

**Passo 2 — Parsear com regex:**

```python
# parse_regex.py
import re
from collections import defaultdict
from datetime import datetime

PATTERN = re.compile(
    r'(?P<timestamp>\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2})\s+'
    r'(?P<level>\w+)\s+'
    r'\[(?P<pod>[^\]]+)\]\s+'
    r'(?P<endpoint>/\S+)\s+-\s+'
    r'(?P<message>.*)'
)

erros_por_hora = defaultdict(int)
erros_por_endpoint = defaultdict(int)
total = 0
parsed = 0
errors = 0

with open("app_logs.txt") as f:
    for line in f:
        total += 1
        m = PATTERN.match(line.strip())
        if m:
            parsed += 1
            data = m.groupdict()
            if data["level"] == "ERROR":
                errors += 1
                hora = data["timestamp"][:13]  # YYYY-MM-DDTHH
                erros_por_hora[hora] += 1
                erros_por_endpoint[data["endpoint"]] += 1
        # linhas que nao casam com o regex sao perdidas silenciosamente

print(f"Total: {total} | Parsed: {parsed} | Erros: {errors}")
print(f"Taxa de parse: {parsed/total*100:.1f}%")
print(f"\nErros por hora (top 5):")
for hora, count in sorted(erros_por_hora.items(), key=lambda x: -x[1])[:5]:
    print(f"  {hora}: {count}")

print(f"\nErros por endpoint:")
for ep, count in sorted(erros_por_endpoint.items(), key=lambda x: -x[1]):
    print(f"  {ep}: {count}")
```

```bash
python3 parse_regex.py
```

**Passo 3 — Medir cobertura do regex:**

O regex acima funciona porque voce gerou os logs. Em producao, os logs vem de fontes que voce nao controla.

### BREAK (20 min)

Adicione logs com formatos inesperados ao arquivo:

```python
# break_logs.py
linhas_quebradas = [
    '2025-03-20 10:30:00 ERROR [app-xyz] /api/users Permission denied',  # espaco no timestamp
    'Mar 20 10:30:00 app-xyz ERROR /api/users - Permission denied',       # formato syslog
    '{"timestamp":"2025-03-20T10:30:00","level":"ERROR","msg":"timeout"}', # JSON
    'ERROR 2025-03-20T10:30:00 app-xyz /api/users - Connection refused',  # ordem diferente
    '',  # linha vazia
    '   ',  # so espacos
]

with open("app_logs.txt", "a") as f:
    for line in linhas_quebradas:
        f.write(line + "\n")

print(f"Adicionadas {len(linhas_quebradas)} linhas com formatos inesperados")
```

```bash
python3 break_logs.py
python3 parse_regex.py
```

**Observe:** o regex ignora silenciosamente as linhas que nao casam. Em producao, cada linha ignorada pode conter um erro critico.

### EXPLAIN (5 min)

Responda sem abrir docs:
- Quando regex e suficiente para parsing de logs?
- Quando regex falha? Quais cenarios de producao quebram regex?
- O que acontece se 15% dos seus logs nao casam com o regex?

---

## 4. Lab Dia 2 — Drain3 para Parsing Adaptativo

### Objetivo

Aplicar Drain3 para identificar templates de log automaticamente. Comparar cobertura com regex manual.

### BUILD (40 min)

**Passo 1 — Instalar dependencias:**

```bash
pip install drain3 scikit-learn pandas
```

**Passo 2 — Configurar e executar Drain3:**

```python
# drain3_parse.py
from drain3 import TemplateMiner
from drain3.template_miner_config import TemplateMinerConfig

config = TemplateMinerConfig()
config.drain_sim_th = 0.4         # threshold de similaridade
config.drain_depth = 4             # profundidade da arvore de parse
config.drain_max_children = 100    # max filhos por no
config.drain_max_clusters = 1000   # max clusters

miner = TemplateMiner(config=config)

# Processar cada linha
templates_count = {}
total = 0

with open("app_logs.txt") as f:
    for line in f:
        line = line.strip()
        if not line:
            continue
        total += 1
        result = miner.add_log_message(line)
        cluster_id = result["cluster_id"]
        templates_count[cluster_id] = templates_count.get(cluster_id, 0) + 1

print(f"Total de linhas processadas: {total}")
print(f"Templates unicos encontrados: {len(templates_count)}")
print(f"\nTop 10 templates por frequencia:\n")

sorted_clusters = miner.drain.clusters
sorted_clusters.sort(key=lambda c: c.size, reverse=True)

for cluster in sorted_clusters[:10]:
    print(f"  ID={cluster.cluster_id} | Count={cluster.size}")
    print(f"  Template: {cluster.get_template()}")
    print()
```

```bash
python3 drain3_parse.py
```

**Passo 3 — Extrair templates de erro:**

```python
# drain3_errors.py
from drain3 import TemplateMiner
from drain3.template_miner_config import TemplateMinerConfig

config = TemplateMinerConfig()
config.drain_sim_th = 0.4
config.drain_depth = 4

miner = TemplateMiner(config=config)

error_clusters = {}
all_clusters = {}

with open("app_logs.txt") as f:
    for line in f:
        line = line.strip()
        if not line:
            continue
        result = miner.add_log_message(line)
        cid = result["cluster_id"]
        all_clusters[cid] = all_clusters.get(cid, 0) + 1

        if "ERROR" in line:
            error_clusters[cid] = error_clusters.get(cid, 0) + 1

print("Templates que contem ERROR:\n")
sorted_err = sorted(error_clusters.items(), key=lambda x: -x[1])

for cid, count in sorted_err[:10]:
    cluster = miner.drain.id_to_cluster.get(cid)
    if cluster:
        total_cluster = all_clusters.get(cid, 0)
        error_rate = count / total_cluster * 100 if total_cluster > 0 else 0
        print(f"  ID={cid} | Erros={count} | Total={total_cluster} | Error Rate={error_rate:.1f}%")
        print(f"  Template: {cluster.get_template()}")
        print()
```

```bash
python3 drain3_errors.py
```

**Passo 4 — Comparar cobertura Drain3 vs. regex:**

Drain3 processa 100% das linhas (incluindo as com formato inesperado), enquanto regex so processa linhas que casam com o padrao fixo.

### BREAK (20 min)

Misture logs de versoes diferentes do mesmo servico:

```python
# break_drain3.py
import random
import datetime

# Versao antiga do servico: formato diferente
linhas_v1 = []
base = datetime.datetime(2025, 3, 20, 12, 0, 0)

for i in range(500):
    ts = base + datetime.timedelta(seconds=random.randint(0, 3600))
    # Formato antigo: sem colchetes no pod, nivel no final
    linhas_v1.append(f'{ts.strftime("%b %d %H:%M:%S")} app-old-{random.randint(1,9)} /api/legacy - Request failed with status 503 ERROR')

# Versao nova: logs em JSON
linhas_v2 = []
for i in range(500):
    ts = base + datetime.timedelta(seconds=random.randint(0, 3600))
    import json
    linhas_v2.append(json.dumps({
        "ts": ts.isoformat(),
        "level": random.choice(["ERROR", "WARN"]),
        "pod": f"app-new-{random.randint(1,9)}",
        "endpoint": "/api/v2/users",
        "msg": "Circuit breaker open for downstream service",
        "latency_ms": random.randint(5000, 30000)
    }))

with open("app_logs.txt", "a") as f:
    for line in linhas_v1 + linhas_v2:
        f.write(line + "\n")

print(f"Adicionadas {len(linhas_v1) + len(linhas_v2)} linhas de versoes diferentes")
```

```bash
python3 break_drain3.py
python3 drain3_parse.py
```

**Observe:** Drain3 cria novos templates para os novos formatos sem precisar de regex adicional.

### EXPLAIN (5 min)

Responda sem abrir docs:
- Por que Drain3 e superior a regex para ambientes com pods efemeros (K8s)?
- Como o threshold de similaridade (`sim_th`) afeta a granularidade dos templates?
- Qual o risco de `sim_th` muito alto vs. muito baixo?

---

## 5. Lab Dia 3 — TF-IDF e Clustering de Logs

### Objetivo

Vetorizar templates de log com TF-IDF e agrupar incidentes similares automaticamente com K-Means.

### BUILD (40 min)

**Passo 1 — Extrair templates e vetorizar:**

```python
# tfidf_clustering.py
from drain3 import TemplateMiner
from drain3.template_miner_config import TemplateMinerConfig
from sklearn.feature_extraction.text import TfidfVectorizer
from sklearn.cluster import KMeans
from sklearn.metrics import silhouette_score
import numpy as np

# Fase 1: Extrair templates com Drain3
config = TemplateMinerConfig()
config.drain_sim_th = 0.4
config.drain_depth = 4
miner = TemplateMiner(config=config)

log_lines = []
with open("app_logs.txt") as f:
    for line in f:
        line = line.strip()
        if line:
            miner.add_log_message(line)
            log_lines.append(line)

# Coletar templates unicos
templates = []
template_ids = []
for cluster in miner.drain.clusters:
    templates.append(cluster.get_template())
    template_ids.append(cluster.cluster_id)

print(f"Templates extraidos: {len(templates)}")

# Fase 2: Vetorizar com TF-IDF
vectorizer = TfidfVectorizer(
    max_features=500,
    stop_words=None,       # manter tokens tecnicos
    token_pattern=r'(?u)\b\w[\w./:-]+\b',  # captura IPs, paths, etc
    ngram_range=(1, 2)     # unigrams e bigrams
)

tfidf_matrix = vectorizer.fit_transform(templates)
print(f"Shape da matriz TF-IDF: {tfidf_matrix.shape}")
print(f"Features (top 20): {vectorizer.get_feature_names_out()[:20]}")

# Fase 3: Clustering com K-Means
# Testar diferentes valores de K
best_k = 2
best_score = -1

for k in range(2, min(len(templates), 10)):
    kmeans = KMeans(n_clusters=k, random_state=42, n_init=10)
    labels = kmeans.fit_predict(tfidf_matrix)
    if len(set(labels)) > 1:
        score = silhouette_score(tfidf_matrix, labels)
        print(f"  K={k} | Silhouette={score:.3f}")
        if score > best_score:
            best_score = score
            best_k = k

print(f"\nMelhor K: {best_k} (Silhouette: {best_score:.3f})")

# Fase 4: Resultado final
kmeans = KMeans(n_clusters=best_k, random_state=42, n_init=10)
labels = kmeans.fit_predict(tfidf_matrix)

for cluster_label in range(best_k):
    print(f"\n--- Cluster {cluster_label} ---")
    indices = [i for i, l in enumerate(labels) if l == cluster_label]
    for idx in indices[:5]:  # top 5 por cluster
        cluster_obj = miner.drain.id_to_cluster.get(template_ids[idx])
        if cluster_obj:
            print(f"  [{cluster_obj.size} ocorrencias] {templates[idx][:120]}")
```

```bash
python3 tfidf_clustering.py
```

**Passo 2 — Visualizar clusters (opcional mas util):**

```python
# visualizar_clusters.py
from drain3 import TemplateMiner
from drain3.template_miner_config import TemplateMinerConfig
from sklearn.feature_extraction.text import TfidfVectorizer
from sklearn.cluster import KMeans
from sklearn.decomposition import PCA
import matplotlib
matplotlib.use('Agg')  # para ambientes sem display
import matplotlib.pyplot as plt

config = TemplateMinerConfig()
config.drain_sim_th = 0.4
config.drain_depth = 4
miner = TemplateMiner(config=config)

with open("app_logs.txt") as f:
    for line in f:
        line = line.strip()
        if line:
            miner.add_log_message(line)

templates = [c.get_template() for c in miner.drain.clusters]
sizes = [c.size for c in miner.drain.clusters]

vectorizer = TfidfVectorizer(max_features=500, token_pattern=r'(?u)\b\w[\w./:-]+\b')
tfidf_matrix = vectorizer.fit_transform(templates)

kmeans = KMeans(n_clusters=4, random_state=42, n_init=10)
labels = kmeans.fit_predict(tfidf_matrix)

# Reduzir para 2D com PCA
pca = PCA(n_components=2)
coords = pca.fit_transform(tfidf_matrix.toarray())

plt.figure(figsize=(12, 8))
scatter = plt.scatter(coords[:, 0], coords[:, 1],
                      c=labels, cmap='viridis',
                      s=[min(s, 500) for s in sizes],
                      alpha=0.6)
plt.colorbar(scatter, label='Cluster')
plt.title('Clusters de Templates de Log (TF-IDF + K-Means)')
plt.xlabel('PCA Componente 1')
plt.ylabel('PCA Componente 2')
plt.savefig('log_clusters.png', dpi=150, bbox_inches='tight')
print("Grafico salvo em log_clusters.png")
```

```bash
python3 visualizar_clusters.py
```

### BREAK (20 min)

Insira logs de um servico completamente novo que o sistema nunca viu:

```python
# break_clustering.py
import datetime
import random

linhas_novas = []
base = datetime.datetime(2025, 3, 20, 14, 0, 0)

mensagens_novas = [
    "gRPC call to inventory-service failed: UNAVAILABLE",
    "Redis connection pool exhausted, 0 connections available",
    "Kafka consumer lag exceeded threshold: 50000 messages",
    "TLS handshake failed: certificate expired",
    "DNS resolution failed for payment-gateway.internal",
]

for i in range(200):
    ts = base + datetime.timedelta(seconds=random.randint(0, 3600))
    msg = random.choice(mensagens_novas)
    pod = f"new-svc-{random.randint(1,3)}-{random.randint(1000,9999)}"
    linhas_novas.append(f"{ts.isoformat()} ERROR [{pod}] /api/v3/inventory - {msg}")

with open("app_logs.txt", "a") as f:
    for line in linhas_novas:
        f.write(line + "\n")

print(f"Adicionadas {len(linhas_novas)} linhas de servico novo")
```

```bash
python3 break_clustering.py
python3 tfidf_clustering.py
```

**Perguntas para investigar:**
- Os novos logs caem em clusters existentes ou criam clusters novos?
- O silhouette score melhorou ou piorou?
- Como voce detectaria automaticamente que um novo tipo de erro apareceu?

### EXPLAIN (5 min)

Responda sem abrir docs:
- O que TF-IDF mede e por que funciona para logs?
- Qual a diferenca entre TF (frequencia do termo) e IDF (frequencia inversa do documento)?
- Por que silhouette score e melhor que "olhar o grafico" para avaliar clustering?

---

## 6. Lab Dia 4 — LogQL Avancado e Deteccao de Gap

### Objetivo

Escrever queries LogQL avancadas no Loki e implementar deteccao de ausencia de logs (log gap).

### BUILD (40 min)

**Passo 1 — Subir stack Loki + Grafana (se ainda nao tem):**

```yaml
# docker-compose-loki.yml
version: "3.8"

services:
  loki:
    image: grafana/loki:2.9.4
    ports:
      - "3100:3100"
    command: -config.file=/etc/loki/local-config.yaml
    volumes:
      - loki-data:/loki

  promtail:
    image: grafana/promtail:2.9.4
    volumes:
      - ./promtail-config.yml:/etc/promtail/config.yml
      - ./app_logs.txt:/var/log/app/app_logs.txt:ro
    command: -config.file=/etc/promtail/config.yml
    depends_on:
      - loki

  grafana:
    image: grafana/grafana:10.3.1
    ports:
      - "3000:3000"
    environment:
      - GF_SECURITY_ADMIN_PASSWORD=admin
    depends_on:
      - loki

volumes:
  loki-data:
```

```yaml
# promtail-config.yml
server:
  http_listen_port: 9080
  grpc_listen_port: 0

positions:
  filename: /tmp/positions.yaml

clients:
  - url: http://loki:3100/loki/api/v1/push

scrape_configs:
  - job_name: app
    static_configs:
      - targets:
          - localhost
        labels:
          job: app
          __path__: /var/log/app/app_logs.txt
    pipeline_stages:
      - regex:
          expression: '(?P<timestamp>\S+)\s+(?P<level>\w+)\s+\[(?P<pod>[^\]]+)\]\s+(?P<endpoint>\S+)\s+-\s+(?P<message>.*)'
      - labels:
          level:
          pod:
          endpoint:
      - timestamp:
          source: timestamp
          format: '2006-01-02T15:04:05'
```

```bash
docker compose -f docker-compose-loki.yml up -d
```

**Passo 2 — Queries LogQL avancadas:**

Acesse Grafana em `http://localhost:3000` (admin/admin) e configure Loki como data source (`http://loki:3100`).

```logql
# 1. Taxa de erro por endpoint nos ultimos 15 min
sum by (endpoint) (
  rate({job="app"} |= "ERROR" [15m])
)

# 2. Top 5 pods com mais erros
topk(5,
  sum by (pod) (
    count_over_time({job="app"} |= "ERROR" [1h])
  )
)

# 3. Latencia extraida dos logs (pattern matching)
{job="app"} | pattern `<_> <_> [<_>] <_> - Request processed in <latency>ms`
  | latency > 5000

# 4. Erros agrupados por tipo de mensagem
sum by (message) (
  count_over_time(
    {job="app"} |= "ERROR" | regexp `(?P<message>Connection refused|Timeout|NullPointer|OutOfMemory|Permission denied)` [1h]
  )
)

# 5. Ratio de erros vs. total por endpoint
sum by (endpoint) (rate({job="app"} |= "ERROR" [5m]))
/
sum by (endpoint) (rate({job="app"} [5m]))
```

**Passo 3 — Deteccao de log gap (silencio como sinal):**

```python
# log_gap_detector.py
"""
Detecta quando um servico/endpoint para de emitir logs.
O silencio e tao importante quanto o erro.
"""
import requests
import time
from datetime import datetime, timedelta
from collections import defaultdict

LOKI_URL = "http://localhost:3100"

def query_loki(query, start, end):
    """Executa query no Loki via API."""
    params = {
        "query": query,
        "start": int(start.timestamp() * 1e9),
        "end": int(end.timestamp() * 1e9),
        "limit": 5000,
    }
    resp = requests.get(f"{LOKI_URL}/loki/api/v1/query_range", params=params)
    return resp.json()

def detectar_gaps(janela_minutos=5, threshold_silencio_minutos=10):
    """
    Divide o tempo em janelas e verifica se algum endpoint
    ficou sem logs por mais de threshold_silencio_minutos.
    """
    end = datetime.utcnow()
    start = end - timedelta(hours=1)

    # Buscar contagem de logs por endpoint em janelas
    query = 'sum by (endpoint) (count_over_time({job="app"} [5m]))'
    result = query_loki(query, start, end)

    if result.get("status") != "success":
        print(f"Erro na query: {result}")
        return

    gaps_detectados = []

    for stream in result.get("data", {}).get("result", []):
        endpoint = stream["metric"].get("endpoint", "unknown")
        values = stream["values"]

        # Verificar janelas sem dados
        for i in range(1, len(values)):
            ts_prev = float(values[i-1][0])
            ts_curr = float(values[i][0])
            gap_seconds = ts_curr - ts_prev

            if gap_seconds > threshold_silencio_minutos * 60:
                gaps_detectados.append({
                    "endpoint": endpoint,
                    "gap_inicio": datetime.fromtimestamp(ts_prev).isoformat(),
                    "gap_fim": datetime.fromtimestamp(ts_curr).isoformat(),
                    "duracao_minutos": gap_seconds / 60,
                })

    if gaps_detectados:
        print(f"ALERTA: {len(gaps_detectados)} gaps detectados!\n")
        for gap in gaps_detectados:
            print(f"  Endpoint: {gap['endpoint']}")
            print(f"  De: {gap['gap_inicio']} ate {gap['gap_fim']}")
            print(f"  Duracao: {gap['duracao_minutos']:.1f} min")
            print()
    else:
        print("Nenhum gap detectado na ultima hora.")

if __name__ == "__main__":
    detectar_gaps()
```

```bash
python3 log_gap_detector.py
```

**Passo 4 — Simular servico que para de logar:**

```python
# simular_gap.py
"""
Simula um servico que emite logs normalmente e depois para.
Use para testar o detector de gaps.
"""
import datetime
import random

with open("app_logs_gap.txt", "w") as f:
    base = datetime.datetime(2025, 3, 20, 10, 0, 0)

    # 2 horas de logs normais (1 log a cada 2 segundos)
    for i in range(3600):
        ts = base + datetime.timedelta(seconds=i*2)
        f.write(f"{ts.isoformat()} INFO [payment-svc-abc-1234] /api/payments - Request processed in {random.randint(50,200)}ms\n")

    # 30 minutos de SILENCIO (nenhum log)

    # Depois volta com erros
    base_retorno = base + datetime.timedelta(hours=2, minutes=30)
    for i in range(100):
        ts = base_retorno + datetime.timedelta(seconds=i*2)
        f.write(f"{ts.isoformat()} ERROR [payment-svc-abc-1234] /api/payments - Connection refused to database pool\n")

print("Arquivo app_logs_gap.txt gerado com gap de 30 min")
```

```bash
python3 simular_gap.py
```

### BREAK (20 min)

Simule um cenario onde o servico emite logs, mas so `DEBUG` (nenhum `INFO` ou `ERROR`):

```bash
# Modifique o promtail para filtrar apenas ERROR/WARN/INFO
# Se so chega DEBUG, o sistema "acha" que parou de logar
# Questao: log gap real ou log gap aparente?
```

**Questao critica:** Como distinguir entre "servico caiu" e "servico mudou o nivel de log"?

### EXPLAIN (5 min)

Responda sem abrir docs:
- Quando o silencio e mais perigoso que o erro?
- Cite 3 cenarios reais onde log gap indica problema grave.
- Como voce implementaria alerta de log gap sem gerar falso positivo em deploys planejados?

---

## 7. Lab Dia 5 — Pipeline Completo de Log Intelligence

### Objetivo

Integrar todos os componentes em um pipeline unico: ingestao, parsing adaptativo, clustering, deteccao de gap e alerta.

### BUILD (40 min)

**Passo 1 — Pipeline completo em Python:**

```python
# log_intelligence_pipeline.py
"""
Pipeline completo de Log Intelligence:
1. Ingestao de logs brutos
2. Parsing adaptativo com Drain3
3. Vetorizacao com TF-IDF
4. Clustering com K-Means
5. Deteccao de gaps
6. Geracao de alertas
"""
import sys
import json
from datetime import datetime, timedelta
from collections import defaultdict

from drain3 import TemplateMiner
from drain3.template_miner_config import TemplateMinerConfig
from sklearn.feature_extraction.text import TfidfVectorizer
from sklearn.cluster import KMeans
from sklearn.metrics import silhouette_score

# ============================================================
# FASE 1: Configuracao
# ============================================================

config = TemplateMinerConfig()
config.drain_sim_th = 0.4
config.drain_depth = 4
config.drain_max_children = 100

miner = TemplateMiner(config=config)

# ============================================================
# FASE 2: Ingestao e Parsing
# ============================================================

print("=" * 60)
print("FASE 1: Ingestao e Parsing Adaptativo")
print("=" * 60)

log_file = sys.argv[1] if len(sys.argv) > 1 else "app_logs.txt"

lines_by_template = defaultdict(list)
error_lines = []
timestamps = []
total_lines = 0
parse_errors = 0

with open(log_file) as f:
    for line in f:
        line = line.strip()
        if not line:
            continue
        total_lines += 1

        result = miner.add_log_message(line)
        cid = result["cluster_id"]
        lines_by_template[cid].append(line)

        if "ERROR" in line.upper():
            error_lines.append(line)

        # Extrair timestamp (best effort)
        try:
            ts_str = line[:19]
            ts = datetime.fromisoformat(ts_str)
            timestamps.append(ts)
        except (ValueError, IndexError):
            parse_errors += 1

print(f"Linhas processadas: {total_lines}")
print(f"Templates unicos: {len(miner.drain.clusters)}")
print(f"Linhas com erro: {len(error_lines)}")
print(f"Erros de parse de timestamp: {parse_errors}")

# ============================================================
# FASE 3: Vetorizacao e Clustering
# ============================================================

print(f"\n{'=' * 60}")
print("FASE 2: Vetorizacao TF-IDF e Clustering")
print("=" * 60)

templates = []
template_sizes = []
template_ids = []

for cluster in miner.drain.clusters:
    templates.append(cluster.get_template())
    template_sizes.append(cluster.size)
    template_ids.append(cluster.cluster_id)

if len(templates) < 3:
    print("Poucos templates para clustering. Pulando.")
else:
    vectorizer = TfidfVectorizer(
        max_features=500,
        token_pattern=r'(?u)\b\w[\w./:-]+\b',
        ngram_range=(1, 2)
    )
    tfidf_matrix = vectorizer.fit_transform(templates)

    best_k = 2
    best_score = -1
    for k in range(2, min(len(templates), 8)):
        km = KMeans(n_clusters=k, random_state=42, n_init=10)
        labels = km.fit_predict(tfidf_matrix)
        if len(set(labels)) > 1:
            score = silhouette_score(tfidf_matrix, labels)
            if score > best_score:
                best_score = score
                best_k = k

    kmeans = KMeans(n_clusters=best_k, random_state=42, n_init=10)
    cluster_labels = kmeans.fit_predict(tfidf_matrix)

    print(f"Clusters otimos: {best_k} (Silhouette: {best_score:.3f})")

    for cl in range(best_k):
        indices = [i for i, l in enumerate(cluster_labels) if l == cl]
        total_size = sum(template_sizes[i] for i in indices)
        print(f"\n  Cluster {cl} ({total_size} logs, {len(indices)} templates):")
        # Top 3 templates por tamanho
        sorted_idx = sorted(indices, key=lambda i: -template_sizes[i])
        for idx in sorted_idx[:3]:
            print(f"    [{template_sizes[idx]}x] {templates[idx][:100]}")

# ============================================================
# FASE 4: Deteccao de Gaps
# ============================================================

print(f"\n{'=' * 60}")
print("FASE 3: Deteccao de Log Gaps")
print("=" * 60)

if timestamps:
    timestamps.sort()
    THRESHOLD_GAP = timedelta(minutes=10)
    gaps = []

    for i in range(1, len(timestamps)):
        delta = timestamps[i] - timestamps[i-1]
        if delta > THRESHOLD_GAP:
            gaps.append({
                "inicio": timestamps[i-1],
                "fim": timestamps[i],
                "duracao": delta,
            })

    if gaps:
        print(f"ALERTA: {len(gaps)} gaps detectados (> {THRESHOLD_GAP}):\n")
        for gap in gaps:
            print(f"  De {gap['inicio']} ate {gap['fim']} ({gap['duracao']})")
    else:
        print(f"Nenhum gap > {THRESHOLD_GAP} detectado.")
else:
    print("Sem timestamps validos para analise de gaps.")

# ============================================================
# FASE 5: Relatorio de Alertas
# ============================================================

print(f"\n{'=' * 60}")
print("FASE 4: Alertas Gerados")
print("=" * 60)

alertas = []

# Alerta 1: Taxa de erro alta
error_rate = len(error_lines) / total_lines * 100 if total_lines > 0 else 0
if error_rate > 10:
    alertas.append(f"CRITICAL: Taxa de erro = {error_rate:.1f}% (threshold: 10%)")
elif error_rate > 5:
    alertas.append(f"WARNING: Taxa de erro = {error_rate:.1f}% (threshold: 5%)")

# Alerta 2: Templates novos (possivel novo tipo de erro)
new_threshold = total_lines * 0.01  # templates com < 1% dos logs
novos = [t for t, s in zip(templates, template_sizes) if s < new_threshold and "ERROR" in t.upper()]
if novos:
    alertas.append(f"WARNING: {len(novos)} templates de erro raros detectados (possivel novo tipo de falha)")

# Alerta 3: Gaps
if timestamps and gaps:
    alertas.append(f"CRITICAL: {len(gaps)} gaps de log detectados")

if alertas:
    for a in alertas:
        print(f"  [{datetime.now().isoformat()}] {a}")
else:
    print("  Nenhum alerta gerado.")

print(f"\n{'=' * 60}")
print("Pipeline concluido.")
print("=" * 60)
```

```bash
python3 log_intelligence_pipeline.py app_logs.txt
```

**Passo 2 — Testar com dump desconhecido:**

Gere um dump completamente novo e meça o tempo ate identificar os padroes:

```python
# gerar_dump_desconhecido.py
import random
import datetime

servicos = {
    "auth-service": [
        "JWT token expired for user {}",
        "LDAP connection timeout after {}ms",
        "Rate limit exceeded for IP {}",
        "Invalid credentials for user {}",
        "Session {} not found in Redis",
    ],
    "order-service": [
        "Inventory check failed for SKU {}",
        "Payment gateway returned HTTP {}",
        "Order {} stuck in PENDING state for {}min",
        "Database deadlock detected on orders table",
        "Message queue full, dropping order events",
    ],
    "notification-service": [
        "SMTP connection refused: {}",
        "Template rendering failed: missing variable {}",
        "Push notification delivery failed: device {} unregistered",
        "Email bounce rate exceeded {}%",
        "SMS provider returned error code {}",
    ],
}

logs = []
base = datetime.datetime(2025, 3, 21, 0, 0, 0)

for i in range(15000):
    ts = base + datetime.timedelta(seconds=random.randint(0, 86400))
    svc = random.choice(list(servicos.keys()))
    level = random.choices(["INFO", "WARN", "ERROR"], weights=[50, 25, 25])[0]
    pod = f"{svc}-{random.choice('abcdef')}{random.randint(10,99)}-{random.randint(1000,9999)}"

    if level == "ERROR":
        template = random.choice(servicos[svc])
        fill_vals = [random.randint(1, 99999) for _ in range(template.count("{}"))]
        msg = template.format(*fill_vals)
    else:
        msg = f"Request processed successfully in {random.randint(10, 500)}ms"

    logs.append(f"{ts.isoformat()} {level} [{pod}] /{svc}/api - {msg}")

logs.sort()

with open("dump_desconhecido.txt", "w") as f:
    for line in logs:
        f.write(line + "\n")

print(f"Dump desconhecido: {len(logs)} linhas em dump_desconhecido.txt")
```

```bash
python3 gerar_dump_desconhecido.py

# Cronometre: consegue identificar os padroes dominantes em < 15 min?
time python3 log_intelligence_pipeline.py dump_desconhecido.txt
```

### BREAK (20 min)

Receba o dump desconhecido e tente identificar:
1. Quais servicos tem mais erros?
2. Quais tipos de erro sao dominantes?
3. Ha algum gap de logs?
4. Ha algum padrao temporal (horarios com mais erros)?

**Meta:** responder as 4 perguntas em < 15 min usando apenas o pipeline.

### EXPLAIN (5 min)

Responda sem abrir docs:
- Desenhe o pipeline completo de log intelligence (caixas e setas).
- Onde cada componente pode falhar?
- Como voce evoluiria este pipeline para producao real?

---

## Checkpoint de Validacao — Semana 06

- [ ] Padroes de erro em dump desconhecido identificados em < 15 min
- [ ] Deteccao automatica de servico que parou de emitir logs
- [ ] Pipeline completo funcional: ingestao, parsing, clustering, gap, alerta
- [ ] Explicacao Feynman sem gaps sobre Drain3, TF-IDF e log gap detection
- [ ] Comparacao documentada: regex vs. Drain3 (cobertura, manutencao, adaptabilidade)
