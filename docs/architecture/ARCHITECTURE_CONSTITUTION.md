# ARCHITECTURE CONSTITUTION — SpeedtestServerSwarm

**Document ID:** SSC-ARCH-001  
**Version:** 1.2  
**Effective date:** 2026-12-10 (WIB)  
**Status:** OPERATOR-APPROVED ARCHITECTURE BASELINE — LOCKED / READ-ONLY  
**Scope:** Product purpose, topology, authority, membership, discovery, data plane, security, operations and acceptance  
**Repository:** `smahud/SpeedtestServerSwarm`

> **IMMUTABILITY NOTICE — MANDATORY FOR EVERY AGENT**
>
> This document is the operator-approved architecture constitution. It is
> intentionally read-only. No AI agent, coding agent, developer, reviewer,
> CI job, formatter, documentation task or automated maintenance process may
> edit, delete, rename, move, regenerate, reformat, partially replace or
> silently supersede it.
>
> A change is permitted only after the operator gives an explicit instruction
> that authorizes changing this exact constitution. Silence, a new prompt,
> an implementation inconvenience, a failing test, a green CI result, a PR
> suggestion or an agent's technical opinion is NOT authorization.
>
> If implementation, another document, a test, a prompt or a provider
> limitation conflicts with this constitution, STOP the conflicting work,
> preserve evidence and report the conflict to the operator. Do not change
> this document to make the implementation appear compliant.
>
> Version 1.2 is an operator-authorized amendment dated 2026-12-10, issued
> after the operator explicitly corrected the ToS and Controller-authority
> scope. It supersedes version 1.1 only where the v1.2 amendment record
> states; all unaffected architecture and acceptance requirements remain
> in force. Version 1.2 is locked/read-only again and does not claim every
> capability is already implemented or proven.

---

## Amendment record — v1.2 (operator-authorized, 2026-12-10)

This explicit operator-authorized amendment corrects project-fleet and
Controller-authority scope without changing the approved V9 measurement
target:

1. VPS-0 and VPS-1 are the only pre-existing project development hosts and
   are explicitly deemed to have accepted ToS `tos-2026-12-10` by the
   operator's 2026-12-10 decision. Preserve their existing NodeIDs; no
   second interactive ToS acceptance is required for either host.
2. VPS-2 is not yet deployed. VPS-2 and every future project VPS must
   explicitly accept the current ToS in the same installer invocation
   before project mutation; acceptance, installation and automatic
   membership remain inseparable.
3. Exactly one project NetworkID and one cooperative fleet exist. Every
   project VPS is a native member; no installed non-member, standalone,
   optional-enrollment, multi-tenant or independent-NetworkID mode exists.
4. The Master Controller has full root-level host-administration authority
   over every project VPS, including VPS-0 itself, VPS-1, VPS-2 and all
   future project nodes. NetworkID/NodeID are cryptographic identity and
   task-target checks, not opt-in or authority-scope carve-outs.
5. The old `tos-2026-11-29` record alone is not the source of approval for
   VPS-0/VPS-1; the explicit operator decision is. Implementation must
   persist the approved current-version consent for those existing
   identities without prompting again. No other pre-existing project VPS
   or user exists at this baseline.

The amendment is limited to the clarifications above. Full Controller
authority remains secured by signed, authenticated, encrypted and audited
privileged execution. The V9 target, Guest discovery-only role,
dedicated-host rule and all unaffected invariants remain unchanged.
Version 1.2 is locked/read-only after this amendment.

## 0. Authority, scope and interpretation

### 0.1 Purpose

SpeedtestServerSwarm exists to operate one cooperative network of native,
Ookla-compatible measurement servers. Every project-installed VPS/server
must become a native Swarm member. Members discover one another, exchange
verified information, recover from outages and cooperate to serve genuine,
unmodified official Ookla clients.

The decisive product outcome is:

**A client connects to the existing official VPS-1 endpoint (currently
registered as Ookla Server ID 75239), while VPS-0 and other eligible physical
Swarm nodes also directly serve actual download and upload measurement
payload belonging to that same official-client session. No participating
Swarm VPS may be the mandatory transit relay or payload bottleneck for all
remote measurement traffic.**

The product is not complete merely because it has a dashboard, a member
registry, multiple independent servers, multi-user load balancing, a
connection relay, a successful lab simulation or green CI.

### 0.2 Authority hierarchy

For architecture and product intent, apply this order:

1. Explicit, dated operator decisions.
2. This locked Architecture Constitution.
3. The binding implementation contract (`CONTRACT.md`), which must be
   reconciled to this Constitution.
4. Canonical architecture, security, operations and acceptance documents.
5. `README.md`, installer help and user-facing documentation.
6. Source code, tests, CI configuration and runtime configuration.
7. Current execution reports and evidence.
8. Historical prompts, reports, comments and old repository references.

A lower-level item cannot redefine a higher-level decision. If a lower-level
item disagrees, it is stale, incorrect, incomplete or an implementation
defect until the operator decides otherwise.

Historical reports must remain historically honest. Do not rewrite an old
report to pretend that an earlier implementation already followed this
Constitution. Mark it historical and create a new dated correction or
execution record.

### 0.3 Design, implementation and evidence are separate

Every future document and report must distinguish:

- **TARGET:** required final behavior.
- **IMPLEMENTED:** present in source code.
- **PASS_LAB:** verified in an isolated lab.
- **PASS_REAL:** verified on the required real physical infrastructure.
- **INTERMEDIATE:** useful working milestone that does not meet the final
  acceptance criteria.
- **INVESTIGATION:** candidate or hypothesis not yet proven.
- **NOT_RUN / BLOCKED / FAIL:** not tested, cannot proceed or failed.

A diagram is not evidence. Source code is not evidence of live deployment.
A namespace lab is not evidence of a multi-VPS physical deployment.
A successful official-client run through a relay is not evidence of direct
multi-node payload service.

### 0.4 Read-only change control

The following rules are mandatory:

1. Every new agent session must read this entire document before editing,
   evaluating or proposing architecture changes.
2. Agents must then read the current `CONTRACT.md`, `README.md`,
   `docs/context/START_HERE.md`, `docs/context/CURRENT_STATE.md`,
   canonical role/discovery documents and the current traceability/evidence
   records. Those documents are downstream references and must agree with
   this Constitution.
3. Agents may quote, link, summarize or derive implementation tasks from
   this file. They may not modify the file.
4. A suspected omission or contradiction must be reported separately with
   exact section references, evidence, impact and a proposed amendment.
5. Only an explicit operator instruction may authorize an amendment. The
   instruction must identify the intended change and scope. An amendment
   must receive a new version/date and an operator-approved rationale.
6. Never let a code change, provider limitation, agent preference, test
   convenience or documentation cleanup silently amend the architecture.
7. Do not create a competing “new final architecture” document to bypass
   this lock. New implementation specifications must link back to this
   file and remain subordinate to it.

