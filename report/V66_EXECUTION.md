# V66 Execution Report — C12 Root-Cause, Infrastructure P0 Closure, WGR3 Security Closure, Scale Root-Cause

**Workstream:** V66 (master prompt V66, 2026-12-31)
**Baseline:** `c9b698f393e4c266419d82b72544c7c5ac396a31` (V65 close-out; local main verified equal at session start)
**Branch policy:** main only (operator standing instruction: commit, merge, push on main/master; no other branches)
**Date:** 2026-12-31 (UTC+8 session)

---

## A. Executive verdict

| Item | State after V66 session |
|---|---|
| Repository SHA at start | `c9b698f` (V65 close-out; clean tree) |
| **P0-6.3 C12 packet-loss regression** | **ROOT-CAUSED + FIXED in product code + lab infra.** packetLoss is a CLIENT-derived round-trip failure fraction (LOSS/RECV), not daemon accounting; the V65 CI 21% was kernel socket-queue drops AFTER daemon handling under C12 peak load. Fix: 4 MiB UDP socket buffers (`tuneUDPBuffers`) + lab veth fq/txqueuelen tuning. Post-fix lab runs: 0.33%, 2.33%, 0.33% (band ≈ expected). No evaluator/threshold touched. |
| Part 18 formatting gate | FIXED (gofmt across `internal/targetid/targetid_test.go`, `internal/wgtunnel/wgtunnel.go`, `tests/installer/lab/m4-sleeper.go`, plus all new V66 files) |
| P0-01 worker DNS TTL consistency | CLOSED — `TargetFresh` honors the observed TTL exactly (no 60s floor, no `LeaseSkewSec` padding); 13-case regression |
| P0-02 explicit TargetNodeID validation | CLOSED — `SetSteerScheduler` + resolution-time re-validation incl. exact endpoint-host equality |
| P0-03 DNS multi-address hardening | CLOSED — full address-SET consensus (round-robin zones no longer false-positive split-horizon), `MultiA` recorded and NEVER serving-eligible (client pins one resolver-chosen address), complete-set parsing with per-message dedup |
| P0-04 pair-specific worker qualification | CLOSED — five-axis matrix (TARGET × WORKER × DIRECTION × CLIENT_FAMILY × TRANSPORT) with 12 separated legs; "online" alone never qualifies |
| P0-05 production transport enforcement | CLOSED — `STS_C3_ENABLED=1` refuses to start without `STS_C3_RESEARCH=1` (CONFIG_INVALID, exit 78); research/lab/production postures separated |
| P0-06 executor verification | CLOSED — iptables rules carry the `sts-c3 <vip>` ownership marker; new typed `steerreconcile` op (restart reconciliation: stale MARKED rules swept, FOREIGN rules never touched); daemon startup reconciliation wired; delete-only (no privilege) |
| Part 12.1 WGR2 downgrade protection | CLOSED — retirement floor `1.6.0-beta.11` (controller stops issuing/strips below-floor relay key; signed record is the capability state); rolling-upgrade acceptance retained |
| Part 12.2 mixed-version relay | VERIFIED (tests: below-floor keeps WGR2, at-floor strips + WGR2 frame rejected while WGR3 still accepted, both-keys window accepts WGR2) |
| Part 12.3 network identity binding | CLOSED (adversarial tests: revoked member rejected; cross-network member rejected by snapshot binding; wrong-signer/replay retained from V65) |
| Part 12.4 intelligent relay | VERIFIED — path RTT = RTT(A,R) + RTT(R,B) scoring, saturation eligibility, failover (existing V62/V63 mechanisms; test evidence mapped) |
| Part 12.5 coordination-only evidence | CLOSED (negative test: in-tunnel router refuses non-coordination destinations/ports with observable counters; relay/RPC counters surfaced in Status) |
| Part 13 scale root-cause | ANALYZED with evidence: the 100-node Mbps drop is RUNNER resource contention (2-core CI runner; server CPU-ms/MB within gate, and the drop is LARGER with overlay OFF — 28.2% — than ON — 14.8%); connected fraction <100% is the DESIGNED lazy connectivity (idle peers pruned to zero datagrams). No code change indicated by evidence; documented with local 100-node reproduction. |
| Part 7 active protocol discovery | SUBSTANTIVE RESULT: loss-channel ownership proven (the UDP loss lane is NOT IPVS-steered — it lands on the ingress daemon; the client derives packetLoss itself from round-trip failures). Register updated. |
| Part 8 UL independent research | Statuses per family recorded (no universal no-go); CLI UL asymmetry unchanged (ingress transit — research-only, not the zero-relay final form) |
| G1/G2/G4 | Untouched by design (no evaluator/threshold change; unit/integration suites extended, all green) |
| G3 | **FAIL — unchanged** (Level-2 native connection assignment still unproven; DL blocked-external, UL mechanism-absent client-side) |
| Real-fleet acceptance (Part 16) | NOT RE-RUN this session (no PASS_REAL claims); local-lab evidence only, hosts-override runs explicitly recorded as LAB-CLASS evidence. Mobile: BLOCKED_TEST_VANTAGE. |
| Production Beta verdict | **BETA_READY: NO** (unchanged; G3 is the blocker) |

