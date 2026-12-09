# Documentation reconciliation report — 2026-12-09

**Branch:** docs/operator-architecture-reconciliation-2026-12-09  
**Base:** main at 172d9a75f788dc6c7d191a1b0d7ae13a9174fec2  
**Status:** PARTIAL RECONCILIATION — NOT READY TO CLAIM ZERO CONTRADICTIONS  
**Scope:** Documentation and historical-document governance only. No Go, TypeScript, shell installer, environment template, live VPS, DNS, Cloudflare resource or credential was changed.

## 1. Binding operator decisions

The complete binding design is in [OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md](../architecture/OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md). It supersedes conflicting older text.

1. INSTALL + explicit acceptance of ToS = automatic Swarm membership. Decline = do not install. There is no per-node manual approval or permanent standalone/external-backend mode.
2. Controller has full root-equivalent remote administrative authority over every accepted member, disclosed and accepted at installation. This includes OS and project updates, configuration/network/firewall repair, service management, diagnosis, rollback, and owner-assisted manual administration. It must be securely authenticated, audited, revocable and recoverable.
3. VPS-0 is Master Controller + native Swarm node (one member).
4. VPS-1 is official Ookla F-Node (Server ID 75239) + native Swarm node + initial Cloudflare Guest provisioner.
5. VPS-2 is not yet deployed with this project; installing/accepting it automatically makes it a member and begins Production Beta.
6. Every subsequent project VPS/server installation follows the same automatic membership rule.
7. Cloudflare Guest is a shared, signed metadata/discovery store-and-forward bridge for all nodes. It is not a root administrator, Controller replica or measurement payload proxy.
8. The final data-plane goal is one unmodified official-client session to the registered VPS-1 endpoint, with actual direct DL and UL payload contributed by multiple physical nodes and no mandatory single-node transit relay.
9. Methods are flexible; final behavior and acceptance evidence are not.
10. The Architecture Constitution and this amendment are operator-controlled read-only documents. No agent may edit them without explicit operator permission.

## 2. Changes made on this branch

A binding amendment was added:
- docs/architecture/OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md

Precedence notices were added to:
- CONTRACT.md
- README.md
- SECURITY.md
- TERMS_OF_SERVICE.md
- docs/architecture/ARCHITECTURE_CONSTITUTION.md
- docs/context/START_HERE.md
- docs/context/CURRENT_STATE.md
- docs/architecture/architecture.md
- docs/architecture/controller-discovery.md
- docs/architecture/roles-and-authority.md
- docs/architecture/single-session-distribution.md
- docs/architecture/distributed-data-plane-research.md
- docs/architecture/feasibility.md
- docs/architecture/protocol-parity.md
- docs/context/MASTER_PROMPT_V10_PRODUCTION_BETA_VPS2.md
- docs/operations/runbook.md
- docs/operations/deployment-vps1.md
- docs/operations/migration.md
- docs/operations/vps0-gate.md
- report/REQUIREMENT_TRACEABILITY.md

Historical/superseded notices were added to:
- docs/context/MASTER_PROMPT_SPEEDTESTSERVERSWARM_P2P_SELF_HEALING_V2.md
- docs/context/MASTER_PROMPT_SPEEDTESTSERVERSWARM_V3_UNIFIED_COMPLETION.md
- docs/context/MASTER_PROMPT_SPEEDTESTSERVERSWARM_V4_ENTERPRISE_READINESS.md
- docs/context/MASTER_PROMPT_V5_FINAL_PRODUCTION_BETA.md
- docs/context/MASTER_PROMPT_V6_SWARM_BETA_COMPLETION.md
- docs/context/MASTER_PROMPT_V6A_DOCUMENTATION_AND_CI_STABILIZATION.md
- docs/context/MASTER_PROMPT_V7_CONTROLLER_ANCHOR_AND_VPS_VALIDATION.md
- docs/context/MASTER_PROMPT_V7B_PRODUCTION_BETA_CLOSURE.md
- docs/context/MASTER_PROMPT_V9_TRUE_DISTRIBUTED_PAYLOAD.md
- docs/context/PRODUCTION_BETA_VPS2_EXECUTION.md
- docs/context/ENTERPRISE_PRODUCTION_READINESS_TARGET_V4.md
- docs/context/SESSION_HANDOFF_2026-11-29_PHASEB.md
- docs/context/SpeedtestServerSwarm_AUDIT_HANDOFF_2026-11-29.md
- docs/context/OPERATOR_MILESTONE_2026-12-01.md
- report/FINAL_SWARM_READINESS.md

