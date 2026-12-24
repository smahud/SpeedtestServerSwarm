# Official-Client Dial-Path X1 Deep-Dive and the Server-Emission Closure (V40)

**Status:** RESEARCH REGISTER (session V40, 2026-12-25; operator mandate
2026-12-25: continue the client↔OoklaServer-binary reverse engineering; ensure
the production-beta target is reachable by every lawful means; hold every
binding constraint). Additive below the V38/V39 registers
([official-client-1.3.0-delta-and-distribution-methods.md](official-client-1.3.0-delta-and-distribution-methods.md)
· [official-client-crossplatform-and-dialpath-research.md](official-client-crossplatform-and-dialpath-research.md));
re-opens NOTHING by itself; every closed verdict stands.
**Pins (re-verified fresh this session):** CLI `1.2.0.84`
(`31f1124c…`), CLI `1.3.0.102` (`84645c4e…`), OoklaServer `2.11.5.2`
(`f19e5ed240dc185b…d92f027a`, full digest recorded in the evidence bundle).
**Discipline held:** zero official-client launches (AUD-36/44 — ratification
still pending), zero executions of downloaded client binaries (strings/objdump/
readelf/relocation analysis only), reference daemon executed ONLY in the
isolated lab as the established CI-wired differential driver, zero
host/DNS/Cloudflare/registration/fleet/UAEG mutation, no evaluator/threshold/
locked-document change, no RC.
**Evidence:** [report/evidence/v40-dialpath-emission/](../../report/evidence/v40-dialpath-emission/)
(static-x1, emission-closure, passive-probes, environment-capability,
emission-catalog.json, live-config capture, lab-daemon log, SHA256SUMS,
lab-tools). Companion operations document:
[docs/operations/production-beta-achievability-map.md](../operations/production-beta-achievability-map.md).

## 1. X-series static deepening (X1/X2 anchors) — STATIC-OBSERVED

1. **Connection-strategy runtime classes recovered** (RTTI + vtable walk over
   R_X86_64_RELATIVE relocations): `Ookla::ConnectionStrategy` (base),
   `Ookla::RoundRobinConnectionStrategy`, `Ookla::SameServerConnectionStrategy`,
   `Ookla::DnsQueryRecorder`.
   **`SameServerConnectionStrategy` vtable+2 (0xa3bbe) unconditionally throws**
   `"SameServerConnectionStrategy may only be used to reconnect"` — the class
   is a reconnect-scoped pin that must be GIVEN its server (vtable+3 is a
   0xF0-byte server-record setter). Config validation rejects `same-server`
   outside scope 2 (reconnect) with
   `"Connection strategy 'same-server' is only valid for the reconnect scope"`;
   the scope model (initial/scaled/reconnect) is confirmed at code level, and
   the live config activates the DYNAMIC SCALING machinery
   (`suite.global.dynamic.download.isScalingEnabled=true`, `maxConnections=32`)
   while the multi-server strategy keys remain absent.
2. **Dial-layer retry semantics (1.3.0.102)**: the per-connect budget of 6
   (counter `this+0x9`, `cmp $0x5` at 0x1089a3, exhaustion → status 7) is
   consumed by status **0x51 = "resolution/attempt pending"**, produced by the
   per-family attempt cache walk (0x104629: entries at `ctx+0x138[family]`,
   status int `+0x10`, result ptr `+0`, status 0 + NULL result → 0x51). The
   errno classifier (0x107de4) accepts only {9, 32, 40, 52} as retryable and
   the connect wrapper (0x95c1e) treats errno 0 / EINPROGRESS as
   async-continue — **ECONNREFUSED is NOT retried at the dial layer**: a
   refused connect fails the dial fast and the decision passes to the caller.
   Happy-Eyeballs remains family-scoped (per-family slots `ctx+0x108/0x120`
   with `+0x10/+0x20` fallbacks; raced candidates added only while
   remaining-count gates hold).
3. **Resolver pin-first is STRUCTURAL in 1.3.0 (NEW)**: the resolver walk
   (0x96316, containing the `DnsQueryRecorder` "Resolved address %d: %s"
   logging) is bounded by an address-consideration limit that **defaults to 1**
   (`movl $0x1`, 0x9634e; overridable only via `ctx+0x98` when flag `ctx+0x9d`
   is set). The full resolved list is recorded, but only the first N (default
   1) addresses feed the dial machinery. This upgrades the X3 static prior
   ("pin-first likely preserved") to a resolver-level structural fact and
   sharpens X1: 1.2.0's wire-proven refuse-failover must operate ABOVE this
   limit (cache-status poisoning / next-entry advance), which is exactly what
   the runtime run must observe.
