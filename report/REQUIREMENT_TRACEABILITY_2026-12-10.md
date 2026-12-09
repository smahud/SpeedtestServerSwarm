# Operator Requirement Traceability — 2026-12-10

**Authority:** Operator Architecture Amendment 2026-12-09 and CONTRACT.md.  
**Purpose:** Current requirement-to-source-to-test-to-evidence mapping.  
**Important:** The older T/F matrix in REQUIREMENT_TRACEABILITY.md is historical evidence for earlier releases and is not proof of the newly approved requirements.

## 1. Status vocabulary

- TARGET: binding required behavior, not yet implemented.
- IMPLEMENTED: code exists at the cited path; tests/evidence are stated separately.
- PASS_LAB: passed in CI or controlled lab only.
- PASS_REAL: passed on named physical hosts/network with independent evidence.
- PARTIAL: some required behavior exists but the full requirement is not met.
- OPEN / NOT PROVEN: no sufficient acceptance evidence.
- NOT_RUN: no test run.
- BLOCKED: identified prerequisite prevents execution.
- SUPERSEDED: old design or evidence no longer governs.

## 2. Current operator requirement matrix

| ID | Requirement | Design source | Current source | Required tests/evidence | Current status |
|---|---|---|---|---|---|
| OPR-001 | Install + explicit ToS acceptance automatically makes every project installation a member; decline aborts | CONTRACT §2; Amendment §2 | internal/consent/consent.go; internal/swarm/agent.go; installer/install-core.sh; install.sh | Existing baseline: TestEnrollAcceptedWithConsent, TestEnrollRejectedWithoutConsent, TestEnrollWrongConsentVersion, TestAgentRefusesWithoutConsent, TestAgentPendingWhenMasterUnreachable, bash tests/installer/run.sh. New tests: signed NetworkID/ToS-digest/authority-scope consent binder, full ToS display before mutation, clean decline leaves no artifacts, declined upgrade preserves old release/config, no standalone entrypoint, auto sync after Guest/P2P recovery, all host classes. | PARTIAL |
| OPR-002 | Every host class (VPS-1, VPS-2, later VPSs; F/STC/H labels) is eligible and auto-joins | CONTRACT §1–2; roles-and-authority.md | internal/control/api.go handleEnroll; installer role mapping | Test each host classification as ordinary native member; no role-based membership exclusion | TARGET |
| OPR-003 | VPS-0 is Controller + native node by default, counted once | CONTRACT §1; Amendment §4 | cmd/speedtestserver/main.go NodeActive matrix; installer/install-core.sh | Existing baseline: TestDaemonNodeActiveMatrix (currently asserts old opt-in semantics). New/updated tests: default Controller+node, one durable NodeID, native listener, membership record, restart/upgrade/rollback, no NodeActive opt-in. | NOT MET |
| OPR-004 | VPS-1 is registered Ookla F-Node ID 75239 + native Swarm node + initial Guest provisioner | CONTRACT §1; Amendment §4/6 | existing Ookla registration; installer/guest-provision.sh | Live member registry, native service/Agent, local CF token provisioning, Worker/KV trust, shared discovery; no UAEG regression | NOT PROVEN |
| OPR-005 | VPS-2 is not deployed yet; its install + accept auto-joins and starts Production Beta | CONTRACT §8 | installer and Agent paths | Operator deployment only after prerequisite gates; physical VPS-0/1/2 acceptance and soak | NOT STARTED |
| OPR-006 | Controller has full root-equivalent remote admin authority over every accepted member | CONTRACT §3; Amendment §3 | current internal/swarm/maintenance.go and internal/control/api.go are typed-only | Existing baseline: TestAdminOpsRouteFailClosed and TestAdminOpsTypedActionsOnly prove only the old typed API. New tests: full root executor, Controller-only authorization, forged/peer job rejection, signature tamper, replay, expiry, idempotency, lost ACK, node reboot, audit durability, key rotation/revoke and recovery. | NOT IMPLEMENTED |
| OPR-007 | Root authority requires explicit fresh ToS consent and old consent fails closed | CONTRACT §2.4; ToS draft | internal/swarm/swarm.go ToSVersion; internal/consent/consent.go | Approved/frozen exact ToS tos-2026-12-09 + SHA-256 lock (source activation still pending), consent schema binding NodeID+NetworkID+ToS version+digest+authority scope+host declaration, full ToS display before mutation, fresh re-accept, stale record refusal, clean decline, declined-upgrade preservation, signed enrollment binder+Controller validation, migration/idempotency | NOT IMPLEMENTED |
| OPR-008 | Shared Guest bridge stores/forwards Controller and node-signed metadata | CONTRACT §5; controller-discovery.md | guest/src/worker.ts; guest/test/worker.test.ts; internal/swarm/f17_guest_test.go | Existing baseline: Guest W1–W16 in guest/test/worker.test.ts and TestF17ControllerPublishesSignedDiscoveryToGuest, TestF17GuestBootstrapRecoversControllerLocator, TestF17ForgedGuestDocumentNeverAdopted prove Controller-signed cache only. New tests: node signer identity, node announcement tamper/replay/foreign-network, KV cold-isolate, cross-node retrieval, queued registration. | PARTIAL |
| OPR-009 | VPS-1 provisions Guest; token stays local; all nodes share Worker | CONTRACT §5; Amendment §6 | installer/guest-provision.sh; guest/wrangler.toml | Automated provisioning on VPS-1, token secrecy scan, Worker/KV health, automatic locator propagation, live verification | PARTIAL |
| OPR-010 | Controller outage permits peer/Guest information exchange and automatic sync on recovery | CONTRACT §4–5; controller-discovery.md | internal/swarm/agent.go; internal/swarm/gossip.go; internal/swarm/f17_guest_test.go | Existing baseline: TestAgentPendingWhenMasterUnreachable, TestF17GuestBootstrapRecoversControllerLocator, TestF17ForgedGuestDocumentNeverAdopted. New tests: multi-node partition, Guest queue, auto-commit on Controller recovery, stale and revoked member protection. | PARTIAL |
| OPR-011 | One official client session to VPS-1 has >=2 physical DL contributors and >=2 physical UL contributors | CONTRACT §6; single-session-distribution.md | internal/native/distributor.go; tests/v9/ecmp-lab.sh | Existing baseline: TestDistributorMeasurementAcrossNodes and TestDistributorUploadAcrossNodes (V8 proxy unit/integration), tests/v9/ecmp-lab.sh A1–A7 (LAB only). Required new physical campaign: official CLI, independent physical nodes, daemon + NIC counters, one session, EXIT=0, both directions, route/loss/TLS proof. | OPEN / NOT PROVEN |
| OPR-012 | No single VPS is mandatory transit for remote measurement payload | CONTRACT §6; distributed-data-plane-research.md | V8 ingress proxy; V9 ECMP lab | Existing baseline: tests/v9/ecmp-lab.sh A5 checks no cross-node transit in the netns lab only. Required new physical packet/byte proof of direct symmetric paths; no relay transit; withdrawal/rollback. | OPEN / NOT PROVEN |
| OPR-013 | Official client remains unmodified and results genuine | CONTRACT §0.1/6; protocol-parity.md | native daemon/protocol tests; official CLI campaigns | Exact official binary/version/provenance, EXIT=0, client output and server/NIC counters | IMPLEMENTED for tested paths; final distributed run OPEN |
| OPR-014 | 8080 only mandatory inbound Swarm port; properties is port authority | CONTRACT §7; templates/OoklaServer.properties | installer/install-core.sh; properties parser/tests | Installer tests and live firewall/port audit on each host | IMPLEMENTED in current design; revalidate live |
| OPR-015 | UAEG and unrelated host configuration preserved | CONTRACT §7; runbook | installer backups/rollback; historical host reports | Before/after service, port, file and process inventory on authorized host | OPERATOR-GATED |
| OPR-016 | CI green on exact final SHA | CONTRACT §9; .github/workflows/ci.yml | Go/installer/Worker/scale/V9 CI | Exact final head SHA, all jobs completed success; no skipped/continue-on-error | NOT ASSERTED |
| OPR-017 | Architecture Constitution and Amendment read-only, technically protected | Constitution §Read-only; Amendment §10 | .github/CODEOWNERS | Owner enables branch protection/ruleset, required CODEOWNERS review/status checks; verify readback and negative test | NOT ENFORCED |
| OPR-018 | Docs contradictions prevented by CI and mandatory agent reading | START_HERE; CONTRACT §10 | docs/context/START_HERE.md; .github/workflows/ci.yml docs-contract job; .github/scripts/check_docs_contract.py; docs/architecture/LOCKED_ARCHITECTURE.sha1 | Existing test: python3 .github/scripts/check_docs_contract.py. It checks active-doc links, ToS/source match, required START_HERE links, CODEOWNERS and locked-file hashes. Remaining: branch protection requiring owner review and an auditable process ensuring future agents read the docs | PARTIAL |

