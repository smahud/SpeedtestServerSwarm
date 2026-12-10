# MASTER PROMPT V12 — comprehensive P0 implementation on VPS-0 and VPS-1

**Status:** CURRENT EXECUTION MANDATE — supersedes V11  
**Effective date:** 2026-12-10 (WIB)  
**Repository:** `smahud/SpeedtestServerSwarm`  
**Binding ToS:** `tos-2026-12-10`  
**Binding architecture:** Architecture Constitution v1.2 — LOCKED / READ-ONLY  
**Existing-host acceptance:** VPS-0 and VPS-1 explicitly approved by the operator on 2026-12-10  
**Primary implementation scope:** source, tests, secure install/migration, VPS-0 and VPS-1  
**VPS-2:** not deployed; do not deploy unless separately instructed  
**Credentials:** supplied separately by the operator in the execution session; never put them in this repository

> **MANDATORY START:** Read `docs/context/START_HERE.md` and every document in its mandatory reading order. Then read this entire V12 prompt. Do not rely on chat memory, this prompt alone, old agent summaries or historical execution reports. This prompt is an execution plan, not a new architecture or a permission to change the locked Constitution.

---

## 0. Mission and definition of success

Implement the operator-approved P0 baseline comprehensively and end to end. The work is not a policy redesign. Do not ask the operator to reconfirm decisions already recorded in the current canonical documents.

The intended outcome is a working, secure, production-grade single-fleet Swarm on the existing VPS-0 and VPS-1, with:

1. VPS-0 operating as the sole Master Controller **and** a native measurement node, represented exactly once in membership.
2. VPS-1 retaining its existing official Ookla F-Node identity/service (currently documented as Server ID `75239`) while becoming a native Swarm Node.
3. Both existing hosts carrying the operator-approved `tos-2026-12-10` acceptance against their existing durable NodeIDs, with no second ToS prompt and no identity regeneration.
4. Every future project installation automatically becoming a member of the one NetworkID; future installers require full ToS acceptance in that same invocation.
5. Full root-level Controller administration over every project VPS, including VPS-0 itself, through a secure, authenticated, encrypted, signed and audited privileged-execution channel.
6. A simple one-invocation installer, transactional rollback, reliable membership, Controller-managed OS/project updates, self-healing, revocation and recovery.
7. The official Ookla client remaining unmodified and the independent V9 goal remaining mandatory: actual DL **and** UL measurement payload directly served by multiple physical nodes in the same client session, without a single-node payload-transit bottleneck.
8. All requirements mapped to tests and evidence; every required GitHub check green on the exact final SHA; VPS-0/VPS-1 acceptance proven separately from lab results.

A dashboard, membership registry, remote command prototype, V8 relay, green unit tests or a signed release alone is **not** completion.

## 1. Mandatory reading order — no omissions

Read each complete file, not only its heading or excerpts:

1. `docs/architecture/ARCHITECTURE_CONSTITUTION.md` — entire locked v1.2 Constitution. **Do not edit it.**
2. `docs/context/OPERATOR_DECISION_BASELINE_2026-12-10.md` — binding operator decisions.
3. `CONTRACT.md` — entire current product and implementation contract.
4. `TERMS_OF_SERVICE.md` — entire `tos-2026-12-10`.
5. `README.md`.
6. `docs/architecture/roles-and-authority.md`.
7. `SECURITY.md`.
8. `docs/operations/runbook.md`.
9. `docs/operations/migration.md`.
10. `docs/context/START_HERE.md`.
11. `docs/context/CURRENT_STATE.md`.
12. `report/REQUIREMENT_TRACEABILITY.md`.
13. `report/2026-12-10-p0-source-gap-inventory.md`.
14. `report/2026-12-10-p0-policy-reconciliation.md`.
15. `report/2026-12-10-p0-final-documentation-reconciliation.md`.
16. `docs/architecture/controller-discovery.md`.
17. `docs/architecture/distributed-data-plane-research.md`.
18. `docs/architecture/single-session-distribution.md`.
19. `docs/architecture/protocol-parity.md`.
20. `docs/architecture/feasibility.md`.
21. `docs/validation/swarm-baseline.md`.
22. This V12 prompt.

