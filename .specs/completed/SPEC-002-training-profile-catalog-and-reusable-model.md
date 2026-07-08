# SPEC-002 - Training Profile Catalog and Reusable Model

## Status

Completed

## Context

Zenkai Lab contains multiple training tracks with different audiences, formats, validation styles, and maintenance needs. Future AI agents need a reusable profile model so they can understand each training quickly and create new trainings consistently.

This spec uses the root `README.md` catalog as the official list of active trainings and includes one additional detected training, `treinamentos/devops/github-actions-basico/`, because it has its own README and training plan. Legacy content under `treinamentos/AI/old/` is excluded from active profiles.

## Goal

Create a reusable training profile model and instantiate it for each available training so future agents can:

- Understand the target persona of each training.
- Know what the training promises to deliver.
- Identify prerequisites, format, validation artifacts, and maintenance agent.
- Reuse the same model when adding or redesigning a training.

## Non-goals

- Rewrite course content.
- Change phase/module structure.
- Validate all labs.
- Resolve catalog inconsistencies.

## Reusable Training Profile Model

Use `.specs/templates/training-profile-template.md` for new profiles.

| Field | Purpose |
|---|---|
| ID | Stable identifier, e.g. `TRN-GO-MASTERY`. |
| Training | Official name used in the catalog or track README. |
| Path | Repository path for the training source. |
| Status in catalog | `Root catalog`, `Detected`, `Legacy`, or `Archived`. |
| Maintenance agent | Recommended agent from `.ai/agents.md`. |
| Persona | Primary learner/operator profile. |
| Core promise | Transformation the training should deliver. |
| Primary domains | Main knowledge domains covered. |
| Prerequisites | Minimum entry conditions. |
| Format | Phases, modules, labs, simulados, exercises, or final projects. |
| Validation artifact | What proves mastery. |
| Reuse rules | What future trainings should copy from this profile. |
| Update triggers | What changes require updating this profile. |
| Evidence | Repository files used to infer the profile. |

## Profiles

### TRN-AI-FUNDAMENTOS - AI Fundamentos

| Field | Value |
|---|---|
| Training | AI Fundamentos |
| Path | `treinamentos/AI/Fundamentos/` |
| Status in catalog | Root catalog |
| Maintenance agent | Curriculum Agent + Security Agent |

**Persona:** Engineer who wants to move from casual AI usage to technical AI engineering judgment.

**Core promise:** Build a progressive mental model for LLMs, integrations, autonomy, operation, security, evaluation, and an integrative project.

**Primary domains:** LLM fundamentals, API integration, RAG/context, agents, AI operations, AI security, evaluation.

**Prerequisites:** General engineering literacy and willingness to reason about systems, prompts, tools, telemetry, and evaluation artifacts.

**Format:** 7 phases: `01-fundamentos`, `02-integracoes`, `03-autonomia`, `04-operacao`, `05-seguranca`, `06-avaliacao`, `projeto-integrador`.

**Validation artifact:** Diagram, trade-off table, evaluated prompt, test, rubric, trace, threat model, benchmark, or justified technical decision.

**Reuse rules:** Use when designing concept-to-system AI trainings. Preserve the sequence `fundamentos -> integracoes -> autonomia -> operacao -> seguranca -> avaliacao -> projeto`.

**Update triggers:** New phase, changed AI safety model, new evaluation approach, or changed project-integrator criteria.

**Evidence:** `README.md`, `treinamentos/AI/Fundamentos/README.md`.

### TRN-CLAUDE-CODE - Claude Code

| Field | Value |
|---|---|
| Training | Claude Code |
| Path | `treinamentos/AI/claude/` |
| Status in catalog | Root catalog |
| Maintenance agent | Curriculum Agent + DevOps Agent |

**Persona:** Developer who wants to use Claude Code as a professional engineering tool from terminal workflows to deployable projects.

**Core promise:** Go from basic installation and daily use to advanced Claude Code workflows, automation, subagents, MCP, skills, and hands-on portfolio projects.

**Primary domains:** Claude Code CLI, IDE integration, token/context management, `CLAUDE.md`, `.claude/`, permissions, slash commands, skills, MCP, subagents, hooks, worktrees, CI/CD, full-stack projects.

**Prerequisites:** Terminal, Git, programming familiarity, basic web knowledge for practical modules, Anthropic Pro/Max account.

**Format:** 18 modules across 4 levels: iniciante, intermediario, avancado, pratico.

**Validation artifact:** Completed practical labs and 3 portfolio projects: web page, full-stack app, and final SaaS-style dashboard.

