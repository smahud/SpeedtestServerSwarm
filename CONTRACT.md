> **BINDING OPERATOR CORRECTION — 2026-12-09:** Read [OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md](docs/architecture/OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md) (relative path may differ from this file) before relying on this document. Where any text below conflicts with that amendment, the amendment controls. The binding decisions are: install + explicit acceptance automatically makes every project installation a Swarm member without per-node manual approval; declining means do not install; VPS-0 is Controller + native node; VPS-1 is official F-Node + native node + designated Guest provisioner; VPS-2 and every later installation auto-join; Controller has full root-equivalent remote administrative authority over all accepted members as disclosed at install; Guest is a shared signed metadata/discovery bridge, not a root administrator or payload proxy; one official-client session to VPS-1 must receive real direct DL and UL payload from multiple physical nodes without a single-node mandatory transit relay. This document has not yet been fully line-by-line reconciled merely by this notice; see the reconciliation report for remaining work and evidence.

---

# CONTRACT — SpeedtestServerSwarm (current binding product contract)

This is the CURRENT contract of record. It supersedes the historical
`docs/context/` documents (kept intact as history — see
`docs/context/MASTER_PROMPT_...V2.md` and
`docs/context/SpeedtestServerSwarm_AUDIT_HANDOFF_2026-11-29.md`). Where
this file and older documents disagree, this file wins. Honesty rule:
implementation descriptions are evidence-qualified; the mandatory target
in §0 is distinct from implemented/lab-tested behavior. Untested or incomplete
items remain open.

Document hierarchy (V9, 2026-12-07): CONTRACT is the single binding
authority; README must agree with it; docs/context/START_HERE.md is the
mandatory new-agent entry point; docs/context/CURRENT_STATE.md records the
actual current repository and operational state (dated; revalidate live);
architecture/operations/research/validation documents are
implementation-neutral technical contracts and dated evidence; historical
prompts and reports are history only and never override CONTRACT. Status
labels used across all documents: TARGET, IMPLEMENTED, PASS_LAB,
PASS_REAL, INTERMEDIATE, INVESTIGATION, NOT_RUN, BLOCKED, WITHDRAWN.
Target statements are always distinct from implemented claims; evidence
recorded only in a commit message is NOT recorded — it must reach report/
before it counts.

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

### 0.0 Canonical entities, roles and terminology

The canonical topology is **one Master Controller on VPS-0, zero or more
native Swarm Nodes on VPS hosts, and zero or more Guest Discovery Workers
running on Cloudflare**.

- **Master Controller:** the single control/policy authority for this
  NetworkID. Initially hosted on VPS-0.
- **Master Discovery:** the signed `/swarm/v1/discovery` API served BY the
  Master Controller. It is not a separate VPS, service authority or
  Cloudflare Worker.
- **Swarm Node:** a VPS/server running the native Ookla-compatible
  measurement service and the Swarm Agent.
- **Swarm Agent:** the per-node software component handling enrollment,
  heartbeat, sync, P2P gossip, locator adoption and recovery.
- **Guest Discovery Worker:** an optional Cloudflare Worker that caches
  and serves controller-signed public discovery data. It is not a VPS,
  Swarm Node, controller replica, administrator, enrollment authority,
  measurement server or daemon role.
- **Guest locator:** the public URL of an approved Guest Worker.
- **Controller locator:** the mutable URL used to reach Master Discovery.
- **NetworkID/trust anchor:** the stable network identity and pinned
  controller signer public key; neither is a domain, IP or Worker URL.

The Worker is shared infrastructure for the whole NetworkID. The node
whose operator provisions it does not own it exclusively and does not gain
controller authority. A Guest Worker is never a “guest node” or
“node+guest server”. See
[canonical roles and authority](docs/architecture/roles-and-authority.md)
for the full glossary and current-versus-target distinctions.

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
separate, explicitly authorized cryptographic trust-anchor transition,
never an accidental side effect of changing an address.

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