**Repository protection note:** Git file contents alone cannot enforce
read-only permissions. GitHub path protection requires repository rules
and a required code-owner review. The available GitHub connection did not
provide permission to inspect or configure branch-protection settings.
The normative lock above is binding immediately; technical GitHub
enforcement must be verified/configured by the repository owner.

---

## 1. Product invariants — never violate

1. One SpeedtestServerSwarm NetworkID and one coherent cooperative fleet.
2. Every production installation of this project is a native Swarm member; no standalone, unenrolled or static-backend exception exists.
3. VPS-0 is the one Master Controller and also a native measurement node, represented exactly once in membership.
4. VPS-1 remains the official Ookla F-Node and is a native Swarm Node; onboarding must preserve its registered identity and production service.
5. VPS-1 is the initial designated Guest Worker provisioner; Guest remains external discovery infrastructure.
6. VPS-2 and every subsequent project installation automatically enroll after install-time ToS acceptance, dedicated-host validation and verified Controller trust. No manual per-node approval is required.
7. Every member host is dedicated to OoklaServer/Swarm with no unrelated mixed application workload. Only the OS and necessary management/security/monitoring/backup/recovery infrastructure may coexist.
8. The operator's explicit 2026-12-10 approval accepts the current ToS for existing VPS-0 and VPS-1; VPS-2 and every future project install explicitly accepts during the same installer invocation. The owner delegates full root-level OS administration over every project VPS to the Master Controller, including VPS-0 itself.
9. Controller authority includes OS/package updates, dependency management, project installation/update/configuration, systemd, firewall/network changes, diagnostics, repair, recovery, reboot, rollback and arbitrary root-level commands/scripts. Examples are not a closed allowlist.
10. Every project VPS is a member of the single project NetworkID; there is no installed non-member host or independent-NetworkID mode. NetworkID/NodeID are cryptographic identity and target-binding checks, not authority-scope carve-outs. Cloudflare Guest remains discovery-only and does not grant Cloudflare account access.
11. Only the Master Controller may originate host-administration tasks. Ordinary nodes, P2P peers and Guest Workers have no host-admin authority.
12. Full root administration must use authenticated/encrypted transport, signed target-bound expiring tasks, replay protection, durable audit and a root-owned privileged executor separated from the least-privilege network-facing daemon. No shared root password or unauthenticated public shell.
13. P2P and Guest Discovery provide decentralized information availability; neither creates a second Controller or admin authority.
14. Cloudflare Guest is shared metadata infrastructure, not a VPS node, measurement server or measurement-payload proxy.
15. The official client remains authentic and unmodified. The server adapts to the official client; the client is never modified to fit the Swarm.
16. The client sees one registered logical Ookla endpoint for the target session. Do not ask it to combine multiple server IDs, hostnames or independent test results.
17. The same official-client session must receive real DL and UL service from at least two physical Swarm nodes.
18. Each serving node terminates and handles its assigned measurement flow directly. No Swarm VPS may forward all remote measurement payload for other nodes.
19. The official client's own measurement and aggregation semantics remain intact. No synthetic traffic, duplicated byte accounting, fabricated throughput, result manipulation or ranking manipulation.
20. Control, membership, discovery and health traffic are separate from large measurement payload.
21. A failure of Controller, Guest or a peer must not stop the independent native measurement service of healthy nodes.
22. No new mandatory paid service, network provider, database or framework may be adopted without an explicit operator decision.
23. Installation must remain simple, repeatable, auditable, transactional and reversible. ToS acceptance, installation and automatic membership are one flow.
24. Keep the Go native daemon, systemd, signed release model, bounded P2P and the smallest practical architecture. Do not over-engineer.
25. A final production claim requires physical evidence, not only code, tests, documentation, a release or green CI.

## 2. Canonical topology and identities

### 2.1 Logical topology

There is one NetworkID containing:

- one Master Controller, initially on VPS-0;
- all native Swarm Nodes on project VPS/server installations;
- one or more shared Guest Discovery Workers running on Cloudflare;
- one official-client-facing logical Ookla endpoint, initially the registered
  VPS-1 endpoint for the primary distribution pilot.

The Master Discovery API is served by the Master Controller. It is not a
separate VPS or Cloudflare service.

### 2.2 VPS roles

| Host | Required final role | Responsibilities |
|---|---|---|
| **VPS-0** | Master Controller + Native Swarm Node | Sole network authority; signed membership/policy/discovery; native Ookla measurement capacity; participates in DL/UL distribution |
| **VPS-1** | Official Ookla F-Node + Native Swarm Node + initial Guest provisioner | Preserves registered Ookla endpoint/ID 75239; runs native Swarm Agent and measurement service; contributes DL/UL; provisions and maintains the shared Cloudflare Guest |
| **VPS-2** | Native Swarm Node (STC Functional classification) | Automatically enrolls, shares information and contributes eligible measurement capacity |
| **Future VPS/server** | Native Swarm Node | Same automatic enrollment and cooperative behavior; capability depends on measured health/capacity |
| **Cloudflare Guest Worker** | Shared external discovery bridge | Stores, verifies, serves and forwards bounded signed metadata for the whole NetworkID; never joins as a VPS node |

The F-Node, STC-Node, H-Node and E-Node labels describe operational
classification, Ookla status or capability. They do not determine Swarm
membership and do not create different security authorities.

VPS-0 and VPS-1 are both native members. VPS-1 is not a static backend,
external reference, read-only exception or server that only VPS-0 knows
about.

### 2.3 Runtime roles

The production runtime roles are:

- `controller+node`: VPS-0 only in the initial deployment. The Controller and native measurement service run on the same host and are represented as one member identity, counted once.
- `node`: VPS-1, VPS-2 and every subsequent native member.
- Guest Worker: external Cloudflare deployment, never a daemon role.

VPS-0 MUST run as controller+node in production. `NodeActive=1` is mandatory in its production configuration; absent/0 must fail validation. The prior controller-only production option is withdrawn. A controller-only process may exist only in isolated tests and must never be reported as a production installation or member.

Every valid production installation automatically joins the same NetworkID after explicit same-invocation ToS acceptance, dedicated-host preflight and verified Controller trust.

### 2.4 Identity layers must not be conflated

There are separate identities:

1. **Network identity:** stable NetworkID derived from the persistent
   Controller signing identity.
2. **Controller identity:** persistent Ed25519 signing keypair; its public
   key is the trust anchor.
3. **Node identity:** one durable Ed25519 keypair per physical node; NodeID
   is bound to its public-key fingerprint.
4. **Guest locator:** public HTTPS URL of an approved Cloudflare Worker.
5. **Ookla directory identity:** public registered server entry, currently
   VPS-1 Server ID 75239.
6. **Native protocol identity:** the daemon's protocol-level `SERVERID`
   UUID and any per-session UUIDs.

Changing a domain, IP, route, Guest URL or physical VPS does not create a
new NetworkID or silently rotate a cryptographic identity. Ordinary
Controller relocation preserves the Controller signer, NetworkID and node
identities. Key rotation is a separate explicit trust-transition procedure.

