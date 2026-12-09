> **HISTORICAL / SUPERSEDED — 2026-12-09:** This prompt is retained for historical decision and execution evidence only. It is not an active instruction. For any future work, read docs/context/START_HERE.md, CONTRACT.md and the complete operator-approved docs/architecture/OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md. Any older instruction here that conflicts with automatic install+accept membership, full root-equivalent Controller authority, VPS-1 native membership/Guest provisioning, shared Guest metadata bridge, or direct multi-physical-node DL/UL payload from the VPS-1 official endpoint is superseded. Do not execute this archived prompt as written.

---

# MASTER PROMPT V3 — SPEEDTESTSERVERSWARM
## Unified Branch Consolidation, Controller/Node Completion, Self-Healing P2P & VPS-2 Installation Readiness

**Baseline:** 29 November 2026 WIB  
**Executor:** coding agent with authorized GitHub and laboratory access, starting a fresh session  
**Mode:** recover context → audit actual HEAD → consolidate → implement → independently test → remediate → document → integrate → hand off  
**Repository:** https://github.com/smahud/SpeedtestServerSwarm  
**Final destination:** `main`, one coherent and tested product; not another unfinished branch.  
**Scope:** complete controller and native swarm node first; hybrid migration explicitly deferred.

---

## 0. Mission and binding instruction hierarchy

Act as principal Go engineer, distributed systems architect, Linux SRE, release engineer, security engineer and OoklaServer compatibility tester. Execute the work, not merely describe it. Operate autonomously on the authorized repository and lab, within actual access and permission boundaries. Be simple, surgical, evidence-driven; do not over-engineer. Preserve working native protocol behavior. Do not invent tests, runtime facts, credentials, successful deployments, or unsupported client capabilities. Missing evidence is not PASS.

Read these **complete** documents from GitHub before making any code changes:

