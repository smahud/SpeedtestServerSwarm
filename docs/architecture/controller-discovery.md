# Controller identity, mutable discovery and force re-announcement

Status: binding target, operator clarification 2026-12-06. Read with
[CONTRACT.md §0.2](../../CONTRACT.md) and the implementation status below.
This document defines behavior; it does NOT claim that the current source
already implements every item. The canonical entity glossary is
[roles-and-authority.md](roles-and-authority.md).

> **V44 reconciliation (2026-12-25, operator addendum
> [OPERATOR_DECISION_ADDENDUM_2026-12-25_V44_CONTROLLER_LOCATOR.md](../context/OPERATOR_DECISION_ADDENDUM_2026-12-25_V44_CONTROLLER_LOCATOR.md)):**
> the bootstrap/canonical locator is VPS-0's own domain
> (`speedtest.yapsidarussalam.or.id:8080`, the value already named in
> CONTRACT §0.2.1 and §1 below). The V19-era "canonical live locator"
> `controller.lumajangnetworks.my.id:8080` — a VPS-1-zone hostname that
> stood in the templates/installer/live fleet from 2026-12-13 and was
> diagnosed by V43 — is SUPERSEDED and must not appear as a Controller
> locator anywhere. A second custom Controller domain and additional
> Controller DNS records are forbidden; locator changes travel the signed
> announcement path below (operator announce → Guest/publication → nodes
> converge without per-node edits). The announcement lease is additionally
> kept fresh by the V44 controller lease-keeper
> (`StartAnnouncementLeaseKeeper`: when the remaining lease drops below
> 1/4 of the 7-day lease, the controller force-re-announces the SAME
> locator — revision advances, fresh lease, full preflight/persist/push/
> publish — so the recovery paths never rot on a healthy controller).

## 0. Canonical entities involved in discovery

- **Master Controller:** the sole authority, initially on VPS-0.
- **Master Discovery:** the signed `/swarm/v1/discovery` endpoint served by
  that Controller. It is not a second VPS or separate authority.
- **Swarm Node:** a VPS running the native measurement service and Agent.
- **Guest Discovery Worker:** an optional Cloudflare Worker, running outside
  the VPS fleet.
  (Reconciled 2026-12-12: install-time optionality is preserved; the baseline production topology includes at least one approved Guest Discovery Worker per Architecture Constitution §6.1 — the live Worker is deployed and TRUST_PUB-pinned.)
  It is not a node, member VPS, controller replica or
  administrative role.
- **Guest locator:** an approved Worker URL shared by all nodes in the
  same NetworkID. The node that provisions it does not own it exclusively.

The canonical topology is one Controller, many native nodes, and zero or
more shared Cloudflare Workers. A Guest Worker caches/serves signed public
discovery only; it never controls a node or relays measurement traffic.

## 1. The key distinction: identity is not an address

The swarm must never confuse the Controller's cryptographic identity with
the network address used to reach it.

| Term | Meaning | Can it change during ordinary migration? |
|---|---|---|
| NetworkID / Controller identity | Stable identity derived from the persistent controller signing key; the current trust anchor pinned by nodes | NO |
| Trust anchor | Controller signer public key/fingerprint delivered out-of-band and used to verify signed records | NO for an address change; key rotation is a separate root-authorized ceremony |
| Bootstrap seed | Initial locator configured at install, currently `speedtest.yapsidarussalam.or.id:8080` | YES; it is a seed, not an immutable authority |
| Canonical controller locator | Current preferred API endpoint, e.g. `https://speedtest.yapsidarussalam.or.id:8080` | YES, by signed monotonic announcement |
| Fallback locator(s) | Additional currently valid controller API URLs/IPs retained during migration | YES, by signed announcement |
| Guest locator(s) | Optional Cloudflare Worker discovery URLs for this NetworkID | YES, through signed discovery update |
| Membership revision | Version of member registry changes | Independent of locator migration |
| Locator revision | Monotonic version of controller address/endpoint state | Advances whenever locator state is changed or force-reannounced |

The current domain remains the initial bootstrap/canonical locator until
the operator changes it. A future domain or public IP change MUST NOT
create a new NetworkID, regenerate node identities, replace the controller
signer, or require manual re-enrollment of the whole swarm.

A controller key compromise/rotation is NOT a normal locator migration.
It requires a separately authorized cryptographic trust-anchor transition
and revocation procedure. “Root of trust” here means a cryptographic
authority, not OS-root access to a VPS. Never silently trust a new key
because it appeared at a new IP or domain.

## 2. Signed controller locator announcement

The controller publishes one authenticated, signed, network-scoped
announcement containing at least:

- NetworkID and controller signer/key identity;
- monotonically increasing `locator_revision` (separate from membership
  revision);
