# Lesson 1.3 — Estimates and Architecture Diagrams

> Recommended expanded reference. The canonical autonomous lesson and current assessment policy are in [lesson-03.md](../lesson-03.md); the six-dimension text below is retained as depth, not the per-lesson pass rule.

**Duration:** 1 hour 15 minutes  
**Prerequisite:** approved problem brief and quality-requirements catalog  
**Portfolio artifact:** reproducible estimates, C4 context/containers and booking sequence  
**Guiding question:** How large is the problem, and which view makes each decision understandable?

## 1. Problem Context

The team agrees on the Alexandria Appointments boundary and drivers. Two new failures are now possible:

1. **Scale theater:** designing for millions of requests because “the system must scale”, even though the launch has thousands of users and fractions of a request per second.
2. **Diagram theater:** producing a dense picture with people, services, classes, servers, networks and arrows at incompatible levels of detail.

Without estimates, the team cannot tell whether a mechanism is proportionate. Without purposeful diagrams, stakeholders cannot tell whether two people are discussing the same system.

An estimate does not prove capacity. It narrows the search space and reveals which unknowns matter. A diagram does not replace explanation. It creates a shared visual model for a specific audience and question.

## 2. Big Picture

Use two connected loops.

### Estimation loop

```text
Question → Inputs → Assumptions → Formula with units → Order of magnitude
   ▲                                                        │
   └──────── Sensitivity: what if one input changes 10×? ───┘
```

### Diagram loop

```text
Audience → Question → Diagram type → Elements/relationships → Review → Revise
```

Estimates influence what deserves to appear in a design. Diagrams show how the current proposed solution responds to requirements and load.

For this level, use:

- **System context:** who uses the system and which external systems it depends on?
- **Container:** what are the major logical/runtime building blocks and responsibilities?
- **Sequence:** how do participants collaborate for one scenario over time?
- **Deployment:** where do runtime instances execute? Introduced here for recognition; implemented later.

In C4, a “container” means an application or data store that executes or holds data. It does not necessarily mean a Docker container.

## 3. Concept Breakdown

### 3.1 Start with a decision question

Bad estimation task:

> Estimate the system.

Useful questions:

- Is launch traffic plausibly handled by one ordinary application instance?
- How much appointment data accumulates in one year?
- Is outbound bandwidth likely to be a primary cost or bottleneck?
- Which assumption changes the design if it grows by 10× or 100×?

An estimate without a decision question becomes arithmetic without purpose.

### 3.2 Units first

Write units on every input and preserve them through the formula.

```text
requests/day ÷ seconds/day = requests/second
records/day × bytes/record × days/year = bytes/year
responses/second × bytes/response = bytes/second
```

If units do not cancel correctly, the formula is wrong even if the number looks plausible.

### 3.3 Average requests per second

Reference scenario:

- 600 availability searches/day;
- each search journey generates 3 API requests;
- 120 booking attempts/day.

```text
read requests/day = 600 searches/day × 3 requests/search
                  = 1,800 requests/day

total requests/day = 1,800 + 120
                   = 1,920 requests/day

average QPS = 1,920 requests/day ÷ 86,400 seconds/day
            ≈ 0.022 requests/second
```

This does not mean one request arrives every 45 seconds uniformly. Average hides peaks and bursts.

### 3.4 Peak estimate

If no hourly distribution exists, use an explicit factor:

```text
assumed peak factor = 5
peak QPS ≈ average QPS × peak factor
         ≈ 0.022 × 5
         ≈ 0.11 requests/second
```

This is extremely small. The correct conclusion is not “one server is proven enough”. It is:

> The business-operation count alone does not justify a complex scaling architecture. Validate hidden request fan-out, automated clients, future growth and per-request work through measurement.

Alternative peak model when a window is known:

Suppose 40% of requests arrive during two hours:

```text
peak-window requests = 1,920 × 0.40 = 768 requests
peak-window seconds = 2 × 3,600 = 7,200 seconds
peak-window average = 768 ÷ 7,200 ≈ 0.107 QPS
```

