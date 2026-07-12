# Fase 1 — Auditoria do Level I

**Data:** 2026-07-12  
**Escopo:** todos os 19 arquivos existentes em `treinamentos/system-design/`, estado do Git, currículo Level I e ferramentas locais.

## Estado encontrado

- Currículo Level I completo como especificação: 8 módulos, 24 aulas e capstone planejado.
- Module 1 já possui três aulas extensas, três labs documentais, três Aramenteios, guia do instrutor e respostas-modelo.
- Levels II–IV permanecem como roadmap e não fazem parte desta implementação.
- A versão anterior do treinamento foi movida pelo usuário para `treinamentos/system-design-old/`; o Git mostra remoções no caminho antigo e conteúdo não rastreado no novo caminho.
- Ferramentas locais disponíveis: Node.js 26.4.0, npm 11.17.0, Docker 29.6.1, Git, curl, jq e Make.

## Pontos fortes preservados

1. Progressão problema → rede → aplicação → API → dados → performance → operação → decisão.
2. Alexandria Appointments como domínio cumulativo.
3. Ênfase em requisitos, evidências, alternativas e trade-offs.
4. Limite explícito que mantém sistemas distribuídos avançados no Level II.
5. Diagramas e portfólio como evidência, não memorização.
6. Capstone monolítico e local antes de microserviços.

## Lacunas

| Gap | Impact | Priority | Treatment |
|---|---|---:|---|
| No official executable stack | Student cannot follow one reproducible path | Critical | ADR-0001 and starter |
| No clean setup path | Hidden instructor knowledge | Critical | `setup/README.md` and verification script |
| No glossary/progress index | Beginner navigation and vocabulary suffer | High | `glossary.md`, `progress.md` |
| No executable starter/tests | Labs are not verifiable | Critical | TypeScript/Fastify starter with Vitest |
| Lessons use previous 13-section template | Does not satisfy autonomous 20-section format | High | Migrate Module 1 pilot |
| Every lesson Aramenteio evaluates all six dimensions | Excessive cognitive/evaluation load | High | 2–3 dimensions per lesson; six at module review |
| Labs are mostly documentation exercises | No automated artifact checks | High | Add starter files, validators and fixtures |
| 40-hour estimate is optimistic | Creates false expectation and rushed learning | High | Re-estimate per activity |
| No entry diagnosis/recovery plan | Prerequisite gaps appear late | High | assessment plus review plan |
| No minimum observability decision | Risk of tool overload later | Medium | structured logs/request ID/metrics endpoint mandatory; full stack extension |
| No SQLite two-instance topology decision | Future unsafe teaching risk | High | document before Module 6 implementation |

## Risks

| Risk | Response |
|---|---|
| Dependency drift | Exact versions in lockfile; Node 24 LTS in Docker and engines policy |
| Current local Node is 26 Current | Validate natively and with Node 24 container when Docker is available |
| Overbuilding Phase 2 | Starter exposes only health/root; business features evolve in later modules |
| Module 1 becomes code-heavy before prerequisites | Executable checks validate learning artifacts, not backend mechanisms |
| Duplicate module structures | Migrate existing content to canonical `module-01`; remove obsolete path after link validation |
| Uncommitted user changes overlap | Preserve legacy move and avoid touching `system-design-old/` |
| SQLite across two app instances | Use one host-owned database file mounted read/write to both local containers only for demonstration; serialize writes through SQLite locking, declare this non-production topology, and never create per-instance databases |

## Duration finding

The original 3h15 for Module 1 excludes independent work, assessment and capstone integration. The pilot estimate is **9h15**:

| Lesson | Study | Guided | Independent | Assessment | Capstone | Total |
|---|---:|---:|---:|---:|---:|---:|
| 1.1 | 45m | 30m | 30m | 35m | 20m | 2h40 |
| 1.2 | 50m | 30m | 35m | 40m | 20m | 2h55 |
| 1.3 | 60m | 40m | 45m | 50m | 25m | 3h40 |

Forecast for all 24 lessons is approximately **64 hours for the essential path**, including incremental capstone and final evaluation, plus optional extensions. The 40-hour claim must not remain official unless later pilots demonstrate a safe reduction. The chosen policy is to increase the official duration rather than remove mastery evidence.

## Audit decision

Proceed with:

1. foundation/setup and official starter;
2. Module 1 as the canonical pilot;
3. technical and beginner validation;
4. only then modules 2–8.

No claim is made that the complete Level I is executable yet.
