# OPERATOR ARCHITECTURE AMENDMENT — 2026-12-09
## Binding correction to the SpeedtestServerSwarm Architecture Constitution

**Status:** Operator-approved, binding, read-only architecture decision  
**Effective date:** 2026-12-09  
**Applies to:** Every installer, node, Controller, Guest Worker, protocol, runbook, test, release, agent and future implementation  
**Supersedes:** Every conflicting earlier statement in CONTRACT, README, SECURITY, TERMS_OF_SERVICE, architecture documents, runbooks, master prompts, reports and source comments.

> This amendment records the operator's explicit correction. It is not an implementation report and does not claim the code already satisfies these requirements.

## 1. Non-negotiable product definition

SpeedtestServerSwarm is one cooperative, independent Speedtest-server ecosystem. Every server on which this project is installed and whose owner accepts the installation terms becomes part of the same Swarm NetworkID automatically. Every member runs the native Swarm node/agent and can contribute eligible native Ookla measurement capacity. There is no permanent external-backend-only, reference-only, observer-only or standalone installation mode within this project.

The final measurement objective is that an unmodified official Ookla client connects to the existing registered VPS-1 endpoint (currently Ookla Server ID 75239) while multiple physical Swarm nodes—including VPS-1 and VPS-0, and later VPS-2 and further nodes—directly serve actual DL and UL payload belonging to that one client measurement session. No single VPS may be a mandatory transit relay or bottleneck for all remote measurement payload. Results remain genuine and client-computed.

## 2. Installation consent is the membership decision

**INSTALL + ACCEPT THE TERMS = AUTOMATIC SWARM MEMBERSHIP. DECLINE = DO NOT INSTALL.**

There is no per-node manual approval, invitation acceptance, administrator click, allow-list action or post-install human enrollment approval. The owner makes one explicit, informed decision during installation. That decision accepts the project ToS, automatic membership, sharing operational/node metadata, eligible participation in cooperative measurement, and the Controller's full root-equivalent administrative authority described in §3.

After acceptance, the installer validates the host, creates/restores durable unique NodeID and node keys, binds the installation to the trusted NetworkID and Controller trust anchor, records durable versioned identity-bound consent, starts the native measurement service and Swarm Agent, submits proof-of-possession registration, establishes peer/Guest discovery, and activates Controller-managed privileged administration when authenticated Controller connectivity is available.

Cryptographic verification, proof-of-possession, replay protection, NetworkID validation, host compatibility and policy checks are automatic security checks, not human approval gates. A valid installation must not be silently left in permanent standalone mode.

If Controller is temporarily unreachable, the node remains an automatically accepted member in a clearly reported MEMBER_PENDING_SYNC / MANAGEMENT_PENDING_CONNECTIVITY state. It retries registration and discovery through trusted Guest/peer paths and synchronizes automatically when connectivity returns. No human approval is requested on recovery. Until the node authenticates the Controller and completes the secure management channel, it must not claim remote root management is online. This is a connectivity limitation, not rejection or optional standalone mode.

The installer must clearly explain scope before consent. If the owner does not agree, installation aborts without installing a resident agent, privileged service, persistence or partial Swarm membership.

## 3. Controller has full root-equivalent authority over every member

The Master Controller on VPS-0 has full root-equivalent remote administrative authority over every accepted Swarm member. This is an explicit product requirement and material condition of installation consent.

This supersedes every previous statement that Controller access is limited to typed maintenance, project-directory-only operations, service-only operations, optional admin-authorized consent, or that general OS/root administration must remain outside Swarm.

The Controller-managed capability must be able to perform, when operationally required:
- OS package and security updates;
- project/software updates, verified binary replacement, configuration migration and rollback;
- service/systemd management, restart and reboot;
- filesystem, ownership, permission and storage repair;
- network, routing and firewall configuration/repair;
- dependency installation and repair;
- diagnosis, log collection, resource inspection and health recovery;
- legitimate host-level administrative repair actions necessary to maintain the member;
- owner-assisted manual administration initiated through the Controller management surface.

The implementation method is not prescribed. It may use a dedicated privileged management agent, mutually authenticated transport, signed administrative jobs or another secure mechanism. The outcome must be genuine root-equivalent authority on each member—not a restricted allow-list of typed commands. Do not grant root to peer nodes or Guest Worker: only the authenticated Master Controller management plane has this authority.