The similar result is coincidence from the selected assumptions. Show the model, not only the output.

### 3.5 Concurrent work

Little's Law intuition:

```text
concurrent in-flight requests ≈ arrival rate × time in system
```

At 0.11 requests/s and 0.5 s response time:

```text
concurrency ≈ 0.11 requests/s × 0.5 s ≈ 0.055 requests
```

At this scale, traffic concurrency is unlikely to dominate. But a slow external call, batch job or burst can change the picture. This is an estimate, not a capacity guarantee.

### 3.6 Storage growth

Assume:

- 120 appointment records/day;
- 2 KiB effective storage/record including indexes and overhead;
- 365 days/year;
- 3× allowance for audit/supporting data and growth.

```text
raw/year = 120 records/day × 2 KiB/record × 365 days/year
         = 87,600 KiB/year
         ≈ 85.5 MiB/year

planning estimate = 85.5 MiB/year × 3
                  ≈ 257 MiB/year
```

Important questions:

- Does 2 KiB include indexes, history and metadata?
- Are cancelled appointments retained?
- Are attachments stored? They would dominate this estimate.
- Is retention 24 months or longer?
- Are backups and replicas included in physical capacity planning?

### 3.7 Bandwidth

Assume peak 0.11 responses/s and 10 KiB average response payload:

```text
bandwidth ≈ 0.11 responses/s × 10 KiB/response
          ≈ 1.1 KiB/s
```

This again suggests bandwidth is not an early driver. Browser assets, telemetry, backups and third-party calls are separate traffic categories and should not be silently included or ignored.

### 3.8 Order of magnitude

Architecture needs the difference between:

```text
10⁻¹ requests/s  ≈ fractions per second
10² requests/s   ≈ hundreds per second
10⁵ requests/s   ≈ hundreds of thousands per second
```

An answer of 0.11 versus 0.14 QPS rarely changes design. An answer of 0.1 versus 10,000 QPS does.

Round after the calculation and state the planning range.

### 3.9 Sensitivity analysis

Change one assumption while holding others constant.

| Scenario | Requests/day | Peak factor | Peak QPS | Interpretation |
|---|---:|---:|---:|---|
| Launch | 1,920 | 5× | 0.11 | No complex scale mechanism justified by count alone |
| 10× adoption | 19,200 | 5× | 1.11 | Still modest; per-request work matters more |
| 100× + campaign | 192,000 | 20× | 44.44 | Capacity test and horizontal design become relevant |

The exercise required by the review board is to change an assumption by 10× and state which decision changes—or state honestly that none changes yet.

### 3.10 Hypothesis versus measurement

- **Estimate:** cheap prediction based on explicit assumptions.
- **Prototype:** minimal implementation used to reduce a specific uncertainty.
- **Benchmark:** measurement of a component or operation under controlled conditions.
- **Load test:** measurement of system behavior under a defined workload.
- **Production observation:** real behavior, with real variability and risk.

Use the cheapest source of evidence that can change the decision. Do not benchmark before knowing the question; do not trust estimation after representative measurement exists.

### 3.11 C4 system context diagram

Purpose: show the system of interest, people and external software systems.

Include:

- clear title and scope;
- one system of interest;
- people/roles;
- external systems;
- directional relationships with verbs.

Exclude:

- internal applications/data stores;
- servers, pods and networks;
- classes and functions;
- unexplained acronyms.

### 3.12 C4 container diagram

Purpose: zoom into the system of interest and show major applications and data stores.

Candidate containers for the Level I proposal:

- responsive web client;
- appointment web application/API;
- relational data store;
- optional cache is not included yet because the requirement and measurement do not justify it in Module 1.

External identity and notification providers remain outside the boundary.

For each container, state name, type/technology only if decided, responsibility and relationships.

### 3.13 Sequence diagram

Purpose: show the order of collaboration for one scenario.

For “create appointment”, include:

