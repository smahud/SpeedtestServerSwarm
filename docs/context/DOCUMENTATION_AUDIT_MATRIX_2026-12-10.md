# Documentation Audit Matrix — 2026-12-10

**Repository:** smahud/SpeedtestServerSwarm  
**Branch:** docs/operator-architecture-reconciliation-2026-12-09  
**Scope:** The original one-by-one audit covered 63 Markdown files present before the audit matrix was created. The matrix itself and the subsequent consent/ToS review bring the current classified inventory to 65 Markdown files. The original 63 were individually opened, classified and checked against the operator-approved architecture; the two later files are separately recorded below. Active canonical documents were rewritten or explicitly reconciled; historical evidence was preserved and labelled; locked architecture files were not edited during this continuation.

## 1. Audit results

| # | Path | Classification | Audit result / action |
|---:|---|---|---|
| 1 | CONTRACT.md | Active binding contract | Rewritten end-to-end; automatic membership, root authority, roles, Guest, data plane, port/install/release gates and current source gaps aligned |
| 2 | README.md | Active project overview | Rewritten; topology, install model, current gaps and no-claim boundaries aligned |
| 3 | SECURITY.md | Active security policy | Rewritten; root-equivalent authority is a target, security controls and current source limitations distinguished |
| 4 | TERMS_OF_SERVICE.md | Active source-bound ToS | Rewritten to state tos-2026-11-29 is still source-bound and does not authorize new root scope |
| 5 | docs/architecture/ADR-001-language.md | Active historical decision record | Reviewed; Go decision remains compatible, no conflicting authority claims found |
| 6 | docs/architecture/ARCHITECTURE_CONSTITUTION.md | Locked canonical governance | Read-only; not edited in this continuation; points to binding amendment and reconciliation state |
| 7 | docs/architecture/IMPLEMENTATION_GAP_REGISTER_2026-12-10.md | Active implementation backlog | Created; source-level gaps, required closure evidence and sequencing recorded |
| 8 | docs/architecture/OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md | Locked canonical architecture | Read-only; not edited in this continuation; remains the complete operator-approved design |
| 9 | docs/architecture/architecture.md | Active architecture overview | Rewritten as three-plane architecture with target/current distinction |
| 10 | docs/architecture/controller-discovery.md | Active control-plane design | Rewritten for automatic membership, signed P2P state, shared Guest bridge and outage recovery |
| 11 | docs/architecture/distributed-data-plane-research.md | Active investigation | Rewritten with candidate matrix, V8/V9 evidence scope and physical acceptance protocol |
| 12 | docs/architecture/feasibility.md | Active feasibility verdict | Rewritten with explicit implementation/lab/physical status |
| 13 | docs/architecture/protocol-parity.md | Active protocol scope | Rewritten to separate protocol parity from distributed physical acceptance |
| 14 | docs/architecture/roles-and-authority.md | Active role/authority design | Rewritten; VPS-0/VPS-1/VPS-2 roles, automatic membership and full Controller authority aligned |
| 15 | docs/architecture/single-session-distribution.md | Active data-plane acceptance | Rewritten; V8 intermediate and direct physical DL+UL acceptance explicit |
| 16 | docs/context/CURRENT_STATE.md | Active living checkpoint | Rewritten; source and infrastructure facts distinguished from target |
| 17 | docs/context/CURRENT_STATE_HISTORY_2026-12-09.md | Historical checkpoint | Created to preserve the prior Current State body as dated evidence |
| 18 | docs/context/DOCUMENTATION_RECONCILIATION_2026-12-09.md | Active reconciliation report | Rewritten with this audit's completed work and remaining source/CI/governance gates |
| 19 | docs/context/ENTERPRISE_PRODUCTION_READINESS_TARGET_V4.md | Historical target | Historical/superseded banner; compatible quality gates preserved as reference only |
| 20 | docs/context/MASTER_PROMPT_SPEEDTESTSERVERSWARM_P2P_SELF_HEALING_V2.md | Historical prompt | Marked HISTORICAL/SUPERSEDED; do not execute |
| 21 | docs/context/MASTER_PROMPT_SPEEDTESTSERVERSWARM_V3_UNIFIED_COMPLETION.md | Historical prompt | Marked HISTORICAL/SUPERSEDED; do not execute |
| 22 | docs/context/MASTER_PROMPT_SPEEDTESTSERVERSWARM_V4_ENTERPRISE_READINESS.md | Historical prompt | Marked HISTORICAL/SUPERSEDED; do not execute |
| 23 | docs/context/MASTER_PROMPT_V10_PRODUCTION_BETA_VPS2.md | Historical execution prompt | Marked HISTORICAL/SUPERSEDED; its withdrawn root-authority and optional membership rules no longer govern |
| 24 | docs/context/MASTER_PROMPT_V11_CANONICAL_IMPLEMENTATION.md | Active next-session prompt | Created; mandatory reading, implementation phases, test/evidence discipline and no-deploy boundaries |
| 25 | docs/context/MASTER_PROMPT_V5_FINAL_PRODUCTION_BETA.md | Historical prompt | Marked HISTORICAL/SUPERSEDED; do not execute |
| 26 | docs/context/MASTER_PROMPT_V6A_DOCUMENTATION_AND_CI_STABILIZATION.md | Historical execution record | Marked HISTORICAL/SUPERSEDED; preserve old CI evidence only |
| 27 | docs/context/MASTER_PROMPT_V6_SWARM_BETA_COMPLETION.md | Historical prompt | Marked HISTORICAL/SUPERSEDED; do not execute |
| 28 | docs/context/MASTER_PROMPT_V7B_PRODUCTION_BETA_CLOSURE.md | Historical execution record | Marked HISTORICAL/SUPERSEDED; preserve evidence only |
| 29 | docs/context/MASTER_PROMPT_V7_CONTROLLER_ANCHOR_AND_VPS_VALIDATION.md | Historical prompt | Marked HISTORICAL/SUPERSEDED; do not execute |
| 30 | docs/context/MASTER_PROMPT_V9_TRUE_DISTRIBUTED_PAYLOAD.md | Historical execution prompt | Marked HISTORICAL/SUPERSEDED; current objective is defined by CONTRACT |
| 31 | docs/context/OPERATOR_MILESTONE_2026-12-01.md | Historical milestone | Marked historical baseline; not current authority |
| 32 | docs/context/PRODUCTION_BETA_VPS2_EXECUTION.md | Historical execution plan | Marked HISTORICAL/SUPERSEDED; VPS-2 remains undeployed |
| 33 | docs/context/SESSION_HANDOFF_2026-11-29_PHASEB.md | Historical handoff | Marked historical baseline; no active instructions |
| 34 | docs/context/START_HERE.md | Active mandatory entrypoint | Rewritten; points to Constitution, Amendment, Contract, V11, gap register and current traceability |
| 35 | docs/context/SpeedtestServerSwarm_AUDIT_HANDOFF_2026-11-29.md | Historical audit handoff | Marked historical baseline; no current implementation claims |
| 36 | docs/learning_module/SOURCES.md | Reference curation map | Updated; learning content explicitly non-authoritative and subordinate to current Contract |
| 37 | docs/operations/deployment-vps1.md | Historical deployment + current target gate | Added current role/membership/Guest deployment requirements; original deployment record retained as historical |
| 38 | docs/operations/migration.md | Active migration guide | Rewritten for automatic membership, VPS-0/VPS-1 roles, ToS migration and rollback |
| 39 | docs/operations/runbook.md | Active operations runbook | Rewritten for consent, membership, root management, Guest, outages, data plane and no-deploy limits |
| 40 | docs/operations/vps0-gate.md | Active VPS-0 acceptance gate | Rewritten; Controller + native node default and full root management gates explicit |
| 41 | docs/policy/TERMS_OF_SERVICE_DRAFT_tos-2026-12-09.md | Approved/frozen P0 policy baseline | Operator-approved on 2026-12-10, dedicated-host/no-mixed-workload retained, SHA-256 locked; NOT ACTIVE on hosts until source/installer migration and fresh acceptance |
| 42 | docs/research/2026-11-27-execution.md | Historical research record | Historical scope notice; no current authority |
| 43 | docs/research/adr001-bench.md | Historical benchmark evidence | Historical scope notice; Go benchmark decision remains referenced through ADR |
| 44 | docs/research/p0-feasibility.md | Historical feasibility research | Historical scope notice; superseded verdict is not current |
| 45 | docs/research/ssl-props/OFFICIAL_BINARY_SSL_EVIDENCE.md | Historical empirical protocol evidence | Historical scope notice; evidence limited to recorded binary/version |
| 46 | docs/research/test-evidence.md | Historical test evidence | Historical scope notice; PASS claims remain tied to original SHA/environment |
| 47 | docs/validation/swarm-baseline.md | Historical baseline audit | Historical point-in-time notice; not current status |
| 48 | report/2026-11-29-v4-phase-a.md | Historical execution evidence | Historical evidence banner added |
| 49 | report/2026-11-29-v4-phase-b.md | Historical execution evidence | Historical evidence banner added |
| 50 | report/2026-12-05-v6-beta-completion.md | Historical execution evidence | Historical evidence banner added |
| 51 | report/2026-12-06-v7b-continuation-controller-live.md | Historical live-host evidence | Historical evidence banner added; revalidate before operation |
| 52 | report/2026-12-06-v7b-execution.md | Historical execution evidence | Historical evidence banner; old ToS/typed admin status does not satisfy new design |
| 53 | report/2026-12-07-v10-execution.md | Historical execution evidence | Historical evidence banner; lab/official-client scope preserved |
| 54 | report/2026-12-07-v10b-production-beta-execution.md | Historical execution evidence | Historical evidence banner; V9 lab and VPS-1 campaign remain historical scope |
| 55 | report/2026-12-07-v8-single-session-distribution.md | Historical V8 evidence | Historical evidence banner; ingress relay is intermediate only |
| 56 | report/2026-12-07-v9-documentation-audit.md | Historical documentation audit | Historical evidence banner; its old matrix is not current authority |
| 57 | report/2026-12-07-v9-execution.md | Historical V9 evidence | Historical evidence banner; physical final target remains open |
| 58 | report/FINAL_SWARM_READINESS.md | Historical readiness report | Historical baseline notice; cannot be used as current production-ready proof |
| 59 | report/REQUIREMENT_TRACEABILITY.md | Historical requirement matrix | Historical traceability notice; current OPR matrix is separate |
| 60 | report/REQUIREMENT_TRACEABILITY_2026-12-10.md | Active current requirement matrix | Created with OPR-001..OPR-018 and exact source/test/evidence expectations |
| 61 | report/phase-a.md | Historical execution evidence | Historical evidence banner added |
| 62 | report/phase-b.md | Historical execution evidence | Historical evidence banner added |
| 63 | tests/fixtures/netgauge-transcript.md | Test fixture | Reviewed; fixture data only, no architecture authority |

