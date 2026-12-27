# V53-A6 — Architecture & Capacity Audit (Workstream G evidence)

Agent: 6 (Architecture & Capacity Auditor) — RESEARCH ONLY, no code changes.
Repo audited: `/home/z/my-project/repo` (read in full for the listed files; greps over `internal/`, `cmd/`, `guest/`, `templates/`, `OoklaServer.properties`, `docs/Master-Requirements`, `docs/architecture/ARCHITECTURE_CONSTITUTION.md`).
Labels: **VERIFIED** = exact code read and quoted; **INFERRED** = reasoned from code facts, no speculation.

---

## Part 1 — The 11 questions

### Q1. What capacity is actually MEASURED?

**VERIFIED — one thing only: real served measurement bytes of this daemon's own native plane, folded into a per-direction EWMA Mbps rate.**

- Cumulative counters, process-global atomics, incremented on the actual measurement write/read path:
  - `internal/native/netgauge.go:948` — `var downloadBytes, uploadBytes int64 // atomic counters (observability)`
  - `netgauge.go:951-953` — `func (s *Server) Counters() (dl, ul int64) { return atomic.LoadInt64(&downloadBytes), atomic.LoadInt64(&uploadBytes) }`
  - `netgauge.go:910` — `atomic.AddInt64(&downloadBytes, m)` (inside the DOWNLOAD payload write loop); `netgauge.go:940` — `atomic.AddInt64(&uploadBytes, int64(r))` (inside `drainUpload`).
  - `internal/native/capacity.go:13-15` — `func (s *Server) ThroughputTotals() (dl, ul int64) { return s.Counters() }` ("Moved from distributor.go (F01 relay removal; the capacity measurement is retained…). This feeds the swarm heartbeat capacity fields.")
- EWMA conversion, `cmd/speedtestserver/distribution.go:94-131` — `rates()` computes `instDL := float64((curDL-t.lastDL)*8) / dt / 1e6`, `const alpha = 0.3` (line 113), with a 0.05 Mbps "honesty floor" (lines 123-129: "an idle node reports 0, never noise").
- Wiring: node agent — `cmd/speedtestserver/main.go:941-946` (`capacityStats := newCapacityTracker(...srv.ThroughputTotals()...)`), `main.go:984` (`NativeStats: capacityStats.rates`); controller+node self — `main.go:768-786` (30 s ticker → `ctrl.UpdateSelfCapacity(dl, ul)`).
- Transport to controller: `internal/swarm/agent.go:952-958` — `hb.CapacityDL, hb.CapacityUL = a.cfg.NativeStats()` ("REAL measured capacity from the native plane"); persisted at `internal/control/api.go:925-926` — `cur.CapacityDL = hb.CapacityDL; cur.CapacityUL = hb.CapacityUL`.

It is NOT: synthetic probe throughput (the probe knob `STS_DISTRIBUTOR_PROBE_BYTES` is **rejected** — `distribution.go:31-40`), NOT NIC/kernel counters (no `/proc/net`, no netlink stats; grep over `internal/` found zero hits), NOT config maxima (no capacity field is ever derived from `OoklaServer.properties` or env).

### Q2. What is estimated rather than measured?

**VERIFIED — everything above the EWMA layer is estimation/heuristic:**

- **Usable capacity is estimated by substituting recent *utilization* for *capability*.** `CapacityDL/UL` is the EWMA of bytes actually served; the scheduler then treats it as "capacity": `internal/control/routescheduler.go:116` — `weight := routeplan.NormalizeWeight(m.CapacityDL, m.CapacityUL)` with lease note `"auto: healthy reachable worker (capacity-weighted, weaker-direction)"` (line 147). An idle node measures 0 (noise floor), a busy node measures high — the input is load, not headroom.
- **Fabric weight is a heuristic mapping** — `internal/routeplan/routeplan.go:236-252` (`NormalizeWeight`): weaker-direction `min(capDL, capUL)` (lines 237-240), `w := int(c/10.0) + 1 // 10 Mbps per step`, capped at `MaxWeightBounded = 4` (line 62). Unknown/zero capacity ⇒ `MinWeight` — `routeplan.go:230-233`: "unknown/zero capacity maps to the minimum weight (a healthy node is never excluded for lacking a measurement yet — the fail-safe floor, not a claim of parity)".
- **The ECMP weight itself is only a *hint*** — `routeplan.go:54-61`: "ECMP distributes FLOWS, not bytes: a bounded 4:1 hint preserves honest capacity preference while never claiming byte-level fairness".
- **Headroom, per-node physical line rate, CPU, NIC, queue pressure, RTT: not measured anywhere** (grep-verified absent; see gap table).
- **Historical note**: the V33 PONG-steering thresholds (70% in / 50% out for 5 s, per `docs/Master-Requirements:207-215`) were an estimation layer over this same EWMA; the entire steering policy is now REMOVED (AUD-35) — see Q8.

### Q3. Does the system measure AVAILABLE HEADROOM (capacity − active sessions)?

