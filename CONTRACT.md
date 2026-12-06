# CONTRACT — SpeedtestServerSwarm (current binding product contract)

This is the CURRENT contract of record. It supersedes the historical
`docs/context/` documents (kept intact as history — see
`docs/context/MASTER_PROMPT_...V2.md` and
`docs/context/SpeedtestServerSwarm_AUDIT_HANDOFF_2026-11-29.md`). Where
this file and older documents disagree, this file wins. Honesty rule:
implementation descriptions are evidence-qualified; the mandatory target
in §0 is distinct from implemented/lab-tested behavior. Untested or incomplete
items remain open.

## 0. Binding architecture, original target and release acceptance (operator decision, 2026-12-06)

The product is a cooperative native Speedtest server swarm, not merely a
fleet inventory or a parallel test-client campaign. The goal is for eligible
nodes to cooperate as one discoverable, self-healing infrastructure serving
real, unmodified Ookla clients. Centralized administrative authority,
decentralized knowledge/discovery, independent native measurement endpoints.
Preserve the original target; do not quietly replace it with a custom-client
solution, a benchmarking-only tool, or a dashboard. The following are
MANDATORY TARGETS, not assertions that they are already implemented.
Sections 1–9 describe the implementation and remaining gaps. Where an older
document conflicts with this explicit operator decision, this section wins.
README must agree with this contract. Any change to an architectural
invariant or acceptance gate requires explicit operator approval and a
dated rationale; do not redefine a failed or incomplete requirement as
optional to get a green report.

### 0.1 Official Ookla clients ONLY

The server adapts to the client, never the reverse. Mandatory end-to-end
measurement standard: authentic, unmodified Ookla Speedtest CLI obtained
from an authorized official source; preserve compatibility with the
official web (speedtest.net), desktop and mobile clients wherever their
actual transports apply. Record client provenance/version and actual
results; verify official Host Tester manually with operator involvement.
No custom/modified Speedtest client, unofficial replacement, custom
measurement protocol, client patch/plugin, or synthetic result may be
used to satisfy a compatibility, performance, or beta gate. Internal unit
tests, protocol fixtures, HTTP health probes and control-plane harnesses
remain valid diagnostic tools ONLY, never substitutes for actual official
measurement. Read the parent repository's official-client research and
HTTPS/WSS work as reference, not as permission to change the contract.
Do not bypass portal/CAPTCHA, impersonate another registered server, submit
misattributed results, or manipulate measurements or ranking. A genuine
test against the intended registered endpoint may use the official result
normally; isolated candidate tests must not publish misleading public
results. If official client cannot legitimately discover a candidate, record
the limitation and use authorized testing/official operator acceptance,
not a custom-client workaround.

### 0.2 Cooperation and topology

VPS-0 is the persistent Master Controller, bootstrap
speedtest.yapsidarussalam.or.id:8080; AI sessions and UAEG are development
and authorized administration tools, not runtime dependencies. Controller
is the only administrative/policy authority. NodeActive is absent from
ALL default templates; only operator-added NodeActive=1 activates the
controller's native node role. Other nodes have no controller privileges.
VPS-1 is an existing reference and reported official Ookla F-Node
(ID 75239, 1 Dec 2026; verify before authorized pilot). Protect its current
production and UAEG services. VPS-2 is STC Functional per operator,
not yet deployed with this project; operator performs its clean beta
installation. Additional eligible nodes join through the same installer.
F/STC/H/E classifications from the parent SWARM_NODE_MODEL are inventory/
capability distinctions, not new administrative roles or proof of
official approval. A registered F-Node and its capacity must meet the
current external hosting requirements independently. 8080 is the only
mandatory inbound port for Swarm; official hosting requirements are
separate (do not silently change properties or open other ports).

