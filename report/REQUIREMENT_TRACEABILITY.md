# REQUIREMENT TRACEABILITY — SpeedtestServerSwarm V2→V9 canonicalized

Updated: 2026-12-07 WIB (V9 documentation milestone). This matrix tracks
every active requirement (T01–T23, F01–F34, V9-A1..A8) with evidence
state, commit and next step. F32/T21 are withdrawn, not open. Statuses:
`PASS_LAB / PASS_REAL / PARTIAL / FAIL / BLOCKED /
NOT_RUN / N_A` plus `INTERMEDIATE` (working milestone toward a CONTRACT
§0.7 target, never presentable as final) and `INVESTIGATION` (proposed,
unvalidated).

**Rules**: Full PASS only when required-environment evidence exists. LAB is
not REAL. No fabricated evidence. No release claim while a mandatory gate
is open.

## Canonical correction and current gate

Canonical topology: one Master Controller on VPS-0; zero or more native
Swarm Nodes on VPS hosts; zero or more shared Cloudflare Guest Discovery
Workers. Master Discovery is the signed API served by the Controller.
Guest is not a VPS/node/daemon role, controller replica, administrator or
measurement proxy. See [roles-and-authority.md](../docs/architecture/roles-and-authority.md)
and [CONTRACT.md](../CONTRACT.md).

