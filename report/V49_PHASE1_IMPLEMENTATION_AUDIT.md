# V49 Phase 1 — Technical Implementation Audit

**Document ID:** SSC-V49-PHASE1 · **Date:** 2026-12-27 · **Method:** three independent read-only sub-audits (native server, control plane/security, installer/updater/recovery) + principal-agent independent verification of every CRITICAL/HIGH finding at the exact source lines + full-suite replication.

## A. Audit method and governance

Per master prompt Part XII, specialized sub-investigations were dispatched with explicit scope, frozen constraints and forbidden actions (read-only; no architectural changes). The principal agent independently re-verified each critical finding before accepting it:

| Finding | Sub-audit claim | Principal verification |
|---|---|---|
| WS 64-bit frame length panic (N1) | ws.go:323 `int64(BigEndian.Uint64)` underflows; `make([]byte, negative)` panics; no `recover()` anywhere | CONFIRMED by direct source read (ws.go:318–334) + grep (zero recover in internal/native + cmd) — remote unauthenticated process-kill on the mandatory-open 8080 surface |
| TCP-lane guard leak (N2) | live `serveNetGaugeReader` (mux.go:320) never unregisters; only dead `serveNetGauge` and the WS lane carry the defer | CONFIRMED (mux.go:342 vs netgauge.go dead path; GuardRegisterConn at netgauge.go:707/742; unregister only in ws.go:94 + dead code) |
| First-byte slowloris (N3) | no deadline before first read / TLS handshake / WS headers / HTTP keep-alive | CONFIRMED (mux.go:150 read without prior deadline; ws.go handshake loop; httpapi.go:272 keep-alive loop) |
| Unauth admin-task status reads (control HIGH-1) | node_mux.go:167-186 serves state/output/exit_code unauthenticated | CONFIRMED — but the fix is a control-plane API change → routed to the operator queue (see §D), NOT silently implemented |
| Installer `sort -V` downgrade (U1/D2) | install-core.sh:1659 version decision uses `sort -V`, which orders `1.6.0` BEFORE `1.6.0-beta.6` (prerelease ABOVE release) | CONFIRMED by live experiment (`printf '1.6.0\n1.6.0-beta.6\n' \| sort -V \| head -1` → `1.6.0`) — an installed FINAL vs prerelease channel is judged "older" and silently downgraded through the installer's own swap, bypassing the updater's strict anti-rollback (F27) |
| Updater failure-path residuals (U2) | no download timeout; `svc stop` unchecked; commit-write failures silenced | CONFIRMED at auto-update.sh fetch/613/634-635 |
| Installer upgrade binary loss (U3/D1) | upgrade `mv` overwrites the working binary with no backup; `rollback_created` rm's it → host left with NO binary | CONFIRMED (install-core.sh:1790 vs 408) |

## B. Implementation map (verb → handler, authoritative)

The full verb→handler map, session-lifecycle narrative, byte-counter/attribution topology and metrics event taxonomy were re-derived and are confirmed accurate as documented by the V47/V48 chain (TCP lane `dispatchCommand` netgauge.go:695+; WS lane `serveNetGaugeWS` ws.go:39+; UDP lane `ServeUDP`/`udpCount` udploss.go:246+/309+; HTTP parity surface httpapi; attribution registries `uploadSessions`/`downloadSessions` + loss registry `s.sessions`; metrics sink jsonl 64 MiB rollover). One correction to the historical comment record: `distribution_guard_test.go:251` claims "the TCP lane always did" unregister — the LIVE TCP lane did NOT (see N2); the test comment was factually wrong for the live path.

## C. Defect register (V49 disposition)

**Fixed this session (Phase 4, each with a regression test):**

