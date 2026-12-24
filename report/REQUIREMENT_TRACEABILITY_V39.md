# REQUIREMENT TRACEABILITY — V39 (session register, 2026-12-24)

Standalone per-session register (V36/V38 precedent). The main
[REQUIREMENT_TRACEABILITY.md](REQUIREMENT_TRACEABILITY.md) remains the
authoritative cumulative register; this file records the V39 research
session rows. Mandate: the operator's 2026-12-24 directive (continue the
official-client reverse engineering; enumerate distribution methods within
the project corridor; do not fixate on one method), continuing the V38
workstream. Baseline: `main` `e868b1c` (V38's last commit) — verified
unchanged before this session's pushes.

| ID | Requirement / question (mandate) | Evidence | Verdict |
|---|---|---|---|
| V39-01 | Verify the V38 baseline before continuing | main `e868b1c` per fresh commit listing; no open PR superseding it | DONE |
| V39-02 | Reproduce all reference pins fresh + extend coverage to every official platform | evidence/SHA256SUMS: linux 1.2.0.84/1.3.0.102 == project pins; win64 zip `6607af8f…`/exe `dda7a5f1…`; macosx tgz `e2ee51b7…` + slices `2710465f…`/`7208ddfe…`; 5 FreeBSD pkgs — all URLs resolved from the official Ookla CLI page (never guessed) | DONE (13 digests) |
| V39-03 | Cross-platform engine/config-surface parity | evidence/static-findings F-1 + raw scan (digest in SHA256SUMS): multi-server engine RTTI + 1.3.0 config keys + http-download + serverHTTPFallback + DnsQueryRecorder on ALL five binaries | STATIC-OBSERVED — DONE |
| V39-04 | macOS transport stack + MPTCP question (D7/X6) | F-2: Network.framework (`nw_connection`), libresolv, URLSession; ZERO mptcp/multipath symbols in both slices | STATIC-OBSERVED — D7 closed for macOS 1.3.0; X6 optional |
| V39-05 | Windows build surface | F-3: MSVC `.?AV` RTTI; same engine + keys; WSAStartup; identical retry logic | STATIC-OBSERVED — DONE |
| V39-06 | 1.3.0 dial-path architecture (the rework behind B3–B7) | F-4: tunnel/proxy-aware Happy-Eyeballs state machine (fn 0x10655e–0x108b00 linux); family-slotted address selection (+0x10/+0x20); no multi-A iteration observed at the dial layer; dual-stack bounded DNS | STATIC-OBSERVED — DONE (linux+win64 code level; macOS strings-only) |
| V39-07 | Per-connect retry budget | `retrying connect, %d. time` — counter +0x9, `cmp $0x5` → bail; identical linux 0x1089a3 / win64 0x140125dae | STATIC-OBSERVED — budget 6, cross-platform |
| V39-08 | Config-schema watch vocabulary (D5/D6 reopen conditions) | F-5 (498-string `suite.*` cluster, raw dump digest in SHA256SUMS): stage-array types, usePrimaryServerOnly, suite.global.dns.attempts, enableKmod//dev/speedtest, usePlatformSockets, http-download lane internals (no Location handling), platform divergence of legacy HTTP classes | STATIC-OBSERVED — watch list extended |
| V39-09 | Live-config watch (passive) | config-watch-2026-12-24.md: ALL watch keys absent; saveTestResultUrl present; engine defaults unchanged (4 threads / 15 s / 32 max conns) | RUNTIME-OBSERVED (passive GET) — reopen conditions UNMET |
| V39-10 | CLI channel new-version probes (passive HEAD) | 1.3.1/1.3.2/1.4.0/1.4.1/1.4.2/1.5.0/1.6.0 = HTTP 403; 1.3.0 = 200 | RUNTIME-OBSERVED (passive) — 1.3.0.102 still newest |
| V39-11 | Fleet DNS state (passive dig) | All four project hostnames single-A; `::ffff:` IPv4-mapped AAAA artifacts present again on kudus.an-group.my.id + speedtest.yapsidarussalam.or.id (the RFC 4291 class V22 once deleted) | RUNTIME-OBSERVED (passive) — recorded for the operator; no mutation |
| V39-12 | Execution-environment capability for the X-series lab | environment-capability-2026-12-24.md: T1–T4 all PASS (local TCP/UDP listeners work; ECONNREFUSED semantics correct) — the V38-09 blocker does not apply to this environment class | ENVIRONMENT — recorded |
| V39-13 | Deliver the V38-designed harness (delivery-gap closure) | search_code across the repo: netgauge_mock/swarm_dns_lab/official_live_run = 0 hits at baseline (V38 manifest §6 partially unfulfilled); harness implemented from the V38 README designs + PROTOCOL_CONTRACT rev 4 and delivered in evidence/v39-platform-dialpath/lab-tools/ | DELIVERED (gap recorded honestly) |
| V39-14 | Validate the harness without launching the official client | harness-selftest-2026-12-24.md + selftest-artifacts/: mock_conformance_check 25/25 PASS; scenario machinery P/S1/S2/S3/S4/X1/X2 7/7 PASS (internal test client; class HARNESS-SELFTEST) | HARNESS-SELFTEST — PASS (machinery only; NOT official-client evidence) |
| V39-15 | AUD-36/44 discipline | Zero official-client launches; official mode of the runner fails closed without --ratify-aud44; zero binary executions (static analysis only); zero results published | HELD |
| V39-16 | Acceptance impact | None: G1/G3/ALL_VPS/G5/G6 NOT_VERIFIED, G2/G4 FAIL, ADAPTIVE NOT_RUN; BETA_READY NO; VPSxxx LOCKED; R1–R5/AUD-03/AUD-43/HTTP302 CLOSED (scope now statically cross-platform); §0.7 unchanged/OPEN | UNCHANGED |
| V39-17 | Context-document continuity (V38 backfill + V39 checkpoint) | CURRENT_STATE.md: V39 section on top + V38 backfill section added; START_HERE.md: entry 3k (V38) + 3l (V39) added — both were missing from the V38 manifest at baseline | DONE (this commit series) |
| V39-18 | URL-database extension per its embedded rules | ookla-url-database.json: win64/macosx-universal/freebsd13-14-15 platforms added to the verified 1.3.0 entry with fresh digests; history preserved; latest_version unchanged (1.3.0) | DONE |

CI on this session's pushed SHA: verified post-push per CONTRACT §0.5
(result recorded in the commit message and the CURRENT_STATE checkpoint).
