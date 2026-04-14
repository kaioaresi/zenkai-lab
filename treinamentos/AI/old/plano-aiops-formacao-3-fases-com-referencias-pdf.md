# Plano de Formacao em AIOps com Referencias Tecnicas em PDF

## Objetivo
Formar um aluno capaz de evoluir de fundamentos operacionais e observabilidade para analise inteligente de incidentes, automacao segura e desenho de capacidades AIOps em ambientes modernos, usando leituras tecnicas em PDF para aprofundamento continuo.

## O que foi melhorado em relacao ao plano anterior
- foi adicionada uma trilha de leitura obrigatoria por fase, para evitar estudo superficial
- a fase Senior foi fortalecida com RAG, agentes, MCP, seguranca de LLMs, avaliacao e guardrails
- foram incluidos criterios de leitura antes de cada modulo pratico
- agora o plano combina duas bibliotecas complementares: IA aplicada e base classica de SRE/DevOps
- o aluno agora tem uma rotina clara: ler, construir, quebrar, explicar, refinar

## Como usar este plano
Para cada modulo:
1. Leia primeiro os PDFs indicados.
2. Extraia 3 a 5 ideias tecnicas centrais.
3. Execute o laboratorio.
4. Registre o que o PDF ajudou a entender melhor.
5. Explique sem consulta o motivo tecnico das decisoes tomadas.

## Observacao importante sobre suas bibliotecas atuais
A pasta `~/Documentos/livros/livros/ia-llms-e-agentes` cobre muito bem:
- fundamentos de LLMs
- prompting
- RAG
- agentes
- MCP
- seguranca e governanca de LLMs
- avaliacao e observabilidade de apps com LLMs

A pasta `~/Documentos/livros/livros/devops-e-sre` cobre muito bem:
- observabilidade classica e moderna
- OpenTelemetry e instrumentacao
- SLOs, alerting e debug
- Kubernetes e operacao cloud native
- automacao com Ansible
- IaC com Terraform
- platform engineering

Isso corrige a principal lacuna da versao anterior: agora voce tem material suficiente para sustentar tanto a base classica de AIOps quanto a camada moderna de IA aplicada a operacoes.

---

## Fase 1. Fundamentos

### Objetivo da fase
Dar base solida ao aluno em AIOps, observabilidade, SRE, DevOps, conceitos de LLMs e papel de IA como suporte operacional, sem pular para agentes ou automacao avancada cedo demais.

### Competencias
- entender o que AIOps resolve e o que nao resolve
- diferenciar monitoramento, observabilidade e AIOps
- entender eventos, alertas, incidentes, anomalias e causa raiz
- entender como LLMs funcionam em nivel conceitual suficiente para uso responsavel em operacoes
- reconhecer limites de contexto, alucinacao e confiabilidade

### Conteudo
- fundamentos de AIOps
- observabilidade como base
- dados operacionais e qualidade dos sinais
- introducao a LLMs para operacoes
- prompting basico e leitura critica de respostas
- limites e riscos de sistemas baseados em LLM

### Leituras tecnicas obrigatorias em PDF
#### Base SRE e Observabilidade
- `/home/aresi/Documentos/livros/livros/devops-e-sre/observability-engineering.pdf`
  - Ler: Capitulo 1, Capitulo 2 e Capitulo 4
  - Foco: o que e observabilidade, por que monitoramento nao basta, relacao com DevOps e SRE
- `/home/aresi/Documentos/livros/livros/devops-e-sre/observability-engineering.pdf`
  - Ler: Capitulo 5, Capitulo 6 e Capitulo 7
  - Foco: eventos estruturados, traces e instrumentacao com OpenTelemetry
- `/home/aresi/Documentos/livros/livros/devops-e-sre/bae10551-ebk-observability-guide-platform-engineering.pdf`
  - Ler: paginas 3 a 12
  - Foco: platform engineering, IDP, observabilidade como capacidade da plataforma, automacao e analytics
