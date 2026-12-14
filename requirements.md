# Triage: requirements to import into Kaneo

Source documents: Assignment 1 (Business Objectives Model, "A1") and Assignment 2 (Requirements Elicitation and Specification, "A2"), CSE305.

Rules for the importing agent:
- Copy statements **verbatim**. Do not paraphrase, add or remove requirements.
- 30 items below. IDs that are referenced but not listed here (for example FR-07, FR-12, UC-03, BR-04, BO-3) exist in the full SRS and are intentionally not imported. Keep them in the `Traces to` text as written.
- `Slice` = whether the demo build implements it: **Yes**, **Partial** (reduced scope, see note) or **No** (specified only).
- BREQ -> BO links are a proposed mapping. A2 states them explicitly only in the NFR traceability table. Everything else is copied from the documents.

Label set: `BO`, `G`, `BREQ`, `UREQ`, `BR`, `UC`, `FR`, `NFR`.

---

## Business objectives and guardrail (A1)

### BO-1: Reduce signal-to-published-ticket cycle time
- Label: BO | Priority: Must | Slice: No
- Statement: Reduce the time from a signal arriving to an approved ticket being published. Metric: median and 90th-percentile working-hours cycle time. Baseline 2.5 business days (provisional). Target: median at most 4 working hours; 90th percentile at most 1 business day; two quarters after pilot start.
- Traces to: addresses BP-1, BP-3; supported by PO-1, PO-2, PO-4, PO-6
- Source: A1 Table 5
- Verification: ticket_published minus signal_ingested, working hours (A1 Table 11)

### BO-2: Reduce duplicate and overlapping tickets
- Label: BO | Priority: Must | Slice: No
- Statement: Reduce duplicate and overlapping tickets created from the same root cause. Metric: duplicate/overlap rate among newly published tickets, confirmed by a reviewer. Baseline 18%. Target: at most 8%; false-merge rate at most 10%; two quarters after pilot start.
- Traces to: addresses BP-2; supported by PO-3, PO-6
- Source: A1 Table 5
- Verification: weekly reviewer-confirmed sample

### BO-4: Reduce manual triage effort
- Label: BO | Priority: Must | Slice: No
- Statement: Reduce the manual effort required to triage each team's incoming signals. Metric: engineer-hours per team per week spent on reading, rewriting, searching and routing. Baseline 6.5 hours. Target: at most 3.0 hours per team per week (a reduction of at least 50%); two quarters after pilot start.
- Traces to: addresses BP-3; supported by PO-4, PO-5, PO-7
- Source: A1 Table 5
- Verification: self-reported plus calendar-assisted time entries (A1 Table 11)

### BO-5: Earn reviewer trust
- Label: BO | Priority: Must | Slice: No
- Statement: Earn reviewer trust and make Triage part of the weekly workflow. Metrics: share of candidates approved with at most one edit (baseline 52%, target at least 80%); weekly active reviewer rate (baseline 35%, target at least 70%); trust score (baseline 3.1, target at least 4.0); two quarters after pilot start.
- Traces to: addresses BP-4; supported by PO-2, PO-4, PO-5, PO-6, PO-11
- Source: A1 Table 5
- Verification: candidate_edited / candidate_approved events plus trust survey

### G-1: No ticket is published without explicit human approval
- Label: G | Priority: Must | Slice: Yes
- Statement: No ticket is published without an explicit human approval. Measurement: count of published tickets with an approver identity and approval timestamp; automated audit query. Threshold: 100%, zero exceptions.
- Traces to: guardrail on BO-1, BO-4, BO-5; enforced by BR-01, FR-10; PO-11
- Source: A1 Table 6
- Verification: automated audit query over published tickets

---

## Business requirements (A2 Table 9)

### BREQ-01: Capture signals as reviewable, tracked work
- Label: BREQ | Priority: Must | Slice: Yes
- Statement: Triage shall turn actionable meeting decisions, user feedback, and production errors into reviewable, tracked work.
- Traces to: BO-1 (proposed); ES-01; FR-01, FR-04, FR-05
- Source: Q-01, Q-03; D-01
- Verification: end-to-end signal to candidate to published issue

