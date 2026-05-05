# Modulo 02 - RAG: Pipeline e Recuperacao

## Contexto

RAG e a estrategia mais comum para conectar conhecimento externo ao LLM sem depender apenas do parametro do modelo.

Este modulo existe para transformar RAG de slogan em pipeline observavel.

## Conceitos

### O que e RAG

RAG e um padrao em que o sistema:

- recupera informacao relevante
- injeta esse contexto no prompt
- gera resposta com base no material recuperado

### Etapas tipicas

- ingestao
- chunking
- embedding
- indexacao
- retrieval
- reranking ou filtro
- montagem do contexto
- geracao
- avaliacao de qualidade do retrieval e da resposta

### Por que RAG e util

- reduz dependencia de memorizacao do modelo
- facilita atualizacao de conhecimento
- melhora rastreabilidade da resposta
- permite fontes e contexto mais controlados
- permite medir retrieval separadamente de geracao

### Hybrid search: busca densa + esparsa

Busca semantica (densa) e busca lexical (esparsa) nao sao concorrentes — sistemas de producao usam as duas.

**Busca esparsa (BM25):**
- baseada em frequencia de termos
- boa para nomes proprios, siglas, termos tecnicos, queries exatas
- nao entende sinonimos ou parafrase

**Busca densa (vetorial):**
- baseada em similaridade semantica
- boa para queries com parafrase, contexto implicito
- pode falhar em termos raros ou muito especificos

**Hybrid search:**
- combina os dois scores com um fator de ponderacao (ex: RRF — Reciprocal Rank Fusion)
- reduz falhas que cada abordagem tem separadamente
- padrao em sistemas como Elasticsearch, Weaviate, Qdrant e Pinecone

Referencia:
- Paper RRF: https://dl.acm.org/doi/10.1145/1236.1257
- Documentacao Weaviate sobre hybrid search: https://weaviate.io/developers/weaviate/search/hybrid

### Reranking: bi-encoders vs cross-encoders

O retrieval inicial usa **bi-encoders**: o documento e a query sao codificados separadamente e comparados por similaridade vetorial. Isso escala bem mas sacrifica precisao.

O reranking usa **cross-encoders**: query e documento sao processados juntos em uma unica passagem. O modelo tem acesso a relacao direta entre os dois — mais preciso mas muito mais lento.

Fluxo tipico:

```mermaid
flowchart LR
    A["Query"] --> B["Bi-encoder retrieval<br/>top 50-100 candidatos"]
    B --> C["Cross-encoder reranker<br/>top 5-10"]
    C --> D["LLM com contexto enxuto"]
```

Por que isso importa:

- retrieval com bi-encoder e rapido mas impreciso
- reranker com cross-encoder e lento mas resolve ambiguidade
- sem reranker, o modelo recebe documentos mediocres no topo do contexto
- com reranker, o custo sobe mas a qualidade do RAG melhora sensivelmente

Modelos de reranking disponiveis:

- Cohere Rerank: https://docs.cohere.com/docs/rerank-overview
- Jina Reranker: https://jina.ai/reranker/
- BGE Reranker (open): https://huggingface.co/BAAI/bge-reranker-v2-m3

## Mapa mental do fluxo

```mermaid
flowchart LR
    A["Documentos"] --> B["Chunking"]
    B --> C["Embeddings"]
    C --> D["Indice vetorial"]
    E["Consulta"] --> F["Retrieval"]
    D --> F
    F --> G["Contexto recuperado"]
    G --> H["LLM"]
    H --> I["Resposta"]
```

## Explicacao expandida

### Zenkai Level Zero

RAG nao e "colocar documentos no prompt". RAG e um pipeline de recuperacao, selecao e uso de evidencias. Ele existe porque LLMs nao devem ser tratados como fonte unica de verdade factual.

Um pipeline minimo tem:

```text
documentos -> chunking -> embeddings/indexacao -> retrieval -> ranking -> contexto -> geracao -> avaliacao
```

Cada etapa pode melhorar ou destruir a resposta.

### Modelo operacional

O erro mais comum e diagnosticar RAG apenas olhando a resposta final. Em sistemas reais, separe:

- o documento certo existe?
- o chunk certo foi criado?
- o embedding colocou esse chunk perto da pergunta?
- o retriever trouxe esse chunk?
- o reranker priorizou corretamente?
- o prompt delimitou a evidencia?
- o LLM usou a evidencia sem extrapolar?

### Padroes importantes

- chunk pequeno demais perde contexto
- chunk grande demais dilui relevancia
- metadados resolvem filtros que embedding nao deveria resolver
- reranking pode ser mais importante que trocar o modelo gerador
- citacao ajuda auditoria, mas nao garante groundedness

### The Lab

Escolha um dominio com 10 documentos curtos. Especifique:

- regra de chunking
- metadados de cada chunk
- consulta de exemplo
- top-k inicial
- criterio de reranking
- prompt final com delimitadores
- metrica de sucesso

Zenkai Boost: adicione um caso em que o documento recuperado e parecido, mas nao responde a pergunta.

## Pratica

Monte um RAG pequeno com:

1. base documental reduzida
2. chunking consistente
3. consulta real com retorno de fontes
4. avaliacao simples de relevancia e faithfulness
5. comparacao entre baseline e uma versao com reranking ou filtro
6. registro de pelo menos uma rubrica de aceitacao

Depois teste:

- chunk grande demais
- chunk pequeno demais
- consulta ambigua
- fonte desatualizada
- resposta com citacao errada ou ausente

## Falhas comuns

- achar que RAG resolve qualquer alucinacao
- usar chunking sem criterio
- ignorar avaliacao de relevancia e de fidelidade
- confundir busca textual com recuperacao semantica
- nao separar erro de retrieval de erro de geracao

## Checklist de dominio

- consigo descrever as etapas de um pipeline RAG
- consigo explicar por que chunking importa
- consigo diagnosticar falha de retrieval separada de falha de geracao
- consigo comparar duas versoes do pipeline com criterio objetivo
- consigo justificar quando RAG faz mais sentido que fine-tuning

## Referencia do acervo

- `avancado/ai-engineering.pdf`
- `intermediario/hands-on-rag-for-production.pdf`
- `intermediario/intelligent-workflows-with-llms-mcp-a2a-and-more.pdf`
