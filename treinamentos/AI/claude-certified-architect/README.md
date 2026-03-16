# Claude Certified Architect - Treinamento Completo para Certificacao

> *"Se voce nao consegue explicar de forma simples, voce nao entendeu bem o suficiente."* - Richard Feynman

**Baseado no:** Claude Certified Architect (Foundations) Exam Guide - Anthropic Partner Certification

---

## Sobre Este Treinamento

Voce **NAO precisa ser um parceiro Anthropic** para dominar o conteudo deste exame. O certificado e um papel. O conhecimento e o que constroi aplicacoes production-grade.

Este treinamento desmonta o guia oficial do exame e transforma cada dominio em **modulos praticos com simulados** que testam exatamente o que a prova testa.

| Item | Detalhe |
|------|---------|
| **Dominios** | 5 dominios, 30 modulos + simulados |
| **Projetos Praticos** | 6 cenarios do exame implementados |
| **Formato** | 30% teoria + 70% pratica + simulados por dominio |
| **Nota de aprovacao** | 720/1000 (simulado calibrado) |
| **Pre-requisitos** | Python 3.10+, Node.js 18+, conta Anthropic Pro/Max, Git |
| **Filosofia** | Feynman: aprenda, ensine, pratique, quebre, refine |

---

## Os 5 Dominios do Exame

```
+------------------------------------------------------------------+
|                    CLAUDE CERTIFIED ARCHITECT                     |
|                      (Foundations Exam)                           |
+------------------------------------------------------------------+
|                                                                  |
|  DOMINIO 1 (27%)          DOMINIO 2 (18%)                       |
|  Arquitetura Agentica     Tool Design & MCP                     |
|  & Orquestracao           Integration                           |
|  [████████████████]       [██████████]                           |
|                                                                  |
|  DOMINIO 3 (20%)          DOMINIO 4 (20%)                       |
|  Claude Code Config       Prompt Engineering                    |
|  & Workflows              & Structured Output                   |
|  [████████████]           [████████████]                         |
|                                                                  |
|  DOMINIO 5 (15%)                                                |
|  Context Management                                             |
|  & Reliability                                                  |
|  [████████]                                                     |
|                                                                  |
+------------------------------------------------------------------+
|  SIMULADO FINAL: 50 questoes | 720/1000 para aprovar            |
+------------------------------------------------------------------+
|  6 PROJETOS: Customer Support, Code Gen, Multi-Agent Research,  |
|  Dev Productivity, CI/CD, Structured Data Extraction            |
+------------------------------------------------------------------+
```

---

## Cenarios do Exame (Como a Prova Testa)

O exame usa **cenarios praticos com multipla escolha**. Uma resposta correta, tres distratores plausiveis. Os cenarios sao:

| Cenario | Dominios Testados | Projeto |
|---------|-------------------|---------|
| **Customer Support Resolution Agent** | 1, 2, 5 | Agent SDK + MCP + escalation |
| **Code Generation with Claude Code** | 3 | CLAUDE.md + plan mode + slash commands |
| **Multi-Agent Research System** | 1, 2, 5 | Coordinator-subagent orchestration |
| **Developer Productivity Tools** | 2, 3 | Built-in tools + MCP servers |
| **Claude Code for CI/CD** | 3, 4 | Non-interactive pipelines + structured output |
| **Structured Data Extraction** | 4, 5 | JSON schemas + tool_use + validation loops |

---

## Mapa de Progressao

```
ZERO CONHECIMENTO
       |
       v
[DOMINIO 1] Arquitetura Agentica (27%) ---> Voce sabe projetar loops agenticos
       |                                      e orquestrar multi-agentes
       v
[DOMINIO 2] Tool Design & MCP (18%) -------> Voce sabe projetar tools, MCP
       |                                      servers, e error handling
       v
[DOMINIO 3] Claude Code Config (20%) ------> Voce configura projetos para times
       |                                      e pipelines CI/CD
       v
[DOMINIO 4] Prompt Engineering (20%) ------> Voce extrai dados estruturados
       |                                      com validacao e batch
       v
[DOMINIO 5] Context & Reliability (15%) ---> Voce gerencia contexto, escalacao
       |                                      e proveniencia
       v
[SIMULADO FINAL] 50 questoes calibradas
       |
       v
[6 PROJETOS] Cenarios reais do exame
       |
       v
CLAUDE CERTIFIED ARCHITECT (com ou sem o papel)
```

