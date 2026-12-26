# V49 Phase 8 — Documentation Closure

**Document ID:** SSC-V49-PHASE8 · **Date:** 2026-12-27

## A. Documents updated (additive; no history rewritten)

| Document | Change |
|---|---|
| `docs/context/CURRENT_STATE.md` | V49 checkpoint prepended (full summary, honest gates, evidence links) |
| `docs/context/START_HERE.md` | entry 3v (V49 reading path) |
| `report/REQUIREMENT_TRACEABILITY_V49.md` | new per-session register (mandate rows + gate rows + watch rows + non-claims) |
| `SECURITY.md` | stale P0-C implementation-status claim corrected (V49-C3) |
| `.env.example` | `STS_FIRST_BYTE_SECONDS` documented |
| `report/V49_PHASE0..8_*.md` | this 9-report series |
| `report/evidence/v49-hardening-cycle/` | watch captures, local-suite logs, fleet-session bundle (windows, judge result, gate bundle/result) |

## B. Documents intentionally NOT changed

- Architecture Constitution, CONTRACT.md, operator decision baseline/addenda, ToS + lock: **untouched** (frozen).
- V47/V48 reports and all historical evidence: **untouched** — V48's NO-GO outcome and its independent-audit record stand exactly as written.
- The G3 evaluator (`internal/sessioneval`): acceptance logic **untouched**.
- `docs/operations/vps0-gate.md`: already self-disclaimed historical (verified; no edit needed).

## C. Operator decision queue after V49 (the ONLY decisions genuinely open)

1. **V49-Q1 — Release vehicle for v1.6.0-beta.7** (the hardening RC: remote-crash fix N1 + 13 further fixes, all lab-proven). Options: (a) run the RC ceremony + signed fleet deployment now (V45/V46/V47 precedent; the crash-class defect argues for prompt deployment); (b) hold for the next cycle. Agent recommendation: (a).
2. **V49-Q2 — Security backlog disposition** (Phase 1 §D items, none silently waived): unauthenticated node-side task-status reads (HIGH — wire-API change with a design sketch in Phase 1), plain-HTTP TOFU bootstrap refusal, routelink lease verification, inbound gossip rate limiting, daemon-writable update state + fsync strategy. Each has a proposed fix direction; none is a one-liner; all need operator authorization because they change control-plane API/policy surfaces.
3. **V49-Q3 — Fleet hygiene authorizations**: VPS-2 dormant beta.1 legacy binary cleanup (backup procedure), nPerfServer/cron dedicated-host decision (C5 — now measured at 1336% CPU), VPS-1 `.env` master-domain normalization.
4. **Carried (unchanged)**: G6 sign-off; G3 formal disposition (V30 clause — wait on D5/D6 or issue the dated disposition); U-15 Host Tester; public multi-A on the registration hostname; VPSxxx manual deploy (LOCKED while BETA_READY=NO).

## D. Continuity contract for the next session

Start from `START_HERE` entry 3v → `CURRENT_STATE` V49 checkpoint → this report series. The watch instrument (Phase 2 probes) runs unmodified in any fresh environment; re-probe the artifact channel FIRST next cycle (its state changed to opaque-403 — see Phase 2) and run the pre-designed release-day hello differential the moment a new client version appears anywhere official.
