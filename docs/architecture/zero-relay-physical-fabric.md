# Zero-relay physical fabric — SpeedtestServerSwarm

> **[SUPERSEDED 2026-12-18 — OPERATOR DECISION V30 §2]** The provider-fabric path
> (BYOIP+BGP, cross-VPS anycast, provider pass-through L4, shared VIP) is **OUT OF SCOPE
> as a production solution** under the network-entropy mandate
> ([OPERATOR_DECISION_ADDENDUM_2026-12-18_NETWORK_ENTROPY.md](../context/OPERATOR_DECISION_ADDENDUM_2026-12-18_NETWORK_ENTROPY.md)).
> This document is retained as HISTORICAL evidence (V9/V15 labs proved per-flow ECMP
> distribution in LAB only). The forward path is node-controlled endpoint delegation —
> see [network-entropy-and-node-controlled-routing.md](network-entropy-and-node-controlled-routing.md)
> and [server-advertised-endpoint-delegation.md](server-advertised-endpoint-delegation.md).

**Status:** BLOCKED on operator-owned network assets — live-proven on the
current three-host fleet (V18 Phase A live audit, re-confirmed V19; nothing
in this document changes that verdict). This document is the CANONICAL
architecture reference for the CONTRACT §0.7 zero-relay final target: the
moment the operator authorizes the required network assets, this is the
build plan. No purchase, dependency or provider commitment is made here;
every paid option is an operator decision (CONTRACT §0.7: never adopted
silently).

Successors of the investigation trail (all still valid):
[distributed-data-plane-research.md](distributed-data-plane-research.md)
(candidate framework, C-1..C-6),
[report/2026-12-13-v18-production-fabric.md](../../report/2026-12-13-v18-production-fabric.md)
and
[report/2026-12-13-v19-production-fabric-feasibility.md](../../report/2026-12-13-v19-production-fabric-feasibility.md)
(live capability audit + decision package),
[official-client-zero-relay-reverse-engineering.md](../research/official-client-zero-relay-reverse-engineering.md)
(the verified client connection model this fabric must serve).

---

## 1. The exact requirement (non-negotiable)

ONE unmodified official Ookla client session (CLI 1.2.0.84 class) pins ONE
endpoint and opens ~34 parallel TCP connections plus the UDP loss channel
sharing one session UUID (verified: diversion lab 3/3; V16/V18 labs; the
2026-12-15 V23 external capture — 42 TCP flows, peak 34 concurrent, all to
one host:port). The FINAL topology must satisfy ALL of:

1. ≥2 physical nodes each contribute actual DOWNLOAD payload bytes;
2. ≥2 physical nodes each contribute actual UPLOAD payload bytes;
3. per-node bytes are measured independently on each node;
4. the client completes (EXIT=0) with loss-channel coherence preserved;
5. NO Swarm node forwards another node's measurement payload (no ingress
   transit, no tunnels through members, no user-space relay);
6. no result inflation, no hidden bottleneck (the V8 ingress-relay egress
   bound is the named INTERMEDIATE, never the final);
7. the provider's network fabric MAY steer/forward packets (an ISP router
   role) but may not terminate, proxy or re-originate the measurement
   connections on a Swarm compute node.

The only topology class that satisfies this is **Class A: one shared
endpoint address, per-flow steering by the FABRIC (not by a Swarm node),
direct termination on each worker, direct return**. Two variants exist:

- **Class A1 (own assets):** shared VIP (/32 of an operator-owned prefix)
  announced via BGP by the workers; the fabric's ECMP hashes each 5-tuple
  to exactly one worker; workers answer from the VIP directly
  (`rp_filter=0`, direct return).
- **Class A2 (provider-native packet steering):** a provider L4
  PASS-THROUGH load balancer (no connection termination, per-flow hash,
  client-IP preservation, TCP+UDP support) distributing flows to the
  workers; the return path is the provider fabric. Semantically identical
  to A1 with the provider owning the steering layer. A provider LB that
  TERMINATES or proxies TCP (most "application"/proxy LBs) is NOT Class A2
  — it is a relay and is rejected.

