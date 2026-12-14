# Traceability

Every requirement in [`requirements.md`](requirements.md) marked **Yes** or **Partial** is listed here
with the code that implements it and the test that proves it. Requirements marked **No** are not
implemented — that is deliberate, and they are listed at the end so the gap is visible rather than
implied.

Test names refer to `tests/feature/triage_test.go` unless stated otherwise.

## Guardrail and business requirements

| ID | Slice | Implementation | Evidence |
| --- | --- | --- | --- |
| **G-1** No publication without explicit human approval | Yes | `triage/publish.go` refuses anything not in `approved`; `models.Candidate.Status` gates the transition; `issues.candidate_id` is unique | `TestPublishWithoutApprovalIsRejected`, `TestReviewerCannotApprove` |
| **BREQ-01** Signals become reviewable, tracked work | Yes | `triage/ingest.go`, `handlers/signals/signals.go`, `fixtures/*.md`, `resources/js/pages/Candidates/*` | `TestFixturesLandInTheExpectedReviewState`, `TestIngestNormalisesTheSignalRecord`; manual demo for the full signal → issue path |
| **BREQ-04** Publish into the existing tracker | Partial (GitHub only) | `github/github.go`, `triage/publish.go`, `models/issue.go`, `database/migrations/0001_01_01_000006_create_issues_table.go` | `TestPublishRetryCreatesExactlyOneIssue` |
| **BREQ-05** Human approval boundary and audit record | Yes | `triage/review.go`, `triage/audit.go`, `resources/js/pages/Candidates/Show.tsx`, `resources/js/pages/Audits/Index.tsx` | `TestPublishWithoutApprovalIsRejected`, `TestEveryStateChangeWritesAnAuditRecord` |

## User requirements

| ID | Slice | Implementation | Evidence |
| --- | --- | --- | --- |
| **UREQ-01** Decide in one place, under three minutes | Partial (single candidate view) | `handlers/candidates/candidates.go` (`Show`), `resources/js/pages/Candidates/Show.tsx` — evidence, confidence, threshold, follow-up state, decision actions, and audit trail on one page | Manual demo; no usability or review-time measurement |

## Business rules

| ID | Slice | Implementation | Evidence |
| --- | --- | --- | --- |
| **BR-01** Publication needs Publisher approval; P1 needs confirmation and a note | Yes | `triage/review.go` (`Approve`), `triage/publish.go`, `handlers/candidates/review.go`, `resources/js/pages/Candidates/Show.tsx` | `TestReviewerCannotApprove`, `TestP1ApprovalRequiresConfirmationAndAWrittenNote`, `TestPublishWithoutApprovalIsRejected` |
| **BR-02** Low confidence or a missing field requires follow-up | Yes | `triage/ingest.go` (threshold from `TRIAGE_CONFIDENCE_THRESHOLD_PERCENT`), `triage/review.go` (`Answer`, `Override`, `Approve`), `models/candidate.go` | `TestLowConfidenceNeedsAnAnswerOrOverrideBeforeApproval` |

## Use cases

| ID | Slice | Implementation | Evidence |
| --- | --- | --- | --- |
| **UC-01** Ingest a signal and create a candidate | Partial (pasted note only) | `handlers/signals/signals.go`, `triage/ingest.go`, `ai/ai.go`, `fixtures/` | `TestFixturesLandInTheExpectedReviewState`, `TestInvalidModelOutputIsQuarantinedWithNoCandidate` |
| **UC-02** Review and publish from the web application | Partial (no queue filters, no duplicate handling) | `handlers/candidates/{candidates,review,publish}.go`, `triage/{review,publish}.go`, `resources/js/pages/Candidates/*` | `TestPublishRetryCreatesExactlyOneIssue`, `TestEveryStateChangeWritesAnAuditRecord` |

## Functional requirements