### BREQ-02: Halve manual triage effort
- Label: BREQ | Priority: Must | Slice: No
- Statement: Triage shall reduce manual triage effort by at least 50% (from 6.5 to at most 3.0 engineer-hours per team per week) within two quarters.
- Traces to: BO-4; ES-02; NFR-01, NFR-03, NFR-06
- Source: Q-02, Q-04
- Verification: pilot time-entry sample

### BREQ-03: Reduce duplicates without false merges
- Label: BREQ | Priority: Must | Slice: No
- Statement: Triage shall reduce duplicate or overlapping tickets to at most 8% of newly published tickets within two quarters, without a false-merge rate above 10%.
- Traces to: BO-2; ES-02; BR-03, FR-06
- Source: Q-05, Q-12
- Verification: weekly reviewer-confirmed duplicate sample

### BREQ-04: Publish into the existing tracker
- Label: BREQ | Priority: Must | Slice: Partial (GitHub only)
- Statement: Triage shall publish approved work into the customer's existing GitHub Issues or Jira rather than replacing the tracker.
- Traces to: BO-1 (proposed), addresses BP-5; ES-03, ES-12; FR-15 (FR-13, FR-14, FR-16 not imported)
- Source: Q-18, Q-20; D-01
- Verification: issue created in the external tracker with stored link

### BREQ-05: Human approval boundary and audit record
- Label: BREQ | Priority: Must | Slice: Yes
- Statement: Triage shall provide a human approval boundary and an auditable record of who proposed, edited, approved, and published each ticket.
- Traces to: BO-5, G-1; ES-04; BR-01, FR-21, NFR-07 (BR-04 not imported)
- Source: Q-16, Q-17; D-01
- Verification: audit coverage test; publish-without-approval rejected

---

## User requirements (A2 Table 10)

### UREQ-01: Decide on a candidate in one place in under three minutes
- Label: UREQ | Priority: Must | Slice: Partial (single candidate view)
- Statement: As a reviewer, I want to see a candidate, its evidence, confidence reason, and related issues in one place so that I can decide in under three minutes.
- Traces to: STK-02, STK-03; ES-05; BO-5; FR-07, FR-08 (not imported)
- Source: Q-09, Q-19
- Verification: usability test, review time

### UREQ-02: Approve a P1 from the bot with the same permissions and audit
- Label: UREQ | Priority: Must | Slice: No
- Statement: As an on-call engineer, I want to review and approve a P1 or P2 candidate from Discord or Telegram, with a confirmation step, so that I do not need a laptop during an incident.
- Traces to: STK-06; ES-06; BR-01; FR-12 (not imported)
- Source: Q-13, Q-19
- Verification: bot action parity test (specified only; bot is out of the demo slice)

---

## Business rules (A2 Table 11, enforcement matrix Table 26)

### BR-01: Publication needs explicit Publisher approval (P1 needs confirmation and note)
- Label: BR | Priority: Must | Slice: Yes
- Statement: A candidate may be published only after explicit approval by a user with the Publisher role. A P1 candidate also requires a team lead or delegated Publisher, a confirmation step in the bot, and a written note. No automatic publication is permitted.
- Rationale: The customer will not delegate consequential publication to AI, and a P1 is where a wrong auto-publish causes the most harm.
- Traces to: BREQ-05, G-1; ES-08; enforced by FR-10, FR-12, FR-15, NFR-07; UC-02
- Source: Q-16; D-01
- Verification: publish without approval rejected; P1 fixture blocks without note

### BR-02: Low confidence or a missing field requires follow-up
- Label: BR | Priority: Must | Slice: Yes
- Statement: If confidence is below the workspace threshold (default 0.70) or a required field is missing, the candidate is marked "Needs follow-up" and cannot be approved until the question is answered or a Publisher records an override reason.
- Rationale: A wrong ticket is more expensive than a delayed ticket.
- Traces to: BREQ-01, BO-5; ES-09; enforced by FR-05, FR-10, FR-11; UC-01, UC-02
- Source: Q-11, Q-16
- Verification: low-confidence fixture cannot be approved without answer or override

