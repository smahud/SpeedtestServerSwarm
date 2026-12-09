# START HERE — mandatory agent entrypoint

**Current architecture authority:** [Architecture Constitution](../architecture/ARCHITECTURE_CONSTITUTION.md) and the complete [Operator Architecture Amendment 2026-12-09](../architecture/OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md).  
**Reconciliation status:** PARTIAL; see [Documentation Reconciliation Report](DOCUMENTATION_RECONCILIATION_2026-12-09.md).  
**Rule:** Do not begin code, configuration, deployment, review or prompt work until the required documents below have been read in full.

## 1. Mandatory reading order

1. [Architecture Constitution](../architecture/ARCHITECTURE_CONSTITUTION.md) — read-only governance.
2. [Operator Architecture Amendment 2026-12-09](../architecture/OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md) — complete binding end-to-end architecture and correction to older contradictory decisions.
3. [CONTRACT.md](../../CONTRACT.md) — product and acceptance contract. The amendment overrides conflicting legacy paragraphs until the line-by-line reconciliation is complete.
4. [README.md](../../README.md) — product, installation and operator overview.
5. [SECURITY.md](../../SECURITY.md) and [TERMS_OF_SERVICE.md](../../TERMS_OF_SERVICE.md) — consent and full root-equivalent Controller authority. Do not claim old ToS consent covers the newly expanded scope.
6. [CURRENT_STATE.md](CURRENT_STATE.md) — current repository, deployment and evidence status; distinguish design from implementation.
7. All relevant architecture documents: [architecture](../architecture/architecture.md), [roles and authority](../architecture/roles-and-authority.md), [controller discovery](../architecture/controller-discovery.md), [single-session distribution](../architecture/single-session-distribution.md), [distributed data-plane research](../architecture/distributed-data-plane-research.md), [feasibility](../architecture/feasibility.md), [protocol parity](../architecture/protocol-parity.md).
8. All relevant operations documents: [runbook](../operations/runbook.md), [VPS-1 deployment](../operations/deployment-vps1.md), [migration](../operations/migration.md), [VPS-0 gate](../operations/vps0-gate.md).
9. [Requirement traceability](../../report/REQUIREMENT_TRACEABILITY.md), [final readiness history](../../report/FINAL_SWARM_READINESS.md), and exact execution reports relevant to the task.
10. Historical master prompts only for history. They are not current instructions unless explicitly re-issued by the operator.

## 2. Binding project rules — do not reinterpret

- INSTALL + explicit acceptance of the complete ToS = automatic membership in the configured Swarm NetworkID. DECLINE = DO NOT INSTALL. No per-node manual approval, invitation acceptance or permanent standalone/external-backend-only project install.
- Every accepted project installation runs the native Swarm node/agent and automatically registers using durable identity and proof-of-possession. Connectivity outages cause pending synchronization/retry, not a manual approval queue.
- Master Controller on VPS-0 has full root-equivalent remote administrative authority over every accepted member, disclosed and accepted during installation. It includes OS/system updates, project updates, repair, configuration, network/firewall, service management, diagnosis, rollback and owner-assisted manual administration. It is not typed-maintenance-only.
- VPS-0 = Controller + native node, counted once.
- VPS-1 = registered official Ookla F-Node (Server ID 75239) + native node + initial Cloudflare Guest provisioner. VPS-1 is not an external/static/read-only backend.
- VPS-2 is not yet deployed with this project. Its install + accept automatically makes it a member and begins Production Beta.
- Every later project VPS/server installation automatically joins.
- Cloudflare Guest is a shared signed metadata/discovery store-and-forward bridge for all members. It is not a Controller replica, root administrator or measurement payload proxy.
- The final objective is one unmodified official-client session to VPS-1's registered endpoint, with actual direct DL and UL payload served by multiple physical nodes and no mandatory single-node payload transit relay.
- Method is flexible; final outcome is not. Never relabel V8 ingress relay, namespace simulation or separate sessions as final physical acceptance.
- Do not claim implementation or acceptance from architecture prose. Use exact SHA, environment and independent evidence.

## 3. Consent and root-management migration warning

The source-matched older ToS version does not prove that an owner accepted the newly approved full root-equivalent Controller authority. A new ToS version and source/installer consent migration are required before a release can claim this requirement is implemented. Never silently reuse old consent. See the amendment and reconciliation report.

## 4. Read-only architecture governance

No agent may edit the Constitution or Amendment without explicit dated operator approval. If code conflicts with them, fix code. If a design change appears necessary, stop and submit a proposal. Do not make unilateral architecture changes. Textual read-only policy must be backed by GitHub CODEOWNERS/rulesets/branch protection; verify the actual settings before claiming technical protection.

## 5. Work discipline

- Inspect the exact current main SHA and all relevant source/docs before acting.
- Maintain a requirement-to-code-to-test-to-evidence trace.
- Make small, reviewable changes; do not over-engineer.
- Never weaken tests, suppress failures, or use continue-on-error.
- Every pushed commit must run all mandatory workflows; inspect checks for the exact SHA.
- Preserve historical evidence as history and label superseded instructions; never rewrite past results as if new features already existed.
- Do not deploy VPS-2 or alter production VPS/UAEG/DNS/Cloudflare resources unless the operator explicitly authorizes that operation.
- Do not put credentials, private keys, tokens, raw env files or sensitive host data in Git or reports.
- End every task with exact files, changes, commit SHA, CI results, remaining blockers and next action.

## 6. Reconciliation is not yet complete

The current branch contains the binding amendment and precedence notices, but several older document bodies still contain contradictory paragraphs. The reconciliation report lists every known critical conflict and remaining line-by-line task. Do not claim documentation is fully aligned until those tasks are completed and verified.
