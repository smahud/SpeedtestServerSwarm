# V65 Protocol Research Register — server-controlled connection orchestration

**Workstream:** V65 Part 5/6/7 (D — official protocol research)
**Baseline:** 46ac534 (V64 close-out, 2026-12-31)
**Scope:** every mechanism ever evaluated for making ONE unmodified
official-client session receive DL payload from and send UL payload to
MORE THAN ONE physical endpoint, with the server in control. This register
CONSOLIDATES the V46–V64 evidence; V65 adds no new positive mechanism —
it re-verifies the consolidation and keeps the watch channels honest.

Sources: `docs/research/official-client-*.md` (behavior spec, lifecycle
v59, dial-cursor, x1 emission closure, delta, referral feasibility,
crossplatform, zero-relay RE), `report/V52_UPLOAD_WORKER_ALLOCATION_ANALYSIS.md`,
`report/V53_DOWNLOAD_DISTRIBUTION_ANALYSIS.md`, `report/V53_UPLOAD_DISTRIBUTION_ANALYSIS.md`,
`report/V64_UPLOAD_BREAKTHROUGH.md`, `docs/architecture/distributed-data-plane-research.md`,
`docs/architecture/server-advertised-endpoint-delegation.md`,
`docs/architecture/single-session-distribution.md`,
`docs/architecture/c3-prime-node-controlled-steering.md`,
`docs/research/all-client-distribution-matrix.md` (g3 branch),
`docs/research/v60-mechanism-discovery-register.md`.

## A. Established client behavior (CLI 1.2.0.84 / 1.3.0.102, web engine 3.1.3)

- Connection set is decided by the CLIENT at selection time (P02/P03,
  platform-fed); everything from P04 pins to ONE endpoint.
- Auto-selection probes ALL candidates (2 conns each: HI + 3–5 PING),
  picks the LOWEST PONG; ~34 parallel measurement connections in a
  session, all to the chosen host:port.
- The chosen hostname is resolved ONCE; the FIRST A record is pinned for
  the whole session; no multi-A rotation; dual-stack pins ONE family.
- The native lane is pure NetGauge TCP: ZERO HTTP on the measurement
  path (CLI); handshake = `HI <uuid>` → `HELLO 2.11…`, `GETIP`,
  `CAPABILITIES`, `SERVERID`, `UPTIME`, `PING/PONG`, `INITPLOSS/PLOSS`,
  `DOWNLOAD n`, `UPLOAD n`, `UPLOAD_STATS`, `QUIT`; 3 cumulative ERRORs
  close a connection. The 51-case emission catalog contains ZERO
  address-bearing fields (RE-6).
- 1.3.0 dial path: Happy-Eyeballs; per-connect retry budget 6 (pending
  status only); ECONNREFUSED not retried at the dial layer; resolver
  address-consideration limit = 1 (structural pin-first).
- Web engine 3.1.3 auto-mode round-robins DOWNLOAD across the top-4
  platform server candidates (live-observed: 93 conns, 4 IPs, one GUID,
  202–693 MB/server) — CLIENT-side, platform-config-gated; upload stays
  single-server-pinned.
- Client-side aggregation; JSON reports the actually-connected
  `server.ip`.

## B. Mechanism register (verdicts)

