# Operator Decision Addendum 2026-12-29 — V55 FINAL ARCHITECTURE LOCK (100+ heterogeneous node swarm, single-port 8080, native multi-connection)

**Type:** BINDING operator decision addendum (records the operator's V55 master prompt,
2026-12-29). **Priority:** binding for every Reviewer/Executor. **Hierarchy:** continues the
operator decision queue (2026-12-10 baseline, 2026-12-13, 2026-12-14, 2026-12-16,
2026-12-18 network entropy, 2026-12-19 client behavior foundation, 2026-12-25 V44 controller
locator, 2026-12-25 V45 completion mandate, 2026-12-28 V53 delegated distribution). It changes
NO acceptance gate, NO evaluator floor, NO locked document (Architecture Constitution, ToS
lock, locked evaluator stay untouched). Superseded statements are listed in §3 with their
exact dispositions; nothing is silently rewritten.

**Source:** the operator's master prompt V55 ("FINAL ARCHITECTURE LOCK, 100+ HETEROGENEOUS
NODE SWARM, SINGLE-PORT 8080 & NATIVE MULTI-CONNECTION BREAKTHROUGH") with the full fleet
credential block, 2026-12-29. Direct decisions V55-01..V55-09 are the operator's words
consolidated; §5 labels the agent's engineering interpretations as such.

---

## 1. The nine binding decisions (V55-01 .. V55-09)

**V55-01 — Real-world scale: ~100 candidate nodes.** Approximately 100 candidate nodes are
prepared to join the Swarm; this is a real deployment target, not a scalability hypothesis.
The fleet will be heterogeneous (ISPs, ASNs, geography, NAT implementations, firewalls, OSes,
kernels, virtualization, capacities, asymmetry, latency, loss, MTU, CPU/RAM). The product
must not be designed as a fixed three-node cluster; VPS-0/VPS-1/VPS-2 are the initial
development/validation fleet only. No hardcoded backend lists; generic future membership.
**No automatic enrollment of any host without operator-provided access and consent.**

**V55-02 — Guaranteed public service reachability.** Every participating node is guaranteed a
publicly reachable endpoint with TCP AND UDP 8080. This is a deployment PREMISE, not a claim
that nodes have directly-attached public IPv4: NAT, port forwarding, provider edges and
virtualization may exist. NAT-fronted nodes are NOT automatically unusable; directly-attached
public IPv4 is NOT a universal membership requirement. Actual runtime reachability is
verified during preflight; discrepancies are recorded as infrastructure findings.

**V55-03 — Single-port architecture.** TCP/UDP 8080 is the ONLY public inbound service port
the Swarm requires or uses — for native measurement, controller API, Swarm agent, discovery,
gossip, session coordination, capacity exchange, administration, tunnels, health, and
maintenance. Unix domain sockets and local IPC are permitted; ephemeral outbound sockets,
DNS, outbound HTTPS, certificate renewal and package access are unaffected. Owner-approved
management infrastructure (UAEG, SSH) is not a Swarm runtime dependency and is not removed.
Port 5060 is NOT a project fallback (see §6 for the external registered-host condition).

**V55-04 — WireGuard-inspired concepts permitted.** Cryptographically authenticated peer
communication, encrypted tunnels, peer public-key identities, dynamic endpoint discovery,
NAT-aware communication, secure roaming, P2P control channels and WireGuard-inspired
protocol design are PERMITTED for Swarm COORDINATION. Permission is not an obligation: use
the existing signed Swarm channel if it already satisfies the need; implement only the
minimum necessary. Any such design must PROVE compatibility with the 8080-only requirement
(including native UDP loss-channel coexistence) and must not silently introduce another
public port (e.g. UDP 51820).

**V55-05 — Functional definition of relay.** Tunnel technology itself is NOT categorically
prohibited. The PROHIBITED behavior is using a Swarm member as a measurement-payload transit
point for another serving member — in userspace, kernel, VPN, tunnel, proxy, routing
subsystem, or any equivalent (renamed "steering" included). Forbidden examples: DL relay
(worker → target F-Node → client), UL relay (client → target F-Node → remote worker),
controller relay through VPS-0, guest/Cloudflare-Worker relay. Swarm communication may carry
coordination information only, never another member's measurement payload.

**V55-06 — VPS-2 is an official F-Node.** Confirmed by the operator; supersedes the
historical STC Functional classification. Verified read-only evidence (2026-12-29, platform
config API `serverhost=` lookup): `kudus.an-group.my.id:8080` = Ookla Server ID **16143**,
sponsor "AN . NET", Indonesia — alongside VPS-1 `speedtest.lumajangnetworks.my.id:8080` =
Server ID **75239** (sponsor "LUMAJANG NETWORKS"). Both keep their own registrations and
identities; no duplication, cloning, or impersonation.

