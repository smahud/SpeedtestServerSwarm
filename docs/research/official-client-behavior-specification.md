# Official-Client Behavior Specification — the server-side design foundation

> **[Dated addition 2026-12-29 (V55b): B3-v6 / B4-v6 — the dual-stack extension of the
> pinning behaviors, runtime-verified (X7,
> [report/evidence/v55b-x7-dualstack/](../../report/evidence/v55b-x7-dualstack/)):**
> with a hostname carrying BOTH an A and an AAAA record, the client pins ONE family for
> the whole session (IPv6 observed in every dual run, on both 1.2.0.84 and 1.3.0.102,
> order-independent) and never contacts the other endpoint — multi-family is NOT a
> per-session distribution mechanism (extending B3/B4 to the family dimension). Whole
> sessions DO complete over pure IPv6 (engine + TCP + UDP loss channel) on both clients
> — a new runtime fact. Consequence for the swarm: a published AAAA on a registered
> hostname is a per-CLIENT placement lever (the same availability family as multi-A
> B5/S3); it must never be presented as distribution.]**

**Status:** EXECUTED (evidence-backed, replicated) · Date: 2026-12-19
**Scope of validity:** official Ookla Speedtest CLI `1.2.0.84` (build `ea6b6773cf`), Linux/x86_64, statically linked musl, sha256 `31f1124c5ab8acdae6b9fe1741e704df420f9f2e7d429679fabe62075453c051`, fetching its LIVE production configuration from `cli.speedtest.net` over the public internet (stock client, zero modification). Protocol counterpart: OoklaServer `2.11.5.2` NetGauge profile.
**Purpose:** per the operator directive of 2026-12-19 ("analyze what the official client actually does; the swarm must handle that behavior from the server side, as a drop-in replacement of the official OoklaServer binary"), this document is the consolidated, evidence-backed register of every verified client behavior and the server-side consequence of each. It supersedes informal notes; it does NOT create new permissions.

## 1. Evidence base