The Ookla directory Server ID 75239 is not the same thing as the daemon's
protocol-level `SERVERID` UUID. Current native source generates a
per-process UUID. Before direct multi-node serving is accepted, official
client behavior with per-connection protocol UUIDs must be established.
Do not blindly copy or clone protocol identities across daemons. If a
shared logical identity or session-state mechanism is required, design and
test it without violating Ookla rules or changing the client.

---

## 3. Control plane and administrative authority

### 3.1 Master Controller

The Master Controller on VPS-0 is the sole authority for the one project NetworkID. It owns or controls the persistent NetworkID and Controller signing identity, enrollment policy and membership registry, signed membership snapshots and revocation records, approved node roles/capabilities, controller locator/fallbacks, approved Guest locator list, signed network policy and release/update announcements, authenticated operator administration, and **full root-level OS administration of every project VPS**: VPS-0 itself, VPS-1, VPS-2 when deployed and every future project node.

Full host authority includes OS/package updates, dependency management, project/OoklaServer installation/update/configuration, systemd/service lifecycle, firewall/network changes, diagnostics, repair, recovery, reboot and rollback. The Controller may authorize arbitrary root-level commands/scripts; the examples are not a closed allowlist. The operator's explicit 2026-12-10 decision accepts `tos-2026-12-10` for existing VPS-0 and VPS-1. VPS-2 and all future installs accept during the same installer invocation. There is no separate `--admin-authorized` flag or per-command owner prompt.

The Controller is not a mandatory payload router. It must not be in the measurement data path merely because it owns the control plane.

### 3.2 Operator and host-owner boundaries

The operator retains final decisions over infrastructure, credentials, release signing, provider purchases, production cutovers and Ookla registration. The host owner retains legal ownership of each project VPS but delegates full root-level operational administration to the Master Controller over the entire project fleet. This includes VPS-0's own host; the Controller must support safe self-administration and self-update through the same signed/audited executor model.

There is no project-installed non-member VPS or second independent NetworkID. NetworkID + NodeID binding verifies task identity and destination; it does not exclude any project VPS. This host delegation does not grant Cloudflare account credentials or authority over unrelated external infrastructure. The owner may leave/uninstall through the defined revocation path; local leave immediately disables the executor, including when offline.

The privileged channel must be authenticated and encrypted. Each task is Controller-authorized, cryptographically signed, bound to NetworkID + target NodeID, expiry-bounded, replay-protected and durably audited. A root-owned local executor runs separately from the least-privilege network-facing daemon. No shared root password, unauthenticated public shell or per-peer command authority is allowed. These controls secure full root authority; they do not reduce it to the old typed-only action set.

UAEG remains an independently protected owner-approved management facility. It is not a runtime dependency for Swarm membership, peer communication or measurement and is not the only permitted maintenance channel.

### 3.3 Controller unavailable

When VPS-0 is unreachable, healthy native services continue serving clients; already-enrolled nodes retain verified membership/trust state within the configured lease; P2P and Guest Discovery continue bounded verified information exchange; nodes do not self-promote; peers and Guest cannot create policy, membership, revocation or administrative authority; new membership grants and new Controller-issued admin tasks wait for a trusted Controller path. Already-issued admin tasks are accepted only within their short signed validity window; expired, revoked, replayed or target-mismatched tasks are rejected.

A new installation may discover the Controller through Guest or a peer, but it must complete verified Controller-authorized enrollment before installation is considered successful. If no trusted path exists, the installer rolls back instead of leaving a standalone or pending-unenrolled production installation. Guest is not an offline enrollment or administration authority.

If all trusted paths are unreachable, convergence is impossible until a trusted path returns. Never promise otherwise.

### 3.4 Controller recovery

When VPS-0 returns:

1. Nodes reconnect using their active verified locator, last-known-good
   locator, bounded signed fallbacks and approved Guest/peer discovery.
2. The Controller verifies node identity, durable sequence, consent and
   current policy.
3. The Controller returns its latest signed membership/policy snapshot.
4. Nodes reconcile newer membership, revocation, endpoint and locator state.
5. Node announcements are reconciled with Controller-authorized membership.
6. Stale, revoked, foreign-network, replayed or expired information is
   rejected.
7. Nodes acknowledge applied revisions and resume normal synchronization.

No node may replace the Controller signer or create a new NetworkID merely
because VPS-0 was offline.

---

## 4. Universal automatic membership

### 4.1 No permanent exception

Every server on which this project is installed for Swarm operation must
run the native Swarm Agent and be a member of the same NetworkID. This
includes VPS-1, VPS-0's native role, VPS-2 and all later project hosts.

A node must not be left as a permanent static address in
`STS_DISTRIBUTOR_BACKENDS` or another manual backend list. Final
distribution membership is derived from verified Swarm membership and
current node eligibility.

### 4.2 Automatic enrollment conditions

Automatic membership means no manual per-node approval, manual peer-list editing, optional enrollment or installed non-member state. VPS-0 and VPS-1 use the operator-approved `tos-2026-12-10` acceptance recorded for their existing durable identities. VPS-2 and every future project install explicitly accepts `tos-2026-12-10` during the same installer invocation. All project VPS must pass dedicated-host/no-mixed-workload preflight, have a stable durable identity and valid pinned Controller trust anchor, reach the Controller directly or via a trusted Guest/peer path, and pass endpoint/policy validation.

The Controller automatically admits every valid project installation into the single NetworkID. Membership must not be refused merely because a node is not yet eligible for measurement distribution; capacity and health affect measurement eligibility, not project membership. For future installations, “automatic” does not mean silent consent or trust in an unverified Controller key: explicit same-invocation ToS acceptance and verified Controller trust are required. The existing VPS-0/VPS-1 acceptance is an explicit operator-approved decision, not inferred consent. If required trust or enrollment cannot be completed, the installer must not leave a successful standalone installation.

### 4.3 Enrollment lifecycle

1. Operator runs the single verified project installer on the dedicated host.
2. Installer presents the complete current ToS and dedicated-host/no-mixed-workload terms before any project mutation.
3. For VPS-0 and VPS-1, apply the operator-approved current-ToS acceptance to their existing NodeIDs without another prompt. For VPS-2 and every future install, the owner explicitly accepts `tos-2026-12-10` in that same invocation; decline/cancel means no project installation.
4. Installer preflights OS/architecture, dedicated-host suitability, network, ports and conflicting workloads.
5. Installer creates/restores durable Ed25519 identity and verifies/pins the Controller trust anchor; Guest URL is never itself a trust anchor.
6. Installer generates minimum validated role configuration, installs signed native measurement service, Swarm Agent and root-owned privileged executor.
7. Agent discovers Controller through last-known-good locator, bootstrap seed, signed fallbacks, known peers and approved Guest locators.
8. Agent requests a single-use challenge and signs the complete enrollment binder, including NodeID, endpoint, role and metadata.
9. Controller validates key fingerprint, challenge, current consent, endpoint, role, policy, revocation and NetworkID.
10. Every valid project installation is automatically admitted; Controller returns a signed membership snapshot. No per-node manual approval or capacity-based membership denial.
11. Node verifies and persists snapshot, membership and locator state; starts heartbeat, bounded P2P and Guest exchange.
12. Privileged executor becomes active only after secure admin-channel verification.
13. Installer verifies native health, membership, discovery and admin trust, then reports success.