**V55-07 — Multiple future F-Nodes.** Several candidate members are also existing official
Ookla hosts. Any authorized F-Node may be the official measurement target and may receive
assistance from eligible members (including other F-Nodes). Every registered F-Node's
independent official identity is preserved. Delegated measurement must remain legitimate
under the actual client protocol and applicable hosting authorization.

**V55-08 — Uneven distribution accepted.** Distribution must be intelligent, useful and
capacity-aware — not equal. High-capacity healthy nodes may contribute more; busy or
unsuitable nodes may contribute less or be temporarily excluded. The existing minimum
acceptance floors (G3: ≥2 physical serving hosts per required direction; ≥1,000,000 bytes
per required node per direction) are UNCHANGED.

**V55-09 — Methodological freedom.** No particular protocol, scheduler, tunnel technology,
RE tool or architecture is prescribed. Any lawful, authorized mechanism satisfying the full
product contract may be investigated. Methodological freedom does NOT authorize client
modification, result manipulation, external-authorization violations, or payload relay.

## 2. Frozen requirements this addendum does NOT touch

- The immutable product objective (master prompt Part 4): one unmodified official-client
  session against an official F-Node; multiple independent physical nodes serve genuine
  DL AND UL payload of that SAME session; no mandatory measurement-payload transit on any
  member; authentic result; correct attribution.
- The zero-relay rule in its functional form (§1 V55-05) and the evaluator floors.
- One NetworkID, one Master Controller (VPS-0, canonical domain
  `speedtest.yapsidarussalam.or.id`), automatic membership, dedicated-host policy,
  controller administration authority (authenticated/encrypted/controller-signed/
  NetworkID+NodeID-bound/expiry/replay-protected/auditable), Guest Discovery as
  signed-metadata-only infrastructure, decentralized knowledge with lease policy.
- The external-network restriction set: BGP, shared public VIP, Anycast, provider packet
  steering, DNS payload manipulation, MITM remain out of scope as production paths
  (2026-12-18 network-entropy decision) unless explicitly amended.
- Acceptance G1–G6 meanings and the official evaluator; BETA_READY discipline; VPSxxx as a
  future operator-selected manual Production Beta deployment.
- PONG/latency/throughput/result manipulation bans (incl. AUD-35) and the AUD-36/44
  official-client launch discipline.

## 3. Exact superseded statements (and their dispositions)

| # | Superseded statement | Where it lives | Disposition under V55 |
|---|---|---|---|
| S-1 | V45-02 blanket wording "**NO RELAY / NO PROXY / NO TUNNEL / NO PAYLOAD FORWARDING — absolut**" | OPERATOR_DECISION_ADDENDUM_2026-12-25_V45_COMPLETION_MANDATE.md §2 | Superseded ONLY insofar as it prohibits legitimate Swarm COORDINATION tunnels (V55-04). The prohibition of measurement-payload tunneling/transit through another serving or transit member REMAINS BINDING (V55-05). The historical wording is preserved as history; no edit to the V45 file. |
| S-2 | C-3' treated as a candidate production architecture with the UL-transit asymmetry | OPERATOR_DECISION_ADDENDUM_2026-12-28_V53_DELEGATED_DISTRIBUTION.md §2.3; docs/architecture/c3-prime-node-controlled-steering.md | Research authorization stands; **production acceptance does NOT follow from it** (V55 Part 6). The half-duplex UL-transit form is a documented INTERMEDIATE, never the §0.7 final target. No production IPIP orchestration is introduced merely to replicate the intermediate. |
| S-3 | "VPS-2 is an STC-Node / Functional classification pending" | historical node classification records | Superseded by V55-06: VPS-2 is an official F-Node (Server ID 16143, verified 2026-12-29). Historical records are marked, not deleted. |
| S-4 | "VPS-2 is the next intended node; not deployed / not enrolled" | docs/architecture/topology-and-deployment-state.md (2026-12-07 text) | Factually obsolete since V36+; V54 verified the fleet 3/3 healthy. A dated correction header is applied this session (V55 Part 2.4). |
| S-5 | V54's "DSR egress PROVEN" classification strength | report/2026-12-28-v54-c3pilot-feasibility-executed.md §2.2 | Re-classified 2026-12-29 (V55 Part 6.2): marked-ICMP traversal + intact ICMP id is a network-feasibility observation, NOT an end-to-end TCP DSR measurement proof, NOT conclusive proof of source-address preservation (capture behind an address-rewriting provider edge cannot independently establish the original received source address). VERIFIED-STRONG → PARTIAL (network-feasibility, ICMP-instrument). The V54 report text is preserved; the correction is recorded in the V55 report and research register. |
| S-6 | The historical permission to keep V8 relay as intermediate/fallback | CONTRACT §0.7 historical V8 status | Stays permanently superseded (V25 removal). V55 Part 2.3: it must NEVER be used to resurrect production relay. Unchanged. |