| Code | Source | Method |
|---|---|---|
| RE-1..RE-7 | binary reverse engineering (this repo's RE dossier + lab `re-findings.json`) | stripped-ELF static analysis, RTTI/typeinfo, RTTI-anchored disassembly, string xrefs |
| E0..E6i | server-side behavior suite (12 scenarios, official CLI vs 3 mock nodes) | per-node JSONL connection/command attribution, differential scenarios (blackhole / flaky / kill / PONG-delay / config-injection controls) |
| F-series | parent-repo diversion lab (V9) | official CLI, hosts-override, non-publishing, 3/3 reproductions |
| EXP-0 | full-session parity run | official CLI → mock NetGauge server, EXIT=0, 16 connections, ~34.7 GB |
| S1..S4 (+reps) | multi-A experiments 2026-12-19 (this session) | stock client + LIVE official config from the internet; official `-o` selection; user+mount-namespace-private `/etc/hosts` multi-A override as lab instrument (precedent: V9 runbook hosts-override); per-node attribution |

## 2. Verified behaviors and their server-side consequences

| # | Behavior (verified) | Evidence | Consequence for the swarm (server-side only) |
|---|---|---|---|
| B1 | Client pulls live config (`suite`/`app`/`servers`) from `cli.speedtest.net`; server list entries are `hostname:port`; defaults: initial 4 threads, dynamic download scaling up to 32 connections, 15 s per stage, 5 pings | live-config capture; `speedtest -L` live | The node never influences config; it must be correct for whatever thread budget the client brings |
| B2 | Server selection = probe ALL listed servers (2 connections each: `HI` + 3–5 `PING`), choose LOWEST PONG latency; handshake (HELLO) delay does NOT affect selection, only PONG does | E0, E5 (control), E5b (steering proven), E5c, RE-7 | **Latency steering is a pure server-side lever for per-CLIENT load distribution**: a node at capacity can shed new clients by adding PONG delay |
| B3 | After selection the client resolves the chosen host ONCE and pins the FIRST A record for the WHOLE session; no mid-session re-resolution | F-series; S1/S2/S3 | One session = one IP = one node's NIC. Per-session multi-node payload distribution without relay is physically impossible for this client |
| B4 | With multiple A records the client does NOT rotate: all 14–16 measurement connections go to the pinned first address; flipping record order flips the pinned node | S1 (3/3), S2 order-flip control | DNS multi-A is NOT a per-session distribution mechanism (also closes ordinary-DNS-RR and R3-style ideas) |
| B5 | If the pinned first address REFUSES the connection (RST), the client automatically dials the next A record of the same hostname and completes the session there (EXIT=0, full result) | S3 (3/3) | **Connect-time node failover is available to stock clients** via multi-A on the registered hostname — IF the operator chooses to use it. Requires nodes to FAIL FAST (closed port) — see B7 |
| B6 | If the first address accepts and goes silent (blackhole), NO failover occurs: abort EXIT=2 within ~3.3 s after 2 probe connections | S4 (3/3) | **Fail-fast is a hard node requirement**: an unhealthy node must close its listener (RST), never mute; a hung-but-listening node kills client tests |
| B7 | Mid-session failures are retried against the SAME server (replacement connections, bounded retry budget ~10), never a different node; budget exhaustion = abort EXIT=2 | E3, E3b, E4, RE-5 | The serving node is a single point for the session: node reliability IS the availability strategy; no client-side rescue exists mid-session |
| B8 | Every measurement connection is a self-contained NetGauge session: encrypted-binary hello → server `ERROR` → plaintext fallback on that connection; `HI`/`HELLO`, `GETIP`/`YOURIP`, `CAPABILITIES`, `SERVERID`, `UPTIME`, `PING`/`PONG`, `INITPLOSS`/`PLOSS`, `UPLOAD_STATS`, `DOWNLOAD n`, `UPLOAD n`, `QUIT`, `ERROR` | EXP-0; F-series; mock parity | Full protocol parity is the entry ticket (implemented: `internal/native/netgauge.go`, differential tests green) |
| B9 | No server response carries an address/host/port: no in-protocol endpoint referral surface exists | RE-6 (byte-level profile of OoklaServer 2.11.5.2) | SAED/R1 is INFEASIBLE at the protocol layer (see referral register) |
| B10 | The loss channel (TCP `INITPLOSS`/`PLOSS` + UDP `LOSS`/`RECV`) must terminate on ONE backend; splitting it corrupts reported packet loss | F8a/F8b | The UDP loss responder and the loss TCP connections must be co-located with the serving engine |
| B11 | Auto-selection fails over between SERVERS at selection time (dead top server → next candidate); explicit selection (`-s`/`-o`) has NO fallback | E1, E2, S4 | Multiple separately-registered nodes give the fleet selection-level resilience for auto-selecting clients |
| B12 | The client's native multi-server engine EXISTS (`connectionStrategies`: `single-server` default, `round-robin(skip,numServers=10)`, `same-server`; scopes `initial`/`scaled`/`reconnect`; schema `suite.testStage.<stage>.connectionStrategies`) but is OFF by default and lives in CLIENT-side config; when forced on, DOWNLOAD distributes and survives primary failure but UPLOAD stays 100% on the primary | RE-1..RE-4; E6a, E6c (SIGABRT on invalid scope at the correct location proves the parser), E6f, E6g, E6h, E6i | The engine is real but is NOT reachable from the server; activating it requires client modification (forbidden). Upload distribution is architecturally unavailable even with client config |
| B13 | Network timeouts: 10 s general, 15 s latency stage | man page (bundled) | Node responses must stay well inside these bounds |
| B14 | The result JSON reports the actually-connected `server.ip` | S1–S3 result payloads | Attribution evidence for acceptance runs |

## 3. The resulting server-side architecture (what the swarm must be)

Given B3/B4/B9/B12, per-session multi-node payload distribution with an unmodified client is impossible without relay (which is banned). The swarm therefore handles client behavior as follows — all server-side:

1. **Drop-in replacement (primary mandate, V31 Sasaran A).** The Go daemon speaks the full NetGauge profile (B8, B10, B13) — parity already green in differential tests — so any stock official client completes a legitimate session against any F-Node.
2. **Per-client distribution via selection steering (B2).** Nodes are independent network islands (V30). Clients pick by PONG latency; a node can shed load by delaying PONG. This distributes the CLIENT POPULATION across the swarm — the achievable form of "intelligent distribution" for stock clients.
3. **Fail-fast supervision (B6).** The node supervisor must translate health failure into a closed port (RST), never into a hung listener; this preserves client sessions via B5/B11.
4. **Optional connect-time failover (B5).** If the operator registers the server under a hostname carrying multiple node A records, stock clients survive a down node (RST) by moving to the next record. This is an availability property of DNS records under the operator's own registered hostname — a decision reserved for the operator; it does NOT distribute one session (B4).
5. **Honest physics (B3).** One session's throughput ceiling is the serving node's port. No relay, no result manipulation (CONTRACT invariants unchanged).

## 4. Cross-references

- Referral/SAED register (closed by this evidence): [official-client-endpoint-referral-feasibility.md](official-client-endpoint-referral-feasibility.md)
- Execution record with raw numbers: [report/2026-12-19-client-behavior-foundation-executed.md](../../report/2026-12-19-client-behavior-foundation-executed.md)
- Operator directive: [OPERATOR_DECISION_ADDENDUM_2026-12-19_CLIENT_BEHAVIOR_FOUNDATION.md](../context/OPERATOR_DECISION_ADDENDUM_2026-12-19_CLIENT_BEHAVIOR_FOUNDATION.md)
- Protocol profile: parent repo `SpeedtestServer` RE dossier + `PROTOCOL_CONTRACT.md`