1. patient submits request;
2. web client sends booking command;
3. application validates identity/input;
4. application checks/preserves availability invariant;
5. data store commits or rejects;
6. response returns confirmation or conflict;
7. notification request occurs only if within current boundary.

The sequence should include at least one alternative/error path. A happy path alone hides architectural pressure.

### 3.14 Deployment diagram

Purpose: show runtime instances and infrastructure nodes.

At this point, create only a recognition sketch. The concrete Docker/Nginx deployment is taught later. Do not mix deployment nodes into the container diagram.

### 3.15 Diagram review checklist

Ask:

1. What diagram type and scope is this?
2. Who is the audience?
3. Does every element have a name, type and responsibility?
4. Does every relationship have a direction and description?
5. Is notation consistent and explained?
6. Are levels of abstraction mixed?
7. Does the diagram agree with the written scope and other diagrams?
8. Which important risk or alternative path is invisible?

## 4. Visual Explanation

### 4.1 Estimate flow

```mermaid
flowchart LR
    Drivers[Requirements and drivers] --> Questions[Decision questions]
    Questions --> Inputs[Inputs and assumptions]
    Inputs --> Formula[Formula with units]
    Formula --> Magnitude[Order of magnitude]
    Magnitude --> Decision[Provisional decision]
    Decision --> Test[Sensitivity or future measurement]
    Test --> Inputs
```

### 4.2 C4 context

```mermaid
flowchart LR
    Patient[Person: Patient] -->|Searches and books| System[Software System: Alexandria Appointments]
    Receptionist[Person: Receptionist] -->|Manages schedules| System
    Clinician[Person: Clinician] -->|Reviews agenda| System
    System -->|Authenticates users| IdP[External System: Identity Provider]
    System -->|Requests confirmations| Notify[External System: Notification Provider]
```

Question answered: who uses the system, and what external systems does it depend on?

### 4.3 C4 containers

```mermaid
flowchart LR
    Patient[Patient] -->|Uses| Web[Container: Responsive Web Client]
    Receptionist[Receptionist] -->|Uses| Web
    Clinician[Clinician] -->|Uses| Web
    Web -->|Sends booking and query requests| App[Container: Appointment Web Application]
    App -->|Reads/writes appointments| DB[(Container: Relational Data Store)]
    App -->|Verifies identity| IdP[External Identity Provider]
    App -->|Requests confirmation| Notify[External Notification Provider]
```

Question answered: what are the major logical building blocks and their responsibilities?

### 4.4 Booking sequence

```mermaid
sequenceDiagram
    actor Patient
    participant Web as Web Client
    participant App as Appointment Application
    participant DB as Relational Data Store
    participant Notify as Notification Provider

    Patient->>Web: Select available slot
    Web->>App: Request booking
    App->>DB: Attempt to create confirmed appointment
    alt slot remains available
        DB-->>App: Commit appointment
        App->>Notify: Request confirmation
        App-->>Web: Booking confirmed
        Web-->>Patient: Show confirmation
    else slot is no longer available
        DB-->>App: Reject conflict
        App-->>Web: Slot conflict
        Web-->>Patient: Ask to select another slot
    end
```

Question answered: how do participants collaborate over time for one flow, including conflict?

### 4.5 Do not mix levels

```text
Context:    Patient → Alexandria Appointments → Identity Provider
Container:  Web Client → Application → Data Store
Component:  Router → Booking Service → Repository       (later)
Deployment: Browser → Host/Container → Volume            (later)
Code:       class/function detail                         (not needed here)
```

Each zoom tells a different story. More detail is not automatically better.

## 5. Mental Model

An estimate is a compass, not GPS.

It gives direction and order of magnitude while admitting uncertainty. A benchmark or production measurement is closer to a surveyed route, but even measurement is tied to its environment.

Architecture diagrams are map layers:

- context is the country map;
- containers are the city districts;
- components are streets;
- code is the building plan;
- deployment is the transport/infrastructure layer;
- sequence is the route taken for one journey.

