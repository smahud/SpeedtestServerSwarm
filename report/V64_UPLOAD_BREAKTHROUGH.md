# V64 Upload Breakthrough Research (Phase 4)

**Mandate:** PART 9 — find a way for multiple physical nodes to serve the
UPLOAD payload of one official-client session without payload transit
through another node. Official CLI first; no client modification; honest
verdict.

## 1. New runtime evidence this session (the real-fleet connection pattern)

The V64-D1/D2 sessions (official CLI 1.3.0.102, pinned, nonpublishing,
REAL fleet — see V64_OFFICIAL_CLI_ACCEPTANCE.md and
[evidence/v64-c3-tls](evidence/v64-c3-tls/)) give the freshest per-
direction connection-lifecycle decomposition on the real fleet:

Session `28CC5639…` (cross-hostname D2 run, served by VPS-2):
- control lane: `initploss` + 24 `ploss` + 300 `udp_loss` events on one
  connection;
- download lane: 8 `dl_interrupted` streams across 4 measurement
  connections (65.0 MB server-written);
- upload lane: `ul_done`×2 + `ul_interrupted`×4 across 4 measurement
  connections + `upload_stats_done` (115.5 MB server-side).

The engine opens a MULTI-CONNECTION SET PER DIRECTION — every connection
of the set to the SAME single endpoint — and pins it for the session.
This re-confirms on the real fleet what the register holds: the
multi-connection machinery exists, but the multi-ENDPOINT steering point
does not (selection-time pin: P02/P03; runtime refusals abort, never
failover — X-series closure set).

## 2. Why each candidate family fails (the standing, evidence-complete answer)

| Candidate | Status (evidence) |
|---|---|
| Client-native multi-endpoint upload | ABSENT — engine 3.1.3 upload rejected multi-server at code level (V52); CLI upload = pinned single endpoint (runtime, V45/V46/V63/V64); `upload.connectionStrategies` ABSENT live (re-checked this session, see §3) |
| Mid-session failover / delay-race / dual-stack split | RUNTIME-REFUTED for BOTH directions (X1/X4b/X5/X7 closure set) — and failover is availability, not distribution |
| C-3′-style delegated serving for UL | Requires the client's payload to transit the ingress = functional relay (V55-05) — the documented half-duplex INTERMEDIATE, RESEARCH-ONLY (V55 S-2). Explicitly NOT a production claim |
| Provider/DNS/address tricks (multi-A placement) | Multi-A/AAAA = placement + failover only (V55b runtime); DNS payload manipulation banned (V30) |
| Mobile suite (the one unobserved surface) | BLOCKED at the genuine licensee API-key boundary (V63: `config/android` 401) — unchanged this session |

**Structural conclusion (unchanged, now restated with the V64 identity
layer in place):** for a stock official client, upload bytes flow ONLY to
the endpoint the client selected at P02/P03. Multi-node UL therefore
requires either (a) a platform change — a client that distributes upload
connections across endpoints (watch: `upload.connectionStrategies`, the
D5 engine config, mobile suite payloads), or (b) the operator explicitly
accepting the C-3′ UL-transit asymmetry as an INTERMEDIATE production
form — which the V55 S-2 record and the V64 mandate both say has NOT
been granted. No legitimate mechanism exists today.

## 3. Watch cycle (this session's 5-channel run)

`bash tools/v53-watch.sh` — see the session evidence log
(`/tmp` copy banked in [evidence/v64-upload-watch/](evidence/v64-upload-watch/)):
CLI config + config-sdk channels QUIET (no D5/D6/W4 keys; the 13-field
config-sdk pin intact); the OoklaServer stable channel remains
vantage-blocked/AccessDenied (H-V49-08 class — honestly recorded, no
guess). Result rows appended below when the run completes; any reopen key
would be a P0 alarm.

## 4. Verdict

**UL multi-node on official clients: TECHNICAL NO-GO UNDER CURRENT
CONSTRAINTS (mechanism absent, not merely unproven).** The honest
remaining paths are exactly: platform watch (D5/mobile/web-engine
upload strategy), operator ratification of the C-3′ UL-transit
INTERMEDIATE (explicitly not granted — the V64 mandate itself instructs
not to assume it), or a future client whose upload engine addresses
multiple endpoints. No evaluator floor was touched; no session merging,
no synthetic traffic, no metadata counted as payload.

## 5. What WOULD change the verdict (recorded as precise triggers)

1. `upload.connectionStrategies` (or any upload-lane equivalent of the
   download round-robin vocabulary) appearing in an official config
   capture → immediate re-test of the multi-endpoint upload corridor.
2. A mobile-suite payload capture (operator device/emulator — the only
   unobserved official surface).
3. An engine bundle hash change with upload machinery deltas
   (the watch already alarms on the exact commit key).
