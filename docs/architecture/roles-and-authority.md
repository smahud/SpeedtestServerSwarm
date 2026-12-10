# Canonical roles, entities and authority model

Status: binding architecture glossary and interpretation guide, 6 December 2026.
Normative product requirements remain in [CONTRACT.md](../../CONTRACT.md). If a prompt, report, code comment or historical document uses a conflicting term, follow CONTRACT and this document; record the discrepancy rather than silently inventing a new role.

## 1. The canonical model in one sentence

**One Master Controller on VPS-0, zero or more native Swarm Nodes on VPS hosts, and zero or more Guest Discovery Workers running on Cloudflare.**

Master Discovery is an API/service inside the Master Controller. A Guest Discovery Worker is an external Cloudflare service. Neither is a VPS node role.

## 2. Canonical vocabulary

| Term | What it is | Where it runs | What it is not |
|---|---|---|---|
| **Master Controller** | The single authority for this NetworkID: controller signer, registry, policy, membership, operator administration and locator announcements | Initially VPS-0 | Not a Guest Worker; not a second controller cluster |
| **Master Discovery** | The controller's signed bootstrap/discovery API, initially `/swarm/v1/discovery` on `speedtest.yapsidarussalam.or.id:8080` | Inside the Master Controller on VPS-0 | Not a separate VPS, node, Cloudflare Worker or independent authority |
| **Swarm Node** | An enrolled VPS/server running the native Ookla-compatible service and Swarm Agent | VPS-1, VPS-2 and later eligible hosts | Not a Cloudflare Worker |
| **Swarm Agent** | The per-node software component for enrollment, heartbeat, controller sync, P2P gossip, locator adoption and recovery | Inside each Swarm Node daemon | Not a separate server or authority |
| **Guest Discovery Worker** / **Guest Worker** | Optional Cloudflare Worker that stores and serves a bounded, controller-signed public discovery record | Cloudflare Workers infrastructure | Not a VPS, Swarm Node, controller, enrollment authority, administrator, proxy or measurement server |
| **Guest locator** | The public HTTPS URL of an approved Guest Worker | Published in signed controller discovery state | Not a node endpoint or controller locator |
| **Controller locator** | The current public API URL(s) used to reach the Master Controller | DNS/domain/IP + port 8080 | Not the cryptographic trust anchor |
| **NetworkID** | Stable identity for one Swarm network, derived from the persistent controller signer identity | Controller and signed records | Not a domain, IP, Worker URL or VPS label |
| **Trust anchor** | The pinned controller signer public key used to verify signed records | Public key distributed out-of-band to nodes/Workers | Not a private key, Cloudflare token or OS root account |

Use these names consistently. In particular, do not call a Guest Worker a “guest node”, “VPS guest”, “controller replica”, “backup controller” or “node+guest server”.

## 3. Runtime roles versus external services

The current daemon is one Go binary. Its runtime role selection is:

| Runtime role | Configuration | Behavior |
|---|---|---|
| Controller-only | `STS_ROLE=controller`; `NodeActive` absent or `0` | Runs the control plane and Master Discovery on 8080; does not advertise a native measurement candidate |
| Controller + native node | `STS_ROLE=controller` and operator explicitly adds `NodeActive=1` | Runs controller and native measurement service on the same host/8080; one controller+node member record, counted once |
| Native Swarm Node | `STS_ROLE=node` | Runs native Ookla-compatible service plus Swarm Agent; control/gossip surface shares the native 8080 listener |

`NodeActive` is absent from all default/downloaded templates and is never enabled implicitly. Malformed values fail closed.

The CLI accepts the legacy `master` alias for `controller`; canonical configuration and documentation use `controller`.

**A Guest Worker is not a daemon runtime role.** It is deployed to Cloudflare, where it runs independently of the VPS that provisioned it. One Worker may serve every authorized node in the same NetworkID. A node that provisions a Worker does not own it exclusively and does not gain controller authority.

### Legacy membership strings that must not redefine the architecture

The current source contains historical/internal membership strings such as `master` and `node+guest` in enrollment/member authorization code. Their presence does not create a Cloudflare runtime role and does not mean a Guest Worker is a VPS member. Do not use `node+guest` to describe, deploy or configure a Cloudflare Worker. Treat any use of these legacy membership labels as a source-level compatibility item to audit separately; do not silently change enrollment behavior as part of a documentation-only correction.

## 4. Authority and trust boundaries

### Master Controller

