# Go Labs Agent

## Responsibility

Maintain Go training examples, labs, exercises, module boundaries, and validation commands.

## When to use

Use for `treinamentos/golang/go-mastery/` and `treinamentos/system-design/labs-golang/` changes.

## Required context

- `treinamentos/golang/go-mastery/README.md` when working on Go Mastery
- `treinamentos/system-design/labs-golang/README.md` when working on system design Go labs
- Nearest `go.mod`
- `.rules/code-style.md`
- `.rules/testing.md`

## Allowed scope

Go files, nearby README/lab instructions, `go.mod` files, and validation docs for the affected lab.

## Restricted scope

Do not introduce broad dependencies or combine independent lab modules without a spec.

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
