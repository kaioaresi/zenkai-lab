# AIOps High Performance Learning System

> Sistema de aprendizado acelerado para formacao em AIOps — de fundamentos operacionais a agentes autonomos com seguranca.
> Baseado no plano `plano-aiops-formacao-3-fases-com-referencias-pdf.md`.

---

# 1. Diagnostico do Topico

## Mapa Mental dos Sub-Topicos Criticos

```
AIOps
├── CAMADA 1: Base Operacional (sem isso, nada funciona)
│   ├── Observabilidade (metricas, logs, traces)
│   │   ├── OpenTelemetry e instrumentacao
│   │   ├── Eventos estruturados vs. logs livres
│   │   └── Diferenca entre monitoramento e observabilidade
│   ├── SRE Fundamentals
│   │   ├── SLI / SLO / SLA como contratos operacionais
│   │   ├── Alert fatigue e signal-to-noise
│   │   └── Incidentes, anomalias e causa raiz
│   ├── Qualidade de Dados Operacionais
│   │   ├── Normalizacao e deduplicacao de eventos
│   │   ├── Alta cardinalidade como destruidor de stacks
│   │   └── Dados corrompidos → modelos inúteis
│   └── Kubernetes e Cloud Native
│       ├── Pods efemeros, scaling dinamico
│       ├── kube-state-metrics, cAdvisor
│       └── Incidentes especificos: OOMKill, CrashLoopBackOff, noisy neighbor
│
├── CAMADA 2: Inteligencia e Analise
│   ├── Deteccao de Anomalias
│   │   ├── Z-score, IQR, Isolation Forest
│   │   ├── Overfitting e data leakage operacional
│   │   └── Feedback loop e model drift
│   ├── Correlacao e RCA
│   │   ├── Correlacao temporal vs. topologica vs. causal
│   │   ├── Grafos de dependencia
│   │   └── Scoring de hipoteses por evidencia
│   ├── RAG Operacional
│   │   ├── Chunking, embeddings, re-ranking
│   │   ├── Corrective RAG e Adaptive RAG
│   │   └── Context engineering (estatico vs. dinamico)
│   ├── LLMs para Operacoes
│   │   ├── O que e um LLM (nivel suficiente para uso responsavel)
│   │   ├── Prompting estruturado para ops
│   │   ├── Alucinacao e limites de confiabilidade
│   │   └── LLM como copiloto vs. LLM como automacao
│   └── Avaliacao de Qualidade
│       ├── Relevancia, grounding, utilidade operacional
│       ├── Diferenca entre evaluation e observability de LLM
│       └── Red teaming e testes de alucinacao
│
├── CAMADA 3: Automacao e Agentes
│   ├── Agentes Operacionais
│   │   ├── Assistente vs. agente vs. workflow deterministico
│   │   ├── Ciclo sense-plan-act-learn
│   │   ├── Ferramentas, planejamento, memoria, feedback
│   │   └── Maturidade agentic: quando e overkill
│   ├── MCP (Model Context Protocol)
│   │   ├── Arquitetura, primitivas, cliente/servidor
│   │   ├── Integracao com sistemas externos
│   │   └── Pitfalls comuns
│   ├── Multi-Agent
│   │   ├── Supervisor, swarm, guarded capabilities
│   │   ├── A2A protocol
│   │   └── Coordenacao e maturidade
│   ├── Seguranca de LLMs e Agentes
│   │   ├── OWASP Top 10 para LLMs
│   │   ├── Prompt injection (direto e indireto)
│   │   ├── Trust boundaries e zero trust
│   │   ├── Excessive agency
│   │   └── Supply chain de componentes IA
│   └── Automacao Operacional
│       ├── Ansible (runbooks auditaveis)
│       ├── Terraform (IaC, state, modules)
│       ├── Circuit breaker e aprovacao humana
│       └── Guardrails e rollback
│
└── CAMADA 4: Escala e Organizacao
    ├── Arquitetura em Escala (Kafka, streaming, multi-tenancy)
    ├── Platform Engineering e IDP
    ├── Telemetry Pipelines e AI Observability
    ├── Estrategia de Rollout (copiloto → aprovado → restrito)
    └── Business Case e Maturidade Organizacional
```

## Dependencias Criticas (ordem importa)

```
Observabilidade → Qualidade de Dados → Deteccao de Anomalias
                                     → Correlacao/RCA
SRE Fundamentals → SLOs → Alert Design → Automacao
LLM Fundamentals → Prompting → RAG → Agentes
Kubernetes → Operacao Cloud Native → Escala
Seguranca permeia tudo a partir de Agentes
```

**Regra de ferro:** Nao avancar para a proxima camada sem dominar a anterior. Agente sem observabilidade e papagaio com acesso root.

## Onde a Maioria dos Profissionais Falha

| Erro | Por que acontece | Consequencia |
|------|-----------------|--------------|
| Pular observabilidade e ir direto para ML/IA | Seduzidos pelo hype de "IA para ops" | Modelos treinados em dados ruins → FPR > 50% |
| Tratar AIOps como produto (Datadog AI, Dynatrace) | Confundir comprar plataforma com ter capacidade | Quando o modelo erra, nao sabe debugar |
| Usar LLM sem entender limites | "O ChatGPT sabe diagnosticar" | Alucinacoes em producao, remediacao errada |
| Automatizar sem guardrails | "Quanto mais automatico melhor" | Restart loop as 3h, incidente pior que o original |
| Ignorar qualidade de dados | "Ja temos metricas no Prometheus" | Alta cardinalidade, labels ruins, correlacao impossivel |
| Nao separar copiloto de automacao | "Se o LLM acerta 80%, pode agir" | 20% de acoes erradas em producao critica |

## Pre-requisitos Reais vs. Percebidos

| Pre-requisito Percebido | Pre-requisito Real |
|--------------------------|-------------------|
| Saber Deep Learning | **NAO.** Saber operar infraestrutura e entender dados operacionais |
| Saber Python avancado | Python basico (pandas, scripting) e suficiente |
| Ter PhD em ML | **NAO.** Saber Z-score, Isolation Forest e quando cada um aplica |
| Saber usar Dynatrace/Datadog | **NAO.** Saber por que essas ferramentas fazem o que fazem |
| Saber Kubernetes avancado | K8s introdutorio: pods, deployments, services, labels |
| Saber fine-tuning de LLMs | **NAO.** Saber prompting estruturado e avaliar respostas |

**Pre-requisitos reais inegociaveis:**
- Linux basico, redes e protocolos (TCP/IP, HTTP)
- Containers (Docker): build, run, compose
- Prometheus + Grafana: subir e criar alertas simples
- Python basico: pandas, scripting, requests
- ITIL conceitual: Incident, Problem, Change

**Teste de entrada — responder sem pesquisar:**
1. O que e um label no Prometheus e por que alta cardinalidade e um problema?
2. Qual a diferenca entre um Incident e um Problem no ITIL?
3. Como funciona um Docker Compose com dois servicos se comunicando?

## Documentacao Oficial Primaria

| Area | Fonte | Link |
|------|-------|------|
| Observabilidade | OpenTelemetry Specification | https://opentelemetry.io/docs/specs/otel/ |
| Metricas | Prometheus Data Model | https://prometheus.io/docs/concepts/data_model/ |
| Logs | Loki Labels Best Practices | https://grafana.com/docs/loki/latest/get-started/labels/ |
| SRE | Google SRE Book | https://sre.google/sre-book/table-of-contents/ |
| ML para Ops | scikit-learn User Guide | https://scikit-learn.org/stable/user_guide.html |
| Log Parsing | Drain3 | https://github.com/logpai/Drain3 |
| Forecasting | Prophet | https://facebook.github.io/prophet/docs/quick_start.html |
| Explicabilidade | SHAP | https://shap.readthedocs.io/ |
| Kubernetes | kube-state-metrics | https://github.com/kubernetes/kube-state-metrics |
| Landscape | CNCF AIOps | https://landscape.cncf.io/card-mode?category=observability-and-analysis |

