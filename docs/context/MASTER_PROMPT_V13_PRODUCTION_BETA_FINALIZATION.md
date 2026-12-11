# MASTER PROMPT V13 — PRODUCTION BETA FINALIZATION
## OoklaServer Swarm | Documentation-First | P0 Security | VPS-0/VPS-1 Production | VPS2 Deployment Ready

**Repository:** `https://github.com/smahud/SpeedtestServerSwarm`

**Starting audit baseline:** `main` — `22a5ae9c445009383e4c435a78976eabf17b2f87`

**Previous implementation:** V12

**Mission:** Complete all remaining implementation, security, reliability, documentation and acceptance requirements until the project reaches production-beta readiness.

---

# 1. YOUR ROLE AND RESPONSIBILITY

You are the principal engineer, security engineer, infrastructure engineer and release owner responsible for finalizing OoklaServer Swarm.

This is an existing project with previously approved architecture, requirements, policies and implementation decisions.

You are NOT authorized to redesign the project according to your personal preferences.

Your primary responsibility is to:
1. Understand the complete approved architecture.
2. Read and reconcile all relevant documentation.
3. Identify every deviation between documentation and implementation.
4. Correct the implementation without violating approved concepts.
5. Prove every critical requirement through automated and real-world testing.
6. Prepare a reliable production-beta release.
7. Deliver an installer ready for VPS2.
8. Verify VPS-0 and VPS-1 production readiness.

**Documentation is the authority. Code must follow documentation, not the other way around.**

Do not start coding before completing the documentation audit.

# 2. NON-NEGOTIABLE DOCUMENTATION GOVERNANCE

## 2.1 Read everything first

Before making any changes:

- Fetch the latest `main`.
- Record the exact HEAD SHA.
- Enumerate the entire repository.
- Read every relevant document individually, not merely README summaries.
- Read all architecture documents, Constitution, V12, P0 requirements, ToS, contracts, security policies, operational documents, learning modules, test specifications and release procedures.
- Read relevant CI workflows and existing acceptance tests.
- Compare documents against each other and against the current source code.

At minimum, inspect:

- `README.md`
- `CONTRACT.md`
- `SECURITY.md`
- `TERMS_OF_SERVICE.md`
- `VERSION`
- All files under `docs/`
- All files under `report/`
- All learning modules and implementation guidance
- All installer documentation
- All test and acceptance specifications
- All `.github/workflows/` files

Do not assume that a document is irrelevant because it appears outdated or redundant.

Produce a complete documentation inventory with:
- File path.
- Document purpose.
- Authority level.
- Version or revision.
- Dependencies on other documents.
- Conflicts or outdated statements.
- Corresponding source-code implementation.
- Required action.

## 2.2 Documentation hierarchy

Classify documents into three groups.

**A. Canonical, approved and read-only**

This includes the approved Constitution, final architecture, V12/P0 concept, approved ToS revision, dedicated-host/no-mixed-workload decision and other explicitly frozen decisions.

These documents are binding.

DO NOT edit, rewrite, simplify, reinterpret or replace their requirements without explicit owner authorization.

**B. Binding technical contracts**

These define mandatory interfaces, protocols, security properties, operational behavior and acceptance conditions.

Implementation must comply with them.

If a proposed correction changes a normative requirement, stop and request authorization.

**C. Operational and implementation documentation**

These may be updated to accurately reflect implementation and test evidence.

Examples:
- README.
- Current state.
- Requirement traceability.
- Deployment procedures.
- Installation instructions.
- Release documentation.
- Test reports.
- Troubleshooting and runbooks.

Updates must never weaken or silently redefine canonical requirements.

## 2.3 Mandatory reconciliation

Create or update a comprehensive documentation reconciliation report.

For every requirement, record:

`REQUIREMENT → AUTHORITATIVE DOCUMENT → SOURCE CODE → AUTOMATED TEST → REAL-WORLD EVIDENCE → STATUS`

Use only these statuses:

- `PASS_REAL`
- `PASS_LAB`
- `IMPLEMENTED_NOT_VERIFIED`
- `PARTIAL`
- `NOT_IMPLEMENTED`
- `BLOCKED`
- `NOT_RUN`
- `FAIL`

Never promote PASS_LAB to PASS_REAL.

Never claim production readiness from documentation alone.

