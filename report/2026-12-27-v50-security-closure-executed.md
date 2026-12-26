# V50 — Security-backlog closure + dual release ceremony + fleet hygiene (executed)

**Document ID:** SSC-V50-EXEC · **Date:** 2026-12-27 · **Mandate class:** full completion ("lanjutkan sampai benar-benar selesai dan memenuhi target dan semua batasan dan ketentuan yang sudah di kunci dan disepakati sebelumnya" — the V45 §1 precedent: the operator decision queue resolves per the recorded agent recommendation; all locked constraints held).

**Baseline:** `main` = `bd3f3fc` (V49 closing; CI #51999359909 SUCCESS on the beta.7 tag SHA verified fresh; zero commits post-V49). **Session commits:** `39116b7` (V50 security-backlog closure + RC v1.6.0-beta.8) + the docs closing commit.

## A. V49-Q1 executed — v1.6.0-beta.7 release ceremony + signed fleet deployment (option (a), the recorded agent recommendation)

The hardening RC carrying the N1 CRITICAL remote-crash fix is now LIVE on the whole fleet:

1. Kit built + signed ON VPS-0 (root-held signer keypair #6; deterministic double-build; manifest round-trip + tamper-negative + launcher-pin cross-checks all executed and passed).
2. 13/13 chunked UAEG transfer, archive digest + per-file SHA256SUMS double-verified.
3. **GitHub release 498829674** published; every live download URL re-fetched and byte-identical (13/13).
4. Signed fleet deployment VPS-1 → VPS-2 → VPS-0 (per-node pre-update backups; updater digest-pinned; Ed25519 manifest + anti-rollback verified on-node): all three nodes `committed 1.6.0-beta.7`, kit digest on disk, LKG sidecars live (rollback point = beta.6).
5. Post-deploy: registry revision 456, 3/3 members beta.7 healthy+reachable with fresh heartbeats; signed discovery live (canonical locator, node_count 3, lease fresh); external hello 200 ×3.

Full record + digests: [evidence/beta7-release-ceremony.md](evidence/v50-security-closure/beta7-release-ceremony.md).

## B. V49-Q3 executed — fleet hygiene under the locked §0.2.2 dedicated-host term

1. **VPS-2 dormant legacy beta.1 tree removed** (byte-exact backup first; rollback documented) — the drift hazard is gone.
2. **VPS-2 operator measurement crons removed** (backup of crontab; zt-moon-updater kept — management infrastructure).
3. **nPerfServer stopped + disabled on BOTH worker hosts** (VPS-2 measured at 1336% CPU by V49 — a benchmark workload competing with the measurement service, load 6.6–7.6; reversible, unit files preserved, rollback = one command).
4. **VPS-1 .env master-domain normalized** to the V44 canonical domain (backup; service restarted; agent re-seeded canonically; heartbeats resumed; the signed locator remains authoritative).
5. ZeroTier deliberately untouched (operator access-path infrastructure). Post-cleanup VPS-2 top CPU consumer: 0.5%.

Full record + rollback procedures: [evidence/fleet-hygiene-v50.md](evidence/v50-security-closure/fleet-hygiene-v50.md).

## C. V49-Q2 executed — the security backlog IMPLEMENTED (RC v1.6.0-beta.8), not waived

All five routed items closed at source with regression tests (the wire-API change ships coordinated: both sides in one binary, deployed through the signed channel in §D):

| ID | Item | Fix (each with regression tests) |
|---|---|---|
| V50-S1 (HIGH) | Unauthenticated node-side task-status reads (public 8080; redacted root-command output + exit codes + enumeration oracle) | `admintask.StatusQuery`: controller-SIGNED, bound {NetworkID, TargetNode, TaskID}, 90 s default TTL (5 min cap), executor-side nonce replay cache. New executor ops: `status_signed` (verify: signature vs root-owned pinned anchor, binding, window, nonce) and `sign_status` (controller-role-only minting with the root-held admin signer; node-role REFUSES — a node can never mint read authority). The node mux GET requires `X-Status-Query`; unsigned callers get a uniform 401 with NO task-existence information. The controller's remote refresh path signs per poll. |
| V50-S2 | Plain-HTTP TOFU bootstrap (warned + proceeded; on-path anchor substitution) | Installer now FAILS CLOSED on `http://` masters without an out-of-band pinned `STS_TRUST_PUB` or the explicit loud override `STS_ALLOW_HTTP_TOFU=1` (labs/emergency). Lab rows U17/U17b pin both paths. |
| V50-S3 | routelink op trusted the daemon's lease claim; Iface never validated | Executor anchor gains a pinned `controller_pub`; the "add" direction re-verifies the controller-SIGNED lease envelope itself (signature, network/target binding, expiry, exact {vip, prefix, iface} match with the typed request); Iface structurally validated; "del" stays lease-free (safety cleanup). The daemon's RouteApply carries the envelope end-to-end. Pre-V50 anchors fail closed for "add" (route leases are dormant in production — fabric out of scope per V30 — so no live flow regresses). |
| V50-S4 | No inbound rate limiting on unauthenticated gossip/peerloss (CPU amplification) | Per-IP token bucket (default 600/min = 10/s per IP, burst 300, bounded 8192-entry table; ~1000x reduction of single-source signature-verification load). Sized with 5x headroom over the 100-daemon scale-lab profile (4 peers/round × 2 s) and proxy-aggregated peers; operator-tunable (`STS_GOSSIP_RATE_PER_MIN`/`STS_GOSSIP_RATE_BURST`, 0 = off). **CI scale-lab (100 real daemons) green with the limiter live — the default is proven at target scale.** |
| V50-S5 | No fsync anywhere in the transaction chain; daemon-writable update state | New `internal/durable.WriteFileAtomic` (tmp + fsync file + rename + fsync dir) applied to every durable control-plane persist: executor tasks/sign_seq, controller members/inventory/ops/admin_tasks/locator, agent seq/maintenance/route_lease/master_locator, Registry.Save. `auto-update.sh` fsyncs the journal/commit/LKG/binary-swap AND chowns `installed_version` + digest sidecar + `update.txn` to root:root 0644 (the daemon user can read but never modify the anti-rollback authority — no Go code reads/writes that file, verified by grep). |

**Honest residual (documented, not silently waived):** the `$STATE` directory remains daemon-writable overall (registry/locator/identity need daemon writes; moving them to root-mediated IPC is an architectural change with operational trade-offs — recorded as the remaining V49-Q2 item-5 direction); mTLS on the control plane remains the known CONTRACT §3 gap (message-level Ed25519 + operator bearer + the sealed task channel remain the current controls).

## D. v1.6.0-beta.8 — release ceremony + fleet deployment (EXECUTED)

1. CI on the exact pushed SHA `39116b74…`: run #52012796383 — attempt 1 failed ONLY on the two tag-dependent T6p rows (the tag did not exist yet — the recorded beta.6/beta.7 precedent); the tag `v1.6.0-beta.8` was pushed pointing at this exact SHA and **attempt 2 is GREEN** (build-test + scale-lab success; the T6p pins verified against the real tag).
2. Kit built+signed on VPS-0 (signer #6). Honest incident: a first build attempt was clobbered by an accidentally-concurrent second build (detected: 0-byte SHA256SUMS) — cleaned and rebuilt ONCE cleanly (KIT COMPLETE, all self-checks passed).
3. 25-chunk transfer with per-chunk retry (hardened against the session's VPS-0 uplink flaps): archive digest verified + per-file SHA256SUMS 10/10 OK.
4. **GitHub release 498923720** — 13 assets, every live URL re-fetched and byte-identical (13/13). amd64 `aa6128a3…`, arm64 `e2c36cad…`, updater `5fc0e317…`, anchor `b1c483c6…` (#6 unchanged).
5. Signed fleet deployment VPS-1 → VPS-2 → VPS-0 (per-node backups; updater digest-pinned): all three nodes `committed 1.6.0-beta.8`, on-disk digest == kit, LKG sidecars live (rollback point beta.7), hello parity ×3. Post-deploy: registry revision 468, 3/3 members beta.8 reachable with fresh heartbeats; signed discovery live; external hello 200 ×3.
6. **Live security verification on the production fleet:** unsigned `GET /swarm/v1/admin/tasks/{id}` → **HTTP 401 "signed status query required"** (S1 proven in production). The S4 limiter at production defaults intentionally absorbs ≤300-burst/≤10/s-sustained per IP (both live burst probes stayed under the engagement threshold by design; the mechanism is regression-proven with a pinned budget and the CI scale-lab is green with the limiter live).

## E. Watch cycle (fresh; artifact channel FIRST per the V49 Phase 8 continuity contract)

- CLI artifact channel: ALL versions 403 (1.3.0.102 … 2.0.0) — H-V49-08 persists.
- **Honest new note:** the OoklaServer stable-channel tarball URL now ALSO returns S3 AccessDenied from this vantage (it was byte-identical-downloadable in V48/V49) — H-V49-08 extends to both official artifact channels from this environment.
- Live config fresh capture: D5/D6/W4 watch keys ALL ABSENT; dynamic scaling ON (unchanged); saveTestResultUrl present (unchanged).
- **Verdict: EVERY register-reopening condition UNMET.** Distribution C remains TECHNICAL NO-GO for the pinned client set.

Record: [evidence/watch-cycle-2026-12-27.md](evidence/v50-security-closure/watch-cycle-2026-12-27.md).

## F. Verification battery (the V48 R7 class + installer lab, on the exact release tree)

| # | Check | Result |
|---|---|---|
| 1 | go build / gofmt / go vet | PASS / clean / clean |
| 2 | Version coherence (VERSION == daemonVersion == installer RELEASE_TAG) | PASS (1.6.0-beta.8) |
| 3 | Full unit suite (internal + cmd) | ALL ok |
| 4 | Race detector (full) | ALL ok |
| 5 | E2E daemon battery | ok |
| 6 | Config parity | ALL PASS |
| 7 | R15 evaluator-integrity regression (counterexamples REJECTED) | ALL HOLD |
| 8 | NGP12 / E3-replay / differential python suites | ALL PASS |
| 9 | Guest suite (tsc + vitest) | 16/16 PASS |
| 10 | Cross-build amd64 + arm64 | PASS |
| 11 | Shell syntax (all production scripts) | PASS |
| 12 | Installer + updater lab | **239/241 PASS — the only 2 FAILs are the tag-dependent T6p rows (validate in CI on the pushed tag per the beta.6/beta.7 precedent)** |
| 13 | CI on the pushed SHA | see the closing commit message (recorded post-push) |
| 14 | CI on the release tag | see the closing commit message (recorded post-push) |

New regression tests shipped: admintask status-query battery (sign/verify round-trip, foreign signature, expiry, binding matrix, TTL cap, tampered bytes), executor status_signed/sign_status + nonce replay + node-role refusal + routelink lease matrix (no-lease/no-anchor/mismatch/foreign-node/expired/bad-iface), control mux 401/200/replay + gossip 429 burst, durable write semantics, installer U17/U17b.

## G. Constraint discipline (held throughout)

- Evaluator/acceptance logic and thresholds: UNTOUCHED (R15 re-run PASS).
- Architecture Constitution, CONTRACT.md, operator decision records, ToS: UNTOUCHED.
- No relay, no client modification, no published results; no DNS/registration/provider mutation; VPSxxx untouched (LOCKED).
- Credentials never entered the repo/evidence/logs.
- Every fleet action reversible with documented rollback (backups listed in the evidence records).

## H. Acceptance (honest, unchanged where no new evidence applies)

The strict gate was EXECUTED AS A MACHINE on the actual state (sessioneval built from the exact release tag `v1.6.0-beta.8`; evaluator logic UNTOUCHED; bundle [gate-bundle-v50.json](evidence/v50-security-closure/gate-bundle-v50.json) → [gate-result-v50.txt](evidence/v50-security-closure/gate-result-v50.txt)): **G1 PASS · G2 PASS · G3 FAIL (honest — combinations 01/12/02/012 not covered; the distribution mechanism remains absent; every reopening condition UNMET) · G4 PASS · G5 PASS (deployed basis v1.6.0-beta.8, CI green on the exact SHA == tag) · G6 NOT_VERIFIED (operator sign-off)** → **overall NOT_VERIFIED, exit 2 — BETA_READY stays NO; VPSxxx stays LOCKED.** The operator queue after V50: G6 sign-off and the G3 formal disposition remain the operator-owned decisions; the V49-Q1/Q2/Q3 queues are now EXECUTED.

Register: [REQUIREMENT_TRACEABILITY_V50.md](REQUIREMENT_TRACEABILITY_V50.md) · Evidence: [evidence/v50-security-closure/](evidence/v50-security-closure/).
