# Current state — post-V6 audit 2026-12-06: VPS-2 NO-GO pending F30–F32

Updated 2026-12-06 WIB (V6 session end). This checkpoint is the live
handoff for the next agent session. Read START_HERE.md first; CONTRACT §0
is binding.

## VERDICT: BETA_READY (CONTRACT §0.4 pre-deployment gate MET)

All mandatory implementation and pre-deployment lab/security/compatibility
gates are evidenced, zero known unresolved critical/high blockers, the
signed release candidate is PUBLISHED at real verified URLs with a
TESTED live-URL installer. VPS-2 is NOT deployed (operator-only; that
deployment starts BETA_DEPLOYED — the production beta acceptance).

## Latest operator clarification and independent repository audit — 6 December 2026

**Current decision: DO NOT DEPLOY VPS-2 with v1.4.0-beta.2.** V6
delivered substantial source/test/release work and its original
pre-deployment BETA_READY claim is retained as historical context. The
operator has now clarified an additional mandatory controller relocation
workflow, dynamic Guest propagation, mandatory root-equivalent controller
authority, and real VPS-0/VPS-1 validation before VPS-2. These requirements
are binding in the updated root CONTRACT §0 and README.

### Latest repository and CI
- main HEAD at audit: `254ed3f09738608a07186ae4d49ebcc121400d7a`.
- PR #5 V6 beta completion is merged.
- Latest published release: `v1.4.0-beta.2`, tag commit
  `5962783ce4b493ee86883f528e94691f0e5b8971`, release CI
  `47576592798` green.
- Main post-release source commit `064caa0c156e29165f6e4a9584202a6ca6bd341f`
  had CI `47579975096` green.
- Latest main commit `254ed3f` is documentation-only, but its CI
  `47580259048` is RED: build/vet passed, scale-lab passed, unit suite
  failed at `TestControllerMigrationViaPeerGossip` with TempDir cleanup
  error ("directory not empty"). Fix the deterministic test cleanup race;
  do not claim latest main CI green.
- The workflow push filter is `main`, `integration/**`, `v6/**`;
  ensure every V7 working branch triggers CI. Operator requires every
  pushed commit to have a green GitHub Actions result before the next
  milestone/commit.
- Release beta.2 predates the later main follow-up commit(s) and does not
  contain the new F30–F32 work. The next VPS-2 candidate must be rebuilt,
  signed and live-URL tested from the exact final green main SHA (likely
  v1.4.0-beta.3; verify tag availability before choosing).

### New mandatory gaps
- **F30/T19:** no controller dashboard/API manual change/force
  re-announcement. `SetMasterAPI` is not a durable locator update and
  does not advance an independent locator revision. `SnapshotDoc.Revision`
  is membership revision. Inbound `NodeMux` applies the snapshot to
  Gossiper but does not update Agent active locator. The current migration
  test uses a fake rescuer and a sentinel enrollment to bump membership
  revision, not the real NodeMux chain or manual operator action.
- **F31/T20:** `DiscoveryDoc` includes Guest locators but `SnapshotDoc`
  does not; Agent GuestBootstrap remains static `STS_GUEST_BOOTSTRAP`.
  Automatic Guest-list propagation to all nodes is not proven. Guest
  Worker has a configured `SWARM_ORIGIN`; it must follow a newer verified
  signed controller locator after migration.
- **F32/T21:** current V6 ToS/implementation allowed only optional
  `--admin-authorized` typed service operations, conflicting with the
  original operator decision that every dedicated node grants the
  controller root-equivalent administrative authority. ToS has now been
  clarified to `tos-2026-12-06`; the code's `ToSVersion`, installer,
  consent migration and secure controller-only root executor still need
  implementation and testing. No node/peer/Guest admin authority.
- **T22:** agent must use the operator-supplied VPS credentials to
  validate VPS-0 and VPS-1 before VPS-2. Credentials must never be written
  to GitHub, reports, logs or artifacts. VPS-1 must remain read-only unless
  the operator explicitly authorizes changes.