The current source ToS version is `tos-2026-11-29`. Optional
`--admin-authorized` consent covers only the bounded typed project
maintenance actions. It does not grant general OS-root access. General
host administration, if needed, stays on a separate owner-provisioned
channel outside the Swarm protocol. F32/T21 root-equivalent authority was
withdrawn and is not an implementation gate.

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
| T08 | Only authorized controller can trigger approved maintenance on consenting node; ordinary node, Guest, anonymous/expired/revoked/mismatched target fail; no generic execution surface; local leave stops maintenance | **PASS_LAB (V6, complete action set)** | Controller-only `POST /swarm/v1/admin/ops` (operator bearer; CLOSED set drain\|resume\|restart\|repair\|diagnostic — command-like actions 400; bounded ring audit + durable `ops_audit.jsonl` with full lifecycle; `ops.json` pending queue); signed expiry-bounded directive inside heartbeat response; node-side verification (pinned anchor + node-target match + closed action set + monotonic OpID replay guard + EXPIRY check + admin-authorized durable consent); anonymous/tokenless fail closed; F28: pending-until-signed-ack with idempotent retry across response loss AND restarts; leave drops pending directives; tests: lifecycle/consent/foreign-signature/policy-replay/fail-closed/typed-actions-only/expiry/supersede/ack-across-restart/restart-e2e/repair-e2e | Real-host authorization evidence PENDING (operator-gated); MANAGED_READY not claimed |
| T09 | Signed updates: invalid signature/digest refused; valid staged update; rollback on protocol failure; crash mid-swap; version rollback/replay; concurrent requests; secret redaction | **PASS_LAB** (Phase B) | auto-update.sh role-aware signed updater; lab U-series: U2 tampered signature refused, U3 sha mismatch refused, U4 anti-rollback + `STS_ALLOW_ROLLBACK=1` operator override, U5 broken-binary rollback to last-known-good, U6 crash-mid-swap journal recovery, U8 single-flight/concurrent, U7 controller-only role update with health-only probe | Real-host update on a real VPS PENDING (operator); concurrent-requests swept via U8 flock |
| T10 | Native compatibility battery, official CLI, WS/WSS/HTTPS, UDP, ALPN, SSL properties, byte accounting; compare baseline same environment | **PASS_LAB** | battery_test (NetGauge flow, byte-exact download, inclusive upload, three-strikes, UDP loss, HTTP surface), sslprops_test (official SSL-properties semantics A–D), parity/hosttester suites; historical: host-tester 10/10 replica, official CLI gate passed v0.3.0, ALPN fix verified against production | Fresh official unmodified CLI run NOT re-performed for v1.3.0 (hosts-override runbook documented; operator runs after VPS-2 deploy) |
| T11 | Load: 100-member convergence ≤120s; recovery ≤300s; 1,000 simulated members; p50/p95/max; bytes; CPU/RSS; active peer count; ≤5% throughput regression | **PASS_LAB (V6/F23)** | 100 REAL daemons: convergence 6.1s (p50 5.5s/p95 6.1s/p99 6.1s), controller-outage recovery 100/100 in 1.5–4.5s; 1000-identity production-path stress (enroll p50 2.8ms; 269KB signed snapshot apply p50 3.4ms/p95 3.7ms); RSS avg ~13.7MB/daemon, state disk 3.4MB; throughput: server CPU-per-byte overhead 0.4% (worst 4.1%) ≤5% via interleaved A/B matched-baseline rounds (raw Mbps delta on the saturated 2-CPU sandbox reported honestly); rev-skip optimization applied from measurement | Real-host load with real network paths PENDING (operator deploys VPS-2) |
| T12 | Fault/security: message loss, jitter, duplicate/out-of-order, clock skew, corrupt state, disk full, malformed/large inputs, race, unauthorized route, key rotation, malicious peer, controller/Guest outage, network partition; bounded resources | **PARTIAL** | N-suite + race detector on full suite (incl. e2e daemons) + fuzz seeds + malformed-field rejections + disk-full simulation (N13) + clock-skew (N12) + **NEW: F18 replay/out-of-order tests + forged locator test** + **Phase B: directive negative suite (foreign signature, wrong-node, unknown action, replayed OpID, command-like action 400, fail-closed admin route) + functional-probe negatives (500, closed port)** | Not exhaustive adversarial sweeps; key rotation not tested |
| T13 | Real authorized multi-VPS validation; 24h lab soak; production stability gate from runbook (7 days where specified) | **BLOCKED** | Not applicable in lab | VPS-2 NOT deployed (operator installs after safe RC handoff); real multi-VPS + soak requires authorized access; never fabricate elapsed time |
| T14 | Clean repository; truthful docs; release/installer idempotency; migration and rollback; operator runbook and signed evidence; production gate explicit | **PARTIAL** | Tree clean of artifacts; full suite green; P0 code set COMPLETE and MERGED to main (Phase A + Phase B, PR #3 @ 66b6d7f); CI covers all gates with pinned actions; traceability/CURRENT_STATE/README/CONTRACT synced (beta-prep commit) | Signed manifest + basic SBOM + provenance notes ship with the v1.4.0-beta.1 prerelease; remaining F20 ceremony (offline root rotation, full provenance/reproducible-build program) OPEN (operator-gated); real-host idempotency/reboot PENDING (operator) |
| T15 | Dedicated-host declaration; explicit, durable, versioned, identity-bound owner consent; revocation; separate optional typed-maintenance authorization | **PASS_LAB / REAL_HOST BLOCKED** | Current code and ToS match `tos-2026-11-29`; consent is identity-bound and fail-closed; dedicated-host declaration is required; `--admin-authorized` is a separate optional consent for typed project-maintenance operations only. It does not grant general host-root access. | Real-host authorization/maintenance demonstration remains operator-gated; no root-equivalent Controller access is required or permitted by this contract |
| T16 | NodeName/NodeAddress/NodeCity/NodeProvince/NodeCountry parsed/validated/persisted; authorized dashboard map-ready inventory; exact address protected from public snapshot/gossip; no fake geocoding | **PASS_LAB** | N14/N6 + e2e: five exact-name fields parsed/validated, coarse fields in member records, exact NodeAddress ONLY in durable protected inventory (admin-auth route), never in snapshots/gossip; registry + inventory survive restart | — |
| T17 | Clean supported VPS node from two prepared config files + one verified URL Bash invocation; separate controller installer; correct role; dependency/service setup; native health/enrollment/peer convergence; invalid signature/config/consent; interrupted install; retry and repeat install tested | **PASS_LAB** | tests/installer/run.sh L1–L10 + U0–U8 ALL PASS (81 checks): CONFIG_REQUIRED first run (no unit created), consent step, install with sha256-verified binary, ENROLLED/NATIVE_READY_PENDING status, idempotent no-restart rerun, invalid-config no mutation, one-missing-file restore, uninstall preserving state; L9 privilege hardening (root-owned bin/config, .env 0600, unit `ReadWritePaths=${STATE}` only), L10 TLS validation (unreadable pair = CONFIG_INVALID before mutation); U-series signed-updater lifecycle. NodeActive absent from all templates; 8080-only node config. Live-URL fetch from published v1.3.0 release verified post-tagging; beta-tag live-URL verification is part of the v1.4.0-beta.1 release gate | Real-systemd reboot/crash evidence on real host PENDING (operator deploys VPS-2) |
| T18 | UAEG existing development services/ports/config and authorized access remain intact before/after; controller can use existing authorized UAEG connection for harmless diagnostic on designated hosts; no secret leakage; no node/Guest access to administration credentials; separate clean 8080-only test without UAEG | **PARTIAL** (continuity by non-interference; no diagnostic performed) | No UAEG access attempted or made (VPS-0/1 untouched — continuity preserved); clean 8080-only node path proven without any UAEG dependency | Authorized non-disruptive UAEG diagnostic NOT demonstrated; requires operator-supplied authorized channel (BLOCKED — no credentials available to this session) |

## F01–F31 (findings; F32 withdrawn)

| ID | Sev | Finding (summary) | Status | Evidence / disposition |
|----|-----|-------------------|--------|------------------------|
| F01 | P0 | Hardcoded consent; no durable ToS record | **FIXED / PASS_LAB** | `internal/consent`: durable, identity-bound, version-pinned record; agent enrolls only after RequireConsent; source constant and current ToS both use `tos-2026-11-29`; no ToS migration is required or authorized by V7 |
| F02 | P0 | Nil trust/signer in supposedly active authority | **LARGELY FIXED (V3)** | Controller signer generated/loaded durably (0600, mode-checked); no-signer serves 503 (N16); distinct release signer key; nodes pin STS_TRUST_PUB. REMAINING GAP (documented): offline root-of-trust hierarchy + client-cert control transport (F20 scope) |
| F03 | P0 | NodeID not checked against fingerprint; metadata not bound to signature; existing records overwritten on re-enroll | **FIXED (V3)** | NodeID==fingerprint(PubKey); full-metadata binder; single locked section; revoked re-enroll rejected; cap only for new members |
| F04 | P0 | Persistence errors ignored; enrollment acknowledged despite failed writes | **FIXED (V3)** | saveMembers/Inventory return errors; enroll not acknowledged + rolled back on write failure (N13); corrupt registry refuses startup |
| F05 | P0 | No heartbeat update, external reachability or health state machine | **FIXED (V3)** | Signed heartbeats (skew ≤300s), durable LastSeen, health sweeper, bounded reachability probes. **V4 (this branch)**: replay-safe (F18), role-aware probe |
| F06 | P1 | Gossiper unused in network loop; no P2P independent transport or long-offline chain; merge accepts unsigned records | **LARGELY FIXED (V3)** | Gossiper in real runtime loop; envelopes verified before application; durable peer cache; advances() counting fix; node mux serves gossip; anchor required for P2P |
| F07 | P1 | Manifest verification incomplete; no verified manifest flow or IP/port auto-detection/recovery | **PARTIAL** | MasterAPI travels inside signed snapshots (T04/T03 evidence). **V4 (this branch)**: dynamic verified locator adoption implemented (F16). Endpoint auto-detection not implemented |
| F08 | P1 | Worker: fixed SWARM_ORIGIN proxy; no durable independent signed cache | **REWRITTEN (V3)** | Discovery-only signed-cache guest; proxy lanes + direct-edge lanes REMOVED (hybrid frozen). Live deploy PENDING operator. **V4 F17 open**: per-isolate volatile Map → needs durable storage (KV) |
| F09 | P0 | Installer: env truncation; no config-first pause; no controller/node separation; STS_DISCOVERY not wired | **FIXED (V3)** | Full config-first flow (T17); STS_* canonical env + legacy mapping; role separation; NodeActive absent default |
| F10 | P1 | Unit lifecycle: no reboot/crash verification; clean exit not restarted | **PARTIAL (V3)** | Unit contract written (Restart=always, RestartPreventExitStatus=78, non-root, hardened); lab shim proves enable/start/no-restart semantics. REAL reboot/crash-loop evidence PENDING a real host |
| F11 | P0 | No authorized controller admin adapter or demonstrated owner-authorized project maintenance | **PARTIAL (V4 Phase B)** | Controller admin adapter implemented as typed `POST /swarm/v1/admin/ops` (operator bearer, fail-closed) with signed directives and audit. This is project-service maintenance, not general root access. MANAGED_READY is not claimed until real-host typed-maintenance authorization is demonstrated. |
| F12 | P2 | No physical metadata parsing, schema, map-ready admin inventory or readable NodeName display | **FIXED (V3)** | T16 evidence (five exact-name fields, coarse+protected inventory, durable) |
| F13 | P1 | auto-update.sh: no monotonic version check, expiration/target/platform binding or crash-consistent transactional swap | **CLOSED via F19 (V4 Phase B)** | The F19 rewrite carries monotonic anti-rollback, arch binding, crash-consistent transactional swap + journal recovery; the CONTRACT anti-rollback claim is reconciled (F24). See F19 row for full evidence |
| F14 | P1 | CI narrow; tracked artifacts; docs stale | **FIXED (V3)** | Artifacts removed; CI full coverage (unit+e2e+race+installer+worker+cross-build); README/CONTRACT/ToS current; no credentials in repo (verified by scan) |
| F15 | P0 | Agent: 3 heartbeat failures → pending → pending path only enrolls and sleeps, **skips periodic gossip**; initial pending/restart cannot use peer chain independently | **FIXED (this branch)** | Run() rewritten with INDEPENDENT control schedules (enroll/heartbeat/sync/gossip each own timer); gossip runs in EVERY state (pending/restart included) from durable peer cache. Negative regression test FAILS on baseline, PASSES after fix: `TestGossipContinuesDuringControllerOutage` (controller dies → agent pending → gossip continues + cold restart with controller still dead → gossip continues from durable cache). **Phase B residual CLOSED**: Run() rewritten to FOUR independent per-activity loops (enroll/heartbeat/sync/gossip each own timer) — slow enroll/gossip can no longer starve heartbeat/sync. Negative reproduction on baseline `0b84f8a`: `TestHeartbeatNotStarvedBySlowController` FAILS (0 syncs in 3s with a 2s heartbeat handler); PASSES on fix (>=6) |
| F16 | P0 | Static controller seed; dynamic locator adoption/persistence | **PASS_LAB (V7b 6 Dec)** | V6 passive groundwork + V7b closure: INDEPENDENT durable locator_revision (locator.json, atomic persist-before-publish), all-ingress adoption through the Agent's single verified apply (inbound gossip included — NodeMuxApplier), bounded fallbacks, announcement expiry honored, durable master_locator.json with full locator state. 12 real-daemon migration tests (v7b_locator_test.go) + 100-daemon scale-lab migration phase (100/100 applied + 100/100 acked in 2.2s). Legacy membership-revision fallback preserved for old envelopes. |
| F17 | P1 | Worker cache, publish and node Guest bootstrap | **CLOSED-LAB Worker substrate; operational integration PARTIAL** | Worker v3 KV persistence, signed `POST /publish`, freshness/monotonicity/rate limits and GuestBootstrap consumer have workerd + Go lab evidence. The Worker verifies the controller-signed record, not the caller's NodeID. Installer does not provision Worker/KV or register the URL; controller/node Guest URLs remain static; DiscoveryDoc has `guest_locators` but SnapshotDoc/Agent P2P adoption is incomplete; origin remains static `SWARM_ORIGIN`. Recorded live Worker had TRUST_PUB unset and returned 503. Full provisioning/registration/propagation/origin rollover CLOSED at lab level by V7b (see F31/T20). |
| F18 | P0 | Signed hb Seq sent but NO persistent acceptance high-water check; 300s skew alone does not prevent replay; hardcoded healthy; TCP-only probe; heartbeat gated by gossip interval; write failure mutates in-memory state and can return misleading status | **FIXED (this branch)** | Controller: durable per-member seq high-water in members.json (`hb_high`); heartbeat at/below high-water rejected as "stale or replayed heartbeat sequence" regardless of skew bound and across controller restarts; transactional rollback on persist failure (endpoint not moved, LastSeen not refreshed, rejected seq reusable); role-aware probe (controller-only members not native-probed). Agent: request sequence persisted before each signed request (`agent_seq.json`) — restarting node continues above controller's high-water. Tests: `TestHeartbeatReplayRejected` (same-seq replay with fresh At+re-signature rejected), `TestHeartbeatHighWaterSurvivesControllerRestart` (replay still rejected after controller restart), `TestHeartbeatPersistFailRollsBack` (persist failure → not acknowledged + in-memory rolled back + rejected seq reusable), `TestHeartbeatSeqDurableAcrossRestart` (agent restart → next seq above pre-restart high-water). **Phase B residual CLOSED**: honest `selfHealth()` (draining|degraded|healthy; hardcoded "healthy" removed) + FUNCTIONAL controller probe (`GET {endpoint}/swarm/v1/health` must answer ok; TCP-dial-only removed). `TestProbeFunctionalHealth`: ok=true, 500=false, closed-port=false |
| F19 | P0 | auto-update.sh references legacy /opt/speedtestserver/speedtestserver and speedtestserver.service; current installs use /opt/speedtestserver/bin/speedtestserver, /opt/speedtestserver-node/bin/speedtestserver, speedtestserver-node.service; native HI probe fails controller-only by design; Contract claim of anti-rollback conflicts with source | **CLOSED-LAB (V4 Phase B)** | auto-update.sh rewritten as the ONE role-aware updater (both layouts + legacy migration read): openssl-ed25519 signed manifest {version,arch,sha256,url,signature} vs `trust/release.pub`, arch binding, monotonic anti-rollback (+ explicit `STS_ALLOW_ROLLBACK=1`), single-flight flock, transactional staged/swapped/committed journal with crash recovery, last-known-good restore, role-specific functional probes (controller=health-only; node=health+native HI), `installed_version` authority. Lab U0–U8 ALL PASS. **V6/F27**: strict SemVer 2.0.0 precedence replaces `sort -V` (42-case table; beta.1<beta.2<1.4.0; malformed rejected; equal-version no-op re-verifies the installed digest against the signed manifest). Real-host update on VPS PENDING (operator). Contract claim reconciled (F24) |
| F20 | P0 | v1.3.0 release asset list has binary + checksums only; core fetched from tag then executed without independent verification; no signed manifest | **CLOSED-LAB for the install/update chain (V6/F26); ceremony remainder operator-gated** | Full chain: REVIEWED LAUNCHERS pin the core sha256 (tampered core refused, never executed — K9); core embeds the release anchor + updater pin; binary bound to an Ed25519-SIGNED per-arch manifest (version=tag, arch=host, digest=bytes — tampered binary + matching sidecar refused, K2); rerun revalidates against ROOT-OWNED trusted manifest, repairs from the verified channel or fails CLOSED (K6/K7); updater bytes pinned (K8). Release signer ROTATED to keypair #4 (public `templates/release.pub`, DER SHA-256 d7f1d31b…01c55; two prior sandbox losses documented; private half off-repo, delivered to the operator with the release kit). v1.4.0-beta.2 kit: deterministic double builds, signed manifests, SBOM, provenance notes, SHA-pinned CI actions. REMAINING (operator-gated): offline root ceremony before production-final; SLSA attestation; full reproducible-build program |
| F21 | P0 | Installer: chowns BINDIR to service user; unit grants WORKDIR write; existing binary kept without revalidation; preflight checks only tcpPorts; loopback HTTP probe not service-specific; failure handler can remove updated unit rather than restore prior one | **CLOSED-LAB (V4 Phase B)** | install-core.sh: root-owned executable/config (.env 0600 root / properties 0644 daemon-readable / bin 0755 root); unit `ReadWritePaths=${STATE}` only (no WORKDIR write); existing-binary sha256 revalidation on rerun; transactional unit update (prior unit snapshotted + restored on failure); unreadable TLS pair = CONFIG_INVALID before mutation; role-specific post-install verification (node: native HI); release channel install (auto-update.sh + trust anchor); optional `--auto-update` timer (opt-in); uninstall removes release channel + timers. Lab L9/L10 PASS. Real-host evidence PENDING (operator deploys VPS-2) |
| F22 | P0 | Typed project-maintenance operations and owner-authorization boundary | **CLOSED-LAB typed-ops implementation; real-host evidence BLOCKED** | Controller-only `POST /swarm/v1/admin/ops`; operator bearer; closed set drain/resume/restart/repair/diagnostic; command-like payloads rejected; bounded ring and durable audit; expiry/replay/target checks; explicit optional `--admin-authorized` consent; pending-until-signed-ack with durable application before ack and idempotent retry. No generic shell or root-equivalent executor is part of the product. Real-host authorization evidence remains operator-gated; MANAGED_READY not claimed. |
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
F32/T21 root-equivalent controller authority is withdrawn.

### Active acceptance tests

| ID | Requirement | Status at this checkpoint | Required evidence |
|---|---|---|---|
| T19 | Controller domain/IP change and manual force re-announcement: preserve signer/NetworkID; independent monotonic locator_revision; preflight; signed publish; direct bounded push; real daemon transitive gossip; Guest publication; durable node apply/ack; truthful dashboard/API health and coverage | **PASS_LAB (V7b 6 Dec)** | Announce API with mandatory preflight (DNS/public/TLS/same-signer+NetworkID discovery check, no redirects, no skip), durable persist-before-publish, bounded direct push (8-way), Guest publication, audit; locator-only changes advance the revision with NO membership change; signed heartbeat LocatorRev ack with truthful per-member status coverage; 12 real-daemon tests: same NetworkID+signer after relocation, force re-announce same URL, direct push, 4-hop real-daemon sparse-chain transitive propagation (measured), cold restart retains locator, long-offline recovery via peer, fallback failover, forged/foreign/stale/equal-conflict/expired/unsafe refused, no-trusted-path honest offline, 401/400 admin auth; 100-daemon scale-lab phase 100/100 applied + 100/100 acked in 2.2s (<=120s); 1000-identity stress unchanged (p95 3.9ms). Real-host VPS-0 deployment = operator gate (T22). |
| T20 | Guest URLs automatically learned/shared by every node and approved Worker; Worker origin follows newest verified controller locator; optional installer provisioning from any authorized node; authenticated/auditable registration; cached Guest never claims Controller online | **PASS_LAB (V7b 6 Dec)** | Signed Guest-list propagation through Snapshot/P2P verified by real-daemon tests (announced list learned with NO STS_GUEST_BOOTSTRAP, durable across restart, used for relocation recovery; cross-guest fan-out); Worker origin rollover + bootstrap death + cold isolate on REAL workerd (W12); origin refresh fails closed without anchor (W11) and validates NetworkID/freshness/expiry/monotonic revision (W13-W16); Agent consumer validates NetworkID/freshness/expiry/revision before adopting master_api (GP3); authenticated/auditable registration route POST /swarm/v1/admin/guests (approve/revoke, persist+re-announce, 401/400); optional installer/guest-provision.sh with LOCAL-only credentials + fail-closed validation (dry-run, missing trust/origin/credentials refused); no-CF path unaffected. Live Worker TRUST_PUB pin + live deployment = operator actions (optional). |
| T21 | Mandatory controller root-equivalent authority on dedicated nodes | WITHDRAWN | Not an implementation requirement. Do not create ToS migration, root executor or root-authority tests without a new explicit dated operator decision. |
| T22 | Pre-VPS2 real-host qualification: validate VPS-0 and VPS-1 using operator-authorized credentials; verify domain/TLS/8080, signer/NetworkID, Guest trust and official Ookla behavior; protect UAEG and VPS-1 production | **IN PROGRESS (V7b 6 Dec)** | VPS-1 read-only qualification COMPLETE via operator-authorized UAEG (0 modifications): Debian 13 amd64; speedtestserver.service = PARENT repo native daemon (not the Swarm controller, not enrolled, empty registry — untouched); *.lumajangnetworks.my.id TLS valid to 2027-01-08; UAEG 3902 protected; REAL official Ookla CLI 1.2.0.84 (sha256-verified) non-publishing runs through hosts-override: server 66281 EXIT=0 462.3/152.9 Mbps ping 62.8ms loss 0.39% persisted=false; server 48532 EXIT=0 488.1/78.6 Mbps persisted=false. VPS-0 preflight COMPLETE (read-only): Debian 13 amd64, DNS speedtest.yapsidarussalam.or.id->125.164.211.195=self, valid LE cert (SAN exact domain, to 2027-02-25), 8080 held by the PARENT-repo daemon (enrolled=false, no swarm state — replacement is the documented operator prerequisite), no firewall rules, UAEG healthy. VPS-0 V7b CONTROLLER DEPLOYMENT: in progress from the verified release. |
| T23 | Every pushed development commit has a GitHub Actions run and reaches green before next milestone; no CI bypass or branch-filter holes | **V6a REPAIRED** | Push trigger is all-branches (`["**"]`, PR #8, run 47641633475/47641688933 green). Historical flaky failures 47612205577/47616058141 were test-side TempDir-vs-agent-lifecycle races, root-caused and fixed by the `runAgent` join helper (PR #7, runs 47640278339/47641020036 green). V6a merge chain green on every exact SHA (post-merge main runs 47639722774, 47641497110, 47647405106). Keep CI enforcement intact. |

### Active findings

| ID | Priority | Finding | Required closure |
|---|---|---|---|
| F30 | P0 | (closed 6 Dec V7b) WAS: passive MasterAPI in snapshots; no force-announce route; no independent revision; inbound NodeMux did not update the Agent locator. | CLOSED-LAB (V7b): durable independent locator_revision + announce/status operator routes + all-ingress Agent adoption + direct push + Guest publication + signed ack + truthful coverage; 12 real-daemon tests + 100-daemon scale-lab phase. Evidence: v7b_locator_test.go, scalelab [8/8], W-series. |
| F31 | P1 | (closed 6 Dec V7b) WAS: static Guest lists, fixed SWARM_ORIGIN, unverified origin refresh, incomplete consumer validation, no installer provisioning. | CLOSED-LAB (V7b): guest list in SnapshotDoc + agent adoption + durable persistence; Worker origin rollover + full validation + fail-closed-without-anchor (W1-W16 on real workerd); agent consumer full policy; POST /swarm/v1/admin/guests authenticated registration (persist+re-announce); installer/guest-provision.sh optional provisioning with local-only credentials. Live pin/deployment = operator-optional. |
| F32 | — | Previous V7 draft incorrectly introduced mandatory root-equivalent Controller authority and a new ToS version. | WITHDRAWN by operator correction. Not an active feature, requirement or release gate. |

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
| V9-A1 | ≥2 physical nodes contribute actual DL payload bytes in one session | **NOT_RUN (INVESTIGATION)** | Per-node byte counters measured independently on each node |
| V9-A2 | ≥2 physical nodes contribute actual UL payload bytes in one session | **NOT_RUN (INVESTIGATION)** | Same independence rule |
| V9-A3 | Per-node bytes measured independently | **NOT_RUN** | Node-local metrics + interface counters |
| V9-A4 | Client completes; semantics + packet-loss coherence preserved | **NOT_RUN** | EXIT=0, non-publishing, loss figure within the honest band of a single-node baseline |
| V9-A5 | No single node forwards all remote payload | **NOT_RUN** | Per-NIC counters prove no mandatory transit node; reject any design that fails this |
| V9-A6 | No result inflation / no hidden bottleneck | **NOT_RUN** | Client-computed aggregate only; topology properties documented |
| V9-A7 | CPU + NIC utilization recorded; aggregate + per-node throughput reported | **NOT_RUN** | Per-node resource capture during acceptance runs |
| V9-A8 | Scale runs add physical nodes where possible | **NOT_RUN** | ≥3 physical nodes when available |

Framework: docs/architecture/distributed-data-plane-research.md
(candidates: anycast/ECMP VIP, provider L4 with DSR, LVS-DR/IPIP/eBPF
with direct return, loss-channel pinning; nothing validated). V8 stays
the working fallback until a replacement passes V9-A1..A8.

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
| Mandatory requirements evidence-backed | 100% feasible-in-lab | V6 lab evidence exists for F01–F29, but F16 is PARTIAL after code-path audit; F30/F31 remain OPEN. T22 real-host qualification and T23 CI are not passed | Operator real-world gates only |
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
commit. F32/T21 root-equivalent authority is withdrawn.
The beta.2 release CI was green on its tag, but it predates later main
changes and is not the current VPS-2 handoff candidate. Revalidate live
VPS-0/VPS-1/Guest observations and produce a new exact-SHA green signed
release before operator VPS-2 deployment. Preserve V6 lab evidence with
its environment limits; do not claim real-host acceptance or fabricate
the soak. The operator alone deploys VPS-2 and performs manual acceptance.