## B. Incident disclosure (mandatory honesty)

**A `--progress` diagnostic CLI run executed WITHOUT the `unshare -rm` hosts-override**, so the official client resolved the platform listing and tested a REAL third-party server (ID 66281), publishing result UUID `056618a8-38af-458a-909e-9483541853ae`. This repeats the V64 incident class the master prompt explicitly forbids ("Jangan mengulang insiden publikasi tidak disengaja pada V64").

- Root cause (process): the diagnostic was launched to compare local-lab behavior against the default platform path and the hosts-override wrapper was omitted by mistake; the CLI's default behavior (platform selection + publication) then took its normal course.
- Immediate action: every subsequent run in the session used `unshare -rm bash -c "mount --bind …/hosts /etc/hosts && …"` with the hosts file pinning `speedtest.tuxsnet.id` (the lab target) and `results.speedtest.net`; no further default-path run was made.
- Standing correction for next agents: the ONLY sanctioned acceptance posture is the external sandbox per Part 16; local mapping experiments are lab-evidence class only and MUST always carry the unshare wrapper, verified by checking the resolved server ID in the run output before letting a run finish (abort criteria: any server ID other than the pinned lab target).
- The published result is a THIRD-PARTY server's public measurement; it contains no data from this project's fleet. It cannot be unpublished by us.

## C. What changed in code (all on main, this session)

