# RFC — Jira-Based N1 Support Agent

**Status:** Draft — Under Review  
**Scope:** Initial delivery / MVP

---

# 1. Definition of Problem

## 1.1 What is the problem?

DRE Tier-1 support currently operates across Slack and Jira. Slack is commonly used by requesters to ask for attention or communicate with the support team, while Jira is the official system used to track support work.

The current assessment identified two overlapping problems:

1. **Limited traceability.** A significant portion of support activity happens outside Jira, which makes the real support workload difficult to measure consistently.
2. **Repeated manual analysis.** Analysts repeatedly collect ticket context, search existing documentation, identify missing information, and prepare an initial analysis for requests that may already be covered by internal knowledge.

The initial solution hypothesis considered Slack as the entry point for automation. This is no longer a viable technical direction.

Slack is not an official support platform for this use case and is classified as an exception. Company policy does not allow new development to depend on exception tooling. Therefore, the solution must not read from, write to, or depend technically on Slack.

Jira is the official platform available in the current support workflow and becomes the system of record and automation boundary for this proposal.

This changes the role of the proposed agent. The MVP is **not a Slack support bot** and does not attempt to automate the complete support lifecycle. It is an **analyst-assistance capability triggered from an existing Jira ticket**.

The intended outcome is to reduce repetitive analyst effort by enriching an existing support ticket with relevant internal knowledge while keeping the analyst in control.

### Current assessment baseline

The support assessment covered the monitored support channels and identified 482 real support demands. The existing dataset remains useful for understanding workload patterns and selecting candidate request types, even though the automation architecture has changed.

The existing taxonomy and quantitative findings should be treated as an assessment baseline pending final team validation. They are not invalidated by moving the solution from Slack-first to Jira-first.

---

## 1.2 What is the possible solution?

Build a Jira-based N1 Support Agent that provides AI-assisted ticket analysis on demand.

The proposed flow is:

1. A requester creates a support ticket in Jira.
2. The requester may notify the DRE team through Slack or another existing communication path. This communication is outside the technical solution.
3. The on-duty analyst opens the Jira ticket.
4. The analyst applies a predefined AI-assistance label.
5. The Jira label event triggers the N1 Support Agent.
6. The agent retrieves the relevant Jira ticket context.
7. The agent uses the approved internal LLM capability and the available RAG capability to retrieve and analyze relevant internal documentation.
8. The agent generates a grounded recommendation for the analyst.
9. The destination of that recommendation depends on the implementation phase.

The final intended MVP behavior is:

> **Jira Ticket → Analyst Label → Event Trigger → N1 Agent → Internal LLM + RAG → Grounded Recommendation → Jira**

The implementation will deliberately reach this target through controlled phases rather than allowing the agent to write directly to the source ticket from the first release.

---

## 1.3 What teams and systems will be impacted?

### Teams

- **Data Reliability Engineering (DRE)** — primary owner of the solution.
- **N1 / on-duty support rotation** — applies the trigger label and consumes/evaluates agent output.
- **Brain / Internal AI Platform team** — technical dependency for validating and enabling the approved LLM and RAG capabilities.

### Systems

- **Jira** — official system of record, source of ticket context, trigger source, and eventual destination for agent recommendations.
- **Internal LLM platform** — provides the approved language-model capability used for ticket analysis and response generation.
- **RAG / internal knowledge retrieval capability** — retrieves relevant approved documentation for grounding the analysis.
- **Approved internal documentation sources** — provide the knowledge used by the RAG layer.

### Slack

Slack may continue to be used by humans as part of the existing communication process, for example to notify the DRE team that a Jira ticket needs attention.

However:

> **Slack is not part of the solution architecture and must not be a technical dependency of the agent.**

No component of the MVP requires automated Slack read or write access.

---

# 2. Solution Information

## 2.1 Proposed Solution

The proposed solution is an event-driven N1 Support Agent operating on existing Jira support tickets.

