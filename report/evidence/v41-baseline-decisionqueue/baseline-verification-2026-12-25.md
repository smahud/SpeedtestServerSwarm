# Baseline verification — V41 (2026-12-25, ~01:15 WIB)

## Baseline

- `main` HEAD = `2db7ed4acc63a44da1f2dfeadd590d5f43fafa4b` (V40's final
  context-docs commit, 2026-12-24T17:14:54Z) — verified via a fresh commit
  listing through the authenticated GitHub channel.
- Open pull requests (state=open): NONE.
- `VERSION` at HEAD: `1.6.0-beta.2` (unchanged; no RC cut).

## CI verification (fresh, via the public Actions API)

- **run #877 — head `2db7ed4` — ci — push — SUCCESS** (run ID 51632399328,
  completed). This is the successor verification of V40's FINAL pushed SHA,
  which the V40 session could not record for its own last push (its commit
  message records runs for `61c95a9` and `5529168` only). The green chain
  on main is confirmed continuous.
- **run #876 — head `5529168` — ci — push — SUCCESS** (run ID 51630543407) —
  re-verified fresh this session; matches the V40 commit-message record.
- `61c95a9`: run 51628446024 SUCCESS per the V40 commit-message record
  (not re-listed by the API channel this session — see the truncation note).
- **Truncation honesty note:** the API listing channel used from this
  execution environment returns only the first ~2 run entries of each page
  (response truncation at the fetch proxy). The intermediate Dec-24 SHAs
  (`1a47a7da`, `e6dfdb13`, `1fd14410`, `79f84d5c`, `c4d17cd0`, `e868b1c4`,
  `6bd866aa`, `247f4f3d`, `4180b961`, `1c7f1c71`) therefore rest on the
  per-session CI-verification claims recorded in the V38/V39/V40 registers
  ("CI pada SHA push diverifikasi pasca-push"). The chain-integrity-critical
  SHA (final HEAD) is verified directly above. A subsequent session with a
  non-truncating API channel can list runs #865–#875 to close this fully.

## V40 artifact existence audit (at HEAD `2db7ed4`)

All claimed V40 deliverables exist:

- `docs/operations/production-beta-achievability-map.md` (14,432 B)
- `docs/research/official-client-dialpath-x1-and-emission-closure.md`
- `report/2026-12-25-v40-dialpath-emission-executed.md`
- `report/REQUIREMENT_TRACEABILITY_V40.md` (V40-01..16)
- `report/evidence/v40-dialpath-emission/` — 11 files incl.
  `emission-catalog.json` (12,027 B), `SHA256SUMS`, `passive-probes-2026-12-25.md`,
  `live-config-2026-12-25.json`, `lab-tools/` (4 tools)
- `docs/context/START_HERE.md` entry 3m present;
  `docs/context/CURRENT_STATE.md` carries the V40 checkpoint (file size
  104,153 B at HEAD, per the directory listing).

## Tooling observation (not a repo defect)

GitHub code search returns ZERO indexed hits for this repository from this
session's channel (e.g. `repo:smahud/SpeedtestServerSwarm
filename:START_HERE.md START_HERE` = 0 results although the file exists and
is readable). Treated as a search-index/channel artifact; all file existence
checks above were therefore performed via direct content fetches.
