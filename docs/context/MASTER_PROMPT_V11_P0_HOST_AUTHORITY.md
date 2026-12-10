> **HISTORICAL / SUPERSEDED (2026-12-10):** This was the previous P0 execution mandate. Use [MASTER_PROMPT_V12_VPS0_VPS1_P0_IMPLEMENTATION.md](MASTER_PROMPT_V12_VPS0_VPS1_P0_IMPLEMENTATION.md) as the current implementation prompt. V11 is retained as historical context and must not override V12 or the locked Architecture Constitution v1.2.

---

# MASTER PROMPT V11 — P0 implementation: automatic membership + full Controller host authority

**Status:** HISTORICAL / SUPERSEDED BY MASTER PROMPT V12  
**Date:** 2026-12-10 WIB  
**Repository:** `smahud/SpeedtestServerSwarm`  
**Policy:** operator-approved; do not ask for reconfirmation  
**ToS:** `tos-2026-12-10`

## 0. Mission

Implement the approved P0 policy end to end. The task is not to debate or redesign the policy. Read the complete current canonical documentation first and treat it as binding.

Mandatory read order:
1. `docs/architecture/ARCHITECTURE_CONSTITUTION.md` (entire file; v1.2 locked)
2. `docs/context/OPERATOR_DECISION_BASELINE_2026-12-10.md`
3. `CONTRACT.md` (entire file)
4. `TERMS_OF_SERVICE.md`
5. `README.md`
6. `docs/architecture/roles-and-authority.md`
7. `SECURITY.md`
8. `docs/operations/runbook.md`
9. `docs/context/START_HERE.md` and `CURRENT_STATE.md`
10. `report/REQUIREMENT_TRACEABILITY.md`
11. This prompt, the latest P0 reconciliation report and the [P0 source-gap inventory](../../report/2026-12-10-p0-source-gap-inventory.md).

Historical V10 and earlier prompts/reports are history only. Do not follow stale instructions that withdraw F32/T21, retain `tos-2026-11-29`, use optional `--admin-authorized`, limit Controller to typed operations, or require a config-first two-run installer.

## 1. Non-negotiable product decisions

1. Exactly one NetworkID and one project fleet exist. Every project VPS is a native member; there is no installed non-member, standalone or independent-NetworkID mode.
2. For VPS-0/VPS-1, persist the operator-approved `tos-2026-12-10` acceptance against their existing NodeIDs without another prompt. For VPS-2 and future installs, display the full ToS and dedicated-host/no-mixed-workload commitment before project mutation.
3. VPS-2/future owner explicitly accepts in the same installer invocation. Decline/cancel leaves no project daemon, Agent, privileged executor, systemd unit, project state or membership.
4. Successful future install performs identity/trust bootstrap, signed installation, service setup and automatic Controller enrollment. VPS-0 and VPS-1 are the only existing project hosts and are already deemed to have accepted `tos-2026-12-10` by the operator's explicit decision; persist that acceptance against their existing identities without another prompt. No standalone mode, optional enrollment, manual per-node approval, pending-unenrolled success or second consent invocation.
5. Every member host is dedicated to OoklaServer/SpeedtestServerSwarm. Unrelated app/tenant/customer/public-service/benchmark workloads are prohibited; necessary OS and management/security/monitoring/backup/recovery infrastructure is permitted.
6. VPS-0 is always Controller+Node, one membership record. Remove production controller-only/NodeActive opt-out behavior.
7. VPS-1, VPS-2 and every future production install are native Swarm Nodes.
8. The operator-approved ToS delegates full root-level OS administration over every project VPS to the Master Controller, including VPS-0 itself. This is not conditional on a separate membership opt-in; every project VPS is automatically a member.
9. Controller authority includes OS/package update/upgrade, dependencies, project/OoklaServer install/update/configuration, systemd, firewall/network changes, diagnostics, repair, recovery, reboot, rollback and arbitrary root-level commands/scripts. These are examples, not a closed allowlist.
10. No separate `--admin-authorized` flag or per-command owner prompt.
11. The project has exactly one NetworkID and no installed non-member VPS or independent-NetworkID mode. NetworkID/NodeID are cryptographic target checks, not authority-scope carve-outs. Only the Controller may originate tasks; peers and Guest Workers cannot.
12. Secure the full authority with authenticated/encrypted transport, Controller-signed task envelopes, NetworkID/target NodeID binding, expiry, monotonic sequence/nonce replay protection, durable audit, protected/redacted output and a root-owned executor separated from the least-privilege daemon.
13. No shared root password and no unauthenticated public shell.
14. Local leave disables the executor immediately even offline; Controller revocation blocks new tasks and queued tasks expire.
15. Keep the independent V9 official-client distributed-payload goal unchanged. Do not replace it with relay-through-one-node or custom-client workarounds.
16. Keep Go/systemd/signed releases and avoid over-engineering.

