# Start here — SpeedtestServerSwarm agent continuity

This is the mandatory entry point for every new coding-agent session, regardless of model, vendor or toolchain. Do not rely on chat memory or old prompts; use the current repository sources below.

## 1. Mandatory reading order

1. [Architecture Constitution v1.2](../architecture/ARCHITECTURE_CONSTITUTION.md) — operator-authorized correction to the fleet-wide ToS and Controller authority scope; locked again.
2. [Operator Decision Baseline 2026-12-10](OPERATOR_DECISION_BASELINE_2026-12-10.md) — explicit P0 decisions, ToS acceptance, automatic membership and full Controller root authority.
3. [Operator Decision Addendum 2026-12-13](OPERATOR_DECISION_ADDENDUM_2026-12-13.md) — V17 addendum: VPS-2 authorized as the third development F-Node; Production Beta re-targeted to a future operator-selected `VPSxxx` deployed manually; heterogeneous multi-network membership and zero-relay capacity-aware distribution.
3. [CONTRACT.md](../../CONTRACT.md) — binding implementation/product contract.
4. [TERMS_OF_SERVICE.md](../../TERMS_OF_SERVICE.md) — approved ToS `tos-2026-12-10`.
5. [README.md](../../README.md) — current user-facing contract and installation HOLD.
6. [Canonical roles and authority](../architecture/roles-and-authority.md) — Controller, Node, Agent and Guest boundaries.
7. [Security policy](../../SECURITY.md) — full-root task security, threat model and host hardening.
8. [Operator runbook](../operations/runbook.md) — approved install, migration, maintenance and revocation flow.
9. [CURRENT_STATE.md](CURRENT_STATE.md) — current repository SHA, implementation gaps and live state.
10. [Requirement traceability](../../report/REQUIREMENT_TRACEABILITY.md) — P0 acceptance IDs and evidence.
11. [V17 master prompt (CURRENT EXECUTION MANDATE)](docs/context/) — the V17 mandate is supplied by the operator in-session (MULTI-NETWORK ZERO-RELAY FABRIC, THREE-NODE PHYSICAL DEVELOPMENT & VPSxxx MANUAL PRODUCTION BETA, 2026-12-13): V16 remediation, loss-channel correctness (P0), actual-byte accounting, transactional route lifecycle, multi-network fabric engineering, three-node physical development deployment (VPS-0/VPS-1/VPS-2), VPSxxx manual beta handoff preparation. Its decisions are recorded in the 2026-12-13 addendum above.
12. [V15 master prompt](MASTER_PROMPT_V15_ZERO_RELAY_DATA_PLANE.md) — prior execution mandate (2026-12-12): ZERO-RELAY native distributed data
    plane (CONTRACT §0.7 final). The signed control surface (controller-signed
    route leases, automatic capacity-weighted scheduler, fail-closed node
    application, fabric announcements, udp_loss attribution) is IMPLEMENTED with
    control-plane machinery PASS_LAB; evidence:
    [report/2026-12-12-v15-zero-relay-data-plane.md](../../report/2026-12-12-v15-zero-relay-data-plane.md).
    The physical VPS-0/VPS-1 pilot is operator-gated (routing-fabric arrangement
    per mandate §59/§60); the live fleet keeps running the V14 `v1.5.0-beta.1`
    P0 deployment with the V8 ingress labeled INTERMEDIATE (rollback baseline).
13. [V14 master prompt](MASTER_PROMPT_V14_FINAL_IMPLEMENTATION_DEPLOYMENT.md) — EXECUTED end to end (2026-12-12): signed release published,
    VPS-0/VPS-1 P0 rollout, official-endpoint single-session distribution LIVE
    (INTERMEDIATE), final no-relay objective returned NO-GO on the current NAT
    fleet — the finding that opened the V15 mandate. Historical predecessors:
    [V13](MASTER_PROMPT_V13_PRODUCTION_BETA_FINALIZATION.md),
    [V12](MASTER_PROMPT_V12_VPS0_VPS1_P0_IMPLEMENTATION.md),
    [V11](MASTER_PROMPT_V11_P0_HOST_AUTHORITY.md).
13. [P0 reconciliation report](../../report/2026-12-10-p0-policy-reconciliation.md) — audit scope, document changes and remaining source gaps.
14. [P0 source-gap inventory](../../report/2026-12-10-p0-source-gap-inventory.md) — exact source files, line-level findings and implementation order.
15. [Final documentation reconciliation report](../../report/2026-12-10-p0-final-documentation-reconciliation.md) — final policy, document audit, source gaps, CI and deployment status.
16. [Data-plane research](../architecture/distributed-data-plane-research.md) and [single-session distribution](../architecture/single-session-distribution.md) — preserve the separate V9 final measurement target.

