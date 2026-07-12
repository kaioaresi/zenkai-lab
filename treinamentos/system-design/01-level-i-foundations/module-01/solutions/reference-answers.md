# Reference Answers — Module 1

> Instructor-only reference in a taught cohort. These are coherent examples, not text students must reproduce. Accept alternatives when assumptions, evidence and trade-offs are explicit.

## Lesson 1.1 reference brief

### Problem statement

Patients request appointments by phone or message while receptionists update separate spreadsheets. The fragmented flow delays confirmation and creates conflicting entries, increasing rework and reducing trust.

### Proposed business outcome

Reduce median request-to-confirmation time from four business hours to under five minutes for eligible self-service bookings, while reducing confirmed schedule conflicts to zero in the pilot.

### Actors

- Patient: searches, books, views and cancels eligible appointments.
- Receptionist: manages schedules and assists exceptions.
- Clinician: reviews the daily agenda and maintains availability through the agreed workflow.

### System responsibility

Alexandria Appointments owns availability presentation, booking/cancellation rules, appointment state and authorized agenda access.

### External dependencies

- Organization Identity Provider: user authentication; owned by Platform.
- Notification Provider: message delivery; owned by third party.

### In scope

- responsive web flow;
- availability search;
- booking confirmation/conflict;
- authorized view/cancellation;
- receptionist schedule management.

### Out of scope

- payment;
- insurance validation;
- telemedicine;
- native mobile apps;
- medical-record content;
- multi-city/timezone operation.

### Constraints

- one small engineering team;
- useful pilot in eight weeks;
- fictitious data in training;
- organization identity provider is mandatory.

### Assumptions

| Assumption | Validation |
|---|---|
| 60% of patients can self-serve | Usability test with representative patients |
| Clinician availability can be maintained centrally | Two-week workflow pilot |
| Notification delay does not invalidate a committed booking | Product/legal confirmation |

### Risks

| Risk | Impact | Response |
|---|---|---|
| Availability is not maintained | Stale slots and conflict | Pilot ownership and mismatch metric |
| Identity integration misses deadline | Pilot blocked | Early interface spike and fallback decision date |
| Scope expands to full portal | Eight-week outcome missed | Explicit exclusions and change review |

## Lesson 1.2 reference requirements

### Functional and invariant examples

- `FR-01`: Given a date range, a patient can list bookable slots for a clinician.
- `FR-02`: Given an available slot, an authenticated patient can request one confirmed appointment.
- `FR-03`: If the slot is no longer available, the system rejects the request with an actionable conflict result.
- `FR-04`: A patient can list only appointments they own.
- `FR-05`: An authorized actor can cancel an appointment before the policy cutoff.
- `INV-01`: A clinician has no overlapping confirmed appointments.
- `INV-02`: Appointment details are returned only to an authorized actor.

### Quality scenario examples

| ID | Attribute | Scenario | Priority/status |
|---|---|---|---|
| QA-01 | Performance | During weekday launch peak, when an authenticated patient searches a seven-day window, p95 is ≤ 500 ms and application error rate < 1%. | Must/proposed |
| QA-02 | Correctness | When two valid requests compete for one slot, exactly one confirmed appointment is committed and the other receives conflict. | Must/validated by concurrent test later |
| QA-03 | Security | For any appointment lookup, a patient without ownership receives no appointment data and the denied attempt is auditable without sensitive payload. | Must/validated by negative tests later |
| QA-04 | Operability | From a clean checkout on a supported machine, an engineer can start the local system and pass smoke checks within 10 minutes using documented commands. | Should/proposed |
| QA-05 | Availability | During pilot booking hours each month, ≥ 99.5% of valid booking requests receive definitive success/conflict, excluding declared maintenance. | Should/proposed pending business validation |

### Conflict examples

- QA-01 performance versus QA-02 correctness: correctness wins for booking writes.
- QA-05 availability versus eight-week/low-cost constraint: accept a modest target and manual recovery initially rather than complex redundancy.
- auditability versus data minimization: record actor/action/result identifiers, not sensitive request bodies.

## Lesson 1.3 reference estimates

```text
reads/day = 600 searches/day × 3 requests/search = 1,800 requests/day
total/day = 1,800 + 120 = 1,920 requests/day
average QPS = 1,920 ÷ 86,400 ≈ 0.022 QPS
peak QPS = 0.022 × 5 ≈ 0.11 QPS
concurrency = 0.111111 requests/s × 0.5 s ≈ 0.055555 → 0.056 requests in flight

raw storage/year = 120 records/day × 2 KiB/record × 365
                 = 87,600 KiB ≈ 85.5 MiB/year
planned storage/year = 85.5 MiB × 3 ≈ 257 MiB/year

peak response bandwidth = 0.11 responses/s × 10 KiB/response
                        ≈ 1.1 KiB/s
```

### Sensitivity

| Scenario | Approx. peak QPS | Reference conclusion |
|---|---:|---|
| Baseline | 0.11 | Scale count does not justify distributed mechanisms. |
| 10× operations, same peak factor | 1.11 | Starting logical architecture can remain; validate per-request work. |
| 100× operations, 20× peak | 44.44 | Benchmark/load test becomes necessary; horizontal application scaling may be justified later. |

### Reference architecture decision

Start with one logical web application and one relational source of truth. Keep identity and notifications external. Do not add cache, queue or microservices in Module 1. Revisit after a representative load test, a material traffic change or an independently scaling responsibility appears.

### Diagram consistency checks

- Context: one Alexandria Appointments system, three actor roles, two external systems.
- Containers: web client, appointment application, relational store; external systems remain external.
- Sequence: patient → client → application → store; success commits before notification; conflict does not send confirmation.
- No diagram claims a concrete cloud, runtime or database product at this stage.

## Acceptable alternative answers

- A shared-process/SaaS improvement may be recommended instead of custom software if the student reframes the business outcome and accepts product limitations.
- An availability target may use a different percentage/window if business impact and measurement are explicit.
- Diagram tools and notation may differ if scope, responsibilities and relationships remain clear.
- Record-size and peak assumptions may differ; formulas, units and sensitivity must remain correct.

See [calculation-audit.md](./calculation-audit.md) for the canonical input/unit/formula/rounding/limitation audit.

## Answers that should not pass

- “Use microservices because the system must scale.”
- “Use NoSQL because appointments grow.”
- “100% availability” without operation/window/exclusions and consequence analysis.
- “Secure with encryption” without identity, authorization, asset or threat.
- QPS calculated from users without operations or time window.
- Context diagram containing pods, tables, classes or internal service mesh.
