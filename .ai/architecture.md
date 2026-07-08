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
- System Design runnable labs: Python/FastAPI examples in `treinamentos/system-design/labs/` and Go examples in `treinamentos/system-design/labs-golang/`.
- Static training site: `treinamentos/system-design/site/` loads Markdown modules with `fetch`, stores progress in `localStorage`, stores a lightweight cookie snapshot, and supports JSON import/export.
- Build and lab commands: `treinamentos/system-design/Makefile`.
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

### System Design Lab Flow

1. Work in `treinamentos/system-design/`.
2. Install Python dependencies from `requirements.txt` or Go dependencies per lab.
3. Use `Makefile` targets for Python labs, Go labs, Redis, Docker Compose, and static site.
4. Validate the specific lab rather than the whole repository.

### Static Site Flow

1. Run `make site` from `treinamentos/system-design`.
2. Open `http://localhost:8765/site/`.
3. `site/app.js` loads `site/data/modules.json` and Markdown content.
4. Progress is persisted in browser storage and can be exported/imported as JSON.

## Internal Dependencies

- `README.md` depends on track roots under `treinamentos/`.
- `treinamentos/system-design/site/data/modules.json` depends on real Markdown paths in the system design course.
- `treinamentos/system-design/Makefile` depends on `labs/`, `labs-golang/`, Docker, Redis, Python, and Go tooling.
- Course modules depend on diagrams in `treinamentos/system-design/assets/diagrams/` where referenced.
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