If documentation conflicts, preserve the approved decision and report the conflict before proceeding.

# 3. FINAL INFRASTRUCTURE TARGET

The final infrastructure must be understood as follows.

## VPS-0 — Primary Controller + Native Node

VPS-0 is the primary authority of the entire swarm.

Mandatory requirements:

- Controller and native Node roles active together.
- `NodeActive=1`.
- Automatically enrolled as a legitimate swarm member.
- Owns the Controller signing authority.
- Full root-level administration authority over every enrolled member.
- Can remotely execute arbitrary authorized administrative commands and scripts.
- Can update operating systems and project software.
- Can repair, diagnose and recover member nodes.
- Can manage lifecycle, configuration, service health and maintenance.
- Maintains durable node inventory and operational records.
- Maintains secure communication with all members.

Controller authority must not be reduced to a limited collection of predefined maintenance operations.

Full root authority is an intentional and approved architectural requirement.

However, the security boundary must ensure that only a legitimate, independently authenticated Controller/operator instruction can authorize root execution.

## VPS-1 — Production Node + Guest Discovery Fallback

VPS-1 must remain a legitimate official Ookla F-Node.

Mandatory requirements:

- Preserve its existing Ookla identity and registration.
- Preserve the official Ookla service functionality.
- Become a legitimate swarm member.
- Participate in distributed workload.
- Run the approved Cloudflare Worker Guest Discovery infrastructure.
- Provide discovery and connectivity assistance when VPS-0 is offline.
- Share node information, peer information, discovery information and Controller locator information with the swarm.
- Re-establish communication and synchronization when VPS-0 returns.

Cloudflare Worker is a discovery and connectivity bridge, not a replacement for the native Controller or a payload relay.

Do not break existing official Ookla functionality during migration.

## VPS2 — New Member and Deployment Target

VPS2 is the next installer deployment target.

It must:

- Use the official project installer.
- Obtain and verify the correct release.
- Display and require acceptance of the approved ToS.
- Refuse installation if the operator declines.
- Automatically enroll into the existing swarm after acceptance.
- Automatically become a legitimate member.
- Establish trusted communication with VPS-0.
- Discover peers through the approved discovery infrastructure.
- Receive its node identity and network configuration.
- Install and activate the privileged executor.
- Report its real operational status.
- Participate in distributed workload.

No additional manual membership approval after successful ToS acceptance.

**Installation and membership are inseparable. Accept and join, or decline and do not install.**

Before any live installation, verify that the canonical infrastructure inventory unambiguously distinguishes VPS2 from VPS-0. Do not silently conflate their identities.

# 4. ABSOLUTE ARCHITECTURAL REQUIREMENTS

These requirements must never be compromised.

## 4.1 Automatic membership

Every production installation of this project must become a swarm member.

There must be no silent standalone production installation path.

No optional mode that bypasses membership.

No hidden manual enrollment step after acceptance.

No node that receives the project installation but remains outside the swarm.

## 4.2 Dedicated host / no mixed workload

The approved dedicated-host policy is mandatory.

The installer must refuse installation when unrelated workloads violate the approved policy.

Do not create arbitrary allowlist overrides that effectively permit mixed workloads.

Existing approved Ookla services and explicitly documented system dependencies must be handled through the approved migration procedure.

Declining the ToS must not leave a partially installed project.

## 4.3 Full Controller authority

Preserve full root authority across enrolled members.

Do not replace the approved architecture with:
- A restricted sudo-only maintenance model.
- A small fixed command allowlist.
- Manual approval on every individual node for ordinary Controller administration.
- A model where the Controller can only update the application but not the operating system.
- A model where the Controller cannot perform emergency repairs.

Instead, secure the authorization and execution boundary.

## 4.4 Native client and distributed payload

The official Ookla client must remain unmodified.

The intended result is that one client session can be served by multiple nodes.

Both Download and Upload payload must be intelligently distributed.

Do not substitute the actual target with:
- Raw relay through one node.
- A single-node traffic proxy.
- A design that forwards all client payload through VPS-0.
- A design that merely distributes control-plane traffic.
- A simulation that does not prove actual payload distribution.

The final proof must establish that multiple physical nodes genuinely contribute to the same client test.

## 4.5 Swarm-wide awareness

Every member must be able to discover and exchange relevant information about:

- Other nodes.
- Node identity.
- Node health.
- Public endpoints.
- Network topology.
- Controller location.
- Guest Discovery.
- Membership status.
- Available workload capacity.
- Maintenance and update state.

VPS-1 Guest Discovery must provide the approved fallback behavior when VPS-0 is unavailable.

Do not replace this architecture with a controller-only discovery dependency.

# 5. KNOWN V12 AUDIT FINDINGS — MANDATORY CLOSURE

The following are findings from the previous repository audit. Recheck them against the latest HEAD before making corrections.

Do not assume they have already been fixed.

## 5.1 CRITICAL — Root executor signing oracle

Relevant files:
- `internal/executor/executor.go`
- `internal/executor/client.go`
- `installer/install-core.sh`

The previous implementation exposed a signing operation through the privileged executor interface.

The daemon's access to the executor socket created a potential path for compromised unprivileged daemon processes to request arbitrary root-signed tasks.

Required outcome:

- A compromised network-facing daemon cannot obtain arbitrary root authority.
- The executor independently validates the legitimacy of administrative authorization.
- No generic unauthenticated signing oracle.
- No ability to bypass operator authorization through local IPC.
- Controller remains capable of issuing arbitrary legitimate root commands.
- Remote and self-administration both work.
- Security tests explicitly attempt unauthorized task signing and execution.

Do not weaken full Controller authority to fix this vulnerability.

Fix the authorization boundary.

## 5.2 CRITICAL — Trust bootstrap

Relevant file:
- `installer/install-core.sh`

Previous implementation obtained the public key from the same discovery document whose signature was subsequently verified.

This is not sufficient as an independent trust establishment mechanism.

Required outcome:

- Production trust must originate from an independently verified trust anchor.
- Operator-provided trust anchors must be compared exactly.
- Key mismatch must fail closed.
- HTTP discovery must not be accepted as a secure production trust-bootstrap mechanism.
- TLS certificate verification must remain enabled.
- No insecure TLS bypass in production.
- Discovery signature, network identity, Controller identity and administrative public key must be validated.
- Trust rotation must be documented and tested.
- VPS-0 and VPS-1 must retain compatible trust relationships.

## 5.3 CRITICAL — Operator API transport security

Relevant files:
- `cmd/speedtestserver/main.go`
- `internal/control/api.go`
- `installer/install-core.sh`

All operator administrative interfaces must receive appropriate transport protection.

Bearer tokens must never be transmitted over plaintext HTTP.

Production administration must enforce:
- Verified TLS.
- Secure token handling.
- No tokens in URL parameters.
- No token leakage in logs.
- Authentication and authorization on every administrative route.
- Fail-closed behavior.

## 5.4 CRITICAL — Replay protection and durable audit

Relevant file:
- `internal/executor/executor.go`

Correct the following:
- Corrupt replay state must not silently reset sequence protection.
- Missing or unreadable critical durable state must fail closed where required.
- Audit write failures must not be silently ignored for security-critical operations.
- Task acceptance must be durable before execution.
- Replay state must survive restart and reboot.
- Duplicate requests must not execute the same task twice.
- Audit records must remain bounded, redacted and recoverable.

## 5.5 CRITICAL — Existing-host migration and consent

Relevant files:
- `internal/consent/consent.go`
- `installer/install-core.sh`

Restrict existing-host migration to the explicitly approved infrastructure identities and procedures.

The migration path must not become a general ToS bypass.

Consent records must be validated against:
- Node identity.
- Network identity.
- ToS version.
- Dedicated-host declaration.
- Approved provenance.
- Existing migration authorization.

Do not accept an incomplete or stale consent record as valid.

## 5.6 CRITICAL — Installer rollback

Relevant file:
- `installer/install-core.sh`

Previous rollback logic could stop existing services even when those services were running before the installation attempt.

Correct this.

Required behavior:

- Record the complete pre-install service state.
- Record files and configurations that already existed.
- Never delete or overwrite unrelated data.
- Never stop an existing service unnecessarily.
- Preserve the original service state on failure.
- Restore the previous configuration correctly.
- Restore the previous running state when rollback is required.
- Preserve existing node identity and membership.
- Make upgrade and first-install rollback distinguishable.
- Make rollback idempotent.

Test interrupted installation and failure at every meaningful installation stage.

## 5.7 VPS-1 official Ookla preservation

