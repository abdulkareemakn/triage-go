# Triage

Triage turns a raw work signal (a meeting note, user feedback, a production error) into a reviewable
ticket candidate, and publishes it to GitHub Issues **only** after a person with the Publisher role
approves it.

This repository is the demo slice of the Triage specification in [`requirements.md`](requirements.md):
AI proposes, a reviewer decides, the Publisher approves, the issue is published. Everything in the
slice is traced in [`TRACEABILITY.md`](TRACEABILITY.md).

```
signal ──► AI extraction ──► schema validation ──► candidate ──► review ──► Publisher approval ──► GitHub issue
                │                    │
                │                    └── invalid output ──► quarantine (no candidate)
                └── confidence < threshold ──► Needs follow-up (approval blocked)
```

## Stack

- Laravel for Go (`go.laravel.com`) with Inertia v3 + React + TypeScript + Tailwind
- Postgres for everything: signals, candidates, issues, quarantines, and an append-only audit log
- Two external seams only: `ai.Extractor` and `github.Client`

## Run it

Requirements: Go, Postgres listening locally, Node with this project's npm scripts (`package-lock.json`).

```sh
cp .env.example .env
laravel key:generate
laravel migrate
laravel db:seed          # creates Riley Reviewer and Pat Publisher
npm install
npm run build            # or: npm run dev and keep Vite running
laravel serve
```

Then open <http://localhost:8000>. Everything runs against Postgres from `.env` (`DATABASE_URL`).

### Environment variables

| Variable | Default | Purpose |
| --- | --- | --- |
| `TRIAGE_TENANT_ID` | `demo` | Workspace every ingested signal is stamped with |
| `TRIAGE_CONFIDENCE_THRESHOLD_PERCENT` | `70` | Below this, a candidate becomes "Needs follow-up" |
| `AI_PROVIDER` | `mock` | `mock` (deterministic heuristics) or `openai` (chat completions) |
| `AI_API_KEY` | – | Required when `AI_PROVIDER=openai` |
| `AI_MODEL` | `gpt-4o-mini` | Model used for extraction |
| `AI_BASE_URL` | `https://api.openai.com/v1` | Any OpenAI-compatible endpoint |
| `GITHUB_MODE` | `mock` | `mock` writes a fake issue URL; `live` calls GitHub |
| `GITHUB_TOKEN` | – | Required when `GITHUB_MODE=live` |
| `GITHUB_REPO` | – | `owner/name`, required when `GITHUB_MODE=live` |

With `AI_PROVIDER=mock` and `GITHUB_MODE=mock` the demo needs no network access and no keys.

## Two-minute demo

1. **Sign in as the Reviewer** on `/login` (Riley Reviewer). The role comes from the seeded account,
   not from the request, so the browser cannot claim to be a Publisher.
2. **Load the "Clear note" fixture.** It lands as a ready candidate. Edit the title, save, and note the
   `edit` row with before/after state in the audit trail at the bottom of the candidate page.
3. **Load the "Vague note" fixture.** Confidence is 55%, so the candidate is **Needs follow-up** and the
   page asks the follow-up question. As the Reviewer, try to approve: the server refuses and the field
   error explains that an answer or a Publisher override is required. Store an answer, and approval is
   unblocked.
4. **Load the "P1 incident" fixture.** As the Reviewer, approval is refused because only a Publisher can
   approve. Switch to **Pat Publisher** in the header.
5. Approve the P1 **without** the confirmation and note: it is refused. Tick the confirmation, write a
   note, approve. Then **Publish to GitHub** — in mock mode you get a fake issue URL. Press publish
   again: still exactly one issue, because `issues.candidate_id` is unique and publishing is guarded.
6. **Load the "Clear note" fixture again and reject it** with a reason, then open `/audit` to show every
   create, edit, follow-up, approve, reject, publish, override, role, and quarantine event with actor,
   timestamp, before/after state, and correlation ID.
7. To see quarantine, paste a note containing `@@malformed@@` on `/signals/create`: the mock provider
   returns invalid output, no candidate is created, and the quarantine appears on the queue page.

## Tests

```sh
go test ./...
```

The feature suite in `tests/feature/triage_test.go` covers the rules that matter:

- publishing without approval is rejected
- a Reviewer cannot approve
- a low-confidence candidate cannot be approved without an answer or override
- a P1 needs a confirmation and a written note
- a publish retry creates exactly one issue
- invalid model output is quarantined and creates no candidate
- every state change writes an audit record

## Where the boundaries are

- `ai/extractCandidate` path: `triage.Ingest` → `services.AI.Extract` → `ai.Parse` validates the draft
  against the candidate schema before anything is stored.
- `triage.publishIssue` is the only function that talks to the tracker, and it always embeds
  `<!-- triage-candidate:<id> -->` in the issue body.
- `triage/audit.go` is the only writer of the `audits` table, and only inserts.

## Known limitations

This is a vertical slice, not the product. Cut on purpose:

- **No bot.** Discord/Telegram approval (UREQ-02, FR-12) is specified only.
- **No Jira.** Only GitHub Issues is implemented; the tracker is behind one client.
- **No duplicate detection.** Related-item search, link/merge/close decisions, and false-merge controls
  (FR-06, BR-03) are not built, so approval does not check a duplicate decision.
- **No metering or billing.** FR-15's "meter the ticket exactly once" and the billing events of FR-21
  are out of scope.
- **One workspace, two roles.** No invites, no Owner/Admin/Viewer, no cross-tenant isolation tests
  (FR-20 reduced).
- **Follow-up is a single question.** No reminders, cancellation, or routing to a source owner (FR-11).
- **Pasted text only.** No file upload, CSV/JSON import, or authenticated API push (FR-01).
- **Audit log is immutable by convention.** No database-level protection, no export (FR-21, NFR-07).
- **No duplicate-signal suppression.** A repeated webhook would be ingested again; content hashes are
  stored, but not enforced as unique.
