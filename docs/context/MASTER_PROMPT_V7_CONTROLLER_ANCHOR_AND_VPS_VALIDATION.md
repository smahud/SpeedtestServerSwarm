# MASTER PROMPT V7 — Controller Anchor, Force Rediscovery & Real VPS Qualification
## Continue V6; deliver a verified VPS-2 production-beta handoff

Repository: https://github.com/smahud/SpeedtestServerSwarm
Operator decision/clarification: 6 December 2026.
This is a focused continuation, NOT a redesign. Keep working V6 source and
close newly identified real gaps. Do not deploy VPS-2; the operator does.

## 0. Authority and non-negotiable documents

Read the latest main version of these documents completely before work:
1. `README.md`
2. `CONTRACT.md` — binding §0.1–§0.5
3. `TERMS_OF_SERVICE.md` — version `tos-2026-12-06`
4. `docs/architecture/controller-discovery.md`
5. `docs/context/START_HERE.md`
6. `docs/context/CURRENT_STATE.md`
7. `report/REQUIREMENT_TRACEABILITY.md`
8. V6 report `report/2026-12-05-v6-beta-completion.md`
9. V6 prompt `docs/context/MASTER_PROMPT_V6_SWARM_BETA_COMPLETION.md`
10. V5/V4/V3/V2 requirements, ToS/security/installer/runbooks and learning
    research as referenced by START_HERE.

Read-only companion references:
- `smahud/SpeedtestServer`: CONTRACT, README, START_HERE,
  SWARM_NODE_MODEL, official CLI testing guide, protocol parity, Host Tester,
  and PR #4/#5 research (locate exact files from the tree).
- `smahud/uaeg`: only to understand and preserve existing authorized
  development/administration paths. Do not modify companion repos unless
  explicitly authorized.

CONTRACT and README are binding. Do not weaken, delete or relabel a failed
requirement as optional. User's latest clarification supersedes older
implementation assumptions where they conflict.

## 1. Current verified baseline — recheck before acting

At the 6 Dec audit:
- Latest main: `254ed3f09738608a07186ae4d49ebcc121400d7a`.
- PR #5 V6 beta completion merged.
- Published `v1.4.0-beta.2` tag:
  `5962783ce4b493ee86883f528e94691f0e5b8971`; its CI
  `47576592798` green.
- Post-release main code commit `064caa0c156e29165f6e4a9584202a6ca6bd341f`
  CI `47579975096` green.
- Latest main docs commit `254ed3f` CI `47580259048` RED:
  build/vet and scale-lab pass; unit test failed at
  `TestControllerMigrationViaPeerGossip` with TempDir cleanup error
  ("directory not empty"). Fix the actual deterministic cleanup race.