## 2. Packet path (target formation)

```
client ──(pins ONE endpoint: VIP host:port)──▶ provider fabric edge
   │  per-flow hash (5-tuple) by the FABRIC (ECMP or pass-through L4)
   ├─ flow#1 ──▶ worker-A :8080/:5060  (terminates TCP locally, serves DL/UL payload)
   ├─ flow#2 ──▶ worker-B :8080/:5060  (terminates its own flows)
   ├─ PLOSS/UDP-Loss flows ──▶ one worker each (cross-worker coherence: V17 UUID
   │                            correlation + signed metadata; V23 async aggregation)
   └─ control/HI flows ──▶ one worker each (per-connection handshakes are independent)
workers ──▶ client: DIRECT return through their own network path
Swarm control plane (Controller, signed route leases, heartbeats): metadata ONLY
```

Per-flow ECMP hashing is PROBABILISTIC: a session may legitimately land
one-sided (the v9-lab records EVERY attempt; concentration >70% is an
honest NOTE, never a failure — V19 A5 correction). The acceptance evidence
is the aggregate across recorded attempts, not a cherry-picked run.

## 3. Client-visible endpoint and identity

- One public address (VIP or provider LB address) + the registered hostname
  (A-record, DNS-only). The client resolves once and pins it.
- The registered Ookla entry (Server ID 75239 today) must be reviewed by
  the OPERATOR through Ookla's host portal when the endpoint moves:
  host IP change, geoIP city/country consistency (Ookla acceptance
  policy), 5060+8080 TCP+UDP reachability on the new address, HTTPS.
  This is an explicit external prerequisite — recorded, not assumed.
- Each worker terminates its own flows: per-IP admission
  (`ipTracking.maxConnPerIp`) sees the TRUE client IP under client-IP
  preservation; per-node attribution is exact (V17 UUID+port+bytes events).

## 4. Candidate decision matrix

| # | Candidate | Verdict | Why |
|---|---|---|---|
| A1 | Own /24 + ASN + BGP anycast/ECMP at ≥2 providers | VIABLE — the full target path; per-flow ECMP guaranteed when workers share ONE location; cross-location anycast is per-POP, not per-flow (ipspace.net "Local TCP Anycast Is Really Hard"; Vultr docs) | live-proven impossible on the current hosts (no ASN/prefix); ~US$130–300/mo envelope (V19 verified pricing) |
| A2 | Provider-native PASS-THROUGH L4 LB (AWS NLB, GCP regional passthrough NLB) | VIABLE — NEW candidate added in V23: per-flow hash, no termination, client-IP preservation, TCP+UDP listeners, instance targets in one region (multi-AZ) | provider fabric steers packets; no Swarm node transits payload; requires NEW cloud workers + LB address + Ookla review; cost ≈ 3 compute instances + LB (order of US$100–250/mo; verify at escalation) |
| B | NetActuate Shared Anycast IP | CONDITIONAL — must be verified per-flow to ≥2 of OUR VMs (if it is one-active-origin failover it does NOT satisfy the target) | US$100/mo per IP + compute (V19) |
| C | Current-provider NOC arrangement (Reload AS154197) | UNPROVEN — no documented BGP-for-VPS product; contact-only | recorded as possibility, not a plan |
| D | Stay INTERMEDIATE (V8 ingress-relay) | HONEST FALLBACK — live today, bounded by ingress egress; never the final, never presented as §0.7 | zero cost; the §0.6 label stays |

REJECTED as final (unchanged, V16/V18): DNS round-robin (client pins one
endpoint — verified), LVS-DR (UL transits the director), tunnels/overlays
through members (relay), Cloudflare proxy (relay + RTT manipulation),
one-origin anycast failover (no per-flow distribution), client
modification (forbidden), separate tests aggregated (forbidden).

