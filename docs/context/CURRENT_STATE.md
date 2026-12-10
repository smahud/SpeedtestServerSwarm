# CURRENT STATE — 2026-12-10

**Repository:** smahud/SpeedtestServerSwarm  
**Current architecture authority:** [Architecture Constitution](../architecture/ARCHITECTURE_CONSTITUTION.md) and [Operator Architecture Amendment](../architecture/OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md)  
**Binding contract:** [CONTRACT.md](../../CONTRACT.md)  
**Current requirement map:** [REQUIREMENT_TRACEABILITY_2026-12-10.md](../../report/REQUIREMENT_TRACEABILITY_2026-12-10.md)  
**Implementation gaps:** [IMPLEMENTATION_GAP_REGISTER_2026-12-10.md](../architecture/IMPLEMENTATION_GAP_REGISTER_2026-12-10.md)

## 1. Current work status

The documentation reconciliation continues on branch docs/operator-architecture-reconciliation-2026-12-09 and PR #13. The operator approved and froze ToS tos-2026-12-09 on 2026-12-10 for P0 implementation; the exact digest is recorded in docs/policy/APPROVED_TOS_BASELINE_2026-12-10.md. This does not activate the ToS. No Go source, TypeScript Worker, shell installer, live VPS, UAEG service, DNS record or Cloudflare resource has been changed by this documentation pass.

The 2026-12-09 operator-approved architecture is binding. The Constitution and Amendment are read-only absent explicit dated operator permission. On 2026-12-10 the operator approved and froze ToS version tos-2026-12-09, including dedicated-host/no-mixed-workload; its exact SHA-256 is recorded in docs/policy/TERMS_OF_SERVICE_LOCK_2026-12-10.sha256. The ToS is a P0 implementation baseline, not yet active on any host. The previous checkpoint is preserved at [CURRENT_STATE_HISTORY_2026-12-09.md](CURRENT_STATE_HISTORY_2026-12-09.md).

## 2. Binding architecture snapshot

- INSTALL + explicit acceptance of the complete ToS automatically makes every project installation a Swarm member. DECLINE = DO NOT INSTALL. No per-node manual approval or permanent standalone project mode.
- Master Controller on VPS-0 has full root-equivalent remote administrative authority over every accepted member, disclosed and accepted during install.
- VPS-0 = Controller + native node, counted once.
- VPS-1 = registered official Ookla F-Node, Server ID 75239, native node and initial Guest provisioner.
- VPS-2 has not been deployed with this project. Its install + accept automatically joins and starts Production Beta.
- Every later project VPS/server install automatically joins, regardless of F/STC/H hosting label.
- Cloudflare Guest is a shared signed metadata/discovery store-and-forward bridge. It is not a Controller replica, root administrator or measurement proxy.
- Final data-plane objective: one unmodified official client session to VPS-1's registered endpoint with actual direct DL and UL payload contributed by multiple physical nodes and no mandatory single-node transit relay.
- Methods are flexible; final behavior and acceptance evidence are not.

## 3. Source facts checked at the audit baseline

These are current repository source observations, not claims of target compliance:
- internal/swarm.ToSVersion remains tos-2026-11-29 until P0 consent migration is implemented; approved/frozen target is tos-2026-12-09.
- internal/consent stores explicit, identity-bound, versioned consent and a legacy AdminAuthorized flag; it does not bind NetworkID, exact ToS digest or authority scope. `cmd/speedtestserver/main.go` hard-codes DedicatedHost=true instead of obtaining a real owner attestation.
- ordinary role=node enrollment is automatically admitted after valid consent/version, proof-of-possession, endpoint policy and durable Controller registry write. Current Enrollment.Binder does not bind every consent/policy field (including NetworkID and dedicated-host declaration); the new protocol must close this gap.
- cmd/speedtestserver/main.go still requires NodeActive=1 to make the Controller a native node; absent/0 is Controller-only.
- installer/install-core.sh still documents manual NodeActive=1 and optional --admin-authorized; it creates workspace/state/templates before consent and only points to the ToS instead of displaying the full document.
- internal/swarm/maintenance.go and Controller admin ops implement typed drain/resume/restart/repair and diagnostic, not full root-equivalent administration.
- guest/src/worker.ts currently validates Controller-signed discovery records; it does not implement node-signed shared metadata exchange or queued registration.
- installer/guest-provision.sh is manually invoked and the current workflow includes a separate Controller Guest registration step.
- internal/native/distributor.go implements V8 ingress proxying; remote backend payload transits the ingress.
- tests/v9/ecmp-lab.sh and CI v9-lab provide lab evidence only, not production physical VPS acceptance.
- legacy install.sh has divergent consent and standalone behavior; stable intended entrypoints are install-controller.sh and install-node.sh.

