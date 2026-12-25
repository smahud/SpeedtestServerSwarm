# V47 Session Identity Analysis

**Document ID:** SSC-V47-SESSION-ID · **Date:** 2026-12-25
**Evidence:** `report/evidence/v47-re-hello-differential/` (E1–E8)

This document answers MASTER PROMPT V47 PART 4.3 with wire evidence —
replacing the V46-era unknowns ("the UUID observed on UDP loss traffic
cannot automatically be assumed to identify TCP measurement traffic")
with a complete, tested model.

## 1. The identity inventory of one official client session

For a 1.3.0.102 session with result id `R` (lowercase UUID in the
client's JSON):

| Identity | Where it appears | Case on the wire | Lifetime |
|---|---|---|---|
| Session UUID `U = upper(R)` | 3-token hello uuid argument on EVERY TCP measurement connection; the unloaded UDP LOSS channel (`LOSS t seq U`) | **UPPERCASE** | whole session |
| Client auth JWT | 3rd token of every TCP hello; RS256, kid `ServerTokenDev-0`, iss `ookla`, aud `ookla-server`, `data.guid = U`, claims: app, version, deviceId (fingerprint hash), model, ip, ua; **exp = iat + 180 s** | token text | ≤180 s (minted per session from the config API) |
| Loaded-latency channel UUIDs | one fresh UUID per loaded UDP channel (2 observed per session) | **UPPERCASE** | one channel |
| Instance UUID | server `SERVERID` (per-instance constant, unrelated to sessions) | lowercase | daemon lifetime |

For 1.2.0.84: identical, minus the JWT (2-token hello).

**The load-bearing identity fact (E1):** the uuid argument of the hello
and the JWT's `guid` claim are the SAME session UUID, and it equals the
client's result id. The client therefore *announces a protocol-legitimate
session identity on every TCP measurement connection of both client
generations.* "TCP measurement traffic cannot be attributed to the
session" (V46-09) was a server-side implementation gap, not a protocol
limitation.

## 2. What the reference server does with the 3-token hello (E2/E5)

1. **Parse gate (synchronous):** token must structurally parse — three
   dot-separated segments; header and claims segments must be non-empty
   base64url decoding to JSON; the signature segment is unconstrained
   (may be empty). Failures close the connection with no reply
   ("Disconnect Exception: JWT parsing failed"). A malformed uuid
   argument answers `ERROR` (not a strike).
2. **Session registration (synchronous):** `reg(U)` — exactly the 2-token
   behavior. INITPLOSS answers `OK` immediately after the hello (E5 M1
   t=0), vs `ERROR` with no prior hello (C0 control; F3 gate).
3. **Signature validation (ASYNCHRONOUS):** after answering HELLO and
   registering, the reference validates the RS256 token in the
   background; if validation fails, the session is retracted (INITPLOSS
   → `ERROR` from ~t+5 s onward; PING still answers PONG) and, with
   `clientAuthToken.denyInvalid = true` (production value), the
   connection is poisoned for subsequent commands and the daemon logs
   "Connection disallowed due to invalid client token". In the V47
   offline lab the validation always fails (the daemon cannot fetch the
   Ookla verification key — same 401 class as its LE-certificate
   failure), so the observed accept-window (t≈0) is the production
   behavior for genuine tokens.

## 3. Case discipline (E6)

The reference's loss registry is **case-sensitive**: an UPPERCASE
announce + lowercase datagrams is dropped (no RECV, `PLOSS 0 0 0`).
Official clients send UPPERCASE on both TCP and UDP paths, so the
case-sensitivity never bites them. **Instrument artifact corrected:**
the V45/V46 mock lowercased UDP uuids before recording, which is why the
historical evidence shows lowercase UDP uuids. The V47 mock records the
raw bytes (`uuid_raw`) — all UPPERCASE (E1i).

## 4. Consequences implemented in the native daemon (V47 fix)

- The 3-token arm now validates the uuid argument, registers the
  session (`cs.uuid`, `registerSession`, `GuardRegisterConn`), and
  answers `HELLO` — the reference's accept-path, restoring TCP-path
  attribution for 1.3.0+ clients (V46-09 closure; E8 proves it
  end-to-end with zero unattributed TCP payload bytes).
- The charset-only token gate was replaced by the reference's parse gate
  (both S-series shapes and T03 verified on both sides, E6c/E7).
- **Documented deviation (unchanged posture, now explicit):** the
  offline native performs no RS256 signature validation — it has no
  Ookla trust material — so registration is unconditional. The
  reference's async retraction is not reproduced. Effect: a connection
  with an unparsable-but-JSON-shaped token keeps its session on the
  native where the reference would eventually retract it. This deviation
  existed implicitly pre-V47 (HELLO was always answered on shape) and is
  now documented at the implementation site.

## 5. What is NOT session identity

- Source IP / aggregate byte counters — rejected by the evaluator (R7)
  and by this analysis: the protocol provides a stronger key (`U`) and
  the native now records it.
- Timestamp windows — same class: legitimate only as correlation
  metadata, never as the attribution key.
- `SERVERID` — per-instance constant (daemon identity), not a session.
- The loaded-channel UUIDs — per-channel, not per-session; they must not
  be merged into session attribution (the evaluator keys events by
  announced uuid per event; loaded-channel udp_loss events carry their
  own uuids and are class-UDP control-counting, never host-set payload).

## 6. Residual unknowns (honest)

- The exact verification-key fetch the reference performs (endpoint,
  caching) — not observable in the offline lab; immaterial to the native
  (which validates nothing).
- Whether any production deployment sets
  `clientAuthToken.additionalValidationFields` to non-empty values (the
  template default is empty) — an operator/Ookla-side configuration
  space; no surface for the Swarm.
- Whether future client versions change the hello (watch: re-probe the
  channel; 1.3.0.102 still newest as of 2026-12-25).
