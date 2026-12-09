> **HISTORICAL BASELINE — 2026-12-09:** Preserve this document as historical context/evidence. It is not the current architecture authority. Read docs/context/START_HERE.md and docs/architecture/OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md. Any conflict with automatic install+accept membership, full root-equivalent Controller authority, VPS-1 native membership and Guest provisioning, shared Guest metadata exchange, or direct multi-physical-node DL/UL distribution through the VPS-1 registered endpoint is superseded. Historical PASS claims remain limited to the exact scope/environment/SHA originally tested and do not prove the newly approved requirements.

---

# FINAL SWARM READINESS — V3 execution session (29 November 2026)

**Executor:** coding agent session per `MASTER_PROMPT V3` (user-supplied).
**Repository state at start:** `main` = `1914088` (context docs only),
`phase-a/p0-trust-auth` = `78dbbbf` (P0 trust/auth + phase-b agent, unmerged).
**This report:** gate-by-gate status with evidence. Missing evidence is not
PASS. Everything below ran in the authorized lab (this sandbox); no
production/VPS changes were made. UAEG, VPS-0/1/2 were NOT touched.

## A. Consolidation record (V3 §1)

| Ref inspected | SHA | Disposition |
|---|---|---|
| `main` | `19140880` | integration base (both context docs preserved) |
| `phase-a/p0-trust-auth` | `78dbbbf` | MERGED into `integration/v3-consolidation` (clean, no conflicts); unique workstream preserved |
| tags v0.1.0 … v1.2.0 | — | history preserved, not rewritten |
| tracked artifacts | `guest/node_modules` (522k lines), `daemon.pid`, `pid` | REMOVED from tree + gitignored (F14) |
| local worktrees | none beyond the main checkout | — |

Integration branch: `integration/v3-consolidation` from `origin/main` +
merge + the commits listed in section E. Working tree clean after every
milestone commit. No force-push, no history rewrite, no branch deletion.

## B. Gate matrix T01–T18 (V3 semantics)