## 3. Current code and test anchors

- Consent/version: internal/swarm/swarm.go; internal/consent/consent.go; internal/consent/consent_test.go.
- Enrollment: internal/control/api.go handleEnroll; internal/control/api_test.go; internal/swarm/agent.go; internal/swarm/agent_test.go.
- Controller dual role: cmd/speedtestserver/main.go NodeActive matrix; tests/e2e/daemon_swarm_test.go TestDaemonNodeActiveMatrix.
- Typed maintenance only: internal/swarm/maintenance.go; internal/control/api.go handleAdminOps; internal/control/ops_test.go.
- Guest cache: guest/src/worker.ts; guest/test/worker.test.ts W1–W16; internal/swarm/f17_guest_test.go.
- V8 proxy distribution: internal/native/distributor.go; internal/native/distributor_test.go.
- V9 lab: tests/v9/ecmp-lab.sh; CI job v9-lab.
- Installer: install-controller.sh; install-node.sh; installer/install-core.sh; install.sh legacy; tests/installer/run.sh.
- CI: .github/workflows/ci.yml.

## 4. Evidence and closure rules

A source path alone does not close a requirement. Each closed row needs:
1. implementation commit SHA;
2. test name and exact command;
3. environment and dependency assumptions;
4. CI job/run URL or physical evidence artifact;
5. explicit result and known limitations;
6. reviewer/operator acceptance where the gate requires it.

Never mark OPR-006 root authority PASS because typed maintenance tests pass. Never mark OPR-008 Guest bridge PASS because Controller-signed cache tests pass. Never mark OPR-011/012 PASS from the V8 relay or V9 namespace lab. Never mark OPR-004 VPS-1 member because its Ookla Server ID exists.

## 5. Supersession

This 2026-12-10 matrix governs the new operator-approved requirements. Older T01–T22/F01–F37 tables and previous PASS statuses remain useful historical evidence but must be interpreted only for the exact older source/release/scope they tested. They do not imply completion of OPR-001 through OPR-018.
