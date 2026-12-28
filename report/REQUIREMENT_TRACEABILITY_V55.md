# REQUIREMENT_TRACEABILITY — V55 session (final-architecture-lock reconciliation)

**Session:** SSC-V55 · 2026-12-29 · Baseline `main` @ `6268fed` (V54 part 6, post-V54).
**Mandate:** operator master prompt V55 (FINAL ARCHITECTURE LOCK) + full fleet credential block + "commit/merge/push, main only".
**Evidence:** [report/evidence/v55-architecture-lock/](evidence/v55-architecture-lock/) + the committed sanitized fresh watch cycle at [report/evidence/v53-watch/2026-12-28/](evidence/v53-watch/2026-12-28/) · Session report: [report/2026-12-29-v55-final-architecture-lock-executed.md](2026-12-29-v55-final-architecture-lock-executed.md).

## V55 items

| ID | Requirement / question | Result | Evidence | Label |
|---|---|---|---|---|
| V55-A1 | Record operator decisions V55-01..09 durably BEFORE substantial implementation | BINDING addendum created: `docs/context/OPERATOR_DECISION_ADDENDUM_2026-12-29_V55_FINAL_ARCHITECTURE_LOCK.md` (9 decisions + supersession table + tunnel scope + port-conflict documentation + queue) | addendum | EXECUTED |
| V55-A2 | Complete the pending V54 context-doc backfill (no "patch merely exists in a pending file") | CURRENT_STATE V54 checkpoint inserted byte-exact after H1; START_HERE 3aa inserted byte-exact between 3z and 3; V55 blocks added; retired V50 headline demoted into history | CURRENT_STATE.md, START_HERE.md + report/evidence/v54-c3pilot-feasibility/context-docs-pending-2026-12-28.md (executed) | EXECUTED |
| V55-A3 | Reconcile active documentation (node model, VPS-2 status, ports, tunnels, C-3') | 10 active docs edited (README, topology, roles, network-entropy, config-reference, queue, achievability map, referral register, CURRENT_STATE, START_HERE); history preserved; locked docs untouched | session report §1 | EXECUTED |
| V55-P1 | Single-port audit Part 7: live listeners | VPS-0 + VPS-2 daemon = TCP+UDP `*:8080` ONLY (no 5060 listener); other inbound = owner mgmt (ssh/uaeg/zerotier), not Swarm runtime | evidence 01 | OBSERVED |
| V55-P2 | Single-port audit: code/template surfaces | Template already 8080-only; missing-file code default changed 5060,8080 → 8080 (V55-03 "no silent 5060 fallback"); reference baseline untouched (sha-pinned) | evidence 06 + git diff | EXECUTED |
| V55-P3 | External Ookla hosting port requirement (Part 7.4) | CURRENT authoritative sources require 8080 AND 5060 on public speedtest.net hosts; both project registrations recorded `host:8080` and serving normally; conflict DOCUMENTED with resolution path; registered service preserved; operator decision queued (Q-V55-3) | addendum §6 + sources cited in report §2.1 | VERIFIED (external) |
| V55-P4 | VPS-2 official F-Node verification (V55-06) | `kudus.an-group.my.id:8080` = Server ID 16143 (sponsor "AN . NET"); VPS-1 = 75239 ("LUMAJANG NETWORKS") — platform config API, read-only | evidence 03 | VERIFIED |
| V55-P5 | V53/V54 evidence-strength re-audit (mandate §6.2) | V54 DSR-egress "PROVEN" → PARTIAL (ICMP-instrument network-feasibility observation; not an end-to-end TCP DSR proof; not conclusive on source preservation behind a rewriting edge); recorded as addendum S-5 + register §C-1; V54 files preserved | addendum §3 + V55_RESEARCH_REGISTER.md §C | RE-CLASSIFIED |
| V55-P6 | Watch accuracy (Part 14.3) | 403 → UNREACHABLE; invisible-commit → UNVERIFIED; VERIFIED only via 200+digest — tool fixed; fresh cycle all-quiet with corrected semantics; OoklaServer stable channel UNCHANGED_VERIFIED (downloaded + sha == pin `ce180aa3…159`) | tools/v53-watch.sh diff + evidence 04 | EXECUTED |
| V55-P7 | Routeplane audit (Part 13) | Fail-closed + dormant in production (no applier without executor socket / lab env; every add re-verifies a controller-signed lease; no fabric exists under V30 §2). Disposition: contained, not expanded, no change needed | session report §2.5 + source | VERIFIED (from code) |
| V55-P8 | Evaluator floors intact (Part 16) | `GateFloorMinHosts = 2`, `GateFloorMinBytes = 1_000_000` unchanged; judge-threshold floor checks unchanged | internal/sessioneval/gate.go | VERIFIED |
| V55-P9 | Updater defect classes (Part 14.1) | Journal design covers the listed classes (phases + LKG sidecars + probe gating + realignment); no new defect found in the static pass; real-deployment crash-recovery validation remains a carried test item | session report §2.8 | PARTIAL (static) |
| V55-S1 | Session-supplied VPS-1 credential status | DEAD (HTTP 401 "invalid or revoked bearer token") — the pre-rotation secret; live key k-6d9078dddd1a awaits operator collection → Q-V55-1 | evidence 02 | OBSERVED |
| V55-S2 | Fleet configuration hygiene | VPS-2 `.env` bootstrap locator still the superseded `controller.lumajangnetworks.my.id` (record → stale 36.90.174.87); node healthy via V44 trusted discovery; canonical domain resolves correctly | evidence 01, 05 | OBSERVED |
| V55-S3 | Fresh watch cycle (5 channels) | ALL QUIET: no D5/D6 keys; artifacts 403 = UNREACHABLE; web commit UNVERIFIED; config-sdk 13-field pin holds; OoklaServer byte-identical; message channel still `priority=warning` (diff-checked vs V54 capture) | evidence 04 + v53-watch/2026-12-28/ | RUNTIME |
| V55-S4 | Tests on the exact final state | gofmt clean; `go vet ./internal/configfile` ok; `go test ./internal/configfile` ok; `go build ./...` ok; FULL `go test ./...` rc=0 zero FAIL (go1.23.12); secret-scan over new files zero hits | evidence 06 | VERIFIED |
| V55-S5 | Frozen constraints held | No evaluator/gate/threshold/locked-doc change; no DNS/Cloudflare/registration/Ookla-channel mutation; no official-client launch; zero relay; no secrets committed | session report §5 | HELD |

## V55b continuation items (2026-12-29, "lanjutan sampai selesai")

| ID | Requirement / question | Result | Evidence | Label |
|---|---|---|---|---|
| V55b-01 | Q-V55-2: correct the VPS-2 stale bootstrap locator (authorized fleet change) | EXECUTED + VERIFIED live: byte-exact backup (`.env.bak-v55b-20261229`, sha256 `acdf3f74…`), single-line edit to the canonical V44 domain, verified clean restart; post-state enrolled, canonical locator rev 7, controller probe 200, /hello 200, listeners 8080-only; rollback = restore `.bak` + restart | evidence 07 | EXECUTED |
| V55b-02 | The dual-stack (A+AAAA) family-split variant — the last recorded-but-never-run multi-record experiment (V39 §3) | **DISPROVEN at runtime on BOTH pinned clients** (7/7 EXIT=0, persisted=false): dual runs pin ONE family (v6 every time, order-independent) and the other endpoint receives ZERO connections/payload; whole sessions over pure v6 CONFIRMED (new runtime fact); AAAA = per-CLIENT placement lever, never distribution | evidence v55b-x7-dualstack | RUNTIME |
| V55b-03 | Mandate Part 14.1 updater defect classes | FIXED in auto-update.sh: rolledback-journal recovery (was silently discarded, possible stopped service); LKG digest validation on the AUTOMATIC rollback; honest post-rollback probes; checked --rollback commits; pre-swap journaling; fail-fast lkg_save; fsync_dir durability. Regression tests U18–U21 added; full installer lab green locally | auto-update.sh + tests/installer/run.sh | EXECUTED |
| V55b-04 | Watch web channel "engine commit not visible" gap | CLOSED: the engine is inlined in the content-addressed app bundle; the watch downloads it, verifies commit `b6ba2b05` INSIDE (UNCHANGED_VERIFIED), alarms only on the H52-02 reopen key `upload.connectionStrategies` (0 hits); corrected cycle all-quiet | tools/v53-watch.sh | EXECUTED |
| V55b-05 | Frozen constraints held during the continuation | All official-client launches in the ratified P1(a) nonpublishing lane (persisted=false 7/7, client binaries sha-pinned before launch, no client modification); the only fleet mutation was the authorized Q-V55-2 fix (backed up, verified, reversible); no evaluator/gate/locked-doc/DNS/Ookla-channel change; secret-scan clean | session report §1–§4 | HELD |

## Consolidated research register status

See [V55_RESEARCH_REGISTER.md](V55_RESEARCH_REGISTER.md): closures B (R/X/B4/**X7-new**/H52-02/V8/fabric) re-verified or closed; corrections C (V54 PARTIAL reclassification; C-3' scope-limited; watch fix); active hypotheses H55-01..06; next experiments ordered (watch → operator routes → public-IP-worker DL pilot → mobile capture → X-series re-runs).

## Acceptance after V55

G1 preserved · G2 preserved · **G3 FAIL (honest — no executable per-session two-direction mechanism within frozen constraints; Part 9.2 boundary reported with evidence)** · G3-D preserved (zero relay; fleet single-path; nothing deployed) · G4 unchanged · G5 PASS (process; this register + evidence + secret-scan) · **G6 NOT_VERIFIED (operator sign-off; rotation prerequisite executed and re-verified)** → **BETA_READY NO / VPSxxx LOCKED unchanged.**
