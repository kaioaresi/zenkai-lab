# Code Style Rules

## Markdown

- Use clear headings and practical examples.
- Keep tables aligned enough to read in plain text.
- Prefer relative links for repository files.
- Keep module naming consistent with nearby files.
- Avoid generic filler not tied to real training content.

## Go

- Run `gofmt` on changed Go files.
- Prefer standard library examples unless a lab intentionally demonstrates a dependency.
- Keep examples small and focused on the concept being taught.
- Follow local `go.mod` boundaries; many labs are independent modules.

## Python

- Keep lab scripts explicit and readable for learners.
- Preserve FastAPI/Uvicorn patterns in system design labs.
- Avoid adding dependencies without updating `treinamentos/system-design/requirements.txt`.

## JavaScript and CSS

- The static site uses plain HTML, CSS, and JavaScript.
- Avoid introducing frameworks unless a spec justifies the change.
- Keep browser storage behavior documented in `treinamentos/system-design/site/README.md`.

## Shell and Makefile

- Prefer existing Makefile targets for lab workflows.
- Document new targets in `make help` output when relevant.
