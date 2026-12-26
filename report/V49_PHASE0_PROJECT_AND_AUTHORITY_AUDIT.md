# V49 Phase 0 — Project and Authority Audit

**Document ID:** SSC-V49-PHASE0 · **Date:** 2026-12-27 · **Session baseline:** `main` `df4aa41` (V47-cont/V48 final closing; CI #51793887807 + #51795940461 SUCCESS) · **Operator mandate:** Master Prompt V49 ("Evidence first. Reverse engineering first. Architecture compliance always. No fabricated success. No weakening of frozen requirements.")

## A. Verified checkpoint state (before this session's changes)

Confirmed against the live repository, not assumed:

- **V48 is the latest integrated checkpoint** (commit `9a7d0fd`, then final CI-evidence closing `df4aa41`). No commits after V48 exist on `main`; the only branch is `main`; tags stop at `v1.6.0-beta.6`.
- **Deployed release:** `v1.6.0-beta.6` (RC ceremony executed in full in the V47-continuation session; signed fleet deployment 3/3; first fully-attributed production row banked — V47-Q1/Q2 resolved, Q3/Q4 confirmed no-action).
- **Honest gate state at baseline:** G1/G2/G4/G5 PASS · **G3 FAIL** · G6 NOT_VERIFIED · **BETA_READY = NO**.
- **Distribution-C verdict at baseline:** TECHNICAL NO-GO for the pinned client set (official CLI 1.2.0.84 / 1.3.0.102, Linux) under the frozen constraints; the 8-link closure chain independently audited in V48 and HOLDS.

## B. Document inventory (authoritative map)

Frozen / locked (DO NOT EDIT without operator authorization):

| Path | Authority | Status |
|---|---|---|
| `docs/architecture/ARCHITECTURE_CONSTITUTION.md` | Locked constitution v1.2 | Current-binding |
| `CONTRACT.md` | Binding implementation contract (§0.6/§0.7 distribution targets; §0.1 official-clients-only) | Current-binding |
| `docs/context/OPERATOR_DECISION_BASELINE_2026-12-10.md` + addenda (2026-12-13, 2026-12-14, 2026-12-18 NETWORK-ENTROPY, 2026-12-19, 2026-12-25 V44-LOCATOR, 2026-12-25 V45-COMPLETION) | Operator decisions | Historical-record + binding where current |
| `TERMS_OF_SERVICE.md` + `docs/policy/*` | ToS lock + sha256 | Locked |
| `docs/v47/V47_REQUIREMENT_TRACEABILITY.md`, `report/REQUIREMENT_TRACEABILITY_V48.md` | Per-session traceability registers | Historical-record (append-only series) |
| `internal/sessioneval/gate.go` (G1–G6 floors: min 2 hosts/direction, min 1,000,000 bytes/host, combinations 01/12/02/012) | Acceptance evaluator | Frozen logic — untouched this session |

Current-state / continuity (updated this session per mandate):

- `docs/context/CURRENT_STATE.md` (V49 checkpoint prepended), `docs/context/START_HERE.md` (entry 3v), `report/REQUIREMENT_TRACEABILITY_V49.md` (new), this report series.

Historical (evidence only, never re-edited): all `docs/context/MASTER_PROMPT_*`, `report/2026-11-*`, `report/REQUIREMENT_TRACEABILITY_V1..V48.md`, V33–V37 reports, `docs/research/*` (official-client behavior corpus), `report/evidence/*`.

Read-only reference repositories (audited, not modified):

- `smahud/SpeedtestServer` — pinned official OoklaServer binaries (incl. linux-x86_64 2.11.5.2 `f19e5ed2…`), reverse-engineering batches, `speedtest-cli_official/` (1.2.0.84 tarballs; verified this session: the x86_64 tarball sha256 == pin `5690596c…`).
- `smahud/uaeg` — the agent-execution gateway deployed on all three VPS (MCP endpoints; version 1.1.3 observed live).
- `morluto/rea` — third-party reverse-engineering agent toolkit (TypeScript; Frida verification configs) — consulted as reference material only; no artifacts imported.

Stale-vs-current reconciliation findings (Phase 0 deliverable):

1. **SECURITY.md was materially stale** — it stated the P0-C root-administration channel is "not currently implemented at the audited source baseline" while the channel is implemented AND deployed. Corrected this session (see Phase 4, V49-C3).
2. `docs/operations/vps0-gate.md` — self-disclaimed historical planning record; header redirect already present (verified — no change needed).
3. V48 report §G ("V47-Q1..Q4 pending") was written against the pre-ceremony baseline `44d42f8`; the CURRENT_STATE integration note and the V47 queue resolution record already reconcile this (Q1/Q2 executed, Q3/Q4 no-action). No contradiction remains.
4. **Fleet-side drift findings (new this session, Phase 6):** VPS-2 carries a dormant legacy binary (`/opt/speedtestserver/bin/speedtestserver`, digest `e4b62432…`, recorded version 1.6.0-beta.1) beside the ACTIVE node-path binary (beta.6); VPS-1 `.env` still bootstraps `STS_MASTER_API=https://controller.lumajangnetworks.my.id:8080` (resolves to VPS-0's current IP — harmless alias today, same drift CLASS as the tracked VPS-2 item). Both recorded as operator-owned hygiene items; neither affects the running beta.6 service.

## C. Authority hierarchy applied this session

1. Operator decisions + addenda (binding; the V49 master prompt is the current session mandate).
2. Locked Architecture Constitution.
3. CONTRACT.md frozen targets (§0.6/§0.7) and the G3 acceptance contract.
4. CURRENT_STATE / traceability series.
5. Verified implementation + evidence.

No frozen file was edited. The evaluator's acceptance logic is untouched (R15 re-runs green). The session's code changes (Phase 4) are Workstream-A product hardening of DISCOVERED DEFECTS — each with requirement, rationale, test and evidence — inside the frozen architecture (no relay, no client modification, no DNS/payload steering, no gate change).

## D. Repo/CI/release state at baseline

- CI green on `df4aa41` (both post-push runs recorded in the closing commit).
- Full local suite replicated ALL-PASS in this fresh environment #5 BEFORE any change (build/version-coherence/gofmt/parity/R15/NGP12/AUD38/E3/vet/unit/e2e/race/cross-builds/shell/installer-lab) — the V48 R7 claim reproduces.
- Fleet 3/3 alive at baseline (read-only verification; details in Phase 6).

## E. Unresolved questions carried into the phase plan

- Whether any NEW distribution mechanism exists that the V48 closure chain did not cover → Phase 2/3.
- Whether the official channels changed since 2026-12-25 → fresh watch cycle (Phase 2) — executed, results below.
- Product-defect surface beyond the V46-audited classes → Phase 1 implementation audit (three independent sub-audits + principal verification).
