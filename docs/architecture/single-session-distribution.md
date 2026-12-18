> **[STATUS UPDATE 2026-12-19 — SAED CLOSED]** The referral question has been answered
> with replicated evidence against the current stock client (LIVE official config):
> no protocol referral surface (RE-6), the client's native multi-server engine is
> config-gated and upload stays pinned even when forced (RE-1..RE-4, E6h/E6i), and the
> client resolves once and **pins the FIRST A record for the whole session** (multi-A
> experiments S1–S4). Verdict per V31 §3.B: **TECHNICAL NO-GO UNDER CURRENT
> CONSTRAINTS** for per-session multi-node distribution with the unmodified official
> client. The server-side target is restated in the
> [client-behavior specification](../research/official-client-behavior-specification.md)
> and the [operator addendum 2026-12-19](../context/OPERATOR_DECISION_ADDENDUM_2026-12-19_CLIENT_BEHAVIOR_FOUNDATION.md).

> **[STATUS UPDATE 2026-12-18 — V30 §2]** Under the network-entropy operator decision
> ([addendum](../context/OPERATOR_DECISION_ADDENDUM_2026-12-18_NETWORK_ENTROPY.md)) the
> provider-fabric route to single-session distribution is OUT OF SCOPE as a production
> path; the open question is now whether the unmodified client can be pointed at
> additional worker endpoints by the server itself
> ([referral feasibility](../research/official-client-endpoint-referral-feasibility.md)).

> STATUS UPDATE 2026-12-16 (V25): the V8 ingress-relay implementation
> described here is REMOVED from the product (zero-relay mandate, F01; see
> report/2026-12-16-v25-execution.md). This document is retained as
> historical research evidence; no executable relay path exists in the
> current codebase.

# Single-session multi-node distribution (V8)

Owner decision: 2026-12-07 (Master Prompt V8). This document is the
canonical architecture and operator runbook for the V8 capability:
**one unmodified official Speedtest client session served by multiple
physical Swarm nodes.**

**Status (V9 update, 2026-12-07):** the runbook Phases below were
EXECUTED and recorded — capability label `PASS_REAL` (official Ookla CLI
1.2.0.84, non-publishing, hosts-override; 5 distributed sessions EXIT=0;
per-node attribution on both nodes; evidence transcribed in
report/2026-12-07-v9-execution.md; the executing fix commit is `2dc9d05`).
**V8 is an INTERMEDIATE milestone, not the final architecture
(CONTRACT §0.7):** the ingress-relay topology transports every remote
backend connection THROUGH the ingress node, so aggregate throughput is
bounded by the ingress port capacity. The FINAL target (actual DL/UL
payload on multiple physical nodes without a single-node payload-transit
bottleneck) is tracked by
[distributed-data-plane-research.md](distributed-data-plane-research.md).

## 1. Verified official-client behavior (the foundation)

The parent-repo diversion lab (smahud/SpeedtestServer
`validation/diversion-lab/`, official Ookla CLI 1.2.0.84, unmodified,
non-publishing, 3/3 reproductions) established:

1. The client pins ONE endpoint (host:port) for the whole session and
   never re-resolves. DNS round-robin therefore cannot split one session.
2. Every measurement connection is independent: each performs its own
   `HI` handshake; an encrypted-binary hello answered with `ERROR` makes
   the client fall back to plaintext ON THAT CONNECTION.
3. The loss channel — TCP `INITPLOSS`/`PLOSS` connections AND UDP `LOSS`
   datagrams — MUST terminate on one backend; splitting it corrupts the
   reported packet loss (lab findings F8a/F8b).
4. A session's connections can be served by different backends behind the
   pinned endpoint while the client still computes a legitimate aggregate
   result (lab-verified at the connection level, 3/3, EXIT=0).

The earlier feasibility verdict ("single-session aggregation UNSUPPORTED")
remains true for DNS round-robin and for cross-endpoint schemes; V8 works
WITHIN the pinned endpoint, which the lab proved viable. See
[feasibility.md](feasibility.md) for the reconciled verdict.

## 2. Architecture

The distribution engine (`internal/native/distributor.go`) is an opt-in
ingress layer inside the existing per-port multiplexer. With no backends
configured the distributor is nil and the daemon is byte-identical to the
classic single-node path.

