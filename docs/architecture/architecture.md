# Architecture and trust model

Status: canonical architecture summary, 7 December 2026 (V9/V10 update:
data-plane §6, trust bootstrap). The binding
requirements are in [CONTRACT.md](../../CONTRACT.md). Canonical entity and
authority definitions are in [roles-and-authority.md](roles-and-authority.md).
This document distinguishes the intended architecture from current
implementation gaps; it is not a readiness claim.

## 1. Canonical topology

**One Master Controller, many native Swarm Nodes, zero or more Cloudflare
Guest Discovery Workers.**
(Reconciled 2026-12-12: install-time optionality is preserved; the baseline production topology includes at least one approved Guest Discovery Worker per Architecture Constitution §6.1 — the live Worker is deployed and TRUST_PUB-pinned.)

- **Master Controller (VPS-0):** the sole Swarm policy/administrative
  authority. It owns the persistent controller signing identity, NetworkID,
  registry, membership/revocation state and operator control surface.
- **Master Discovery:** the signed `/swarm/v1/discovery` API served by
  the Master Controller on VPS-0. It is a controller endpoint, not another
  VPS, Worker or authority.
- **Swarm Node (VPS-1, VPS-2, later VPS):** runs the native
  Ookla-compatible measurement service and the per-node Swarm Agent.
- **Swarm Agent:** the daemon component that enrolls, heartbeats, syncs,
  gossips verified state and recovers controller/peer locators.
- **Guest Discovery Worker (Cloudflare):** optional external cache/courier
  for controller-signed public discovery records. It is not a VPS node,
  daemon role, controller replica, administrator or measurement endpoint.
  A Worker provisioned from any authorized node is shared by the whole
  NetworkID, not owned exclusively by that node.

## 2. Runtime roles and deployment

One Go executable (`cmd/speedtestserver`) supports the production roles:

| Production role | Configuration | Behavior |
|---|---|---|
| Controller + native node | `STS_ROLE=controller`, `NodeActive=1` mandatory | Controller and native measurement service share VPS-0/8080; one member record |
| Native Swarm Node | `STS_ROLE=node` | Native measurement service, Swarm Agent and peer/gossip surface |
| Guest Worker | Cloudflare | External discovery-only service, not a daemon role or VPS member |

Production Controller installs always run as controller+node. Absent/0 `NodeActive` is invalid in production and the old controller-only mode is test-harness-only. Every successful production install joins the same NetworkID. The CLI's legacy `master` alias maps to canonical `controller`. A Cloudflare Guest Worker is not a daemon role.

The current membership schema contains historical/internal role strings including `master` and `node+guest`. Those strings do not instantiate a Cloudflare Worker and must not be used to describe or configure one.

## 3. Control, discovery and cooperation planes

1. **Controller authority:** the Controller serves authenticated operator
   administration, enrollment, policy, signed manifests, member registry,
   inventory and signed discovery. It is the only source of new controller
   policy/locator announcements.
2. **Master Discovery:** `GET /swarm/v1/discovery` returns a coarse,
   controller-signed bootstrap record. The bootstrap domain
   `speedtest.yapsidarussalam.or.id:8080` is a mutable locator, not a
   trust anchor. Preserve the controller signer and NetworkID across
   ordinary domain/IP/TLS migration.
3. **P2P cooperation:** nodes exchange controller-signed membership and
   discovery state through bounded peer sets and anti-entropy gossip.
   Peers may relay a signed record but cannot author or alter it. Native
   service and permitted peer discovery continue during controller outage.
4. **Guest recovery:** optional Cloudflare Workers retain/serve the
   last-known-good controller-signed discovery record. Nodes verify it
   against their pinned controller public key before adopting any locator.
   Guest availability is independent of the provisioning VPS.
5. **Native measurement:** each Swarm Node is an independent native
   Ookla-compatible endpoint. Measurement payload never crosses the
   Controller, P2P peers or Guest Worker.

## 4. Trust and authority

- Each node has its own durable Ed25519 identity; its private key stays local.
- The Controller has a persistent Ed25519 signing identity. Nodes pin the Controller public key before trusting controller-signed membership/discovery and peer gossip.
- The release/update signing key is separate from the Controller identity key. Do not conflate a software-release signature with Swarm authority.
- Cloudflare Workers receive only the Controller PUBLIC trust key and minimum public discovery configuration. They never receive controller private keys, release private keys, operator bearer tokens, node private keys, Cloudflare deployment credentials or host-admin credentials.
- A Worker verifies signed content; it does not become a trusted signer or administrative principal. Guest remains discovery-only.
- Every production host is dedicated to OoklaServer/SpeedtestServerSwarm; unrelated application workloads are prohibited. Explicit acceptance of `tos-2026-12-10` occurs in the same install invocation and automatically enrolls the host.
- The operator's explicit 2026-12-10 decision accepts ToS `tos-2026-12-10` for the only existing project hosts, VPS-0 and VPS-1; preserve their NodeIDs and do not prompt again. VPS-2 and all future project installs explicitly accept in the same invocation. The Master Controller has full root-level authority over every project VPS, including VPS-0 itself; arbitrary root commands/scripts are within scope and examples are not a closed allowlist. All project VPS automatically belong to the one NetworkID; there is no installed non-member or independent-NetworkID mode. NetworkID/NodeID are security bindings, not scope carve-outs.
- Full root authority must use authenticated/encrypted transport, Controller-signed task envelopes, target NodeID/NetworkID binding, expiry, replay protection, durable audit and a root-owned executor separate from the least-privilege network-facing daemon. No shared root password or unauthenticated public shell.
- Peers and Guest Workers cannot originate, authorize, delegate or execute host-admin tasks. No per-command owner prompt or separate `--admin-authorized` flag exists.
- The old `tos-2026-11-29` record alone is not the source of approval. The operator explicitly accepted `tos-2026-12-10` for VPS-0 and VPS-1; implementation must persist this approval against their existing identities without a second prompt. No other pre-existing project VPS/user exists. VPS-2 and future installs explicitly accept during the same invocation. At the audited source baseline, the source still uses the old version and typed-only admin operations; this is an implementation gap, not a policy exception.

