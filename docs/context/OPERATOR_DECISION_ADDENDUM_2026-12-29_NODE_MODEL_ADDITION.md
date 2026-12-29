# Operator Decision Addendum 2026-12-29 — CANONICAL NODE MODEL ADDITION (classification, role, assistance, inventory, eligibility and acceptance matrices)

**Type:** BINDING operator decision addendum (records the operator's canonical node model
addition, 2026-12-29, delivered after the V55 and V55b sessions of the same date).
**Priority:** binding for every Reviewer/Executor. **Hierarchy:** continues the operator
decision queue (2026-12-10 baseline, 2026-12-13, 2026-12-14, 2026-12-16, 2026-12-18 network
entropy, 2026-12-19 client behavior foundation, 2026-12-25 V44 controller locator,
2026-12-25 V45 completion mandate, 2026-12-28 V53 delegated distribution, 2026-12-29 V55
final architecture lock + V55b continuation). It changes NO acceptance gate, NO evaluator
floor, NO locked document (Architecture Constitution, ToS lock and locked evaluator stay
untouched); the frozen combination matrix restated in §3.12-D is the unchanged locked
acceptance requirement, and the generalized scenarios are explicitly ADDITIVE. The
operator's text is reproduced VERBATIM in §1. §2 records this session's agent-labeled
reconciliation and fresh read-only verification evidence — it is clearly separated and is
not operator text.

