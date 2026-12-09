# Controller Discovery, Membership Synchronization and Guest Bridge

**Binding design:** [Operator Architecture Amendment](OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md) and [CONTRACT §2, §4, §5](../../CONTRACT.md).

## 1. Authority and identity

VPS-0 is the sole Master Controller and membership/policy authority for one NetworkID. Controller identity is anchored by persistent cryptographic key material; the Controller locator is mutable and may change without changing NetworkID, node identities or authority. Ordinary DNS/IP/TLS/route changes do not rotate the trust anchor.

Every native node has a unique durable NodeID and private key. The node's public-key fingerprint binds its identity. Nodes independently verify Controller-signed policy/membership/revocation snapshots and node-signed operational announcements.

## 2. Automatic enrollment — no per-node approval

The installation owner makes the one-time membership decision: install + explicit ToS acceptance. After acceptance, the installer creates/restores identity and the Agent automatically begins enrollment.

Target enrollment flow:
1. Node obtains the configured NetworkID and Controller trust anchor through the trusted bootstrap path.
2. Node requests a fresh single-use challenge bound to its NodeID.
3. Node signs the complete enrollment binder: NodeID, NetworkID, ToS version, endpoint, requested standard node capability, metadata, sequence and challenge.
4. Controller verifies key fingerprint, signature, nonce/expiry/replay, consent version, NetworkID, endpoint policy, revocation, policy/capacity and duplicate identity.
5. Controller durably writes membership before acknowledging.
6. Controller returns a signed membership snapshot and policy.
7. Node verifies and persists the snapshot, starts heartbeat/P2P and publishes its signed announcement.
8. Nodes and Guest converge on the updated state.

There is no human Approve action, manual NodeID allow-list or invitation acceptance. The current source already automatically admits ordinary role=node enrollments after explicit consent and proof-of-possession; privileged legacy roles still use operator grants. The target standard membership path must not require role grants or manual approval.

A declined ToS aborts installation. A node with accepted consent but no Controller path enters MEMBER_PENDING_SYNC, retries through trusted Guest and peers, and synchronizes automatically when a trusted path returns. It must not fabricate a Controller signature or claim a globally committed membership before the Controller's durable acknowledgement.

## 3. Signed state and monotonicity

Controller-originated records include:
- NetworkID;
- membership revision;
- policy revision and validity window;
- Controller locator revision (independent of membership revision);
- current Controller API locator and bounded fallbacks;
- approved Guest locators;
- signed member identity/role/endpoint/health/capacity/version records;
- revocation tombstones;
- issue time and expiry.

Node-originated announcements include:
- NetworkID and NodeID;
- public-key identity binding;
- endpoint and endpoint revision;
- software/protocol version;
- health, capacity, actual DL/UL contribution and last-seen;
- monotonic node sequence and expiry;
- signature over the exact canonical envelope.

A receiver rejects foreign NetworkID, invalid signature, mismatched identity, replayed/lower sequence, stale/expired record, conflicting same-revision record, revoked identity and unsafe endpoint. A cached record is last-known-good only; it never proves current liveness. Exact physical address and private inventory remain Controller-protected and are not placed in public gossip or Guest records.

## 4. P2P discovery

Nodes exchange verified state through bounded push-pull gossip and anti-entropy. Full mesh is not required. Sparse-chain propagation must converge transitively across reachable members. Peer records are not trusted merely because a peer sent them; the receiver verifies the original node signature or Controller signature.

P2P continues during Controller outage for already-known trusted members. The Agent keeps bounded last-known-good state, retries heartbeat/sync independently of gossip, and can learn a newer signed Controller locator from any trusted path. Peers cannot create policy, sign as Controller, grant root authority, approve a node or undo a revocation.

## 5. Controller locator migration

The Controller locator is not the trust anchor. A locator-only change advances a durable monotonic locator_revision independent of membership revision. The Controller validates new endpoint health and signed discovery using the same NetworkID and trust anchor, persists the revision, publishes to configured Guest, and pushes to reachable nodes. Nodes apply only strictly newer verified locator state, persist it, acknowledge the applied revision and retain a bounded fallback.

Status must distinguish online, suspect, offline and unknown using recent signed observations. A cached Guest document is not a live health probe. Offline or partitioned nodes converge automatically when any trusted Controller, peer or Guest path returns.

## 6. Guest Discovery — shared metadata store-and-forward

VPS-1 is the designated initial provisioner and stores the Cloudflare API token locally. The token is used only against Cloudflare's API over TLS and never enters the Worker, other VPS, Controller registry, Git or logs.

The Worker and persistent storage are shared by the entire NetworkID. Guest supports both Controller-signed state and node-signed announcements. It validates the exact envelope, identity, NetworkID, sequence/revision, expiry, size and rate limit; stores the verified signed bytes; and serves them to any member. It must not rewrite or re-sign a node's record. Every receiver verifies signatures independently.

When Controller is offline:
- existing nodes can exchange signed node state through Guest and direct P2P;
- nodes can retrieve last-known-good Controller locator/membership/revocation data, labelled with freshness;
- a newly accepted installation can submit a signed registration request for later Controller synchronization;
- Guest queues/stores bounded registration metadata but does not approve membership or create the Controller's durable membership record;
- when Controller returns, queued registration data is verified and processed automatically, with no human approval.

Guest never has the Controller private key, root authority, policy authority or measurement payload. It cannot issue commands or independently revoke members. If Guest is down, direct Controller/P2P continues. If all trusted paths are down, nodes retry and retain bounded last-known-good data; they do not fabricate state.

## 7. Guest data classes

| Data | Origin/signature | Guest behavior |
|---|---|---|
| Controller discovery, policy, membership, revocation, locator | Controller-signed | Validate, store, forward; receiver re-verifies |
| Node endpoint/health/capacity/version/sequence | Node-signed | Validate identity/NetworkID/sequence/expiry; store, forward; receiver re-verifies |
| Registration request/receipt | Node-signed request; Controller-signed receipt | Queue bounded request; never treat request as membership acceptance |
| Cloudflare API token | VPS-1 local provisioner only | Never accepted by Worker or any other node |
| Controller private key, root credential, release private key | Private trust material | Never accepted, stored or forwarded |
| Ookla measurement payload | Client ↔ serving physical node | Never enters Guest |

## 8. Current implementation boundary

The current source has:
- Controller-signed discovery snapshots with membership, Controller locator, locator revision, fallbacks and Guest locator list;
- node Agent verification/adoption of Controller-signed snapshots and bounded P2P gossip;
- a Worker that validates Controller-signed discovery envelopes and serves GET /discovery, POST /publish and GET /healthz;
- optional Worker provisioning from installer/guest-provision.sh and a separate Controller Guest URL registration action.

The current source does NOT yet implement:
- node-signed status/metadata records in Guest;
- shared store-and-forward of all member announcements and signed registration requests;
- automatic VPS-1 Guest provisioning as a mandatory install stage;
- automatic Guest registration without the current separate operator action;
- a full Controller-offline new-member registration and eventual auto-commit path.

These are target gaps, not completed features. See [Implementation Gap Register](IMPLEMENTATION_GAP_REGISTER_2026-12-10.md).
