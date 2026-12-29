# Canonical roles, entities and authority model

Status: binding architecture glossary and interpretation guide, reconciled to operator-approved P0 Constitution v1.2 on 10 December 2026.
Normative product requirements remain in [CONTRACT.md](../../CONTRACT.md). If a prompt, report, code comment or historical document uses a conflicting term, follow CONTRACT and this document; record the discrepancy rather than silently inventing a new role.

## 1. The canonical model in one sentence

**One Master Controller on VPS-0, zero or more native Swarm Nodes on VPS hosts, and zero or more Guest Discovery Workers running on Cloudflare.**

Master Discovery is an API/service inside the Master Controller. A Guest Discovery Worker is an external Cloudflare service. Neither is a VPS node role.

## 2. Canonical vocabulary

> **[V55 addendum 2026-12-29 — node CLASSIFICATION overlay (does not change the runtime
> role model above):](../context/OPERATOR_DECISION_ADDENDUM_2026-12-29_V55_FINAL_ARCHITECTURE_LOCK.md)**
> alongside the runtime roles, hosts carry a separate CLASSIFICATION dimension:
> **F-Node** = an officially registered Ookla Speedtest host (own registration + verified
> Server ID + registered endpoint; VPS-1 = Server ID 75239, VPS-2 = Server ID 16143 —
> both verified read-only 2026-12-29; future F-Nodes supported generically; official
> registration grants NO automatic controller authority), **STC-Node** = the project's
> test-candidate classification, **H-Node** = helper-only member (needs no official
> registration to help when legitimately eligible), **E-Node** = historical edge
> classification (Cloudflare Workers stay metadata-only; never measurement payload
> relays). Classification, administrative role (`controller+node` / `node`), membership,
> official registration, reachability and measurement eligibility are SEPARATE dimensions
> and must not be conflated. No new administrative roles are created for F/STC/H/E.
>
> **[V55c addendum 2026-12-29 — the canonical node model MATRICES are now binding
> verbatim:](../context/OPERATOR_DECISION_ADDENDUM_2026-12-29_NODE_MODEL_ADDITION.md)**
> §3.7 classification matrix (F-Node = official registration + verified Server ID +
> registered endpoint; STC/H nodes need none to HELP when legitimately eligible;
> E-Node = historical, no measurement-payload role) · §3.8 classification vs
> administrative role (administrative authority NEVER derives from classification;
> one Master Controller: VPS-0; Guest Discovery never a controller/trust
> authority/measurement worker) · §3.9 assistance matrix (any eligible member may
> assist any official F-Node target; measurement-payload relay FORBIDDEN for
> everyone) · §3.10 inventory + per-field registration-verification discipline ·
> §3.11 state/eligibility (ONLINE/REACHABLE/heartbeat/tunnel success never imply
> SERVING_ELIGIBLE; eligibility per-direction) · §3.12 promotion (genuine external
> Ookla approval only) and generalized ADDITIVE acceptance scenarios. No
> per-classification product/protocol/installer/Swarm forks (§3.12-E).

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

The current daemon is one Go binary. The production runtime roles are:

| Production role | Configuration | Behavior |
|---|---|---|
| Controller + native node | `STS_ROLE=controller`, `NodeActive=1` mandatory | Master Controller and native measurement service share VPS-0/8080; exactly one controller+node member record |
| Native Swarm Node | `STS_ROLE=node` | Native Ookla-compatible service, Swarm Agent, P2P and privileged executor |
| Guest Worker | Cloudflare deployment | External shared discovery-only service; not a daemon role or VPS member |

Controller-only is test-harness-only. It is not a production install or membership role. The previous absent/0 = controller-only behavior is legacy and must be removed from production templates/installers. A production configuration with `NodeActive` absent or 0 is invalid; VPS-0 must always be controller+node.

The CLI accepts the legacy `master` alias for `controller`; canonical configuration and documentation use `controller`.

A Guest Worker runs independently on Cloudflare and may serve every authorized node in the same NetworkID. A node that provisions a Worker does not own it exclusively and does not gain controller authority.

## 4. Authority and trust boundaries

### Master Controller

The Master Controller is the sole Swarm policy and administrative authority. It owns the persistent controller signing identity and the single canonical project NetworkID, issues signed discovery/membership records, controls automatic enrollment/revocation/policy, publishes locator changes, and exposes authenticated operator administration. It holds full root-level administration authority over every project VPS: VPS-0 itself, VPS-1, VPS-2 when deployed and every future project node. Its authority includes OS/package updates, dependency repair, project/OoklaServer installation/update/configuration, systemd, firewall/network changes, diagnostics, filesystem repair, recovery, reboot, rollback and arbitrary root-level commands/scripts. The examples are not a closed allowlist.