This authority is disclosed and accepted at installation; it is not hidden. It does not transfer VPS ownership, provider-account ownership, billing ownership or control of credentials held outside the member host. The owner remains responsible for the provider account and retains out-of-band recovery capability. Revocation/leave/uninstall must be documented; after a member is removed and trust revoked, Controller authority ceases.

### 3.1 Mandatory security controls

Full authority does not mean unauthenticated or unlogged execution. Required safeguards:
- strong per-node identity and mutual authentication;
- Controller-only authorization of privileged jobs;
- signed, integrity-protected administrative requests and authenticated transport;
- replay protection, job identifiers, expiry, idempotency and bounded execution;
- durable audit records of actor, target, intent, start/result and relevant output;
- least exposure of management listeners and no public unauthenticated shell;
- secret/key protection, rotation, revocation and recovery;
- safe handling of interrupted updates, atomic replacement and rollback;
- separation of Controller authority from peer gossip and Guest data;
- no sharing of root passwords or private keys between nodes;
- no execution of untrusted content merely because Guest stored or forwarded it;
- owner-visible disclosure and documented emergency disable/recovery.

The Controller may initiate legitimate host-level action without asking the owner to approve every individual command; the owner accepted this administrative authority during installation. Actions must remain authenticated, authorized, auditable and within the accepted project-management purpose. Never describe this as typed-maintenance-only.

## 4. Canonical infrastructure topology

| Component | Mandatory role |
|---|---|
| VPS-0 | One Master Controller and one native Swarm measurement node; counted once |
| VPS-1 | Official Ookla F-Node (currently Server ID 75239), native Swarm node, measurement contributor, initial/designated Cloudflare Guest provisioner |
| VPS-2 | Not yet deployed with this project; upon installation and acceptance, automatically becomes a native Swarm member and Production Beta physical acceptance target |
| Every subsequent project VPS/server | Automatically becomes a native Swarm member upon installation and acceptance; no F/STC/H classification exception |
| Cloudflare Guest Worker | Shared external discovery/metadata bridge for the NetworkID; not a VPS member, measurement server or root administrator |
| Official Ookla client | Unmodified measurement client; primary acceptance scenario uses registered VPS-1 endpoint |
| Operator/host owner | Owns infrastructure, makes one-time informed installation decision, controls provider account and out-of-band recovery |

F-Node, STC-Node and H-Node describe functional/hosting capabilities, not membership eligibility. VPS-0 and VPS-1 are both members. VPS-1 is not a static backend, external reference exception, read-only Swarm outsider or passive test target. VPS-2 has not been deployed with this project yet; never report it installed or enrolled.

## 5. Control plane, P2P and membership semantics

There is one NetworkID and one Master Controller authority. Each node has a unique durable NodeID and private identity key. All members exchange signed, bounded, freshness-aware information through direct P2P and the shared Guest bridge.

Automatic membership means:
- no manual approval or per-node allow-list after valid install + accept;
- automatic proof-of-possession registration and membership synchronization;
- Controller automatically recognizes valid installations belonging to its configured NetworkID;
- identity and membership remain durable across restart/update;
- duplicate, foreign-network, malformed, revoked, replayed or cryptographically invalid identities are automatically rejected as security failures, not sent for human approval;
- removal/revocation is a distinct operator-authorized lifecycle action and propagates;
- every valid member can discover other members, Controller locator, Guest locators, endpoints, health, capacity and version;
- bounded P2P gossip and Guest exchange complement direct Controller synchronization.

VPS-0 remains the single policy and membership authority. Automatic admission is the policy; Controller records and signs resulting membership state. It does not wait for a human to approve each valid node. No peer or Guest becomes a second Controller.

## 6. Cloudflare Guest Discovery — shared information bridge

VPS-1 is the designated initial Guest provisioner and holds the operator-supplied Cloudflare API token locally, with the narrowest practical deployment/maintenance scope. The token is never sent to Worker, other nodes, logs, reports or Git. Provisioning from VPS-1 creates/updates the shared Worker and persistent storage. The resulting Guest URL is shared with the whole Swarm; Worker is not exclusive to VPS-1.