The Master Controller is the sole Swarm policy and administrative authority. It owns the persistent controller signing identity and NetworkID, issues signed discovery/membership records, controls enrollment/revocation/policy, publishes locator changes, and exposes authenticated operator administration. It also holds full root-level remote administration authority over every enrolled member host in this NetworkID, including OS/package updates, dependency repair, project/OoklaServer installation/update/configuration, systemd, project-required firewall/network changes, diagnostics, filesystem repair, recovery, reboot and rollback. It may authorize arbitrary root-level commands/scripts when required.

This authority is granted once through explicit install-time acceptance of `tos-2026-12-10`; no separate `--admin-authorized` flag or per-command owner prompt exists. Scope is limited to member hosts in this NetworkID. Tasks must be authenticated/encrypted, Controller-signed, target-bound, expiry/replay protected and audited. A root-owned executor is separate from the least-privilege network-facing daemon. No shared root password or unauthenticated public shell is permitted.

A domain/IP/TLS change is a locator change, not a new controller identity. Preserve the signer, NetworkID and node identities during ordinary migration.

### Swarm Nodes

Each node is installed only on a dedicated host with no unrelated mixed application workload; becomes a member automatically as part of the same install invocation after explicit current-ToS acceptance and verified Controller trust; owns its durable Ed25519 identity; verifies controller-signed membership/discovery; runs the isolated root-owned privileged executor; reports its endpoint and health; and exchanges verified records through bounded P2P gossip. A node never promotes itself to Controller and never gains policy, signing or host-administration authority from being a peer or provisioning a Guest.

A valid installation cannot remain standalone, pending-unenrolled or optionally unenrolled. Measurement eligibility is separate from membership.

### Guest Discovery Workers

A Guest Worker:

- runs on Cloudflare, not on the VPS;
- receives only the public controller trust key and the minimum configuration needed to retrieve/cache discovery;
- verifies the controller signature before accepting a record as trusted;
- stores the last-known-good discovery record in Workers KV when the KV binding is configured;
- serves discovery and health endpoints only;
- may accept republication of an already controller-signed record;
- has no controller private key, node identity, operator bearer, Cloudflare deployment token, root credential, membership policy or maintenance capability.

The Worker is a cache/courier, not a deputy administrator. It cannot create or alter controller-signed information, enroll/revoke/promote nodes, issue commands, change policy or carry measurement payload.

**Important implementation distinctions:** the Worker validates the
controller signature on a record sent to `POST /publish`; it does not
authenticate the publishing HTTP caller as a particular Swarm NodeID. A
valid public signed record can therefore be republished by a caller who
possesses it. This is content authenticity, not per-node identity
authorization, and grants no administrative privilege.

**Current status (V7b, 2026-12-06):** the origin-refresh path is CLOSED
to the fail-closed target — without the pinned anchor nothing is cached or
served as trusted; with the anchor, refresh and publish enforce
signature + NetworkID + freshness + expiry + monotonic locator revision
(W1-W16 on real workerd). The Agent Guest consumer enforces the same
policy before adopting `master_api`, and the approved Guest list travels
inside the controller-SIGNED snapshot. The earlier weaker-refresh
description is preserved in Git history as the pre-V7b audit state.

## 5. How Guest provisioning is intended to work

Any authorized node's operator may choose to provision or associate a Guest Worker using that operator's own appropriately scoped Cloudflare credentials and permission. This is a deployment convenience, not a new Swarm role.

Target workflow:

1. The installer offers an optional Guest Discovery provisioning path.
2. If the operator enables it and supplies permitted Cloudflare access locally, the installer creates/configures the Worker and its Workers KV binding, deploys the project-owned Worker code, pins the controller **public** trust key, sets the initial controller origin and verifies health.
3. The node submits the resulting Worker URL for authenticated, auditable approval by the Master Controller.
4. The Controller publishes the approved Guest locator list inside its signed discovery state.
5. Every node and approved Worker learns and persists the current list through signed discovery and P2P propagation; no per-node manual `.env` edits are required.
6. Any node may use any approved Guest URL as a last-resort discovery path.

The Worker is shared by the whole Swarm; it is not bound to the provisioning node. Several independent Workers may exist for resilience. Deployment is optional, but installer integration, trust validation, propagation and no-CF behavior are mandatory product capabilities.

