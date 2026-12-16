# Phase 1 — Evaluator-integrity closure (audit 2026-12-16, R1–R5)

**Document ID:** SSC-EXEC-2026-12-16-PHASE1 · **Session:** audit master prompt
"SpeedtestServerSwarm — audit dan eksekusi zero-relay" (2026-12-16), Fase 0 +
Fase 1, executed read-only on the baseline then code-authorized on `main`
(disposable operator PAT, main-only, no force-push, no release, no tag, no
version bump, no deployment).

## 1. Phase 0 — baseline re-verification (all confirmed against §1 of the audit mandate)

| Baseline claim | Re-verified |
|---|---|
| HEAD `main` @ `a387ee3fccf114c5d63b0a5943a34ba4818122e2`, 2026-12-15 14:41:34 UTC | YES (fresh clone, clean worktree, 403 commits) |
| `main` ahead 17 / behind 0 vs `v23/zero-relay-closure` @ `efd9014` | YES |
| 18 closed PRs, 16 merged (#1–11, #14–18), #12–13 closed unmerged, no open PR/issue | YES (API) |
| 14 tags, 14 releases; latest `v1.6.0-beta.2` (13 assets), latest non-prerelease `v1.3.0` | YES |
| `VERSION` still `1.6.0-beta.2`; `v1.6.0-beta.2..HEAD` = 26 commits | YES |
| 798 workflow runs; HEAD run 49566056054 green on 4 jobs (build-test, v9-lab, v15-lab, scale-lab); 12 of last 30 failed; 49562567606 failed (V15 F1 + race suite) | YES (API) |
| `speedtest.lumajangnetworks.my.id` resolves to 45.126.249.250 (VPS1) | YES (DNS, read-only) |
| No `AGENTS.md` exists in the repository | NOTED (mandate referenced "the applicable AGENTS.md"; none present) |
| ToS lock `9ed6b7db…` matches the frozen draft; active `TERMS_OF_SERVICE.md` hashes `3700e620…` (different bytes) | YES (conflict stays recorded, not "fixed") |

Phase 0 reading completed: START_HERE.md, Constitution K (§§7.4–7.7, 12.1–12.6),
Operator Decision Baseline B, Addendum D, Requirement Addendum R, CONTRACT
§§0.5–0.7 + Guest §0.3, TERMS_OF_SERVICE, SECURITY.md, CURRENT_STATE, policy
lock, REQUIREMENT_TRACEABILITY_V24. No locked document was edited.

## 2. R1–R5 old-code reproduction (isolated fragments, synthetic judge inputs)

Executed the pristine judge fragments of `tests/v15/anycast-lab.sh` @
a387ee3 with the mandate's synthetic inputs (no network setup; judge logic
only). Results — identical to the audit mandate's table:

| ID | Old-code result |
|---|---|
| R1 | `PASS ATTRIBUTION: node DL sum 6000003 vs client 0 (100.0%); node UL sum 2000001 vs client 0 (100.0%)`, exit 0 |
| R2 | C1 union gate PASS with union=2 (dl_workers=1, ul_workers=1) |
| R3 | F1 survivor gate PASS on DL-only (UL never checked) |
| R4 | `node_bytes` → `0 2000001 3000002 0 0` (UUIDs mixed, 4000003 interrupted bytes invisible) |
| R5 | `node_bytes` on absent file → `0 0 0 0 0` (absent read as measured zero) |

Raw record: `download/evidence/r15-oldcode-reproduction.txt` (session
deliverable, not committed — no secrets inside; sha256 of the source file
recorded in it).

## 3. Phase 1 fixes (this commit)

1. `node_bytes` (R4/R5): per-UUID filtering (optional 3rd arg), interrupted
   payload bytes reconciled SEPARATELY (`intr`, never merged into done sums —
   no double counting), `mixed` flag when a window spans >1 session UUID
   (ambiguous attribution — judges reject such attempts), `MISSING` sentinel +
   exit 1 for an absent metrics file (absent evidence is NOT a measured zero;
   an existing empty file still reports measured zeros).
2. `judge_attribution` (R1): zero/negative/missing client-reported totals are
   INVALID input — the old `pct()` returned 100.0 for a <=0 denominator and
   passed node sums against a client that reported nothing. The attribution is
   not judged at all when the last attempt's window was multi-UUID.
3. `judge_distribution_min2` (R2/R3): ONE consistent per-direction evaluator
   (≥2 DL workers AND ≥2 UL workers) used by D1/C1/F1 — matching the existing
   V9 A1/A2 gate. The C1 union gate (dl OR ul per worker, ≥2) is REMOVED as a
   pass condition (stays a reported diagnostic): a client-successful session
   with <2 DL or <2 UL contributors is FAILED P0 (operator decision #3,
   Constitution §12.4 items 3–4, audit decision rule). The F1 survivor gate
   now requires BOTH survivors to serve BOTH directions and the dead worker
   to serve nothing in EITHER direction after the verified withdrawal.
4. Missing-evidence guards at every judge site (D1/C1/F1/RB/A0/selftest):
   `bad` + explicit reason, judgment stays fail-closed.
5. `tests/v15/r15_regression.sh`: standalone regression proving all five
   counterexamples are REJECTED on the new code, plus positive controls
   (exact reconciliation still passes; 2 survivors × both directions still
   pass). Synthetic judge-logic test ONLY — no physical acceptance claim.
   Local run: ALL REJECTIONS HOLD (exit 0).