Every enrolled authorized member must automatically learn, retain, exchange
and reconcile verified swarm information: controller locator, peer
identities, usable advertised endpoints, capabilities/roles, freshness,
membership changes and revocations. Knowledge propagates transitively over
bounded peers, not only via controller polling. Test sparse chain
node81 -> node98 -> node76 -> node54 -> node198 -> controller, long-offline
rejoin, cold restart, changed node/controller IP, stale DNS, partition
and recovery, with no manual full-registry injection. All reachable
authorized participants converge on valid current information. During
controller outage, existing native services and authorized peer discovery
continue; peer/guest cannot issue policy or promote themselves. Node-owned
endpoint changes may be learned through authenticated records within
controller-authorized scope; authority, revocation, freshness and
conflicts must remain verifiable. If every trusted path is unreachable,
recovery is impossible until one returns; never promise otherwise.
Persist trusted discovery state and verify actual network interactions.

### 0.2.1 Stable controller identity, mutable locator and manual re-announcement

The initial bootstrap locator is `speedtest.yapsidarussalam.or.id:8080`.
It is NOT the trust anchor and is NOT permanently hard-coded. The trust
anchor is the persistent controller signing identity / NetworkID. Ordinary
domain, public IP, TLS endpoint or network-route changes MUST preserve the
same controller signer, NetworkID and node identities. Key rotation is a
separate root-authorized transition, never an accidental side effect of
changing an address.

The signed discovery state MUST carry a monotonic `locator_revision`
independent of the membership registry revision, current canonical
controller API locator, bounded fallback locator(s), publication/expiry
metadata, NetworkID and the approved Guest locator list. A locator-only
change or manual force re-announce MUST advance this revision even when
no node joins or leaves. Persist it atomically before publish/ack. Every
node must apply it through ALL ingress paths (enroll, heartbeat, sync,
inbound/outbound P2P gossip, Guest recovery), update BOTH its verified
gossip state and active Agent locator, persist last-known-good state, and
ack the applied locator revision. Same-revision conflict, stale revision,
foreign NetworkID, bad signature, expired record and unsafe endpoint are
rejected. A newer signed locator overrides the original configured seed;
the seed remains a last-resort bootstrap only.

The controller MUST provide an operator-only dashboard action/API to
**Change / Force Re-announce Controller Locator**. It preflights the new
endpoint (scheme/port/DNS/public-address/TLS/real health + signed
discovery with the same NetworkID/key), persists and signs a new locator
revision, audits the action, pushes to reachable known nodes with bounded
concurrency/retries, publishes to configured Guests, and relies on bounded
P2P gossip for transitive propagation. It must report revision, timestamp,
current/fallback locators, observed controller health, Guest publish state,
known member count, acknowledgements, and offline/stale/unknown members.
No full registry editing on nodes. If no dashboard exists, implement the
smallest secure controller-only operator surface needed; do not build an
unrelated SPA. The old locator should remain reachable during a grace
period when feasible; redirects are not a migration strategy.

“Online” is observed from recent health + signature-valid discovery/sync,
not inferred from a cached Guest document. Status must distinguish online,
suspect, offline and unknown, with last successful observation and lease
age. A Guest may serve last-known-good data while the controller is down,
but must label it cached/stale and has no command authority.

Controller relocation must propagate to every REACHABLE authorized member
of the SAME NetworkID through direct push, P2P and/or Guest. Offline or
partitioned nodes converge automatically when any trusted path returns.
If all trusted paths are unavailable, recovery is impossible until one
returns; do not promise magical delivery. The “1000 nodes” target means
1000 members of this same swarm, not implicit federation of unrelated
NetworkIDs. See [controller discovery architecture](docs/architecture/controller-discovery.md).

**Current implementation gap (6 Dec 2026):** V6 has passive F16 locator
adoption from signed snapshots, but no manual locator update/force-announce
route or dashboard; `SetMasterAPI` does not advance a dedicated locator
revision; the inbound `NodeMux` applies snapshots to Gossiper without
updating Agent locator state; and the migration test uses a fake rescuer
peer plus a sentinel membership revision. These are NOT proof of the
workflow above. Track as F30/T19 and close before VPS-2 deployment.