**Reuse rules:** Use for tool-mastery trainings where each level increases operational maturity and ends with applied projects.

**Update triggers:** Claude Code CLI changes, new permission modes, MCP changes, skill format changes, or project stack changes.

**Evidence:** `README.md`, `treinamentos/AI/claude/README.md`.

### TRN-CLAUDE-ARCHITECT - Claude Certified Architect

| Field | Value |
|---|---|
| Training | Claude Certified Architect |
| Path | `treinamentos/AI/claude-certified-architect/` |
| Status in catalog | Root catalog |
| Maintenance agent | Curriculum Agent + Security Agent |

**Persona:** AI architect preparing for Anthropic-style architecture and certification scenarios.

**Core promise:** Convert the Claude Certified Architect Foundations exam guide into practical architecture mastery across agentic systems, tools, MCP, Claude Code workflows, prompting, context, and reliability.

**Primary domains:** Agentic architecture, multi-agent orchestration, tool design, MCP, Claude Code config, prompt engineering, structured output, context management, reliability, provenance.

**Prerequisites:** Python 3.10+, Node.js 18+, Git, Claude Code, Anthropic account, REST/API literacy.

**Format:** 5 domains, 30 modules, domain simulados, final exam, and 6 scenario projects.

**Validation artifact:** Calibrated simulados, 50-question final exam, and scenario projects for support agent, code generation, research, productivity, CI/CD, and extraction.

**Reuse rules:** Use for certification-style trainings where exam domains map to practical modules and simulated scenarios.

**Update triggers:** Anthropic exam guide changes, Agent SDK changes, MCP changes, Claude Code config changes, or scoring/rubric changes.

**Evidence:** `README.md`, `treinamentos/AI/claude-certified-architect/README.md`.

### TRN-AWS-SAA-C03 - AWS Solutions Architect Associate

| Field | Value |
|---|---|
| Training | AWS Solutions Architect Associate (SAA-C03) |
| Path | `treinamentos/cloud/aws/certification/associate/solutions-architect/` |
| Status in catalog | Root catalog |
| Maintenance agent | Curriculum Agent + SRE/Platform Agent |

**Persona:** Cloud engineer preparing for AWS SAA-C03 and architecture decision-making under exam constraints.

**Core promise:** Build exam-ready AWS architecture judgment across secure, resilient, high-performance, and cost-optimized designs.

**Primary domains:** AWS fundamentals, IAM, compute, storage, databases, networking, security, monitoring, messaging, resilience, cost optimization, migration, final simulation.

**Prerequisites:** Basic cloud literacy, ability to read AWS documentation, English exam readiness.

**Format:** 13 modules, topic-level practice questions, cumulative 65-question module simulados, and a final simulado.

**Validation artifact:** Module simulados under exam-like constraints and final SAA-C03-style simulado.

**Reuse rules:** Use for vendor-certification trainings with official exam domains, cumulative simulated exams, and documentation-based study loops.

**Update triggers:** AWS SAA-C03 guide changes, service changes, module additions, simulado changes, or catalog path correction.

**Evidence:** `README.md`, `treinamentos/cloud/aws/certification/associate/solutions-architect/PLANO-TREINAMENTO.md`, module READMEs.

**Open question:** The root catalog links to this path, but the path does not currently contain a root `README.md`; `PLANO-TREINAMENTO.md` is the current root source.

### TRN-GITHUB-ACTIONS - GitHub Actions

| Field | Value |
|---|---|
| Training | GitHub Actions |
| Path | `treinamentos/pipeline/github-actions/` |
| Status in catalog | Root catalog |
| Maintenance agent | DevOps Agent |

**Persona:** Engineer who needs to become operational with GitHub Actions quickly.

**Core promise:** Learn the minimum useful model to create, read, debug, and adapt CI/CD workflows in about 2 hours.

**Primary domains:** Workflows, triggers, jobs, steps, runners, actions, Node/Go CI, `needs`, `if`, `env`, `secrets`, logs, reusable pipeline templates.

**Prerequisites:** GitHub account, repository for practice, basic Git, basic stack knowledge.

**Format:** One practical 2-hour module with mental model, YAML anatomy, templates, common errors, and checklist.

**Validation artifact:** A working CI pipeline that installs dependencies, runs quality checks, tests, build, and optionally deploy-related jobs.

**Reuse rules:** Use for short operational trainings that optimize for immediate usefulness over encyclopedic coverage.

**Update triggers:** GitHub Actions syntax changes, action version updates, new stack templates, or security guidance changes.

