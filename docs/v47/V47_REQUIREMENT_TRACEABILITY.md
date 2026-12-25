# V47 Requirement Traceability

**Document ID:** SSC-V47-TRACE · **Date:** 2026-12-25 · **Baseline:** `3567968` (V46 final) · **Session commits:** see `git log` (V47 session)

Series continuity: this is the `docs/v47/` package entry; the
report-series copy is `report/REQUIREMENT_TRACEABILITY_V47.md` (same
register). Statuses: PASS / PASS_LAB / FAIL / NOT_VERIFIED / WATCH /
OPERATOR — no silent waivers; a passing subset never closes a gate.

## V47 mandate rows (MASTER PROMPT V47)

| ID | Requirement | Status | Evidence / notes |
|---|---|---|---|
| V47-M1 | PART 1 repository audit before proposals | PASS | 3-track audit (contracts; research history; source+tests) executed before any experiment; `V47_EXECUTIVE_BASELINE.md` |
| V47-M2 | PART 4.2 protocol state machine | PASS | `V47_PROTOCOL_STATE_MACHINE.md` (hello/loss/payload/selection phases; per-phase enforcement sides) |
| V47-M3 | PART 4.3 session identity investigation | PASS | `V47_SESSION_IDENTITY_ANALYSIS.md`; E1/E2b/E5/E6 wire evidence; V46-09 gap root-caused |
| V47-M4 | PART 4.4 re-examination of prior research (A–F) | PASS | A–F reconciled in `V47_REVERSE_ENGINEERING_PLAN.md` §2/§3; instrument-artifact correction recorded |
| V47-M5 | PART 5 hypothesis register with falsification criteria | PASS | `V47_HYPOTHESIS_REGISTER.md` (H-A1..A9 + watch) |
| V47-M6 | PART 5.3 differential/black-box testing | PASS | same probes vs pinned reference + native (E2–E7) |
| V47-M7 | PART 5.4 instrumentation (separation: observe / experiment / production) | PASS | lab-tools in the evidence bundle; production code carries no instrument; mock's artifact fixed (`uuid_raw`) |
| V47-M8 | PART 6.2 falsifiable experiments only | PASS | `V47_EXPERIMENT_MATRIX.md` (expected/observed per case) |
| V47-M9 | PART 6.3 rejected-hypothesis register (cumulative) | PASS | `V47_REJECTED_HYPOTHESES.md` (14 carried + 5 new) |
| V47-M10 | PART 7 solution requirements compliance (fix scope) | PASS | the attribution fix is server-internal, per-node, no relay, no client change, no central data-plane role (`V47_G3_ATTRIBUTION_DESIGN.md`) |
| V47-M11 | PART 8 attribution evidence chain + evaluator fail-closed | PASS | evaluator unchanged (R15 regression re-run PASS); chain now populated end-to-end in lab (E8/E8b) |
| V47-M12 | PART 9 production constraints preserved | PASS | no fleet mutation this session; no DNS/registration/Cloudflare change; no secrets in evidence |
| V47-M13 | PART 10 product hardening without installer-contract change | PASS | WS-lane registry fix + 3-token parity fix; installer untouched; lab suites pass |
| V47-M14 | PART 11 documentation package (12 documents) | PASS | `docs/v47/` (12 files) + dated report + traceability + context updates |
| V47-M15 | PART 12 implementation order respected | PASS | evidence (E2/E5/E6c) preceded the code change; minimal diff (2 source files + 2 test files) |
| V47-M16 | PART 13 CI green on the final relevant SHA | PASS | local: gofmt/vet/unit/race/e2e/R15/AUD38/E3/ngp12/parity/shell ALL PASS; post-push CI verified on the exact SHA (recorded below post-push) |
| V47-M17 | PART 14 gates R1–R8 reported honestly | PASS | `V47_EXECUTION_REPORT.md` §F (R6 FAIL honest; R8 operator-only) |
| V47-M18 | PART 16 final report A–G | PASS | `V47_EXECUTION_REPORT.md` |

## Product change rows

| ID | Change | Requirement | Tests | Status |
|---|---|---|---|---|
| V47-C1 | `internal/native/netgauge.go`: 3-token client-auth hello registers the session; reference parse gate (`parsesAsClientJWT`); bad-uuid-arg ERROR (no strike) | PART 8 attribution; PART 4.3 parity | `v47_jwthello_test.go` (4 tests, 7 sub-cases) | PASS_LAB (E7/E8; fleet row = operator-gated next) |
| V47-C2 | `internal/native/ws.go`: WS-lane DOWNLOAD feeds `downloadSessions` | PART 10 hardening (audit finding) | `v47_wsdownload_test.go` | PASS |
| V47-C3 | Evidence bundle `report/evidence/v47-re-hello-differential/` (13 experiment dirs + lab tools + README) | PART 5.3 evidence retention | — | PASS |