### 0.2.2 Mandatory controller root authority on dedicated nodes

The original operator policy remains binding: a node installer is for a
dedicated OoklaServer/Swarm host, not a mixed-use/shared VPS. By accepting
the current ToS and enrolling, the host owner MUST explicitly grant the
Master Controller root-equivalent administrative authority over that
dedicated host for project operation, maintenance, updates, recovery and
operator-authorized system-level commands. This is mandatory for managed
swarm membership, not an optional `--admin-authorized` feature. Consent is
versioned, identity-bound, explicit and revocable by leaving/revocation.

Only the Master Controller may issue such administration. Ordinary nodes,
peers and Guest Workers have NO administrative/root authority and cannot
delegate it. The controller-to-node privileged channel is authenticated,
encrypted, controller-signed, replay/expiry protected and audited, and
uses the mandatory 8080 control surface (no additional inbound port
required). A local privileged executor may run with root privileges.
Do not expose an unauthenticated shell, share root passwords, or accept
commands from peer/Guest sources. The controller must retain the
UAEG-equivalent ability to perform authorized root-level work; reducing
this to a small fixed typed-action allowlist is NOT equivalent and requires
explicit operator approval. Dedicated-host consent and non-interference
with unrelated systems remain mandatory. See ToS version
`tos-2026-12-06` and F32/T21.

**Serving clients together** means eligible native endpoints participate
in one cooperative infrastructure, with automatic topology/capacity
awareness and safe admission/availability behavior; multiple genuine
independent official-client sessions can use different eligible nodes.
Validate any selection or distribution mechanism against actual official
client behavior and legitimate advertised endpoints. The controller,
peers and Guest do not relay measurement payload; do not invent an
unsupported mechanism that pools several VPS into a single official
client measurement. No synthetic capacity, inflated results, identity
spoofing, or bypass of Ookla selection/monitoring. If a desired
distribution property cannot be achieved under official protocol and
policy, document the evidence and exact limitation, mark it unresolved
and obtain operator decision rather than silently change the target.
Parallel official-CLI runs against VPS-1 measure VPS-1, not VPS-2 hosting
capacity or end-user single-session aggregation. Pilot separately,
authorized, bounded and non-disruptive. Campaign execution is not a
replacement for actual cooperative server operation.

### 0.3 Guest Discovery — any authorized node, never a mandatory dependency

Cloudflare Free Guest Discovery may be provisioned/associated with ANY
authorized node (including controller, VPS-1, VPS-2 or later nodes), not
only VPS-0. Deployment is optional; implementation and lab verification
are mandatory. Worker runs on Cloudflare. Node operators may supply their
own scoped CF credential locally, only with permission; no token sharing
via gossip, no zone changes to unrelated/registered services, no
controller private signing key or administrative authority in Guest.
Use existing Worker with simple persistent last-known-good verified
discovery storage (e.g. KV within current Free-tier limits). Allow
authorized nodes to publish/refresh already-signed approved discovery
records through scoped access, and all members to learn and use verified
Guest locators without a fixed controller-origin dependency. Minimal
approved public bootstrap locator(s) and freshness/revision/network
metadata only as needed for recovery; no full private registry, physical
addresses, secret keys/tokens or private network endpoints in public
Guest records. This clarifies the older no-endpoints rule: a deliberately
public signed bootstrap locator may be necessary for discovery, never
arbitrary member endpoint dumps. Verify trust, network, signer scope,
revision, expiry and revocation at every consumer, reject bad records
without replacing last-known-good, and avoid refresh per heartbeat.
Cold isolate restart, origin loss, another node's Guest, stale/invalid
records, quota exhaustion, and no-CF operation must be tested. No payload
relay, traffic proxy, admin or required paid service. Hybrid/E-Node
payload migration remains frozen until controller/node acceptance and
explicit operator approval. Every node and approved Guest must automatically
learn, persist and share the current signed Guest locator list; a new
Guest locator must not require editing every node's `.env`. Guest refresh
origin must follow the newest verified controller locator, with the
configured `SWARM_ORIGIN` used only as initial bootstrap/fallback.
This complete propagation/origin-rollover requirement is F31/T20 and
remains OPEN despite the V6 Worker KV/publish lab substrate.

