> **BINDING OPERATOR CORRECTION — 2026-12-09:** This document is subordinate to [OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md](OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md). All earlier statements below that describe manual per-node approval, optional/standalone membership, VPS-1 as external/read-only/static backend, typed-maintenance-only Controller access, optional Guest-only cache, or lack of root-equivalent Controller authority are superseded and must not guide implementation. Current binding rule: install + explicit ToS acceptance automatically joins every project VPS/server to the Swarm; decline aborts. Controller has full root-equivalent remote administration authority over all accepted members. VPS-0 is Controller + native node; VPS-1 is official F-Node + native node + Guest provisioner; VPS-2 and later installs auto-join. Guest is a shared signed metadata/discovery bridge. One official-client session to VPS-1 must eventually receive direct DL and UL payload from multiple physical nodes without a mandatory single-node payload relay. See amendment for complete semantics. This notice establishes precedence; it does not falsely claim that all detailed text below has already been rewritten.

---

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

The Master Controller is the sole Swarm policy and administrative authority. It:

- owns the persistent controller signing identity and NetworkID;
- issues controller-signed discovery and membership records;
- controls enrollment policy, membership, revocation and approved Guest locator lists;
- publishes signed controller-locator changes;
- exposes authenticated operator administration and the bounded, typed maintenance operations currently implemented by the project.

A domain/IP/TLS change is a locator change, not a new controller identity. Preserve the signer, NetworkID and node identities during ordinary migration.

### Swarm Nodes

Each node:

- owns its own durable Ed25519 identity and private key;
- enrolls only after explicit, durable, versioned owner consent;
- verifies controller-signed membership/discovery before applying it;
- reports its own endpoint and health;
- exchanges verified records through bounded P2P gossip;
- never promotes itself to controller and never gains policy/signing authority from being a peer or from provisioning a Guest.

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

A dedicated host and explicit, durable, versioned, revocable owner consent are required for managed participation. The current ToS version is `tos-2026-11-29`, matching `internal/swarm.ToSVersion`.

The Swarm's controller authority is not equivalent to unrestricted OS-root access:

- Controller-originated project maintenance uses the authenticated, signed, bounded typed operations implemented by the product (drain, resume, restart, repair, diagnostic), with explicit `--admin-authorized` consent for the typed administration capability.
- This consent does not grant general root-equivalent access to the host.
- General host administration, if required, remains on a separate legitimate owner-provisioned and authenticated administration channel outside the public Swarm protocol. Existing UAEG access is protected and is not a runtime dependency for new nodes.
- No generic remote shell, arbitrary command execution, shared root password or peer/Guest command authority is part of the Swarm contract.
- The native network-facing daemon remains least-privilege.

The cryptographic “root of trust” and an operating-system “root account” are different concepts. A root signing key is a cryptographic trust concept; it does not grant a controller OS-root access to a VPS.

## 8. Non-negotiable wording rules for future agents

1. Say **Master Controller on VPS-0**, not “Guest controller”.
2. Say **Master Discovery API served by the Controller**, not “another discovery VPS”.
3. Say **Swarm Node on a VPS**, not “Guest node”.
4. Say **Guest Discovery Worker on Cloudflare**, not “node+guest server”.
5. Describe Guest as optional, shared, discovery-only infrastructure with zero administrative authority.
6. Distinguish current code from target behavior. In particular, installer-driven Cloudflare provisioning, dynamic Guest propagation and automatic origin rollover are not complete merely because Worker source/tests exist. (Pre-V7b caution; F31/T20 closed at lab level by V7b — the LIVE Worker is deployed, TRUST_PUB pinned and verified. Keep the rule: source/tests alone are never proof of a LIVE deployment.)
7. Never introduce mandatory root-equivalent controller access or a new ToS version without an explicit, dated operator decision and matching source/test migration.
8. If a prompt or historical note conflicts with this glossary or CONTRACT, stop and correct the documentation/prompt before implementing the disputed behavior.

## 9. Related binding documents

- [CONTRACT.md](../../CONTRACT.md)
- [README.md](../../README.md)
- [Controller identity and discovery](controller-discovery.md)
- [Security policy](../../SECURITY.md)
- [Agent entry point](../context/START_HERE.md)
- [Current state](../context/CURRENT_STATE.md)