```
official client ──(pins ONE endpoint)──▶ INGRESS daemon :8080
   ├── CONTROL  hello/probes/ping/GETIP/INITPLOSS/PLOSS/binary ──▶ LOCAL engine
   ├── MEASURE  DOWNLOAD/UPLOAD ──▶ weighted round-robin over healthy backends
   │       ├── local engine (weight STS_DISTRIBUTOR_LOCAL_WEIGHT, default 1)
   │       └── remote native backends (static list + swarm-derived)
   └── UDP LOSS ──▶ LOCAL engine (in-process responder)
   HTTP / WS / TLS demultiplexing: unchanged, always local
```

Classification is per-connection: the ingress buffers whole command lines
(bounded: 16 lines / 16 KiB / 750 ms total, 15 ms grace once a complete
non-measurement line was seen) until a routing-relevant command appears,
then replays every consumed byte byte-exactly to the chosen target.
Anything not clearly measurement classifies CONTROL and is served by the
local engine — probes, pings and trickling writers never pay more than
the short grace. A measurement command arriving after the grace is still
served CORRECTLY by the local engine (degraded distribution, never a
broken session).

Backend selection is weighted round-robin over the healthy set; the LOCAL
engine is always the terminal fallback (a dead backend is excluded live
on dial failure and re-included by the next successful probe). Backends
are probed on a fixed cadence (TCP dial + `HI`→`HELLO` + optional bounded
`DOWNLOAD` whose timing yields a REAL measured Mbps per backend).

Backends may be:
- **Static** — `STS_DISTRIBUTOR_BACKENDS=[name@]host:port[:weight]`
  (at most 8; weight default 1). Any Ookla-compatible server works,
  including the untouched production parent-repo daemon on VPS-1.
- **Swarm-derived** (`STS_DISTRIBUTOR_FROM_SWARM=1`) — healthy,
  controller-reachable native members from the VERIFIED controller-signed
  membership snapshot, capacity-weighted from their REPORTED measured DL
  capacity, appearing and disappearing automatically with membership.

The ingress must run the native plane (`STS_ROLE=node`, or controller
with `NodeActive=1`); configuring distribution on a controller-only
daemon is CONFIG_INVALID (exit 78), fail closed.

## 3. Capacity reporting (V8 §7)

Nodes report REAL measured serving throughput in their signed heartbeats:
`AgentConfig.NativeStats` samples an EWMA over the native plane's
cumulative byte counters (including distributor-relayed traffic) and
populates the signature-covered `capacity_dl`/`capacity_ul` fields the
controller already persists into member records. The controller+node
ingress refreshes its own member capacity on a 30 s ticker
(`UpdateSelfCapacity`). These values feed swarm-derived backend weights
(100 Mbps ≈ +1 share, bounded 1..20). Nothing is fabricated: an idle node
reports ~0.

## 4. Honest limits

- **Ingress-egress bound.** Aggregate session throughput is bounded by
  the INGRESS node's port capacity: relayed backend traffic transits the
  ingress. Distribution adds serving capacity up to that bound and splits
  per-connection load across nodes; it cannot exceed a single endpoint's
  egress. This is physics of the pinned-endpoint client behavior, not an
  implementation deficiency. **Under CONTRACT §0.7 (V9, 2026-12-07) this
  bound makes V8 INTERMEDIATE only:** a final architecture must remove the
  single-node payload-transit bottleneck (see
  distributed-data-plane-research.md). Measured live on VPS-0: DL
  486 -> 151 Mbps (ingress egress is the smaller pipe) while UL
  156 -> 226 Mbps.
- **Per-IP admission at backends.** A busy ingress multiplexes many
  clients into one source IP at each backend; raise
  `OoklaServer.ipTracking.maxConnPerIp` on backends if you serve many
  concurrent sessions through one ingress.
- **Measurement semantics preserved.** The client computes its own
  aggregate; the swarm never inflates, rewrites or synthesizes results.

## 5. Operator runbook (live proof procedure)

Goal: one official CLI session with real measurement traffic observed on
at least two physical nodes. Prerequisites: UAEG access to VPS-0
(controller) and read-only observation access to VPS-1; the official CLI
binary (sha256-verified) on the test client.