| 64 | docs/context/DOCUMENTATION_AUDIT_MATRIX_2026-12-10.md | Active audit matrix | This file; enumerates and classifies the original 63 Markdown files present immediately before the matrix itself was added |
| 65 | docs/policy/CONSENT_AND_TOS_REVIEW_2026-12-10.md | Active policy/technical review | Source-verified consent gaps and P0 migration acceptance criteria |
| 66 | docs/policy/TERMS_OF_SERVICE_APPROVAL_2026-12-10.md | Active operator approval record | Explicit approval of frozen tos-2026-12-09 and implementation boundaries |
| 67 | docs/policy/TERMS_OF_SERVICE_LOCK_2026-12-10.sha256 | Non-Markdown policy lock | SHA-256 digest of the exact frozen ToS bytes, verified by CI |

## 2. Cross-document consistency conclusions

The active canonical set now uses one consistent target:
- automatic membership after install + explicit ToS acceptance;
- VPS-0 Controller + native node;
- VPS-1 registered F-Node + native node + initial Guest provisioner;
- VPS-2 not deployed yet; future Production Beta;
- all later project installations auto-join;
- full root-equivalent Controller authority with explicit fresh consent;
- shared node-signed Guest metadata bridge;
- direct multi-physical-node DL+UL in one official-client session without a single-node transit relay.