If Controller cannot be reached, installer retries only within the bounded install transaction and then rolls back all incomplete project services/files/units. It must not report a successful pending or standalone installation.

### 4.4 Membership and measurement eligibility are distinct

A valid member is not automatically eligible for new measurement flows.
Eligibility additionally requires:

- fresh membership and revocation state;
- current signed node announcement;
- successful endpoint/health checks;
- valid native measurement service;
- capacity and load within policy;
- no drain, maintenance or offline status;
- data-plane reachability and compatible endpoint configuration.

A member can remain known while temporarily ineligible for new sessions.

---

## 5. Discovery and node-to-node information exchange

### 5.1 Two complementary paths

Every node uses both:

1. **Direct P2P:** bounded, authenticated peer-to-peer exchange of signed
   snapshots and node announcements.
2. **Shared Guest Discovery:** publish/fetch signed metadata through the
   approved Cloudflare Worker(s), providing rendezvous and store-forward
   when a direct peer or Controller path is unavailable.

P2P is not replaced by Guest. Guest is not a substitute for direct
measurement or Controller authority.

### 5.2 Information that must converge

Every authorized member should be able to learn and reconcile:

- NetworkID and Controller trust identity;
- current Controller locator, bounded fallbacks and locator revision;
- approved Guest locator list;
- member NodeIDs and public keys;
- node names and coarse public location/region metadata;
- public native service endpoints and ports;
- node software version and supported capabilities;
- node health, availability and draining state;
- measured DL and UL capacity;
- announcement sequence, observation time and expiry;
- membership changes and Controller-signed revocations;
- direct peer reachability observations;
- enough information to recover after restart, IP change, Controller outage
  or Guest outage.

Do not publish exact physical street addresses, private inventory,
credentials, private keys, operator tokens, internal-only endpoints or
sensitive host data through Guest or ordinary peer gossip. Exact physical
inventory remains protected Controller/operator data.

### 5.3 Node-originated announcements

A node announcement must be signed by that node's own Ed25519 identity and
include at least:

- NetworkID;
- NodeID;
- node-owned monotonic epoch/sequence;
- issued-at and expiry;
- public native endpoint(s);
- software version;
- capabilities;
- self-reported health and drain state;
- independently measured DL and UL capacity;
- bounded resource/load metrics required for steering.

A node may sign claims about itself. Another node's reachability observation
must be distinguishable as an observer-signed observation; a node cannot
silently rewrite another node's health or identity.

Receivers must verify:

- Controller-signed membership binds NodeID to the public key;
- node signature matches that member key;
- NetworkID matches;
- sequence/epoch is newer than the receiver's persisted high-water mark;
- record is within freshness and expiry bounds;
- endpoint is safe and passes the applicable reachability policy;
- member is not revoked under the newest trusted Controller state.

Guest is a courier/cache. The receiver remains responsible for
cryptographic and freshness validation.

### 5.4 Conflict and stale-record rules

- Highest valid node-owned sequence wins for that node.
- Duplicate and out-of-order records are harmless and deduplicated.
- A stale record cannot overwrite a newer persisted record.
- Guest cache presence is not proof of current node liveness.
- A node announcement is not a Controller membership grant.
- A peer observation does not replace the owner's signed self-announcement.
- Revocation is Controller-authoritative.
- If the latest revocation state cannot be reached, use bounded membership
  leases and safe degraded eligibility; never trust stale membership
  indefinitely.
- Eventual-consistency storage may return duplicate or older records.
  Correctness must not depend on a Cloudflare KV write being a global
  transaction or on a single Worker isolate's memory.

### 5.5 Sparse topology and recovery

The Swarm must not require a full mesh or manual full-registry injection.
Bounded peer selection and transitive propagation must support sparse
chains, for example:

`node81 -> node98 -> node76 -> node54 -> node198 -> Controller`

Required cases include cold restart, long-offline rejoin, node IP change,
Controller IP/domain change, stale DNS, partial partition, merge, peer
loss, Guest loss, Controller loss and simultaneous recovery.

---

## 6. Cloudflare Guest Discovery — shared metadata bridge

### 6.1 Deployment model

At least one approved Guest Worker is part of the intended baseline
production topology. VPS-1 is the initial designated provisioner and uses
the operator-provided Cloudflare API token locally to deploy/configure the
Worker and its persistent storage.

The Worker itself runs on Cloudflare, not on VPS-1. Once deployed, it is
independent of VPS-1 uptime. VPS-1 being the provisioner does not make the
Worker exclusive to VPS-1.

Additional Guest Workers may be added for resilience after operator
approval. The system must remain functional if Cloudflare or every Guest
Worker is unavailable.

### 6.2 Credential boundary

The Cloudflare API token:

- is held only by the local provisioning process on the authorized
  provisioning host (initially VPS-1);
- is scoped to the minimum Cloudflare Worker/KV deployment permissions;
- is never embedded in Worker runtime variables or Worker code;
- is never sent to Controller, another VPS, peer gossip or node state;
- is never committed, printed, placed in reports or exposed in logs;
- is stored/read locally with restrictive permissions and can be rotated
  or revoked independently.

The Worker needs only its public configuration, Controller public trust
key and storage binding. It must never receive the Controller private key,
node private keys, operator bearer, Cloudflare deployment token or host
root credential.

### 6.3 Required Guest behavior

The shared Guest Worker must provide bounded interfaces equivalent to:

- health/liveness and honest storage status;
- retrieval of the latest verified Controller discovery record;
- publication/republication of Controller-signed discovery records;
- publication of member-signed node announcements;
- retrieval of bounded current node announcements/peer hints;
- retrieval of the approved Guest locator list through signed discovery.

Exact route names and wire schemas are implementation details, but the
capabilities and security boundaries are mandatory.

The Worker must verify Controller-signed records against its pinned
Controller public key. For node announcements it must verify the node
signature against a public key contained in a valid Controller-signed
membership snapshot. It must validate NetworkID, sequence, freshness,
expiry, size and rate limits before caching. Nodes must repeat the
cryptographic and policy checks when consuming the records.

Guest must preserve last-known-good valid data, report stale/cold/empty
state honestly, bound request/write rates and degrade safely when storage
or origin is unavailable.

### 6.4 Guest is not a second Controller

Guest cannot:

- admit or enroll a new member;
- create, sign or change membership;
- revoke a member;
- promote itself or another node;
- create or sign policy;
- change Controller identity or trust anchor;
- issue maintenance or arbitrary commands;
- act as a general reverse proxy;
- relay native Ookla measurement payload.