Guest is more than a static Controller-document cache. It is a shared, bounded, authenticated store/forward discovery bridge through which all nodes exchange:
- Controller locator and fallback locators;
- NetworkID and public trust metadata;
- signed membership/revocation snapshots;
- node-signed identity-bound announcements;
- node endpoint and endpoint revision;
- health, capacity, DL/UL contribution, version, last-seen, sequence and expiry;
- approved Guest locator set and recovery metadata;
- signed automatic-registration requests/receipts for eventual Controller synchronization.

Node-originated announcements are signed by the originating node. Guest validates structure, signature, NetworkID, membership/identity binding, sequence, expiry and size/rate limits; it stores and serves the verified envelope without rewriting its meaning. Receivers independently verify records. Stale cached records are labelled stale/last-known-good and never prove current liveness.

When VPS-0/Controller is offline, Guest and reachable peers continue helping existing members discover one another, share valid node state, locate Controller and queue/relay signed automatic-registration information. A new accepted installation does not require manual approval when Controller returns. Guest does not acquire root authority, create policy, sign as Controller, independently revoke members or become a Controller replica. It never carries Ookla measurement payload.

If Guest is unavailable, direct Controller and P2P paths continue. If Controller and all discovery paths are unavailable, nodes retain bounded last-known-good state and retry; they must not fabricate membership or promote themselves. Native measurement on already trusted nodes continues subject to freshness/security lease policy.

## 7. Measurement data plane — final objective

The official client continues to use one logical registered endpoint:
- hostname: speedtest.lumajangnetworks.my.id;
- port: 8080;
- Ookla directory Server ID: 75239;
- physical registered host: VPS-1.

The endpoint and server identity remain compatible with the official client. The client is not modified and is not instructed to combine independent server results.

The network/data-plane mechanism distributes eligible measurement connections/flows of the same official-client session to multiple native physical nodes. VPS-1 serves its assigned share; VPS-0 contributes directly; VPS-2 and future members join according to health and capacity. Each assigned node terminates and serves its own measurement flow and sends/receives payload directly with the client using a validated symmetric path. A Swarm VPS must not forward all remote payload for other nodes. Cloudflare is never in the payload path.

Required final proof:
- one official, unmodified client session to VPS-1 registered hostname/Server ID;
- at least two independent physical nodes contribute actual DL payload;
- at least two independent physical nodes contribute actual UL payload;
- per-node native counters and physical NIC counters corroborate contributions;
- no single VPS carries all remote payload transit;
- genuine client result, no byte/result inflation, client EXIT=0;
- loss/control channels and session semantics remain coherent;
- capacity/health-aware steering and safe withdrawal/recovery;
- matched VPS-1-only baseline and rollback to ordinary single-node service.

Anycast/ECMP, provider L4 with direct server return, LVS/eBPF/kernel steering or another method may be evaluated. Method is flexible; final behavior is not. V8 application relay may be retained only as explicitly labelled intermediate/fallback. It is not final acceptance because it transits remote payload through an ingress. DNS round-robin, multiple independent client sessions, namespace-only tests, synthetic byte counters or lab routers do not prove physical one-session distribution.

Protocol-level daemon UUID/session compatibility, TLS identity, per-connection handshake behavior, UDP loss-channel affinity and symmetric return routing must be tested against the real official client before selecting final steering. Never assume directory Server ID 75239 is the same field as native daemon protocol UUID.

## 8. VPS lifecycle and milestone boundaries

- Development and pre-beta validation use VPS-0 and VPS-1.
- VPS-0 is Controller + native member, not Controller-only in target operational configuration.
- VPS-1 is official F-Node + native member + Guest provisioner.
- VPS-2 is not deployed with this project yet.
- Production Beta begins when operator deploys beta release to VPS-2; VPS-2 automatically becomes a member upon install + accept.
- Production Beta validates the complete contract on VPS-0, VPS-1 and VPS-2, including root management, automatic membership, Guest bridge, direct DL/UL contribution and recovery.
- Production Final is declared only after all mandatory physical, security, stability, soak, rollback and operational acceptance gates pass on the same release and operator approves promotion.

Do not conflate CI lab, VPS-0/VPS-1 development, beta-ready release preparation, actual VPS-2 deployment and Production Final.

