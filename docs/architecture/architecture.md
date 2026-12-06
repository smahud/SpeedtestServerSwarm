# Architecture and trust model

Status: canonical architecture summary, 6 December 2026. The binding
requirements are in [CONTRACT.md](../../CONTRACT.md). Canonical entity and
authority definitions are in [roles-and-authority.md](roles-and-authority.md).
This document distinguishes the intended architecture from current
implementation gaps; it is not a readiness claim.

## 1. Canonical topology

**One Master Controller, many native Swarm Nodes, zero or more Cloudflare
Guest Discovery Workers.**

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

One Go executable (`cmd/speedtestserver`) supports the canonical runtime
roles through configuration:

| Runtime role | Configuration | Behavior |
|---|---|---|
| Controller-only | `STS_ROLE=controller`; `NodeActive` absent/0 | Control plane and Master Discovery on 8080; no native measurement candidate |
| Controller + native node | `STS_ROLE=controller` and operator-added `NodeActive=1` | Controller and native measurement service share the host/8080; one member record |
| Native Swarm Node | `STS_ROLE=node` | Native measurement service plus Swarm Agent and peer/gossip surface |

`NodeActive` is absent from every default/downloaded template and must
never be enabled implicitly. The CLI's legacy `master` alias maps to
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

**Current gap:** the Worker source and workerd/KV tests exist, but the
normal installer does not provision Cloudflare resources or register the
Worker URL. Controller `STS_GUEST_URLS` and node
`STS_GUEST_BOOTSTRAP` remain static configuration. Guest locators are
present in `DiscoveryDoc` but not yet propagated through `SnapshotDoc`
and all Agent/P2P ingress paths. Worker origin remains configured through
`SWARM_ORIGIN`. Origin refresh may serve an unverified record without
TRUST_PUB; with an anchor it does not yet enforce full NetworkID/freshness/
monotonicity/revocation, and the Agent consumer lacks full
NetworkID/freshness/expiry/revision checks. These are open F31/T20
requirements; do not describe the target lifecycle as implemented.

## 6. Native data-plane feasibility

Single-session multi-VPS aggregation is unsupported for the official CLI,
which selects one endpoint per test. The real cooperative capability is
aggregate capacity across independent genuine sessions served by different
eligible native nodes, subject to actual official client selection and
platform behavior. Do not relay payload through the Controller, peers or
Guest; do not manipulate results or claim unsupported pooling.

See [feasibility.md](feasibility.md) and
[protocol-parity.md](protocol-parity.md).

## 7. Initial deployment shape

- **VPS-0:** intended Master Controller and Master Discovery host. The
  bootstrap locator is `speedtest.yapsidarussalam.or.id:8080`. Controller
  is controller-only unless the operator explicitly adds
  `NodeActive=1`.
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
- [Feasibility](feasibility.md)
- [Protocol parity](protocol-parity.md)
- [Binding product contract](../../CONTRACT.md)
