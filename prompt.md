# Jira N1 Support Agent — MVP Specification

## 1. Overview

The Jira N1 Support Agent is an internal support automation MVP designed to
reduce repetitive N1 support work.

The application will be triggered from Jira, retrieve the support request,
search existing internal documentation in Confluence, use Amazon Bedrock to
understand the request and generate a candidate response, and make the result
available for human evaluation.

The primary objective of this MVP is to validate the complete end-to-end
workflow in a non-production environment.

The MVP must remain intentionally simple.

---

## 2. Problem

The Data support team receives requests through Jira that frequently require
analysts to manually:

1. Read and understand the support request.
2. Search internal documentation.
3. Identify potentially relevant instructions.
4. Prepare a response.

Some of these requests can potentially be answered using existing
documentation.

The MVP will validate whether an AI-assisted agent can perform this workflow
with sufficient quality to reduce manual N1 support effort.

---

## 3. Goal

Implement an end-to-end workflow capable of:

Jira Ticket
→ Trigger
→ Read Ticket
→ Search Confluence
→ Generate Answer
→ Validate Answer
→ Publish Draft Result

The MVP is successful when the system can process representative Jira support
requests and generate useful, documentation-grounded candidate responses for
human evaluation.

---

## 4. MVP Scope

The MVP will:

- Receive Jira webhook events.
- Detect the configured Jira label.
- Retrieve the Jira ticket content.
- Extract the relevant support context.
- Search documentation through the Confluence REST API.
- Send ticket context and retrieved documentation to Amazon Bedrock.
- Generate a candidate response.
- Perform a minimum validation of the generated response.
- Publish accepted responses to a dedicated Jira draft/test ticket.
- Run in the existing non-production EKS environment.

---

## 5. Out of Scope

The following capabilities are explicitly outside the MVP:

- Automatic resolution of Jira tickets.
- Automatic response directly to production/customer tickets.
- Slack integration.
- Vector database.
- Custom RAG pipeline.
- Document ingestion pipeline.
- SQS.
- EventBridge.
- LangChain.
- LangGraph.
- Autonomous operational actions.
- Production deployment.
- Complex workflow orchestration.
- Long-term conversation or agent memory.
- Multi-agent architecture.

These capabilities may be evaluated in later phases based on MVP results.

---

## 6. Runtime Flow

### Step 1 — Support Request

A customer creates a support ticket in Jira.

How the support team is notified about the ticket (for example Slack) is
outside the technical architecture of the MVP.

### Step 2 — Analyst Trigger

An N1 support analyst reviews the request.

When the analyst wants the agent to process the ticket, the analyst adds a
specific configured label to the Jira ticket.

### Step 3 — Jira Webhook

The label update causes Jira to send a webhook event to the N1 Support Agent
HTTP endpoint.

### Step 4 — Event Validation

The application validates the incoming event.

At minimum, the application must determine:

- whether the event is relevant;
- whether the expected label exists;
- which Jira ticket must be processed.

Events outside the configured scope must be ignored.

### Step 5 — Jira Ticket Retrieval

The application retrieves the Jira ticket using the Jira REST API.

The application must collect the minimum information required to understand
the request.

Initial fields may include:

- issue key;
- summary;
- description;
- labels;
- relevant metadata.

Additional fields should only be added when proven necessary.

### Step 6 — Request Understanding

The application prepares a normalized representation of the support request.

Amazon Bedrock may be used to assist with interpretation of the request when
required.

### Step 7 — Documentation Search

The application searches the configured Confluence documentation using the
Confluence REST API.

The initial implementation should use the simplest search mechanism available.

The MVP does not require semantic search, embeddings or a vector database.

Search must be restricted to the approved Confluence scope/space.

### Step 8 — Answer Generation

The application sends the relevant ticket context and retrieved documentation
to Amazon Bedrock.

Bedrock generates a candidate response based on the supplied documentation.

The generated response should be grounded in the retrieved documentation and
must not intentionally invent unsupported instructions.

### Step 9 — Response Validation

Before publishing the candidate response, the application performs a minimum
quality/evidence validation.

If the application does not have sufficient documentation or confidence to
produce a useful response, it must not publish an answer.

For the MVP, avoiding an unsupported answer is preferred over forcing an
answer.

### Step 10 — Draft Result

During the MVP evaluation phase, accepted responses must not be written
directly to the original customer ticket.

The result will instead be written to a dedicated Jira draft/test ticket
defined by the team.

This allows the team to evaluate answer quality before enabling responses on
real support tickets.

---

## 7. Technology Constraints

### Application

Language:

- Go

The application should favor:

- Go standard library where practical;
- simple and explicit implementation;
- small external dependencies;
- idiomatic Go;
- testable interfaces around external systems.

