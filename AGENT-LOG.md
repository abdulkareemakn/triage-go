# Agent log

## Phase 1 — Read

- Working branch: `docs/doorstop`. The prompt's `docs/requirements.md` and `docs/slides.md` did not exist; the files are at the repository root (`requirements.md`, `slides.md`). `slides.md` is an untracked old Kaneo deck; left untouched.
- Read `requirements.md`, `README.md`, `TRACEABILITY.md`, `tests/feature/*.go`, `tests/tests.go`, and the old `slides.md`.
- Checked `doorstop --help`, `create --help`, `add --help`, `link --help`, `clear --help`, `review --help`, `publish --help`. Fetched Doorstop's CLI docs (`validation.md`, `publishing.md`, `interchange.md`, `creation.md`) from the project's `develop` docs because the readthedocs `/validation/` style URLs returned 404.
- Installed Doorstop 3.2 in `.venv-doorstop` with `uv`.

## Phase 2 — Doorstop tree

- Created the documents under `reqs/` with `doorstop create -s - -d ...`; details and rationale in `reqs/TREE.md`.
- Deviation from the recommended layering: all requirement documents are direct children of `BO`, with `TST` also a child of `BO`. Reason: normal `doorstop` warns for untested children when `TST` is under `FR`, and `--strict-child-check` on a branched tree reports structural gaps plus a Doorstop 3.2 nested-tree lookup bug (`_get_prefix_of_children` returns root children for nested documents). Flattening leaves only Slice: No `BO` items as strict-check gaps.
- Original IDs retained exactly (`BO-1`, `BREQ-01`, `FR-10`, etc.) using `-s -`, per-document digit counts, and `add -n`.

## Phase 3 — Import and link

- Imported all 30 items with `doorstop add -q -n ...` and edited YAML (`header`, `text`, `ref`). Statements were checked programmatically against `requirements.md`: all 30 match verbatim.
- Each item's text keeps Statement, Traces to, Rationale (where present), Source, Verification, and Label/Priority/Slice. Slice Yes/Partial items also keep the full implementing file list from `TRACEABILITY.md` under `Implementation:`.
- Created 96 links from the `Traces to` lines plus TST links, omitting reverse references that would create Doorstop cycles (listed in `reqs/TREE.md`).
- Mistake found in `ref`: first attempt put comma-separated file lists in `ref`; Doorstop rejects this in validation. Fixed by setting `ref` to the basename of the first implementing file (Doorstop's single-reference rule) and moving the full file list into item text. Original erroneous run is preserved in `docs/doorstop/first-run.txt`.

## Phase 4 — Validate

- First run (`docs/doorstop/first-run.txt`) failed with 18 `external reference not found` errors from the comma-separated `ref` values.
- After the ref fix, validation reported unreviewed changes and suspect links (`docs/doorstop/after-ref-fix.txt`); fixed with `doorstop review all` and `doorstop clear all`. `docs/doorstop/validate.txt` is clean (exit 0, no warnings).
- `doorstop --strict-child-check` (`docs/doorstop/strict.txt`) reports 19 warnings, all on `BO-1`, `BO-2`, `BO-4`, `BO-5` (missing links from various child documents). All four are marked **Slice: No**; left as the honest specified-not-built gaps per the tree design.
- Noted Doorstop 3.2 issues: `ref` cannot hold multiple files; nested-tree strict check has a `_get_prefix_of_children` lookup bug (avoided by the flat tree in `reqs/TREE.md`).

## Phase 5 — BR-02 change demo

- Created throwaway branch `demo/br-02-change` from `docs/doorstop`.
- Changed `reqs/br/BR-02.yml` threshold text from `0.70` to `0.80` (business rule BR-02, not BREQ-02).
- `git diff` saved in `docs/doorstop/br02/diff.txt`; `doorstop` output saved in `docs/doorstop/br02/suspect.txt` showed 7 suspect links: FR-04, FR-05, FR-10, FR-11, TST-03, UC-01, UC-02; plus BR-02 unreviewed changes.
- Ran `doorstop review BR-02` (`review.txt`), then `doorstop clear all` (`clear.txt`), then clean `doorstop` (`cleared.txt`).
- Captured 09-diff.png, 09-suspect.png, 09-cleared.png with Boron (tokyo-night theme, slate backdrop, 110 columns).
- Discarded the branch (`git checkout docs/doorstop`, `git branch -D demo/br-02-change`, hard reset of Doorstop stamp changes on the docs branch). Verified `reqs/br/BR-02.yml` on `docs/doorstop` still says `default 0.70` and `doorstop` is clean.

## Phase 6 — Publish

- Ran `doorstop publish all docs/public` (output in `docs/doorstop/publish.txt`). Published HTML is at `docs/public/index.html`, with `docs/public/documents/*.html`, `docs/public/traceability.html` and `docs/public/traceability.csv`.
- Note: with the flat `BO`-root document tree, Doorstop's tree-following traceability matrix lists the `BO` column chains only; the full traceability view is the link graph in the item pages and the table on slide 7.