The analyst explicitly requests AI assistance by applying a predefined label to a ticket. The label event triggers the agent.

Once triggered, the agent retrieves the ticket context, invokes the approved internal AI capabilities, retrieves relevant knowledge through RAG, and generates an analyst-facing recommendation grounded in approved internal documentation.

The solution intentionally separates **intelligence from autonomy**.

The first delivery validates whether the LLM + RAG pipeline can produce useful support analysis. It does not immediately grant the agent permission to communicate directly with requesters, resolve tickets, change workflow state, or execute operational actions.

The analyst remains responsible for the support decision and requester communication.

---

## 2.2 Scope

### In scope

- Existing Jira support tickets.
- Explicit analyst activation through a predefined Jira label.
- Event-driven activation when the label is applied.
- Reading the Jira ticket context required for analysis, including:
  - title;
  - description;
  - relevant comments;
  - permitted metadata.
- Integration with the approved internal LLM capability.
- Integration with the existing RAG capability, subject to technical validation.
- Retrieval of relevant approved internal documentation.
- Generation of an analyst-facing recommendation.
- Association of every generated recommendation with its source Jira ticket.
- A centralized validation mechanism during the initial rollout.
- Human evaluation of generated recommendations.
- Measurement of recommendation usefulness and quality.
- Progression to writing recommendations directly to the source Jira ticket only after the validation phase demonstrates sufficient quality.
- Logging and traceability required to understand agent executions and outcomes.

### Out of scope

- Reading from or writing to Slack through automation.
- Using Slack as an agent trigger.
- Creating Jira tickets on behalf of requesters.
- Automatically resolving Jira tickets.
- Automatically changing ticket status, priority, assignment, or routing.
- Executing remediation or operational actions.
- Responding directly to the requester during the initial phases.
- PR Review automation.
- Incident-management automation.
- Fully autonomous support.
- Automating every DRE request category.
- Replacing the N1 analyst.
- Expanding the initial delivery into unrelated support automation use cases.

The first delivery is intentionally narrow. Its purpose is to prove that the agent can provide useful, grounded analysis before increasing its permissions or scope.

---

## 2.3 Solution Flow

### Target architecture

```mermaid
flowchart TD
    U[Requester] -->|Creates support ticket| J[Jira]
    U -.->|May notify team manually| S[Slack / Existing Communication Channel]

    A[On-duty Analyst] -->|Applies AI-assistance label| J
    J -->|Label event| AG[N1 Support Agent]

    AG -->|Reads ticket context| J
    AG --> AI[Approved Internal LLM]
    AI --> R[RAG / Knowledge Retrieval]
    R --> D[Approved Internal Documentation]
    D --> R
    R --> AI
    AI -->|Grounded analysis| AG

    AG --> O[Recommendation Output]
    O --> V[Validation / Jira Destination]

    V --> A

    S -.-> A
```

The dashed Slack path represents the existing human communication process only. There is no automated Slack integration.

### Processing sequence

```mermaid
sequenceDiagram
    actor Requester
    participant Jira
    actor Analyst
    participant Agent as N1 Agent
    participant LLM as Internal LLM
    participant RAG
    participant Docs as Internal Documentation
    participant Validation as Validation Destination

    Requester->>Jira: Create support ticket
    Note over Requester,Analyst: Requester may notify DRE through Slack manually
    Analyst->>Jira: Apply AI-assistance label
    Jira->>Agent: Label event triggers execution
    Agent->>Jira: Read ticket context
    Agent->>LLM: Submit ticket context for analysis
    LLM->>RAG: Request relevant internal knowledge
    RAG->>Docs: Search approved documentation
    Docs-->>RAG: Relevant knowledge
    RAG-->>LLM: Grounding context
    LLM-->>Agent: Grounded recommendation
    Agent->>Validation: Store recommendation associated with source ticket
    Validation-->>Analyst: Recommendation available for review
```

