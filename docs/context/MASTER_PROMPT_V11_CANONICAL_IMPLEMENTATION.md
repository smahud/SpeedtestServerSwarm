# MASTER PROMPT V11 — Canonical Architecture Compliance and Production Completion

**Purpose:** This is the current execution prompt for the next implementation agent.  
**Authority:** Operator-approved Architecture Constitution and Amendment 2026-12-09.  
**Non-negotiable:** Code, tests, installers, configuration and future documentation must follow the approved docs. Do not reinterpret or weaken the architecture.

## 0. Mandatory reading — before any repository action

Read each document completely, in this order:
1. docs/architecture/ARCHITECTURE_CONSTITUTION.md
2. docs/architecture/OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md
3. CONTRACT.md
4. README.md
5. SECURITY.md
6. TERMS_OF_SERVICE.md, docs/policy/TERMS_OF_SERVICE_DRAFT_tos-2026-12-09.md, docs/policy/TERMS_OF_SERVICE_APPROVAL_2026-12-10.md and docs/policy/TERMS_OF_SERVICE_LOCK_2026-12-10.sha256
7. docs/context/START_HERE.md
8. docs/context/CURRENT_STATE.md
9. docs/architecture/IMPLEMENTATION_GAP_REGISTER_2026-12-10.md
10. report/REQUIREMENT_TRACEABILITY_2026-12-10.md
11. All task-relevant architecture docs: architecture.md, roles-and-authority.md, controller-discovery.md, single-session-distribution.md, distributed-data-plane-research.md, feasibility.md and protocol-parity.md.
12. All task-relevant operations docs: runbook.md, migration.md, vps0-gate.md and deployment-vps1.md.
13. Relevant test/evidence reports and current GitHub Actions checks.

A summary, old prompt, prior agent statement or remembered conversation is not a substitute for reading the complete current documents.

## 1. Binding product rules

### 1.1 Automatic membership
- INSTALL + explicit acceptance of the complete current ToS = automatic membership in the configured NetworkID.
- DECLINE = DO NOT INSTALL.
- No per-node manual approval, invitation acceptance, allow-list click or permanent standalone project install.
- Cryptographic identity, challenge, NetworkID, endpoint, freshness, replay, revocation and capacity checks are automatic security gates, not human approval.
- If Controller is offline, accepted node reports MEMBER_PENDING_SYNC and retries trusted Guest/peer paths; when a trusted path returns, registration completes automatically without human approval.
- Every project VPS/server installation joins, including VPS-1, VPS-2 and every later node. F/STC/H labels do not exclude membership.

### 1.2 Mandatory roles
- VPS-0 = Master Controller + native Swarm node, counted once.
- VPS-1 = official Ookla F-Node, Server ID 75239 + native Swarm node + initial Cloudflare Guest provisioner.
- VPS-2 is not yet deployed with this project. It becomes a member on install + accept and is the Production Beta acceptance node.
- Every later project VPS/server is a native member.
- Cloudflare Guest is shared external discovery/metadata infrastructure, not a VPS member, measurement server, Controller replica or administrator.

### 1.3 Controller root-equivalent authority
The Master Controller on VPS-0 has full root-equivalent remote administrative authority over every accepted member, explicitly disclosed and accepted during install. This is host-wide capability, not typed-maintenance-only, project-directory-only or fixed command allow-list. It includes legitimate OS/package/security updates, project updates, service/systemd, filesystem, dependency, network/firewall, diagnosis, rollback, reboot and owner-assisted manual host administration.

Implement the authority securely with per-node identity, mutual authentication, Controller-only authorization, signed jobs, expiry, replay protection, idempotency, bounded execution/output, durable audit, key rotation/revocation and out-of-band recovery. Do not expose unauthenticated public shell. Peers and Guest never gain root authority.

### 1.4 Shared Guest bridge
VPS-1 holds the Cloudflare API token locally with narrow scope and provisions the shared Worker + persistent storage. All nodes exchange signed metadata through Guest and direct P2P. Worker validates/stores/forwards Controller-signed and node-signed envelopes, including endpoint, health, capacity, version, sequence and expiry, and can queue signed registration metadata while Controller is offline. It cannot approve membership, create policy, sign as Controller, execute admin jobs or carry measurement payload.

