# Operator Decision Baseline — SpeedtestServerSwarm P0

**Document ID:** SSC-DEC-2026-12-10  
**Effective date:** 2026-12-10 (WIB)  
**Status:** OPERATOR-APPROVED — BINDING P0 BASELINE  
**Repository:** `smahud/SpeedtestServerSwarm`  
**ToS version:** `tos-2026-12-10`

This document records the final operator-approved P0 decisions. Every future agent, developer, reviewer and implementation task must follow it. Do not ask the operator to reconfirm these settled decisions. If source code conflicts, the source is wrong and must be migrated; do not reinterpret the policy.

## 1. Authority and document hierarchy

1. Explicit operator-approved decisions recorded here and in the Architecture Constitution v1.1.
2. [Architecture Constitution v1.1](../architecture/ARCHITECTURE_CONSTITUTION.md), locked/read-only.
3. [CONTRACT.md](../../CONTRACT.md), binding implementation contract.
4. [TERMS_OF_SERVICE.md](../../TERMS_OF_SERVICE.md), version `tos-2026-12-10`.
5. [START_HERE.md](START_HERE.md), mandatory agent entry point.
6. README, architecture, security, operations, traceability and dated evidence.
7. Historical prompts/reports are history only. They never override the current baseline.

This baseline supersedes earlier text that treated F32/T21 root-equivalent Controller authority as withdrawn, `tos-2026-11-29` as the current ToS, `--admin-authorized` as an optional second consent, typed-only operations as the final maintenance boundary, or config-first/two-invocation installation as the required UX.

## 2. Product scope and topology

- One private SpeedtestServerSwarm NetworkID.
- VPS-0 is the single Master Controller and also a native measurement node, represented exactly once.
- VPS-1 is the existing official Ookla F-Node and must become a native Swarm member without losing its registered identity or production service.
- VPS-2 and every future project-installed VPS/server are native Swarm members.
- Zero or more Cloudflare Guest Discovery Workers are external shared discovery infrastructure, not VPS members, controllers, measurement servers or administrators.
- All members exchange verified discovery, membership, health, endpoint and capacity information through Controller, bounded P2P and optional Guest paths.
- Preserve the final measurement target: one unmodified official-client session, one registered logical endpoint, actual DL and UL payload served directly by multiple physical nodes, no single-node payload-transit bottleneck. V8 remains an intermediate fallback until physical V9 acceptance gates pass.

## 3. Dedicated host / no mixed workload

Every VPS/server enrolled in this NetworkID must be dedicated to OoklaServer and SpeedtestServerSwarm. No unrelated applications, tenant/customer workloads, public services, benchmark jobs or competing workloads may run on the host.

The operating system and components strictly needed to administer, secure, monitor, back up or recover the host are permitted as management infrastructure. UAEG may remain an owner-approved management facility; it is not a Swarm runtime dependency. Dedicated-host is a mandatory acceptance gate, not a recommendation.

## 4. Installation and membership are inseparable

- Every production installation of this project becomes a member of the same NetworkID.
- Installer displays the complete current ToS and dedicated-host commitment before making project changes.
- Owner explicitly accepts `tos-2026-12-10` in the same installation invocation.
- If the owner declines or cancels, no project installation remains: no daemon, Agent, privileged executor, systemd unit, project state or membership.
- After acceptance and successful host/trust preflight, installer generates minimum configuration, installs the signed project and automatically enrolls the node. No manual per-node approval, opt-in enrollment, standalone mode, static-backend exception or second consent step.
- VPS-0 is always Controller+Node. Production `NodeActive=0/absent` controller-only mode is prohibited.
- If Controller trust or enrollment cannot be verified, installer fails closed and rolls back the incomplete install. It must not report success while pending or leave an unmanaged standalone node.
- Existing nodes preserve their stable identities. Existing installations must explicitly accept the new ToS through migration before the new privileged executor is enabled.

## 5. Full Controller root-level administration

The owner retains legal ownership but delegates full remote OS administrative authority, including root-level capability, to the Master Controller for every host enrolled in this NetworkID, for the duration of membership.

