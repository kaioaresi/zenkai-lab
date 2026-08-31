# RFC: DRE N1 Agent — Slack Triage, Context Enrichment and Jira Routing

**Status:** Draft / Discovery  
**Version:** v0.1  
**Phase:** Initial onboarding / MVP definition  
**Scope:** DRE N1 support through Slack  
**Primary goal:** Reduce repetitive N1 work and improve Jira traceability  
**Decision maturity:** Initial proposal based on historical support analysis; requires operational validation

---

## 1. Executive Summary

This RFC proposes the first delivery model for the **DRE N1 Agent**: an agent integrated with Slack that understands incoming support requests, classifies them, searches internal knowledge, enriches the request with relevant context, and either answers directly or creates a structured Jira ticket for human resolution.

The MVP is **not intended to automate operational remediation**.

Its primary responsibilities are:

> **Understand → Enrich → Route**

With an additional capability for safe and well-documented scenarios:

> **Answer**

Initially, direct answers are expected to focus on **How-To / recurring questions backed by trusted documentation**.

---

## 2. Context and Problem Statement

DRE support is currently handled through Slack and Jira.

A significant portion of support interactions occurs directly in Slack. This creates several challenges:

- limited Jira traceability;
- repeated manual N1 interactions;
- inconsistent information provided by users;
- engineers spending time collecting missing context;
- known solutions being repeatedly explained;
- difficulty understanding the real support workload.

The project aims to introduce an N1 Agent as the first point of guidance for users.

The agent should reduce repetitive manual work, improve support data quality, reuse existing knowledge, and preserve engineering capacity for requests that require specialized investigation.

---

## 3. Initial Evidence

Historical Slack messages from **January through August** were manually collected from the two primary support channels and grouped into recurring categories.

The analysis covers slightly more than **480 interactions**.

This dataset represents an initial discovery assessment and still requires validation through hands-on N1 support experience.

| Category | Interactions | Initial MVP handling | Resolution |
|---|---:|---|---|
| PR Review | 162 | Track / enrich / route | Human |
| Access / Permissions | 58 | Create/enrich ticket | Human |
| Pipeline / Job Failures | 45 | Enrich and route | Human |
| How-To / Questions | 36 | Search documentation and answer when reliable | Agent when safe |
| Superset / Trino Query Errors | 35 | Enrich and route | Human |
| Databricks Errors | 35 | Enrich and route | Human |
| Resource Provisioning / Operations | 32 | Create/enrich ticket | Human |
| Generic Errors | 28 | Enrich and route | Human |
| Table / Schema Errors | 25 | Enrich and route | Human |
| Cluster Provisioning | 9 | Create/enrich ticket | Human |
| Security | 9 | Enrich and route | Human |
| View / SQL Endpoint Errors | 6 | Enrich and route | Human |
| Incidents | 2 | Escalate / formal tracking | Human |

### Initial Finding

Frequency alone should **not** determine automation priority.

For example, PR Review is the highest-volume category, but resolution requires engineering judgment and contextual code analysis.

How-To questions have lower volume but currently present a stronger opportunity for direct automation because they can potentially be answered using trusted documentation.

Therefore, prioritization should consider:

- volume;
- repeatability;
- knowledge availability;
- automation confidence;
- dependency on human judgment;
- Jira tracking requirements.

---

## 4. Goals

The MVP aims to:

- reduce repetitive manual N1 interactions;
- improve the quality of information reaching human responders;
- improve support traceability;
- answer high-confidence How-To questions using trusted internal documentation;
- collect missing information before human intervention;
- enrich requests using internal knowledge;
- create structured Jira tickets when formal tracking is required;
- route requests to the appropriate human owner;
- establish a foundation for future platform automation.

---

## 5. Non-Goals

The following capabilities are explicitly outside the initial MVP scope:

- automatically granting permissions or access;
- automatically provisioning infrastructure;
- automatically provisioning clusters;
- automatically fixing pipelines or jobs;
- automatically fixing Databricks problems;
- automatically fixing query or schema problems;
- automatically reviewing or approving pull requests;
- automatically remediating incidents;
- replacing specialized human investigation;
- executing privileged operational actions.

These capabilities may be evaluated as future platformization opportunities.

---

## 6. Proposed MVP Flow

### Step 1 — Receive

A user submits a request through a monitored Slack channel.

Example:

```text
My pipeline failed in Databricks.
```

---

### Step 2 — Understand

The agent analyzes the message and attempts to identify:

- request intent;
- support category;
- application/component;
- environment;
- affected resource;
- error message;
- impact;
- urgency, when explicitly available;
- other relevant context.

