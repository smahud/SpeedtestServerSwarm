# Documentation Reconciliation — 2026-12-10

**Repository:** smahud/SpeedtestServerSwarm  
**Branch:** docs/operator-architecture-reconciliation-2026-12-09  
**PR:** #13 (Draft; do not merge as fully complete until CI and owner review)  
**Scope:** Architecture and documentation reconciliation only. No Go/TypeScript/shell source, VPS, UAEG, DNS or Cloudflare resource was changed by this pass.

## 1. Binding operator decisions

The full immutable design is in docs/architecture/OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md. The active product contract is CONTRACT.md.

1. INSTALL + explicit acceptance of the complete ToS automatically joins every project installation to the configured Swarm NetworkID. DECLINE = DO NOT INSTALL. No per-node manual approval or permanent standalone project install.
2. Master Controller on VPS-0 has full root-equivalent remote administrative authority over every accepted member, disclosed and accepted during installation.
3. VPS-0 is Controller + native node and counts once.
4. VPS-1 is registered official Ookla F-Node (Server ID 75239) + native node + initial Cloudflare Guest provisioner.
5. VPS-2 is not yet deployed with this project. Its install + accept automatically joins and begins Production Beta.
6. Every later project VPS/server automatically joins; F/STC/H hosting labels do not gate membership.
7. Guest is a shared signed metadata/discovery store-and-forward bridge for all nodes, not a Controller replica, root administrator or measurement proxy.
8. One unmodified official client session to VPS-1's registered endpoint must receive actual direct DL and UL payload from multiple physical nodes, with no mandatory single-node transit relay.
9. Architecture Constitution and Amendment are read-only without explicit dated operator permission.

## 2. Documents updated in this pass

### Active canonical documents rewritten or aligned
- CONTRACT.md — rewritten as the binding product contract, including current source gaps.
- README.md — rewritten as project overview and honest current state.
- SECURITY.md — rewritten with root-equivalent Controller threat model and safeguards.
- TERMS_OF_SERVICE.md — clarified as current source-bound tos-2026-11-29 only; not sufficient for new root scope.
- docs/policy/TERMS_OF_SERVICE_DRAFT_tos-2026-12-09.md — revised inactive draft now explicitly covers dedicated-host attestation, real DL/UL traffic and provider egress, metadata/Guest processing, and exact document digest binding.
- docs/policy/CONSENT_AND_TOS_REVIEW_2026-12-10.md — source-verified ToS/consent review and migration criteria.
- docs/policy/TERMS_OF_SERVICE_APPROVAL_2026-12-10.md and TERMS_OF_SERVICE_LOCK_2026-12-10.sha256 — operator approval and immutable exact-byte SHA-256 lock for P0.
- docs/architecture/architecture.md — rewritten three-plane system architecture.
- docs/architecture/roles-and-authority.md — rewritten membership and authority model.
- docs/architecture/controller-discovery.md — rewritten enrollment, P2P and Guest bridge protocol.
- docs/architecture/single-session-distribution.md — rewritten final physical acceptance procedure.
- docs/architecture/distributed-data-plane-research.md — updated candidate matrix and evidence limits.
- docs/architecture/feasibility.md — updated current feasibility verdict.
- docs/architecture/protocol-parity.md — separated protocol parity from physical distribution.
- docs/operations/runbook.md — rewritten safe operations and no-deploy boundaries.
- docs/operations/migration.md — rewritten migration path.
- docs/operations/vps0-gate.md — replaced historical plan with current acceptance gate.
- docs/operations/deployment-vps1.md — current target role and deployment gate added; historical deployment record preserved.
- docs/context/START_HERE.md — mandatory agent reading order and current execution prompt.
- docs/context/CURRENT_STATE.md — rewritten truthful checkpoint; previous body preserved separately.
- docs/context/MASTER_PROMPT_V11_CANONICAL_IMPLEMENTATION.md — new current next-agent execution prompt.
- .github/scripts/check_docs_contract.py, .github/workflows/ci.yml and docs/architecture/LOCKED_ARCHITECTURE.sha1 — active-document link/ToS/entrypoint/owner/hash guard now runs in CI.

### New audit and traceability artifacts
- docs/architecture/IMPLEMENTATION_GAP_REGISTER_2026-12-10.md — source-level gap register and implementation order.
- report/REQUIREMENT_TRACEABILITY_2026-12-10.md — current OPR-001..OPR-018 matrix.
- docs/context/DOCUMENTATION_AUDIT_MATRIX_2026-12-10.md — one-by-one classification of all 63 Markdown files in the branch tree.
- docs/context/CURRENT_STATE_HISTORY_2026-12-09.md — prior checkpoint preserved as history.