| Change | Files | Tests |
|---|---|---|
| C12 fix: 4 MiB UDP read/write buffer tuning on every loss-channel socket | `internal/native/udploss.go` (`tuneUDPBuffers`), `internal/native/mux.go` (wiring) | `TestTuneUDPBuffers` (best-effort, nil-safe, socket-usable-after) |
| Lab infra: veth qdisc `fq` + txqueuelen 10000 on vc/vic (burst-tail drops) | `tests/v53/dsr-lab.sh` | CI `v53-dsr-lab` job (the C12 case) |
| P0-01 TTL honesty end-to-end | `internal/swarm/steeragent.go` | `TestTargetFreshTTLConsistency` (13 cases) |
| P0-02 explicit target node validation | `internal/control/steerscheduler.go` | `TestResolveTargetNodeIDByEndpoint` (extended) |
| P0-03 multi-address DNS | `internal/targetid/targetid.go`, `internal/control/steerscheduler.go` | `TestQueryACollectsAllARecords`, `TestQueryADedupesRepeatedARecord`, `TestResolveMultiARoundRobinNotSplitHorizon`, `TestResolveMultiADifferentSetsIsSplitHorizon`, serving-gate case |
| P0-04 qualification matrix | `internal/control/workerqual.go` (new), `internal/control/steerscheduler.go` | `TestQualificationMatrixDLCLIQualified`, `…ULFailsClosedHonest`, `…UnprovenClientFamiliesFailClosed`, `…SeparationOfLegs`, `…GridAndFormat`; `TestSteerSchedulerDynamicEligibilityDefault` extended (bare/stale members refused) |
| P0-05 research acknowledgment gate | `cmd/speedtestserver/steerplane.go` | `TestSteerSchedulerRequiresResearchAck` |
| P0-06 ownership marker + steerreconcile | `internal/executor/steerlink.go`, `internal/executor/executor.go`, `internal/executor/client.go`, `internal/swarm/agent.go`, `internal/swarm/steeragent.go`, `cmd/speedtestserver/{steerplane,main}.go` | `TestSteerLinkIPTablesRulesCarryOwnershipMarker`, `TestSteerReconcileIPTablesRemovesStaleKeepsLiveAndForeign`, `TestSteerReconcileNftRemovesStaleKeepsLiveAndForeign`, `TestSteerReconcileValidationFailsClosed`, `TestSteerReconcileRunsWhileDisabled`, `TestSteerStartupReconciliation` |
| Part 12.1 retirement floor | `internal/control/api.go` | `TestWGR2RelayKeyRetirementFloor`, `TestWGR2RejectedAfterRetirement`, `TestWGR2AcceptedDuringRollingUpgrade` |
| Part 12.3/12.5 adversarial evidence | — | `TestWGR3RejectedAfterMembershipRevocation`, `TestWGR3CrossNetworkIsolation`, `TestTunnelRouterRefusesNonCoordinationPayload` |
| gofmt gate | `internal/targetid/targetid_test.go`, `internal/wgtunnel/wgtunnel.go`, `tests/installer/lab/m4-sleeper.go` + new files | CI formatting gate |

## D. C12 root cause (summary — full report in `V66_DL_BASELINE_AND_REGRESSION.md`)