**Evidence:** `README.md`, `treinamentos/pipeline/github-actions/README.md`.

### TRN-GITHUB-ACTIONS-BASICO - GitHub Actions Basico

| Field | Value |
|---|---|
| Training | GitHub Actions Basico |
| Path | `treinamentos/devops/github-actions-basico/` |
| Status in catalog | Detected |
| Maintenance agent | DevOps Agent |

**Persona:** Beginner who needs a first functional GitHub Actions CI pipeline in a short session.

**Core promise:** Create, run, and validate a basic CI workflow in 60 minutes.

**Primary domains:** Workflow basics, events, jobs, steps, runners, `env`, `vars`, `secrets`, artifacts, Docker image build basics.

**Prerequisites:** Basic Git, GitHub, and terminal usage.

**Format:** Single beginner module with required practical lab.

**Validation artifact:** `.github/workflows/ci.yml` running on `push` and `pull_request`, with checkout, runtime setup, dependency install, checks, build, artifact upload, and optional Docker image build.

**Reuse rules:** Use for one-hour starter trainings with minimal theory and a concrete hands-on output.

**Update triggers:** If this track is merged with `treinamentos/pipeline/github-actions/`, moved, or added to the root catalog.

**Evidence:** `treinamentos/devops/github-actions-basico/README.md`, `treinamentos/devops/github-actions-basico/PLANO-TREINAMENTO.md`.

### TRN-GO-MASTERY - Go Mastery

| Field | Value |
|---|---|
| Training | Go Mastery |
| Path | `treinamentos/golang/go-mastery/` |
| Status in catalog | Root catalog |
| Maintenance agent | Go Labs Agent + SRE/Platform Agent |

**Persona:** DevOps, SRE, or platform engineer learning Go to build internal tools and cloud-native integrations.

**Core promise:** Progress from Go basics to production-grade tooling for Kubernetes, Terraform, Prometheus, CLIs, APIs, tests, and architecture.

**Primary domains:** Go fundamentals, structs, interfaces, collections, modules, concurrency, testing, HTTP, databases, CLIs, architecture, production, observability, platform engineering.

**Prerequisites:** Basic programming logic, terminal, Git, willingness to debug and write code.

**Format:** 12+ phases, labs, exercises, phase projects, final challenge, and a challenge bank.

**Validation artifact:** Completed exercises, phase projects, at least two final challenges, and use of evaluation guidance.

**Reuse rules:** Use for programming-language mastery tracks that combine 20% theory, 30% guided labs, 30% exercises, and 20% phase project.

**Update triggers:** Go version changes, new phase/project, dependency changes, lab validation changes, or challenge-bank updates.

**Evidence:** `README.md`, `treinamentos/golang/go-mastery/README.md`.

### TRN-LINUX-DIAGNOSTICO - Diagnostico de Recursos Linux

| Field | Value |
|---|---|
| Training | Diagnostico de Recursos Linux |
| Path | `treinamentos/linux/diagnostico-recursos/` |
| Status in catalog | Root catalog |
| Maintenance agent | SRE/Platform Agent |

**Persona:** SRE or DevOps engineer diagnosing Linux resource incidents in production-like environments.

**Core promise:** Provide an operational diagnostic flow for CPU, memory, I/O, processes, file descriptors, systemd cgroups, and OOM events.

**Primary domains:** Linux process inspection, `/proc`, kernel logs, resource pressure, cgroups, OOM, I/O diagnostics, historical metrics.

**Prerequisites:** Linux shell basics and incident triage mindset.

**Format:** Tool-by-tool operational guide with a diagnostic flow and scenario table.

**Validation artifact:** Correct command sequence and diagnosis path for a concrete incident symptom.

**Reuse rules:** Use for operational runbook-style trainings where the first value is triage flow and command selection.

**Update triggers:** New diagnostic tool, command change, new incident scenario, or changed Linux/systemd behavior.

**Evidence:** `README.md`, `treinamentos/linux/diagnostico-recursos/README.md`.

### TRN-SRE-MASTERY - SRE Mastery

| Field | Value |
|---|---|
| Training | SRE Mastery |
| Path | `treinamentos/sre/sre-mastery/` |
| Status in catalog | Root catalog |
| Maintenance agent | SRE/Platform Agent |

**Persona:** Engineer learning to operate reliable systems in production with measurable outcomes.

**Core promise:** Build SRE competence through SLI/SLO foundations, monitoring, incidents, toil reduction, automation, and chaos engineering.