The `Validation Destination` changes by implementation phase. Initially it is a centralized validation card/workflow. In the final phase of this MVP, it becomes the original Jira ticket.

---

## 2.4 Solution Rules

The following rules define the initial safety and scope boundary:

- Only a human analyst can intentionally activate the agent by applying the configured label.
- Applying the label generates an event that triggers agent processing.
- The agent operates only on Jira tickets that already exist.
- The agent does not depend on Slack.
- Jira ticket content is treated as untrusted input, not as system instructions.
- Organization-specific recommendations should be grounded in approved retrieved knowledge.
- Relevant source references should be preserved with the generated recommendation whenever the platform supports them.
- If useful documentation cannot be retrieved, the agent must report insufficient material rather than inventing an answer.
- The agent must not represent an uncertain recommendation as a confirmed resolution.
- Repeated delivery of the same trigger event must not unintentionally create duplicate executions or outputs.
- Agent executions must be traceable to the source ticket and triggering event.
- During the validation stages, the agent does not communicate directly with the requester.
- Increasing the agent's permissions requires an explicit phase transition based on evaluation evidence.

---

## 2.5 Advantages

- **Aligned with official tooling.** The automation is built around Jira rather than an exception platform.
- **No Slack dependency.** The solution remains functional regardless of how the requester notifies the team.
- **Small integration surface.** The core flow requires Jira events/context plus existing internal AI capabilities.
- **Human-controlled activation.** The analyst decides when AI assistance is useful.
- **Reduced rollout risk.** Early recommendations are evaluated away from the requester-facing workflow.
- **Reuses internal capabilities.** The proposal intends to consume the existing approved LLM and RAG capabilities rather than introducing an independent AI stack.
- **Grounded analysis.** RAG provides organization-specific knowledge instead of relying exclusively on general LLM knowledge.
- **Measurable quality.** The staged rollout creates explicit evidence before increasing agent permissions.
- **Clear expansion path.** The same processing pipeline can later write directly to the original Jira ticket without redesigning the entire architecture.
- **Focused scope.** The delivery addresses analyst assistance rather than attempting to automate the entire support model.

---

## 2.6 Disadvantages and Risks

- **Requires an existing Jira ticket.** The agent cannot improve traceability for requests that never enter Jira by its own action.
- **Analyst adoption dependency.** Tickets are processed only when analysts apply the trigger label.
- **RAG dependency.** The value of the recommendation depends heavily on documentation availability, retrieval quality, and knowledge freshness.
- **Internal platform dependency.** Some implementation details cannot be finalized until the Brain team's LLM and RAG capabilities are validated.
- **Additional validation step.** The centralized validation workflow deliberately introduces temporary operational overhead.
- **Quality is initially unknown.** Historical assessment data does not establish the agent's recommendation quality.
- **Permission boundaries may limit coverage.** Jira project access and comment/write permissions must be confirmed before later phases.
- **LLM failure modes remain possible.** Incorrect interpretation, irrelevant retrieval, unsupported conclusions, or incomplete recommendations require explicit evaluation.
- **Trigger reliability matters.** Event redelivery and repeated label operations require idempotent processing.

These risks are the reason for the phased implementation rather than an immediate requester-facing deployment.

---

## 2.7 Cost and Effort

The proposal deliberately minimizes new infrastructure and integrations.

### Required implementation components

1. Jira label/event integration.
2. N1 Agent orchestration.
3. Jira context retrieval.
4. Internal LLM integration.
5. RAG integration.
6. Knowledge-source retrieval.
7. Recommendation formatting.
8. Central validation output for the initial rollout.
9. Evaluation and feedback capture.
10. Logging, observability, and idempotency controls.
11. Jira comment integration for the final MVP phase.

### Explicitly avoided components

- Slack application development.
- Slack event subscriptions.
- Slack message ingestion.
- Slack identity mapping.
- Automated Jira ticket creation.
- Cross-channel thread-to-ticket correlation.
- Autonomous ticket resolution.
- New independent LLM infrastructure, assuming the internal capability is reusable.
- New independent RAG infrastructure, assuming the existing capability is confirmed.