Also inspect the current source, tests, CI workflows, release process, systemd units, installer templates and all VPS-specific operational evidence relevant to the exact HEAD. Historical prompts/reports may be consulted to understand old behavior, but they are not current instructions.

If any current document contradicts the locked Constitution or the explicit operator decision baseline, stop that conflicting work and report the exact file/section. Do not silently resolve a policy conflict by editing the Constitution, ToS or operator decision baseline.

## 2. Binding product and authority decisions — immutable

### 2.1 One NetworkID, one fleet

- Exactly one canonical project NetworkID and one cooperative fleet exist.
- Every project VPS/server installation is a native member. Installation and membership are inseparable.
- There is no installed non-member, standalone, optional-enrollment, multi-tenant, federation or independent-NetworkID mode.
- NetworkID and NodeID are cryptographic identity and task-target checks. They are **not** an opt-in, membership exception or Controller-authority scope carve-out.
- Every project VPS is within the Controller's delegated host-administration scope. Never repeat the false rule that Controller authority does not apply to an un-enrolled host or another NetworkID; the project does not define such an installed host or second NetworkID.

### 2.2 Existing-host acceptance and future ToS acceptance

- VPS-0 and VPS-1 are the only pre-existing project development hosts.
- The operator explicitly approved and accepted all terms of `tos-2026-12-10` for both hosts on 2026-12-10. This is the source of approval. The old `tos-2026-11-29` record alone is not.
- Preserve each existing durable NodeID and the canonical NetworkID. Persist the approved current-version consent for VPS-0 and VPS-1 without prompting again.
- Do not fabricate an acceptance timestamp. Preserve the approval's effective date/source (decision `SSC-DEC-2026-12-10`) separately from the actual time the migration record is written. If the existing schema cannot represent that provenance honestly, extend it.
- VPS-2 and every future project install must display the complete current ToS and dedicated-host commitment before project mutation and receive explicit acceptance in that same installer invocation.
- A future install decline/cancel/EOF leaves no project files, service, Agent, executor, unit, membership or partial success.
- No other pre-existing project VPS or user exists at this baseline. Do not invent additional existing-host consent exceptions.

### 2.3 Dedicated host / no mixed workload

Every project VPS is dedicated to OoklaServer and SpeedtestServerSwarm. Unrelated applications, tenants/customers, public services, benchmark jobs and competing workloads are prohibited. Only the OS and infrastructure strictly needed to administer, secure, monitor, back up and recover the host may coexist.

The preflight must inspect and classify active systemd services, processes, listening sockets, containers, scheduled jobs and installed application workloads. Do not equate every OS/management agent with a prohibited workload. UAEG and necessary host-management/security/monitoring/backup/recovery components are management infrastructure. If an unrelated application workload is found, fail the install/preflight and report it. Do not kill, uninstall or disable an existing service automatically without explicit operator approval.

### 2.4 Full Controller root authority

The Master Controller has full root-level host-administration authority over **every** project VPS:
- VPS-0 itself, including Controller self-administration and self-update;
- VPS-1;
- VPS-2 when later deployed;
- every future project VPS/server.

Authority includes OS/package updates and upgrades, dependency installation/repair, OoklaServer and project installation/update/configuration, systemd, project-required firewall/network changes, diagnostics, logs, repair, recovery, reboot, rollback and arbitrary root-level commands/scripts. These are examples, not a closed allowlist.

- Do not retain `--admin-authorized` as a second permission or consent.
- Do not require per-command owner approval.
- Do not restrict the final authority to the old typed operation enum.
- Convenience typed operations may remain as wrappers, but they cannot be the authority ceiling.
- Only the Master Controller may originate privileged tasks. Peers, ordinary nodes and Cloudflare Guest Workers cannot issue, authorize, delegate or execute host-root tasks.
- Guest Workers remain shared discovery-metadata infrastructure only. They are not nodes, controllers, measurement servers, host administrators or payload relays.
- This host-root delegation does not grant Cloudflare account access or release-signing key access.

### 2.5 V9 measurement objective — unchanged

The official Ookla client remains authentic and unmodified. The target is one official-client session pinned to one registered logical endpoint, with real DL and UL payload served directly by at least two physical Swarm nodes in that same session. No participating Swarm VPS may become the mandatory transit relay/bottleneck for all remote measurement payload.