---

## Estrutura de Cada Modulo

| Componente | Tempo | Descricao |
|---|---|---|
| Pergunta Gatilho | 2 min | Uma pergunta que voce NAO consegue responder ainda |
| Analogia Feynman | 5 min | O conceito explicado como se fosse para uma crianca |
| Conceito Core (30%) | 15 min | A teoria minima necessaria |
| Armadilhas do Exame | 5 min | O que a prova testa e os distratores comuns |
| Lab Pratico (40%) | 30 min | Construa algo funcional passo a passo |
| Questoes de Simulado | 10 min | 3-5 questoes no formato do exame |
| Checkpoint Feynman | 5 min | Explique o conceito em 1 frase |

---

## Navegacao Rapida

### Dominio 1 - Arquitetura Agentica & Orquestracao (27%)

| # | Modulo | Foco | Tempo |
|---|--------|------|-------|
| 01 | [Loops Agenticos](./01-dominio-arquitetura-agentica/modulo-01-loops-agenticos.md) | stop_reason, agentic loop lifecycle, anti-patterns | 60 min |
| 02 | [Orquestracao Multi-Agente](./01-dominio-arquitetura-agentica/modulo-02-orquestracao-multi-agente.md) | Hub-and-spoke, isolamento, coordinator responsibilities | 60 min |
| 03 | [Subagentes e Contexto](./01-dominio-arquitetura-agentica/modulo-03-subagentes-contexto.md) | Task tool, context passing, fork_session, parallel spawning | 60 min |
| 04 | [Enforcement e Handoff](./01-dominio-arquitetura-agentica/modulo-04-enforcement-handoff.md) | Prompt vs programmatic, hooks, structured handoff | 60 min |
| 05 | [Hooks no Agent SDK](./01-dominio-arquitetura-agentica/modulo-05-hooks-agent-sdk.md) | PostToolUse, tool call interception, decision framework | 60 min |
| 06 | [Decomposicao de Tarefas](./01-dominio-arquitetura-agentica/modulo-06-decomposicao-tarefas.md) | Fixed pipelines vs dynamic, attention dilution | 45 min |
| 07 | [Estado de Sessao e Resumption](./01-dominio-arquitetura-agentica/modulo-07-sessao-estado-resumption.md) | --resume, fork_session, summary injection, stale context | 45 min |
| -- | [Simulado Dominio 1](./01-dominio-arquitetura-agentica/simulado-dominio-01.md) | 10 questoes calibradas | 30 min |

### Dominio 2 - Tool Design & MCP Integration (18%)

| # | Modulo | Foco | Tempo |
|---|--------|------|-------|
| 08 | [Design de Interface de Tools](./02-dominio-tool-design-mcp/modulo-08-design-interface-tools.md) | Descricoes, misrouting, tool splitting | 60 min |
| 09 | [Respostas de Erro Estruturadas](./02-dominio-tool-design-mcp/modulo-09-erros-estruturados.md) | isError, 4 categorias, access failure vs empty result | 45 min |
| 10 | [Distribuicao de Tools e tool_choice](./02-dominio-tool-design-mcp/modulo-10-distribuicao-tool-choice.md) | Tool overload, auto/any/forced, scoped cross-role tools | 45 min |
| 11 | [MCP Server Integration](./02-dominio-tool-design-mcp/modulo-11-mcp-servers.md) | Scoping hierarchy, env vars, resources, build vs use | 60 min |
| 12 | [Ferramentas Built-in](./02-dominio-tool-design-mcp/modulo-12-ferramentas-built-in.md) | Grep vs Glob, Read/Write/Edit, incremental exploration | 45 min |
| -- | [Simulado Dominio 2](./02-dominio-tool-design-mcp/simulado-dominio-02.md) | 7 questoes calibradas | 20 min |

### Dominio 3 - Claude Code Configuration & Workflows (20%)

