# P0 policy reconciliation — 2026-12-10

**Repository:** `smahud/SpeedtestServerSwarm`  
**Audited base:** `main` at `172d9a75f788dc6c7d191a1b0d7ae13a9174fec2`  
**Branch:** `docs/p0-approved-host-authority-2026-12-10`  
**Scope:** documentation and policy reconciliation only  
**Status:** policy baseline approved; source implementation NOT YET P0-COMPLIANT

## 1. Operator decision applied

This update records the operator-approved P0 decisions from the project conversation history. No new confirmation was requested.

- Dedicated-host / no-mixed-workload is mandatory.
- VPS-0/VPS-1 are explicitly approved under the full current ToS by the operator; VPS-2 and future installs present the full ToS and require same-invocation acceptance or no installation.
- A successful production install automatically enrolls into the same NetworkID. No standalone, optional enrollment, manual per-node approval, controller-only production install or pending-unenrolled success.
- VPS-0 is always Controller+Node, represented once. VPS-1 is the existing official F-Node. VPS-0 and VPS-1 are the only existing project hosts and are explicitly accepted under `tos-2026-12-10` by the operator's 2026-12-10 decision; VPS-2 and future installations accept in the same invocation and automatically join.
- The approved ToS is `tos-2026-12-10`.
- Owner retains legal ownership but delegates full root-level administration to the Master Controller over every project VPS, including VPS-0 itself; there is no installed non-member host state.
- Controller administration includes OS/package updates, dependencies, project/OoklaServer updates, configuration, systemd, project-required firewall/network changes, diagnostics, repair, recovery, reboot, rollback and arbitrary root-level commands/scripts required for those tasks.
- No separate `--admin-authorized` flag or per-command owner prompt.
- Only the Controller may originate administrative tasks; peers and Guest Workers have no host-admin authority.
- Full authority over every project VPS must be secured by authenticated/encrypted transport, signed target-bound expiring tasks, replay protection, durable audit, protected output and a root-owned executor separated from the least-privilege daemon. NetworkID/NodeID are target checks, not scope carve-outs.
- Local leave disables the executor immediately, including offline; Controller revocation blocks new tasks and expires queued work.

## 2. Repository audit findings at base SHA

| File/area | Previous statement/behavior | P0 correction |
|---|---|---|
| `TERMS_OF_SERVICE.md` | `tos-2026-11-29`, optional typed administration, no general root access | Approved `tos-2026-12-10` for all project hosts; VPS-0/VPS-1 operator-approved without another prompt, future installs same-invocation consent; full fleet-wide Controller root authority |
| `CONTRACT.md §0.2.2` | Controller restricted to typed operations; root authority withdrawn | Full Controller host administration is mandatory P0 |
| `CONTRACT.md §1` | Controller-only production role allowed; NodeActive optional | VPS-0 always Controller+Node |
| `CONTRACT.md §3/§5` | Legacy consent schema and typed-only maintenance | Persist operator-approved current ToS for existing VPS-0/VPS-1 without prompting; future installs accept in one invocation; secure full-root task channel |
| `CONTRACT.md §7` | Config-first, two-invocation install; optional admin flag | One-invocation consent, dedicated-host preflight, auto-enrollment and rollback |
| `README.md` | Old install and optional `--admin-authorized` instructions | P0 install flow and release HOLD |
| `ARCHITECTURE_CONSTITUTION.md` v1.1 | Read-only baseline prohibited root authority and over-restricted scope | Operator-authorized v1.2 amendment applies ToS to VPS-0/VPS-1 and full root authority to the entire project fleet; locked again |
| Roles/architecture docs | Typed-only maintenance and old ToS | Controller root authority, dedicated host and automatic install membership |
| Runbook/security | General OS admin outside Swarm; no arbitrary commands | Secure Controller root task channel, executor isolation, audit and revocation |
| START_HERE/CURRENT_STATE | V10 instructions and old F32/T21 withdrawal treated as current | V11 P0 baseline is current; V10 and earlier are historical |
| Traceability | T21/F32 marked withdrawn | Historical withdrawal is superseded; new P0 acceptance IDs are added |

Older master prompts are retained as dated evidence but receive a clear historical/superseded banner so they cannot be mistaken for current execution instructions.

## 3. Important source mismatch — no false completion claim

At the audited base SHA, source still uses:
- `internal/swarm.ToSVersion = tos-2026-11-29`;
- configuration-first/two-invocation installer behavior;
- separate `--accept-terms` continuation and optional `--admin-authorized`;
- bounded typed maintenance `drain|resume|restart|repair|diagnostic`;
- legacy optional `NodeActive` controller-only production behavior.

The documentation update does NOT change these source behaviors. They are explicit P0 coding tasks. Do not enable full root administration in a production release until authenticated/encrypted transport, signed target-bound tasks, replay/expiry defense, durable audit, secret redaction, privileged executor isolation, leave/revocation and all tests are implemented.

The old `tos-2026-11-29` record alone is not approval. The operator explicitly approved `tos-2026-12-10` for VPS-0 and VPS-1; implementation must persist that accepted version against their existing NodeIDs without a second prompt. No other pre-existing project VPS/user exists. VPS-2 and future installs explicitly accept in the same invocation.

## 4. Changed documentation

This policy reconciliation updates:
- `TERMS_OF_SERVICE.md`
- `CONTRACT.md`
- `README.md`
- `SECURITY.md`
- `docs/architecture/ARCHITECTURE_CONSTITUTION.md` (authorized v1.2 amendment)
- `docs/architecture/roles-and-authority.md`
- `docs/architecture/architecture.md`
- `docs/operations/runbook.md`
- `docs/context/START_HERE.md`
- `docs/context/CURRENT_STATE.md`
- `report/REQUIREMENT_TRACEABILITY.md`
- historical master-prompt banners under `docs/context/`
- new `docs/context/OPERATOR_DECISION_BASELINE_2026-12-10.md`
- new `docs/context/MASTER_PROMPT_V11_P0_HOST_AUTHORITY.md`
- new `report/2026-12-10-p0-source-gap-inventory.md` with exact source paths and line-level findings
- new `report/2026-12-10-p0-final-documentation-reconciliation.md` with the final end-to-end policy, document audit, implementation gaps and handoff boundary

## 5. Validation and remaining gates

Documentation consistency checks must verify that canonical active docs contain `tos-2026-12-10`, describe same-invocation consent and automatic membership, describe full Controller root authority and its security boundary, and do not treat old F32/T21 withdrawal as current policy. Historical documents may retain old content only when explicitly marked historical.

No source tests or live infrastructure operations were run in this documentation-only phase. GitHub Actions must be checked on the exact documentation commit. P0 source implementation, secure privileged administration, installer migration, signed release, VPS-0/VPS-1 migration and VPS-2 deployment remain OPEN.

**No claim of P0 implementation, production readiness or live-host change is made by this report.**