- `/home/aresi/Documentos/livros/livros/devops-e-sre/cloud-native-devops-with-kubernetes.pdf`
  - Ler: Capitulo 2
  - Foco: containers, ciclo basico com Docker e Kubernetes, primeiro deploy e operacao local

#### Base IA aplicada
- `/home/aresi/Documentos/livros/livros/ia-llms-e-agentes/foundation-of-large-language-models.pdf`
  - Ler: Capitulo 2, secoes 2.1.1 a 2.1.5, paginas 37 a 51
  - Foco: o que e um LLM, treino, fine-tuning, alinhamento e prompting
- `/home/aresi/Documentos/livros/livros/ia-llms-e-agentes/foundation-of-large-language-models.pdf`
  - Ler: Capitulo 3, secoes 3.1 a 3.2.2, paginas 97 a 117
  - Foco: design de prompts, in-context learning e decomposicao de problemas
- `/home/aresi/Documentos/livros/livros/ia-llms-e-agentes/ai-engineering-system-design-patterns-for-applied-ai.pdf`
  - Ler: secao `LLMs`, paginas 6 a 44
  - Foco: bases praticas de LLMs para engenheiros
- `/home/aresi/Documentos/livros/livros/ia-llms-e-agentes/ai-engineering-system-design-patterns-for-applied-ai.pdf`
  - Ler: secao `Prompt Engineering`, paginas 49 a 61
  - Foco: tecnicas de prompting que evitam respostas vagas e ambiguas
- `/home/aresi/Documentos/livros/livros/ia-llms-e-agentes/international-ai-safety-report.pdf`
  - Ler: `Current capabilities`, pagina 37 em diante, e `Reliability issues`, pagina 88 em diante
  - Foco: capacidade real versus confiabilidade real

### O que pode ser melhorado nesta fase
- incluir um bloco formal de maturidade operacional antes de falar de IA
- adicionar um checkpoint especifico sobre qualidade de dados observaveis
- exigir que o aluno explique por que LLM nao substitui telemetria real
- separar claramente uso de LLM como copiloto de uso de LLM como automacao

### Laboratorios essenciais
- montar stack basico de observabilidade
- instrumentar uma aplicacao simples
- criar alertas basicos e discutir ruido
- usar LLM para resumir alertas e incidentes, sem permitir acao automatica
- comparar resposta de LLM com evidencias reais do sistema

### Entregavel da fase
- mapa conceitual: observabilidade -> sinais -> analise -> decisao -> acao
- resumo tecnico das leituras
- lista de limites e riscos do uso de LLM em operacoes

---

## Fase 2. Intermediario

### Objetivo da fase
Ensinar o aluno a transformar sinais em analise acionavel com deteccao, correlacao, RAG operacional, contexto, SLOs e avaliacao de qualidade.

### Competencias
- aplicar tecnicas de deteccao e priorizacao com criterio
- usar RAG para consultar runbooks, incidentes e conhecimento historico
- entender context engineering para respostas melhores
- avaliar qualidade de respostas e reduzir alucinacao
- usar SLOs e observabilidade para reduzir ruido e orientar resposta
- distinguir quando usar fluxo simples, RAG, ou agente

### Conteudo
- reducao de ruido e correlacao
- agrupamento de incidentes semelhantes
- anomalias em series temporais
- RAG para operacoes
- context engineering
- avaliacao de qualidade e observabilidade de apps com LLM
- SLOs, alert fatigue e debugs guiados por evidencias

### Leituras tecnicas obrigatorias em PDF
#### Base SRE e Observabilidade
- `/home/aresi/Documentos/livros/livros/devops-e-sre/observability-engineering.pdf`
  - Ler: Capitulo 8 e Capitulo 9
  - Foco: core analysis loop, limites do AIOps tradicional, observabilidade mais monitoramento
