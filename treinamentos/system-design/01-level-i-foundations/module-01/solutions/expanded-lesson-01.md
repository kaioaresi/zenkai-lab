# Lesson 1.1 — From Business Need to System Boundary

> Recommended expanded reference. The canonical autonomous lesson and current assessment policy are in [lesson-01.md](../lesson-01.md); the six-dimension text below is retained as depth, not the per-lesson pass rule.

**Duration:** 1 hour  
**Prerequisite:** Level I entry diagnostic  
**Portfolio artifact:** `brief.md` and system context sketch  
**Guiding question:** What exactly are we responsible for designing?

## 1. Problem Context

A clinic says: “We need an online scheduling platform.”

That sentence sounds like a requirement, but it is only a direction. It does not reveal:

- who has the problem;
- what outcome must improve;
- which workflow matters first;
- which rules cannot be violated;
- what the team owns;
- what belongs to external organizations;
- which facts are known and which are guesses;
- what is intentionally excluded from the first release.

If the team starts by choosing a framework, database or cloud service, it commits to a solution before understanding the decision. It may produce good software that does not reduce schedule conflicts, or a broad portal that cannot ship inside the eight-week constraint.

System Design begins before drawing infrastructure. The first design act is to create a useful boundary around a clear problem.

### Why this matters to the business

An unclear boundary creates three forms of waste:

1. **Scope waste:** features are built that do not serve the first outcome.
2. **Coordination waste:** teams disagree about who owns an integration or rule.
3. **Risk blindness:** assumptions are silently treated as facts until production proves otherwise.

### Initial scenario

Alexandria Health operates three clinics. Patients currently call or send messages. Receptionists update separate spreadsheets. Conflicting entries cause rework, delayed confirmation and occasional double booking.

The temptation is to draw this immediately:

```text
Mobile App → API Gateway → Microservices → Event Bus → Distributed Database
```

Nothing in the problem justifies those components. We first need a problem model.

## 2. Big Picture

Use this sequence:

```text
Business pain
    ↓
Desired outcome
    ↓
Actors and primary flows
    ↓
System boundary and external dependencies
    ↓
Scope / out of scope
    ↓
Constraints, assumptions, risks and open questions
    ↓
Only then: candidate architecture
```

The output is a one-page architectural brief. It is not a complete specification. Its job is to make the current decision space visible enough for the next lesson to define measurable requirements.

The boundary answers:

> What behavior are we agreeing to own, and what behavior do we depend on but not control?

## 3. Concept Breakdown

### 3.1 Business objective

A business objective describes a change in outcome, not a feature.

Weak:

> Build an appointment application.

Stronger:

> Reduce the median time between a patient's request and confirmed appointment from four business hours to less than five minutes for self-service bookings.

The application is a possible means. Confirmation time is the outcome.

### 3.2 Stakeholder and actor

- A **stakeholder** is affected by the system or its decisions: patient, receptionist, clinician, compliance officer, support engineer.
- An **actor** interacts with the system in a flow: patient requests a slot; receptionist manages availability.

One person may have multiple roles. Not every stakeholder is a direct system actor.

### 3.3 Use case and primary flow

A use case expresses actor intent and observable result.

```text
Actor: Patient
Intent: Reserve an available appointment
Result: A unique confirmed appointment or an actionable rejection
```

Avoid describing screens or internal classes this early. “Click green button” is interface detail; “reserve an available appointment” is user intent.

### 3.4 System boundary

The system boundary separates behavior owned by the system of interest from people and systems outside it.

Inside the Alexandria Appointments boundary:

- expose available times;
- accept a booking request;
- reject an unavailable slot;
- store the confirmed appointment;
- let an authorized user view or cancel it.

Outside the boundary for the first release:

- payment processing;
- insurance eligibility;
- telemedicine;
- delivery of an SMS by a third-party provider.

An external dependency can still be essential. “Outside” means not owned, not unimportant.

### 3.5 Scope and out of scope

Scope is a decision about what must be solved now. Out of scope is an explicit protection against accidental expansion.

Useful out-of-scope statements are specific:

- “No payment collection in the first release.”
- “Responsive web only; no native mobile application.”
- “Single city and one timezone for the pilot.”

“Advanced features are out of scope” is not useful because nobody knows what “advanced” means.

### 3.6 Constraint

A constraint limits solution freedom and is not optional inside the current decision.

Examples:

- first useful release in eight weeks;
- one team of four engineers;
- must use the organization's identity provider;
- personal data must not enter analytics logs.

Confirm that a claimed constraint is real. “We always use technology X” may be habit rather than policy.

### 3.7 Assumption

An assumption is believed for planning but not yet verified.

```text
A-01: At least 60% of patients can use a responsive web flow without receptionist help.
Validation: usability test with 10 representative patients before finalizing UI.
Owner: Product
Due: before pilot scope freeze
```

Every important assumption needs a validation method, owner or risk response.

### 3.8 Risk

