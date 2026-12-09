# SpeedtestServerSwarm — Binding Product Contract

**Contract status:** Operator-approved target  
**Last reconciled:** 2026-12-10  
**Architecture authority:** [Architecture Constitution](docs/architecture/ARCHITECTURE_CONSTITUTION.md) and [Operator Architecture Amendment 2026-12-09](docs/architecture/OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md)  
**Implementation truth:** [Implementation Gap Register](docs/architecture/IMPLEMENTATION_GAP_REGISTER_2026-12-10.md) and [Requirement Traceability](report/REQUIREMENT_TRACEABILITY_2026-12-10.md)

This document is the binding product and acceptance contract. The Constitution and Amendment are the operator-controlled read-only design baselines. This Contract translates them into product behavior and acceptance criteria. Source code, installer behavior, CI results and live deployment must be assessed separately; a requirement in this document is not proof that it is implemented.

If a source file, test, template, old prompt, README passage or historical report conflicts with the approved architecture, the implementation or stale document must be corrected. Do not weaken the architecture to make existing code appear compliant.

## 0. Product definition

SpeedtestServerSwarm is one cooperative, independently operated ecosystem of native Ookla-compatible measurement servers and a shared Swarm control/discovery plane. Every installation of this project that receives explicit owner consent automatically becomes a member of the configured NetworkID. There is no permanent standalone, observer-only, reference-only, external-backend-only or non-member installation mode.

The final measurement goal is one unmodified official Ookla client session using the existing registered VPS-1 endpoint while multiple independent physical Swarm nodes directly serve real Download (DL) and Upload (UL) payload for that same session. No single VPS may be the mandatory transit relay for all remote measurement payload. The client computes genuine results; no result or byte-count manipulation is permitted.

The project retains one central policy authority, decentralized knowledge/discovery, and independent native measurement endpoints. It is not a custom-client project, a multi-session benchmarking wrapper, or a conventional central proxy.

## 1. Canonical topology and roles

| Entity | Binding role | Membership |
|---|---|---|
| VPS-0 | Master Controller + native Swarm measurement node | One member, counted once |
| VPS-1 | Registered Ookla F-Node, current directory Server ID 75239; native Swarm node; initial Cloudflare Guest provisioner | One member after project install + consent |
| VPS-2 | Future Production Beta node; not yet deployed with this project | Automatically joins on install + consent |
| Every later project VPS/server | Native measurement node + Swarm Agent | Automatically joins on install + consent |
| Cloudflare Guest Worker | Shared metadata/discovery store-and-forward bridge | Not a VPS member or measurement node |
| Official Ookla client | Unmodified client | Not a Swarm member |
| Operator / host owner | Infrastructure owner and consent authority | Owns provider account and out-of-band recovery |

F-Node, STC-Node, H-Node and similar labels describe hosting or functional capability. They do not decide membership eligibility. There is no exception for VPS-1 or future VPSs. The only Master Controller is VPS-0. VPS-1 is not a static backend-only, external reference, passive observer or read-only Swarm outsider.

The VPS-1 registered endpoint for the primary acceptance scenario is:
- Hostname: speedtest.lumajangnetworks.my.id
- Port: 8080
- Ookla directory Server ID: 75239
- Physical host: VPS-1

VPS-2 is not deployed with this project yet. Do not describe it as installed, enrolled, beta-tested or production-ready until the operator actually deploys and tests it.

## 2. Installation, consent and automatic membership

### 2.1 The one-time membership decision

**INSTALL + EXPLICIT ACCEPTANCE OF THE COMPLETE ToS = AUTOMATIC SWARM MEMBERSHIP.**  
**DECLINE = DO NOT INSTALL.**

There is no per-node human approval, invitation acceptance, administrator click, manual allow-list action or post-install enrollment approval. The owner makes one informed consent decision during installation. The decision covers:
1. Automatic membership in the configured NetworkID.
2. The native Swarm Agent and native Ookla-compatible measurement service.
3. Sharing signed operational/node metadata needed for discovery, health, capacity and coordination.
4. Eligible participation in cooperative measurement sessions.
5. Full root-equivalent remote administrative authority of the authenticated Master Controller on VPS-0, as defined in §3.

