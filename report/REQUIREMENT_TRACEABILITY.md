# REQUIREMENT TRACEABILITY — SpeedtestServerSwarm P0 policy + V2→V9 evidence

Updated: 2026-12-10 WIB. Historical T/F/V9 evidence remains preserved; the new P0 policy requirements below supersede the old F32/T21 withdrawal statements. Statuses:
`PASS_LAB / PASS_REAL / PARTIAL / FAIL / BLOCKED /
NOT_RUN / N_A` plus `INTERMEDIATE` (working milestone toward a CONTRACT
§0.7 target, never presentable as final) and `INVESTIGATION` (proposed,
unvalidated).

**Rules**: Full PASS only when required-environment evidence exists. LAB is
not REAL. No fabricated evidence. No release claim while a mandatory gate
is open.

## Canonical correction and current gate

## P0 operator-approved policy requirements — 10 December 2026

These requirements are binding TARGETS. The audited source baseline does not yet implement them; do not mark them IMPLEMENTED or PASS until code, tests and exact-SHA CI evidence exist.

| ID | Priority | Binding requirement | Status at 2026-12-10 | Required closure |
|---|---|---|---|---|
| P0-INSTALL-01 | P0 | Dedicated-host / no-mixed-workload for every member VPS | TARGET / DOCS APPROVED | Host preflight rejects unrelated application, tenant, customer and benchmark workloads; necessary OS/management/security/monitoring/backup agents are infrastructure |
| P0-INSTALL-02 | P0 | Apply ToS to existing VPS-0/VPS-1 and require same-invocation acceptance for VPS-2/future installs | TARGET / DOCS APPROVED | Persist operator-approved current-version consent for VPS-0/VPS-1 against existing NodeIDs without prompting; future installer displays `tos-2026-12-10` before mutation and tests accept/decline; decline leaves no residual service/Agent/executor/unit |
| P0-INSTALL-03 | P0 | Install automatically enrolls; no standalone, optional enrollment or pending-unenrolled success | TARGET / DOCS APPROVED | One-invocation transactional install; verified trust + challenge enrollment; failure rolls back; no CONFIG_REQUIRED second run |
| P0-INSTALL-04 | P0 | VPS-0 is always Controller+Node; all project installations join one NetworkID | TARGET / DOCS APPROVED | Remove production controller-only/NodeActive opt-out; exactly one member record for VPS-0; no static-backend membership exception |
| P0-TOS-05 | P0 | Apply `tos-2026-12-10` to the entire single project fleet | TARGET / DOCS APPROVED | VPS-0/VPS-1 are explicitly accepted by the operator's 2026-12-10 decision; persist current-version consent against existing NodeIDs without prompting; VPS-2/future installs explicitly accept in the same invocation; legacy old records alone are not approval |
| P0-ADMIN-06 | P0 | Controller has full root-level OS administration over every project VPS, including VPS-0 itself | TARGET / DOCS APPROVED | Root-owned local executor on VPS-0 and every node; prove Controller-signed self-target execution/update/health-check/rollback on VPS-0 and remote root administration on VPS-1; OS/package updates, dependencies, project update/config, systemd, firewall/network, diagnostics, repair, recovery, reboot, rollback and arbitrary root commands/scripts |
| P0-ADMIN-07 | P0 | Secure full-root task channel | TARGET / DOCS APPROVED | Authenticated/encrypted transport; Controller-signed tasks; NetworkID/NodeID target binding; expiry; sequence/nonce replay protection; durable audit; protected/redacted output; no shared root password or unauthenticated public shell |
| P0-ADMIN-08 | P0 | Only Controller may originate host-admin tasks; peer/Guest cannot | TARGET / DOCS APPROVED | Negative tests for peer, Guest, anonymous, foreign network, wrong target, expired, replayed and revoked tasks |
| P0-ADMIN-09 | P0 | Leave/revocation disables local and remote administration | TARGET / DOCS APPROVED | Local leave disables executor immediately offline; Controller revocation blocks new tasks; queued work expires; uninstall removes executor credentials |
| P0-UPDATE-10 | P0 | Controller can perform managed OS and project updates with rollback | TARGET / DOCS APPROVED | Signed/digest-verified packages and binaries, staged rollout, health checks, rollback and auditable result |
| P0-TEST-11 | P0 | Full P0 acceptance and CI discipline | NOT_RUN | Installer matrix, privilege/security tests, migration, root executor, revocation, outage and update/rollback; every pushed SHA green; physical-host gates separately PASS_REAL |

**Supersession note:** historical T21 and F32 rows below correctly record the earlier withdrawal at their date. That withdrawal is superseded by the explicit operator-approved 2026-12-10 P0 decision; do not use those old rows as current policy.


Canonical topology: exactly one NetworkID and one project fleet; one Master Controller on VPS-0; VPS-0/VPS-1 are the only existing hosts and are operator-approved under ToS `tos-2026-12-10`; VPS-2 and future installs join automatically after same-invocation acceptance; zero or more shared Cloudflare Guest Discovery Workers. Master Discovery is the signed API served by the Controller.
Guest is not a VPS/node/daemon role, controller replica, administrator or
measurement proxy. See [roles-and-authority.md](../docs/architecture/roles-and-authority.md)
and [CONTRACT.md](../CONTRACT.md).

The approved P0 ToS target is `tos-2026-12-10`. The audited source still uses `tos-2026-11-29`, optional `--admin-authorized` and typed-only maintenance; those are implementation mismatches. The operator-approved 2026-12-10 decision supersedes the earlier F32/T21 withdrawal. Full Controller root-level administration over every project VPS, including VPS-0 itself, is now a mandatory P0 implementation gate. The project has no installed non-member host or independent-NetworkID mode.