The agent should first understand the request before deciding how it should be handled.

---

### Step 3 — Clarify

If important information is missing, the agent asks targeted follow-up questions.

For example:

```text
Which pipeline is affected?
Which environment?
What error message are you receiving?
When did the issue start?
Do you have a job/run URL?
```

The objective is to avoid converting an incomplete Slack request into an equally incomplete Jira ticket.

---

### Step 4 — Retrieve Knowledge

The agent searches approved internal knowledge sources.

The initial source is expected to be primarily **Confluence**, while the architecture should allow additional sources later.

Potential sources include:

- Confluence;
- internal documentation;
- runbooks;
- How-To documentation;
- approved knowledge bases;
- relevant historical support knowledge.

Retrieval serves two different purposes:

1. **Resolution** — find reliable documentation capable of answering the request.
2. **Enrichment** — gather useful information for the human engineer who will resolve the request.

---

### Step 5 — Enrich Context

The agent combines the original Slack context with retrieved knowledge.

The enriched context may contain:

- structured request summary;
- category;
- application/component;
- environment;
- error information;
- relevant documentation;
- runbooks;
- related procedures;
- possible areas for investigation;
- missing information;
- Slack thread reference.

The agent must distinguish between **documented facts** and **possible hypotheses**.

---

## 7. Triage and Decision Logic

After enrichment, the agent decides which path should be followed.

### Path A — Direct Answer

Condition:

- request is eligible for automated response;
- relevant documentation exists;
- documentation is trusted;
- context is sufficient;
- confidence is above the agreed threshold.

Initial candidate:

> **How-To / recurring questions**

Flow:

```text
Slack
  ↓
Understand
  ↓
Retrieve Knowledge
  ↓
Enrich
  ↓
High-confidence documented answer?
  ↓ Yes
Answer in Slack
```

The response should include the relevant internal source/reference.

Whether these interactions require Jira tracking remains a team decision.

---

### Path B — Human Resolution

Examples include:

- access / permissions;
- provisioning;
- pipeline failures;
- Databricks errors;
- query errors;
- table/schema errors;
- PR reviews;
- security;
- operational requests.

The agent does not attempt operational remediation.

Flow:

```text
Slack
  ↓
Understand
  ↓
Collect Missing Context
  ↓
Retrieve Knowledge
  ↓
Enrich
  ↓
Create Jira
  ↓
Route / Notify
  ↓
Human Resolution
```

---

### Path C — Insufficient Information

If there is not enough information to safely answer or create a useful Jira ticket:

```text
Request
  ↓
Missing required information?
  ↓ Yes
Ask clarification questions
  ↓
Collect context
  ↓
Re-evaluate request
```

---

## 8. Jira Ticket Enrichment

When Jira creation is required, the agent should attempt to populate:

### Summary

Clear description of the request.

### Description

Structured explanation containing:

- original problem;
- relevant context;
- information collected from the user;
- documentation discovered;
- preliminary research performed by the agent;
- relevant references.

### Category

Examples:

- Access;
- Pipeline;
- Databricks;
- Query;
- Provisioning;
- PR Review;
- Security.

### Technical Context

When available:

- application;
- component;
- environment;
- resource;
- error message;
- impact;
- urgency.

### Knowledge References

Relevant:

- Confluence pages;
- runbooks;
- internal procedures;
- related documentation.

### Origin

Reference to the original Slack thread.

---

## 9. Decision Matrix

| Scenario | Agent Action | Jira | Resolution |
|---|---|---|---|
| How-To + trusted documentation + sufficient confidence | Answer in Slack | Open decision | Agent |
| How-To without sufficient documentation | Collect context and escalate | To be defined | Human |
| Operational action required | Enrich and route | Expected yes | Human |
| Missing required information | Ask clarification | Not yet | Pending |
| Specialized / high-risk scenario | Escalate | Expected yes | Human |
| PR Review | Enrich / track / route | Open decision | Human |

---

## 10. Prioritization Model

Support categories should not be prioritized only by volume.

The proposed evaluation dimensions are:

| Dimension | Question |
|---|---|
| Volume | How frequently does this request occur? |
| Repeatability | Does it follow a predictable pattern? |
| Knowledge Availability | Does reliable documentation exist? |
| Automation Confidence | Can the agent safely provide useful guidance? |
| Human Judgment Dependency | Does resolution require engineering investigation or approval? |
| Jira Requirement | Does this work require formal tracking? |

This matrix should be refined as operational experience is collected.

---

## 11. Functional Requirements

### FR-01 — Slack Intake