During Controller outage, Guest may accept fresh self-announcements from
already-authorized members under the last valid membership snapshot and
serve them to other members. It cannot authorize a new identity. New
enrollment waits for Controller recovery.

### 6.5 Cloudflare storage and scale

Workers KV may be used for bounded persistent last-known-good records, but
the architecture must not assume globally strong transactional ordering.
Node-side signature, sequence, freshness and revocation checks remain the
correctness boundary.

Measure actual Cloudflare quotas, propagation delays, storage limits and
cost before scale claims. Do not silently introduce Durable Objects, R2,
Queues, D1, paid Workers plans or another mandatory service. Any paid or
new external dependency requires an explicit operator decision.

---

## 7. Measurement data plane — final product target

### 7.1 Client-visible contract

The primary acceptance case is:

- unmodified official Ookla client;
- one official-client invocation/session;
- registered endpoint hostname:
  `speedtest.lumajangnetworks.my.id`;
- current registered directory entry: Ookla Server ID `75239`;
- client is directed to VPS-1's existing official endpoint;
- VPS-1, VPS-0 and other eligible members may serve independent flows
  belonging to that same session;
- client is not configured with other node IPs or alternate server IDs.

The official hostname, TLS hostname validation, native protocol behavior
and registered endpoint must remain legitimate. Do not alter DNS, public
registration, certificate configuration or production service without
operator authorization and a rollback plan.

### 7.2 Direct-serving requirement

The target flow is:

1. Official client selects the registered VPS-1 server.
2. Client resolves/connects to one logical endpoint.
3. Network routing/steering assigns each eligible independent measurement
   flow to a physical native Swarm Node.
4. The selected node terminates that flow and serves/receives its actual
   payload directly.
5. Download response bytes egress from the node that served them.
6. Upload bytes arrive at and are consumed by the node assigned to that
   flow.
7. Every node records its own actual payload bytes and interface counters.
8. The official client computes the result using its own unmodified
   measurement logic.

VPS-1 serves its assigned share and remains the registered endpoint. VPS-0
and other nodes serve their assigned shares directly. VPS-1 must not
receive every upload byte and forward it to VPS-0. VPS-0 must not receive
every remote download byte and forward it to the client. The same rule
applies to any future node.

### 7.3 No mandatory payload transit through a Swarm VPS

A design is not final if:

- every client TCP connection first terminates on VPS-1 and remote payload
  is proxied from VPS-1 to other VPS nodes;
- every remote backend response returns through VPS-0;
- a node acts as a tunnel, relay or application proxy for all remote
  measurement payload;
- a node's NIC must carry the sum of other nodes' measurement payload;
- the architecture merely shifts the single-node bottleneck from VPS-0 to
  VPS-1 or another node.

A provider/network routing fabric may steer packets, but the participating
Swarm VPS nodes must not become mandatory payload transit for one another.
The routing fabric's own capacity and failure modes must be measured and
reported separately.

### 7.4 One session, independent flows and session coherence

Existing research indicates that the official CLI can open multiple
independent measurement connections within one pinned endpoint, and
connection-level distribution can complete successfully. This behavior
must continue to be validated against the exact official client version
used for acceptance.

Every flow must remain consistently assigned to one node for its lifetime.
Do not rehash an established TCP flow mid-session. Health or capacity
changes affect new flow assignments; existing flows should complete or
fail in a controlled, measurable way.

The following protocol aspects are mandatory validation gates:

- per-connection handshake and HELLO behavior;
- TLS and plaintext fallback behavior for each connection;
- registered hostname and certificate validity on every serving node;
- protocol-level `SERVERID` UUID semantics across backends;
- session UUID handling;
- TCP `INITPLOSS/PLOSS` behavior;
- UDP `LOSS` datagram routing;
- control/loss channel affinity;
- source-address preservation and symmetric return path;
- client-reported bytes versus independently measured per-node bytes.

The loss channel must remain coherent. A separate TCP/UDP loss flow must
not be accidentally split across nodes in a way that corrupts the official
client's loss result. It is permissible to keep small control/loss traffic
on a coherent anchor path or exchange only the minimal session metadata
needed for coherence, provided that no large measurement payload is
relayed through that anchor. The exact mechanism is an open engineering
gate and must be proven with the official client.

A missing loss result (`loss=None`) is not silently equivalent to zero
loss or a successful loss-coherence proof. Explain it against the baseline
and prove the protocol behavior.

### 7.5 Candidate routing mechanisms

No candidate is approved as the final physical implementation until it
passes the acceptance protocol.

| Candidate | Expected behavior | Status/limit |
|---|---|---|
| **C-1 Anycast VIP + ECMP** | Same logical VIP announced/routed to multiple native nodes; independent flows hash to serving nodes; direct DL/UL return | Preferred candidate if provider/BGP/network feasibility, stable flow hashing and loss coherence are proven |
| **C-2 Provider L4 VIP with client-IP preservation / DSR** | Provider network distributes flows to native backends; backends serve directly | Candidate only if it avoids a Swarm VPS transit bottleneck, preserves source/return behavior and meets loss/session requirements; cost requires operator approval |
| **C-3 LVS-DR / IPIP / eBPF steering** | Kernel/network steering with direct server return | A director on a Swarm VPS that receives all UL payload is only half-duplex/intermediate, never final; cross-provider routing and source filtering must be proven |
| **C-4 Control/loss affinity complement** | Keeps small control/loss channel coherent while measurement flows are directly distributed | A required design consideration, not a standalone payload-distribution solution |
| **V8 application relay** | One ingress proxies remote measurement connections | Proven intermediate/fallback only; violates final no-transit requirement |
| **DNS round-robin across separate endpoints** | Different DNS answers for the same client session | Rejected for the single-session target; client pins one endpoint and this is not a valid pooling mechanism |
| **Multiple independent client runs** | Different users/sessions land on different nodes | Useful fleet capacity, but does not satisfy one-session multi-node distribution |

Anycast/ECMP is a candidate, not a promise. It may require provider-independent routing, a shared VIP or a provider product. A new paid dependency must be presented to the operator before adoption.

### 7.6 Capacity-aware flow steering

Steering must use current, direction-specific node capacity and health.
At minimum consider:

- measured DL capacity;
- measured UL capacity;
- current CPU/resource pressure;
- NIC utilization and available headroom;
- active connections/sessions;
- RTT and reachability;
- node health and drain state;
- endpoint and protocol readiness.

DL and UL weights must be independently grounded in measurements. Do not
use only DL capacity as a proxy for UL. Do not treat self-reported capacity
as independently verified throughput. Prefer conservative bounded weights
and fail-safe local service when no eligible peer is healthy.

A draining node receives no new measurement flows but may finish existing
flows. An offline, revoked, stale or unhealthy node is excluded from new
assignments. No traffic should be assigned to a node solely because it
appears in a stale Guest cache.

### 7.7 Transitional implementation

V8 ingress-relay may be retained as a controlled intermediate/fallback
while a direct-serving replacement is developed and validated. It must
always be labelled INTERMEDIATE and must never be reported as satisfying
the final no-transit target.

