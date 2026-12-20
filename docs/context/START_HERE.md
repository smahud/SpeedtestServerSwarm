# Start here — SpeedtestServerSwarm agent continuity

This is the mandatory entry point for every new coding-agent session, regardless of model, vendor or toolchain. Do not rely on chat memory or old prompts; use the current repository sources below.

## 1. Mandatory reading order

1. [Architecture Constitution v1.2](../architecture/ARCHITECTURE_CONSTITUTION.md) — operator-authorized correction to the fleet-wide ToS and Controller authority scope; locked again.
2. [Operator Decision Baseline 2026-12-10](OPERATOR_DECISION_BASELINE_2026-12-10.md) — explicit P0 decisions, ToS acceptance, automatic membership and full Controller root authority.
3. [Operator Decision Addendum 2026-12-13](OPERATOR_DECISION_ADDENDUM_2026-12-13.md) — V17 addendum: VPS-2 authorized as the third development F-Node; Production Beta re-targeted to a future operator-selected `VPSxxx` deployed manually; heterogeneous multi-network membership and zero-relay capacity-aware distribution.
3b. [Operator Decision Addendum 2026-12-18 — NETWORK ENTROPY (CURRENT BINDING ARCHITECTURE DECISION)](OPERATOR_DECISION_ADDENDUM_2026-12-18_NETWORK_ENTROPY.md) — every node is an independent network island; provider fabric (BGP/anycast/shared VIP/pass-through L4) is OUT OF SCOPE as a solution path; solutions must be node/server-controlled; official client must stay unmodified; zero-relay criteria unchanged. Canonical architecture: [network-entropy-and-node-controlled-routing.md](../architecture/network-entropy-and-node-controlled-routing.md); R1–R5 feasibility register (CLOSED 2026-12-19): [official-client-endpoint-referral-feasibility.md](../research/official-client-endpoint-referral-feasibility.md).
3c. [Operator Decision Addendum 2026-12-19 — CLIENT BEHAVIOR FOUNDATION](OPERATOR_DECISION_ADDENDUM_2026-12-19_CLIENT_BEHAVIOR_FOUNDATION.md) — the verified official-client behavior spec B1–B14 ([official-client-behavior-specification.md](../research/official-client-behavior-specification.md)) is the mandatory server-side design reference; the SAED/R1–R5 referral register is CLOSED (TECHNICAL NO-GO under current constraints for the tested CLI scope); the achievable distribution form is per-CLIENT PONG-latency steering (E5b) plus mandatory fail-fast (closed port on unhealthy, B6/S4); optional connect-time multi-A failover stays an operator decision. Execution record: [report/2026-12-19-client-behavior-foundation-executed.md](../../report/2026-12-19-client-behavior-foundation-executed.md).
3d. [Master prompt V34 (EXECUTED 2026-12-19; superseded by V35 as the current work mandate)](MASTER_PROMPT_V34_SINGLE_SESSION_ZERO_RELAY.md) — single-session acceptance mandate: §2 BANS artificial PONG delay / ranking manipulation in production and evidence runs (the V33 PONG-steering feature was REMOVED, AUD-35); §4 endpoint-decision verdict re-confirmed with fresh primary evidence (TECHNICAL NO-GO UNDER CURRENT CONSTRAINTS for single-session multi-physical-node with the stock client; official CLI 1.3.0.102 analyzed — no material change); official-client launches BLOCKED (no nonpublishing mode exists; hosts-file/DNS mocking banned); AUD-32..44 executed; VPSxxx LOCKED until BETA_READY. Execution record: [report/V34-single-session-acceptance.md](../../report/V34-single-session-acceptance.md).
3e. [Master prompt V35 (EXECUTED 2026-12-20; the current work mandate)](MASTER_PROMPT_V35_PRODUCTION_BETA.md) — production-beta mandate: baseline re-verified at `73aa70e` (both CI runs on the same SHA SUCCESS; the 21.94%/13.25% scale-lab numbers verified from the job logs); mandatory engineering results §4 delivered — the G1–G6 aggregate gate evaluator (`sessioneval gate`: JSON per-requirement reasons, nonzero exit unless full PASS, 15+ negative tests), the offline nonpublishing preflight (`internal/preflight`, mock-launcher zero-call proof; refuses the AUD-44 reality fail-closed), the sanitized per-attempt log reader (`cmd/attempttimeline`), a fresh pinned-reference differential campaign with per-scenario raw data (U-16 re-measured 65502/112; new registered observation V35-obs-01: E5 close terminal ref-RST vs Go-FIN), and the paired REVERSED-order scale-lab rerun (6 runs reported together: median 6.27% throughput regression / +1.00% CPU overhead, no threshold changed); fleet re-check BLOCKED from the execution environment (VPS endpoints unreachable; inventory 2026-12-19 remains the last evidence; operator action #1 still unverified); Ookla questions drafted (NOT sent without mandate); gate on the actual state: NOT_VERIFIED exit 2 — BETA_READY NO, VPSxxx LOCKED. Execution record: [report/V35-production-beta.md](../../report/V35-production-beta.md).
3. [CONTRACT.md](../../CONTRACT.md) — binding implementation/product contract.
4. [TERMS_OF_SERVICE.md](../../TERMS_OF_SERVICE.md) — approved ToS `tos-2026-12-10`.
5. [README.md](../../README.md) — current user-facing contract and installation HOLD.
6. [Canonical roles and authority](../architecture/roles-and-authority.md) — Controller, Node, Agent and Guest boundaries.
7. [Security policy](../../SECURITY.md) — full-root task security, threat model and host hardening.
8. [Operator runbook](../operations/runbook.md) — approved install, migration, maintenance and revocation flow.
9. [CURRENT_STATE.md](CURRENT_STATE.md) — current repository SHA, implementation gaps and live state.
10. [Requirement traceability](../../report/REQUIREMENT_TRACEABILITY.md) — P0 acceptance IDs and evidence.
11. [V20 operator requirement addendum (CURRENT EXECUTION MANDATE, 2026-12-14)](OPERATOR_REQUIREMENT_ADDENDUM_2026-12-14.md) — the 100% binary-behavioral-replacement objective and lineage; canonical inventory in [OOKLASERVER_BINARY_COMPATIBILITY.md](../architecture/OOKLASERVER_BINARY_COMPATIBILITY.md); execution evidence in [report/2026-12-14-v20-execution.md](../../report/2026-12-14-v20-execution.md).
11b. [V19 master prompt (EXECUTED 2026-12-13; superseded by V20 as the current mandate)](MASTER_PROMPT_V19_PRODUCTION_FABRIC_AND_CONFIGURATION.md) — PRODUCTION FABRIC RESOLUTION, CANONICAL CONFIGURATION & FLEET COMPLIANCE CLOSURE (2026-12-13): the two configuration files (`.env` + `OoklaServer.properties`) become the operational foundation (installer renders the role templates), migration hardening, fleet compliance audit, fabric decision package, official port-policy evidence. Execution evidence: [report/2026-12-13-v19-execution.md](../../report/2026-12-13-v19-execution.md).
12. [Canonical configuration reference](../operations/configuration-reference.md) — V19 operative reference: both `.env` roles, the properties support matrix, TLS provisioning, permissions, validation/upgrade/repair behavior, reload semantics.
13. [V17 addendum](OPERATOR_DECISION_ADDENDUM_2026-12-13.md) — VPS-2 authorized as the third development F-Node; Production Beta re-targeted to VPSxxx; heterogeneous membership and zero-relay capacity-aware distribution.
14. [V15 master prompt](MASTER_PROMPT_V15_ZERO_RELAY_DATA_PLANE.md) — prior zero-relay data-plane mandate (2026-12-12): the signed control surface (route leases, capacity-weighted scheduler, fail-closed application, udp_loss attribution) is IMPLEMENTED, control-plane machinery PASS_LAB; the physical pilot is operator-gated by the fabric decision.
15. [V14 master prompt](MASTER_PROMPT_V14_FINAL_IMPLEMENTATION_DEPLOYMENT.md) — EXECUTED end to end (2026-12-12): signed release published, VPS-0/VPS-1 P0 rollout, official-endpoint single-session distribution LIVE (INTERMEDIATE), final no-relay objective returned NO-GO on the current NAT fleet. Historical predecessors: [V13](MASTER_PROMPT_V13_PRODUCTION_BETA_FINALIZATION.md), [V12](MASTER_PROMPT_V12_VPS0_VPS1_P0_IMPLEMENTATION.md), [V11](MASTER_PROMPT_V11_P0_HOST_AUTHORITY.md).
16. [P0 reconciliation report](../../report/2026-12-10-p0-policy-reconciliation.md) — audit scope, document changes and remaining source gaps.
17. [P0 source-gap inventory](../../report/2026-12-10-p0-source-gap-inventory.md) — exact source files, line-level findings and implementation order.
18. [Final documentation reconciliation report](../../report/2026-12-10-p0-final-documentation-reconciliation.md) — final policy, document audit, source gaps, CI and deployment status.
19. [Data-plane research](../architecture/distributed-data-plane-research.md) and [single-session distribution](../architecture/single-session-distribution.md) — preserve the separate V9 final measurement target.

V19 and earlier master prompts/reports are historical evidence only; V20 (the 2026-12-14 operator requirement addendum) is the current execution mandate, and the V21 differential campaign (2026-12-15, `report/2026-12-15-v21-differential.md` + `REQUIREMENT_TRACEABILITY_V21.md`) closed its U-12 P0: 21 divergences found against the pinned reference and remediated, PASS_DIFF applied to 56 matrix rows, zero unexplained differences post-fix. The V22 session (2026-12-15, `report/2026-12-15-v22-fleet-reconciliation-and-acceptance.md`) then closed the V21 release ceremony (v1.6.0-beta.2 published from green `41b5ad9`), verified the fleet reconciliation on all three live nodes, and closed the official-CLI acceptance lane U-13 with two EXIT=0 PASS_REAL sessions. The remaining open items are U-14 (official web client), U-15 (Host Tester), U-03, the encrypted engine, deviation ratifications, the fabric decision, the offline signer ceremony and the VPSxxx beta deployment. **Update 2026-12-18 (V30/V31): the fabric decision is CLOSED — out of scope by the network-entropy addendum. Update 2026-12-19 (client-behavior foundation): the R1–R5 referral re-test is ALSO CLOSED — no address channel exists for a stock client (TECHNICAL NO-GO under current constraints, CLI 1.2.0.84 Linux scope; see the B1–B14 spec); the remaining open technical surface for Objective B is a NEW material-evidence source (a new official client version, a verifiable official config change, a protocol change, or an untested platform transport — each requires operator-approved testing), not a re-run of the closed experiments. The V31 session closed the installer AUD-10/11/12 defects (regression-proven), opened the AUD-01..20 closure register in [REQUIREMENT_TRACEABILITY.md](../../report/REQUIREMENT_TRACEABILITY.md) and audited the fleet read-only — see [report/2026-12-18-v31-installer-regressions-and-fleet-audit-executed.md](../../report/2026-12-18-v31-installer-regressions-and-fleet-audit-executed.md).** V34 (2026-12-19) supersedes V33's PONG-steering feature (removed from the product; the knob is CONFIG_INVALID for any value — AUD-35) and V31b's "UPLOAD_STATS stream runs until the client disconnects" claim (the pinned reference caps the stream at ~15 s — AUD-38). They are not current implementation instructions. Any old statement that F32/T21 root authority was withdrawn, `tos-2026-11-29` is current, `--admin-authorized` is optional, typed-only operations are the final maintenance boundary, or installation is config-first/two-invocation is superseded by the 2026-12-10 P0 decision.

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

The V19 session (2026-12-13) executed Phases 0–2 + audits: the baseline
`0a968596` was CI-RED (fixed in-session: M3 migration-inventory corruption
by the root reference file + `set -u` unbound vars; v15-lab L2 flaky CLI
aborts), the installer now RENDERS the role templates (canonical
configuration architecture, Part 4), migration is hardened (Part 8, with
negative tests M7–M9), the property support matrix and configuration
reference are operative, and the fleet was audited read-only (all three
nodes healthy on v1.6.0-beta.1; VPS-2 has a pending-restart config drift;
leftover duplicate installs recorded for operator cleanup). The production
zero-relay fabric remains BLOCKED on operator network assets (decision
package refreshed with provider evidence — no purchases); the official-CLI
physical acceptance remains gated by the fabric + the rate-limit window.
See [report/2026-12-13-v19-execution.md](../../report/2026-12-13-v19-execution.md)
and [CURRENT_STATE.md](CURRENT_STATE.md) for the checkpoint.

Live deployment still requires a new signed release, green CI on the exact
release SHA and explicit operator authorization; the live fleet keeps
running `v1.6.0-beta.1`.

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
