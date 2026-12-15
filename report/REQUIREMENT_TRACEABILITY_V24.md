# REQUIREMENT TRACEABILITY — V24 (U-03 expired-cert lab + the U-14 official web-client campaign)

**Document ID:** SSC-TRACE-V24 · **Date:** 2026-12-15
**Predecessor:** [REQUIREMENT_TRACEABILITY_V23.md](REQUIREMENT_TRACEABILITY_V23.md)
(V21/V22/V23 rows stand). This sheet records the V24 session only.

## 1. V24 gate dispositions

| Gate | Source | Verdict | Evidence |
|---|---|---|---|
| U-03 official expired-cert runtime policy | UNKNOWN_BEHAVIOR §2 | **RESOLVED — PASS_DIFF** | the official 2.11.5.2 loads and KEEPS SERVING an expired pair (fingerprint-identical, no fallback, no log); the Go daemon is wire-identical; [evidence](evidence/v24-u03-expired-cert-lab/); regression `TestSSLExpiredPairKeepsServing` |
| Reference artifact re-verification | manifest discipline | **DONE** — downloaded from the operator's read-only repo, sha256 `f19e5ed2…` byte-exact vs `REFERENCE_ARTIFACT_MANIFEST.md` | session record §0 of the execution report |
| U-14 web-client lane against the Go daemon | UNKNOWN_BEHAVIOR §3 | **CLOSED at code level — PASS_REAL (local lane)** | four divergences found by the REAL client and remediated (bare-PING, WS no-UA gate, preflight acknowledgement, guid UUID gate); two full sessions with persisted results 20029240626 + 20029247201; [evidence](evidence/v24-u14-webclient/) |
| D-1 bare opening PING | U-14 campaign | **CLOSED** — space-only PING parser, PONG for `PING ` (empty arg), ERROR for spaceless/`PING\t` | differential table in the execution report §2.1; `TestV24WebClientOpeningPingSequence`, `TestV24PingSpaceSemanticsTCP` |
| D-2 WS upgrade no-UA gate | U-14 campaign | **CLOSED** — absent UA → handshake drop (no 101); empty value accepted; Origin unvalidated | `TestV24WSUpgradeRequiresUserAgent`, `TestV24WSUpgradeNoUserAgentDropped` |
| D-3 OPTIONS preflight acknowledgement | U-14 campaign | **CLOSED** — Allow-Methods `OPTIONS, <path method>` (not echoed) + Allow-Headers verbatim echo, before the Origin block, without Origin too | `TestV24UploadPreflightAndGuidGate` (incl. byte-order + echo-case assertions) |
| D-4 ?guid= UUID gate | U-14 campaign | **CLOSED** — guid-400 shape on /hi, /hello and the whole upload family (OPTIONS+POST, incl. legacy upload.php); nocache not validated | `TestV24HelloGuidValidation`, `TestV24UploadPreflightAndGuidGate` |
| Compatibility matrix refresh | V20 mandate continuity | **DONE** — 7 rows to PASS_DIFF (V24): NGP-08, HEP-03, HEP-10, HEP-11, HEP-15, HEP-22, TLS-09 + the verdict paragraph | `docs/architecture/OOKLASERVER_BINARY_COMPATIBILITY.md` |
| Local gate matrix before push | standing CI contract | **ALL PASS** — gofmt, vet, unit (10 pkgs), e2e, race (9 pkgs), config parity, crossbuild amd64/arm64 | execution report §4; CI must confirm on the pushed head |
| Session discipline (no live mutation, no release, main-only) | operator PAT rule + V23 posture | **HELD** — no VPS touched, channel stays v1.6.0-beta.2, direct-to-main | execution report §5 |

## 2. Still open (honest, unchanged posture except where noted)

| Item | Owner | Blocker |
|---|---|---|
| LIVE-lane U-14 rerun (real registered endpoint, no discovery mock) | operator | the next release ceremony + fleet reconciliation (the live v1.6.0-beta.2 carries the pre-fix code) |
| U-15 Host Tester | operator | Ookla account ceremony (§0.1) |
| §0.7 zero-relay physical acceptance (U-16/Objective B) | operator | fabric assets decision (A1 BYOIP+BGP or A2 provider passthrough L4 — package in the fabric doc §8) |
| Ookla registered-host review for any endpoint move | operator | Ookla portal process |
| U-01/U-05 REA/encrypted engine | lab/vendor | authorized environments |
| Evidence artifact archival (V23 §9) + V23 mandate in-repo archival | operator | authorized token session / one-command copy from the owner-held text |
| Offline release-signer rotation before PRODUCTION_FINAL | operator | ceremony |
| VPSxxx manual Production-Beta deployment | operator | after BETA_READY gates (operator directive 2026-12-15: deploy when the project is ready) |

## 3. Verdict line

V24 resolved U-03 with a byte-exact differential proof, drove the REAL
official web client end-to-end, found and remediated the four divergences
that blocked it (one of which — the bare opening PING — had silently
broken the web lane since V20), and closed U-14 at the code level with two
persisted official results. The live-fleet web lane and the release
ceremony are the immediate follow-ups; the §0.7 fabric decision remains
the single decisive external prerequisite for the zero-relay objective.
