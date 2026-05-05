# Fase 3 - Autonomia

> Objetivo: transformar o entendimento de LLMs e integracoes em sistemas agentic com decisao, memoria, coordenacao e orquestracao controlada.

## Perfil da fase

- Formato dominante: `50% teoria / 50% pratica`
- Tipo de pratica: perguntas guiadas, discussao com AI, desenho de arquitetura, simulacao de fluxos, pequenos experimentos conceituais e evidencias auditaveis
- Pre-requisito: conclusao da fase de fundamentos e no minimo compreensao basica de ferramentas, contexto e integracao de APIs
- Saida esperada: o aluno consegue distinguir assistente, workflow deterministico, agente e sistema multiagente, desenhar o ciclo de decisao e justificar escolhas de orquestracao

## Matriz Zenkai da fase

- CMU: desenho de agentes como sistemas com estado, contratos, logs, falhas e manutencao
- ETH: definicao clara de agente, acao, observacao, memoria, criterio de parada e topologia
- MIT: limites de custo, latencia, passos, ferramentas e memoria em loops agentic
- NUS: aplicacao pragmatica de autonomia quando ela gera valor real, nao quando apenas aumenta complexidade

O eixo da fase e converter autonomia em controle: todo agente precisa ter objetivo, limites, permissao, memoria e criterio de parada.

## Ordem dos modulos

1. [modulo-01-agents-visao-geral.md](./modulo-01-agents-visao-geral.md)
2. [modulo-02-multi-agent-systems.md](./modulo-02-multi-agent-systems.md)
3. [modulo-03-agent-engineering.md](./modulo-03-agent-engineering.md)
4. [modulo-04-ciclo-thought-action-observation.md](./modulo-04-ciclo-thought-action-observation.md)
5. [modulo-05-memoria-e-estado.md](./modulo-05-memoria-e-estado.md)
6. [modulo-06-orquestracao-de-agentes.md](./modulo-06-orquestracao-de-agentes.md)

## Regra de uso

Cada modulo deve ser estudado nesta sequencia:

1. ler os conceitos
2. desenhar o fluxo ou topologia do sistema
3. responder as perguntas sem consultar material
4. discutir trade-offs com AI como revisora critica, nao como unica fonte de validacao
5. registrar a propria explicacao final com evidencias, criterios de parada ou contraexemplos

## Projeto integrador da fase

Ao final desta fase, o aluno deve entregar:

- um diagrama de um agente simples com tools, memoria e criterios de parada
- uma comparacao entre single-agent, supervisor e multi-agent para um problema real
- uma proposta de orquestracao com limites de autonomia, handoffs e intervencao humana
- uma explicacao escrita do ciclo `Thought -> Action -> Observation` aplicado a um caso de uso, com raciocinio resumido, acoes observaveis e evidencias de verificacao

## Criterio de conclusao da fase

O aluno conclui esta fase quando consegue defender por escrito por que uma tarefa deve ser resolvida com workflow, single-agent, multi-agent ou sem agente, incluindo custo, risco, observabilidade e criterio de parada.

## Referencias-base do acervo

- `~/Documentos/livros/livros/ia-llms-e-agentes/avancado/ai-engineering.pdf` <- livro-base canonico do treinamento
- `~/Documentos/livros/livros/ia-llms-e-agentes/fundamentos-basicos/ai-agents.pdf`
- `~/Documentos/livros/livros/ia-llms-e-agentes/fundamentos-basicos/ai-agents-in-20-terms.pdf`
- `~/Documentos/livros/livros/ia-llms-e-agentes/intermediario/building-applications-with-ai-agents.pdf`
- `~/Documentos/livros/livros/ia-llms-e-agentes/intermediario/startup-technical-guide-ai-agents-final.pdf`
- `~/Documentos/livros/livros/ia-llms-e-agentes/avancado/mastering-multi-agent-systems.pdf`
- `~/Documentos/livros/livros/ia-llms-e-agentes/avancado/agentic-architectural-patterns-for-building-multi-agent-systems.pdf`
- `~/Documentos/livros/livros/ia-llms-e-agentes/avancado/buildingapplicationswithaiagents-designingandimplementingmultiagentsystems.pdf`

## Regra desta fase

- usar `ai-engineering.pdf` como leitura principal para a ideia de agentes como padrao de aplicacao
- quando faltar profundidade em arquitetura agentic, usar `building-applications-with-ai-agents.pdf`
- quando o topico exigir multiagentes em profundidade, usar `mastering-multi-agent-systems.pdf` e `agentic-architectural-patterns-for-building-multi-agent-systems.pdf`
- materiais como `ai-agents.pdf` e `ai-agents-in-20-terms.pdf` ficam como apoio introdutorio, nao como ancora principal

## Como esta fase se ancora no livro base

- `Chapter 6`: agentes, RAG versus agentic pattern e trade-offs de aplicacao
- `Chapter 10`: arquitetura de aplicacoes com foundation models, feedback e criterio de sistema

## Onde o livro base nao basta sozinho

- taxonomias mais profundas de agentes
- topologias multiagente e colaboracao entre agentes
- memoria, orquestracao e agentic patterns em maior detalhe

## Observacao pedagogica

Esta fase e deliberadamente mais conceitual do que a fase de integracoes. A pratica aqui nao precisa virar codebase grande. Em varios casos, a melhor pratica e uma boa discussao tecnica com AI, um diagrama bem feito ou a analise critica de uma arquitetura antes de implementa-la.

Mesmo assim, toda pratica deve terminar em algum artefato verificavel: diagrama, comparacao, checklist, tabela de trade-offs, criterio de parada ou caso de teste conceitual.