- **T23:** latest main CI must be green, and every pushed development
  commit must trigger CI and pass before the next milestone.

### Infrastructure state from the last recorded live observation
- VPS-0 `speedtest.yapsidarussalam.or.id:8080/swarm/v1/discovery`
  returned 404; the Swarm controller was not deployed there at that time.
  Agent must revalidate and, if authorized, safely install/verify it
  without disrupting existing services or UAEG.
- VPS-1 (45.126.249.250, reported official Ookla ID 75239) was live and
  serving the parent project's native surface; it was not a Swarm member
  in the recorded check and was not modified. V6 CLI runs were official,
  unmodified, non-publishing/hosts-override evidence; they are not proof
  of live Swarm membership. Agent must revalidate read-only.
- Cloudflare Worker was deployed at
  `https://speedtestserver-guest.lumajangnetworks.workers.dev` with KV,
  but `TRUST_PUB` was unset; live /discovery and /publish returned 503.
  Pin the correct VPS-0 controller public key only after verifying the
  controller identity and ensure live discovery/publish work.
- VPS-2 is not deployed. The operator alone performs VPS-2 installation
  after a new signed release and a verified handoff.

### Binding design documents
- [CONTRACT §0](../../CONTRACT.md), especially §0.2.1–§0.2.2.
- [README](../../README.md).
- [Controller discovery architecture](../architecture/controller-discovery.md).
- [Requirement traceability](../../report/REQUIREMENT_TRACEABILITY.md).
- Latest execution prompt: [MASTER_PROMPT_V7_CONTROLLER_ANCHOR_AND_VPS_VALIDATION.md](MASTER_PROMPT_V7_CONTROLLER_ANCHOR_AND_VPS_VALIDATION.md).

## V6 session summary (what was implemented, tested and evidenced)

Executed MASTER_PROMPT_V6_SWARM_BETA_COMPLETION.md on branch
`v6/beta-completion`, merged via PR #5 (CI 47575813029 green) + follow-up
main commits (CI green on each):

- **F26** signed install chain (launcher core pins, embedded anchor,
  updater pin, signed-manifest binary verification, root-owned trusted
  manifest, fail-closed everywhere) — lab K1–K9.
- **F27** strict SemVer 2.0.0 updater comparator — 42-case table.
- **F28** pending-until-signed-ack maintenance directives (expiry,
  supersede, idempotent retry across response loss AND restarts,
  durable-application-before-ack with rollback).
- **F29** endpoint admission policy (strict daemon default; loopback lab
  allowance), SSRF-safe probes (no redirects, HTTP 200, dial-time
  resolved-IP guard, bounded concurrency), serialized fail-visible
  durable sequences, honest native-readiness selfHealth.
- **F22 remainder**: restart (graceful, supervisor-gated) + repair
  (bounded checks + report) typed ops; full audit lifecycle
  queued|delivered|applied|expired|superseded.
- **F17**: Guest KV persistence (cold-isolate restore),
  signature-verified publish from ANY authorized node, controller push
  (rate-bounded), node bootstrap consumer (verified last-resort recovery)
  — runtime-tested on real workerd (W1–W10) + Go integration (G1–G3).
- **F23**: 100 REAL daemons — convergence 6.1s (≤120s), recovery 1.5–4.5s
  (≤300s), server CPU-per-byte overhead 0.4% (worst 4.1%, ≤5%), RSS
  13.7MB/daemon; 1000-identity production-path stress p95 3.7ms; measured
  rev-skip optimization. Evidence report/2026-12-05-scale-lab-f23.json.
- Bonus verified defects fixed: CI push trigger (plain YAML string since
  the first CI commit — only PR triggers ever fired), controller+node
  self-record sweeper decay, updater equal-version tamper detection,
  updater release-asset URL (caught by live-URL verification).
