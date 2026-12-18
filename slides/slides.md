---
marp: true
theme: default
paginate: true
footer: "Triage requirements in Doorstop"
title: Managing Requirements in Doorstop
author: Ahmad Ali, Abdul Kareem, Ahmad Faisal
style: |
  @font-face {
    font-family: "Noto Serif";
    src: url("fonts/NotoSerif-Regular.ttf") format("truetype");
    font-weight: 400;
    font-style: normal;
  }
  @font-face {
    font-family: "Noto Serif";
    src: url("fonts/NotoSerif-Bold.ttf") format("truetype");
    font-weight: 700;
    font-style: normal;
  }
  @font-face {
    font-family: "Noto Serif";
    src: url("fonts/NotoSerif-Italic.ttf") format("truetype");
    font-weight: 400;
    font-style: italic;
  }
  @font-face {
    font-family: "Noto Serif";
    src: url("fonts/NotoSerif-BoldItalic.ttf") format("truetype");
    font-weight: 700;
    font-style: italic;
  }
  section {
    font-family: "Allo", "Allo Variable", "Segoe UI", Arial, sans-serif;
    font-size: 27px;
    color: #1F2933;
    background: #FFFFFF;
    padding: 52px 64px 64px 64px;
  }
  h1 {
    font-family: "Noto Serif", Georgia, serif;
    color: #0F172A;
    font-size: 1.55em;
    margin-bottom: 0.5em;
  }
  strong {
    color: #0F172A;
    background: #AFCBFF;
    padding: 0 3px;
    -webkit-box-decoration-break: clone;
    box-decoration-break: clone;
  }
  em { color: #475569; }
  footer, section::after { color: #64748B; font-size: 16px; }
  table { font-size: 0.82em; width: 100%; border-collapse: collapse; }
  th { background: #AFCBFF; color: #0F172A; text-align: left; }
  th, td { padding: 6px 12px; border: 1px solid #CBD5E1; }
  td { background: #FFFFFF; }
  blockquote {
    border: 2px dashed #94A3B8;
    background: #EEF4FF;
    color: #475569;
    text-align: center;
    padding: 0.6em 1em;
    margin: 0.8em 0;
    font-size: 0.8em;
  }
  blockquote::before, blockquote::after { content: none; }
  section.title {
    background: radial-gradient(circle at 50% 18%, rgba(175,203,255,0.16), transparent 45%), #0F172A;
    color: #E2E8F0;
    justify-content: center;
    text-align: center;
    padding: 72px 96px 64px 96px;
  }
  section.title h1 {
    color: #FFFFFF;
    font-size: 2.2em;
    line-height: 1.08;
    max-width: 1100px;
    margin: 0 auto 0.35em auto;
  }
  section.title p { margin: 0.25em 0; }
  section.title p:first-of-type {
    color: #AFCBFF;
    font-size: 0.82em;
    letter-spacing: 0.04em;
    margin-bottom: 0.9em;
  }
  section.title ul {
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    gap: 14px;
    list-style: none;
    padding: 0;
    margin: 1.15em auto 1.1em auto;
    width: 100%;
    max-width: 900px;
    font-size: 0.74em;
  }
  section.title li {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 3px;
    padding: 13px 12px;
    border-radius: 12px;
    background: rgba(175,203,255,0.08);
  }
  section.title strong { color: #FFFFFF; background: transparent; padding: 0; }
  section.title li strong { font-weight: 600; }
  section.title em {
    color: #AFCBFF;
    display: block;
    font-size: 0.76em;
    font-style: normal;
    letter-spacing: 0.07em;
    margin-left: 0;
  }
  section.title p strong { color: #AFCBFF; }
  section.title p:last-of-type {
    color: #94A3B8;
    font-size: 0.68em;
    letter-spacing: 0.02em;
    margin-top: 0.65em;
  }
  section.thanks { background: #0F172A; color: #E2E8F0; justify-content: center; text-align: center; }
  section.thanks h1 { color: #FFFFFF; font-size: 2.3em; }
  section.thanks strong { color: #0F172A; background: #AFCBFF; padding: 2px 10px; }
  section.big p { font-size: 1.5em; }
  section.compact { font-size: 23px; }
  section.compact h1 { font-size: 1.5em; }
  section.fr10 h1 { font-size: 1.3em; white-space: nowrap; }
---

<!-- _class: title -->
<!-- _paginate: false -->
<!-- _footer: "" -->

# Managing Requirements in Doorstop

Software Requirement Engineering

- **Ahmad Ali**  
  *FA24-BSE-012*
- **Abdul Kareem**  
  *FA24-BSE-123*
- **Ahmad Faisal**  
  *FA24-BSE-126*

**Course Instructor:** Ms. Maham Saleem

COMSATS University Islamabad, Lahore Campus

<!--
Introduce the group and the project: manage a project's requirements in Doorstop and show how the tool helped. Our tool is Doorstop and our project is Triage.

Check before presenting: confirm the group members, course instructor and campus listed here are correct and that the ones listed are presenting.
-->

---

# Triage and its objectives

Triage turns meeting notes, user feedback and Sentry errors into reviewable ticket candidates, then publishes approved ones to GitHub Issues.

**AI proposes. A human approves.**

| Objective | Measure |
|---|---|
| **BO-1** Cycle time | 2.5 business days to a median of at most 4 working hours |
| **BO-4** Triage effort | 6.5 to at most 3.0 engineer-hours per team per week |
| **BO-5** Reviewer trust | 52% to at least 80% of candidates approved with at most one edit |
| **G-1** Guardrail | No ticket is published without explicit human approval |

<!--
Triage turns scattered signals into reviewable ticket candidates. The rule behind everything: the AI proposes, a human approves.

Four things matter for the rest of the talk: cycle time (BO-1), triage effort (BO-4), reviewer trust (BO-5) and the guardrail G-1, which no objective may trade away. The baselines are provisional values from the Assignment 1 discovery sample.

Check before presenting: confirm the four baselines match requirements.md; note they are provisional discovery-sample values.
-->

---

# Setup in Doorstop

- **One repository.** `reqs/` holds 9 Doorstop documents and 30 items as YAML files.
- **Original IDs.** `BO-1`, `G-1`, `BREQ-01`, `FR-10`: exact IDs from `requirements.md` via `doorstop create` and `add`.
- **Links and text.** 96 links follow each item's `Traces to`; every text keeps Statement, Source, Verification and Slice.
- **One reference.** `ref` holds the first implementing file; the full file list stays in the item text under `Implementation:`.

<!--
Doorstop stores each requirement as a YAML item. We created one document per type and kept the original IDs. Links follow the Traces to lines, from the lower-level item to the item it traces to, so there are no cycles. Reverse references stay as text.

Doorstop's ref field accepts one external reference, so the ref is the first implementing file from TRACEABILITY.md and the full list is kept in the item text.

Check before presenting: open reqs/TREE.md and confirm the tree, IDs, link direction and ref decision are as shown.
-->

---

# The repository: 30 items in Doorstop

![bg right:44% fit](shots/04-tree.png)

- 9 documents, 30 items, 96 links
- `BO` is the root; `G`, `BREQ`, `BR`, `UREQ`, `UC`, `FR`, `NFR` and `TST` are children
- One YAML file per item, named with its original ID
- `reqs/TREE.md` records the design and deviations

<!--
This is the actual file tree: nine documents under reqs and thirty item files. The root document is BO, and the eight type documents are direct children. Each item is a single YAML file with header, links, ref and text.

The tree is deliberately flat; reqs/TREE.md explains why and lists the reverse references that stay as text only.

Check before presenting: confirm reqs has 9 documents and 30 item YAML files, and the screenshot still matches.
-->

---

# 30 items, and what the slice built

| BO | G | BREQ | UREQ | BR | UC | FR | NFR | Total |
|:-:|:-:|:-:|:-:|:-:|:-:|:-:|:-:|:-:|
| 4 | 1 | 5 | 2 | 3 | 2 | 10 | 3 | 30 |

| Built in full | Partial | Specified only |
|:-:|:-:|:-:|
| 9 | 10 | 11 |

The 11 specified-only items are `BO-1`, `BO-2`, `BO-4`, `BO-5`, `BREQ-02`, `BREQ-03`, `UREQ-02`, `BR-03`, `FR-06`, `FR-11` and `NFR-01`.

<!--
All thirty imported items by type: four objectives, one guardrail, five business requirements, two user requirements, three business rules, two use cases, ten functional requirements and three non-functional requirements.

The scope split comes from TRACEABILITY.md: nine built in full, ten partial with each cut-back listed, and eleven specified only. Writing a requirement down is not the same as building it.

Check before presenting: confirm the counts and Slice values in requirements.md and TRACEABILITY.md.
-->

---

<!-- _class: compact fr10 -->

# One requirement in depth: FR-10

![bg right:46% fit](shots/06-fr10.png)

*The system shall allow a Publisher to approve and a Reviewer to reject a candidate; rejection shall require a reason, and approval shall re-check role, follow-up state, duplicate decision, and, for a P1, require a confirmation and a written note.*

| | |
|---|---|
| **Traces to** | BREQ-05, G-1; UC-02, UC-03; BR-01, BR-02, BR-03 |
| **Source** | Q-16; D-01 |
| **Verification** | Role matrix test; rejection requires a reason; P1 note required |

<!--
FR-10 is the heart of the safety story. Only a Publisher can approve; a Reviewer can reject but must give a reason; approval re-checks the follow-up state; and a P1 needs a confirmation and a written note.

Why: a wrong ticket costs more than a delayed one, and a P1 is where a wrong publish does the most harm (interview Q-16). The built slice does not check duplicates; TRACEABILITY.md lists that cut-back honestly.

Check before presenting: confirm the FR-10 statement matches requirements.md word for word and the screenshot shows the item's links and text.
-->

---

# Traceability: from objective to test

| Objective | Business req. | Rule | Requirements | Use case | Test |
|---|---|---|---|---|---|
| **BO-5, G-1** | BREQ-05 | BR-01 | FR-10, FR-15 | UC-02 | Publish without approval is rejected; a P1 without a note is rejected |
| **BO-5** | BREQ-01 | BR-02 | FR-05 | UC-01 | A low-confidence candidate cannot be approved without an answer or an override reason |
| **BO-1** | BREQ-01 | None | FR-01, FR-03, FR-04 | UC-01 | Malformed model output is quarantined and creates no candidate |

*Links are stored from child to parent. BREQ to BO links are our own derived mapping; the table is built from the Traces to blocks and TRACEABILITY.md.*

`doorstop publish all docs/public` also exports item pages and the traceability matrix.

<!--
Read one row left to right: objective, business requirement, rule, functional requirements, use case, and the test that verifies it.

Be upfront that the BREQ-to-BO links are our own mapping; the SRS states them explicitly only in the non-functional traceability table. Doorstop follows the tree for its generated matrix, so with our flat tree the published matrix shows the BO chains; this table and the item pages show the full graph.

Check before presenting: open docs/public/index.html and docs/public/traceability.html; confirm the published files match the current tree.
-->

---

# Validation: clean, with honest strict gaps

| `doorstop` | `doorstop --strict-child-check` |
|---|---|
| ![h:300](shots/08-validate.png) | ![h:300](shots/08-strict.png) |

- **Normal validation is clean:** statements, links and references pass.
- **Strict child check reports 19 warnings**, all on `BO-1`, `BO-2`, `BO-4` and `BO-5`.
- Those four are **Slice: No**: no child document links to objectives nobody built or tested.

<!--
Normal validation checks items, links and references and is clean. The strict child check requires every child document to link every item in a parent document. It reports nineteen warnings, all on the four BO items marked Slice: No.

We did not hide the gaps: the warnings are the visible cost of specified-only objectives. The flat tree keeps the normal validation clean; reqs/TREE.md explains the tree choice.

Check before presenting: rerun both commands and confirm there are no new warnings beyond those four objectives.
-->

---

# A change and its impact: BR-02

**0.70 to 0.80** confidence threshold, a demonstration change.

| Change | Suspect links | Review, then clear |
|---|---|---|
| ![h:130](shots/09-diff.png) | ![h:200](shots/09-suspect.png) | ![h:190](shots/09-cleared.png) |

- `doorstop` reports **7 suspect links** and `BR-02` unreviewed: `FR-04`, `FR-05`, `FR-10`, `FR-11`, `UC-01`, `UC-02`, `TST-03`.
- `doorstop review BR-02` then `doorstop clear all` clears them; the demo branch is discarded, so the docs branch stays at `0.70`.

<!--
This is a demonstration change made on a throwaway demo branch: the confidence threshold in BR-02 goes from 0.70 to 0.80. Say clearly that it is a demonstration.

Doorstop marks every incoming link suspect and the edited item unreviewed. We review BR-02, then clear the suspect links, and validation is clean again. We discarded the branch, so the delivered requirements still say 0.70.

Check before presenting: confirm there is no demo/br-02-change branch and reqs/br/BR-02.yml still says default 0.70.
-->

---

# Live demo: three notes, one rule

| Note | Result | Why |
|---|---|---|
| **Clear** | Ready | An unambiguous bug with an owner. A Publisher can approve and publish. |
| **Vague** | Needs follow-up | Confidence is 55%. Approval is blocked until a question is answered or a Publisher records an override reason. |
| **Incident** | P1: confirmation and note | A production outage. Approval needs a confirmation and a written note. A Reviewer is refused. |

**A Reviewer cannot approve. Publishing twice creates one issue.**

> Add screenshot: candidate screens for the Clear, Vague and Incident notes (browser)

<!--
Demo order: clear, vague, incident.

1. Clear note: a ready candidate; approve as Publisher; show the issue and the audit entry.
2. Vague note: 55% confidence, status Needs follow-up, approval blocked.
3. Incident note: P1 needs a confirmation and a written note; switch to the Reviewer and show the refusal.
4. Publish twice and show that only one issue exists.

Mock mode needs no keys. Run the whole demo once from a clean clone beforehand. Role switching is a demo shortcut; the server enforces the permissions.

Check before presenting: start the app, run the three-note demo, and replace the browser placeholder with real screenshots.
-->

---

<!-- _class: compact -->

# From requirement to code to test

| Commits carry requirement IDs | Tests pass |
|---|---|
| ![h:140](shots/11-gitlog.png) | ![h:280](shots/11-tests.png) |

- Eight PRs merged (#9 to #16); every commit starts with its requirement ID, and `TRACEABILITY.md` maps requirements to files and tests.
- `go test ./...` passes: **12 feature tests** pass, 10 mapped in `TRACEABILITY.md` plus 2 app tests.
- `doorstop publish all docs/public` writes the browsable HTML.

<!--
Every commit starts with the requirement ID it implements, and each merged pull request closes one implementation issue. Twelve feature tests pass: the ten mapped in TRACEABILITY.md plus two app tests. The published HTML lives under docs/public.

Framing for Doorstop versus GitHub: Doorstop holds the requirements (what and why). GitHub issues #1 to #8 are the implementation work items (how), closed by the PRs. They are deliberately not mirrored one to one; the requirement ID in commits and titles is the link.

Check before presenting: rerun go test ./... with Postgres running and confirm all 12 feature tests pass; open the published HTML.
-->

---

<!-- _class: compact -->

# The first validation run failed

![bg right:48% fit](shots/12-first-run.png)

- First run: **18 errors**, all `external reference not found`.
- Cause: comma-separated file lists in Doorstop's single `ref` field.
- Fix: `ref` is the first implementing file's basename; the full list moved to the item text.
- Rerun: normal validation clean. Raw first-run output is kept in `docs/doorstop/first-run.txt`.

<!--
The first Doorstop validation run failed with eighteen external-reference errors. The cause was our mistake: Doorstop's ref field takes one reference, and we had pasted the whole comma-separated file list from TRACEABILITY.md into it.

We fixed it by keeping one file basename in ref and moving the full implementing-file list into the item text. The first run's raw output is saved unchanged for the record.

Check before presenting: open docs/doorstop/first-run.txt and confirm it has the 18 errors; tell the story honestly without hiding the mistake.
-->

---

<!-- _class: compact -->

# Limits and lessons

**Limits**

- The customer interview was role-played; the slice is partial: no bot, Jira, duplicate detection or billing; one workspace, two roles, pasted text only, no audit export
- The demo stack differs from the MERN constraint; role switching is a demo shortcut, permissions are enforced on the server
- Doorstop 3.2 accepts one reference per item and has no native quality scoring; strict child checks leave warnings on the four Slice: No objectives

**Lessons**

- **How Doorstop helped:** links made impact visible: editing BR-02 surfaced seven suspect links immediately, and `review` then `clear` recorded the acceptance.
- **What we would change:** keep one reference per item from the start, and add hierarchy only when every parent item is covered by its children.

<!--
Be upfront about the limits. The interview was role-played, which the specification records. The slice is deliberately partial, with every cut-back listed in TRACEABILITY.md. Role switching is a demo shortcut with server-side permission checks.

Doorstop is a requirements tool, not a project tracker: it links items, checks traces and publishes HTML, but it has no quality scoring and its strict child check exposes missing links. We chose a flat tree so normal validation stays useful; the four Slice: No objectives remain honest strict-check warnings.

Check before presenting: confirm every claim on this slide and decide whether to deliver the two lesson sentences in your own words.
-->

---

<!-- _class: thanks -->
<!-- _paginate: false -->
<!-- _footer: "" -->

# Thank you

**Any questions?**

<!--
Thank the audience and invite questions. Point back to the repository, the published Doorstop HTML and the PR for follow-up.

Check before presenting: confirm who will take questions and whether the published HTML or demo links should be shared.
-->