Class A1 evidence trail: v9-lab (CI, netns ECMP + official CLI, ALL CHECKS
PASS, 2 workers, per-node attribution, no-transit NIC bound, rollback) and
v15-lab (CI, full zero-relay acceptance protocol incl. worker-kill,
controller-outage, loss coherence). These are PASS_LAB on the exact
production binaries; the physical pilot is the operator-gated remainder.

Class A2 research (V23, verified online 2026-12-15):
- AWS Network Load Balancer: pass-through L4; "Preserve client IP" makes
  targets see the client's real source address; with preservation enabled
  "traffic must flow directly from the Network Load Balancer to the
  target" in the same VPC (docs.aws.amazon.com — target groups / target
  group attributes); UDP and TCP_UDP listeners supported for instance
  targets (AWS re:post KB "Set up UDP with a Network Load Balancer";
  docs.aws.amazon.com listeners). Per-flow hash across targets incl.
  multiple AZs; flow pinning per connection (no mid-connection re-hash in
  steady state; documented AZ-failure behaviors must be tested).
- GCP regional external PASSTHROUGH Network Load Balancer: "distribute TCP
  and UDP traffic among backend VM instances in the same region"
  (docs.cloud.google.com — passthrough NLB overview, networklb-target-pools;
  backend services supersede legacy target pools — cloud.google.com blog).
  Passthrough means the backend sees the client IP; the LB datapath is
  Google's fabric (MAGLev-class), not a user-space proxy.

Class A2 acceptance caveat (honest): the LB fabric physically carries every
flow (this is the permitted provider-fabric role — identical in kind to an
ISP ECMP router), so acceptance must re-run the §7 no-transit evidence on
the WORKERS (NIC counters vs own served bytes) and the loss-coherence L1
harness; the provider's hash policy must be tested with the official CLI
(multiple sessions, every attempt recorded).

## 5. Node admission, eligibility and capacity weighting

Unchanged from the implemented, lab-proven control machinery (V15/V17/V18):

- Workers join through the one-invocation installer + automatic enrollment
  into the single NetworkID; there is no manual backend list.
- Serving-eligibility ladder: member → online → reachable →
  network-attached → fabric-attached → serving-eligible → serving →
  draining/degraded/offline. Eligibility is derived from VERIFIED signed
  state, never configured by hand.
- Route leases: controller-signed Ed25519 envelopes (NetworkID+NodeID+TTL+
  nonce, per-direction capacity weights) with the anti-monopoly 4:1
  flow-share clamp (`internal/routeplan`, MaxWeight 256 is the iproute2
  range bound, not a share) — verified V23: clamp comments, lease semantics
  and tests reconcile; no 256:1 behavior exists.
- Capacity weights are per-direction and evidence-based (measured
  capability in signed heartbeats, honest floor); a node that cannot
  directly serve the client is never leased as a fake backend.
- Fail-closed: `STS_ROUTE_ENABLED` stays OFF until a real fabric exists
  and passes the acceptance protocol; a worker applies the VIP only while
  its lease verifies; withdrawal is automatic on expiry/revocation.

## 6. Loss-channel and session coherence under per-flow steering

Per-flow steering can land the TCP PLOSS connections and the UDP LOSS
datagrams on workers different from the data flows (the F8a/F8b class).
The Swarm-side closure (implemented, CI-proven; V23 §3.3 hardening landed):

- per-connection `HI <uuid>` exact correlation (INITPLOSS session gate —
  live-verified V22);
- cross-worker loss/upload metadata over signed heartbeats +
  node-key-signed `/swarm/v1/loss` aggregation;
- V23: the PLOSS/UPLOAD_STATS hot paths now NEVER block on controller I/O
  (asynchronous single-flight refresh, stale-serve window, failure
  backoff — `internal/swarm/lossmeta.go` + regression tests) — a
  controller outage can no longer stall a distributed session's stats
  handlers;
- the L1 per-flow-affinity + loss-coherence harness remains a hard gate at
  every acceptance run.

## 7. Failure model and recovery

