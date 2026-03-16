# Claude Certified Architect - Plano de Treinamento

> Metodo Feynman: 30% Teoria | 70% Pratica | Simulados calibrados para 720/1000

---

## Estrutura do Exame

| Dominio | Peso | Task Statements | Modulos |
|---------|------|-----------------|---------|
| 1. Arquitetura Agentica & Orquestracao | 27% | 7 | 01-07 |
| 2. Tool Design & MCP Integration | 18% | 5 | 08-12 |
| 3. Claude Code Configuration & Workflows | 20% | 6 | 13-18 |
| 4. Prompt Engineering & Structured Output | 20% | 6 | 19-24 |
| 5. Context Management & Reliability | 15% | 6 | 25-30 |

---

## Dominio 1: Arquitetura Agentica & Orquestracao (27%)

> O dominio mais pesado. Aparece nos cenarios: Customer Support Agent, Multi-Agent Research, Developer Productivity.

| Modulo | Task Statement | Conceitos-Chave | Anti-Patterns Testados |
|--------|---------------|-----------------|----------------------|
| 01 | 1.1 Agentic Loops | stop_reason, tool_use cycle, model-driven decisions | Parsing NL for termination, arbitrary caps, text-as-completion |
| 02 | 1.2 Multi-Agent Orchestration | Hub-and-spoke, coordinator, isolated context | Shared memory assumption, direct subagent communication |
| 03 | 1.3 Subagent Invocation | Task tool, parallel spawning, fork_session | Missing metadata, unstructured context passing |
| 04 | 1.4 Workflow Enforcement | Prompt vs programmatic, prerequisite gates, handoff | Prompt-only for high-stakes, incomplete handoff summaries |
| 05 | 1.5 Agent SDK Hooks | PostToolUse, tool call interception, deterministic | Hooks for soft rules, prompts for hard rules |
| 06 | 1.6 Task Decomposition | Fixed pipeline vs dynamic, attention dilution | Single-pass for large reviews, no cross-file integration |
| 07 | 1.7 Session State | --resume, fork_session, summary injection | Resuming with stale context, full re-exploration |

### Regras de Ouro do Dominio 1
- **stop_reason** e o UNICO mecanismo confiavel para loop termination
- Subagentes **NAO compartilham memoria** com o coordinator
- Stakes financeiros/seguranca = **enforcement programatico** (hooks), nunca so prompts
- Falhas de cobertura = rastrear ate a **decomposicao do coordinator**

---

## Dominio 2: Tool Design & MCP Integration (18%)

> Aparece nos cenarios: Customer Support Agent, Multi-Agent Research, Developer Productivity.

| Modulo | Task Statement | Conceitos-Chave | Anti-Patterns Testados |
|--------|---------------|-----------------|----------------------|
| 08 | 2.1 Tool Interface Design | Descricoes como mecanismo primario, misrouting, tool splitting | Descricoes vagas, few-shot para fix de routing |
| 09 | 2.2 Structured Error Responses | isError, 4 categorias, access vs empty result | Confundir empty result com access failure |
| 10 | 2.3 Tool Distribution | 4-5 tools por agente, tool_choice (auto/any/forced) | 18 tools para 1 agente, wrong tool_choice mode |
| 11 | 2.4 MCP Server Integration | .mcp.json, env vars, resources, community vs custom | Custom build quando community server existe |
| 12 | 2.5 Built-in Tools | Grep vs Glob, Edit vs Read+Write, incremental discovery | Grep para paths, Glob para contents, read-all-first |

### Regras de Ouro do Dominio 2
- **Tool descriptions** sao o mecanismo primario de selecao — nao few-shot, nao routing classifiers
- **4-5 tools por agente**, nunca 18
- **Community MCP servers primeiro**, custom build so quando necessario
- **Grep = conteudo**, **Glob = paths** — nunca confundir

---

## Dominio 3: Claude Code Configuration & Workflows (20%)

> Aparece nos cenarios: Code Generation, Developer Productivity, CI/CD.

| Modulo | Task Statement | Conceitos-Chave | Anti-Patterns Testados |
|--------|---------------|-----------------|----------------------|
| 13 | 3.1 CLAUDE.md Hierarchy | user/project/directory level, version control, @import | Instructions in user-level (not shared) |
| 14 | 3.2 Custom Commands & Skills | .claude/commands/, skills/, frontmatter, context: fork | Task procedures in CLAUDE.md, no fork for verbose |
| 15 | 3.3 Path-Specific Rules | .claude/rules/, YAML frontmatter, glob patterns | Directory CLAUDE.md for cross-dir patterns |
| 16 | 3.4 Plan Mode vs Direct | Decision framework, Explore subagent, hybrid approach | Plan mode for single-file fix, direct for migration |
| 17 | 3.5 Iterative Refinement | Concrete examples > prose, TDD, interview pattern | Prose descriptions for inconsistent formatting |
| 18 | 3.6 CI/CD Integration | -p flag, --output-format json, independent review | Missing -p (hangs), same-session self-review |