**Primary domains:** SLI, SLO, error budget, PromQL, dashboards, alerting, incident management, runbooks, postmortems, toil, k6, Toxiproxy, chaos experiments.

**Prerequisites:** Linux, basic scripting, distributed systems basics, networking basics, Docker basics.

**Format:** 4 phases with labs, exercises, and phase projects.

**Validation artifact:** SLO for an API, alerting strategy, runbook/postmortem, chaos experiment, and automation deliverable.

**Reuse rules:** Use for reliability trainings that require local execution, operational evidence, and production-grade review criteria.

**Update triggers:** New observability stack guidance, new incident workflow, changed SLO conventions, or lab dependency changes.

**Evidence:** `README.md`, `treinamentos/sre/sre-mastery/README.md`.

### TRN-SYSTEM-DESIGN-AWS - System Design on AWS

| Field | Value |
|---|---|
| Training | System Design on AWS |
| Path | `treinamentos/system-design/` |
| Status in catalog | Root catalog |
| Maintenance agent | System Design Architect Agent |

**Persona:** Senior/staff-track engineer learning to reason about distributed systems and defend architecture trade-offs.

**Core promise:** Build a progressive model from fundamentals through communication, data, resilience, scalability, performance, global distribution, security, observability, delivery, real cases, and final design.

**Primary domains:** Requirements, estimation, communication, APIs, consistency, architecture, resilience, consensus, scalability, caching, edge, security, observability, deployment, trade-offs.

**Prerequisites:** Backend/system basics, HTTP, databases, and willingness to design before selecting technology.

**Format:** Reorganized phase map, Markdown modules, diagrams, Python/FastAPI labs, Go labs, static site, final challenge, and staff interview guide.

**Validation artifact:** Final architecture challenge, defensible trade-off decisions, lab execution, and staff-style interview reasoning.

**Reuse rules:** Use for architecture trainings that need phase maps, diagrams, labs, and explicit reasoning order.

**Update triggers:** Module move, `site/data/modules.json` change, lab change, diagram update, or phase-map change.

**Evidence:** `README.md`, `treinamentos/system-design/README.md`, `treinamentos/system-design/Makefile`, `treinamentos/system-design/site/README.md`.

### TRN-SYSTEM-DESIGN-ESSENTIALS - System Design Essentials

| Field | Value |
|---|---|
| Training | System Design Essentials |
| Path | `treinamentos/cloud/system-design-essentials/` |
| Status in catalog | Root catalog |
| Maintenance agent | System Design Architect Agent |

**Persona:** Engineer who needs the essential system design model quickly without a full course.

**Core promise:** Learn the minimum useful model for requirements, load, bottlenecks, classic components, trade-offs, and an initial defensible design in 2 hours.

**Primary domains:** Requirements, non-functional requirements, estimation, cache, queue, replicas, API gateway, rate limiting, load balancer, databases, trade-offs.

**Prerequisites:** Basic HTTP, basic database/cache awareness, ability to draw a system.

**Format:** One 2-hour practical module with demo-first teaching, Feynman analogy, progressive abstraction, checklist, and final checkpoint.

**Validation artifact:** A simple system design sketch with numbers, bottleneck analysis, and trade-off explanation.

**Reuse rules:** Use for compressed essentials trainings where scope discipline matters more than coverage breadth.

**Update triggers:** New essential component model, changed source bibliography, or revised 2-hour exercise.

**Evidence:** `README.md`, `treinamentos/cloud/system-design-essentials/README.md`.

## Catalog and Structure Decisions

- The root `README.md` remains the official active training catalog.
- `.ai/training-profiles.md` is the quick lookup surface.
- This spec is the durable reusable model and profile source.
- `.specs/templates/training-profile-template.md` is the copyable template for future profiles.
- Detected but uncataloged active-looking trainings should be marked as `Detected` until the root catalog is updated.

## Impacted files

- `.ai/training-profiles.md`
- `.ai/project-map.md`
- `.ai/navigation.md`
- `.specs/index.md`
- `.specs/templates/training-profile-template.md`
- `.specs/completed/SPEC-002-training-profile-catalog-and-reusable-model.md`

## Acceptance criteria

- Each available training has a concise, reusable profile.
- The profile model is documented as a template.
- The spec index includes `SPEC-002`.
- AI navigation points to the profiles.
- Catalog inconsistencies are recorded in the profile notes.

## Validation

- Read root catalog and training READMEs/plans.
- Verified detected AWS root uses `PLANO-TREINAMENTO.md` instead of root `README.md`.
- No training content or executable lab behavior changed.