Dedicated-host suitability, port/endpoint policy, identity proof, cryptographic checks, NetworkID checks, replay protection, revocation checks and capacity limits remain automatic technical validation. They are not manual approval gates. F/STC/H labels never create a membership approval queue.

### 2.2 Required installation sequence

A compliant installer must:
1. Explain the project, data sharing, measurement participation and full Controller authority before consent.
2. Require an explicit affirmative acceptance of the exact current ToS version. No prechecked, inferred or silent acceptance.
3. Abort installation if the owner declines. No resident agent, service, privileged helper, persistence or membership is created.
4. Validate OS/architecture, dedicated-host policy, port conflicts, endpoint and configuration safely.
5. Create or restore a durable unique NodeID and per-node identity keypair.
6. Bind the accepted ToS version and timestamp to that NodeID in a durable consent record.
7. Install and start the native measurement service and Swarm Agent.
8. Automatically submit a proof-of-possession registration to the configured NetworkID.
9. Discover and synchronize peers, Controller locator, Guest locators, signed membership, health, capacity and software version.
10. Establish the authenticated Controller management channel and report its state truthfully.

The user should not have to approve the node again in a dashboard or manually add its NodeID after successful install + consent. The Controller records the automatic admission result and remains the single membership/policy authority.

### 2.3 Controller outage during installation

If VPS-0 is temporarily unreachable, an installation with valid local consent and identity remains an accepted member pending synchronization, reported as MEMBER_PENDING_SYNC / MANAGEMENT_PENDING_CONNECTIVITY. The node retries trusted Controller, Guest and peer discovery automatically. When a trusted path returns, registration and synchronization complete without human approval.

A pending node must not claim that the Controller has acknowledged its membership or that remote root management is online before those facts are true. Pending synchronization is a connectivity state, not a permanent standalone mode or a human approval queue. If every trusted path is unavailable, the node cannot invent a Controller signature or global registry acknowledgement.

### 2.4 Consent version migration

Consent is durable, explicit, identity-bound, versioned and revocable. A material change to the authority granted requires a new ToS version and fresh acceptance. The source currently binds consent to tos-2026-11-29; that older version does not prove acceptance of the newly approved full root-equivalent Controller authority.

A new ToS candidate, source version constant, installer consent presentation and migration tests are required before enabling the new privileged management capability. Existing installations must re-accept. Never silently reinterpret old consent or silently upgrade an existing node into the expanded authority model. See [ToS migration draft](docs/policy/TERMS_OF_SERVICE_DRAFT_tos-2026-12-09.md).

## 3. Master Controller administrative authority

The Master Controller on VPS-0 has full root-equivalent remote administrative authority over every accepted Swarm member. This is a binding product requirement and a material part of installation consent.

The capability is host-wide in technical authority, not restricted to the project directory, service files or a fixed typed command allow-list. When operationally required, the Controller must be able to perform legitimate host-administration actions including:
- OS package, kernel and security updates;
- project binary, installer, configuration and dependency updates;
- systemd/service installation, configuration, start, stop, restart and recovery;
- filesystem, disk, ownership, permissions and storage repair;
- network interface, routing, DNS and firewall configuration/repair;
- diagnosis, health/resource inspection, logs and evidence collection;
- backup, rollback, reboot and recovery;
- arbitrary legitimate host-level administrative actions required to operate and repair the accepted member;
- owner-assisted manual administration initiated through the Controller management surface.

This is not permission for peers or Guest Worker to administer hosts. Only the authenticated Master Controller management plane can authorize privileged jobs. A node may verify and execute a Controller job; it may not accept a peer-originated job or a job merely stored/forwarded by Guest.

### 3.1 Required security properties

Full authority must be implemented securely:
- unique durable identity and mutually authenticated encrypted management transport;
- Controller-only authorization of privileged operations;
- signed and integrity-protected job envelopes;
- monotonic job IDs, expiry, replay protection, idempotency and bounded execution/output;
- durable local and Controller-side audit of actor, target, intent, job ID, start, completion, result and relevant output;
- secure key storage, rotation, revocation and compromise recovery;
- no shared root passwords, private keys or bearer tokens between nodes;
- no unauthenticated public shell or exposed generic management listener;
- safe update transaction, backup and rollback on interruption;
- owner-visible consent, emergency disable and out-of-band provider recovery;
- revocation/leave/uninstall terminates Controller authority after trust revocation.