**Current implementation status (V7b, 6 Dec 2026):** the durable independent
`locator_revision`, the operator Change/Force Re-announce action
(`POST /swarm/v1/admin/discovery/announce` + `GET /swarm/v1/admin/discovery/status`),
the all-ingress Agent locator adoption (inbound gossip included), bounded
fallback locators, signed locator-ack tracking and real daemon-level
migration tests (incl. a 100-daemon scale-lab phase) are IMPLEMENTED and
lab-tested on the `v7b/production-beta-closure` workstream. See the V7B
execution record for the exact evidence; real-host VPS-0 deployment and
operator acceptance remain the live gates.

### 0.2.2 Owner authorization, typed maintenance and host boundary

Every managed Swarm Node must be a dedicated OoklaServer/Swarm host, not a
mixed-use/shared workload. The host owner retains ownership and general
administrative control. Enrollment requires explicit, durable,
identity-bound and versioned consent to the current ToS; consent is
revocable by leaving/revocation. The current version is
`tos-2026-11-29`, matching `internal/swarm.ToSVersion`.

The Controller is the sole Swarm policy and maintenance authority, but
this does NOT grant it unrestricted operating-system root access. The
current product contract is:

- Controller-originated project maintenance is limited to the authenticated,
  controller-signed, expiry/replay-protected and audited typed operation
  set implemented by the product: `drain|resume|restart|repair|diagnostic`.
- The typed administration capability requires the separate explicit
  `--admin-authorized` consent recorded on the node. Ordinary enrollment
  consent and dedicated-host declaration do not silently imply this
  optional typed administration permission.
- The typed executor is limited to project-owned service operations and
  its local privilege boundary. It is not a general remote shell or
  arbitrary command runner.
- General OS/root administration, if required for host maintenance, stays
  on a separate legitimate owner-provisioned authenticated channel outside
  the public Swarm protocol. Existing UAEG may be used only where already
  authorized; it is protected infrastructure and is not a runtime
  dependency for a new node.
- Ordinary nodes, peers and Guest Workers cannot originate, alter, relay
  as authority, delegate or execute controller maintenance. No shared
  root password, hidden persistence or unauthenticated shell is allowed.

A cryptographic root-of-trust key and the operating-system root account
are different concepts. Do not infer host-root authority from a signing
key, controller role, dedicated-host declaration or typed-maintenance
consent. Do not add mandatory root-equivalent access, a privileged executor
for arbitrary commands, or a new ToS version without a separate explicit,
dated operator decision and matching source/test migration. The V7
root-equivalent requirement F32/T21 is WITHDRAWN and is not an implementation
gate.

**Serving clients together** means eligible native endpoints participate
in one cooperative infrastructure, with automatic topology/capacity
awareness and safe admission/availability behavior; multiple genuine
independent official-client sessions can use different eligible nodes.
Validate any selection or distribution mechanism against actual official
client behavior and legitimate advertised endpoints. The controller,
peers and Guest do not relay measurement payload as an authority; do not
invent an unsupported cross-endpoint mechanism that pools several VPS
into a single official client measurement via DNS tricks. No synthetic
capacity, inflated results, identity
spoofing, or bypass of Ookla selection/monitoring. If a desired
distribution property cannot be achieved under official protocol and
policy, document the evidence and exact limitation, mark it unresolved
and obtain operator decision rather than silently change the target.
Parallel official-CLI runs against VPS-1 measure VPS-1, not VPS-2 hosting
capacity or end-user single-session aggregation. Pilot separately,
authorized, bounded and non-disruptive. Campaign execution is not a
replacement for actual cooperative server operation.

(V9 note, 2026-12-07: the pre-V8 prohibition of per-session multi-VPS
pooling in this section is superseded for WITHIN-pinned-endpoint
per-session distribution by §0.6 and the §0.7 target; the prohibitions on
cross-endpoint and DNS-trick schemes remain fully in force.)

### 0.3 Guest Discovery — Cloudflare Worker, optional deployment, shared use

Guest Discovery is an optional external discovery/cache layer implemented
as a Cloudflare Worker. The Worker runs on Cloudflare infrastructure, not
on a VPS. It is not a Swarm Node, a controller replica, a membership role,
an administrator or a measurement endpoint. A Worker provisioned by VPS-1,
VPS-2 or any later authorized node is shared by the entire NetworkID; it
is not attached exclusively to the provisioning node.

