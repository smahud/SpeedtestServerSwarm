# Distributed data-plane research — V9 target (INVESTIGATION)

**Topology interpretation (7 Dec 2026):** VPS-0 is Controller + first native Swarm Node; VPS-1 is an external static reference/backend and is not assumed enrolled; VPS-2 has not been deployed/enrolled anywhere with this project and is the next intended node. The CI C-1 lab's node1/node2 are network namespaces on one runner, not these physical hosts. See [topology-and-deployment-state.md](topology-and-deployment-state.md).

Status: **INVESTIGATION — no candidate is validated as FINAL.** This is
the research framework for CONTRACT §0.7 (V9 owner decision, 2026-12-07):
distribute ONE pinned official-client session's real DL/UL payload across
physical nodes WITHOUT a single node carrying all remote payload transit.
Candidate C-1 now has a reproducible LAB (netns ECMP emulation + the
unmodified official client) running in CI — see the C-1 status note below;
it produces LAB-label evidence only and no architecture claim is made
until its acceptance runs pass and a real-VPS pilot is operator-authorized.
This document changes no authority model: the Master Controller, signed
discovery, membership and Guest boundaries of CONTRACT §0.1–§0.6 are
untouched.

## 1. The problem, precisely

Verified client behavior (parent-repo diversion lab, official Ookla CLI
1.2.0.84, 3/3 reproductions; preserved in
[feasibility.md](feasibility.md) and
[single-session-distribution.md](single-session-distribution.md)):

1. The client pins ONE endpoint (host:port) for the whole session and
   never re-resolves. DNS round-robin cannot split one session.
2. Every measurement connection is independent and performs its own
   handshake; connections may be served by different backends behind the
   pinned endpoint while the client still computes a legitimate result
   (connection-level distribution is legitimate — V8 proved it live).
3. The loss channel (TCP INITPLOSS/PLOSS + UDP LOSS datagrams) must
   terminate coherently; splitting it corrupts the reported packet loss
   (diversion-lab F8a/F8b).

V8 (current, live on VPS-0) distributes at the CONNECTION level but
RELAYS: the ingress terminates every client TCP connection and splices
client↔backend (`proxyMeasure` in internal/native/distributor.go), so
every remote byte transits the ingress NIC in BOTH directions. Measured
live (2026-12-07, commit `2dc9d05`): UL 156→226 Mbps (+45%) but DL
486→151 Mbps — the ingress egress to the client is the smaller pipe and
caps the aggregate. V8 is therefore INTERMEDIATE per CONTRACT §0.7.

The V9 target: the client's DL payload AND UL payload must be carried
by ≥2 physical nodes each, with no single node as the mandatory transit
for all remote measurement payload.

## 2. Constraint set (fixed, non-negotiable)

- Unmodified official clients only; no custom/modified client, no
  client patches, no synthetic results, no result manipulation.
- The pinned-endpoint behavior of the client is a given; work WITHIN it.
- No new mandatory paid external service (any candidate implying one
  must be surfaced as an operator decision, not adopted silently).
- The single-controller authority model, signed membership/discovery and
  the Guest discovery-only boundary remain unchanged.
- Swarm's mandatory inbound port remains 8080; installation stays
  simple and configuration-first.
- Reject as FINAL any design under which all remote payload still
  transits one node (the V8 ingress-relay is the named intermediate,
  not the final).
- Loss-channel coherence must hold on every candidate.

## 3. Candidate directions (each: mechanism, why it might work,
   hard blockers, what must be tested)

### C-1 Anycast/ECMP VIP — per-flow connection spread, no transit node

