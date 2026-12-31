# REQUIREMENT TRACEABILITY — V63 (2026-12-31)

Session: V63 — Master Prompt V63 (lock DL reference + reproduce + real-fleet
path + UL independent research + client parity + security/accuracy + honest
beta verdict). Baseline: main `944d3a2` (CI 52887321500 SUCCESS 3/3 same-day).

## Mandate rows

| # | Requirement (Part) | Implementation / Evidence | Status |
|---|---|---|---|
| V63-1 | Phase 0 state recovery & audit | HEAD verified; CI jobs API fresh; fleet re-probed VPS-1-first 3/3 healthy beta.10; listings 75239+16143 `host_functional:1`; VPS0 pending-state found→reconciled; untracked watch evidence committed | [V63_BASELINE_AUDIT.md](V63_BASELINE_AUDIT.md) — DONE |
| V63-2 | Part 8.1 VPS0 classification reconciliation | live `PUT /admin/classification` hnode (backup first); result operator_confirmed; VPS1/2 untouched | PASS (live) |
| V63-3 | Part 4.4 DL reference lock | [Addendum V63 DL REFERENCE LOCK](../docs/context/OPERATOR_DECISION_ADDENDUM_V63_DL_REFERENCE_LOCK.md): `DL_REFERENCE_ARCHITECTURE=C3_PRIME_NODE_CONTROLLED_DSR`, baseline ACCEPTED, PASS_REAL BLOCKED_EXTERNAL — statuses immutable | LOCKED |
| V63-4 | Part 4.5 DSR implementation audit | scheduler/lease/executor verified end-to-end for VIP primitive; kernel steering rules remain manual V61 recipe (per C-3' §4.3); IPIP-lab vs FOU/VXLAN-fleet conflict reconciled; rp_filter/MTU dispositions | [V63_DL_REFERENCE_AUDIT.md](V63_DL_REFERENCE_AUDIT.md) §2 — DONE |
| V63-5 | DL-01 reproduce | v53-dsr-lab CI green on exact HEAD 944d3a2 (run 52887321500, 2026-12-31) — not historical | PASS |
| V63-6 | Phase 2 real-fleet path | 2 official web sessions same-day (pinned single-server 60/60; auto 4-endpoint 3,41 GB RR; UL 78/78 single) + zero server-side events verified for auto GUID on both F-Nodes; C-3' two-node NOT executed (edge matrix — no viable pair; no bypass attempted) | [V63_DL_REAL_FLEET_EXECUTION.md](V63_DL_REAL_FLEET_EXECUTION.md) + [evidence/v63-dl/](evidence/v63-dl/) — PASS_REAL (Reference A mechanism) / BLOCKED_EXTERNAL (C-3') |
| V63-7 | Part 13 evidence standard (web lane) | NEW GAP found live: web `?guid=` on GET /download ignored ⇒ zero per-session DL accounting; FIXED in-code (DownloadSessions additive; 2 regression tests); response byte-identical | FIXED in-code |
| V63-8 | Phase 3 UL research (Part 5) | runtime reproduce ×2; 5-channel fresh differential ALL QUIET (bundle byte-identical; CLI keys absent; 1.3.0.102 newest; mobile 401 licensee — honestly BLOCKED; OoklaServer byte-identical); lifecycle P02/P03 analysis | [V63_UL_RESEARCH.md](V63_UL_RESEARCH.md) + [evidence/v63-ul/](evidence/v63-ul/) — DONE (status quo upheld) |
| V63-9 | UL hypothesis register | R-UL-1..6 with statuses + reopening conditions; closed registers not reopened | [V63_UL_HYPOTHESIS_REGISTER.md](V63_UL_HYPOTHESIS_REGISTER.md) — DONE |
| V63-10 | Phase 4 client parity matrix | per-client DL/UL compatibility with evidence classes; no universal claims | [V63_ALL_CLIENT_COMPATIBILITY.md](V63_ALL_CLIENT_COMPATIBILITY.md) — DONE |
| V63-11 | Part 7 WG audit re-verification | Finding 1 (wg_rkey member-wide via signed snapshot) HOLDS at HEAD — full WGR3 fix design delivered, implementation queued; Finding 2 (relay-view plain HTTP) HOLDS + NEW functional bug (malformed URL ⇒ fetch never worked) | [V63_SECURITY_AND_RESILIENCE.md](V63_SECURITY_AND_RESILIENCE.md) §1 — VERIFIED |
| V63-12 | Part 7 relay-view fix | in-tunnel RPC fetch + Status.issued_at freshness + no plain-HTTP fallback + PeerTunnelIPByNode; 3 new tests (unit ×2 + real 3-node in-tunnel fetch); wgtunnel suite + race green | **FIXED (code+tests)** |
| V63-13 | Part 10 S0 (isolated audit → regression → cherry-pick) | defect confirmed (FIN discarded; ~5× client overcount); `adfe6b2` = first branch-only commit, parent byte-identical to main, ZERO 307 code; cherry-picked whole commit (all hunks reference-proven, 9 differential rows) + 2 new V63 regressions (control-frame OK-50010 reference semantics; separate-messages negative); native suite + race green; 307 stays OFF | PASS (audit+fix) |
| V63-14 | Part 3 frozen invariants | official clients unmodified; zero payload relay; no OoklaServer.properties change; no new public ports; WG coordination-only; evaluator floors untouched; no LOCKED doc modified (new addendum added only) | VERIFIED |
| V63-15 | Part 11 engineering discipline | no new microservice/db/protocol; smallest implementations; all changes unit+regression tested; full local matrix rc=0 (build/vet/all-tests/race on touched pkgs) | PASS |
| V63-16 | Phase 6 honest verdict | G3 FAIL honest; PRODUCTION_BETA_READY NO; operator queue VPSxxx (P0), mobile observation, beta.11 vehicle, WGR3, G6 | [V63_PRODUCTION_BETA_VERDICT.md](V63_PRODUCTION_BETA_VERDICT.md) — DELIVERED |

## Standing gates (end of V63 session)

G1 P · G2 P · **G3 FAIL (DL blocked-external; UL mechanism absent)** · G4 P ·
G5 RC beta.10 (session fixes await beta.11 vehicle) · G6 NOT_VERIFIED.
`DL_MECHANISM_BASELINE=ACCEPTED` · `DL_PASS_LAB=PASS` ·
`DL_PASS_REAL=BLOCKED_EXTERNAL` · `UL_PASS_REAL=NOT_VERIFIED` ·
`BETA_READY NO` · `VPSxxx LOCKED` (menunggu host kelas egress-permisif).
