# V47 Protocol State Machine — TCP/UDP NetGauge measurement lane

**Document ID:** SSC-V47-STATEMACHINE · **Date:** 2026-12-25
**Scope:** official CLI ↔ OoklaServer 2.11.5.2 NetGauge (plaintext lane),
as reconstructed from the V40 wire catalog, the V23 dossier, and the V47
differential (evidence `report/evidence/v47-re-hello-differential/`).
Fields per PART 4.2: initiator, receiver, message, preconditions, state
transition, response, timing, connection ownership, session association,
failure behavior, multi-server participation, enforcement side.

## 0. Legend

- `C` = official client, `S` = server (one physical endpoint).
- Session UUID `U` = the client result id, UPPERCASE on the wire.
- "reg(U)" = server binds U in its per-connection session state and its
  loss registry (the registry is **case-sensitive**; both parties send
  UPPERCASE).

## 1. Endpoint selection (outside the measurement lane)

| # | Step | Notes |
|---|---|---|
| 1.1 | C → config API (HTTPS): `cli.speedtest.net/api/cli/config` | app config + server list; D5/D6 activation keys absent (V47 re-probe) |
| 1.2 | C: probe candidate servers (2 conns each: HI+PING ×3–5) | selection metric: PONG latency only |
| 1.3 | C: resolve chosen host ONCE, pin FIRST A record | pin-first; no mid-session re-resolution |
| 1.4 | selection-time failure classes: refused OR connect-timeout → next record/server | availability property (S3/X4a); pins the session to ONE host |
| 1.5 | C → config API: client auth token (RS256 JWT, kid ServerTokenDev-0, exp=iat+180 s, claims `data.guid`=U, deviceId, model, ip, ua, app, version) | 1.3.0+; 1.2.0.84 sends no token |

## 2. Per-connection handshake (every TCP connection, self-contained)

| # | Initiator | Frame | Preconditions | Server transition | Response | Failure behavior |
|---|---|---|---|---|---|---|
| 2.1 | C | encrypted-binary hello (first bytes, non-printable lead) | fresh connection | none | `ERROR` (single) | client falls back to plaintext (this is normal) |
| 2.2 | C | `HI` (bare) | — | none (no session) | `HELLO <banner>` | — |
| 2.3 | C | `HI U` (2-token, 1.2.0.84) | U well-formed | **reg(U)** on this connection + loss registry | `HELLO <banner>` | malformed U → `ERROR` (not a strike) |
| 2.4 | C | `HI U <JWT>` (3-token, 1.3.0+) | U well-formed AND token structurally parses (segments 0/1 = base64url JSON; signature segment unconstrained, may be empty) | **reg(U)** — IDENTICAL to 2.3 (V47 finding: the reference registers immediately; the RS256 validation is ASYNC and retracts the session only if it later fails) | `HELLO <banner>` | malformed U → `ERROR` (not a strike); unparsable token → close, no reply (`Disconnect Exception: JWT parsing failed`); token that parses but fails async validation → connection later answers `ERROR`/disallowed (log: `Connection disallowed due to invalid client token` when `clientAuthToken.denyInvalid=true`) |
| 2.5 | C | `GETIP` (strict raw match) | — | none | `YOURIP <ip>` | any other GETIP-ish line → permanent mute |
| 2.6 | C | `CAPABILITIES [args]` | — | none | `CAPABILITIES SERVER_HOST_AUTH UPLOAD_STATS` (args-invariant; no client parses them — V40 closure) |
| 2.7 | C | `SERVERID` / `UPTIME` | — | none | per-instance UUID / uptime seconds |
| 2.8 | C | `PING <x>` (space required, arg may be empty) | — | none | `PONG <server-epoch-ms>` | bare `PING` → `ERROR` (strike) |

## 3. Loss channel

| # | Initiator | Frame | Preconditions | Server transition | Response | Notes |
|---|---|---|---|---|---|---|
| 3.1 | C | `INITPLOSS [args]` | **reg(U) on THIS connection** (2.3 or 2.4) | arms the loss anchor for U | `OK` | without a session: `ERROR` for every variant (F3 gate; V21 differential; V47 C0 control) |
| 3.2 | C (UDP) | `LOSS <timer> <seq> <uuid>` (4-field, unloaded) | uuid in the registry (same case) | count/maxSeq++ for that uuid | no reply | the unloaded channel carries U (the session) |
| 3.3 | C (UDP) | `LOSS <timer> <seq> <uuid> <clientTimer>` (5-field, loaded) | uuid in the registry (same case) | count/maxSeq++ | `RECV <seq> <clientTimer> [<count> <seq> <dupes>]` | loaded channels carry fresh per-channel uuids (also UPPERCASE); unannounced or case-mismatched uuids are DROPPED by the reference |
| 3.4 | C | `PLOSS` | session on this connection (reg(U)) | none | `PLOSS <count> <dupes> <maxSeq>` (session stats) | case-mismatched announce → `PLOSS 0 0 0` (V47 N1) |

## 4. Payload lanes

| # | Initiator | Frame | Preconditions | Server transition | Response |
|---|---|---|---|---|---|
| 4.1 | C | `DOWNLOAD <n>` | n ≤ limit | serve exactly n bytes ("DOWNLOAD " + pool + "\n"); progressive per-session byte accounting (registry fed chunk-granular, TCP and WS lanes — V47 fix) | payload (no reply line) |
| 4.2 | C | `UPLOAD <n>` + n−lineLen payload bytes | n ≥ line length | drain exactly; per-session upload registry | `OK <n> <epoch-ms>` |
| 4.3 | C | `UPLOAD_STATS <dur> <interval> [<idx>]` | attributed session bytes preferred | immediate `{"t":"u"}` ack + 100 ms `{"b","e","i"}` stream; every other command during the stream is consumed silently | stream until close/dur/cap |
| 4.4 | C | `QUIT` | — | close | (close) |

## 5. Session completion

Client-side aggregation of all its connections; the client reports the
result id (lowercase in JSON) = `U` (lowercased). Server-side, the
per-connection identity is `U`; the loss/byte registries are keyed by `U`
(case-sensitive; the evaluator canonicalizes to lowercase before
aggregation — audit 2026-12-17 §2.2 — so server events and client result
ids join exactly).

## 6. Multi-physical-server participation (PART 4.2 item 11)

**No transition in this state machine can legitimately introduce a second
physical server.** Every server response is fixed-form; no message
carries an address; the address is pinned at 1.3; the 3-token hello's
async validation only gates serving, never endpoint choice. This is the
protocol-level restatement of the R1–R5 closure and the V45/V46 runtime
verdicts: Distribution C is not reachable through this protocol as
deployed on the pinned clients.

## 7. Timing constraints (observed)

- Token validity: exp − iat = 180 s (client mints per session; the
  server-side async validation is best-effort).
- Cold-start hazard: a freshly started reference daemon can delay its
  first replies by seconds-to-tens-of-seconds (E4 L1) — probe
  instrumentation must use generous timeouts and warm-ups.
- Everything else is sub-millisecond on loopback (E5 M-series).