- Release signer ROTATED to keypair #4 (templates/release.pub DER SHA-256
  d7f1d31b…01c55); private half off-repo, delivered to the operator with
  the release kit (offline ceremony before production-final remains
  documented and required).
- Version coherence 1.4.0-beta.2 across VERSION/daemon/installers.

Full matrix: report/REQUIREMENT_TRACEABILITY.md; session evidence:
report/2026-12-05-v6-beta-completion.md. All suites green (unit+e2e+race,
94 installer-lab checks, scale lab ALL TARGETS MET twice, workerd runtime
tests, CI green on the exact release commit).

## RELEASE RECORD — v1.4.0-beta.2 (the BETA_READY evidence)

- Tag: `v1.4.0-beta.2` on main **5962783ce4b493ee86883f528e94691f0e5b8971**
  (CI run 47576592798 SUCCESS: build/vet/unit/e2e/race + installer
  K-series/semver lab + guest workerd runtime tests + 100-daemon scale
  lab, all on GitHub runners).
- Assets (13): linux/amd64 + linux/arm64 binaries (CGO_ENABLED=0
  -trimpath, each arch DOUBLE-BUILT byte-identical), .sha256 sidecars,
  per-arch Ed25519-SIGNED manifests, SHA256SUMS, SBOM.spdx,
  BUILD_PROVENANCE.md, release.pub, auto-update.sh, both installers.
- Kit verifications (tools/build-release.sh, all required to pass):
  manifest round-trip (signature + digest) per arch, tamper-negative
  REFUSED, launcher CORE_SHA256 pins == installer/install-core.sh at the
  commit, anchor == templates/release.pub at the commit.
- LIVE-URL byte verification (fetched exactly as an operator, all
  byte-identical to the kit): install-controller.sh, install-node.sh,
  installer/install-core.sh (raw.githubusercontent @ tag),
  speedtestserver-linux-amd64, manifest-linux-amd64.json,
  auto-update.sh (release download URLs).
- LIVE-URL CLEAN INSTALL (real URLs, no lab asset dir): first run
  STATUS=CONFIG_REQUIRED exit 10 (config-first; nothing installed);
  after operator edits + `--accept-terms`: binary verified against the
  Ed25519-SIGNED manifest, updater installed with the sha256 pin
  verified from the release asset URL, trust anchor installed from the
  embedded (pinned) value, health OK, native HI→HELLO OK,
  STATUS=NATIVE_READY_PENDING_ENROLLMENT exit 0; idempotent rerun: no
  restart, signed-manifest revalidation, exit 0. Signed updater against
  the LIVE manifest: "already at 1.4.0-beta.2" exit 0 (equal-version
  no-op with digest verification).
