# Modulo 18 - Fronteiras e Futuro da AI

> "O melhor jeito de prever o futuro e inventa-lo." - Alan Kay

---

## 18.1 Agentes Autonomos (AI Agents)

### O que sao Agentes
Sistemas de AI que podem **planejar, executar e adaptar** acoes para atingir objetivos, usando ferramentas e interagindo com o ambiente.

```
Objetivo
   |
[Agente LLM]
   |
   +-> Pensar (raciocinar sobre o problema)
   +-> Planejar (decompor em sub-tarefas)
   +-> Agir (usar ferramentas: busca, codigo, APIs)
   +-> Observar (analisar resultado)
   +-> Iterar (ajustar plano se necessario)
```

### Padroes de Agentes
| Padrao | Descricao | Exemplo |
|--------|-----------|---------|
| **ReAct** | Reasoning + Acting intercalados | Pesquisa + raciocinio |
| **Plan-and-Execute** | Planeja tudo, depois executa | Tarefas complexas |
| **Tool Use** | LLM decide quais ferramentas chamar | Claude Code, ChatGPT plugins |
| **Multi-Agent** | Multiplos agentes colaboram | CrewAI, AutoGen |
| **Reflection** | Agente avalia e melhora sua propria saida | Self-refine |

### Frameworks
| Framework | Foco | URL |
|-----------|------|-----|
| **LangChain** | Chains e agentes com LLMs | https://python.langchain.com/ |
| **LangGraph** | Grafos de agentes com estado | https://langchain-ai.github.io/langgraph/ |
| **CrewAI** | Multi-agent com roles | https://www.crewai.com/ |
| **AutoGen** | Multi-agent conversacional (Microsoft) | https://microsoft.github.io/autogen/ |
| **Claude Agent SDK** | Agentes com Claude | https://docs.anthropic.com/ |

> Referencia: Yao et al. (2022) - ReAct:
> https://arxiv.org/abs/2210.03629

---

## 18.2 RAG e Knowledge-Augmented AI

### RAG (Retrieval-Augmented Generation)
```
Pergunta -> [Embedding] -> [Vector DB Search] -> Documentos relevantes
                                                         |
                                                         v
                                                  [LLM + Contexto] -> Resposta
```

### Evolucao do RAG
| Geracao | Tecnica | Melhoria |
|---------|---------|---------|
| **Naive RAG** | Embed + busca + LLM | Baseline |
| **Advanced RAG** | Chunking otimizado, re-ranking, hybrid search | Qualidade |
| **Modular RAG** | Pipeline customizavel com modulos | Flexibilidade |
| **Agentic RAG** | Agente decide quando e o que buscar | Inteligencia |
| **Graph RAG** | Knowledge graphs + vector search | Relacoes |

### Vector Databases
| Database | Tipo | URL |
|----------|------|-----|
| **Pinecone** | Managed | https://www.pinecone.io/ |
| **Weaviate** | Open source | https://weaviate.io/ |
| **Chroma** | Lightweight | https://www.trychroma.com/ |
| **Qdrant** | Open source | https://qdrant.tech/ |
| **pgvector** | Postgres extension | https://github.com/pgvector/pgvector |

---

## 18.3 AI Neurosimbolica

Combinar redes neurais (pattern recognition) com raciocinio simbolico (logica, regras).

```
Neural:     "esta imagem parece um gato" (percepcao)
         +
Simbolico:  "gatos sao mamiferos, mamiferos tem sangue quente" (raciocinio)
         =
Neurosimbolico: "este animal provavelmente tem sangue quente" (combinacao)
```

### Por que Importa
- Redes neurais: boas em percepcao, ruins em raciocinio formal
- Simbolico: bom em raciocinio, ruim em percepcao
- Combinacao: o melhor dos dois mundos

### Exemplos
- **AlphaProof** (DeepMind, 2024): resolveu 4 de 6 problemas de uma IMO simulada, combinando LLM com provador formal
- **Neurosymbolic Programming**: gerar programas logicos a partir de linguagem natural
- **Knowledge Graphs + LLMs**: LLM consulta grafo de conhecimento para raciocinio

> Referencia: Garcez & Lamb (2020) - Neurosymbolic AI:
> https://arxiv.org/abs/2012.05876

---

## 18.4 World Models e Simulacao

Modelos que aprendem a **simular o mundo** internamente.

```
Estado atual + Acao -> [World Model] -> Estado futuro previsto

"Se eu soltar esta bola, ela vai cair" (modelo de fisica aprendido)
```

### Exemplos
- **Dreamer** (DeepMind): agente de RL que aprende modelo do mundo e planeja em "imaginacao"
- **Sora** (OpenAI): modelo de video como "world simulator"
- **GAIA-1** (Wayve): world model para direcao autonoma
- **Genesis** (simulacao de fisica a partir de video)

> Referencia: Ha & Schmidhuber (2018) - World Models:
> https://arxiv.org/abs/1803.10122

---

## 18.5 Scaling e Eficiencia

