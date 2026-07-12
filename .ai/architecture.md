# Architecture

## Overview

Zenkai Lab is a repository of technical training tracks and runnable learning labs. It is not a single production service. The dominant architecture is content-first: Markdown curricula under `treinamentos/`, supporting executable examples in Python and Go, a static web UI for the system design course, generated artifacts under `pdfs/`, and planning/analysis documents under `docs/`.

```mermaid
flowchart TD
    README[README.md] --> Tracks[treinamentos/]
    Tracks --> AI[AI tracks]
    Tracks --> Cloud[Cloud and AWS]
    Tracks --> Go[Go Mastery]
    Tracks --> Linux[Linux diagnostics]
    Tracks --> SRE[SRE Mastery]
    Tracks --> SD[System Design]
    SD --> PyLabs[Python/FastAPI labs]
    SD --> GoLabs[Go labs]
    SD --> Site[Static site]
    SD --> Diagrams[SVG diagrams]
    Docs[docs/] --> Plans[plans and analyses]
    Specs[.specs/] --> Changes[future changes]
    Rules[.rules/] --> Changes
    AIMap[.ai/] --> Changes
```

## Main Components

- Training catalog: `README.md` links to each training track.
- Training content: Markdown modules, labs, exercises, rubrics, and plans under `treinamentos/`.
- Alexandria Academy System Design skeleton: four progressive level READMEs under `treinamentos/system-design/`, plus a root roadmap and review-board log.
- Legacy System Design implementation: previous Python/Go labs, static site, diagrams, and tooling under `treinamentos/system-design-old/`.
- Documentation plans: `docs/plans/`.
- Generated artifacts: `pdfs/`.
- Pedagogical framework: `skills/zenkai-lab.md`.

## Key Flows

### Course Authoring Flow

1. Choose training track under `treinamentos/`.
2. Read track `README.md` and `PLANO-TREINAMENTO.md` when present.
3. Edit Markdown modules, labs, exercises, or rubrics.
4. Update track index and root `README.md` when catalog entries change.
5. Update `.ai/project-map.md` if structure changes.

### Alexandria Academy Authoring Flow

1. Work in `treinamentos/system-design/`.
2. Place content only in the level whose prerequisites have already been covered.
3. Follow the 13-part lesson template and end every lesson with the six-dimensional Aramenteio.
4. Record each module review board in `Dialogo entre agents.md`.

## Internal Dependencies

- `README.md` depends on track roots under `treinamentos/`.
- Alexandria Academy level content depends on the prerequisite order defined by the root and level READMEs.
- Legacy modules, labs, and diagrams remain isolated under `treinamentos/system-design-old/` until selectively migrated.
- Plans in `docs/plans/` may describe intended changes not yet fully implemented.

## External Dependencies

- Python: FastAPI, Uvicorn, aiohttp, httpx, redis, boto3, psycopg2-binary, SQLAlchemy, python-dotenv.
- Go: separate `go.mod` files in system design Go labs and many Go Mastery exercises.
- Docker and Docker Compose: system design scaling labs and SRE training prerequisites.
- Redis: cache/session/pubsub/rate-limit labs.
- Browser CDN: Mermaid in the static site.
- Training references: AWS, Google SRE, Go official docs, Anthropic/Claude content, and system design literature as cited in course READMEs.

## Architecture Patterns

- Content-as-source: Markdown is the primary source of truth for curricula.
- Track-local ownership: each training area has its own root README and phase/module structure.
- Lab-per-concept: runnable examples are scoped to individual modules or phases.
- Static-first UI: the system design site has no backend and uses browser storage.
- Spec-driven repository changes: `.specs/` records meaningful changes and decisions.

## Risk Areas

- Broken links between catalog READMEs and module files.
- Stale `site/data/modules.json` entries after moving system design files.
- Generated files or caches committed accidentally, especially `__pycache__`.
- Inconsistent Portuguese/English naming across tracks.
- Labs with external dependencies requiring Docker, Redis, or network access.
- Plans under `docs/plans/` that may not match the current repository state.

## Unknowns

- No real CI/CD workflow exists in `.github/`.
- No single repository-wide test command exists.
- The initial user-provided persona placeholder was not filled, so the repository intent was inferred from `README.md` and `skills/zenkai-lab.md`.