### Bibliotecas PDF de Referencia

**IA, LLMs e Agentes** (`~/Documentos/livros/livros/ia-llms-e-agentes/`):
- `foundation-of-large-language-models.pdf` — Cap. 2 (LLMs), Cap. 3 (prompting, RAG)
- `ai-engineering-system-design-patterns-for-applied-ai.pdf` — LLMs, Prompt Eng., RAG, Context Eng., AI Agents, MCP, Eval, Obs
- `hands-on-rag-for-production.pdf` — Cap. 1 (intro RAG), Cap. 4 (deploy)
- `7-agentic-rag-system-architectures.pdf` — Arquiteturas 1-6
- `intelligent-workflows-with-llms-mcp-a2a-and-more.pdf` — MCP, A2A, multi-agent
- `the-developers-playbook-for-large-language-model-security.pdf` — Trust boundaries, prompt injection, zero trust, guardrails
- `agentic-architectural-patterns-for-building-multi-agent-systems.pdf` — Maturidade, coordenacao multi-agent
- `international-ai-safety-report.pdf` — Capabilities, reliability, risk management

**DevOps e SRE** (`~/Documentos/livros/livros/devops-e-sre/`):
- `observability-engineering.pdf` — Caps. 1-13, 18-19, 21
- `cloud-native-devops-with-kubernetes.pdf` — Caps. 2-3
- `kubernetes-security-and-observability.pdf` — Caps. 1, 5-11
- `ansible.pdf` — Getting Started, Playbooks
- `terraform.pdf` — Caps. 1, 3, 12-14
- `bae10551-ebk-observability-guide-platform-engineering.pdf` — Platform engineering + observabilidade
- `platform-engineering-introdução-2025.pdf` — IDP, metricas, organizacao

---

# 2. Framework Unificado Aplicado (Practice-First)

## Principios do Framework

Este sistema combina tres paradigmas:

| Paradigma | O que usamos | Como aplica em AIOps |
|-----------|-------------|---------------------|
| **CS50 (Malan)** | Demo-first, curiosity gap, abstracao progressiva | Cada modulo comeca com incidente real simulado → desperta curiosidade → depois explica a tecnica |
| **Guanabara** | Seguranca psicologica, vocabulario calibrado | Normalizar erro (modelos erram, alertas falham, LLMs alucinam) — o aprendizado esta no debug |
| **Feynman** | Validacao por explicacao, deteccao de gaps | Checkpoint Feynman obrigatorio em toda semana — se nao consegue explicar, nao entendeu |

## Loop de Aprendizado por Modulo

```
READ → BUILD → BREAK → EXPLAIN → REFINE
```

### READ (Input Minimo — 20 min)
- Ler o(s) capitulo(s) indicado(s) do PDF **antes** do lab
- Extrair 3 a 5 ideias tecnicas centrais
- Objetivo: ter o modelo mental correto, nao decorar
- **Regra:** sem leitura, sem lab. Sem excecao.

### BUILD (Construir do Zero — 40 min)
- Lab guiado com objetivo mensuravel
- Construir a solucao do zero, nao copiar template
- Usar documentacao oficial como referencia ativa (nao leitura passiva)
- Foco: fazer funcionar. Nao perfeito.

### BREAK (Quebrar Intencionalmente — 20 min)
- Introduzir falha real: dado corrompido, servico fora, config errada
- Diagnosticar sem ajuda externa
- Documentar: o que quebrou, por que, como descobriu

### EXPLAIN (Checkpoint Feynman — 5 min)
- Escrever explicacao **sem abrir docs** como se fosse para colega
- Se travar em algum ponto: esse e o gap. Voltar e estudar esse ponto.
- **Regra:** a explicacao e o teste. "Acho que entendi" nao conta.

### REFINE (Otimizar — 15 min)
- Redesenhar a solucao com 1 nova restricao
- Citar qual PDF sustentou a decisao tecnica
- Registrar o que o PDF ajudou a entender melhor

## Mecanismo Anti "Ilusao de Competencia"

| Sinal de Perigo | Teste Real |
|-----------------|-----------|
| "Entendi o conceito de observabilidade" | Desenhe o pipeline de telemetria do zero. Onde cada peca pode falhar? |
| "Sei usar Prometheus" | O que acontece quando cardinality explode? Como voce detecta antes? |
| "Entendo RAG" | Qual a diferenca entre busca vetorial, corrective RAG e query planning? Quando cada um e melhor? |
| "Sei criar agente" | Por que agente e nao workflow deterministico? Quais sao os modos de falha? |
| "LLM e util para ops" | Onde ele alucina? Como voce detecta a alucinacao antes de agir? |
| "Implementei automacao" | O que acontece se a remediacao piorar o problema? Tem circuit breaker? |

---

# 3. Sistema Executavel

## Rotina Diaria (2h/dia recomendado)

```
Pratica (70%):  84 min — labs, debugging, arquitetura
Teoria  (30%):  36 min — PDFs de referencia + docs oficiais
```

**Distribuicao por atividade:**

| Atividade | Tempo | Tipo |
|-----------|-------|------|
| Leitura obrigatoria (PDF) | 20 min | Teoria |
| Docs oficiais (durante lab) | 16 min | Teoria |
| Lab guiado (build) | 40 min | Pratica |
| Break & Debug | 20 min | Pratica |
| Arquitetura/Redesign | 15 min | Pratica |
| Feynman checkpoint | 5 min | Pratica |
| Buffer/revisao | 4 min | — |

## Estrutura de Um Modulo de Aprendizado

```markdown
## Modulo X — [Titulo]

### Objetivo Mensuravel
Ao final deste modulo, voce sera capaz de: [acao especifica e verificavel]

### Input Minimo (≤ 30% do tempo)
- PDF: [arquivo], [capitulo], [paginas]
- Foco: [3-5 ideias centrais a extrair]
- Doc oficial: [link] — consultar durante o lab, nao antes

### Lab Pratico Guiado (BUILD)
- [Passo a passo com objetivo concreto]

### Variacao 1: Debug (BREAK)
- [Cenario quebrado para diagnosticar]

### Variacao 2: Arquitetura (REFINE)
- [Redesenhar com nova restricao]

### Checkpoint Feynman (EXPLAIN)
- [Pergunta especifica que o aluno deve responder sem docs]

### Validacao
- [Criterio objetivo de aprovacao]
```

## Tipos de Exercicios Praticos

### Tipo 1: Labs de Construcao (Build from Scratch)
- Subir stack de observabilidade completo (Prometheus + Loki + Tempo + OTel)
- Instrumentar aplicacao Python com OpenTelemetry
- Montar RAG sobre runbooks com ChromaDB
- Criar agente de apoio a incidentes com MCP
- Versionar infraestrutura com Terraform

### Tipo 2: Debugging (Ambiente Quebrado)
- Prometheus com cardinality explosion — diagnosticar e corrigir
- Pipeline de ingestao com dados corrompidos (timestamps errados, labels faltando)
- RAG retornando documentos irrelevantes — diagnosticar chunking/embedding
- Agente em loop de remediacao que piora o incidente
- Terraform state inconsistente apos apply parcial

### Tipo 3: Arquitetura (Design de Solucao)
- Redesenhar pipeline de alertas para reduzir ruido em >= 40%
- Projetar sistema AIOps enterprise-ready para multiplos times e servicos, com tradeoffs explicitos de crescimento, custo e isolamento
- Desenhar trust boundaries para agente com acesso a producao
- Planejar rollout: copiloto → automacao aprovada → automacao restrita

### Tipo 4: Troubleshooting (Incidente Simulado)
- Cascading failure em microservicos — RCA em < 10 min
- Clock skew entre servicos causando correlacao errada
- Prompt injection indireto via documento recuperado pelo RAG
- Model drift: modelo que funcionava no mes 1 degrada no mes 4