**Current implementation status (V7b, 2026-12-06):** the target workflow
is CLOSED at lab level — optional installer-driven provisioning
(`installer/guest-provision.sh`, credentials stay local), authenticated/
auditable Controller registration (`POST /swarm/v1/admin/guests`),
automatic signed Guest-list propagation to every node, origin rollover
to the newest VERIFIED controller locator and full consumer validation
are implemented and lab-tested (workerd W1-W16 + real-daemon suites).
`STS_GUEST_URLS`/`STS_GUEST_BOOTSTRAP` remain as bootstrap/fallback seeds
only. Live deployment of additional Workers is operator-optional; the
deployed live Worker has TRUST_PUB pinned. Do not claim live deployments
beyond the recorded ones without evidence.

## 6. Data-plane boundary

- Native Ookla measurement sessions are served by native Swarm Nodes.
- Master Controller, P2P peers and Guest Workers do not relay measurement
  payload AS AUTHORITY; Guest Discovery is control-plane/bootstrap
  metadata only.
- Single-session multi-node distribution WITHIN one pinned endpoint is in
  the product target (CONTRACT §0.6): implemented and live-proven
  (PASS_REAL, 2026-12-07) as an INTERMEDIATE ingress-relay implementation
  where a native-node ingress relays measurement connections to backends.
  The FINAL target (CONTRACT §0.7: actual DL/UL payload on multiple
  physical nodes, no single-node payload-transit bottleneck) is OPEN —
  see distributed-data-plane-research.md.
- Cross-endpoint and DNS round-robin single-session schemes remain
  unsupported; no unsupported aggregation is claimed beyond §0.6/§0.7.
- Official, unmodified Ookla clients remain the acceptance standard.

## 7. Host administration and consent boundary

Every member host must be dedicated to OoklaServer/SpeedtestServerSwarm, with no unrelated mixed application workload. The OS and strictly necessary management/security/monitoring/backup/recovery infrastructure are permitted. The current approved ToS target is `tos-2026-12-10`.

By accepting the ToS during the same installation invocation, the owner delegates full root-level remote OS administration to the Master Controller for as long as the host remains a member of this NetworkID. This includes system/package updates, dependency management, project and OoklaServer updates, configuration, systemd, project-required firewall/network changes, diagnostics, repair, recovery, reboot, rollback and arbitrary root-level commands/scripts required for those tasks. No separate `--admin-authorized` flag or per-command owner prompt exists.

This is not permission to administer non-member hosts or unrelated networks. Only the Master Controller may originate tasks. Peers and Guest Workers cannot issue, relay as authority or execute host-admin tasks.

The implementation must use authenticated/encrypted transport, Controller-signed task envelopes, target NodeID/NetworkID binding, expiry and replay protection, durable audit, protected output and a root-owned local executor separated from the least-privilege network-facing daemon. No shared root password or unauthenticated public shell is permitted. Security boundaries protect full root authority; they do not reduce it to typed-only operations.

The previous `tos-2026-11-29` consent did not authorize this expanded privilege. Existing hosts must explicitly accept `tos-2026-12-10` through the migration flow before the executor is enabled. The current source still uses the old consent version and typed-only maintenance; that is a P0 implementation gap, not the target contract.

UAEG may remain as protected management infrastructure, but it is not a runtime dependency and is not the only permitted Controller maintenance channel.

## 8. Non-negotiable wording rules for future agents

1. Say **Master Controller on VPS-0**, not “Guest controller”.
2. Say **Master Discovery API served by the Controller**, not “another discovery VPS”.
3. Say **Swarm Node on a VPS**, not “Guest node”.
4. Say **Guest Discovery Worker on Cloudflare**, not “node+guest server”.
5. Describe Guest as optional, shared, discovery-only infrastructure with zero administrative authority.
6. Distinguish current code from target behavior. In particular, installer-driven Cloudflare provisioning, dynamic Guest propagation and automatic origin rollover are not complete merely because Worker source/tests exist. (Pre-V7b caution; F31/T20 closed at lab level by V7b — the LIVE Worker is deployed, TRUST_PUB pinned and verified. Keep the rule: source/tests alone are never proof of a LIVE deployment.)
7. Full Controller root-level administration is an operator-approved mandatory P0 requirement as of 2026-12-10; do not describe it as withdrawn or optional. Implement it only within the enrolled NetworkID and the secure execution controls above.
8. If a prompt or historical note conflicts with this glossary or CONTRACT, stop and correct the documentation/prompt before implementing the disputed behavior.

## 9. Related binding documents

- [CONTRACT.md](../../CONTRACT.md)
- [README.md](../../README.md)
- [Controller identity and discovery](controller-discovery.md)
- [Security policy](../../SECURITY.md)
- [Agent entry point](../context/START_HERE.md)
- [Current state](../context/CURRENT_STATE.md)
