# Requirement Traceability — V47 (2026-12-25)

**Session baseline:** `3567968` (V46 final). **Mandate:** MASTER PROMPT V47.
The authoritative V47 register lives in
[docs/v47/V47_REQUIREMENT_TRACEABILITY.md](../docs/v47/V47_REQUIREMENT_TRACEABILITY.md)
(mandate rows V47-M1..M18, product-change rows V47-C1..C3, gate rows,
watch rows). This file is the report-series continuity entry.

## Summary

- **R1–R5: PASS** (R5 = evidence-based NO-GO documented, per the V31
  outcome ladder; bound to pinned clients 1.2.0.84/1.3.0.102).
- **R6 (G3): NOT MET — honest FAIL.** The V47 attribution closure
  (3-token hello session registration; zero unattributed TCP payload
  bytes end-to-end, E8/E8b) repairs the evidence chain but creates no
  distribution; evaluator floors unchanged (≥2 hosts/direction,
  ≥1,000,000 bytes/host/direction, four §7 combinations).
- **R7: PASS** — parity fix + WS-lane registry fix; full local suites
  and CI green on the exact push SHA (recorded in the closing commit);
  installer contract untouched.
- **R8/G6: NOT_VERIFIED — operator-only.**
- **BETA_READY: NO (unchanged).**
- Watches re-probed first-party 2026-12-25: D5/D6 keys absent; CLI
  channel: 1.3.0.102 still newest (1.3.1/1.4.0 → 403).
- New operator decisions: V47-Q1 (release beta.6 + signed deployment),
  V47-Q2 (first fully-attributed fleet attempt), V47-Q3 (denyInvalid
  deviation — keep), V47-Q4 (instrument-integrity note).