| Gate | Status | Evidence (this session) |
|---|---|---|
| T01 controller/node modes, 8080-only | **PASS (LAB)** | `tests/e2e/daemon_swarm_test.go`: TestDaemonControllerNodeE2E (controller-only: no native HI; control up; admin 401), node daemon native HI→HELLO + gossip health on the same 8080; TestDaemonNodeActiveMatrix (absent/0=controller-only; 1=dual, one member record, native live; malformed → exit 78). LAB CAVEAT: independent 8080 sockets realized via loopback aliases (127.0.0.1/.2/.3) — netns without root veth is unavailable in this sandbox (unshare works, no veth bridging). |
| T02 identity/consent/auth | **PASS (LAB)** | N1 replay, N2 role forgery, N3 duplicate-ID, N9 NodeID↔fingerprint, N10 revoked re-enroll, N11 endpoint-swap, consent gate (agent refuses without durable record; constructor fails closed without gate), N13 persistence-failure not acknowledged. Daemon e2e: consent via real `--accept-terms` process invocation. |
| T03 independent daemons + peer exchange | **PASS (LAB)** | TestDaemonTwoNodePeerExchange: 3 real processes (controller + 2 nodes on independent 8080 sockets), both enrolled, both registries converged (≥2 members), direct peer gossip POST answered with the controller-signed snapshot incl. controller location. |
| T04 ≥100-identity sparse chain | **PASS** | `internal/swarm/chain_test.go` TestSparseChainConvergence100: 100 identities, one-record seeds (no registry injection), 4-hop prompt chain node81→98→76→54→198 + 95 extras; convergence to identical controller-signed revision + node198 endpoint + MasterAPI; node81 re-enrolls EXACTLY ONCE. |
| T05 endpoint/IP change, recovery | **PARTIAL** | N12 heartbeat endpoint-move under node key; long-offline recovery via durable peer cache (chain test); restart identity stability (T-A3); controller-outage pending behavior (T-A5). NOT run: controller IP change with stale DNS, simultaneous multi-node changes, partition/merge sweeps at daemon level. |
| T06 controller outage independence | **PARTIAL** | Agent → pending on unreachable controller (unit + e2e log evidence); native plane independent by construction and e2e-verified while control exercised (T-D4). P2P continuation during outage not separately instrumented. |
| T07 CF guest signed snapshot | **PARTIAL (live CF PENDING)** | Worker rewritten discovery-only (F08): signed discovery doc cached, Ed25519-verified against pinned key when set, last-known-good under outage with bounded staleness, no payload/no proxy; typecheck clean. N17 verifies the controller side (signed, coarse, exact payload bytes). Live deploy NOT done (operator-optional; not authorized for this session's scope). |
| T08 authorized typed maintenance | **NOT IMPLEMENTED (substrate only)** | Consent + admin-authorization flags + audit-record substrate exist; the typed maintenance API itself (drain/restart/repair endpoints with privilege isolation) was not built this session — honest gap, see F11. |
| T09 signed updates | **PARTIAL (historical)** | auto-update.sh carries lock/probe/rollback from prior phases; anti-rollback monotonicity + crash-mid-swap transactional tests NOT added this session (F13 remains open). |
| T10 native parity + official client | **PASS (LAB, prior + regression)** | Full battery re-run green this session: battery_test (NetGauge flow, byte-exact download, inclusive upload, three-strikes, UDP loss, HTTP surface), sslprops_test (official SSL-properties semantics A/B/C/D scenarios), parity/hosttester suites. Real official-CLI run NOT performed in this session (reference repo private; Ookla API reachability from sandbox untested) — hosts-override runbook documented for the operator. |
| T11 100/1000 load | **PARTIAL** | 100-identity convergence test (real HTTP) passes in ~1s; 1000-identity load + resource metrics + throughput delta NOT measured. |
| T12 fault/security | **PARTIAL (broad)** | N-suite + race detector on the full suite (incl. e2e daemons) + fuzz seeds (native fuzz_test) + malformed-field rejections + disk-full simulation (N13 read-only dir) + clock-skew (N12). Not exhaustive adversarial sweeps. |
| T13 real VPS deployment | **PENDING** | VPS-2 NOT deployed (per V3: operator executes the verified command later). Isolated-lab equivalents marked LAB above. |
| T14 consolidated main + clean release | **PASS pending merge/CI** | This report + README/CONTRACT/ToS current; tree clean of artifacts; full suite green (build/vet/test/race + cross-build amd64/arm64 + installer lab + worker typecheck); CI workflow covers all of it. Merge to `main` + tag `v1.3.0` + signed release artifacts executed as the final step (see section E for the exact SHAs). |
| T15 dedicated-host ToS + consent runtime | **PASS (consent/ToS/revocation); admin path PENDING** | ToS `tos-2026-11-29` with dedicated-host declaration + optional `--admin-authorized` typed-admin consent + revocation; durable identity-bound consent enforced (fail-closed) at enroll and installer; leave/offline-leave tested (N8, uninstall lab L8). |
| T16 geographic inventory | **PASS (LAB)** | N14/N6 + e2e: five exact-name fields parsed/validated, coarse fields in member records, exact NodeAddress ONLY in durable protected inventory (admin-auth route), never in snapshots/gossip; registry + inventory survive restart. |
| T17 installer prepare/pause/resume | **PASS (LAB; live-URL fetch verified post-release — see E)** | tests/installer/run.sh L1–L8 ALL PASS: CONFIG_REQUIRED first run (no unit created), consent step, install with sha256-verified binary, ENROLLED/NATIVE_READY_PENDING status, idempotent no-restart rerun, invalid-config no mutation, one-missing-file restore, uninstall preserving state. NodeActive absent from all templates; 8080-only node config. |
| T18 UAEG continuity | **PARTIAL (continuity by non-interference; no diagnostic performed)** | No UAEG access attempted or made this session (VPS-0/1 untouched — continuity preserved); clean 8080-only node path proven without any UAEG dependency. Authorized non-disruptive UAEG diagnostic NOT demonstrated; credentials not used, not logged. |

## C. Findings F01–F14 (final status)

| ID | Status | Disposition this session |
|---|---|---|
| F01 hardcoded consent | **FIXED** | `internal/consent`: durable, identity-bound, version-pinned record; agent enrolls ONLY after `RequireConsent` passes; ToS bumped to `tos-2026-11-29` with dedicated-host/admin terms. |
| F02 nil trust/signer | **LARGELY FIXED** | Controller signer generated/loaded durably (0600, mode-checked); no-signer authority serves 503 (N16); distinct release signer key; nodes pin STS_TRUST_PUB; no shared node credential (node routes use node-key proofs). REMAINING GAP (documented): offline root-of-trust hierarchy + client-cert control transport. |
| F03 enrollment checks | **FIXED** | NodeID==fingerprint(PubKey); full-metadata binder; single locked section; revoked re-enroll rejected; cap only for new members. |
| F04 persistence errors | **FIXED** | saveMembers/Inventory return errors; enroll not acknowledged + rolled back on write failure (N13); corrupt registry refuses startup. |
| F05 heartbeat/health | **FIXED** | Signed heartbeats (skew ≤300s), durable LastSeen (T-D3), health sweeper, bounded reachability probes. |
| F06 P2P wiring | **LARGELY FIXED** | Gossiper in the real runtime loop; envelopes verified before application; durable peer cache; advances() counting fix; node mux serves gossip; anchor required for P2P. REMAINING: T05 multi-change scenarios, instrumentation. |
| F07 manifest flow | **PARTIAL** | MasterAPI travels inside signed snapshots (T04/T03 evidence); manifest verification unchanged from Phase A. Endpoint auto-detection not implemented. |
| F08 worker | **REWRITTEN** | Discovery-only signed-cache guest; proxy lanes + direct-edge lanes REMOVED (frozen per V3). Live deploy PENDING operator. |
| F09 installer | **FIXED** | Full config-first flow (see T17); STS_* canonical env + legacy mapping; role separation; NodeActive absent default. |
| F10 unit lifecycle | **PARTIAL** | Unit contract written (Restart=always, RestartPreventExitStatus=78, non-root, hardened); lab shim proves enable/start/no-restart semantics; REAL reboot/crash-loop evidence PENDING a real host. |
| F11 admin adapter | **OPEN (substrate only)** | Typed maintenance API not implemented; consent/authorization/audit flags exist; MANAGED_READY not claimed. |
| F12 inventory | **FIXED** | T16 above. |
| F13 updater hardening | **PARTIAL (untouched this session)** | Honest: no new anti-rollback/transactional-swap work this session; remains on the deferred list. |
| F14 repo hygiene/CI | **FIXED** | Artifacts removed; CI full coverage (unit+e2e+race+installer+worker+cross-build); README/CONTRACT/ToS current; no credentials ever written to the repo (verified by scan before push). |

## D. Operator handoff (V3 §10)

**Verified install commands (release v1.3.0):**

Controller (VPS-0):
```
curl -fsSL https://raw.githubusercontent.com/smahud/SpeedtestServerSwarm/v1.3.0/install-controller.sh | bash
```
Node (VPS-2):
```
curl -fsSL https://raw.githubusercontent.com/smahud/SpeedtestServerSwarm/v1.3.0/install-node.sh | bash
```

- First run stops in `STATUS=CONFIG_REQUIRED` (exit 10) after preparing
  `/opt/speedtestserver[-node]/{.env,OoklaServer.properties}`.
- Edit the two files (node `.env` mandatory fields listed in README), then
  rerun the same command with `--accept-terms` (add `--admin-authorized`
  only if you authorize typed administration).
- Expected post-install: `STATUS=CONTROLLER_READY` (controller-only) /
  `STATUS=NATIVE_READY_PENDING_ENROLLMENT` or `ENROLLED` (node), health at
  `http://127.0.0.1:8080/swarm/v1/health` = `ok`.
- The node's pinned trust anchor: read
  `/var/lib/speedtestserver/controller_signer.json` on VPS-0 (the 64-hex
  public half of `priv`), set it as `STS_TRUST_PUB` in the node `.env` to
  enable P2P signed gossip.
- Rollback/leave: rerun with `--uninstall` (preserves identity/consent;
  `--purge` removes state).
- After running the VPS-2 command the operator must verify: unit active +
  enabled, health `ok`, `STATUS=ENROLLED` on rerun, membership visible on
  the controller (`GET /swarm/v1/members` with the operator bearer), and
  the official-CLI hosts-override runbook (docs/operations/runbook.md) for
  the real-client acceptance pass.

**GO/NO-GO:**

| Item | Verdict |
|---|---|
| Lab readiness (this session) | **GO** — full suite green incl. race, installer lab, 100-identity convergence |
| VPS-2 installer handoff | **GO for the command above** (lab-proven; real-systemd reboot/crash evidence still to be collected by the operator after deploy) |
| Production swarm (multi-VPS soak) | **NO-GO until** T05/T06/T09/T11 batteries and the real-host soak are completed |
| Official Ookla platform acceptance | **NO-GO / NOT CLAIMED** (protocol parity only) |
| Hybrid migration | **DEFERRED (frozen)** per V3 |

## E. Session commit record (integration branch)

1. `chore(repo): remove tracked artifacts` — F14 cleanup
2. `feat(p0): durable consent gate …` — F01–F06 core implementation
3. `feat(e2e): real multi-daemon lab …` — T01/T02/T03 daemon evidence
4. `fix(httpapi): upload path ends the connection loop` — race fix
5. `fix(test): synchronize sslprops daemon log buffer`
6. `feat(installer): config-first one-command installers …` — T17
7. `feat(guest): discovery-only signed-cache worker` + discovery endpoint
8. `docs: README/CONTRACT/ToS + this report`

Full verification evidence (commands, exit codes): `go build ./...` OK,
`go vet ./...` OK, `go test ./... -count=1` all 7 packages ok (106 passing
test functions incl. the 100-identity chain), `go test ./internal/... -race
-count=1` ok (5/5), `go test ./tests/e2e/ -race -count=1` ok,
`tests/installer/run.sh` ALL PASS (L1–L8), `guest: tsc --noEmit` clean,
cross-build linux/amd64 + linux/arm64 OK. Installer live-URL fetch from the
published v1.3.0 release re-verified post-tagging (CONFIG_REQUIRED first
run over real HTTPS without local overrides).

Toolchain: go1.23.4 linux/amd64 (installed under the agent workspace);
sandbox kernel loopback aliases used for independent 8080 sockets.
