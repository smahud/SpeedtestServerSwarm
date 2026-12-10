> **HISTORICAL EXECUTION EVIDENCE — NOT CURRENT POLICY OR EXECUTION INSTRUCTIONS (2026-12-10).** This report records source, tests, infrastructure and policy at its original date. Preserve its claims as historical evidence only. Current binding policy is Architecture Constitution v1.2, `CONTRACT.md`, `TERMS_OF_SERVICE.md` (`tos-2026-12-10`), `OPERATOR_DECISION_BASELINE_2026-12-10.md` and `START_HERE.md`. Any older ToS/consent, Controller authority, enrollment or installer statements are superseded. Do not execute commands copied from this report without revalidation and explicit deployment authorization.

---

# V6 beta-completion session evidence — 2026-12-05/06 (WIB)

Operator instruction: MASTER_PROMPT_V6_SWARM_BETA_COMPLETION.md (execute to
BETA_READY; do not publish the old kit; official Ookla clients only; no
over-engineering). This report records what was implemented, tested and
verified, with exact evidence pointers. Honest labels: everything below is
LAB unless marked REAL.

## Scope executed (all four P0s + F22 remainder + F17 + F23)

| Item | Status | Evidence |
|---|---|---|
| F27 strict SemVer updater comparator | CLOSED-LAB | `auto-update.sh` semver_* functions; 42-case table `tests/installer/semver_test.sh`; U-series green through the new comparator |
| F26 signed first-install/rerun/channel chain | CLOSED-LAB | launcher CORE_SHA256 pins; embedded anchor + UPDATER_SHA256 in `installer/install-core.sh`; `tools/release-pin.sh`; lab K1–K9 in `tests/installer/run.sh` (94 checks ALL PASS) |
| F28 pending-until-ack directives | CLOSED-LAB | `ops_audit.jsonl` lifecycle queued→delivered→applied/expired/superseded; agent `applied_op` ack in the signed heartbeat binder; durable-application-before-ack with rollback; tests in `internal/swarm/p0_v6_test.go` + `internal/control/v6_test.go` |
| F29 endpoint policy / probe / seq / selfHealth | CLOSED-LAB | `EndpointPolicy` (strict daemon default + loud lab allowance), no-redirect + status-200 + dial-time SSRF-guard probes, serialized fail-visible `nextSeq`, `native.Server.Ready()` wired into selfHealth; 24-case policy table + e2e honest-native-signal test |
| F22 remainder restart/repair | CLOSED-LAB | closed action set `drain\|resume\|restart\|repair\|diagnostic`; restart = graceful self-SIGTERM via systemd Restart=always (supervisor-gated); repair = bounded checks + `maintenance_report.json`; expiry 15min; e2e tests |
| F17 Guest KV + any-node publish + node consumer | CLOSED-LAB | `guest/src/worker.ts` v3 (KV persistence, POST /publish signature-verified, freshness/monotonicity, rate limit); controller `StartGuestPublisher` + guest_locators in the signed discovery doc; agent `GuestBootstrap` verified last-resort recovery; RUNTIME tests on real workerd via miniflare (W1–W10) + Go integration (G1–G3) |
| F23 100-daemon scale lab + 1000-identity stress | CLOSED-LAB | `tests/scale/scalelab` + `tests/scale/run.sh`; evidence `report/2026-12-05-scale-lab-f23.json`; reproducible CI job `scale-lab` |
| CI push trigger repaired | FIXED | `.github/workflows/ci.yml` — `branches: ain]` was a plain YAML string since the first CI commit (only pull_request triggers ever fired); now `[main, "integration/**", "v6/**"]` |
| Controller+node self-record decay | FIXED | the health sweeper degraded the controller's own NodeActive=1 member to suspect/offline while the daemon ran (no loop refreshed it); the sweeper now refreshes `selfID` (`TestV6SweeperRefreshesControllerSelf`) |
| Updater equal-version tamper detection | FIXED | the "already at X" no-op now re-verifies the installed binary digest against the signed manifest |
| Release signer rotation | DONE | keypair #4; public `templates/release.pub` DER SHA-256 `d7f1d31bca085537c2ab4ba21ee86fe8da7de544b7d63e0f5b85378a49601c55` (rotates `6fa5a9ec…6460`); private half off-repo, delivered to the operator with the release kit; offline ceremony before production-final remains the documented requirement |

