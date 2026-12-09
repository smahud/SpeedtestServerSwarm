# System Architecture — SpeedtestServerSwarm

**Architecture status:** Operator-approved target  
**Last reconciled:** 2026-12-10  
**Canonical decision:** [Operator Architecture Amendment](OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md)

## 1. Architecture overview

The system has three cooperating planes:

1. **Measurement data plane:** native Ookla-compatible services on physical Swarm nodes. Each node directly serves the measurement flows assigned to it.
2. **Swarm control plane:** one Master Controller on VPS-0, per-node Agents, signed membership/policy, health, capacity, locator management and root-equivalent administration.
3. **Shared discovery bridge:** Cloudflare Guest Worker, provisioned initially from VPS-1, which stores and forwards signed discovery and node metadata while the Controller is offline.

The planes are separated by authority and traffic type. Controller and Guest exchange metadata, not Ookla measurement payload. A node serves its own measurement flows; it must not act as a mandatory transit relay for all other nodes.

## 2. Canonical topology

- VPS-0: Master Controller + native node; one member, counted once.
- VPS-1: official registered Ookla F-Node, Server ID 75239; native node; initial Guest provisioner.
- VPS-2: not yet deployed with this project; its installation/acceptance automatically joins and starts Production Beta.
- Every later project VPS/server: native node + Agent; automatic membership after explicit ToS acceptance.
- Cloudflare Guest: shared external metadata bridge, not a VPS or member.
- Official client: unmodified; primary physical acceptance endpoint is speedtest.lumajangnetworks.my.id:8080 / Server ID 75239.

F/STC/H/E hosting labels do not determine membership. VPS-1 is not a read-only external reference in the target architecture.

## 3. Install and admission flow

INSTALL + explicit acceptance of the complete ToS = automatic membership. Decline aborts installation. The installer creates/restores durable NodeID and keys, binds versioned consent to identity, starts the native service and Agent, then submits proof-of-possession registration automatically.

No human approves a node individually. Controller validates cryptographic identity, NetworkID, challenge nonce, endpoint policy, revocation, freshness and durable persistence automatically. If Controller is offline, the node is accepted locally and enters MEMBER_PENDING_SYNC; it retries through trusted Guest/peer paths and completes synchronization when possible. It must not claim global admission or online remote management before confirmation.

VPS-0's install creates Controller + native node by default. VPS-1 and every later server install the native node by default. No standalone project install or manual NodeActive step is part of the target.

## 4. Control plane and trust

VPS-0 is the only policy and membership authority. Controller identity and NetworkID are stable across ordinary locator changes. Nodes maintain unique identities and verify signed Controller state. Peer gossip is bounded, anti-entropy based and transitive; nodes independently verify signature, NetworkID, revision, expiry, identity binding and revocation before applying data.

The Controller also has full root-equivalent remote administration authority over every accepted member, disclosed in the ToS. Privileged jobs use a separate authenticated management plane with Controller-only authorization, signed job envelopes, replay protection, expiry, idempotency, audit, key revocation and recovery. Peers and Guest cannot originate or execute privileged jobs.

## 5. Shared Guest bridge

VPS-1 is the initial provisioner and holds the Cloudflare API token locally with narrow scope. Worker and persistent storage are shared by all nodes. Nodes publish their own signed metadata; Controller publishes signed policy/membership/locator records; Guest validates and stores/forwards verified envelopes. Receivers independently verify each record.

When Controller is offline, Guest helps nodes discover one another, retain last-known-good metadata, locate Controller and queue signed registration information for later Controller synchronization. Guest does not approve membership, sign as Controller, create policy, grant root or carry measurement payload.

Guest failure falls back to direct Controller/P2P paths. A fully isolated node can only retain bounded cached state and retry; it cannot fabricate a Controller acknowledgement.

## 6. Measurement distribution

The official client connects to the registered VPS-1 endpoint and opens its ordinary protocol connections. A capacity/health-aware steering mechanism distributes eligible flows to multiple physical nodes. Each assigned node terminates and serves its own flows directly with the client over symmetric routing.

The final proof requires actual DL and UL payload contribution by at least two physical nodes in the same official-client session, verified by native counters and physical NIC counters, with no single VPS carrying all remote payload transit. Client result remains genuine and EXIT=0.

V8 ingress proxying is intermediate because all remote payload traverses the ingress. V9 ECMP work is lab evidence only. Anycast/ECMP, provider L4/DSR, LVS/eBPF or another approach may be used only after official-client protocol and physical-network acceptance.

## 7. Failure behavior

| Failure | Required behavior |
|---|---|
| Controller unavailable | Existing nodes retain trusted state, serve native measurement subject to lease policy, exchange P2P/Guest metadata and retry Controller |
| Guest unavailable | Direct Controller and P2P continue |
| Both Controller and Guest unavailable | Bounded last-known-good state; peers may help if reachable; no fabricated policy/admission |
| One node unhealthy | Health/capacity steering withdraws it safely; other nodes continue |
| Controller management channel unavailable | Report management offline; do not claim root jobs can execute; retry when authenticated channel returns |
| Node revoked | Stop management authority and new assignments according to revocation policy; tombstone cannot be undone by gossip replay |
| Data-plane steering failure | Fail safely to the documented VPS-1 single-node baseline; preserve rollback |

## 8. Security and operations

No shared root passwords, no public unauthenticated shell, no Guest/peer administration, no Cloudflare token propagation, no private keys in Git, no measurement payload through Guest. Root management must be secure and auditable. Preserve existing UAEG and unrelated host services. Port 8080 remains the only mandatory inbound Swarm port; OoklaServer.properties remains the official measurement-port authority.

## 9. Current implementation boundary

The current source has a consent-gated Agent, Ed25519 identity, signed Controller snapshots, P2P gossip, typed maintenance, optional Controller-signed Guest cache and V8 ingress proxy. It does not yet satisfy the full root-equivalent Controller authority, automatic VPS-0 dual-role install, VPS-1 Guest metadata bridge or final direct physical DL+UL distribution. Those are tracked in [Implementation Gap Register](IMPLEMENTATION_GAP_REGISTER_2026-12-10.md).

This document defines target behavior. It does not certify the current implementation or live VPS state.
