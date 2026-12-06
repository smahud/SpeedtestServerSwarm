# Current state — BETA_READY gates CLOSED / VPS-2 operator-only next step

Updated: 2026-12-07 WIB (V7B continuation close-out; execution record:
report/2026-12-06-v7b-continuation-controller-live.md).
This is the current handoff checkpoint. Read
[`START_HERE.md`](START_HERE.md), the binding [`CONTRACT.md`](../../CONTRACT.md)
and [canonical roles and authority](../architecture/roles-and-authority.md)
first. The ACTIVE execution record is
[MASTER_PROMPT_V7B_PRODUCTION_BETA_CLOSURE.md](MASTER_PROMPT_V7B_PRODUCTION_BETA_CLOSURE.md).

## VERDICT: BETA_READY — pre-deployment gates closed; VPS-2 is the operator's next action

Per the 6 Dec continuation session
(report/2026-12-06-v7b-continuation-controller-live.md): the signed
v1.4.0-beta.3 release is PUBLISHED from the exact green main commit
`1c2020e` (CI 47663317254); the VPS-0 controller is LIVE and verified
(plaintext HTTP :8080, CONTROLLER_READY, /swarm/v1/discovery 200 signed,
durable locator_rev); VPS-1 read-only qualification COMPLETE and
re-verified (official CLI campaign 9/9 servers EXIT=0, non-publishing);
the Guest Worker TRUST_PUB is pinned to the controller signer public key
(trust_pinned=true, verified=true). The VPS-2 handoff kit is LIVE (13
release assets + README install flow). VPS-2 has NOT been deployed; the
operator alone performs that deployment (CONTRACT §0.4), then manual
acceptance + the 7-day soak.

## Canonical architecture correction — binding

**One Master Controller on VPS-0, zero or more native Swarm Nodes on VPS
hosts, and zero or more Guest Discovery Workers running on Cloudflare.**

- Master Controller: sole Swarm policy/administrative authority.
- Master Discovery: signed `/swarm/v1/discovery` endpoint served BY the
  Controller; not a second VPS or Cloudflare Worker.
- Swarm Node: VPS running native Ookla-compatible measurement service and
  Swarm Agent.
- Guest Discovery Worker: external Cloudflare Worker, not a VPS, node,
  member role, controller replica, administrator or measurement proxy.
- A Guest Worker is shared by the whole NetworkID. The VPS/operator that
  provisions it does not own it exclusively.
- Guest deployment is optional; installer-driven provisioning, approval,
  dynamic signed locator propagation, origin rollover and recovery are
  mandatory target capabilities but remain incomplete.

See [roles-and-authority.md](../architecture/roles-and-authority.md) and
[controller-discovery.md](../architecture/controller-discovery.md).
Do not use legacy `node+guest` membership strings to describe a Cloudflare
Worker.

## Host administration and consent — corrected policy

The current source constant `internal/swarm.ToSVersion` is
`tos-2026-11-29`; [TERMS_OF_SERVICE.md](../../TERMS_OF_SERVICE.md) has
been restored to that source-matched V6 policy. Dedicated-host declaration
and explicit, durable, versioned, revocable owner consent remain required.
Optional `--admin-authorized` consent covers the bounded typed project
maintenance actions only (`drain|resume|restart|repair|diagnostic`).
It does NOT grant general OS-root access. General host administration, if
needed, remains on a separate legitimate owner-provisioned authenticated
channel outside the public Swarm protocol. Preserve UAEG; it is not a new
node runtime dependency.

**F32/T21 root-equivalent controller authority is withdrawn.** Do not
implement it, do not migrate ToS to `tos-2026-12-06`, and do not alter
`ToSVersion` unless the operator makes a new explicit, dated decision.
(`tos-2026-12-06` names the WITHDRAWN V7-draft ToS revision that accompanied
root-equivalent authority; the ACTIVE source-matched version remains
`tos-2026-11-29` — verified against `internal/swarm.ToSVersion` and
TERMS_OF_SERVICE.md, 6 Dec 2026 V7b session.)

## Latest repository and CI baseline — V6a complete

- The V6a milestone (docs unification, CI branch coverage, flaky-test root
  cause) is COMPLETE. Execution record with exact SHAs, PR numbers and CI
  run IDs: [MASTER_PROMPT_V6A_DOCUMENTATION_AND_CI_STABILIZATION.md](MASTER_PROMPT_V6A_DOCUMENTATION_AND_CI_STABILIZATION.md).
