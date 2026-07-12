# Lesson 1.2 — Requirements, Quality Attributes and Constraints

> Recommended expanded reference. The canonical autonomous lesson and current assessment policy are in [lesson-02.md](../lesson-02.md); the six-dimension text below is retained as depth, not the per-lesson pass rule.

**Duration:** 1 hour  
**Prerequisite:** approved Lesson 1.1 brief and context diagram  
**Portfolio artifact:** `quality-requirements.md` and architecture driver tree  
**Guiding question:** How will we know the system is good enough?

## 1. Problem Context

The Alexandria Appointments boundary is now clear, but stakeholders still say:

- “It must be fast.”
- “It cannot go down.”
- “It must be secure.”
- “It should scale.”
- “It must be cheap and easy to change.”

Every statement expresses a legitimate concern. None is testable as written.

A system can respond in 100 milliseconds for one user and collapse for 100 concurrent users. It can be available 99.9% over a year while failing every Monday morning. It can encrypt traffic while allowing one patient to read another patient's appointments.

Architecture is shaped less by the feature list than by the qualities the system must preserve under a specific stimulus and environment. Without measurable quality requirements, two incompatible architectures can both claim success.

## 2. Big Picture

The lesson converts intent into evidence:

```text
Business outcome
      ↓
Functional behavior: what must happen?
      ↓
Business rule: what must remain true?
      ↓
Quality scenario: how well, under what conditions?
      ↓
Constraint: which options are unavailable?
      ↓
Priority: what wins when goals conflict?
      ↓
Acceptance evidence: how will we verify it?
```

At the end, the student has a small set of **architecture drivers**: the requirements and constraints with enough influence to change the design.

Not every requirement is an architecture driver. Changing a button label matters to the product but normally does not change system structure. Requiring bookings to remain correct under concurrent requests does.

## 3. Concept Breakdown

### 3.1 Functional requirement

A functional requirement defines observable behavior.

Use this shape:

```text
Given <relevant state>,
when <actor performs action>,
the system shall <observable result>.
```

Example:

> Given an available slot, when an authenticated patient requests it, the system shall create one confirmed appointment or return an actionable conflict response.

Avoid implementation:

> The React frontend shall call a Go microservice that writes to PostgreSQL.

That sentence prematurely fixes technologies and still does not state the user outcome.

### 3.2 Business rule and invariant

A business rule constrains behavior. An invariant is a condition that must remain true across valid states.

```text
BR-01: One clinician cannot have overlapping confirmed appointments.
BR-02: A patient can view only appointments they own.
```

These rules will later influence transactions, authorization and data constraints.

### 3.3 Quality attribute

A quality attribute describes how well the system performs or preserves behavior.

The ISO/IEC 25010 product quality model provides consistent vocabulary for characteristics such as performance efficiency, reliability, security, maintainability and compatibility. Use it as a completeness aid, not as a command to maximize everything.

For this module, focus on:

| Attribute | Question |
|---|---|
| Performance | How quickly and with what resource use? |
| Reliability/availability | How consistently and recoverably? |
| Security | Which assets are protected from whom and how? |
| Maintainability | How safely and quickly can the team change it? |
| Compatibility/interoperability | Which external actors or systems must interact? |
| Cost efficiency | What delivery and operational budget constrains the design? |

### 3.4 Quality attribute scenario

A useful scenario contains:

| Element | Meaning | Example |
|---|---|---|
| Source | Who or what causes the stimulus? | Authenticated patient |
| Stimulus | What event occurs? | Searches availability |
| Environment | Under which condition? | Weekday peak, expected launch load |
| Artifact | Which part is affected? | Appointment search capability |
| Response | What should the system do? | Return current available slots |
| Measure | What proves adequacy? | p95 ≤ 500 ms, error rate < 1% |

Compact form:

> During the weekday peak at expected launch load, when an authenticated patient searches a seven-day window, 95% of valid requests shall return within 500 ms and fewer than 1% shall fail because of the application.

The number is initially a proposed target. It should later be validated against user need and baseline evidence.

### 3.5 Acceptance criterion

An acceptance criterion defines how evidence will be collected.

```text
Run the documented search workload for 10 minutes after warm-up.
Pass if p95 ≤ 500 ms and application error rate < 1%.
```

The quality scenario states the need. The acceptance criterion states the evaluation procedure.

### 3.6 Constraint versus decision

| Statement | Classification | Why |
|---|---|---|
| Ship the pilot in eight weeks | Constraint | Time is fixed in the scenario. |
| Use the organization identity provider | Constraint if mandated | Another organizational decision fixes it. |
| Use SQLite | Candidate decision | It can still be compared unless mandated. |
| Keep one deployable application | Candidate decision | It is a structural choice to defend. |
| Do not store real patient medical records in the training project | Constraint | Safety boundary of the course. |

Challenge claimed constraints. If an option can be changed by the current decision-makers, it may be a preference or decision.

### 3.7 Priority

Use MoSCoW carefully:

- **Must:** release fails its primary purpose or violates a hard constraint without it.
- **Should:** important and planned, but a controlled temporary workaround exists.
- **Could:** valuable if capacity remains.
- **Won't now:** explicitly deferred, not “never”.

