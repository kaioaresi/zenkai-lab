# Plano de implementação — Level I executável

## Delivered in the current scope

- Phase 1: audit, risks and decisions.
- Phase 2: setup, official stack, glossary, progress, diagnosis and starter.
- Phase 3: Module 1 pilot in the canonical autonomous format.

## Remaining roadmap

| Phase | Modules | Executable increment | Mandatory validation |
|---|---|---|---|
| 4A | Module 2 | HTTP request inspector and network evidence | unit/integration plus command outputs |
| 4B | Module 3 | modular monolith skeleton and Docker image | build, health and clean startup |
| 4C | Module 4 | OpenAPI, validation, pagination, idempotency and authz | contract, positive/negative auth tests |
| 4D | Module 5 | SQLite migrations, seed, indexes and booking transaction | migration and concurrent double-booking test |
| 5A | Module 6 | deterministic datasets, Redis cache-aside, Nginx and load scripts | cache failure, two instances and k6 baseline |
| 5B | Module 7 | structured logs, request ID, minimal metrics and failure experiments | runbook-driven diagnosis |
| 6 | Module 8 | ADR package, design review and defense | six-dimensional module review |
| 7 | Final | complete capstone and certification package | full clean-room validation matrix |

## Cross-cutting decisions

- One evolving repository, not disconnected per-lesson applications.
- Mandatory observability: Fastify structured logs, request ID and a minimal metrics endpoint implemented without requiring three external tools.
- Extension: Prometheus/Grafana; OpenTelemetry remains optional until tracing adds learning value.
- SQLite scale demonstration: one shared local database file for the Compose topology, never one file per instance and never presented as a production multi-host pattern.
- Every module must update `progress.md`, capstone increment and validation evidence.

## Definition of done per module

- complete autonomous lessons;
- runnable labs from clean checkout;
- tests with positive and negative cases;
- commented solutions;
- per-lesson assessment of 2–3 dimensions;
- module review of all six dimensions;
- beginner walkthrough findings corrected;
- commands and outputs recorded;
- internal links checked.
