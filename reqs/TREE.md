# Doorstop document tree

Doorstop 3.2 (`uv venv .venv-doorstop && uv pip install doorstop`). All documents
live under `reqs/`. The source of truth remains `requirements.md`; statements are
copied verbatim into the item `text` fields.

## Tree

```text
BO (root: BO-1, BO-2, BO-4, BO-5)
├── G     (G-1)
├── BREQ  (BREQ-01 .. BREQ-05)
├── BR    (BR-01 .. BR-03)
├── UREQ  (UREQ-01, UREQ-02)
├── UC    (UC-01, UC-02)
├── FR    (FR-01, FR-03, FR-04, FR-05, FR-06, FR-10, FR-11, FR-15, FR-20, FR-21)
├── NFR   (NFR-01, NFR-05, NFR-07)
└── TST   (TST-01 .. TST-10: the real tests named in TRACEABILITY.md)
```

All eight non-root documents are direct children of `BO`. This is deliberately
flatter than the suggested `BO -> BREQ -> {BR, UREQ, FR, NFR} -> TST` layout:

- `doorstop` (normal validation) rejects an item in a document with child
  documents that has no child link from any child document. With `TST` under
  `FR`, the two untested FR items (`FR-06`, `FR-11`, both **Slice: No**) produce
  warnings even though leaving them unlinked is required.
- `doorstop --strict-child-check` requires every direct child document of a
  document to link every item of that document. A branched requirement tree
  therefore reports structural gaps on Slice Yes/Partial items (for example
  `UREQ` does not link every `BREQ` item), and Doorstop 3.2's
  `Tree._get_prefix_of_children` returns the root's children for documents
  nested more than one level below the root, producing spurious "no links from
  document" warnings.
- Keeping every document a child of `BO` makes normal validation clean while
  `TST` still links across the tree. The only strict-check gaps are then `BO-1`,
  `BO-2`, `BO-4`, `BO-5`, all marked **Slice: No** in `requirements.md`.

## IDs

Doorstop `create -s -` and per-document `-d DIGITS` plus `add -n` preserve the
original IDs exactly:

- 1 digit: `BO` (`BO-1`), `G` (`G-1`)
- 2 digits: `BREQ` (`BREQ-01`), `BR` (`BR-01`), `UREQ` (`UREQ-01`), `UC`
  (`UC-01`), `FR` (`FR-01`, `FR-10`), `NFR` (`NFR-01`), `TST` (`TST-01`)

## Links

Links follow the direction of the source `Traces to` line: a lower item links to
the imported item it traces to. Where a line also names items in the reverse
("enforced by", "guardrail on", "supported by") direction, those would create a
cycle and Doorstop rejects cycles. Those reverse references stay verbatim in the
item text; links point from the enforcing/derived item back to the referenced
item. Imported reverse references not linked (all represented in the other
direction):

| Item | Reverse references left as text only (linked from the other side) |
|---|---|
| G-1 | BR-01, FR-10 |
| BREQ-01 | FR-01, FR-04, FR-05 |
| BREQ-02 | NFR-01 |
| BREQ-03 | BR-03, FR-06 |
| BREQ-04 | FR-15 |
| BREQ-05 | BR-01, FR-21, NFR-07 |
| BR-01 | FR-10, FR-15, NFR-07, UC-02 |
| BR-02 | FR-05, FR-10, FR-11, UC-01, UC-02 |
| BR-03 | FR-06, UC-01, UC-02 |
| UC-01 | FR-01, FR-03, FR-04, FR-05, FR-06 |
| UC-02 | FR-10, FR-11, FR-15 |
| NFR-07 | FR-21 |

`NFR-07` links to `BR-01`, `BO-5` and `BREQ-05`; `FR-21` links to `NFR-07`.
IDs referenced by `Traces to` but not listed in `requirements.md` (for example
`BP-1`, `ES-01`, `FR-02`, `NFR-03`) are intentionally not imported and not
linked; they remain in the text.

## References and tests

- Doorstop 3.2's `ref` field is a single external reference validated by
  `reference_finder` (basename match or text search); a comma-separated list of
  files fails validation with `external reference not found`. `ref` therefore
  holds the basename of the first implementing file from `TRACEABILITY.md`
  (for example `review.go`), and the full implementing-file list from that
  table is also kept verbatim in `text` under `Implementation:`. `ref` is empty
  for the 11 **Slice: No** items; those items also have no `Implementation:`
  line.
- `TST-01` .. `TST-10` correspond to the ten real tests named in
  `TRACEABILITY.md`. Each test item links to the requirements that table credits
  it with verifying. Untested requirements (`UREQ-01` is manual-demo only, and
  the 11 Slice: No items) have no TST link.
- Every item keeps its Statement, `Traces to`, `Rationale` (where present),
  `Source`, `Verification`, and `Label | Priority | Slice` note in `text`.