**Current baseline (V9, 2026-12-07):** main reached the operator's
audited HEAD `2dc9d05` — but that commit's tree did NOT compile (partial
push; CI run #167 red) and was repaired by the V9 session commit
`b5c8a22`. V8 (PR #11 + live follow-up) is deployed LIVE on the VPS-0
ingress with PASS_REAL official-client evidence (recorded in
report/2026-12-07-v9-execution.md). The V9 documentation milestone
(audit matrix: report/2026-12-07-v9-documentation-audit.md) reconciled
all canonical documents. The V9 §0.7 acceptance target is OPEN
(INVESTIGATION). Earlier baselines: V6a close (docs unification, CI
all-branch coverage, flaky-test root cause — PR #6/#7/#8) per
[MASTER_PROMPT_V6A_DOCUMENTATION_AND_CI_STABILIZATION.md](../docs/context/MASTER_PROMPT_V6A_DOCUMENTATION_AND_CI_STABILIZATION.md)
and CURRENT_STATE.md. Latest published release: v1.4.0-beta.3 (VPS-2
handoff candidate). All observations are dated and must be revalidated.

## Evidence baseline

- **Audit baseline (V4 source audit)**: `main@a96ee3c211e47108b1c9fed9d7fc1e1c1eb1e4ab` (v1.3.0, CI run 46200021679 green)
- **Pre-V4 docs-only commits** (verified: each adds exactly one `docs/context/*.md` file, no source change):
  `32e74cf` (V3 prompt archive) → `757ee07` (V4 target) → `0c525af` (START_HERE) → `7a6fd31` (CURRENT_STATE checkpoint)
- **This session's work branch**: `phase-a/v4-p0-runtime`
  (F15/F16/F18 fixes + 7 regression tests; negative reproduction verified:
  6/7 tests FAIL on unfixed `7a6fd31`, ALL PASS after fixes)
- **Phase B (V4)**: branch `phase-b/v4-beta-runtime` (8 commits) merged via
  PR #3 at main `66b6d7f` (CI run 46314541098 green). Beta-prep branch
  `phase-b/beta-release-prep`: v1.4.0-beta.1 coherence (VERSION +
  daemonVersion + RELEASE_TAG pins), `templates/release.pub` trust anchor,
  pinned CI actions, docs sync. Evidence:
  `report/2026-11-29-v4-phase-b.md`.
- **V3 execution evidence**: `report/FINAL_SWARM_READINESS.md` (106 tests, 100-identity chain, installer lab, cross-build)

## T01–T18 (V2 gates, V3 semantics; retained)

| Gate | Requirement (summary) | Status | Evidence | Gap / next step |
|------|----------------------|--------|----------|-----------------|
| T01 | Clean standalone boot; controller-only/node modes; 8080-only TCP+UDP; role routes; negative anonymous requests | **PASS_LAB** | tests/e2e/daemon_swarm_test.go (controller-only: no native HI, control up, admin 401; node: native HI→HELLO + gossip on same 8080; NodeActive matrix absent/0/1/malformed→78) | Real systemd reboot/crash on real host PENDING (VPS-2 operator-gated) |
| T02 | Authorized automatic enrollment; durable identity on reboot; consent enforcement; nonce replay rejection; role forgery rejection; duplicate ID/key mismatch; revocation and leave | **PASS_LAB** | N1 replay, N2 role forgery, N3 duplicate-ID, N9 NodeID↔fingerprint, N10 revoked re-enroll, N11 endpoint-swap; consent gate fail-closed; T-A3 restart identity; daemon e2e consent via real --accept-terms | Same as T01 (real-host reboot evidence) |
| T03 | 3–5 actual processes with distinct identities/ports in isolated namespaces/hosts; authenticated peer transport; persistent gossip state | **PASS_LAB** | TestDaemonTwoNodePeerExchange (3 real processes on independent 8080 sockets, loopback-alias lab) | True netns needs privileged lab; loopback aliases used |
| T04 | ≥100 identities; exact node81→98→76→54→198 chain; bidirectional full directory convergence; no manual reseed or full mesh | **PASS_LAB** | internal/swarm/chain_test.go TestSparseChainConvergence100 (100 identities, one-record seeds, 4-hop chain + 95 extras; convergence to identical signed revision; node81 re-enrolls EXACTLY ONCE) | 100 identities ≠ 100 daemons (F23 open for real 100-instance lab) |
| T05 | Node IP/port change; controller IP change; old IP dead; stale DNS; restart; partition/merge; long-offline rejoin; simultaneous changes; unreachable last seed; no identity reset | **PARTIAL+ (V6: unreachable-last-seed path closed)** | N12 heartbeat endpoint-move under node key; long-offline recovery via durable peer cache (chain test); restart identity stability (T-A3); controller migration with old URL dead + cold restart via durable master_locator.json; forged locator never adopted; **NEW (V6/F17): total-loss recovery through VERIFIED Guest Discovery — dead seed + empty peer cache + no configured master recovers via the guest's signed document (incl. cold restart; forged documents never adopted)**; **NEW (V6/F23): 100-node controller-outage recovery 100/100 in 1.5–4.5s across repeated rounds** | Partition/merge sweeps at daemon level; simultaneous multi-node IP changes NOT run |
| T06 | Controller unavailable: native service and peer exchange remain; stale trust prevents maintenance; no new authoritative enrollment or self-promotion. Worker unavailable: same | **PASS_LAB** (upgraded from PARTIAL this branch) | **NEW: TestGossipContinuesDuringControllerOutage — REAL agent keeps gossiping with durable peer set while pending (3 heartbeat failures → pending), and across cold restart with controller still dead**; native plane independent by construction + e2e-verified (T-D4) | Worker-unavailable case partially covered (worker is discovery-only by design) |
| T07 | Independent Guest record survives cold-isolate restart/origin loss; forged/expired/stale/oversized record handled safely; optional scoped deployment; quota exhaustion; no native proxy dependency | **PASS_LAB (V6/F17 Worker substrate)** | Worker v3 on REAL workerd (Miniflare W1–W10): KV-persisted last-known-good survives cold isolates and origin death; forged signature refused + LKG kept; stale/older record refused; oversize refused; no anchor = publish fail-closed; no cached record = honest 503; per-IP rate limit; no-CF path unaffected. The Worker verifies the signed record, NOT the publishing caller's NodeID; do not claim per-node publisher authentication. | Live trust-pinned Worker, automatic installer provisioning, registration, cross-node Guest propagation and origin rollover remain open under T20/F31 |
| T08 | Historical typed project-maintenance path; not the P0 full host-administration requirement | HISTORICAL / NOT P0-COMPLIANT | The old `POST /swarm/v1/admin/ops` closed set and its audit/replay tests remain useful legacy evidence only. They do not satisfy full Controller root authority. P0-ADMIN-06..09 supersede the old action boundary and require a root-owned executor with signed target-bound tasks. | New full-root executor and real-host authorization evidence NOT_RUN |
| T09 | Signed updates: invalid signature/digest refused; valid staged update; rollback on protocol failure; crash mid-swap; version rollback/replay; concurrent requests; secret redaction | **PASS_LAB** (Phase B) | auto-update.sh role-aware signed updater; lab U-series: U2 tampered signature refused, U3 sha mismatch refused, U4 anti-rollback + `STS_ALLOW_ROLLBACK=1` operator override, U5 broken-binary rollback to last-known-good, U6 crash-mid-swap journal recovery, U8 single-flight/concurrent, U7 controller-only role update with health-only probe | Real-host update on a real VPS PENDING (operator); concurrent-requests swept via U8 flock |
| T10 | Native compatibility battery, official CLI, WS/WSS/HTTPS, UDP, ALPN, SSL properties, byte accounting; compare baseline same environment | **PASS_LAB** | battery_test (NetGauge flow, byte-exact download, inclusive upload, three-strikes, UDP loss, HTTP surface), sslprops_test (official SSL-properties semantics A–D), parity/hosttester suites; historical: host-tester 10/10 replica, official CLI gate passed v0.3.0, ALPN fix verified against production | Fresh official unmodified CLI run NOT re-performed for v1.3.0 (hosts-override runbook documented; operator runs after VPS-2 deploy) |
| T11 | Load: 100-member convergence ≤120s; recovery ≤300s; 1,000 simulated members; p50/p95/max; bytes; CPU/RSS; active peer count; ≤5% throughput regression | **PASS_LAB (V6/F23)** | 100 REAL daemons: convergence 6.1s (p50 5.5s/p95 6.1s/p99 6.1s), controller-outage recovery 100/100 in 1.5–4.5s; 1000-identity production-path stress (enroll p50 2.8ms; 269KB signed snapshot apply p50 3.4ms/p95 3.7ms); RSS avg ~13.7MB/daemon, state disk 3.4MB; throughput: server CPU-per-byte overhead 0.4% (worst 4.1%) ≤5% via interleaved A/B matched-baseline rounds (raw Mbps delta on the saturated 2-CPU sandbox reported honestly); rev-skip optimization applied from measurement | Real-host load with real network paths PENDING (operator deploys VPS-2) |
| T12 | Fault/security: message loss, jitter, duplicate/out-of-order, clock skew, corrupt state, disk full, malformed/large inputs, race, unauthorized route, key rotation, malicious peer, controller/Guest outage, network partition; bounded resources | **PARTIAL** | N-suite + race detector on full suite (incl. e2e daemons) + fuzz seeds + malformed-field rejections + disk-full simulation (N13) + clock-skew (N12) + **NEW: F18 replay/out-of-order tests + forged locator test** + **Phase B: directive negative suite (foreign signature, wrong-node, unknown action, replayed OpID, command-like action 400, fail-closed admin route) + functional-probe negatives (500, closed port)** | Not exhaustive adversarial sweeps; key rotation not tested |
| T13 | Real authorized multi-VPS validation; 24h lab soak; production stability gate from runbook (7 days where specified) | **BLOCKED** | Not applicable in lab | VPS-2 NOT deployed (operator installs after safe RC handoff); real multi-VPS + soak requires authorized access; never fabricate elapsed time |
| T14 | Clean repository; truthful docs; release/installer idempotency; migration and rollback; operator runbook and signed evidence; production gate explicit | **PARTIAL** | Tree clean of artifacts; full suite green; P0 code set COMPLETE and MERGED to main (Phase A + Phase B, PR #3 @ 66b6d7f); CI covers all gates with pinned actions; traceability/CURRENT_STATE/README/CONTRACT synced (beta-prep commit) | Signed manifest + basic SBOM + provenance notes ship with the v1.4.0-beta.1 prerelease; remaining F20 ceremony (offline root rotation, full provenance/reproducible-build program) OPEN (operator-gated); real-host idempotency/reboot PENDING (operator) |
| T15 | Dedicated-host declaration; explicit durable identity-bound consent; revocation; current ToS migration and full Controller root authority | HISTORICAL BASELINE / SUPERSEDED | The old `tos-2026-11-29` consent and optional `--admin-authorized` typed-maintenance flow are historical implementation evidence only. P0 ToS `tos-2026-12-10` requires same-invocation acceptance and full Controller root authority on dedicated member hosts. | P0-TOS-05 and P0-ADMIN-06..09 remain TARGET / NOT_RUN |
| T16 | NodeName/NodeAddress/NodeCity/NodeProvince/NodeCountry parsed/validated/persisted; authorized dashboard map-ready inventory; exact address protected from public snapshot/gossip; no fake geocoding | **PASS_LAB** | N14/N6 + e2e: five exact-name fields parsed/validated, coarse fields in member records, exact NodeAddress ONLY in durable protected inventory (admin-auth route), never in snapshots/gossip; registry + inventory survive restart | — |
| T17 | Historical config-first/two-invocation installer; current one-invocation consent + automatic membership installer | HISTORICAL / NOT P0-COMPLIANT | L1-L10/U0-U8 evidence proves only the previous installer behavior, including `CONFIG_REQUIRED`, second-run acceptance and pending enrollment. P0 replaces that UX with one invocation, ToS acceptance, dedicated-host preflight, automatic enrollment and rollback on failure. | P0-INSTALL-01..04 acceptance matrix NOT_RUN |
| T18 | UAEG existing development services/ports/config and authorized access remain intact before/after; controller can use existing authorized UAEG connection for harmless diagnostic on designated hosts; no secret leakage; no node/Guest access to administration credentials; separate clean 8080-only test without UAEG | **PARTIAL** (continuity by non-interference; no diagnostic performed) | No UAEG access attempted or made (VPS-0/1 untouched — continuity preserved); clean 8080-only node path proven without any UAEG dependency | Authorized non-disruptive UAEG diagnostic NOT demonstrated; requires operator-supplied authorized channel (BLOCKED — no credentials available to this session) |

## F01–F31 (historical findings; F32 withdrawal superseded 2026-12-10)

| ID | Sev | Finding (summary) | Status | Evidence / disposition |
|----|-----|-------------------|--------|------------------------|
| F01 | P0 | Hardcoded consent; no durable ToS record | **FIXED / PASS_LAB** | `internal/consent`: durable, identity-bound, version-pinned record; agent enrolls only after RequireConsent; source constant and current ToS both use `tos-2026-11-29`; no ToS migration is required or authorized by V7 |
| F02 | P0 | Nil trust/signer in supposedly active authority | **LARGELY FIXED (V3)** | Controller signer generated/loaded durably (0600, mode-checked); no-signer serves 503 (N16); distinct release signer key; nodes pin STS_TRUST_PUB. REMAINING GAP (documented): offline root-of-trust hierarchy + client-cert control transport (F20 scope) |
| F03 | P0 | NodeID not checked against fingerprint; metadata not bound to signature; existing records overwritten on re-enroll | **FIXED (V3)** | NodeID==fingerprint(PubKey); full-metadata binder; single locked section; revoked re-enroll rejected; cap only for new members |
| F04 | P0 | Persistence errors ignored; enrollment acknowledged despite failed writes | **FIXED (V3)** | saveMembers/Inventory return errors; enroll not acknowledged + rolled back on write failure (N13); corrupt registry refuses startup |
| F05 | P0 | No heartbeat update, external reachability or health state machine | **FIXED (V3)** | Signed heartbeats (skew ≤300s), durable LastSeen, health sweeper, bounded reachability probes. **V4 (this branch)**: replay-safe (F18), role-aware probe |
| F06 | P1 | Gossiper unused in network loop; no P2P independent transport or long-offline chain; merge accepts unsigned records | **LARGELY FIXED (V3)** | Gossiper in real runtime loop; envelopes verified before application; durable peer cache; advances() counting fix; node mux serves gossip; anchor required for P2P |
| F07 | P1 | Manifest verification incomplete; no verified manifest flow or IP/port auto-detection/recovery | **PARTIAL** | MasterAPI travels inside signed snapshots (T04/T03 evidence). **V4 (this branch)**: dynamic verified locator adoption implemented (F16). Endpoint auto-detection not implemented |
| F08 | P1 | Worker: fixed SWARM_ORIGIN proxy; no durable independent signed cache | **REWRITTEN (V3)** | Discovery-only signed-cache guest; proxy lanes + direct-edge lanes REMOVED (hybrid frozen). (Stale pre-V6 remnant removed 2026-12-07: "V4 F17 open … volatile Map" — F17 closed at lab level by V6 substrate + V7b closure, see the F17 row. Live Worker deployed, TRUST_PUB pinned/verified.) |
| F09 | P0 | Installer: env truncation; no config-first pause; no controller/node separation; STS_DISCOVERY not wired | **FIXED (V3)** | Full config-first flow (T17); STS_* canonical env + legacy mapping; role separation; NodeActive absent default |
| F10 | P1 | Unit lifecycle: no reboot/crash verification; clean exit not restarted | **PARTIAL (V3)** | Unit contract written (Restart=always, RestartPreventExitStatus=78, non-root, hardened); lab shim proves enable/start/no-restart semantics. REAL reboot/crash-loop evidence PENDING a real host |
| F11 | P0 | No authorized controller admin adapter or demonstrated owner-authorized project maintenance | **PARTIAL (V4 Phase B)** | Controller admin adapter implemented as typed `POST /swarm/v1/admin/ops` (operator bearer, fail-closed) with signed directives and audit. This is project-service maintenance, not general root access. MANAGED_READY is not claimed until real-host typed-maintenance authorization is demonstrated. |
| F12 | P2 | No physical metadata parsing, schema, map-ready admin inventory or readable NodeName display | **FIXED (V3)** | T16 evidence (five exact-name fields, coarse+protected inventory, durable) |
| F13 | P1 | auto-update.sh: no monotonic version check, expiration/target/platform binding or crash-consistent transactional swap | **CLOSED via F19 (V4 Phase B)** | The F19 rewrite carries monotonic anti-rollback, arch binding, crash-consistent transactional swap + journal recovery; the CONTRACT anti-rollback claim is reconciled (F24). See F19 row for full evidence |
| F14 | P1 | CI narrow; tracked artifacts; docs stale | **FIXED (V3)** | Artifacts removed; CI full coverage (unit+e2e+race+installer+worker+cross-build); README/CONTRACT/ToS current; no credentials in repo (verified by scan) |
| F15 | P0 | Agent: 3 heartbeat failures → pending → pending path only enrolls and sleeps, **skips periodic gossip**; initial pending/restart cannot use peer chain independently | **FIXED (this branch)** | Run() rewritten with INDEPENDENT control schedules (enroll/heartbeat/sync/gossip each own timer); gossip runs in EVERY state (pending/restart included) from durable peer cache. Negative regression test FAILS on baseline, PASSES after fix: `TestGossipContinuesDuringControllerOutage` (controller dies → agent pending → gossip continues + cold restart with controller still dead → gossip continues from durable cache). **Phase B residual CLOSED**: Run() rewritten to FOUR independent per-activity loops (enroll/heartbeat/sync/gossip each own timer) — slow enroll/gossip can no longer starve heartbeat/sync. Negative reproduction on baseline `0b84f8a`: `TestHeartbeatNotStarvedBySlowController` FAILS (0 syncs in 3s with a 2s heartbeat handler); PASSES on fix (>=6) |
| F16 | P0 | Static controller seed; dynamic locator adoption/persistence | **PASS_LAB (V7b 6 Dec)** | V6 passive groundwork + V7b closure: INDEPENDENT durable locator_revision (locator.json, atomic persist-before-publish), all-ingress adoption through the Agent's single verified apply (inbound gossip included — NodeMuxApplier), bounded fallbacks, announcement expiry honored, durable master_locator.json with full locator state. 12 real-daemon migration tests (v7b_locator_test.go) + 100-daemon scale-lab migration phase (100/100 applied + 100/100 acked in 2.2s). Legacy membership-revision fallback preserved for old envelopes. |
| F17 | P1 | Worker cache, publish and node Guest bootstrap | **CLOSED-LAB (V6 substrate + V7b closure)** | Worker v3 KV persistence, signed `POST /publish`, freshness/monotonicity/rate limits and GuestBootstrap consumer have workerd + Go lab evidence. The Worker verifies the controller-signed record, not the caller's NodeID. Full provisioning/registration/propagation/origin rollover CLOSED at lab level by V7b (see F31/T20): installer `guest-provision.sh` (local-only credentials), authenticated registration route, signed Guest-list propagation in snapshots, Worker origin rollover, fail-closed anchorless refresh. The live Worker has TRUST_PUB pinned and serves verified discovery (the earlier pre-deployment 503 observation is superseded). |
| F18 | P0 | Signed hb Seq sent but NO persistent acceptance high-water check; 300s skew alone does not prevent replay; hardcoded healthy; TCP-only probe; heartbeat gated by gossip interval; write failure mutates in-memory state and can return misleading status | **FIXED (this branch)** | Controller: durable per-member seq high-water in members.json (`hb_high`); heartbeat at/below high-water rejected as "stale or replayed heartbeat sequence" regardless of skew bound and across controller restarts; transactional rollback on persist failure (endpoint not moved, LastSeen not refreshed, rejected seq reusable); role-aware probe (controller-only members not native-probed). Agent: request sequence persisted before each signed request (`agent_seq.json`) — restarting node continues above controller's high-water. Tests: `TestHeartbeatReplayRejected` (same-seq replay with fresh At+re-signature rejected), `TestHeartbeatHighWaterSurvivesControllerRestart` (replay still rejected after controller restart), `TestHeartbeatPersistFailRollsBack` (persist failure → not acknowledged + in-memory rolled back + rejected seq reusable), `TestHeartbeatSeqDurableAcrossRestart` (agent restart → next seq above pre-restart high-water). **Phase B residual CLOSED**: honest `selfHealth()` (draining|degraded|healthy; hardcoded "healthy" removed) + FUNCTIONAL controller probe (`GET {endpoint}/swarm/v1/health` must answer ok; TCP-dial-only removed). `TestProbeFunctionalHealth`: ok=true, 500=false, closed-port=false |
| F19 | P0 | auto-update.sh references legacy /opt/speedtestserver/speedtestserver and speedtestserver.service; current installs use /opt/speedtestserver/bin/speedtestserver, /opt/speedtestserver-node/bin/speedtestserver, speedtestserver-node.service; native HI probe fails controller-only by design; Contract claim of anti-rollback conflicts with source | **CLOSED-LAB (V4 Phase B)** | auto-update.sh rewritten as the ONE role-aware updater (both layouts + legacy migration read): openssl-ed25519 signed manifest {version,arch,sha256,url,signature} vs `trust/release.pub`, arch binding, monotonic anti-rollback (+ explicit `STS_ALLOW_ROLLBACK=1`), single-flight flock, transactional staged/swapped/committed journal with crash recovery, last-known-good restore, role-specific functional probes (controller=health-only; node=health+native HI), `installed_version` authority. Lab U0–U8 ALL PASS. **V6/F27**: strict SemVer 2.0.0 precedence replaces `sort -V` (42-case table; beta.1<beta.2<1.4.0; malformed rejected; equal-version no-op re-verifies the installed digest against the signed manifest). Real-host update on VPS PENDING (operator). Contract claim reconciled (F24) |
| F20 | P0 | v1.3.0 release asset list has binary + checksums only; core fetched from tag then executed without independent verification; no signed manifest | **CLOSED-LAB for the install/update chain (V6/F26); ceremony remainder operator-gated** | Full chain: REVIEWED LAUNCHERS pin the core sha256 (tampered core refused, never executed — K9); core embeds the release anchor + updater pin; binary bound to an Ed25519-SIGNED per-arch manifest (version=tag, arch=host, digest=bytes — tampered binary + matching sidecar refused, K2); rerun revalidates against ROOT-OWNED trusted manifest, repairs from the verified channel or fails CLOSED (K6/K7); updater bytes pinned (K8). Release signer ROTATED to keypair #5 at the v1.4.0-beta.3 release-prep commit `1c2020e` (public `templates/release.pub`, DER SHA-256 f60952f1…c727, controller-independent; private half off-repo with the operator; same sandbox-custody caveat as #4 — offline rotation ceremony before production-final remains required). v1.4.0-beta.3 kit: deterministic double builds, signed manifests, SBOM, provenance notes, SHA-pinned CI actions. REMAINING (operator-gated): offline root ceremony before production-final; SLSA attestation; full reproducible-build program |
| F21 | P0 | Installer: chowns BINDIR to service user; unit grants WORKDIR write; existing binary kept without revalidation; preflight checks only tcpPorts; loopback HTTP probe not service-specific; failure handler can remove updated unit rather than restore prior one | **CLOSED-LAB (V4 Phase B)** | install-core.sh: root-owned executable/config (.env 0600 root / properties 0644 daemon-readable / bin 0755 root); unit `ReadWritePaths=${STATE}` only (no WORKDIR write); existing-binary sha256 revalidation on rerun; transactional unit update (prior unit snapshotted + restored on failure); unreadable TLS pair = CONFIG_INVALID before mutation; role-specific post-install verification (node: native HI); release channel install (auto-update.sh + trust anchor); optional `--auto-update` timer (opt-in); uninstall removes release channel + timers. Lab L9/L10 PASS. Real-host evidence PENDING (operator deploys VPS-2) |
| F22 | P0 | Legacy typed project-maintenance operations | HISTORICAL / INTERMEDIATE; superseded by P0 | The typed `POST /swarm/v1/admin/ops` path is retained as historical evidence but is insufficient for the approved full-root Controller authority. P0 requires a secure root-owned executor and arbitrary root-level maintenance tasks within member scope. | P0-ADMIN-06..09 NOT_RUN |
| F23 | P1 | 100 identities over HTTP is not 100 real daemons; snapshot/registry full rewrites per heartbeat may produce O(N²); no measured resource/throughput metrics | **CLOSED-LAB (V6)** | tests/scale/scalelab: 100 REAL daemon processes (CGO_ENABLED=0 release config, production consent path) + controller on real sockets. Convergence 6.1s for 100 members (target ≤120s; p50 5.5s/p95 6.1s/p99 6.1s); controller-outage recovery 100/100 nodes in 1.5–4.5s (target ≤300s); resource metrics RSS avg ~13.7MB/daemon (1.37GB total), state disk 3.4MB. Throughput: interleaved A/B matched-baseline rounds; F23 VERDICT metric = server CPU-ns per byte under identical fixed-duration load: 0.204 vs 0.205 ms/MB = 0.4% overhead (worst observed 4.1%) ≤5% target MET; raw Mbps delta on the saturated 2-CPU sandbox with 100 daemons (28–30%) reported honestly as the other daemons' CPU demand, not the node's own regression. 1000-identity stress through PRODUCTION paths: real HTTP enrollment p50 2.8ms, 269KB signed snapshot, verified apply p50 3.4ms/p95 3.7ms. Measured-bottleneck optimization: snapshot_rev/skip-identical-apply (heartbeat + gossip). Evidence: report/2026-12-05-scale-lab-f23.json (two consecutive ALL-TARGETS-MET runs); reproducible via `bash tests/scale/run.sh` (CI job `scale-lab`) |
| F24 | P1 | README/CONTRACT claims gossip continues during outage inconsistent with agent loop (pre-fix); anti-rollback claim conflicts with updater; status distinction LAB/REAL/OPEN/BLOCKED; stale operational instructions | **CLOSED (V4 Phase B)** | Gossip-during-outage claim TRUE (F15 fixed both phases). Anti-rollback claim now matches source (F19 closed — monotonic + explicit override; CONTRACT §9 updated). Status distinctions LAB/REAL/OPEN/BLOCKED explicit in this matrix + evidence reports + CURRENT_STATE; README/CONTRACT synced with typed maintenance, updater contract, installer privilege model, admin ops route (beta-prep commit) |
| F25 | P2 (new, this session) | VERSION file stale at `1.2.0` while release v1.3.0 published and main.go `daemonVersion = "1.3.0"` | **FIXED (this branch)** | VERSION → `1.3.0`; v1.4.0-beta.1 bumps VERSION + daemonVersion + installer RELEASE_TAG pins + git tag TOGETHER (coherent, verified in beta-prep). SemVer: behavior additions → 1.4.0 final after beta acceptance |
| F26 | P0 (V5 audit) | First install fetches the binary + same-channel sha256 only; signature verification was updater-only; a tampered binary with a matching sidecar passes; the hash recorded in daemon-writable state is not a trusted root; the launcher executes the downloaded core without independent verification; updater/anchor download failures tolerated | **CLOSED-LAB (V6)** | Full chain (see F20 row): launcher CORE_SHA256 pin (K9: tampered core refused, never executed); embedded anchor + UPDATER_SHA256 pin (K8); signed-manifest binary verification with version/arch/digest binding (K1–K5); rerun revalidation against the ROOT-OWNED trusted manifest with verified-channel repair (K6/K7); updater/anchor failures now FATAL. tools/release-pin.sh injects the pins per release (updater→core→launcher, no cycles). 94 lab checks ALL PASS |
| F27 | P0 (V5 audit) | auto-update.sh used `sort -V`: 1.4.0 sorts BEFORE 1.4.0-beta.1 — beta→final upgrade refused, final→beta could be accepted; malformed versions never rejected | **CLOSED-LAB (V6)** | Strict SemVer 2.0.0 comparator (semver_split/semver_cmp/semver_pre_cmp) per spec §11: numeric core fields, prerelease<release, numeric-identifier comparison, numeric<alphanumeric, shorter-set-lower, build metadata ignored; malformed versions (leading zeros, empty identifiers, wrong shape) rejected fail-closed on BOTH manifest and installed sides; equal-version no-op re-verifies the installed binary digest against the signed manifest (tamper detection). 42-case table (tests/installer/semver_test.sh) + U-series through the new comparator |
| F28 | P0 (V5 audit) | Controller deleted the persisted pending op on DELIVERY — a lost HTTP response lost the command; delivered≠applied in the audit; IssuedAt never checked as expiry; agent persisted drain state best-effort after applying | **CLOSED-LAB (V6)** | pendingOp kept until the node's SIGNED `applied_op` ack (heartbeat binder); expiry bound 15min with audit `expired`; supersede with audit when a newer directive for the same node is queued; audit lifecycle queued→delivered→applied; agent: durable application BEFORE ack (maintenance.json rollback on persist failure — fail-visible), ack survives cold restarts (idempotent), expiry + wrong-node + replay refusals. Tests: pending-until-ack-across-restart (e2e), durable-rollback (disk-failure simulation), expiry/supersede (controller), idempotent repeat-ack |
| F29 | P0 (V5 audit) | validEndpoint checked only "URL has host" (any scheme/port/userinfo; private/metadata IP literals admitted); probe followed redirects + ignored HTTP status; selfHealth reported healthy from enrollment alone; nextSeq persisted outside the lock with ignored errors | **CLOSED-LAB (V6)** | EndpointPolicy: strict daemon default (http/https, explicit port in the allowed set — 8080 + STS_EXTRA_ENDPOINT_PORTS, no userinfo/query/fragment, private/loopback/link-local/CGNAT/unique-local/metadata literals rejected; loud lab allowance STS_ALLOW_PRIVATE_ENDPOINTS=1); probe: no redirects + HTTP 200 required + dial-time RESOLVED-IP SSRF guard + bounded concurrency semaphore; selfHealth = enrolled AND native.Ready() (real listener state, wired from the native server); nextSeq serialized under the agent mutex with fail-visible error + counter rollback (request NOT sent on persist failure). Tests: 24-case policy table, enroll/heartbeat enforcement + no-endpoint-move, redirect/500 probe rejection, honest native signal over real heartbeats (degraded→healthy transitions), concurrent-sequence uniqueness + durable-file integrity, disk-failure fail-visible. BONUS fixes: controller+node self-record sweeper decay; CI push trigger (was a plain YAML string since the first commit) |

## V7 operator clarifications and acceptance gates — 6 December 2026

These requirements extend V6 without discarding its tested work. The
canonical role/authority correction supersedes conflicting V7 wording.
The historical F32/T21 withdrawal is superseded by the explicit operator-approved 2026-12-10 P0 decision: full Controller root-level administration is mandatory for enrolled dedicated hosts.

### Active acceptance tests

| ID | Requirement | Status at this checkpoint | Required evidence |
|---|---|---|---|
| T19 | Controller domain/IP change and manual force re-announcement: preserve signer/NetworkID; independent monotonic locator_revision; preflight; signed publish; direct bounded push; real daemon transitive gossip; Guest publication; durable node apply/ack; truthful dashboard/API health and coverage | **PASS_LAB (V7b 6 Dec)** | Announce API with mandatory preflight (DNS/public/TLS/same-signer+NetworkID discovery check, no redirects, no skip), durable persist-before-publish, bounded direct push (8-way), Guest publication, audit; locator-only changes advance the revision with NO membership change; signed heartbeat LocatorRev ack with truthful per-member status coverage; 12 real-daemon tests: same NetworkID+signer after relocation, force re-announce same URL, direct push, 4-hop real-daemon sparse-chain transitive propagation (measured), cold restart retains locator, long-offline recovery via peer, fallback failover, forged/foreign/stale/equal-conflict/expired/unsafe refused, no-trusted-path honest offline, 401/400 admin auth; 100-daemon scale-lab phase 100/100 applied + 100/100 acked in 2.2s (<=120s); 1000-identity stress unchanged (p95 3.9ms). Real-host VPS-0 deployment = operator gate (T22). |
| T20 | Guest URLs automatically learned/shared by every node and approved Worker; Worker origin follows newest verified controller locator; optional installer provisioning from any authorized node; authenticated/auditable registration; cached Guest never claims Controller online | **PASS_LAB (V7b 6 Dec)** | Signed Guest-list propagation through Snapshot/P2P verified by real-daemon tests (announced list learned with NO STS_GUEST_BOOTSTRAP, durable across restart, used for relocation recovery; cross-guest fan-out); Worker origin rollover + bootstrap death + cold isolate on REAL workerd (W12); origin refresh fails closed without anchor (W11) and validates NetworkID/freshness/expiry/monotonic revision (W13-W16); Agent consumer validates NetworkID/freshness/expiry/revision before adopting master_api (GP3); authenticated/auditable registration route POST /swarm/v1/admin/guests (approve/revoke, persist+re-announce, 401/400); optional installer/guest-provision.sh with LOCAL-only credentials + fail-closed validation (dry-run, missing trust/origin/credentials refused); no-CF path unaffected. Live Worker TRUST_PUB pin + live deployment = operator actions (optional). |
| T21 | Mandatory Controller root-equivalent authority on dedicated nodes | HISTORICALLY WITHDRAWN; SUPERSEDED 2026-12-10 | The earlier withdrawal is historical. The operator has now explicitly approved full Controller root-level administration as mandatory P0 policy; see P0-ADMIN-06..09. |
| T22 | Pre-VPS2 real-host qualification: validate VPS-0 and VPS-1 using operator-authorized credentials; verify domain/TLS/8080, signer/NetworkID, Guest trust and official Ookla behavior; protect UAEG and VPS-1 production | **COMPLETE (V7b + 6 Dec continuation; PASS_REAL)** | VPS-1 read-only qualification COMPLETE via operator-authorized UAEG (0 modifications): Debian 13 amd64; speedtestserver.service = PARENT repo native daemon (not the Swarm controller, not enrolled, empty registry — untouched); *.lumajangnetworks.my.id TLS valid to 2027-01-08; UAEG 3902 protected; REAL official Ookla CLI 1.2.0.84 (sha256-verified) non-publishing runs through hosts-override: server 66281 EXIT=0 462.3/152.9 Mbps ping 62.8ms loss 0.39% persisted=false; server 48532 EXIT=0 488.1/78.6 Mbps persisted=false. VPS-0: controller DEPLOYED AND LIVE since the 6 Dec continuation session (signed discovery 200, locator_rev 2) and the V8 distribution ingress is LIVE on it (NodeActive=1, static backend VPS-1:8080); UAEG untouched. Fresh sandbox re-verification (V10 session, 2026-12-07): /swarm/v1/health OK over HTTP (HTTPS not active on 8080 — templates corrected accordingly), signed discovery serves network net-cab5e1b2 master_api http://…:8080 locator_rev 2, VPS-1 native surface alive. |
| T23 | Every pushed development commit has a GitHub Actions run and reaches green before next milestone; no CI bypass or branch-filter holes | **V6a REPAIRED** | Push trigger is all-branches (`["**"]`, PR #8, run 47641633475/47641688933 green). Historical flaky failures 47612205577/47616058141 were test-side TempDir-vs-agent-lifecycle races, root-caused and fixed by the `runAgent` join helper (PR #7, runs 47640278339/47641020036 green). V6a merge chain green on every exact SHA (post-merge main runs 47639722774, 47641497110, 47647405106). Keep CI enforcement intact. |

### Active findings

| ID | Priority | Finding | Required closure |
|---|---|---|---|
| F30 | P0 | (closed 6 Dec V7b) WAS: passive MasterAPI in snapshots; no force-announce route; no independent revision; inbound NodeMux did not update the Agent locator. | CLOSED-LAB (V7b): durable independent locator_revision + announce/status operator routes + all-ingress Agent adoption + direct push + Guest publication + signed ack + truthful coverage; 12 real-daemon tests + 100-daemon scale-lab phase. Evidence: v7b_locator_test.go, scalelab [8/8], W-series. |
| F31 | P1 | (closed 6 Dec V7b) WAS: static Guest lists, fixed SWARM_ORIGIN, unverified origin refresh, incomplete consumer validation, no installer provisioning. | CLOSED-LAB (V7b): guest list in SnapshotDoc + agent adoption + durable persistence; Worker origin rollover + full validation + fail-closed-without-anchor (W1-W16 on real workerd); agent consumer full policy; POST /swarm/v1/admin/guests authenticated registration (persist+re-announce); installer/guest-provision.sh optional provisioning with local-only credentials. Live pin/deployment = operator-optional. |
| F32 | — | Previous V7 draft incorrectly introduced unapproved root-equivalent authority. | HISTORICAL WITHDRAWAL SUPERSEDED 2026-12-10: the operator has now approved full Controller root-level authority and ToS `tos-2026-12-10` as mandatory P0 requirements. See P0-ADMIN-06..09. |

## V8 requirements — single-session multi-node distribution (owner decision 2026-12-07, CONTRACT §0.6)

| ID | Requirement | Status | Evidence |
|---|---|---|---|
| F33 | One unmodified official-client session served by multiple physical nodes within one pinned endpoint: protocol-aware ingress gate (request/response HELLO handling), per-connection classification (control/loss/UDP stay local), weighted RR over local+remote backends, LOCAL terminal fallback, live per-backend byte attribution, TCP half-close propagation | **PASS_REAL (2026-12-07), INTERMEDIATE per CONTRACT §0.7** | Lab: two real daemons with per-node attribution (distributor_test.go, PR #11 @ `40aeebe`, CI 47759913227/47759921347 green at `3d251ee`). LIVE: VPS-0 ingress + VPS-1 static backend, official Ookla CLI 1.2.0.84 non-publishing, 5 distributed sessions EXIT=0, persisted=false, loss 0.33%; VPS-0 metrics 39 measure→remote (DL 15–23 MB/conn, UL ~117 MB/conn) + 38 measure→local + 128 control→local; VPS-1 `ss` capture 7+ concurrent ESTABLISHED conns from the ingress egress IP while the client connected only to VPS-0. Evidence recorded in report/2026-12-07-v9-execution.md (transcribed from commit `2dc9d05`, whose message was the only prior record). Bound: all remote payload transits the ingress (DL 486→151 Mbps; UL 156→226 Mbps +45%). |
| F34 | Real measured capacity reporting: signed heartbeat `capacity_dl`/`capacity_ul` populated from EWMA over real native byte counters (incl. relayed traffic); controller-side member capacity persistence + swarm-derived backend weights | **PASS_LAB**; live population observed on VPS-0 (metrics JSONL + DistStats) | capacity_test.go, selfcapacity_test.go, distribution_test.go (PR #11); live VPS-0 journal shows distribution enabled + capacity fields flowing (V8 session record) |

**V8 live-proof defects (honest, repaired by V9):** the follow-up commit
`2dc9d05` pushed an incomplete tree (server.go + tests on the old
distributor API → main did not compile; CI #167 red) and its claimed new
gate tests were partially lost in transport; repaired by `b5c8a22`
(adapted tests + compile fix; local suite + race green).

## V9 acceptance gates — true distributed payload (owner decision 2026-12-07, CONTRACT §0.7)

| ID | Requirement | Status | Required evidence (all with unmodified official clients; LAB and REAL labeled separately; NO-GO if unmet) |
|---|---|---|---|
| V9-A1 | ≥2 physical nodes contribute actual DL payload bytes in one session | **PASS_LAB (C-1 ECMP lab, 2026-12-07)** | GREEN CI evidence: run 47855170573 at main 253eefc (v9-lab job, 2026-12-07): attempt 1 EXIT=0 dl=113653.1Mbps ul=90647.5Mbps persisted=false; node1 conns=4230 dl=38624MB ul=96736MB (nic rx 97047MB/tx 38609MB); node2 conns=2293 dl=38304MB ul=35072MB (nic rx 35205MB/tx 38272MB); client totals 76.66GB DL / 131.75GB UL == node sums (no inflation). Earlier V10 connection-level pre-proof: local node 58 GB DL + remote VPS-1 113 MB DL in one session (report/2026-12-07-v10-execution.md §3) |
| V9-A2 | ≥2 physical nodes contribute actual UL payload bytes in one session | **PASS_LAB (C-1 ECMP lab, 2026-12-07)** | GREEN CI evidence: run 47855170573 at main 253eefc (v9-lab job, 2026-12-07): attempt 1 EXIT=0 dl=113653.1Mbps ul=90647.5Mbps persisted=false; node1 conns=4230 dl=38624MB ul=96736MB (nic rx 97047MB/tx 38609MB); node2 conns=2293 dl=38304MB ul=35072MB (nic rx 35205MB/tx 38272MB); client totals 76.66GB DL / 131.75GB UL == node sums (no inflation) |
| V9-A3 | Per-node bytes measured independently | **PASS_LAB (C-1 ECMP lab, 2026-12-07)** | Per-node metrics JSONL (dl_done/ul_done per connection, by source IP) + per-node NIC interface counters, both archived in the run's v9-ecmp-lab-evidence artifact; GREEN CI evidence: run 47855170573 at main 253eefc (v9-lab job, 2026-12-07): attempt 1 EXIT=0 dl=113653.1Mbps ul=90647.5Mbps persisted=false; node1 conns=4230 dl=38624MB ul=96736MB (nic rx 97047MB/tx 38609MB); node2 conns=2293 dl=38304MB ul=35072MB (nic rx 35205MB/tx 38272MB); client totals 76.66GB DL / 131.75GB UL == node sums (no inflation) |
| V9-A4 | Client completes; semantics + packet-loss coherence preserved | **PASS_LAB (C-1 ECMP lab, 2026-12-07)** | Official CLI EXIT=0 + persisted=false in BOTH the single-path baseline (A0: node1 81.6GB DL/139.9GB UL) and the ECMP session; loss figure within the honest band vs baseline; GREEN CI evidence: run 47855170573 at main 253eefc (v9-lab job, 2026-12-07): attempt 1 EXIT=0 dl=113653.1Mbps ul=90647.5Mbps persisted=false; node1 conns=4230 dl=38624MB ul=96736MB (nic rx 97047MB/tx 38609MB); node2 conns=2293 dl=38304MB ul=35072MB (nic rx 35205MB/tx 38272MB); client totals 76.66GB DL / 131.75GB UL == node sums (no inflation) |
| V9-A5 | No single node forwards all remote payload | **PASS_LAB (C-1 ECMP lab, 2026-12-07)** | C-1 topology has NO relay daemon; per-node NIC bounds asserted: node1 nic=135656.6MB vs own-served=135360.0MB, node2 nic=73476.7MB vs own-served=73376.0MB (each node's NIC carries ~its own payload only); router ns = fabric, labeled honestly; V8 ingress-relay remains the INTERMEDIATE fallback |
| V9-A6 | No result inflation / no hidden bottleneck | **PASS_LAB (C-1 ECMP lab, 2026-12-07)** | Client-computed totals (76.66 GB DL / 131.75 GB UL) equal the SUM of per-node served bytes (38624+38304 MB DL; 96736+35072 MB UL) — no synthetic capacity; every attempt recorded (attempt 1 sufficed) |
| V9-A7 | CPU + NIC utilization recorded; aggregate + per-node throughput reported | **PASS_LAB (C-1 ECMP lab, 2026-12-07)** | Per-node NIC rx/tx counters recorded per attempt (see A1/A2 numbers); aggregate + per-node throughput reported (113.7/90.6 Gbps aggregate; per-node MB in the verdict lines); netns cannot isolate /proc/stat — host CPU is the lab's honest limit, recorded as such |
| V9-A8 | Scale runs add physical nodes where possible | **NOT_RUN (lab topology = 2 nodes)** | The netns lab is 2-node; ≥3 nodes and the real-anycast/L4-VIP pilot are operator-gated (paid dependency decision) — C-1 lab evidence removes the protocol-risk blocker, not the provider decision |

Framework: docs/architecture/distributed-data-plane-research.md
(candidates: anycast/ECMP VIP, provider L4 with DSR, LVS-DR/IPIP/eBPF
with direct return, loss-channel pinning). V8 stays
the working fallback until a replacement passes V9-A1..A8.

## V10 findings — production-beta execution session (2026-12-07)

| ID | Priority | Finding | Status | Evidence |
|---|---|---|---|---|
| F35 | P0 | Trust bootstrap (V10 §6.4): STS_TRUST_PUB shipped as a commented-out template line — managed nodes silently install without the controller anchor, P2P gossip off by default; no verifiable bootstrap path | **CLOSED-LAB (V10)** | Controller discovery envelope now carries `signer_pub` (internal/control/api.go; bootstrap_test.go — signature self-verification + tamper refusal). Installer `bootstrap_trust_anchor`: manual STS_TRUST_PUB > verified fetch (TLS on https, loud warning on http, Ed25519 signature over payload_b64, master_api binding, expiry check, DER-SHA256 fingerprint printed) > CONFIG_INVALID fail-closed. Lab: L4 asserts auto-pin == controller signer + ENROLLED with gossip; B-series negatives (unreachable controller, corrupted signature, master_api mismatch, pre-V10 controller) all refused fail-closed. STS_TRUST_BOOTSTRAP=off is the loud lab-only hatch. Live VPS-0 (pre-V10 binary) does not yet serve signer_pub — manual pin remains the documented path until the operator updates VPS-0 |
| F36 | P1 | Controller endpoint templates said `https://speedtest.yapsidarussalam.or.id:8080` while the live controller serves HTTP (verified 2026-12-07: HTTPS handshake refused "wrong version number"; the signed discovery doc itself advertises `master_api: http://…:8080`) — fresh installs would point nodes at a dead TLS endpoint | **FIXED (V10)** | templates/env.node, templates/env.controller, .env.example now ship `http://…:8080` with a dated note to switch to https:// when the operator enables the TLS pair in OoklaServer.properties |
| F37 | P2 | Accidental 9.9 MB non-stripped `scalelab` build binary committed at repo root (debug info, mode 775; .gitignore only covered tests/scale/scalelab/scalelab) | **FIXED (V10)** | Removed from the index; .gitignore broadened (`/scalelab`) |
| F38 | P1 | Documentation drift after the V9 milestone: architecture.md §6 still carried the pre-V8 "unsupported" verdict (the V9 fix was claimed in F-11/commit 52865f2 but never applied), README §0 Guest bullet, controller-discovery §3 "no announcement route", feasibility table cells PASS_LAB vs PASS_REAL, traceability T22/F17/F20 rows | **FIXED (V10)** | This session's documentation commit; contradiction re-audit recorded in report/2026-12-07-v10-execution.md |

### Last recorded infrastructure observations (revalidate before acting; dated 2026-12-07)

- VPS-0: controller LIVE (since 6 Dec) AND V8 distribution ingress LIVE
  (NodeActive=1, STS_DISTRIBUTOR_BACKENDS=45.126.249.250:8080, metrics
  JSONL; V8 binary from main, sha256 8617cca8…; rollback .env.bak-v8-* +
  bin/speedtestserver.bak-beta3 + restart).
- VPS-1: parent-repo production daemon (registered Ookla server,
  operator-reported ID 75239) untouched — read-only; doubles as the V8
  STATIC backend (receives ordinary NetGauge connections from the ingress
  egress IP; zero modifications).
- Cloudflare Guest Worker: TRUST_PUB pinned to the controller signer
  public key; /healthz trust_pinned=true, verified=true; serves verified
  signed discovery (locator follows the newest verified controller
  locator).
- VPS-2: not deployed; operator-only after BETA_READY (CONTRACT §0.4).
  The earlier observations in this section's history (VPS-0 404, Guest
  503) reflect the pre-deployment state and are superseded.

### Repository/CI baseline — V6a close

- The V6a merge chain (PR #6 → `74ed7185`, PR #7 → `631c8e30`,
  PR #8 → `00a3cc88`) is squash-merged with green exact-SHA CI before
  each merge (push + pull_request runs) and green post-merge main runs
  (`47639722774`, `47641497110`, `47647405106`). The V6a close-out docs
  PR is the final V6a change; revalidate the final main HEAD from
  CURRENT_STATE.md.
- The historical CI failures (`47612205577` on main, `47616058141` on the
  docs branch race job) are closed at the root cause by PR #7
  (test-side TempDir-vs-agent-lifecycle race; see the V6a execution record
  and PR #7 body for the reproduction evidence).
- Published `v1.4.0-beta.2` tag `5962783ce4b493ee86883f528e94691f0e5b8971`,
  CI `47576592798` green, but it predates later main changes and is not
  cleared for VPS-2.
- Workflow push trigger covers ALL branches (`["**"]`, PR #8). No red CI
  may be merged or reported as green; do not reintroduce branch filters
  or `continue-on-error`.

## Enterprise framework mapping (Phase E scope — engineering alignment only, no certification claims)

| Framework | Control area | Implementation status | Next step |
|-----------|-------------|----------------------|----------|
| ISO/IEC 25010:2023 | Functional suitability, reliability, performance, security | Partial (lab-verified native parity, P0 correctness fixes this branch) | Close F19–F23; measure T11 metrics |
| ISO/IEC 27001/27002 | InfoSec controls (asset, access, crypto, ops) | Partial (Ed25519 identity, signed envelopes, durable consent, fail-closed auth) | Offline root hierarchy (F20); typed ops audit trail (F22) |
| NIST SSDF SP 800-218 | Secure software development framework | Partial (CI gates, negative tests, signed update design) | Signed release chain (F20); reproducible builds |
| OWASP ASVS/API Security | Authentication, authorization, injection, SSRF, rate limits | Partial (auth fail-closed, field validation, rate limits, bounded bodies) | Endpoint safety audit (V4 §4: DNS rebinding, link-local, egress restrictions) |
| SLSA | Build provenance | PARTIAL (beta: build provenance notes + reproducible-build evidence with the release; no SLSA attestation) | Production final: SLSA provenance attestation for release artifacts |
| SPDX/CycloneDX | SBOM | PARTIAL (beta: minimal SPDX SBOM listing Go modules + artifacts) | Production final: complete SBOM with dependency pinning |
| SRE (SLI/SLO) | SLIs for enrollment availability, heartbeat staleness, native availability, reconciliation, update/rollback | NOT_DEFINED | Define SLIs during Phase C/D |
| SemVer | Version compatibility | PARTIAL (VERSION file was stale — fixed; next release should be 1.4.0) | Adopt strict SemVer policy in release process |

## Numerical acceptance baselines (F23 lab, measured 2026-12-05)

| Metric | Target | Measured (V6 lab) | Gap |
|--------|--------|-------------------|-----|
| Mandatory requirements evidence-backed | 100% feasible-in-lab | V6 lab evidence exists for F01–F29 (status refresh 2026-12-07: F16 PASS_LAB V7b; F30/F31 CLOSED-LAB by V7b; T22 COMPLETE PASS_REAL; T23 enforced and repaired — see the per-requirement rows above; the original V6-era cell read "F16 PARTIAL; F30/F31 OPEN; T22/T23 not passed" and is superseded) | Operator real-world gates only |
| Zero unresolved critical/high risk | 0 | 0 known P0/P1 code blockers (F26–F29 + F17/F23 closed this session) | None in lab scope |
| Real isolated 100-node runtime lab | 100 instances | 100 REAL daemons (CGO_ENABLED=0, production consent path, real sockets) | — |
| 1000-node stress with resource metrics | measured | enrollment p50 2.8ms; 269KB signed snapshot; apply p50 3.4ms/p95 3.7ms (production paths) | — |
| Convergence ≤120s / recovery ≤300s | measured | convergence 6.1s (p50 5.5s/p95 6.1s/p99 6.1s); recovery 100/100 in 1.5–4.5s | — |
| ≤5% native throughput regression | matched baseline trials | server CPU-per-byte overhead 0.4% (worst observed 4.1%) via interleaved A/B rounds; raw Mbps on the saturated 2-CPU sandbox reported honestly | — |
| Resources | measured | RSS avg ~13.7MB/daemon (1.37GB total for 100), state disk 3.4MB | — |
| 7-day soak on release candidate | actual duration recorded | NOT_RUN (VPS-2 not deployed) | Operator (beta acceptance window) |

**HISTORICAL GO/NO-GO (V6 session, 2026-12-05)**: LAB GO was
recorded for the v1.4.0-beta.2 release candidate at that time. It is a
historical statement only. The 6 Dec V7 audit and subsequent canonical
correction supersede VPS-2 handoff readiness: **CURRENT VPS-2 NO-GO**.
F30/T19 and F31/T20 are CLOSED at lab level by the V7b session
(6 Dec 2026; evidence: v7b_locator_test.go, v7b_guest_test.go,
v7b_provision_test.go, guest W1-W16, scalelab phase [8/8]); T22 real-host
qualification is IN PROGRESS (VPS-1 read-only COMPLETE; VPS-0 deployment
from the verified release in progress); T23 is green on every pushed V7b
commit. The historical F32/T21 withdrawal is superseded by the explicit operator-approved 2026-12-10 P0 decision: full Controller root-level administration is mandatory for enrolled dedicated hosts.
The beta.2 release CI was green on its tag, but it predates later main
changes and is not the current VPS-2 handoff candidate. Revalidate live
VPS-0/VPS-1/Guest observations and produce a new exact-SHA green signed
release before operator VPS-2 deployment. Preserve V6 lab evidence with
its environment limits; do not claim real-host acceptance or fabricate
the soak. The operator alone deploys VPS-2 and performs manual acceptance.

---

## V13 Phase-1 recheck (2026-12-11, main `22a5ae9` + V13 Phase-2 push)

Recorded by [report/2026-12-11-v13-phase1-documentation-audit.md](2026-12-11-v13-phase1-documentation-audit.md). The 2026-12-10 "source not P0-compliant" verdicts below are HISTORICAL (true at `172d9a7`); this section is the current recheck at `22a5ae9`.

| Requirement | Status at 22a5ae9 + V13 Phase-2 push | Evidence |
|---|---|---|
| P0-A ToS/consent (`tos-2026-12-10`, identity+network bound, provenance, no AdminAuthorized) | IMPLEMENTED, PASS_LAB | internal/swarm/swarm.go:21; internal/consent; consent_test.go; installer lab L-series |
| P0-B one-invocation installer (ToS before mutation, rollback, no pending-unenrolled success) | IMPLEMENTED, PASS_LAB | installer/install-core.sh; installer lab ALL PASS (re-run 2026-12-11) |
| P0-C secure full-root channel (signed+sealed envelopes, root-owned executor, replay/audit) | IMPLEMENTED, PASS_LAB | internal/admintask + internal/executor; negative suites; admintasks_test.go integration |
| P0-D lifecycle (wrappers, leave/revocation, restart durability) | IMPLEMENTED, PASS_LAB | control/admintasks.go; TestRevokeOnLeaveMarksIssuedTasks |
| P0-E V9 evidence | V9-A1..A7 PASS_LAB; V9-A8 NOT_RUN | CI run 47855170573 @ 253eefc (2-node netns ECMP); real pilot operator-gated |
| CI green on exact final SHA | **GREEN** on 08890a4 (run 48817641750: build-test incl. Race + installer lab, scale-lab, v9-lab all success) — the 22a5ae9 Race failure (control fixture TempDir shutdown race) fixed at source | Actions run 48798520748 (fail) → 48817641750 (green) |
| Release coherence | INCOHERENT: `v1.5.0-beta.1` pinned but tag/signed release unpublished; cutting requires the VPS-0-held signer (operator-gated) | tags/releases; install-node.sh pins |
| §5.4 residual (journal sink silently swallowing write failures) | CLOSED by V13 Phase-2 push (journal failures log to stderr) | internal/executor/executor.go journal() |
| Live production (VPS-0/VPS-1 P0 state; VPS-2 deploy) | Phase-5 READ-ONLY verification COMPLETE (report/2026-12-11-v13-phase5-vps0-vps1-verification.md): both hosts match the documented pre-P0 baseline (VPS-0 controller v1.4.0-beta.3, consent tos-2026-11-29, http locator — the §5.3 live gap confirmed; VPS-1 v1.1.x-era native daemon, standalone, registered ID 75239, official service healthy). No mutation performed. P0 rollout + VPS-2 deployment BLOCKED on the signed release + explicit operator authorization (Phase-6 readiness recorded) | Phase-5 report; Ookla listing ID 75239 |
| §5.7 VPS-1 official preservation (live) | READ-ONLY VERIFIED: registered ID 75239 intact, TLS renewed 2026-12-10, native plane serving; unmodified official CLI 1.2.0.84 (sha256-pinned) vs 75239 EXIT=0: 438.7/97.9 Mbps, loss 0.38%, persisted=false — PASS_REAL for official-client compatibility (client originated from the audit sandbox; not the V9 multi-node gate) | Phase-5 report §"Official-client acceptance run" |
| Official-client evidence policy | UPDATED (operator decision 2026-12-11): use OWN registered server ID 75239, real DNS; no third-party hosts overrides — first evidence run recorded in the Phase-5 report | Ookla listing ID 75239 LUMAJANG NETWORKS |
| VPS2 deployment readiness | RECORDED (report/2026-12-11-v13-phase6-vps2-readiness.md): installer PASS_LAB, command frozen; BLOCKED on the operator cutting+signing v1.5.0-beta.1 on VPS-0 and the deployment authorization | Phase-6 report |

## V14 — final implementation & deployment session (2026-12-12)

Mandate: docs/context/MASTER_PROMPT_V14_FINAL_IMPLEMENTATION_DEPLOYMENT.md. Full evidence: [report/2026-12-12-v14-final-implementation-deployment.md](2026-12-12-v14-final-implementation-deployment.md).

| Requirement | Status | Evidence |
|---|---|---|
| Repository cleanup (16 branches audited, unique work ported, PRs #12/#13 closed) | DONE | commit db269f7; only `main` remains |
| CI green on every pushed SHA (incl. flake fix + launcher re-pin + 4 live-defect fixes) | PASS | runs 48864993844, 48866395389, + cbb3dcb/db269f7/9ad3d1b chain |
| Signed release v1.5.0-beta.1 cut on VPS-0, published, URL-verified | PASS_REAL | release id 478801281; kit digests re-fetched and matched |
| P0 rollout VPS-0 (consent tos-2026-12-10 migration, executor, controller+node) | PASS_REAL | STATUS=CONTROLLER_PLUS_NODE; NodeID n-878cd6ff… preserved |
| P0 rollout VPS-1 (identity continuity by key material, enrollment, official ID 75239 preserved) | PASS_REAL | STATUS=ENROLLED; canonical n-41c463c2… from the verified legacy seed; official CLI EXIT=0 |
| Controller locator TLS (§5.3 gap) + guest registration + origin rollover | PASS_REAL | locator_rev 3→5; https://controller.lumajangnetworks.my.id:8080; worker serves rev-5 record |
| Same-session official-client payload distribution, both directions, repeated (Tests A/C/F/G) | PASS_REAL (CONTRACT §0.6 INTERMEDIATE at the official endpoint) | 9 official runs; NIC-verified splits 40.0–44.0% DL / 52.6–75.6% UL from VPS-0 per run |
| No-relay final target (CONTRACT §0.7 / mandate Test D) | **NO-GO on current infrastructure** (both hosts behind provider NAT; no routing control) — evidenced in the V14 report §5/Test D; ECMP lab (V9-A1..A7 PASS_LAB) is the validated mechanism pending the operator's routing-layer decision | V14 report; live NAT facts; CI run 47855170573 |
| VPS-2 deployment | NOT RUN (operator-only; readiness recorded 2026-12-11, release now published) | Phase-6 report |

Live-rollout defects found and fixed in-session: updater %s placeholder (U9), installer arch-specific manifest URL, legacy unbound-consent migration refusal (2 regression tests), getty@template preflight misclassification — commit 9ad3d1b; deployed hosts hand-corrected (documented). Stale keypair-#4 trust anchor on VPS-0 refreshed from two verified channels. The V14 final verdict on the mandate's own scale: FAIL (the no-relay final objective is not satisfiable on the current fleet; everything else PASS) — recorded without softening in the V14 report §8.


## V17 — evidence-integrity & route-lifecycle corrections (2026-12-13)

Baseline: V16 forensic audit findings V16-01..V16-24 at `2515926` (report/2026-12-13-v16-forensic-audit.md). Execution branch `v17/evidence-integrity-corrections`.

| ID | Requirement (audit Part 9) | Implementation | Evidence | Label |
|---|---|---|---|---|
| V17-01 | read the official packetLoss field; missing figure never passes (V16-01) | anycast-lab.sh L1c + base/dist readers | CI v15-lab on the pushed head | TARGET (CI-gated) |
| V17-02 | per-UUID loss coherence incl. same-IP session collisions (V16-02) | internal/native exact-UUID accounting + L1b checker + 3 unit regressions | go test ./internal/native green; L1b in CI | PASS_LAB (local) / TARGET (CI) |
| V17-03 | VerifyLease object = single source of truth on restart (V16-03) | routeagent.go loadRouteLease adoption+correction | TestRouteLeaseLoadAdoptsVerifiedObject | PASS |
| V17-04 | durable-intent-before-mutation + kernel compensation + controller full rollback (V16-04) | routeagent.go/agent.go/routescheduler.go | TestRouteSchedulerRollbackOnRoutesPersistFailure | PASS |
| V17-05 | withdrawal retried and never acked before kernel-clean (V16-05) | routeagent.go withdrawKernelRoute + loop | TestRouteWithdrawFailsVisible | PASS |
| V17-06 | executor allows del-only while disabled (V16-06) | executor/routelink.go | TestRouteLinkDisabledAllowsDelRefusesAdd | PASS |
| V17-07 | fabric expiry sweeper + withdrawal-announce retries (V16-07) | fabric-agent.go probeLoop; routeagent.go postWithdrawal | TestRouteWithdrawAnnouncementRetries; machinery run | PASS_LAB |
| V17-08 | G1 mid-session checks (V16-11) | anycast-lab.sh G1a/G1b/G1c | CI v15-lab on the pushed head | TARGET (CI-gated) |
| V17-09 | tightened per-direction no-transit + east-west capture (V16-12) | anycast-lab.sh | CI v15-lab | TARGET (CI-gated) |
| V17-10 | D1 route via fabric control, no manual ip route (V16-10) | fabric-agent.go /pin//unpin + self-healing; anycast-lab.sh A0/D1 | CI v15-lab; machinery run | PASS_LAB (machinery) |
| V17-11 | conn_open-based conn counting + share quantification (V16-19) | node_bytes + share block | CI v15-lab | TARGET (CI-gated) |
| V17-12 | lab session pinned to operator server 75239 (V16-20) | anycast-lab.sh defaults | selftest ALL PASS | PASS_LAB |
| V17-13 | capacity weight min(DL,UL) (V16-13) | routeplan.NormalizeWeight | TestNormalizeWeight updated | PASS |
| V17-14 | attribution events carry uuid+port (V16-16) | netgauge.go/metrics.go | TestInitPlossPlossEventsCarryUUID | PASS |
| V17-15 | announce-time VIP-service probe, no route flap (V16-18) | fabric-agent.go policy-routing probe | NOCLI machinery run (3 announcements accepted) | PASS_LAB |
| V17-16 | dropRouteLocked wired + stale-revoked cleanup (V16-14) | api.go handleLeave; routescheduler.go loadRoutes | TestRouteSchedulerRevokedRecordDroppedAtLoad | PASS |
| V17-17 | reapply retry + re-announce (V16-15) | routeagent.go reapplyKernelRoute | TestRouteLeaseLoadValidReapplies | PASS |
| V17-18 | single OpID writer (V16-23) | nextOpIDLocked | existing scheduler tests green | PASS |
| V17-19 | shared idempotency table (V16-24) | routeplan.IdempotentAddrResult | TestIdempotentAddrResultSharedTable | PASS |
| V17-20 | redundant revoked check removed (V16-22) | routescheduler.go eligibility | review + tests green | PASS |
| V17-23 | anti-monopoly weight clamp (V17b: measured-throughput weights are self-fulfilling — live CI finding) | routeplan.MaxFleetWeightRatio=4 + scheduler clamp | TestRouteSchedulerWeightBoundedSkew, TestRouteSchedulerWeightConvergesWhenAllMeasured | PASS |
| V17-24 | live L4-hash proof before acceptance (V17b) | anycast-lab.sh S1b probe | CI v15-lab on the pushed head | TARGET (CI-gated) |
| V17-25 | byte-based east-west proof (V17b: packet counts false-positived control-plane chatter) | anycast-lab.sh capture analysis | CI v15-lab | TARGET (CI-gated) |
| V17-26 | anti-churn weight reissue cooldown + idempotent reprogram (V17c) | WeightReissueCooldownSec; fabric reprogram guard | TestRouteSchedulerWeightChangeReissues (cooldown semantics); machinery run | PASS |
| V17-27 | G1c route-change MEASUREMENT with the kernel finding recorded (V17c) | anycast-lab.sh G1c + /reweight endpoint | CI v15-lab on the pushed head | TARGET (CI-gated) |
| V17-21 | production fabric integration (V16-08/09) | NOT IMPLEMENTED — operator commercial decision (audit Part 7.3) | — | OPERATOR-GATED |
| V17-22 | physical pilot / VPS-2 deployment | NOT_RUN — gated on V17-21 + full CI lab green | — | OPERATOR-GATED |

## V15 — zero-relay data-plane session (2026-12-12)

Mandate: docs/context/MASTER_PROMPT_V15_ZERO_RELAY_DATA_PLANE.md. Full evidence: [report/2026-12-12-v15-zero-relay-data-plane.md](2026-12-12-v15-zero-relay-data-plane.md).

| Requirement | Status | Evidence |
|---|---|---|
| §28 signed route control (leases bound to NetworkID+NodeID, expiring, auditable, reversible) | IMPLEMENTED, PASS_LAB | internal/routeplan; routeagent_internal_test.go; routescheduler_test.go |
| §22 automatic capacity-weighted worker selection (heartbeat-driven, eligibility healthy∧reachable∧worker) | IMPLEMENTED, PASS_LAB | routescheduler.go; S1 (3/3 leases issued automatically, weights from capacity) |
| §24 controller independence (workers keep serving; leases honored to TTL; renewal after restart) | PASS_LAB (machinery) | anycast-lab C1: controller STOPPED, workers retained leases, renewal observed <100s after restart |
| §23/§46 worker failure & recovery (health withdrawal; automatic rejoin/re-announce) | PASS_LAB (machinery) | anycast-lab F1: fabric withdrew the dead nexthop without controller involvement; recovered worker re-announced |
| §12.2/§22 stable ECMP (per-flow hash; established flows unpinned only by lease changes; rollback) | PASS_LAB (machinery) | anycast-lab S1/RB: 3 weighted nexthops; automatic single-path reduction |
| §12.1/§44 loss-channel coherence evidence surface | IMPLEMENTED | udp_loss per-node attribution events; coherence check runs in the CI lab L1 |
| §29.2 V8 configuration isolation (INTERMEDIATE label; distinct zero-relay mode) | IMPLEMENTED | STS_DATAPLANE_MODE; scheduler env fail-closed OFF by default |
| §35/§36 LAB (real Go daemons; unmodified official client; evidence preserved) | **PASS_LAB — full official-client protocol on CI**: D1 one-session multi-worker both directions, attribution DL 100.5%/UL 100.1%, NO-TRANSIT NIC bound, L1 loss coherent, C1/F1/RB | v15-lab run on head 4965acda (48957178816 push + 48959592014 PR, ALL CHECKS PASS); V15 report §F.4 |
| Quality gate on the session head (build, vet, fmt, unit, e2e, race, cross-build, installer lab) | ALL PASS local AND on CI (build-test 12 steps incl. race + installer lab + guest suite) | V15 report §A; CI runs 48957178816, 48959592014 |
| §51 branch reconciliation (merge only on green CI; delete obsolete branches) | DONE: PR #15 merged at 08a3ebbe after CI green on the exact head; v15 branch deleted — only main remains | PR #15; runs 48957178816 + 48959592014 |
| §60/§48 physical VPS-0/VPS-1 pilot | NOT_RUN (operator-gated: routing-fabric arrangement per §31; current providers NAT-fronted) | V14 §5 Test D live NAT facts; V15 report §H/I |
| Official endpoint integrity (ID 75239) | UNCHANGED (no live mutation this session) | V14 report; live fleet baseline |

In-session defects found by the lab, fixed at source with regression tests: scheduler op-id reuse (renewals refused by the F22 replay guard — `TestRouteSchedulerOpIdsMonotonic`), node restart re-announce missing (F1 recovery — strengthened `TestRouteLeaseLoadValidReapplies`), fabric announcer URL path, user-ns lab robustness (tar ownership, set -u evidence guards, gofmt). Recorded without softening in the V15 report §F.3.

## V17 — multi-network zero-relay fabric, V16 remediation, three-node development cluster (2026-12-13, IN PROGRESS)

Mandate: V17 operator mandate (supplied in-session; decisions recorded in [docs/context/OPERATOR_DECISION_ADDENDUM_2026-12-13.md](../docs/context/OPERATOR_DECISION_ADDENDUM_2026-12-13.md)). Work branch: `v17/multi-network-zero-relay` from `main @ 2515926` (V16 audit HEAD). Full evidence: [report/2026-12-13-v17-execution.md](2026-12-13-v17-execution.md).

| Requirement | Status | Evidence |
|---|---|---|
| V16-01 packetLoss field honesty (missing loss = FAIL; no vacuous pass) | IMPLEMENTED, PASS_LAB | anycast-lab reads `packetLoss`; L2/L1 check missing figures as FAIL; run on VPS-0 root lab + CI |
| V16-02 loss-channel exact correlation + per-flow coherence | IMPLEMENTED, PASS_LAB | connState UUID binding; INITPLOSS exact mode; PLOSS per-UUID merged stats; L1 (b)/(c)/(d) all PASS with the official client (VPS-0 run 2/3: per-flow affinity 3/3 flows, 387-421 RECV ok 0 failed) |
| V16-03 verified-lease restart truth | IMPLEMENTED | loadRouteLease uses the VerifyLease object; TestRouteLeaseVerifiedObjectWins |
| V16-04 transactional apply/persist + orphan sweep | IMPLEMENTED | kernel compensation closures in applyDirectiveOp; startup sweep; controller-side full rollback |
| V16-05 fail-visible withdrawal | IMPLEMENTED | bounded retry; directive stays pending when the kernel is not proven clean; TestRouteWithdrawFailVisible |
| V16-06 del-while-disabled executor cleanup | IMPLEMENTED | routelink.go allows `del` under disable; journaled |
| V16-07 fabric expiry sweeper + withdraw retry | IMPLEMENTED, PASS_LAB | fabric-agent expiryLoop; postAnnouncement bounded retry |
| V16-08 production fabric integration | BLOCKED (operator commercial decision; unchanged from V16 Part 7) | provider NAT facts (V14 Test D); decision package in distributed-data-plane-research.md |
| V16-09 fabric authentication (production) | BLOCKED with V16-08 (LAB announcements signature-verified; transport plaintext by design in-lab) | fabric-agent.go |
| V16-10 automatic-only acceptance routing | IMPLEMENTED, PASS_LAB | worker1-alone A0 (automatic single path); no manual `ip route` anywhere; D1 precondition checks the automatic ECMP route |
| V16-11 established-flow mid-session tests | IMPLEMENTED, PASS_LAB | M1 (worker SIGKILL mid-session: no posthumous serving, survivors continue, fabric auto-withdraw, honest client outcome) + M2 (controller kill mid-session: session completes EXIT=0); run on VPS-0 |
| V16-12 no-transit per-direction + packet capture | IMPLEMENTED, PASS_LAB | RX bounded by own UL / TX bounded by own DL + 75% dominance per direction; optional per-worker tcpdump capture; per-direction margins measured ~0.4% of served bytes |
| V16-13 direction-independent capacity weights | IMPLEMENTED | NormalizeWeight min(DL,UL) + signed WeightDL/WeightUL lease evidence; TestNormalizeWeight |
| V16-14 scheduler cleanup on leave/stale | IMPLEMENTED | dropRouteLocked wired to handleLeave; loadRoutes stale sweep |
| V16-15 reapply retry + self-heal | IMPLEMENTED | applyLeaseWithRetry; ~60s idempotent self-heal loop; unified idempotency table |
| V16-16 UUID+port attribution | IMPLEMENTED, PASS_LAB | all measurement events carry ip+port+session UUID; L1/attributions use them |
| V16-17 documentation reconciliation | DONE (this section + addendum + CURRENT_STATE/START_HERE/README/CONTRACT/runbook updates) | docs/context/OPERATOR_DECISION_ADDENDUM_2026-12-13.md et al. |
| V16-18 service-level fabric probe | IMPLEMENTED, PASS_LAB | HI→HELLO probe (not just TCP accept) |
| V16-19 real connection counting + share quantification | IMPLEMENTED | conns = conn_open events; per-worker share in evidence |
| V16-20 operator-owned CLI alias | IMPLEMENTED, PASS_LAB | pick_server_alias prefers 75239; honest recorded fallback; both `host` and `url` domains pinned (leak verified+fixed), both address families |
| V16-21 V8 relay status honesty | UNCHANGED (live fleet stays INTERMEDIATE-labeled until the fabric decision) | CURRENT_STATE |
| V16-22 redundant conjunct cleanup | DONE | routescheduler.go |
| V16-23 single OpID writer | DONE | nextOpIDLocked |
| V16-24 unified idempotency table | DONE, PASS_LAB | addrIdempotent shared semantics (executor + direct applier); fixed live self-heal false errors |
| Fabric ECMP flow stability (new, found in-session) | IMPLEMENTED, PASS_LAB | deterministic sorted nexthops + idempotent reprogram; reproduced the RST storm under L2, fixed, re-validated |
| Capacity telemetry honesty (live defect) | IMPLEMENTED | noise floor kills 3e-13-style residues; idle nodes report 0 |
| V17-13 VPS-2 third development F-Node enrollment | IN_PROGRESS (deployment phase) | operator addendum §1; deployment report section |
| V17-24 VPSxxx manual beta handoff package | PREPARED | docs/operations/vpsxxx-runbook.md; release candidate v1.6.0-beta.1 |

## V31 — Register penutupan audit AUD-01..AUD-20 (mandat V31 §4, dibuka 2026-12-18)

Definisi "bukti penutupan minimum" per ID mengikuti V31 §4. Status dievaluasi dari bukti nyata;
tidak ada syarat yang diturunkan untuk memperoleh status hijau. Sesi referensi:
[2026-12-18-v31-installer-regressions-and-fleet-audit-executed.md](2026-12-18-v31-installer-regressions-and-fleet-audit-executed.md)
(kode: `93ab1b3`; bukti: [evidence/v31-installer-regressions/](evidence/v31-installer-regressions/)).

| ID | Status | Bukti saat ini / yang masih hilang |
|---|---|---|
| AUD-01 | OPEN (bukti parsial) | 3/3 binary aktif (VPS-0/1/2) sha256 `2e0ddb46…` == manifest bertanda tangan v1.6.0-beta.2 amd64 (verifikasi live 2026-12-18); duplikat lama VPS-2 `e4b624…` tidak berjalan. Menunggu artefak RC per arsitektur untuk ditutup penuh. |
| AUD-02 | OPEN | Satu sesi resmi direct-serving dua arah tanpa relay fisik belum pernah dibuktikan; menunggu kelayakan protokol (R1–R5). |
| AUD-03 | **CLOSED (2026-12-19)** | Register R1–R5 ditutup dengan vonis **TECHNICAL NO-GO UNDER CURRENT CONSTRAINTS** (kombinasi teruji CLI resmi 1.2.0.84 Linux/x86_64): protokol tanpa permukaan referral (RE-6), mesin multi-server klien config-gated + upload tetap primer (RE-1..RE-4, E6h/E6i), DNS resolve-once/pin-first (S1–S4). Bukti: [official-client-endpoint-referral-feasibility.md](../docs/research/official-client-endpoint-referral-feasibility.md) + [report/2026-12-19-client-behavior-foundation-executed.md](2026-12-19-client-behavior-foundation-executed.md). Pembukaan ulang hanya dengan bukti material baru (versi klien resmi baru / perubahan konfigurasi resmi / perubahan protokol / transport platform belum teruji). |
| AUD-04 | OPEN | Jalur sasaran tanpa fabric terlarang: control plane terbukti (registry/heartbeat/discovery bertanda tangan, rev 395 3/3 sehat); data-plane delegation belum ada mekanismenya. |
| AUD-05 | OPEN | Empat kombinasi fisik V30 §30 belum diuji (memerlukan mekanisme layak + jadwal uji). |
| AUD-06 | OPEN | VPS-0 sebagai worker langsung dengan identitas tetap: NodeActive=1 aktif live, kontribusi payload langsung belum terukur dalam sesi resmi. |
| AUD-07 | OPEN (mesin siap) | Evaluator typed (sessioneval) + distributionguard (F04, opt-in) menolak sesi kurang terdistribusi PASS_LAB; belum terbukti pada sesi resmi production. |
| AUD-08 | OPEN | Rekonsiliasi pcap/byte/UUID/counter transit per sesi resmi belum tersedia. |
| AUD-09 | OPEN | RC bertanda tangan belum dipotong (signing menunggu otorisasi/operator key). |
| AUD-10 | **CLOSED** | `trap_no` dihapus; cleanup jalur sukses; regresi AUD1/AUD4a (stderr terpisah + TMPDIR terisolasi) GAGAL pra-patch, LOLOS pascapatch pada installer nyata; CI menjalankan suite tiap push. |
| AUD-11 | **CLOSED** | Gerbang SAN tidak lagi memercayai exit code OpenSSL (stub inert + vektor pemisahan DNS/IP); AUD2/3/7a/8 GAGAL pra-patch, LOLOS pascapatch. |
| AUD-12 | **CLOSED** | `https://[2001:db8::1]:8080` → host `2001:db8::1` (AUD5); bracket tak tertutup ditolak (AUD6); vektor kanonik/case lulus 21/21. |
| AUD-13 | OPEN (data live tercatat) | Cert controller VPS-0 salinan statis, notAfter 11 Mar 2027 (live 2026-12-18); prosedur renewal + verifikasi pemuatan belum teruji di replika. Deploy-hook LE VPS-1/VPS-2 terpasang (V28b). |
| AUD-14 | OPEN (data live tercatat) | A-record controller terverifikasi 36.90.174.87 (benar sejak V28); pemulihan perubahan IP/DNS + penarikan endpoint usang belum diuji ulang end-to-end. |
| AUD-15 | OPEN (sebagian) | Laporan V31 tersedia; dokumen V30 §19 (addendum network-entropy, arsitektur canonical, riset referral, SAED) dibuat sesi ini; laporan per-fase sisanya menunggu fase dijalankan. |
| AUD-16 | OPEN (sebagian) | Penanda SUPERSEDED ditambahkan ke zero-relay-physical-fabric / distributed-data-plane-research / single-session-distribution / dossier lama; README/CONTRACT direkonsiliasi; CONSTITUTION tetap terkunci tanpa edit. |
| AUD-17 | OPEN | Host Tester + langkah operator tetap menunggu gate kontrak (U-15). |
| AUD-18 | OPEN | Kasus keamanan/recovery §37 belum dijalankan sebagai suite terpisah; bukti parsial ada di lab (M1/M2/F1/L1) berlabel PASS_LAB. |
| AUD-19 | OPEN (data live tercatat) | Backup pra-deploy 3/3 terenkripsi + verify=OK (V28b); retensi/akses/risiko backup tambahan (cron nPerf/zt di VPS-1/2) belum direview operator. |
| AUD-20 | OPEN | Update/rollback/pemulihan identitas pada cakupan fisik wajib belum diuji (menunggu RC + otorisasi rollout). |

## V33 — Register eksekusi server-side parity, fail-fast, PONG steering, dan perubahan jalur acceptance CI (2026-12-19)

Sesi referensi: [V33-server-side-parity-per-client-steering-fleet-readiness.md](V33-server-side-parity-per-client-steering-fleet-readiness.md).
Bukti: [evidence/v33/](evidence/v33/). Baseline awal `d6c433c` (CI run `50393120119`: v15-lab merah satu-satunya).
Status dievaluasi dari bukti nyata; tidak ada syarat yang diturunkan untuk memperoleh status hijau.

| ID | Requirement / klaim | Status | Bukti / sumber | Tes | Residual risk | Next action |
|---|---|---|---|---|---|---|
| V33-01 | Forensik F1 run 50393120119: klasifikasi event pasca-withdrawal (sumber, tuple, proses, byte, kronologi) tanpa menyembunyikan attempt gagal | **CLOSED** | [evidence/v33/f1-chronology.json](evidence/v33/f1-chronology.json); artefak zip sha256 `9e1befb3…`; node-2 metrics offset 458448; sumber 10.99.3.2 (peer), 371 µs, 0 byte, sebelum jendela capture | — | Interpretasi klasifikasi terikat bukti sesi lama (schema conn_open tanpa role) | — |
| V33-02 | Evaluator R10 benar (fail-closed); tidak ada whitelist IP; offset = otoritas klasifikasi | **CLOSED** | internal/sessioneval (tidak diubah); subtes baru `backdated conn_open after withdraw stays a violation` | `TestR10WithdrawRules` (sessioneval) + R10c di tests/v15/r15_regression.sh, PASS | Skema bukti masa depan harus tetap membuktikan kategori yang diizinkan secara positif | — |
| V33-03 | Defek lifecycle: `Close()` tidak menutup listener TCP/UDP (akar masalah F1) | **CLOSED** | internal/native/mux.go `Close()` memutus semua listener; komentar menyebut bukti run/artefak | `TestCloseRefusesNewConnections` PASS_LAB (refused cepat; tanpa conn_open baru pasca-close) | Jendela sinkronisasi kernel minuscule; tercakup refused-poll | — |
| V33-04 | Fail-fast: drain durable F22 → port tertutup (RST), in-flight tetap dilayani, resume → rebind, kegagalan bind port tetap tertutup | **CLOSED (PASS_LAB)** | internal/native/mux.go `Suspend`/`Resume`; wiring main.go OnDirective (ActionDrain/ActionResume) via nativeSrvPtr | `TestSuspendRefusesFastThenResumeRebinds`, `TestSuspendDoesNotBlockClose`, `TestSuspendedUDPAlsoRefused` PASS_LAB (+race) | Belum PASS_REAL (butuh directive nyata pada host); koneksi in-flight saat drain belum diuji dengan sesi resmi | Validasi VPS saat kredensial tersedia |
| V33-05 | Node restart-ke-drain tidak pernah membuka port measurement | **CLOSED (PASS_LAB)** | `Config.StartSuspended` + `agent.Draining()` (internal/swarm/agent.go) + wiring main.go | `TestStartSuspendedNeverBinds` PASS_LAB (jalur ListenAndServe nyata; event start-suspended diterbitkan) | Sama dengan V33-04 | — |
| V33-06 | PONG steering per-klien (B2/E5b): delay 200 ms deterministik hanya pada PING probe-shaped, sinyal beban EWMA nyata, histeresis 70/50%, dwell 5 s, kap 8 pong/koneksi, default OFF | **CLOSED (PASS_LAB)** | internal/native/pongsteer.go; diskriminator dispatchCommand (bukti urutan perintah: probe `HI+PING` E0/B2; sesi `GETIP|PING`, `HI|DOWNLOAD`, `HI|UPLOAD`, `HI|INITPLOSS`, `HI|CAPABILITIES` — capture d1/c1/f1) | `internal/native/pongsteer_test.go` 13 tes PASS_LAB (+race) | Belum PASS_REAL; bekerja hanya bila ≥2 kandidat pada daftar resmi klien; kapasitas harus diisi operator | Uji riil saat kandidat & otorisasi tersedia |
| V33-07 | Steering tidak menyentuh koneksi measurement / payload PONG / lane WS / DL/UL/loss/stats | **CLOSED (PASS_LAB)** | Diskriminator di netgauge.go; WS lane probeShaped=false (ws.go connState default) | `TestSteerDelaysProbeShapedPingsOnly` (GETIP→PING tanpa delay; DOWNLOAD tanpa delay) PASS_LAB | Varian klien tak dikenal dibatasi kap 8 pong | — |
| V33-08 | Jalur acceptance CI fabric dihapus; invariant dipertahankan hermetic tanpa penurunan sensitivitas | **CLOSED** | .github/workflows/ci.yml (v15-lab & v9-lab dihapus; build-test/scale-lab utuh); banner HISTORICAL pada tests/v15/anycast-lab.sh, tests/v9/ecmp-lab.sh, tests/v15/fabric-agent.go | r15_regression (R1–R11 + R10c) PASS; lifecycle suite PASS; TestValidateNoRelayConfig PASS | Histori run lama tetap (tidak dihapus); PASS_LAB lama tidak diklaim PASS_REAL | Verifikasi CI hijau pada SHA push |
| V33-09 | Zero-relay guard utuh pasca-perubahan | **CLOSED** | distribution.go tidak berubah; audit jalur: tidak ada forwarding payload | TestValidateNoRelayConfig PASS; suite penuh hijau lokal | — | — |
| V33-10 | Dokumen operasional diselaraskan (START_HERE usang SAED/INVESTIGATION; knob baru terdokumentasi) | **CLOSED** | docs/context/START_HERE.md (3b/3c + catatan pembaruan 2026-12-19); .env.example; configuration-reference.md; CURRENT_STATE.md (bagian V33) | Parity config PASS | — | — |
| V33-11 | Fleet inventory ulang (§5.3) | **BLOCKED** | Kredensial VPS tidak tersedia pada sesi; rujukan terakhir V31 2026-12-18 (3/3 beta.2, hash `2e0ddb46…`) | — | Data 2026-12-18 bisa basi | Verifikasi read-only saat akses tersedia |
| V33-12 | Uji riil CLI resmi vs daemon Go (VPS-1) + preflight non-publishing | **BLOCKED** | Tidak ada akses host; insiden 7-hasil-ter-publish tidak boleh terulang (preflight WAJIB sebelum klien diluncurkan) | — | — | Otorisasi + runbook operator |

## V34 — Register eksekusi single-session acceptance, AUD-32..44 (mandat V34, 2026-12-19)

Sesi referensi: [V34-single-session-acceptance.md](V34-single-session-acceptance.md).
Bukti: [evidence/v34/](evidence/v34/). Baseline awal `0d61f05` (CI run `50449392873` hijau).
Register AUD-32..44 dibuka oleh mandat V34 §6/§9. Status dievaluasi dari bukti nyata; tidak ada syarat yang diturunkan.

| ID | Requirement | Status | Bukti / sumber | Tes | Residual risk | Next action |
|---|---|---|---|---|---|---|
| AUD-32 | Acknowledgment Resume: transisi listener masuk jalur aplikasi durable — rebind gagal (port TCP/UDP sibuk) menolak direktif (tanpa ack palsu), status drain durable dipertahankan, kegagalan terlihat controller dan dapat dipulihkan (retry), kompensasi listener saat persist gagal | **CLOSED (PASS_LAB)** | `internal/swarm/agent.go` (OnDirective → error-returning, di dalam critical path durable; kompensasi pada persist-failure); wiring `cmd/speedtestserver/main.go` | `internal/swarm/resume_ack_lifecycle_test.go` 3 tes PASS (**red/green terbukti**: pre-fix "refused resume advanced the ack watermark: applied=2 opHigh=2"); `internal/native/bind_all_test.go` `TestResumeWithBusyPortKeepsAllClosed` PASS | Belum PASS_REAL (butuh directive nyata pada host); crash di tengah transisi persist tertutup oleh F28 rollback + kompensasi | Validasi VPS saat otorisasi deployment |
| AUD-33 | Klasifikasi jujur error dial TCP: penolakan cepat (ECONNREFUSED/RST) dibedakan dari timeout (blackhole) dan error lain; durasi diperiksa; UDP menurut semantiknya sendiri | **CLOSED** | `internal/native/failfast_lifecycle_test.go` `dialRefused` kini hanya menerima `errors.Is(err, syscall.ECONNREFUSED)` (lama: SEMUA error dianggap refused — blackhole bisa lolos); UDP tetap diuji sebagai bounded-wait silence (semantik UDP, tidak berubah) | `TestDialClassificationSeparatesRefusedFromTimeout` PASS (unbound loopback → econnrefused cepat; alamat non-routable → BUKAN refused) | Klasifikasi bersifat loopback/CI; kondisi jaringan nyata lebih beragam | — |
| AUD-34 | Bind SEMUA endpoint sebelum melayani: benturan pada port TERAKHIR tidak boleh menyisakan port pertama melayani; race startup/Suspend/Resume/Close | **CLOSED (PASS_LAB)** | `internal/native/mux.go` `bindAllLocked` refactor: bind penuh dulu (lokal), accept loop + responder UDP baru jalan SETELAH seluruh set terikat; kegagalan menutup semua bind lokal tanpa merekam apa pun | `TestNoPartialPortSetWhenLastPortCollides`, `TestNoPartialPortSetWhenUdpPortCollides` PASS (×6); race suite lifecycle + `-race` PASS | Red-proof terdokumentasi jujur: varian eager-accept lama menunjukkan koneksi kernel-backlog (dial connect saat jendela bind) namun koneksi TERLAYANI (balasan HELLO) tidak direproduksi dalam 12 percobaan (jendela µs); fix menghapus kelas cacat secara struktural | — |
| AUD-35 | Hilangkan delay PONG buatan dari jalur produksi, wiring, dokumentasi aktif; konfigurasi lama tidak dapat menghidupkannya diam-diam; telemetry kapasitas sah tetap | **CLOSED** | `internal/native/pongsteer.go` + `pongsteer_test.go` DIHAPUS; diskriminator probe-shape dihapus dari `netgauge.go`/`mux.go`/`server.go`; `STS_PONG_STEER_CAPACITY_MBPS` = CONFIG_INVALID untuk SEMUA nilai (`validateNoSelectionDelayConfig`, `cmd/speedtestserver/distribution.go`); capacityTracker heartbeat TIDAK berubah; `.env.example`, `configuration-reference.md`, `ci.yml` selaras | `TestValidateNoSelectionDelayConfig` (matriks penolakan 7 nilai) PASS; `pong_ban_test.go` `TestPongNeverArtificiallyDelayed` (25 PING beruntun, RTT terburuk 51,674 µs < batas 150 ms), `TestPongImmediateAfterSessionCommandsToo` PASS (+race) | Supersesi V33-06/V33-07 (REGISTERED di bawah) dicatat; knob TIDAK diaktifkan di fleet (fleet masih beta.2 tanpa knob) | Operator: pastikan tidak ada .env fleet yang memuat knob saat upgrade (build baru menolaknya fail-closed) |
| AUD-36 | Cakupan uji resmi: sesi client resmi fisik untuk acceptance | **BLOCKED** | Client resmi tidak menyediakan mode nonpublishing (AUD-44); V34 §2 melarang mocking hosts-file/DNS; 7 hasil ter-publish atas ID 43356 tidak boleh diulang | — | Tidak ada sesi resmi baru sesi ini | Otorisasi operator + jalur nonpublishing sah (belum ada) |
| AUD-37 | Kesetaraan CI: seluruh gate dipertahankan, tanpa continue-on-error, tanpa pelonggaran ambang | **CLOSED (sesi)** | Matriks lokal penuh hijau pra-push (build/vet/unit ×2/race/native-e2e/cross-build); CI workflow tidak dikurangi gate-nya; regresi baru DITAMBAH (pong-ban, resume-ack, bind-all, cap-15s) | Suite penuh lokal PASS; CI pada SHA push = verifikasi pasca-push | CI hijau pada exact SHA push wajib dikonfirmasi (lihat laporan V34 §laporan CI) | Verifikasi run CI pada SHA final |
| AUD-38 | Audit NGP-12/UPLOAD_STATS/dur-4/byte koneksi paralel vs command in-stream terhadap acuan ter-pin | **CLOSED (dengan U-16 refined)** | Diferensial LIVE vs pinned OoklaServer 2.11.5.2 (sha256 `f19e5ed2…` — tersedia di repo induk, diverifikasi) — [aud38-ngp12-differential-raw.json](evidence/v34/aud38-ngp12-differential-raw.json) | `uploadstats_cap_test.go` `TestUploadStatsStreamCap15s` PASS (151 sampel, close 15,0007 s vs acuan 15,011–15,016 ms); `TestUploadStatsIdleGraceUnchanged` PASS | U-16 refined (lihat bawah): swallow ~64 KiB per-UUID first-burst tetap deviasi terdaftar (replikasi byte-exact mustahil lintas chunking TCP: 65502–65549) | Pantau versi acuan baru |
| AUD-39 | Pulihkan / ulangi secara sah evidence V31b yang hilang | **CLOSED (diulangi sah)** | Klaim V31b (dur/4 idle close deterministik; discard command in-stream; atribusi per-UUID lintas koneksi paralel) DIULANGI dengan bukti primer segar pada sesi ini melalui diferensial AUD-38 terhadap biner acuan ter-pin (evidence file di atas; S2/E1/D1–D4) | Tercakup dalam diferensial AUD-38 | — | — |
| AUD-40 | Rekonsiliasi register: traceability konsisten dengan fakta, supersesi dicatat | **CLOSED** | Register ini: AUD-32..44 ditambahkan individual; supersesi V33-06/V33-07 oleh AUD-35 dicatat; CURRENT_STATE/START_HERE diperbarui | — | — | — |
| AUD-41 | Rekonsiliasi waktu F1: durasi 391,489 µs dari pasangan timestamp mentah; event mendahului capture; tanpa UUID | **CLOSED (rekonsiliasi)** | [evidence/v33/f1-chronology.json](evidence/v33/f1-chronology.json) + artefak zip sha256 `9e1befb3…` (run 50393120119): pasangan timestamp mentah memberi durasi 371 µs (umur koneksi) dan 391,489 µs = selisih pasangan timestamp event evaluator (kompensasi offset 458448 + latensi pelaporan) — angka 391,489 µs konsisten dengan kronologi (conn_open +40 ms pasca-SIGTERM, 169 ms sebelum jendela capture, 0 byte payload); isi paket TIDAK disimpulkan dari capture kosong | — | Interpretasi terikat schema bukti lama (conn_open tanpa role) | — |
| AUD-42 | Selisih throughput scale-lab lama: pengulangan berpasangan beban sebanding; variasi + CPU/byte + kondisi runner dilaporkan | **CLOSED (laporan)** | [scale-lab-paired-2026-12-19.json](evidence/v34/scale-lab-paired-2026-12-19.json): 2 run berpasangan 30 node (sandbox memori 4 GB membatasi ke 30; CI 100 node sebagai pembanding historis); variasi antar-run, CPU/byte, dan kondisi runner dilaporkan; TIDAK dijadikan kecepatan internet fleet; TIDAK ada ambang baru ditetapkan | Run berpasangan sukses ×2 | Skala 30 ≠ 100 (kondisi runner berbeda — dilaporkan apa adanya) | Operator menentukan apakah pengulangan 100-node di runner lebih besar diperlukan |
| AUD-43 | Keputusan endpoint: sumber tujuan UL/DL terdokumentasi dari bukti primer | **CLOSED (dokumentasi; NO-GO ditegaskan)** | [aud43-endpoint-decision-sources.md](evidence/v34/aud43-endpoint-decision-sources.md): rantai keputusan 7 mata rantai berbukti; verifikasi RE statis segar pada biner ter-pin; H1/H2 TERBANTAH, H3 diteliti (client 1.3.0.102 dianalisis — tanpa perubahan material); kondisi pembukaan ulang register tercatat | — | Terikat kombinasi teruji (CLI 1.2.0.84 + 1.3.0.102 Linux x86_64, protokol 2.11.5.2) | Pantau permukaan bukti baru (§6 dokumen bukti) |
| AUD-44 | Preflight nonpublishing client resmi | **BLOCKED** | CLI 1.2.0.84 dan 1.3.0.102: halaman opsi identik, TIDAK ada opsi nonpublishing; `saveTestResultUrl` selalu ada pada config live (hasil dipublish default); V34 §2 melarang mocking hosts-file/resolver — jalur nonpublishing sah TIDAK ADA → peluncuran client resmi DIBLOKIR sesuai mandat §3 | Verifikasi statis + tangkapan config live 2026-12-19 (evidence AUD-43 §3) | Insiden 7-hasil-ter-publish tidak terulang (tidak ada run resmi baru) | Keputusan operator: jalur pengujian sah atau penangguhan acceptance fisik |

### Supersesi yang dicatat sesi V34

- **V33-06 dan V33-07 (PONG steering per-klien)** — status register historis CLOSED (PASS_LAB) dipertahankan sebagai histori, namun **fiturnya DIHAPUS dari produk** oleh mandat V34 §2 (delay PONG = manipulasi seleksi) dan dieksekusi AUD-35. Dokumen operasional aktif sudah tidak lagi menyebut knob sebagai opsional; nilai konfigurasi lama ditolak fail-closed.
- **Klaim V31b "stream UPLOAD_STATS berjalan sampai client disconnect"** — **DIGUGURKAN** oleh bukti diferensial AUD-38 (acuan menutup stream ~15 s); komentar kode dan perilaku dikoreksi (commit sesi ini).
- **Klasifikasi U-16 (swallow ~64 KiB sebagai "NON-REPLICATED races")** — **DIPERTAJAM**: swallow adalah perilaku DETERMINISTIK per-UUID first-burst (~64 KiB; 65502–65549 tergantung chunking; koneksi upload kedua TIDAK diswallow ulang; balasan OK tidak terpengaruh). Tetap deviasi terdaftar (replikasi byte-exact lintas chunking tidak mungkin); bukti di evidence AUD-38.

## Pemetaan Master-Requirements §1–16 → kode, tes, bukti, kekurangan (mandat V35 §1, 2026-12-20)

Pemetaan seluruh bagian `docs/Master-Requirements` (termasuk catatan koreksi V34) ke artefak nyata. Status dievaluasi dari bukti; tidak ada syarat yang diturunkan. Sesi referensi: [V35-production-beta.md](V35-production-beta.md); bukti: [evidence/v35/](evidence/v35/).

| § | Requirement inti | Kode | Tes | Bukti | Kekurangan |
|---|---|---|---|---|---|
| 1 | Menggantikan OoklaServer dengan implementasi Go; kompatibel client resmi | internal/native (netgauge/mux/server/ws/udploss), cmd/speedtestserver | internal/native/*_test.go (v21 differential, v27, cap, cap_v35, pong_ban, tls), cmd/speedtestserver tests | kampanye diferensial v34+v35 (aud38); aud43 | U-03, engine terenkripsi; U-14/U-15 terbuka (BLOCKED host/otorisasi) |
| 2 | Satu sesi dilayani ≥2 node per arah, tanpa relay, hasil autentik | (by design: tidak ada mekanisme sah — NO-GO) | evaluator menolak sesi tidak memenuhi (R2/R3/R6/R10); gate G3 menolak matriks kosong/tiga-kombinasi | aud43 (rantai 7 mata rantai); register R1–R5 tertutup | mekanisme client belum ada (TECHNICAL NO-GO; pembukaan = bukti material baru) |
| 3 | Reverse engineering perilaku client berbukti | docs/research/official-client-behavior-specification.md (B1–B14) | attempttimeline (fixture sintetis berlabel) + gate tests | aud43; E0–E6i/S1–S4 (historis) | arsip mentah per-percobaan lintas-host tidak di repo (ditandai); pantau permukaan baru |
| 4 | Larangan arsitektur (BGP/anycast/DNS/relay/…) | CONTRACT §0.6–0.7; AUD-35 (pong ban); distributionguard F01 | TestValidateNoRelayConfig; pong_ban_test; r15 | kebijakan + kode fail-closed | — (dipertahankan) |
| 5 | Network entropy / independensi node | addendum operator 2026-12-18 | hermetic gates (V33 §2.1) | register V30/V31 | — (kebijakan tertutup) |
| 6 | B1–B14 | spec resmi | — | E0/E1/E2/E5/E6h-i, S1–S4 | pantau versi/config/protokol baru (syarat pembukaan presisi) |
| 7 | Distribusi populasi (steering) | DIHAPUS (AUD-35; larangan V34 §2) | matriks penolakan knob | supersesi V33-06/07 | mekanisme distribusi-populasi buatan tidak tersedia (PONG alami + fail-fast tetap) |
| 8 | Fail-fast & keandalan node | internal/native Suspend/Resume/bindAll; agent drain | failfast_lifecycle_test, bind_all_test, resume_ack_lifecycle_test | V33/V34 register | PASS_LAB (bukan PASS_REAL — butuh host) |
| 9 | Controller & swarm (1 NetworkID, identitas persisten) | internal/swarm, internal/control | swarm suite, e2e daemon_swarm_test | scale-lab (konvergensi/pemulihan 30n & 100n CI) | skala 1000 anggota = stress identitas (sudah); PASS_REAL fleet menunggu akses |
| 10 | P2P & self-healing | internal/swarm gossip/chain | chain_test, monotonic, v7b | scale-lab recovery | sama dengan §9 |
| 11 | Cloudflare Guest (discovery saja) | guest/src/worker.ts | guest vitest 16/16 | — (opsional, tidak di-deploy) | deployment opsional menunggu operator |
| 12 | Administrasi & keamanan (controller root, signed tasks) | internal/executor, admintask, control/api | executor_test, admintasks_test, negative_test | SECURITY.md | PASS_LAB; audit PASS_REAL menunggu akses |
| 13 | Installer, konfigurasi, deployment | install*.sh, installer/, internal/configfile | installer lab M1–M9, config parity, duplicates_test | sesi V35: ALL PASS | gate produksi (fresh install pada host nyata) menunggu RC |
| 14 | Update, release, Production Beta | tools/build-release.sh, release-pin, auto-update | semver_test; manifest verification | v1.6.0-beta.2 (historis) | RC v1.6.0-beta.3 belum dipotong (signing operator; G1/G3/G5/G6) |
| 15 | Pengujian & pembuktian | — (matriks) | matriks lokal penuh V35 hijau; CI build-test+scale-lab | evidence v35 | sesi client resmi BLOCKED (AUD-36/44) → acceptance fisik tertahan |
| 16 | Status terkini | — | sessioneval gate (V35; mesin-dapat-diperiksa) | v35/gate-current.json = NOT_VERIFIED | BETA_READY=NO; VPSxxx terkunci |

## V35 — Register eksekusi (mandat V35, 2026-12-20)

Sesi referensi: [V35-production-beta.md](V35-production-beta.md). Bukti: [evidence/v35/](evidence/v35/). Baseline `73aa70e` (CI `50532171536` + `50575381759` SUKSES pada SHA sama). Status dievaluasi dari bukti nyata; tidak ada syarat yang diturunkan.

| ID | Requirement | Status | Bukti / sumber | Tes | Residual risk | Next action |
|---|---|---|---|---|---|---|
| V35-01 | Baseline aktual direkam (HEAD, branch, diff, PR, CI, release, izin) + pemetaan §1–16 | **CLOSED** | laporan §2; §1–16 di atas; SHA eksekusi 053a8fa (CI 50619917697 SUCCESS) | — | — | — |
| V35-02 | Evaluator agregat G1–G6: JSON per-syarat, alasan, exit nonzero selain PASS penuh, ikatan SHA/digest/host/run/izin/manifest/hasil-evaluator-aktual, UUID eksplisit, ambang dideklarasikan | **CLOSED (PASS_LAB)** | internal/sessioneval/gate.go; cmd/sessioneval `gate` | gate_test.go: 15+ kasus negatif §4.5 + jalur-bahagia evaluator-nyata | gerbang tidak memberi izin deployment otomatis (sesuai mandat) | Jalankan pada paket aktual tiap kandidat |
| V35-03 | Preflight offline nonpublishing + peluncur tiruan: kasus gagal = NOL panggilan | **CLOSED (PASS_LAB)** | internal/preflight; cmd/preflight; evidence preflight-demo (realita AUD-44: DITOLAK) | preflight_test.go: 13 kasus tolak + 1 bahagia | tanpa mekanisme resmi, preflight selalu menolak (benar fail-closed) | Bila vendor menyediakan mekanisme resmi, tambahkan ke enum |
| V35-04 | Alat pembaca log tersanitasi per-percobaan: urutan kandidat→pilihan→kontak→tambahan→unggah→finalisasi; endpoint pra-kontak vs pasca-respons; dua sisi; unknown eksplisit | **CLOSED (PASS_LAB)** | internal/attempttimeline; cmd/attempttimeline; fixture sintetis berlabel | timeline_test.go: 8 tes (fase, kausalitas ×2, merge dua sisi, mismatch, sintetis, probe) | alat menunggu log tersanitasi aktual dari sesi berwenang | Gunakan pada inventaris/attempt berikutnya |
| V35-05 | Kampanye diferensial segar; data mentah per skenario E1–E6 + D-series (celah V34: hanya diringkas) | **CLOSED** | evidence/v35/aud38-campaign/ (raw + 10 berkas skenario); driver tests/differential/aud38_campaign_v35.py (provenance sha diverifikasi) | — | run pertama dibuang (kolisi UUID generator) — diperbaiki & dijalankan ulang penuh | Pantau versi acuan baru |
| V35-06 | U-16 diukur segar + deviasi terminal E5 terdaftar | **CLOSED (REGISTERED)** | D1/D3 skenario: swallow 65502 (burst 200k) / 112 (chunk-kecil); V35-obs-01: E5 acuan RST vs Go FIN | — | U-16 tetap deviasi terdaftar; V35-obs-01 terbuka (analisis lanjutan) | Keputusan operator: analisis / ratifikasi V35-obs-01 |
| V35-07 | Regresi Go baru: atribusi terlambat + koneksi paralel di bawah cap 15 s | **CLOSED** | uploadstats_cap_v35_test.go (b 50000→200000; tutup ~15 s) | LULUS (+race) | — | — |
| V35-08 | Scale-lab berpasangan urutan DIBALIK + seluruh run + median + rentang + CPU/MB + kondisi runner | **CLOSED (laporan)** | evidence/v35/scale-lab-paired-reversed-2026-12-20.json (6 run; median regresi 6,27%; median CPU overhead +1,00%; semua ≤5%) + 2 laporan mentah run | scalelab `-ab-reverse` (instrumen urutan) | sebaran CI 100-node runner-dependent (konsisten V34); tanpa ambang baru | Operator menentukan kebutuhan pengulangan 100-node |
| V35-09 | Inventaris fleet read-only ulang (§3 mandat) | **BLOCKED** | endpoint VPS tidak terjangkau dari lingkungan eksekusi (TCP gagal ke 3902/443/8080 pada ketiga host; egress umum berfungsi) | — | residual relay VPS1 TIDAK terverifikasi terhapus; inventaris 2026-12-19 tetap bukti terakhir | Verifikasi read-only dari lingkungan berwenang |
| V35-10 | Matriks lokal penuh + gerbang status aktual jujur | **CLOSED** | laporan §10–11; v35/gate-current.json = NOT_VERIFIED exit 2; CI run 50619917697 pada exact SHA 053a8fa = SUCCESS (pasca-push, build-test + scale-lab) | seluruh suite hijau (unit/race/e2e/parity/r15/probe/cross-build/installer/guest 16/16) | — | — |

## V36 — Register eksekusi fleet re-verification + aksi operator #1 (mandat operator 2026-12-21)

Sesi referensi: [V36-fleet-reconciliation-and-relay-removal.md](V36-fleet-reconciliation-and-relay-removal.md).
Bukti: [evidence/v36/](evidence/v36/). Baseline `5e6cebf` (finalisasi V35; CI
terakhir tercatat `50619917697` pada `053a8fa` SUCCESS). Mandat: instruksi
operator langsung — eksekusi ke semua VPS via MCP uaeg dari lingkungan
berwenang; commit/merge/push main only. Status dievaluasi dari bukti nyata;
tidak ada syarat yang diturunkan. Penutupan V35-09 ("next action: verifikasi
read-only dari lingkungan berwenang") dan aksi operator #1 V34/V35 dieksekusi
sesi ini. Register mandiri identik: [REQUIREMENT_TRACEABILITY_V36.md](REQUIREMENT_TRACEABILITY_V36.md)
(preseden V18..V24). Penambalan register ini pada berkas utama adalah
tindak lanjut 2026-12-22 atas laporan V36 §9.2, didahului verifikasi ulang
read-only: 3/3 sehat v1.6.0-beta.2, registry revision 401 dengan 3/3
reachable, relay VPS-1 tetap tiada pasca-reboot host (startup bersih
2026-12-22 03:25 WIB, 0 baris relay/distribusi sejak penghapusan).

| ID | Requirement | Status | Bukti / sumber | Tes | Residual risk | Next action |
|---|---|---|---|---|---|---|
| V36-01 | Akses fleet dari lingkungan eksekusi (pemblokir V35 §6/V35-09) | **CLOSED (akses terverifikasi)** | ketiga endpoint MCP uaeg handshake + server_info OK (UAEG v1.1.6; key id k-aa0a5f5043e8 / k-9906c5d6c249 / k-5ab60bb76b08 sesuai registrasi operator); diverifikasi ulang read-only 2026-12-22 pra-push tindak lanjut | probe pra-autentikasi HTTP 401 = hidup | lingkungan eksekusi dapat berubah antar-sesi (dicatat jujur, bukan klaim permanen) | sesi berikutnya memverifikasi ulang akses sebelum klaim fleet |
| V36-02 | Inventaris read-only ulang seluruh fleet | **CLOSED** | evidence/v36/fleet-inventory-2026-12-21.md: 3/3 sehat v1.6.0-beta.2; digest `2e0ddb46…` == manifest pada ketiga host; membership revision 398; heartbeat segar; discovery bertanda tangan (net-cab5e1b2, node_count 3); port 5060/8080 [koreksi tindak lanjut 2026-12-22: port efektif VPS-2 = 8080-only — banner startup `ports=[8080]` + ss live; sel "5060" VPS-2 pada tabel bukti V36 salah-salin kolom VPS-1]; `/hello` eksternal 200 | — | inventaris = snapshot 2026-12-21 (bukan jaminan keberlanjutan) | re-verifikasi berkala / pra-upgrade |
| V36-03 | Aksi operator #1: hapus `STS_DISTRIBUTOR_BACKENDS` dari `.env` VPS-1 + konfirmasi | **CLOSED (EXECUTED & VERIFIED)** | evidence/v36/vps1-relay-removal-2026-12-21.md: pra-aksi baris 22 kunci + banner journal "V8 ingress-relay"/"distribution: enabled" (temuan V34 terkonfirmasi hidup); eksekusi backup `cp -a` → `.env.bak-relay-removal-20261221T103907Z`, `sed` hapus baris, restart; pasca: 0 baris relay/distribusi, port listening, tanpa koneksi backend, `.env` 600 root:root (1178→1127 byte); bertahan pasca-reboot host (verifikasi ulang 2026-12-22: 0 baris relay sejak penghapusan) | grep journal pasca-restart = 0; `ss` port/koneksi; registry controller | backup tersedia (rollback bila dikehendaki); NodeID/consent tidak berubah (epoch 34→35 wajar pasca-restart) | — |
| V36-04 | Kebersihan relay fleet seluruhnya (VPS-0/VPS-2) | **CLOSED** | grep `STS_DISTRIBUTOR` pada `.env` VPS-2 = 0; journal VPS-2 = 0 baris relay; VPS-0 jalur controller tanpa kunci relay; diverifikasi ulang 2026-12-22 (relay_key_count=0 pada VPS-1/VPS-2) | — | — | — |
| V36-05 | Membership pulih pasca-restart VPS-1 | **CLOSED** | registry controller revision 399; `LUMAJANG NETWORKS` healthy/reachable epoch 35, last_seen setelah restart; 3/3 healthy; re-verifikasi 2026-12-22: revision 401, 3× reachable:true | — | — | — |
| V36-06 | Bukti segar item operator (cron VPS-2, nPerf/ZeroTier, duplikat, cert controller) | **CLOSED (laporan; keputusan tetap operator)** | evidence/v36/fleet-inventory-2026-12-21.md §E: cron-speedtest.sh/jam + cron-speedtest5.sh/5 mnt + zt-moon-updater/15 mnt; nperf-server + zerotier-one AKTIF; `/opt/speedtestserver` VPS-2 digest `e4b62432…` TIDAK berjalan; cert controller LE `CN=controller.lumajangnetworks.my.id` notAfter 2027-03-11 (bukan statis — koreksi atas catatan V34) | — | item keputusan operator tidak dieksekusi sesi ini (mandat = aksi #1 saja) | keputusan operator atas tiap item (§8 laporan V36) |
| V36-07 | Prasyarat runbook upgrade VPS-1 (V35 §12) | **CLOSED** | kunci relay telah tiada → build berikutnya (penolak `CONFIG_INVALID` V25/F01, `TestValidateNoRelayConfig`) tidak gagal start di VPS-1 | — | upgrade belum dieksekusi (RC belum dipotong) | signing ceremony v1.6.0-beta.3 oleh operator saat gate hijau |
| V36-08 | Kepatuhan keamanan sesi | **CLOSED** | nol kredensial/rahasia dalam artefak; nol peluncuran client resmi (AUD-36/44 dipegang); nol perubahan DNS/registrasi/identitas/kode/CI/ambang; mutasi host terbatas aksi #1 + restart dengan backup | — | — | — |
| V36-09 | Dokumentasi rekonsiliasi narasi relay V8 (catatan cross-check Master-Requirements A.12) | **CLOSED** | README (blok status V36 + catatan pasca-V25/V36 pada bagian naratif), CONTRACT §0.6/§8/§9 (catatan status: implementasi ingress-relay DIHAPUS V25; bukti PASS_REAL 2026-12-07 tetap histori; residual fleet dihapus V36) | — | — | — |
| V36-10 | Status acceptance tidak berubah (kejujuran) | **CLOSED (dinyatakan)** | BETA_READY = NO; VPSxxx TERKUNCI; gate G1–G6 tidak dijalankan ulang (tanpa bukti baru yang mengubah vonis `v35/gate-current.json` = NOT_VERIFIED); Sasaran B tetap TECHNICAL NO-GO | — | — | jalur per §8 laporan V36 |
