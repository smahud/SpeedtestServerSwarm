# Official-client connection lifecycle — consolidated V59 specification

**Class:** research consolidation (D04). **Date:** 2026-12-30.
**Mandate:** V59 Part 6 — investigate the COMPLETE lifecycle from the
earliest discovery stage to final result aggregation, and locate the
earliest legitimate decision point at which different physical workers
could own different measurement connections of ONE session.

This document consolidates the REGISTERED, evidence-carrying lifecycle
facts (B1–B14 spec, X-series runtime closures, E-suite differentials,
V40 server-emission closure, V47 session-identity/attribution, V52/V53
multi-connection control matrices) into the P01–P25 phase model the V59
mandate requests. **No claim below is new speculation**: every row cites
its standing evidence class. Where a phase is unresolved, the row says
so honestly. The register reopening conditions (V59 §6.7) remain the
ONLY legitimate path to revisit a closed row.

## Phase model P01–P25

| Phase | What happens (verified) | Decision authority | Physical-worker decision possible? | Evidence class |
|---|---|---|---|---|
| P01 platform config | Client pulls live config + server list from `cli.speedtest.net` (`suite`/`app`/`servers`); list entries are `hostname:port` | Ookla platform | NO — client-side fetch of operator-owned platform records; the Swarm can only keep its own registrations genuine (node-intelligence engine verifies exactly this) | B1, live-config captures |
| P02 server discovery | Client builds the candidate pool from the platform list for its geo | Client (platform-fed) | NO — pool membership is the platform's listing (the 2026-12-30 recovery of 75239 is the live proof of how it moves) | B1, B11; V56/V59 fleet evidence |
| P03 target selection | Client probes ALL candidates (HI + 3–5 PING each), selects LOWEST PONG latency; explicit `-s`/`-o` skips probing | Client, on PONG | Per-CLIENT placement only (never per-session distribution); PONG steering is prohibited in production (AUD-35 removed) | B2, E5b, E5c |
| P04 endpoint resolution | Client resolves the CHOSEN hostname ONCE (pin-first on the first A record) for the whole session | Client resolver | NO — the pin is structural (1.3.0 resolver consideration limit = 1) | B3; V40 dial-path RE |
| P05 address-family | Dual-stack clients pin ONE family for the whole session (IPv6 observed in every dual run) | Client dial layer | NO cross-family split (X7 runtime-closed); AAAA is a placement lever | V55b X7 (7/7 runs) |
| P06 initial connection strategy | `single-server` default; engine vocabulary exists (`round-robin`, `same-server`) but is client-config-gated and platform-inactive (D5/D6 watch keys absent live) | Client config (platform-delivered) | Only if the platform activates it — the release-day watch is the detection path | B12; V53 20-binary matrix; watch cycle 2026-12-30 QUIET |
| P07 TCP establishment | First connection to the pinned address; later measurement connections repeat the same destination | Client | Same endpoint for all connections (S-series: 14–16 connections to ONE address) | B3/B4, S1/S2 |
| P08 transport ownership | The OS socket is owned by the client process and terminates at the pinned IP:port; no mid-session migration exists | Client TCP stack | NO — TCP connection ownership cannot be transferred between physical hosts without shared-address fabric (prohibited V30 §2) or relay (prohibited absolutely) | V30 §2; network-entropy addendum |
| P09 TLS + identity | TLS to the registered hostname (cert must cover it); the official service identity is the platform listing + cert + serving behavior | Client TLS + platform listing | Legitimate multi-node serving under ONE official identity requires genuinely registered member endpoints (each member's own listing) — anything else is impersonation | TLS fleet evidence; node model §3.10 |
| P10 application handshake | NetGauge hello (plaintext `HI <uuid> [JWT]`) → HELLO; the session UUID is REGISTERED by the server from the 3-token form exactly like the 2-token form (V47) | Both | Session registration is per-CONNECTION state at the serving host — sharing a UUID does not transfer any TCP connection | V47 differential (E1–E8b) |
| P11 session UUID | UPPER-CASE UUID = result id; JWT `data.guid` duplicates it; case-sensitive loss registry | Client | NO address content anywhere in hello/answer (zero address-bearing fields in the 51-case emission catalog) | V40 emission closure; V47 |
| P12 authentication | RS256 JWT validated ASYNCHRONOUSLY (retraction on failure; `denyInvalid=true` reference behavior) | Server | Same-connection gating only; no cross-host authority transfer | V47 E5 |
| P13 latency measurement | PING/PONG on the probe/latency connections of the SELECTED server | Client + server | Co-located with serving host; latency behavior must stay authentic | B8, B13 |
| P14 download connections | Client opens its download connection set (initial threads → dynamic scaling) ALL to the pinned endpoint | Client | One endpoint per session (B3/B4); web-client download round-robin across the PLATFORM candidate pool is the only live multi-endpoint form (separate client family) | B1, B3; V53 web-runtime (1.95 GB across 4 endpoints, one GUID) |
| P15 dynamic DL scaling | Up to 32 connections, all to the same pinned address | Client engine | NO | B1, V23 42-flow capture |
| P16 upload connections | Upload set opens on the same pinned endpoint | Client | NO for CLI (upload multi-server REJECTED at code level on web 3.1.3 as well) | B12; V52 web RE |
| P17 dynamic UL scaling | Same-address scaling | Client engine | NO | B12 |
| P18 connection reuse | Connections are reused within the stage set; no re-resolution | Client | NO | B3 |
| P19 reconnect | Mid-session failure retries against the SAME server only (budget ~10) — `SameServerConnectionStrategy::next()` throws "may only be used to reconnect" (reconnect-scope pin) | Client | NO different-node mid-session failover (X4b timeout class: abort "Cannot open socket") | B7; V43 cursor RE; V46 X4b/X5 |
| P20 upload statistics | UPLOAD_STATS stream (capped ~15 s reference behavior) on the serving connection | Server | Serving-host-local | AUD-38; U-14 fix |
| P21 UDP loss channel | INITPLOSS/PLOSS (TCP) + LOSS/RECV (UDP) to the same host; splitting corrupts reported loss | Client + server | Co-location mandatory | B10, F8a/b |
| P22 loaded latency | Loaded-latency channels measured alongside | Client | Same host | B8 |
| P23 session completion | QUIT/closure; result aggregation client-side | Client | — | B8 |
| P24 result aggregation | Result JSON carries the actually-connected `server.ip`; aggregation is the client's own native mechanism | Client | — | B14 |
| P25 publication | persist=true/false lanes; the nonpublishing lane is the ratified instrument class (AUD-44) | Platform | — | AUD-36/44 |

## The lifecycle answer to the V59 research question

**The earliest legitimate decision point at which different physical
workers can become responsible for different measurement connections of
one official session is P02/P03 — server discovery and target selection
— and it is CLIENT-OWNED and PLATFORM-FED.** Everything from P04 onward
resolves, pins and re-pins to a single endpoint (B3/B4, S-series, X1/X4b
/X5/X7 runtime closures; the 1.3.0 dial cursor exists only at
selection-time dials). The complete mid-lifecycle is transitively closed
under the zero-relay rule (V30 §2 fabric prohibition + absolute relay
prohibition + no address channel in protocol emissions).

The two live multi-endpoint forms that exist today, both legitimate and
both OUTSIDE single-session two-direction distribution:

1. **Selection-level**: multiple genuinely registered F-Nodes in one
   candidate pool give auto-selecting clients per-CLIENT (not
   per-session) spread + availability failover (B5/B11, E1/E2). The
   operator's conditional route R1 (H52-10 multi-registration, same
   metro) uses exactly this mechanism — it is a fleet/topology decision,
   not a code change.
