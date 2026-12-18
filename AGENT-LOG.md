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