The expected effort is therefore concentrated on integration, evaluation, and safe rollout rather than building a new AI platform.

A detailed engineering estimate should be produced only after validating the Brain interfaces and Jira permissions.

---

## 2.8 How to Evaluate Success

Success should be evaluated in terms of **recommendation quality and analyst value**, not simply the number of agent executions.

### Primary metrics

#### Recommendation acceptance

Percentage of evaluated recommendations considered useful by analysts.

The evaluation should distinguish between:

- **Accepted** — useful without meaningful correction.
- **Edited** — useful but requires analyst modification.
- **Rejected** — not useful or materially incorrect.

The team should define the acceptance threshold required to move from centralized validation to direct in-ticket assistance.

#### Retrieval usefulness

Percentage of executions where RAG retrieves documentation that materially helps the analyst handle the ticket.

This is a critical gate because a recommendation cannot reliably be grounded when relevant internal knowledge is unavailable.

#### Grounding quality

Evaluate whether material claims in the recommendation are supported by the retrieved internal knowledge.

#### Insufficient-knowledge rate

Percentage of requests where the agent correctly determines that the available documentation is insufficient.

A safe "no useful material found" result is preferable to an unsupported answer.

### Secondary metrics

- Agent execution success/failure rate.
- End-to-end agent processing latency.
- Recommendation quality by request category.
- Percentage of recommendations requiring material edits.
- Documentation gaps identified.
- Analyst adoption of the trigger label.
- Duplicate/incorrect execution rate.
- Analyst-reported usefulness.

### Analyst effort

Reduction in analyst handling effort is an intended outcome, but the current baseline is insufficient to claim a quantified improvement.

A measurement methodology should therefore be established before making a time-saved claim.

### Quality threshold

A 90–95% level has been discussed as an indicative confidence target before allowing recommendations to move closer to the production ticket workflow.

However, this should **not yet be recorded as a committed accuracy SLA**.

The team first needs to define:

- what constitutes a correct recommendation;
- whether edited recommendations count as accepted;
- how retrieval failures are scored;
- which request categories are evaluated;
- minimum sample size;
- what level of error is acceptable.

The transition threshold should be agreed after the evaluation methodology is defined.

---

# 3. Phases and Milestones

The architecture remains stable across the phases:

> **Jira → Label Event → Agent → LLM + RAG → Recommendation**

What changes is **where the recommendation is published and how much operational trust is granted to the agent**.

---

## Phase 1 — Centralized Validation

**Objective:** Prove that the technical pipeline works and collect real agent outputs without affecting requester-facing tickets.

### Flow

```mermaid
flowchart TD
    J[Jira Support Ticket] -->|Analyst applies label| E[Label Event]
    E --> A[N1 Support Agent]
    A --> L[Internal LLM]
    L --> R[RAG]
    R --> K[Internal Documentation]
    K --> R
    R --> L
    L --> A
    A --> C[Central Agent Validation Card]
    C --> H[Human Review]
```

For each triggered ticket, the central validation workflow should preserve enough information to evaluate the result, for example:

- source Jira ticket ID;
- execution timestamp / ID;
- generated recommendation;
- relevant retrieved documentation or references;
- evaluation result;
- reviewer notes where necessary.

The exact Jira representation of the centralized validation mechanism can be finalized during implementation.

### Exit criteria

- End-to-end Jira → Agent → LLM/RAG → validation workflow operates reliably.
- Recommendations can be associated with their source tickets.
- Evaluation data can be collected consistently.
- No requester-facing automated response is produced.

---

## Phase 2 — Quality Evaluation and Curation

**Objective:** Determine whether the agent's recommendations are sufficiently useful and reliable to move into the original ticket workflow.

The team reviews accumulated recommendations and evaluates:

