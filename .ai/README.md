# AI Navigation for Zenkai Lab

This directory is the starting point for AI agents working in this repository.
Zenkai Lab is a personal technical mastery environment focused on training material, labs, and study tracks for cloud, platform engineering, SRE, Go, AI, Linux, DevOps, and system design.

## Recommended Reading Order

1. `.ai/README.md`
2. `.ai/project-map.md`
3. `.ai/navigation.md`
4. `.ai/rules.md`
5. `.specs/index.md`
6. The closest training track `README.md` under `treinamentos/`
7. Applicable rules under `.rules/`

## Essential Context Files

- `README.md`: repository intent and training catalog.
- `CLAUDE.md`: project-specific rule for generated PDFs.
- `skills/zenkai-lab.md`: Zenkai pedagogical framework.
- `.ai/project-map.md`: practical repository map.
- `.ai/architecture.md`: current architecture and evidence-based unknowns.
- `.specs/index.md`: active, completed, and archived specs.
- `.rules/documentation.md`: documentation update rules.

## Fast Project Understanding

Start from `README.md` to identify the training area. Then use `.ai/project-map.md` to jump to the specific track, lab, static site, plan, or generated artifact. Most source of truth lives in Markdown files under `treinamentos/`; executable examples are mostly in `treinamentos/system-design/labs`, `treinamentos/system-design/labs-golang`, and Go exercises under `treinamentos/golang/go-mastery`.

## Proposing Changes

Before changing files:

1. Check `.specs/index.md` for existing work.
2. For meaningful or cross-track changes, create or update a spec in `.specs/active/`.
3. Read the closest local `README.md` and any `PLANO-TREINAMENTO.md`.
4. Follow `.rules/` for documentation, structure, testing, and security.
5. Keep changes scoped to the relevant training area.

## Updating Documentation

Update documentation with the change:

- Structure changes: update `.ai/project-map.md`.
- Workflow changes: update `.ai/navigation.md` and `.ai/workflows.md`.
- Architecture or toolchain changes: update `.ai/architecture.md`.
- Spec lifecycle changes: update `.specs/index.md`.
- Unclear assumptions: record them in `.ai/open-questions.md`.

## Files That Should Not Be Ignored

- `CLAUDE.md`
- `skills/zenkai-lab.md`
- `treinamentos/**/README.md`
- `treinamentos/**/PLANO-TREINAMENTO.md`
- `treinamentos/system-design/Makefile`
- `treinamentos/system-design/requirements.txt`
- `treinamentos/system-design/site/data/modules.json`
- `docs/plans/*.md`
- `.ai/`, `.specs/`, `.rules/`, `.agents/`