**VERIFIED — NO.** There is no code path anywhere that computes capacity minus load. The heartbeat capacity fields carry the raw EWMA of served bytes (`agent.go:957`), and `NormalizeWeight` (`routeplan.go:236-252`) consumes them directly. No subtraction, no session-count input, no utilization percentage appears in any scheduling decision. The word "headroom" appears only in comments about the rate limiter sizing (`internal/control/node_mux.go:80`) and lab capacity notes (`tests/v15/anycast-lab.sh:892-896`) — never as a computed quantity. The Constitution requires it (`docs/architecture/ARCHITECTURE_CONSTITUTION.md:693` — "NIC utilization and available headroom"); it is not implemented.

### Q4. Are Download and Upload capacities tracked SEPARATELY or as one number?

**VERIFIED — measured, transported and signed separately; collapsed into ONE scheduling weight.**

- Separate end-to-end: counters (`netgauge.go:948`), tracker (`distribution.go:80-84`: `dl float64; ul float64`), heartbeat fields (`internal/control/api.go:111-112`), Member record (`internal/swarm/swarm.go:47-48`), signed in the heartbeat Binder (`api.go:125`), lease evidence fields `WeightDL/WeightUL` in 0.1 Mbps units (`routeplan.go:84-85`, filled at `routescheduler.go:150-151` via `capacityTenths`, defined `routescheduler.go:222-229`).
- Collapsed for the decision: `routeplan.go:237-240` — `c := capDL; if capUL < c { c = capUL } // V16-13: the weaker direction bounds the share`. Rationale at `routeplan.go:227-231`: "both DL and UL flows hash onto the same nexthop set — a node strong in one direction only must not receive a share its other direction cannot carry". So: per-direction telemetry EXISTS; per-direction scheduling DOES NOT (one weight drives both directions' flow share).

### Q5. Are active sessions tracked PER PHYSICAL NODE?

**VERIFIED — yes locally, no fleet-wide aggregation, and the scheduler never sees a session count.**

- Per node (native plane): `internal/native/server.go:20-23` — `sessions map[string]*lossSession // keyed by session UUID (from HI <uuid>)`, `perIP map[string]int64 // session count per source IP`; per-GUID byte registries `uploadSessions`/`downloadSessions` (`server.go:51-55`, type at `uploadsessions.go:28-33`, capped 4096 at `uploadsessions.go:10`). Registration on `HI <uuid>` — `netgauge.go:655/693` (`s.registerSession(fields[1], c.RemoteAddr())`).
- What leaves the node: heartbeat carries only bounded per-UUID *loss/byte metadata* (≤16 reports: `agent.go:989-1001` "F07: bounded merge … only new upload-only entries respect the 16 cap"; controller index bounded: `internal/control/lossmeta.go:38` — `lossIdxMaxUUID = 1024 // total tracked sessions`, `lossmeta.go:39` — `lossIdxMaxRep = 16`). **No session COUNT is reported**; `Member` (`swarm.go:32-55`) has no session/load field — only `CapacityDL/UL`, `Health`, `Reachable`.
- **INFERRED**: the controller therefore cannot know per-node active sessions even for diagnostics; the route scheduler's inputs are health+reachability+EWMA only (`routescheduler.go:113-116`).

### Q6. Are reservations ATOMIC (can two Controller decisions overbook the same node)?

**VERIFIED — there are NO session/capacity reservations at all. The only controller-mutated scheduling state (route leases + one pending directive per node) is fully serialized under one mutex.**

- Single critical section: the heartbeat handler holds `a.mu` from `api.go:875` (`a.mu.Lock()`) through `api.go:1005` (`a.scheduleRouteLocked(hb.NodeID, cur, now)`) to `api.go:1006` (`a.mu.Unlock()`). `routescheduler.go:95-97`: "scheduleRouteLocked runs INSIDE the heartbeat handler's critical section". `scheduleRouteLocked` is invoked from exactly one production call site (grep: only `api.go:1005`; admin ops never issue route actions).
- Single-writer OpID: `routescheduler.go:235-239` — `nextOpIDLocked` "the SINGLE OpID writer … every controller directive — admin path and automatic scheduler — draws its OpID here, under a.mu".
- One pending directive per node with lock-held supersede: `routescheduler.go:243-262` — `queueDirectiveLocked` (delete-prev → persist → audit, with rollback on persist failure).
- Durable state with rollback: `routescheduler.go:172-189` (issue rolled back if `saveRoutesLocked` fails) and `210-217` (withdraw symmetric).
- **INFERRED — overbooking is nonetheless possible at the data plane, by design**: the "reservation" is a nexthop weight hint that the external ECMP fabric may honor per-FLOW, not per-BYTE; nothing in the system reserves bandwidth or session slots for anyone. The code itself documents the failure mode: `internal/native/distributionguard.go:7-10` — "per-flow ECMP hashing is probabilistic — the official client's four parallel download connections can ALL land on one worker". So: control-plane mutation is race-free (VERIFIED); resource reservation semantics do not exist (VERIFIED absence).

### Q7. Is there a FAIRNESS mechanism between clients/nodes?

**VERIFIED — NO fairness mechanism; only an anti-starvation bound on the weight hint.**

- `routeplan.go:51-62` — `MaxWeightBounded = 4`: "the strongest node may receive at most a 4:1 flow-share hint versus the weakest ACTIVE worker. Unbounded measured-capacity ratios (e.g. 72:1 …) starve unmeasured-but-healthy workers of new flows entirely". Comment at `routeplan.go:60`: "a bounded 4:1 hint preserves honest capacity preference **while never claiming byte-level fairness**".
- Client-side: only upstream-parity per-IP caps (Q8). No per-client quota, no round-robin, no byte fairness, no queue fairness. `MaxWeightBounded`'s motivation (V17 lab run 4: "ALL flows hashed to one worker") shows even this bound does not guarantee flow spread — ECMP hashing is uncontrolled by the Swarm.

### Q8. Is there ADMISSION CONTROL? How does it manifest?

**VERIFIED — node-local only; manifests as TCP silent-close (admission-refusal wire shape) or closed-port RST; NO fleet/capacity-aware admission, NO queueing/deferral, NO PONG steering (removed).**

1. **Per-IP connection admission (upstream parity)** — `internal/native/ipstats.go:69-105`: `RecordConnection` refuses with `max_connections_exceeded` (`st.total >= m.cfg.MaxConnPerIp`, line 94) or `rate_limit_exceeded` (line 98). Defaults `ipstats.go:27-35`: MaxConnPerIp 500, bucket 5 min, MaxConnPerBucketPerIp 20000. Enforcement at `internal/native/mux.go:126-132`: "refused conns die silently like the reference (no reply on the wire)" — `c.Close()`.
2. **Global TCP connection cap** — `mux.go:140-143`: `if s.cfg.MaxConnections > 0 && !s.acquireConn() { c.Close() }`; `acquireConn` is a compare-and-decrement atomic (`mux.go:401-408`); default 4096 (`server.go:229-231`).
3. **Per-IP session cap (loss/UDP registries)** — `server.go:232-234` default 64 (`maxSessionsPerIP`, `server.go:219`); enforced at `udploss.go:20-22` (`if s.perIP[ip] >= int64(s.cfg.PerIPSessionCap) { return // per-IP bound: refuse extra session }`).
4. **F02 fail-closed serving gate (opt-in)** — `main.go:619-628`: `STS_SERVING_GATE=1` → refuse ALL measurement traffic until `ag.ServingEligible()`; `mux.go:112-123` (gate runs before first read, every lane); eligibility = applied+unexpired route lease (`routeagent.go:499-502`). Note `main.go:613-618`/`server.go:146-151`: **not a production template default** ("the operator fabric decision F05 is still open").
5. **Drain = closed port (RST)** — `main.go:644-648` + `700-703` (`StartSuspended: nodeAgent != nil && nodeAgent.Draining()`); `server.go:172-176`: "a node restarting into a durable drain state must refuse new measurement connections from the first moment (closed port = RST)". This is the B5 client-failover path.
6. **PONG delay steering: REMOVED (AUD-35, V34 §2)** — `netgauge.go:642-646`: "the V33 probe-shape discriminator and its bounded PONG-delay steering were REMOVED from the product … PONG is answered immediately, always"; `netgauge.go:719-722` (immediate `PONG <ms>`); knob `STS_PONG_STEER_CAPACITY_MBPS` is CONFIG_INVALID for ANY value (`distribution.go:67-72`, re-checked at `main.go:639-642`); regression-banned by `internal/native/pong_ban_test.go:66-73` ("AUD-35 forbids any" artificial PONG delay).
7. **Control-plane saturation bounds** (not measurement admission): probe semaphore skip (`api.go:1044-1050` "saturated: skip this probe round"), gossip/peerloss token bucket 600/min, burst 300, 0=off (`node_mux.go:87-91`, knobs `STS_GOSSIP_RATE_PER_MIN`/`STS_GOSSIP_RATE_BURST`).
8. **F04 distribution guard (opt-in)** — not admission, but refusal-by-kill: `distributionguard.go:26-31` closes every connection of a provably concentrated session (see Q11).

**INFERRED**: admission is per-connection/per-IP hard-capping at each node with fixed upstream constants; nothing defers or redirects clients, and nothing admission-related consults capacity, headroom or fleet state.

### Q9. Does scheduling require shared VIP / anycast / ECMP, or does it work with direct physical endpoints?

**VERIFIED — the current scheduler REQUIRES a shared VIP + external flow-hashing fabric (provider ECMP/BGP or the lab fabric agent). With direct physical endpoints only, the scheduler has no distribution effect.**

- `routeplan.go:5-12` (package doc): "A route lease is the Swarm's authorization for ONE node to announce the **shared serving VIP** as its own direct serving address (anycast-style). **The fabric (provider ECMP in production; the LAB fabric agent or a BGP session to the provider) selects, PER FLOW, which announcing node serves each client connection.**"
- Controller side: `routescheduler.go:11-13` — "a HEALTHY, REACHABLE, worker-capable member receives (or has refreshed) a signed route lease for the **shared serving VIP**, weighted by its REAL measured capacity". Enabled only via `STS_ROUTE_ENABLED=1` + `STS_ROUTE_VIP` (`routeplane.go:132-152`; `main.go:327-338`).
- Node side: announce = `ip addr add <VIP>/32 dev lo` via root executor ("routelink") or LAB direct (`routeplane.go:46-110`), then lease-metadata POST to the fabric announcer `STS_ROUTE_ANNOUNCER` (`routeagent.go:390-423`).
- Without the fabric: no applier ⇒ "route directives will be refused" (`main.go:953`); scheduler disabled ⇒ each node serves only its own physical endpoint; clients pick per-client (Q11). Zero-relay is preserved either way (connections are always direct; the Swarm "never forwards another member's measurement payload", `routeplan.go:9-12`; the V8 ingress-relay is REMOVED and its config keys REJECTED, `distribution.go:30-56`).
- **INFERRED tension**: `docs/Master-Requirements:149-151` — "Tidak boleh bergantung pada perubahan infrastruktur jaringan milik provider … jaringan eksternal tidak menjadi alat untuk mengendalikan distribusi" (no dependence on provider network changes; control must come from software on each node). The C-1 anycast/ECMP candidate explicitly requires provider routing participation (`ARCHITECTURE_CONSTITUTION.md:675,683`: "Anycast/ECMP is a candidate, not a promise. It may require provider-independent routing, a shared VIP or a provider product"). So under the frozen constraints, direct-physical-endpoint operation is limited to per-CLIENT selection; multi-node distribution of a single session exists only through the provider fabric, which the requirements list as a constraint risk.

### Q10. What happens on reservation LEASE EXPIRY / node failure — hysteresis, health gating, failure isolation?

**VERIFIED — lease expiry is fail-closed and robust; health gating exists; hysteresis is partial; failure isolation is only "stop announcing + client-failover".**

- Lease life: TTL default 240 s (`routeplan.go:281-286`, "a multiple of the default heartbeat cadence (30s): one lost heartbeat can never expire a healthy node's lease"); refresh when less than half remains (`routeplan.go:288-296`; `routescheduler.go:118-123`) or on a ≥2-step weight change ("keeps the fabric stable", `routescheduler.go:124-126`); clock-skew allowance 300 s (`routeplan.go:43`, `Expired()` `routeplan.go:120-125`).
- Node-side fail-closed loop: `routeagent.go:47` `routeCheckEvery = 15 * time.Second`; `routeLeaseLoop` (`routeagent.go:323-388`) withdraws expired VIPs with 3 retry attempts; "kernel still holds an EXPIRED VIP: the record stays applied and the loop retries next tick — visible, never silent" (`routeagent.go:381-386`). Restart re-verifies the durable lease and sweeps orphan VIPs (`routeagent.go:178-267`, V16-03/04). Withdrawal by directive with fail-visible retry (`routeagent.go:105-142`, V16-05). The loop runs only while an applier is wired (`agent.go:460-466`).
- Eligibility/health gating: `routescheduler.go:113` — `eligible := m.Health == "healthy" && m.Reachable && workerCapable(m.Role)`; loss of eligibility ⇒ signed `route_withdraw` directive while the node still heartbeats (`routescheduler.go:191-219`). Health inputs are honest: agent `selfHealth()` = draining/degraded/healthy from enrollment state AND real native listener readiness (`agent.go:410-431`); controller sweeper ages LastSeen → suspect (90 s) → offline (300 s) (`api.go:190-195`, defaults `api.go:376-380`, loop `api.go:1494-1556`); `Reachable` requires a functional probe (HTTP 200 "ok" on `/swarm/v1/health`, redirects not followed, SSRF-guarded, bounded concurrency) — `api.go:1033-1058`, probe of `UpdateSelfCapacity` for the self record (`selfcapacity.go:58-66`).
- Hysteresis (partial): the two-threshold suspect/offline classifier (90 s/300 s); the ≥2-step weight-change refresh guard; the distribution-guard debounce (3 consecutive ticks, 10 s rekill window — `distributionguard.go:52-64`). **No capacity-based in/out hysteresis** exists anymore (the 70%/5 s and 50%/5 s thresholds in `docs/Master-Requirements:212-213` belonged to the removed V33 steering; the file is stale).
- Failure isolation: a withdrawn/offline member's nexthop is dropped by the fabric (the lab fabric withdraws within seconds per `lossmeta.go:534-543` comment); the node's own drain path closes its port (RST) so clients fail over (B5). **There is no connection migration, no re-placement of in-flight sessions** — existing flows on a failed node simply die; the guard *fails open* on incomplete census (`distributionguard.go:32-35`), and `lossRoundEffectivelyComplete` treats fabric-withdrawn silent peers as non-contributors (`lossmeta.go:625-667`).

### Q11. Any mechanism to direct a SINGLE official client session to a SPECIFIC physical node?

**VERIFIED — NO per-session placement exists. Placement is per-CLIENT selection (client-side) plus per-FLOW hashing (fabric-side); the codebase can only kill bad placements, never choose them.**

- The scheduling path carries **node-level metadata only**: `routeplan.go:22-23` — "the lease carries only routing metadata (VIP, prefix, iface, weight, revision, nonce) — never measurement payload, never credentials". The full decision chain is: heartbeat → `scheduleRouteLocked` (`routescheduler.go:97`) → signed `RouteLease` → node `applyRouteDirective` (`routeagent.go:76-142`) → `ip addr add VIP/32 dev lo` (`routeplane.go:62-86/91-110`) → fabric announcement (`routeagent.go:395-423`). **No session UUID ever appears in any lease, directive or scheduler input** (grep of routeplan/routescheduler/routeagent: zero UUID references).
- The official client chooses its endpoint itself (lowest-PONG selection, per `docs/Master-Requirements:160` B2 — and the server may no longer influence that: Q8). The server exposes no referral: no `configsdk`/`servers`/redirect endpoint exists in `internal/httpapi` or `internal/native` (grep: zero hits); the Guest worker is "discovery-only" (`guest/src/worker.ts:33` — `lanes: { discovery: 'GET /discovery', ... }`, `worker.ts:123-124` — 404 "discovery-only") and serves only the signed coarse discovery doc (network id, controller locator, node count, regions — `api.go:155-171`).
- Within a chosen endpoint, per-flow splitting is done by the external ECMP fabric, not by this code: `routeplan.go:8-9` ("The fabric … selects, PER FLOW, which announcing node serves each client connection"). Note this is per-connection, not per-session, and it is probabilistic (`distributionguard.go:7-10`).
- The only session-aware mechanisms are reactive: per-UUID attribution (registries, Q5), cross-worker metadata merges (PLOSS/UPLOAD_STATS: `netgauge.go` config `RemoteLossLookup`/`RemoteUploadLookup` at `server.go:129-145`), and the opt-in F04 guard which **closes** concentrated sessions so the client retries (`distributionguard.go:26-31`: "the client fails; the acceptance lab retries on fresh flows whose hash re-rolls") — it cannot direct the retry anywhere.
- `SERVERID` is per-process identity (`netgauge.go:706-707` — `return []byte("SERVERID " + s.uuid + "\n"), false, false`), i.e., a fact the client can record (B14 attribution), not a steering input.

---

## Part 2 — Config knob table (capacity / limits / steering)

### A. `OoklaServer.properties` (repo root; parsed by `internal/configfile/configfile.go` + `cmd/speedtestserver/main.go`)

| Key | File:line (default) | Parsed at | Effect |
|---|---|---|---|
| `OoklaServer.tcpPorts` | properties:17 (5060,8080) | configfile.go:75-93; 8080 mandatory (configfile.go:100-117) | TCP measurement listener set; port source of truth |
| `OoklaServer.udpPorts` | properties:27 (5060,8080) | configfile.go:78-93 | UDP loss-responder listener set |
| `OoklaServer.httpPorts` | (8080; key absent in shipped file) | configfile.go:81-93 | HTTP lane ports |
| `OoklaServer.useIPv6` / `useIPv4` | properties:31 (true / unset→true) | main.go:194-205 | Listener family selection (wildcard bind) |
| `OoklaServer.addresses` | properties: — | main.go:200-203 | **REJECTED** (CONFIG_INVALID) — "explicit multi-address binding is not supported" (F-28) |
| `OoklaServer.allowedDomains` | properties:39 (`*.ookla.com, *.speedtest.net`) | main.go:273-279 | HTTP lane domain gate |
| `OoklaServer.userAgentFilterEnabled` | properties:44 (commented; default false) | main.go:280 | Filter known-bad UAs |
| `OoklaServer.workerThreadPool.capacity` / `.stackSizeBytes` | properties:46-53 (commented; 30000 / 102400) | **NOT PARSED by the Go daemon** (grep: no consumer) | No effect in the Go reimplementation (upstream thread-pool knobs) |
| `OoklaServer.ipTracking.maxConnPerIp` | properties:84 (500) | main.go:569-570; default `ipstats.go:27-35` | Per-IP concurrent connection admission cap → silent close (`ipstats.go:94-95`) |
| `OoklaServer.ipTracking.gcIntervalMinutes` | properties:64 (5) | main.go:572-573; GC at `mux.go:85-91` | IP-stats table GC cadence |
| `OoklaServer.ipTracking.maxIdleAgeMinutes` | properties:68 (35) | main.go:575-576 | Sliding-window horizon for rate buckets |
| `OoklaServer.ipTracking.slidingWindowBucketLengthMinutes` | properties:74 (5) | main.go:578-579 | Rate-bucket size |
| `OoklaServer.ipTracking.maxConnPerBucketPerIp` | properties:90 (20000) | main.go:581-582 | Per-IP connection-rate refusal (`ipstats.go:98-99`) |
| `OoklaServer.ipTracking.metricTopIpCount` | properties:78 (5, commented) | not parsed | Observability only upstream; no consumer |
| `OoklaServer.clientAuthToken.denyInvalid` | properties:94 (true) | (JWT parse gate on HI 3-token form, `netgauge.go:681-695`) | Deny unparseable client JWTs |
| `OoklaServer.websocket.frameSizeLimitBytes` | properties:101 (5242880) | main.go:604-611 | WS frame cap (reset conn above); negative ⇒ CONFIG_INVALID |
| `OoklaServer.http.maxHeadersSize` (legacy `OoklaServer.maxHeadersSize`) | properties:106 (65536) | main.go:560 | HTTP header size bound |
| `OoklaServer.slowUploadResponseMs` | (unset) | main.go:561 | Web-lane slow-upload pacing |
| `OoklaServer.excludeDefaultDomains` | (unset) | main.go:542 | Domain gate semantics |
| `OoklaServer.legacyAssetsDir` | (unset) | main.go:475 | Legacy asset path |
| `OoklaServer.ssl.useLetsEncrypt` | properties:113 (true) | main.go:~1550 | LE cert usage |
| `openSSL.server.certificateFile` / `privateKeyFile` | properties:118-119 | main.go (TLS setup) | Custom cert pair for the 8080 TLS lane |
| `openSSL.server.minimumTLSProtocol` | properties:123 (1.2) | TLS conf | Min TLS version |

### B. Environment knobs (daemon, `cmd/speedtestserver`)

| Knob | Default | Defined / read at | Effect |
|---|---|---|---|
| `STS_DISTRIBUTOR_BACKENDS`, `STS_DISTRIBUTOR_FROM_SWARM`, `STS_DISTRIBUTOR_LOCAL_WEIGHT`, `STS_DISTRIBUTOR_PROBE_BYTES` | — | distribution.go:31-40 | **REJECTED before bind (CONFIG_INVALID)** — V8 ingress-relay removed (zero-relay F01) |
| `STS_DATAPLANE_MODE` | "" | distribution.go:41-51 | "" = local single-host; `anycast-ecmp` accepted; `ingress-relay` REJECTED |
| `SPEEDTESTSERVER_EDGE_URL` | "" | distribution.go:52-54 | **REJECTED** — cross-endpoint handoff removed |
| `STS_PONG_STEER_CAPACITY_MBPS` | — | distribution.go:67-72; main.go:639-642 | **CONFIG_INVALID for ANY value** — PONG steering banned (AUD-35) |
| `STS_SERVING_GATE` | unset (off) | main.go:619-628; mux.go:112-123 | `1` ⇒ refuse all measurement traffic until an applied, unexpired route lease exists (fail-closed) |
| `STS_DISTRIBUTION_GUARD` | unset (off) | main.go:699; distributionguard.go:81-99 | `1` ⇒ F04 concentrated-session kill loop |
| `STS_DISTRIBUTION_GUARD_MIN_BYTES` | 0 ⇒ 32 MiB | main.go:724; distributionguard.go:56-60, 143-147 | Per-direction local-byte threshold for guard eligibility |
| `STS_ROUTE_ENABLED` / `STS_ROUTE_VIP` | off / required | routeplane.go:132-152; main.go:327-338 | Enable the controller route scheduler; VIP validated once (global-unicast IPv4, prefix 8..32 — routeplan.go:190-203) |
| `STS_ROUTE_IFACE` | `lo` | routeplane.go:140-142; routescheduler.go:75-77 | Announcement interface (validated: routeplan.go:207-220) |
| `STS_ROUTE_TTL_SEC` | 240 (`routeplan.FreshLeaseTTL`) | routeplane.go:144-151 (valid 60..86400); routescheduler.go:69-71 | Lease lifetime; refresh at TTL/2 |
| `STS_ROUTE_ANNOUNCER` | "" (off) | main.go:955-958; routeagent.go:390-423 | Fabric-side announcement endpoint (signed lease metadata only) |
| `STS_ROUTE_DIRECT` | off | routeplane.go:46-56 | LAB-only direct netlink applier (requires uid 0) |
| `STS_EXECUTOR_SOCKET` | role default | main.go:938; routeplane.go:57-60 | Root executor socket; production route applier path |
| `STS_HEARTBEAT_INTERVAL` | 30 s | main.go:1022; agent.go:296-298 | Heartbeat cadence (capacity EWMA fold + lease refresh cadence) |
| `STS_ENROLL_INTERVAL` / `STS_GOSSIP_INTERVAL` | 30 s / 60 s | main.go:1020-1021 | Control-plane cadences |
| `STS_FIRST_BYTE_SECONDS` | 30 | main.go:662; server.go:248-250 | Accept→first-byte deadline (anti-slowloris) |
| `STS_NETGAUGE_DIAG` | on | main.go:693 | `0` disables per-connection UPLOAD_STATS terminal diagnostics |
| `STS_GOSSIP_RATE_PER_MIN` / `STS_GOSSIP_RATE_BURST` | 600 / 300 (0 = off) | node_mux.go:87-112 | Per-IP token bucket on unauthenticated gossip/peerloss |
| `STS_BIND_HOST` | "" (all ifaces) | main.go:191; server.go:89-91 | Single-address bind |
| `STS_ALLOW_PRIVATE_ENDPOINTS` / `STS_EXTRA_ENDPOINT_PORTS` | off / — | main.go:828-848; api.go:296 | Node endpoint admission policy (strict in production) |
| `STS_MASTER_API`, `STS_ADVERTISE_ENDPOINT`, `STS_TRUST_PUB`, `STS_TLS_SKIP_VERIFY`, `STS_GUEST_URLS`, `STS_GUEST_BOOTSTRAP`, `STS_CONTROL_TOKEN`, `STS_ROLE`, `NodeActive`, `STS_STATE_DIR`, `STS_MANIFEST_URL` | see templates | templates/env.node, templates/env.controller | Control-plane identity/trust/locator (not capacity inputs) |

**Not operator-tunable**: `MaxConnections` (4096, `server.go:229-231`), `PerIPSessionCap` (64, `server.go:232-234`), `MaxLineBytes` (1 MiB), `MaxDownload/UploadBytes` (0x7fffffff), `MaxConnectionSeconds` (3600) — defaults only; `native.Config` fields are not env/props-wired in `main.go`. Scheduler-internal constants: `alpha=0.3`, `noiseFloor=0.05` Mbps (`distribution.go:113,123`), 10 Mbps/weight step and 4:1 cap (`routeplan.go:62,244`), `LeaseSkewSec=300` (`routeplan.go:43`), sweep 30/90/300 s (`api.go:376-380`), guard 1 s tick / 3 ticks / 10 s rekill (`distributionguard.go:51-64`).

---

## Part 3 — Route scheduler flow (who queries, what decision, what action, where state lives)

1. **Producers of capacity data (each node + controller-as-node):** native plane atomics (`netgauge.go:948`) → `capacityTracker.rates()` EWMA (`distribution.go:94-131`) → either the agent heartbeat (`agent.go:929-958`, POST `/swarm/v1/heartbeat`, signed, capacity in the Binder) or, on the controller host, a 30 s ticker calling `ctrl.UpdateSelfCapacity` (`main.go:768-786`; `selfcapacity.go:42-67`).
2. **Who queries:** nobody polls capacity — the controller *receives* it inside each node's heartbeat (`handleHeartbeat` `api.go:840-933`), verifies signature/sequence (`api.go:887-900`), and persists it into the Member record (`members.json`, `api.go:937, 1606+`).
3. **The decision (VPS-0 Controller, inside the heartbeat critical section):** `scheduleRouteLocked` (`routescheduler.go:97-220`, called `api.go:1005`) evaluates ONE member per heartbeat: eligibility = `Health=="healthy" && Reachable && workerCapable(role)` (`routescheduler.go:113`); weight = `NormalizeWeight(min(capDL,capUL))` → 1..4 (`routescheduler.go:116`; `routeplan.go:236-252`); issue/refresh when absent/withdrawn, <TTL/2 remaining, or weight moved ≥2 steps (`routescheduler.go:117-127`); withdraw when eligibility is lost (`routescheduler.go:191-219`).
4. **The action:** a signed ed25519 `RouteLease` (VIP, prefix, iface, weight, rev, nonce, per-direction evidence `WeightDL/UL`) queued as the node's ONE pending maintenance directive (`queueDirectiveLocked`, `routescheduler.go:243-262`; durable `ops.json` before reply), delivered in the next heartbeat response (`api.go:961-999`, F28 pending-until-acked), applied by the node's route state machine (verify → persist `route_lease.json` → executor `routelink` `ip addr add` → fabric announcer POST; `routeagent.go:76-142`), acked via `AppliedOp` in the next signed heartbeat (`agent.go:939-949`).
5. **Where state lives:** Controller (VPS-0): `routes.json` (per-node rev/weight/expiry, `routescheduler.go:49-56, 277-323`), `ops.json` (pending directives), `members.json` (capacity/health/LastSeen). Node: `route_lease.json` (durable-before-ack, `routeagent.go:160-176`) + kernel `lo` VIP. Fabric (external): the ECMP nexthop set and weights — **the actual flow placement is outside the Swarm**.
6. **Data plane:** the official client connects DIRECTLY to the VIP (or a node's own endpoint when the scheduler is off); the fabric hashes each flow; each node terminates its own connections; the Controller is never a data-plane dependency (`routescheduler.go:18-21`: "an outage leaves existing leases serving until they fail closed at the node").
7. **Aux flows:** honest selfHealth (`agent.go:417-431`), functional reachability probe (`api.go:1014-1016`), health sweeper (`api.go:1494-1556`), P2P per-UUID census (`lossmeta.go:534-586`), F04 guard loop (`distributionguard.go:81-99`).

---

## Part 4 — Gap table vs the "valid capacity model" list

Reference: `docs/architecture/ARCHITECTURE_CONSTITUTION.md:685-702` (§7.6, mirrored in `docs/Master-Requirements:198-205`) — per-node physical throughput, measured usable capacity, available headroom, DL vs UL, CPU/resource pressure, NIC utilization, active connections/sessions, RTT/reachability, node health/drain, plus the workstream's added items (queue pressure, reservations, admission limits, fairness, hysteresis, lease expiry, node health, failure isolation).

| Model item | Status | Evidence (file:line) |
|---|---|---|
| Per-node physical (line-rate) throughput | **ABSENT** | No probe of NIC/line rate anywhere; probe knob rejected (`distribution.go:31-40`); no `/proc/net`/netlink stats consumers (grep-verified) |
| Measured usable capacity | **PARTIAL** | EWMA of actually-served bytes (`distribution.go:94-131`; `netgauge.go:948-953`) — measures past utilization, not usable capability; used as capacity proxy (`routescheduler.go:116`) |
| Available headroom (capacity − load) | **ABSENT** | No subtraction anywhere; scheduler input is raw EWMA (`routescheduler.go:113-116`); requirement at `ARCHITECTURE_CONSTITUTION.md:693` unimplemented |
| DL vs UL utilization tracked separately | **IMPLEMENTED** (telemetry) / **PARTIAL** (scheduling) | Separate counters+fields (`netgauge.go:948`, `swarm.go:47-48`, `api.go:111-112`); signed per-direction lease evidence (`routeplan.go:84-85`, `routescheduler.go:150-151`); but one weight via `min()` (`routeplan.go:237-240`) |
| CPU / resource pressure | **ABSENT** | No CPU/loadavg/mem sampling in `internal/` (grep-verified); Constitution §7.6:692 requires "current CPU/resource pressure" |
| NIC saturation | **ABSENT** | No NIC counters consumed; only process-level byte atomics (`netgauge.go:948-953`) |
| Queue pressure | **ABSENT** | No queue-depth/backlog metric; only connection-count caps (`mux.go:140-143`) |
| Active sessions (per node) | **PARTIAL** | Node-local registries exist (`server.go:20-23`, `udploss.go:20-25`, `uploadsessions.go:28-33`); no session COUNT in the heartbeat or Member (`swarm.go:32-55`); scheduler never sees it (`routescheduler.go:113-116`) |
| Reservations | **ABSENT** | No reservation state of any kind; weights are advisory hints (`routeplan.go:54-61`); all flows can still land on one node (`distributionguard.go:7-10`) |
| Network loss / RTT | **PARTIAL** | Per-UUID loss accounting + cross-worker metadata (`server.go:203-214`, `lossmeta.go:3-14`); no RTT measurement; reachability is binary functional probe (`api.go:1033-1058`) |
| Admission limits | **PARTIAL** | Node-local hard caps only: MaxConnections 4096 (`mux.go:140-143`), ipTracking 500/20000 (`ipstats.go:94-104`), session cap 64 (`udploss.go:20-25`), opt-in serving gate (`main.go:619-628`), drain RST (`server.go:172-176`); NOT capacity-aware, no fleet coordination, no deferral queue |
| Fairness | **ABSENT** | Only the 4:1 weight bound, explicitly "never claiming byte-level fairness" (`routeplan.go:60-62`); no client/node fairness mechanism |
| Hysteresis | **PARTIAL** | Health two-threshold 90 s/300 s (`api.go:376-380`); ≥2-step weight refresh guard (`routescheduler.go:124-126`); guard debounce 3 ticks/10 s (`distributionguard.go:52-64`); capacity in/out thresholds existed only in removed V33 steering (`Master-Requirements:212-213`, stale) |
| Lease expiry | **IMPLEMENTED** | TTL 240 s + skew 300 s (`routeplan.go:281-296, 43`); 15 s fail-closed node loop with visible stuck-withdrawal (`routeagent.go:323-388`); restart re-verify + orphan sweep (`routeagent.go:178-267`) |
| Node health | **IMPLEMENTED** | Honest selfHealth incl. real native readiness (`agent.go:410-431`); functional reachability probe (`api.go:1033-1058`); sweeper (`api.go:1494-1556`); eligibility gating (`routescheduler.go:113`) |
| Failure isolation | **PARTIAL** | Withdraw/announce stops NEW flows at the fabric; drain closes the port (RST) for client failover (`server.go:172-176`); but NO migration/re-placement of in-flight sessions; guard fails open on incomplete census (`distributionguard.go:32-35`) |

**Cross-cutting observation (VERIFIED):** because the weight input is *served-bytes* EWMA, the current weighting rewards the busiest node and floors idle healthy nodes at weight 1 (`routeplan.go:230-233` with `distribution.go:123-129` noise floor) — the inverse of load-balancing. It is documented as a capacity *preference*, but under saturation it increases the busy node's flow share. Combined with per-flow (not per-byte) hashing (`routeplan.go:54-61`), it cannot prevent overbooking — matching the V52 finding that capacity tracking and route scheduling do not independently solve multi-node payload distribution.
