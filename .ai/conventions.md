# Conventions

## Language and Tone

- Most training content is in Portuguese.
- Keep course explanations practical, rigorous, and oriented toward engineering mastery.
- Preserve the Zenkai model from `skills/zenkai-lab.md`: foundation, lab, validation, and elite assessment.

## Naming

- Training phases commonly use `fase-XX-name`.
- Labs commonly use `lab_XX_name`.
- Exercises commonly use `ex_XX_name`.
- Plans use dated filenames under `docs/plans/`, for example `2026-03-20-...`.
- Specs use `.specs/active/SPEC-XXX-kebab-case-name.md`.

## Directory Layout

- Put curriculum under `treinamentos/<domain>/<track>/`.
- Put analysis and planning docs under `docs/`.
- Put generated PDFs under `pdfs/`.
- Put AI navigation under `.ai/`.
- Put specs and decision templates under `.specs/`.
- Put repository rules under `.rules/`.

## Versioning

- The repository does not expose a package release version.
- Static site content has a cache-bust constant in `treinamentos/system-design/site/app.js`.
- Go labs often use independent `go.mod` files.

## Templates

- Use `.specs/templates/spec-template.md` for specs.
- Use `.specs/templates/decision-template.md` for architecture decisions.
- Use `.specs/templates/task-template.md` for task breakdowns.

## Pipelines

- No `.github/` workflows are present.
- CI/CD training examples live under `treinamentos/pipeline/github-actions/`, `treinamentos/devops/github-actions-basico/`, and Go Mastery production examples.

## Environment Variables

- `treinamentos/system-design/Makefile` supports variables such as `PORT`, `LAB`, `CLIENTS`, `REQUESTS`, `CONCURRENCY`, and `URL`.
- Python labs may use `python-dotenv`; do not commit real secrets.

## Tests and Validation

- Validate Markdown changes by checking links and local table consistency.
- Validate system design Python labs with the target Makefile command.
- Validate system design Go labs with `make test-labs-go` from `treinamentos/system-design` when feasible.
- Validate static site changes by serving over HTTP, not `file://`.

## Documentation

- Keep root `README.md` as the catalog.
- Keep each track root README as that track's source of truth.
- Update `.ai/project-map.md` when relevant paths change.
- Record unclear assumptions in `.ai/open-questions.md`.