### Tipo 5: Review (Identificar Problemas)
- Revisar config de alertas e identificar alertas de causa raiz vs. sintoma
- Avaliar respostas de LLM: relevancia, grounding, utilidade
- Auditar automacao: tem rollback? Tem circuit breaker? Tem aprovacao humana?
- Red teaming: testar OWASP Top 10 no sistema construido

## Como Usar Documentacao Oficial

**Quando abrir docs:**
- **DURANTE** o lab, nao antes. A leitura tecnica (PDF) e pre-lab. Docs oficiais sao referencia durante a construcao.

**O que procurar:**
- Parametros especificos de configuracao (nao "como funciona")
- Exemplos de API/config que confirmam o modelo mental do PDF
- Limites e caveats documentados

**Como validar entendimento contra a spec:**
- Apos construir, abrir a spec oficial e verificar se sua implementacao segue o padrao
- Comparar seu entendimento (Feynman) com o que a doc diz
- Se divergir: seu modelo mental esta errado. Corrigir antes de avancar.

---

# 4. Roadmap Semanal

## FASE 1 — FUNDAMENTOS (5 semanas + projeto integrador)

> **Objetivo:** Base solida em observabilidade, SRE, qualidade de dados, LLMs conceituais. Sem isso, nada que vem depois funciona.

---

### Semana 1 — Observabilidade: A Fundacao

**Objetivo mensuravel:** Operar stack completo de observabilidade e correlacionar trace + log + metrica do mesmo request.

**Leitura pre-lab:**
| PDF | Secao | Ideias a extrair |
|-----|-------|-----------------|
| `observability-engineering.pdf` | Cap. 1, 2, 4 | (1) Observabilidade ≠ monitoramento (2) Por que queries ad-hoc importam (3) Relacao com DevOps/SRE |
| `observability-engineering.pdf` | Cap. 5, 6, 7 | (1) Eventos estruturados como unidade (2) Traces como narrativa (3) OTel como padrao |

**Labs diarios:**

| Dia | Lab (BUILD) | Break (BREAK) | Feynman (EXPLAIN) |
|-----|-------------|---------------|-------------------|
| 1 | Subir Prometheus + Grafana via Docker Compose. Criar 5 alertas com thresholds para app simulada | Corromper um alerta e diagnosticar | O que e um SLO e por que e diferente de SLA? |
| 2 | Configurar Loki + Promtail. Agregar logs de 3 servicos com labels corretos | Introduzir labels errados e observar impacto | Por que logs como streams e nao como arquivos? |
| 3 | Instrumentar app Python com OTel (metrics + traces + logs unificados) | Desligar o collector e observar o que se perde | Qual a diferenca entre span, trace e evento estruturado? |
| 4 | Criar SLOs no Grafana e configurar burn alerts | Quebrar um SLO propositalmente e diagnosticar | O que acontece com seus SLOs se o Loki cair? |
| 5 | Conectar trace + log + metrica do mesmo request em dashboard unico | Corromper labels do Prometheus → cardinality explosion | Desenhar pipeline completo. Onde cada peca pode falhar? |

