# Specs

Specs record meaningful repository changes before or while they are implemented. They help future AI agents understand intent, scope, decisions, impacted files, and validation without rereading the whole repository.

## When to Create a Spec

Create a spec for:

- New training tracks or major module restructuring.
- Cross-track documentation changes.
- Architecture, toolchain, dependency, or workflow changes.
- Static site behavior changes.
- Large lab additions or rewrites.
- Security-sensitive changes.

Small typo fixes or narrow Markdown edits usually do not need a spec unless they affect navigation, structure, or public course flow.

## Naming

Use:

```text
SPEC-XXX-kebab-case-name.md
```

Example:

```text
SPEC-001-ai-navigation-and-spec-driven-repository-structure.md
```

## Lifecycle

- `active/`: work is proposed or in progress.
- `completed/`: work is implemented and validated.
- `archived/`: work is obsolete, rejected, or superseded.

When moving a spec, update `.specs/index.md`.

## Specs and PRs

PRs for meaningful changes should reference the relevant spec. The spec should list impacted files, decisions, acceptance criteria, validation, and documentation impact.

## AI Agent Usage

AI agents must check `.specs/index.md` before meaningful changes. If no matching spec exists for a large change, create one from `.specs/templates/spec-template.md` before implementation.