The Controller does not need a separate human approval for each individual command after the owner has accepted this scope during installation. However, each job must still be authenticated, authorized, audited and attributable to the Controller/operator. Do not weaken the required authority to typed-only maintenance in the name of security; implement the security controls around the approved authority.

### 3.2 Current implementation boundary

The current source implements Controller-authenticated typed project maintenance (drain, resume, restart and repair) plus a read-only diagnostic action. It checks a separate optional admin-authorized consent flag and does not provide general root-equivalent host administration. The new requirement is therefore NOT IMPLEMENTED yet. The old source and ToS must not be described as satisfying §3. The privileged management agent, job protocol, audit/revocation lifecycle and fresh ToS consent are implementation gates.

## 4. Control plane, identity, P2P and membership

There is one NetworkID and one Master Controller policy authority. Every node has a unique durable NodeID and private key. The Controller identity/trust anchor is stable across locator changes. Changing a domain/IP/route must not silently rotate the Controller key or NetworkID.

All nodes must discover and share:
- Controller locator and bounded fallback locators;
- NetworkID and public trust metadata;
- signed membership and revocation state;
- node identity, endpoint and endpoint revision;
- role/capabilities, software version and protocol compatibility;
- health, last-seen, capacity, DL/UL contribution and freshness/expiry;
- Guest locators and recovery metadata.

Direct P2P gossip and Guest exchange complement Controller synchronization. Peer information is accepted only after cryptographic, NetworkID, freshness, monotonicity and revocation verification. Nodes converge transitively through bounded peer relationships; full mesh is not required. No peer or Guest may create policy, issue Controller commands, promote itself to Controller or reverse a revocation.

Membership removal/revocation is an explicit operator-authorized lifecycle operation and must propagate. A revoked NodeID cannot silently rejoin. A valid installation must not be blocked by a human per-node approval queue.

## 5. Cloudflare Guest Discovery — shared bridge

VPS-1 is the designated initial Guest provisioner and stores the operator-supplied Cloudflare API token locally. Use the narrowest practical Cloudflare scope. The token must never be sent to the Worker, Controller, peer nodes, Git, logs or reports. It is a provisioning credential, not a runtime shared secret.

The provisioned Worker and persistent storage are shared by the whole NetworkID. Guest is a store-and-forward discovery bridge, not merely a static Controller-document cache. It supports:
- Controller locator, trust and signed membership/revocation snapshots;
- node-signed, identity-bound announcements;
- node endpoint and endpoint revision;
- health, capacity, DL/UL contribution, version, sequence, last-seen and expiry;
- signed registration requests/receipts that can be synchronized with Controller when it returns;
- Guest locator and recovery metadata.

The originating node signs its own announcement. Guest validates envelope structure, signature, NetworkID, identity/membership binding, sequence, expiry, size and rate limits. It stores and serves verified envelopes without changing their meaning. Receivers independently verify all records. Cached data is clearly marked last-known-good/stale and is never proof of current liveness.

When VPS-0 is offline, Guest and reachable peers continue to help nodes discover each other, share valid state, locate Controller and queue/relay signed registration information. Guest does not approve membership, create policy, sign as Controller, independently revoke a member, become a Controller replica or gain root authority. Guest never carries Ookla measurement payload.

If Guest is unavailable, direct Controller and P2P paths continue. If all trusted discovery paths are unavailable, nodes retain bounded last-known-good state and retry. Existing trusted native services should continue subject to freshness and security-lease policy. VPS-1 provisioning is the initial shared bridge path; additional nodes do not need separate Workers or Cloudflare API tokens.

### 5.1 Current implementation boundary

Current Worker source is an optional discovery cache that validates and serves Controller-signed discovery envelopes through GET /discovery, POST /publish and GET /healthz. It does not yet implement node-signed status announcements or the complete shared metadata store-and-forward protocol. The provisioning script is manually invoked and the Controller Guest URL registration is a separate operator action. These are gaps against §5, not completed capabilities.

## 6. Measurement data plane — mandatory final outcome

