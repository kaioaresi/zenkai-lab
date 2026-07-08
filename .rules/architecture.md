# Architecture Rules

- Treat Markdown training content as the primary source of truth.
- Keep each training track locally coherent under its own root directory.
- Do not split one training track across unrelated directories.
- Update `.ai/architecture.md` when changing toolchains, dependencies, lab architecture, static site behavior, or major content flow.
- Keep `treinamentos/system-design/site/data/modules.json` aligned with actual system design module paths.
- Do not add a backend to the static site without a spec.
- Do not introduce repository-wide build systems without documenting the decision.
- Use architecture decisions for durable choices with trade-offs.
