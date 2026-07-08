# Testing and Validation Rules

- There is no single repository-wide test command; validate the affected area.
- For Markdown-only changes, check local links, tables, and indexes.
- For system design static site changes, serve over HTTP with `make site` from `treinamentos/system-design`.
- For system design Go labs, use `make test-labs-go` when feasible or run `go test ./...` in the affected lab directory.
- For individual Go examples, run `go run` or `go test` in the nearest module when practical.
- For Python system design labs, use the relevant Makefile target or direct Python command.
- For Docker labs, document whether Docker validation was run or skipped.
- If validation cannot run because dependencies are missing, document that explicitly.
