# Implementation Gap Register — operator architecture 2026-12-10

**Status:** Binding implementation backlog derived from the operator-approved architecture.  
**Scope:** Source, installer, Worker, tests, deployment and physical acceptance.  
**No source code is changed by this register.** It records the current gap; it does not mark requirements implemented.

## 1. Executive status

The current Go/Worker project is a useful foundation, but it does not yet satisfy the full 2026-12-09 architecture. The largest gaps are full root-equivalent Controller management, automatic VPS-0 dual role, the new consent version, the shared node-signed Guest bridge, and direct physical multi-node DL+UL in one official-client session.

## 2. Gap register

| ID | Binding requirement | Current source/evidence | Gap | Required closure evidence | Status |
|---|---|---|---|---|---|
| GAP-01 | New ToS consent must truthfully authorize automatic membership and full root-equivalent Controller authority | internal/swarm/swarm.go; internal/consent/consent.go; cmd/speedtestserver/main.go; installer/install-core.sh; internal/control/api.go; tests/installer/run.sh | Old record lacks NetworkID, exact ToS digest and authority scope; DedicatedHost is hard-coded true; installer writes workspace/state/templates before consent and does not display full ToS; enrollment binder omits NetworkID, DedicatedHost and AdminAuthorized; old consent only covers optional typed maintenance | Operator sign-off and dedicated-host policy are now approved; frozen ToS version tos-2026-12-09 and SHA-256 lock exist; versioned consent schema binding NodeID, NetworkID, ToS version+digest, authority scope and host declaration; full pre-mutation ToS display and affirmative acceptance; clean decline; safe old-consent migration; complete signed enrollment binder and Controller validation; positive/negative upgrade/rollback tests | NOT IMPLEMENTED |
| GAP-02 | VPS-0 installs as Controller + native node by default | cmd/speedtestserver/main.go NodeActive matrix; installer/install-core.sh NodeActive prompt; tests/e2e/daemon_swarm_test.go TestDaemonNodeActiveMatrix | Controller is Controller-only unless operator manually sets NodeActive=1 | Controller installer defaults dual-role, creates one identity/member, no NodeActive manual edit, restart/upgrade/rollback tests | NOT MET |
| GAP-03 | Every project installation auto-joins after consent; no standalone project install | install-controller.sh, install-node.sh, installer/install-core.sh; install.sh legacy; internal/swarm/agent.go; internal/control/api.go handleEnroll | Ordinary node admission is automatic after consent, but role/config/installer paths retain standalone and manual setup semantics; legacy install.sh supports standalone and divergent consent | One supported install flow for all hosts; decline aborts; successful acceptance auto-starts enrollment; no manual approval; legacy path removed/deprecated/blocked; all F/STC/H host labels join | PARTIAL |
| GAP-04 | Controller has full root-equivalent host administration on every accepted member | internal/swarm/maintenance.go; internal/control/api.go admin ops; tests/internal/control/ops_test.go | Only typed drain/resume/restart/repair and diagnostic exist; no root-capable executor, general host administration, mTLS management channel or full job lifecycle | Privileged node agent, authenticated Controller-only job protocol, signed jobs, expiry/replay/idempotency, durable audit, key rotation/revocation, owner recovery; positive/negative/race/restart/compromise tests | NOT IMPLEMENTED |
| GAP-05 | VPS-1 is a native member and initial Guest provisioner | Existing official Ookla Server ID 75239; report/2026-12-06-v7b-execution.md records prior read-only VPS-1 qualification; installer/guest-provision.sh | Existing Ookla registration is not proof of Swarm Agent membership; provisioning script is manually invoked and approval step is separate | Operator-authorized install/consent on VPS-1; member visible in signed Controller registry; Guest provisioned using VPS-1-local token; live KV/trust/health/announcement verification; no UAEG regression | NOT PROVEN |
| GAP-06 | VPS-1 provisions a shared Guest bridge for all nodes | guest/src/worker.ts; guest/test/worker.test.ts W1–W16; installer/guest-provision.sh | Worker accepts Controller-signed discovery records only; no node-signed metadata envelopes, node status exchange or queued registration relay | Worker schema for Controller and node signed envelopes; independent verification; KV persistence; cross-node retrieval; offline Controller registration queue and auto-sync tests; Cloudflare live acceptance | PARTIAL |
| GAP-07 | Guest and peers share node information during Controller outage | internal/swarm/agent.go; internal/swarm/gossip.go; internal/swarm/f17_guest_test.go | Existing P2P shares Controller-signed snapshots; Guest bootstrap recovers Controller locator but is not full node metadata bridge or new-member registration queue | Multi-node partition/Controller-offline tests, Guest store-forward, automatic synchronization on return, stale-state and revocation safety | PARTIAL |
| GAP-08 | One official-client session has direct physical DL and UL contribution from multiple nodes | internal/native/distributor.go V8 proxy; tests/v9/ecmp-lab.sh; .github/workflows/ci.yml v9-lab | V8 relays remote payload through ingress; V9 ECMP is CI/netns lab only; no independent physical VPS multi-node proof | Official client to VPS-1 ID 75239; ≥2 physical nodes each contribute DL and UL; native + NIC counters; no transit bottleneck; loss/TLS/session proof; withdrawal and rollback | OPEN / NOT PROVEN |
| GAP-09 | Simple, safe installer and coherent role UX | installer/install-core.sh; install-node.sh; install-controller.sh; install.sh; tests/installer/run.sh | Stable entrypoints create workspace/state/templates before consent, show only a pointer to ToS rather than the complete text, retain --admin-authorized and separate role/config paths; legacy install.sh has divergent standalone mode | ToS-first flow before persistent mutation; complete signed-release ToS display; explicit accept/decline (noninteractive flag is affirmative only); clean decline with no project artifacts; declined upgrade preserves old working release/config; no standalone path; automatic role assignment; fresh consent; rollback and idempotency tests | PARTIAL |
| GAP-10 | Locked architecture docs technically protected | .github/CODEOWNERS; docs/architecture/LOCKED_ARCHITECTURE.sha1; .github/scripts/check_docs_contract.py | CODEOWNERS and CI hash guard exist; GitHub main branch protection=false and repository rulesets list empty at audit | Owner enables ruleset/branch protection requiring CODEOWNERS review and required status checks; verify API readback; negative test that unauthorized change cannot merge | NOT ENFORCED |
| GAP-11 | Documentation contradictions prevented by CI | .github/workflows/ci.yml; .github/scripts/check_docs_contract.py; docs/architecture/LOCKED_ARCHITECTURE.sha1 | Docs-contract job checks active-doc links, targeted withdrawn-policy phrases, ToS/source version, START_HERE references, CODEOWNERS and locked architecture blob hashes | Ensure branch protection requires CODEOWNERS review; CI alone cannot enforce human approval or prove agents read the docs | PARTIAL |
| GAP-12 | Production Beta begins on VPS-2 only after all prerequisites | VPS-2 is not deployed with this project; historical V10 prompts/reports | Existing beta-ready/lab claims do not prove new consent, root management, Guest bridge or physical data plane | Operator-approved deployment of exact signed SHA to VPS-2 after GAP-01..11 prerequisite gates; end-to-end VPS-0/1/2 acceptance and soak | NOT STARTED |

