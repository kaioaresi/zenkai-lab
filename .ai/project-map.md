# Project Map

| Area | Path | Purpose | When to access |
|---|---|---|---|
| Repository overview | `README.md` | Explains Zenkai Lab intent, focus areas, and training catalog. | Start of any repository analysis or catalog update. |
| Claude project rules | `CLAUDE.md` | Stores project-specific rule that generated PDFs must go under `pdfs/`. | Before generating or moving PDFs. |
| Zenkai skill | `skills/zenkai-lab.md` | Defines the pedagogical persona and training-generation model. | When creating or revising training modules and labs. |
| AI navigation | `.ai/` | AI-facing repository map, architecture, workflows, conventions, and open questions. | Before changing files and after structural changes. |
| Training profiles | `.ai/training-profiles.md` | Quick profile catalog for active/detected trainings and their target personas. | When choosing, comparing, creating, or revising a training track. |
| Specs | `.specs/` | Spec-driven development records, templates, and lifecycle index. | Before meaningful changes and when documenting decisions. |
| Rules | `.rules/` | Practical repository rules for code, docs, tests, architecture, and security. | Before implementation or review. |
| Agent instructions | `.agents/` | Role-specific AI agent responsibilities. | When selecting a specialist workflow. |
| General docs | `docs/` | Analysis reports and improvement plans. | When reviewing prior analysis or planning course changes. |
| Plans | `docs/plans/` | Dated implementation and analysis plans. | Before continuing prior initiatives. |
| PDF analyses | `docs/analise-golang-pdfs/` | Agent-generated Go course analysis reports. | When improving Go Mastery from PDF references. |
| Generated PDFs | `pdfs/` | Root location for generated PDFs and HTML-derived PDF artifacts. | When creating or locating generated PDFs. |
| Images | `img/` | Repository visual assets, including README banner. | When updating branding or visuals. |
| Training root | `treinamentos/` | Main content tree for all training tracks. | For any course, lab, or curriculum work. |
| AI trainings | `treinamentos/AI/` | AI, Claude, Claude Certified Architect, and legacy AI training material. | When editing AI engineering or Claude-related courses. |
| Cloud trainings | `treinamentos/cloud/` | AWS certification and system design essentials content. | When editing cloud architecture or AWS material. |
| AWS SAA-C03 | `treinamentos/cloud/aws/certification/associate/solutions-architect/` | AWS Solutions Architect Associate modules, simulados, and training plan. | When editing AWS certification material. |
| DevOps trainings | `treinamentos/devops/` | DevOps training tracks, currently GitHub Actions basics. | When editing DevOps-specific modules. |
| Pipeline trainings | `treinamentos/pipeline/` | CI/CD pipeline content, currently GitHub Actions. | When editing pipeline-specific training. |
| Go Mastery | `treinamentos/golang/go-mastery/` | Main Go course for DevOps, SRE, and platform engineers. | When editing Go modules, labs, exercises, or challenges. |
| Linux diagnostics | `treinamentos/linux/diagnostico-recursos/` | Linux resource diagnostics guide. | When editing operational Linux diagnostics. |
| SRE Mastery | `treinamentos/sre/sre-mastery/` | SRE training on SLOs, monitoring, incidents, toil, and chaos. | When editing SRE or reliability material. |
| System Design | `treinamentos/system-design/` | System Design on AWS course, labs, diagrams, site, and PDF generation. | When editing distributed systems content or runnable labs. |
| System Design labs | `treinamentos/system-design/labs/` | Python/FastAPI labs, Docker Compose files, Nginx config, and simulations. | When changing Python-based system design labs. |
| System Design Go labs | `treinamentos/system-design/labs-golang/` | Go alternatives for system design labs, each with its own `go.mod`. | When changing Go implementations of system design labs. |
| System Design static site | `treinamentos/system-design/site/` | HTML/CSS/JS course navigation app with localStorage progress. | When editing the training web UI or module list. |
| System Design diagrams | `treinamentos/system-design/assets/diagrams/` | SVG diagrams used by the system design course. | When adding or changing visual explanations. |
| System Design build tooling | `treinamentos/system-design/Makefile` | Commands for setup, labs, Redis, Docker examples, and static site. | When running or updating system design lab workflows. |
| Python lab dependencies | `treinamentos/system-design/requirements.txt` | Python dependencies for system design labs. | Before running Python labs or changing dependencies. |
| Draft notes | `rascunho.md` | Draft material. | Only when explicitly relevant; avoid treating as source of truth. |
