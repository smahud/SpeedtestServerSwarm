# V49 Requirement Traceability

**Document ID:** SSC-V49-TRACE · **Date:** 2026-12-27 · **Baseline:** `main` `df4aa41` (V47-cont/V48 final; CI green) · **Session class:** implementation audit + Workstream A hardening (RC v1.6.0-beta.7) + watch + authenticated fleet reconciliation + second attributed production row + strict gate. Series continuity below the V48 entry. Statuses: PASS / PASS_LAB / FAIL / NOT_VERIFIED / WATCH / OPERATOR — no silent waivers.

## Mandate rows (operator instruction 2026-12-27: master prompt V49)

| ID | Requirement | Status | Evidence |
|---|---|---|---|
| V49-M1 | Phase 0 authority audit before acting (verify latest checkpoint, inventory docs, reconcile stale-vs-current) | PASS | `report/V49_PHASE0_PROJECT_AND_AUTHORITY_AUDIT.md` — V48 confirmed latest (`df4aa41`); SECURITY.md staleness corrected (C3); fleet drift findings recorded |
| V49-M2 | Phase 1 implementation audit at source level (sub-agents + independent principal verification) | PASS | `report/V49_PHASE1_IMPLEMENTATION_AUDIT.md` — 3 sub-audits; every CRITICAL/HIGH claim re-verified at the exact lines; 14 defects dispositioned (fixed/queued) |
| V49-M3 | Phase 2 reverse-engineering research: fresh watch + hypothesis register; no closed-family repetition without new evidence | PASS | `report/V49_PHASE2_RESEARCH_AND_HYPOTHESIS_REGISTER.md` — ALL watch conditions UNMET; channel-state change recorded honestly (H-V49-08); no closed family reopened |
| V49-M4 | Phase 3 feasibility decision without inventing solutions | PASS | `report/V49_PHASE3_FEASIBILITY_AND_ARCHITECTURE_DECISION.md` — NO-GO stands; all 8 closure links HOLD |
| V49-M5 | Phase 4 implementation: authorized, evidence-backed, regression-tested, no locked-file change | PASS | `report/V49_PHASE4_IMPLEMENTATION_REPORT.md` — 14 fixes + tests; evaluator/constitution/contract untouched |
| V49-M6 | Phase 5 lab validation (full battery; honest negative results preserved) | PASS | `report/V49_PHASE5_LAB_VALIDATION.md` + bundle logs (incl. two environment-hygiene failures recorded honestly) |
| V49-M7 | Phase 6 real fleet validation within authorization (no production interruption; no DNS/provider change) | PASS | `report/V49_PHASE6_REAL_FLEET_VALIDATION.md` — read-only reconciliation + ONE ratified nonpublishing client session (persisted=false) |
| V49-M8 | Phase 7 acceptance evaluation with the unmodified evaluator | PASS | `report/V49_PHASE7_FINAL_ACCEPTANCE.md` — machine verdict: overall NOT_VERIFIED; G3 FAIL honest |
| V49-M9 | Phase 8 documentation closure preserving history | PASS | `report/V49_PHASE8_DOCUMENTATION_CLOSURE.md` + CURRENT_STATE/START_HERE/this register |
| V49-M11 | Push to the authorized channel (main only) with green CI on the exact SHA | PASS | commit `9b80b14` pushed to `main` (no other branch); tag `v1.6.0-beta.7` pushed; CI run #51999359909 SUCCESS on the exact SHA |
| V49-M10 | Preserve every constraint (zero-relay, client integrity, measurement integrity, frozen gates, no credentials in repo) | PASS | zero relay; zero client modification; zero published results (persisted=false on the only client launch); evaluator floors untouched (R15 counterexamples re-run PASS); frozen files untouched; credentials excluded from every artifact |

## Gate rows (G1–G6 — strict `sessioneval gate` on the actual state, 2026-12-27)

| Gate | Status | Note |
|---|---|---|
| G1 | PASS | both attributed production rows pass per-attempt integrity (1.3.0.102 row V47-Q2 + 1.2.0.84 row V49) |
| G2 | PASS | parity chain replication-stable (env #4 V48 + env #5 V49) |
| G3 | **FAIL** | combinations 01/12/02/012 uncovered — Distribution C not achieved under the frozen constraints (NO-GO re-audited) |
| G4 | PASS | resilience suite green incl. V49 hardening additions |
| G5 | PASS | deployed basis v1.6.0-beta.6 (release 497334313); the beta.7 RC awaits the operator release-vehicle decision |
| G6 | NOT_VERIFIED | operator sign-off (unchanged) |

**BETA_READY = NO · VPSxxx = LOCKED.**

## Watch rows (fresh cycle 2026-12-27)

| ID | Watch | V49 datum |
|---|---|---|
| D5 | multi-server engine keys | ABSENT (fresh capture `live-config-fresh-2026-12-27.json`) |
| D6 | http-download stage | ABSENT |
| W4 | dial address-limit knob | ABSENT |
| server channel | newer OoklaServer | stable tarball byte-identical to pin `ce180aa3…` |
| CLI channel | newer client | apps page still 1.3.0; artifact channel OPAQUE (all GETs 403 from every tried vantage — vantage-block vs removal indistinguishable; H-V49-08) |
| loadedLatency | vantage delta | ABSENT (consistent with V48 HK capture) |

## Non-claims

- No PASS claim for G3/G6/BETA_READY; no distribution mechanism found or claimed; the NO-GO under the frozen constraints stands after a fresh independent re-audit.
- The beta.7 RC is NOT deployed to the fleet and NOT released until the operator decides V49-Q1; the fleet runs beta.6 throughout this session.
- The V49 fleet session is an attribution-chain validation row only; the judge's distribution verdict on it is FAILED and is reported as such.
- No security-backlog item (Phase 1 §D) was waived silently; each is queued with a proposed fix direction for operator decision.