- `/home/aresi/Documentos/livros/livros/devops-e-sre/observability-engineering.pdf`
  - Ler: Capitulo 11, Capitulo 12 e Capitulo 13
  - Foco: observability-driven development, SLOs, burn alerts e acao operacional
- `/home/aresi/Documentos/livros/livros/devops-e-sre/kubernetes-security-and-observability.pdf`
  - Ler: Capitulo 5 e Capitulo 6
  - Foco: observabilidade em Kubernetes, agregacao, correlacao, analytics, troubleshooting e alerting
- `/home/aresi/Documentos/livros/livros/devops-e-sre/scaling-the-nginx-ingress-controller-prometheus-keda.pdf`
  - Ler: documento completo
  - Foco: Prometheus, KEDA, scaling orientado por metricas e resposta automatizada em ambiente realista
- `/home/aresi/Documentos/livros/livros/devops-e-sre/cloud-native-devops-with-kubernetes.pdf`
  - Ler: capitulos sobre Kubernetes, deployment e operacao cloud native
  - Foco: fundamentos operacionais para incidentes em microservicos

#### Base IA aplicada
- `/home/aresi/Documentos/livros/livros/ia-llms-e-agentes/foundation-of-large-language-models.pdf`
  - Ler: Capitulo 3, secoes 3.2.3 a 3.2.5, paginas 124 a 134
  - Foco: self-refinement, ensembling, RAG e uso de ferramentas
- `/home/aresi/Documentos/livros/livros/ia-llms-e-agentes/ai-engineering-system-design-patterns-for-applied-ai.pdf`
  - Ler: secao `RAG`, paginas 105 a 143
  - Foco: workflow de RAG, chunking, arquiteturas, RAG versus finetuning, RAG versus Agentic RAG
- `/home/aresi/Documentos/livros/livros/ia-llms-e-agentes/ai-engineering-system-design-patterns-for-applied-ai.pdf`
  - Ler: secao `Context Engineering`, paginas 146 a 171
  - Foco: tipos de contexto, contexto para agentes, pipeline de contexto
- `/home/aresi/Documentos/livros/livros/ia-llms-e-agentes/hands-on-rag-for-production.pdf`
  - Ler: Capitulo 1 e Capitulo 4
  - Foco: stack de RAG, fluxo de ingestao e query, deploy para producao
- `/home/aresi/Documentos/livros/livros/ia-llms-e-agentes/7-agentic-rag-system-architectures.pdf`
  - Ler: arquiteturas 1 a 6
  - Foco: routing, query planning, adaptive RAG, corrective RAG, self-reflective RAG e speculative RAG
- `/home/aresi/Documentos/livros/livros/ia-llms-e-agentes/ai-engineering-system-design-patterns-for-applied-ai.pdf`
  - Ler: `LLM Evaluation`, paginas 331 a 352
  - Foco: avaliacoes multi-turn, component-level evals e red teaming
- `/home/aresi/Documentos/livros/livros/ia-llms-e-agentes/ai-engineering-system-design-patterns-for-applied-ai.pdf`
  - Ler: `LLM Observability`, paginas 370 a 373
  - Foco: diferenca entre evaluation e observability

### O que pode ser melhorado nesta fase
- o plano anterior tratava correlacao e RCA, mas ainda nao amarrava isso a RAG operacional
- faltava uma camada explicita de avaliacao da qualidade da resposta gerada
- faltava ensinar o aluno a escolher entre base vetorial simples, RAG corretivo e query planning
- faltava uma distincao tecnica entre contexto operacional estatico e contexto dinamico de incidente
- faltava conectar SLO, ruído operacional e contexto recuperado para resposta mais segura

### Laboratorios essenciais
- montar RAG simples sobre runbooks e post-mortems
- comparar busca keyword, busca vetorial e RAG
- usar corrective RAG em incidente com documentos ruidosos
- criar avaliacao de resposta: relevancia, grounding, utilidade operacional
- correlacionar metricas, logs e traces com apoio de contexto recuperado
- usar SLOs para decidir quando alertar e quando so observar