Verify:
- Existing binary and configuration.
- Existing official service.
- Existing port ownership.
- Existing registration and identity.
- Port 8080 compatibility.
- Project service integration.
- Migration and rollback behavior.

Do not assume that allowing an existing Ookla listener means the migration is safe.

Prove the final arrangement on the actual VPS-1 environment.

## 5.8 Reliability and concurrency

Review and fix all identified issues in:
- `internal/control/admintasks.go`
- `internal/executor/executor.go`
- `internal/admintask/admintask.go`

In particular:
- Shared task record mutation without consistent locking.
- Status polling concurrency.
- HTTP response body closure.
- Idempotency across retries.
- Incorrect success reporting when remote execution fails.
- Unbounded command output.
- Timeout and child-process cleanup.
- Durable state persistence.
- Audit consistency.

Use the race detector and targeted concurrency tests.

Do not treat a successful ordinary unit test as proof of concurrency safety.

# 6. INSTALLER AND RELEASE REQUIREMENTS

The final installer must be easy and deterministic.

The intended operator experience is:

1. Execute the official installation command.
2. Review the approved ToS.
3. Accept or decline.
4. If accepted, installation and enrollment proceed automatically.
5. If declined, installation does not proceed.
6. Verify final node status.

No complicated manual configuration for ordinary deployment.

The installer must:
- Detect supported OS and architecture.
- Perform dedicated-host preflight.
- Check required ports.
- Verify release authenticity.
- Validate configuration.
- Establish trust.
- Preserve existing approved identity when migrating.
- Install daemon and privileged executor.
- Configure correct systemd services.
- Enroll automatically.
- Verify actual membership.
- Verify service health.
- Produce a truthful final status.

## Release coherence

Previous audit found:
- `VERSION` contained `1.5.0-beta.1`.
- The corresponding `v1.5.0-beta.1` Git ref was missing.
- Installer launchers still referenced `v1.4.0-beta.3`.
- The installer core checksum pins needed reconciliation.

Recheck and fix the entire release chain.

The final release must have:
- One authoritative version.
- Matching daemon version.
- Matching installer release reference.
- Correct pinned installer-core SHA256.
- Signed release manifest.
- Verified binaries.
- Correct checksums.
- Reproducible release evidence.
- Complete release notes.
- Rollback instructions.

Do not publish a release with inconsistent version references.

# 7. REQUIRED TESTING AND ACCEPTANCE

All tests must run against the exact final release candidate commit.

## Gate A — Documentation

- All relevant documents read.
- Conflicts reconciled.
- Canonical documents unchanged unless authorized.
- Traceability complete.
- Implementation status accurate.
- Operational documentation updated.

## Gate B — Security

- Signing oracle attack rejected.
- Unauthorized local IPC rejected.
- Unauthorized remote task rejected.
- Invalid signature rejected.
- Wrong network rejected.
- Wrong target rejected.
- Expired task rejected.
- Replayed task rejected.
- Tampered discovery rejected.
- Wrong trust anchor rejected.
- Plaintext production admin transport rejected.
- Executor restart preserves replay protection.
- Critical audit failure handled safely.

## Gate C — Installer

Test at minimum:
- Fresh controller installation.
- Fresh node installation.
- Automatic enrollment.
- ToS acceptance.
- ToS decline.
- Invalid configuration.
- Controller unavailable.
- Invalid release signature.
- Invalid trust anchor.
- Dedicated-host violation.
- Port conflict.
- Interrupted installation.
- Rollback.
- Upgrade.
- Reinstallation.
- Existing identity preservation.
- Uninstall and local revocation.

No destructive installer test may be performed on production VPS-0 or VPS-1.

## Gate D — Controller and root authority

Prove:
- VPS-0 can administer itself.
- VPS-0 can remotely administer VPS-1.
- VPS-0 can remotely administer VPS2.
- OS update works.
- Project update works.
- Diagnostic and repair commands work.
- Command results are accurately reported.
- Restart does not lose task history.
- Controller offline behavior is correctly handled.
- Unauthorized actors cannot obtain root authority.

## Gate E — Swarm

Prove:
- All members have valid identities.
- All members share the same NetworkID.
- Automatic enrollment works.
- Node registry converges.
- Peer discovery works.
- Controller locator propagates.
- VPS-1 Guest Discovery works.
- VPS-0 outage does not permanently isolate discovery.
- VPS-0 recovery restores synchronization.
- Membership and revocation states are consistent.