- canonical primary controller API URL and a bounded list of fallback URLs;
- optional previous locator(s) with a bounded migration/grace period;
- issued-at, expiry/lease and publication metadata;
- current approved Guest locator list and its revision.

The controller signs the exact canonical payload with its existing
persistent controller key. The durable locator state is written atomically
and made durable BEFORE the announcement is exposed or an acknowledgement
is counted. It must survive service restart and reboot. A locator-only
change must create a new locator revision even when no member joins/leaves
and membership revision does not change.

Consumers accept an announcement only when all checks pass:
1. signature verifies against the already pinned controller anchor;
2. NetworkID and controller identity match the enrolled swarm;
3. locator revision is strictly newer, or is byte-identical/idempotent at
   the same revision; same-revision conflict and rollback are rejected;
4. endpoint scheme, host, port, DNS result, redirect and SSRF policy pass;
5. issued-at/expiry/lease and revocation rules pass;
6. durable local persistence succeeds before reporting applied/acknowledged.

An announcement from another NetworkID is a different swarm, not a peer
update. Cross-network federation is not implicit and requires a separate
explicit trust design and operator approval.

## 3. Manual controller rediscovery / force announcement

The controller is the only authority allowed to originate a new
controller-locator announcement. The controller operator needs a manual
action in the controller dashboard, labelled clearly, for example:

**Change / Re-announce Controller Locator**

The minimal operator workflow is:

1. Operator enters or selects the new canonical endpoint and optional
   fallback endpoint(s), or chooses “force re-announce current endpoint”.
2. Controller validates syntax/policy and performs a bounded preflight:
   the endpoint must resolve to an allowed public address, reach the real
   controller health/discovery surface, present the expected TLS identity
   where TLS is configured, and serve a signed document with the SAME
   NetworkID and signer. Do not rely on HTTP redirects.
3. Operator confirms the change. The controller persists the new locator
   state, increments `locator_revision`, signs the announcement, and
   records a durable audit event.
4. Controller publishes the signed announcement to its configured Guest
   workers and pushes it to reachable known swarm peers using bounded
   concurrency/retries. It does not require an O(N²) full mesh.
5. Every receiving node verifies, persists and acknowledges the new
   locator revision. Nodes then propagate the verified envelope through
   their existing bounded P2P anti-entropy/gossip paths. This is the
   transitive “one node tells its peers, their peers tell their peers”
   propagation, including sparse chains.
6. Guest workers keep the last-known-good signed announcement and serve
   it to nodes that have lost their direct controller and peer paths.
7. Dashboard reports the revision, timestamp, current endpoint, health,
   Guest publication result, known member count, acknowledgements,
   stale/offline/unknown members and retry status. Never claim every
   member has applied the update when only a subset has acknowledged it.

This is a control-plane announcement, not an unbounded network scan and
not a request for every node to be configured manually. It must not require
editing every node's `.env` after initial bootstrap.

The repository has controller APIs and the operator locator-announcement
surface (V7b, 2026-12-06): `POST /swarm/v1/admin/discovery/announce` plus
`GET /swarm/v1/admin/discovery/status`, both operator-bearer-authenticated,
running LIVE on VPS-0. There is still NO dashboard UI (by scope decision —
the smallest secure controller-only API surface was implemented instead of
a dashboard); if a dashboard is ever added it must reuse the same secure
operator authentication model with CSRF protection and must never place
bearer tokens in page source, URLs, localStorage or logs. Do not build a
large SPA or unrelated dashboard.

If the old domain is already unreachable, the operator must access the
controller via a known new public IP/domain or a trusted local/SSH tunnel
and perform the action there. A dashboard on an unreachable old address
cannot broadcast by magic. Keep the old locator serving during a migration
grace period when possible; do not depend on redirects.

## 4. Node behavior: all ingress paths update the active locator

A node must apply the same verified locator state whether it arrives via:

- direct enroll response;
- controller heartbeat response;
- controller sync response;
- inbound P2P gossip request;
- outbound P2P gossip response;
- Guest Discovery bootstrap/recovery;
- controller re-announce push.

Every path must update BOTH the verified gossip snapshot and the Agent's
active locator state. It is not sufficient to update only the Gossiper's
cached envelope. The node atomically persists the current primary,
fallbacks and locator revision, then includes the applied locator revision
in its signed heartbeat/gossip acknowledgement.

A peer may relay a controller-signed announcement but may never author,
alter, downgrade or revoke it. The controller remains the sole policy and
administrative authority. The native measurement service and peer gossip
continue during controller outage; no node promotes itself to controller.