Putting every layer on one page does not create a more complete map. It creates an unreadable one.

## 6. Real-world Examples

### Example A — Small clinic

The estimate shows fractions of a business request per second and hundreds of MiB per year. A complex distributed architecture would optimize a scale that does not exist while increasing delivery and operational risk.

### Example B — Viral campaign

Average daily traffic may be modest, but a campaign can concentrate requests into minutes. Sensitivity analysis reveals whether peak factor, payload size or per-request fan-out matters most.

### Example C — Architecture review

Product stakeholders need the context diagram. Developers need containers and sequence. Operations later needs deployment. A single diagram for all audiences tends to satisfy none.

### Example D — Interview

An interviewer asks for a small design. The candidate states assumptions, estimates load, draws a high-level system, follows one critical flow and names the first bottleneck. The calculations do not need false precision; they need transparent reasoning.

## 7. Alternative Solutions

### Solution A — Manual calculation in Markdown

Write inputs, formulas, units and outputs directly beside the design.

### Solution B — Parameterized spreadsheet

Put assumptions in editable cells and calculate scenarios automatically.

### Solution C — Build and benchmark immediately

Implement a prototype and measure it before drawing conclusions.

For diagrams, two implementation alternatives are acceptable:

- visual canvas such as Excalidraw/diagrams.net;
- diagrams as code using Mermaid or PlantUML.

The model and review quality matter more than the drawing tool.

## 8. Trade-off Analysis

### Estimation approaches

| Dimension | A — Markdown/manual | B — Spreadsheet | C — Prototype/benchmark |
|---|---|---|---|
| Advantages | Transparent and reviewable in Git | Fast sensitivity analysis | Empirical for tested environment |
| Disadvantages | Recalculation errors | Hidden formulas or accidental cell edits | Expensive and easy to benchmark wrong thing |
| Cost | Very low | Low | Medium/high |
| Complexity | Low | Medium | High |
| Scalability | Fine for few scenarios | Strong for many scenarios | Requires environments and automation |
| Operational Impact | None | File/tool governance | Build/test infrastructure |
| Security | Little/no data required | Avoid sensitive source data | Test data and environments need controls |
| Performance Evidence | Hypothesis only | Hypothesis across scenarios | Measurement, but not universal proof |

### Diagram approaches

| Dimension | Visual canvas | Diagram as code |
|---|---|---|
| Advantages | Fast collaboration and free layout | Versionable, reproducible and consistent |
| Disadvantages | Diffs/reuse are weaker | Layout control and syntax learning |
| Cost | Usually free | Usually free/open-source |
| Complexity | Low entry cost | Moderate entry cost |
| Operational Impact | Export/source files must be managed | Renderer/toolchain may be needed |
| Security | Avoid putting secrets in shared canvases | Source review can catch sensitive labels |
| Performance | Not applicable to runtime | Not applicable to runtime |

## 9. Recommendation

Recommend a **parameterized spreadsheet for estimates** plus **diagram-as-code or editable source files committed with exported images**.

Why:

- the spreadsheet makes 10× sensitivity changes quick and visible;
- a Markdown summary preserves assumptions and conclusions in reviewable form;
- editable diagram source prevents screenshots from becoming dead documentation;
- context, containers and sequence cover the questions needed now;
- benchmarking is postponed until the executable system and representative workload exist.

This recommendation depends on the current uncertainty. If a decision hinges on framework throughput or database locking behavior, a focused prototype later becomes the appropriate next evidence.

Current architectural recommendation:

> Begin with a single logical appointment application and relational data store. Do not add cache, service decomposition or distributed infrastructure based on launch-volume estimates alone. Revisit after executable measurements or a material change in assumptions.

This is provisional, not an irreversible implementation commitment.

## 10. Common Mistakes