V14, V13, V12, V11, V10 and earlier master prompts/reports are historical evidence only. V15 is the current execution mandate. They are not current implementation instructions. Any old statement that F32/T21 root authority was withdrawn, `tos-2026-11-29` is current, `--admin-authorized` is optional, typed-only operations are the final maintenance boundary, or installation is config-first/two-invocation is superseded by the 2026-12-10 P0 decision.

## 2. Canonical topology

**Exactly one project NetworkID and one fleet. One Master Controller on VPS-0, which is also a native measurement node. VPS-0 and VPS-1 are the only existing development hosts and both are deemed to have accepted `tos-2026-12-10` by the operator's explicit 2026-12-10 decision. VPS-1 remains the official Ookla F-Node and must join as a native Swarm Node. VPS-2 and every future project install are native Swarm Nodes. There is no installed non-member, standalone, optional-enrollment or independent-NetworkID mode. Zero or more optional Cloudflare Guest Discovery Workers provide shared discovery metadata.**

- Master Controller: sole membership, policy, revocation and host-administration authority.
- Master Discovery: signed API served by the Controller, not another VPS or Worker.
- Swarm Node: dedicated VPS/server running native Ookla-compatible measurement service, Swarm Agent and isolated privileged executor.
- Guest Worker: external Cloudflare discovery cache/courier only; never a node, administrator, measurement server or payload relay.
- VPS-0 and VPS-1 have operator-approved current-ToS acceptance; persist it against their existing NodeIDs without a second prompt. VPS-2 and all future installs explicitly accept the ToS in the same invocation before project mutation. Every project install automatically joins the single NetworkID after verified trust.
- No production controller-only, standalone or optional-enrollment installation exists.

## 3. Dedicated host, ToS and install-time membership

The approved ToS is `tos-2026-12-10`. VPS-0 and VPS-1 are the only existing project hosts and are explicitly deemed to have accepted all terms of this version by the operator's 2026-12-10 decision; preserve their identities and persist that acceptance without another prompt. For VPS-2 and every future install, the installer must show the complete ToS and no-mixed-workload requirement before project changes and obtain explicit acceptance in that same invocation. Decline/cancel means no project installation remains. A successful install automatically enrolls; if trusted enrollment cannot complete, rollback rather than leave an unmanaged installation.

Every member host is dedicated to OoklaServer/SpeedtestServerSwarm. Unrelated application, tenant, customer and benchmark workloads are prohibited. The OS and necessary management/security/monitoring/backup/recovery agents are permitted as infrastructure.

The operator explicitly approved `tos-2026-12-10` for existing VPS-0 and VPS-1. The old consent record is not the source of approval; persist the operator-approved current version against both existing NodeIDs without another prompt. No other pre-existing project VPS/user exists.

## 4. Controller host-administration authority

The operator-approved ToS applies to VPS-0 and VPS-1; every future project installation accepts it in the same invocation. The Master Controller has full root-level administration authority over every project VPS, including VPS-0 itself. OS/package updates, dependencies, OoklaServer/project changes, systemd, firewall/network changes, diagnostics, repair, recovery, reboot and rollback are examples, not an exhaustive allowlist; arbitrary root-level commands/scripts are within scope.

The project has no installed non-member VPS or separate NetworkID mode. NetworkID/NodeID bindings verify task identity and target; they do not exclude any project host. Only the Master Controller may originate administrative tasks. Peers and Guest Workers cannot issue or execute them. No separate `--admin-authorized` flag or per-command owner prompt exists.

Security requirements are mandatory: authenticated/encrypted transport, Controller-signed task envelope, NetworkID + target NodeID binding, bounded expiry, sequence/nonce replay protection, durable audit, protected/redacted output and a root-owned executor separated from the least-privilege network-facing daemon. No shared root password or unauthenticated public shell.

## 5. Current implementation truth

The audited main baseline is `22a5ae9c445009383e4c435a78976eabf17b2f87` (2026-12-11, V13 Phase-1 audit). The P0 source migration is implemented at that SHA: `ToSVersion = tos-2026-12-10`, the one-invocation installer with transactional rollback, the signed/encrypted full-root admin channel with the root-owned executor, and mandatory controller+node (`NodeActive=1`). CI on that SHA was red at the Race step (control-fixture TempDir shutdown race) and is fixed by the V13 Phase-2 commit; the `v1.5.0-beta.1` release chain is still UNPUBLISHED (pinned everywhere; the operator must cut and sign the release on VPS-0), and the live VPS-0/VPS-1 hosts still run the pre-P0 deployment until the Phase-5 read-only verification and the operator-authorized rollout. See `report/2026-12-11-v13-phase1-documentation-audit.md`.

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
