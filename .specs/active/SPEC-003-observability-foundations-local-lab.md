# SPEC-003 - Observability Foundations Local Lab

## Status

Active

## Context

The SRE catalog lacks a short, executable introduction to metrics, logs, traces, OpenTelemetry, and the Grafana OSS stack.

## Goal

Create a Portuguese-first, approximately two-hour training with a zero-cost local Kubernetes lab (kind) installed through a Helm chart. It must teach the reasoning behind the architecture and provide working Prometheus, Grafana, Loki, Alloy, Tempo, and Go OpenTelemetry artifacts.

## Non-goals

Kubernetes cluster provisioning, alert delivery integrations, production credentials, and a multi-node HA deployment.

## Impacted files

- `treinamentos/sre/observability-foundations/**`
- `README.md`
- `.ai/project-map.md`
- `.specs/index.md`

## Decisions

- Make Kubernetes and Helm the primary lab interface because releases, values, namespace lifecycle, discovery, RBAC, workload controllers, Services, probes, and node-level log collection are learning objectives. Docker Compose and raw Kustomize manifests are retained only as historical reference.
- Use kind as the free local cluster runtime.
- Use Prometheus pull scraping for application metrics; use Alloy for OTLP traces and file-log collection.
- Keep trace IDs in log bodies, not Loki labels, to avoid a cardinality anti-pattern.

## Implementation plan

1. Add the training guide and lab instructions.
2. Package the Kubernetes lab as a Helm chart and use it as the sole installation path in the course.
3. Provision Grafana data sources and a starter dashboard.
4. Add validation, fault scenarios, and documentation catalog entries.

## Acceptance criteria

- All requested concepts, diagrams, exercises, and operational guidance are covered.
- `docker compose config` validates the lab definition.
- The Go sample builds and exposes health and metrics endpoints.

## Tests and validation

- `helm lint charts/observability-lab`
- `helm template observability-lab charts/observability-lab --namespace observability`
- `go test ./...` in the sample application
- Markdown link/path review and `git diff --check`

## Documentation impact

The root catalog and project map list the new training.

## Open questions

None. Versions may be refreshed as images evolve; configuration semantics are pinned to stable major-version behavior.