Do not remove a working fallback before the direct-serving candidate passes
the full physical acceptance protocol and rollback has been tested.

---

## 8. Installation, configuration and migration

### 8.1 Installation simplicity is a product requirement

The normal production path for VPS-2 and all future nodes is one simple, repeatable, one-invocation install: one documented verified command; full ToS and dedicated-host declaration displayed before changes; explicit owner acceptance during that same invocation; dedicated-host/network preflight; minimal interactive metadata/configuration generated automatically; signed binary and Controller trust verification; automatic enrollment into the single NetworkID; installation of the Controller-authorized privileged executor; automatic peer/Guest locator learning; clear success/failure status, transactional rollback and idempotent rerun. VPS-0 and VPS-1 are the only existing hosts and already have operator-approved ToS acceptance; their migration preserves identity and does not prompt again.

Declining ToS means no installation. Successful standalone, unenrolled or pending-unenrolled production installs are forbidden. The old config-first/two-invocation workflow and separate `--admin-authorized` flag are legacy and must be removed from production installers.

### 8.2 VPS-0 installation

VPS-0 is always the Master Controller plus a native measurement node. A production Controller-only install is forbidden. It retains its persistent Controller signer and NetworkID, exposes the control/discovery API, runs native Ookla service and Swarm Agent, represents its node identity exactly once, publishes signed membership/policy/locator state, hosts the Controller admin authority and secure task dispatcher, contributes real DL/UL capacity when eligible, and never relays other nodes' payload.

Legacy `NodeActive=0/absent` controller-only production configurations must fail validation and be migrated to controller+node.

### 8.3 VPS-1 onboarding and protection

VPS-1 is not a disposable lab host. It is the existing registered official
Ookla F-Node and the primary real acceptance endpoint.

Onboarding must preserve:

- official hostname and registered Server ID 75239;
- working Ookla service and legitimate measurement behavior;
- current production DNS and certificate behavior until an approved cutover;
- UAEG and other protected management services;
- current rollback capability.

The target is to run the native Swarm Agent and compatible native
measurement service on VPS-1 so it becomes a true member. The exact
migration/integration path must be proven against the current live service.
Do not leave VPS-1 as a permanent static external backend. Do not replace
or disrupt its production daemon before a backup, compatibility proof,
operator authorization and tested rollback exist.

### 8.4 VPS-2 and future nodes

VPS-2 and every future project installation use the same one-invocation node installer. Acceptance, install and membership are one flow. Every valid installation joins the single NetworkID automatically and receives full Controller-authorized root administration. VPS-0 and VPS-1 already have operator-approved acceptance and must not be prompted again. STC/F/H/E classification does not change membership or authority. Measurement eligibility is assessed separately from membership.

### 8.5 Ports and network changes

Port 8080 TCP/UDP is the mandatory Swarm/native service port in the
current product model. Official Ookla hosting requirements and any
additional ports required by the actual registered service are separate
and must be checked against the host's current properties and Ookla policy.

Do not silently open new inbound ports, alter firewall rules, change DNS,
install kernel steering, add BGP, add a VIP, modify routes or buy a provider
feature. Such changes require an explicit deployment plan, rollback and
operator authorization.

---

## 9. Security, keys and trust

### 9.1 Cryptographic separation

- Controller signer private key: only on the authorized Controller host
  and protected backup/signing process.
- Controller public trust key: pinned by nodes and Guest.
- Node private key: unique and durable on that node; never shared.
- Node public key: distributed in Controller-signed membership.
- Release signing key: separate from Controller membership signer; private
  release key remains operator-controlled.
- Cloudflare API token: local provisioning credential only.
- Operator bearer/UAEG credential: never included in node announcements,
  Guest records or public reports.

### 9.2 Fail closed

Reject untrusted, unsigned, foreign-network, malformed, replayed, expired,
revoked, stale-beyond-policy or unsafe records. Peer/Guest ingress must
never apply a snapshot without a valid pinned trust anchor. A failed trust
check must not silently fall back to unverified membership or backend
selection.

### 9.3 Data minimization

Guest and ordinary gossip carry only the minimum metadata needed for
discovery, reachability and cooperative measurement. Exact physical
addresses, credentials, private keys, operator secrets, private inventory,
raw client payload and sensitive logs remain private.

### 9.4 Updates and maintenance

Updates are signed, digest-verified, version-bound and rollback-capable. Nodes verify the release independently. The Master Controller may administer every project VPS, including VPS-0 itself, with full root-level authority under the secure privileged task channel: OS/package updates, dependencies, project/OoklaServer updates, configuration, systemd, project-required firewall/network changes, diagnostics, repair, reboot and rollback.

Administrative tasks must be authenticated/encrypted, Controller-signed, target-bound, expiry-bounded, replay-protected and durably audited. A root-owned local executor runs separately from the least-privilege network-facing daemon. No shared root password or unauthenticated public shell is allowed. The authority is full root-level capability on every project VPS, including VPS-0 self-administration, not the former closed typed action set.

Ordinary nodes, peers and Guest Workers cannot originate or execute Controller administration. Local leave/revocation disables the executor immediately; Controller revocation blocks new tasks and expires queued work.

## 10. Observability and truthful accounting

The system must expose enough evidence to distinguish node work from
forwarded traffic.

For each physical node, record:

- NodeID and current membership/health state;
- endpoint and software version;
- active connections and assigned measurement flows;
- DL payload bytes actually served;
- UL payload bytes actually received/consumed;
- per-node native byte counters;
- NIC RX/TX bytes and packets;
- CPU, memory and relevant resource pressure;
- measured DL/UL capacity and measurement timestamp;
- RTT/reachability and probe results;
- drain/offline transitions;
- session correlation identifier that does not expose client secrets;
- routing/steering assignment and failure reason.

Keep separate counters for:

1. bytes served/received as the node's own measurement work;
2. control/loss/discovery traffic;
3. any forwarded/transit traffic;
4. protocol and network overhead.

A node's distributor log alone is not independent proof. Cross-check native
counters and interface counters on every participating physical host.

The sum of per-node actual measurement payload must reconcile with the
official client's reported payload within documented protocol/accounting
overhead. No byte may be counted twice to inflate the result.

---

## 11. Failure behavior

| Failure | Required behavior |
|---|---|
| VPS-0 Controller offline | Existing nodes continue native service, P2P and Guest exchange; no new authoritative membership/policy/revocation |
| Guest Worker offline | Direct Controller and P2P continue; native measurement unaffected |
| VPS-1 offline | Other members remain known and eligible if healthy; registered endpoint's availability is handled honestly; no false claim that its official host is online |
| Any helper node offline | Stop assigning new flows to it; existing flow behavior is measured; remaining nodes continue |
| Node IP changes | Owner-signed endpoint update, direct verification, propagation through P2P/Guest and Controller reconciliation |
| Controller locator changes | Signed monotonic locator revision; preserve NetworkID, signer and node IDs |
| Guest locator changes | Controller-approved signed list propagates without editing every node's .env |
| Stale/forged announcement | Reject or mark stale; never let it override newer valid state |
| Partial partition | Continue only within trusted lease and known healthy peers; converge when a trusted path returns |
| Total loss of trusted paths | Safe degraded operation; wait for recovery; no magical convergence or self-promotion |
| Steering/routing failure | Remove/rollback steering and restore the byte-correct single-node native path |
| Release/update failure | Keep last-known-good binary/state and perform tested rollback |