| ID | Severity | Defect | Fix |
|---|---|---|---|
| V49-N1 | CRITICAL | WS 64-bit frame length ≥ 2^63 → negative `make([]byte, plen)` → unrecovered panic → remote daemon kill | `plen < 0 \|\|` guard → errFrameTooBig (RST) — ws.go readWSFrame |
| V49-N2 | HIGH | Live TCP lane leaks guard registrations forever (STS_DISTRIBUTION_GUARD=1) | deferred `GuardUnregisterConn` in `serveNetGaugeReader` mirroring the WS lane; V27-pinned "client-close" terminal preserved (no cancelStats on this lane) |
| V49-N3 | HIGH | No accept→first-byte / TLS-handshake / WS-header / HTTP-idle deadline (slowloris holds all 4096 slots) | `FirstByteSeconds` config (default 30, env `STS_FIRST_BYTE_SECONDS`) applied at muxConn first read, TLS handshake, muxPlain first read, WS handshake headers (+ header-count cap 256); httpapi `HTTPIdleSeconds` bounds each keep-alive request-head wait, cleared before body streaming |
| V49-N4 | MEDIUM | UUID-less PLOSS fallback is GLOBAL-latest while labeled `ip-latest-fallback` — cross-session information leak (any probe reads another client's loss counters) | fallback now IP-filtered (`latestLossStatsForIP`) |
| V49-N5 | MEDIUM | `-version` flag drifts: TCP HELLO overridden but HTTP /hi,/hello keep the package default | single `resolvedVersion` wires both lanes |
| V49-N6 | MEDIUM | WS UPLOAD_STATS stream uncapped (TCP lane caps at ~15 s AUD-38 parity) — hostile `dur=max-int64` streams forever | same cap on the WS lane, checked after the crossing sample (mirrors TCP ordering) |
| V49-N7 | MEDIUM | Every WS connection admitted TWICE into per-IP stats (effective WS cap 250/IP) | admission owned solely by the multiplexer |
| V49-N8 | MEDIUM | `PerIPSessionCap` knob documented (0→500) but never read; enforced constant 64 | knob wired, default 64 (upstream parity; the previous 500 default was never enforced — behavior unchanged) |
| V49-U1 | HIGH | Installer `sort -V` downgrade (see §A) | strict SemVer 2.0.0 comparator (verbatim F27 lineage copy; single-file constraint documented) + fail-closed on malformed versions |
| V49-U2 | MEDIUM | Updater: unbounded download; unchecked `svc stop`; silenced journal/commit write failures | `--max-time 300 --connect-timeout 15`; stop-failure aborts BEFORE the swap; journal-write failure aborts unjournalled transactions; commit failure keeps the journal → next-run `swapped`-phase recovery re-converges idempotently |
| V49-U3 | HIGH-MED | Installer upgrade path loses the previous binary on later install_failed | pre-swap backup (`binary.pre-upgrade` + sidecars) restored by rollback_created |
| V49-C1 | MEDIUM | SSRF: admin-task delivery/refresh/health-probe used plain http.Client (DNS-rebinding probe oracle via heartbeat-movable endpoints) | all controller→node HTTP rides the SSRF-guarded transport (same dial guard as probeReachable) |
| V49-C2 | LOW | Operator bearer compared non-constant-time | `crypto/subtle.ConstantTimeCompare` |
| V49-C3 | LOW | SECURITY.md stale "not implemented" claim | corrected with implementation status + backlog pointer |

**Dead code removed:** `serveNetGauge` (the misleading dead loop that carried the guard defer the live path lacked), `connIP`, `sendDownload` — verified zero callers.

**New negative tests added (installer lab):** U15 (staged-phase journal recovery), U15b (corrupt journal discarded, fail-closed continue), U16 (wrong-arch manifest refused end-to-end) — previously-untested required classes from the master prompt's negative-test list.

## D. Routed to the operator decision queue (NOT silently implemented — control-plane/API or policy changes)

1. **Node-side admin-task status reads are unauthenticated** (`GET /swarm/v1/admin/tasks/{id}` returns redacted root-command output, exit codes, failure reasons on the public 8080 surface; task IDs transit in cleartext on the delivery hop). Sound fix = controller-SIGNED status queries verified against the node's pinned anchor (a wire-API change requiring coordinated fleet deployment). Options in the queue with a design sketch.
2. **TOFU trust bootstrap over plain HTTP pins BOTH the controller key and the admin signer** (installer warns but proceeds). Proposal: refuse `http://` bootstrap without an explicit loud override + out-of-band `STS_TRUST_PUB`. The live fleet's discovery advertises an `http://` FALLBACK locator — behavior change needs an operator call.
3. **`routelink` executor op validates structure but not a controller-signed lease** (`Iface` never validated; the executor trusts the daemon's claim). Fix = include and verify the signed LeaseEnvelope in the typed op.
4. **Unauthenticated gossip/relay endpoints have no inbound rate limiting** (CPU/journal-write amplification on the mandatory-open port). Fix = per-IP token bucket + journal coalescing.
5. **Daemon-writable update-critical state** (`$STATE` chowned to the service user; anti-rollback is advisory against a daemon compromise) and **no fsync anywhere in the transaction chain** (power-loss class) — both are hardening directions with operational trade-offs.
6. VPS-2 dormant legacy binary (`/opt/speedtestserver/bin/speedtestserver`, beta.1) + provider nPerfServer (observed at 1336% CPU) + operator loopback speedtest crons (C5 dedicated-host concern — revalidated PRESENT); VPS-1 `.env` master-domain drift (alias currently resolves correctly).

## E. What is solid (re-confirmed)

Ed25519-everything authority model; four independent anti-rollback axes (heartbeat seq / node request seq / registry epoch+revocation / manifest+locator revisions); fail-closed discipline across signed routes, enrollment, and executor ingress; the root executor's sealed-task boundary (unix-socket-only, argv-only, durable-accept-before-ack, interrupted-never-re-executed, secret redaction); the updater's strict-SemVer comparator and §10.1 manual-swap realignment; the installer's end-to-end signed chain and idempotency proofs; guest worker serving only controller-signed, freshness-checked records.