Historical evidence/research scope notices were added to:
- report/2026-12-06-v7b-execution.md
- report/2026-12-07-v10-execution.md
- report/2026-12-07-v10b-production-beta-execution.md
- report/2026-12-07-v8-single-session-distribution.md
- report/2026-12-07-v9-execution.md
- docs/research/2026-11-27-execution.md
- docs/research/adr001-bench.md
- docs/research/p0-feasibility.md
- docs/research/test-evidence.md
- docs/validation/swarm-baseline.md

## 3. Critical source contradictions found during audit

The previous main-branch docs contain explicit contradictions, not merely missing context:
- CONTRACT §0.2.2 withdraws root-equivalent authority and limits Controller to optional typed maintenance.
- CONTRACT §0.3 describes Guest deployment as optional/cache-only and denies membership/administrative authority.
- README describes VPS-1 as a reference and optional Guest.
- SECURITY.md prohibits Controller OS-root access and says typed maintenance only.
- TERMS_OF_SERVICE.md describes bounded service maintenance, optional separate admin consent and no general root access.
- START_HERE.md repeats withdrawn F32/T21 root-equivalent authority and manual/limited administration.
- CURRENT_STATE.md repeats that same withdrawn model.
- architecture.md and roles-and-authority.md describe Controller as typed-maintenance-only.
- single-session-distribution.md still records the V8 VPS-0 ingress + VPS-1 static backend test as the active execution recipe.
- VPS-1 deployment and historical beta execution instructions describe VPS-1 as read-only/external.
- old master prompts contain contradictory membership and administration requirements.

The new amendment is the binding correction. The notices prevent old passages from being treated as current policy, but they do not by themselves rewrite every contradictory paragraph.

## 4. Work still required before claiming full reconciliation

This branch must NOT be described as a complete line-by-line zero-contradiction reconciliation until the following are completed:

1. Rewrite CONTRACT sections 0.2.2, 0.3, enrollment, ToS/consent, administrative authority, lifecycle, security and acceptance criteria so the amendment is integrated into the contract body rather than only referenced by a banner.
2. Rewrite README's topology, membership, Controller authority, Guest behavior, install UX and current-state summary.
3. Rewrite SECURITY.md to specify the privileged management threat model and mandatory controls without denying root authority.
4. Publish a new ToS version covering automatic membership and full root-equivalent Controller authority. The currently source-matched ToS version is old; do not claim existing consent covers this material expansion. Update consent version constants and installer prompts in a separate implementation task before release.
5. Rewrite all architecture documents in full, especially roles-and-authority, controller-discovery, architecture, data-plane and single-session distribution.
6. Rewrite START_HERE and CURRENT_STATE as the mandatory handoff for future agents; correct links to the amendment.
7. Rewrite the VPS-1 deployment and runbook to migrate/operate VPS-1 as a native member and Guest provisioner without harming its existing Ookla service or UAEG.
8. Rewrite traceability so automatic membership, full root management, Guest bridge and direct physical payload have explicit IDs, tests and evidence.
9. Audit every remaining Markdown document and every operationally relevant config/template/script comment. Historical records must be labelled, not rewritten as false history.
10. Add a dedicated reconciliation CI check that detects contradictory forbidden phrases in active docs and verifies the architecture lock files are unchanged without operator authorization.
11. Configure GitHub CODEOWNERS/ruleset/branch protection for the two locked files. Repository main branch was observed unprotected at the time of audit; this branch does not claim technical lock enforcement.
12. Run all mandatory CI workflows on the final documentation commit SHA and report exact results.

## 5. Consent/version migration warning

The current source-matched ToS version found in repository history is tos-2026-11-29. The new operator decision materially expands Controller authority to full root-equivalent host administration. Documentation must not pretend old consent already accepted this new scope. The next implementation/release must introduce a new ToS version, show the complete scope before install, require fresh explicit acceptance, and test refusal/acceptance/idempotency/revocation. Until that is implemented and accepted, the newly approved root-management requirement is a binding target but not a proven live capability.

## 6. Data-plane proof warning

V8's old VPS-0 ingress-relay evidence is intermediate and does not meet the final no-single-node-transit requirement. Existing ECMP namespace/CI evidence is lab evidence only. The final proof must use the official client, VPS-1's registered hostname and Server ID, and independent physical counters on at least two nodes in both DL and UL directions.

## 7. Read-only governance warning

The amendment and Architecture Constitution contain explicit read-only instructions. At audit time, GitHub main branch reported protected=false and required status checks disabled. No CODEOWNERS/ruleset/branch protection was configured by this change. Technical enforcement remains an operator/repository-administration task. Do not claim that the files are technically immutable yet.

## 8. Verification status

This branch has not yet been merged. No source code or runtime deployment was changed. CI status for the final branch head must be fetched after all edits. The reconciliation status remains PARTIAL until every item in §4 is completed and reviewed.