- V6a merge chain on main (each squash-merged only after green exact-SHA
  CI on push + pull_request runs, and each post-merge main run green):
  - PR #6 `docs: canonicalize Swarm roles, Guest Discovery and authority`
    → `74ed7185dd3e552003795d8bfcc4b720900db6a0`, main CI `47639722774`
    green.
  - PR #7 `test(swarm): join agent Run goroutines before TempDir cleanup`
    → `631c8e3096814f40144c6e111235c1c80e229adf`, main CI `47641497110`
    green.
  - PR #8 `ci: trigger push CI on all branches (T23)` →
    `00a3cc88b76af9497da58709bdddc45fea23d6df`, main CI `47647405106`
    green (revalidated at the V6a close).
  - PR #9 `docs(context): record V6a stabilization completion and real
    baseline` → main HEAD `c96de331c371dd161c8643f38e1d63533e9b17eb`,
    main CI run `47648923946` (push) SUCCESS — `build-test` and
    `scale-lab` both green on that exact SHA (revalidated 6 Dec 2026,
    V7b session). PR #9 is the final V6a change; this is the V7b
    starting baseline.
- The historical flaky CI failures are DIAGNOSED AND FIXED at the root
  cause (not rerun-until-lucky): run `47612205577` (main @ `18df36d`,
  unit `TestControllerMigrationViaPeerGossip`) and run `47616058141`
  (race job, `TestV6DirectivePendingUntilAckAcrossRestart` /
  `TestV6SelfHealthHonestNativeSignal`) were all the same test-side
  lifecycle bug — `go agent.Run(ctx)` spawn sites never waited for `Run`
  to exit, so TempDir cleanup raced agent state writes
  (`master_locator.json` / `agent_state.json`). Fixed by the `runAgent`
  test helper (PR #7); no production code changed.
- Workflow push coverage is now ALL branches (`["**"]`, PR #8): every
  pushed commit on every branch runs the mandatory job set. Do not
  reintroduce branch filters or `continue-on-error`.
- The published `v1.4.0-beta.2` tag is
  `5962783ce4b493ee86883f528e94691f0e5b8971`; its own CI
  `47576592798` was green. It does not contain the post-release main
  changes (canonical docs, test-lifecycle fix, CI coverage) and is not
  the VPS-2 handoff candidate.

## Active requirements and gates

| ID | Requirement | Current status |
|---|---|---|
| F30 / T19 | Stable controller identity vs mutable locator; independent durable `locator_revision`; authenticated Change/Force Re-announce; all-ingress Agent adoption; direct push, P2P propagation, acknowledgement and truthful status | **PASS_LAB (V7b)** — 12 real-daemon tests + 100-daemon scale-lab migration phase (100/100 applied + 100/100 acked in 2.2s, target <=120s) |
| F31 / T20 | Optional installer-driven Cloudflare Worker/KV provisioning; authenticated/auditable Guest registration; automatic signed Guest-list propagation; origin rollover; strict Worker-origin and Agent consumer validation; cross-Guest recovery; live trust validation | **PASS_LAB (V7b)** — workerd W1–W16 + 3 Go integration suites; live Worker TRUST_PUB pin + live deployment remain operator actions (optional) |
| T22 | Authorized real VPS-0 qualification and read-only VPS-1 qualification before VPS-2 | VPS-1 read-only: **COMPLETE (PASS_REAL)**; VPS-0: **COMPLETE — controller LIVE and verified** (6 Dec continuation session) |
| T23 | Every pushed commit has an exact-SHA GitHub Actions run and is green before next milestone | GREEN on every V7b commit (runs 47655665024, 47657012770, 47657583310, 47658204150, 47658599186); all-branch push coverage intact |
| Signed release | v1.4.0-beta.3 from the exact green main commit, signed manifests, verified live URLs | **DONE — PUBLISHED** 6 Dec 14:57 UTC from main `1c2020e` (CI 47663317254) |
| F32 / T21 | Mandatory controller root-equivalent host authority | WITHDRAWN — NOT A REQUIREMENT |

Preserve T01–T20 and T22–T23, F01–F31, and all non-conflicting V2–V6
requirements/evidence. F32/T21 are excluded from active implementation
scope. Do not silently drop other historical gates.

## Last recorded infrastructure observations — revalidate before acting

These are dated observations from 6 December 2026, not claims of current
live status:

- **VPS-0 (revalidated 6 Dec 2026 continuation session, post-deploy):**
  Debian 13 x86_64; DNS → 125.164.211.195. The legacy parent-repo daemon
  was backed up and stowed (`/root/legacy-speedtestserver-backup-20261206*`)
  and the v1.4.0-beta.3 CONTROLLER is LIVE: `speedtestserver.service`
  active (plaintext HTTP :8080 via `OoklaServer.ssl.useLetsEncrypt = false`
  + no cert pair), `/swarm/v1/health` → ok, `/swarm/v1/discovery` → 200
  signed (network_id net-cab5e1b2, locator_rev 2), admin
  `/swarm/v1/members` → 200, consent durable (node n-878cd6ff…,
  tos-2026-11-29), controller signer PUB64 `112e5f2e…e9f7fd`. UAEG on
  3902 healthy. Product finding (open): the daemon's self-signed-TLS
  default vs the installer's plain-HTTP health probe is inconsistent —
  see the session record's product findings before the next release.
- **VPS-1 (revalidated 6 Dec 2026 V7b, read-only, zero modifications):**
  Debian 13 x86_64; `speedtestserver.service` = PARENT-repo native daemon
  (NOT the Swarm controller, `enrolled:false`, untouched); TLS
  `*.lumajangnetworks.my.id` valid to 2027-01-08; UAEG healthy
  (hostname-matched TLS). REAL official Ookla CLI 1.2.0.84
  (sha256-verified) non-publishing runs via hosts-override: server 66281
  EXIT=0 462.3/152.9 Mbps ping 62.8ms loss 0.39% persisted=false; server
  48532 EXIT=0 488.1/78.6 Mbps persisted=false. Server ID 75239 remains
  operator-reported.
- **Cloudflare Guest Worker:** deployment URL
  `https://speedtestserver-guest.lumajangnetworks.workers.dev`, Workers KV
  bound. TRUST_PUB is PINNED to the VPS-0 controller signer public key
  (additive secret binding, 6 Dec continuation session);
  `/healthz` reports trust_pinned=true, kv_bound=true, verified=true, and
  `/discovery` serves the signature-verified controller discovery document
  (TTL-bounded origin refresh, re-signed by the controller). Do not expose
  Cloudflare credentials.