The agent shall receive and process requests from supported Slack channels.

### FR-02 — Classification

The agent shall classify requests using the agreed support taxonomy.

### FR-03 — Context Extraction

The agent shall extract relevant information from the Slack conversation.

### FR-04 — Clarification

The agent shall request missing mandatory information when required.

### FR-05 — Knowledge Retrieval

The agent shall search approved internal knowledge sources.

### FR-06 — Direct Answer

The agent shall answer eligible How-To requests when the response is supported by trusted documentation and meets the agreed confidence criteria.

### FR-07 — Context Enrichment

The agent shall enrich requests with relevant documentation and structured context before human escalation.

### FR-08 — Jira Creation

The agent shall create a Jira ticket when defined business rules require formal tracking.

### FR-09 — Slack Traceability

The Jira ticket shall preserve a reference to the originating Slack conversation when technically possible.

### FR-10 — Routing

The agent shall route or notify the appropriate human owner when human resolution is required.

### FR-11 — Safe Fallback

The agent shall escalate rather than fabricate a response when reliable information is unavailable.

---

## 12. Non-Functional Requirements

### NFR-01 — Traceability

Agent decisions, Jira creation and knowledge references should be auditable.

### NFR-02 — Reliability

Failures in retrieval or Jira integration must fail safely without silently losing support requests.

### NFR-03 — Safety

The agent must not perform privileged operational actions in the MVP.

### NFR-04 — Accuracy

Autonomous responses must be grounded in approved knowledge sources.

### NFR-05 — Extensibility

The solution should support additional knowledge sources and future operational automations.

### NFR-06 — Observability

The following should be measurable:

- classifications;
- direct answers;
- escalations;
- Jira creation;
- routing;
- retrieval failures;
- agent failures.

### NFR-07 — Maintainability

Categories, routing rules and knowledge-source configuration should evolve without requiring redesign of the entire solution.

---

## 13. Guardrails

The initial agent should follow these rules:

1. Do not execute operational changes.
2. Search trusted knowledge before attempting an answer.
3. Do not present hypotheses as confirmed root causes.
4. Prefer human escalation when confidence is insufficient.
5. Provide source references for automated guidance.
6. Treat security and high-risk requests conservatively.
7. Do not create Jira tickets solely to artificially increase traceability metrics.
8. Do not fabricate information when documentation is unavailable.

---

## 14. Knowledge Quality

Automated answers introduce a dependency on documentation quality.

Before documentation is used for autonomous responses, the project should consider:

- source ownership;
- source authority;
- documentation freshness;
- conflicting documentation;
- deprecated procedures;
- missing information;
- source attribution.

A documented answer is not automatically a correct answer if the source itself is outdated.

---

## 15. Success Metrics — Candidates

Potential MVP metrics include:

- percentage of eligible How-To requests answered without human intervention;
- percentage of requests requiring human interaction;
- reduction in manual N1 clarification interactions;
- percentage of Jira tickets created with required information complete;
- Jira traceability rate for categories requiring formal tracking;
- correct classification rate;
- correct routing rate;
- fallback/escalation rate;
- user feedback;
- N1 feedback on ticket quality.

Final success metrics must be validated with the team.

---

## 16. Open Questions

The following questions must be validated before the RFC moves from discovery to a stronger decision state.

### Jira and Traceability

1. Which request types must always be tracked in Jira?
2. Which requests may be resolved directly in Slack without a ticket?
3. Should successfully answered How-To requests generate Jira tickets?
4. Should PR Review requests always generate Jira tickets?
5. Are there categories where Jira creation should depend on specific conditions?

### Agent Behavior

6. Can How-To questions be the first direct-answer scenario?
7. What should happen when documentation is missing or insufficient?
8. What confidence criteria are required before answering without human review?
9. When should the agent ask clarification questions instead of immediately creating Jira?
10. Which scenarios should bypass normal triage and immediately escalate?

### Jira Quality

11. What information is mandatory before Jira creation for each category?
12. Which Jira fields should the agent populate automatically?
13. How should category, component, application and priority be determined?

### Routing

14. How should the correct owner/team be identified?
15. Are ownership rules based on category, application, platform or another attribute?
16. Who should be notified after ticket creation?

### Knowledge

17. Which internal sources are authoritative enough for autonomous responses?
18. Who owns the documentation?
19. How should documentation freshness be validated?
20. What happens when multiple sources provide conflicting guidance?

### Taxonomy

21. Does the current 13-category classification accurately represent the support model?
22. Should any categories be merged or split?

### Success