| # | Modulo | Foco | Tempo |
|---|--------|------|-------|
| 13 | [Hierarquia CLAUDE.md](./03-dominio-claude-code-config/modulo-13-hierarquia-claude-md.md) | 3 niveis, team config, /memory, @import | 60 min |
| 14 | [Custom Slash Commands e Skills](./03-dominio-claude-code-config/modulo-14-slash-commands-skills.md) | Skills directory, frontmatter, context: fork | 45 min |
| 15 | [Regras Path-Specific](./03-dominio-claude-code-config/modulo-15-regras-path-specific.md) | .claude/rules/, YAML frontmatter, glob patterns | 45 min |
| 16 | [Plan Mode vs Execucao Direta](./03-dominio-claude-code-config/modulo-16-plan-mode-execucao.md) | Decision framework, Explore subagent, hybrid | 45 min |
| 17 | [Refinamento Iterativo](./03-dominio-claude-code-config/modulo-17-refinamento-iterativo.md) | Examples > prose, TDD, interview pattern | 45 min |
| 18 | [CI/CD Integration](./03-dominio-claude-code-config/modulo-18-cicd-integracao.md) | -p flag, --output-format json, independent review | 60 min |
| -- | [Simulado Dominio 3](./03-dominio-claude-code-config/simulado-dominio-03.md) | 8 questoes calibradas | 25 min |

### Dominio 4 - Prompt Engineering & Structured Output (20%)

| # | Modulo | Foco | Tempo |
|---|--------|------|-------|
| 19 | [Criterios Explicitos](./04-dominio-prompt-engineering-output/modulo-19-criterios-explicitos.md) | Specific > vague, false positive trust, severity calibration | 45 min |
| 20 | [Few-Shot Prompting](./04-dominio-prompt-engineering-output/modulo-20-few-shot-prompting.md) | Ambiguous-case examples, reasoning chains, consistency | 45 min |
| 21 | [Output Estruturado com tool_use](./04-dominio-prompt-engineering-output/modulo-21-output-estruturado-tool-use.md) | JSON schemas, nullable fields, tool_choice configs | 60 min |
| 22 | [Loops de Validacao-Retry](./04-dominio-prompt-engineering-output/modulo-22-validacao-retry-loops.md) | Error feedback, effectiveness boundary, self-correction | 45 min |
| 23 | [Batch Processing](./04-dominio-prompt-engineering-output/modulo-23-batch-processing.md) | Message Batches API, sync vs batch, failure handling | 45 min |
| 24 | [Revisao Multi-Instancia](./04-dominio-prompt-engineering-output/modulo-24-revisao-multi-instancia.md) | Self-review limitation, multi-pass, confidence routing | 45 min |
| -- | [Simulado Dominio 4](./04-dominio-prompt-engineering-output/simulado-dominio-04.md) | 8 questoes calibradas | 25 min |

### Dominio 5 - Context Management & Reliability (15%)

| # | Modulo | Foco | Tempo |
|---|--------|------|-------|
| 25 | [Preservacao de Contexto](./05-dominio-contexto-confiabilidade/modulo-25-preservacao-contexto.md) | Progressive summarisation trap, lost in the middle, tool result trimming | 45 min |
| 26 | [Escalacao e Resolucao de Ambiguidade](./05-dominio-contexto-confiabilidade/modulo-26-escalacao-ambiguidade.md) | 3 triggers validos, 2 invalidos, customer matching | 45 min |
| 27 | [Propagacao de Erros](./05-dominio-contexto-confiabilidade/modulo-27-propagacao-erros.md) | Structured error context, silent suppression, workflow termination | 45 min |
| 28 | [Exploracao de Codebase](./05-dominio-contexto-confiabilidade/modulo-28-exploracao-codebase.md) | Context degradation, scratchpad, /compact, crash recovery | 45 min |
| 29 | [Revisao Humana e Confianca](./05-dominio-contexto-confiabilidade/modulo-29-revisao-humana-confianca.md) | Aggregate metrics trap, stratified sampling, field-level confidence | 45 min |
| 30 | [Proveniencia de Informacao](./05-dominio-contexto-confiabilidade/modulo-30-proveniencia-informacao.md) | Claim-source mappings, conflict handling, temporal awareness | 45 min |
| -- | [Simulado Dominio 5](./05-dominio-contexto-confiabilidade/simulado-dominio-05.md) | 6 questoes calibradas | 20 min |

### Simulado Final e Projetos