### Entregavel da fase
- mini assistente operacional com RAG
- relatorio comparando 2 ou 3 arquiteturas de RAG para um caso operacional
- rubrica de avaliacao de respostas para uso em incidentes
- proposta de alerting baseada em SLO para um servico

---

## Fase 3. Senior

### Objetivo da fase
Capacitar o aluno a desenhar agentes e automacoes operacionais com seguranca, governanca, MCP, avaliacao, observabilidade, automacao, IaC e controles de risco.

### Competencias
- decidir quando usar assistente, agente ou workflow deterministico
- desenhar arquiteturas agentic para operacoes
- integrar ferramentas via MCP com guardrails
- aplicar seguranca e zero trust em apps com LLMs
- operar com avaliacao, feedback e observabilidade de agentes
- usar Ansible e Terraform como base de automacao controlada
- desenhar rollout seguro para AIOps moderno

### Conteudo
- assistente versus agente
- ferramentas, planejamento, memoria e feedback
- MCP e integracao com sistemas externos
- multi-agent e padroes arquiteturais
- seguranca de LLMs e agentes
- guardrails, confiabilidade, auditoria e rollout
- automacao segura com Ansible
- infraestrutura como codigo com Terraform
- operacao em Kubernetes e platform engineering

### Leituras tecnicas obrigatorias em PDF
#### Base SRE, DevOps e Plataforma
- `/home/aresi/Documentos/livros/livros/devops-e-sre/ansible.pdf`
  - Ler: `About Ansible`, `Getting Started` e secoes sobre playbooks/orquestracao
  - Foco: automacao auditavel, agentless automation e orquestracao operacional
- `/home/aresi/Documentos/livros/livros/devops-e-sre/terraform.pdf`
  - Ler: Capitulo 1, Capitulo 3, Capitulo 12, Capitulo 13 e Capitulo 14
  - Foco: IaC, primeiro projeto, modulos, plans e state
- `/home/aresi/Documentos/livros/livros/devops-e-sre/kubernetes-security-and-observability.pdf`
  - Ler: Capitulo 1, Capitulo 7, Capitulo 8, Capitulo 9, Capitulo 10 e Capitulo 11
  - Foco: estrategia de seguranca e observabilidade, network policy, trust, exposicao de servicos, criptografia e threat defense
- `/home/aresi/Documentos/livros/livros/devops-e-sre/observability-engineering.pdf`
  - Ler: Capitulo 18, Capitulo 19 e Capitulo 21
  - Foco: telemetry pipelines, business case e maturidade de observabilidade
- `/home/aresi/Documentos/livros/livros/devops-e-sre/bae10551-ebk-observability-guide-platform-engineering.pdf`
  - Ler: paginas 10 a 25
  - Foco: principios de observabilidade de plataforma, pipeline efficiency, AI observability e use cases
- `/home/aresi/Documentos/livros/livros/devops-e-sre/platform-engineering-introdução-2025.pdf`
  - Ler: documento completo
  - Foco: organizacao de plataforma, self-service e governanca

#### Base IA aplicada
- `/home/aresi/Documentos/livros/livros/ia-llms-e-agentes/intelligent-workflows-with-llms-mcp-a2a-and-more.pdf`
  - Ler: Capitulo 1
  - Foco: diferenca entre assistente e agente, ciclo sense-plan-act-learn, camadas funcionais do agente
- `/home/aresi/Documentos/livros/livros/ia-llms-e-agentes/intelligent-workflows-with-llms-mcp-a2a-and-more.pdf`
  - Ler: Capitulo 3
  - Foco: acoes com MCP para agentes