Deployment is optional; the product capability and its lab verification
are mandatory. The intended installer flow is: an operator enables Guest
provisioning and supplies their own permitted, appropriately scoped
Cloudflare credential locally; the installer deploys the project Worker,
creates/configures Workers KV, pins the controller PUBLIC trust key,
sets an initial origin, verifies the Worker, and submits its URL for
authenticated/auditable approval by the Controller. Cloudflare credentials
are provisioning-only: never send them to the Worker, Controller registry,
P2P gossip, other VPS, reports or Git. The Controller private signing key
must never leave VPS-0.

Approved Guest URLs are published inside controller-signed discovery
state. Every node and approved Guest must automatically learn, persist
and share the current approved Guest locator list. A new Worker must not
require editing every node's `.env`. Guest refresh origin must follow the
newest verified signed controller locator; `SWARM_ORIGIN` is initial
bootstrap/fallback, not a permanent dependency on VPS-0's old domain.

Public Guest records may contain only minimal, approved bootstrap
metadata: NetworkID, controller locator(s), locator/freshness/revision/
expiry metadata and approved Guest locator(s) as required. No full private
registry, exact physical addresses, node secrets, private endpoints,
operator bearer, Cloudflare credential, controller private key or
measurement payload. A public signed controller locator is an intentional
bootstrap exception to the rule against exposing arbitrary node endpoints.

The Worker must verify controller signature, NetworkID, freshness,
monotonicity, expiry and revocation scope before accepting a record;
invalid/stale/conflicting records never replace last-known-good. It must
distinguish live controller health from cached data, use persistent KV
when claiming durable last-known-good behavior, bound refresh/write rates,
and fail honestly when no valid record exists. Test cold-isolate restart,
origin loss/rollover, cross-Guest sharing, quota/backoff, stale/invalid
records and no-CF operation. No payload relay, traffic proxy, admin
authority or required paid Cloudflare service is allowed.

**Current implementation status (V7b, 6 Dec 2026):** the Worker enforces
the full consumer policy (signature, NetworkID, freshness, expiry,
monotonic revision) on BOTH origin refresh and publish, FAILS CLOSED
without the pinned anchor (an unverified origin document is never cached
or served), and follows the newest VERIFIED controller locator (origin
rollover; `SWARM_ORIGIN` is bootstrap/fallback only). The approved Guest
list travels inside the controller-SIGNED snapshot, is learned and
persisted by every node (no `.env` edits), and the authenticated/auditable
controller registration route (`POST /swarm/v1/admin/guests`) persists
the list and force re-announces it. Optional installer-driven Cloudflare
provisioning exists (`installer/guest-provision.sh`, local credentials
only, fail-closed). Workerd runtime tests W1–W16 and real-daemon Go
integration tests cover the matrix; live Worker TRUST_PUB pinning and a
recorded live deployment are the remaining operator actions. F31/T20 is
closed at lab level; deployment itself remains optional.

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
owner consent are mandatory. Preserve the Controller's exclusive Swarm policy authority and the
bounded typed-maintenance boundary in §0.2.2; node/peer/Guest must never
gain it. Preserve UAEG without making it a runtime dependency.
No new architecture, dependency or infrastructure unless a measured
necessity is documented and approved. Enterprise grade = evidence-based
correctness, security, performance, reliability and maintainability,
not more frameworks. Preserve T01–T20 and T22–T23, F01–F31 and
subsequent verified findings. F32/T21 are withdrawn by the operator
clarification and must not be implemented. Close all feasible gates,
mark operator-only checks honestly.
The V5 execution target and previous audit remain binding unless expressly
clarified here. Update README, CONTRACT, traceability and CURRENT_STATE
with each verified milestone; source/tests and checkpoint must be pushed,
not left solely in an ephemeral agent session.

### 0.6 Single-session multi-node distribution (owner decision, 2026-12-07)

The project owner has explicitly decided (Master Prompt V8, delivered
2026-12-07) that the product target INCLUDES serving ONE unmodified
official Speedtest client session with MULTIPLE physical Swarm nodes
working in parallel. This supersedes the earlier §0.2 wording that
prohibited per-session multi-VPS pooling and the §8 "not offered"
claim; those sentences must be read as historical (pre-V8) scope.

