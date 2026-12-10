# Final documentation reconciliation — SpeedtestServerSwarm P0

**Date:** 2026-12-10 (WIB)  
**Repository:** `smahud/SpeedtestServerSwarm`  
**Documentation branch:** `docs/p0-approved-host-authority-2026-12-10`  
**Pull Request:** [#14 — P0 fleet-wide Controller authority and ToS baseline](https://github.com/smahud/SpeedtestServerSwarm/pull/14)  
**Audited source baseline:** `main` at `172d9a75f788dc6c7d191a1b0d7ae13a9174fec2`  
**Binding ToS:** `tos-2026-12-10`  
**Architecture baseline:** Architecture Constitution v1.2 — operator-authorized and locked/read-only again  
**Verdict:** POLICY AND DOCUMENTATION RECONCILED; SOURCE IMPLEMENTATION AND LIVE ACCEPTANCE REMAIN OPEN

## 1. Purpose and scope

This report closes the documentation/policy reconciliation requested by the operator. It corrects the mistaken statement that Controller authority does not automatically apply to a VPS that is not yet a member or to another NetworkID. That statement was incompatible with the approved single-fleet design and has been removed from all active policy and implementation documents.

The audit covered all 60 Markdown files present in the repository tree on the documentation branch. The 17 canonical documents listed in §5 plus this final report were checked for relative Markdown links; no broken relative links were found. Dated prompts and execution reports that retain historical instructions have explicit historical/superseded banners and point to Constitution v1.2.

This was a documentation-only task. It did not modify application source, installer behavior, release artifacts or live infrastructure.

## 2. Final operator-approved policy — binding

### 2.1 One project fleet

- SpeedtestServerSwarm defines exactly one canonical NetworkID and one cooperative fleet.
- There is no multi-tenant, federation, standalone, independent-NetworkID or installed non-member VPS mode.
- Every VPS/server used by this project is a native Swarm member. Installation and membership are inseparable.
- NetworkID and NodeID are cryptographic identity and task-target checks. They are not an opt-in condition or an authority-scope carve-out.

### 2.2 Existing and future hosts

- VPS-0 and VPS-1 are the only pre-existing project development hosts.
- The operator explicitly approved and accepted all terms of ToS `tos-2026-12-10` for both VPS-0 and VPS-1 on 2026-12-10. This is explicit operator approval, not inferred consent from prior root access or from an old consent record.
- Preserve the existing NodeIDs of VPS-0 and VPS-1 and persist the approved current-version consent against those identities and the single canonical NetworkID. Do not prompt either host for a second ToS acceptance.
- VPS-0 is always Master Controller + native measurement node and is represented exactly once.
- VPS-1 remains the official Ookla F-Node (registered Server ID 75239); preserve its official identity/service while onboarding it as a native Swarm Node.
- VPS-2 is not deployed at this baseline. VPS-2 and every future project VPS must display the complete ToS and dedicated-host declaration before mutation and obtain explicit acceptance in the same installer invocation. Decline/cancel means no project installation remains.
- There are no other pre-existing project VPS or users at this baseline.

### 2.3 Dedicated-host requirement

Every project VPS is dedicated to OoklaServer and SpeedtestServerSwarm. Unrelated applications, tenants/customers, public services, benchmark jobs and competing workloads are prohibited. Only the OS and necessary administration, security, monitoring, backup and recovery infrastructure may coexist.

### 2.4 Full Controller root authority

The Master Controller has full root-level host-administration authority over every project VPS:
- VPS-0 itself, including safe self-administration and self-update;
- VPS-1;
- VPS-2 when deployed;
- every future project VPS/server.

The authority is not reduced to a closed typed-operation allowlist. OS/package updates, dependencies, project/OoklaServer installation and updates, configuration, systemd, firewall/network changes, diagnostics, repair, recovery, reboot and rollback are examples, not an exhaustive list. Arbitrary root-level commands/scripts are within the delegated host authority.

Only the Master Controller may originate privileged tasks. Ordinary peers and Guest Workers cannot create, authorize, delegate or execute host-admin authority. Cloudflare Guest Workers remain shared discovery-only metadata infrastructure.

The full authority must be secured with authenticated/encrypted transport, Controller-signed task envelopes, NetworkID + target NodeID binding, expiry, monotonic sequence/nonce replay protection, durable audit, protected/redacted output and a root-owned executor separated from the least-privilege network-facing daemon. These are security controls for full authority, not restrictions that reduce the authority.

ToS acceptance and permission to deploy changes on live infrastructure are separate. The existing VPS-0/VPS-1 ToS approval does not by itself authorize an agent to make an unapproved live deployment change.

### 2.5 Unchanged data-plane objective

The final V9 objective is unchanged: one unmodified official Ookla-client session and one registered logical endpoint, with actual DL and UL payload directly served by multiple physical nodes. No single node may become the mandatory transit bottleneck for other nodes. V8 remains intermediate until physical V9 acceptance passes. No custom client, synthetic traffic or fabricated results.

## 3. Canonical authority hierarchy

1. Explicit operator-approved decisions recorded in this report and the Operator Decision Baseline.
2. [Architecture Constitution v1.2](../docs/architecture/ARCHITECTURE_CONSTITUTION.md), operator-authorized and locked/read-only.
3. [CONTRACT.md](../CONTRACT.md), binding implementation contract.
4. [TERMS_OF_SERVICE.md](../TERMS_OF_SERVICE.md), `tos-2026-12-10`.
5. [START_HERE.md](../docs/context/START_HERE.md), mandatory entry point for every new agent.
6. README, SECURITY, roles/architecture docs, runbook, migration, CURRENT_STATE and requirement traceability.
7. Historical prompts and dated reports are evidence only; they do not override current policy.

## 4. Reconciliation outcomes

- Rewrote ToS `tos-2026-12-10` to apply to the entire single project fleet, record the explicit VPS-0/VPS-1 acceptance, define future-install acceptance, remove the non-member/other-NetworkID scope carve-out and state full root authority.
- Updated CONTRACT §0.2.2, identity/consent, installation and migration requirements to reflect the same fleet-wide authority and existing-host acceptance.
- Updated Architecture Constitution from v1.1 to operator-authorized v1.2. The amendment record states exactly what changed; the Constitution is locked/read-only again.
- Updated README, SECURITY, architecture overview, roles-and-authority, START_HERE, CURRENT_STATE, Operator Decision Baseline, V11 implementation mandate, runbook and migration guide.
- Updated P0 requirement traceability to include operator-approved existing-host consent, future same-invocation acceptance, full root authority on every project VPS, VPS-0 self-target administration and VPS-1 remote administration.
- Updated source-gap inventory so code migration does not prompt VPS-0/VPS-1 again and does not silently infer approval from the old consent record.
- Marked older V2–V10 prompts, old context handoffs and dated execution reports as historical/superseded. Their original evidence is preserved, but old ToS, typed-only, controller-only and two-stage installer instructions cannot be followed as current requirements.
- Updated the PR description to summarize the corrected policy and clearly separate documentation completion from code/deployment completion.

## 5. Canonical documents reconciled and link-checked

1. `TERMS_OF_SERVICE.md`
2. `CONTRACT.md`
3. `README.md`
4. `SECURITY.md`
5. `docs/architecture/ARCHITECTURE_CONSTITUTION.md` (v1.2)
6. `docs/architecture/roles-and-authority.md`
7. `docs/architecture/architecture.md`
8. `docs/context/START_HERE.md`
9. `docs/context/CURRENT_STATE.md`
10. `docs/context/OPERATOR_DECISION_BASELINE_2026-12-10.md`
11. `docs/context/MASTER_PROMPT_V11_P0_HOST_AUTHORITY.md`
12. `docs/operations/runbook.md`
13. `docs/operations/migration.md`
14. `report/REQUIREMENT_TRACEABILITY.md`
15. `report/2026-12-10-p0-policy-reconciliation.md`
16. `report/2026-12-10-p0-source-gap-inventory.md`

All relative Markdown links in these 17 canonical documents and this final report (18 documents checked in total) resolve to an existing repository path.

## 6. Source implementation gaps — explicitly not complete

The read-only audit of main SHA `172d9a75f788dc6c7d191a1b0d7ae13a9174fec2` confirmed that source still contains the previous implementation:
- `internal/swarm.ToSVersion` remains `tos-2026-11-29`;
- consent storage still contains the separate legacy `AdminAuthorized` concept and lacks the full current binding;
- installer remains config-first/two-invocation, with separate legacy flags;
- installer can still report pending-unenrolled success;
- production Controller can still be configured controller-only through legacy `NodeActive` behavior;
- maintenance remains a closed typed-operation set, not full root-level administration;
- secure authenticated/encrypted Controller-to-node transport and isolated privileged executor are not yet complete.

These are P0 implementation gaps. The documentation branch does not claim they are implemented. The source-gap inventory gives exact files, line locations, required changes and implementation order.

### Required implementation order

1. P0-A: set ToS version; preserve VPS-0/VPS-1 identities and persist operator-approved current-version consent without another prompt; require same-invocation acceptance for VPS-2/future installs.
2. P0-B: one-invocation installer for future hosts; dedicated-host preflight; automatic enrollment; fail-closed rollback; VPS-0 always Controller+Node.
3. P0-C: full Controller root authority on every project VPS, including VPS-0 self-administration and VPS-1 remote administration; signed/encrypted task channel; isolated root executor; audit and replay protection.
4. P0-D: Controller-managed OS/project updates, staged rollout, health checks, rollback, leave/revocation and recovery.
5. P0-E: full tests, security review, exact-SHA green CI, VPS-0/VPS-1 deployment acceptance and official-client V9 physical acceptance.

No credentials are stored in the repository. The operator will provide any required secrets separately in the future implementation session.

## 7. GitHub and validation status

- Pull Request: [#14](https://github.com/smahud/SpeedtestServerSwarm/pull/14)
- Branch: `docs/p0-approved-host-authority-2026-12-10`
- PR #14 remains OPEN and mergeable. The pre-V12 documentation head `84230bfc050e948345d4faa1f9174902e6145681` completed `build-test`, `scale-lab` and `v9-lab` successfully.
- Adding V12 and updating the mandatory entrypoints advanced the branch to `d9f6057d47f1b2b96d3ce7bde42fcb9df23f8619`; at the latest check, `build-test`, `scale-lab` and `v9-lab` were queued/in progress on that newer head. Recheck the final head after all documentation commits.
- Earlier intermediate commits had failures in an E2E daemon test and V9 C-1 lab; those were on earlier SHAs and are not the final-head verdict.
- Do not merge or claim CI-green until every required check on the final PR HEAD has completed successfully.

## 8. Deployment and production status

No VPS-0, VPS-1 or VPS-2 was modified. No UAEG, DNS, firewall, Ookla registration or Cloudflare production setting was changed. No source code or signed release was changed.

Documentation/policy reconciliation is complete on the branch. Source implementation, lab/real-host acceptance, new signed release and production readiness remain OPEN. The old `v1.4.0-beta.3` release is not a P0-compliant installer.

## 9. Handoff boundary

This report closes the policy/documentation reconciliation stage. The V12 handoff is now prepared in `docs/context/MASTER_PROMPT_V12_VPS0_VPS1_P0_IMPLEMENTATION.md`. The next agent must recheck PR #14 and exact-head CI, then follow V12. This does not authorize merging PR #14 or making live-host changes.

The next agent's implementation mandate is [MASTER_PROMPT_V12_VPS0_VPS1_P0_IMPLEMENTATION.md](../docs/context/MASTER_PROMPT_V12_VPS0_VPS1_P0_IMPLEMENTATION.md), based on Constitution v1.2, this report, Operator Decision Baseline, CONTRACT, ToS, START_HERE and the source-gap inventory. It must implement the approved requirements comprehensively on VPS-0 and VPS-1, preserve VPS-1's official Ookla identity/service, support VPS-0 self-administration, keep all project hosts in the single fleet, and prove every requirement with tests and exact-SHA CI before any production release or cutover.

**Final status: documentation and policy aligned; V12 execution handoff prepared; source implementation not yet complete; live infrastructure untouched.**
