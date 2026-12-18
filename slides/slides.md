---
marp: true
theme: default
paginate: true
footer: "Doorstop · requirements management"
title: "Managing Requirements with Doorstop"
author: "Ahmad Ali, Abdul Kareem, Ahmad Faisal"
style: |
  @font-face {
    font-family: "GeistMono";
    src: url("fonts/GeistMono-Regular.ttf") format("truetype");
    font-weight: 400;
  }
  @font-face {
    font-family: "GeistMono";
    src: url("fonts/GeistMono-Medium.ttf") format("truetype");
    font-weight: 500;
  }
  @font-face {
    font-family: "GeistMono";
    src: url("fonts/GeistMono-Bold.ttf") format("truetype");
    font-weight: 700;
  }

  section {
    font-family: "Allo", "Allo Variable", "Segoe UI", Arial, sans-serif;
    font-size: 27px;
    color: #1F2933;
    background: #FFFFFF;
    padding: 52px 68px 62px;
  }
  h1 {
    color: #0F172A;
    font-size: 1.55em;
    margin-bottom: 0.55em;
  }
  h2 {
    color: #334155;
    font-size: 1.05em;
    margin: 0.2em 0 0.4em;
  }
  section code, section pre, section kbd, section samp {
    font-family: "GeistMono", "Geist Mono", ui-monospace, monospace;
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
  table {
    font-size: 0.82em;
    width: 100%;
    border-collapse: collapse;
  }
  th {
    background: #AFCBFF;
    color: #0F172A;
    text-align: left;
  }
  th, td { padding: 8px 12px; border: 1px solid #CBD5E1; }
  td { background: #FFFFFF; }
  blockquote {
    border-left: 4px solid #7C9ED6;
    background: #EEF4FF;
    color: #334155;
    padding: 0.55em 0.9em;
    margin: 0.7em 0;
    font-size: 0.9em;
  }
  section.title, section.thanks {
    background: radial-gradient(circle at 50% 18%, rgba(175,203,255,0.16), transparent 45%), #0F172A;
    color: #E2E8F0;
    justify-content: center;
    text-align: center;
    padding: 72px 96px 64px;
  }
  section.title h1 {
    color: #FFFFFF;
    font-size: 2.25em;
    line-height: 1.08;
    max-width: 1100px;
    margin: 0 auto 0.35em;
  }
  section.title p { margin: 0.25em 0; }
  section.title p:nth-of-type(1) {
    color: #AFCBFF;
    font-size: 0.85em;
    letter-spacing: 0.04em;
  }
  section.title p:nth-of-type(2) { color: #E2E8F0; font-size: 0.72em; }
  section.title strong, section.thanks strong {
    color: #FFFFFF;
    background: transparent;
  }
  section.thanks h1 { color: #FFFFFF; font-size: 2.3em; }
  section.compact { font-size: 24px; }
  section.compact h1 { font-size: 1.5em; }
  section.center { justify-content: center; }
  section.shot {
    justify-content: center;
    text-align: center;
    padding: 42px 54px;
  }
  section.shot h1 { text-align: left; margin-bottom: 0.35em; }
  section.shot img {
    display: block;
    max-height: 520px;
    max-width: 100%;
    object-fit: contain;
    margin: 0 auto;
  }
  section.shot p.caption {
    color: #64748B;
    font-size: 0.68em;
    margin-top: 0.35em;
  }
  section.dark {
    background: #0F172A;
    color: #E2E8F0;
  }
  section.dark h1 { color: #FFFFFF; }
  section.dark strong { color: #0F172A; background: #AFCBFF; }
---

<!-- _class: title -->
<!-- _paginate: false -->
<!-- _footer: "" -->

# Managing Requirements with Doorstop

Software Requirement Engineering

**Course Instructor:** Ms. Maham Saleem

Ahmad Ali · Abdul Kareem · Ahmad Faisal

---

# What is Doorstop?

Doorstop is a lightweight requirements management tool built around files and version control.

- Requirements are stored as **YAML or Markdown files**.
- Documents organise requirements by type.
- Links connect requirements across documents.
- Validation checks the structure and references.
- Generated output makes the requirements easier to browse and review.

> Requirements stay in the repository, alongside the work they describe.

---

# Abbreviations used in this presentation

| Prefix | Meaning |
|---|---|
| **BO** | Business Objective |
| **G** | Goal / Guardrail |
| **BREQ** | Business Requirement |
| **UREQ** | User Requirement |
| **BR** | Business Rule |
| **UC** | Use Case |
| **FR** | Functional Requirement |
| **NFR** | Non-Functional Requirement |
| **TST** | Test |

These prefixes identify the type of requirement. The number that follows identifies the item within its document.

---

# Why use a requirements tool?

Requirements are more useful when they can be maintained and checked as the project changes.

- **Organisation:** keep different requirement types in separate documents.
- **Traceability:** link detailed requirements to the requirements they support.
- **Change control:** identify links that may need review after an edit.
- **Validation:** catch missing references and structural problems.
- **Version control:** review requirement changes through the same Git workflow as code.

Doorstop brings these tasks into a small command-line workflow.

---

# How Doorstop organises requirements

A Doorstop document contains items with a shared prefix.

- Each item has a unique ID, such as `FR-10`.
- Items are stored as individual YAML or Markdown files.
- A document can have a parent document.
- Links connect child items to the parent items they derive from.

In our example, `BO` is the root document. The other documents sit below it.

---

<!-- _class: shot -->
# The document tree

![width: 100%](shots/01-tree.png)

<p class="caption">Nine documents · 30 items · 96 links</p>

---

# Creating the document structure

First, activate the project's virtual environment. Then use the `doorstop` command directly.

```bash
source .venv/bin/activate

doorstop create -s - -d 1 BO reqs/bo
doorstop create -s - -d 2 -p BO FR reqs/fr
```

- `-s -` uses hyphenated IDs, such as `FR-10`.
- `-d` sets the number of digits in an ID.
- `-p BO` sets the parent document.

---

# Adding and editing an item

```bash
doorstop add FR -n 10
doorstop edit FR-10
```

Each item is a file in the document directory. It can be edited through Doorstop or directly in the YAML file.

---

<!-- _class: shot -->
# An item in Doorstop

![width: 100%](shots/02-item.png)

<p class="caption">An item stores its ID, statement, reference, flags and links.</p>

---

# Linking requirements

A child requirement can link to the parent requirement it supports.

```bash
doorstop link FR-10 BREQ-05
```

The child comes first, followed by the parent.

Links make the relationship explicit. They also give Doorstop the information it needs to detect changes that may affect other requirements.

---

<!-- _class: shot -->
# A requirement and its links

![width: 100%](shots/03-links.png)

<p class="caption">The links connect a detailed requirement to its higher-level requirements.</p>

---

# Validation

Run Doorstop from the repository root:

```bash
doorstop
```

Validation checks the requirement documents and their relationships, including:

- Item structure and required fields.
- References to other items and external files.
- Link integrity.
- Review state.

A clean run means the checks passed. It does not, by itself, prove that the requirements are complete or correct.

---

<!-- _class: shot -->
# A clean validation run

![width: 100%](shots/04-validation.png)

---

# Strict child checking

Doorstop can also check whether child documents link back to every item in their parent document.

```bash
doorstop --strict-child-check
```

In our requirement set, this reports **19 warnings**, all associated with four objectives that have no implemented child requirements.

These warnings are useful: they expose gaps that a normal validation run does not report.

---

<!-- _class: shot -->
# Strict child-check output

![width: 100%](shots/05-strict-check.png)

---

# Change control: what happens after an edit?

Doorstop records the content associated with a link.

When a linked item changes:

- The edited item becomes **unreviewed**.
- Links pointing to that item become **suspect**.
- The affected relationships can be reviewed and cleared.

This makes requirement changes visible instead of silently leaving old links in place.

---

<!-- _class: shot -->
# Changing a requirement

![width: 100%](shots/06-change.png)

<p class="caption">A demonstration edit changes the confidence threshold in BR-02 from 0.70 to 0.80.</p>

---

<!-- _class: shot -->
# Suspect links after the change

![width: 100%](shots/07-suspect-links.png)

<p class="caption">Doorstop identifies seven links that may need review.</p>

---

<!-- _class: shot -->
# Reviewing and clearing the links

![width: 100%](shots/08-review-clear.png)

<p class="caption">Review the changed item, then clear the suspect links.</p>

---

# Traceability: from objective to test

A requirement should be traceable beyond the item immediately above it.

| Level | Example |
|---|---|
| Objective | `BO-5`, `G-1` |
| Business requirement | `BREQ-05` |
| Business rule | `BR-01` |
| Functional requirement | `FR-10`, `FR-15` |
| Use case | `UC-02` |
| Verification | Publish without approval is rejected |

The links provide a path through the requirement hierarchy. Tests provide evidence that the specified behaviour has been checked.

---

<!-- _class: shot -->
# The traceability matrix

![width: 100%](shots/09-traceability.png)

---

# Publishing the requirements

Doorstop can generate several output formats.

```bash
doorstop publish all docs/public
```

The published output can be used to browse the documents and follow their links without opening individual YAML files.

Other supported formats include text, Markdown and LaTeX. Doorstop can also export requirement data to YAML, CSV, TSV and XLSX.

---

<!-- _class: shot -->
# The generated HTML

![width: 100%](shots/10-html-overview.png)

<p class="caption">The generated site makes the requirement documents available in a browsable format.</p>

---

<!-- _class: shot -->
# An item in the HTML export

![width: 100%](shots/11-html-item.png)

<p class="caption">An individual item page exposes its text and traceability information.</p>

---

# When validation catches a mistake

Our first validation run reported **18 external-reference errors**.

The cause was an incorrect use of the `ref` field: we had entered a comma-separated list of files, although Doorstop expects one reference per item.

We corrected the field and moved the remaining file list into the item text. The next normal validation run was clean.

This is a useful distinction: Doorstop can validate reference structure, but the requirement author still has to understand what a reference should contain.

---

<!-- _class: shot -->
# The first validation output

![width: 100%](shots/12-first-validation.png)

---

# What Doorstop does not replace

Doorstop helps manage requirements. It does not determine whether a requirement is good.

- It does not assess requirement quality or completeness for us.
- A valid link does not prove that the relationship is meaningful.
- Strict child checking can expose gaps, but the team must decide how to address them.
- Requirements still need review, verification and maintenance.

The tool supports the process. It does not replace engineering judgement.

---

# What we learned

- Keeping requirements in the repository made changes easier to review.
- Links made the impact of a requirement change visible.
- Validation caught a reference-format mistake before it went unnoticed.
- The strict check exposed objectives without supporting child requirements.
- The generated HTML provided a more accessible view of the requirement set.

Doorstop was most useful when we treated its warnings as information to investigate, not simply errors to clear.

---

<!-- _class: thanks -->
<!-- _paginate: false -->
<!-- _footer: "" -->

# Thank you

**Any questions?**