Current implementation status is stated separately. The active docs do not claim that the source already meets the new target.

## 3. Remaining items — documentation is not the same as implementation

1. Update source consent version and schema, installer ToS display and explicit fresh acceptance.
2. Remove NodeActive manual requirement from the VPS-0 target installer and make Controller + native node default.
3. Implement full root-equivalent Controller management with secure job protocol, audit, revocation and recovery.
4. Implement the shared node-signed Guest metadata bridge and VPS-1 automatic provisioning.
5. Implement Controller-offline registration queue and automatic synchronization.
6. Validate VPS-1 Swarm membership and Guest provisioning on the real host with explicit authorization.
7. Prove direct physical multi-node DL+UL distribution in one official-client session.
8. Add documentation consistency/link/ToS checks to CI.
9. Configure GitHub ruleset/branch protection for CODEOWNERS-protected architecture files. The available repository connection did not expose write permission for this setting; owner action is required.
10. Run all CI jobs on the final exact branch head and preserve the result.

## 4. Supporting non-Markdown governance controls

| Path | Purpose | Status |
|---|---|---|
| .github/CODEOWNERS | Assigns operator ownership to the Constitution, Amendment and lock manifest | Added; requires branch protection to enforce review |
| docs/architecture/LOCKED_ARCHITECTURE.sha1 | Pins Git blob hashes of the two read-only architecture files | Added; CI checks hashes |
| .github/scripts/check_docs_contract.py | Checks active-doc links, ToS/source version, required START_HERE references, CODEOWNERS and locked hashes | Added; targeted withdrawn-policy phrase detection included; broaden only if new contradictions justify it |
| .github/workflows/ci.yml | Runs the docs-contract check on push and pull request | Added; exact SHA CI result must pass |

## 5. Final audit verdict

**Documentation state:** Core active documents rewritten and cross-linked; the original 63 Markdown files were individually classified; the audit matrix, consent/ToS review and operator approval record bring the Markdown inventory to 66; the SHA-256 lock is an additional non-Markdown file; historical prompts/reports preserved and labelled.  
**Implementation state:** New architecture requirements remain open as listed in the gap register.  
**Governance state:** Textual read-only policy and CODEOWNERS exist; technical branch protection is not yet enforced.  
**CI state:** Must be checked against the final head SHA after all documentation commits.  
**Merge recommendation:** Keep PR #13 Draft until the final CI run and owner review; do not describe the repository as fully production-ready.