## 3. Source-level findings that must not be misrepresented

### 3.1 Consent and enrollment
- Current version is tos-2026-11-29.
- Consent record stores NodeID, timestamp, dedicated-host declaration and legacy AdminAuthorized boolean; it does not bind NetworkID, exact ToS digest or accepted authority scope.
- cmd/speedtestserver/main.go hard-codes DedicatedHost=true instead of obtaining a real owner declaration.
- Installer writes workspace/state/config templates before consent, only points to the ToS rather than displaying it, and tests currently assert no systemd unit but do not assert zero persistent artifacts on decline.
- Ordinary role=node enrollment is automatic after consent/version match, public-key fingerprint binding, one-time challenge proof, endpoint policy and durable registry write.
- The Controller currently accepts privileged legacy role values only after an operator role grant.
- The current Enrollment.Binder omits NetworkID, DedicatedHost and AdminAuthorized from its signed message; Enrollment has no ToS document digest or authority-scope field; the Controller handler does not independently enforce NetworkID, dedicated-host declaration or new authority scope. The new protocol must bind and validate all consent/policy claims (NodeID, NetworkID, ToS version+digest, authority scope, host eligibility, role, endpoint, metadata and challenge) before automatic admission. See [Consent and ToS Technical Review](../policy/CONSENT_AND_TOS_REVIEW_2026-12-10.md).

### 3.2 Controller and native node role
- cmd/speedtestserver/main.go sets controller native membership only when NodeActive=1.
- installer/install-core.sh tells the operator to add NodeActive=1 manually.
- This conflicts with the target VPS-0 Controller + native node default.
- Existing NodeActive tests are useful regression evidence but must be rewritten to enforce the new default.

### 3.3 Root management
- Current maintenance.go explicitly defines a closed typed action enum.
- Current API route POST /swarm/v1/admin/ops is operator-bearer authenticated.
- This is not full root-equivalent host management. Do not label it as such.

### 3.4 Guest
- Current Worker validates Controller-signed discovery envelope and serves a cached document.
- Existing W1–W16 tests prove that current cache's signature/freshness/KV/rate-limit behavior only.
- They do not prove node-signed status exchange or registration queue semantics.

### 3.5 Measurement distribution
- V8 distributor proxies remote flows through ingress; this remains a transit bottleneck.
- V9 ECMP test and CI job are lab tests, not production physical VPS acceptance.
- No current PASS may be used to claim the final physical requirement.

## 4. Recommended implementation order

1. Freeze and review the reconciled docs; technically protect the Constitution and Amendment.
2. Obtain operator sign-off on the ToS and dedicated-host policy; freeze the exact document digest; then migrate consent schema/source/installer and test accept, decline, old-consent reacceptance, upgrade preservation and rollback.
3. Replace role/install semantics so VPS-0 defaults Controller+node and all project installs automatically join.
4. Implement secure root-equivalent Controller management and audit/revocation/recovery.
5. Upgrade Guest to shared node-signed metadata and signed registration store-forward; auto-provision from VPS-1.
6. Verify VPS-0 and VPS-1 real-host roles without disturbing UAEG or existing Ookla service.
7. Validate direct data-plane candidate on physical VPS fleet; do not accept V8 relay as final.
8. Only after the prerequisites pass, operator deploys VPS-2 for Production Beta.
9. Run full CI and physical acceptance on exact signed release SHA; soak, rollback and final operator approval.

Do not over-engineer. Implement the smallest secure design that meets the approved outcomes. Do not parallelize dependent migrations or activate VPS-2 early.

## 5. Evidence update rule

Update this register only with exact source path, commit SHA, test name/command, environment and evidence artifact. A test added but not run is NOT_RUN. A lab pass is PASS_LAB. A live physical VPS test is PASS_REAL only when the required independent evidence is recorded. No requirement is closed by documentation alone.