## 4. Infrastructure facts — last recorded, must revalidate before action

- VPS-0 Controller was reported LIVE in the 2026-12-06/07 execution reports. V8 ingress distribution was also reported live as an intermediate relay. This is historical evidence, not a fresh check on 2026-12-10.
- VPS-1 has the existing official Ookla F-Node registration, directory Server ID 75239. Prior qualification was read-only and does not prove the project Swarm Agent is installed/enrolled or that VPS-1 provisions Guest.
- Cloudflare Guest trust pin/deployment was reported in the 2026-12-07 reports; current Worker health, KV binding, token custody and shared metadata behavior must be revalidated.
- VPS-2 is NOT deployed with this project. Do not deploy it unless the operator explicitly authorizes the beta rollout after prerequisites pass.
- Preserve UAEG and unrelated host services. No production infrastructure change is part of documentation reconciliation.

## 5. Implementation status against the approved target

| Area | Status |
|---|---|
| Automatic ordinary-node enrollment after existing consent | PARTIAL |
| New ToS version for root-equivalent authority | APPROVED + FROZEN for P0; NOT ACTIVE / source migration not implemented |
| VPS-0 Controller + native node default | NOT MET; source still uses NodeActive=1 |
| VPS-1 native Swarm membership | NOT PROVEN |
| Full root-equivalent Controller management | NOT IMPLEMENTED |
| Shared node-signed Guest metadata bridge | NOT IMPLEMENTED |
| Controller-outage registration queue + automatic sync | PARTIAL |
| V8 single-session ingress relay | IMPLEMENTED intermediate only |
| V9 ECMP candidate | PASS_LAB only |
| Direct physical multi-node DL+UL in one official-client session | OPEN / NOT PROVEN |
| Documentation CI guard | PARTIAL; docs-contract job checks active links, ToS/source match, START_HERE references, CODEOWNERS and locked-file hashes |
| Technical architecture lock | NOT ENFORCED; CODEOWNERS and hash guard exist but no branch ruleset/protection is active |
| CI on final reconciliation SHA | Must be checked after final docs commit |

## 6. Next safe sequence

1. Finish the one-by-one documentation audit and remove active contradictions.
2. Implement P0 against the approved/frozen tos-2026-12-09 bytes and SHA-256 lock. Do not edit the ToS; any policy change requires explicit dated operator authorization.
3. Complete the current requirement traceability and gap register.
4. Verify the docs-contract job passes on the final exact SHA; targeted stale-policy phrase checks are now included.
5. Configure GitHub ruleset/branch protection with CODEOWNERS review; repository permissions/API currently do not expose the required write operation.
6. Implement consent schema, installer pre-consent UX/decline cleanup, signed enrollment binder and automatic role/membership migration against the frozen digest.
7. Implement secure root-equivalent Controller management.
8. Implement VPS-1 Guest provisioning and the shared node-signed metadata bridge.
9. Prove physical direct DL+UL distribution across multiple nodes.
10. Only then, with explicit operator authorization, deploy VPS-2 for Production Beta.

Do not parallelize dependent changes, skip consent migration, or use V8 relay as a substitute for the final data-plane requirement.

## 7. CI and release honesty

CI is green only when every mandatory job succeeds on the exact final branch/release SHA. A queued run is not green. A failed, skipped or cancelled job is not green. CI lab evidence does not prove real-host root management, live Guest operation or physical VPS distribution.

Do not merge PR #13 as a completed zero-contradiction reconciliation until the audit matrix is complete and the final exact SHA has been checked.