2. **Web-client download round-robin** across the platform candidate
   pool (V53 runtime: 4 endpoints, one GUID, download only; upload stays
   single-server at code level on web 3.1.3).

## Genuinely unresolved points (honest register)

- Mobile live-config payload UNKNOWN/BLOCKED (Android remote-config
  contract mapped, payload never observed — V53; the richest strategy
  vocabulary including a session-scope `speedtest` key lives there).
- D5/D6 platform activation (client multi-server engine vocabulary
  platform-gated; watch keys absent live — cycle 2026-12-30 QUIET).
- MPTCP: statically absent on every pinned platform (D7 closed; no
  runtime surface).
- A new client version or official web upload strategy would reopen the
  upload side (watch is the only legitimate detection path).
- H52-10 operator multi-registration route and Speedtest Custom remain
  OPERATOR decisions (carried since V53/V55 queues), not engineering
  unknowns.

## Conclusion

For the pinned official clients (CLI 1.2.0.84 / 1.3.0.102, web 3.1.3),
the lifecycle model is complete and the distribution question is
answered at its root: the session's physical worker set is decided
before the client ever opens a socket to a Swarm member, by the client
and the platform — never by the serving fabric. No compliant
server-side mechanism can reassign physical connection ownership after
P03 without prohibited transit. The standing TECHNICAL NO-GO (runtime-
confirmed, 8 closure links audited) therefore stands unchanged; the
release-day watch and the operator's conditional routes remain the only
legitimate paths to a materially different answer.