## 9. Installation UX and operating constraints

Keep installation simple and repeatable. Explain ToS/root authority before consent. Accepted installation configures native node and automatic membership; there is no separate "install node but stay outside Swarm" mode. Decline aborts installation. Config-first/idempotent installation, safe backups, non-destructive validation, signed artifacts, durable identity, rollback and service health checks remain mandatory. Preserve existing UAEG installation and unrelated host configuration unless operator explicitly authorizes a migration/change. The project is independent; UAEG is not a runtime dependency and must not be modified as a shortcut.

Port 8080 remains the only mandatory inbound Swarm port unless an operator-approved documented protocol change is made. Optional Ookla properties ports remain governed by official-format properties. Never expose privileged management as unauthenticated public shell.

## 10. Read-only governance

This amendment and Architecture Constitution are operator-controlled, read-only design baselines.

Every agent, developer, reviewer and future AI session MUST:
1. Read this entire amendment and the entire Architecture Constitution before repository work.
2. Read CONTRACT, README, START_HERE, CURRENT_STATE and all relevant subsystem docs.
3. Treat this amendment as the binding correction for every earlier contradictory statement.
4. Never edit this amendment or Architecture Constitution without explicit, dated operator permission in the active conversation.
5. Never weaken automatic membership, root-equivalent Controller authority, Guest shared bridging, VPS-1 membership or physical direct DL/UL objective.
6. If implementation conflicts with design, fix implementation. If a design change appears necessary, stop and submit a proposal; do not implement it.
7. Preserve historical reports/prompts as history but mark them SUPERSEDED/HISTORICAL where they might mislead. Do not rewrite history to pretend a prior implementation had capabilities it did not have.
8. Report exact paths, line ranges, SHAs, test commands and evidence. Do not claim CI green or real-host PASS without checks for exact commit.
9. Keep design status, implementation status and acceptance evidence separate.
10. Treat an unapproved change to either locked architecture file as a governance failure.

A GitHub CODEOWNERS/ruleset/branch protection mechanism should enforce this policy technically where permissions permit. A textual read-only statement alone is not a technical lock. If enforcement cannot be configured by the available connection, report the gap and exact owner action; do not claim protection is active.

## 11. Required downstream reconciliation

All active documents must agree with this amendment, especially CONTRACT, README, SECURITY, TERMS_OF_SERVICE; START_HERE, CURRENT_STATE, production beta handoff and master prompt; all architecture documents covering roles, authority, discovery, data plane, feasibility and protocol parity; operations runbook, VPS-0/VPS-1 deployment and migration; installer help/templates and consent/version semantics; requirement traceability and readiness reports.

Historical prompts/reports must be clearly marked superseded when old claims conflict. Do not delete evidence. Do not alter source code as part of documentation-only reconciliation unless a separate implementation task is explicitly authorized.

## 12. Mandatory acceptance checklist

- [ ] Every accepted installation automatically becomes a Swarm member without manual approval.
- [ ] Declining ToS aborts installation cleanly.
- [ ] Controller root-equivalent administration works on every member, with secure audit and recovery.
- [ ] VPS-0 is Controller + native node and counted once.
- [ ] VPS-1 is official Ookla F-Node + native member + Guest provisioner.
- [ ] VPS-2 remains undeployed until operator begins Production Beta; its install auto-enrolls.
- [ ] All nodes exchange signed node state over P2P and Guest.
- [ ] Guest bridges information but never carries measurement payload or obtains root authority.
- [ ] Controller outage does not require human approval for accepted nodes to synchronize when it returns.
- [ ] Official client connects to VPS-1 registered endpoint unchanged.
- [ ] At least two physical nodes contribute actual DL and at least two actual UL in one session.
- [ ] No single VPS is mandatory transit for all remote measurement payload.
- [ ] Native byte counters, NIC counters, client result and loss semantics corroborate the result.
- [ ] All mandatory CI checks pass on exact SHA.
- [ ] Documentation and installer/ToS version are coherent.
- [ ] Architecture lock is technically enforced or limitation is explicitly reported.

**Final rule:** no future code, agent, implementation shortcut or test reinterpretation may reduce these requirements. Methods may change; the approved end state may not.
