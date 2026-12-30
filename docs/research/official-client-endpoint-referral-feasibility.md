# Official-Client Endpoint-Referral Feasibility — R1–R5 Register

**Status:** CLOSED 2026-12-19 — **TECHNICAL NO-GO UNDER CURRENT CONSTRAINTS** (per the V31 §3.B outcome ladder, for the tested combination: official Ookla CLI `1.2.0.84` Linux/x86_64, sha256-verified, LIVE production config, protocol counterpart OoklaServer `2.11.5.2`). Never generalized beyond the tested client+platform combination; zero-relay criteria unchanged; no relay revival. **[V55 re-audit 2026-12-29: verdict stands unchanged under the new deployment premises (100× heterogeneous nodes, guaranteed 8080, coordination tunnels permitted) — the premises enlarge the worker POOL and the control-plane toolbox, not the client's endpoint behavior; see the consolidated [V55 research register](../../report/V55_RESEARCH_REGISTER.md).]**
**Koreksi lingkup, 2026-12-31:** R4 (HTTP redirect dan Alt-Svc) hanya diuji pada CLI, yang memang tidak memakai HTTP saat mengukur. Klien web resmi memakainya, dan di lab browser mengikuti HTTP 307 ke node lain untuk download dan upload dalam satu sesi. Vonis di bawah tetap benar untuk CLI dan **tidak berlaku untuk klien web**. Lihat [all-client-distribution-matrix.md](all-client-distribution-matrix.md) dan [web-handoff-307.md](../architecture/web-handoff-307.md).
**History:** INVESTIGATION opened by V30 §19.3 / refreshed by V31 §3.B; the decisive evidence was produced 2026-12-19 (see §1).

## 1. Evidence that closed the register (all 2026-12-19 or earlier, replicated)

1. **Protocol layer (R1/R5).** Byte-level profile of OoklaServer 2.11.5.2 (parent-repo `PROTOCOL_CONTRACT.md`, this repo's RE dossier, plus a full-session mock completing official CLI sessions EXIT=0): every server response is fixed-form (`HELLO`, `YOURIP`, `CAPABILITIES`, `SERVERID`, `UPTIME`, `PONG`, `OK`, `PLOSS`, `UPLOAD_STATS`, `DOWNLOAD n`, `OK n ms`, `ERROR`, `QUIT`) — **no message carries a host/port/endpoint; no referral surface exists**. Across the entire E-suite (12 differential scenarios) the client never dialed any address the server did not already own by registration.
2. **Client-config layer (native multi-server engine).** The client HAS a native multi-server engine (`connectionStrategies`: `round-robin(skip, numServers=10)`; scopes `initial`/`scaled`/`reconnect`; schema location `suite.testStage.<stage>.connectionStrategies` — RE-1..RE-4; E6c SIGABRT on invalid scope at the correct location proves the parser). It is **OFF by default** (SingleServerConnectionStrategy installed for all three scopes in `Config::Stage` ctor), is reachable ONLY through the client's own live-config, and even when forcibly enabled it distributes DOWNLOAD only — **UPLOAD stays 100% on the primary server** (E6h/E6i). Activating it server-side requires client modification — forbidden (V30 §5).
3. **DNS layer (R3 / ordinary RR).** Fresh multi-A experiments against the CURRENT client with LIVE official config (official `-o` selection; user+mount-namespace-private `/etc/hosts` as lab instrument, V9 hosts-override precedent): the client resolves the chosen host ONCE, **pins the FIRST A record for the whole session** (S1 3/3; order-flip control S2 flips the pinned node), opens all 14–16 measurement connections to that one address, and never re-resolves mid-session. Multiple A records never split one session. (Bonus finding: a REFUSING first address triggers automatic fallback to the next record — an availability property, not distribution; blackhole does not.)
4. **HTTP layer (R4).** Zero HTTP requests during the NetGauge phase (dossier; confirmed by full-session observation in EXP-0 and the E-suite): no redirect/Alt-Svc surface exists on the measurement lane.
5. **Transport layer (R2).** The client opens plain TCP sockets (RE, static); no MP_CAPABLE observed in any capture; enabling MPTCP on the client requires kernel forcing/wrappers — forbidden (V30 §5).

## 2. Final candidate matrix

| Mechanism | Verdict | Decisive evidence |
|---|---|---|
| R1 Native Ookla endpoint referral | **REJECTED** — no in-protocol referral surface exists | §1.1 (RE-6, fixed-form response profile) |
| R2 MPTCP ADD_ADDR/MP_JOIN | **REJECTED under constraints** — client uses plain TCP; forcing client-side adoption = client modification | §1.5 |
| R3 DNS SVCB/HTTPS RR | **REJECTED** — resolve-once + pin-first; multi-A never splits a session | §1.3 (S1–S4) |
| Ordinary DNS RR (multi-A) | **REJECTED** (same evidence; per-client pin, no per-session split) | §1.3 |
| R4 HTTP redirect / Alt-Svc | **REJECTED** — no HTTP on the measurement lane | §1.4 |
| R5 Server-side connection delegation (metadata) | **REJECTED** — depends on an address channel to the client; protocol (fixed-form), config (client-side), DNS (pinned) all closed | §1.1–1.3 |
| TCP/HTTP proxy / tunnel via member | Rejected (relay by definition, V30 §14–15) | unchanged |
| Provider fabric (ECMP/anycast/BYOIP) | OUT OF SCOPE as production path (V30 §2) | unchanged |

## 3. Operator decisions taken

- The per-session direct-worker-connection objective (V31 Sasaran B as stated) is **not achievable with the unmodified official client under the current constraints** (client unmodified + zero-relay + no provider fabric + no client-environment tampering). Recorded as TECHNICAL NO-GO UNDER CURRENT CONSTRAINTS; per the V31 ladder this is reported with limits and reproducible examples — not hidden, and not "solved" by reviving relay.
- The swarm's distribution story moves to what client behavior actually supports (all server-side): per-CLIENT distribution via latency steering (E5b), selection-level failover between registered nodes (E1), and connect-time address failover when the operator chooses a multi-A registered hostname (S3). See [official-client-behavior-specification.md](official-client-behavior-specification.md).

## 4. Reproducibility

- Client: official Ookla Speedtest CLI 1.2.0.84 (sha256 above), stock, live config from the public internet.
- Lab instrument: user+mount-namespace-private `/etc/hosts` multi-A override + official `-o` selection (precedent: V9 runbook hosts-override lab method; no client binary/config modification, no interception of third-party endpoints).
- Raw numbers: [report/2026-12-19-client-behavior-foundation-executed.md](../../report/2026-12-19-client-behavior-foundation-executed.md) (S1–S4 with replications, E-suite transcription, RE findings).