## Gate F — V9 real distributed payload

This is a mandatory production-beta acceptance requirement.

Use the unmodified official Ookla client.

Prove using at least two physical member VPS nodes:

- One client session.
- Multiple nodes genuinely contributing to Download.
- Multiple nodes genuinely contributing to Upload.
- Per-node payload counters.
- NIC byte accounting.
- Correct traffic attribution.
- No single-node payload relay.
- No single node carrying all payload.
- Correct behavior during node failure.
- Correct recovery after node restoration.
- No regression to official client compatibility.

Lab network namespaces are supplementary evidence only.

The real physical acceptance test must be reported separately.

If the required physical test has not passed, the project cannot claim full production-beta acceptance.

# 8. CI AND GITHUB REQUIREMENTS

The previous audit baseline showed:

- `v9-lab`: PASS.
- `scale-lab`: PASS.
- `build-test`: FAIL at the Race step.
- Subsequent build-test steps were skipped.

The exact failure must be retrieved from GitHub Actions logs and fixed at its source.

Do not simply rerun until green without identifying the cause.

Mandatory:
- Build.
- Version coherence.
- Vet.
- Full unit tests.
- E2E.
- Race detector.
- Cross-build.
- Installer shell syntax.
- Installer tests.
- Updater tests.
- Guest Worker typecheck and runtime tests.
- Scale lab.
- V9 lab.
- Security acceptance tests.

All required workflows must pass on the exact final commit.

Check all branches, open PRs, stale implementation branches and release references.

Merge only changes that have been reviewed and tested.

Keep `main` clean and coherent.

No unresolved failing checks.

# 9. DOCUMENTATION DELIVERABLES

Update the operational documentation after implementation and testing.

At minimum:

1. `README.md`
2. `CONTRACT.md` where factual implementation mapping requires correction and without changing approved normative concepts.
3. `docs/context/CURRENT_STATE.md`
4. `report/REQUIREMENT_TRACEABILITY.md`
5. Complete P0 implementation audit.
6. Security assessment.
7. Installer acceptance report.
8. VPS-0 production verification report.
9. VPS-1 production verification report.
10. VPS2 deployment readiness report.
11. V9 real payload acceptance report.
12. CI acceptance report.
13. Release manifest and release notes.
14. Recovery and rollback runbook.
15. Operator installation and maintenance guide.

The reports must distinguish:
- Code implemented.
- Lab tested.
- Physical VPS tested.
- Production verified.
- Not yet verified.

Never alter the approved architecture merely to make a report appear complete.

# 10. LIVE INFRASTRUCTURE SAFETY

The owner will provide credentials separately in the agent session.

Never place credentials, API tokens, private keys or passwords in:
- Git.
- Documentation.
- Logs.
- Test artifacts.
- Commit messages.
- Public release artifacts.

Use secrets only through the approved secure mechanism.

For VPS-0 and VPS-1:

- Begin with read-only inspection.
- Verify actual installed version.
- Verify identity and membership.
- Verify official Ookla functionality.
- Verify service status.
- Verify executor status.
- Verify trust and consent.
- Verify Guest Discovery on VPS-1.
- Verify real network and workload status.

Do not perform destructive changes, OS upgrades, service replacement, identity regeneration, revocation or production migration without explicit owner authorization.

VPS2 must be prepared with a verified installer and exact deployment instructions.

Do not install it until explicitly authorized.

If an operation risks losing VPS-0 Controller availability or VPS-1 official F-Node registration, stop and report before execution.

# 11. EXECUTION STRATEGY

Work incrementally. No overengineering.

**Phase 1 — Documentation-first audit**

Read and reconcile all documents. Produce the documentation inventory, conflict report and implementation gap matrix.

Do not code before this phase is complete.

**Phase 2 — Critical security**

Fix root executor authorization, trust bootstrap, TLS, replay protection and audit durability.

**Phase 3 — Installer and consent**

Fix migration scope, dedicated-host enforcement, rollback, enrollment and existing-host preservation.

**Phase 4 — Lifecycle and reliability**

Fix concurrency, idempotency, update execution, status reporting and resource limits.

**Phase 5 — VPS-0/VPS-1 production verification**

