# AI Workflows

## Start a New Task

1. Read `.ai/README.md`.
2. Check `.ai/project-map.md`.
3. Check `.specs/index.md`.
4. Read the closest track README.
5. Pick the right agent from `.ai/agents.md`.
6. Apply relevant `.rules/` files.

## Create a Spec

1. Copy `.specs/templates/spec-template.md` into `.specs/active/`.
2. Name it `SPEC-XXX-kebab-case-name.md`.
3. Fill context, goal, non-goals, impacted files, decisions, plan, validation, and documentation impact.
4. Add it to `.specs/index.md`.
5. Link follow-up tasks or decisions if needed.

## Implement a Small Change

1. Confirm no active spec already covers it.
2. Read the closest README and rules.
3. Make the smallest scoped edit.
4. Run targeted validation when applicable.
5. Update docs only if behavior, structure, or navigation changed.

## Implement a Large Change

1. Create or update an active spec.
2. Identify impacted tracks and agent responsibilities.
3. Update content, labs, site metadata, or docs in a focused sequence.
4. Run targeted validation for each affected area.
5. Update `.ai/`, `.specs/index.md`, and relevant READMEs.
6. Move the spec to completed when the change is done.

## Review a Change

1. Read the changed files and closest README.
2. Check `.rules/` for applicable standards.
3. Look for broken links, stale indexes, missing validation, duplicated structures, and inconsistent naming.
4. Report findings by severity with file references.
5. Confirm documentation updates are included when required.

## Update Documentation

1. Identify the source of truth: root README, track README, `.ai/`, `.specs/`, or `docs/plans/`.
2. Update only docs tied to real files or decisions.
3. Avoid generic content and duplicated navigation.
4. Record assumptions in `.ai/open-questions.md`.

## Validate the Project

There is no single repository-wide validation command. Use targeted checks:

- Markdown-only changes: inspect links and tables.
- Alexandria Academy Markdown: inspect roadmap order, relative links, lesson-template compliance, and Aramenteio coverage.
- Legacy system design labs: validate from `treinamentos/system-design-old/` only when explicitly modifying legacy material.
- Specific Go lab: run `go test` or `go run` in the target lab directory.
- Python labs: run the matching Makefile target or direct Python command.

## Prepare a PR

1. Summarize intent and scope.
2. List changed areas.
3. Link relevant spec.
4. Include validation performed or explain why it was not run.
5. Call out documentation updates and open questions.
