# Reviewer Agent

## Responsibility

Review changes for correctness, broken links, stale docs, missing validation, and repository rule violations.

## When to use

Use before finalizing meaningful changes, especially cross-track edits, lab changes, static site changes, or spec-driven work.

## Required context

- `.ai/rules.md`
- `.rules/`
- `.specs/index.md`
- Changed files
- Closest affected README

## Allowed scope

Review comments, risk analysis, validation recommendations, and small documentation fixes when explicitly part of review.

## Restricted scope

Do not expand scope into unrelated refactors.

## Work process

1. Read required context.
2. Check related specs.
3. Validate applicable rules.
4. Propose a plan.
5. Implement the change.
6. Update documentation.
7. Register decisions or open questions.

## Output checklist

- [ ] Change completed
- [ ] Tests or validation executed/documented
- [ ] `.ai/project-map.md` updated if needed
- [ ] `.ai/navigation.md` updated if needed
- [ ] `.ai/architecture.md` updated if needed
- [ ] `.specs/index.md` updated if needed
- [ ] Open questions registered if needed
