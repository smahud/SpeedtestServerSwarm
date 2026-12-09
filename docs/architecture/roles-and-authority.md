# Roles, Membership and Authority Model

**Binding source:** [Architecture Constitution](ARCHITECTURE_CONSTITUTION.md), [Operator Amendment](OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md), [CONTRACT](../../CONTRACT.md).

## 1. Membership is a lifecycle state, not a hosting class

Every accepted installation of this project is a Swarm member. The rule is install + explicit acceptance = automatic membership; decline = do not install. There is no per-node manual approval, invitation, allow-list action or permanent standalone installation mode.

Membership is independent of the F-Node/STC-Node/H-Node/E-Node hosting labels. Those labels describe provider/hosting capability only. They do not grant or remove Swarm membership, Controller authority, Guest authority or measurement eligibility.

## 2. Canonical roles

| Entity | Role | Authority and responsibility |
|---|---|---|
| VPS-0 | Master Controller + native Swarm node | Sole policy/membership authority; full root-equivalent remote admin authority over accepted members; contributes its own native measurement capacity |
| VPS-1 | Official Ookla F-Node + native Swarm node + initial Guest provisioner | Contributes native measurement capacity; holds Cloudflare provisioning token locally; provisions shared Guest Worker |
| VPS-2 | Native Swarm node | Joins automatically on install + accept; starts Production Beta physical acceptance |
| Every later VPS/server | Native Swarm node | Joins automatically on install + accept; contributes eligible capacity |
| Cloudflare Guest Worker | Shared external bridge | Stores/forwards verified signed metadata/discovery; no VPS membership or host admin |
| Official Ookla client | Measurement client | Unmodified; connects to registered VPS-1 endpoint |
| Operator/host owner | Infrastructure owner | Grants ToS consent; controls provider account and out-of-band recovery |

VPS-0 is counted once even though it hosts Controller and native node functions. VPS-1 is a member, not a reference-only/static backend exception. Guest Worker is not a node, server, member or Controller replica.

## 3. Membership lifecycle

1. PRE-INSTALL: no resident service, privileged helper or membership.
2. CONSENTED: owner accepted the exact current ToS version for this NodeID.
3. LOCAL_MEMBER_READY: identity and native service are configured; Agent begins automatic registration.
4. MEMBER_PENDING_SYNC: Controller and all trusted discovery paths are temporarily unreachable; node retries automatically.
5. MEMBER_ACTIVE: Controller has durably recorded the member and signed membership state is available.
6. MEMBER_DEGRADED / MEMBER_OFFLINE: health/reachability state changes; membership identity remains durable.
7. MEMBER_DRAINING: Controller-authorized operational drain; node stops receiving new measurement assignments according to policy.
8. MEMBER_REVOKED / LEFT: Controller records a durable revocation/tombstone; management authority is revoked and the identity cannot silently rejoin.

These are target lifecycle semantics. The source currently uses simpler agent states such as standalone, pending, enrolled, draining and left. A future implementation must expose the richer state distinctions truthfully without claiming Controller acknowledgement prematurely.

### 3.1 Automatic admission versus security validation

The Controller automatically admits a normal node role when the local owner has accepted the current ToS and the cryptographic/endpoint/policy checks pass. Security checks are not human approval. The Controller must verify NodeID/public-key binding, challenge proof, NetworkID, consent version, endpoint policy, replay/expiry, revocation and durable storage.

A node must not wait for an administrator to click Approve. A foreign NetworkID, invalid signature, revoked identity, replayed nonce, malformed endpoint or failed persistence is rejected automatically as a security failure.

## 4. Master Controller authority

VPS-0 is the only Master Controller. It is the central policy and membership authority and has full root-equivalent remote administrative authority over every accepted member, explicitly disclosed and accepted during installation.

Root-equivalent means host-wide ability to perform legitimate OS and project administration, updates, service/systemd, filesystem, dependency, network/firewall, diagnostics, backup, rollback, reboot and manual owner-assisted operations. It is not typed-maintenance-only or restricted to project files.

The management plane must use strong per-node identity, mutual authentication, Controller-only authorization, signed jobs, expiry, replay protection, idempotency, durable audit, key rotation/revocation, safe rollback and out-of-band recovery. The Controller may execute legitimate root-level actions without asking for a new per-command owner approval because the owner already accepted the scope at installation.

No peer node, Guest Worker or ordinary service account gains this authority. VPS-0's Controller signer key is not a root password and must never be shared.

## 5. Native node authority

Each native node:
- serves its own official-client measurement flows;
- owns and protects its NodeID/private key;
- signs its own operational announcements;
- publishes endpoint, health, capacity, version, sequence and expiry;
- verifies Controller-signed membership and Controller-authorized admin jobs;
- exchanges verified state through bounded P2P and Guest;
- can be drained, updated, repaired or revoked by the Controller under the accepted ToS.

A node cannot create policy, add another member manually, promote itself to Controller, issue privileged commands to peers or override a revocation.

## 6. Guest provisioner and Worker authority

VPS-1 is the initial designated Guest provisioner. Its Cloudflare API token remains local to VPS-1 and is used only to provision/configure the Worker and persistent storage. The Worker is shared across the NetworkID.

Guest validates and stores/forwards signed records. It does not decide membership, sign as Controller, grant root, execute host jobs, become a Controller replica or relay measurement payload. Guest outage does not revoke membership or stop direct P2P/Controller operation.

Guest provisioning is a capability of VPS-1, not a separate member role. Legacy strings such as node+guest must not be interpreted as a Cloudflare Worker becoming a VPS node or as a separate membership tier.

## 7. Legacy role/configuration migration

The current source still supports controller-only and controller+node behavior through NodeActive, and has privileged role grants for legacy master/node+guest enrollment values. These are implementation details of the old model, not the approved target role policy.

Target behavior:
- VPS-0 installer selects Controller + native node automatically; no manual NodeActive setting.
- VPS-1 and all later installs select native node automatically.
- VPS-1 Guest provisioner capability is configured locally as part of its setup; it does not change membership role.
- no other node can become Master Controller through an enrollment request or role grant.
- all installed project nodes are members after consent and automatic admission.

The source migration must preserve existing node identity and avoid accidental duplicate member records. Do not silently change production role semantics without a versioned migration and rollback plan.

## 8. Current implementation boundary

At the audit baseline:
- ordinary node enrollment is automatic after durable consent and valid proof-of-possession;
- privileged role values are still guarded by Controller roleGrants;
- VPS-0 native membership still depends on NodeActive=1;
- Controller root-equivalent host management is not implemented;
- VPS-1 project-agent membership and Guest provisioning must be verified independently; existing official Ookla registration is not proof of Swarm membership;
- Guest is currently an optional Controller-signed discovery cache.

See [Implementation Gap Register](IMPLEMENTATION_GAP_REGISTER_2026-12-10.md).