### Scaling Continua?
- Leis de escala sugerem que mais compute = melhores modelos
- Mas retornos decrescentes e custos crescentes
- GPT-4 custou ~$100M+ para treinar
- Modelos futuros: $1B+?

### Eficiencia como Alternativa
| Tecnica | O que faz |
|---------|-----------|
| **Mixture of Experts** | Ativa subconjunto de parametros por token |
| **Distillation** | Modelo menor aprende do maior |
| **Quantizacao** | Reduz precisao numerica (FP32 -> INT4) |
| **Sparse attention** | Reduz custo quadratico da atencao |
| **Speculative decoding** | Modelo pequeno gera draft, grande verifica |
| **Inference-time compute** | Pensar mais no momento da resposta (o1, DeepSeek-R1) |

### Test-Time Compute (Inference Scaling)
```
Ao inves de treinar modelo maior:
  Dar mais tempo de "pensamento" na hora da inferencia
  Chain-of-thought, tree search, self-correction

OpenAI o1/o3: modelos que "pensam" antes de responder
DeepSeek-R1: raciocinio profundo open source
```

---

## 18.6 Multimodalidade Nativa

Modelos que processam TODAS as modalidades de forma integrada:

```
Texto + Imagem + Audio + Video + Codigo + Dados estruturados
                         |
                    [Modelo Unificado]
                         |
              Saida (principalmente texto; geracao de imagem/audio ainda limitada)
```

### Estado Atual
- **Gemini**: nativo multimodal (texto, imagem, audio, video, codigo)
- **GPT-4o**: "omni" - processa e gera texto, audio, imagem
- **Claude**: texto + imagem input, texto output
- **Meta Llama**: caminhando para multimodal

### Futuro
- Modelos que "veem", "ouvem" e "falam" simultaneamente
- Interacao natural como com humanos
- Robos com percepcao multimodal integrada

---

## 18.7 AGI - Inteligencia Artificial Geral

### O que seria AGI
Um sistema que pode realizar **qualquer tarefa intelectual** que um humano pode, com nivel de performance igual ou superior.

### Perspectivas
| Quem | Previsao |
|------|---------|
| **Otimistas** | AGI em poucos anos (Altman, Amodei, Hassabis - timelines frequentemente revisadas) |
| **Moderados** | AGI em 10-30 anos |
| **Ceticos** | Nao sabemos se e possivel com abordagem atual |
| **Criticos** | LLMs nao sao o caminho para AGI |

### Desafios Restantes
| Capacidade | Estado Atual |
|-----------|-------------|
| Raciocinio formal | Melhorando rapidamente (o1, AlphaProof) |
| Planejamento de longo prazo | Limitado, melhorando com agentes |
| Aprendizado continuo online | Modelos nao aprendem continuamente em producao (fine-tuning e RAG sao offline/semi-offline) |
| Grounding fisico | Modelos nao entendem o mundo fisico profundamente |
| Metacognicao | Modelos nao sabem o que nao sabem (confabulacao) |
| Senso comum | Surpreendentemente bom, mas falha em edge cases |

---

## 18.8 Tendencias para Acompanhar

| Tendencia | O que Observar |
|-----------|---------------|
| **AI Agents** | Evolucao de tool use para autonomia real |
| **Inference scaling** | Modelos que "pensam mais" vs "treinam mais" |
| **Open source** | Llama, Mistral, DeepSeek fechando gap com proprietarios |
| **Multimodal** | Integracao nativa de todas as modalidades |
| **AI for Science** | AlphaFold, drug discovery, materials science |
| **Edge AI** | Modelos rodando no dispositivo (celular, IoT) |
| **Regulamentacao** | EU AI Act, leis nacionais, standards |
| **AI Coding** | Claude Code, Cursor, Copilot transformando desenvolvimento |
| **Robotica** | Foundation models para robos (RT-2, Figure) |

---

## 18.9 Onde Continuar Aprendendo

### Cursos
| Curso | Plataforma | URL |
|-------|-----------|-----|
| CS229 Machine Learning | Stanford | https://cs229.stanford.edu/ |
| CS231n CNNs | Stanford | https://cs231n.stanford.edu/ |
| CS224n NLP | Stanford | https://web.stanford.edu/class/cs224n/ |
| CS25 Transformers | Stanford | https://web.stanford.edu/class/cs25/ |
| 6.S191 Intro to DL | MIT | https://introtodeeplearning.com/ |
| fast.ai | fast.ai | https://www.fast.ai/ |
| Hugging Face NLP Course | HF | https://huggingface.co/learn/nlp-course |
| Deep Learning Specialization | Coursera/DeepLearning.AI | https://www.deeplearning.ai/ |

### Papers e Blogs
| Fonte | URL |
|-------|-----|
| arXiv (papers) | https://arxiv.org/list/cs.AI/recent |
| Distill (visualizacoes) | https://distill.pub/ |
| Lilian Weng Blog | https://lilianweng.github.io/ |
| Jay Alammar Blog | https://jalammar.github.io/ |
| Anthropic Research | https://www.anthropic.com/research |
| Google AI Blog | https://blog.research.google/ |
| Meta AI Blog | https://ai.meta.com/blog/ |