Mechanism: all Swarm nodes announce the SAME VIP (a /32 or /24) via BGP
(anycast). Routers hash each connection (5-tuple) to one node via ECMP.
The client's 8–32 parallel connections to the pinned host:port each
land on a DIFFERENT physical node (different source ports). Each node
terminates and serves its connections DIRECTLY — both directions
egress the serving node's own NIC. No relay, no transit node: the only
shared resource is the IP itself. Aggregate throughput = sum of node
capacities (bounded by the client's own access line).

Why it might work: it is the only topology in which BOTH DL and UL
payload are carried by multiple nodes with no mandatory transit.

Hard blockers / open questions:
- Requires a shared anycast IP: a provider-independent prefix + BGP
  (ASN) or a provider that offers anycast VIPs to VPS fleets. This is
  potentially a NEW PAID external dependency — operator decision
  required BEFORE adoption; document cost/ownership. If anycast is not
  obtainable under current constraints, record the limitation and ask
  the operator (CONTRACT discipline), never force it.
- ECMP rehash (route flap) mid-connection breaks TCP flows; need
  graceful/consistent hashing where available, and acceptance runs must
  check session completion under stable routing.
- Loss-channel coherence: the TCP INITPLOSS/PLOSS connections and the
  UDP LOSS datagrams are SEPARATE 5-tuples and may hash to DIFFERENT
  nodes — the exact F8a/F8b corruption class. Must be tested with the
  official client; mitigations to evaluate: per-source-IP affinity for
  loss-class ports is impossible at plain ECMP (no L7 visibility);
  possible operator-side mitigation: dedicate the loss channel by
  making INITPLOSS/PLOSS/UDP land consistently (e.g., a hash policy
  anchored on client IP for those flows — requires router control, or
  an L4 proxy for loss-class only, which is low-volume and acceptable
  transit since it is not large payload). All options unvalidated.
- Per-node session visibility: each node sees only its connections;
  per-node attribution already exists natively (metrics/byte counters).
  The controller-side aggregation of per-node contributions is a
  reporting task, not a data-plane change.

Tests required: lab anycast emulation (e.g., namespace/VXRANGE ECMP
lab or a lab router), official-CLI non-publishing runs, per-node byte
counters, loss-figure validity check (compare against single-node
baseline), then real-VPS pilot under operator authorization.

**Lab status (V10 session, 2026-12-07): IMPLEMENTED, wired into CI, and —
as of the 2026-12-07 continuation session — GREEN END-TO-END: CI run
47855170573 at main `253eefc` (job `v9-lab`) recorded ALL CHECKS PASS
with the unmodified official client: A0 baseline EXIT=0 (node1 81.6 GB
DL / 139.9 GB UL single-path), distributed attempt 1 EXIT=0 at
113.7 Gbps DL / 90.6 Gbps UL aggregate with node1 contributing 38.6 GB
DL + 96.7 GB UL and node2 38.3 GB DL + 35.1 GB UL in the SAME session
(client totals equal the node sums — no inflation), per-node NIC
counters bounded by each node's own payload (no transit), rollback to
single-path verified. A1-A3 and A5 have LAB evidence. A4 is PARTIAL because the recorded official-client loss value is absent (`loss=None` in both baseline and distributed evidence); A6 is PARTIAL because client-vs-node totals are reported as a manual cross-check rather than a hard CI assertion; A7 is PARTIAL because NIC counters exist but per-node CPU is not measured. See report/REQUIREMENT_TRACEABILITY.md. The two lab namespaces are not physical Swarm members. VPS-0 is the Controller + first native member; VPS-1 was only an external static backend in the V8 test and is not assumed enrolled; VPS-2 is not deployed/enrolled with this project. Remaining for §0.7: correct/re-run A4/A6/A7, a REAL public-network pilot (anycast VIP or provider L4 — operator decision), deployment/enrollment of VPS-2, one-session physical acceptance across at least VPS-0 and VPS-2, and V9-A8 scale where possible.**
`tests/v9/ecmp-lab.sh` (CI job `v9-lab`, root/CAP_NET_ADMIN on the
GitHub runner) builds the exact topology above in network namespaces:
client ns + ECMP router ns (fib_multipath_hash_policy=1 — per-flow L4
hash; the L3 default would send every flow to one nexthop) + two node
namespaces both announcing the TEST-NET VIP on lo, each running the
real daemon with per-node metrics JSONL and per-node NIC counters. The
official Ookla CLI 1.2.0.84 (sha256-pinned download from the parent
repository, non-publishing: results.speedtest.net refused at loopback)
runs inside the client namespace through a mount-namespace hosts
override. It executes the §5 protocol: A0 single-node baseline session,
up to three distributed ECMP sessions (EVERY attempt recorded — per-flow
hashing is probabilistic and a session can legitimately land one-sided;
the aggregate is the evidence, not a cherry-picked attempt), A1/A2
(two nodes, both directions, one session), A3 (independent per-node
counters), A4 (EXIT=0 + persisted=false + loss within the honest band
of the baseline), A5 (per-node NIC bytes bounded by each node's own
serving share — the router ns is NETWORK FABRIC, the role an ISP router
plays under real anycast, not a Swarm node), and RB (steering removed →
single-node path works). A no-root SELFTEST mode
(V9_LAB_SELFTEST=1) validates the CLI invocation + analysis plumbing
anywhere (PASS in the V10 sandbox: EXIT=0, persisted=false, 69.9 GB DL
+ 52.1 GB UL served). The first full netns CI evidence is recorded in
report/2026-12-07-v10-execution.md; per-node connection-level
contribution across two physical endpoints (sandbox ingress + live
VPS-1) was additionally re-proven with a fresh official session in the
same report. REMAINING for C-1: sustained CI evidence, ≥3-node scale,
and the real-anycast/IP pilot (provider BGP or L4 VIP — the operator
paid-dependency decision flagged above).

### C-2 Provider L4 load balancer with direct-server-return / client-IP
preservation

Mechanism: if a provider's L4 LB terminates only the handshake path
and distributes PER CONNECTION with client-IP preservation (the
backend sees the client's IP and replies directly), each connection is
served by its node directly — same end state as C-1 without owning BGP.

Blockers: availability depends on the providers of the current fleet
(p0-feasibility recorded: no L4 VIP product for these providers at the
2026-11-27 audit — REVERIFY; providers change). Possibly a paid
feature — operator decision. Loss-channel hashing is the provider's,
not ours — coherence testing is mandatory, and a per-source-IP hash
policy would collapse the whole session onto one node (worse than V8
for distribution but still single-node like today's default).

### C-3 LVS-DR / LVS-IPIP / eBPF steering with direct server return
(half-duplex distribution)

Mechanism (LVS-DR, same-L2): director owns the VIP MAC; rewrites the
destination MAC per connection to the chosen real server; ALL
client→VIP packets cross the director NIC (upload direction transits),
but real servers reply DIRECTLY to the client with VIP source (download
direction does not transit). LVS-IPIP / eBPF XDP-redirect variants work
across providers via tunnels with the same asymmetry.

Why it matters: NetGauge DOWNLOAD is the heavy direction of a download
test; DL payload would egress MULTIPLE nodes directly, so aggregate DL
scales with the fleet. UL still transits the ingress.

Honest limitation: the UL direction remains single-node transit —
this is a HALF-DUPLEX improvement over V8 (DL direct, UL relayed), NOT
the §0.7 final target (which requires ≥2 nodes contributing actual UL
payload without a single mandatory transit). Treat as an intermediate
stepping stone only if C-1/C-2 prove unavailable — and label it as
such; it must never be presented as final.

Blockers: DR needs one L2 network across nodes (not the current
two-provider reality); IPIP/VXLAN variants need each node to emit
packets with a source IP not assigned to it — provider uRPF/egress
filtering commonly blocks that; must be tested per provider. VIP
ownership + ARP/gARP handling per node; keepalived/IPVS or eBPF
(XDP/TC) on the ingress; kernel-level routing changes on production
VPS — operator authorization, rollback and 8080-only invariant all
apply.

### C-4 Application-aware edge with loss-channel pinning (complements
C-1/C-3)

Mechanism: keep a V8-style application gate ONLY for classification of
the small control/loss surface (INITPLOSS/PLOSS/UDP handled locally at
the ingress, as today — tiny bytes), while MEASURE connections are
distributed WITHOUT relay via C-1/C-2/C-3 mechanics. The gate's role
shrinks from "relay everything" to "terminate only loss/control".

Blockers: under C-1/C-3 the measure connections are NOT terminated at
the ingress, so an application gate cannot intercept them — instead the
complement is: pin the loss channel by steering policy rather than by
relay. Evaluate whether the official client tolerates loss-channel
split across nodes at all (F8a/F8b says no) — so any candidate MUST
arrange loss-channel coherence before acceptance. This is a design
constraint on C-1..C-3, not a standalone candidate.

### C-5 Native endpoint distribution / DNS round-robin

Rejected by verified client behavior (pins one endpoint; resolves once;
0 HTTP redirect surface) and by CONTRACT §0.2 (no DNS-trick pooling).
Recorded to close the loop; not a candidate.

### C-6 Multi-session / multi-user aggregation

Real and already supported (independent sessions to different nodes).
NOT the V9 objective (explicitly out of scope per CONTRACT §0.7 — it
does not serve ONE session from multiple nodes).

## 4. DL/UL asymmetry and measured motivation

V8 live evidence (2026-12-07, VPS-0 ingress + VPS-1 backend,
hosts-override, non-publishing official CLI 1.2.0.84): UL 156→226 Mbps
(+45%, ingress splitting UPLOAD streams across local+remote), DL
486→151 Mbps (all DL bytes transit VPS-0's smaller client-side pipe).
This is the ingress-egress bound in practice: the heaviest direction
(DL in a download phase; UL in an upload phase) is capped by the
ingress NIC, and the bound is the measured motivation for §0.7. Any
candidate must be evaluated on BOTH directions per the §0.7 acceptance
protocol (≥2 nodes each), with CPU and interface utilization recorded.

## 5. Evaluation protocol (maps to CONTRACT §0.7 acceptance)

For each candidate, in order — lab first, then real VPS under operator
authorization; LAB and REAL labeled separately; NO-GO recorded if not
met:

1. Unmodified official CLI completes (EXIT=0, persisted=false,
   non-publishing hosts-override procedure per the parent runbook).
2. ≥2 physical nodes contribute actual DL payload bytes (per-node
   counters measured INDEPENDENTLY on each node, e.g., metrics JSONL
   + interface counters, not only the distributor's view).
3. ≥2 physical nodes contribute actual UL payload bytes, same
   independence rule.
4. No single node forwards all remote payload: packet/byte counters at
   each NIC show the transit node carries at most its own serving
   share + control/loss surface.
5. Measurement semantics + loss coherence intact (loss figure within
   the honest band of the single-node baseline under the same
   conditions).
6. No result inflation; the client's own aggregation preserved.
7. CPU + NIC utilization recorded per node; aggregate throughput and
   per-node contribution reported; scale runs add physical nodes where
   possible.
8. Rollback procedure documented and tested (remove steering config →
   classic single-node path byte-identical).

## 6. Standing rules for this investigation

- Preserve working V8 (the ingress-relay path) until a tested
  replacement passes §5; V8 stays the fallback.
- No Kubernetes/microservices/message brokers/new databases — steering
  candidates must ride the existing Go binary, systemd, properties and
  state model wherever possible (kernel IPVS/eBPF pieces are
  operator-authorized host configuration, documented in the runbook,
  not new product services).
- eBPF/kernel routing work on production VPS is operator-authorized
  and reversible only.
- Every test artifact goes into report/ with environment labels
  (sandbox lab vs real VPS) and exact SHAs.
- If all candidates fail under current provider/cost constraints,
  record the NO-GO with the precise blocker list and present the
  operator the options (including the paid-service decision for C-1/
  C-2) — never redefine the target to fit a relay.