| # | Mechanism | Verdict | Evidence class |
|---|---|---|---|
| R1 | In-protocol endpoint referral (server tells the client another endpoint) | **REFUTED** | 51-case emission catalog — no address-bearing field exists (V52) |
| R2 | MPTCP ADD_ADDR | **REFUTED** | plain TCP only; macOS statically closed (D7) |
| R3 | DNS multi-A / SVCB per-session split | **REFUTED** | pin-first resolution (S1/S2); X5 delay-race no split |
| R4 | HTTP 302/Alt-Svc redirect (CLI lane) | **REFUTED** | zero HTTP in the NetGauge phase (Gate A FAIL, 2026-12-23 forensic) |
| R5 | Server-side delegation metadata of any form | **REFUTED** | no address channel: protocol, config, DNS all closed |
| D5 | Client-native multi-server engine (`numServers`) | **PARTIAL — platform-gated, not server-controllable** | forced-on lab: DL distributes, UL stays primary; gated by the platform's own suite/app config, unreachable from our servers |
| D6 | 1.3.0 http-download stage | **UNTESTED (Ookla-gated)** | stage exists; its HTTP client has no `Location:` handling |
| — | HTTP 307 handoff, WEB clients | **PROVEN (LAB)** — browser-only | g3/web-handoff-307 branch: Chromium/Firefox/WebKit, combinations 12/02/01/012 PASS; gated on operator decisions K2–K5 (CONTRACT §9 freeze, ALPN h2 deviation, nonpublishing procedure, Ookla confirmation K5) |
| — | C-3′ kernel steering + DSR (DL) | **PASS_LAB / BLOCKED_EXTERNAL** | V61 real-fleet pilot: VPS-1 provider edge RST-kills non-/29 return paths + egress uRPF; 0 viable pairs on the current fleet; needs egress-permissive VPSxxx (operator queue) |
| — | C-3′ UL transit ingress | **TECHNICAL NO-GO** | client's UL payload would transit the target ingress = functional relay (V55-05); banned, research-only |
| — | C-1 ECMP/anycast shared VIP | **PASS_LAB, OUT OF SCOPE** | V30 §2 operator decision: provider-fabric route excluded |
| — | C-2 provider L4 LB + DSR | **UNTESTED** | no L4 VIP product |
| — | V8 ingress relay | **PASS_REAL then REMOVED** | ingress-egress bound measured live; V25 F01 zero-relay mandate |
| — | PONG-delay latency steering | **PROVEN then BANNED** | V34 §2 / AUD-35 — result manipulation, removed |
| — | Multi-A connect-time failover | **PROVEN (availability only, not split)** | S3 3/3; X4a/X4b |

## C. Upload (UL) — why it is a TECHNICAL NO-GO under current constraints

1. Client-native multi-endpoint upload ABSENT in every analyzed engine:
   web 3.1.3 upload section has no `connectionStrategies` → inherits the
   single-server `sampling` config → `numServers:1` → `this.server =
   servers[0]` → UPLOAD_STATS spec same server; runtime E-D 146/146 POSTs
   to ONE host. CLI pins one endpoint (E6h/E6i).
2. Mid-session failover, delay-race and dual-stack split are
   runtime-refuted in both directions (X1/X4b/X5/X7).
3. C-3′ UL is a functional relay (transit ingress) — banned by V55-05.
4. Remaining hypothesis families (V55 H55-06): platform activation of an
   upload multi-server vocabulary (`upload.connectionStrategies`), a NEW
   client version, or an operator fabric amendment. All are external
   events we can only WATCH for.

## D. V65 watch status (2026-12-31)

- speedtest.net/apps/cli still lists **1.3.0** (FreeBSD package string;
  install endpoint 403s for direct listing) — no client newer than the
  pinned 1.3.0.102; C60-01/02 remain QUIET.
- Mobile suite-plan capture remains API-key gated (C60-04); iOS/macOS
  app internals remain UNKNOWN; desktop Windows config QUIET (C60-06).
- No change to the standing conclusion: for the NATIVE CLI there is NO
  server-controlled multi-endpoint mechanism; the only proven
  server-controlled delegation surface is the WEB engine's 307 handoff
  (browser-only, operator-gated), and the only fleet-path DL mechanism
  is C-3′ DSR on an egress-permissive host.

## E. Honest conclusion for Part 16-C

The V65 target ("server-controlled connection orchestration & zero-relay
native payload breakthrough") has no native CLI mechanism available
TODAY: R1–R5 are refuted with primary evidence, D5/D6 are gated by the
Ookla platform, and C-3′ DL is provider-edge-blocked on the current fleet
(VPSxxx prerequisite) while C-3′ UL is banned as a functional relay. The
honest state is therefore: **CLI DL = BLOCKED_EXTERNAL (VPSxxx),
CLI UL = MECHANISM-ABSENT (client-side), WEB DL+UL = PROVEN LAB
(operator decisions K2–K5), fleet orchestration = machinery hardened
this version (WGR3, dynamic eligibility, identity gates)**. No claim of
G3 progress is made; the evaluator gates are untouched.