**Source:** the operator's canonical node model addition, sections 3.7–3.12, terminated by
"END OF CANONICAL NODE MODEL ADDITION", 2026-12-29. Authority claimed by the operator
text: parent `SWARM_NODE_MODEL.md` (the parent SpeedtestServer repository's node model),
the current SpeedtestServerSwarm Constitution and CONTRACT, and binding operator decisions
through V55. The session credential block that accompanied the delivery is operator-only
material and is NOT recorded in this repository (secrets are never committed).

---

## 1. The operator's canonical node model addition — VERBATIM

# 3.7 — CANONICAL NODE CLASSIFICATION MATRIX

**Authority:** Parent `SWARM_NODE_MODEL.md`, current SpeedtestServerSwarm Constitution and CONTRACT, and binding operator decisions through V55.

The following classification matrix is mandatory for every future implementation, documentation update, architectural review, installer, membership model, capacity scheduler, and acceptance procedure.

## A. Node classification

| Attribute | F-Node | STC-Node | H-Node | E-Node |
|---|---|---|---|---|
| Full name | Functional Node | Speedtest Test Client Node | Helper Node | Edge Node |
| Classification rank | Highest | Intermediate | Helper | Separate edge classification |
| Official Ookla registration | REQUIRED | Not registered | Not required | Not applicable |
| Official Ookla Server ID | REQUIRED | Not required | Not required | Not applicable |
| Listed in official Speedtest network | YES | NO | NO | NO |
| Can be selected as official measurement target | YES | NO | NO | NO |
| Native Ookla-compatible daemon | REQUIRED | REQUIRED | REQUIRED | Not applicable to current native model |
| Swarm membership | MANDATORY upon native installation | MANDATORY upon native installation | MANDATORY upon native installation | Historical edge classification; not a native member |
| Public TCP 8080 | REQUIRED | REQUIRED | REQUIRED | Not applicable |
| Public UDP 8080 | REQUIRED | REQUIRED | REQUIRED | Not applicable |
| Can contribute Download payload | YES, when eligible | YES, when eligible | YES, when eligible | Not authorized in current native architecture |
| Can receive Upload payload | YES, when eligible | YES, when eligible | YES, when eligible | Not authorized in current native architecture |
| Can assist an official F-Node | YES | YES, when eligible | YES, when eligible | NO measurement assistance under current architecture |
| Can receive assistance as an official target | YES | NO | NO | NO |
| Swarm coordination tunnel | PERMITTED | PERMITTED | PERMITTED | Not applicable to native membership |
| Measurement payload relay | FORBIDDEN | FORBIDDEN | FORBIDDEN | FORBIDDEN |
| Controller root authority applies | YES, after installation consent | YES, after installation consent | YES, after installation consent | Not applicable to external edge infrastructure |
| Promotion path | Maintain official registration | Candidate for F-Node | Terminal helper classification by default | Separate historical classification |
| Current example | VPS-1, VPS-2, registered candidate hosts | Future candidate hosts | VPS-0 in its helper capacity | Historical Cloudflare edge implementation |

**Important:** The YES entries for measurement contribution describe required or permitted product capabilities, not claims that multi-node distribution has already been implemented or proven.

Actual participation remains subject to verified measurement eligibility, legitimate protocol support, security, reachability, capacity, and all frozen acceptance requirements.

---

# 3.8 — NODE CLASSIFICATION VS ADMINISTRATIVE ROLE MATRIX

Node classification is independent of administrative role.

Do not implement administrative privileges based on F/STC/H/E classification.

| Capability | Master Controller + Node | Ordinary F-Node | Ordinary STC-Node | Ordinary H-Node | Guest Discovery |
|---|---|---|---|---|---|
| Native Swarm membership | YES | YES | YES | YES | NO |
| Native measurement service | REQUIRED | REQUIRED | REQUIRED | REQUIRED | NO |
| Originate signed network policy | YES | NO | NO | NO | NO |
| Originate host-administration tasks | YES | NO | NO | NO | NO |
| Authoritative membership grants | YES | NO | NO | NO | NO |
| Authoritative membership revocation | YES | NO | NO | NO | NO |
| Exchange verified peer metadata | YES | YES | YES | YES | YES, within discovery scope |
| Publish Controller-signed discovery records | YES | When authorized | When authorized | When authorized | YES, without minting authority |
| Maintain local membership knowledge | YES | YES | YES | YES | Signed discovery cache only |
| Contribute measurement capacity | When eligible | When eligible | When eligible | When eligible | NEVER |
| Receive Controller-authorized management | YES | YES | YES | YES | NO |
| Automatically become Master Controller | NO automatic election | NO | NO | NO | NO |
| Relay measurement payload | NEVER | NEVER | NEVER | NEVER | NEVER |

The Master Controller's authority is independent of official Ookla registration.

An F-Node does not acquire administrative authority merely because it is officially registered.

VPS-0 remains the sole Master Controller and a native measurement node.

Guest Discovery must never become a replacement Controller, an independent trust authority, or a measurement worker.

---

# 3.9 — NODE ASSISTANCE AND MEASUREMENT TARGET MATRIX

The system must support generic cooperation between eligible members.

The logical target of an official Speedtest session and the physical measurement workers are different concepts.

| Official measurement target | F-Node helper | STC-Node helper | H-Node helper | E-Node helper | Controller native node |
|---|---|---|---|---|---|
| VPS-1 | ALLOWED | ALLOWED | ALLOWED | FORBIDDEN | ALLOWED |
| VPS-2 | ALLOWED | ALLOWED | ALLOWED | FORBIDDEN | ALLOWED |
| Future F-Node A | ALLOWED | ALLOWED | ALLOWED | FORBIDDEN | ALLOWED |
| Future F-Node B | ALLOWED | ALLOWED | ALLOWED | FORBIDDEN | ALLOWED |
| Any future registered F-Node | ALLOWED | ALLOWED | ALLOWED | FORBIDDEN | ALLOWED |

ALLOWED means the assistance is within the intended product scope, provided that the actual mechanism is legitimate, authorized, independently verified, and compliant with all frozen requirements.

It does not mean that the currently tested official client already supports the required endpoint delegation.

## Required behavior

Every F-Node must eventually be capable of:

1. Serving its own official measurement sessions.
2. Receiving assistance from eligible Swarm members.
3. Providing assistance to other F-Nodes.
4. Participating in multiple independent sessions concurrently.
5. Retaining its own legitimate registered identity.
6. Reporting its actual local Download and Upload contributions.

An F-Node must not be treated as a permanently dedicated backend of another F-Node.

The architecture must support reciprocal and dynamic assistance.

Example:

- Client A selects VPS-1.
- Client B selects VPS-2.
- VPS-0, VPS-1, VPS-2, and other eligible members coordinate their available capacities.
- Each participating node directly handles the legitimate measurement flows assigned to it.
- Every measurement session remains separately attributable.
- No measurement payload is relayed between members.
- Neither session may be artificially combined with the other.

This is required target behavior, not a claim of current implementation.

---

# 3.10 — CURRENT AND FUTURE NODE INVENTORY

| Node | Classification | Administrative role | Official registration | Measurement role |
|---|---|---|---|---|
| VPS-0 | H-Node/helper capacity | Sole Master Controller + Native Node | Not established as an official registered host | Native serving and assistance |
| VPS-1 | F-Node | Ordinary Native Node | Official Ookla Server ID 75239 | Official target and serving worker |
| VPS-2 | F-Node | Ordinary Native Node | Confirmed registered by operator; verify exact Server ID | Official target and serving worker |
| Future registered hosts | F-Node | Ordinary Native Node | Individually verified | Official target and serving worker |
| Future STC hosts | STC-Node | Ordinary Native Node | Not yet registered | Testing, native assistance, promotion candidate |
| Future helper hosts | H-Node | Ordinary Native Node | Not required | Native assistance |
| Guest Discovery | External discovery infrastructure | No administrative authority | Not applicable | Metadata only |
| Historical edge workers | E-Node | Outside current native membership | Not applicable | No authorized measurement-payload role |

The operator confirms approximately 100 candidate nodes are prepared to join.

Several candidates already hold official F-Node status.

Do not invent the number of F-Nodes, STC-Nodes, or H-Nodes within that candidate fleet.

Discover and verify the inventory when the operator provides authorized access.

Every future native installation must use the same generic installation, enrollment, discovery, and lifecycle architecture.

No dedicated installer is required for each classification unless a genuinely necessary, measured technical difference is established.

## Official registration verification

For every F-Node, record the following without fabricating missing information:

- Official Server ID.
- Registered hostname.
- Sponsor or organization identity.
- Official registration status.
- Official client discovery status.
- Native TLS identity.
- Public TCP/UDP 8080 reachability.
- Swarm NodeID.
- Administrative role.
- Measurement-serving eligibility.
- Evidence source.
- Verification timestamp.

Preserve the distinction between operator-confirmed information and independently verified runtime evidence.

Do not demote an operator-confirmed F-Node merely because an external verification service is temporarily unavailable.

Do not fabricate verification to remove an unknown state.

---

# 3.11 — NODE STATE AND ELIGIBILITY MATRIX

Node classification is relatively stable.

Operational state and measurement eligibility are dynamic.

| State | Meaning | Can receive new measurement assignments? |
|---|---|---|
| CANDIDATE | Host available but not yet installed | NO |
| ENROLLED | Valid member of the single NetworkID | Not automatically |
| ONLINE | Recent valid heartbeat and health state | Conditional |
| REACHABLE | Required network paths verified | Conditional |
| SERVING_ELIGIBLE | Health, reachability, protocol capability, authorization and capacity validated | YES |
| SERVING | Currently handling actual measurement flows | Conditional on remaining capacity |
| SATURATED | Insufficient available headroom | NO additional workload |
| DRAINING | Completing existing work without accepting new assignments | NO |
| MAINTENANCE | Temporarily unavailable for measurement | NO |
| DEGRADED | Reduced or uncertain capability | According to validated remaining eligibility |
| OFFLINE | Node currently unavailable | NO |
| REVOKED | Membership authority withdrawn | NO |

These are conceptual state distinctions.

Reuse the existing source-level state model wherever possible.

Do not introduce unnecessary new enums, databases, services, or protocol fields merely to match the presentation of this matrix.

## Mandatory rules

- F-Node status does not guarantee available capacity.
- STC-Node status does not imply official registration.
- H-Node status does not automatically imply measurement ineligibility.
- ONLINE does not automatically mean SERVING_ELIGIBLE.
- REACHABLE does not automatically mean sufficient capacity.
- Successful heartbeat does not establish direct measurement capability.
- NAT presence does not automatically establish ineligibility.
- Successful tunnel establishment does not establish measurement eligibility.
- An officially registered F-Node may temporarily become unavailable without losing its recorded classification.
- Eligibility may differ independently for Download and Upload.

Never select a worker solely because its classification has a higher rank.

Select eligible workers based on their actual available capability.

---

# 3.12 — NODE PROMOTION, GENERALIZATION AND ACCEPTANCE

## A. STC-to-F promotion

The legitimate promotion path is:

CANDIDATE → INSTALLED → ENROLLED → STC FUNCTIONAL → HOST REQUIREMENTS VERIFIED → OPERATOR SUBMISSION → OOKLA APPROVAL → REGISTERED F-NODE.

The final F-Node classification requires genuine official registration under the current V55 operator definition.

A successful internal test is not equivalent to Ookla approval.

Do not automatically submit nodes to the Ookla portal.

Do not bypass CAPTCHA or external registration controls.

Do not fabricate a Server ID.

## B. H-Node behavior

H-Nodes exist to provide native assistance.

They are not required to become F-Nodes.

They must not be excluded from valid cooperative measurement merely because they lack their own official Ookla registration.

Their participation must be established through an actual compliant mechanism.

## C. E-Node disposition

E-Node remains a historical classification from the parent SpeedtestServer architecture.

It must not be confused with Guest Discovery.

Do not restore the superseded hybrid measurement architecture.

Do not introduce Cloudflare Worker measurement payload forwarding.

Do not count edge-generated, proxied, or synthetic traffic as physical native Swarm contributions.

## D. Mandatory generalized acceptance

The original physical acceptance matrix remains unchanged:

| Combination | Official target | Required physical serving nodes |
|---|---|---|
| 01 | VPS-1 | VPS-0 + VPS-1 |
| 12 | VPS-1 | VPS-1 + VPS-2 |
| 02 | VPS-1 | VPS-0 + VPS-2 |
| 012 | VPS-1 | VPS-0 + VPS-1 + VPS-2 |

Additional generalized validation must prove that the architecture is not permanently tied to VPS-1:

| Scenario | Official target | Required capability |
|---|---|---|
| F2-A | VPS-2 | Receives direct DL and UL assistance from other eligible nodes |
| F2-B | VPS-2 | Receives assistance from another legitimate F-Node |
| F-N | Future F-Node | Generic target selection and dynamic assistance |
| H-A | Any F-Node | Eligible H-Node contributes genuine measurement payload |
| STC-A | Any F-Node | Eligible STC-Node contributes genuine measurement payload |
| CONCURRENT-F | Multiple F-Nodes | Concurrent independent official sessions receive intelligent capacity sharing |
| SCALE-100 | Heterogeneous fleet | Verified membership, eligibility, coordination, and scalable measurement participation |

The additional scenarios do not replace or weaken the original locked acceptance matrix.

They establish whether the implementation generalizes to the actual future fleet.

## E. Critical anti-overengineering requirement

Do not turn the classification matrix into four separate product implementations.

Do not introduce four separate network protocols.

Do not introduce four separate installer architectures.

Do not create separate Swarms per classification.

Use one native product, one NetworkID, one Master Controller, one generic enrollment architecture, and one coordinated measurement model.

Classification describes capability and registration status.

Administrative role describes authority.

Eligibility describes whether a node can participate in a particular measurement workload.

These dimensions must remain separate.

**The final system must operate as one cooperative fleet of heterogeneous nodes, capable of dynamically assisting any authorized official F-Node without measurement relay, without additional project inbound ports, and without compromising authentic official-client results.**

**END OF CANONICAL NODE MODEL ADDITION**

---

## 2. Reconciliation and fresh evidence (agent-labeled; NOT operator decisions)

### 2.1 Relationship to the existing model

The numbering 3.7–3.12 continues §3.1–3.6 (Part 3, "Canonical Node Model") of the
operator's V55 master prompt as recorded in
[OPERATOR_DECISION_ADDENDUM_2026-12-29_V55_FINAL_ARCHITECTURE_LOCK.md](OPERATOR_DECISION_ADDENDUM_2026-12-29_V55_FINAL_ARCHITECTURE_LOCK.md).
The parent `SWARM_NODE_MODEL.md` (in the read-only parent SpeedtestServer repository)
remains the historical taxonomy reference per V55 §2.2; this addition supersedes nothing
in it — it extends the CURRENT project's model. No conflict was found with the canonical
[roles-and-authority.md](../architecture/roles-and-authority.md) overlay: classification,
administrative role, membership, registration, reachability and eligibility remain
separate dimensions, and no administrative authority derives from classification.

### 2.2 The 3.10 inventory cell "verify exact Server ID" (VPS-2) — already satisfied

VPS-2's exact Server ID is not an unknown: V55-06 verified it platform-sourced on
2026-12-29 (**16143**, sponsor "AN . NET"), and this session re-verified it fresh
(read-only `serverhost=` platform config API lookup, alongside VPS-1 = **75239**,
sponsor "LUMAJANG NETWORKS"; both `host:8080` form, both `host_functional=1` — evidence
`report/evidence/v55c-node-model-addition/02-platform-registration-2026-12-29.json`).
Per the operator's own rule ("Preserve the distinction between operator-confirmed
information and independently verified runtime evidence"), the inventory therefore
records: VPS-2 = official F-Node, Server ID 16143, platform-verified 2026-12-29
(V55-06, re-verified this session). No other inventory cell changes.

### 2.3 Fresh read-only fleet snapshot (2026-12-29) supporting 3.10/3.11

All fleet interaction this session was READ-ONLY over the operator-authorized UAEG MCP
channels (no host, DNS, Cloudflare, registration, or Ookla-channel mutation; no
official-client launch; zero relay introduced). Evidence:
`report/evidence/v55c-node-model-addition/`.

- **Membership (controller-signed snapshot):** NetworkID `net-cab5e1b2`, revision 481,
  locator rev 7, canonical `master_api`; 3/3 members `healthy` + `reachable`, all
  `v1.6.0-beta.8`: VPS-0 (`controller+node`, NodeID `n-878cd6ff…`), VPS-1 "LUMAJANG
  NETWORKS" (`node`, `n-41c463c2…`), VPS-2 "AN-GROUP" (`node`, `n-d9da0edc…`).
- **Listeners:** VPS-0 daemon = TCP+UDP `*:8080` ONLY; VPS-2 daemon = TCP+UDP `*:8080`
  ONLY; **VPS-1 daemon = TCP+UDP `5060+8080`** — from its deployed
  `OoklaServer.properties` (`tcpPorts/udpPorts = 5060,8080`), i.e. the explicit
  operator external-compliance extra documented in V55 §6 (Q-V55-3 stays the operator's
  disposition; it is NOT a project fallback and 8080 remains fully served). This is the
  first live VPS-1 observation since V54 (V55 could not see it — dead credential).
- **Health:** `speedtestserver-node` + executor units active on all three nodes;
  loopback `/hello` = 200 on all three; both node `.env`s point at the canonical
  Controller locator (`speedtest.yapsidarussalam.or.id:8080`) — the V55b Q-V55-2 fix
  holds. DNS: all three canonical domains resolve to their live IPs.

### 2.4 Operator queue update — Q-V55-1 RESOLVED

The operator minted a fresh VPS-1 UAEG credential; this session verified it LIVE
(MCP initialize + read-only shell over UAEG v1.1.8, key `k-989de2e67eb8` "debian",
permission all). The fresh VPS-0 (`k-d9834a02579c` "speedtest") and VPS-2
(`k-5f18f8cfac20` "SpeedtestServer") credentials were verified live the same way.
The pre-rotation VPS-1 secret remains dead (V54/V55 records stand). No credential
material of any kind is stored in this repository. Remaining queue: Q-V55-3 (5060
disposition on registered hosts), Q-V54-2 (public-IP worker for the C-3' DL pilot),
conditional routes H52-10/Speedtest-Custom/D5-watch, carried unchanged.

### 2.5 What does NOT change

- Acceptance state is unchanged and is not weakened by this addition: **G3 FAIL
  (honest), BETA_READY NO, VPSxxx LOCKED** until the frozen gates actually pass.
- The generalized scenarios in 3.12-D are ADDITIVE future-fleet validation requirements,
  NOT claims of current capability. The honest boundary stands: for pinned official
  clients, no per-session two-direction multi-node mechanism is available today.
- No E-Node revival, no Cloudflare measurement forwarding, no measurement-payload relay
  of any kind (V55-05 functional relay definition), no new ports, no per-classification
  product forks, no administrative authority from classification.
- No source-level change is mandated by 3.11: the conceptual state distinctions must
  reuse the existing state model wherever possible.

### 2.6 Documentation reconciliation executed with this addendum

- [roles-and-authority.md](../architecture/roles-and-authority.md) — classification
  overlay extended with the matrix pointer (§2, §9).
- [topology-and-deployment-state.md](../architecture/topology-and-deployment-state.md) —
  dated V55c addendum note with the fresh inventory evidence pointer.
- [START_HERE.md](START_HERE.md) — reading-order entry 3ad + queue update.
- [CURRENT_STATE.md](CURRENT_STATE.md) — dated checkpoint section.
- Execution report: [report/2026-12-29-v55c-node-model-addition-executed.md](../../report/2026-12-29-v55c-node-model-addition-executed.md)
  + evidence `report/evidence/v55c-node-model-addition/`.