## 2. Source audit before coding

Audit the exact current branch/HEAD, not historical reports. Verify:
- `internal/swarm.ToSVersion` and consent storage/migration;
- installer entrypoints/core, consent prompts, CONFIG_REQUIRED and `--accept-terms` paths;
- `--admin-authorized`, typed `POST /swarm/v1/admin/ops` and action allowlist;
- controller-only/NodeActive behavior and templates;
- systemd users/units, privilege boundaries and root-owned files;
- control-plane transport/TLS, controller signer, release signer and key separation;
- leave/revocation, pending tasks, audit persistence and rollback;
- all README/docs/ToS/traceability references.

Write a source-vs-contract matrix before implementation. Do not assume docs mean code already exists.

## 3. P0-A — ToS and consent migration

- Set the source ToS version to `tos-2026-12-10`.
- Consent must bind NodeID, NetworkID, exact ToS version and acceptance time.
- For existing VPS-0/VPS-1, preserve identity and persist the operator-approved ToS acceptance without prompting. For VPS-2/future installs, show the complete ToS and obtain explicit acceptance in the same invocation before project mutation.
- Decline/cancel: no project files/services/units/executor/membership remain.
- The operator explicitly approved `tos-2026-12-10` for existing VPS-0 and VPS-1. Persist accepted current-version consent against their existing NodeIDs without another prompt; the old `tos-2026-11-29` record alone is not the source of approval. No other pre-existing project VPS/user exists.
- Remove optional `--admin-authorized` consent from production behavior. Do not silently convert old consent.
- Test seeded operator-approved VPS-0/VPS-1 consent migration without identity reset or prompt; test future install accept, decline, EOF/cancel, corrupted consent, stale version, idempotent rerun and rollback.

## 4. P0-B — one-invocation installer and mandatory automatic membership

- Replace config-first/two-invocation normal install with one command and one interactive transaction.
- Preflight dedicated-host/no-mixed-workload suitability, OS/architecture, network, port ownership and conflicting workloads.
- Gather minimum metadata; generate valid config automatically; advanced manual overrides may remain optional after successful install, not a required second install phase.
- Verify signed installer core, release manifest, architecture/digest and Controller trust before executing root actions.
- Create/restore stable identity, install native service + Agent + privileged executor, enroll automatically, verify signed membership and native health.
- If Controller trust/enrollment cannot complete, bounded retry then transactional rollback. No `NATIVE_READY_PENDING_ENROLLMENT` success for production installs.
- Remove production opt-out/standalone enrollment flags and manual per-node approval.
- VPS-0 must always be Controller+Node and one member record; test that it can receive and execute authenticated Controller-signed self-target root tasks safely, including self-update/health-check/rollback.
- Test fresh install, repeat install, upgrade, interruption, network outage, bad signature, wrong NetworkID, decline, enrollment failure and rollback.

## 5. P0-C — full Controller root administration

Implement a secure Controller-to-node administrative task channel and isolated local root executor. The Controller must be able to perform all required OS and project maintenance, not merely the old five typed actions.