| Item | Descricao | Tempo |
|------|-----------|-------|
| [Simulado Final](./simulado-final/exame-completo-50-questoes.md) | 50 questoes cobrindo todos os 5 dominios | 90 min |
| [Projeto 1: Customer Support Agent](./projetos/projeto-01-customer-support-agent.md) | Agent SDK + MCP + escalation | 4-6h |
| [Projeto 2: Code Generation](./projetos/projeto-02-code-generation-claude-code.md) | CLAUDE.md + plan mode + skills | 3-4h |
| [Projeto 3: Multi-Agent Research](./projetos/projeto-03-multi-agent-research.md) | Coordinator-subagent orchestration | 4-6h |
| [Projeto 4: Developer Productivity](./projetos/projeto-04-developer-productivity.md) | Built-in tools + MCP servers | 3-4h |
| [Projeto 5: CI/CD Pipeline](./projetos/projeto-05-cicd-pipeline.md) | Non-interactive pipelines + structured output | 3-4h |
| [Projeto 6: Data Extraction](./projetos/projeto-06-structured-data-extraction.md) | JSON schemas + tool_use + validation loops | 4-6h |

---

## Pre-requisitos

### Conhecimento

- **Python**: intermediario (classes, async/await, decorators)
- **APIs REST**: request/response, JSON, headers, status codes
- **Terminal**: navegacao, variaveis de ambiente, pipes
- **Git**: clone, branch, commit, PR
- **Claude Code**: [treinamento basico recomendado](../claude/README.md)

### Ferramentas

| Ferramenta | Obrigatorio | Para Que |
|-----------|-------------|----------|
| Conta Anthropic Pro/Max | Sim | Claude Code + API |
| Python 3.10+ | Sim | Agent SDK, scripts |
| Node.js 18+ | Sim | MCP servers |
| Git | Sim | Controle de versao |
| Claude Code CLI | Sim | Todos os dominios |
| VS Code | Recomendado | IDE principal |

---

## Como Usar Este Treinamento

1. **Siga a ordem dos dominios** - sao incrementais
2. **Faca TODOS os labs** - a pratica e 70% do aprendizado
3. **Faca os simulados SEM consultar** - simule a pressao do exame
4. **Se errar mais de 20% de um simulado**, volte e refaca o dominio
5. **Construa os 6 projetos** - e onde tudo se conecta
6. **O simulado final deve ser feito de uma vez** - 90 minutos, sem pausas

### Criterio de Aprovacao nos Simulados

| Simulado | Questoes | Para Passar |
|----------|----------|-------------|
| Dominio 1 | 10 | 8+ corretas |
| Dominio 2 | 7 | 6+ corretas |
| Dominio 3 | 8 | 7+ corretas |
| Dominio 4 | 8 | 7+ corretas |
| Dominio 5 | 6 | 5+ corretas |
| **Final** | **50** | **36+ corretas (720/1000)** |

---

## Recursos Recomendados pela Anthropic

| # | Curso | Link |
|---|-------|------|
| 1 | Building with the Claude API | https://anthropic.skilljar.com/claude-with-the-anthropic-api |
| 2 | Introduction to Model Context Protocol | https://anthropic.skilljar.com/introduction-to-model-context-protocol |
| 3 | Claude Code in Action | https://anthropic.skilljar.com/claude-code-in-action |
| 4 | Claude 101 | https://anthropic.skilljar.com/claude-101 |

### Documentacao Tecnica

- [Agent SDK Overview](https://platform.claude.com/docs/en/agent-sdk/overview)
- [Building Agents with Claude Agent SDK](https://www.anthropic.com/engineering/building-agents-with-the-claude-agent-sdk)
- [Agent SDK Python repo](https://github.com/anthropics/claude-agent-sdk-python)
- [MCP Integration](https://code.claude.com/docs/en/mcp)
- [Claude Code docs](https://code.claude.com/docs)
- [Anthropic Prompt Engineering](https://docs.claude.com/en/docs/build-with-claude/prompt-engineering/overview)
- [Claude API Tool Use](https://platform.claude.com/docs/en/release-notes/overview)

---

## Tempo Total Estimado

| Componente | Tempo |
|------------|-------|
| 30 Modulos | ~25 horas |
| 5 Simulados de Dominio | ~2 horas |
| Simulado Final | 1.5 horas |
| 6 Projetos Praticos | ~25 horas |
| **Total** | **~53 horas** |

| Ritmo | Frequencia | Duracao |
|-------|-----------|---------|
| Intensivo | 4-6h/dia | 2 semanas |
| Moderado | 2h/dia | 4-5 semanas |
| Relaxado | 1h/dia | 8-10 semanas |

---

> *"Voce nao precisa do certificado para construir aplicacoes production-grade. Voce precisa do conhecimento. Agora va buscar."*