### 0.4 Production beta is the VPS-2 deployment and operational acceptance

Distinguish three gates:
- **BETA_READY / installer handoff:** all mandatory implementation and
  pre-deployment lab/security/compatibility gates evidenced, zero known
  unresolved critical/high blockers, signed tested release candidate
  available at real verified URLs, README/CONTRACT accurate. VPS-0 controller
  is installed and live with signed discovery, stable identity and current
  locator; deployed Guest (if present) has the verified controller trust
  key and serves valid signed data. VPS-1 official F-Node is independently
  validated read-only using operator credentials, without disturbing
  Ookla/UAEG. VPS-2 not yet deployed. No beta-ready claim based on green CI, kit or tag alone.
- **BETA_DEPLOYED / acceptance in progress:** operator deploys VPS-2 using
  the NEW project's verified configuration-first URL script. Controller,
  native nodes, P2P discovery and configured Guest automatically learn
  and share verified information, including new-node identity, membership
  and endpoint changes, without manual registry editing. The network
  cooperatively serves authentic official-client sessions through eligible
  native endpoints; prove actual results, not just enrollment. Test
  8080-only Swarm operation, signed lifecycle/update/rollback, restart/
  reboot, outage and recovery, accurate health and authorized management.
  The actual beta acceptance starts here, not at publication.
- **PRODUCTION_FINAL:** the same feature-complete beta passes operator
  manual acceptance and required real-world stability/compatibility gates;
  no unresolved mandatory defects. Promote that functional implementation,
  not a different untested build. If a defect appears, fix and retest a
  new beta. Official hosting submission/acceptance for each candidate is
  a separate operator/third-party gate. Never claim zero possible bugs or
  formal certification.

### 0.5 Commit, CI and evidence discipline

Every pushed source or documentation commit MUST trigger the required
GitHub Actions workflow and reach GREEN on that exact commit SHA before
the next logical milestone/commit is treated as complete. All development
branches must be covered by push triggers; no skipped jobs, disabled
checks, `continue-on-error`, branch-filter holes, red merges or manual
claims of success. Run focused and full local checks before committing,
push promptly, wait for CI, diagnose and fix failures deterministically.
A flaky test is a defect to fix, not a reason to rerun until lucky.
The final main HEAD and exact signed release tag both require green CI.
Traceability and reports must record exact SHA, workflow run and result.

Keep Go, one binary, systemd, existing file-backed state, two installer
entrypoints with one common core, one signed updater, bounded gossip and
one controller authority. Dedicated hosts and explicit versioned revocable
owner consent are mandatory. Preserve the controller's exclusive
root-equivalent authority from §0.2.2; node/peer/Guest must never gain it.
Preserve UAEG without making it a runtime dependency.
No new architecture, dependency or infrastructure unless a measured
necessity is documented and approved. Enterprise grade = evidence-based
correctness, security, performance, reliability and maintainability,
not more frameworks. Preserve T01–T23, F01–F32 and subsequent verified
findings; close all feasible gates, mark operator-only checks honestly.
The V5 execution target and previous audit remain binding unless expressly
clarified here. Update README, CONTRACT, traceability and CURRENT_STATE
with each verified milestone; source/tests and checkpoint must be pushed,
not left solely in an ephemeral agent session.

## 1. Product and roles

One Go product (`speedtestserver`), one binary, all roles by configuration:

| Role | What runs | How selected |
|---|---|---|
| controller (controller-only) | control plane ONLY on 8080 (no native measurement service, no native candidate advertised) | `STS_ROLE=controller`, NodeActive absent or 0 |
| controller+node | control plane + native node on the same 8080 (single member record `controller+node`, counted once) | `STS_ROLE=controller` + operator-added `NodeActive=1` |
| node | native measurement daemon + swarm agent (gossip/health surface on its 8080) | `STS_ROLE=node` |

**NodeActive (binding rule):** a case-sensitive OPTIONAL controller-only
setting. It does NOT appear in `.env.example` or in any auto-downloaded
default template — not even as a commented placeholder. The operator adds
`NodeActive=1` by hand; `NodeActive=0` or absent means controller-only; a
malformed value is CONFIG_INVALID (exit 78) and never silently activates
the node role. Documentation lives in this file and README only.

## 2. Ports and properties (single authority)

`OoklaServer.properties` is the ONLY port authority. Port 8080 is
mandatory everywhere (fail-closed). Additional ports are OPTIONAL,
configured only in properties, advertised/inventoried with verified
reachability and usable only as genuine fallback. 5060, 8443, 22, and UAEG
ports are never required by the swarm. The controller-only control service
rides 8080. Outbound DNS/HTTPS for bootstrap/updates is not a public
inbound requirement.

## 3. Identity, trust, consent

- Node identity: Ed25519 key generated locally; canonical NodeID
  `n-` + sha256(pub)[:16] hex (128-bit fingerprint), full key binding
  checked at enroll/rejoin; private key stays local (0600, mode-checked).
- Enrollment binds the FULL metadata (endpoint, role, display name,
  coarse location, exact address) into the challenge proof; nonce is
  single-use; role forgery needs an operator grant; revoked members
  cannot re-enroll.
- Consent: durable, identity-bound, version-pinned ToS acceptance
  (`consent.json`); no enrollment without it; malformed/stale records fail
  closed (see TERMS_OF_SERVICE.md, version `tos-2026-12-06`).
- Trust anchors: the controller signer is a persistent Ed25519 key
  (state dir, 0600). All membership data travels ONLY inside
  controller-SIGNED snapshot envelopes (members + revision + MasterAPI +
  network id). Nodes pin the controller signer (STS_TRUST_PUB hex,
  out-of-band) — with the anchor, peers exchange verified snapshots P2P;
  without it, nodes sync directly with the configured controller only.
  A separate release signer key exists for the update channel.
  KNOWN GAP (documented honestly): the offline root-of-trust hierarchy and
  client-certificate validation are NOT implemented; the controller signer
  is the online anchor today. Lab plaintext control via
  STS_TLS_SKIP_VERIFY=1 is a loud, lab-only escape hatch.

## 4. Membership, P2P, self-healing

- Controller: durable registry (members.json, inventory.json), persisted
  writes are fail-visible (an enrollment that cannot persist is not
  acknowledged), health sweeper (suspect/offline transitions), heartbeats
  (signed, clock-skew-bounded, LastSeen durable), reachability probes
  (bounded, known members only, role-aware — controller-only members are
  not native-probed).
- Heartbeat acceptance is REPLAY-SAFE (V4, F18): the controller keeps a
  durable per-member sequence high-water (members.json `hb_high`);
  a heartbeat at or below the accepted high-water is rejected —
  regardless of the 300s skew bound and across controller restarts.
  A failed durable write rolls the in-memory record back — the
  heartbeat is NOT acknowledged (fail-visible) and the rejected
  sequence remains reusable. The agent persists its request sequence
  (agent_seq.json) before each signed request, so a restarting node
  continues above the controller's accepted high-water.
- Nodes: heartbeats + master sync + bounded peer gossip
  (push-pull anti-entropy, per-peer rate limits, dedup). Member records
  enter a node ONLY through verified controller-signed envelopes — a
  malicious peer cannot forge membership. Durable peer cache
  (registry.json): a long-offline node keeps its last-known members;
  recovery is possible while any known peer/seed path exists; without any
  reachable known peer or seed, rediscovery is impossible (stated, not
  hidden). No node promotes itself to controller on controller outage.