The official, unmodified client uses one logical registered endpoint:
- speedtest.lumajangnetworks.my.id:8080
- Ookla directory Server ID 75239
- physical registered host VPS-1

The client is not modified, patched or instructed to combine results from independent server selections. Multiple physical nodes must directly terminate and serve eligible measurement flows belonging to the same official-client session. Each contributing node sends/receives its own payload directly with the client over a validated symmetric path. No single VPS may carry all remote measurement payload as transit. Cloudflare Guest is never in the measurement payload path.

### 6.1 Mandatory physical acceptance evidence

On one official-client session to the registered VPS-1 endpoint:
1. At least two independent physical Swarm nodes contribute actual DL payload bytes.
2. At least two independent physical Swarm nodes contribute actual UL payload bytes.
3. Per-node native daemon counters and independent physical NIC counters corroborate each contribution.
4. Packet/byte accounting proves no one VPS forwards all remote payload for other nodes.
5. Client completes normally (EXIT=0), with genuine result and no byte/result inflation.
6. TCP/TLS/HTTP/WebSocket/session behavior and UDP loss/control-channel semantics remain coherent.
7. Capacity/health-aware steering and safe withdrawal/recovery are demonstrated.
8. A matched VPS-1-only baseline and safe rollback to ordinary single-node operation are recorded.

At least two physical nodes must contribute in BOTH directions. A node that only contributes DL, or only contributes UL, does not satisfy the full gate.

### 6.2 Allowed investigation methods and rejected shortcuts

Anycast/ECMP, provider L4 with direct server return, LVS-DR/IPIP, eBPF/kernel steering or another method may be investigated. The method is flexible; the final behavior is not. Every method must be tested against actual official-client connection patterns, daemon identity/UUID, TLS certificate/ALPN, per-connection handshake, UDP loss-channel affinity, endpoint reachability and symmetric routing.

The V8 application distributor is an intermediate ingress-relay design: remote backend payload transits the ingress node. It is not final acceptance. DNS round-robin, separate official-client sessions, multiple users, namespace-only simulation, synthetic byte counters, lab routers or a relay that forwards all payload through one VPS do not prove the required physical one-session distribution.

### 6.3 Current implementation boundary

V8 distributor code proxies remote measurement streams through the ingress and records relayed byte counters. It is explicitly INTERMEDIATE. The V9 ECMP candidate has CI/lab evidence (including A1–A7 in the recorded lab campaign), but this is not proof of production physical multi-node DL+UL contribution. The final §6.1 acceptance remains OPEN / NOT PROVEN until tested on the real physical VPS fleet using the official client.

## 7. Installation and operating constraints

The installation experience must remain simple, idempotent and safe:
- one stable Controller entrypoint and one stable node entrypoint sharing a reviewed installer core;
- config-first validation and clear edit/resume instructions;
- explicit ToS acceptance before creating a resident agent or privileged service;
- no hidden service, persistence, user, firewall or membership mutation before consent and successful preflight;
- safe backups, atomic updates, rollback and identity preservation;
- no silent overwrite of existing configuration;
- no arbitrary downloads or execution of unverified release bytes;
- status output that distinguishes configuration required, consent required, pending synchronization, enrolled, management online/offline and failure;
- clean uninstall/leave/revocation behavior.

The target VPS-0 install creates Controller + native node automatically; it must not require an operator to remember to add NodeActive=1. VPS-1 installs the native node and provisions the shared Guest bridge. Every later VPS/server uses the same node installation and automatically joins after consent. There is no standalone install mode for this project.

Port 8080 remains the only mandatory inbound Swarm port unless the operator explicitly approves and documents a protocol change. OoklaServer.properties remains the single authority for official measurement ports. Do not open UAEG, SSH or other ports as hidden Swarm prerequisites. Preserve existing UAEG and unrelated host configuration; UAEG is not a runtime dependency and must not be modified as a shortcut.

The legacy install.sh path currently has a different consent/standalone behavior and must not be presented as the supported installation path. The stable entrypoints are install-controller.sh and install-node.sh, subject to release-tag and CI verification.

## 8. VPS lifecycle and release gates