1. **Baseline (Phase A).** From the test client, run ≥5 official CLI
   sessions against VPS-1 only (hosts-override of a chosen server ID to
   `45.126.249.250`, non-publishing per the parent runbook:
   `results.speedtest.net` mocked to loopback). Record DL/UL/ping/loss
   per run plus VPS-1 CPU/network counters via UAEG.
2. **Prepare the ingress (Phase B).** On VPS-0, add to
   `/opt/speedtestserver/.env`:
   `NodeActive=1`,
   `STS_DISTRIBUTOR_BACKENDS=45.126.249.250:8080` (VPS-1 as static
   backend — the production F-Node is NOT modified; it only receives
   ordinary NetGauge connections from the ingress),
   optionally `SPEEDTESTSERVER_METRICS=/var/lib/speedtestserver/metrics.jsonl`.
   Record consent (`--accept-terms`), restart the service, verify
   `speedtestserver.service` active, `/swarm/v1/health` ok and the
   `distribution: enabled` log line. Back up `.env` first; rollback =
   restore `.env` and restart.
3. **Distributed run (Phase C).** Point the SAME test client's
   hosts-override at the VPS-0 public address instead of VPS-1. Run the
   official CLI once. During the run, capture on VPS-0 the metrics
   events (`dist_route`/`dist_close` with per-backend bytes) or
   `DistStats` via a short status probe; on VPS-1 capture connection
   counts and bytes from the ingress IP (ss / iptraf / journal).
   Acceptance: the single session shows DOWNLOAD/UPLOAD connections
   attributed to BOTH VPS-0 (local engine) and VPS-1 (remote backend),
   with byte-correct payloads (the client completes with EXIT=0 and a
   loss figure consistent with the local loss channel).
4. **Comparative runs (Phase D).** Alternate baseline (VPS-1 only) and
   distributed (VPS-0 ingress + VPS-1 backend) sessions from the same
   client and network, ≥5 each; report median DL/UL separately,
   variation, per-node contribution and the ingress-egress bound
   honestly (if VPS-0's port is the smaller of the two, the distributed
   total is capped by it — report that as a topology property).
5. **Record.** Append the evidence (run outputs, per-node counters,
   timestamps) to `report/` and flip the status labels in
   `report/REQUIREMENT_TRACEABILITY.md` from IMPLEMENTED_NOT_VALIDATED to
   PASS_REAL where earned.

## 6. Security posture

- Static backends are operator-configured only; swarm-derived backends
  come exclusively from controller-SIGNED snapshots and inherit the
  endpoint admission policy (public addresses, port 8080, SSRF guards).
- The distributor carries no credentials, signs nothing, and cannot
  issue policy; it relays measurement connections only.
- No client modification, no result manipulation, no interception of
  third-party endpoints. Official client behavior and semantics are
  preserved end to end (CONTRACT §0.1).

## 7. Relationship to the previous contract text

The V8 owner decision supersedes the CONTRACT §0.2 sentence that
prohibited per-session multi-VPS pooling and the §8 "not offered" claim;
the reconciliation is recorded in CONTRACT §0.6 (dated). The V9 owner
decision (§0.7) then extended the target: V8's within-pinned-endpoint
ingress-relay distribution is the INTERMEDIATE milestone; the FINAL
acceptance target requires actual DL/UL payload on multiple physical
nodes with no single-node payload-transit bottleneck. All other
invariants — official clients only, no result inflation, no relay through
Guest/peers as authority, controller-only policy — are unchanged. The
Cloudflare Guest remains discovery-only and carries no measurement
payload.

## 8. Runbook execution record (2026-12-07)

Phases A-D executed in the V8 session's follow-up run: Phase B prepared
the VPS-0 ingress (backup + rollback, NodeActive=1, VPS-1 static backend,
metrics JSONL); the first live run exposed the request/response HELLO
flaw, fixed by the protocol-aware gate (commit `2dc9d05` — which also
broke main's build until the V9 repair `b5c8a22`); Phase C/D produced the
PASS_REAL evidence recorded in report/2026-12-07-v9-execution.md. Raw run
artifacts live with the session deliverables; the durable in-repo record
is the transcription + commit trail.