V8 connection-level ingress relay is INTERMEDIATE only. Do not present it as V9 completion. Do not modify the client, synthesize traffic, duplicate byte accounting, fabricate throughput, manipulate results or use multiple independent client runs as if they were one session.

The loss-measurement channel must remain coherent. Research candidates such as anycast/ECMP or provider L4 must be tested against the exact official client and real node counters. Do not adopt a new paid provider, ASN, BGP service or external dependency without an explicit operator decision. If no valid no-transit design is achievable under the existing constraints, document the blocker and options; do not silently downgrade to V8.

## 3. Repository and PR preflight before coding

1. Inspect PR #14, its exact head SHA, merge state and every required CI check. At V12 authoring time, PR #14 was open and the then-current head `84230bfc050e948345d4faa1f9174902e6145681` had completed `build-test`, `scale-lab` and `v9-lab` checks successfully. This is historical evidence for that SHA only; recheck the actual current head.
2. Do not merge PR #14 unless the operator explicitly authorizes the merge. If it is already merged, base the implementation branch on the updated `main`. If it remains open and healthy, create a separate implementation branch from the exact approved documentation PR head and keep the PR relationship clear. Do not implement against stale `main` while ignoring the approved docs branch.
3. If PR #14 is closed unmerged, has red required checks, or its latest docs differ from the approved baseline, stop and report the exact state before implementation.
4. Record repository, branch, base SHA, clean/dirty status, Go/toolchain versions and current release version. Never overwrite operator or other-agent uncommitted changes.
5. Re-audit the actual current source HEAD. The source-gap inventory is a dated baseline, not a substitute for inspecting current code. Update all line references and findings.
6. Run baseline tests before changes. Record failures that existed before the implementation; do not attribute them to later commits.
7. Create a source-vs-contract matrix with requirement ID, actual source path/symbol, observed behavior, target behavior, tests and evidence status before changing implementation.

Every implementation change must be traceable to the canonical documents and a requirement ID. Do not begin by making broad speculative refactors.

## 4. Existing host identity, network and operational constraints

### VPS-0

- Sole Master Controller and native measurement node; exactly one membership record.
- Controller self-target administrative tasks must use the same authenticated, signed and audited task model as remote nodes. No local privilege bypass that weakens the trust model.
- Preserve the existing durable Controller identity, signing material, membership registry, discovery state, service and operator management path.
- VPS-0 bootstrap/controller locator is documented as `speedtest.yapsidarussalam.or.id:8080`; treat it as a bootstrap locator, not immutable authority. Adopt controller locators only from verified, monotonic signed announcements.
- Existing operator network boundary: retain the approved 8080 Swarm/Ookla ingress and UAEG management path. Do not open an additional inbound port or alter firewall exposure without explicit operator authorization. The secure admin transport must fit the approved network boundary while preserving the official Ookla protocol. If this cannot be achieved safely, stop and present options; do not silently add a port.
- Keep VPS-0's service available during migration. Self-update/reboot must be staged, acknowledged and recoverable.

### VPS-1

- Preserve the existing official Ookla F-Node identity and registered Server ID `75239`, current Ookla service, properties, certificate/state, service unit and verified firewall behavior.
- Add/upgrade the native Swarm Agent and privileged executor without re-registering, replacing, renaming or unintentionally disrupting the official Ookla server.
- VPS-1 is also the initial Guest Worker provisioner in the approved topology. Keep Cloudflare provisioning credentials local to the authorized provisioning path; never copy them into node templates, discovery records, logs, Git or the host-admin signing system.
- Revalidate its actual services, workload isolation, ports and official Ookla health read-only before any change. Historical port notes are not current truth; do not assume port 5060 is required.
- No unapproved Ookla registration, DNS, certificate, firewall or Cloudflare changes.

### VPS-2 and later

VPS-2 is not deployed at this baseline. Do not deploy it in this task unless the operator separately instructs it. Its future install must use the final single-invocation acceptance/install/enrollment flow.

## 5. P0-0 — live and source baseline audit (read-only first)

Before any host mutation:

