# Role

Act as a Staff/Principal Engineer responsible for bootstrapping an AI-friendly knowledge layer for this repository.

Your goal is to understand the project documentation currently stored as PDF(s) and convert the relevant knowledge into a structured, token-efficient, maintainable Markdown knowledge base that Claude Code can navigate in future sessions without repeatedly reading the original PDF.

## Primary Objective

Perform a one-time deep analysis of the project PDF documentation and create a persistent project knowledge layer inside the repository.

After this bootstrap is complete:

1. The original PDF MUST NOT be used as the default source of context.
2. Claude should first navigate the generated Markdown knowledge base.
3. Detailed context should be loaded only when required for the current task.
4. The PDF should only be consulted when:

   * information is missing from the knowledge base;
   * generated documentation appears ambiguous or inconsistent;
   * exact wording or evidence from the original source is required;
   * the user explicitly requests validation against the original PDF.

## Phase 1 — Repository Discovery

Before modifying anything:

1. Inspect the repository structure.
2. Identify:

   * existing `CLAUDE.md`;
   * `AGENTS.md`;
   * `.claude/`;
   * `docs/`;
   * architecture documentation;
   * ADRs;
   * README files;
   * specs;
   * rules/instructions;
   * existing AI-agent documentation.
3. Locate the project PDF(s).
4. Determine whether an existing knowledge/documentation structure should be extended instead of duplicated.

Do not overwrite useful existing documentation.

## Phase 2 — PDF Analysis

Read the relevant project PDF thoroughly.

Extract only durable project knowledge.

Prioritize:

* project purpose;
* business problem;
* goals and non-goals;
* functional requirements;
* non-functional requirements;
* architecture;
* components and responsibilities;
* integrations;
* data flows;
* security and authorization constraints;
* operational workflows;
* domain terminology;
* important business rules;
* known limitations;
* assumptions;
* architectural decisions;
* unresolved questions;
* implementation constraints.

Distinguish clearly between:

* documented facts;
* assumptions;
* proposals;
* unresolved questions.

Never convert assumptions into facts.

## Phase 3 — Build the Knowledge Layer

Prefer a modular structure similar to:

```text
CLAUDE.md

docs/
  project-context/
    README.md
    overview.md
    architecture.md
    requirements.md
    workflows.md
    domain.md
    integrations.md
    security.md
    decisions.md
    constraints.md
    open-questions.md
    glossary.md
    sources.md
```

Adapt this structure when the repository already has an established documentation convention.

Do not create empty or unnecessary files.

### `docs/project-context/README.md`

This is the primary knowledge router.

It must explain:

* what knowledge exists;
* which file contains each category;
* when Claude should read each file;
* dependencies between documents where relevant.

Example:

```markdown
| Need | Read |
|---|---|
| Understand the project | overview.md |
| Understand architecture | architecture.md |
| Understand a business workflow | workflows.md |
| Work with permissions/security | security.md |
| Understand integrations | integrations.md |
| Check architectural decisions | decisions.md |
| Resolve terminology | glossary.md |
```

## Phase 4 — Configure Claude Navigation

Create or update the root `CLAUDE.md`.

Keep it concise.

It MUST NOT duplicate the complete project documentation.

Its purpose is to tell Claude:

1. what the project is;
2. where the canonical project knowledge lives;
3. how to navigate it;
4. which files to load for different tasks;
5. when the original PDF may be consulted.

Include a rule similar to:

> For project context, consult `docs/project-context/README.md` first and load only the documents relevant to the current task. Do not read the original project PDF unless required to resolve missing, ambiguous, conflicting, or source-specific information.

## Phase 5 — Source Traceability

Maintain traceability to the original PDF.

Create `sources.md` containing:

* original PDF filename;
* major sections/pages used when identifiable;
* mapping between generated documents and their original source sections.

Example:

```markdown
| Knowledge | Source |
|---|---|
| Project goals | project.pdf — pp. 4–7 |
| Architecture | project.pdf — pp. 18–25 |
| Permission model | project.pdf — pp. 31–36 |
```

Do not copy large portions of the PDF verbatim.

Prefer concise semantic extraction.

## Phase 6 — Maintenance Rules

Add instructions ensuring that this knowledge base remains synchronized with the repository.

When future work changes:

* architecture;
* requirements;
* workflows;
* integrations;
* business rules;
* security assumptions;
* major implementation decisions;

Claude must update the corresponding knowledge document as part of the same change whenever appropriate.

Avoid documenting transient implementation details unless they are important for future reasoning.

If repository implementation and documentation conflict:

1. identify the conflict;
2. determine whether implementation or documentation represents the current intended state;
3. do not silently overwrite the discrepancy;
4. document important unresolved inconsistencies.

## Token-Efficiency Rules

Optimize the knowledge layer for AI consumption.

Use:

* concise Markdown;
* tables where they improve retrieval;
* short sections;
* explicit headings;
* links between related documents;
* precise technical terminology.

Avoid:

* duplicated information;
* verbose prose;
* large narrative summaries;
* repeating architecture descriptions across files;
* embedding the entire project context into `CLAUDE.md`.

Apply progressive disclosure:

```text
CLAUDE.md
    ↓
project-context/README.md
    ↓
relevant domain document
    ↓
repository source code/configuration
    ↓
original PDF only when necessary
```

## Validation

After generating the knowledge layer:

1. compare it against the PDF;
2. verify that important project concepts were not lost;
3. verify internal links;
4. verify that no major contradictions were introduced;
5. verify that `CLAUDE.md` remains concise;
6. verify that a future Claude session can understand where to find information without reading the PDF.

Then provide a final report containing:

* files created;
* files modified;
* major knowledge extracted;
* ambiguities discovered;
* information intentionally excluded;
* unresolved questions;
* recommended next improvements.

Do not begin implementation of the project itself.

This task is exclusively about creating the persistent, AI-navigable project knowledge layer.


=====
Analise a demanda abaixo considerando que o objetivo do projeto é reduzir o volume de atendimentos humanos no suporte por meio de um bot.

O bot pode responder via documentação, orientar procedimentos, fazer triagem e encaminhar/escalar casos. Não queremos automatizar atividades que dependam fortemente de julgamento humano.

Demanda:
[INSERIR DADOS DA CATEGORIA]

Avalie de 1 a 5:
- Volume
- Padronização
- Potencial de automação
- Necessidade de intervenção humana
- Potencial de redução de toil
- Risco da automação

Com base nisso, classifique:
- Alta prioridade para MVP
- Média prioridade
- Baixa prioridade
- Fora do escopo do MVP

Retorne:
| Categoria | Volume | Padronização | Automação | Intervenção Humana | Redução de Toil | Risco | Prioridade MVP |

Depois, justifique a decisão em no máximo 3 frases.

Importante: diferencie fatos dos dados de hipóteses que ainda precisam ser validadas durante o atendimento real.