- `/home/aresi/Documentos/livros/livros/ia-llms-e-agentes/intelligent-workflows-with-llms-mcp-a2a-and-more.pdf`
  - Ler: Capitulos 4 a 8 e 11
  - Foco: multi-agent, raciocinio, memoria, avaliacao, deploy e troubleshooting
- `/home/aresi/Documentos/livros/livros/ia-llms-e-agentes/ai-engineering-system-design-patterns-for-applied-ai.pdf`
  - Ler: secao `AI Agents`, paginas 176 a 252
  - Foco: building blocks, memory, design patterns, A2A, deployment strategies
- `/home/aresi/Documentos/livros/livros/ia-llms-e-agentes/ai-engineering-system-design-patterns-for-applied-ai.pdf`
  - Ler: secao `MCP`, paginas 264 a 291
  - Foco: arquitetura, primitivas, cliente, servidor e pitfalls
- `/home/aresi/Documentos/livros/livros/ia-llms-e-agentes/agentic-architectural-patterns-for-building-multi-agent-systems.pdf`
  - Ler: Capitulo 1, Capitulo 2, Capitulo 3, Capitulo 4 e Capitulo 5
  - Foco: maturidade, selecao de modelos, RAG versus fine-tuning, coordenacao multi-agent, supervisor, swarm, guarded capabilities
- `/home/aresi/Documentos/livros/livros/ia-llms-e-agentes/the-developers-playbook-for-large-language-model-security.pdf`
  - Ler: Capitulo 3
  - Foco: arquiteturas e trust boundaries
- `/home/aresi/Documentos/livros/livros/ia-llms-e-agentes/the-developers-playbook-for-large-language-model-security.pdf`
  - Ler: Capitulo 4, Capitulo 6, Capitulo 7 e Capitulo 8
  - Foco: prompt injection, hallucinations, zero trust, excessive agency, DoS e uso abusivo
- `/home/aresi/Documentos/livros/livros/ia-llms-e-agentes/the-developers-playbook-for-large-language-model-security.pdf`
  - Ler: Capitulo 9, Capitulo 11 e Capitulo 12
  - Foco: supply chain, guardrails, monitoramento, red teaming e framework responsavel
- `/home/aresi/Documentos/livros/livros/ia-llms-e-agentes/international-ai-safety-report.pdf`
  - Ler: `Risks`, paginas 61 a 157, e `Technical approaches to risk management`, paginas 158 a 208
  - Foco: risco de mau uso, malfunctions, monitoramento, mitigacao e privacidade
- `/home/aresi/Documentos/livros/livros/ia-llms-e-agentes/ai-agents.pdf`
  - Ler: capitulos sobre introducao, frameworks, avaliacao e falhas de agentes
  - Foco: quando agentes falham e como medir desempenho

### O que pode ser melhorado nesta fase
- o plano anterior tinha LLMs no loop, mas ainda nao tratava seguranca como disciplina obrigatoria
- faltava separar automacao assistida de autonomia real com risco operacional
- faltava tratar MCP como interface de integracao padrao
- faltava uma camada formal de AgentOps: avaliacao, observabilidade, troubleshooting e rollout
- faltava reforcar excessive agency, trust boundaries e supply chain de componentes de IA
- faltava ligar automacao AI-driven com IaC e runbooks reais de plataforma

### Laboratorios essenciais
- criar um agente de apoio a incidentes com ferramentas limitadas
- integrar um servidor MCP para consulta a runbooks ou inventario
- adicionar aprovacao humana para acoes criticas
- simular prompt injection indireto via documento recuperado
- instrumentar o agente com logs, traces e avaliacao de tarefas
- comparar workflow deterministico versus agente em um mesmo incidente
- executar runbook com Ansible a partir de um alerta validado
- versionar infraestrutura e mudancas com Terraform plan e apply controlados

### Entregavel da fase
- arquitetura AIOps moderna com assistente, RAG, MCP e guardrails
- matriz de risco para uso de agentes em operacoes
- estrategia de rollout: copiloto -> automacao aprovada -> automacao restrita
- fluxo operacional integrando observabilidade, runbook e IaC

