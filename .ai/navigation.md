# Task-Based Navigation

## I want to understand the project. Where do I start?

Read `README.md`, then `.ai/project-map.md`, then the `README.md` for the relevant training track under `treinamentos/`. For the project philosophy, read `skills/zenkai-lab.md`.

## I want to add or revise a training module. Where do I look?

Start with the track root:

- AI: `treinamentos/AI/`
- Cloud/AWS: `treinamentos/cloud/`
- Go: `treinamentos/golang/go-mastery/`
- Linux diagnostics: `treinamentos/linux/diagnostico-recursos/`
- SRE: `treinamentos/sre/sre-mastery/`
- System Design: `treinamentos/system-design/`

Read the closest `README.md`, any `PLANO-TREINAMENTO.md`, and `skills/zenkai-lab.md`. For large changes, create or update a spec in `.specs/active/`.

## I want to choose or model a training profile. Where do I look?

Start with `.ai/training-profiles.md` for the quick catalog. Use `.specs/completed/SPEC-002-training-profile-catalog-and-reusable-model.md` for the full reusable model and `.specs/templates/training-profile-template.md` when creating a new profile.

If the training is not listed in the root `README.md`, mark it as `Detected` until the catalog is intentionally updated.

## I want to change labs or executable examples. Where do I look?

- Legacy Python/FastAPI system design labs: `treinamentos/system-design-old/labs/`
- Legacy Go system design labs: `treinamentos/system-design-old/labs-golang/`
- Go Mastery exercises and labs: `treinamentos/golang/go-mastery/**/labs/` and `treinamentos/golang/go-mastery/**/exercicios/`
- Legacy Docker examples: `treinamentos/system-design-old/labs/*docker-compose*.yml` and `treinamentos/system-design-old/labs/*Dockerfile`

Validate with the smallest applicable command from the local README or Makefile.

## I want to change the static training site. Where do I look?

The new Alexandria Academy track does not have a static site yet. The previous implementation is retained at `treinamentos/system-design-old/site/` for consultation.

- `index.html`: structure.
- `styles.css`: visual layout.
- `app.js`: state, localStorage, import/export, module rendering.
- `data/modules.json`: module metadata and content paths.
- `README.md`: usage and storage behavior.

Do not treat the legacy site as the active Alexandria Academy interface.

## I want to change templates or generated artifacts. Where do I look?

- Spec templates: `.specs/templates/`
- Course generation plans and prior work: `docs/plans/`
- Generated PDFs: `pdfs/`
- PDF rule: `CLAUDE.md`

Do not save generated PDFs in the repository root.

## I want to change CI/CD. Where do I look?

There is no `.github/` workflow directory in the current repository snapshot. Existing CI/CD learning material lives in:

- `treinamentos/pipeline/github-actions/`
- `treinamentos/devops/github-actions-basico/`
- Go Mastery production/CI examples under `treinamentos/golang/go-mastery/fase-10-o-mestre/`

If adding real CI, create a spec first and update `.ai/project-map.md`.

## I want to validate security. Where do I look?

Read `.rules/security.md`, then inspect:

- AI security content: `treinamentos/AI/Fundamentos/05-seguranca/`
- Alexandria Academy security roadmap: `treinamentos/system-design/03-level-iii-professional/README.md`
- Legacy auth/rate-limit/tenant labs: `treinamentos/system-design-old/labs-golang/lab_08_*`
- SRE incident and chaos material: `treinamentos/sre/sre-mastery/`

For executable labs, do not introduce real secrets or external credentials.

## I want to update docs. Where do I look?

Use `.rules/documentation.md`, then update the closest README or plan. For repository-wide docs, update `.ai/` and `.specs/index.md` when relevant.

## I want to understand architecture. Where do I look?

Read `.ai/architecture.md`, then:

- `README.md` for repository intent.
- `treinamentos/system-design/README.md` for the Alexandria Academy course structure.
- The four level READMEs for the progressive curriculum roadmap.
- `treinamentos/system-design-old/` only when consulting legacy modules, labs, diagrams, or the old static site.
