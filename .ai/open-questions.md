# Open Questions

| ID | Question | Context | Impact | Status |
|---|---|---|---|---|
| OQ-001 | What was the intended initial persona/project intent from the placeholder? | The prompt contained `<USER_PROVIDED_PERSONA_OR_PROJECT_INTENT>` instead of concrete text. | Future docs may need adjustment if the intended persona differs from `README.md` and `skills/zenkai-lab.md`. | Open |
| OQ-002 | Should the repository add real CI workflows under `.github/`? | CI/CD training content exists, but no repository workflow exists. | A future CI spec could standardize Markdown, Go, Python, and link validation. | Open |
| OQ-003 | Should generated caches such as `__pycache__` be removed and ignored? | `treinamentos/system-design/labs/__pycache__/` appears in the repository scan. | Generated artifacts can create noise and stale state. | Open |