Implementation status is evidence-qualified, not assumed: the per-
connection distribution ingress (control/loss/UDP stay local;
DOWNLOAD/UPLOAD spread across healthy weighted backends behind the one
pinned endpoint; LOCAL terminal fallback) is implemented and PASS_LAB
(two real daemons, per-node byte attribution). The LIVE official-client
multi-VPS proof was EXECUTED on 2026-12-07 (runbook Phases C/D; official
Ookla CLI 1.2.0.84, non-publishing, hosts-override): PASS_REAL, recorded
in report/2026-12-07-v9-execution.md (evidence trail: the fix commit
2dc9d05 message plus the V9 transcription; raw run artifacts live with
the session deliverables). Per §0.7 this V8 implementation is
INTERMEDIATE: it proves connection-level distribution, remote backend
payload processing, per-node attribution and official-client completion
— NOT the final no-transit-bottleneck target.

Binding invariants of this decision:
- Official clients only, unmodified; the client's own aggregation and
  result semantics are preserved (§0.1 unchanged).
- No result inflation or manipulation of any kind; per-node traffic is
  attributable and honestly reported.
- The aggregate-session-throughput bound is the INGRESS node's port
capacity (relayed backend traffic transits the ingress); this limit is
documented, not hidden.
- The Guest Discovery Worker remains discovery-only; the Controller's
policy authority, signed membership and endpoint admission are
unchanged; distribution backends are operator-configured or derived
only from controller-SIGNED snapshots.
- VPS-1's production service and registration are protected; live
changes require the backup/rollback procedure of the runbook.

### 0.7 True distributed payload (owner decision V9, 2026-12-07)

The project owner has decided (Master Prompt V9, 2026-12-07; durable
record: docs/context/MASTER_PROMPT_V9_TRUE_DISTRIBUTED_PAYLOAD.md) that
the FINAL product target includes serving ONE unmodified official client
session with actual DL and UL payload work distributed across multiple
physical Swarm nodes WITHOUT any single node being the mandatory transit
for all remote measurement payload. An architecture under which all
backend payload still transits one node is an intermediate milestone
only and may never be presented as final. This is a mandatory acceptance
target, not an optional optimization.

Acceptance criteria (all mandatory; unmodified official clients only;
LAB and REAL evidence labeled separately; NO-GO if not met):
1. at least two physical nodes contribute actual DL payload bytes;
2. at least two physical nodes contribute actual UL payload bytes;
3. per-node bytes are measured independently on each node;
4. the client completes successfully (EXIT=0, non-publishing procedure)
   with measurement semantics and packet-loss coherence preserved;
5. no single node forwards all remote payload — proven by per-node
   interface/byte counters, never by diagrams or simulated claims;
6. no artificial result inflation and no hidden throughput bottleneck;
7. CPU and network-interface utilization recorded; aggregate throughput
   and per-node contributions reported;
8. scale tests increase the number of actual physical nodes where
   possible.

Investigation mandate: evaluate data-plane candidates objectively (L4
packet steering; direct-server-return; kernel routing and eBPF; native
endpoint distribution; connection-specific backend selection;
return-path symmetry and routing constraints; TCP connection and
source-address preservation; UDP loss-channel coherence; TLS and
official client protocol behavior; DL/UL asymmetry; interface capacity
and CPU limits) under docs/architecture/distributed-data-plane-research.md
— no technology is assumed to work until tested. Binding constraints: no
custom or modified clients; no result manipulation; no new mandatory
paid external service (any such dependency is surfaced as an operator
decision, never adopted silently); no silent change to the
single-controller authority model; preserve working V8 until a tested
replacement passes the acceptance protocol above.

## 1. Product and roles

One Go product (`speedtestserver`), one binary, all roles by configuration:

| Role | What runs | How selected |
|---|---|---|
| controller (controller-only) | control plane ONLY on 8080 (no native measurement service, no native candidate advertised) | `STS_ROLE=controller`, NodeActive absent or 0 |
| controller+node | control plane + native node on the same 8080 (single member record `controller+node`, counted once) | `STS_ROLE=controller` + operator-added `NodeActive=1` |
| node | native measurement daemon + Swarm Agent (gossip/health surface on 8080) | `STS_ROLE=node` |