- CI push filter currently covers main, integration/** and v6/** only.
  Ensure every V7 work branch triggers CI (prefer all branches).
- V6 F26–F29, F22 typed operations, F17 Worker substrate and F23 lab scale
  work is valuable and should be preserved.
- V6 did NOT deploy the Swarm controller on VPS-0 or make the live Guest
  functional. VPS-2 was not deployed. Do not use beta.2 as the VPS-2 handoff.
- New operator gates F30–F32 and T19–T23 are OPEN. Current VPS-2 verdict
  is NO-GO until they close.

Re-fetch main, all branches, PRs, tags, releases, CI and source diffs.
Review the ancestry of all old branches for unique unmerged work. Preserve
user work; no force-push; no duplicate implementations. Do not assume this
checkpoint is still current.

## 2. Product invariants

### 2.1 Official Ookla clients only
The server adapts to original, unmodified official Ookla clients.
Authentic official Speedtest CLI is mandatory end-to-end acceptance.
Preserve official web/mobile/desktop compatibility. NO custom client,
modified client, unofficial replacement, custom measurement protocol,
plugin, synthetic result, result manipulation or client impersonation.
Unit tests, protocol fixtures and probes are diagnostics, not acceptance.
Record client provenance/version and genuine test observations. Use only
authorized, non-disruptive tests. Do not bypass CAPTCHA/portal or publish
misattributed results.

### 2.2 Cooperative native swarm
Centralized administration, decentralized verified discovery, independent
native measurement endpoints. Every authorized node learns, retains,
exchanges and reconciles current verified NetworkID/controller locator,
peer identities/endpoints, roles/capabilities, Guest locators, membership,
freshness and revocations. Bounded transitive P2P gossip; no full mesh.
Controller outage must not stop existing native service or authorized
peer discovery. No node promotes itself to controller. The “1000 nodes”
scenario is up to 1000 members of the SAME NetworkID; unrelated NetworkIDs
are not federated implicitly.

Eligible native endpoints cooperate to serve genuine independent official
client sessions. No payload relay through controller/peer/Guest and no
unsupported single-session multi-VPS aggregation. Prove distribution via
actual official client behavior; if impossible under official protocol,
record evidence and ask the operator, never build a custom client.

### 2.3 Stable controller identity vs mutable address — core V7 task
- The current bootstrap seed is
  `speedtest.yapsidarussalam.or.id:8080`. It is an initial locator, NOT
  the trust anchor and NOT permanently hard-coded.
- Stable authority is the persistent controller signer identity / NetworkID.
  Keep the same controller key, NetworkID and node identities across domain,
  public IP, TLS endpoint and route changes.
- Key rotation/compromise recovery is a separate root-authorized ceremony;
  never regenerate the controller signer just because the address changes.
- Add a durable monotonic `locator_revision` independent of membership
  `SnapshotDoc.Revision`. A locator-only change and a manual force
  re-announce must increment it even when membership is unchanged.
- Signed locator state contains NetworkID/controller identity, locator
  revision, canonical primary API URL, bounded fallback URLs, optional
  previous locator/grace metadata, issued/expiry/lease, and approved Guest
  locator list. Persist atomically BEFORE publish/ack.
- Consumers reject bad signature, foreign NetworkID, stale/rollback,
  equal-revision conflict, expired lease, unsafe endpoint, redirect and
  SSRF/DNS-rebinding. Persist last-known-good before acknowledging.
- The original `STS_MASTER_API` is a seed fallback only; a newer verified
  signed locator wins.

### 2.4 Manual controller dashboard/API operation
The operator must be able to open the controller dashboard and choose
**Change / Force Re-announce Controller Locator**. Support:
- changing canonical primary endpoint and optional fallback URLs;
- force re-announcing the current endpoint without changing it;
- preflight of URL/scheme/port/DNS/public IP/TLS/health and signed discovery
  with the SAME NetworkID and signer;
- durable locator revision increment and signed announcement;
- durable audit event and bounded retries;
- direct bounded push to reachable known nodes, publication to configured
  Guest workers, then P2P transitive dissemination;
- acknowledgement tracking, last-observed controller health, Guest status,
  current/fallback URLs, revision, last publish time, online/suspect/offline/
  unknown counts and members still pending.

The repository currently has NO dashboard UI and NO manual announce route.
Implement the smallest secure controller-only dashboard/API necessary; do
not build a large SPA. Suggested API surface:
- `GET /swarm/v1/admin/discovery/status`
- `POST /swarm/v1/admin/discovery/announce`
Exact route design may be improved, but controller operator auth is
mandatory. No token in HTML source, URL, localStorage or logs; use secure
operator auth and CSRF protection for browser sessions.

If old domain is already unreachable, operator must access controller via
known new IP/domain or trusted local/SSH tunnel. No system can broadcast from
an unreachable dashboard. Keep old locator reachable during migration grace
when possible; do not rely on redirects.

### 2.5 Critical P2P ingress correctness
Audit found a concrete gap: `NodeMux` currently applies inbound snapshots
directly to Gossiper but does not call `Agent.adoptLocator()`. The Agent
active master URL / `master_locator.json` may remain stale even though the
Gossiper envelope advanced. `gossipRound` can then skip the same revision.
Fix by sharing one verified apply path/callback so EVERY ingress route
(enroll, heartbeat, sync, inbound gossip, outbound gossip, Guest) updates
both Gossiper state AND Agent active locator, then atomically persists and
acknowledges locator revision. Do not just adjust comments.

The existing `TestControllerMigrationViaPeerGossip` uses a fake rescuer
peer and a sentinel enrollment to bump membership revision. Replace/add
real daemon tests with NodeMux and real gossip chain; cover no membership
change, inbound gossip, cold restart, offline rejoin and forged locator.

### 2.6 Guest Discovery is the deputy courier, not commander
Any authorized node may provision/associate a Cloudflare Worker using its
own scoped credentials and permission. Controller's approved signed Guest
list determines trusted Guest URLs; new Guest registration is authenticated
and auditable. Guest is a last-known-good signed bulletin cache/courier:
no admin authority, root, policy, signing key, enrollment, node promotion,
private registry, physical addresses, secrets or measurement payload.

Guest Worker must:
- persist last-known-good verified signed discovery in KV;
- accept already-signed current records from any authorized node after
  verifying the pinned controller key, NetworkID, revision, freshness,
  expiry and monotonicity;
- never replace good data with forged/stale/conflicting records;
- automatically follow the newest verified controller locator as refresh
  origin; `SWARM_ORIGIN` is initial bootstrap/fallback, not permanent
  dependence on VPS-0's old domain;
- share its locator list in signed controller state so nodes and other
  Guests automatically learn it;
- distinguish live controller health from cached/stale data;
- work with no-CF mode, bounded KV writes and no paid requirement.

Current gap: DiscoveryDoc has `guest_locators`, but SnapshotDoc does not;
Agent GuestBootstrap is static `STS_GUEST_BOOTSTRAP`; no proof all nodes
automatically adopt updated Guest URLs. Live Worker was reported with
TRUST_PUB unset and /discovery,/publish 503. Close F31/T20. After VPS-0
controller signer is verified, pin its PUBLIC key in Guest and verify live
/healthz, /discovery (200 and signature-valid), /publish (authorized
signed record accepted), KV cold restart and new-origin update.

### 2.7 Mandatory root-equivalent controller authority
The original operator decision is binding: only dedicated VPS/server for
this project; every managed node installer requires explicit current ToS
consent granting the Master Controller root-equivalent administrative
authority for project operation, maintenance, updates, recovery and
operator-authorized root-level commands. This is NOT optional
`--admin-authorized` consent and NOT satisfied by V6's small typed-only
operation set.

Implement a secure local privileged executor on each node and a
controller-to-node authenticated/encrypted, controller-signed channel over
the existing mandatory 8080 control surface. Include identity binding,
replay/sequence protection, expiry, durable audit, revocation and safe
execution. Only controller can originate root actions; no peer/Guest/node
authority. No shared root password and no unauthenticated public shell.
Do not silently reduce the controller to a fixed small typed allowlist;
the operator requires UAEG-equivalent root-level capability. Preserve
existing UAEG during development; it is not a new-node runtime dependency.

ToS is now `tos-2026-12-06`. Update Go `ToSVersion`, installer flags,
consent records, enrollment proofs, tests and docs. Existing old consent
must fail closed and require re-acceptance of the new version. Do not claim
root-managed readiness until real-host authorization is demonstrated.

## 3. New requirements to close

- **F30 / T19 P0:** controller stable identity, separate durable
  locator_revision, manual dashboard/API change + force re-announce,
  bounded direct push + Guest + transitive P2P, node apply/ack through
  every ingress, observed health and coverage reporting.
- **F31 / T20 P1:** automatic signed Guest locator propagation to every
  node/Guest, Guest origin rollover from latest verified locator, any-node
  provisioning/association, live TRUST_PUB/Worker verification.
- **F32 / T21 P0:** mandatory root-equivalent controller authority and
  ToS version migration; real controller-only privileged execution.
- **T22:** use operator-supplied credentials to qualify VPS-0 and VPS-1
  before VPS-2. Credentials are appended by the operator BELOW this prompt
  in the private handoff; never request that they be committed or copied
  into docs/reports.
- **T23:** every pushed commit has a GitHub Actions run and is green before
  the next milestone/commit. No skipped CI, disabled jobs, branch-filter
  holes, continue-on-error or fabricated green state.

Preserve and revalidate ALL prior T01–T18, F01–F29. V6 closed-lab work is
not to be repeated without a failing reproduction. Preserve F23 scale
results, but re-run after code changes. Add new regression evidence and
update traceability to T01–T23/F01–F32.

## 4. VPS-0 and VPS-1 qualification using operator credentials

The operator will append SSH/access credentials separately below this
prompt. Use them only in the authorized execution environment. Never echo,
log, commit, upload, place in screenshots, write to reports or store in
GitHub any password, private key, token, cookie or secret. Redact command
output; delete temporary credential copies. If an access method cannot be
used, state the exact limitation without exposing credentials.

### VPS-0 — intended Master Controller
1. Read-only preflight FIRST: OS, current services/processes, listeners,
   :8080 ownership, DNS A/AAAA, TLS certificate/SAN/chain, firewall,
   existing UAEG and any OoklaServer/other workloads. Backup relevant
   project config/state before any authorized change.
2. Do not kill/replace an existing service or take over port 8080 without
   identifying it and proving it is safe. Preserve UAEG and unrelated
   services/ports/firewall/DNS. If a conflict exists, stop and report.
3. Once the final signed candidate is ready and controller deployment is
   authorized, install/update ONLY this project's controller with the
   verified config-first signed installer. Default NodeActive absent/0
   means controller-only; do not add NodeActive=1 unless operator expressly
   authorized it. Preserve the persistent controller signer and NetworkID.
4. Verify from local and external paths: health/readiness, signed
   `/swarm/v1/discovery`, correct canonical locator
   `speedtest.yapsidarussalam.or.id:8080`, signer fingerprint, NetworkID,
   locator revision, Guest list, TLS and 8080 behavior. A plain /health
   200 alone is insufficient; previous /discovery 404 must be resolved.
5. Export ONLY the controller PUBLIC trust key to approved node/Guest
   configuration. Never copy the private signer key off VPS-0 or into Git.
6. Configure the already deployed Guest with the verified controller
   public key and current origin; verify live signed discovery/publish/KV
   behavior. Keep credentials in Cloudflare secret storage only.
7. Exercise force re-announce on VPS-0 using the same current endpoint
   first. Do NOT change production DNS or the real canonical endpoint
   during tests without explicit operator approval. Use a disposable lab
   or safe secondary endpoint to test domain/IP migration and rollback.
8. Test controller reboot/restart and ensure signer, NetworkID,
   locator_revision and current endpoint persist.

### VPS-1 — existing official Ookla F-Node (reported ID 75239)
1. Default to READ-ONLY validation. Do not alter the registered Ookla
   service, OoklaServer.properties, DNS, certificates, firewall, ports,
   systemd, UAEG, or release binaries without separate explicit approval.
2. Verify actual service ownership, official server identity/ID 75239,
   native ports/TLS, official binary version, health and existing UAEG
   continuity. Determine whether VPS-1 is currently a Swarm member; do not
   assume it is. If membership requires installation/migration, present
   a safe plan and wait for authorization; never overwrite the official
   production server with the Swarm installer.
3. Use authentic unmodified official Ookla CLI only, from an authorized
   official source. Use a documented non-publishing test path if needed;
   record hosts override/mock details honestly. Do not publish misleading
   results or use custom clients. Verify the genuine official server ID
   where the client legitimately discovers it.
4. Test network reachability between VPS-0 and VPS-1 on the allowed
   existing paths without opening new ports or disrupting production.
5. Record exact observations, time, commands and redacted evidence.

### VPS-2
NEVER SSH into, install, update, modify, or deploy VPS-2. It remains the
operator's final beta deployment/acceptance environment. Prepare exact
verified commands, config paths, consent, expected statuses, rollback and
diagnostic checklist for the operator.

## 5. CI and commit discipline — mandatory

- Fix the current `TestControllerMigrationViaPeerGossip` TempDir cleanup
  race deterministically; do not merely re-run until lucky.
- Fix CI push branch coverage so every V7 development branch and every
  pushed commit triggers all mandatory jobs.
- Before each commit: run relevant focused tests and full local checks.
- Push each logical commit promptly; wait for the exact SHA's GitHub
  Actions to complete GREEN before starting the next logical milestone.
- No CI skip, disabled check, `continue-on-error`, workflow condition
  bypass, manual green claim or merge with red checks. If CI fails, stop,
  diagnose, fix and prove green before continuing.
- Merge tested work to main; preserve unique branch work; no force push.
- At final handoff, latest main HEAD AND the exact release tag must have
  green CI. Run full build, vet, unit, e2e, race, cross-build, installer,
  Worker runtime, scale, security and new migration tests.

## 6. Release and acceptance

Do not deploy beta.2 to VPS-2. After F30–F32/T19–T23 and all old gates
close, cut the next unused coherent SemVer prerelease (likely
`1.4.0-beta.3`; check tag availability), built from the exact green main
SHA. Verify signer, manifests, SBOM/provenance, binary architecture/digest,
all live release asset URLs, installer core pins, updater URL, clean
config-first pause/resume, signed updater and rollback. Run genuine
official CLI tests on candidate and VPS-1 through the authorized
non-publishing procedure. Do not use custom clients.

**BETA_READY:** feature-complete signed release, all mandatory
pre-deployment lab/security/client gates passed, VPS-0 controller
deployed/verified, VPS-1 read-only validation complete, live Guest
functional if deployed, exact installer URLs tested, zero unresolved
critical/high blocker, latest main/release CI green. VPS-2 remains
undeployed.

**BETA_DEPLOYED / production beta starts:** the operator installs VPS-2
with the NEW verified script. All authorized nodes, controller and
configured Guests automatically discover, share and reconcile current
controller/peer/Guest information; locator changes and force re-announce
propagate transitively; controller online/offline and member acknowledgments
are accurate; the native swarm cooperatively serves real original official
Ookla clients. Prove restart, outage, IP/domain change, offline rejoin,
Guest failover, maintenance/root authority and rollback without manual
per-node registry edits.

**PRODUCTION_FINAL:** same functional beta passes operator manual
acceptance and required real stability/compatibility gates (including
specified soak). If defects arise, fix and issue another beta. External
Ookla hosting acceptance remains a separate operator/third-party gate.

## 7. Documentation and final handoff

Update README, CONTRACT, ToS, controller discovery architecture, security,
installer/runbooks, START_HERE, CURRENT_STATE, traceability and evidence
reports as each verified milestone completes. Do not claim unimplemented
dashboard, root authority, live Guest or VPS integration. Preserve historical
V6 evidence with accurate LAB vs REAL labels.

Final response must include:
- exact final main/release SHA, PRs/branch disposition and CI run IDs;
- F01–F32 and T01–T23 evidence matrix with LAB/REAL/BLOCKED/NOT_RUN;
- controller identity fingerprint/NetworkID and locator revision (public
  info only), manual reannounce behavior and propagation/ack coverage;
- Guest URLs/status without secrets, current origin and trust verification;
- VPS-0 validation evidence and exact deployment state;
- VPS-1 read-only validation evidence and confirmation no service changed;
- official Ookla CLI provenance/version and non-publishing/live test details;
- root-authority ToS/consent/executor proof and real-host scope;
- exact next-beta release URLs, checksums/manifests and config-first commands;
- VPS-2 operator checklist, expected status, rollback and diagnostics;
- every remaining blocker, explicit BETA_READY GO/NO-GO.

Never claim VPS-2 deployed. Never include supplied credentials or private
key material in output or GitHub.

START NOW: recover current main and V6 work, fix CI red, close F30–F32 and
T19–T23, qualify VPS-0/VPS-1 with the operator's private credentials, and
deliver a genuinely verified next beta for the operator to deploy on VPS-2.
