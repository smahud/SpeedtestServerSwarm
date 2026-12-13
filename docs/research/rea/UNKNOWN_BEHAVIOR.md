# REA — Unknown / Unresolved Behavior Register

**Document ID:** SSC-REA-UNKNOWN-V20
**Date:** 2026-12-14
**Status:** operative. Behaviors that are NOT verified for the Go implementation, with the exact blocker for each. Nothing here may be claimed as parity.

## 1. Blocked by artifact availability (REA + reference binary not in the V20 environment)

| ID | Unknown | Why it matters | Blocker |
|---|---|---|---|
| U-01 | Full internal function/symbol inventory of the reference daemon (Manager/Ward IPC, thread pool, shared-memory layout) | confirms no observable subsystem is missed | requires the reference binary in an authorized REA environment |
| U-02 | Runtime behavior on `maxHeadersSize` overflow (exact response/close semantics) | HEP-31/CFG-17 enforcement without guessing official behavior | differential observation needed |
| U-03 | Official behavior with an EXPIRED but well-formed loaded certificate pair | runtime policy (keep serving vs fallback) | ssl-props evidence covers load-failure modes, not expiry-on-load |
| U-04 | Official UDP session registration exactness (announcement vs auto-register) | D-3 deviation accuracy | runtime observation of daemon behavior with unannounced UUIDs |
| U-05 | Encrypted-binary engine protocol details (key exchange, anti-replay) | NGP-20 remains NOT_IMPLEMENTED; per-connection AES engine documented only by class names + fallback behavior | deep binary RE of the crypto path (vendor protocol; no public contract) |
| U-06 | 307 keep-alive on pipelined first request (D-10) precise scope | minor wire deviation | differential re-probe |

## 2. Blocked by vendor-controlled contracts (no public API)

| ID | Unknown / unavailable | Status |
|---|---|---|
| U-07 | Host registration / Host API protocol (`host-api.speedtest.net`) | BLOCKED — vendor contract; operating an official host (VPS-1, ID 75239) remains the only sanctioned channel |
| U-08 | Server-side metrics upload payload contract (`/api/servers/metrics`) beyond static strings | BLOCKED (same) |
| U-09 | Error reporting endpoint contract (`/api/servers/errors`) | BLOCKED (same) |
| U-10 | Certificate provisioning flow via Ookla host management (post-registration) | BLOCKED (same); operator ACME (certbot DNS-01) is the documented replacement |
| U-11 | Official auto-update feed semantics | replaced by the project's signed-manifest updater (documented divergence) |

## 3. Not run for the V20 SHA (environment / rate-limit)

| ID | Missing evidence | Blocker |
|---|---|---|
| U-12 | Differential campaign: reference daemon vs the V20 Go daemon under equivalent stimuli | reference binary + authorized lab |
| U-13 | Official CLI runs against the V20 Go daemon | operator's authorized environment + Ookla rate-limit window |
| U-14 | Official web-client run against the V20 Go daemon (the web-client lane is now implemented: CORS, XHR endpoints, UPLOAD_STATS stream, raw upload frames — but never exercised by the real client) | same as U-13 |
| U-15 | Host Tester (z.ai) against the V20 Go daemon | same |
| U-16 | Zero-relay multi-node payload distribution (Objective B) | fabric assets (ASN/prefix/BGP) — live-proven BLOCKED; decision package in `report/2026-12-13-v19-production-fabric-feasibility.md` |

## 4. Registered deviations (known, documented, NOT unknown)

See the compatibility matrix (`docs/architecture/OOKLASERVER_BINARY_COMPATIBILITY.md`) rows marked IMPLEMENTED_WITH_DEVIATION — these are known divergences with rationale, not unknowns.