### 1.5 Final measurement outcome
One unmodified official Ookla client session to speedtest.lumajangnetworks.my.id:8080 / Server ID 75239 must receive actual direct DL and UL payload from multiple independent physical nodes. At least two nodes contribute DL and at least two contribute UL in the same session. No single VPS may be mandatory transit for all remote payload. V8 ingress proxy is intermediate only. V9 ECMP namespace/CI evidence is lab-only, not physical proof.

## 2. Repository and governance rules

- Start by fetching exact main SHA, PR state, all open branches/PRs, branch head, uncommitted changes (if available), workflow state and full file tree. Identify relevant unmerged work; merge or archive it deliberately, never silently abandon or blindly merge stale branches.
- Use the current approved branch or create a dedicated branch from latest main; never overwrite another agent's branch.
- Do not edit ARCHITECTURE_CONSTITUTION.md or OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md without explicit, dated operator permission in the active conversation.
- If code conflicts with approved docs, fix code. If design change seems necessary, stop and submit a written proposal; do not implement it.
- Preserve historical prompts/reports as history. Mark them SUPERSEDED/HISTORICAL; never rewrite past evidence to pretend the new features already existed.
- Keep source implementation, CI/lab evidence, real-host evidence and operator acceptance distinct.
- Do not weaken tests, suppress failures, add continue-on-error, or call a queued/failed/skipped job green.
- Every push must be checked on its exact SHA. GitHub Actions must be green for all required jobs.
- The operator will provide required credentials separately in the active agent session when needed. Do not invent credentials, request them prematurely, hardcode them or copy them into docs. Use them only for explicitly authorized operations and only in ephemeral/local secret storage. No credentials, API tokens, private keys, operator bearer, root passwords, raw .env files or private host data in Git, issues, reports or artifacts.
- No VPS-2 deployment, VPS production change, DNS change, UAEG change or Cloudflare resource change without explicit operator authorization.
- Do not over-engineer. Choose the smallest secure design that meets the full contract.

## 3. Required execution phases

### Phase A — verify documentation and governance
1. Re-read all current canonical docs and audit matrix.
2. Verify every Markdown file and operational template against the approved architecture.
3. Resolve remaining contradictions; update the audit matrix and reconciliation report.
4. Add/verify docs link checks, stale active-doc checks and source/ToS version consistency checks in CI as a separate code change.
5. Request/record owner action for GitHub ruleset/branch protection requiring CODEOWNERS review. The hash guard detects accidental changes but does not enforce human approval. Do not claim locked until readback confirms protection.

### Phase B — ToS and consent migration (P0)
1. The operator has approved and frozen tos-2026-12-09, including dedicated-host/no-mixed-workload. Read the approval record, frozen ToS and SHA-256 lock; do not ask again for the same approval and do not edit the ToS without explicit dated authorization.
2. Verify the exact ToS SHA-256 lock; bind the approved digest into signed release metadata. Update source ToSVersion and durable consent schema only to this exact frozen version/digest.
3. Bind accepted version+document digest, NodeID, NetworkID, authority scope, host-eligibility declaration and automatic membership scope to consent and the complete signed enrollment proof.
4. Update installer to display the complete signed-release ToS before any persistent mutation and require fresh explicit acceptance; decline leaves no project artifacts, and declined upgrade preserves the old working release/config.
5. Decline must abort without installing resident services/agents/privileged helpers/persistence. Existing installations with stale consent must be upgraded only after fresh acceptance; decline preserves the previous working release.
6. Existing tos-2026-11-29 consent must fail closed for the new release until explicit re-acceptance.
7. Test clean install, decline with zero persistent artifacts, reaccept, old consent, corrupt/mismatched version/digest/NetworkID/scope, dedicated-host accept/decline, upgrade refusal preserving the old release, rollback and idempotency.

### Phase C — automatic role and membership migration (P0)
1. VPS-0 installer defaults to Controller + native node; remove manual NodeActive requirement from the target UX.
2. One durable NodeID/member record for VPS-0; no duplicate Controller and node identities.
3. VPS-1 and every later host install native node + Agent and automatically enroll after acceptance.
4. Remove standalone/reference-only project modes and divergent legacy install semantics.
5. Ordinary membership must not depend on manual roleGrants or administrator approval.
6. Controller outage becomes MEMBER_PENDING_SYNC with automatic retry via Guest/P2P; no manual approval on recovery.
7. Test every host class, role, reboot, cold restart, network partition, revocation and rejoin.