Required capability:
- update/upgrade OS and packages;
- install/repair dependencies;
- update/install/configure/restart/repair OoklaServer and Swarm project;
- manage systemd;
- change project-required firewall/network settings;
- diagnostics, logs, recovery, reboot and rollback;
- arbitrary root-level argv/commands/scripts when necessary for these operations.

Required design:
- authenticated and encrypted transport (TLS/mTLS or a demonstrably equivalent authenticated encrypted channel); do not enable root execution over unauthenticated plaintext HTTP;
- Controller-authorized signed task envelope;
- NetworkID + target NodeID binding;
- short bounded expiry, monotonic sequence/nonce, replay guard and idempotency key;
- task queue and durable lifecycle audit (queued, delivered, accepted, running, applied/failed, expired/revoked);
- protected/redacted output; never store credentials or private keys in logs;
- root-owned privileged executor isolated from the least-privilege measurement/control daemon;
- peer/Guest/anonymous/foreign-network/wrong-target/revoked/expired/replayed tasks rejected;
- no shared root password, no public unauthenticated shell, no per-command owner approval.

Do not reintroduce a closed action allowlist as the final authority boundary. It is acceptable to expose high-level convenience actions, but the Controller's approved capability remains full root-level administration on member hosts. Keep the network-facing daemon least-privilege; only the dedicated executor runs root.

## 6. P0-D — updates, revocation and recovery

- Controller-managed OS/project update orchestration with signature/digest verification, staged rollout, health checks and transactional rollback.
- Preserve last-known-good service and native measurement behavior during maintenance.
- Local leave disables privileged executor/task acceptance immediately, even offline.
- Controller revocation blocks new tasks, expires queued tasks and updates signed membership/revocation state.
- Rejoin requires current ToS acceptance and a valid non-revoked identity flow.
- Test Controller outage, node outage, partition, clock skew, replay, expired tasks, disk failure, audit failure, reboot during task, partial update and rollback.

## 7. P0-E — tests and evidence

Add tests for:
- dedicated-host acceptance/rejection;
- ToS accept/decline and old-version migration;
- no files/services on decline;
- same-invocation install and automatic membership;
- no controller-only production mode;
- root executor positive command execution and negative authorization cases;
- authenticated encryption and task signature validation;
- wrong target/NetworkID, expired/replayed/revoked task refusal;
- audit durability and secret redaction;
- local leave offline and remote revocation;
- OS/project update, health check and rollback;
- Controller/peer/Guest authority separation;
- official-client/data-plane regression against the V9 target.

Run `gofmt`, `go build ./...`, `go vet ./...`, `go test ./... -count=1`, `go test ./... -race -count=1`, installer labs, Guest typecheck/workerd tests, scale lab and V9 lab. Every pushed SHA must have every required CI job GREEN. Never skip/soft-fail/disable a job to obtain green.

Update `CONTRACT.md`, README, ToS, Constitution references, SECURITY, runbook, START_HERE, CURRENT_STATE, traceability and dated execution report after verified implementation. Mark each requirement TARGET/IMPLEMENTED/PASS_LAB/PASS_REAL honestly.

## 8. Live infrastructure and release boundaries

- Do not deploy or modify VPS-0, VPS-1, VPS-2, UAEG, DNS, firewall, Ookla registration or Cloudflare production without explicit operator deployment authorization in the execution session.
- Do not include credentials in Git, issue comments, prompts or reports. The operator will provide secrets separately.
- Do not generate or replace the operator-held release signing private key in an agent sandbox.
- New signed release only after source P0 gates and exact-SHA CI are green.
- Old `v1.4.0-beta.3` is not the P0 deployment artifact.

## 9. Required final report

Report exact branch, base SHA, final commit SHA, changed files, source-vs-contract findings, test commands/results, all CI run IDs/statuses, security review, remaining blockers and whether any live host was changed. Explicitly separate documentation completion, source implementation, PASS_LAB, PASS_REAL and production readiness.

**Do not ask the operator to reconfirm settled policy. Implement the approved baseline.**