### Regras de Ouro do Dominio 3
- **Project-level CLAUDE.md** para regras do time (version controlled)
- **Path-specific rules** para convencoes que cruzam diretorios (glob patterns)
- **-p flag** e obrigatorio para CI/CD (sem ele, job fica pendurado)
- **Instancia independente** para code review (auto-review e menos eficaz)

---

## Dominio 4: Prompt Engineering & Structured Output (20%)

> Aparece nos cenarios: CI/CD, Structured Data Extraction.

| Modulo | Task Statement | Conceitos-Chave | Anti-Patterns Testados |
|--------|---------------|-----------------|----------------------|
| 19 | 4.1 Explicit Criteria | Specific categories > vague, false positive trust, code examples | "Be conservative", confidence thresholds |
| 20 | 4.2 Few-Shot Prompting | 2-4 targeted examples, ambiguous cases, reasoning chains | More instructions instead of examples |
| 21 | 4.3 Structured Output | tool_use + JSON schemas, nullable fields, enums | Prompt-based JSON, required fields for optional data |
| 22 | 4.4 Validation-Retry Loops | Error feedback, effectiveness boundary, detected_pattern | Retry for genuinely absent data |
| 23 | 4.5 Batch Processing | Batches API, 50% savings, 24h window, custom_id | Batch for blocking workflows, sync for reports |
| 24 | 4.6 Multi-Instance Review | Independent instance, multi-pass, confidence routing | Same-session self-review, single-pass for many files |

### Regras de Ouro do Dominio 4
- **"Be conservative"** nao funciona — use criterios categoricos explicitos
- **Few-shot examples** > mais instrucoes para consistency
- **tool_use** elimina erros de sintaxe, mas **NAO erros semanticos**
- **Batch API** = latency-tolerant (overnight). **Sync API** = blocking (pre-merge)

---

## Dominio 5: Context Management & Reliability (15%)

> Aparece em quase todos os cenarios, especialmente Customer Support e Multi-Agent Research.

| Modulo | Task Statement | Conceitos-Chave | Anti-Patterns Testados |
|--------|---------------|-----------------|----------------------|
| 25 | 5.1 Context Preservation | Case facts block, lost in the middle, tool result trimming | Progressive summarisation of transactions |
| 26 | 5.2 Escalation & Ambiguity | 3 valid triggers, 2 unreliable, customer explicit request | Sentiment-based escalation, confidence-based |
| 27 | 5.3 Error Propagation | Structured error context, partial results | Silent suppression, workflow termination |
| 28 | 5.4 Codebase Exploration | Context degradation, scratchpad files, /compact | Extended sessions without mitigation |
| 29 | 5.5 Human Review & Confidence | Aggregate trap, stratified sampling, field-level | 97% overall hiding 40% error on specific type |
| 30 | 5.6 Information Provenance | Claim-source mappings, conflict handling, temporal | Arbitrary source selection, attribution loss |

### Regras de Ouro do Dominio 5
- **Nunca resuma dados transacionais** (valores, datas, IDs) — use bloco persistente
- **3 triggers validos de escalacao**: pedido explicito, gap de politica, sem progresso
- **2 triggers invalidos**: sentiment analysis, confidence scores
- **Access failure ≠ empty result** — um requer retry, outro e a resposta

---

## Simulados

| Simulado | Questoes | Para Passar | Cobertura |
|----------|----------|-------------|-----------|
| Dominio 1 | 10 | 8+ | TS 1.1-1.7 |
| Dominio 2 | 7 | 6+ | TS 2.1-2.5 |
| Dominio 3 | 8 | 7+ | TS 3.1-3.6 |
| Dominio 4 | 8 | 7+ | TS 4.1-4.6 |
| Dominio 5 | 6 | 5+ | TS 5.1-5.6 |
| **Final** | **50** | **36+** | **Todos** |

---

## Projetos Praticos (Cenarios do Exame)

| # | Projeto | Stack | Dominios |
|---|---------|-------|----------|
| 1 | Customer Support Resolution Agent | Agent SDK + MCP + Python | 1, 2, 5 |
| 2 | Code Generation with Claude Code | CLAUDE.md + Skills + Claude Code | 3 |
| 3 | Multi-Agent Research System | Agent SDK + Subagents + Python | 1, 2, 5 |
| 4 | Developer Productivity Tools | MCP + Built-in Tools + Claude Code | 2, 3 |
| 5 | Claude Code for CI/CD | GitHub Actions + -p flag + JSON | 3, 4 |
| 6 | Structured Data Extraction | tool_use + Batches API + Python | 4, 5 |

---

## Ordem de Estudo Recomendada

```
Semana 1: Dominio 1 (modulos 01-07) + Simulado D1
Semana 2: Dominio 2 (modulos 08-12) + Simulado D2
Semana 3: Dominio 3 (modulos 13-18) + Simulado D3
Semana 4: Dominio 4 (modulos 19-24) + Simulado D4
Semana 5: Dominio 5 (modulos 25-30) + Simulado D5
Semana 6: Projetos 1-3
Semana 7: Projetos 4-6
Semana 8: Simulado Final + Revisao de gaps
```