## Gate rows (G1–G6, machine-evaluable only — no change from V46)

| Gate | Status | Note |
|---|---|---|
| G1 | PASS (V46 basis; no new official-client incident this session; all launches nonpublishing, `persisted=false` ×11) | — |
| G2 | PASS (V46 basis; differential parity IMPROVED by V47-C1 on the 3-token hello surface) | — |
| G3 | **FAIL** (no distribution; combinations 01/12/02/012 unclosable; attribution closure does not lower the bar) | evaluator floors unchanged |
| G4 | PASS (V46 basis; updater untouched) | — |
| G5 | PASS for `v1.6.0-beta.5` (V46 basis); the V47 fix is UNTAGGED in this session — the release vehicle is operator-gated | see decision queue |
| G6 | NOT_VERIFIED (operator sign-off) | — |

## Watch rows

| ID | Watch | V47 datum |
|---|---|---|
| D5 | client multi-server engine activation | keys absent (first-party config capture 2026-12-25) |
| D6 | http-download stage activation | keys absent |
| CLI channel | newer client | 1.3.1/1.4.0 → 403; 1.3.0.102 newest |
| denyInvalid parity | reference async RS256 validation | decoded (E5); NOT reproduced in native (documented deviation; operator decision if ever needed) |

## Post-push CI record

- Push SHA `4e7d19f` (fix) + `e0fa1bc` (docs package, session head).
- **GitHub Actions run #51753032238 on `e0fa1bc6` — SUCCESS**
  (workflow `ci`, jobs `build-test` + `scale-lab`; verified via the
  authenticated API 2026-12-25, this session; both V47 commits included).
- The session's closing commit records this row (V46 closing-commit
  precedent).

## Continuation session record (2026-12-25, RC v1.6.0-beta.6)

- **Push SHA `a907ab6`** (release-prep; tag `v1.6.0-beta.6`) — the V47
  attribution/parity fix release vehicle (operator queue V47-Q1,
  executed per recommendation).
- **GitHub Actions run #51787355463 on `a907ab6` — SUCCESS** (workflow
  `ci`, jobs `build-test` + `scale-lab`; verified via the authenticated
  API 2026-12-25, continuation session; honest flake note: the first
  attempt failed on the documented starvation class of
  `TestUDPPortsIndependentBinding` and was re-run through GitHub's
  re-run mechanism with zero changes — full record in
  `report/evidence/v47-cont-20261225/ci-verification.txt`).
- **Docs push SHA `2fe212c` (continuation package) — GitHub Actions run
  #51791509002 SUCCESS** (verified post-push 2026-12-25, continuation
  session; recorded by this closing commit — V46 closing-commit
  precedent). Bonus record: the V47 closing commit `44d42f8` also has a
  green post-push run #51754649531.
- Signed kit from VPS-0 (signer keypair #6), GitHub release 497334313
  (13 byte-verified assets), signed fleet deployment VPS-1 → VPS-2 →
  VPS-0 (all three nodes committed 1.6.0-beta.6), post-deploy
  verification and the FIRST FULLY-ATTRIBUTED production row (V47-Q2):
  `report/evidence/v47-cont-20261225/` + the dated report
  `report/2026-12-25-v47-continuation-rc-beta6-first-attributed-row.md`.
- Strict gate on the actual state (sessioneval from `a907ab6`):
  **overall NOT_VERIFIED — G1 PASS · G2 PASS · G3 FAIL · G4 PASS ·
  G5 PASS · G6 NOT_VERIFIED** (evidence:
  `v47q2-attempt/gate-result.json`). BETA_READY remains NO.

## Integration session final CI record (2026-12-25)

- V48 integration push `9a7d0fd` (independent-verification package
  cherry-picked from the unpushed handoff bundle 9f14a44, conflicts
  resolved with dated integration notes in CURRENT_STATE/START_HERE) —
  **GitHub Actions run #51795940461 SUCCESS** (verified post-push).
- Closing push `e3ff4cc` — run #51793887807 SUCCESS (recorded above).
- All four session pushes green on the exact SHAs: `a907ab6`
  (#51787355463, release tag), `2fe212c` (#51791509002), `e3ff4cc`
  (#51793887807), `9a7d0fd` (#51795940461).