- Inspect VPS-0 and VPS-1 read-only using only credentials supplied by the operator in the execution session and the approved management channel.
- Record hostname/OS/kernel/architecture, disk and memory, clock/NTP, running services, processes, sockets, firewall state, routes, certificates/expiry, project/Ookla binaries and versions, NodeIDs, NetworkID, ToS records, Controller trust anchors, systemd units, logs and current Ookla health.
- Confirm VPS-1 Server ID `75239` and the official service is healthy; do not infer it from a config file alone.
- Confirm VPS-0 Controller identity, member self-record and discovery locator. Do not reset keys, regenerate NodeIDs or recreate membership.
- Inspect UAEG and Cloudflare only to the extent authorized and needed. Do not reveal tokens or private key material in output.
- Establish a tested rollback/backup plan for each host before any mutation. Verify backups are restorable or document why they are not.
- Record the exact ports in use and compare with the approved port boundary. Do not change them during the read-only audit.
- Identify any unrelated workload that conflicts with dedicated-host ToS. Do not remove it automatically.

If credentials, stable identity, trusted backup or safe rollback are unavailable, stop live work and report the blocker. Continue source/lab implementation where safe.

## 6. P0-A — ToS version and consent migration

Implement a single authoritative consent model:

- Set the source ToS version to exactly `tos-2026-12-10`.
- Bind consent to the existing durable NodeID, the single canonical NetworkID, exact ToS version, dedicated-host declaration and auditable provenance.
- Remove `AdminAuthorized` and `--admin-authorized` as separate production permission/consent concepts.
- Existing VPS-0/VPS-1: persist the operator-approved current-version acceptance against their existing identities without another prompt. Do not infer approval from the old consent file. Do not regenerate identity or silently reinterpret `tos-2026-11-29`.
- Preserve the approval effective date and source (`SSC-DEC-2026-12-10)); record the actual migration-record creation time separately. Never fabricate a historical timestamp.
- Future VPS-2/installations: present the entire ToS and dedicated-host declaration before mutation; obtain explicit acceptance during that same invocation.
- Consent writes must be atomic, durable, permission-restricted, idempotent and fail-visible. Corrupt, stale, wrong-NodeID or wrong-NetworkID records must fail closed.
- Reacceptance is required for a future material ToS revision through an explicit operator-approved policy update.

Tests must prove:
- VPS-0/VPS-1 migration seeds the approved acceptance without prompting, changing NodeID or disrupting service;
- exact ToS version, NodeID and NetworkID binding;
- old version alone cannot authorize the new executor;
- future install accept/decline/EOF/cancel paths;
- declined future install leaves no project artifacts;
- corrupted, stale, tampered, wrong-host and wrong-network consent refusal;
- repeated migration is idempotent and crash-safe.

## 7. P0-B — one-invocation installer and automatic membership

Replace the config-first/two-invocation install with one clear transaction for future installs.

Required flow:

1. Identify target host and perform OS/architecture, dedicated-host, conflict, disk, network and port preflight.
2. Present the complete current ToS and no-mixed-workload requirement; obtain explicit same-invocation acceptance before project mutation.
3. Gather only essential metadata and generate minimum valid configuration automatically. Advanced overrides may remain optional after successful install; never require hand-editing config and rerunning the installer.
4. Verify signed installer core, signed release manifest, architecture, digest and Controller trust before privileged mutation.
5. Create or restore stable identity without collisions; use the one canonical NetworkID.
6. Install the native measurement service, least-privilege Agent, root-owned privileged executor and required systemd units.
7. Establish authenticated Controller trust and automatically enroll.
8. Verify signed membership, one correct member record, native health, secure administration channel and expected ports.
9. Report success only when the full install and membership are verified.

If trust/enrollment fails within bounded retry, roll back all project artifacts, units, credentials, executor and membership changes. No `NATIVE_READY_PENDING_ENROLLMENT` or controller-only production success. No manual per-node approval, standalone mode or optional enrollment.

Existing VPS-0/VPS-1 use a controlled migration path based on their approved consent and preserved identities; do not force them through a fresh-install prompt or identity reset.

VPS-0 must always be Controller+Node in production. Remove or reject production `NodeActive=0/absent` controller-only behavior. Isolated controller-only fixtures may remain only in tests and must not leak into production configuration.

## 8. P0-C — full root-level Controller administration

Implement a dedicated Controller-to-node administrative channel and local root-owned executor. The network-facing measurement/control daemon remains least-privilege. Do not simply run the whole daemon as root.

### 8.1 Task authorization envelope

At minimum, a privileged task must bind and authenticate:

- unique task ID and idempotency key;
- canonical NetworkID and exact target NodeID;
- Controller administration signer/key identity;
- issued-at and bounded expiry;
- monotonic sequence and unpredictable nonce;
- exact command/argv or script payload hash;
- requested execution metadata and signature.

The node must independently verify signature, issuer authority, NetworkID, target NodeID, validity window, monotonic sequence/nonce, revocation state and idempotency before execution. A signed but wrong-target, expired, replayed, revoked or tampered task is rejected.

### 8.2 Transport and key separation

- Controller-to-node admin transport must be authenticated and encrypted (TLS/mTLS or a demonstrably equivalent authenticated encrypted channel).
- Preserve the approved public port boundary; do not expose a new inbound port without operator approval.
- Preserve Ookla protocol compatibility on the approved 8080 ingress. If transport cannot be secured on the approved boundary without breaking Ookla, stop and present options.
- Separate Controller administration signing authority from release-signing credentials and Cloudflare API tokens. Do not reuse the release private key or Cloudflare credentials to authorize root tasks.
- Never distribute a shared root password, private signing key or bearer admin secret to peers/Guest Workers.
- No unauthenticated public shell and no root execution over unauthenticated plaintext HTTP.

### 8.3 Root executor isolation

- Use a dedicated root-owned executor/service and a narrow local IPC boundary (for example, a root-owned Unix socket with restrictive permissions).
- The network-facing daemon must not gain root merely because it can receive tasks.
- The executor must independently validate the signed task and durable replay/revocation state; it must not blindly trust a request from the daemon.
- The Controller's authority is full root capability, not a closed command allowlist. Arbitrary root-level commands/scripts must be possible for Controller-authorized tasks.
- Execute non-interactively with a controlled environment, bounded execution/output defaults, task lifecycle state, safe temporary-file handling and deterministic cleanup. These operational safeguards must not turn into a closed typed-operation authority ceiling.
- Persist audit records for issued, queued, delivered, accepted, started, completed, failed, expired, rejected and revoked tasks. Include task ID, issuer, target, times, payload digest, exit status and safe output metadata; redact secrets and never log private keys/tokens/passwords.
- If the executor cannot verify authorization or cannot durably record the required security/audit state, fail closed for that task and report why.
- VPS-0 self-target tasks must use the same authorization and audit model. Self-update/restart must survive process restart and report completion after health returns; do not bypass signature validation for local tasks.

### 8.4 Negative security tests

Prove rejection for peer-issued, Guest-issued, anonymous, unauthenticated, plaintext, wrong-issuer, invalid-signature, wrong-NetworkID, wrong-NodeID, expired, replayed, out-of-order, tampered, revoked and duplicate tasks. Test daemon compromise boundaries: a compromised unprivileged network daemon must not be able to invoke arbitrary root actions without a valid Controller-signed task. Test output redaction, audit persistence failure, executor restart and VPS-0 self-update recovery.

## 9. P0-D — lifecycle, updates, self-healing and revocation

The Controller must be able to manage every project host without a per-command owner prompt:

- OS/package updates and upgrades;
- dependency install/repair;
- project and OoklaServer installation/update/configuration;
- systemd and service lifecycle;
- project-required firewall/network configuration within the approved port boundary;
- diagnostics, log collection, repair, recovery and reboot;
- staged rollout, health verification and rollback.

All downloaded artifacts and scripts must be signature/digest verified and version-bound. Roll out safely: preflight, backup/last-known-good capture, stage, apply, health check, commit or rollback. Do not roll an update across all hosts simultaneously if it can remove the only Controller or official measurement service.

Lifecycle rules:
- Controller outage does not elect a peer or Guest as a second Controller.
- P2P/Guest may continue verified discovery metadata exchange; they never gain admin authority.
- Local leave/uninstall disables local privileged task acceptance immediately, even while offline.
- Controller revocation blocks new tasks and invalidates queued work; task expiry bounds disconnected revocation latency.
- Rejoin follows current ToS acceptance (or approved existing-host policy where applicable), identity verification and automatic enrollment.
- Preserve durable audit across restart and reboot.

Test Controller outage, node outage, network partition, clock skew, replay, expiry, revocation, audit/disk failure, reboot during a task, partial update, failed health check and rollback.

## 10. P0-E — official-client V9 distributed data plane

Keep this work independent from the admin-control implementation. Do not claim that full root administration makes the measurement target complete.

Required V9 evidence:
- one unmodified official Ookla client binary/version, verified digest;
- one client session pinned to one registered logical endpoint;
- same session has at least two physical nodes each directly serving real DL payload and at least two physical nodes each directly serving real UL payload;
- per-node application byte counters and independent NIC counters prove direct serving and no hidden single-node transit;
- client byte totals reconcile with per-node served bytes; no duplicate accounting or synthetic traffic;
- client completes successfully (`EXIT=0`), non-publishing test mode where applicable, with valid loss semantics compared to a single-node baseline;
- loss-channel TCP/UDP flows terminate coherently; do not split them in a way that corrupts loss results;
- failover/rollback to a valid single-node service is tested;
- scale evidence includes the documented V9-A8 / three-or-more-node acceptance when the lab and physical setup permit it.

The V8 ingress relay is not final: all remote payload crossing one ingress NIC is a failure against V9. The Controller and Guest Worker never relay large measurement payload. If a candidate requires paid anycast, BGP, ASN, provider L4 or a new external service, stop before adoption and request the operator's explicit decision.

## 11. P0-F — implementation quality, tests and CI

Keep the current Go/systemd/signed-release architecture. Prefer the smallest practical implementation. Do not add a new database, framework, mandatory service or paid dependency without a demonstrated requirement and operator approval.

At minimum run the relevant full suite:
- `gofmt` and repository formatting checks;
- `go build ./...`;
- `go vet ./...`;
- `go test ./... -count=1`;
- `go test ./... -race -count=1`;
- installer integration/lab tests, including accept/decline, rollback and migration;
- Guest Worker typecheck and real workerd/Miniflare tests;
- scale lab;
- V9 lab and physical-host evidence where authorized;
- security tests for signer separation, transport, executor, replay, audit, revocation and self-target VPS-0 tasks.

Requirements:
- Run the complete required CI matrix on the exact final SHA.
- Every required check must be green. Do not disable, skip, mark optional, soft-fail or weaken tests to obtain green.
- If a failure is pre-existing, reproduce it on the base SHA and report it; do not conceal it.
- Every pushed SHA must be checked. Do not report a green result from a different SHA.
- Update traceability with requirement IDs, exact test names, CI run IDs and evidence paths.
- Distinguish `TARGET`, `IMPLEMENTED`, `PASS_LAB`, `PASS_REAL`, `INTERMEDIATE`, `NOT_RUN`, `BLOCKED` and `FAIL`. Never promote lab evidence to real-host evidence.

## 12. VPS-0/VPS-1 deployment sequence and change control

Source implementation and lab validation come first. Live deployment is a separate gated phase.

1. Complete read-only baseline and verified backups for both hosts.
2. Build and test a signed candidate release from the exact source SHA.
3. Obtain/confirm explicit operator deployment authorization for the specific live changes and maintenance window in the execution session. The already-approved ToS is not, by itself, authorization to change a live host.
4. Deploy VPS-0 with a rollback path that preserves Controller identity, service availability, 8080 ingress and UAEG management. Verify Controller+Node, one member record, secure self-admin channel, health and rollback.
5. Deploy/upgrade VPS-1's Swarm Agent/executor without replacing or re-registering its official Ookla F-Node. Verify Server ID `75239`, official service health, properties and native Swarm membership before/after. Avoid interruption; if a required action risks Ookla downtime or registration loss, stop and obtain a maintenance decision.
6. Verify Controller-signed root administration from VPS-0 to VPS-1 and self-target administration on VPS-0, including diagnostics, a harmless test action, update/health-check and tested rollback. Never use a destructive test command.
7. Verify automatic membership, heartbeat, discovery, capacity, Guest metadata path and outage recovery. Guest remains metadata-only.
8. Run the physical official-client V9 acceptance procedure with per-node payload/NIC counters.
9. Record all changes, exact versions, evidence and rollback outcome.

Do not mutate VPS-2, Cloudflare Worker production, Cloudflare DNS, Ookla registration, UAEG credentials, host firewall exposure or any additional network port unless the operator separately authorizes that exact scope. Do not expose secrets in shell transcripts, CI artifacts or reports.

## 13. Release and signing boundaries

- The old `v1.4.0-beta.3` is not a P0-compliant deployment artifact.
- Produce a new release only after source requirements, security review, tests and exact-SHA CI pass.
- Use the operator-controlled release-signing process and operator-held private key. Never generate, rotate, replace, upload or commit the release private key from an agent sandbox.
- Controller admin signer, release signer and Cloudflare provisioning credentials must remain separate purposes and trust domains.
- Do not publish or deploy a release until its manifest, binaries, architecture, digests and signatures have been independently verified.

## 14. Documentation and traceability after implementation

After verified source/test work, update the downstream documents without changing the locked Constitution or operator decision baseline:
- `CONTRACT.md`, README and SECURITY;
- `docs/context/START_HERE.md`, `CURRENT_STATE.md`, this prompt's successor if required;
- runbook and migration guide;
- requirement traceability and dated execution report;
- source-gap inventory, marking each item closed only with exact source/test evidence.

Never rewrite historical reports to make past states look compliant. Add a new dated report and mark old instructions superseded. If a proposed implementation requires changing Constitution v1.2, stop and submit a separate amendment request with evidence; do not edit it.

## 15. Stop conditions — do not improvise

Stop the affected workstream and report if:
- current canonical documents conflict in a way that changes policy;
- an existing NodeID, NetworkID, Controller trust anchor or VPS-1 official identity cannot be recovered and verified;
- dedicated-host preflight finds unrelated application workloads whose removal has not been authorized;
- secure authenticated/encrypted administration cannot fit the approved port boundary without a new port or protocol break;
- a new paid provider, ASN, BGP service or other external dependency is required;
- backup/rollback is not credible;
- a VPS-1 change may interrupt or replace its official Ookla service/registration;
- a required live change lacks explicit deployment authorization;
- an action would expose credentials, private keys or operator secrets;
- the only path to green CI is to weaken or skip a required test.

Do not ask the operator to reconfirm settled architecture, ToS, existing-host acceptance, full root authority, single NetworkID, dedicated-host policy or the V9 target. Ask only for a genuine new decision, a required deployment authorization/window, a paid dependency decision or an unresolved operational fact that cannot be verified safely.

## 16. Required final report

Deliver a comprehensive, evidence-backed report with:

- PR #14 state and exact docs baseline SHA;
- implementation branch, base SHA and exact final commit SHA;
- complete changed-file list;
- source-vs-contract matrix and closure state for every P0 requirement;
- VPS-0 and VPS-1 identity/consent provenance (redacted, no secrets);
- installer acceptance/membership/rollback test results;
- root-executor threat model, transport, signer separation, negative tests, audit and revocation evidence;
- VPS-0 self-administration and VPS-1 remote administration evidence;
- all Go/installer/Guest/scale/V9 test results and CI run IDs/statuses on the exact final SHA;
- release version, manifest/digest/signature verification (no private key material);
- VPS-0/VPS-1 deployment actions, maintenance window, health and rollback evidence, or explicit statement that live deployment was not authorized/performed;
- V9 per-node DL/UL application and NIC counters, loss validity, client exit status and whether the physical target passed;
- blockers, risks and remaining work.

End with separate verdicts for **POLICY**, **DOCUMENTATION**, **SOURCE IMPLEMENTATION**, **PASS_LAB**, **PASS_REAL**, **VPS-0**, **VPS-1**, **V9 DATA PLANE**, **CI**, **RELEASE** and **PRODUCTION READINESS**.

**Do not claim production final unless all required source, security, exact-SHA CI, physical-host and official-client acceptance gates pass. Implement the approved baseline without changing its meaning.**