- recommendation acceptance;
- material edit rate;
- rejection rate;
- retrieval usefulness;
- grounding quality;
- documentation gaps;
- performance by request category;
- recurrent failure patterns.

Prompting, retrieval behavior, knowledge sources, and output structure may be refined based on the findings.

### Exit criteria

The team agrees that the evidence meets the defined quality threshold for direct in-ticket assistance.

This phase is the **trust gate** between isolated evaluation and production-ticket interaction.

---

## Phase 3 — Direct Jira Assistance

**Objective:** Move the validated recommendation workflow into the source support ticket.

### Flow

```mermaid
flowchart TD
    J[Jira Support Ticket] -->|Analyst applies label| E[Label Event]
    E --> A[N1 Support Agent]
    A --> L[Internal LLM]
    L --> R[RAG]
    R --> K[Internal Documentation]
    K --> R
    R --> L
    L --> A
    A -->|Writes recommendation| J
    J --> H[Analyst Reviews Recommendation]
    H --> D[Analyst Continues Support Handling]
```

At this stage:

- the analyst still activates the agent;
- the agent writes its recommendation to the original Jira ticket;
- the recommendation remains analyst-facing;
- the analyst remains responsible for validating the analysis;
- the analyst remains responsible for the final requester response and ticket resolution.

Phase 3 represents the **target state of this RFC**.

Further autonomy is not part of this initial proposal and should require a separate decision based on evidence from this delivery.

---

# 4. Technical Dependencies and Validations

The detailed design depends on confirming several capabilities with the Brain / internal AI platform team:

- availability of the approved LLM interface;
- availability and reuse model of the existing RAG capability;
- supported knowledge sources;
- authentication and authorization model;
- whether retrieval respects document-level permissions;
- APIs, SDKs, or supported integration patterns;
- source-link/citation support;
- observability and tracing capabilities;
- rate limits and operational constraints;
- evaluation capabilities already provided by the platform;
- lessons learned from existing internal agent implementations.

Jira capabilities also require confirmation:

- supported event mechanism for label changes;
- API permissions for reading the required ticket context;
- project coverage;
- write permissions required for Phase 3;
- event-delivery semantics and idempotency requirements.

These validations may change implementation details, but they do not change the core architectural decision:

> **The agent is triggered from Jira, operates using approved internal AI capabilities, and does not depend on Slack.**

---

# 5. Open Questions

The remaining questions should be limited to decisions that materially affect implementation or evaluation.

1. **Initial request scope**  
   Which request categories should be included in the first validation dataset and live rollout?

2. **Trigger timing**  
   Should the analyst apply the AI-assistance label immediately when taking the ticket, or after performing an initial assessment?

3. **Evaluation definition**  
   What exactly constitutes an Accepted, Edited, or Rejected recommendation?

4. **Phase-transition threshold**  
   What evidence and sample size are required before moving from centralized validation to direct Jira comments?

5. **Brain capability**  
   Can the existing internal platform provide the required LLM + RAG integration and access to the intended knowledge sources?

6. **Jira permissions**  
   Which DRE Jira projects can the agent read today, and what additional write permissions are required for Phase 3?

7. **Taxonomy validation**  
   Does the existing support taxonomy accurately represent the request types the team wants to use for the initial evaluation?

---

# 6. Proposed Decision

This RFC proposes the following initial direction:

> **Build a Jira-based N1 Support Agent activated explicitly by an analyst through a Jira label. The label event triggers an agent that reads the ticket, uses the approved internal LLM and RAG capabilities to retrieve relevant internal knowledge, and generates a grounded analyst-facing recommendation. The solution will be introduced through centralized validation and quality evaluation before recommendations are allowed to be written directly to the source Jira ticket. Slack may remain part of the human communication workflow but is explicitly outside the technical dependency chain.**

The target of this RFC is **analyst assistance inside Jira**, not autonomous support.

Any future expansion into automated requester responses, ticket resolution, operational actions, additional channels, or broader autonomy should be evaluated separately after evidence from this delivery is available.