A risk is an uncertain event that could damage an objective.

```text
R-01: Clinicians may not maintain availability in the new system.
Impact: stale slots and continued double booking.
Response: pilot workflow with receptionists; measure mismatch rate.
```

Risk differs from an active issue. A known expired contract is an issue; a provider possibly missing the launch date is a risk.

### 3.9 Decision

A decision selects an option after considering context and alternatives. Do not hide it among requirements.

At this point, “responsive web before native apps” can be a proposed decision. “Patients must be able to book without installing software” is the underlying need.

### 3.10 Open question

An open question makes missing information visible:

- Who may cancel an appointment and until when?
- Does a requested slot become confirmed immediately?
- How long must appointment history be retained?
- Which team owns patient identity?

Open questions are not failure. Hidden questions are.

### 3.11 Interview technique

Ask in this order:

1. **Pain:** What happens today, and who is harmed?
2. **Outcome:** What observable change would make this successful?
3. **Flow:** What are the three most important user journeys?
4. **Rules:** What must never happen?
5. **Volume:** How many users and operations exist today and at peak?
6. **Boundary:** Which systems and teams already own parts of the flow?
7. **Constraint:** What deadline, policy, budget or technology is genuinely fixed?
8. **Exclusion:** What will we deliberately not solve in the first release?

Do not ask “Do you need high availability?” Most stakeholders answer yes. Ask what interruption is acceptable, when and with what business impact. Lesson 1.2 will make that measurable.

## 4. Visual Explanation

### 4.1 Unbounded request

```text
“Build online scheduling”
        │
        ├── patient portal?
        ├── clinician calendar?
        ├── payment?
        ├── insurance?
        ├── messaging?
        ├── telemedicine?
        └── analytics?
```

Without a boundary, every adjacent capability looks equally necessary.

### 4.2 First system context

```mermaid
flowchart LR
    Patient[Patient] -->|Searches and books slots| System[Alexandria Appointments]
    Receptionist[Receptionist] -->|Manages schedules| System
    Clinician[Clinician] -->|Reviews daily agenda| System
    System -->|Requests message delivery| Notify[Notification Provider]
    System -->|Uses organization identity| IdP[Identity Provider]
```

Review this diagram using five questions:

1. Is there one clearly named system of interest?
2. Are people and external systems outside it?
3. Does every arrow have a direction and action verb?
4. Can a product stakeholder understand it?
5. Does it avoid internal technologies and deployment detail?

### 4.3 Boundary is about responsibility

```text
┌──────────────── Alexandria Appointments ────────────────┐
│ Owns booking rules, appointment state and user workflow │
└──────────────────────────────────────────────────────────┘
           │ depends on                    │ depends on
           ▼                               ▼
  Identity Provider               Notification Provider
  owned by Platform               owned by third party
```

The external systems affect reliability, security and cost. They remain outside because another team or organization controls their behavior and evolution.

## 5. Mental Model

Architecture is a journey map.

- The **business outcome** is the destination.
- **Actors** are the passengers.
- **Constraints** are road rules and vehicle limits.
- **Assumptions** are unverified weather reports.
- **Risks** are possible road closures.
- The **system boundary** marks which roads you are responsible for maintaining.
- Technologies are vehicles chosen only after those facts are known.

Choosing microservices before defining the journey is like buying a fleet of trucks before learning that one person needs to travel two blocks.

## 6. Real-world Examples

### Example A — Clinic scheduling

The business asks for “digital transformation”. Investigation shows that most conflict comes from three spreadsheets edited by receptionists. A focused first release centralizes availability and booking. Payment and telemedicine add value later but do not solve the first bottleneck.

### Example B — E-commerce returns

“Build a returns portal” can mean generating a label, deciding eligibility, refunding payment, moving inventory and notifying logistics. A context boundary reveals which capabilities the new system owns and which remain with payment and carrier providers.

### Example C — Internal deployment platform

“Create an internal developer platform” is too broad. A first boundary may own service registration and deployment requests while delegating build execution, identity and cloud provisioning to existing systems.

The recurring lesson is not “keep every system small.” It is “make expansion an explicit decision tied to an outcome.”

## 7. Alternative Solutions

### Solution A — Automate the appointment core

Own availability, booking, cancellation and agenda. Integrate minimally with existing identity and notifications.

### Solution B — Build a complete patient portal

Include booking, payments, insurance, medical documents, notifications, telemedicine and native applications.

### Solution C — Improve the manual workflow first

Use one shared scheduling tool and standard operating procedure without custom software.

All three can be valid in different contexts. A design course must not assume custom software is always the answer.

## 8. Trade-off Analysis