If everything is Must, nothing is prioritized.

Add a reason and owner:

```text
Must — prevent overlapping confirmed appointments.
Reason — primary business harm and correctness invariant.
Owner — Clinic Operations.
```

### 3.8 Percentiles and windows

An average can hide users with very slow responses.

Suppose five requests take:

```text
100 ms, 110 ms, 120 ms, 130 ms, 2,000 ms
```

Average is 492 ms, but four users are fast and one is extremely slow. Percentiles describe the distribution. At production scale, p95 or p99 helps express tail experience.

Availability also needs a window and scope:

Weak:

> 99.9% available.

Stronger:

> During clinic booking hours, at least 99.5% of valid booking requests shall receive a definitive success or conflict response each calendar month, excluding approved maintenance announced 48 hours in advance.

This is not the only valid availability definition. Its value is explicitness.

### 3.9 Architecture driver

A requirement becomes a driver when it materially influences structure or a difficult choice.

Candidate drivers for the capstone:

1. No overlapping confirmed appointments.
2. Authorized users see only permitted appointments.
3. p95 availability search target at launch peak.
4. One small team and eight-week release.
5. Operation must be reproducible locally with low cost.

“The UI uses the clinic brand color” is a requirement but not an architecture driver for this training.

### 3.10 Conflict detection

Qualities pull in different directions:

- stronger consistency may add latency or contention;
- redundancy may improve availability but increase cost and operational complexity;
- more telemetry may improve diagnosis but increase cost and privacy risk;
- aggressive caching may reduce latency but serve stale data;
- more abstraction may improve replaceability but slow initial delivery.

Do not eliminate conflict by writing “all are important”. Prioritize the outcome and state what is sacrificed.

## 4. Visual Explanation

### 4.1 Driver tree

```mermaid
flowchart TD
    Goal[Reduce booking conflicts and confirmation time]
    Goal --> F[Functional behavior]
    Goal --> Q[Quality attributes]
    Goal --> C[Constraints]

    F --> F1[Search availability]
    F --> F2[Create or reject booking]
    F --> F3[View and cancel own appointment]

    Q --> Q1[Correctness: no overlap]
    Q --> Q2[Performance: p95 search target]
    Q --> Q3[Security: object authorization]
    Q --> Q4[Operability: reproducible deployment]

    C --> C1[One small team]
    C --> C2[Eight-week pilot]
    C --> C3[Fictitious data only]
```

The tree shows that technologies do not sit directly beneath the business goal. They will appear later as candidate decisions that satisfy drivers.

### 4.2 Quality scenario anatomy

```text
[Source]       authenticated patient
     │
     ▼
[Stimulus]     searches next seven days
     │
     ▼
[Environment]  weekday peak at expected launch load
     │
     ▼
[Artifact]     availability-search capability
     │
     ▼
[Response]     returns available slots or actionable error
     │
     ▼
[Measure]      p95 ≤ 500 ms; app error rate < 1%
```

### 4.3 Conflict map

```text
                 lower latency
                      ▲
                      │ cache may help
freshness ◀──────── decision ────────▶ lower cost
                      │
                      ▼ redundancy costs more
                 availability
```

A design decision occupies a position in a field of competing drivers. There is rarely a maximum on every axis.

## 5. Mental Model

Requirements are the measuring instruments for a construction project.

- Functional requirements say which rooms must exist.
- Business rules say which safety conditions cannot be violated.
- Quality scenarios define load, temperature and tolerance tests.
- Constraints define land, budget and building code.
- Priorities decide which property wins when two goals conflict.

Without calibrated instruments, any building can be declared “strong enough”.

## 6. Real-world Examples

### Example A — Checkout latency

“Checkout must be fast” is insufficient. A useful scenario states the operation, campaign load, percentile, threshold and error budget. It can then influence synchronous dependencies, data access and capacity tests.

### Example B — Financial correctness

For a balance transfer, preventing duplicate debit may dominate latency. For a public product catalog, bounded staleness may be acceptable to reduce read latency. “Consistency is important” does not select between them; the invariant and harm do.

### Example C — Internal tool availability

A payroll export used once per month may tolerate scheduled maintenance except during a defined window. A customer login path has a different impact. Availability should describe useful service for a business period, not an isolated server process.

## 7. Alternative Solutions

Consider three approaches to defining “fast enough”:

### Solution A — One absolute maximum

> Every search completes in at most 500 ms.

Simple to read but often unrealistic because networks, schedulers and rare events create tails.

### Solution B — Percentile and workload target

> At launch peak, p95 ≤ 500 ms and p99 ≤ 1 s for a defined search workload.

Expresses normal and tail experience, but requires a representative workload and measurement method.

### Solution C — Baseline and incremental improvement

> Measure the current process/system, then improve p95 by 30% without increasing error rate.

Useful when user/business thresholds are unknown, but relative improvement may still leave poor experience.

## 8. Trade-off Analysis