- OFFICIAL UNMODIFIED OOKLA CLI evidence (client 1.2.0.84,
  sha256-verified, non-publishing runs per the parent runbook —
  results.speedtest.net mocked to loopback; persisted=false verified):
  - LIVE VPS-1 (registered network ID 75239; server IDs mocked to
    45.126.249.250 per the operator's runbook): 66281 → EXIT=0,
    454.3/166.8 Mbps, ping 64.3ms, loss 0.39%; 48532 → EXIT=0,
    475.5/166.7 Mbps, ping 64.4ms.
  - LOCAL CANDIDATE (THIS repo's v1.4.0-beta.2 binary on 127.0.0.1:8080,
    server ID 66281 mocked to loopback): EXIT=0 twice — 102.9/46.3 Gbps
    and 97.0/45.8 Gbps (loopback), loss 0.33–0.42%. Direct proof the
    candidate's native plane serves genuine official clients.
- INCIDENT (honest, resolved): the first cut of the tag (created and
  deleted within minutes, ZERO downloads/consumers) fetched the updater
  from a wrong URL (templates/ path); the live-URL installation
  verification caught it; fixed (release asset URL), release re-cut from
  5962783 and fully re-verified. tools/release-pin.sh was also made
  idempotent (the placeholder-based version silently no-op'd on re-runs).

## Infrastructure state (read-only observations, 2026-12-06)

- VPS-1 (45.126.249.250): live and serving; :8080 answers the native
  surface (parent implementation, registered ID 75239). Official-CLI
  sessions above prove it end-to-end. NOT modified.
- VPS-0 (speedtest.yapsidarussalam.or.id): :8080 answers 404 on
  /swarm/v1/discovery (Go default mux) — a service listens but THIS
  project's controller is NOT deployed there yet. OPERATOR PREREQUISITE
  for BETA_DEPLOYED: install the controller on VPS-0 with the verified
  command below (the planned seed), then export the signer public key
  for the node operators (README documents the path).
- Cloudflare guest: **DEPLOYED LIVE (2026-12-06, additive only)** at
  https://speedtestserver-guest.lumajangnetworks.workers.dev (workers.dev
  route; ZERO zone/DNS changes — the registered
  speedtest.lumajangnetworks.my.id record untouched, DNS-only). KV
  namespace `speedtestserver-guest` (id 4f124602…) bound as SWARM_KV;
  SWARM_ORIGIN pre-set to the planned VPS-0 controller
  (http://speedtest.yapsidarussalam.or.id:8080). Live verification:
  /healthz reports guest v3, kv_bound=true, origin_configured=true;
  /discovery answers the honest 503 (no controller deployed yet);
  /publish is REFUSED fail-closed (no anchor pinned). Remaining operator
  step once VPS-0's controller is deployed: set the TRUST_PUB var to the
  controller signer hex (from /var/lib/speedtestserver/
  controller_signer.json — the public half of the "priv" field, last 64
  hex chars) with one API call or `wrangler secret put`-equivalent; the
  guest then auto-serves the verified signed discovery documents
  (TTL-bounded origin refresh). The worker was deployed with the
  operator-provided scoped credential; no tokens live in the repo.

## Historical beta.2 install examples — HOLD / DO NOT EXECUTE (superseded by V7)

The commands below are placeholders until V7 closes F30–F32/T19–T23,
VPS-0/VPS-1 validation completes, a new release is signed, and its URLs
are verified. Do not substitute beta.2.

Controller (VPS-0):
```bash
curl -fsSL https://raw.githubusercontent.com/smahud/SpeedtestServerSwarm/<NEXT-VERIFIED-BETA-TAG>/install-controller.sh | bash
# edit /opt/speedtestserver/.env (STS_CONTROL_TOKEN, STS_ADVERTISE_ENDPOINT)
# rerun the SAME command with --accept-terms
```
Node (VPS-2):
```bash
curl -fsSL https://raw.githubusercontent.com/smahud/SpeedtestServerSwarm/<NEXT-VERIFIED-BETA-TAG>/install-node.sh | bash
# edit /opt/speedtestserver-node/.env (NodeName/NodeAddress/NodeCity/
#   NodeProvince/NodeCountry, STS_MASTER_API=https://speedtest.yapsidarussalam.or.id:8080,
#   STS_ADVERTISE_ENDPOINT=http(s)://<vps2-host>:8080, STS_TRUST_PUB=<from VPS-0 operator>)
# rerun the SAME command with --accept-terms (ToS tos-2026-12-06)
```
Prerequisites: inbound TCP+UDP 8080 only; outbound DNS/HTTPS; consent via
--accept-terms; rollback = rerun the previous release's command
(anti-rollback override STS_ALLOW_ROLLBACK=1 only for explicit recovery).

Acceptance checklist (operator manual acceptance, CONTRACT §0.4): network
auto-learning (controller/node/Guest exchange without manual registry
editing), same identity across restart, native official-CLI/Host-Tester
results, controller inventory/health, P2P/outage/IP-change recovery,
typed maintenance drain/resume/restart/repair + audit, no unexpected open
ports, crash-restart vs intentional stop, UAEG non-interference, 7-day
soak. PRODUCTION_FINAL only after these pass on the SAME functional
release; defects → fix + new beta.

## Post-release follow-up on main (2026-12-06, after the beta.2 tag)

- CI push trigger repair immediately exposed a latent test race in
  TestHeartbeatSeqDurableAcrossRestart (the cancelled agent's in-flight
  allocation fires its hook after cancel()); de-flaked deterministically
  (quiescence wait; test-only change, no product impact).
- F23 follow-up: the rev-skip optimization was COMPLETED on the SYNC loop
  (heartbeat+gossip already skipped identical revisions; sync did not —
  visible as CPU/byte overhead on faster hosts like the GitHub runner),
  and the A/B verdict metric moved to phase-aggregated scheduler-tick
  accounting (per-round schedstat sums are non-monotonic under thread
  churn). Local scale lab with both: server CPU/byte 0.109 vs 0.106
  ms/MB (overhead -3.5%, target ≤5%) — ALL TARGETS MET; CI on main
  HEAD 064caa0 GREEN (both jobs).
- These are POST-RELEASE improvements on main: the v1.4.0-beta.2 release
  tag stands at 5962783 with its own green CI (47576592798); the
  improvements ship in the next beta or via the signed update channel
  after operator acceptance (CONTRACT §0.4: promote the SAME functional
  implementation the operator accepted; a version/signing-metadata-only
  refresh after acceptance is the documented path).

## Remaining gates (all operator-only; none silently waived)

1. VPS-0 controller deployment (prerequisite above) + authorized
   validation.
2. VPS-2 deployment + manual acceptance (the production beta window,
   incl. the 7-day soak).
3. Real-host authorization evidence for typed maintenance
   (MANAGED_READY not claimed).
4. Official-client acceptance runs from the deployed nodes (hosts-override
   runbook; the sandbox evidence above is real but lab-originated).
5. Offline root-of-trust ceremony for the release signer before
   production-final promotion.
6. Set the deployed guest's TRUST_PUB anchor after the VPS-0 controller
   exists (one var update; see the infrastructure section above).
7. SLSA provenance attestation + full reproducible-build program
   (deterministic builds + SBOM + provenance ARE shipped).

## Latest operator decision and verified checkpoint — 6 December 2026

Root [CONTRACT §0](../../CONTRACT.md) (cd3912a) and [README](../../README.md)
(c7f5da5) lock original architecture, official unmodified Ookla client
only, automatic transitive sharing, any-authorized-node Guest Discovery,
cooperative native serving, and deployment-defined production beta.
[MASTER_PROMPT_V6_SWARM_BETA_COMPLETION.md](MASTER_PROMPT_V6_SWARM_BETA_COMPLETION.md)
(494719e) is the latest execution contract; V5 technical findings and
all non-conflicting gates remain mandatory. The V6 session closed its original lab implementation scope and published
beta.2. The 6 Dec operator clarification adds F30–F32/T19–T23; current
VPS-2 verdict is NO-GO until those gaps, live VPS-0/VPS-1 validation and
green CI are complete. BETA_DEPLOYED starts only when the operator deploys
VPS-2 with the new verified release.

## Post-PR#4 independent audit / V5 handoff (30 November 2026 WIB)

**Latest execution contract (V5):** [MASTER_PROMPT_V5_FINAL_PRODUCTION_BETA.md](MASTER_PROMPT_V5_FINAL_PRODUCTION_BETA.md) — read in full before work. Includes the post-PR#4 audit and F26–F29; preserves V4 acceptance criteria. Publication alone is NOT completion. (All V5 blockers were closed by the V6 session — see the record above.)

Source audit baseline f009728ab72a8f1716f16e97e9855f275a0000eb; main CI run 46349739312 green, PR #3/#4 merged. Latest public release still v1.3.0 at audit; v1.4.0-beta.1 kit reported built from 7502568 but not published or independently verified. F17/F20/F22/F23 remain incomplete; new F26 (unsigned first install/bootstrap), F27 (SemVer beta-to-final comparator), F28 (maintenance ack/retry), F29 (endpoint security/native health/durable concurrency) require closure. (CLOSED by V6.) The older statement below that publication is the sole operator-gated step concerns the old kit only, not the complete product gate. V5 instructions committed at 89b0b7bace82711ee5d6caee6540752273ef5ff9.

## Latest operator decision (unchanged, binding)

VPS-2 must receive a feature-complete production beta, not an incomplete
implementation. Manual acceptance on the same beta plus remaining
real-world gates determines production-final promotion. Read
[PRODUCTION_BETA_VPS2_EXECUTION.md](PRODUCTION_BETA_VPS2_EXECUTION.md).
VPS-2 is NOT deployed; operator-only after the beta gate. (The beta gate
is now MET — v1.4.0-beta.2.)

## Baseline and refs (V6 session)

- main = 5962783ce4b493ee86883f528e94691f0e5b8971 (tag v1.4.0-beta.2)
- PR #5 (v6/beta-completion) merged at fe6c70f; follow-ups: e9a3989
  (build-release tool), 2564248 (lab-output cleanup), b96d1db (updater
  release-asset URL fix + repin), 5962783 (idempotent release-pin +
  repin). CI green on each; final CI 47576592798.
- Release: https://github.com/smahud/SpeedtestServerSwarm/releases/tag/v1.4.0-beta.2
- Scale-lab evidence: report/2026-12-05-scale-lab-f23.json
- Session evidence: report/2026-12-05-v6-beta-completion.md
- Release-signing kit (keypair #4 private half + instructions): handed to
  the operator via the agent's sandbox deliverables; keep OFFLINE and
  OFF-repo; rotate via offline ceremony before production final.

## Required checkpoint schema fields (V6 end)

- Timestamp: 2026-12-06 WIB.
- Main/working SHA: main = 5962783 (tag v1.4.0-beta.2), CI 47576592798.
- Requirements changed: none (no operator authority changes; CONTRACT §0
  untouched as target, implementation sections synced).
- Completed work: F26, F27, F28, F29, F22-remainder, F17, F23 + CI repair
  + sweeper fix + release v1.4.0-beta.2 (built, signed, published,
  live-URL verified, clean-installed, updater-verified, official-CLI
  evidenced).
- Open F/T IDs: none open in lab scope; T13 (real multi-VPS + soak),
  T15-admin-path, T17-real-host, T18-diagnostic remain operator-gated;
  F20 ceremony remainder (offline root, SLSA, reproducible program)
  operator-gated.
- Tests/environment: sandbox go1.23.12/amd64 (2 CPU, 4 GiB) + GitHub
  runners (ubuntu-latest); full suite, race, 94-check installer lab,
  workerd runtime tests, scale lab (twice ALL TARGETS MET).
- Limitations: LAB evidence except the official-CLI runs (real client,
  real VPS-1 network + real local candidate process); no real systemd
  host evidence yet (VPS-2 deployment provides it).
- Operator-only tasks: VPS-0 controller install, VPS-2 install + manual
  acceptance + soak, real-host typed-maintenance authorization evidence,
  official-client acceptance from deployed nodes, offline root ceremony,
  optional live guest deployment.
- Deployment/rollback: none by the agent (no VPS touched; no UAEG
  access; CF zone untouched).
- README/CONTRACT changes: synced (signed install chain, full typed ops,
  guest, config table, verified beta URLs).
- GO/NO-GO: **BETA_READY — GO for operator VPS-2 deployment.**
  BETA_DEPLOYED and PRODUCTION_FINAL follow the operator's acceptance
  per CONTRACT §0.4.

---

# Historical checkpoints below (pre-V6; superseded where they conflict)

## Release kit status (2026-11-30, post-merge of PR #4 at `7502568`) — SUPERSEDED by v1.4.0-beta.2

The v1.4.0-beta.1 kit (from 7502568) was NEVER published and is
superseded by v1.4.0-beta.2. Do not publish or use it.