23. What is the primary success criterion for the MVP?
24. If only one workflow could be delivered first to prove value, which workflow would the team choose and why?

---

## 17. Assumptions to Validate

### A1 — How-To Automation

How-To questions are sufficiently repetitive and documented to support direct automated responses.

### A2 — Context Enrichment

Non-How-To categories benefit from automated pre-triage and context enrichment even when resolution remains human.

### A3 — Better Jira Input

Collecting mandatory information before Jira creation reduces clarification work for N1 engineers.

### A4 — Taxonomy

The taxonomy derived from historical Slack data is sufficiently representative to bootstrap the MVP.

### A5 — Selective Jira Creation

Jira creation should be driven by business tracking requirements rather than automatically triggered for every Slack interaction.

### A6 — Human Resolution

Current platform capabilities are not mature enough to safely automate most operational resolutions, making human execution the appropriate MVP boundary.

---

## 18. Risks and Trade-offs

| Risk | Impact | Initial Mitigation |
|---|---|---|
| Outdated documentation | Incorrect automated guidance | Source ownership, freshness validation and safe fallback |
| Excessive Jira creation | Noise and reduced Jira signal | Define tracking rules by category |
| Incorrect classification | Wrong routing or behavior | Validate taxonomy and measure classification quality |
| Poor ticket context | Engineers still need clarification | Category-specific required fields |
| Hallucinated diagnosis | Incorrect guidance | Grounding, attribution and escalation |
| Premature operational automation | Reliability/security risk | Keep execution outside MVP |
| Overly conservative agent | Limited toil reduction | Measure fallback rate and iteratively tune rules |

---

## 19. Future Evolution

The MVP should create a foundation for future capabilities such as:

- automated access workflows;
- permission automation;
- automated provisioning;
- controlled operational actions;
- diagnostic integrations with observability platforms;
- deeper Databricks/platform integrations;
- automated collection of runtime evidence;
- PR workflow assistance;
- richer support analytics;
- learning from validated resolutions;
- feedback loops for knowledge improvement.

These capabilities remain outside the initial delivery.

---

## 20. Proposed MVP Decision

> Adopt an N1 Agent flow where Slack requests are understood, enriched using trusted internal knowledge, and triaged before human intervention.
>
> The agent may directly answer high-confidence, documentation-backed How-To requests.
>
> Requests requiring operational action, privileged access, specialized investigation or engineering judgment remain human-resolved.
>
> When formal tracking is required, the agent creates an enriched Jira ticket containing the collected user context, relevant documentation and a reference to the originating Slack conversation.
>
> The exact Jira creation rules, knowledge sources, confidence criteria and routing policies must be validated with the DRE team before finalizing the MVP behavior.

---

## 21. Validation Plan

This RFC represents an **initial discovery-stage proposal**, not a final architecture decision.

The current proposal is based primarily on historical Slack analysis and must be validated through hands-on participation in the N1 support process.

Validation should confirm:

- whether the taxonomy reflects real support behavior;
- which categories require Jira;
- which requests can be answered directly;
- whether How-To is the correct first automation scenario;
- required information per category;
- routing and ownership rules;
- quality and freshness of available documentation;
- actual reduction in N1 manual effort;
- guardrails required for autonomous responses.

Evidence collected during operational support should be used to revise this RFC when assumptions prove incorrect.

---

## 22. Current MVP Boundary

The simplest representation of the proposed first delivery is:

```text
                         ┌─────────────────────┐
                         │        Slack        │
                         │   User Request      │
                         └──────────┬──────────┘
                                    │
                                    ▼
                         ┌─────────────────────┐
                         │     Understand      │
                         │ Classify + Extract  │
                         └──────────┬──────────┘
                                    │
                                    ▼
                         ┌─────────────────────┐
                         │ Missing Information?│
                         └──────┬────────┬─────┘
                              Yes       No
                               │         │
                               ▼         │
                     Ask User for Context
                               │         │
                               └────┬────┘
                                    ▼
                         ┌─────────────────────┐
                         │  Retrieve Knowledge │
                         │ Confluence / KB     │
                         └──────────┬──────────┘
                                    │
                                    ▼
                         ┌─────────────────────┐
                         │   Enrich Context    │
                         └──────────┬──────────┘
                                    │
                                    ▼
                         ┌─────────────────────┐
                         │ Can Safely Answer?  │
                         └──────┬────────┬─────┘
                               Yes       No
                                │         │
                                ▼         ▼
                       Answer in Slack   Jira
                                         │
                                         ▼
                                  Human Resolution
```

**MVP principle:**

> **Automate the preparation of work before automating the execution of work.**