| Dimension | A — Absolute maximum | B — Percentiles | C — Baseline improvement |
|---|---|---|---|
| Advantages | Clear pass/fail | Represents distribution and tail | Anchored in observed reality |
| Disadvantages | Brittle and may be impossible | More complex to measure/explain | Does not guarantee acceptable final level |
| Cost | High if strict tail control is required | Moderate instrumentation/testing | Low initially; may defer target debate |
| Complexity | Simple requirement, complex implementation | Moderate requirement and tooling | Simple experiment, contextual comparison |
| Scalability | May force overprovisioning | Can be evaluated per load level | Must be repeated as load changes |
| Operational Impact | Frequent breaches from rare outliers | Requires percentile dashboards | Requires stable baseline discipline |
| Security | No direct guarantee; shortcuts can harm controls | Can segment secure flows | Must prevent “faster” from bypassing checks |
| Performance | Strong but possibly unrealistic promise | Balanced view of typical/tail behavior | Demonstrates change, not adequacy |

For Alexandria Appointments, percentiles are the strongest fit once a workload exists. Before implementation, the target is a hypothesis to validate.

## 9. Recommendation

Recommend **Solution B: percentile and workload targets**, combined with a documented baseline when the system becomes executable.

Why:

- it represents user distribution rather than a misleading average;
- it makes the environment and load explicit;
- it can be tested in Module 6;
- it allows a clear discussion of tail behavior;
- it avoids promising that no request will ever exceed a hard maximum.

This depends on having a representative workload and instrumentation. Until then, mark the numeric target as proposed and record who must validate it.

For priority, recommend three Must drivers for the pilot:

1. prevent overlapping confirmed appointments;
2. enforce object-level authorization;
3. confirm or reject a valid booking within the agreed peak target.

Other qualities remain important, but these most directly protect the first business outcome and user trust.

## 10. Common Mistakes

1. **Calling every requirement non-functional.** Prefer specific quality attribute names.
2. **Using unmeasurable adjectives.** Add environment, response and measure.
3. **Writing technology as need.** Separate decision from driver.
4. **Making every item Must.** Force a trade-off and explain the harm of omission.
5. **Using averages only.** Include distribution and tail.
6. **Quoting availability without window or user-visible operation.** Define useful response and time period.
7. **Maximizing all qualities.** Surface conflicts and choose priorities.
8. **Forgetting the negative path.** Conflict or denial responses are part of functional behavior.
9. **Copying an SLO from a large company.** Targets need local business justification.
10. **Treating an initial number as truth.** Mark proposed targets and validation owners.

## 11. Guided Practice

Complete [Lab 2 — Quality Scenarios](../labs/lab-02.md).

### Exercise A — Rewrite vague statements

Rewrite each as a quality scenario:

1. The API must be fast.
2. The system must be available.
3. Patient data must be secure.
4. Deployments must be easy.
5. The system must scale.

For each, include source, stimulus, environment, artifact, response and measure. If you cannot justify a numeric threshold, label it “proposed”, define validation and do not invent authority.

### Exercise B — Find the conflict

For each pair, state the conflict and which driver wins in the pilot:

- lowest cost versus redundancy;
- fastest read versus freshest availability;
- maximum telemetry versus data minimization;
- rapid change versus strict approval controls.

### Exercise C — Requirement traceability

Add an identifier to every requirement and link it to:

- business objective;
- affected actor;
- acceptance evidence;
- future design decision, if any.

### Required portfolio commit

```text
portfolio/module-01/
├── quality-requirements.md
└── diagrams/architecture-driver-tree.*
```

Commit message suggestion:

```text
docs(module-01): define measurable architecture drivers
```

## 12. Review

- Functional requirements state observable behavior.
- Invariants state conditions that valid system states must preserve.
- Quality attributes need contextual scenarios, not adjectives.
- A scenario connects source, stimulus, environment, artifact, response and measure.
- Acceptance criteria explain how evidence will be collected.
- Constraints remove options; decisions select among remaining options.
- Architecture drivers are the small subset with structural influence.
- Prioritization exposes which quality wins when goals conflict.
- Proposed numbers must have validation owners and can change with evidence.

You can now define what “good enough” means for the chosen boundary. Lesson 1.3 will estimate the load behind those targets and choose diagrams that communicate the resulting design.

## 13. Aramenteio Challenge

Complete [Assessment 1.2 — Quality Requirements](../assessments/assessment-02.md).

You pass only by demonstrating all six dimensions:

- **Explain:** distinguish functional behavior, invariant, quality attribute, constraint and decision.
- **Draw:** create a driver tree from business outcome to measurable qualities.
- **Defend:** prioritize Must/Should/Could when goals conflict.
- **Implement:** deliver testable criteria and traceability.
- **Critique:** expose conflicting or unjustified targets.
- **Write:** produce the quality-requirements catalog.

Passing means another engineer can design and later test against your drivers without guessing what “fast”, “secure” or “available” meant.

### Sources and further practice

- [ISO/IEC 25010:2023 — Product Quality Model](https://www.iso.org/standard/78176.html)
- [arc42 — Quality Requirements](https://docs.arc42.org/section-10/)
- [arc42 Q42 Quality Model](https://quality.arc42.org/)
- [C4 Model](https://c4model.com/)