| ID | Slice | Implementation | Evidence |
| --- | --- | --- | --- |
| **FR-01** Accept meeting notes and feedback inputs | Partial (pasted text only) | `handlers/signals/signals.go` stores `content`, `source_type`, `provenance`; workspace comes from `TRIAGE_TENANT_ID` | `TestIngestNormalisesTheSignalRecord` |
| **FR-03** Normalise into a common signal record | Yes | `models/signal.go`, `triage/ingest.go` (SHA-256 content hash, tenant, source, provenance, received time), migration `0001_01_01_000004_create_signals_table.go` | `TestIngestNormalisesTheSignalRecord` |
| **FR-04** AI extraction with schema validation and quarantine | Yes | `ai/ai.go` (`Client.Extract`, `Parse`), `triage/ingest.go`, `models/quarantine.go`, migration `0001_01_01_000007_create_audits_and_quarantines_tables.go` | `TestInvalidModelOutputIsQuarantinedWithNoCandidate` |
| **FR-05** Low confidence marks "Needs follow-up" and stores the answer as evidence | Yes | `triage/ingest.go` (question created below threshold), `triage/review.go` (`Answer` appends the answer to `evidence`) | `TestLowConfidenceNeedsAnAnswerOrOverrideBeforeApproval`, `TestFixturesLandInTheExpectedReviewState` |
| **FR-10** Approve requires Publisher; reject requires a reason; P1 needs confirmation and note | Yes | `triage/review.go` (`Approve`, `Reject`, `Override`), `handlers/candidates/review.go` returns field-level errors via `web.Invalid` | `TestReviewerCannotApprove`, `TestP1ApprovalRequiresConfirmationAndAWrittenNote`, `TestLowConfidenceNeedsAnAnswerOrOverrideBeforeApproval` |
| **FR-15** Idempotent publish | Partial (GitHub only; no metering) | `triage/publish.go` (row lock + existing-issue reuse + unique `candidate_id`), `github/github.go`, `models/issue.go` | `TestPublishRetryCreatesExactlyOneIssue` |
| **FR-20** Roles and workspace-scoped permissions | Partial (two roles, one workspace) | `models/user.go` (`role`), migration `0001_01_01_000003_add_role_to_users_table.go`, `database/seeders/seeders.go`, `handlers/roles/roles.go`, `bootstrap/app.go` (shared `auth` props) | `TestReviewerCannotApprove`, `TestRoleSwitcherLogsInTheSeededRole` |
| **FR-21** Audit log of every state transition | Partial (append-only; no export) | `triage/audit.go`, `models/audit.go`, migration `0001_01_01_000007_create_audits_and_quarantines_tables.go`, `handlers/audits/audits.go`, `resources/js/pages/Audits/Index.tsx` | `TestEveryStateChangeWritesAnAuditRecord` |

## Non-functional requirements

| ID | Slice | Implementation | Evidence |
| --- | --- | --- | --- |
| **NFR-05** Reliability and data integrity | Partial (idempotent publication only) | `triage/publish.go`, unique index in migration `0001_01_01_000006_create_issues_table.go` | `TestPublishRetryCreatesExactlyOneIssue` |
| **NFR-07** Auditability | Partial (logging and correlation IDs; no export) | `triage/audit.go` writes `correlation_id`, actor, timestamp, and before/after state for every action; `Audits/Index.tsx` shows it | `TestEveryStateChangeWritesAnAuditRecord` |

## Honest partials and deviations

- **Two roles, not five.** `FR-20` asks for Owner, Admin, Publisher, Reviewer, Viewer, workspace
  invites, multi-workspace membership, and cross-tenant isolation. The slice ships the two roles the
  approval rules need, a single tenant from `TRIAGE_TENANT_ID`, and no invite flow. There is no
  last-Owner protection because there is no Owner.
- **Role switching is a demo affordance.** The seeded Reviewer/Publisher accounts are real users and
  the server reads the role from `users.role`, so a request cannot claim a role. But switching is a
  session login without a password — acceptable for a demo, not an authentication story.
- **No duplicate decision on approval.** `FR-10`'s approval re-check includes "duplicate decision", and
  `BR-03`/`FR-06` are specified only. Approval therefore checks role, follow-up state, and the P1 note,
  but not duplicates.
- **Follow-up is one question, not a lifecycle.** `FR-05` is implemented (ask, store the answer as
  evidence, block approval). `FR-11` (remind, cancel, route to the source owner) is not.
- **Publishing is idempotent, not exactly-once across processes.** The lock plus unique index prevents
  duplicate rows in this application. A provider call that succeeds while the transaction rolls back
  would still leave an orphan issue; `FR-15`'s metering is not implemented, so nothing bills twice.
- **Audit immutability is by convention.** No database grants or triggers stop an `UPDATE`; the
  application exposes no update or delete path, and the view is read-only. `FR-21`'s export and
  one-year retention are not implemented.
- **AI extraction is validated, not evaluated.** `FR-04` validates the schema and quarantines bad
  output. There is no golden set, so extraction quality is not measured (`UC-01` verification).
- **Input surface is pasted text.** No upload, CSV/JSON import, or authenticated API push (`FR-01`), so
  the "unsupported file" and "duplicate webhook" exceptions of `UC-01` do not arise. Content hashes are
  stored but not unique, so the same note can be ingested twice.
- **Queue is unfiltered.** `UC-02`'s queue filters and duplicate handling are absent; the index shows the
  50 newest candidates and the 10 newest quarantines.

## Not in the slice (Slice: No)

`BO-1`, `BO-2`, `BO-4`, `BO-5`, `BREQ-02`, `BREQ-03`, `UREQ-02`, `BR-03`, `FR-06`, `FR-11`, `NFR-01`.
