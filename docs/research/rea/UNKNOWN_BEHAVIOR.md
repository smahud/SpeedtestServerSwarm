# REA — Unknown / Unresolved Behavior Register

**Document ID:** SSC-REA-UNKNOWN-V21
**Date:** 2026-12-15 (V21 differential campaign update; V25 registrations added 2026-12-16; register tidied 2026-12-17 — section numbering fixed, the legacy zero-relay U-16 row relabeled without removing history)
**Status:** operative. Behaviors that are NOT verified for the Go implementation, with the exact blocker for each. Nothing here may be claimed as parity.

## 1. Resolved or executed by the V21 differential campaign (2026-12-15)

| ID | Resolution |
|---|---|
| U-02 | **RESOLVED** — the official enforces a PER-HEADER-VALUE bound of 8192 bytes, answering the minimal 47-byte `400 Bad Request\r\nConnection: Close\r\n\r\n`; the `maxHeadersSize` key is INERT in the binary. Implemented exactly (HEP-31/CFG-17). |
| U-04 | **RESOLVED** — the official stays silent for unannounced-UUID 5-field LOSS packets (no auto-register). The Go auto-register (NGP-31/D-3) is a REGISTERED deviation retained for the plaintext-fallback lane. |
| U-06 | **RESOLVED** — the official 307 is `Connection: Keep-Alive` and the connection CONTINUES serving (pipelined next request answered). D-10 closed; implemented. |
| U-12 | **EXECUTED** — the differential campaign ran against the pinned reference (2.11.5.2, f19e5ed2, verified on the operator's VPS-2 lab) + the live 2.11.7. Full evidence: `report/2026-12-15-v21-differential.md`. |
| U-03 | **RESOLVED (V24, 2026-12-15)** — the official 2.11.5.2 LOADS and KEEPS SERVING a well-formed but EXPIRED pair: identical served fingerprint on the wire, no self-signed fallback, no refusal, no expiry log line (plaintext NetGauge multiplexed on the same port). The Go daemon is wire-identical; its loud V20 5.3 warning is log-only (additive). Regression: `TestSSLExpiredPairKeepsServing`; evidence: `report/evidence/v24-u03-expired-cert-lab/`. |
| U-14 | **CLOSED at code level (V24, 2026-12-15)** — the real official web client ran two full sessions against the V24-fixed build with persisted results (IDs 20029240626, 20029247201); four web-lane divergences found and remediated (bare-PING, WS no-UA gate, OPTIONS preflight acknowledgement, ?guid= UUID gate). The LIVE registered endpoint still runs the pre-fix v1.6.0-beta.2 — the live-lane rerun follows the next release + fleet reconciliation. Evidence: `report/evidence/v24-u14-webclient/`. |

## 2. Still open

| ID | Unknown | Why it matters | Blocker |
|---|---|---|---|
| U-01 | Full internal function/symbol inventory of the reference daemon (Manager/Ward IPC, thread pool, shared-memory layout) | confirms no observable subsystem is missed | deep binary RE in an authorized REA environment (runtime-observable architecture was differentially observed: Manager + 2 Ward processes) |
| U-05 | Encrypted-binary engine protocol details (key exchange, anti-replay) | NGP-20 remains NOT_IMPLEMENTED; per-connection AES engine documented only by class names + fallback behavior | deep binary RE of the crypto path (vendor protocol; no public contract) |
| U-16 | **OPEN (registered 2026-12-16, V25)** — the pinned official 2.11.5.2 TCP-lane UPLOAD_STATS b accounting is RACY: TCP UPLOAD payload is attributed MINUS one ~64 KiB first-read swallow per connection (200000→134498, 1000000→934497, 50000→0; per-connection, not per-command — M2x200k→334484); the i=0 line can lag the accounting (b=0 or stale); occasionally the whole stream is dead (0 lines, non-deterministic). NOT replicated — the Go TCP lane reports the deterministic session-registry value | the official's b is not a stable contract; b-parity claims are version-qualified and the Go deterministic value is the registered deviation | non-deterministic races in the official binary — not replicable deterministically; evidence: `report/evidence/v25-differential-pinned-ref/` |
| U-17 | **OPEN (registered 2026-12-16, V25)** — Host-header validation DIVERGES between official builds: pinned 2.11.5.2 serves every Host even with a custom pair (verified across HTTP/TLS/SNI/allowedDomains variants); the live 2.11.7 production daemon 307s mismatches and 500s missing Host | the Go daemon now matches the PINNED reference (serve-all); the 2.11.7 lane is a registered version-qualified deviation | revisit when the operator re-pins >=2.11.7 or Host Tester (U-15) evidence lands |

## 3. Blocked by vendor-controlled contracts (no public API)

| ID | Unknown / unavailable | Status |
|---|---|---|
| U-07 | Host registration / Host API protocol (`host-api.speedtest.net`) | BLOCKED — vendor contract; operating an official host (VPS-1, ID 75239) remains the only sanctioned channel |
| U-08 | Server-side metrics upload payload contract (`/api/servers/metrics`) beyond static strings | BLOCKED (same) |
| U-09 | Error reporting endpoint contract (`/api/servers/errors`) | BLOCKED (same) |
| U-10 | Certificate provisioning flow via Ookla host management (post-registration) | BLOCKED (same); operator ACME (certbot DNS-01) is the documented replacement |
| U-11 | Official auto-update feed semantics | replaced by the project's signed-manifest updater (documented divergence) |

## 4. Not run for the V20 SHA (environment / rate-limit)

| ID | Missing evidence | Blocker |
|---|---|---|
| U-12 | Differential campaign: reference daemon vs the V20 Go daemon under equivalent stimuli | reference binary + authorized lab |
| U-13 | Official CLI runs against the V20 Go daemon | operator's authorized environment + Ookla rate-limit window |
| U-15 | Host Tester (z.ai) against the V20 Go daemon | same |
| U-16 (legacy, superseded) | Zero-relay multi-node payload distribution (Objective B) — **SUPERSEDED (2026-12-16, V25)**: closed by the zero-relay mandate (F01, CONTRACT §0.7 final target): the V8 relay distribution was REMOVED from the product and every legacy relay key is CONFIG_INVALID (exit 78); the residual fabric-assets question is the open operator fabric decision F05. The ID U-16 is RE-REGISTERED in §2 above (2026-12-16, V25) for the pinned-reference TCP UPLOAD_STATS b-accounting race | decision package in `report/2026-12-13-v19-production-fabric-feasibility.md` |

## 5. Registered deviations (known, documented, NOT unknown)

See the compatibility matrix (`docs/architecture/OOKLASERVER_BINARY_COMPATIBILITY.md`) rows marked IMPLEMENTED_WITH_DEVIATION — these are known divergences with rationale, not unknowns.