1. [`docs/context/MASTER_PROMPT_SPEEDTESTSERVERSWARM_P2P_SELF_HEALING_V2.md`](https://github.com/smahud/SpeedtestServerSwarm/blob/main/docs/context/MASTER_PROMPT_SPEEDTESTSERVERSWARM_P2P_SELF_HEALING_V2.md) — complete historical requirements and T01–T18 gates, committed at `c58d09b958101d90e656e404d947601480125ddb`.
2. [`docs/context/SpeedtestServerSwarm_AUDIT_HANDOFF_2026-11-29.md`](https://github.com/smahud/SpeedtestServerSwarm/blob/main/docs/context/SpeedtestServerSwarm_AUDIT_HANDOFF_2026-11-29.md) — source-level findings F01–F14, prior audit status, latest installer direction, committed at `1914088018d651830f1cc5e8ce71c061c30470ce`.
3. Current README, CONTRACT if present, ToS, SECURITY, architecture, learning module, protocol-parity and feasibility documents, runbooks, deployment gates, all reports, source, tests, workflows, release history, and repository configuration.

V3 overrides conflicting V2/handoff instructions, particularly NodeActive default, installation preflight, branch merge authorization, VPS-2 ownership and migration timing. All compatible historical requirements remain binding. Treat the two context files as historical snapshots, not proof of current implementation. Do not overwrite their history. New README and CONTRACT shall be the current source of operational truth. Keep credentials separate: supplied by operator through authorized secret channels if needed, never request them in a public issue or place them in repository, report, dashboard, logs or prompt.

Read-only references: https://github.com/smahud/SpeedtestServer, https://github.com/smahud/SpeedtestHost-Tester, https://github.com/smahud/uaeg. Use upstream research and actual official binary behavior as technical references; do not change those repositories. Respect licensing and do not redistribute unauthorized proprietary binaries/assets.

## 1. Baseline and repository consolidation — MANDATORY

Historical code baseline immediately before the context-document commits:

- `main`: `731003365bb1ba298a367743ba75d0290221ef89`.
- `phase-a/p0-trust-auth`: `78dbbbf20e9320d171cf4b007df9396e319f4b1d`, includes Phase A `f5ed57efe27834cabb06919e96c80ad050b0c0d4`.
- `main` advanced with the two context-only commits above; at prompt preparation last known `main` was `1914088018d651830f1cc5e8ce71c061c30470ce`. Do not reset it to historical code baseline.
- Source repository `SpeedtestServer` last audited `master@1a7629f5f3eab814510d0583b74f8dfd74479134`. Verify current refs, not assume unchanged.
- Previous development branch reports Phase A/B build/vet/tests PASS; only one real master process plus in-process agent tested; not proof of two full daemons, P2P, production TLS or installer readiness. Main CI then covered limited tests; development branch was not integrated. VPS-2 has NOT been deployed; owner will install it after readiness is delivered.

**Operator explicitly authorizes integration of all project development branches into main.** This supersedes V2's restriction against merging without additional permission. It does not authorize force-push, deletion of unrelated branches, rewriting history, production deployment, changing external repositories, or destroying uncommitted work.

1. Inspect `git status`, remote URLs, fetch all authorized refs, list local/remote branches, tags, open PRs and `git worktree list --porcelain`. Inspect the commit graph, merge bases and actual diffs, including both code and docs. If an inaccessible local worktree exists, report it rather than pretending it was reviewed. Do not confuse Git tree objects with mergeable branch refs.
2. Record a consolidation table: ref, SHA, unique commits/files, intent, tests, conflict risk, disposition. Preserve dirty worktrees and unrelated changes. Identify duplicate/cherry-picked changes by content, not only SHA. Do not blindly merge generated outputs, dependency directories, lab secrets or broken code.
3. Create one integration branch from current `origin/main`, retaining both context documents. Merge `phase-a/p0-trust-auth` and every other legitimate project development branch/ref that is discovered. Recover valid work from local worktrees via their actual branch or reviewed commit, not by copying arbitrary directory contents. Resolve conflicts by architecture contract and regression evidence, not wholesale ours/theirs. Where a change is redundant, unsafe, obsolete or conflicting, document the reason and preserve its intended valid behavior; reconcile every unique workstream.
4. Remove tracked build artifacts and `guest/node_modules`, pid files, temporary files, local env/state and binary output from the final source tree where appropriate. Keep dependency declarations and reproducible lockfiles. Preserve evidence and licensing. If sensitive material is discovered, never echo its value; notify operator for rotation/remediation. Do not rewrite public history automatically.
5. Commit coherent changes per phase; push integration work and test it. Ensure CI runs for integration branch/PR, including full E2E and race tests; do not infer success from CI on old main. When integration gates pass, merge into current main using the repository's normal merge method and permitted branch rules. Re-fetch before integration, reconcile concurrent changes, never force-push. Verify final main contains all intended changes and run final CI against exact merged SHA. Report all branches reviewed/integrated and any exceptions. Do not delete branch refs or worktrees unless safe and explicitly appropriate; retaining history is acceptable. If a merge gate is blocked by an actual failure or permission, preserve work and state precise blocker rather than making main falsely green.

## 2. Binding deployment and topology contract

- VPS-0 = sole active Master Controller. Bootstrap discovery domain: `speedtest.yapsidarussalam.or.id:8080` (HTTPS for protected control). Controller may additionally act as a native node only via explicit opt-in described below.
- VPS-1 = existing reference/development host. Preserve existing services and UAEG. Do not assume current runtime is identical to the repository. Document observed versions and topology only via authorized read-only checks unless separately approved for change.
- VPS-2 = future clean node, not installed yet. **Do not deploy VPS-2 in this task, and do not mark it online or tested on a real VPS.** Deliver a verified installer and exact real URL command for the operator to execute later. Use authorized isolated lab processes/containers/network namespaces to prove readiness first.
- VPS-3 onward = ordinary independent native nodes. No dependency on controller for measurement traffic or on CF/UAEG for native startup.
- `8080` is the sole mandatory public inbound port (TCP and UDP for native nodes; TCP for controller discovery/control, preserve applicable properties contract). `OoklaServer.properties` is the single authority for native service ports. Other configured ports are optional, advertised/inventoried with verified reachability and usable only as genuine fallback. Never make 5060, 8443, 22 or UAEG ports mandatory, silently open ports, auto-rewrite operator properties, or bind duplicate services to the same socket. Distinguish outbound DNS/HTTPS from public inbound requirements.
- Controller-only control service remains available on 8080; do not register it as native capacity. Preserve local native/data-plane independence on node and dual-role controller when control is unavailable. No measurement payload relay through controller, peer or Worker; no per-session cross-VPS aggregation claims without official client evidence. Multi-user aggregate capacity is the supported target.
- Keep the hybrid migration frozen until controller and node requirements are independently proven and the operator authorizes next stage. Do not remove/reconfigure an existing hybrid deployment or activate direct-edge measurement as part of discovery development. Preserve useful research and isolated historical experiments; native direct measurement is default.
- VPS-0 live rollout remains subject to documented G1–G7 or separately revised authorization. This prompt authorizes repository integration and controlled lab work, not production changes or premature release to unattended production updates.

### 2.1 NodeActive is opt-in, absent by default (NEW — exact requirement)

`NodeActive` is a case-sensitive optional controller setting. **It must NOT appear in `.env.example` or in any automatically downloaded default controller `.env` template, not even as a commented placeholder.** Document it in README/CONTRACT and controller runbook instead. The operator manually adds `NodeActive=1` when desired. Do not insert it into generated or existing `.env` silently.

| Role/configuration | Required behavior |
|---|---|
| controller, variable absent | Controller-only; control/discovery/inventory/admin available; no native measurement service/candidate or native capacity advertisement |
| controller, `NodeActive=0` | Same controller-only behavior |
| controller, `NodeActive=1` | Master Controller AND one independent native node; same canonical identity/role mapping, counted once, node health and measurements use configured ports |
| controller, malformed value | Reject invalid configuration clearly before service changes; never silently activate node role |
| ordinary node | Native node role by definition; controller-only flag does not confer authority or disable normal node operation |

Test absent/0/1/invalid, controller reachability in both modes, role transitions, persisted identity, removal from native candidates, no double counting, no privilege escalation. Controller's discovery identity remains known to all peers regardless of measurement participation. Keep one Go product; role/config differences need not create unrelated binaries.

## 3. P0: finish trust and membership correctness before public control exposure

Read F01–F14 in handoff and inspect updated code, including `internal/swarm/agent.go`, `identity.go`, `gossip.go`, `swarm.go`, `internal/control/api.go`, `cmd/speedtestserver/main.go`, `internal/httpapi/`, `guest/src/worker.ts`, installer/updater and CI. Reproduce existing regression tests; each finding gets evidence at final SHA and status. In particular:

- Explicit ToS acceptance must be verified from durable installer/runtime consent; remove hardcoded acceptance and implicit consent. Dedicated host declaration, current version, opt-in administrative authorization, role and identity binding, revocation and exit. No acceptance by merely running sudo or by default env fields. Refusal cannot enroll. Preserve genuine consent on reinstall; material policy change requires fresh consent.
- Wire real trust anchors and controller signer/delegation into runtime; offline root trust private key stays offline; protect online controller and independent release signing keys, use distinct scopes. No nil trust/signer in a supposedly active authority. No shared universal credential as permanent peer or operator authority. Protected control requires authenticated TLS with valid trust; self-signed/plaintext native compatibility must not silently weaken protected control. Reject invalid/untrusted identities, unknown network, stale policy, replay and role forgery. Never accept a certificate simply because it is self-signed.
- Stable canonical NodeID derived from cryptographically generated Ed25519 public key fingerprint, full key binding checked at enroll/rejoin. Existing 128-bit hexadecimal fingerprint representation can remain if compatible and collision handling is enforced; full fingerprint may be used with migration evidence. Private key local only, mode/ownership protected, no key dumps, no private-key transfer or encoding-as-security claims. Use NodeName + short fingerprint for human display, canonical NodeID for durable joins. No identity change on IP/name/software changes, no duplicate registration after reinstall.
- Complete durable controller registry and node cache. Verify persistence errors, locking, recovery, corrupt/disk-full handling; do not acknowledge persisted membership if write failed. Fix identity/role lookup concurrency, revocation tombstones, member cap on rejoin, signed full membership records, monotonic revisions, valid time windows, same-revision conflict and deduplication. Re-enrollment cannot bypass revocation. Distinguish owner assertions from controller authority assertions. Node/Guest cannot mint controller grants. Keep privileged operations disabled when trust is unavailable; native speedtest remains safe.
- Enrollment and sync must be wired through actual executable and installer configuration, not just test constructors. Authenticated heartbeat, verified external reachability and native health, last-seen tracking and transitions online/offline/suspect/degraded/draining/revoked. Never equate registration or a public health endpoint with actual native readiness or management access. Add bounded timeouts, rate/resource limits, privacy-safe logs.

## 4. Controller and true P2P runtime — P1/P2

Complete remaining Phase B/C runtime work, not just methods or unit-level primitives. Implement verified peer discovery, signed membership/endpoint metadata, bounded neighbor exchange with anti-entropy and durable peer cache. All legitimate reachable members converge to the same authoritative directory, without O(N²) persistent full mesh. Controller maintains authority, nodes learn topology only. Controller endpoint changes and optional port changes must propagate via signed information; each node's IP/endpoint changes retain identity. Handle NAT accurately: report externally observed reachability, do not pretend inbound access exists merely from local socket. Avoid unbounded automatic probing of arbitrary destinations; only known/authorized membership endpoints. No public scanning or forwarding measurement traffic.

Mandatory scenario: node81 has been offline long enough to retain only a known node98; node98 knows node76; node76 knows node54; node54 knows node198; node198 still knows the active swarm/controller. Use >=100 logical identities with these labels (not necessarily contiguous numbering), true sparse neighbor seed state; demonstrate bidirectional discovery, node81 appears once, everyone reachable learns valid membership, addresses and controller location. No manual injection of full registry to simulate convergence, no invalid trust reset. Also test actual multiple independent daemon processes with 8080 in isolated network namespaces or distinct lab hosts; the previous single-process agent test is insufficient. Restart, simultaneous IP change, stale DNS, network partition/rejoin, long-offline state, lost last seed and controller unavailable. Explicitly state impossibility if no reachable known peer/seed exists; recover when a valid path returns. Do not elect a new controller without operator-authorized trust recovery.

Cloudflare Worker: optional Free-tier discovery-only Guest, independent persisted last valid signed snapshot/manifest, not fixed-origin proxy; no control authority, no admin credentials, no exact addresses, no private keys, no measurement payload relay. Verify current official CF limits and use low-volume bounded cache, refresh and backoff. With optional scoped API token, operator-authorized controller can maintain discovery resources; no token on ordinary nodes. Support no-CF mode, outage, old origin unreachable, invalid/stale snapshot, quota exhaustion and recovery. Keep native traffic independent. Do not activate legacy edge traffic as workaround. If no CF credentials/environment, implement/test isolated equivalent and mark live CF test BLOCKED, not PASS.

## 5. Dedicated-host administration and UAEG continuity

The membership policy requires dedicated independent VPS/server, not mixed workloads. Owners explicitly authorize controller-side root-level administration of enrolled dedicated hosts, subject to lawful ownership, provider policy, recorded consent and ability to revoke access by leaving. Update ToS and runtime consent checks accordingly; never represent ownership as transferred or consent as irrevocable. Verify that an authorized administration route exists before classifying a node as fully managed.

Controller is the only authorized initiator of project maintenance. Ordinary nodes and Guest do not administer other hosts. Keep native network-facing daemon least privilege. Implement controller-managed typed operations for Swarm lifecycle (validated config, diagnostics, restart, drain, repair of project-owned files/services, signed update/rollback, approved service-related dependency maintenance) through a narrowly scoped, audited local privilege boundary. General root administration uses an established, owner-approved administrative channel, not a new arbitrary command/shell or script-delivery endpoint exposed over the swarm. No shared root password, private key distribution, hidden persistence, command propagation among peers, or bypass of host owner controls. Controller's root authority/readiness must be demonstrated using a harmless authorized diagnostic and audit record, not inferred from sudo used for install. Record status separately (enrolled, online, reachable, healthy, managed). If root-level administration cannot be proven, report managed readiness BLOCKED and do not claim production ready. Native health must not be disrupted solely by absence of admin access.

Existing UAEG is a development asset. Do not delete, stop, disable, replace, rotate credentials, change port/firewall/config, revoke existing access, or interrupt its availability. Verify controller can use the existing owner-authorized UAEG interface on designated hosts, through supported APIs, with secrets provided separately and not logged. Demonstrate non-disruptive diagnostic where authorized; compare before/after health and configuration. New VPS-2 installation must not require UAEG or another public port. Do not invent an administration path to VPS-2; its owner's approved access and typed maintenance capabilities must be validated separately. No test of unrestricted remote root operations on unapproved hosts. Root authority of controller does not extend to node/Guest processes. If unavailable, report blocker and preserve native service.

## 6. Geographic inventory and readable node identity

Required node `.env` fields, exact spelling:

```dotenv
NodeName=""
NodeAddress=""
NodeCity=""
NodeProvince=""
NodeCountry=""
```

Meaning: physical location of server facility, not owner's residence. Validate input safely (Unicode, whitespace, length, no injection); persist on controller alongside canonical NodeID, role, endpoint(s), public key/fingerprint, region, software version, health/status, timestamps and measured capacity, with schema versioning and protected access. NodeName can change without minting keys; use display name + short hex fingerprint for dashboard, never use display name as auth. Prepare map-ready inventory/API/export, optional validated coordinates and confidence/source; do not invent geocodes or publish exact physical addresses in public Worker, P2P metadata, unauthenticated endpoints or logs. Dashboard UI may be simple; data correctness is mandatory. A basic operator-only status view/CLI is acceptable at this milestone; do not spend the task building a fancy dashboard at cost of installer/core.

## 7. Configuration-first, resumable one-command installers — P0 release blocker

Implement separate stable entrypoints for controller and node, e.g. `install-controller.sh` and `install-node.sh`, sharing a maintained installer core. Use Go/release binaries and verified artifacts; normal user must not need Go compiler, git clone, manual dependencies or systemd configuration. Use one actual documented Bash-from-URL invocation for each role, including verification against trusted version/release anchor; do not claim example/unpublished URL is working. Bootstrap should be stable, secure and repeatable; no blind execution of unverified mutable remote code. Make commands copyable, actually test fetching from published authorized release location, and redact all credentials. A curl/wget precondition or approved verification bootstrap is acceptable when documented.

**Required first-run algorithm (operator's latest instruction, overrides old V2):**

1. Resolve deterministic dedicated working/pull directory for that role and create it first. Pick safe conventional path, document absolute path and how user can locate it; do not scatter files or assume caller's arbitrary cwd. Avoid symlink/traversal and unsafe permissions. Project files must live in this designated location; config files are never tracked with secrets.
2. Check for `.env` AND `OoklaServer.properties` in that directory. If either is absent, download/create only the missing official-format template(s) from trusted source. If both absent, prepare both. Preserve any existing file byte-for-byte. If download fails, stop visibly; no partial install. `.env` protected, no secret values prefilled. Default controller template omits NodeActive entirely.
3. If any file was prepared on this run, stop in explicit `CONFIG_REQUIRED` state, print both absolute file paths and a brief edit checklist, and print the **same** role-specific URL command to resume. No service install/start, enrollment, user creation, privilege grant, firewall change, or destructive action before both files are reviewed and valid. Preparing workspace/templates and verification only is allowed. Do not auto-accept ToS or force an interactive editor. Return documented status suitable for automation, distinct from installed success.
4. On rerun (or first run when both already exist), validate both files, role, required identity/location/consent, authorized administrative enrollment policy, port sets, TLS config intent, conflicts, OS/arch, dependencies and artifact authenticity. Parse dotenv as data, not arbitrary shell sourcing. Reject duplicate/conflicting keys or invalid values with actionable error; do not overwrite or silently correct user config. No live service modification until preflight succeeds.
5. Only then install necessary dependencies and verified binary, provision directories/permissions/units, preserve state, identity and user files, enable+start service automatically, validate actual health and discovery/enrollment status. Role-specific settings must reach runtime (no STS_DISCOVERY versus MASTER_API mismatch). Use durable state and safe rollback. If controller unavailable, native node may run pending enrollment with clear status; do not report full swarm success. Existing installs must not be broken by a failed rerun. Installer output distinguishes CONFIG_REQUIRED / CONFIG_INVALID / INSTALL_FAILED / NATIVE_READY_PENDING_ENROLLMENT / ENROLLED / MANAGED_READY, or documented equivalent; controller-only status appropriate to its role.
6. Rerun same command on valid installed host: idempotent, no environment truncation, no new identity, no duplicate units, no unnecessary restart. Protect deliberate user changes. Support recovery and leave/uninstall only within project-owned paths; preserve UAEG and unrelated services.

Template rules: `.env.example` follows original SpeedtestServer organization (required sections first, optional later); map old keys explicitly, remove obsolete hybrid-specific settings from swarm default rather than importing blind. Provide node and controller templates as needed, both using the same field conventions. Controller `.env` must not contain `NodeActive` by default. `OoklaServer.properties` uses official binary key names, grammar, defaults/SSL semantics as empirically verified; project may ship 8080-only configured example for this deployment, do not confuse project port policy with official external hosting requirements. Do not silently rewrite operator values. For VPS-2 prove operation with only 8080 TCP/UDP externally open and all lists configured according to project contract. No extra mandatory inbound port. If official external registration requires different conditions, document separately; do not claim official acceptance.

### 7.1 Systemd lifecycle and update correctness

Default successful install automatically enables and starts all required role-specific services. Auto-start on server reboot; automatically restart unexpected exits (including clean unexpected exit), with bounded backoff and sensible crash-loop limits. Respect intentional `systemctl stop`, leave/uninstall, maintenance drain and invalid config; no watchdog that resurrects deliberately removed service. Validate actual boot/reboot or isolated equivalent, unexpected process exit/crash, restart, update and reinstall. Preserve privileges and secret permissions; root-owned executable. Don't make native process depend on reachable controller.

Finish signed release/update lifecycle: trusted artifact/version/platform binding, anti-rollback except authorized LKG recovery, freshness, safe origin, scoped token, locking, staged validation before swap, robust recovery on start failure or interrupted swap, post-update protocol health and rollback proof. Ensure automatic update scheduling is correctly installed/configured, canary and operator control, never publish an unapproved production upgrade that auto-deploys on existing hosts. Protect configs, identity, consent and registry through every lifecycle. Fix current updater cases where failure exits before rollback. Test invalid signatures, corrupt/partial download, storage failure, downgrade/replay, concurrent update and recovery.

## 8. Verification gates — run, measure, show proof

Re-run all T01–T18 from V2 using updated V3 semantics. Keep IDs stable for historical tracking; T01 adds controller-only default and NodeActive matrix, T17 replaces prior manually prepared file assumption with prepare/pause/resume flow, T13 is PENDING for real VPS-2 until operator actually deploys. Add subtests rather than inventing a new scoring framework.

| Gate | Minimum proof for this execution |
|---|---|
| T01 | Real controller-only and controller+node modes; separate native node; 8080-only sockets; role auth and negative paths |
| T02 | Durable Ed25519 identity, explicit consent and authority, nonce/replay/ID/role checks, revocation, persistence and actual runtime enrollment |
| T03 | Independent daemons with real peer exchange, persisted topology and no central-only polling |
| T04 | Sparse >=100-member chain case node81→98→76→54→198, verified bidirectional convergence |
| T05 | Signed IP/port changes, stale DNS, long-offline recovery, partition and merge, restart, no identity reset |
| T06 | Controller/Worker outage; native independence + peer exchange; privileged stale trust fails closed |
| T07 | Independent signed CF discovery cache; invalid/stale/quota/outage cases; no-CF independence; live proof only if authorized |
| T08 | Controller-only authorized typed maintenance, privilege isolation, deny peer/guest/anonymous/revoked; audit |
| T09 | Signed update, rollback, replay/failure/interruption, concurrent job and config preservation |
| T10 | Native parity differential and official unmodified client lab; no unsupported real-service acceptance claims |
| T11 | 100 nodes and 1000 simulated identities, resource and throughput metrics; compare V2 thresholds with matched environment |
| T12 | Security/fault tests, race, disk/corrupt state, malformed traffic, abuse bounds, clock skew, key/revocation failure |
| T13 | Authorized real deployment evidence and soak; VPS-2 remains PENDING; isolated equivalent marked LAB only; VPS-0 rollout gates preserved |
| T14 | Consolidated main, clean tree, CI, verified release and documentation, no artifact/secrets, reproducible handoff |
| T15 | Dedicated-host ToS, explicit versioned consent, owner-authorized admin path, revocation/uninstall; no false root claim |
| T16 | Physical inventory fields, persistent readable identity, admin-only detailed data, map-ready schema/API |
| T17 | Both role installers, actual URL fetch, config-first stop/resume, preserve config, NodeActive absent default, 8080-only and lifecycle tests |
| T18 | Existing UAEG availability unchanged and legitimate controller usage proven where authorized; no UAEG dependency for clean node |

Run `go build ./...`, `go vet ./...`, `go test ./...`, `go test -race ./...`, supported amd64/arm64 builds; relevant fuzz, benchmark, Worker typecheck/test, shell lint, installer integration, release integrity and dependency/security checks. Ensure E2E binary fixture is built by test harness and no tests falsely pass due to skip or cached binary. Use distinct processes/network namespaces with independent 8080 sockets; do not claim impossible merely because two listeners in one namespace conflict. Include assertions for absence of NodeActive in templates and actual default controller-only behavior. Capture sanitized reproducible commands, exit codes, versions, test count, skips, logs and exact commit. CI must cover full applicable suite; failing tests fixed rather than disabled. Keep previous native TLS/ALPN/SSL/WS/WSS/NetGauge/UDP/HTTP behavior and legitimate byte accounting. Verify actual supported official binary properties, unmodified official CLI and Host Tester in authorized lab; no fabricated public results or manipulation. Distinguish protocol parity from official platform acceptance and unsupported one-session aggregation.

Minimum practical installer lab: clean supported Linux/systemd environment; only 8080 TCP/UDP inbound at node, permitted outbound DNS/HTTPS. Fetch same bootstrap twice; first prepare and stop (assert no service installed), edit fixture values, second install; test one-missing-file and invalid-config no mutation, preexisting valid files, repeated command, failure rollback, NodeID persistence, automatic restart and enable/boot behavior. Controller-only mode discovers node; enable dual role only by manual `NodeActive=1` and verify both modes. Confirm registration, actual heartbeat, externally reachable endpoint, native health, peer exchange, inventory and authorized management status. Mark anything untested as PENDING/BLOCKED with cause. Lab success is prerequisite for handing command to owner, not proof VPS-2 is live.

## 9. Documentation and main merge are deliverables — NOT optional

**Update/create root `README.md` and root `CONTRACT.md` after implementation and before final integration.** CONTRACT is current binding product contract, not duplicated historical prompt; must explicitly state roles, NodeActive absent default, native independence, properties-only port authority, controller-only admin, dedicated-host consent, P2P/Worker limits, UAEG continuity, installer pause/resume, no hybrid migration yet and measured readiness. README must be concise practical entrypoint with real commands, separate controller/node install, workspace paths and two-file edit flow, exact current configuration names, manually added NodeActive=1 example in docs only, output/health interpretation, release/version and link to docs/context and current CONTRACT. Do not claim unsupported features as implemented. Correct old README references to v0.1.0 and stale known gaps only with evidence. If a feature is incomplete, document honestly.

Synchronize ToS, SECURITY, architecture, protocol parity, feasibility, operations runbooks, recovery, deployment/migration gates, learning module provenance, `.env.example` and template locations, acceptance matrix and CI/release instructions. Keep `docs/context/` historical records intact; explicitly annotate supersession via current CONTRACT/README. Maintain `report/` concise per-phase notes with baseline, changes, tests and risks, and final `report/FINAL_SWARM_READINESS.md` with all T01–T18 and F01–F14 status, evidence paths and final SHA reference (use report commit parent or explicit post-merge verification for self-reference). No credentials, private keys, tokens, detailed physical addresses or sensitive raw network logs in public repo. No duplicated unnecessary artifact folders.

## 10. Execution order, stopping conditions and operator handoff

A. Verify all refs/context, consolidate branches and protect baseline.  
B. Remediate P0 trust/consent/persistence/role and config wiring.  
C. Implement controller-only/dual-mode, heartbeat, inventory, endpoint and authenticated peer runtime.  
D. Complete self-healing/CF independent discovery and failure tests.  
E. Complete authorized administration integration, UAEG preservation, signed updates, separate installer preflight/pause/resume and service lifecycle.  
F. Run parity, lab integration, fault/load/CI; remediate until gates required for code/installer are proven. Update README and CONTRACT.  
G. Integrate all legitimate branch work into main when code/review/CI gates pass; verify merged SHA and docs. Publish only authorized signed installer artifacts needed for verified operator handoff, without triggering unauthorized production upgrades.  
H. Deliver final status and tested install command for VPS-2. VPS-2 deployment and actual real-node acceptance occur later by operator. Hybrid migration is outside this execution and stays deferred.

Required final report to operator:

- Actual refs inspected, merge decisions, final main SHA, CI links, clean working tree evidence, documents updated.
- Gate-by-gate T01–T18 and F01–F14 matrix with exact source/test evidence, severity and remediation status; distinguish independent test vs historical report. Full PASS only with complete evidence.
- Exact working, verified URL command for controller and VPS-2 node, role workspace absolute path, expected first-run output, two config file paths, same rerun command and post-install status verification. Do not provide guessed URLs or call installer ready if any P0 or installer gate failed.
- Explicit GO/NO-GO separately for lab, VPS-2 installer handoff, production swarm and official compatibility/acceptance. Production GO cannot precede actual required multi-VPS/stability gates; VPS-2 remains NOT DEPLOYED/PENDING until owner confirms. Include what operator must verify after running command and rollback/leave procedure.
- UAEG non-disruption evidence or unverified status; authorized admin readiness per host without exposing secrets. If live credentials or access absent, report narrowly scoped blocker; proceed with everything else possible. Do not request or expose credentials in public outputs.
- No further master prompt creation or unrelated features. Do not migrate hybrid mode. No work left in unmerged branches without explicit, technically justified disposition. Do not claim production-ready on partial work.

**Definition of done for this agent session:** integrated and reproducible controller/native-node implementation on main (or precise merge blocker), secure configuration-first installers proven in isolated 8080-only lab, NodeActive absent default and manual opt-in correct, real P2P and health checks demonstrated, signed maintenance/update boundaries and UAEG continuity respected, README/CONTRACT current, verified command ready for operator only when lab release gate passes. Real VPS-2 deployment is not part of this task. Finish with evidence, not promises.