### Historical prompts/reports/research labelled
All earlier master prompts, handoffs, V4/V6/V7/V8/V9/V10 reports, readiness matrices, old traceability and research evidence are marked historical/superseded where they could otherwise be mistaken for current policy. Raw evidence and historical observations were preserved.

## 3. Source-level contradictions discovered

The current source still differs materially from the approved architecture:
- internal/swarm.ToSVersion is tos-2026-11-29.
- internal/consent records old dedicated-host and optional typed-admin consent.
- internal/control/api.go ordinary role=node admission is automatic after explicit consent/version, proof-of-possession, endpoint policy and durable write; privileged legacy roles still use roleGrants.
- Enrollment.Binder currently does not bind every consent/policy field required by the new protocol (including NetworkID and dedicated-host declaration); controller-side enrollment validation must be upgraded.
- cmd/speedtestserver/main.go still requires NodeActive=1 for VPS-0 native membership.
- installer/install-core.sh still documents manual NodeActive=1 and optional --admin-authorized.
- internal/swarm/maintenance.go and Controller admin route are typed-only, not root-equivalent host administration.
- guest/src/worker.ts handles Controller-signed discovery cache, not node-signed shared metadata or registration queue.
- installer/guest-provision.sh is manually invoked and uses a separate Controller Guest registration action.
- internal/native/distributor.go implements V8 ingress proxying; remote payload transits the ingress.
- V9 ECMP tests are lab evidence only; no physical multi-VPS direct DL+UL proof is present.

Exact source paths, current tests and required closure evidence are in IMPLEMENTATION_GAP_REGISTER_2026-12-10.md.

## 4. One-by-one audit conclusion

The branch tree contained 63 Markdown files at the audit checkpoint. Each was individually opened and classified in DOCUMENTATION_AUDIT_MATRIX_2026-12-10.md:
- active canonical docs were rewritten or explicitly aligned;
- locked architecture files were read and left untouched;
- historical prompts/reports/research were preserved and labelled;
- current ToS and inactive new ToS draft were separated;
- current implementation status and target behavior are stated separately.

The audit does not claim that every historical paragraph has been rewritten; historical documents intentionally retain original evidence. They are clearly marked as non-authoritative.

## 5. Remaining work before PR can be considered fully reconciled

1. Run an automated internal-link check across all Markdown files; fix any broken links.
2. The docs-contract guard now checks active links, targeted withdrawn-policy phrases, ToS/source version, START_HERE references, CODEOWNERS and locked-file hashes; branch protection requiring owner review remains outstanding.
3. The operator approved and froze the revised ToS, including dedicated-host policy, on 2026-12-10. Implement source consent migration only against the locked bytes and digest; do not edit the policy without explicit dated authorization.
4. Implement source consent migration, automatic VPS-0 Controller+node role, automatic member installer and remove divergent legacy install behavior.
5. Implement secure root-equivalent Controller management and full audit/revocation/recovery.
6. Implement node-signed Guest metadata bridge and automatic VPS-1 provisioning.
7. Validate VPS-1 project membership/Guest on the real host with explicit authorization.
8. Prove direct physical multi-node DL+UL distribution with one official client session.
9. Configure GitHub ruleset/branch protection requiring CODEOWNERS review. CODEOWNERS exists, but main protection was false and repository rulesets were empty at audit; the available connector did not expose write permission.
10. Check all mandatory CI jobs (including docs-contract) on the final exact branch head SHA and record results.

## 6. Honest status

**Documentation:** Core active docs aligned; 63 Markdown files classified; new audit matrix and current traceability created.  
**Implementation:** New requirements remain open as listed; this pass did not change source.  
**Consent:** ToS tos-2026-12-09 is approved/frozen as the P0 baseline with a CI-enforced SHA-256 lock; it remains NOT ACTIVE on hosts until source migration and fresh acceptance. Active source version remains tos-2026-11-29.  
**Governance:** CODEOWNERS added; technical branch protection not yet enforced.  
**CI:** A docs-contract job has been added. No green claim until every required job (docs-contract, build-test, scale-lab and v9-lab) completes successfully on the final exact SHA.  
**Production:** No VPS-2 deployment or Production Beta acceptance is claimed.

PR #13 must remain Draft until the internal-link audit, final CI, owner review and remaining documentation gates are complete. It must not be described as a source implementation or Production Beta completion.