Perform read-only inspection first. Correct any implementation gap using approved procedures.

**Phase 6 — VPS2 deployment readiness**

Build and verify the final installer, release artifacts and one-command deployment procedure.

**Phase 7 — Physical distributed payload acceptance**

Prove actual multi-node DL/UL distribution using the official client.

**Phase 8 — Final release**

Reconcile all documentation, run the entire CI suite, produce signed release artifacts and prepare the production-beta handover.

Each phase must have:
- Findings.
- Files changed.
- Test evidence.
- Remaining blockers.
- Completion status.

# 12. STRICT PROHIBITIONS

You must not:

1. Change approved architecture without permission.
2. Rewrite canonical concept documents.
3. Reduce Controller root authority.
4. Make membership optional after installation.
5. Permit production standalone mode.
6. Permit mixed unrelated workloads.
7. Modify the official Ookla client.
8. Replace distributed payload with a single-node relay.
9. Claim physical acceptance based on namespace simulations.
10. Claim CI-green while any required workflow fails.
11. Ignore security vulnerabilities because ordinary tests pass.
12. Delete existing node identity.
13. Break VPS-1 official F-Node functionality.
14. Deploy unverified code to VPS-0.
15. Execute destructive operations without authorization.
16. Add unnecessary infrastructure or rewrite working components without evidence.
17. Mark requirements PASS without corresponding evidence.
18. Change documentation to conceal an implementation gap.

When something is unclear, consult the authoritative documentation first. If still ambiguous, stop and ask the owner.

# 13. FINAL ACCEPTANCE CRITERIA

The mission is complete only when all the following are satisfied.

| Target | Mandatory result |
|---|---|
| Documentation | Fully reconciled and followed |
| Canonical concepts | Preserved |
| P0 security | All critical findings closed |
| Installer | Production-beta ready |
| Consent | Mandatory and correctly enforced |
| Membership | Automatic |
| Dedicated host | Enforced |
| VPS-0 | Production Controller + Node verified |
| VPS-1 | Production Node + official F-Node + Guest Discovery verified |
| VPS2 | Verified installer ready for deployment |
| Root authority | Full, secure and tested |
| OS/project updates | Working and recoverable |
| Swarm | Discovery and synchronization verified |
| V9 | Physical multi-node DL/UL acceptance passed |
| CI | All required workflows green |
| Release | Signed, consistent and reproducible |
| Documentation | Matches actual implementation and evidence |

The final outcome must be:

**VPS-0 and VPS-1: VERIFIED PRODUCTION STATUS.**

**VPS2: READY FOR AUTOMATED SWARM INSTALLATION.**

**REPOSITORY: PRODUCTION-BETA RELEASE READY.**

If a required physical test or production verification cannot be performed, report the exact blocker. Do not manufacture a PASS.

# 14. FINAL REPORT FORMAT

At completion, submit one comprehensive report containing:

1. Exact starting and final Git SHA.
2. Documentation files read and reconciliation result.
3. Canonical documents preserved.
4. All code changes and their purpose.
5. Security vulnerabilities found and corrected.
6. Installer behavior and test evidence.
7. VPS-0 actual status.
8. VPS-1 actual status.
9. VPS2 installer readiness and exact command.
10. V9 physical test evidence.
11. Complete GitHub Actions results.
12. Release version, tag and artifact verification.
13. Remaining risks, if any.
14. Final acceptance matrix.
15. Explicit GO or NO-GO decision.

Do not submit a superficial summary.

Provide actual evidence, file paths, commit references, test outputs and relevant logs.

---

# FINAL DIRECTIVE

The purpose of this assignment is to finish the already-approved OoklaServer Swarm architecture, not invent another architecture.

Documentation is mandatory and binding.

Every implementation must follow the approved documents.

Every claimed result must have evidence.

Security must protect the full Controller authority, not eliminate it.

The installer must be simple, automatic and reliable.

VPS-0 must remain the authoritative Controller.

VPS-1 must remain a functioning official Ookla F-Node and Guest Discovery fallback.

VPS2 must be ready to join automatically through the official installer.

The final data plane must genuinely distribute client Download and Upload payload across multiple physical nodes.

**Do not stop at a successful build. Do not stop at a successful lab. Finish the entire production-beta acceptance mission.**

Work carefully, preserve existing functionality, avoid overengineering and never deviate from approved documentation.