### Phase D — full root-equivalent Controller management (P0)
1. Design and implement a privileged per-node management agent/executor.
2. Establish mutually authenticated management transport using existing port strategy where practical; do not add unnecessary public inbound ports.
3. Controller-only signed jobs with monotonic IDs, expiry, replay guard, idempotency and bounded output.
4. Support legitimate host-wide administration; do not replace the requirement with typed-only actions.
5. Durable local and Controller audit; job result signed by target node.
6. Key rotation/revocation, emergency disable, crash recovery, rollback and owner out-of-band recovery.
7. Security tests for spoofed Controller, peer-originated job, replay, expiry, tampering, lost ack, node reboot, Controller outage, key compromise and revoked member.

### Phase E — VPS-1 Guest provisioning and shared metadata (P1)
1. Make VPS-1 the designated initial provisioner.
2. Keep Cloudflare API token local on VPS-1; never place it in Worker/Git/other nodes.
3. Provision Worker and persistent KV automatically as part of VPS-1 setup after consent and token availability.
4. Implement node-signed metadata envelopes and Controller-signed membership/locator/revocation envelopes.
5. Implement Guest store-forward, queued signed registration metadata and automatic Controller sync on recovery.
6. Test KV cold isolate, tamper, foreign NetworkID, stale/replay, expiry, rate limits, quota, Worker outage and Controller outage.
7. Live VPS-1/Cloudflare verification is operator-authorized only.

### Phase F — direct physical data-plane distribution (P1)
1. Preserve V8 as intermediate/rollback until a validated replacement exists.
2. Evaluate ECMP/Anycast, provider L4/DSR, LVS/eBPF or other minimal direct-return methods.
3. Verify official client TCP/TLS/ALPN/HTTP/WS, daemon identity, UDP loss affinity and symmetric return routing.
4. Test on independent physical VPSs, not only namespaces.
5. Prove one official-client session to VPS-1 with >=2 physical DL contributors and >=2 physical UL contributors, native + NIC counters and no single-node transit.
6. Test health/capacity withdrawal, baseline and rollback.
7. Do not declare final until physical evidence is complete.

### Phase G — Production Beta on VPS-2
Only after Phases B–F meet prerequisite gates and the operator explicitly authorizes deployment:
- deploy exact signed release to VPS-2;
- verify automatic membership;
- verify Controller root management;
- verify Guest/P2P recovery;
- verify physical DL+UL distribution on VPS-0/VPS-1/VPS-2;
- run stability/soak, reboot, failure and rollback tests;
- update docs and exact evidence.
Production Final requires all gates and explicit operator promotion.

## 4. Required test and evidence standard

For every OPR requirement, record:
- source file/function;
- test name and exact command;
- commit SHA;
- environment/host identity;
- CI workflow/job or physical evidence artifact;
- expected and actual result;
- status (TARGET, IMPLEMENTED, PASS_LAB, PASS_REAL, PARTIAL, OPEN, NOT_RUN, BLOCKED);
- remaining limitation.

Do not close:
- root management from typed-maintenance tests;
- Guest bridge from Controller-cache tests;
- physical data plane from V9 namespace lab;
- VPS-1 membership from its Ookla Server ID;
- automatic membership from a successful ordinary node test alone if installer/legacy paths remain.

## 5. Final handoff requirements

At completion provide:
1. exact base/main SHA and final branch SHA;
2. all files changed and reason;
3. implementation summary mapped to OPR-001..OPR-018;
4. all tests/commands and CI URLs with exact conclusions;
5. physical host evidence and operator-authorized actions;
6. unresolved gaps and risks;
7. release artifacts/checksums/signatures;
8. current docs/traceability/audit matrix;
9. confirmation that locked architecture files were not changed without permission;
10. explicit GO/NO-GO recommendation with evidence.

Never claim 100% complete, production-ready or all-green until every mandatory gate is proven on the same exact release and the operator approves.