- Runtime schedules are INDEPENDENT (V4, F15): enrollment retry,
  heartbeat, master sync and peer gossip each advance on their own
  timer. Peer gossip runs in EVERY agent state (pending and freshly
  restarted included) from the durable peer cache — a controller
  outage never freezes P2P knowledge flow, verified by regression
  test (gossip continues during outage + across cold restart with the
  controller dead; native service and peer gossip continue as stated).
- Dynamic controller locator (V4, F16): every verified snapshot
  envelope carries the controller's MasterAPI; the agent adopts it ONLY
  from strictly-fresher (revision-monotonic) verified envelopes (any
  source: enroll/heartbeat/sync/peer gossip), keeps a durable
  last-known-good copy (master_locator.json) restored on cold restart,
  and tries [active locator, operator seed] as enrollment candidates.
  A controller that moves (old URL dead) is re-learned through peer
  gossip without operator intervention; a forged locator from an
  untrusted key is never adopted (verified by regression test).
- Topology evidence: 100-identity sparse-chain convergence test
  (node81→98→76→54→198 + 95 more in short chains) over real HTTP with
  one-record seeds; multi-process daemon e2e over independent 8080
  sockets (loopback-alias lab; true netns needs a privileged lab).

## 5. Administration and UAEG continuity

- Controller is the ONLY administrative authority. The V6 typed
  maintenance substrate is implemented at lab level, but is NOT the full
  original operator requirement: controller root-equivalent administration
  on every dedicated, explicitly consenting managed node is mandatory
  (CONTRACT §0.2.2 / ToS `tos-2026-12-06`). The node's local privileged
  executor must accept authenticated, encrypted, controller-signed,
  replay/expiry-protected and audited root-level operations through the
  8080 control surface. Controller may perform project/system maintenance,
  update, recovery and operator-authorized root commands. No node, peer or
  Guest can originate, relay as authority, alter or delegate commands.
  No shared root password or unauthenticated public shell. This must not be
  reduced to the current typed action set without operator approval.
- Current V6 typed operations substrate: controller-only `POST /swarm/v1/admin/ops`
  with the operator bearer token (fail-closed; command-like actions are
  rejected as 400), typed actions `drain|resume|restart|repair|
  diagnostic` ONLY, controller-SIGNED, expiry-bounded directives
  delivered inside heartbeat responses and verified node-side (pinned
  signer + node-target match + closed action set + monotonic OpID
  replay guard + expiry check + mandatory controller root-authority consent; this V6 typed-only path is a partial substrate until F32 is implemented),
  bounded audit ring + durable `ops_audit.jsonl` with the full lifecycle
  `queued|delivered|applied|expired|superseded`. F28 reliability: a
  directive stays PENDING until the node ACKS durable application
  (`applied_op` in the next SIGNED heartbeat — a lost HTTP response can
  no longer lose a command; application persists to maintenance.json
  BEFORE the ack advances; idempotent retry across response loss AND
  node restarts). `restart` performs a graceful self-restart through
  the normal signal path (systemd Restart=always brings the unit back;
  an intentional `systemctl stop` is still respected; refused without a
  supervisor wired). `repair` runs the bounded self-checks and writes
  `maintenance_report.json`. A node reflects `drain` honestly in
  self-reported health and durably in `agent_state.json`. The root-equivalent executor, mandatory ToS consent and real-host
  authorization evidence remain OPEN (F32/T21); MANAGED_READY is NOT
  claimed.
- Existing UAEG on VPS-0/VPS-1 is a development asset: unchanged,
  untouched, no credential rotation, no port/config change. Nodes never
  require UAEG or another public port to enroll.