- Development and pre-beta validation: VPS-0 and VPS-1.
- VPS-0: Controller + native node; one member, counted once.
- VPS-1: official F-Node + native member + initial Guest provisioner.
- VPS-2: not deployed with this project yet.
- Production Beta starts only when the operator deploys the verified beta release to VPS-2. Install + consent automatically joins VPS-2.
- Production Beta validates the complete contract across VPS-0, VPS-1 and VPS-2: membership, Controller root management, Guest bridge, P2P, direct DL/UL contribution, recovery, security, stability and rollback.
- Production Final is declared only after all mandatory physical, security, soak, operational and rollback gates pass on the same release and the operator explicitly approves promotion.

Do not conflate a CI lab, local test, VPS-0/VPS-1 development, beta-ready artifact, actual VPS-2 deployment and Production Final.

## 9. Evidence and status vocabulary

Use these labels consistently:
- TARGET: approved required behavior, not claimed implemented.
- IMPLEMENTED: source path and commit exist; tests/evidence still stated separately.
- PASS_LAB: test passed in a controlled lab/CI environment.
- PASS_REAL: tested on the named real physical host/network with evidence.
- INTERMEDIATE: useful partial implementation that does not satisfy final acceptance.
- INVESTIGATION: candidates under evaluation; no final conclusion.
- NOT_RUN: no test executed.
- BLOCKED: cannot test due to an identified prerequisite.
- NOT_IMPLEMENTED: no implementation exists.
- SUPERSEDED: old instruction retained for history only.

Every acceptance claim includes exact commit SHA, environment, command, result, test artifact/report and remaining limitations. CI must pass on the exact release candidate SHA. A passing lab test is never presented as physical production proof.

## 10. Read-only governance and future agents

The Architecture Constitution and Operator Architecture Amendment are read-only unless the operator gives explicit, dated permission in the active conversation. Every agent must read both in full before repository work, then read this Contract, README, START_HERE, CURRENT_STATE and all task-relevant architecture/operations/evidence docs.

If implementation conflicts with approved design, fix implementation. If a genuine design change appears necessary, stop and submit a proposal; do not silently alter the locked documents or implement a weaker interpretation. Historical prompts/reports remain evidence only and must be clearly labelled superseded where they conflict.

A textual read-only instruction is not technical immutability. CODEOWNERS and a CI blob-hash guard have been added; they detect ownership gaps and accidental file changes. The repository still has no active branch protection/ruleset verified, so mandatory owner review is not technically enforced. Do not claim technical locking until GitHub rules are enabled and inspected.

## 11. Current source baseline — truth, not target

The following facts were checked against the reconciliation branch source at the audit baseline:
- internal/swarm.ToSVersion is still tos-2026-11-29.
- internal/consent stores durable versioned, NodeID-bound consent and an AdminAuthorized boolean; Check requires explicit current-version consent and dedicated-host declaration.
- internal/swarm/agent.go automatically retries node enrollment after consent and requires a trust anchor for signed P2P snapshot verification.
- internal/control/api.go automatically admits an ordinary role=node enrollment after consent/version match, key fingerprint binding, single-use challenge proof, endpoint policy and durable registry write. Privileged roles currently use an operator role grant.
- cmd/speedtestserver/main.go still makes VPS-0's native node role depend on NodeActive=1; absent/0 is Controller-only. This is not the approved default target.
- internal/swarm/maintenance.go and internal/control/api.go implement a closed typed maintenance set, not root-equivalent host administration.
- guest/src/worker.ts currently validates Controller-signed discovery records; it does not implement the complete node-signed metadata bridge.
- installer/install-core.sh still exposes optional --admin-authorized and manually requests NodeActive=1 for Controller+node.
- install.sh is a legacy path with separate consent semantics and standalone behavior; it is not the supported target installer.
- internal/native/distributor.go implements V8 ingress proxying; remote payload transits the ingress.
- tests/v9/ecmp-lab.sh and CI v9-lab provide lab evidence only, not physical VPS acceptance.

The complete gap-by-gap mapping is in [IMPLEMENTATION_GAP_REGISTER_2026-12-10.md](docs/architecture/IMPLEMENTATION_GAP_REGISTER_2026-12-10.md). No requirement in this section is considered complete merely because the source baseline was inspected.
