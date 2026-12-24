# REQUIREMENT TRACEABILITY — V41 (session register, 2026-12-25)

Standalone per-session register (V36/V38/V39/V40 precedent). The main
[REQUIREMENT_TRACEABILITY.md](REQUIREMENT_TRACEABILITY.md) remains the
authoritative cumulative register; this file records the V41 session rows.
Mandate: the operator's 2026-12-25 directive "lanjutkan dan pastikan tetap
mengikuti aturan baku dari project" — the direct continuation of the
2026-12-25 mandate executed by V40.
Baseline: `main` `2db7ed4` (V40's final commit) — verified unchanged
(fresh commit listing; zero open PRs) before this session's pushes.

| ID | Requirement / question (mandate) | Evidence | Verdict |
|---|---|---|---|
| V41-01 | Verify the baseline before continuing | main `2db7ed4` per fresh commit listing + zero open PRs (state=open list empty) | DONE |
| V41-02 | CI closure on the V40 final SHA (the successor verification V40 could not record for its own last push) | Actions API fresh: run #877 (ID 51632399328, head `2db7ed4`) SUCCESS; run #876 (`5529168`) SUCCESS; `61c95a9` (51628446024) per the V40 record; intermediate Dec-24 SHAs carry per-session register claims (full API listing truncated by the fetch channel — recorded honestly) | DONE (HEAD verified; chain green) |
| V41-03 | V40 artifact existence audit at HEAD | Achievability map + V40 report + V40 standalone register + evidence bundle (11 files + 4 lab-tools) + START_HERE 3m all present | DONE |
| V41-04 | Reviewer primary-evidence spot pass (G6 evidence-half) | `emission-catalog.json` = exactly 51 cases; `address_bearing_findings` = only `["H02_GET_root", ["Ookla","Ookla"]]` (brand strings in static root HTML — not addresses) — consistent with the register's zero-address claim | PASS (sample) |
| V41-05 | Harness reproducibility in a third fresh environment (P2 readiness) | Tools fetched from repo main; local runs: conformance 25/25 PASS; scenario selftests 7/7 PASS (S4 shape 0/0 per blackhole design); T1–T4 ALL PASS; `--official` mode REFUSES without `--ratify-aud44` (fail-closed verified) — [harness-reproducibility-2026-12-25.md](evidence/v41-baseline-decisionqueue/harness-reproducibility-2026-12-25.md) | HARNESS-SELFTEST — REPRODUCED (internal client only; NOT official-client evidence) |
| V41-06 | G6 runbook completeness check (VPSxxx runbook) | Findings: stale V17-era `v1.6.0-beta.1` tag literal; V30-superseded fabric/VIP/route-lease passages (§4/§5/§8); arch note (amd64+arm64 per G5). FIX EXECUTED this session: dated V41 reconciliation note + 4 inline markers; additive (41 added / 0 removed lines, difflist-verified) — [runbook-g6-check-2026-12-25.md](evidence/v41-baseline-decisionqueue/runbook-g6-check-2026-12-25.md) | AUDIT + FIX (verification of the runbook remains a BETA_DEPLOYED-time operator act) |
| V41-07 | README accuracy check | Latest status block = V37-continuation; all acceptance statements still true; supersession brackets intact; V38–V41 not yet reflected (successor item, no accuracy defect) — [readme-accuracy-check-2026-12-25.md](evidence/v41-baseline-decisionqueue/readme-accuracy-check-2026-12-25.md) | PASS (accurate as recorded) |
| V41-08 | Main cumulative register consistency observation | No §V38/§V39/§V40 sections in REQUIREMENT_TRACEABILITY.md (standalone-register pattern since V36); merge-ready condensed backfill delivered in the session report Appendix A (V36 §9.2 gap class) | RECORDED (backfill ready; not merged this session — full-file rewrite of the 128KB register declined for the same transcription-risk reason as V41-10) |
| V41-09 | Operator decision queue (keystone enabler — "pastikan target masuk production beta bisa tercapai") | [docs/operations/operator-decision-queue-2026-12-25.md](../docs/operations/operator-decision-queue-2026-12-25.md): P1–P9 with ready-to-answer formats; P1 (AUD-44 ratification) remains the keystone; the agent takes NO decision | DELIVERED |
| V41-10 | Context-document continuity | START_HERE entry 3n pushed (closing commit); CURRENT_STATE V41 checkpoint PREPARED but NOT PUSHED — the full-file rewrite of the 104KB state doc through the file-contents channel carries the documented V31b transcription-corruption risk; backfill text + instructions at [context-docs-pending-2026-12-25.md](evidence/v41-baseline-decisionqueue/context-docs-pending-2026-12-25.md). Explicitly NOT claimed as DONE | DISCLOSED (pending mechanical backfill) |
| V41-11 | AUD-36/44 discipline | Zero official-client launches; zero downloaded-binary executions; repo-committed Python harness tools executed locally only (established lab class); zero results published | HELD |
| V41-12 | Host/fleet/DNS discipline | Zero mutation of any host, DNS, Cloudflare, registration, fleet or UAEG endpoint; zero fleet access (V40-13 conservative posture continued; read-only re-verification available on operator instruction) | HELD |
| V41-13 | Acceptance impact | None: G1/G3/ALL_VPS/G5/G6 NOT_VERIFIED, G2/G4 FAIL, ADAPTIVE NOT_RUN → BETA_READY NO, VPSxxx LOCKED; closed registers stay closed (reopening conditions probed UNMET by V40 the same day); no evaluator/threshold/locked-doc/RC touched | UNCHANGED |
| V41-14 | CI on this session's pushed SHAs (CONTRACT §0.5) | Verified post-push; the run numbers/results are recorded in the closing commit's message and the session reply (successor sessions re-verify the final SHA per the V40→V41 pattern) | RECORDED AT PUSH |