1. **Using users as requests.** Convert user journeys into operation counts.
2. **Dividing by the wrong time window.** Daily average is not peak.
3. **Dropping units.** Preserve requests/day, seconds/day, bytes/record.
4. **Reporting excessive decimals.** Architecture needs ranges and magnitudes.
5. **Hiding assumptions inside formulas.** Put them in an input table.
6. **Ignoring fan-out.** One search journey may trigger multiple requests.
7. **Treating benchmark as universal truth.** Record hardware, dataset and workload.
8. **Designing for imaginary scale.** Connect mechanisms to measured or credible drivers.
9. **Calling a Docker container a C4 container by default.** The terms answer different questions.
10. **Mixing context, container, component and deployment details.** Use separate views.
11. **Drawing unlabeled arrows.** A line must state direction and purpose.
12. **Showing only success.** Include conflict/failure in the critical sequence.
13. **Changing a number without revisiting the decision.** Sensitivity analysis must have an architectural conclusion.

## 11. Guided Practice

Complete [Lab 3 — Estimates and Architecture Diagrams](../labs/lab-03.md).

### Exercise A — Reproduce the baseline

Create an input table, formulas and results for:

- average and peak QPS;
- annual logical storage;
- peak response bandwidth;
- approximate in-flight concurrency.

Keep the units in every formula.

### Exercise B — 10× challenge

Change one assumption by 10×:

- active patients;
- searches per patient;
- peak concentration;
- record size;
- retention.

Answer:

1. Which output changes linearly?
2. Which current decision changes?
3. Which decision still does not change?
4. Which measurement would reduce uncertainty most?

### Exercise C — Three diagrams, three questions

Create context, containers and sequence diagrams. Under each, write one sentence:

> This diagram exists to answer: ...

If two diagrams answer the same question, one is at the wrong level or redundant.

### Exercise D — Architecture review

Exchange diagrams with a peer. Review only from the files; do not allow oral explanation for the first five minutes. Record every ambiguity the author assumed was obvious.

### Required portfolio commit

```text
portfolio/module-01/
├── estimativas.md
├── estimativas.csv or spreadsheet-link.md
└── diagrams/
    ├── contexto.*
    ├── containers.*
    └── criar-agendamento-sequencia.*
```

Commit message suggestion:

```text
docs(module-01): estimate workload and add architecture views
```

## 12. Review

- Start every estimate with a decision question.
- Make inputs, assumptions, formulas and units visible.
- Separate average from peak and use sensitivity analysis.
- Prefer order of magnitude over false precision.
- Estimates guide; prototypes and tests measure a defined environment.
- Context shows people and external systems.
- Containers show major applications/data stores and responsibilities.
- Sequence shows ordered collaboration for one scenario and its alternatives.
- Deployment shows runtime instances and belongs in its own view.
- Every diagram needs audience, scope, labels, directional relationships and consistent notation.

You can now bound a problem, define what good means, estimate its scale and communicate the proposed system through complementary views. Module 2 will replace the abstract “Internet/request” arrows with an accurate model of URL, DNS, TCP/TLS and HTTP.

## 13. Aramenteio Challenge

Complete [Assessment 1.3 — Estimates and Architecture Diagrams](../assessments/assessment-03.md).

You pass only by demonstrating all six dimensions:

- **Explain:** derive the estimates and describe what each diagram answers.
- **Draw:** recreate context, containers and sequence from a blank canvas.
- **Defend:** recommend a proportionate starting architecture.
- **Implement:** deliver reproducible calculations and editable diagram sources.
- **Critique:** expose false precision, missing paths and mixed abstractions.
- **Write:** document assumptions, units, conclusions and revisit triggers.

Passing means your numbers and diagrams help another engineer reason; they are not decoration or claims of certainty.

### Sources and further practice

- [C4 Model — Diagrams](https://c4model.com/diagrams)
- [C4 Model — Notation](https://c4model.com/diagrams/notation)
- [C4 Model — Diagram Review Checklist](https://c4model.com/diagrams/checklist)
- [PlantUML Sequence Diagram](https://plantuml.com/sequence-diagram)
- [Excalidraw](https://excalidraw.com/)
- [diagrams.net](https://www.diagrams.net/)