## 4. The permitted scope of tunnels (precise)

PERMITTED: control-plane/coordination tunnels carrying membership, identity, locators,
health, capacity, session/connection metadata, work assignments, signed leases,
authorization, loss-channel coordination, telemetry, maintenance — including
WireGuard-inspired encrypted channels on/over the 8080 surface where proven compatible.

PROHIBITED: any tunnel, overlay, forwarding, splice or steering system that makes a Swarm
member a transit point for another member's measurement payload (either direction),
including kernel forwarding and "zero-copy" variants. A UDP-encapsulated userspace tunnel
carrying measurement payload was already rejected in V54 for exactly this reason.

## 5. Agent interpretations (labeled; not operator decisions)

1. The 100-node premise makes the C-3' DSR (DL-direction) worker pool larger, but does NOT
   change the upload-direction physics recorded since V46/V53: for a pinned official
   client, per-session UL bytes land on ONE physical address, and moving them to other
   members without transit requires either client-native multi-endpoint behavior
   (platform-gated, watch D5) or shared-address fabric (prohibited). This is a research
   status statement, not a new operator decision.
2. "Native multi-connection breakthrough" is treated as the standing RESEARCH OBJECTIVE
   (find the mechanism), not as a claim that one exists today. The watch discipline
   (D5/D6/CLI-channel) remains the legitimate day-one detection path.
3. Port 5060 handling (§6) implements the documented-conflict path of Part 7.4; the exact
   operational choice on REGISTERED hosts remains an operator decision (queue Q-V55-3).

## 6. Port 8080 vs the external registered-host condition (documented conflict)

- The product requirement (V55-03): 8080 is the only mandatory/configured Swarm port; the
  shipped deployment template is 8080-only; since 2026-12-29 the code's missing-file port
  default is 8080-only (no silent 5060 fallback).
- The external condition (current authoritative sources, verified 2026-12-29): Ookla's
  hosting documentation states public speedtest.net hosts must respond on BOTH 8080 and
  5060 (Network Acceptance Policy; "How can I host a server on Speedtest.net"), and both
  project registrations are recorded as `host:8080` in the platform config API.
- Resolution path (per V55 Part 7.4): the registered service is PRESERVED as-is; adding
  port 5060 on any specific registered host is an explicit operator configuration decision
  in that host's OoklaServer.properties (external-compliance extra, never a project
  fallback); the repo-root OoklaServer.properties remains the byte-stable official
  reference baseline (sha-pinned by tests/config/parity.sh) and is not edited.
- Live fleet observation (2026-12-29, read-only MCP): VPS-0 and VPS-2 daemons bind TCP+UDP
  8080 ONLY (no 5060 listener), both healthy with /hello 200.

## 7. Acceptance target — unchanged

The final acceptance target (master prompt Part 16) is preserved verbatim in effect: G1–G6
with the official evaluator; G3 floors ≥2 physical serving hosts per required direction and
≥1,000,000 bytes per required node per direction; the frozen combination matrix
(01/12/02/012) with VPS-1 as the initial official target; the generalized F-Node validation
(VPS-2 as a second official target) is ADDITIVE and does not replace the original matrix.
**No measurement relay is authorized — not as an architecture, not as a fallback, not as a
degraded mode.** A single-node native result must be reported as single-node, never as
distributed measurement.

## 8. Operator queue additions (V55)

Q-V55-1 (P0): collect the rotated VPS-1 UAEG secret (`/root/v54-rotation.txt` on VPS-1) or
mint a fresh key — the session-supplied VPS-1 credential was verified DEAD (HTTP 401,
2026-12-29); VPS-1 is otherwise unreachable for authorized agent work.
Q-V55-2: VPS-2 `.env` still carries the superseded bootstrap locator
`controller.lumajangnetworks.my.id` (stale record → 36.90.174.87; canonical is
`speedtest.yapsidarussalam.or.id`). Correct it in the next authorized deployment window.
Q-V55-3: port-5060 disposition for REGISTERED hosts (§6) — operator decision.
Q-V55-4: the standing V53/V54 conditional routes (H52-10 multi-registration, Speedtest
Custom evaluation, platform activation watch) remain operator-gated; carried unchanged.
