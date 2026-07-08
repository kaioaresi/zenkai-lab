# Agents and Knowledge Domains

## Knowledge Domain Matrix

| Domain | Why it is needed | Evidence in repo | Suggested agent |
|---|---|---|---|
| Documentation | The repository is primarily Markdown curricula, plans, and analyses. | `README.md`, `treinamentos/**/README.md`, `docs/plans/` | Documentation Agent |
| Curriculum and Pedagogy | Training quality depends on progressive modules, labs, validation, and assessment. | `skills/zenkai-lab.md`, `PLANO-TREINAMENTO.md` files | Curriculum Agent |
| System Design | One major track is System Design on AWS with diagrams, phases, labs, and a site. | `treinamentos/system-design/` | System Design Architect Agent |
| Go Engineering | Go Mastery and system design Go labs contain many executable examples. | `treinamentos/golang/go-mastery/`, `treinamentos/system-design/labs-golang/` | Go Labs Agent |
| Python Labs | System design Python labs use FastAPI, Uvicorn, Redis, and load-test clients. | `treinamentos/system-design/labs/`, `requirements.txt` | Python Labs Agent |
| Frontend | The system design course includes a static HTML/CSS/JS app. | `treinamentos/system-design/site/` | Frontend Agent |
| SRE and Platform | SRE, Linux diagnostics, Kubernetes/platform topics, observability, chaos, and Terraform are present. | `treinamentos/sre/`, `treinamentos/linux/`, Go platform phases | SRE/Platform Agent |
| DevOps and CI/CD | Pipeline training exists and Makefile/Docker workflows support labs. | `treinamentos/pipeline/`, `treinamentos/devops/`, `Makefile` | DevOps Agent |
| Security | AI and system design security modules plus auth/rate-limit labs require security review. | `treinamentos/AI/Fundamentos/05-seguranca/`, `fase-08-seguranca-fronteiras-confianca`, `lab_08_*` | Security Agent |
| Review and Quality | Broad content changes need link, consistency, and validation review. | Large multi-track repository with no central CI | Reviewer Agent |

## Required Agents

| Agent | Responsibility | When to use | Required files |
|---|---|---|---|
| Documentation Agent | Maintain navigation, docs, maps, specs, and README consistency. | Any docs, structure, or catalog update. | `.ai/README.md`, `.ai/project-map.md`, `.rules/documentation.md`, `.specs/index.md` |
| Reviewer Agent | Review changes for risks, broken links, missing validation, and stale docs. | Before finalizing any meaningful change. | `.ai/rules.md`, `.rules/`, changed files, closest README |
| Curriculum Agent | Design or revise training modules using the Zenkai model. | New modules, course restructuring, labs, rubrics. | `skills/zenkai-lab.md`, track README, `PLANO-TREINAMENTO.md` |
| System Design Architect Agent | Maintain system design course architecture, diagrams, labs, and static site alignment. | System design content, labs, diagrams, or site changes. | `treinamentos/system-design/README.md`, `Makefile`, `site/README.md` |
| Go Labs Agent | Work on Go exercises, labs, tests, and examples. | Go Mastery or `labs-golang` changes. | Go track README, nearest `go.mod`, `.rules/testing.md` |
| Python Labs Agent | Work on Python/FastAPI system design labs. | Python lab changes or dependency changes. | `requirements.txt`, `Makefile`, target lab file |
| Frontend Agent | Maintain the static training site. | HTML/CSS/JS/module metadata changes. | `site/README.md`, `site/index.html`, `site/app.js`, `site/data/modules.json` |
| SRE/Platform Agent | Work on SRE, Linux, observability, platform, Kubernetes, Terraform topics. | Reliability/platform course changes. | SRE README, Linux README, related Go platform phase |
| DevOps Agent | Work on Makefile, Docker, pipeline training, and CI/CD content. | Lab workflow, Docker, GitHub Actions, or pipeline changes. | `Makefile`, pipeline/devops track README |
| Security Agent | Review auth, secrets, trust boundaries, AI safety, and security modules. | Security-sensitive docs or labs. | `.rules/security.md`, relevant security module |