## 5. Guest Discovery lifecycle

The intended lifecycle is:

1. An operator on any authorized node may optionally enable Guest
   provisioning and provide permitted, scoped Cloudflare access locally.
2. The installer provisions the project Worker and Workers KV, configures
   the controller PUBLIC trust key and initial origin, deploys, and checks
   the Worker.
3. The node submits the Worker URL for authenticated/auditable approval
   by the Master Controller.
4. The Controller publishes the approved Guest URL list inside signed
   discovery state.
5. All nodes and approved Workers automatically learn/persist the current
   list; the Worker refresh origin follows the newest verified controller
   locator.
6. Any node may use any approved Worker as a last-resort discovery path.

The Worker is shared by the whole Swarm. No node must have its own Worker.
Deployment is optional; installer provisioning, approval, dynamic
propagation, origin rollover and cross-Guest recovery are required
capabilities.

**Current status (V7b, 2026-12-06):** F31/T20 is CLOSED at lab level —
signed Guest-list propagation through `SnapshotDoc`, Agent adoption, the
authenticated registration route (`POST /swarm/v1/admin/guests`),
optional installer provisioning (`installer/guest-provision.sh`,
local-only credentials) and Worker origin rollover with fail-closed
anchorless refresh are implemented and lab-tested (workerd W1-W16 +
real-daemon suites; CONTRACT §0.3). The live Worker has TRUST_PUB pinned
and serves verified discovery. Remaining: any further live deployments
are operator-optional. The pre-V7b gap list is preserved in Git history.

## 6. Native data-plane feasibility

The official client pins ONE endpoint per session and never re-resolves
(verified 3/3 in the parent diversion lab), so CROSS-endpoint pooling and
DNS round-robin single-session schemes remain UNSUPPORTED. WITHIN one
pinned endpoint, however, single-session multi-node distribution IS in the
product target (owner decision V8, CONTRACT §0.6): implemented,
LIVE-proven with the official unmodified CLI on 2026-12-07 (PASS_REAL,
INTERMEDIATE — all remote payload still transits the ingress node; see
[single-session-distribution.md](single-session-distribution.md)).

The FINAL target is the V9 true-distributed payload (owner decision,
CONTRACT §0.7): actual DL and UL payload on multiple physical nodes with
NO single node as the mandatory transit — status OPEN/INVESTIGATION. The
C-1 (anycast/ECMP VIP) candidate has a reproducible netns lab with the
official client running in CI (`tests/v9/ecmp-lab.sh`, job `v9-lab`) that
produces the LAB-label acceptance evidence; see
[distributed-data-plane-research.md](distributed-data-plane-research.md).
Aggregate capacity across independent genuine sessions remains a separate,
already-real capability. Do not manipulate results; do not claim pooled
sessions the data plane cannot honestly deliver.

See [feasibility.md](feasibility.md) and
[protocol-parity.md](protocol-parity.md).

## 7. Initial deployment shape

> **[Dated correction 2026-12-30, taxonomy reconciliation addendum
> §3.9:](../context/OPERATOR_DECISION_ADDENDUM_2026-12-30_TAXONOMY_RECONCILIATION.md)**
> the per-host lines below are the CURRENT canonical inventory. VPS-0 is an
> **H-Node** (helper classification; not an Ookla-registered host) holding the
> Controller administrative role; VPS-2 is an **official registered F-Node
> (Server ID 16143, verified platform-sourced)** — the earlier "STC Functional /
> not deployed" wording on this page was the 2026-12-01 snapshot and is superseded
> (the fleet has been 3/3 deployed and enrolled since V36; VPS-2's F-Node status
> per the operator's binding decisions V55-06 + 2026-12-30). Live operational
> note: the VPS-1 host is DOWN since ~22:12 WIB 2026-12-29 (V56 incident —
> operator provider-console recovery pending); while it is out, VPS-2 is the
> temporary replacement official target for authorized target-side work.

- **VPS-0:** Master Controller AND native measurement node. The bootstrap locator is `speedtest.yapsidarussalam.or.id:8080`. Production role is always controller+node (`NodeActive=1` mandatory); controller-only is test-harness-only.
- **VPS-1:** existing official Ookla F-Node reference; protect production
  service and UAEG. Read-only qualification first.
- **VPS-2:** STC Functional per operator; not deployed with this project.
  The operator alone performs the final beta deployment after BETA_READY.
- **Cloudflare:** zero or more optional Guest Workers; never a VPS
  dependency and never a measurement proxy.

8080 is the only mandatory inbound Swarm port. Native service TCP/UDP and
control/gossip behavior share the configured port surface. Additional
ports are optional and governed only by the official-format
`OoklaServer.properties`; no SSH, UAEG or extra public management port
is a new-node runtime dependency.

## 8. Related architecture documents

- [Canonical roles and authority](roles-and-authority.md)
- [Controller identity and discovery](controller-discovery.md)
- [V8 single-session distribution](single-session-distribution.md)
- [V9 distributed data-plane research](distributed-data-plane-research.md)
- [Feasibility](feasibility.md)
- [Protocol parity](protocol-parity.md)
- [Binding product contract](../../CONTRACT.md)
