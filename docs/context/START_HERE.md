# Start here — SpeedtestServerSwarm agent continuity

This is the mandatory entry point for every new coding-agent session, regardless of model, vendor or toolchain. Do not rely on chat memory or old prompts; use the current repository sources below.

## 1. Mandatory reading order

1. [Architecture Constitution v1.1](../architecture/ARCHITECTURE_CONSTITUTION.md) — operator-approved, locked architecture baseline.
2. [Operator Decision Baseline 2026-12-10](OPERATOR_DECISION_BASELINE_2026-12-10.md) — explicit P0 decisions, ToS acceptance, automatic membership and full Controller root authority.
3. [CONTRACT.md](../../CONTRACT.md) — binding implementation/product contract.
4. [TERMS_OF_SERVICE.md](../../TERMS_OF_SERVICE.md) — approved ToS `tos-2026-12-10`.
5. [README.md](../../README.md) — current user-facing contract and installation HOLD.
6. [Canonical roles and authority](../architecture/roles-and-authority.md) — Controller, Node, Agent and Guest boundaries.
7. [Security policy](../../SECURITY.md) — full-root task security, threat model and host hardening.
8. [Operator runbook](../operations/runbook.md) — approved install, migration, maintenance and revocation flow.
9. [CURRENT_STATE.md](CURRENT_STATE.md) — current repository SHA, implementation gaps and live state.
10. [Requirement traceability](../../report/REQUIREMENT_TRACEABILITY.md) — P0 acceptance IDs and evidence.
11. [V11 master prompt](MASTER_PROMPT_V11_P0_HOST_AUTHORITY.md) — current execution mandate.
12. [P0 reconciliation report](../../report/2026-12-10-p0-policy-reconciliation.md) — audit scope, document changes and remaining source gaps.
13. [P0 source-gap inventory](../../report/2026-12-10-p0-source-gap-inventory.md) — exact source files, line-level findings and implementation order.
14. [Data-plane research](../architecture/distributed-data-plane-research.md) and [single-session distribution](../architecture/single-session-distribution.md) — preserve the separate V9 final measurement target.

All V10 and earlier master prompts/reports are historical evidence only. They are not current implementation instructions. Any old statement that F32/T21 root authority was withdrawn, `tos-2026-11-29` is current, `--admin-authorized` is optional, typed-only operations are the final maintenance boundary, or installation is config-first/two-invocation is superseded by the 2026-12-10 P0 decision.

## 2. Canonical topology

**One NetworkID. One Master Controller on VPS-0. VPS-0 is also a native measurement node. VPS-1, VPS-2 and every future project-installed VPS/server are native Swarm Nodes. Zero or more optional Cloudflare Guest Discovery Workers provide shared discovery metadata.**

- Master Controller: sole membership, policy, revocation and host-administration authority.
- Master Discovery: signed API served by the Controller, not another VPS or Worker.
- Swarm Node: dedicated VPS/server running native Ookla-compatible measurement service, Swarm Agent and isolated privileged executor.
- Guest Worker: external Cloudflare discovery cache/courier only; never a node, administrator, measurement server or payload relay.
- Every production install automatically becomes a member of this NetworkID in the same install invocation after explicit ToS acceptance and verified trust.
- No production controller-only, standalone or optional-enrollment installation exists.

## 3. Dedicated host, ToS and install-time membership

The approved ToS is `tos-2026-12-10`. The installer must show the complete ToS and no-mixed-workload requirement before making project changes. The owner accepts in the same invocation. Decline/cancel means no project installation remains. A successful install automatically enrolls; if trusted enrollment cannot complete, rollback rather than leave an unmanaged installation.

Every member host is dedicated to OoklaServer/SpeedtestServerSwarm. Unrelated application, tenant, customer and benchmark workloads are prohibited. The OS and necessary management/security/monitoring/backup/recovery agents are permitted as infrastructure.

Old `tos-2026-11-29` consent did not authorize the new host-root capability. Existing hosts must explicitly accept the new ToS through migration before the privileged executor is enabled.

## 4. Controller host-administration authority

By accepting the current ToS during install, the owner delegates full root-level remote OS administration to the Master Controller for as long as the host remains a member of this NetworkID. The Controller may update/upgrade OS and packages, repair dependencies, install/update/configure OoklaServer and the project, manage systemd and project-required firewall/network settings, diagnose, repair, recover, reboot, roll back and execute arbitrary root-level commands/scripts required for those tasks.

This is not authority over non-member hosts or unrelated networks. Only the Master Controller may originate administrative tasks. Peers and Guest Workers cannot issue or execute them. No separate `--admin-authorized` flag or per-command owner prompt exists.

Security requirements are mandatory: authenticated/encrypted transport, Controller-signed task envelope, NetworkID + target NodeID binding, bounded expiry, sequence/nonce replay protection, durable audit, protected/redacted output and a root-owned executor separated from the least-privilege network-facing daemon. No shared root password or unauthenticated public shell.

## 5. Current implementation truth

The audited main baseline is `172d9a75f788dc6c7d191a1b0d7ae13a9174fec2` (2026-12-10 documentation audit). The repository still has the old source ToS constant `tos-2026-11-29`, config-first/two-invocation installer, optional `--admin-authorized`, typed-only maintenance and legacy optional `NodeActive` controller-only behavior. These are P0 implementation gaps, not policy exceptions.

Do not deploy the old `v1.4.0-beta.3` release as a P0-compliant release. Do not change VPS-0/VPS-1/VPS-2 or UAEG in this documentation milestone. Live deployment requires a new signed release, green CI and explicit operator authorization.

## 6. Mandatory execution discipline

- Read all documents in §1 before changing source.
- Preserve the approved architecture; do not re-open settled policy or ask the operator to reconfirm it.
- Implement the ToS migration, single-invocation installer, mandatory automatic enrollment, controller+node VPS-0 role, secure full-root task channel, privileged executor, revocation and audit end to end.
- Keep the existing Go/systemd/signed-release architecture; avoid unnecessary frameworks or new mandatory services.
- Never put credentials, private keys, root passwords or Cloudflare tokens in Git, prompts, logs or reports.
- Do not deploy to live VPSs or modify UAEG without explicit deployment authorization.
- Run focused tests, full Go tests, race tests, installer labs, Guest tests and all CI jobs. Every pushed SHA must be green.
- Update traceability and CURRENT_STATE with exact evidence. Distinguish TARGET, IMPLEMENTED, PASS_LAB and PASS_REAL.
- Never weaken a requirement to obtain green CI. If an implementation conflicts with policy, fix the implementation.