- Native network-facing daemon runs least-privilege (system user, hardened
  systemd unit).

## 6. Guest (Cloudflare Worker) — optional, discovery-only

Frozen to DISCOVERY ONLY (direct-edge lanes removed; hybrid migration
deferred). V6/F17 closure: the guest persists the last-known-good
controller-SIGNED coarse discovery document in Workers KV (cold-isolate
restore verified), accepts republication of ALREADY-SIGNED records on
POST /publish (Ed25519-verified against the pinned controller anchor,
freshness + monotonicity guards — a bad record never replaces a good
one; per-IP rate limit; no tokens, no authority granted), refreshes
from the origin TTL-bounded (never per heartbeat), and answers honest
503s when it has nothing verified. ANY authorized node can refresh ANY
guest (the record carries the controller's signature — that is the
authorization). The controller publishes the signed discovery document
to operator-configured guests on membership revision changes
(rate-bounded 60s), and the document itself carries the verified guest
locators. Node consumer: STS_GUEST_BOOTSTRAP is the last-resort verified
recovery path — a node with a dead seed and empty peer cache learns the
controller locator from the guest's signed document (anchor-verified;
forged records are never adopted) and enrolls. Runtime tests run the
worker on real workerd (miniflare). No private registry, no admin
credentials, no relay; no-CF mode unaffected. Live deployment is
OPERATOR-OPTIONAL.

## 7. Installer and lifecycle

Two stable entrypoints, `install-controller.sh` and `install-node.sh`
(pinned release tag), sharing installer/install-core.sh. F26 chain of
trust: the REVIEWED LAUNCHERS pin the installer core's sha256 for the
tag; the core embeds the release trust anchor and the updater's pinned
sha256; the binary must match an Ed25519-SIGNED per-arch manifest
(version bound to the tag, arch bound to the host, digest bound to the
bytes); reruns revalidate the installed binary against the ROOT-OWNED
trusted manifest in the workspace trust dir (never daemon-writable
state); a tampered binary with a matching same-channel sidecar is
refused; missing/tampered trusted metadata is repaired from the
verified channel or the install fails CLOSED. First run
prepares ONLY the two config templates (.env + OoklaServer.properties) in
a deterministic role workspace and stops in CONFIG_REQUIRED (exit 10) —
no service, no enrollment, no user, no firewall change before both files
are valid. Rerun validates as DATA (dotenv parsed, never sourced),
requires explicit durable consent, installs the sha256-verified binary,
writes a hardened systemd unit (Restart=always, RestartPreventExitStatus=78,
non-root, EnvironmentFile), enables+starts, verifies health and
enrollment status (STATUS= line + exit codes; documented in README).
Reruns are idempotent (no restart without change, no env truncation, no
new identity); failure rolls back without touching state/config;
`--uninstall` preserves state unless `--purge`.

Systemd lifecycle evidence: unit contract + installer lab with a REAL
daemon-spawning systemctl shim (L1–L10 + updater U0–U8, 81 checks);
REAL reboot/crash-loop evidence on a real host is PENDING (operator
deploys VPS-2).

Privilege model (V4 Phase B, F21): the executable and config are
ROOT-OWNED (`.env` mode 0600 root, properties 0644 daemon-readable,
bin 0755 root); the service user writes ONLY its state directory
(`ReadWritePaths=${STATE}` — no WORKDIR write); an existing binary is
sha256-revalidated on rerun; the unit update is transactional (prior
unit snapshotted + restored on failure); an unreadable TLS pair is
CONFIG_INVALID before any mutation; post-install verification is
role-specific (node: native HI probe). Uninstall removes the release
channel and timers.