The operator has explicitly approved `tos-2026-12-10` for the only two existing project hosts, VPS-0 and VPS-1; their existing durable NodeIDs must be preserved and their accepted consent persisted without another prompt. VPS-2 and all future project installs require same-invocation acceptance before mutation. Every project VPS is automatically a native member; there is no installed non-member state, standalone mode or second independent NetworkID. No separate `--admin-authorized` flag or per-command owner prompt exists. NetworkID + target NodeID are cryptographic task-binding checks, not opt-in or scope carve-outs. Tasks must be authenticated/encrypted, Controller-signed, expiry/replay protected and audited. A root-owned executor is separate from the least-privilege network-facing daemon. No shared root password or unauthenticated public shell is permitted.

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

The operator's explicit 2026-12-10 approval covers existing VPS-0 and VPS-1; every future install accepts the ToS in the same invocation. This delegates full root-level remote OS administration to the Master Controller on every project VPS, including VPS-0 self-administration. This includes system/package updates, dependency management, project and OoklaServer updates, configuration, systemd, firewall/network changes, diagnostics, repair, recovery, reboot, rollback and arbitrary root-level commands/scripts; the list is illustrative, not a closed allowlist. No separate `--admin-authorized` flag or per-command owner prompt exists.

The project defines one fleet and no project-installed non-member VPS or independent NetworkID. NetworkID and target NodeID binding reject forged or foreign tasks; they do not exclude any VPS in the project. This host delegation does not grant Cloudflare account credentials or authority over unrelated external infrastructure. Only the Master Controller may originate tasks. Peers and Guest Workers cannot issue, relay as authority or execute host-admin tasks.

The implementation must use authenticated/encrypted transport, Controller-signed task envelopes, target NodeID/NetworkID binding, expiry and replay protection, durable audit, protected output and a root-owned local executor separated from the least-privilege network-facing daemon. No shared root password or unauthenticated public shell is permitted. Security boundaries protect full root authority; they do not reduce it to typed-only operations.

The old `tos-2026-11-29` record alone is not the source of approval. The operator explicitly accepted `tos-2026-12-10` for VPS-0 and VPS-1 on 2026-12-10; implementation must persist those approved records against the existing identities without another prompt. No other pre-existing project host/user exists. The current source still uses the old consent version and typed-only maintenance; that is a P0 implementation gap, not a policy exception.

UAEG may remain as protected management infrastructure, but it is not a runtime dependency and is not the only permitted Controller maintenance channel.

## 8. Non-negotiable wording rules for future agents

1. Say **Master Controller on VPS-0**, not “Guest controller”.
2. Say **Master Discovery API served by the Controller**, not “another discovery VPS”.
3. Say **Swarm Node on a VPS**, not “Guest node”.
4. Say **Guest Discovery Worker on Cloudflare**, not “node+guest server”.
5. Describe Guest as optional, shared, discovery-only infrastructure with zero administrative authority.
6. Distinguish current code from target behavior. In particular, installer-driven Cloudflare provisioning, dynamic Guest propagation and automatic origin rollover are not complete merely because Worker source/tests exist. (Pre-V7b caution; F31/T20 closed at lab level by V7b — the LIVE Worker is deployed, TRUST_PUB pinned and verified. Keep the rule: source/tests alone are never proof of a LIVE deployment.)
7. Full Controller root-level administration is an operator-approved mandatory P0 requirement as of 2026-12-10; do not describe it as withdrawn or optional. Implement it for every project VPS using the single canonical NetworkID and secure execution controls above; do not invent non-member or multiple-NetworkID project modes.
8. If a prompt or historical note conflicts with this glossary or CONTRACT, stop and correct the documentation/prompt before implementing the disputed behavior.

## 9. Related binding documents

- [CONTRACT.md](../../CONTRACT.md)
- [README.md](../../README.md)
- [Operator Decision Addendum 2026-12-29 — canonical node model addition (classification/role/assistance/inventory/eligibility matrices)](../context/OPERATOR_DECISION_ADDENDUM_2026-12-29_NODE_MODEL_ADDITION.md)
- [Controller identity and discovery](controller-discovery.md)
- [Security policy](../../SECURITY.md)
- [Agent entry point](../context/START_HERE.md)
- [Current state](../context/CURRENT_STATE.md)