Nodes prefer the newest verified canonical locator, then its verified
fallback list, then the original configured seed as a last-resort bootstrap.
The configured seed is not allowed to override a newer signed locator.
Endpoint health is measured separately from signature validity: a valid
signed locator may be temporarily unreachable. Preserve the last-known-good
record and report the controller as suspect/offline rather than erasing it.

## 5. Controller online/offline state

“Online” is an observed state, not a claim inside a stale cached document.
Track at least:

- last successful controller health response;
- last successful signed discovery/snapshot verification;
- last known locator revision;
- last successful peer/Guest observation;
- time since last controller lease/heartbeat;
- current status: online, suspect, offline or unknown.

A Guest serving a cached signed record proves that the record was once
valid; it does NOT prove the controller is currently online. Include
fetched-at / last-origin-success / age metadata and enforce a bounded
staleness lease. After expiry, show stale/unknown and fail closed for
controller administration while allowing already-running native service
and permitted peer discovery to continue.

The dashboard must distinguish:
- controller reachable and signature-valid;
- controller unreachable but valid last-known-good locator exists;
- Guest reachable with fresh/cached data;
- Guest data stale or absent;
- member has applied locator revision;
- member is offline/unobserved (not falsely counted as updated).

## 6. Guest Discovery is a Cloudflare cache, not a node or commander

A Guest Discovery Worker is deployed on Cloudflare infrastructure. It is
not installed as a daemon on a VPS, is not a Swarm Node, is not a controller
replica and is not a member role. It is optional, shared by the whole
NetworkID, and may be provisioned/associated by the operator of any
authorized node that has permission to use their own appropriately scoped
Cloudflare credentials.

The authority boundaries are:

- **Master Controller:** sole source of policy, membership authority and
  new controller-signed locator/discovery announcements.
- **Swarm Nodes:** run their own native service, exchange verified signed
  knowledge and apply Controller-authorized state.
- **Guest Discovery Worker:** stores/serves a last-known-good
  controller-signed public discovery record. It has no policy, admin,
  enrollment, signing, revocation, root or measurement authority.

The Worker is not attached exclusively to the node that deployed it. A
single approved Worker can be used by VPS-1, VPS-2 and all later nodes.
Several independent Workers may exist for resilience. A new Worker URL
must be approved through an authenticated, auditable Controller workflow and included
in its signed Guest locator list before it is treated as a trusted path.

The target installer workflow is optional at deployment time but mandatory
as a product capability: when the operator enables it and supplies local
Cloudflare permission, the installer provisions the Worker, creates/binds
Workers KV, pins the Controller PUBLIC key, sets an initial origin, deploys,
health-checks and submits the URL for Controller approval. Cloudflare
credentials are provisioning-only; they must never enter the Worker,
registry, gossip, another VPS, report or repository.

The current Worker source has `GET /discovery`, `POST /publish` and
`GET /healthz`. It verifies the Controller signature on a published
record and persists last-known-good state when Workers KV is bound. The
current `POST /publish` authenticates the record content, not the
publishing caller's NodeID; do not claim per-node caller authentication.
The Worker receives no Controller private key or admin credential.

Current implementation gaps — **SUPERSEDED (V7b closure, 2026-12-06):**
F30/T19 and F31/T20 are CLOSED at lab level (CONTRACT §0.2.1/§0.3 status
notes; 12 real-daemon locator tests + workerd W1-W16 + a 100-daemon
scale-lab migration phase; the VPS-0 controller runs them LIVE with
locator_rev observed 2 and the Guest TRUST_PUB pinned). The list below is
the preserved pre-V7b audit state — kept as history, not current status:

- The installer does not provision Worker/KV or register a returned URL.
- Controller `STS_GUEST_URLS` and node `STS_GUEST_BOOTSTRAP` are still
  static configuration paths.
- `DiscoveryDoc` carries Guest locators but `SnapshotDoc` does not;
  automatic adoption by all nodes/Agents through P2P is not proven.
- Worker `SWARM_ORIGIN` is configured statically; automatic rollover to
  the newest verified controller locator is not implemented.
- A live Worker without the correct pinned `TRUST_PUB` cannot be treated
  as a working trusted discovery path. Current origin refresh can cache/serve
  a record marked unverified when the anchor is absent; with an anchor it
  verifies the signature but does not yet enforce full NetworkID,
  updated-at freshness, monotonic revision and revocation policy.
- The current Agent Guest consumer verifies the controller signature but
  does not yet enforce NetworkID/freshness/expiry/revision before adopting
  `master_api`. This must be fixed at the consumer, not assumed from the
  Worker response.
- Current `POST /publish` authenticates record content, not the caller's
  NodeID. It is public signed-record republication, not per-node auth.