---

## 12. Mandatory end-to-end acceptance

### 12.1 Gate A — baseline official VPS-1

Before distribution:

- use the unmodified official Ookla client;
- select/verify Server ID 75239 and the registered VPS-1 hostname;
- capture a single-node baseline;
- record DL, UL, ping, loss, client version, CPU and NIC;
- use the authorized non-publishing procedure for isolated experiments;
- confirm VPS-1 remains operational and its registered identity is unchanged.

### 12.2 Gate B — all-node membership

- VPS-0 appears once as Controller + native node.
- VPS-1 appears as a normal signed native Swarm member, not a static backend.
- VPS-2 and every subsequent installation automatically enroll during the same one-invocation install flow after explicit ToS acceptance and dedicated-host validation.
- NodeID survives restart/reboot.
- no manual peer registry injection is needed.
- all nodes learn Controller and Guest locators.
- all nodes exchange signed node announcements through P2P and Guest.
- revocation, stale records and forged records fail closed.

### 12.3 Gate C — Guest bridge and Controller outage

- VPS-1 provisions the initial Guest Worker with local scoped credentials.
- Worker is healthy and uses persistent bounded storage.
- Controller-signed discovery is verified.
- multiple already-enrolled nodes publish node-signed announcements.
- a different node retrieves and verifies them.
- nodes can discover peer endpoints through Guest when direct peer knowledge
  is absent.
- Controller outage does not stop native services or existing-member
  information exchange.
- Guest cannot enroll a new node or issue policy.
- Guest outage does not stop direct P2P or native service.
- cold Worker isolate, stale data, replay, invalid signature, expired
  record, quota and storage failure are handled honestly.

### 12.4 Gate D — one official session, multiple physical nodes

The required primary test is **official client → VPS-1 registered endpoint,
with VPS-0 and at least one other eligible physical node helping**.

All are mandatory:

1. Official unmodified client; one genuine session and one selected logical
   endpoint.
2. Same registered VPS-1 hostname and Server ID 75239.
3. At least two physical nodes contribute actual DL payload bytes.
4. At least two physical nodes contribute actual UL payload bytes.
5. Each node's own native counters independently prove its contribution.
6. Each node's NIC counters prove it is not forwarding the other nodes'
   measurement payload.
7. No participating node is the mandatory transit for all remote payload.
8. Official client completes successfully (EXIT=0).
9. Client-reported payload reconciles with the sum of per-node actual
   payload bytes; no inflation or duplication.
10. Packet-loss/control-channel behavior is coherent and valid against the
    single-node baseline.
11. TLS, protocol handshake and server identity behavior remain legitimate.
12. CPU, NIC, capacity, RTT and steering decisions are recorded per node.
13. Rollback restores the original single-node path and passes its baseline.

A run through VPS-0 as the ingress relay with VPS-1 as a remote backend
does not satisfy this gate. A two-node namespace lab does not satisfy this
gate. Multi-user distribution does not satisfy this gate.

### 12.5 Gate E — physical scale and fault tolerance

- repeat the direct-serving test with at least three physical nodes;
- add and remove nodes without manual full-registry editing;
- drain a node and verify no new flow assignment;
- take a node offline and verify steering withdrawal;
- restart/reboot nodes and verify stable identity;
- test Controller outage and recovery;
- test Guest outage and recovery;
- test node/controller IP and locator changes;
- test sparse P2P propagation and long-offline rejoin;
- test load/capacity reweighting without breaking established flows;
- conduct the required real-host soak and rollback exercises.

### 12.6 Production verdict

- **BETA_READY:** implementation and lab/security/compatibility gates are
  complete; signed installer/release and accurate documentation are ready.
  This is not yet proof of a deployed multi-VPS beta.
- **BETA_DEPLOYED:** operator has installed the approved release on VPS-2
  and all required nodes are enrolled; actual official-client cooperative
  serving and outage/recovery tests are underway.
- **PRODUCTION_FINAL:** the same implementation passes the physical
  multi-node DL/UL acceptance, loss/identity checks, scale, rollback and
  required real-world stability gates. No mandatory target is redefined
  as optional to obtain a green result.

Official Ookla hosting acceptance remains a separate external process.
Never claim formal Ookla certification or zero possible defects.

---

## 13. Known repository state at Constitution creation

This section records a point-in-time audit, not a permanent claim. It must
be revalidated against the latest main SHA and physical infrastructure
before execution.

Audit snapshot: repository `main` at
`8b93c7303f0d6d114da353d1e99a78605f59f45c`, checked 2026-12-08.
The latest detailed implementation evidence in the repository is dated
2026-12-07.

| Area | Last documented/source-observed state | Gap against this Constitution |
|---|---|---|
| VPS-0 | Controller and V8 ingress/distribution work documented live | Must remain a native payload contributor; final data plane must not make it a relay bottleneck |
| VPS-1 | Official F-Node ID 75239; read-only qualification recorded | No proof in current Swarm records that VPS-1 is enrolled as a native member; must onboard safely |
| VPS-2 | Not deployed in the last recorded V10b report | Must deploy from a new verified release and auto-enroll |
| Other nodes | Native Agent, identity, enrollment, heartbeat, signed snapshots and P2P source exist | Universal mandatory membership and no standalone/static-backend exception need enforcement |
| Guest Worker | Existing Worker verifies Controller discovery, uses KV and has `/discovery`, `/publish`, `/healthz` | Does not yet implement the required node-signed announcement store-forward bridge |
| Guest provisioning | Existing `installer/guest-provision.sh` is optional/manual and can be run from a node | Must become the VPS-1-led initial production provisioning workflow |
| P2P | Bounded gossip of Controller-signed snapshots exists | Node-owned signed announcement exchange and Guest-assisted peer state are still required |
| Data plane | V8 application relay exists and has official-client evidence as INTERMEDIATE | Must be replaced/superseded by direct-serving routing that passes the no-transit physical gate |
| C-1 | Two-node namespace ECMP lab recorded PASS_LAB in V10b evidence | Not a real multi-VPS anycast pilot; not ≥3 physical nodes |
| Loss channel | Research identifies TCP/UDP loss-channel affinity as a hard issue | Physical multi-node loss coherence remains a blocking acceptance gate |
| Server identity | Native daemon creates a per-process protocol UUID | Multi-backend official-client identity semantics must be tested before final direct serving |
| Installation | Configuration-first installers, signed release and durable consent exist | Must guarantee the intended all-node membership path and simple operation |
| CI/evidence | Go, installer, scale and V9 lab workflows are documented | Every future change still requires exact-SHA green CI and evidence updates |

