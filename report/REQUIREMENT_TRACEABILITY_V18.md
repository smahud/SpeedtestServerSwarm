# V18 TRACEABILITY ADDENDUM — production-beta-closure execution (2026-12-13)

This addendum records the V18 session's gate dispositions for the
REQUIREMENT_TRACEABILITY matrix. Full evidence:
[report/2026-12-13-v18-execution.md](2026-12-13-v18-execution.md) (per-gate verdicts + findings F01–F17),
[report/2026-12-13-v18-initial-audit.md](2026-12-13-v18-initial-audit.md) (Phase A),
[report/2026-12-13-v18-production-fabric.md](2026-12-13-v18-production-fabric.md) (Phase B decision package).

Baseline: main `0d6a5dd` (CI 4/4 green) at session start → release SHA
`151f540` (CI 4/4 green) with the published release v1.6.0-beta.1
(release id 480364440, signer keypair #6 — rotation history in CONTRACT §9).

| Gate / finding | Status | Evidence |
|---|---|---|
| A. Phase A forensic audit (repo + 3 live hosts, read-only) | DONE | initial-audit report; UAEG serial read-only inventory; external DNS/port/TLS/protocol/Cloudflare validation |
| B. Production routing fabric (zero-relay same-session) | **BLOCKED — live-proven, operator decision pending** | fabric report §2: VPS-0 NAT (AS7713), VPS-1 provider-owned /29 (AS154197), VPS-2 LXC NAT (AS152436) — no ASN/prefix/BGP on any host; decision package §3 (Opsi A–D) |
| C. Legacy OoklaServer migration machinery (Part 7) | DONE — PASS_LAB (M1–M6) + first PRODUCTION use | installer STEP 3.5; VPS-2 legacy `ooklaserver.service` migrated (inventory ookla-mig-20261213T121710Z); lab 158 PASS on the operator's root lab |
| D. VPS-0 upgrade to v1.6.0-beta.1 | DONE — PASS_REAL | STATUS=CONTROLLER_PLUS_NODE; backup before mutation; F02 self-probe proven live (reach=True) |
| E. VPS-1 upgrade | DONE — PASS_REAL | STATUS=ENROLLED, same NodeID n-41c463c2…; official ID 75239 + inherited properties preserved (5060 decision stays with the operator, F06); nPerf allowed via the documented operator flag (nothing killed) |
| F. VPS-2 reconciliation | DONE — PASS_REAL | manual non-P0 deployment (F03) backed up, stopped, state migrated, re-enrolled via the official installer; identity n-d9da0edc… byte-identical; STATUS=ENROLLED |
| G-a. Three-node health/membership/protocol | DONE — PASS_REAL | all three members 1.6.0-beta.1 healthy + reachable=True (confirmed controller readings); native HI→HELLO verified in-invocation per host; public discovery node_count=3 |
| G-b. Official-CLI session vs registered 75239 (upgraded fleet) | NOT_RUN this session — recorded constraint | Ookla rate-limit active on the fleet's IPs (F08, "Too many requests" live-evidence); CLI verified functional from a fresh vantage; last fleet EXIT=0 evidence 2026-12-11/12; the sandbox tool outage prevented the fresh-vantage session — remains a quick operator-window item |
| H. VPSxxx release readiness | DONE | published release verified end-to-end; clean-install gate vs published URLs 14/14 PASS; vpsxxx runbook current (interactive + provisioning forms, 8080-only, migration path) |
| I. Documentation coherence | DONE | CURRENT_STATE V18 checkpoint; README install section at v1.6.0-beta.1; V17 report §D/E/G closed by the V18 execution report §3; CONTRACT §9 fingerprint correction (F14) + rotation history (F15); port-policy contradictions removed |
| V18-F01/F02 reachability probe defects | FIXED — regression + live proof | endpoint-bound probe guard; self-member probed via the capacity ticker; AN-GROUP and controller+node reach=True live |
| V18-F11 release coherence | RESOLVED | v1.6.0-beta.1 tag + release + kit published and verified (was: VERSION pinned with no tag) |
| V18-F15 signer custody | RESOLVED by rotation #5→#6 | #5 private half proven unrecoverable (VPS-0 file was the raw public half); #6 generated+held on the operator's VPS-0; offline ceremony still required before PRODUCTION_FINAL |
| V18-F16 rotation-safe upgrades | FIXED — regression M6 + live proof | install-time trust-record proof; version-aware SIGNED upgrade; no silent downgrade; idempotent keep; live-proven on the VPS-0 and VPS-1 upgrades |
| V18-F14 documented fingerprint | FIXED | verified #5 anchor e8f7142e… recorded; current #6 c2dc77bd… in CONTRACT §9/runbook |
| V18-F17 LXC console-getty classification | RECORDED + operator path | interim `--dedicated-allow` (documented); console-getty/container-getty added to the base allowlist on main (ships with the next release — pins refreshed) |

Standing rules honored: no target redefinition (the §0.7 final target stays
open/BLOCKED, honestly labeled); every live mutation through the signed
official path with pre-backup and rollback; LAB vs REAL never converted
silently; the V8 ingress-relay stays the INTERMEDIATE production data plane.
