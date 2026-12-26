# V49 Phase 4 — Implementation and Hardening Report

**Document ID:** SSC-V49-PHASE4 · **Date:** 2026-12-27 · **Release vehicle:** `v1.6.0-beta.7` (RC) · **Change class:** Workstream A product hardening of audit-discovered defects. Zero relay. Zero client modification. Zero gate/threshold change. Zero frozen-file edit.

## A. Change set (each row: requirement → rationale → test)

### Native measurement server (`internal/native`)

| ID | Change | Files | Regression test |
|---|---|---|---|
| N1 | 64-bit WS frame lengths with the high bit set are rejected as oversized (int64 underflow previously passed the limit check and panicked `make([]byte, negative)` — remote unauthenticated daemon kill) | `ws.go` `readWSFrame` | `TestV49WSFrame64BitHighBitLengthNoPanic` (attack frame → server survives; follow-up connection still served) |
| N2 | The live TCP lane unregisters from the distribution guard when the serving goroutine ends (was an unbounded `guardConns` leak under `STS_DISTRIBUTION_GUARD=1`); the V27-pinned `client-close` terminal is deliberately preserved (no conn-end cancel on this lane) | `mux.go` `serveNetGaugeReader` | `TestV49TCPLaneGuardUnregistersOnClose` |
| N3 | `FirstByteSeconds` (default 30, env `STS_FIRST_BYTE_SECONDS`): accept→first-byte read deadline, TLS-handshake deadline, muxPlain first-read deadline, WS-upgrade header deadline (+256-header cap); httpapi `HTTPIdleSeconds` bounds each keep-alive request-head wait and is cleared before body streaming (upload lane unaffected) | `server.go`, `mux.go`, `ws.go`, `internal/httpapi/httpapi.go`, `cmd/speedtestserver/main.go` | `TestV49FirstByteDeadlineClosesSilentSocket` (silent socket closed ~1 s; immediate client unaffected) |
| N4 | UUID-less PLOSS fallback filters by the requester's source IP (was global-latest — cross-session loss-counter leak; the event mode `ip-latest-fallback` now describes the actual behavior) | `udploss.go` `latestLossStatsForIP`, `netgauge.go` call site | `TestV49PLOSSFallbackDoesNotLeakForeignSessions` |
| N5 | One resolved version string feeds BOTH the TCP HELLO and the HTTP /hi,/hello parity banner (`-version` previously drifted between lanes) | `main.go` (`resolvedVersion` → `httpapi.Options.VersionString`) | covered by existing parity tests + version-coherence CI gate |
| N6 | The WS UPLOAD_STATS stream is capped at the AUD-38 ~15 s reference cap (was unbounded under a hostile `dur`), checked AFTER the crossing sample like the TCP lane | `netgauge.go` `startUploadStatsWS` | `TestV49WSUploadStatsStreamCap` (dur=max-int64 closes ≈15 s) |
| N7 | A WS connection is admitted ONCE into per-IP stats (was double-counted: effective WS cap 250/IP) | `ws.go` (second `RecordConnection` removed; admission owned by the multiplexer) | `TestV49WSPerIPAdmissionCountedOnce` |
| N8 | `PerIPSessionCap` is now the authoritative per-IP session bound (default 64 = the enforced upstream-parity constant; the previous "0→500" default was never enforced — production behavior unchanged) | `server.go`, `udploss.go` | existing per-IP bound tests (unchanged behavior) |
| — | Dead code removed: `serveNetGauge` (the misleading dead loop that carried the guard defer the live path lacked — the trap behind N2), `connIP`, `sendDownload` (zero callers verified) | `netgauge.go` | build/vet/suite |

### Control plane (`internal/control`, `cmd/speedtestserver`)

| ID | Change | Files | Test |
|---|---|---|---|
| C1 | ALL controller→node HTTP (admin-task delivery `deliverTo`, live-state refresh `refreshTaskState`, post-task health probe `probeHTTPHealthGuarded`) rides the SSRF-guarded transport (resolver + `ipIsPublic` dial guard, no redirects) — previously only `probeReachable` was guarded, leaving a DNS-rebinding probe oracle through heartbeat-movable endpoints | `api.go` `guardedHTTPClient`, `admintasks.go` | existing control suite green (guarded path admits the production fleet unchanged; lab policy keeps loopback labs working) |
| C2 | Operator bearer compared in constant time (`crypto/subtle`) | `main.go` `operatorAuth` | existing auth tests |

### Installer / updater (shell)

| ID | Change | Files | Test |
|---|---|---|---|
| U1 | The installer's keep/downgrade decision uses a strict SemVer 2.0.0 comparator (verbatim F27-lineage copy; single-file constraint documented) with fail-closed handling of malformed versions — `sort -V` previously ordered a final release BELOW a prerelease and silently downgraded through the installer's own swap | `installer/install-core.sh` | U12 class + new lab rows; comparator verified live (1.6.0 > 1.6.0-beta.6; malformed → exit 2) |
| U2 | Updater hardening: `--max-time 300 --connect-timeout 15` on downloads; `svc stop` failure aborts BEFORE the binary swap (journal removed, service keeps serving); journal-write failure aborts unjournalled transactions; state-commit failure keeps the journal so the next run's `swapped`-phase recovery re-converges idempotently | `auto-update.sh` | U-series lab (incl. new U15/U15b) |
| U3 | Upgrade-path binary backup: the proven-intact previous binary (+ version/digest sidecars) is backed up before the upgrade swap and RESTORED by `rollback_created` (previously a later install_failed left the host with NO binary at all) | `installer/install-core.sh` | L/K-series rollback labs |

### Documentation / configuration

- `SECURITY.md`: the stale "P0-C not implemented" claim replaced with the true implementation status + the V49 hardening backlog pointer (C3).
- `.env.example`: `STS_FIRST_BYTE_SECONDS` documented.

### New negative tests (previously-missing required classes)

- **U15** staged-phase journal recovery (crash between download and swap) — recovery completes and the same run converges through the signed channel.
- **U15b** corrupt/unknown journal phase — discarded fail-closed, run continues from a clean state.
- **U16** wrong-arch manifest — correctly-signed but foreign-arch artifact REFUSED end-to-end; installed binary untouched.

## B. Release vehicle: v1.6.0-beta.7 (F26 chain re-pinned)

- `VERSION` and `daemonVersion` → `1.6.0-beta.7` (coherence gate green).
- `CORE_SHA256` refreshed in `install-node.sh` + `install-controller.sh` (pin of the modified `installer/install-core.sh`).
- `UPDATER_SHA256` refreshed inside `installer/install-core.sh` (pin of the modified `auto-update.sh`).
- Launcher/self-repair chains unchanged in shape (K-series green in the lab).

## C. Explicit non-changes (constraint preservation)

- Evaluator/acceptance logic and thresholds: **untouched** (R15 rejection counterexamples re-run PASS).
- Architecture Constitution, CONTRACT.md, operator decision records, ToS: **untouched**.
- DNS, registration, provider infrastructure, VPSxxx: **untouched**.
- No relay, no proxy, no tunnel, no payload forwarding introduced anywhere.
- No client modification; official-client behavior surfaces (wire shapes, terminals, banners) preserved — all pre-existing parity/differential tests pass unmodified.
- Historical evidence: preserved; V48's outcome not rewritten.