### Jira

Integration:

- Jira Webhook
- Jira REST API

Required permissions:

- Read access to tickets in the approved project/scope.
- Write access required for the configured draft/test destination.

### Confluence

Integration:

- Confluence REST API

Required permissions:

- Read-only access.
- Restricted to the approved documentation scope/space.

MCP integration may be investigated separately, but it is not required for the
MVP.

### Amazon Bedrock

Integration:

- AWS SDK for Go v2
- Amazon Bedrock Runtime
- Converse API

The exact foundation model will be selected based on models approved and
available in the non-production AWS environment.

### Runtime

The application will run on:

- Kubernetes
- Existing Amazon EKS non-production cluster

Deployment will use the team's existing deployment mechanism.

A Helm chart will be created for the application.

---

## 8. Security Requirements

The MVP must:

- use least-privilege access;
- avoid hard-coded credentials;
- use the approved mechanism for application secrets;
- use workload identity for AWS access where available;
- restrict Jira permissions to the required scope;
- restrict Confluence to read-only access;
- restrict Confluence search to approved documentation;
- avoid unnecessarily logging ticket/document contents.

The EKS workload must receive only the AWS permissions required to invoke the
selected Bedrock capabilities.

---

## 9. Minimum Observability

The application must provide enough observability to troubleshoot the MVP.

At minimum, logs should allow correlation between:

- received webhook;
- Jira issue;
- processing request;
- Confluence search;
- Bedrock invocation;
- generated result;
- published or rejected result;
- processing error.

A request/correlation identifier should be used throughout the processing
flow.

Advanced dashboards, SLOs and alerting are not required for the initial MVP.

---

## 10. Failure Behavior

The application must fail safely.

Examples:

### Invalid Jira event

Ignore the event and record the reason.

### Jira API failure

Do not continue processing without the required ticket context.

### Confluence unavailable

Do not generate an unsupported answer.

### No relevant documentation

Do not publish an answer.

### Bedrock unavailable

Do not publish an answer.

### Response fails validation

Do not publish the response.

Failures must be observable through application logs.

---

## 11. Non-Functional Requirements

### Simplicity

The architecture should contain the minimum number of components necessary to
validate the MVP.

### Maintainability

External integrations should have clear boundaries so Jira, Confluence or
Bedrock implementations can evolve independently.

### Security

All integrations must follow least-privilege principles.

### Testability

Core application behavior should be testable without requiring live calls to
Jira, Confluence or Bedrock.

### Reliability

A failed dependency must not result in an unsupported response being
published.

### Performance

No strict latency SLO is required for the MVP.

The workflow is human-triggered and response quality is more important than
low latency.

---

## 12. Deployment

Target environment:

Non-production Amazon EKS.

Expected deployment artifacts:

- application container image;
- Helm chart;
- non-production configuration;
- deployment pipeline.

The service must expose an HTTP endpoint reachable by the configured Jira
webhook mechanism.

The exact ingress/exposure mechanism should follow the existing EKS platform
standards.

---

## 13. MVP Acceptance Criteria

The MVP will be considered functionally complete when the following scenario
works end-to-end:

1. A Jira ticket exists with a representative N1 support request.
2. An analyst adds the configured label.
3. Jira sends the webhook.
4. The Go application receives and validates the event.
5. The application retrieves the correct Jira ticket.
6. The application searches the configured Confluence documentation.
7. Relevant ticket and documentation context is sent to Bedrock.
8. Bedrock generates a candidate response.
9. The application evaluates the candidate response.
10. An accepted response is written to the configured Jira draft/test ticket.
11. An unsupported response is not published.
12. The complete execution can be traced through application logs.

This flow must work in the non-production environment.

---

## 14. MVP Delivery Constraint

Target delivery window:

3 weeks.

When choosing between architectural sophistication and completing the
end-to-end workflow, the MVP should favor the simplest implementation that
safely proves the expected behavior.

Additional scalability or automation should be introduced only when justified
by an observed requirement.

---

## 15. Open Questions

The following items must be confirmed during implementation:

- Exact Jira label used to trigger processing.
- Exact Jira project/scope.
- Jira webhook authentication/verification mechanism.
- Jira authentication mechanism used by the application.
- Jira draft/test ticket used during evaluation.
- Confluence space/scope allowed for search.
- Confluence authentication mechanism.
- Exact Confluence search API/query strategy.
- Bedrock foundation model.
- Bedrock inference parameters.
- Exact criteria used to accept or reject a generated answer.
- EKS ingress mechanism for the Jira webhook.
- Secret management mechanism already available in the environment.
- Existing CI/CD conventions that the application must follow.

None of these questions should expand the MVP scope without explicit
agreement.
