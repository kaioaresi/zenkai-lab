# Training Profiles

This file is the quick navigation layer for available Zenkai Lab trainings. The reusable model and full profile rationale are stored in `.specs/completed/SPEC-002-training-profile-catalog-and-reusable-model.md`.

## Profile Model

Use this structure when creating or revising a training profile:

| Field | Purpose |
|---|---|
| ID | Stable identifier for references and specs. |
| Training | Official training name. |
| Path | Repository path for the training source. |
| Status in catalog | Whether it appears in the root `README.md` catalog or was detected in `treinamentos/`. |
| Persona | The learner or operator profile the training is built for. |
| Core promise | The transformation the training should deliver. |
| Primary domains | Knowledge areas covered. |
| Prerequisites | Minimum entry conditions. |
| Format | Phases, modules, labs, simulados, or exercises. |
| Validation artifact | What proves the learner actually mastered the material. |
| Maintenance agent | Recommended agent from `.ai/agents.md`. |

## Available Training Profiles

| ID | Training | Path | Persona | Core promise | Maintenance agent |
|---|---|---|---|---|---|
| TRN-AI-FUNDAMENTOS | AI Fundamentos | `treinamentos/AI/Fundamentos/` | Engineer building reliable LLM/agent systems | Build technical judgment from LLM fundamentals to evaluation and security | Curriculum Agent + Security Agent |
| TRN-CLAUDE-CODE | Claude Code | `treinamentos/AI/claude/` | Developer adopting Claude Code professionally | Go from basic terminal usage to advanced workflows and deployable projects | Curriculum Agent + DevOps Agent |
| TRN-CLAUDE-ARCHITECT | Claude Certified Architect | `treinamentos/AI/claude-certified-architect/` | AI architect preparing for Anthropic-style architecture scenarios | Master agentic architecture, tools, MCP, Claude Code config, prompting, and reliability | Curriculum Agent + Security Agent |
| TRN-AWS-SAA-C03 | AWS Solutions Architect Associate | `treinamentos/cloud/aws/certification/associate/solutions-architect/` | Cloud engineer preparing for SAA-C03 | Build exam-ready AWS architecture decision-making through modules and cumulative simulados | Curriculum Agent + SRE/Platform Agent |
| TRN-GITHUB-ACTIONS | GitHub Actions | `treinamentos/pipeline/github-actions/` | Engineer who needs useful CI/CD quickly | Become operational with GitHub Actions pipelines in about 2 hours | DevOps Agent |
| TRN-GITHUB-ACTIONS-BASICO | GitHub Actions Basico | `treinamentos/devops/github-actions-basico/` | Beginner needing a first CI pipeline | Create, run, and validate a basic GitHub Actions CI workflow in 60 minutes | DevOps Agent |
| TRN-GO-MASTERY | Go Mastery | `treinamentos/golang/go-mastery/` | DevOps, SRE, or platform engineer learning Go | Progress from basics to production-grade cloud-native tooling | Go Labs Agent + SRE/Platform Agent |
| TRN-LINUX-DIAGNOSTICO | Diagnostico de Recursos Linux | `treinamentos/linux/diagnostico-recursos/` | SRE or DevOps engineer handling Linux resource incidents | Diagnose CPU, memory, I/O, process, and OOM issues with operational commands | SRE/Platform Agent |
| TRN-SRE-MASTERY | SRE Mastery | `treinamentos/sre/sre-mastery/` | Engineer learning production reliability | Operate reliable systems using SLOs, monitoring, incidents, toil reduction, and chaos | SRE/Platform Agent |
| TRN-ALEXANDRIA-SYSTEM-DESIGN | Alexandria Academy — System Design | `treinamentos/system-design/` | Engineer progressing from foundations to Staff-level architecture decisions | Learn to understand, build, explain, criticize, document, and defend large-scale distributed systems | System Design Architect Agent |
| TRN-SYSTEM-DESIGN-ESSENTIALS | System Design Essentials | `treinamentos/cloud/system-design-essentials/` | Engineer needing the essential system design mental model fast | Learn the minimum useful design model for load, bottlenecks, trade-offs, and diagrams in 2 hours | System Design Architect Agent |

## Catalog Notes

- `TRN-GITHUB-ACTIONS-BASICO` exists under `treinamentos/devops/` but is not listed in the root `README.md` catalog.
- `TRN-AWS-SAA-C03` is listed in the root `README.md`, but the path has no root `README.md`; its current root source is `PLANO-TREINAMENTO.md` plus module READMEs.
- Legacy material under `treinamentos/AI/old/` is intentionally excluded from active profiles because it is not listed as active training in the root catalog.
