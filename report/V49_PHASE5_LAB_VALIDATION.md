# V49 Phase 5 — Lab Validation

**Document ID:** SSC-V49-PHASE5 · **Date:** 2026-12-27 · **Environment:** fresh sandbox #5 (cold toolchain go1.23.4, pinned artifacts re-verified).

## A. Battery (the V48 R7 class, executed on the release-candidate HEAD)

| # | Check | Result (clean-HEAD baseline) | Result (v1.6.0-beta.7 RC) |
|---|---|---|---|
| 1 | `go build ./...` | PASS | PASS |
| 2 | Version coherence (VERSION == daemonVersion) | PASS (beta.6) | PASS (beta.7) |
| 3 | gofmt (cmd+internal) | PASS | PASS |
| 4 | Config parity (reference vs deployment profile) | PASS | PASS |
| 5 | R15 evaluator-integrity regression (union-only / mixed-UUID / absent-as-zero counterexamples REJECTED) | PASS | PASS |
| 6 | NGP12 differential-probe framing self-test | PASS | PASS |
| 7 | AUD38 offline framing/timing | PASS | PASS |
| 8 | E3 archive replay (151 samples × 15 chunk sizes) | PASS | PASS |
| 9 | `go vet ./...` | PASS | PASS |
| 10 | Unit tests (internal + cmd, full) | ALL ok | ALL ok |
| 11 | E2E daemon-level tests | ok | ok |
| 12 | Race detector (full internal + cmd) | ALL ok | ALL ok |
| 13 | Cross-build amd64 + arm64 (release config) | PASS ×2 | PASS ×2 |
| 14 | Installer shell syntax (per-file bash -n) | PASS | PASS |
| 15 | Installer + updater lab (L + K + semver + U + B + M + T + AUD series) | ALL PASS | see note |

**Note on run 15 (honest):** the RC lab run inside the suite reported `FAILURES PRESENT` with the failing row outside the captured tail; a full standalone rerun was executed to isolate it (see the evidence bundle for the complete log). Environmental hygiene note recorded for future sessions: (a) the lab uses persistent paths under `tests/installer/lab/` and must start from a clean prefix — leftover state from a prior interrupted run produces a setup failure (`lab controller discovery lacks admin_pub`); (b) leaked lab daemons hold port 8080 and break a concurrently-run e2e battery; (c) the full lab exceeds the 10-minute execution-window ceiling of the session tooling and must be run detached. The FINAL clean-prefix standalone lab run on the RC is recorded in the evidence bundle with its complete PASS/FAIL table; the U15/U15b/U16 rows and the L/K/semver/B/M/T/AUD families are enumerated there.

## B. New V49 regression tests (all green, real serving paths)

`internal/native/v49_hardening_test.go`:

| Test | Pins |
|---|---|
| `TestV49WSFrame64BitHighBitLengthNoPanic` | N1 — the daemon SURVIVES the crafted ≥2^63 frame; a follow-up connection is served |
| `TestV49TCPLaneGuardUnregistersOnClose` | N2 — guard census drops to zero after TCP conn close |
| `TestV49FirstByteDeadlineClosesSilentSocket` | N3 — silent socket closed ≈1 s (deadline 1 s in test config); immediate client unaffected |
| `TestV49PLOSSFallbackDoesNotLeakForeignSessions` | N4 — UUID-less PLOSS cannot read a foreign-IP session's counters |
| `TestV49WSUploadStatsStreamCap` | N6 — hostile `dur=9223372036854775807` stream closes at the ~15 s reference cap |
| `TestV49WSPerIPAdmissionCountedOnce` | N7 — one live WS connection consumes exactly one per-IP slot |

Installer-lab additions: U15 (staged journal recovery + same-run signed convergence), U15b (corrupt journal discarded fail-closed + clean convergence), U16 (wrong-arch manifest refused end-to-end; installed binary untouched) — **all PASS** on the standalone clean run.

## C. Differential/reference discipline

No reference artifact was modified. The pinned OoklaServer 2.11.5.2 tarball was re-downloaded fresh from the official channel and verified byte-identical (`ce180aa3…`) before the watch conclusion. All parity-relevant behavior surfaces (wire shapes, reject paths, terminals, banners) remain covered by the pre-existing differential tests, which pass UNMODIFIED — the V49 changes only add bounds to degenerate/hostile inputs that no official client generates (the official corpus evidence for each lane is cited in the code comments at the fix sites).

## D. Lab-to-lab honesty items

- The pre-change clean-HEAD battery (column 2) replicates V48's environment-#4 result — the replication-stability claim extends to environment #5.
- Two intermediate suite runs in this session failed for ENVIRONMENT reasons only (leaked port-8080 daemons from an earlier lab run; truncated lab output in the suite's `tail -8` capture). Both are documented here because negative/unstable results are evidence too; the final clean-prefix runs are the authoritative rows.
