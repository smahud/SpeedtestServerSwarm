# V60 EI corrections — evidence bundle

`tests/v53/dsr-lab.sh` EI-01..EI-06 fix validation (2026-12-31, WIB).

## What is in here

- `loss_band_check.fn`, `noinfl.py`, `reliability.py` — the analysis blocks
  extracted VERBATIM from the shipped `tests/v53/dsr-lab.sh` at the time of
  validation (the harness cuts them from the script, so it cannot drift).
- `attempts.jsonl` + `s1..s8.log` — synthetic fixtures and the captured
  outputs of every scenario:
  - S1 accepted-attempt binding (degenerate C012 row + accepted C012-r2) —
    EI-01;
  - S2 inflated DL node sum (2x) → DL reconciliation FAIL; UL recorded as
    the C-3' per-hop transit multiplier (never compared against a
    single-serving band — the audit's "never compare metrics with different
    definitions" rule) — EI-02;
  - S3 session-uuid spread across nodes → RECORDED as the distribution
    signature (the metric uuid identifies the SESSION — the live lab
    proved cross-node spread is the C-3' distribution mechanism itself,
    not double-counting); UL uuid overlap → RECORDED as the documented
    C-3' transit signature — EI-02 (third-iteration correction);
  - S4 client bytes absent → NOT_VERIFIED (fail-closed) — EI-02;
  - S5 loss_band_check missing-data classes: both-missing / baseline-missing
    → NOT_VERIFIED, both-present band PASS, out-of-band FAIL (and the
    legacy "PASS loss: no packet-loss" line is gone) — EI-03;
  - S6 no accepted row → NOT_VERIFIED — EI-01;
  - S7/S8 reliability report: denominators, exact failure causes, accepted
    label + retries + per-role contributions — EI-06.

## Harness

`scripts/ei_mock_harness.sh` (session tooling; invocation:
`bash ei_mock_harness.sh tests/v53/dsr-lab.sh <outdir>`).
Result: **ALL CHECKS PASS**.

The lab itself (privilege-required netns topology) is exercised by the CI
job `v53-dsr-lab` on the exact release SHA; the floors, the evaluator and
every threshold are unchanged.