## Measured F23 results (two consecutive ALL-TARGETS-MET runs)

- 100 REAL daemons (CGO_ENABLED=0 release build config — also fixes a real
  lab crash: cgo thread-pool exhaustion at 100 processes), production
  consent path, distinct 127.100.x.y loopback addresses.
- Convergence (controller up → every node's registry holds all 100
  members): **6.1 s** (target ≤120 s; p50 5.5 s / p95 6.1 s / p99 6.1 s).
- Controller-outage recovery (restart → 100/100 nodes enrolled again):
  **1.5–4.5 s** (target ≤300 s).
- Resources: RSS avg **13.7 MB**/daemon (total 1.37 GiB for 100), state
  disk 3.4 MB.
- Throughput (F23 verdict metric): interleaved A/B matched-baseline rounds
  (controller down/up, same daemon set, fixed-duration 4×64 MiB streams).
  Server CPU-ns per transferred byte: **0.204 vs 0.205 ms/MB = 0.4 %
  overhead** (worst observed run 4.1 %) — ≤5 % target MET. Raw Mbps delta
  on the saturated 2-CPU sandbox (28–30 %) is reported alongside, honestly:
  it is the other 99 daemons' CPU demand on a toy host, not the measured
  node's own regression (its CPU-per-byte is unchanged).
- 1000-identity stress through PRODUCTION paths (real HTTP enrollment,
  controller-signed 269 KB snapshot, verified apply into fresh
  registries): enrollment p50 2.8 ms; apply p50 3.4 ms / p95 3.7 ms.
- Measured-bottleneck optimization (the only one applied, per the
  anti-over-engineering rule): heartbeat responses carry `snapshot_rev`
  and gossip exchanges carry `rev`; a node holding the same revision
  skips re-verify/re-apply of an unchanged N-member envelope. Wire fields
  are additive; the full existing suite stays green.

## Test totals this session (all LAB, this sandbox: 2 CPU, 4 GiB, go1.23.12)

- `go build ./...` + `go vet ./...` clean; `go test ./... -count=1` and
  `-race` — ALL packages green (incl. e2e daemon suites).
- New V6 regressions: 10 agent-side + 5 controller-side + 3 F17 integration
  + 42 SemVer cases + 10 workerd runtime (W1–W10) + lab K1–K9.
- Installer lab total: **94 checks ALL PASS** (L1–L10, K1–K9, semver table,
  U0–U8) through the new signed-manifest flow.
- Scale lab: two consecutive ALL-TARGETS-MET runs.

## Known gaps after this session (honest)

1. Operator-only real-world gates (CONTRACT §0.4): VPS-2 deployment +
   manual acceptance, real-host authorization evidence for typed ops,
   official-client acceptance runs, 7-day soak. Never fabricated.
2. Offline root-of-trust ceremony for the release signer before
   production-final promotion (kit carries the sandbox-generated keypair
   #4; rotation procedure documented).
3. Client-cert mutual TLS on control (documented known gap; message-level
   Ed25519 + operator bearer protect the plane today).
4. SLSA provenance attestation + full reproducible-build program
   (deterministic double builds + SBOM + provenance notes ARE in the kit).
5. Live Cloudflare guest deployment is operator-optional (implementation
   and runtime tests complete).
6. The old v1.4.0-beta.1 kit (built from 7502568) is superseded — do not
   publish it; the beta.2 kit is cut from the exact tested final commit.

## Version coherence

VERSION = daemonVersion = installer RELEASE_TAG = **1.4.0-beta.2**;
`tools/release-pin.sh` refreshes the launcher/core pins for the tag.