| Dimension | A — Appointment core | B — Complete portal | C — Workflow improvement |
|---|---|---|---|
| Advantages | Directly targets scheduling pain; small boundary | Unified experience and broader strategic value | Fastest learning; lowest engineering investment |
| Disadvantages | Users still cross systems for adjacent tasks | Large scope and many external dependencies | Limited differentiation and customization |
| Cost | Low/medium | High | Low |
| Complexity | Few flows and integrations | Many domains, rules and owners | Organizational change more than software |
| Scalability | Can scale after measuring actual usage | Must anticipate different workloads early | Depends on chosen SaaS/manual process |
| Operational Impact | One focused service/application to support | Large blast radius and support surface | Vendor/process ownership and training |
| Security | Smaller initial data/attack surface | Payment, health and identity risks expand | Data governance depends on process/tool |
| Performance | Optimize the booking path | Multiple paths compete for attention | Tool performance mostly outside team control |
| Learning Speed | Fast feedback on core hypothesis | Slow feedback because launch takes longer | Fastest proof of workflow behavior |

The decisive dependency is the business objective. If success means reducing confirmation time and conflicts within eight weeks, Solution A or C is stronger than B.

## 9. Recommendation

Recommend **Solution A: automate the appointment core**.

Why:

- it directly owns the rule that prevents conflicting bookings;
- it fits one small team and an eight-week constraint;
- it produces measurable improvement in confirmation time;
- it keeps payment, insurance and telemedicine outside until evidence justifies them;
- it can naturally grow through later modules without requiring advanced distributed-system concepts.

This recommendation depends on the current objective, team and deadline. If regulation required integrated payment before any booking could be confirmed, the boundary would change. “It depends” becomes useful only when followed by the deciding condition.

## 10. Common Mistakes

1. **Naming technology during the first five minutes.** Record it as an option and return to the problem.
2. **Calling a solution a requirement.** “Use Kafka” is not a user outcome.
3. **Putting owned and external behavior inside one box.** Show responsibility boundaries.
4. **Treating assumptions as facts.** Add validation, owner and due point.
5. **Using vague out-of-scope language.** Name excluded capabilities.
6. **Listing every possible stakeholder as a direct actor.** Separate affected stakeholder from interacting actor.
7. **Making the context diagram a deployment diagram.** No pods, databases or subnets here.
8. **Assuming software is required.** Compare process or existing-product alternatives.
9. **Hiding disagreement.** Capture open questions rather than forcing false consensus.
10. **Defending scope only by cost.** Connect it to learning speed, risk and business value.

## 11. Guided Practice

Complete [Lab 1 — Product Interview and Architectural Brief](../labs/lab-01.md).

### Exercise A — Classification warm-up

Classify each statement before checking with a peer:

| Statement | Candidate classification |
|---|---|
| “Patients can cancel until two hours before the appointment.” | Requirement/business rule |
| “The first release ships in eight weeks.” | Constraint |
| “Most patients own smartphones.” | Assumption until verified |
| “A notification provider outage delays confirmation messages.” | Risk/failure dependency |
| “Use Redis for sessions.” | Proposed decision, not current requirement |
| “Reduce receptionist scheduling calls by 40%.” | Business objective |

If a statement can fit two categories, explain what additional wording would disambiguate it.

### Exercise B — Boundary review

Draw the context diagram from a blank canvas in five minutes. Then remove every box that describes an internal implementation detail. Label every remaining relationship with an action.

### Required portfolio commit

```text
portfolio/module-01/
├── brief.md
└── diagrams/context-sketch.*
```

Commit message suggestion:

```text
docs(module-01): define appointment problem and system boundary
```

## 12. Review

- System Design begins with a business outcome and responsibility boundary.
- A stakeholder is affected; an actor participates in a flow.
- Scope states what the system owns now; out of scope prevents accidental expansion.
- Constraints restrict choices; assumptions require validation; risks require response.
- Open questions are evidence of honest reasoning.
- A context diagram shows people, the system of interest and external systems, not internal deployment.
- At least two solution boundaries must be compared before recommending one.

You can now explain what system is being designed and why its first boundary is intentionally small. Lesson 1.2 will turn the chosen boundary into requirements and measurable quality goals.

## 13. Aramenteio Challenge

Complete [Assessment 1.1 — System Boundary](../assessments/assessment-01.md).

You pass only by demonstrating all six dimensions:

- **Explain:** describe problem, actors, outcome and boundary without reading the brief.
- **Draw:** recreate the context diagram with labeled relationships.
- **Defend:** justify the chosen scope against at least two alternatives.
- **Implement:** deliver the versioned brief and diagram.
- **Critique:** identify at least three ambiguities or risks in your own work.
- **Write:** produce the one-page technical proposal.

Passing this Aramenteio means you are capable of beginning a design with a defensible problem boundary—not merely producing architecture-shaped boxes.

### Sources and further practice

- [C4 Model — System Context Diagram](https://c4model.com/diagrams/system-context)
- [C4 Model — Diagram Review Checklist](https://c4model.com/diagrams/checklist)
- [arc42 — Introduction and Goals](https://docs.arc42.org/section-1/)
- [Excalidraw](https://excalidraw.com/)
- [diagrams.net](https://www.diagrams.net/)