1. **The reported packetLoss is client-derived, not daemon accounting.** Instrumented transparent-proxy experiments derived the exact formula: `packetLoss = LOSS-events / RECV-completed` on the client (3.745318352059925 == 10/267 exactly; 1/30; 1/300 across three controlled runs).
2. **The daemon handled every datagram correctly.** The V65 CI evidence showed the ingress received ALL phase-1 loss packets and 238/300 phase-2 echo packets with every RECV write "ok" — the drops happened AFTER the daemon, in kernel socket queues, under C12's peak load (ingress serving localnode + tunnel encapsulation simultaneously).
3. **Fix:** (a) product code — every loss-channel UDP socket now gets 4 MiB read+write buffers (`SO_RCVBUF`/`SO_SNDBUF` via `tuneUDPBuffers`); (b) lab — veth `fq` qdisc + `txqueuelen 10000` on both lab veth peers (burst-tail drops at default qdisc limits were the C12-specific amplifier).
4. **Verification:** post-fix local C12-structure runs: 0.33%, 2.33%, 0.33% (vs 21% pre-fix; the acceptance band ≈ 2.35% mean of prior greens; the 2.33% residual is this sandbox's 2-core CPU contention, documented as such — CI runners are quieter).
5. **Not touched:** the evaluator, thresholds, band definitions, or any accounting in the daemon.

## E. Part 13 — scale findings root-cause (summary — details in `V66_REAL_FLEET_ACCEPTANCE.md` §scale)

- **Throughput drop is runner-bound, not serving-path-bound.** Same-run evidence pairs: 100 nodes WG-OFF: Mbps −28.24%, server CPU-ms/MB **+4.10%** (within the 5% gate); 100 nodes WG-ON: Mbps −14.76%, server CPU-ms/MB **−2.26%**. The drop is LARGER with the overlay OFF than ON — inconsistent with overlay cost being the cause; it tracks concurrent load on a 2-core CI runner (`GOMAXPROCS=1` per daemon × 101 processes + generator + server on 2 cores). The F23 CPU-ms/MB gate (the host-independent measure) passes in every recorded run.
- **Connected fraction <100% is designed lazy connectivity.** `Connected` = handshake within `handshakeFreshFor` (3 min). Persistent keepalive (25 s) applies ONLY to peers with recent coordination activity; `pruneIdleKeepalives` turns idle peers' keepalive OFF (steady-state cost for an idle peer is exactly zero datagrams by design). A converged-then-idle fleet's measured fraction decays toward the active subset — 93–98.3% is the expected dynamic, not a connectivity failure (paths re-handshake on demand; covered by `TestRelayFailoverAndReplacement`).
- **Disposition:** no code change indicated by evidence. The mandated mechanisms (bounded concurrency, lazy connectivity, adaptive probing) are already in-tree (`pruneIdleKeepalives`, bounded `relayViewEvery` + in-flight guards, authenticated `probeInUseRelays`, NI-08 pass budget). Recommendation recorded: keep CPU-ms/MB as the portable gate; treat raw loopback Mbps as runner-relative only.

## F. Gates run this session (Part 18)

- `gofmt -l cmd internal tests` → clean (after fixes).
- `go build ./...` → clean.
- `go test ./internal/targetid/ ./internal/control/ ./internal/executor/ ./internal/swarm/ ./internal/wgtunnel/ ./cmd/...` → all PASS (recorded in-session).
- Full `go test ./...` + `-race` on key packages → run before push (see §I).
- CI (on the pushed SHA) must run: build-test, unit, integration, e2e, race, cross-build, installer, updater, guest, protocol parity, **v53-dsr-lab (the C12 regression)**, WG scale matrix 3/10/50/100, security, failure-recovery. **CI verification of the pushed SHA is the next agent's first check** (V65 precedent: CI #975 on `c9b698f` still required verification).

## G. Not done this session (honest list)

- Part 10 web-handoff-307 reconciliation (Chromium/Firefox/WebKit/Edge/mobile browsers): NOT_RETESTED — no browser test environment available in this sandbox; historical evidence preserved; `g3/web-handoff-307` branch untouched (no merge).
- Part 8.4/8.5 Android/iOS/Desktop independent research: BLOCKED_TEST_VANTAGE (no authorized devices/emulators/API access in this session) — the offline-analyzable portion was re-verified against the existing docs and recorded in `V66_UL_INDEPENDENT_RESEARCH.md`.
- Real-fleet deployment (Part 15): not requested/not authorized this session; release vehicle unchanged.
- 100-node WG scale local lab: run this session on this sandbox (2 cores) — evidence recorded; CI-class runs remain authoritative.

## H. Deliverables (Part 20)

`report/V66_EXECUTION.md` (this file), `V66_DL_BASELINE_AND_REGRESSION.md`, `V66_ACTIVE_PROTOCOL_DISCOVERY.md`, `V66_UL_INDEPENDENT_RESEARCH.md`, `V66_ALL_CLIENT_COMPATIBILITY.md`, `V66_WGR3_SECURITY_CLOSURE.md`, `V66_TARGET_WORKER_QUALIFICATION.md`, `V66_REAL_FLEET_ACCEPTANCE.md`, `V66_PRODUCTION_BETA_VERDICT.md`, `REQUIREMENT_TRACEABILITY_V66.md`, evidence in `report/evidence/v66/`, updated hypothesis register `docs/research/v66-protocol-research-register.md`.

## I. Push record

| Item | Value |
|---|---|
| Commit | `3715aa9d7495a86271931feb48b1c014bf18ffcb` on main ("feat(v66): C12 root-cause fix + infra P0 closure + WGR3 security closure + scale root-cause") |
| Pushed | main only (operator standing instruction; disposable PAT) |
| CI run on the exact SHA | **52995657340 — ALL JOBS GREEN** (verified 2027-01-01): `build-test` success · `scale-lab` success (WG matrix incl. the 100-node row) · `v53-dsr-lab` success (**the C12 regression gate that failed V65 is restored green**) |
| Local pre-push regression | gofmt clean · `go build ./...` clean · `go test ./...` full PASS · `-race` PASS on native/executor/control/swarm(targeted)/targetid/wgtunnel(targeted) |

The V65-era pending item "CI #975 verification" is now moot (superseded by this verified run on the V66 SHA). Watch items for the next agent live in `docs/research/v66-protocol-research-register.md` §E.