### BR-03: Duplicate decisions are made by a human, never auto-merged
- Label: BR | Priority: Must | Slice: No
- Statement: When a candidate is linked to an existing issue, a human must choose link, merge, close, or publish with a reason. Automatic merging is prohibited.
- Rationale: A false merge hides work; a false duplicate is visible and recoverable.
- Traces to: BREQ-03, BO-2; ES-10; enforced by FR-06; UC-01, UC-02
- Source: Q-05, Q-12
- Verification: duplicate fixture requires link, merge, close, or reason

---

## Use cases (A2 Tables 18-19)

### UC-01: Ingest a signal and create a candidate
- Label: UC | Priority: Must | Slice: Partial (pasted meeting note only)
- Statement: Actor: a source owner wants a signal turned into a reviewable candidate without retyping it. Main success: upload or push the signal; verify its source; normalise it; generate a title, description, priority, evidence, and confidence; find related work; place the candidate in the queue or in follow-up. Exceptions: a duplicate webhook is ignored; malformed model output is quarantined; low confidence opens a follow-up; a non-actionable item is logged at the source; an unsupported file returns a clear error.
- Traces to: BREQ-01; FR-01 to FR-06; BR-02 (BR-04 not imported)
- Source: A2 Table 18
- Verification: golden-set extraction and low-confidence fixture tests

### UC-02: Review and publish from the web application
- Label: UC | Priority: Must | Slice: Partial (no queue filters, no duplicate handling)
- Statement: Actor: a reviewer or Publisher wants to decide on a candidate and publish it in under three minutes. Main success: open the queue; inspect the evidence and related items; edit fields; approve or reject; publish idempotently; store the external link; meter the ticket once; write the audit record. Exceptions: rejection requires a reason; a missing field blocks publication with a field-level error; a P1 needs confirmation and a note; a duplicate needs link, merge, close, or publish-with-reason; a provider retry must not create a second issue.
- Traces to: BREQ-04, BREQ-05, UREQ-01; FR-07 to FR-16; BR-01 to BR-05
- Source: A2 Table 19
- Verification: publish test; role matrix test

---

## Functional requirements (A2 Tables 12-16)

### FR-01: Accept meeting notes and feedback inputs
- Label: FR | Priority: Must | Slice: Partial (pasted text only; no file upload, CSV, JSON or API push)
- Statement: The system shall accept meeting notes or transcripts as pasted text or file upload, and aggregated feedback as a CSV or JSON import or an authenticated API push, preserving the source title, date, author or account reference, and workspace identifier.
- Traces to: BREQ-01; UC-01; BR-04 (not imported)
- Source: Q-01, Q-03; D-01
- Verification: upload and import test; source fields retained

### FR-03: Normalise every input into a common signal record
- Label: FR | Priority: Must | Slice: Yes
- Statement: The system shall normalise every accepted input into a common signal record containing tenant ID, source type, provenance, content hash, and received timestamp.
- Traces to: BREQ-01; UC-01; BR-04 (not imported)
- Source: Q-01, Q-06; D-01
- Verification: schema inspection of the normalised signal record

### FR-04: AI extraction with schema validation
- Label: FR | Priority: Must | Slice: Yes
- Statement: The system shall use the configured AI orchestration service to propose a candidate title, description, priority, evidence, confidence, suggested assignee, and labels or components where the target supports them, and shall validate every response against the candidate schema, quarantining invalid or incomplete output without creating a partial candidate.
- Traces to: BREQ-01; UC-01; BR-02
- Source: Q-08 to Q-10; D-01
- Verification: golden-set extraction test; malformed output quarantined

### FR-05: Low confidence marks "Needs follow-up"
- Label: FR | Priority: Must | Slice: Yes
- Statement: When confidence is below the workspace threshold or a required field is missing, the system shall mark the candidate "Needs follow-up", ask the source owner a question, and store the answer as evidence.
- Traces to: BREQ-01; UC-01, UC-02; BR-02
- Source: Q-11, Q-16
- Verification: low-confidence fixture enters follow-up; approval blocked

### FR-06: Related items and human duplicate decision
- Label: FR | Priority: Must | Slice: No
- Statement: The system shall retrieve related feedback, Sentry events, candidates, and published tickets, show the top three with a similarity reason, present link, merge, close, or publish-with-reason options for a possible duplicate, record the reviewer's decision, and prohibit automatic merging.
- Traces to: BREQ-03; UC-01, UC-02; BR-03
- Source: Q-05, Q-07, Q-12; D-03, D-05
- Verification: related-item relevance test; no auto-merge