### Comunidades
| Comunidade | URL |
|-----------|-----|
| Hugging Face | https://huggingface.co/ |
| Kaggle | https://www.kaggle.com/ |
| r/MachineLearning | https://reddit.com/r/MachineLearning |
| Papers With Code | https://paperswithcode.com/ |

---

## Referencias Oficiais do Modulo

1. ReAct Paper: https://arxiv.org/abs/2210.03629
2. RAG Paper (Lewis et al.): https://arxiv.org/abs/2005.11401
3. World Models Paper: https://arxiv.org/abs/1803.10122
4. Neurosymbolic AI Survey: https://arxiv.org/abs/2012.05876
5. Anthropic Research: https://www.anthropic.com/research
6. DeepMind Research: https://deepmind.google/research/
7. OpenAI Research: https://openai.com/research
8. State of AI Report: https://www.stateof.ai/

---

## Exercicios Teoricos

**ET-01**: Compare agentes baseados em LLM com automacao tradicional (scripts, RPA). Quais sao as vantagens e limitacoes de cada abordagem?

**ET-02**: O que e RAG e por que e importante? Quais as limitacoes de LLMs sem RAG?

**ET-03**: Explique o conceito de AI neurosimbolica. Por que combinar redes neurais com raciocinio simbolico pode ser poderoso?

**ET-04**: "Test-time compute" (inference scaling) e uma alternativa a treinar modelos maiores. Explique como funciona e por que pode ser mais eficiente.

**ET-05**: O que voce considera as 3 maiores barreiras para AGI? Justifique com base no que aprendeu neste treinamento.

**ET-06**: Escreva um ensaio de 500 palavras: "Como AI vai transformar [sua area de atuacao] nos proximos 5 anos." Use conceitos dos 18 modulos.

---

## Exercicios Praticos

**EP-01 - Construir um Agente**:
```python
# 1. Use LangChain ou LangGraph
# 2. Crie um agente que:
#    - Recebe uma pergunta
#    - Decide se precisa buscar na web
#    - Busca informacao (tool: web search)
#    - Sintetiza resposta com fontes
# 3. Teste com 10 perguntas factuais recentes
# 4. O agente busca quando necessario? As fontes sao corretas?
```

**EP-02 - RAG Completo**:
```python
from langchain.vectorstores import Chroma
from langchain.embeddings import HuggingFaceEmbeddings
from langchain.text_splitters import RecursiveCharacterTextSplitter

# 1. Colete 10 documentos sobre um tema (PDFs, websites)
# 2. Implemente pipeline RAG:
#    a) Chunking (dividir documentos em pedacos)
#    b) Embedding (converter chunks em vetores)
#    c) Indexacao (salvar em vector database)
#    d) Retrieval (buscar chunks relevantes)
#    e) Generation (LLM responde com contexto)
# 3. Teste com 20 perguntas
# 4. Compare RAG vs LLM puro (sem documentos)
# 5. Quando RAG melhora? Quando piora?
```

**EP-03 - Multi-Agent System**:
```python
# 1. Crie sistema com 3 agentes especializados:
#    - Pesquisador: busca informacoes
#    - Analista: analisa e sintetiza
#    - Escritor: produz conteudo final
# 2. Tarefa: pesquisar e escrever artigo sobre um topico
# 3. Agentes comunicam via mensagens
# 4. O resultado e melhor que um unico agente?
```

**EP-04 - Projeto Final Integrado**:
```python
# Construa uma aplicacao que use TUDO que aprendeu:
#
# 1. Coleta de dados (Modulo 06)
# 2. EDA e Feature Engineering (Modulos 05-06)
# 3. Modelo de ML classico como baseline (Modulo 04)
# 4. Modelo de Deep Learning (Modulos 07-10)
# 5. NLP/LLM para interface (Modulos 11, 13)
# 6. RAG para conhecimento especifico (Modulo 18)
# 7. API para servir (Modulo 16)
# 8. Monitoramento (Modulo 16)
# 9. Documentacao: Model Card + consideracoes eticas (Modulo 17)
#
# Sugestoes de projeto:
# - Assistente de documentacao tecnica (RAG + LLM)
# - Classificador de imagens medicas (CNN + explainability)
# - Sistema de recomendacao (ML + API + monitoramento)
# - Analisador de sentimento em tempo real (NLP + streaming)
```

**EP-05 - Mapa Mental do Conhecimento**:
```
# 1. Crie um mapa mental (Mermaid, draw.io, ou papel)
# 2. Conecte TODOS os 18 modulos entre si
# 3. Para cada conexao, escreva uma frase explicando a relacao
# 4. Identifique: quais modulos formam a "base" de tudo?
# 5. Identifique: quais modulos sao "aplicacoes" dos fundamentais?
# 6. Este mapa e seu guia para continuar aprendendo
```
