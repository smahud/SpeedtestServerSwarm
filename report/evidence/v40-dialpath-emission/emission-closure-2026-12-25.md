# V40 emission closure — the complete server→client surface of OoklaServer 2.11.5.2 (static + wire catalog, 2026-12-25)

Class: STATIC-OBSERVED (pinned binary `f19e5ed240dc185bcaf6ca96e0fa40d5ee53e3a543f4c562082ac0d8d92f027a`)
+ LAB-WIRE (isolated lab, internal probe client — NOT official-client evidence; AUD-36/44 held).
This completes the server-side half of the referral-surface closure (RE-6 register):
**no field in any measurement-channel emission carries a server-controlled dialable address,
under any client-input variation reachable without the official client.**

## 1. Wire catalog (51 cases, byte-exact; full machine record in emission-catalog.json)

Reference daemon live in-session: banner `OoklaServer version 2.11 (2.11.5.2) build number
2026-06-04.1737.7d0993d`, instance ID `2f94b9a4-023c-4373-a89d-e26729e9e369`, lab ports
TCP+UDP 18080, enableAutoUpdate=false, lab cert pair. Digest verified before start.

| Emission | Exact bytes (representative) | Field class |
|---|---|---|
| HELLO (T01–T04) | `HELLO 2.11 (2.11.5) 2026-06-04.1737.7d0993d\n` | CONSTANT — invariant across bare HI / any UUID / repeated |
| YOURIP (T05) | `YOURIP 127.0.0.1\n` | CLIENT-DERIVED (peer IP as seen by server) |
| CAPABILITIES (T07 v0–v2) | `CAPABILITIES SERVER_HOST_AUTH UPLOAD_STATS\n` | CONSTANT — invariant under args and pipelining |
| SERVERID (T08–T09) | `SERVERID 2f94b9a4-023c-4373-a89d-e26729e9e369\n` | CONSTANT per instance (matches the daemon log ID) |
| UPTIME (T10–T11) | `UPTIME 64\n` | COUNTER (server uptime seconds) |
| PONG (T12–T15) | `PONG 1798130421301\n` | SERVER-TIME (epoch ms; monotone across pings) |
| OK (upload ack, T23) | `OK 100 1798130421354\n` | CLIENT-BYTE-COUNT + SERVER-TIME |
| PLOSS (S06/S09) | `PLOSS 4 0 4\n` / `PLOSS 0 0 0\n` | COUNTERS (count/dupes/maxseq) |
| RECV (UDP, S05) | `RECV 2 300 [2 2 0]\n` | CLIENT-SEQ + CLIENT-TIMER echo + counters |
| DOWNLOAD payload (T21–T22) | `DOWNLOAD ` prefix + pool bytes; charset 97 distinct (0x0a + 0x20..0x7f incl. DEL) | PAYLOAD (no structure) |
| ERROR / QUIT / gates (T13, T16–T19, T24–T29) | `ERROR\n`; QUIT closes; 3-strikes closes; pre-session GETIP segment mutes; `HI <uuid> <extra>` closes silent (JWT parse) | CONTROL |
| HTTP /hi (H01) | `hello 2.11 (2.11.5) 2026-06-04.1737.7d0993d\n` | CONSTANT (banner) |
| HTTP / (H02) | static "It worked!" HTML | CONSTANT (brand text only) |

Address-bearing scan over every captured response: **ZERO hits on measurement channels**
(the only regex hits are the literal word "Ookla" in the static HTML root page — brand
text, not an address; YOURIP is the client's own address, excluded by definition).

Additional wire facts re-confirmed fresh: three-strikes closure (T19), strike counter not
reset by valid commands (T20), CRLF single-\r strip, `DOWNLOAD 0/1` edge shapes, upload
ack epoch-ms, UDP init datagram → no response, loaded-latency `RECV` bracket format, and
**UDP UUID-binding**: a loaded-latency datagram with an UNANNOUNCED UUID from the same
source IP is silently dropped (no RECV; PLOSS excludes it), while the announced UUID is
counted and answered — the contract's [D] mock-permissiveness deviation re-verified
against the reference daemon.

## 2. Static side (binary)

1. **Property-key surface (complete enumeration)**: `OoklaServer.{addresses,
   allowedDomains, apiUrl, clientAuthToken.*, enableAutoUpdate, excludeDefaultDomains,
   host.id, host.password, hostApiUrl, http.maxHeadersSize, httpPorts, ipTracking.*,
   maxConnectionSeconds, performTraceroutes, resultEndpointUrl, sendStatsInterval,
   tcpPorts, udpPorts, updateRequestInitialInterval, useIPv4, useIPv6,
   userAgentFilterEnabled, workerThreadPool.*, websocket.frameSizeLimitBytes}` +
   `openSSL.{client,server}.*`. **No key injects content into the NetGauge measurement
   responses.** `apiUrl`/`resultEndpointUrl`/`hostApiUrl` are the daemon's own
   OUTBOUND platform endpoints, never sent to the client on measurement channels.
2. **CAPABILITIES response construction** (TCP lane 0x34a302, WS lane 0x3606e2 — same
   builder): prefix `"CAPABILITIES "` (13 bytes, 0xc09562) + a fixed capability list.
   The capability pointer table at 0xfff8f0 contains EXACTLY TWO entries:
   `SERVER_HOST_AUTH` (0xc056d9) and `UPLOAD_STATS` (0xc056ea) — the following adjacent
   data are single-char strings belonging to another array. No config key feeds this
   list ("application.confcapabilities" 0xc040d0 has zero code references — Poco
   framework artifact).
3. **HELLO banner** is the `netgaugeVersionString` compatibility string (configurable
   server-side, per the parent REFERENCE_BINARY_MANIFEST) — the only server-tunable
   text on a measurement channel, and the client's use of it is handshake validation
   ("Hello handshake failed" string 0x1a3371 client-side), not addressing.

## 3. Client-side consumer closure (both pinned client versions, static)

- **1.3.0.102**: parsed/acted emissions are HELLO (validation), YOURIP (own IP), PONG
  (timestamp), PLOSS (3 validation strings), RECV (UDP format string), upload acks.
  CAPABILITIES/UPLOAD_STATS strings are SEND-side only (xref: 0xb9095/0xb9832 message
  builders). **The string `SERVER_HOST_AUTH` does not exist anywhere in the 1.3.0
  binary** — the client does not parse or act on the server's capability flags.
- **1.2.0.84**: the strings `SERVER_HOST_AUTH` (vaddr 0x5d84a1) / `UPLOAD_STATS`
  (0x5d84b2) exist ONLY inside an unreferenced pointer table at vaddr 0x669340
  (neither the strings nor the table have any code xref; zero relocations — static
  EXEC, raw-pointer search performed). The CAPABILITIES string (0x5d8854) is
  send-side (xref 0x495951). No capability-response consumer exists either.

**Verdict:** the CAPABILITIES/HELLO/YOURIP/PONG/… surface cannot redirect either pinned
official client to any address — the client-side half (V23/V34) and the server-side half
(this session) of RE-6 are now both closed with fresh primary evidence. No closed
register is reopened by this; it STRENGTHENS the closure (the reopen conditions remain
live-config/version-bound exactly as recorded).

## 4. Lab artifacts

- `emission-catalog.json` — 51 machine records (case, sent, response repr, sha256).
- `lab-daemon-log.txt` — daemon startup/shutdown log (banner + instance ID + clean stop).
- Probe tool: `lab-tools/v40_emission_catalog.py` (committed with the bundle).