---

## Trilha minima de leitura por ordem recomendada
1. `/home/aresi/Documentos/livros/livros/devops-e-sre/observability-engineering.pdf`
   - Capitulos 1, 2, 4, 5, 6, 7
   - depois 11, 12, 13, 18, 19 e 21
2. `/home/aresi/Documentos/livros/livros/devops-e-sre/cloud-native-devops-with-kubernetes.pdf`
   - Capitulo 2
   - depois capitulos de deploy e operacao em Kubernetes
3. `/home/aresi/Documentos/livros/livros/devops-e-sre/kubernetes-security-and-observability.pdf`
   - Capitulos 1, 5, 6, 7, 8, 9, 10 e 11
4. `/home/aresi/Documentos/livros/livros/devops-e-sre/ansible.pdf`
   - fundamentos e playbooks
5. `/home/aresi/Documentos/livros/livros/devops-e-sre/terraform.pdf`
   - Capitulos 1, 3, 12, 13 e 14
6. `/home/aresi/Documentos/livros/livros/ia-llms-e-agentes/foundation-of-large-language-models.pdf`
   - Capitulo 2
   - Capitulo 3
   - Capitulo 4
7. `/home/aresi/Documentos/livros/livros/ia-llms-e-agentes/ai-engineering-system-design-patterns-for-applied-ai.pdf`
   - LLMs
   - Prompt Engineering
   - RAG
   - Context Engineering
   - AI Agents
   - MCP
   - LLM Evaluation
   - LLM Observability
8. `/home/aresi/Documentos/livros/livros/ia-llms-e-agentes/hands-on-rag-for-production.pdf`
   - Capitulo 1
   - Capitulo 4
9. `/home/aresi/Documentos/livros/livros/ia-llms-e-agentes/intelligent-workflows-with-llms-mcp-a2a-and-more.pdf`
   - Capitulos 1, 3, 4, 5, 6, 7, 8 e 11
10. `/home/aresi/Documentos/livros/livros/ia-llms-e-agentes/the-developers-playbook-for-large-language-model-security.pdf`
    - Capitulos 3, 4, 6, 7, 8, 9, 11 e 12
11. `/home/aresi/Documentos/livros/livros/ia-llms-e-agentes/agentic-architectural-patterns-for-building-multi-agent-systems.pdf`
    - Capitulos 1 a 5
12. `/home/aresi/Documentos/livros/livros/ia-llms-e-agentes/international-ai-safety-report.pdf`
    - Current capabilities
    - Reliability issues
    - Technical approaches to risk management

---

## Ajuste pedagogico recomendado
Se quiser formar bem o aluno, adote esta regra:
- nenhuma aula pratica com LLM, RAG ou agente comeca sem leitura tecnica previa
- toda entrega pratica precisa citar qual PDF sustentou a decisao tecnica
- toda automacao precisa vir acompanhada de limite operacional, risco e criterio de rollback
- o aluno so avanca para agente quando provar que domina observabilidade, contexto e avaliacao
- nenhuma automacao senior entra no lab sem runbook, plano de reversao e criterio de parada

## Conclusao
O principal ganho agora e que a trilha deixou de depender so da biblioteca de IA e passou a se apoiar tambem numa base tecnica forte de SRE, DevOps, Kubernetes, observabilidade, automacao e IaC.

Com isso, o plano fica tecnicamente mais coerente:
- Fundamentos: observabilidade, SRE, DevOps e limites de LLMs
- Intermediario: SLOs, correlacao, RAG operacional e avaliacao
- Senior: agentes, MCP, seguranca, Ansible, Terraform e platform engineering

Isso reduz um erro comum em treinamentos de AIOps: ensinar IA antes de consolidar operacao, telemetria e automacao real.
