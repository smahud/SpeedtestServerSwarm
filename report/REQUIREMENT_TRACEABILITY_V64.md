# Requirement Traceability — V64

Session V64 (2026-12-31): master prompt V64 (C-3′ real-fleet
productionization, DNS-bound target identity, native upload
breakthrough). Baseline `3352bf9` → final tree.

**CI closure:** `e5f5b07` (main machinery) run `52937897119` 3/3 SUCCESS;
`7f5a9f7` (keeper race fix) run `52938190541` failed on the two
documented loaded-runner classes — the v7b locator test-side mid-transition
assertion (fixed test-side with a bounded state wait, same discipline as
`cae2636`) and the dsr-lab C01 single-observation loss-coherence outlier
(the V62-documented runner class; ALL lab floors/rollbacks/combinations
PASSED on that run); **final `19100a6` run `52939675687` 3/3 SUCCESS**
(build-test + v53-dsr-lab + scale-lab).

## Workstream A — target identity (mandate PART 5)

| Requirement | Source | Code | Test | Runtime evidence |
|---|---|---|---|---|
| DNS-bound signed identity records (hostname+ServerID+NodeID+IP+TLS+TTL+rev) | PART 5.3 | `internal/targetid/targetid.go` | `targetid_test.go` (validation/sign/freshness matrix) | live DNS/TLS facts banked in V64_BASELINE_AUDIT §2 |
| Multi-vantage resolution; split-horizon fails closed | PART 5.2 (5,6) | `targetid.Resolve` + raw-wire DNS | `TestResolveConsensus`, `TestResolveSplitHorizonFailsClosed` | real vantage disagreement not observed today (recorded) |
| DNS TTL capture (raw wire) | PART 5.2 (2) | `targetid buildQuery/parseA` | `TestQueryAParsesTTLAndCompression` | live TTLs recorded (300/1/300) |
| External reachability + TLS identity verification | PART 5.2 (9,10) | `targetid.ProbeTLS/Observe` | `TestProbeTLSCapturesIdentity`, `TestProbeTLSFullVerificationRejectsSelfSigned` | both F-Node cert identities verified externally |
| Controller keeper + rotation rebind + staleness withdrawal | PART 5.3/5.4 | `internal/control/steerscheduler.go` | `TestSteerSchedulerTargetRotationRebinds`, `TestSteerSchedulerStaleTargetWithdraws`, `TestSteerSchedulerNoTargetIdentityIssuesNothing` | — |
| Dynamic target selection (per-F-Node, hostname-only config) | PART 5.4 | `steerplane.go steerSchedulerConfigFromEnv` | `TestSteerSchedulerValidation` | VPS-1 attachment-IP staleness = the live motivation (BASELINE §1) |

## Workstream C — C-3′ productionization (mandate PART 7)

| Requirement | Source | Code | Test | Runtime evidence |
|---|---|---|---|---|
| Audit finding 1-3 (literal-IP VIP, ParseIP-only, no target binding) | PART 7 | hostname config + `targetid` + `SteeringLease` | validation + namespace tests | closed (V64_C3 §1) |
| Typed DNAT-to-local executor op (NOT VIP-on-lo) | PART 7.2 | `internal/executor/steerlink.go` | `steerlink_test.go` (lease gate, idempotency, disabled-path) | first real-host use rides release gates |
| Local-address fail-closed gate on DNAT destination | PART 14 (fail-closed) | `opSteerLink.isLocalAddress` | `TestSteerLinkAddRequiresValidLease` case 5 | — |
| Worker lease state machine (durable, fail-closed, expiry/staleness loop) | PART 7.1 | `internal/swarm/steeragent.go` | `steeragent_test.go` (6 tests) | — |
| Allow-listed worker authorization (per-worker serving authority) | PART 6 (authorization) | `steerscheduler.go steerWorkerEligible` | `TestSteerSchedulerAllowListEnforced` | — |
| Target-excluded serving (ingress is not a DNAT worker) | PART 7.1 | same | same | — |
| Rollback / fail-closed withdrawal | PART 7.1 (rollback) | agent loop + scheduler withdrawal | `TestSteerSchedulerStaleTargetWithdraws`, `TestSteerLoadFailClosed` | — |

## Workstream D — TLS (mandate PART 8)

| Requirement | Source | Test | Runtime evidence |
|---|---|---|---|
| Worker serving a target identity with valid TLS acceptance | PART 8 | official CLI 1.3.0.102 (pinned) | **V64-D1/D2 PASS_REAL** — full session EXIT=0 persisted=false, cross-hostname cert accepted, server-side UUID attribution (evidence/v64-c3-tls/) |
| No self-signed fallback / no key sharing / no properties change | PART 8 | config audit | fleet .env/properties untouched (BASELINE §3) |
| Web-lane TLS re-test | PART 8 | — | NOT_RECORDED (honest) |

## Workstream E — upload (mandate PART 9)

| Requirement | Source | Test | Runtime evidence |
|---|---|---|---|
| Official-CLI upload connection strategy decomposition | PART 9.1 | server-side event join | D2 session: ~4 UL connections, single endpoint, pinned set (V64_UPLOAD §1) |
| Multi-endpoint UL mechanism search | PART 9.2 | watch + register | all 5 channels QUIET this session; TECHNICAL NO-GO restated (V64_UPLOAD §2) |

## Workstream F — download continuation (mandate PART 10)

C-3′ proved independently of web round-robin (V63 E-D standing; this
session added no web session — recorded); the four-way distinction
(Ookla-chosen multi-endpoint vs operator multi-F-Node vs single-identity
delegated serving vs multi-identity) is maintained in the reports; the
V64-D1/D2 rows are explicitly class 3 (single identity + delegated
serving) and are NOT presented as class 2 evidence.

## Workstream G — WireGuard (mandate PART 11)

Live re-verification: overlay RUNNING, 2/2 direct peers + fresh
handshakes, relay idle, zero drops, coordination-only, UDP 8080
compatibility unchanged (BASELINE §4). WGR3 (member-vs-member relay-key
forgery exposure, V62 audit #1) — fix designed V63, implementation
QUEUED (recorded in the verdict §operator queue).

## Session evidence files

- `report/evidence/v64-c3-tls/` — 4 official-client runs + README
  (verdict + instrument-defect disclosure)
- `report/evidence/v64-upload-watch/` — the session's 5-channel watch log
- Live fleet probes recorded in V64_BASELINE_AUDIT.md (read-only MCP)

## Honest session ledger

- IMPLEMENTED: targetid + steering-lease + steerlink + steer agent +
  steer scheduler + env wiring (all unit/integration/race green).
- PASS_REAL: V64-D1/D2 (TLS cross-hostname + attribution); watch cycle.
- BLOCKED_EXTERNAL: DL multi-node (VPS-1 edge; VPSxxx prerequisite).
- TECHNICAL_NO-GO: UL multi-node (stock-client mechanism absent).
- NOT_RECORDED: web-lane TLS re-test; live pair-qualification probing
  subsystem; ingress-side IPVS provisioning automation.
- Instrument defect disclosed: two results published before the
  nonpublishing re-runs (full record in evidence/v64-c3-tls/README.md).