### FR-10: Approve requires Publisher; reject requires a reason
- Label: FR | Priority: Must | Slice: Yes
- Statement: The system shall allow a Publisher to approve and a Reviewer to reject a candidate; rejection shall require a reason, and approval shall re-check role, follow-up state, duplicate decision, and, for a P1, require a confirmation and a written note.
- Traces to: BREQ-05, G-1; UC-02, UC-03; BR-01, BR-02, BR-03
- Source: Q-16; D-01
- Verification: role matrix test; rejection requires a reason; P1 note required

### FR-11: Follow-up question lifecycle
- Label: FR | Priority: Must | Slice: No
- Statement: The system shall allow reviewers to ask, answer, remind, and cancel follow-up questions, route them to the source owner, and keep the candidate waiting until answered or overridden.
- Traces to: BREQ-01; UC-02, UC-03; BR-02
- Source: Q-11, Q-16
- Verification: follow-up lifecycle test: ask, answer, remind, cancel, override

### FR-15: Idempotent publish to the external tracker
- Label: FR | Priority: Must | Slice: Partial (GitHub only; no metering)
- Statement: After approval, the system shall create the external issue idempotently, store the provider, external ID, URL or key, mark the candidate as published, meter the ticket exactly once, and record the audit event.
- Traces to: BREQ-04, BREQ-05; UC-02, UC-03; BR-01, BR-05 (not imported)
- Source: Q-18, Q-20; D-03, D-05
- Verification: publish test; external key and URL stored; audit entry present

### FR-20: Roles and workspace-scoped permissions
- Label: FR | Priority: Must | Slice: Partial (two roles, Reviewer and Publisher, one workspace)
- Statement: The system shall create workspaces, invite members, assign Owner, Admin, Publisher, Reviewer, and Viewer roles, support membership in multiple workspaces, enforce permissions on every action, and scope every API request, query, search, and AI retrieval to the authenticated workspace.
- Traces to: BREQ-05; UC-05 (not imported); BR-04 (not imported)
- Source: Q-16, Q-17; D-01
- Verification: role matrix test; last-Owner protection; cross-tenant isolation

### FR-21: Audit log of every state transition
- Label: FR | Priority: Must | Slice: Partial (append-only log; no export)
- Statement: The system shall record create, edit, follow-up, approve, reject, publish, role, integration, and billing events with actor, timestamp, before/after state, and correlation ID, and shall make the log immutable and exportable.
- Traces to: BREQ-05, G-1; UC-02, UC-03, UC-05; BR-04 (not imported); NFR-07
- Source: Q-17; D-01
- Verification: audit coverage test; immutable and exportable

---

## Non-functional requirements (A2 Table 17, traceability Table 25)

### NFR-01: Performance
- Label: NFR | Priority: Must | Slice: No
- Statement: p95 candidate generation at most 2 minutes for a 60-minute transcript or 100 feedback items; p95 semantic search at most 3 seconds; p95 assistant response at most 5 seconds for a 2,000-token context; p95 read API at most 500 ms at 100 concurrent reviewers; p95 publish at most 5 seconds excluding provider outage.
- Traces to: BREQ-02; BO-1
- Source: Q-15; D-08
- Verification: load test, synthetic query benchmark, production telemetry, publish timing

### NFR-05: Reliability and data integrity
- Label: NFR | Priority: Must | Slice: Partial (idempotent publication only)
- Statement: Idempotent publication with zero duplicate external issues on retry; exactly-once metering; RPO at most 15 minutes; RTO at most 4 hours; no approved candidate lost.
- Traces to: BREQ-03, BREQ-06 (not imported); BO-1, BO-2; FR-15
- Source: Q-18, Q-20; D-07
- Verification: failure injection, reconciliation, backup restore test

### NFR-07: Auditability
- Label: NFR | Priority: Must | Slice: Partial (logging and correlation IDs; no export)
- Statement: 100% of candidate, approval, publication, role, integration, and billing transitions logged; immutable for one year; export within 24 hours; correlation IDs for every action.
- Traces to: BREQ-05; BO-5; FR-21; BR-01
- Source: Q-17
- Verification: audit coverage test, log inspection