- Worker loss: route/lease withdrawal (A1: BGP withdraw when the VIP
  detaches; A2: LB health-check eviction) — flows on the dead worker die
  (authentic client behavior; the v15-lab M1 records the honest
  client-abort class), survivors continue; NO surviving node becomes a
  relay. Recovery re-announces automatically (re-verify/re-apply/re-announce).
- Controller outage: leases persist to expiry; the measurement plane never
  depends on the controller (V23 removes the last synchronous coupling);
  renewal resumes on recovery.
- Fabric instability (ECMP rehash): deterministic, idempotent programming
  (V17 fix); established flows must not rehash under stable nexthop sets —
  retested at acceptance with the official CLI.
- Rollback: remove steering (A1: drop the VIP/lease; A2: detach the LB
  target set) → byte-identical single-node classic path; the V8
  ingress-relay remains the separately-rollbackable INTERMEDIATE.

## 8. Operator decision package (awaiting explicit authorization)

Recommended minimum formations, either of which satisfies §0.7:

1. **Option A1 (own assets, recommended for control):** lease a /24 +
   public ASN; 2–3 fabric workers at ONE provider location (guaranteed
   per-flow ECMP between instances; Vultr BGP is free with instance —
   docs.vultr.com, verified V19) + optionally one second-provider worker
   for AS redundancy (anycast redundancy only — cross-location per-flow
   is NOT guaranteed); BIRD export filter = announce the /32 only while
   the VIP is applied; A-record cutover; Ookla host review. ~US$130–300/mo.
2. **Option A2 (provider-native, fastest to stand up):** 2–3 cloud
   instances in ONE region (GCP asia-southeast2 Jakarta or AWS
   ap-southeast-3 Jakarta exist for Indonesia latency) behind a regional
   external passthrough NLB / NLB with TCP+UDP listeners on 5060+8080,
   client-IP preservation ON, cross-zone enabled; static LB address pinned
   in DNS; workers run the standard one-invocation installer. Verify:
   per-flow distribution with the official CLI, loss coherence, per-node
   NIC vs own-bytes no-transit evidence; then the Ookla host review.
   Order of US$100–250/mo (verify at escalation).
3. **Option B:** NetActuate shared anycast — only after a verified
   per-flow proof (may be one-origin failover — disqualifying).
4. **Option C:** NOC arrangement with the current provider — possible, not
   documented as a product.
5. **Option D:** remain INTERMEDIATE — all non-fabric gates keep
   progressing; the §0.7 verdict stays honestly NO-GO.

External prerequisites either way: Ookla registered-host review (IP/geo/ports/HTTPS
— operator portal action, geoIP must match the registered city), and the
existing VPS-0/VPS-1/VPS-2 may continue as CONTROL-plane members (Controller,
discovery, capacity) while payload-serving fabric workers must sit behind
the steering fabric — nodes outside the fabric cannot serve the pinned
endpoint and are never listed as fake backends.

## 9. Reproducible acceptance (what "PASS_REAL" requires here)

The §0.7 acceptance protocol, per contract and the CI-proven lab harnesses
(tests/v9, tests/v15):

1. A0 baseline single-node official-CLI session (EXIT=0, non-publishing or
   genuine-endpoint per §0.1).
2. D1: ONE official session through the fabric, ≥2 workers each direction,
   every attempt recorded including one-sided ones.
3. Per-node: metrics JSONL + independent NIC counters + socket ownership;
   client totals equal per-node sums (attribution ~100%).
4. No-transit: every node's NIC bytes bounded by its OWN served share; on
   workers `ip_forward` off, no tunnels, no NAT chains; controller carries
   metadata only.
5. Loss coherence within the honest baseline band; L1 harness green.
6. Failure tests: worker kill, controller outage, route withdrawal,
   rollback to classic single-node.
7. Evidence archived under report/evidence/ with SHA256 manifests (raw
   artifacts; no huge PCAPs in Git).

**GO for production only when all of the above pass on the physical
fabric. Until then the §0.7 status is NO-GO — honestly recorded.**