- **VPS-2:** STC Functional per operator; NOT deployed with this project.
  Operator-only deployment after BETA_READY.

## Next safe sequence

1. DONE — v1.4.0-beta.3 merged, signed, published from main `1c2020e`
   (CI 47663317254 green).
2. DONE — VPS-0 controller deployed from the verified release installer
   (legacy daemon backed up + stowed first); trust key exported;
   discovery verified 200 + signature (continuation session record).
3. DONE/HELD — VPS-1 stays read-only (COMPLETE; re-verified end-to-end
   by the 6 Dec official-CLI campaign, 9/9 servers EXIT=0).
4. REMAINING (operator-only) — deploy VPS-2 with `install-node.sh` @
   v1.4.0-beta.3, `STS_MASTER_API=http://speedtest.yapsidarussalam.or.id:8080`,
   `STS_TRUST_PUB=112e5f2e17b393beaacd38e577ca586a83a2073de9620a7caf742a0419e9f7fd`,
   ToS `tos-2026-11-29` via `--accept-terms`; then manual acceptance +
   7-day soak (PRODUCTION_BETA_VPS2_EXECUTION.md). Do not implement
   withdrawn F32/T21.

## Historical V6 record — archival only

Everything below this note is a dated V6 release/session record. Preserve it
as historical evidence, not as the current decision or active implementation
instruction. Any old statement below that treats F32/T21 as a mandatory
root-equivalent Controller authority, uses ToS `tos-2026-12-06`, or calls
VPS-2 BETA_READY is superseded by the canonical correction above. F32/T21
are withdrawn; the current ToS remains `tos-2026-11-29`. Use the current
CONTRACT, START_HERE, corrected V7 prompt and traceability for present work.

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

The commands below are placeholders until V7 closes F30/F31 and T19/T20/T22/T23 (F32/T21 withdrawn),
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
# rerun the SAME command with --accept-terms (ToS tos-2026-11-29)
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
beta.2. The 6 Dec operator clarification adds F30/F31 and T19/T20/T22/T23 (F32/T21 withdrawn); current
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
