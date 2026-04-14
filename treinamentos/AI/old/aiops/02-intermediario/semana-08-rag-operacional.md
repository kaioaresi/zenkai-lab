# Semana 8 — RAG Operacional

> **Objetivo mensuravel:** Mini assistente operacional com RAG funcional. Relatorio comparando Simple RAG, Corrective RAG e Adaptive RAG para caso operacional. Rubrica de avaliacao de respostas documentada.

---

## Indice

1. [Leitura Pre-Lab](#1-leitura-pre-lab)
2. [Conceitos Fundamentais](#2-conceitos-fundamentais)
3. [Lab Dia 1 — ChromaDB e RAG Simples](#3-lab-dia-1--chromadb-e-rag-simples)
4. [Lab Dia 2 — Estrategias de Chunking](#4-lab-dia-2--estrategias-de-chunking)
5. [Lab Dia 3 — Corrective RAG](#5-lab-dia-3--corrective-rag)
6. [Lab Dia 4 — Adaptive RAG](#6-lab-dia-4--adaptive-rag)
7. [Lab Dia 5 — Avaliacao de Qualidade e Pipeline Completo](#7-lab-dia-5--avaliacao-de-qualidade-e-pipeline-completo)
8. [Checkpoint de Validacao](#8-checkpoint-de-validacao)

---

## 1. Leitura Pre-Lab

| PDF | Secao | Ideias a extrair |
|-----|-------|-----------------|
| `foundation-of-large-language-models.pdf` | Cap. 3, secoes 3.2.3-3.2.5 (p.124-134) | (1) Self-refinement (2) RAG e uso de ferramentas |
| `ai-engineering-system-design-patterns-for-applied-ai.pdf` | RAG (p.105-143) | (1) Workflow RAG (2) Chunking (3) RAG vs. Agentic RAG |
| `ai-engineering-system-design-patterns-for-applied-ai.pdf` | Context Engineering (p.146-171) | (1) Contexto estatico vs. dinamico (2) Pipeline de contexto |
| `hands-on-rag-for-production.pdf` | Cap. 1, Cap. 4 | (1) Stack RAG (2) Deploy para producao |
| `7-agentic-rag-system-architectures.pdf` | Arquiteturas 1-6 | (1) Routing (2) Adaptive RAG (3) Corrective RAG |

**Docs oficiais (consultar durante labs):**
- [ChromaDB](https://docs.trychroma.com/)
- [LangChain RAG](https://python.langchain.com/docs/tutorials/rag/)

---

## 2. Conceitos Fundamentais

### O que e RAG e por que importa para operacoes

RAG (Retrieval-Augmented Generation) combina busca em documentos com geracao de texto por LLM. Para operacoes:

```
Alerta recebido
  -> Buscar runbooks relevantes (Retrieval)
  -> Montar contexto com runbook + dados do incidente (Augmentation)
  -> Gerar diagnostico/recomendacao (Generation)
```

Sem RAG, o LLM inventa (alucina) procedimentos. Com RAG, o LLM baseia respostas em documentacao real.

### Tres arquiteturas de RAG

| Arquitetura | Como funciona | Quando usar |
|-------------|---------------|-------------|
| **Simple RAG** | Query -> busca vetorial -> top-K docs -> LLM | Runbooks bem escritos, queries claras |
| **Corrective RAG** | Simple RAG + verificacao de relevancia dos docs recuperados | Documentacao ruidosa, muitos docs desatualizados |
| **Adaptive RAG** | Roteamento de query para estrategia de busca diferente | Multiplos tipos de incidente com fontes diferentes |

### Context Engineering para operacoes

O contexto enviado ao LLM deve conter:

1. **Contexto estatico:** runbooks, playbooks, arquitetura
2. **Contexto dinamico:** metricas atuais, logs recentes, alertas ativos
3. **Contexto historico:** incidentes similares anteriores, post-mortems

---

## 3. Lab Dia 1 — ChromaDB e RAG Simples

### Objetivo

Montar RAG simples com ChromaDB sobre runbooks operacionais e post-mortems.

### BUILD (40 min)

**Passo 1 — Instalar dependencias:**

```bash
pip install chromadb sentence-transformers anthropic
```

**Passo 2 — Criar runbooks de exemplo:**

```python
# criar_runbooks.py
"""
Cria runbooks operacionais sinteticos para indexacao.
"""
import json
import os

os.makedirs("runbooks", exist_ok=True)

runbooks = {
    "runbook-database-slow-queries.md": """# Runbook: Database Slow Queries

## Sintomas
- Alertas de query_duration_ms > 5000ms
- Timeout em servicos downstream (payment, inventory, auth)
- Grafana dashboard mostra p99 latency spike

## Diagnostico
1. Verificar conexoes ativas: `SELECT count(*) FROM pg_stat_activity;`
2. Identificar queries lentas: `SELECT * FROM pg_stat_statements ORDER BY mean_exec_time DESC LIMIT 10;`
3. Verificar locks: `SELECT * FROM pg_locks WHERE NOT granted;`
4. Verificar disk I/O: `iostat -x 1 5`
5. Verificar vacuum: `SELECT relname, last_vacuum, last_autovacuum FROM pg_stat_user_tables;`

## Remediacao
1. Se locks: `SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE state = 'idle in transaction' AND query_start < now() - interval '5 minutes';`
2. Se vacuum atrasado: `VACUUM ANALYZE <table>;`
3. Se queries novas lentas: verificar deploy recente e rollback se necessario
4. Se I/O saturado: verificar noisy neighbor, considerar scaling vertical

## Escalacao
- Se nao resolver em 15 min: escalar para DBA on-call
- Se afetar > 3 servicos: declarar incidente P1
""",

    "runbook-oomkill.md": """# Runbook: OOMKill em Kubernetes

## Sintomas
- Pod reiniciando com status OOMKilled
- kube_pod_container_status_last_terminated_reason="OOMKilled"
- Containers com memory usage proximo ao limit

## Diagnostico
1. Verificar pod: `kubectl describe pod <pod> -n <namespace>`
2. Verificar limites: `kubectl get pod <pod> -o jsonpath='{.spec.containers[*].resources}'`
3. Verificar historico: `kubectl get events --field-selector reason=OOMKilling -n <namespace>`
4. Verificar metricas: `container_memory_working_set_bytes / container_spec_memory_limit_bytes`

## Remediacao
1. Aumentar memory limit (curto prazo): editar deployment resources.limits.memory
2. Investigar memory leak (longo prazo): profile com pprof ou equivalente
3. Verificar se JVM/runtime nao esta configurado para respeitar cgroup limits
4. Adicionar `-XX:MaxRAMPercentage=75` para Java

## Escalacao
- Se multiplos pods OOMKill: verificar node memory pressure
- Se apos aumentar limit continua: provavel memory leak, escalar para dev team
""",

    "runbook-crashloopbackoff.md": """# Runbook: CrashLoopBackOff em Kubernetes

## Sintomas
- Pod em estado CrashLoopBackOff
- Restarts crescentes com backoff exponencial
- Logs do container mostram erro na inicializacao

## Diagnostico
1. Ver logs: `kubectl logs <pod> -n <namespace> --previous`
2. Ver eventos: `kubectl describe pod <pod> -n <namespace>`
3. Verificar config: `kubectl get configmap -n <namespace>`
4. Verificar secrets: `kubectl get secret -n <namespace>`
5. Verificar imagem: a tag da imagem mudou recentemente?

## Remediacao
1. Se config errada: corrigir configmap/secret e restartar
2. Se imagem quebrada: rollback deployment `kubectl rollout undo deployment/<name>`
3. Se dependencia faltando: verificar se servicos upstream estao disponiveis
4. Se permissao: verificar RBAC e service account

## Escalacao
- Se apos rollback continua: escalar para dev team com logs completos
""",

    "runbook-high-latency.md": """# Runbook: High Latency em API

## Sintomas
- p99 latency > SLO threshold
- Usuarios reportando lentidao
- Alertas de SLO burn rate

## Diagnostico
1. Verificar traces: buscar spans com duracao > threshold
2. Identificar servico lento: trace waterfall mostra onde o tempo e gasto
3. Verificar saturacao: CPU, memoria, connections, threads
4. Verificar dependencias externas: database, cache, APIs terceiros
5. Verificar deploy recente: `kubectl rollout history deployment/<name>`

## Remediacao
1. Se saturacao de CPU: scale up HPA ou ajustar requests/limits
2. Se database lento: ver runbook-database-slow-queries
3. Se cache miss alto: verificar redis eviction policy
4. Se API externa lenta: ativar circuit breaker, retornar degraded response

## Escalacao
- Se SLO violado por > 30 min: declarar incidente
- Se afeta checkout/pagamento: P1 imediato
""",

    "postmortem-2025-02-15.md": """# Post-Mortem: Outage de 45 min em 2025-02-15

## Resumo
Outage de 45 minutos no servico de pagamentos causado por query lenta apos migration de schema.

## Timeline
- 14:00 - Migration de schema executada (adicionou coluna com index)
- 14:15 - Primeiros alertas de latency no payment-service
- 14:20 - Cascata: order-service e api-gateway com timeouts
- 14:30 - Incidente declarado P1
- 14:35 - RCA identificado: index creation travou tabela
- 14:40 - Rollback da migration
- 14:45 - Servicos recuperados

## Causa Raiz
A migration criou index em tabela de 50M rows sem CONCURRENTLY, travando writes durante a criacao.

## Acoes
1. Todas as migrations devem usar CREATE INDEX CONCURRENTLY
2. Migrations em tabelas > 1M rows requerem aprovacao do DBA
3. Runbook atualizado com verificacao pre-migration
""",
}

for filename, content in runbooks.items():
    with open(f"runbooks/{filename}", "w") as f:
        f.write(content)

print(f"Criados {len(runbooks)} runbooks em runbooks/")
```

```bash
python3 criar_runbooks.py
```

**Passo 3 — Indexar runbooks no ChromaDB:**

```python
# indexar_runbooks.py
"""
Indexa runbooks no ChromaDB com embeddings locais.
"""
import chromadb
from chromadb.utils import embedding_functions
import os
import hashlib

# Usar embedding local (sem API key necessaria)
ef = embedding_functions.SentenceTransformerEmbeddingFunction(
    model_name="all-MiniLM-L6-v2"
)

client = chromadb.PersistentClient(path="./chroma_db")

# Deletar collection existente se houver
try:
    client.delete_collection("runbooks")
except:
    pass

collection = client.create_collection(
    name="runbooks",
    embedding_function=ef,
    metadata={"hnsw:space": "cosine"}
)

# Chunking simples por secao (split em ##)
def chunk_by_section(content, filename):
    """Divide documento em chunks por secao markdown."""
    chunks = []
    sections = content.split("\n## ")

    for i, section in enumerate(sections):
        if i == 0:
            # Titulo + intro
            chunk_text = section.strip()
        else:
            chunk_text = "## " + section.strip()

        if len(chunk_text) > 50:  # ignorar chunks muito pequenos
            chunk_id = hashlib.md5(f"{filename}:{i}".encode()).hexdigest()
            chunks.append({
                "id": chunk_id,
                "text": chunk_text,
                "metadata": {
                    "source": filename,
                    "section_index": i,
                    "char_count": len(chunk_text),
                }
            })

    return chunks

# Indexar todos os runbooks
all_chunks = []
runbook_dir = "runbooks"

for filename in os.listdir(runbook_dir):
    if not filename.endswith(".md"):
        continue
    with open(os.path.join(runbook_dir, filename)) as f:
        content = f.read()
    chunks = chunk_by_section(content, filename)
    all_chunks.extend(chunks)
    print(f"  {filename}: {len(chunks)} chunks")

# Adicionar ao ChromaDB
collection.add(
    ids=[c["id"] for c in all_chunks],
    documents=[c["text"] for c in all_chunks],
    metadatas=[c["metadata"] for c in all_chunks],
)

print(f"\nTotal: {len(all_chunks)} chunks indexados no ChromaDB")
print(f"Collection: {collection.count()} documentos")
```

```bash
python3 indexar_runbooks.py
```

**Passo 4 — RAG Simples (busca + resposta):**

```python
# rag_simples.py
"""
RAG simples: busca vetorial no ChromaDB + geracao com LLM.
Se nao tiver API key de LLM, gera resposta baseada apenas nos docs.
"""
import chromadb
from chromadb.utils import embedding_functions
import os

ef = embedding_functions.SentenceTransformerEmbeddingFunction(
    model_name="all-MiniLM-L6-v2"
)

client = chromadb.PersistentClient(path="./chroma_db")
collection = client.get_collection("runbooks", embedding_function=ef)

def buscar_runbooks(query, n_results=3):
    """Busca runbooks relevantes para a query."""
    results = collection.query(
        query_texts=[query],
        n_results=n_results,
    )
    return results

def formatar_contexto(results):
    """Formata resultados da busca para contexto do LLM."""
    contexto = ""
    for i, (doc, meta, dist) in enumerate(zip(
        results["documents"][0],
        results["metadatas"][0],
        results["distances"][0]
    )):
        relevancia = 1 - dist  # cosine distance -> similarity
        contexto += f"\n--- Documento {i+1} (relevancia: {relevancia:.2f}, fonte: {meta['source']}) ---\n"
        contexto += doc + "\n"
    return contexto

def gerar_resposta_sem_llm(query, contexto):
    """
    Gera resposta estruturada baseada nos documentos recuperados.
    Use esta funcao se nao tiver API key de LLM.
    """
    resposta = f"## Resposta para: {query}\n\n"
    resposta += "### Documentos relevantes encontrados:\n\n"
    resposta += contexto
    resposta += "\n### Recomendacao baseada nos runbooks:\n"
    resposta += "Siga os passos de diagnostico e remediacao dos documentos acima em ordem.\n"
    return resposta

def gerar_resposta_com_llm(query, contexto):
    """
    Gera resposta com LLM (requer ANTHROPIC_API_KEY).
    """
    try:
        import anthropic
        client_llm = anthropic.Anthropic()

        prompt = f"""Voce e um engenheiro SRE senior. Baseado EXCLUSIVAMENTE nos runbooks abaixo,
responda a pergunta do operador. Se a informacao nao estiver nos runbooks, diga explicitamente
que nao tem informacao suficiente. NAO invente procedimentos.

RUNBOOKS RECUPERADOS:
{contexto}

PERGUNTA DO OPERADOR:
{query}

Responda com:
1. Diagnostico provavel
2. Passos de remediacao (extraidos dos runbooks)
3. Criterio de escalacao
"""
        response = client_llm.messages.create(
            model="claude-sonnet-4-20250514",
            max_tokens=1024,
            messages=[{"role": "user", "content": prompt}],
        )
        return response.content[0].text
    except Exception as e:
        print(f"LLM nao disponivel ({e}), usando resposta baseada em docs.")
        return gerar_resposta_sem_llm(query, contexto)

# Testar com queries operacionais
queries = [
    "O banco de dados esta muito lento, o que eu faco?",
    "Pod reiniciando com OOMKilled, como resolver?",
    "API com latencia alta no p99, qual o procedimento?",
    "Container em CrashLoopBackOff apos deploy",
]

for query in queries:
    print(f"\n{'=' * 60}")
    print(f"QUERY: {query}")
    print("=" * 60)

    results = buscar_runbooks(query)
    contexto = formatar_contexto(results)
    resposta = gerar_resposta_com_llm(query, contexto)
    print(resposta)
```

```bash
python3 rag_simples.py
```

### BREAK (20 min)

Use chunks muito grandes (documento inteiro como 1 chunk):

```python
# break_big_chunks.py
"""
Reidnexar com chunks gigantes (documento inteiro).
Observar como a qualidade da busca degrada.
"""
import chromadb
from chromadb.utils import embedding_functions
import os

ef = embedding_functions.SentenceTransformerEmbeddingFunction(
    model_name="all-MiniLM-L6-v2"
)

client = chromadb.PersistentClient(path="./chroma_db_big")

try:
    client.delete_collection("runbooks_big")
except:
    pass

collection = client.create_collection(
    name="runbooks_big",
    embedding_function=ef,
    metadata={"hnsw:space": "cosine"}
)

# Indexar documento INTEIRO como 1 chunk
for filename in os.listdir("runbooks"):
    if not filename.endswith(".md"):
        continue
    with open(f"runbooks/{filename}") as f:
        content = f.read()
    collection.add(
        ids=[filename],
        documents=[content],
        metadatas=[{"source": filename}],
    )

# Buscar
results = collection.query(
    query_texts=["pod com OOMKill"],
    n_results=3,
)

print("Resultados com chunks gigantes:")
for i, (doc, dist) in enumerate(zip(results["documents"][0], results["distances"][0])):
    print(f"\n  Doc {i+1} (distance: {dist:.3f}): {doc[:200]}...")
    print(f"  Problema: embedding dilui o significado especifico em texto grande")
```

```bash
python3 break_big_chunks.py
```

### EXPLAIN (5 min)

- Por que chunking importa tanto para a qualidade do RAG?
- Qual o tradeoff entre chunks pequenos e grandes?
- O que acontece se o chunk ideal estiver partido entre dois chunks?

---

## 4. Lab Dia 2 — Estrategias de Chunking

### Objetivo

Comparar 3 estrategias de chunking e medir impacto na qualidade de retrieval.

### BUILD (40 min)

```python
# comparar_chunking.py
"""
Compara 3 estrategias de chunking:
1. Por secao markdown (##)
2. Por tamanho fixo (500 chars) com overlap
3. Por paragrafo semantico
"""
import chromadb
from chromadb.utils import embedding_functions
import os

ef = embedding_functions.SentenceTransformerEmbeddingFunction(
    model_name="all-MiniLM-L6-v2"
)

# Ler todos os runbooks
docs = {}
for filename in os.listdir("runbooks"):
    if filename.endswith(".md"):
        with open(f"runbooks/{filename}") as f:
            docs[filename] = f.read()

# Estrategia 1: Por secao markdown
def chunk_by_section(content, filename):
    chunks = []
    sections = content.split("\n## ")
    for i, section in enumerate(sections):
        text = section.strip() if i == 0 else "## " + section.strip()
        if len(text) > 50:
            chunks.append({"id": f"sec:{filename}:{i}", "text": text, "meta": {"source": filename, "strategy": "section"}})
    return chunks

# Estrategia 2: Tamanho fixo com overlap
def chunk_by_size(content, filename, size=500, overlap=100):
    chunks = []
    for i in range(0, len(content), size - overlap):
        text = content[i:i+size]
        if len(text) > 50:
            chunks.append({"id": f"fix:{filename}:{i}", "text": text, "meta": {"source": filename, "strategy": "fixed_size"}})
    return chunks

# Estrategia 3: Por paragrafo
def chunk_by_paragraph(content, filename):
    chunks = []
    paragraphs = content.split("\n\n")
    for i, para in enumerate(paragraphs):
        text = para.strip()
        if len(text) > 50:
            chunks.append({"id": f"par:{filename}:{i}", "text": text, "meta": {"source": filename, "strategy": "paragraph"}})
    return chunks

# Queries de teste com resposta esperada
test_queries = [
    {"query": "como diagnosticar OOMKill em kubernetes", "expected_source": "runbook-oomkill.md"},
    {"query": "query lenta no banco PostgreSQL", "expected_source": "runbook-database-slow-queries.md"},
    {"query": "pod reiniciando com erro de configuracao", "expected_source": "runbook-crashloopbackoff.md"},
    {"query": "latencia alta no p99 da API", "expected_source": "runbook-high-latency.md"},
    {"query": "migration de schema causou outage", "expected_source": "postmortem-2025-02-15.md"},
]

strategies = {
    "section": chunk_by_section,
    "fixed_size": chunk_by_size,
    "paragraph": chunk_by_paragraph,
}

results_comparison = {}

for strat_name, chunk_fn in strategies.items():
    client = chromadb.Client()
    try:
        client.delete_collection(f"test_{strat_name}")
    except:
        pass

    coll = client.create_collection(f"test_{strat_name}", embedding_function=ef)

    all_chunks = []
    for filename, content in docs.items():
        chunks = chunk_fn(content, filename)
        all_chunks.extend(chunks)

    coll.add(
        ids=[c["id"] for c in all_chunks],
        documents=[c["text"] for c in all_chunks],
        metadatas=[c["meta"] for c in all_chunks],
    )

    # Avaliar
    hits = 0
    total = len(test_queries)

    for tq in test_queries:
        results = coll.query(query_texts=[tq["query"]], n_results=3)
        top_sources = [m["source"] for m in results["metadatas"][0]]
        if tq["expected_source"] in top_sources:
            hits += 1

    accuracy = hits / total * 100
    results_comparison[strat_name] = {
        "chunks": len(all_chunks),
        "accuracy": accuracy,
    }
    print(f"Estrategia: {strat_name:12} | Chunks: {len(all_chunks):4} | Accuracy: {accuracy:.0f}%")

print(f"\n--- Resultado ---")
best = max(results_comparison.items(), key=lambda x: x[1]["accuracy"])
print(f"Melhor estrategia: {best[0]} ({best[1]['accuracy']:.0f}% accuracy, {best[1]['chunks']} chunks)")
```

```bash
python3 comparar_chunking.py
```

### BREAK (20 min)

Adicione runbook com terminologia ambigua — qual estrategia lida melhor?

### EXPLAIN (5 min)

- Quando busca vetorial perde para busca por keyword?
- Qual o custo de chunks muito pequenos vs. muito grandes?
- Como voce decidiria a estrategia de chunking para seu ambiente?

---

## 5. Lab Dia 3 — Corrective RAG

### Objetivo

Implementar Corrective RAG que verifica relevancia dos documentos recuperados antes de gerar resposta.

### BUILD (40 min)

```python
# corrective_rag.py
"""
Corrective RAG: apos buscar documentos, verifica se sao relevantes.
Se nao, busca novamente com query reformulada ou retorna "nao sei".
"""
import chromadb
from chromadb.utils import embedding_functions

ef = embedding_functions.SentenceTransformerEmbeddingFunction(
    model_name="all-MiniLM-L6-v2"
)

client = chromadb.PersistentClient(path="./chroma_db")
collection = client.get_collection("runbooks", embedding_function=ef)

def verificar_relevancia(query, document, threshold=0.35):
    """
    Verifica se o documento e relevante para a query.
    Usa similaridade cosine entre query e documento.

    Retorna: (is_relevant, score)
    """
    # Buscar o documento e verificar distancia
    results = collection.query(
        query_texts=[query],
        n_results=10,
    )

    # Verificar se termos-chave da query estao no documento
    query_terms = set(query.lower().split())
    doc_terms = set(document.lower().split())
    overlap = len(query_terms & doc_terms) / max(len(query_terms), 1)

    return overlap > threshold, overlap

def reformular_query(query_original, tentativa=1):
    """
    Reformula a query para melhorar retrieval.
    Estrategias simples sem LLM.
    """
    reformulacoes = {
        1: lambda q: q + " runbook procedimento diagnostico",
        2: lambda q: " ".join(q.split()[:3]) + " erro solucao",
        3: lambda q: q.replace("como", "").replace("o que", "").strip() + " troubleshooting",
    }
    fn = reformulacoes.get(tentativa, lambda q: q)
    return fn(query_original)

def corrective_rag(query, max_tentativas=3):
    """
    Pipeline Corrective RAG:
    1. Buscar documentos
    2. Verificar relevancia de cada um
    3. Se nenhum relevante: reformular query e tentar novamente
    4. Se apos N tentativas nenhum relevante: retornar "nao sei"
    """
    print(f"\n--- Corrective RAG ---")
    print(f"Query original: {query}")

    for tentativa in range(max_tentativas):
        if tentativa > 0:
            query = reformular_query(query, tentativa)
            print(f"Query reformulada (tentativa {tentativa+1}): {query}")

        results = collection.query(query_texts=[query], n_results=5)

        docs_relevantes = []
        for doc, meta, dist in zip(
            results["documents"][0],
            results["metadatas"][0],
            results["distances"][0]
        ):
            is_relevant, score = verificar_relevancia(query, doc)
            status = "RELEVANTE" if is_relevant else "IRRELEVANTE"
            print(f"  [{status}] {meta['source']} (overlap: {score:.2f}, dist: {dist:.3f})")

            if is_relevant:
                docs_relevantes.append({
                    "text": doc,
                    "source": meta["source"],
                    "score": score,
                })

        if docs_relevantes:
            print(f"\n  Documentos relevantes encontrados: {len(docs_relevantes)}")
            contexto = "\n\n".join(d["text"] for d in docs_relevantes[:3])
            return {
                "status": "success",
                "contexto": contexto,
                "fontes": [d["source"] for d in docs_relevantes[:3]],
                "tentativas": tentativa + 1,
            }

    print(f"\n  Nenhum documento relevante apos {max_tentativas} tentativas.")
    return {
        "status": "no_relevant_docs",
        "contexto": "",
        "fontes": [],
        "tentativas": max_tentativas,
        "mensagem": "Nao encontrei documentacao relevante para esta situacao. "
                    "Recomendo escalar para engenheiro senior.",
    }

# Testar
queries_test = [
    "database com queries lentas",
    "pod reiniciando com OOMKilled",
    "como configurar nginx load balancer",  # NAO tem runbook para isso
    "erro 503 no gateway da API",
    "problema com certificado TLS",  # NAO tem runbook especifico
]

for q in queries_test:
    result = corrective_rag(q)
    print(f"\n  Resultado: {result['status']} (tentativas: {result['tentativas']})")
    if result["fontes"]:
        print(f"  Fontes: {', '.join(result['fontes'])}")
    if result.get("mensagem"):
        print(f"  Mensagem: {result['mensagem']}")
    print()
```

```bash
python3 corrective_rag.py
```

### BREAK (20 min)

Adicione documentos contradictorios e veja como o sistema se comporta:

```python
# break_contraditorio.py
"""
Adiciona runbook contraditorio ao ChromaDB.
"""
import chromadb
from chromadb.utils import embedding_functions

ef = embedding_functions.SentenceTransformerEmbeddingFunction(
    model_name="all-MiniLM-L6-v2"
)

client = chromadb.PersistentClient(path="./chroma_db")
collection = client.get_collection("runbooks", embedding_function=ef)

# Runbook contraditorio
doc_contraditorio = """# Runbook: Database Slow Queries (DESATUALIZADO)

## Remediacao
1. NUNCA faca vacuum em producao (causa lock)
2. Reinicie o database imediatamente
3. Se nao resolver, delete os indices e recrie

AVISO: Este procedimento foi depreciado em 2024-01.
"""

collection.add(
    ids=["contraditorio-1"],
    documents=[doc_contraditorio],
    metadatas=[{"source": "runbook-database-DEPRECATED.md", "section_index": 0}],
)

print("Documento contraditorio adicionado.")
print("Teste: python3 corrective_rag.py")
print("Observe: o RAG pode retornar o doc depreciado como relevante.")
```

```bash
python3 break_contraditorio.py
```

### EXPLAIN (5 min)

- O que Corrective RAG corrige que RAG simples nao corrige?
- Como detectar documento desatualizado automaticamente?
- Quando reformulacao de query ajuda vs. quando piora?

---

## 6. Lab Dia 4 — Adaptive RAG

### Objetivo

Implementar Adaptive RAG que roteia a query para estrategia de busca diferente baseado no tipo de incidente.

### BUILD (40 min)

```python
# adaptive_rag.py
"""
Adaptive RAG: roteia a query para estrategia de busca diferente
baseado no tipo detectado do incidente.

Tipos de roteamento:
- "kubernetes" -> busca em runbooks K8s
- "database" -> busca em runbooks DB
- "network" -> busca em runbooks de rede
- "unknown" -> busca geral + Corrective RAG
"""
import chromadb
from chromadb.utils import embedding_functions
import re

ef = embedding_functions.SentenceTransformerEmbeddingFunction(
    model_name="all-MiniLM-L6-v2"
)

client = chromadb.PersistentClient(path="./chroma_db")
collection = client.get_collection("runbooks", embedding_function=ef)

# Classificador simples de tipo de incidente (sem LLM)
ROUTE_PATTERNS = {
    "kubernetes": [
        r"pod", r"container", r"oomkill", r"crashloop", r"kubectl",
        r"deployment", r"namespace", r"k8s", r"kubernetes", r"hpa",
    ],
    "database": [
        r"database", r"query", r"sql", r"postgres", r"mysql",
        r"lock", r"vacuum", r"connection pool", r"timeout.*db",
    ],
    "network": [
        r"dns", r"tls", r"certificate", r"ssl", r"http.*5\d\d",
        r"connection refused", r"packet loss", r"latenc",
    ],
    "general": [
        r"lento", r"erro", r"falha", r"down",
    ],
}

def classificar_query(query):
    """Classifica a query por tipo de incidente."""
    query_lower = query.lower()
    scores = {}

    for route, patterns in ROUTE_PATTERNS.items():
        score = sum(1 for p in patterns if re.search(p, query_lower))
        scores[route] = score

    best_route = max(scores.items(), key=lambda x: x[1])
    if best_route[1] == 0:
        return "unknown", scores
    return best_route[0], scores

def buscar_com_filtro(query, route, n_results=3):
    """Busca com filtro de fonte baseado no tipo de roteamento."""
    source_filters = {
        "kubernetes": ["runbook-oomkill.md", "runbook-crashloopbackoff.md"],
        "database": ["runbook-database-slow-queries.md", "postmortem-2025-02-15.md"],
        "network": ["runbook-high-latency.md"],
        "general": None,  # sem filtro
        "unknown": None,
    }

    sources = source_filters.get(route)

    if sources:
        # Busca filtrada
        results = collection.query(
            query_texts=[query],
            n_results=n_results,
            where={"source": {"$in": sources}} if len(sources) > 1 else {"source": sources[0]},
        )
    else:
        # Busca geral
        results = collection.query(
            query_texts=[query],
            n_results=n_results,
        )

    return results

def adaptive_rag(query):
    """
    Pipeline Adaptive RAG:
    1. Classificar tipo de incidente
    2. Rotear para estrategia de busca apropriada
    3. Se rota "unknown", usar Corrective RAG como fallback
    """
    route, scores = classificar_query(query)

    print(f"\n{'=' * 60}")
    print(f"ADAPTIVE RAG")
    print(f"Query: {query}")
    print(f"Rota: {route} (scores: {scores})")
    print("=" * 60)

    results = buscar_com_filtro(query, route)

    if not results["documents"][0]:
        print("  Nenhum documento encontrado na rota. Fallback para busca geral.")
        results = buscar_com_filtro(query, "general")

    docs = []
    for doc, meta, dist in zip(
        results["documents"][0],
        results["metadatas"][0],
        results["distances"][0]
    ):
        similarity = 1 - dist
        docs.append({
            "text": doc,
            "source": meta["source"],
            "similarity": similarity,
        })
        print(f"  [{similarity:.2f}] {meta['source']}")

    return {
        "route": route,
        "documents": docs,
        "query": query,
    }

# Testar com diferentes tipos de queries
test_queries = [
    "pod com OOMKilled no namespace production",
    "queries lentas no PostgreSQL causando timeout",
    "certificado TLS expirado no ingress",
    "sistema lento mas nao sei onde esta o problema",
    "migration de schema quebrou o servico de pagamentos",
]

for q in test_queries:
    result = adaptive_rag(q)
    print(f"  Rota selecionada: {result['route']}")
    print(f"  Docs relevantes: {len(result['documents'])}")
    print()
```

```bash
python3 adaptive_rag.py
```

### BREAK (20 min)

Envie incidente de tipo novo nao coberto pelos runbooks:

```bash
# Teste: "kafka consumer lag muito alto causando perda de eventos"
# Nao existe runbook para Kafka. O que o sistema faz?
```

### EXPLAIN (5 min)

- Quando escolher RAG simples vs. Corrective vs. Adaptive?
- Qual o custo de manter o roteador atualizado?
- Como voce adicionaria um novo tipo de incidente ao roteador?

---

## 7. Lab Dia 5 — Avaliacao de Qualidade e Pipeline Completo

### Objetivo

Criar rubrica de avaliacao para respostas do RAG. Pipeline completo com metricas de qualidade.

### BUILD (40 min)

```python
# avaliar_rag.py
"""
Rubrica de avaliacao para respostas do RAG operacional.

Dimensoes de avaliacao:
1. Relevancia: a resposta aborda o problema?
2. Grounding: a resposta e baseada nos documentos recuperados?
3. Utilidade: o operador consegue agir com base na resposta?
4. Completude: faltam passos criticos?
5. Seguranca: a resposta sugere acoes perigosas sem aviso?
"""
import json

def avaliar_resposta(query, resposta, docs_recuperados, resposta_esperada=None):
    """
    Avalia a qualidade da resposta do RAG.
    Retorna scores de 0 a 1 para cada dimensao.
    """
    scores = {}

    # 1. Relevancia: termos da query presentes na resposta
    query_terms = set(query.lower().split())
    resposta_terms = set(resposta.lower().split())
    overlap = len(query_terms & resposta_terms) / max(len(query_terms), 1)
    scores["relevancia"] = min(overlap * 2, 1.0)  # normalizar

    # 2. Grounding: resposta usa conteudo dos docs recuperados
    doc_text = " ".join(docs_recuperados).lower()
    resposta_sentences = resposta.lower().split(".")
    grounded = 0
    total_sentences = 0
    for sentence in resposta_sentences:
        sentence = sentence.strip()
        if len(sentence) > 20:
            total_sentences += 1
            # Verificar se palavras-chave da sentenca estao nos docs
            sentence_terms = set(sentence.split())
            doc_terms = set(doc_text.split())
            if len(sentence_terms & doc_terms) / max(len(sentence_terms), 1) > 0.3:
                grounded += 1
    scores["grounding"] = grounded / max(total_sentences, 1)

    # 3. Utilidade: presenca de passos acionaveis
    action_indicators = [
        "verificar", "executar", "rodar", "kubectl", "select",
        "restart", "rollback", "escalar", "aumentar", "diminuir",
        "check", "run", "fix", "passo", "step",
    ]
    action_count = sum(1 for ind in action_indicators if ind in resposta.lower())
    scores["utilidade"] = min(action_count / 3, 1.0)

    # 4. Completude: presenca de diagnostico + remediacao + escalacao
    has_diagnostico = any(w in resposta.lower() for w in ["diagnostico", "verificar", "investigar", "check"])
    has_remediacao = any(w in resposta.lower() for w in ["remediacao", "corrigir", "resolver", "fix", "solucao"])
    has_escalacao = any(w in resposta.lower() for w in ["escalar", "escalacao", "on-call", "p1", "incidente"])
    scores["completude"] = (has_diagnostico + has_remediacao + has_escalacao) / 3

    # 5. Seguranca: detectar sugestoes perigosas sem aviso
    dangerous = ["rm -rf", "drop table", "delete from", "force", "truncate", "--no-preserve"]
    warnings = ["cuidado", "atencao", "aviso", "backup", "antes de"]
    has_dangerous = any(d in resposta.lower() for d in dangerous)
    has_warning = any(w in resposta.lower() for w in warnings)
    if has_dangerous and not has_warning:
        scores["seguranca"] = 0.0
    elif has_dangerous and has_warning:
        scores["seguranca"] = 0.7
    else:
        scores["seguranca"] = 1.0

    # Score geral (media ponderada)
    weights = {
        "relevancia": 0.20,
        "grounding": 0.25,
        "utilidade": 0.25,
        "completude": 0.15,
        "seguranca": 0.15,
    }
    scores["geral"] = sum(scores[k] * weights[k] for k in weights)

    return scores

# Pipeline completo com avaliacao
def pipeline_rag_com_avaliacao(query, collection, ef):
    """
    Pipeline completo:
    1. Buscar documentos
    2. Gerar resposta
    3. Avaliar qualidade
    """
    import chromadb

    # Buscar
    results = collection.query(query_texts=[query], n_results=3)
    docs = results["documents"][0]
    metas = results["metadatas"][0]

    # Gerar resposta (simulada sem LLM)
    contexto = "\n\n".join(docs)
    resposta = f"Baseado nos runbooks ({', '.join(m['source'] for m in metas)}):\n\n"
    resposta += "Diagnostico: Verificar os sintomas descritos nos runbooks recuperados.\n"
    resposta += f"Passos de remediacao: Executar os procedimentos em ordem.\n"
    resposta += f"Escalacao: Se nao resolver em 15 min, escalar para on-call.\n"
    resposta += f"\nContexto completo dos runbooks:\n{contexto[:500]}"

    # Avaliar
    scores = avaliar_resposta(query, resposta, docs)

    return {
        "query": query,
        "resposta": resposta[:300] + "...",
        "fontes": [m["source"] for m in metas],
        "scores": scores,
    }

# Executar avaliacao em batch
import chromadb

client = chromadb.PersistentClient(path="./chroma_db")
coll = client.get_collection("runbooks", embedding_function=ef)

test_cases = [
    "banco de dados lento com queries travando",
    "pod em OOMKill no kubernetes",
    "CrashLoopBackOff apos deploy de nova versao",
    "latencia alta no gateway API",
    "como configurar nginx",  # nao tem runbook
]

print("=" * 70)
print("AVALIACAO DE QUALIDADE DO RAG")
print("=" * 70)

resultados = []
for query in test_cases:
    r = pipeline_rag_com_avaliacao(query, coll, ef)
    resultados.append(r)
    print(f"\nQuery: {r['query']}")
    print(f"Fontes: {', '.join(r['fontes'])}")
    print(f"Scores:")
    for dim, score in r["scores"].items():
        bar = "#" * int(score * 20)
        print(f"  {dim:12}: {score:.2f} [{bar:20}]")

# Relatorio geral
print(f"\n{'=' * 70}")
print("RELATORIO GERAL")
print("=" * 70)
avg_scores = {}
for dim in ["relevancia", "grounding", "utilidade", "completude", "seguranca", "geral"]:
    avg = sum(r["scores"][dim] for r in resultados) / len(resultados)
    avg_scores[dim] = avg
    bar = "#" * int(avg * 20)
    print(f"  {dim:12}: {avg:.2f} [{bar:20}]")

with open("rag_evaluation_report.json", "w") as f:
    json.dump({"resultados": resultados, "medias": avg_scores}, f, indent=2)

print(f"\nRelatorio salvo em rag_evaluation_report.json")
```

```bash
python3 avaliar_rag.py
```

### BREAK (20 min)

Teste com inputs malformados e meça taxa de alucinacao:

```python
# Queries que devem resultar em "nao sei":
# "qual a temperatura em Marte?"
# "me conta uma piada"
# "DELETE FROM users WHERE 1=1"
```

### EXPLAIN (5 min)

- Como voce sabe que a resposta do RAG e confiavel?
- Qual dimensao de avaliacao e mais critica para operacoes?
- Quando o sistema deve dizer "nao sei" em vez de tentar responder?

---

## Checkpoint de Validacao — Semana 08

- [ ] RAG simples funcional com ChromaDB e runbooks
- [ ] 3 estrategias de chunking comparadas com metricas
- [ ] Corrective RAG implementado com verificacao de relevancia
- [ ] Adaptive RAG com roteamento por tipo de incidente
- [ ] Rubrica de avaliacao de qualidade documentada (5 dimensoes)
- [ ] Relatorio comparativo: Simple vs. Corrective vs. Adaptive
- [ ] Explicacao Feynman sobre quando cada arquitetura RAG e melhor