Signed update channel (V4 Phase B, F19/F20 substrate — OPT-IN): the
installer places `auto-update.sh` and the release trust anchor
(`templates/release.pub` → `$WORKDIR/trust/release.pub`, root-owned)
into the workspace. The updater is role-aware, verifies an
openssl-ed25519 SIGNED manifest `{version, arch, sha256, url,
signature}` against that anchor, binds the manifest arch to the host,
enforces monotonic anti-rollback (explicit operator recovery override
`STS_ALLOW_ROLLBACK=1`), single-flights via flock, swaps the binary
transactionally with a crash-recovery journal, probes the new binary
functionally per role BEFORE committing, and restores the
last-known-good on any failure. It never runs unless the role `.env`
sets `STS_MANIFEST_URL` — no URL, no update. The release signer key is
distinct from the controller identity key; only its PUBLIC half lives
in this repository.

## 8. Compatibility and claims

OoklaServer protocol parity (NetGauge, HTTP surface, WS, TLS/ALPN, SSL
properties semantics, UDP, byte accounting, ipTracking) is implemented and
regression-tested against the official binary's empirically documented
behavior (docs/research/ssl-props, tests/e2e). Protocol parity is NOT
official Ookla platform acceptance; per-session cross-VPS aggregation is
NOT offered; multi-user aggregate capacity is the real capability.
Measurement results are never manipulated.

## 9. What is explicitly NOT done yet (honest list)

- Real VPS-2 deployment and real-systemd reboot/crash soak (PENDING —
  operator executes the verified install command on the v1.4.0-beta.2
  release; that deployment IS the production beta acceptance start).
- Offline root-of-trust hierarchy; client-cert mutual TLS on control
  (documented known gap: the controller signer is the online anchor;
  message-level Ed25519 signatures + operator bearer protect the
  control plane today).
- Real-host authorization evidence for typed maintenance (drain/resume/
  restart/repair are implemented and lab-tested end-to-end; the
  real-VPS authorization demonstration is operator-gated; MANAGED_READY
  not claimed).
- F20 ceremony remainder: the v1.4.0-beta.2 release signer (keypair #4,
  public half `templates/release.pub`, DER SHA-256 d7f1d31b…01c55) was
  generated in the agent sandbox — same custody model as beta.1; ROTATE
  through a true offline ceremony before production-final promotion.
  SLSA provenance attestation and a full reproducible-build program
  remain PENDING (deterministic double builds + SBOM + provenance notes
  ARE in the kit).
- Live Cloudflare guest deployment is operator-optional (the worker is
  implemented, runtime-tested on real workerd with KV persistence, and
  deployable from any authorized node; live operation is the operator's
  decision).
- Official-client fresh-run evidence and the authorized VPS-0/VPS-1/VPS-2
  real-world gates (operator-gated; see §0.4).
- Hybrid (direct-edge) migration: FROZEN by decision; legacy experiments
  preserved, not activated.

CLOSED at lab level by the V6 session (evidence:
report/REQUIREMENT_TRACEABILITY.md + report/2026-12-05-v6-beta-completion.md):
F26 (signed install chain, launcher pins, root-owned trusted metadata),
F27 (strict SemVer updater comparator), F28 (pending-until-ack directives
with expiry/supersede/idempotent retry), F29 (endpoint admission policy,
SSRF-safe no-redirect probes, serialized fail-visible durable sequences,
honest native-readiness selfHealth), F22 remainder (restart/repair typed
ops), F17 (Guest KV persistence + signature-verified publish from any
authorized node + controller push + node bootstrap consumer, runtime-
tested on real workerd), F23 (100 real daemons: convergence 6.1s,
recovery 1.5–4.5s, server CPU-per-byte overhead 0.4–4.1% (≤5% target),
RSS ~13.7 MB/daemon; 1000-identity production-path stress p95 3.7 ms;
measured rev-skip optimization). Plus: CI push trigger repaired (was a
plain YAML string — only PR triggers ever fired), controller+node
self-record sweeper decay fixed, updater equal-version tamper detection
added. Current version: **1.4.0-beta.2** (source; the signed release kit
is cut from the exact tested final commit). Production beta and final
acceptance follow §0.4.
