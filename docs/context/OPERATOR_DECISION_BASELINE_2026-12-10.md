# Operator Decision Baseline — SpeedtestServerSwarm P0

**Document ID:** SSC-DEC-2026-12-10  
**Effective date:** 2026-12-10 (WIB)  
**Status:** OPERATOR-APPROVED — BINDING P0 BASELINE  
**Repository:** `smahud/SpeedtestServerSwarm`  
**ToS version:** `tos-2026-12-10`

This document records the final operator-approved P0 decisions. Every future agent, developer, reviewer and implementation task must follow it. Do not ask the operator to reconfirm these settled decisions. If source code conflicts, the source is wrong and must be migrated; do not reinterpret the policy.

## 1. Authority and document hierarchy

1. Explicit operator-approved decisions recorded here and in the Architecture Constitution v1.2.
2. [Architecture Constitution v1.2](../architecture/ARCHITECTURE_CONSTITUTION.md), locked/read-only after the operator-authorized 2026-12-10 correction.
3. [CONTRACT.md](../../CONTRACT.md), binding implementation contract.
4. [TERMS_OF_SERVICE.md](../../TERMS_OF_SERVICE.md), version `tos-2026-12-10`.
5. [START_HERE.md](START_HERE.md), mandatory agent entry point.
6. README, architecture, security, operations, traceability and dated evidence.
7. Historical prompts/reports are history only. They never override the current baseline.

This baseline supersedes earlier text that treated F32/T21 root-equivalent Controller authority as withdrawn, `tos-2026-11-29` as the current ToS, `--admin-authorized` as an optional second consent, typed-only operations as the final maintenance boundary, or config-first/two-invocation installation as the required UX.

## 2. Product scope and topology

- Exactly one private SpeedtestServerSwarm NetworkID and one project fleet; no independent NetworkID, federation or multi-tenant product mode.
- VPS-0 is the single Master Controller and also a native measurement node, represented exactly once.
- VPS-1 is the existing official Ookla F-Node and one of only two pre-existing project hosts. It is explicitly deemed to have accepted `tos-2026-12-10` by the operator's 2026-12-10 decision and must become/remain a native Swarm member without losing its registered identity or production service.
- VPS-2 and every future project-installed VPS/server are native Swarm members.
- Zero or more Cloudflare Guest Discovery Workers are external shared discovery infrastructure, not VPS members, controllers, measurement servers or administrators.
- All members exchange verified discovery, membership, health, endpoint and capacity information through Controller, bounded P2P and optional Guest paths.
- Preserve the final measurement target: one unmodified official-client session, one registered logical endpoint, actual DL and UL payload served directly by multiple physical nodes, no single-node payload-transit bottleneck. V8 remains an intermediate fallback until physical V9 acceptance gates pass.

## 3. Dedicated host / no mixed workload

Every project VPS/server (VPS-0, VPS-1, VPS-2 and all future nodes) is dedicated to OoklaServer and SpeedtestServerSwarm. No unrelated applications, tenant/customer workloads, public services, benchmark jobs or competing workloads may run on the host.

The operating system and components strictly needed to administer, secure, monitor, back up or recover the host are permitted as management infrastructure. UAEG may remain an owner-approved management facility; it is not a Swarm runtime dependency. Dedicated-host is a mandatory acceptance gate, not a recommendation.

## 4. Installation and membership are inseparable

- Exactly one NetworkID exists; every project VPS is automatically a member, with no installed non-member, standalone or independent-NetworkID mode.
- Installer displays the complete current ToS and dedicated-host commitment before making project changes.
- VPS-0 and VPS-1 are explicitly deemed to have accepted `tos-2026-12-10` by the operator; VPS-2 and every future install explicitly accepts in the same invocation.
- If the owner of a future install declines or cancels, no project installation remains: no daemon, Agent, privileged executor, systemd unit, project state or membership.
- After acceptance and successful host/trust preflight, installer generates minimum configuration, installs the signed project and automatically enrolls the node. No manual per-node approval, opt-in enrollment, standalone mode, static-backend exception or second consent step.
- VPS-0 is always Controller+Node. Production `NodeActive=0/absent` controller-only mode is prohibited.
- If Controller trust or enrollment cannot be verified, installer fails closed and rolls back the incomplete install. It must not report success while pending or leave an unmanaged standalone node.
- Existing VPS-0 and VPS-1 preserve their stable identities and receive the operator-approved `tos-2026-12-10` consent record without another prompt. No other pre-existing project VPS/user exists. Future installs explicitly accept in the same invocation.

## 5. Full Controller root-level administration

The owner retains legal ownership but delegates full root-level host administration to the Master Controller over every project VPS, including VPS-0 itself. The project has no installed non-member host state.

Controller authority includes OS updates/upgrades, package/dependency installation and repair; project/OoklaServer installation, update, configuration, restart, rollback and repair; systemd/service lifecycle; project-required firewall/network configuration; diagnostics, log collection, incident response and filesystem repair; recovery and reboot; and arbitrary root-level commands/scripts when needed for those administrative tasks.

This authority is granted once by accepting the ToS during installation. There is no separate `--admin-authorized` flag and no per-command owner approval prompt. Controller may perform necessary maintenance automatically.

Exactly one project NetworkID exists and every project VPS belongs to it; NetworkID/NodeID are cryptographic target checks, not scope carve-outs. The host-root delegation does not grant Cloudflare account credentials. Only the Master Controller may originate administrative tasks. Peers and Guest Workers have no host-admin authority.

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

The approved version is `tos-2026-12-10`. The old `tos-2026-11-29` record alone is not the source of approval. The operator explicitly approved `tos-2026-12-10` for the only two existing project hosts, VPS-0 and VPS-1; implementation must persist this approval against their existing identities without a second prompt. No other pre-existing project VPS/user exists. VPS-2 and future installs explicitly accept in the same invocation.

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
| Existing-host ToS | VPS-0/VPS-1 operator-approved; persist current consent without prompt; future installs explicitly accept in one invocation |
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
