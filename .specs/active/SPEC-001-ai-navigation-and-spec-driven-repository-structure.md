# SPEC-001 - AI Navigation and Spec-Driven Repository Structure

## Status

Active

## Context

Zenkai Lab is a content-heavy technical training repository with multiple domains: AI, cloud, Go, Linux, SRE, system design, DevOps, labs, plans, generated PDFs, and a static system design site. Future AI agents need a lightweight map and rules so they can work safely without scanning the entire repository every time.

The user requested creation of `.ai`, `.rules`, `.agents`, and `.specs` structures. These structures were created as repository documentation and navigation scaffolding.

## Goal

Create an AI-friendly navigation and spec-driven repository structure that explains:

- What the project is.
- Where each type of task belongs.
- Which rules must be followed.
- Which specs exist.
- Which agents are needed.
- Which docs must be updated when the project changes.

## Non-goals

- Refactor training content.
- Change executable lab behavior.
- Add real CI/CD workflows.
- Remove generated caches or unrelated files.

## Impacted files

- `.ai/README.md`
- `.ai/project-map.md`
- `.ai/navigation.md`
- `.ai/architecture.md`
- `.ai/conventions.md`
- `.ai/rules.md`
- `.ai/agents.md`
- `.ai/workflows.md`
- `.ai/glossary.md`
- `.ai/open-questions.md`
- `.specs/README.md`
- `.specs/index.md`
- `.specs/templates/spec-template.md`
- `.specs/templates/decision-template.md`
- `.specs/templates/task-template.md`
- `.specs/active/SPEC-001-ai-navigation-and-spec-driven-repository-structure.md`
- `.rules/README.md`
- `.rules/general.md`
- `.rules/code-style.md`
- `.rules/architecture.md`
- `.rules/testing.md`
- `.rules/security.md`
- `.rules/documentation.md`
- `.rules/repository-structure.md`
- `README.md`
- `.agents/README.md`
- `.agents/documentation-agent.md`
- `.agents/reviewer-agent.md`
- `.agents/curriculum-agent.md`
- `.agents/system-design-architect-agent.md`
- `.agents/go-labs-agent.md`
- `.agents/python-labs-agent.md`
- `.agents/frontend-agent.md`
- `.agents/sre-platform-agent.md`
- `.agents/devops-agent.md`
- `.agents/security-agent.md`

## Decisions

- Keep AI navigation concise and evidence-based.
- Use `.ai/project-map.md` as the practical map instead of duplicating every file.
- Treat Markdown curricula as the repository's primary source of truth.
- Use specs only for meaningful changes, not every typo fix.
- Keep agent files role-specific and aligned with `.ai/agents.md`.

## Implementation plan

1. Scan repository structure and key READMEs.
2. Create `.ai/` navigation docs.
3. Create `.specs/` templates, index, and this first active spec.
4. Create `.rules/` practical rule files.
5. Create `.agents/` role files.
6. Add a short AI Navigation section to `README.md`.
7. Validate files exist and review for project-specific accuracy.

## Acceptance criteria

- Future agents can identify repository purpose and structure from `.ai/README.md`.
- Future agents can navigate by task using `.ai/navigation.md`.
- Rules cover docs, structure, testing, security, architecture, and code style.
- Specs have templates and an index.
- Required knowledge domains and suggested agents are documented.
- Root `README.md` mentions AI navigation.
- Required structures are created or documented.

## Tests and validation

- Verify required files exist.
- Verify root README update is present.
- Validate content is tied to real repository paths.
- No code refactors or unrelated changes.

## Documentation impact

This spec introduces the documentation system itself. Future structural, architecture, workflow, and spec changes must update the corresponding `.ai/`, `.rules/`, or `.specs/` files.

## Open questions

- None currently.