Controller authority includes OS updates/upgrades, package/dependency installation and repair; project/OoklaServer installation, update, configuration, restart, rollback and repair; systemd/service lifecycle; project-required firewall/network configuration; diagnostics, log collection, incident response and filesystem repair; recovery and reboot; and arbitrary root-level commands/scripts when needed for those administrative tasks.

This authority is granted once by accepting the ToS during installation. There is no separate `--admin-authorized` flag and no per-command owner approval prompt. Controller may perform necessary maintenance automatically.

Scope is limited to enrolled hosts in this NetworkID. It does not grant access to non-member hosts, other networks, unrelated infrastructure or Cloudflare accounts beyond separately granted provisioning credentials. Only the Master Controller may originate administrative tasks. Peers and Guest Workers have no host-admin authority.

## 6. Mandatory security implementation

Full root authority must be secure, not reduced to typed-only operations:

- authenticated and encrypted Controller-to-node transport;
- cryptographically signed administrative task envelope;
- explicit NetworkID and target NodeID binding;
- bounded task expiry and monotonic sequence/nonce replay protection;
- durable audit from issuance through delivery, execution and result;
- protected/redacted output and secret handling;
- root-owned local privileged executor separated from the least-privilege network-facing daemon;
- local leave immediately disables the executor, even offline;
- Controller revocation blocks new tasks and queued tasks expire;
- no shared root password, unauthenticated public shell, peer-issued task or Guest-issued task.

A root task may carry the command/argv or script needed for the approved maintenance action. The system must not expose a generic unauthenticated network shell. The Controller is the only task authority.

## 7. ToS and migration

The approved version is `tos-2026-12-10`. Old `tos-2026-11-29` consent did not include the new root-level Controller authority and cannot be silently reused. Each existing host must explicitly accept the new ToS in a controlled migration before the privileged executor is enabled. Declined hosts remain without the new privileged capability and follow drain/leave policy.

## 8. Explicitly unchanged decisions

- One Master Controller; no controller federation.
- Guest Worker is shared discovery-only metadata bridge; no policy, membership or host-admin authority.
- No modification of official Ookla clients and no fabricated results.
- No mandatory payload relay through Controller, peers or Guest.
- Preserve official VPS-1 identity and production safety; do not touch VPS-0/VPS-1/VPS-2 or UAEG without explicit deployment authorization.
- Keep Go, systemd, signed releases, existing architecture and minimal dependencies. Avoid over-engineering.

## 9. P0 acceptance gates

| Gate | PASS condition |
|---|---|
| ToS accept/decline | Explicit same-invocation accept is durable and identity-bound; decline leaves no project artifacts/services |
| Dedicated host | Preflight rejects unrelated mixed workloads; accepted hosts meet the no-mixed-workload policy |
| Auto membership | Every successful production install joins the same NetworkID; no manual approval or standalone/pending success |
| Controller role | VPS-0 always Controller+Node, one member record |
| Migration | Old consent cannot enable root executor; explicit new ToS acceptance required |
| Root administration | Controller can safely execute root-level OS and project maintenance on enrolled nodes, including update, repair, recovery and necessary arbitrary commands/scripts |
| Security | Signed target-bound expiring tasks, authenticated encryption, replay defense, audit, redaction and executor isolation |
| Isolation | Peer/Guest/anonymous/foreign-network/wrong-target/expired/replayed/revoked tasks are rejected |
| Revocation | Local leave disables executor offline; Controller revocation blocks new tasks and expires queued tasks |
| Update/rollback | Signed system/project updates, health verification and rollback are tested |
| CI | Every pushed SHA green; no skipped/soft-failed required jobs |
| Real deployment | Separate explicit operator authorization, new signed release, physical-host and official-client acceptance |

## 10. Implementation truth at approval

The audited main baseline is `172d9a75f788dc6c7d191a1b0d7ae13a9174fec2`. At that baseline the source still uses `tos-2026-11-29`, config-first/two-invocation installer behavior, optional `--admin-authorized`, typed-only maintenance and optional controller-only behavior. These are implementation gaps. The P0 policy is approved; code, tests, release and deployment are not thereby complete.

**End of operator-approved P0 decision baseline.**
