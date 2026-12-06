# Controller identity, mutable discovery and force re-announcement

Status: binding target, operator clarification 2026-12-06. Read with
[CONTRACT.md §0.2](../../CONTRACT.md) and the implementation status below.
This document defines behavior; it does NOT claim that the current source
already implements every item.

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
It requires the separately documented root-authorized key transition and
revocation procedure. Never silently trust a new key because it appeared
at a new IP or domain.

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

The repository currently has controller APIs but NO dashboard UI and NO
manual locator-announcement route. If no existing dashboard is available,
implement the smallest secure controller-only dashboard surface and
operator API needed for this action; do not build a large SPA or unrelated
dashboard. API routes must require the controller operator authorization.
Do not place bearer tokens in page source, URLs, localStorage or logs; use
the existing secure operator authentication model with CSRF protection
where browser sessions are used.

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

## 6. Guest is the deputy courier, not a second commander

The operator analogy is accepted with a strict authority boundary:

- Master Controller = commander and sole authority.
- Swarm nodes = participants that execute their own native service,
  exchange verified network knowledge, and accept authorized controller
  policy.
- Guest Discovery = deputy courier / bulletin cache: it can preserve and
  redistribute the latest controller-signed discovery record when the
  controller is temporarily unreachable.

Guest has NO command authority, cannot sign controller announcements,
cannot change NetworkID, cannot enroll/promote/revoke nodes, cannot run
root commands, and cannot relay measurement payload. Any authorized node
may provision/associate a Guest Worker using its own scoped Cloudflare
credentials, with permission. A new Guest locator must be registered in
the controller's approved signed Guest list (operator dashboard/API or an
equivalent authenticated enrollment) before it is treated as a trusted
network discovery path. This prevents arbitrary nodes from injecting
unbounded/malicious Guest URLs.

The controller pushes each new signed locator/discovery revision to all
approved Guest URLs. Any authorized node may republish an ALREADY-SIGNED
current controller record to any approved Guest. Guest verifies the pinned
controller key, NetworkID, revision, expiry and monotonicity; invalid or
older data never replaces last-known-good.

After a Guest receives a valid announcement, its refresh origin should
follow the new controller locator carried by that verified announcement.
The configured `SWARM_ORIGIN` is an initial bootstrap/fallback, not a
permanent hard-coded dependency on VPS-0's old domain. Test cold isolate,
KV restore, controller origin change, old-origin failure, cross-Guest
sharing, quota/backoff and no-Cloudflare operation.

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

## 8. Verified implementation gap at the 2026-12-06 audit

The V6 code has useful groundwork, but it does NOT yet satisfy this complete
controller-relocation workflow:

- `SetMasterAPI` is a startup/runtime setter only; no controller-only
  manual locator change/force-announce route or dashboard UI was found.
- `SnapshotDoc.Revision` is the membership revision; no independent
  durable `locator_revision` was found. `SetMasterAPI` itself does not
  increment/persist a revision.
- `NodeMux` applies inbound gossip directly to `Gossiper`, without
  notifying `Agent.adoptLocator`; the active master URL may therefore
  remain stale even when the gossip envelope is updated.
- `TestControllerMigrationViaPeerGossip` uses a fake rescuer peer and
  deliberately bumps membership revision by enrolling a sentinel; it does
  not prove a manual dashboard announcement or real NodeMux-to-Agent
  locator propagation.
- `DiscoveryDoc` contains `guest_locators`, but `SnapshotDoc` does not;
  Agent GuestBootstrap is configured from `STS_GUEST_BOOTSTRAP`, and
  automatic Guest-list adoption by every node is not proven.
- Guest worker still has a configured `SWARM_ORIGIN` refresh origin. The
  live deployment reported on 6 Dec has no `TRUST_PUB` yet and answers
  503 for discovery/publish until VPS-0 controller trust is configured.
- VPS-0's `/swarm/v1/discovery` was observed returning 404; the Swarm
  controller was not yet deployed there at that observation.

Treat these as open acceptance work, not as claims that all V6 features
failed. Preserve the working V6 signed snapshot, P2P, KV, updater and scale
implementation; make focused fixes and real end-to-end tests.