A Cloudflare Guest Worker is an external service, not an additional
runtime role or member VPS. The presence of legacy `node+guest` strings
in internal membership code does not change this architecture.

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
  closed (see TERMS_OF_SERVICE.md, version `tos-2026-11-29`).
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

  V10 trust bootstrap (operator instruction 2026-12-07, master prompt
  §6.4): the public discovery envelope now carries `signer_pub` (the
  controller signer PUBLIC KEY, 64 hex) next to the signature, and the
  node installer RESOLVES the anchor when STS_TRUST_PUB is unset:
  operator-provided key > verified fetch from the configured
  STS_MASTER_API/discovery (Ed25519 signature verified with the served
  key over the exact payload bytes; the advertised master_api must equal
  the configured locator; expiry checked; TLS-verified on https, loud
  warning + printed DER-SHA256 fingerprint on plain http) > CONFIG_INVALID
  fail-closed (nothing installed). A managed Swarm Node therefore always
  ends up with the controller identity anchor pinned, and P2P gossip is
  ON by default for managed installs. The controller signer key and the
  release signing key (templates/release.pub) remain DIFFERENT keys in
  DIFFERENT trust domains and are never mixed. The bootstrap controller
  must run a binary that serves `signer_pub` (the live VPS-0 controller
  predates it until the operator updates it; until then the documented
  manual pin path applies).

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
  lastknown-good copy (master_locator.json) restored on cold restart,
  and tries [active locator, operator seed] as enrollment candidates.
  A controller that moves (old URL dead) is re-learned through peer
  gossip without operator intervention; a forged locator from an
  untrusted key is never adopted (verified by regression test).
- Topology evidence: 100-identity sparse-chain convergence test
  (node81→98→76→54→198 + 95 more in short chains) over real HTTP with
  one-record seeds; multi-process daemon e2e over independent 8080
  sockets (loopback-alias lab; true netns needs a privileged lab).

## 5. Administration and UAEG continuity

- Controller is the ONLY Swarm policy and maintenance authority. The V6
  typed maintenance implementation is a bounded project-service capability,
  not general host-root authority. Controller-only `POST /swarm/v1/admin/ops`
  uses the operator bearer token (fail-closed) and the closed typed action
  set `drain|resume|restart|repair|diagnostic`; command-like actions are
  rejected. Directives are controller-SIGNED, expiry-bounded and verified
  node-side (pinned signer, target match, closed action set, monotonic OpID
  replay guard and explicit optional `--admin-authorized` consent).
  F28 reliability: a directive remains pending until the node ACKS durable
  application in a SIGNED heartbeat (`applied_op`); application persists
  before ack, with idempotent retry across response loss and restart.
  The audit trail records queued → delivered → applied (or expired/
  superseded). `restart` uses the normal signal/systemd supervisor path;
  `repair` runs bounded checks and writes `maintenance_report.json`.
  Real-host authorization evidence is operator-gated; MANAGED_READY is
  NOT claimed. General host-root administration, if needed, stays on a
  separate owner-provisioned channel outside the Swarm protocol.
- Existing UAEG on VPS-0/VPS-1 is a development asset: unchanged,
  untouched, no credential rotation, no port/config change. Nodes never
  require UAEG or another public port to enroll.
- Native network-facing daemon runs least-privilege (system user, hardened
  systemd unit).

## 6. Guest Discovery (Cloudflare Worker) — optional external cache

The Guest Worker is a separate Cloudflare service shared by the network;
it is not a VPS role. The current source exposes `GET /discovery`,
`POST /publish` and `GET /healthz`. Workerd/Miniflare tests cover
controller-signature verification, last-known-good KV persistence when
bound, cold-isolate restore, freshness/monotonicity checks, size limits,
rate limiting and honest failure when no valid record exists.