Important source observations to preserve during implementation:

- `internal/swarm/agent.go` has automatic enrollment, durable identity,
  heartbeat, signed snapshot handling, locator recovery and Guest locator
  consumption.
- `internal/swarm/gossip.go` exchanges Controller-signed snapshots.
- `guest/src/worker.ts` currently implements Controller discovery caching
  and signed Controller-record publication, not the full node-announcement
  bridge.
- `installer/guest-provision.sh` currently documents optional/manual
  provisioning.
- `cmd/speedtestserver/main.go` still permits a legacy controller-only mode when `NodeActive` is absent/zero. This is a source-code mismatch to remove in P0; production VPS-0 configuration and installer must force controller+node, and the P0 tests must reject absent/zero.
- `internal/native/server.go` generates a per-process protocol UUID.
- `internal/native/distributor.go` implements the V8 application-level
  relay path. Its remote payload traverses the ingress and therefore cannot
  be called the final no-transit architecture.
- `cmd/speedtestserver/distribution.go` can derive backends from verified
  membership, but membership-derived backend selection alone does not
  remove the relay bottleneck.

The repository's previous descriptions of VPS-1 as an external reference,
read-only backend or non-member are superseded as target architecture.
Keep their old dated reports intact as history; correct current docs and
implementation in separate operator-authorized work.

---

## 14. Open engineering gates — not permission to change the target

The following are implementation questions. They do not reopen the
approved product goal:

1. **Physical steering:** prove C-1 Anycast/ECMP or another routing-fabric
   mechanism on the actual providers. Verify BGP/VIP feasibility, source
   preservation, stable per-flow routing, symmetric return path, costs and
   rollback.
2. **Loss-channel coherence:** determine how TCP/UDP loss/control flows
   remain coherent while measurement flows terminate on multiple nodes.
3. **Protocol identity:** establish the official client's requirements for
   per-connection `SERVERID` UUID, session UUID and backend handshake
   behavior.
4. **VPS-1 integration:** prove the safest path to install the native
   Swarm-enabled service/Agent without disrupting its registered production
   Ookla service or UAEG.
5. **Guest bridge implementation:** define bounded node-announcement wire
   records, verification, sequence, expiry, storage and API behavior.
6. **Capacity steering:** choose measured per-direction weights, load
   limits, drain behavior and health thresholds.
7. **Provider/Cloudflare constraints:** verify current capabilities and
   costs. No paid dependency is adopted without operator approval.
8. **Physical scale:** test at least three actual VPS nodes, not only
   namespaces or simulated identities.

If a candidate cannot meet the constraints, report the exact technical
blocker and alternatives to the operator. Do not redefine the goal to fit
the candidate.

---

## 15. Prohibited shortcuts and false completion claims

The following do not satisfy the final architecture:

- VPS-1 left as an external/static backend instead of a Swarm member;
- VPS-0 remaining the sole payload ingress/egress for all remote bytes;
- moving the relay bottleneck from VPS-0 to VPS-1 or another node;
- Cloudflare Worker acting as a payload proxy;
- Guest acting as a second Controller or accepting new membership;
- manually editing every node's peer list or Guest URLs;
- permanently configuring a static backend list instead of verified
  membership and eligibility;
- DNS round-robin or multiple server IDs presented as one measurement;
- modified/custom clients or altered client measurement behavior;
- synthetic, duplicated or inflated bytes/results;
- treating a namespace lab as physical VPS proof;
- treating a V8 relay result as the V9/final no-transit result;
- treating a missing loss result as zero loss;
- blindly cloning protocol server UUIDs;
- silently introducing paid routing/Cloudflare services;
- changing ToS, trust anchor, NodeID, NetworkID or production DNS without
  the appropriate operator authorization;
- marking a requirement optional because it is difficult;
- editing this Constitution without explicit operator permission.

---

## 16. Mandatory agent execution protocol

Every future implementation, review, audit or release agent must:

1. Read this entire Architecture Constitution first.
2. Read the current `CONTRACT.md`, `README.md`, `docs/context/START_HERE.md`,
   `docs/context/CURRENT_STATE.md`, canonical role/discovery documents,
   runbook and requirement traceability.
3. Identify the exact current main SHA and inspect the latest source,
   reports, PRs and CI. Do not rely on an old prompt's status.
4. Write a short requirement-to-file/test/evidence plan before coding.
5. Separate target requirements from existing implementation and evidence.
6. Stop and ask the operator if a task conflicts with this Constitution or
   requires a new paid dependency, production routing change, credential
   change, ToS change or identity/trust change.
7. Preserve protected VPS-1 production and UAEG services. No live change
   without explicit authorization, backup and rollback.
8. Keep installation simple and do not add unnecessary frameworks,
   services or configuration.
9. Run focused tests, full tests, race/security/installer/lab checks as
   relevant; push only the intended scope.
10. Verify CI GREEN on the exact pushed commit SHA before claiming
    completion. Never hide, skip, weaken or ignore a failing required job.
11. Record exact commit SHA, workflow run, environment, official client
    version, results, per-node counters and evidence path.
12. Update downstream documentation only after the implementation and
    evidence are real. Keep every downstream document consistent with
    this locked Constitution.
13. Never edit this file. Report a proposed amendment separately and wait
    for explicit operator authorization.

### Required first response from a new agent

Before changing files, the agent must state:

- that it read this entire Constitution;
- its one-paragraph understanding of the VPS-0/VPS-1/VPS-2 topology;
- the distinction between Controller authority, P2P, Guest bridge and
  measurement data plane;
- the exact official-client/VPS-1 direct-serving acceptance target;
- current implementation gaps and evidence status;
- the exact files it proposes to change;
- any conflict, risk, paid dependency or operator-only action.

If the agent cannot satisfy this read-and-understand gate, it must not
execute repository changes.

---

## 17. Canonical architecture summary

**One NetworkID. One Master Controller on VPS-0. Every project VPS/server
is a native Swarm Node. VPS-1 remains the registered official Ookla F-Node
(Server ID 75239), is a native Swarm Node and initially provisions the
shared Cloudflare Guest Discovery bridge. VPS-2 and every later installation
automatically enroll after owner consent and trust verification. All nodes
exchange verified membership, endpoint, health, capacity and discovery
information through bounded P2P and the shared Guest bridge. Controller
alone controls membership, revocation and policy. The unmodified official
client continues to use the one registered VPS-1 logical endpoint while
the actual DL and UL payload of that same session is served directly by
multiple physical native nodes. No participating VPS node is the mandatory
transit relay or bottleneck for the other nodes' measurement payload.
Guest carries metadata only. The final result must be proven on physical
VPS infrastructure with independent per-node payload and NIC counters,
valid official-client semantics, coherent loss measurement and a tested
rollback.**

**Version 1.1 approved 2026-12-10. End of locked Architecture Constitution.**