6. CI: the R15 regression runs in `build-test`; the `bash -n` step now checks
   EVERY tracked `*.sh` per file (the old multi-name invocation only
   syntax-checked the FIRST file of each line — audit F13).

Local gates before push: `bash -n` 18/18 files, `tests/config/parity.sh` ALL
PASS, `tests/installer/semver_test.sh` 42/42, `r15_regression.sh` ALL PASS.
Go toolchain not available in the audit sandbox — `go build/test/race` rely
on CI on the pushed SHA (bash-only changes; no Go file touched).

## 4. Honest consequences

- The v15-lab CI job may now LEGITIMATELY FAIL when a controller-outage (C1)
  or survivor (F1) session concentrates one direction on a single worker
  (live-observed "dl=1 ul=2 across all retries" under the old union gate).
  That is the mandated honest gate, not a regression: a green-at-any-cost
  union verdict was exactly the false-positive class this change removes.
- Evidence-integrity re-verification (audit F12): `v24-u14-webclient`
  README.md hash mismatches its manifest (`389dbe03…` expected vs `131a253e…`
  actual), `engine-sequence-probe.js` differs mid-digest, `network-transcript.txt`
  is absent; `v23-official-client-capture` manifest matches 8/8. Digests were
  NOT rewritten to match (prohibited); the mismatches stay recorded for the
  operator.
- Everything else in the audit mandate's F01–F15 register remains OPEN at P0
  (relay/fabric/self-VPS0/loss-coherence/evidence-tooling). This commit closes
  ONLY the evaluator-integrity class (R1–R5) behind the judge code.

## 5. Authorization boundary

Read-only audit on hosts/DNS/Cloudflare/VPS (none touched; VPS MCP/Cloudflare
credentials supplied by the operator were NOT used and are never stored in
Git/logs/reports). Code changes were committed and pushed to `main` only, per
the disposable-PAT authorization (expires 2027-01-06). No release, no signing,
no deployment, no VPSxxx action.

## 6. Follow-up (same session) — CI-observed over-rejection closed

The first CI run of `b94c09a` (run `49789669877`) finished `build-test`,
`v9-lab` and `scale-lab` GREEN but `v15-lab` FAILED. Log analysis (job
153393712249) showed the failure was NOT a distribution verdict: the sessions
themselves met the per-direction minimum (C1 attempt 1 recorded
`dl_workers=2 ul_workers=2`; D1's last attempt carried dl 34.9 GB + 13.3 GB
across two workers and ul on three; F1's survivors served both directions),
but EVERY session attempt was rejected by the new mixed-UUID check.

Root cause: control/loss events legitimately carry an EMPTY uuid
(`initploss` "no-session-error", `udp_loss` "dropped-invalid-uuid", and
`conn_open` carries no uuid at all). The `mixed` flag counted `""` as a
distinct session uuid, so a window holding one real payload UUID plus
empty-uuid control events was falsely flagged "multi-UUID ambiguous" —
over-rejection, not honest red. Fix (this commit):

- `node_bytes`: `mixed` is now computed ONLY over payload-carrying events
  (`dl_done`, `ul_done`, `dl_interrupted`, `ul_interrupted`) with a NON-EMPTY
  uuid; empty/absent uuids on control events no longer fabricate ambiguity.
  The optional uuid filter no longer drops uuid-less events (conn_open).
- F1's final gate now also refuses ambiguous windows (consistent with C1).
- `r15_regression.sh` adds case R4c: a window with one payload session uuid
  plus empty-uuid control events must NOT flag mixed — the exact CI
  false-rejection is now a permanent regression case.

All local gates re-verified (bash -n 18 files, parity, semver 42/42, R15
regression all-rejections-hold including R4c). The corrected judges were
pushed to `main` as the follow-up commit; CI on the new head is the
authoritative confirmation of the honest green.

## 7. Follow-up 2 (same session) — trailing interrupted events no longer define session identity

The second CI run (`49792753012`, head `79cbd84`) came back `build-test`,
`v9-lab`, `scale-lab` GREEN and `v15-lab` failed on exactly ONE attempt:
D1 attempt 1 PASSED (2 workers on both directions in one session), C1
attempt 1 PASSED (dl_workers=3, ul_workers=2 under the per-direction gate),
RB/recovery machinery PASSED — but F1 attempt 1 was flagged multi-UUID while
F1 attempt 2 then PASSED every gate.

Ground truth came from the run's own metrics (extracted from the 5.07 GB
evidence artifact via HTTP-range reads): node-1's F1 attempt-1 window held
the live session's payload (`624D94CF…`, 611 dl_done + 1190 ul_done) plus
ONE trailing `ul_interrupted` carrying `EE42FF88…` — a stale upload socket
from the 12:09 session (two lab sections earlier) that finally hit its read
error at 12:11. A stale peer can only ever emit INTERRUPTED events (a done
event requires a live peer), so `mixed` now counts ONLY `dl_done`/`ul_done`
with a non-empty uuid; interrupted bytes stay visible in `intr` (never
hidden) but do not define session identity. Regression case R4d locks this
in (trailing `ul_interrupted` from an old session must not flag a window;
its bytes stay in `intr`). The C1/F1 rejection messages now report
per-worker mixed flags for diagnosability.

This closes the second CI-observed over-rejection; the per-direction
distribution verdicts themselves were already correct on real sessions
(D1 2/2, C1 3/2 observed live).
