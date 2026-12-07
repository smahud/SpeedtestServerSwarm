# Architecture and trust model

Status: canonical architecture summary, 7 December 2026 (V9/V10 update:
data-plane §6, trust bootstrap). The binding
requirements are in [CONTRACT.md](../../CONTRACT.md). Canonical entity and
authority definitions are in [roles-and-authority.md](roles-and-authority.md).
This document distinguishes the intended architecture from current
implementation gaps; it is not a readiness claim.

## 1. Canonical topology

**VPS-0 is the Master Controller and first native Swarm Node (one host, one member record); VPS-1 is an external reference/backend unless signed membership proves enrollment; VPS-2 is not deployed and is the next intended native Swarm Node; zero or more shared Cloudflare Guest Discovery Workers.**

- **Master Controller + first Swarm Node (VPS-0):** the sole Swarm policy/administrative authority AND the first native measurement member. It owns the persistent controller signing identity, NetworkID, registry, membership/revocation state and operator control surface, while its native plane participates as one member. Count the host once.
- **Master Discovery:** the signed `/swarm/v1/discovery` API served by
  the Master Controller on VPS-0. It is a controller endpoint, not another
  VPS, Worker or authority.
- **Additional Swarm Node (VPS-2 and later eligible VPS):** runs the native Ookla-compatible measurement service and per-node Swarm Agent. VPS-1 is an external protected reference/backend unless signed registry evidence independently proves enrollment.
- **Swarm Agent:** the daemon component that enrolls, heartbeats, syncs,
  gossips verified state and recovers controller/peer locators.
- **Guest Discovery Worker (Cloudflare):** optional external cache/courier
  for controller-signed public discovery records. It is not a VPS node,
  daemon role, controller replica, administrator or measurement endpoint.
  A Worker provisioned from any authorized node is shared by the whole
  NetworkID, not owned exclusively by that node.

## 2. Runtime roles and deployment

One Go executable (`cmd/speedtestserver`) supports the runtime roles through configuration. VPS-0's required project mode is `controller+node` (`STS_ROLE=controller`, `NodeActive=1`), counted once:

| Runtime role | Configuration | Behavior |
|---|---|---|
| Controller-only | `STS_ROLE=controller`; `NodeActive` absent/0 | Control plane and Master Discovery on 8080; no native measurement candidate |
| Controller + native node | `STS_ROLE=controller` and operator-added `NodeActive=1` | Controller and native measurement service share the host/8080; one member record |
| Native Swarm Node | `STS_ROLE=node` | Native measurement service plus Swarm Agent and peer/gossip surface |

`NodeActive` is absent from every default/downloaded template and must never be enabled implicitly. The operator explicitly sets it on VPS-0; controller-only is a generic supported mode, not the target VPS-0 topology. The CLI's legacy `master` alias maps to
canonical `controller`. A Cloudflare Guest Worker is not a daemon role.

The current membership schema contains historical/internal role strings
including `master` and `node+guest`. Those strings do not instantiate a
Cloudflare Worker and must not be used to describe or configure one.
Treat their source-level cleanup/compatibility as a separate audited code
task; do not silently change enrollment semantics in documentation work.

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

- Each node has its own durable Ed25519 identity; its private key stays
  local.
- The Controller has a persistent Ed25519 signing identity. Nodes pin
  the controller public key out-of-band (`STS_TRUST_PUB`) before trusting
  controller-signed membership/discovery and peer gossip.
- The release/update signing key is separate from the controller identity
  key. Do not conflate a software-release signature with Swarm authority.
- The current controller signer is the online anchor. The offline
  root-of-trust hierarchy and mutual client-certificate control transport
  remain documented gaps; do not claim they are complete.
- Cloudflare Workers receive only the controller PUBLIC trust key and
  minimum public discovery configuration. They never receive controller
  private keys, release private keys, operator bearer tokens, node private
  keys, Cloudflare deployment credentials or host-admin credentials.
- A Worker verifies signed content; it does not become a trusted signer or
  administrative principal. Current `POST /publish` validates the
  controller-signed record, not the publishing caller's NodeID.
- Controller maintenance is the current bounded typed action set
  (`drain|resume|restart|repair|diagnostic`) with explicit optional
  `--admin-authorized` consent. This is not general OS-root access.
  General host administration, if needed, remains on a separate legitimate
  owner-provisioned channel outside the public Swarm protocol. No generic
  remote shell or arbitrary peer/Guest command execution.
- Dedicated-host declaration and explicit, durable, versioned, revocable
  ToS consent remain mandatory. The current source-matched ToS version is
  `tos-2026-11-29`.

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

- **VPS-0:** live Master Controller AND first native Swarm Node; one member record counted once. The bootstrap locator is `speedtest.yapsidarussalam.or.id:8080`. Current recorded live configuration uses `NodeActive=1`; never describe VPS-0 as outside the Swarm.
- **VPS-1:** existing official Ookla F-Node reference/static V8 backend; protect production service and UAEG. It is not a Swarm member absent current signed registry evidence. Read-only qualification first.
- **VPS-2:** STC Functional per operator; NOT deployed anywhere with this project and NOT enrolled. It is the next intended new Swarm Node; operator performs the clean deployment after release gates.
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
