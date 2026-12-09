# START HERE — Mandatory Agent Entry Point

**Current architecture authority:** [Architecture Constitution](../architecture/ARCHITECTURE_CONSTITUTION.md) and complete [Operator Architecture Amendment](../architecture/OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md).  
**Binding product contract:** [CONTRACT.md](../../CONTRACT.md).  
**Current implementation gaps:** [IMPLEMENTATION_GAP_REGISTER_2026-12-10.md](../architecture/IMPLEMENTATION_GAP_REGISTER_2026-12-10.md).  
**Current requirement matrix:** [REQUIREMENT_TRACEABILITY_2026-12-10.md](../../report/REQUIREMENT_TRACEABILITY_2026-12-10.md).  
**Current execution prompt:** [MASTER_PROMPT_V11_CANONICAL_IMPLEMENTATION.md](MASTER_PROMPT_V11_CANONICAL_IMPLEMENTATION.md).  
**Audit status:** [DOCUMENTATION_AUDIT_MATRIX_2026-12-10.md](DOCUMENTATION_AUDIT_MATRIX_2026-12-10.md).

No agent, developer, reviewer or automated task may begin repository changes before reading the mandatory documents below in full.

## 1. Mandatory reading order

1. docs/architecture/ARCHITECTURE_CONSTITUTION.md — read-only governance.
2. docs/architecture/OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md — complete binding architecture.
3. CONTRACT.md — binding product requirements and acceptance.
4. README.md — project overview and truthful current state.
5. SECURITY.md — threat model and root-equivalent management safeguards.
6. TERMS_OF_SERVICE.md — current source-bound version only.
7. docs/policy/TERMS_OF_SERVICE_DRAFT_tos-2026-12-09.md — draft for next version; NOT ACTIVE until operator sign-off and source/installer migration.
8. docs/policy/CONSENT_AND_TOS_REVIEW_2026-12-10.md — mandatory technical review, unresolved host-eligibility decision and consent implementation requirements.
9. docs/context/CURRENT_STATE.md — exact current repo, source and infrastructure facts.
10. docs/architecture/IMPLEMENTATION_GAP_REGISTER_2026-12-10.md — source-level gaps and closure evidence.
11. report/REQUIREMENT_TRACEABILITY_2026-12-10.md — current OPR requirement map.
12. All task-relevant architecture docs: architecture.md, roles-and-authority.md, controller-discovery.md, single-session-distribution.md, distributed-data-plane-research.md, feasibility.md and protocol-parity.md.
13. All task-relevant operations docs: runbook.md, migration.md, vps0-gate.md and deployment-vps1.md.
14. Relevant tests, reports, CI workflow and exact current GitHub checks.
15. docs/context/MASTER_PROMPT_V11_CANONICAL_IMPLEMENTATION.md for execution instructions.

Historical master prompts and reports are evidence only. They are not current instructions.

## 2. Binding project rules — do not reinterpret

- INSTALL + explicit acceptance of the complete ToS = automatic membership in the configured NetworkID. DECLINE = DO NOT INSTALL.
- No per-node manual approval, invitation acceptance, allow-list click or permanent standalone project installation.
- Controller outage creates MEMBER_PENDING_SYNC; node retries trusted Guest/peer paths and synchronizes automatically when connectivity returns.
- VPS-0 = Master Controller + native node, counted once.
- VPS-1 = registered official Ookla F-Node, Server ID 75239 + native node + initial Guest provisioner.
- VPS-2 is not deployed with this project; install + accept automatically joins and starts Production Beta.
- Every later project VPS/server install automatically joins; F/STC/H labels do not exclude membership.
- Master Controller on VPS-0 has full root-equivalent remote administrative authority over every accepted member, explicitly disclosed and accepted during install. It is not typed-maintenance-only.
- Cloudflare Guest is a shared signed metadata/discovery store-and-forward bridge; not Controller replica, root administrator or measurement proxy.
- Final measurement objective is one unmodified official client session to VPS-1's registered endpoint, with actual direct DL and UL payload from multiple physical nodes and no mandatory single-node transit relay.
- V8 ingress relay is intermediate only; V9 namespace/CI evidence is lab-only.
- Methods may change; approved outcomes and acceptance evidence may not be weakened.
- Source implementation, lab evidence, physical host evidence and operator acceptance must remain distinct.

## 3. Consent and root-management migration warning

The source still binds tos-2026-11-29. That version does not prove consent to the newly approved full root-equivalent Controller authority. The 2026-12-09 draft ToS is NOT ACTIVE. A new source version, consent schema, installer display, fresh acceptance and migration tests must be completed before release activation. Never silently reuse old consent.

## 4. Read-only architecture governance

Do not edit the Constitution or Amendment without explicit, dated operator permission in the active conversation. If code conflicts with them, fix code. If design change appears necessary, stop and submit a proposal. Do not make unilateral changes.

A textual read-only instruction is not technical immutability. CODEOWNERS exists, but GitHub branch protection/ruleset was not active at the audit baseline. Verify actual GitHub protection before claiming the documents are technically locked.

## 5. Work discipline

- Inspect exact main SHA, branch, PR, file tree, source, CI and live state before acting.
- Read every relevant document, not only search snippets or headers.
- Maintain requirement → design → source → test → evidence traceability.
- Do not change locked files without permission.
- Preserve historical reports; mark superseded prompts; do not rewrite history as new implementation.
- Never weaken tests, suppress failures or claim queued/skipped CI is green.
- No credentials, API tokens, private keys, operator bearer, root passwords or raw .env files in Git/reports/artifacts.
- No VPS-2 deployment, production VPS change, UAEG change, DNS change or Cloudflare resource change without explicit operator authorization.
- Keep changes minimal and avoid over-engineering.
- End every task with exact paths, commit SHA, tests/CI, evidence, remaining gaps and GO/NO-GO.

## 6. Current known gaps

- New ToS version and fresh consent migration are not implemented.
- VPS-0 still requires NodeActive=1 for native membership in source.
- Full root-equivalent Controller management is not implemented; current ops are typed-only.
- VPS-1 Swarm Agent membership and Guest provisioning are not proven.
- Guest currently caches Controller-signed discovery; full node-signed shared bridge is not implemented.
- V8 relays remote payload through ingress; V9 ECMP evidence is lab-only.
- Final physical direct multi-node DL+UL in one official-client session is not proven.
- GitHub architecture file technical protection is not enforced yet.

See the gap register for exact source paths, tests and required closure evidence. Do not claim documentation or production readiness is complete until the audit matrix and all acceptance gates are closed.
