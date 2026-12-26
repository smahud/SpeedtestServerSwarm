# V49 Phase 7 — Final Acceptance Evaluation

**Document ID:** SSC-V49-PHASE7 · **Date:** 2026-12-27 · **Evaluator:** `cmd/sessioneval` built from the working tree, acceptance logic UNMODIFIED (R15 counterexample regression re-run PASS this session).

## A. Machine verdict (gate run on the actual state)

Command: `sessioneval gate -bundle gate-bundle.json` (bundle: `report/evidence/v49-hardening-cycle/fleet-session/gate-bundle.json` — deployed-candidate basis v1.6.0-beta.6, TWO fully-attributed nonpublishing attempt rows, g1/g2/g4/g6 as evidenced).

**OVERALL: NOT_VERIFIED (exit 2)**

| Gate | Status | Basis |
|---|---|---|
| G1 | **PASS** | both attributed rows pass per-attempt client-integrity (pinned digests, explicit:75239, official nonpublishing, exit 0, persisted=false); no new official-client incident |
| G2 | **PASS** | parity/differential evidence chain (V47 basis; replication-stable through V48 and V49 environment #5) |
| G3 | **FAIL** | combinations 01/12/02/012 not covered by a fully valid non-synthetic multi-node attempt — unchanged, honest |
| G4 | **PASS** | resilience suite (V46/V47 basis; V49 hardening additions green) |
| G5 | **PASS** | for the deployed v1.6.0-beta.6 basis (release 497334313; CI #51787355463 on the exact tag SHA) |
| G6 | **NOT_VERIFIED** | operator sign-off (unchanged — operator-only) |

**BETA_READY remains NO. VPSxxx remains LOCKED.**

## B. G3 floor integrity

- Evaluator floors untouched: min 2 physical hosts per direction, min 1,000,000 attributable payload bytes per host, combinations 01/12/02/012, per-session attribution to the official client session UUID.
- The V49 judge run consumed the same floors (`-min-hosts 2 -min-bytes 1000000`) and honestly FAILED the single-host session (DL contributors 1 < 2; complete-UL contributors 0 < 2 — the 1.2.0.84 client aborts every upload lane at measurement end, so all upload payload lands in the judge's interrupted-lane accounting with full attribution: IntrUL 39,744,772 B, UnattributedPayload=0).
- R15 evaluator-integrity counterexamples (invalid client totals, union-only distribution, DL-only survivors, mixed-UUID aggregation, absent-as-zero) all still REJECTED.

## C. Readiness statement (precise)

- The **attribution chain** required by any future qualifying G3 session is validated in production TWICE (two client generations, two vantages, zero unattributed bytes, tolerance-class reconciliation 106.4%/101.1% and 107.8%/101.3%).
- The **distribution mechanism** remains absent (Phase 3 NO-GO re-audit; all 8 closure links HOLD; every watch condition UNMET).
- The **v1.6.0-beta.7 RC** (security/reliability hardening of the native product) is code-complete, fully tested locally (all Go suites + 235-row installer lab green; the two tag-dependent T6p rows validate post-tag in CI per the beta.6 precedent), and awaiting the release vehicle decision.