4. **X1/X2 honest verdict: RUNTIME-DECISIVE, both outcomes still statically
   possible.** Either a mid-session refusal poisons the per-family cache entry
   (subsequent dials advance to the next A record — the zero-relay per-dial
   steering primitive), or each new dial re-attempts the refused address,
   burns its 0x51 budget, and surfaces to the stage layer (abort class).
   New client-side observables for the post-ratification run:
   `cf_setup_connect`, `retrying connect, %d. time`,
   `Resolved address %d: %s`, `Connect failed`, `HAPPY_EYEBALLS timeout due,
   re-evaluate`.

## 2. Server-emission closure (the client↔binary interaction surface) — STATIC + LAB-WIRE

1. **Wire catalog (51 cases, byte-exact, fresh)** against the pinned reference
   daemon in the isolated lab (banner `2.11.5.2 build 2026-06-04.1737.7d0993d`
   verified live; digest verified before start; clean stop): HELLO (constant,
   UUID-invariant), YOURIP (client-derived), CAPABILITIES (constant
   `SERVER_HOST_AUTH UPLOAD_STATS`, args-invariant), SERVERID (per-instance
   constant UUID), UPTIME (counter), PONG (server epoch-ms), upload OK
   (byte-count + epoch-ms), PLOSS (counters), UDP RECV (client echo +
   counters), DOWNLOAD payload (printable pool, 97 distinct bytes), ERROR,
   three-strikes closure, pre-session GETIP mute gates, `HI <uuid> <extra>`
   silent close (JWT parse), QUIT close, HTTP `/hi` banner. Fresh re-verifications
   include the **UDP UUID binding** (an unannounced UUID's loaded-latency
   datagram is silently dropped — the mock's [D] permissiveness deviation
   re-proven against the daemon).
2. **Address-bearing scan over every captured response: ZERO hits** on the
   measurement channels (only brand text in the static HTML root page). No
   server emission carries a dialable address under any client-input variation
   reachable without the official client.
3. **Static server-side enumeration**: the complete `OoklaServer.*` property
   key set contains NO key that injects content into NetGauge measurement
   responses (`apiUrl`/`resultEndpointUrl`/`hostApiUrl` are the daemon's own
   outbound platform endpoints); the CAPABILITIES list is a fixed two-entry
   pointer table (`SERVER_HOST_AUTH`, `UPLOAD_STATS`) with no config feed; the
   HELLO banner is the configurable `netgaugeVersionString` compatibility
   string — the only server-tunable measurement-channel text, used by clients
   for handshake validation only.
4. **Client-side consumer closure (both pinned versions)**: 1.3.0.102 has NO
   `SERVER_HOST_AUTH` string at all and uses CAPABILITIES/UPLOAD_STATS
   send-side only; 1.2.0.84 carries the capability tokens ONLY inside an
   unreferenced pointer table (zero code xrefs, zero relocations) — neither
   client parses or acts on the server's capability flags. **The RE-6
   referral-surface closure is therefore complete from BOTH sides** with
   fresh primary evidence; no closed register is reopened (reopen conditions
   remain live-config/version-bound and were re-probed UNMET this session,
   now through CLI 1.7.0).

## 3. Acceptance impact

UNCHANGED: G1/G3/ALL_VPS/G5/G6 NOT_VERIFIED, G2/G4 FAIL, ADAPTIVE NOT_RUN →
ALL_TARGETS_PASSED = NO, BETA_READY = NO, VPSxxx LOCKED. No PASS_LAB/PASS_REAL
claim is made about official-client behavior; the static findings are
predictions/priors that the X-series runtime runs (post-ratification) remain
free to confirm or refute.

## 4. Non-claims

- No per-session §0.7 claim; X1 remains an OPEN question with sharpened
  anchors — not a proven steering primitive.
- The wire catalog is LAB-WIRE class from an internal probe client; it is NOT
  official-client evidence and does not substitute for the AUD-44-gated runs.
- macOS/win64 were not re-disassembled this session (V39 F-2/F-3 stand); the
  resolver-limit-1 finding is Linux 1.3.0.102-specific until cross-checked.
- The achievability map changes no gate or threshold; its P4/P5 decision points
  are presented FOR the operator, never taken by the agent.