- Workers KV persistence must be verified from the actual binding; a
  memory-only Worker is degraded and is not durable last-known-good storage.

HISTORICAL (pre-V7b audit residue): these WERE the F31/T20 open
acceptance requirements; F31/T20 closed at lab level by V7b (see §6's
SUPERSEDED banner above and REQUIREMENT_TRACEABILITY). Worker source and
workerd tests are useful substrate, not by themselves proof of live
provisioning, registration, propagation, cross-Guest sharing or origin
rollover; the live Worker is verified by its pinned-TRUST_PUB healthz.
No-CF operation must remain fully functional.
 
## 7. Scale, reachability and honest guarantees

The “1000 nodes” scenario means up to 1000 authorized members of the SAME
NetworkID. The controller can seed/push the announcement to its known
members; bounded peer gossip propagates transitively. Do not use full mesh
or unbounded polling. A node that is offline or partitioned cannot receive
an update until at least one trusted path (known peer, new/old controller
locator, or Guest) becomes reachable. Report it as pending/stale, then
converge automatically on rejoin. If every trusted path is lost, no system
can guarantee rediscovery.

Acceptance tests must include:
- controller domain remains the same while its public IP changes;
- domain changes to a different domain;
- domain changes to a public IP endpoint where TLS/port policy permits;
- force re-announce with unchanged URL;
- locator change with NO membership change;
- same key/NetworkID preserved across restart/migration;
- 5+ real daemon sparse chain and 100-daemon propagation lab;
- 1000-member/identity stress with acknowledgements and stale/offline
  reporting;
- node receives announcement through inbound gossip and persists it;
- cold restart uses new locator, not stale seed;
- offline node rejoins through a peer or Guest;
- multiple Guest workers exchange the newest signed record;
- forged key, foreign NetworkID, stale/equal-conflicting revision,
  expired lease, private endpoint, redirect and DNS-rebinding attempts
  are rejected;
- dashboard/API audit, auth, retry and acknowledgement behavior.

## 8. Verified implementation gaps at the 2026-12-06 audit

**HISTORICAL AUDIT STATE (pre-V7b), superseded by the V7b closure
(2026-12-06):** the gaps below were closed at lab level by V7b
(v7b_locator_test.go, v7b_guest_test.go, v7b_provision_test.go, guest
W1-W16, scale-lab migration phase) and the live controller is deployed
on VPS-0 with the announce/status routes and durable locator revision.
Read CONTRACT §0.2.1/§0.3 and REQUIREMENT_TRACEABILITY for current
status. The list is preserved as the audit trail.

The V6 code contains useful signed-snapshot, P2P, Worker KV/publish and
bootstrap groundwork, but the complete controller relocation and Guest
lifecycle are NOT implemented end-to-end.

### Controller locator — F30/T19 (historically OPEN; closed at lab level by V7b)

- `SetMasterAPI` is a startup/runtime setter; no controller-only manual
  locator change/force-announce route or dashboard UI was found.
- No independent durable `locator_revision` was found;
  `SnapshotDoc.Revision` is membership revision.
- Inbound `NodeMux` applies a snapshot to Gossiper without updating the
  Agent active locator and durable `master_locator.json`.
- The current migration test uses a fake rescuer and a sentinel enrollment
  to bump membership revision; it does not prove manual operator
  announcement or a real NodeMux-to-Agent sparse chain.
- The dashboard/API status and member acknowledgement coverage are not
  implemented/proven.

### Guest lifecycle — F31/T20 (historically OPEN; closed at lab level by V7b)

- `DiscoveryDoc` includes Guest locators but `SnapshotDoc` does not;
  Agent GuestBootstrap remains static `STS_GUEST_BOOTSTRAP`.
- Controller Guest URLs remain static `STS_GUEST_URLS`; automatic
  authenticated registration and signed-list adoption by every node are
  not proven.
- Installer does not deploy Worker/KV or register the returned Worker URL.
- Guest Worker still has a configured `SWARM_ORIGIN`; automatic origin
  rollover from the newest verified controller locator is not implemented.
- The current Worker validates controller-signed record content, not the
  publishing caller's node identity.
- The live Worker observation recorded on 6 Dec had KV bound but
  `TRUST_PUB` unset; /discovery and /publish returned 503. This is a
  dated observation and must be revalidated before use.
- VPS-0's `/swarm/v1/discovery` was observed returning 404 at that time;
  the Swarm Controller was not yet deployed there.

Treat these as open acceptance work, not as claims that all V6 features
failed. Preserve the working V6 signed snapshot, P2P, Worker runtime,
updater and scale implementation. Close the gaps with focused source
changes and real end-to-end tests. Do not create a new VPS “Guest role”,
second Controller, general proxy or measurement relay.
