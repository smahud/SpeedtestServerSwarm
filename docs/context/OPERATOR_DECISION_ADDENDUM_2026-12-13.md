# Operator Decision Addendum — SpeedtestServerSwarm V17

**Document ID:** SSC-DEC-2026-12-13-ADDENDUM
**Effective date:** 2026-12-13 (WIB)
**Status:** OPERATOR-APPROVED — BINDING ADDENDUM to SSC-DEC-2026-12-10
**Repository:** `smahud/SpeedtestServerSwarm`
**Supersedes:** only the items explicitly listed below; every other decision in
[OPERATOR_DECISION_BASELINE_2026-12-10.md](OPERATOR_DECISION_BASELINE_2026-12-10.md)
and the [Architecture Constitution v1.2](../architecture/ARCHITECTURE_CONSTITUTION.md)
remains in force unchanged. The Constitution itself is locked/read-only and is
NOT modified by this addendum.
**Execution mandate:** MASTER_PROMPT_V17 (MULTI-NETWORK ZERO-RELAY FABRIC, THREE-NODE PHYSICAL DEVELOPMENT & VPSxxx MANUAL PRODUCTION BETA)

This addendum records the operator decisions delivered with the V17 mandate.
Future agents, developers, reviewers and implementation tasks must follow it.
Do not ask the operator to reconfirm these settled decisions.

## 1. Canonical development topology (V17 assignment)

| Host | Permanent role in this project | V17 assignment |
|---|---|---|
| VPS-0 | Master Controller | Controller + native measurement Node (unchanged) |
| VPS-1 | Official Ookla F-Node | Official endpoint, Ookla Server ID `75239`, measurement worker (unchanged) |
| VPS-2 | Swarm F-Node | Third physical development measurement worker (NEWLY AUTHORIZED) |
| VPSxxx | Future operator-selected host | Manual Production Beta deployment (NEW; replaces the earlier VPS-2-as-beta-target plan) |

## 2. Decisions (binding)

1. **VPS-0 remains the Master Controller** and a native Swarm measurement
   node, represented exactly once in membership. It is eligible to
   contribute measurement payload when its network path, health and
   capacity permit. It must not be converted into a controller-only server.
2. **VPS-1 remains the official F-Node** with Ookla Server ID `75239`, the
   existing official registration, hostname, DNS and OoklaServer
   configuration. It participates in the zero-relay fabric without losing
   its official identity.
3. **VPS-2 is authorized as the third physical development F-Node** and is
   deployed and enrolled into the SAME NetworkID (one NetworkID, one fleet;
   no separate enrollment state).
4. **VPS-0/VPS-1/VPS-2 are the physical development cluster** for the V17
   mandate. All applicable combinations (VPS-0+VPS-1, VPS-1+VPS-2,
   VPS-0+VPS-2, all three) are to be tested under actual provider/network
   constraints.
5. **VPSxxx is the future manual Production Beta target.** It is a
   placeholder, NOT a real hostname, and must NOT be hardcoded to VPS-2 or
   any current host. The agent prepares the signed release, generic
   one-invocation installer, documentation and acceptance procedure so the
   OPERATOR can install on an arbitrary new VPS (potentially different
   provider, ISP, ASN, location) without manual registry editing, without a
   static backend list, and without separate manual enrollment. The agent
   does NOT deploy VPSxxx; the operator performs that deployment manually.
6. **Production Beta is not statically tied to VPS-2.** The earlier
   CONTRACT statement that BETA_DEPLOYED is specifically a VPS-2 deployment
   is superseded: BETA_DEPLOYED means the operator's manual VPSxxx
   deployment passing the beta acceptance criteria.
7. **The project must support heterogeneous ISP/provider/ASN/network
   membership and direct-serving capability.** A node may belong to any
   ISP, provider, ASN, country or IP network. Membership and
   measurement-serving eligibility are separate states (member / online /
   reachable / fabric-attached / serving-eligible / serving / draining /
   degraded / offline / revoked). The system must automatically
   distinguish these states and never misreport a non-serving member as a
   serving worker.
8. **Payload distribution must be intelligent, capacity-aware and
   zero-relay.** DOWNLOAD and UPLOAD capacity are evaluated independently;
   a low-capacity node must not be overloaded merely because it is
   available; no single Swarm VPS may become a mandatory application-layer
   payload relay or bottleneck. Swarm coordinates membership, discovery,
   health, capacity, routing authorization and management — it is never the
   payload transport.
9. **Development deployment on VPS-0/VPS-1/VPS-2 is authorized** for V17
   (installation, update, configuration, Swarm enrollment, diagnostics,
   tests and necessary reversible changes), with recoverable backups and
   rollback procedures, without destroying VPS-1's official registration or
   service continuity.

## 3. Deployment authorization boundary

- Authorized targets for agent-driven deployment: **VPS-0, VPS-1, VPS-2**.
- **VPSxxx: agent preparation only** (release, installer, runbook,
  acceptance checklist); the deployment itself is the operator's manual act.
- Credentials (UAEG, Cloudflare, GitHub) are supplied per session by the
  operator, never stored in Git, reports, artifacts or logs.
- The locked Architecture Constitution, the ToS `tos-2026-12-10`, the
  dedicated-host policy and the full Controller root authority remain in
  force (Constitution v1.2; SSC-DEC-2026-12-10 §3–§6).

## 4. Beta definitions (superseding the earlier VPS-2-bound wording)

- **BETA_READY** — development implementation complete: P0 source/security
  requirements implemented; zero unresolved critical/high blockers; V16
  findings resolved or formally dispositioned with evidence; full CI green
  on the exact release SHA; three-node physical development acceptance
  passed where network capability permits; cross-network architecture and
  capability matrix documented; official-client compatibility proven;
  no-relay proof available; signed release candidate; generic installer
  verified; VPSxxx runbook complete.
- **BETA_DEPLOYED** — the operator manually deploys the release on a fresh
  VPSxxx: same NetworkID; automatic membership, discovery, endpoint and
  capacity propagation; correct direct-serving eligibility; real
  contribution to an official-client session where the fabric permits; no
  static VPS-2 dependency; no manual backend registry configuration;
  successful restart, recovery and update tests.
- **PRODUCTION_FINAL** — the manually deployed beta passes operator
  acceptance and the required real-world stability and compatibility gates.
  Never declared from CI green or development-cluster liveness alone.

## 5. Acceptance evidence level discipline

LAB and REAL evidence levels remain strictly separated (CONTRACT §0.7).
Any physical multi-node payload-distribution claim requires per-worker
attribution (session UUID + client port + actual bytes) reconciled with
client-reported totals and per-direction NIC counters. A missing
`packetLoss` figure is a harness failure, never a pass. Synthetic traffic
is never acceptance evidence.