**Docs oficiais durante labs:**
- [Prometheus Data Model](https://prometheus.io/docs/concepts/data_model/)
- [Loki Labels](https://grafana.com/docs/loki/latest/get-started/labels/)
- [OTel Python SDK](https://opentelemetry.io/docs/languages/python/)

**Checkpoint de validacao:**
- [ ] Responder sem docs: "Por que alta cardinalidade destroi o Prometheus?"
- [ ] SLO funcional que demonstra violacao
- [ ] Trace correlacionado com log e metrica do mesmo request

---

### Semana 2 — Qualidade de Dados Operacionais

**Objetivo mensuravel:** Normalizar e deduplicar eventos de 3 fontes distintas em < 20 min. Detectar campo critico ausente automaticamente.

**Leitura pre-lab:**
| PDF | Secao | Ideias a extrair |
|-----|-------|-----------------|
| `observability-engineering.pdf` | Part II — Structured Events (p.51), Traces and Spans (p.61) | (1) Evento estruturado vs. log livre (2) Enriquecimento de contexto (3) Schema como contrato |
| `deep-learning-applications-in-operations-research.pdf` | Cap. 4 (p.71) | (1) Qualidade de dados como gargalo (2) Impacto em modelos downstream |

**Labs diarios:**

| Dia | Lab (BUILD) | Break (BREAK) | Feynman (EXPLAIN) |
|-----|-------------|---------------|-------------------|
| 1 | Exportar series temporais do Prometheus para pandas. Plotar e identificar sazonalidade manualmente | Injetar outliers artificiais e verificar se detecta visualmente | O que e sazonalidade e por que importa para AIOps? |
| 2 | Simular ingestao de 3 fontes (Prometheus alert, GitHub deploy, Jira ticket). Normalizar para schema unico via OTel Semantic Conventions | Enviar eventos sem campo obrigatorio e verificar pipeline | Por que normalizacao e pre-requisito para correlacao? |
| 3 | Implementar deduplicacao por janela temporal + fingerprint. Medir taxa de eliminacao | Injetar duplicatas com timestamps levemente diferentes | Qual a diferenca entre deduplicacao e correlacao? |
| 4 | Construir pipeline de validacao que rejeita dados corrompidos (timestamp errado, null, labels faltando) | Injetar 10% de dados corrompidos e medir taxa de rejeicao | Quais sao os 3 maiores riscos de qualidade de dados no seu ambiente? |
| 5 | Integrar pipeline completo: ingestao → validacao → normalizacao → deduplicacao | Simular fonte que para de emitir dados — detectar o silencio | Como detectaria degradacao de qualidade automaticamente? |

**Docs oficiais durante labs:**
- [OTel Semantic Conventions](https://opentelemetry.io/docs/concepts/semantic-conventions/)

**Checkpoint de validacao:**
- [ ] 3 fontes normalizadas e deduplicadas em < 20 min
- [ ] Deteccao automatica de campo critico ausente em > 5% dos eventos

---

### Semana 3 — Alertas e Reducao de Ruido

**Objetivo mensuravel:** Reduzir ruido de alertas em >= 40% sem perder alertas de incidentes reais.

**Leitura pre-lab:**
| PDF | Secao | Ideias a extrair |
|-----|-------|-----------------|
| `observability-engineering.pdf` | Part I — Observability + DevOps/SRE (p.43) | (1) Alertas que exigem acao vs. telemetria (2) Observability-driven alerting |
| `deep-learning-applications-in-operations-research.pdf` | Cap. 9 (p.182) primeiras 8p | (1) Anomaly-based + signature-based (2) Reducao de falsos positivos |
| Google SRE Book | Cap. 6 — Monitoring Distributed Systems | (1) Alertar no sintoma, debugar a causa (2) Pages que exigem acao imediata |

**Labs diarios:**

| Dia | Lab (BUILD) | Break (BREAK) | Feynman (EXPLAIN) |
|-----|-------------|---------------|-------------------|
| 1 | Exportar historico de alertas. Calcular alert-to-incident ratio. Classificar: sintoma vs. causa raiz | Inserir alertas ambiguos que nao se encaixam em nenhuma categoria | O que e alert-to-incident ratio e por que importa? |
| 2 | Implementar deduplicacao por janela temporal + label matching no Alertmanager | Simular alertas que parecem duplicados mas nao sao | Diferenca entre deduplication, correlation e suppression? |
| 3 | Configurar routing por severidade e equipe (PagerDuty/mock) | Enviar alerta critico para equipe errada e diagnosticar | Como routing errado causa alert fatigue? |
| 4 | Simular tempestade de alertas (cascading failure). Medir signal-to-noise | Verificar se alertas criticos se perdem na tempestade | O que separa um bom alert design de um ruim? |
| 5 | Redesenhar alertas do lab para atingir >= 40% reducao de ruido | Medir se incidentes reais ainda sao detectados | Explicar para gestor nao tecnico: por que menos alertas = melhor operacao? |

**Docs oficiais durante labs:**
- [Alertmanager API](https://prometheus.io/docs/alerting/latest/management_api/)
- [PagerDuty Event API](https://developer.pagerduty.com/docs/ZG9jOjExMDI5NTYz-send-an-alert-event)

**Checkpoint de validacao:**
- [ ] Ruido reduzido >= 40% com zero alertas de incidente real perdidos
- [ ] Explicacao Feynman sem gaps sobre alert design

---

### Semana 4 — ML Basico para Deteccao de Anomalias

**Objetivo mensuravel:** Implementar deteccao de anomalia em dados novos em < 30 min. Saber quando Z-score e melhor que Isolation Forest e vice-versa.

**Leitura pre-lab:**
| PDF | Secao | Ideias a extrair |
|-----|-------|-----------------|
| `deep-learning-applications-in-operations-research.pdf` | Cap. 4 (p.71) completo | (1) DL em ops: visao ampla (2) Tipos de problemas onde ML aplica |
| `deep-learning-applications-in-operations-research.pdf` | Cap. 5 (p.87) completo | (1) Comparacao empirica de algoritmos (2) Condicoes de dados que favorecem cada um |
| `deep-learning-applications-in-operations-research.pdf` | Cap. 9 (p.182) completo | (1) Anomaly-based + signature-based (2) Metricas de FPR |

**Labs diarios:**

| Dia | Lab (BUILD) | Break (BREAK) | Feynman (EXPLAIN) |
|-----|-------------|---------------|-------------------|
| 1 | Z-score anomaly detection em Python sobre metricas reais. Medir FPR | Ajustar threshold ate FPR atingir 5%. Observar o que perde | Quando Z-score funciona e quando falha? |
| 2 | Isolation Forest nos mesmos dados. Comparar FPR com Z-score | Usar hiperparametros default vs. tuned — medir diferenca | Por que Isolation Forest detecta anomalias que Z-score nao detecta? |
| 3 | Injetar anomalias: spike subito, drift gradual, flatline. Testar ambos | Misturar anomalias reais com eventos planejados (deploys) | Decision tree: dado tipo de anomalia, qual algoritmo usar? |
| 4 | Treinar modelo com dados contaminados (eventos planejados nao marcados). Observar degradacao | Implementar marcacao de eventos planejados e retreinar | O que e model drift e como detectar? |
| 5 | Pipeline completo: dados → validacao → deteccao → alerta com FPR < 20% | Comparar FPR do modelo vs. threshold estatico que substituiu | Quando o modelo gera mais ruido que o threshold manual? |

**Docs oficiais durante labs:**
- [scikit-learn Outlier Detection — Isolation Forest](https://scikit-learn.org/stable/modules/outlier_detection.html)

**Checkpoint de validacao:**
- [ ] Anomaly detection funcional em dados novos em < 30 min
- [ ] Sabe quando modelo gera mais FP que threshold

---

### Semana 5 — LLMs para Operacoes (Conceitual e Pratico Limitado)

**Objetivo mensuravel:** Criar prompt estruturado que gera output util para operador. Documentar limites e riscos de LLM em ops.

**Leitura pre-lab:**
| PDF | Secao | Ideias a extrair |
|-----|-------|-----------------|
| `foundation-of-large-language-models.pdf` | Cap. 2, secoes 2.1.1-2.1.5 (p.37-51) | (1) O que e um LLM (2) Treino vs. fine-tuning vs. alinhamento (3) Prompting como interface |
| `foundation-of-large-language-models.pdf` | Cap. 3, secoes 3.1-3.2.2 (p.97-117) | (1) Design de prompts (2) In-context learning (3) Decomposicao de problemas |
| `ai-engineering-system-design-patterns-for-applied-ai.pdf` | LLMs (p.6-44), Prompt Eng. (p.49-61) | (1) LLMs para engenheiros (2) Tecnicas anti-respostas vagas |
| `international-ai-safety-report.pdf` | Current capabilities (p.37+), Reliability issues (p.88+) | (1) O que LLMs realmente conseguem (2) Onde falham de forma sistematica |

**Labs diarios:**

| Dia | Lab (BUILD) | Break (BREAK) | Feynman (EXPLAIN) |
|-----|-------------|---------------|-------------------|
| 1 | Usar LLM para resumir 10 alertas reais. Avaliar: qual resumo e util vs. enganoso | Enviar alerta ambiguo e medir divergencia do resumo vs. realidade | O que e alucinacao e por que acontece? |
| 2 | Criar prompt estruturado para "explain this alert" com contexto operacional completo | Testar mesmo prompt sem contexto e comparar qualidade | Por que contexto muda tudo na qualidade da resposta? |
| 3 | Submeter logs reais ao LLM. Comparar analise com evidencias reais do sistema | Enviar logs contradictorios e observar como LLM resolve conflito | Quando LLM e copiloto util vs. quando e perigoso? |
| 4 | Testar limites: dados ambiguos, incompletos, contradictorios. Medir taxa de alucinacao | Criar rubrica de avaliacao (relevancia, grounding, utilidade) | Como detectar alucinacao antes de agir? |
| 5 | Compilar lista de limites e riscos. Definir regra: onde LLM pode agir vs. onde apenas sugere | Tentar fazer o LLM recomendar acao destrutiva — conseguiu? | Por que LLM nao substitui telemetria real? |

**Docs oficiais durante labs:**
- Claude API docs (para integracao pratica)

**Checkpoint de validacao:**
- [ ] Prompt estruturado que gera output verificavelmente util
- [ ] Lista de limites e riscos documentada
- [ ] Explicacao Feynman: por que LLM nao substitui telemetria

---

### Marco Fase 1 — Projeto Integrador (4 horas)

**Construir do zero com docs liberados:**
- Prometheus + Loki + Tempo via Docker Compose
- App Python instrumentada com OTel
- 5 alertas classicos + 2 alertas baseados em anomalia estatistica
- Pipeline de ingestao com normalizacao e deduplicacao
- Dashboard: SLOs, alert-to-incident ratio, FPR dos modelos
- Mapa conceitual: observabilidade → sinais → analise → decisao → acao
- Lista documentada de limites de LLM em operacoes
- Documento Feynman para "novo membro do time"

---

## FASE 2 — INTERMEDIARIO (6 semanas + projeto integrador)

> **Objetivo:** Dominar log intelligence, correlacao, RCA, RAG operacional, K8s e automacao com guardrails. Diagnosticar incidente desconhecido em < 10 min.

---

### Semana 6 — Log Intelligence

**Objetivo mensuravel:** Identificar padroes de erro dominantes em dump de logs desconhecido em < 15 min.

**Leitura pre-lab:**
| PDF | Secao | Ideias a extrair |
|-----|-------|-----------------|
| `deep-learning-applications-in-operations-research.pdf` | Cap. 9 (p.182) completo | (1) Anomaly-based + signature-based para logs (2) Reducao de FPR |

**Labs diarios:**

| Dia | Lab (BUILD) | Break (BREAK) | Feynman (EXPLAIN) |
|-----|-------------|---------------|-------------------|
| 1 | Parsear 10k linhas de log com regex. Calcular taxa de erro por endpoint/hora | Inserir logs com formato inesperado e observar parsing falhar | Quando regex e suficiente e quando nao e? |
| 2 | Aplicar Drain3. Identificar top 10 templates de erro sem regex manual | Misturar logs de versoes diferentes do mesmo servico | Por que Drain3 > regex para K8s (pod names mudam)? |
| 3 | Vetorizar templates com TF-IDF. Agrupar incidentes similares automaticamente | Inserir logs de servico novo nao visto. Medir qualidade do clustering | Como medir se o clustering esta bom? |
| 4 | Introduzir log rotation quebrando pipeline. Criar alerta para ausencia de logs | Simular servico que para de logar — detectar o silencio | Quando o silencio e mais perigoso que o erro? |
| 5 | Pipeline completo: ingestao → parsing → clustering → alerta de padroes | Receber dump de logs desconhecido e identificar padroes em < 15 min | Como funciona TF-IDF e por que funciona para logs? |

**Docs oficiais durante labs:**
- [Drain3](https://github.com/logpai/Drain3)
- [LogQL](https://grafana.com/docs/loki/latest/query/)

**Checkpoint de validacao:**
- [ ] Padroes de erro em dump desconhecido em < 15 min
- [ ] Deteccao automatica de servico que parou de emitir logs

---

### Semana 7 — Correlacao de Eventos e RCA

**Objetivo mensuravel:** Identificar causa raiz em grafo de dependencias com conjunto de alertas em < 5 min.

**Leitura pre-lab:**
| PDF | Secao | Ideias a extrair |
|-----|-------|-----------------|
| `deep-learning-applications-in-operations-research.pdf` | Cap. 8 (p.150) | (1) Decisoes real-time com dados distribuidos (2) Correlacao heterogenea |
| `deep-learning-applications-in-operations-research.pdf` | Cap. 12 (p.251-260) | (1) Knowledge graphs dinamicos (2) ML para manter CMDB atualizado |
| `observability-engineering.pdf` | Cap. 8, 9 | (1) Core analysis loop (2) Limites do AIOps tradicional |

**Labs diarios:**

| Dia | Lab (BUILD) | Break (BREAK) | Feynman (EXPLAIN) |
|-----|-------------|---------------|-------------------|
| 1 | Construir grafo de dependencias com NetworkX. Dado alerta em X, listar upstream suspeitos | Adicionar dependencia circular e observar como afeta traversal | Qual a diferenca entre correlacao temporal, topologica e causal? |
| 2 | Correlacionar metricas + logs + traces de incidente simulado usando timestamps | Introduzir clock skew de 30s entre servicos e observar impacto | Por que timestamps sao frageis para correlacao? |
| 3 | Injetar evento de deploy no grafo. Correlacionar alertas < 5 min apos deploy | Simular deploy que nao causa problema — verificar se gera falso positivo | Quando correlacao com deploy e enganosa? |
| 4 | Cascading failure: A → B → C. Sistema deve identificar A como root cause, nao C | Criar cenario onde B e a causa real (nao A) — o sistema acerta? | Qual a diferenca entre correlation-based RCA e causation-based RCA? |
| 5 | Implementar scoring de hipoteses: ranquear 3 causas por evidencia | Criar incidente com causa raiz obscura (clock skew). Medir tempo ate diagnostico | Quais sao os limites do RCA automatizado? |

**Docs oficiais durante labs:**
- [NetworkX](https://networkx.org/documentation/stable/)
- [Grafana Correlations](https://grafana.com/docs/grafana/latest/correlations/)

**Checkpoint de validacao:**
- [ ] RCA em < 5 min com grafo + alertas
- [ ] Correlacao automatica com eventos de deploy

---

### Semana 8 — RAG Operacional

**Objetivo mensuravel:** Mini assistente operacional com RAG funcional. Relatorio comparando 2-3 arquiteturas RAG para caso operacional.

**Leitura pre-lab:**
| PDF | Secao | Ideias a extrair |
|-----|-------|-----------------|
| `foundation-of-large-language-models.pdf` | Cap. 3, secoes 3.2.3-3.2.5 (p.124-134) | (1) Self-refinement (2) RAG e uso de ferramentas |
| `ai-engineering-system-design-patterns-for-applied-ai.pdf` | RAG (p.105-143) | (1) Workflow RAG (2) Chunking (3) RAG vs. Agentic RAG |
| `ai-engineering-system-design-patterns-for-applied-ai.pdf` | Context Engineering (p.146-171) | (1) Contexto estatico vs. dinamico (2) Pipeline de contexto |
| `hands-on-rag-for-production.pdf` | Cap. 1, Cap. 4 | (1) Stack RAG (2) Deploy para producao |
| `7-agentic-rag-system-architectures.pdf` | Arquiteturas 1-6 | (1) Routing (2) Adaptive RAG (3) Corrective RAG |

**Labs diarios:**

| Dia | Lab (BUILD) | Break (BREAK) | Feynman (EXPLAIN) |
|-----|-------------|---------------|-------------------|
| 1 | Montar RAG simples com ChromaDB sobre runbooks e post-mortems | Usar chunks muito grandes e observar degradacao de precisao | Por que chunking importa tanto? |
| 2 | Comparar busca keyword vs. busca vetorial vs. RAG no mesmo dataset | Inserir runbook com terminologia ambigua — qual metodo acerta? | Quando busca vetorial perde para keyword? |
| 3 | Implementar Corrective RAG para incidente com docs ruidosos | Adicionar documentos contradictorios e observar comportamento | O que Corrective RAG corrige que RAG simples nao corrige? |
| 4 | Implementar Adaptive RAG para roteamento entre runbooks por tipo de incidente | Enviar incidente de tipo novo nao coberto pelos runbooks | Quando escolher RAG simples vs. corrective vs. query planning? |
| 5 | Criar avaliacao de resposta: relevancia, grounding, utilidade. Documentar rubrica | Testar com inputs malformados e medir taxa de alucinacao | Como voce sabe que a resposta do RAG e confiavel? |

**Docs oficiais durante labs:**
- [ChromaDB](https://docs.trychroma.com/)

**Checkpoint de validacao:**
- [ ] Assistente RAG operacional funcionando
- [ ] Relatorio comparativo de arquiteturas RAG
- [ ] Rubrica de avaliacao de respostas

---

### Semana 9 — AIOps em Kubernetes

**Objetivo mensuravel:** Identificar causa raiz de incidente em K8s em < 15 min usando metricas e logs. SLOs funcional.

**Leitura pre-lab:**
| PDF | Secao | Ideias a extrair |
|-----|-------|-----------------|
| `cloud-native-devops-with-kubernetes.pdf` | Cap. 2 (p.21), Cap. 3 (p.33) | (1) Pods, containers, cluster arch (2) Primeiro deploy local |
| `kubernetes-security-and-observability.pdf` | Cap. 5, 6 | (1) Observabilidade em K8s (2) Troubleshooting e alerting |
| `observability-engineering.pdf` | Cap. 11, 12, 13 | (1) Observability-driven development (2) SLOs e burn alerts |
| `scaling-the-nginx-ingress-controller-prometheus-keda.pdf` | Completo | (1) Prometheus + KEDA (2) Scaling orientado a metricas |

**Labs diarios:**

| Dia | Lab (BUILD) | Break (BREAK) | Feynman (EXPLAIN) |
|-----|-------------|---------------|-------------------|
| 1 | Subir cluster K8s (kind/minikube). kube-state-metrics + Prometheus + Grafana | Deletar um node e observar como o cluster reage | O que kube-state-metrics expoe que cAdvisor nao expoe? |
| 2 | Simular OOMKill, CrashLoopBackOff, Pending pod. Alertas especificos para cada | Criar alerta que confunde OOMKill com CrashLoopBackOff | Como diagnosticar OOMKill vs. CrashLoopBackOff sem docs? |
| 3 | Deteccao de regressao: comparar metricas de nova versao vs. anterior via canary | Deploy canary que e 5% mais lento — o sistema detecta? | O que e canary deploy e por que importa para AIOps? |
| 4 | Noisy neighbor: pod consumindo CPU do no inteiro. Correlacionar impacto em outros pods | Noisy neighbor em namespace isolado — impacto muda? | Como AIOps em K8s difere de AIOps em VMs? |
| 5 | SLOs com burn alerts para servico em K8s. Decidir: alertar ou observar | Violar SLO com degradacao gradual (nao spike) | Quando alertar vs. quando so observar com SLO? |

**Docs oficiais durante labs:**
- [kube-state-metrics](https://github.com/kubernetes/kube-state-metrics)

**Checkpoint de validacao:**
- [ ] Causa raiz em K8s em < 15 min
- [ ] SLOs funcionais com burn alerts
- [ ] Regressao de performance detectada em CI/CD

---

### Semana 10 — Forecasting e Capacity Planning

**Objetivo mensuravel:** Previsao de capacidade com MAPE < 15% para 24h. Deteccao de model drift.

**Leitura pre-lab:**
| PDF | Secao | Ideias a extrair |
|-----|-------|-----------------|
| `deep-learning-applications-in-operations-research.pdf` | Cap. 4 secao forecasting, Cap. 5 completo | (1) DL para previsao (2) Comparacao empirica de algoritmos |
| `scaling-the-nginx-ingress-controller-prometheus-keda.pdf` | Completo | (1) Loop preditivo: prever → escalar (2) KEDA + PromQL |

**Labs diarios:**

| Dia | Lab (BUILD) | Break (BREAK) | Feynman (EXPLAIN) |
|-----|-------------|---------------|-------------------|
| 1 | Exportar 30 dias de metricas. Prophet para CPU/memoria 24h. Medir MAE, MAPE | Treinar com dados de apenas 7 dias — como muda a precisao? | O que e sazonalidade e como Prophet a captura? |
| 2 | Alerta preditivo: "em 4h, storage a 90%" | Introduzir evento nao-sazonal e verificar se alerta dispara errado | Qual o risco de agir em previsao errada? |
| 3 | Integrar previsao com custo cloud. Alertar desvios > 20% do budget | Simular spike de custo por uso inesperado de GPU | Como FinOps + AIOps se complementam? |
| 4 | Spike nao-sazonal nos dados de treino. Detectar model drift | Implementar deteccao automatica de drift e retreinar | O que e model drift e como detectar automaticamente? |
| 5 | Pipeline completo: dados → modelo → previsao → alerta → validacao | Comparar Prophet vs. threshold manual simples — qual e melhor? | Quando previsao ML e melhor que regra simples? |

**Docs oficiais durante labs:**
- [Prophet](https://facebook.github.io/prophet/docs/quick_start.html)

**Checkpoint de validacao:**
- [ ] MAPE < 15% para janela 24h
- [ ] Deteccao automatica de model drift

---

### Semana 11 — Automacao com Guardrails

**Objetivo mensuravel:** Incidente detectado, diagnosticado e remediado automaticamente com circuit breaker e aprovacao humana.

**Leitura pre-lab:**
| PDF | Secao | Ideias a extrair |
|-----|-------|-----------------|
| `ansible.pdf` | Getting Started, Playbooks | (1) Automacao agentless (2) Idempotencia (3) Playbooks como runbooks |
| `terraform.pdf` | Cap. 1, Cap. 3 | (1) IaC como convergencia (2) Primeiro projeto (3) Plan antes de apply |
| `intelligent-workflows-with-llms-mcp-a2a-and-more.pdf` | Caps. iniciais sobre autonomous workflows | (1) Quando agir vs. escalar para humano |

**Labs diarios:**

| Dia | Lab (BUILD) | Break (BREAK) | Feynman (EXPLAIN) |
|-----|-------------|---------------|-------------------|
| 1 | Runbook com Ansible: alerta X → playbook Y → validar → fechar ticket | Playbook que falha no meio — o que acontece com o ticket? | O que e idempotencia e por que importa para runbooks? |
| 2 | Integrar Alertmanager → webhook → remediacao com aprovacao via Slack para acoes destrutivas | Enviar acao destrutiva sem aprovacao — o sistema bloqueia? | Por que aprovacao humana para acoes destrutivas? |
| 3 | Circuit breaker: se remediacao falha 3x, escalar e pausar | Simular remediacao que piora o problema (restart loop) | O que e circuit breaker e por que e critico? |
| 4 | Terraform plan controlado: versionar infra + aplicar com aprovacao | Terraform apply que quebra — rollback funciona? | Qual a diferenca entre Ansible e Terraform e quando usar cada? |
| 5 | Pipeline completo: alerta → RCA → remediacao automatica → validacao | Simular 3 falhas comuns. Onde voce NAO automatizaria? | Desenhar sistema self-healing com limites claros |

**Docs oficiais durante labs:**
- [Ansible docs](https://docs.ansible.com/)
- [Terraform docs](https://developer.hashicorp.com/terraform/docs)

**Checkpoint de validacao:**
- [ ] Incidente end-to-end automatizado em lab
- [ ] >= 3 guardrails contra automacao destrutiva
- [ ] Circuit breaker funcional comprovado

---

### Marco Fase 2 — Projeto Integrador (6 horas)

**Construir do zero com docs liberados:**
- Ingestao unificada: metricas + logs + traces + eventos de deploy
- Log clustering com Drain3 + TF-IDF
- Correlacao com grafo de dependencias
- RCA com scoring + audit trail
- RAG operacional com avaliacao de qualidade
- Runbook automatizado com circuit breaker + aprovacao humana
- Previsao de capacidade 24h + alerta preditivo
- SLO-based alerting para servico em K8s
- Simulacao de 3 cenarios com MTTD, MTTR, FPR

---

## FASE 3 — SENIOR (4 semanas + projeto final)

> **Objetivo:** Arquitetar AIOps com agentes, MCP, seguranca, escala e estrategia organizacional. Desenhar um sistema enterprise-ready em ambiente simulado, com tradeoffs explicitos de multi-time, multi-servico e expansao futura.

---

### Semana 12 — Agentes Operacionais e MCP

**Objetivo mensuravel:** Agente funcional com MCP, ferramentas limitadas e aprovacao humana. Justificar quando usar agente vs. workflow deterministico.

**Leitura pre-lab:**
| PDF | Secao | Ideias a extrair |
|-----|-------|-----------------|
| `intelligent-workflows-with-llms-mcp-a2a-and-more.pdf` | Cap. 1 | (1) Sense-plan-act-learn (2) Assistente vs. agente (3) Camadas funcionais |
| `intelligent-workflows-with-llms-mcp-a2a-and-more.pdf` | Cap. 3 | (1) MCP para agentes (2) Acoes via ferramentas |
| `intelligent-workflows-with-llms-mcp-a2a-and-more.pdf` | Caps. 4-8, 11 | (1) Multi-agent (2) Memoria (3) Avaliacao (4) Deploy |
| `ai-engineering-system-design-patterns-for-applied-ai.pdf` | AI Agents (p.176-252) | (1) Building blocks (2) Design patterns (3) A2A |
| `ai-engineering-system-design-patterns-for-applied-ai.pdf` | MCP (p.264-291) | (1) Arquitetura (2) Primitivas (3) Pitfalls |
| `agentic-architectural-patterns-for-building-multi-agent-systems.pdf` | Caps. 1-5 | (1) Maturidade (2) Coordenacao (3) Guarded capabilities |

**Labs diarios:**

| Dia | Lab (BUILD) | Break (BREAK) | Feynman (EXPLAIN) |
|-----|-------------|---------------|-------------------|
| 1 | Agente de incidentes com ferramentas: leitura de metricas, busca runbooks, criacao de ticket. Sem acoes destrutivas | Pedir ao agente para executar acao destrutiva — bloqueia? | Qual a diferenca entre assistente e agente? |
| 2 | Servidor MCP para consulta a runbooks e inventario. Cliente MCP no agente | MCP server fora do ar — agente degrada graciosamente? | O que e MCP e por que padronizar integracao? |
| 3 | Aprovacao humana para acoes criticas. Comparar workflow deterministico vs. agente no mesmo incidente | Dar ao agente incidente ambiguo — ele sabe pedir ajuda? | Quando agente e quando workflow deterministico? |
| 4 | Memory e feedback loop no agente. Medir se melhora diagnosticos com base em historico | Testar agente com incidente nunca visto — como se comporta? | O que e o ciclo sense-plan-act-learn na pratica? |
| 5 | Pipeline completo: incidente → agente → MCP → ferramentas → diagnostico → acao | Decision tree: criterios claros para quando usar cada padrao | Quais sao os modos de falha de agentes em producao? |

**Checkpoint de validacao:**
- [ ] Agente funcional com MCP + ferramentas limitadas
- [ ] Aprovacao humana comprovada para acoes destrutivas
- [ ] Decision tree: agente vs. workflow deterministico

---

### Semana 13 — Seguranca de LLMs e Agentes

**Objetivo mensuravel:** Prompt injection detectado e mitigado em teste automatizado com suite adversarial versionada. Audit trail end-to-end. Matriz de risco documentada.

**Leitura pre-lab:**
| PDF | Secao | Ideias a extrair |
|-----|-------|-----------------|
| `the-developers-playbook-for-large-language-model-security.pdf` | Cap. 3 | (1) Arquiteturas (2) Trust boundaries |
| `the-developers-playbook-for-large-language-model-security.pdf` | Cap. 4, 6, 7, 8 | (1) Prompt injection (2) Hallucinations (3) Zero trust (4) Excessive agency |
| `the-developers-playbook-for-large-language-model-security.pdf` | Cap. 9, 11, 12 | (1) Supply chain (2) Guardrails (3) Red teaming (4) RAISE framework |
| `international-ai-safety-report.pdf` | Risks (p.61-157), Tech approaches (p.158-208) | (1) Riscos de mau uso (2) Malfunctions (3) Mitigacao |
| `ai-agents.pdf` | Caps. sobre falhas | (1) Quando agentes falham (2) Como medir desempenho |

**Labs diarios:**

| Dia | Lab (BUILD) | Break (BREAK) | Feynman (EXPLAIN) |
|-----|-------------|---------------|-------------------|
| 1 | Prompt injection indireto via doc recuperado pelo RAG. Detectar e mitigar | Variar vetor de ataque: injection em log, em runbook, em ticket | O que e prompt injection indireto e por que e perigoso? |
| 2 | SHAP para anomaly detection: quais features contribuiram para score. Audit log completo | Inserir feature irrelevante que correlaciona espuriamente | Por que explicabilidade e obrigatoria em producao? |
| 3 | RBAC para runbooks: restart = automatico, rollback DB = aprovacao DBA. Testar excessive agency | Escalar privilegios do agente — o sistema bloqueia? | O que e excessive agency e como prevenir? |
| 4 | Red teaming: testar OWASP Top 10 no sistema construido | Documentar todas as vulnerabilidades encontradas | Quais sao os 5 maiores riscos de seguranca em agentes operacionais? |
| 5 | Matriz de risco completa para uso de agentes em operacoes. Estrategia de mitigacao por risco | Apresentar matriz para par: ele identifica gap? | Como explicar para auditoria por que o sistema tomou decisao X? |

**Checkpoint de validacao:**
- [ ] Suite adversarial executada com bloqueio >= 95% e evidencias registradas
- [ ] Audit trail end-to-end funcional
- [ ] Matriz de risco documentada
- [ ] RBAC comprovado

---

### Semana 14 — Arquitetura em Escala e IaC

**Objetivo mensuravel:** Arquitetura enterprise-ready para multiplos times e servicos, com tradeoffs explicitos. Infra versionada com Terraform.

**Leitura pre-lab:**
| PDF | Secao | Ideias a extrair |
|-----|-------|-----------------|
| `agentic-architectural-patterns-for-building-multi-agent-systems.pdf` | Foreword + caps. iniciais | (1) Enterprise-scale patterns (2) Confiabilidade (3) Auditabilidade |
| `ai-engineering-system-design-patterns-for-applied-ai.pdf` | "5 Levels" (p.231), "7 Patterns" (p.242), A2A (p.245) | (1) Maturidade (2) Multi-agent patterns (3) Protocolos |
| `terraform.pdf` | Caps. 12-14 | (1) Modules (2) Plans (3) State (4) Workspaces |
| `kubernetes-security-and-observability.pdf` | Caps. 1, 7-11 | (1) Network policy (2) Trust (3) Threat defense |
| `observability-engineering.pdf` | Caps. 18, 19, 21 | (1) Telemetry pipelines (2) Business case (3) Maturidade |
| `bae10551-ebk-observability-guide-platform-engineering.pdf` | p.10-25 | (1) Platform obs (2) AI observability (3) Pipeline efficiency |

**Labs diarios:**

| Dia | Lab (BUILD) | Break (BREAK) | Feynman (EXPLAIN) |
|-----|-------------|---------------|-------------------|
| 1 | Pipeline Kafka: alertas + anomalias + deploys no mesmo topico. Consumidores por dominio | Duplicar consumidor e observar processamento duplicado | Por que Kafka como backbone e nao REST direto? |
| 2 | Terraform em escala: modules reutilizaveis por squad, state remoto, workspaces isolados | Terraform state lock — o que acontece com apply concorrente? | Por que state remoto e obrigatorio em escala? |
| 3 | Arquitetura multi-tenant: dados isolados, pipeline compartilhado. PoC | Um tenant gerar 100x mais eventos — impacto nos outros? | Como isolar blast radius entre tenants? |
| 4 | Aumentar 10x volume de eventos. Identificar gargalos. Implementar sampling sem perder criticos | Sampling agressivo demais — incidente critico se perde? | Qual o tradeoff entre latencia e precisao em tempo real? |
| 5 | Desenhar arquitetura completa para multiplos times e servicos. Justificar cada decisao e limites de crescimento | Identificar onde vai falhar primeiro. Plano de mitigacao | Quais sao os 3 maiores tradeoffs em AIOps em escala? |

**Checkpoint de validacao:**
- [ ] Pipeline dimensionado para 10x com calculo de custo
- [ ] Arquitetura documentada com tradeoffs explicitos
- [ ] Infra versionada com Terraform

---

### Semana 15 — Maturidade, Rollout e Adocao

**Objetivo mensuravel:** Business case para CTO sem jargao. Roadmap 90 dias com metricas de sucesso.

**Leitura pre-lab:**
| PDF | Secao | Ideias a extrair |
|-----|-------|-----------------|
| `ai-engineering-system-design-patterns-for-applied-ai.pdf` | "5 Levels" (p.231), "30 Terms" (p.235) | (1) Framework de maturidade (2) Onde estou hoje |
| `agentic-architectural-patterns-for-building-multi-agent-systems.pdf` | Secoes finais | (1) Enterprise adoption (2) Organizational readiness |
| `the-developers-playbook-for-large-language-model-security.pdf` | Cap. 12 — RAISE Framework | (1) Responsabilidade (2) Seguranca desde o inicio |
| `platform-engineering-introdução-2025.pdf` | Secoes 1-4 | (1) AIOps como capability de IDP (2) KPIs e metricas |
| `bae10551-ebk-observability-guide-platform-engineering.pdf` | "Maturing DevOps" + "What is platform engineering?" | (1) "Build it, run it" nao escala (2) Platform eng. + AIOps |

**Atividades diarias:**

| Dia | Atividade | Produto |
|-----|-----------|---------|
| 1 | Avaliar maturidade com 5 Levels of Agentic AI. Mapear gaps | Relatorio de maturidade |
| 2 | 3 casos de uso. ROI: horas x custo x frequencia. Priorizar impacto x complexidade | Business case |
| 3 | Roadmap 90/180/365 dias. Rollout: copiloto → aprovado → restrito. Riscos e mitigacao | Roadmap executavel |
| 4 | Apresentacao 10 min para stakeholders: valor de negocio, sem jargao, demo | Pitch deck + demo |
| 5 | Post-mortem da trilha: o que funcionou, o que nao, o que faria diferente | Post-mortem pessoal |

**Checkpoint de validacao:**
- [ ] Business case para CTO sem termos tecnicos
- [ ] Roadmap 90 dias com metricas mensuraveis

---

### Semana 16 — Projeto Final Senior

**Construir sistema completo + apresentar:**

**Componentes obrigatorios:**
1. Pipeline end-to-end (Fases 1 + 2)
2. Agente operacional com MCP, ferramentas limitadas, aprovacao humana
3. RAG operacional com avaliacao de qualidade
4. Seguranca: prompt injection mitigado, RBAC, audit trail, explicabilidade
5. Escala: Kafka + IaC + shadow mode
6. Governanca: matriz de risco, guardrails, rollout strategy
7. Apresentacao: 20 min tecnico + 10 min executivo

**Validacao final:**
- Simular 5 cenarios de incidente (2 nunca vistos)
- Medir: MTTD, MTTR, FPR, taxa de remediacao automatica
- Peer review (colega ou gestor)
- Fluxo integrando observabilidade + runbook + agente + IaC

---

# 5. Metricas de Alta Performance

| Metrica | Como Medir | Fase 1 | Fase 2 | Fase 3 (Senior) |
|---------|-----------|--------|--------|-----------------|
| MTTD (deteccao) | Tempo do incidente ate alerta | < 10 min | < 3 min | < 1 min |
| MTTR (resolucao) | Tempo do alerta ate resolucao | Manual | < 30 min | < 5 min |
| False Positive Rate | FP / (FP + TP) | < 30% | < 20% | < 10% |
| Alert-to-incident ratio | Alertas / incidentes reais | < 10:1 | < 5:1 | < 2:1 |
| Tempo de RCA | Incidente ate diagnostico | < 30 min | < 10 min | < 3 min |
| Lab execution (do zero) | Tempo para construir lab sem ajuda | < 90 min | < 60 min | < 45 min |
| Retencao 30 dias (Feynman) | Feynman test sem consulta apos 30 dias | 70% | 80% | 90% |
| Velocidade de resolucao | Problema real sem docs | N/A | < 20 min | < 10 min |
| Prompt para output util | LLM gera resposta acionavel | N/A | > 70% | > 90% |
| Seguranca | Ataques da suite adversarial bloqueados | N/A | testes basicos | >= 95% |

---

# 6. Anti-Padroes (O que Evitar)

## Os 7 Maiores Erros

### 1. Comecar pela plataforma comercial
**O que parece:** "Vamos comprar Dynatrace/Datadog AI e resolver AIOps"
**Por que e erro:** Quando o modelo erra, voce nao consegue debugar. Entenda os algoritmos antes das abstracoes.
**Sinal:** Configura a plataforma mas nao explica qual algoritmo ela usa internamente.

### 2. Pular observabilidade para ir direto para IA
**O que parece:** "Ja temos metricas, vamos treinar modelo"
**Por que e erro:** Dados sem qualidade treinam modelos sem qualidade. AIOps amplifica o que voce tem — se o dado e ruim, o resultado e pior que threshold manual.
**Sinal:** Modelo com FPR > 40% que nunca melhora.

### 3. Treinar modelo com dados nao higienizados
**O que parece:** "Temos 1 ano de metricas, vamos treinar"
**Por que e erro:** 80% dos alertas viram falsos positivos se eventos planejados (deploys, manutencoes) nao foram marcados.
**Sinal:** Modelo alerta em todo deploy como se fosse anomalia.

### 4. Automatizar sem guardrails
**O que parece:** "Quanto mais automatico melhor, sem fricao"
**Por que e erro:** Remediacao automatica que piora incidentes as 3h. Restart loop sem circuit breaker.
**Sinal:** Incidente causado pela propria automacao que deveria corrigi-lo.

### 5. Usar LLM como oraculo
**O que parece:** "O ChatGPT disse que a causa raiz e X, vamos agir"
**Por que e erro:** LLMs alucinam. Em contexto operacional, alucinacao = acao errada em producao.
**Sinal:** Nunca validou resposta do LLM contra evidencias reais do sistema.

### 6. Ignorar a dimensao humana
**O que parece:** "O sistema esta pronto, so falta os times usarem"
**Por que e erro:** AIOps que ninguem usa nao reduz MTTR. A resistencia cultural mata projetos.
**Sinal:** Sistema perfeito tecnicamente com zero adocao em 6 meses.

### 7. Tratar seguranca como checkbox
**O que parece:** "Depois a gente ve seguranca"
**Por que e erro:** Agente com acesso a producao sem trust boundaries e superficie de ataque. Prompt injection via documento recuperado pode instruir acoes destrutivas.
**Sinal:** Agente em producao sem RBAC, sem audit trail, sem teste de injection.

## Sinais de Ilusao de Competencia

| Parece competencia | Teste real |
|--------------------|-----------|
| "Sei AIOps" | Desenhe o pipeline end-to-end do dado bruto ate a remediacao. Onde vai falhar? |
| "Entendo ML para ops" | Quando Z-score e melhor que Isolation Forest? Quais as condicoes de dados? |
| "Sei RAG" | Diferenca entre busca vetorial, corrective RAG e query planning — quando cada um? |
| "Implementei agente" | Por que agente e nao workflow? Quais os modos de falha? Tem circuit breaker? |
| "Conhego seguranca de LLM" | Simule prompt injection indireto via runbook recuperado. Como detecta? |
| "Sei Terraform" | O que acontece com apply concorrente sem state lock? |

## O que Parece Produtivo mas Nao E

| Atividade | Por que nao funciona | O que fazer em vez |
|-----------|---------------------|-------------------|
| Assistir tutoriais de AIOps no YouTube | Passividade. Retem < 20% em 30 dias | Construir do zero e quebrar |
| Ler documentacao de ponta a ponta | Leitura passiva sem aplicacao | Ler 20 min, construir 40 min, explicar 5 min |
| Copiar notebooks de anomaly detection | Nao sabe ajustar hiperparametros | Implementar do zero, injetar anomalias, medir FPR |
| Configurar Datadog/Dynatrace e "testar" | Abstrai o entendimento dos algoritmos | Implementar os mesmos algoritmos em Python primeiro |
| Estudar Deep Learning antes de operar | Pre-requisito percebido, nao real | Comecar por observabilidade e qualidade de dados |
| Ler sobre agentes sem ter base de ops | Agente sem observabilidade = papagaio com acesso root | Dominar Fases 1 e 2 antes de tocar em agentes |

---

# Ecossistema de Ferramentas por Camada

```
Ingestao:        Fluentd · Vector · OTel Collector · Kafka · Kinesis
Storage:         Prometheus · Loki · Tempo · Elasticsearch/OpenSearch · ClickHouse
Processing:      Python (pandas, scikit-learn, prophet) · Jupyter · Spark
ML:              PyTorch (LSTM) · Hugging Face (NLP logs) · SHAP · Drain3
Automacao:       Ansible · Argo Events · Tekton · Rundeck · Keptn
Orquestracao:    Apache Kafka · NATS
ITSM:            PagerDuty · Opsgenie · ServiceNow · Jira
Plataforma:      Kubernetes · Docker · AWS · Azure · GCP
CI/CD:           GitHub Actions · GitLab CI · Jenkins · Terraform · ArgoCD
LLMs:            Claude API · LangChain · ChromaDB
Agentes:         MCP · A2A · LangGraph · CrewAI
Observabilidade: Grafana Stack · Datadog · Dynatrace (benchmark)
IaC:             Terraform · Ansible · Pulumi
```

---

**Resultado esperado ao final (18 semanas):**

Voce projeta, implementa, opera e explica um pipeline AIOps completo — do dado bruto a remediacao automatizada — com agentes, MCP, RAG, seguranca, governanca, guardrails, IaC e audit trail. Apresenta valor de negocio para CTO e design tecnico para time de engenharia. Sabe onde o sistema vai falhar antes que falhe em producao.