V7b (6 Dec 2026): the approved Guest list now ALSO travels inside the
controller-SIGNED snapshot (`SnapshotDoc.guest_locators`); every node
learns and persists it without `.env` edits; the Agent Guest consumer
enforces the full NetworkID/freshness/expiry/revision policy before
adopting `master_api`; the Worker origin follows the newest VERIFIED
controller locator (rollover — `SWARM_ORIGIN` is bootstrap/fallback
only) and fails closed without the pinned anchor; the authenticated
controller registration route (`POST /swarm/v1/admin/guests`) persists
the approved list durably and force re-announces it to the whole
NetworkID; optional installer-driven provisioning exists
(`installer/guest-provision.sh`, operator-local Cloudflare credentials
that never leave the provisioning host). `POST /publish` still
authenticates the RECORD, not the publishing caller's NodeID — content
authenticity, not per-node authorization, which grants no privilege.
F31/T20 is closed at lab level (workerd W1–W16 + real-daemon Go tests);
the live Worker TRUST_PUB pin and any live deployment are operator
actions. Deployment itself remains optional. No-CF operation remains
fully functional. No private registry, credentials, controller private
key, admin authority or measurement payload may enter the Worker.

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

V10 additions (operator instruction 2026-12-07): (1) the node installer
pins the controller signer anchor between consent and any service
mutation — see the trust-bootstrap note in §3 (manual key > verified
fetch > fail-closed CONFIG_INVALID; the loud lab-only hatch is
STS_TRUST_BOOTSTRAP=off); (2) the default controller endpoint in the
templates is `http://speedtest.yapsidarussalam.or.id:8080` — matching
the LIVE controller (verified 2026-12-07: the control plane serves HTTP
and its own signed discovery advertises the http:// locator); switch to
https:// only after enabling the TLS pair in OoklaServer.properties.

Systemd lifecycle evidence: unit contract + installer lab with a REAL
daemon-spawning systemctl shim (L1–L10 + updater U0–U8 + the V10
trust-bootstrap B-series; 107 checks at the V10 session);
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
official Ookla platform acceptance. Per-session multi-node distribution
WITHIN one pinned endpoint is implemented (V8 owner decision §0.6) and
live-proven PASS_REAL (recorded 2026-12-07) as an INTERMEDIATE
ingress-relay implementation; the V9 §0.7 true-distributed-payload
target remains OPEN (INVESTIGATION; nothing validated — see
docs/architecture/distributed-data-plane-research.md); cross-endpoint or
DNS round-robin single-session schemes remain unsupported, and
multi-user aggregate capacity remains a separate real capability.
Measurement results are never manipulated.

## 9. What is explicitly NOT done yet (honest list)

- The V9 §0.7 target is NOT achieved: V8 relays every remote backend
  connection through the ingress node (measured live: aggregate DL
  bounded by the ingress egress pipe). The distributed data-plane
  investigation is INVESTIGATION status — no candidate validated; NO-GO
  for the §0.7 acceptance criteria until real tests pass on physical
  nodes.

- Real VPS-2 deployment and real-systemd reboot/crash soak (PENDING —
  operator executes the verified install command on the NEW signed release
  cut from a green main SHA with signer keypair #5. V10 decision
  (2026-12-07, report/2026-12-07-v10-execution.md): v1.4.0-beta.3
  PREDATES the V8/V9/V10 source and is NOT the VPS-2 deployment release;
  that deployment IS the production beta acceptance start).
- Offline root-of-trust hierarchy; client-cert mutual TLS on control
  (documented known gap: the controller signer is the online anchor;
  message-level Ed25519 signatures + operator bearer protect the
  control plane today).
- Real-host authorization evidence for typed maintenance (drain/resume/
  restart/repair are implemented and lab-tested end-to-end; the
  real-VPS authorization demonstration is operator-gated; MANAGED_READY
  not claimed).
- F20 ceremony remainder: the current release signer (keypair #5, public
  half `templates/release.pub`, DER SHA-256 f60952f1…c727; rotated at the
  v1.4.0-beta.3 release-prep commit 1c2020e) was generated in the agent
  sandbox — same custody model as beta.1/beta.2; ROTATE through a true
  offline ceremony before production-final promotion. SLSA provenance
  attestation and a full reproducible-build program remain PENDING
  (deterministic double builds + SBOM + provenance notes ARE in the kit).
- Cloudflare Guest deployment is operator-optional. F31/T20 (installer
  provisioning, authenticated registration, dynamic signed Guest-list
  propagation, origin rollover) is CLOSED at lab level (V7b; §0.3/§6);
  the live Worker has TRUST_PUB pinned and serves verified discovery.
  Additional live deployments are operator-optional, and a live
  deployment is never proof of a valid trust anchor or valid discovery
  without recorded verification.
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
added. Current version: **1.4.0-beta.3** (source; the signed release kit is
cut from the exact tested final commit; the post-release version policy
keeps source at beta.3 until the operator's release-prep commit).
Production beta and final acceptance follow §0.4.


# Operator-approved architecture amendment — 2026-12-09

This amendment is binding and overrides any contradictory earlier paragraph in this CONTRACT until the detailed line-by-line reconciliation is complete. The full specification is [docs/architecture/OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md](docs/architecture/OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md).

## A. Automatic membership

INSTALL + explicit acceptance of the complete ToS = automatic membership in the configured Swarm NetworkID. DECLINE = DO NOT INSTALL. There is no per-node manual approval, invitation/allow-list step or permanent standalone/external-backend-only project installation. Automatic proof-of-possession, identity, signature, NetworkID and replay checks are machine security checks, not human approval. If Controller connectivity is temporarily absent, the accepted member remains pending synchronization and retries through trusted Guest/P2P paths; it must not become a permanent standalone node or wait for manual approval when connectivity returns.

## B. Full root-equivalent Controller authority

The Master Controller on VPS-0 has full root-equivalent remote administrative authority over every accepted member, disclosed and explicitly accepted during installation. This includes OS/security/package updates, project updates, configuration, systemd/service management, filesystem/dependency/network/firewall repair, diagnostics, rollback, reboot and owner-assisted manual administration. This supersedes all earlier typed-maintenance-only, optional admin-authorized, project-only and no-root statements. Implementation must provide mutual authentication, Controller-only authorization, signed/replay-protected jobs, audit, expiry, revocation, secret protection and out-of-band recovery. It must not be weakened to a typed allow-list. Peers and Guest do not receive this authority.

## C. Mandatory roles

VPS-0 is Master Controller + native Swarm node and counts once. VPS-1 is registered official Ookla F-Node (Server ID 75239) + native Swarm node + initial Cloudflare Guest provisioner. VPS-2 is not yet deployed with this project; its install + accept automatically makes it a member and starts Production Beta. Every subsequent project VPS/server installation automatically joins. F/STC/H classifications do not determine membership eligibility. VPS-1 is not an external/static/read-only backend exception.

## D. Shared Guest bridge

Cloudflare Guest is a shared, signed, bounded metadata/discovery store-and-forward bridge for all members. It carries Controller locator/trust/membership information and node-signed identity-bound announcements for endpoints, health, capacity, version, sequence and expiry. Receivers independently verify records. Guest may relay accepted registration information while Controller is offline; no manual approval is introduced. Guest is not a Controller replica, root administrator or measurement-payload proxy. VPS-1 is the initial designated provisioner and stores the Cloudflare API token locally; the token is never placed in Worker, peer, logs or Git.

## E. Final measurement requirement

One unmodified official Ookla client session connects to VPS-1's registered endpoint (currently speedtest.lumajangnetworks.my.id:8080, directory Server ID 75239). Multiple physical native nodes must directly contribute actual DL and actual UL payload in that same session. No single VPS may be a mandatory transit relay for all remote payload. Client results remain genuine; no result/byte inflation or client modification. Anycast/ECMP, provider L4/DSR, LVS/eBPF or another method may be evaluated; method is flexible, final behavior is not. V8 ingress relay and namespace-only labs are not final physical acceptance.

## F. Consent version and implementation status

The old source-matched ToS version does not prove acceptance of this materially expanded root authority. A new ToS version, source consent constant, installer display/acceptance flow and migration test are required before the new management capability is released. This CONTRACT amendment defines the target; it does not claim that current source already implements it. See the reconciliation report for remaining document and implementation gates.
