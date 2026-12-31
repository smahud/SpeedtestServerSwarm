# CONTRACT — SpeedtestServerSwarm (current binding product contract)

This is the CURRENT contract of record. It supersedes the historical
`docs/context/` documents (kept intact as history — see
`docs/context/MASTER_PROMPT_...V2.md` and
`docs/context/SpeedtestServerSwarm_AUDIT_HANDOFF_2026-11-29.md`). Where
this file and older documents disagree, this file wins. Honesty rule:
implementation descriptions are evidence-qualified; the mandatory target
in §0 is distinct from implemented/lab-tested behavior. Untested or incomplete
items remain open.

Document hierarchy (P0 policy baseline, 2026-12-10): explicit operator-approved decisions are embodied in the locked Architecture Constitution v1.2 and the dated decision baseline; this CONTRACT is the binding implementation contract and must agree with them; README and all operational/architecture documents must agree with CONTRACT; START_HERE is the mandatory new-agent entry point; CURRENT_STATE records the actual repository and operational state (dated; revalidate live); historical prompts/reports are evidence only and never override current policy. Status labels: TARGET, IMPLEMENTED, PASS_LAB, PASS_REAL, INTERMEDIATE, INVESTIGATION, NOT_RUN, BLOCKED, WITHDRAWN.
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

VPS-0 is the persistent Master Controller AND native measurement node. A production Controller installation always runs as controller+node and is represented by exactly one member record. `NodeActive=1` is mandatory in the production Controller configuration; absent or 0 is invalid for production and cannot create a controller-only member.

VPS-1 is the existing official Ookla F-Node and is a native Swarm member; preserve its registered service/identity during migration. VPS-2 and every future VPS/server installed with this project automatically joins the same NetworkID as a native Swarm Node. There is no standalone, optional-enrollment, manual-per-node-approval or static-backend exception.

AI sessions and UAEG are development/authorized administration tools, not runtime dependencies. The Master Controller is the only policy and host-administration authority. Other nodes have no Controller privileges.

F/STC/H/E classifications from the parent SWARM_NODE_MODEL are inventory/capability distinctions, not new administrative roles or proof of official approval. A registered F-Node and its capacity must meet current external hosting requirements independently. 8080 is the only mandatory inbound port for Swarm; official hosting requirements are separate (do not silently change properties or open other ports).

Every valid enrolled member automatically learns, retains, exchanges and reconciles verified swarm information: controller locator, peer identities, usable advertised endpoints, capabilities/roles, freshness, membership changes and revocations. Knowledge propagates transitively over bounded peers, not only via controller polling. Test sparse chains, long-offline rejoin, cold restart, changed node/controller IP, stale DNS, partition and recovery, with no manual full-registry injection. All reachable authorized participants converge on valid current information. During Controller outage, existing native services and authorized peer discovery continue; peer/Guest cannot issue policy or promote themselves. Persist trusted discovery state and verify actual network interactions.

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

### 0.2.2 Dedicated host, install-time membership and full Controller host authority (operator decision, 2026-12-10)

Every managed Swarm host is dedicated to OoklaServer and SpeedtestServerSwarm. No unrelated application, tenant, customer workload, public service or benchmark workload may share the host or compete with the measurement service. The OS and strictly necessary management/security/monitoring/backup/recovery agents are permitted as infrastructure, not as mixed application workloads.

The owner retains legal ownership but delegates full root-level host authority to the Master Controller over every project VPS, including VPS-0 itself, VPS-1, VPS-2 when deployed and every future project node. Authority attaches to the project installation and its automatic membership; there is no installed non-member state. This is a binding product requirement, not an optional feature:

- Controller authority includes OS/package updates and upgrades, dependency management, project/OoklaServer installation and updates, configuration, systemd/service lifecycle, project-required firewall/network changes, diagnostics, filesystem repair, recovery, reboot and rollback.
- The Controller may execute arbitrary administrative commands or scripts with root privileges. The listed maintenance operations are examples, not a closed allowlist. The old closed action set `drain|resume|restart|repair|diagnostic` is not the final authority boundary.
- For VPS-0 and VPS-1, the operator's explicit 2026-12-10 decision is the acceptance; persist it against their existing NodeIDs without another prompt. VPS-2 and all future installs explicitly accept the current ToS in the same installer invocation. There is no separate `--admin-authorized` flag and no per-command owner approval prompt.
- VPS-0 and VPS-1 are the only existing project hosts and are explicitly deemed to have accepted `tos-2026-12-10` by the operator's 2026-12-10 decision; persist this acceptance against their existing NodeIDs without another prompt. VPS-2 and every future project installation explicitly accepts the ToS in the same installer invocation. The project has one NetworkID and no installed non-member VPS or separate NetworkID mode. NetworkID/NodeID fields are cryptographic target-binding checks, not opt-in or scope carve-outs. Cloudflare account credentials and unrelated external infrastructure remain separate from VPS host-root authority.
- Only the Master Controller may originate administrative tasks. Ordinary nodes, P2P peers and Guest Workers cannot originate, modify, delegate or execute host-administration authority.
- Full root authority MUST use an authenticated and encrypted Controller-to-node channel, cryptographically authorized task envelopes, target NodeID/NetworkID binding, expiry, replay protection, durable audit and a root-owned local privileged executor separated from the least-privilege network-facing daemon.
- No shared root password, credential broadcast, unauthenticated public shell or peer/Guest command authority is permitted. These controls secure the full authority; they must not be used to reduce it back to typed-only project maintenance.
- Existing UAEG may remain as an owner-approved management facility, but it is not a runtime dependency and is not the only channel through which Controller maintenance may occur.

The current approved ToS version is `tos-2026-12-10`. The old `tos-2026-11-29` record alone is not the source of approval; the operator's explicit 2026-12-10 decision approves this ToS for the only two existing project hosts, VPS-0 and VPS-1. Their current consent records must be persisted against existing identities without an additional prompt. VPS-2 and every future project installation explicitly accepts the ToS in the same invocation. The current source/installer have not yet completed this implementation; see §7 and §9. This section is TARGET policy, not an assertion of implementation.

The earlier F32/T21 withdrawal described the operator's correction of an unapproved V7 draft. That historical withdrawal is superseded by the explicit operator-approved P0 decision dated 2026-12-10; full Controller root-level administration is now REQUIRED.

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

### 0.4 Production beta is the VPSxxx deployment and operational acceptance

> **V17 operator decision (2026-12-13, SSC-DEC-2026-12-13-ADDENDUM §4/§6):**
> the Production Beta target is a future operator-selected host
> (`VPSxxx` — a placeholder, deliberately NOT a real hostname), deployed
> MANUALLY by the operator on a fresh VPS potentially from another
> provider, ISP, ASN or region. The earlier wording that bound BETA_DEPLOYED
> specifically to a VPS-2 deployment is superseded. VPS-2 is now the third
> physical DEVELOPMENT F-Node (same NetworkID); VPSxxx is the beta
> acceptance host. One-invocation generic installation, automatic
> membership/discovery, automatic serving-eligibility evaluation and a
> manual deployment runbook are part of BETA_READY.

Distinguish three gates:
- **BETA_READY / installer handoff:** all mandatory implementation and
  pre-deployment lab/security/compatibility gates evidenced, zero known
  unresolved critical/high blockers, V16 findings resolved or formally
  dispositioned with evidence, full CI green on the exact release SHA,
  signed tested release candidate available at real verified URLs,
  README/CONTRACT accurate. VPS-0 controller installed and live with
  signed discovery, stable identity and current locator; deployed Guest
  (if present) has the verified controller trust key and serves valid
  signed data. VPS-1 official F-Node independently validated read-only
  using operator credentials, without disturbing Ookla/UAEG. The
  three-node development cluster (VPS-0/VPS-1/VPS-2) passes the physical
  development acceptance where network capability permits. The generic
  one-invocation installer and the manual VPSxxx runbook are complete and
  verified. No beta-ready claim based on green CI, kit or tag alone.
- **BETA_DEPLOYED / acceptance in progress:** the OPERATOR manually deploys
  the release candidate on a FRESH VPSxxx (not the agent; not a
  development host) using the generic one-invocation installer. The new
  node automatically joins the same NetworkID — no manual registry
  editing, no static backend list, no separate manual enrollment — and
  the Controller, native nodes, P2P discovery and configured Guest
  automatically learn and share verified information, including the
  new-node identity, membership, endpoint and capacity. The fabric
  automatically evaluates its serving eligibility; where its network path
  permits, it contributes real measurement payload to official-client
  sessions. **[Superseded 2026-12-18 — operator decision V30 §2 (network
  entropy): the provider-fabric route is out of scope; serving-eligibility
  evaluation proceeds through node-controlled, signed control-plane state
  (docs/architecture/network-entropy-and-node-controlled-routing.md), and
  any multi-worker payload contribution still requires a proven
  client-usable referral mechanism before a BETA gate may rely on it.]** Prove actual results, not just enrollment. Test 8080-only
  Swarm operation, signed lifecycle/update/rollback, restart/reboot,
  outage and recovery, accurate health and authorized management. The
  actual beta acceptance starts here, not at publication.
- **PRODUCTION_FINAL:** the same feature-complete beta passes operator
  manual acceptance and required real-world stability/compatibility gates;
  no unresolved mandatory defects. Promote that functional implementation,
  not a different untested build. If a defect appears, fix and retest a
  new beta. Official hosting submission/acceptance for each candidate is
  a separate operator/third-party gate. Never claim zero possible bugs or
  formal certification.

### 0.5 Commit, CI and evidence discipline

Every pushed source or documentation commit MUST trigger the required GitHub Actions workflow and reach GREEN on that exact commit SHA before the next logical milestone/commit is treated as complete. All development branches must be covered by push triggers; no skipped jobs, disabled checks, `continue-on-error`, branch-filter holes, red merges or manual claims of success. Run focused and full local checks before committing, push promptly, wait for CI, diagnose and fix failures deterministically. A flaky test is a defect to fix, not a reason to rerun until lucky. The final main HEAD and exact signed release tag both require green CI. Traceability and reports must record exact SHA, workflow run and result.

Keep Go, one binary, systemd, existing file-backed state, two installer entrypoints with one common core, one signed updater, bounded gossip and one controller authority. Mandatory dedicated-host/no-mixed-workload, install-time explicit consent, automatic membership and full Controller root-level host authority are defined in §0.2.2. Preserve UAEG without making it a runtime dependency. No new architecture, dependency or infrastructure unless a measured necessity is documented and approved. Enterprise grade means evidence-based correctness, security, performance, reliability and maintainability, not more frameworks.

Historical F32/T21 text that called full root-equivalent Controller authority withdrawn is superseded by the operator-approved 2026-12-10 decision in §0.2.2. Do not use the old withdrawal as a reason to omit the P0 implementation. Preserve all unrelated prior gates and status evidence; mark operator-only checks honestly. Update README, CONTRACT, traceability and CURRENT_STATE with each verified milestone; source/tests and checkpoint must be pushed, not left solely in an ephemeral agent session.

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

**[Status update 2026-12-16, V25 zero-relay mandate F01 — and fleet
closure 2026-12-21, V36: the V8 ingress-relay implementation was REMOVED
from the product. The `STS_DISTRIBUTOR*` keys are CONFIG_INVALID (exit
78) on every build after v1.6.0-beta.2, and the last fleet residual
(the `STS_DISTRIBUTOR_BACKENDS` key on VPS-1, with the relay banner at
every service start) was removed and verified clean on 2026-12-21 with
a byte-exact backup and a verified clean restart. The 2026-12-07
PASS_REAL record above therefore reads as HISTORICAL EVIDENCE of the
superseded intermediate, not as a live product capability; the §0.7
target itself is unchanged and remains open. See
report/2026-12-16-v25-execution.md and
report/V36-fleet-reconciliation-and-relay-removal.md.]**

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

**[V65 status update, 2026-12-31 — safety closure of the C-3′ machinery.]**
The V64 C-3′ research machinery stays DEFAULT OFF, and V65 tightened it:
`STS_C3_TRANSPORT` and `STS_C3_IFACE` have NO silent default (the former
fou-ipip default is REMOVED — tunnel transports are research-only
non-production paths requiring an explicit operator choice, and the
ingress remains a transit for steered packets, which the zero-relay
final form does not accept); `STS_C3_SERVER_ID` is REQUIRED (an official
target without its Ookla Server ID is unaudited, fail closed);
`STS_C3_WORKERS` is now an OPTIONAL operator RESTRICTION (the default is
dynamic eligibility from the controller-SIGNED registry — healthy +
reachable + worker-capable + not the target; no manual per-node lists);
target-identity records enforce resolver QUORUM (≥2 agreeing vantages
incl. one independent public resolver), full DNS response validation
(transaction id, question match, owner name, type/class, RCODE, CNAME
chains), the AUTHORITATIVE TTL honored exactly (no padded 60 s floor, no
synthetic expiry margins), re-verification of every persisted record at
config time (signature, network/target binding, serving gates —
deserialized JSON alone is never trusted), exact endpoint-host binding
(the substring match class is removed), and worker leases weight by
measured DOWNLOAD capacity (direction-aware scheduling). All
lab/unit-proven only; the G3 acceptance state is unchanged.

## 1. Product and roles

One Go product (`speedtestserver`), one binary, production membership is mandatory:

| Production role | What runs | Binding selection |
|---|---|---|
| controller+node | Master Controller control plane + native Ookla measurement service + Swarm Agent; one member record | Mandatory role on VPS-0; `NodeActive=1` is not an optional production opt-in |
| node | Native Ookla measurement service + Swarm Agent, P2P surface and privileged administration executor | Every VPS-1/VPS-2/future member host |

A controller-only process may exist inside isolated unit/integration test harnesses, but it is not an installable production role and must not be presented as a member installation. Every successful production installer invocation results in one member of the same NetworkID. There is no standalone, non-enrolled, controller-only or static-backend installation mode.

A Cloudflare Guest Worker is an external service, not a runtime role or member VPS. The presence of legacy `node+guest` strings in internal membership code does not change this architecture.

**NodeActive (migration rule):** production Controller configuration must activate the native node role. The previous absent/0 = controller-only behavior is legacy and must be removed from production templates/installers. A production install that would leave VPS-0 controller-only is CONFIG_INVALID. Test-only controller fixtures must be explicitly isolated from production configuration.

## 2. Ports and properties (single authority)

`OoklaServer.properties` is the ONLY port authority. Port 8080 is
mandatory everywhere (fail-closed). Additional ports are OPTIONAL,
configured only in properties, advertised/inventoried with verified
reachability and usable only as genuine fallback. 5060, 8443, 22, and UAEG
ports are never required by the swarm. The Controller control service
rides 8080. Outbound DNS/HTTPS for bootstrap/updates is not a public
inbound requirement.

**V61 (2026-12-31, IMPLEMENTED + PASS_LAB): native WireGuard coordination
overlay.** The in-process WireGuard engine shares the daemon's OWN UDP 8080
socket through a validated protocol classifier (native.WGPacketDemux): a
datagram is overlay traffic only when it carries the exact WireGuard wire
header (type 1..4 + three zero reserved bytes, per-type length bounds) or
an overlay control frame; the OoklaServer UDP lane is ASCII ("LOSS ...")
and provably disjoint. No extra port is opened, no external WireGuard
installation/daemon/config exists, and the measurement lanes are untouched
byte-for-byte (one nil-check branch on the native read path; regression
suite green). The overlay is a COORDINATION network only (V55-04 class):
membership/gossip/heartbeat/sync traffic prefers the encrypted tunnel when
a live session exists and falls back to the public HTTPS path otherwise;
MEASUREMENT PAYLOAD never enters it (the functional relay definition is
unchanged). Lab evidence: internal/wgtunnel (two-node real handshake, relay
fallback, endpoint rotation, shared-socket classifier); fleet PASS_REAL is
a future release-vehicle item.

## 3. Identity, trust, consent

- Node identity: Ed25519 key generated locally; canonical NodeID `n-` + sha256(pub)[:16] hex (128-bit fingerprint), full key binding checked at enroll/rejoin; private key stays local (0600, mode-checked).
- Enrollment binds the full metadata (endpoint, role, display name, coarse location, exact address) into the challenge proof; nonce is single-use; revoked members cannot re-enroll.
- **Consent target:** durable, identity-bound, version-pinned acceptance of `tos-2026-12-10`. VPS-0/VPS-1 have operator-approved acceptance recorded for their existing NodeIDs and are not prompted again. VPS-2 and future installs display the complete ToS before project mutation and obtain explicit same-invocation acceptance; decline/cancel means no project installation. Consent is mandatory and inseparable from automatic enrollment; no second `--admin-authorized` step exists.
- The operator explicitly approved `tos-2026-12-10` for existing VPS-0 and VPS-1, the only pre-existing project hosts. Persist this acceptance against their existing NodeIDs and the single canonical NetworkID without another prompt; the old `tos-2026-11-29` records alone are not the source of approval. VPS-2 and all future installs explicitly accept the ToS in the same invocation.
- **Current source mismatch:** the source constant `internal/swarm.ToSVersion` is still `tos-2026-11-29` at the audited baseline. P0 must update the constant, installer, migration logic and tests together. This contract does not claim the new policy is already implemented.
- Trust anchors: the controller signer is a persistent Ed25519 key (state dir, 0600). All membership data travels only inside controller-signed snapshot envelopes (members + revision + MasterAPI + network id). Nodes pin the controller signer (`STS_TRUST_PUB` hex); peers exchange verified snapshots P2P only after pinning. A separate release signer key exists for the update channel.
- V10 trust bootstrap: the public discovery envelope carries `signer_pub`; the node installer resolves the anchor by operator-provided key or verified fetch from the configured discovery endpoint (signature, locator binding and expiry checked), otherwise fails closed. The controller signer and release signer remain distinct. The live VPS-0 controller's signer-bootstrap compatibility must be revalidated before a new release is deployed.
- **Privileged administration trust:** root-level tasks must be authenticated and encrypted in transit, signed by the Controller administration authority, bound to NetworkID + target NodeID, expiry-bounded and replay-resistant. The node's root-owned executor validates the task before execution and writes a durable audit/result record. The release-signing key and Cloudflare API token are never accepted as administration authority.
- Known cryptographic gaps (offline root hierarchy, mTLS or equivalent authenticated encrypted control transport) must remain honestly recorded until closed. A privileged command channel must not be enabled in production over unauthenticated plaintext transport.
- **V61 WireGuard overlay identity (2026-12-31, IMPLEMENTED):** every node
  additionally holds a persistent Curve25519 WireGuard keypair
  (`wg_identity.json`, 0600, atomic, generated on first run, rotatable via
  the key manager; the private half is never logged, transmitted or
  displayed). It is cryptographically INDEPENDENT of the Ed25519 node
  identity (no cross-protocol key reuse), so rotating it never changes the
  NodeID; the public half travels ONLY inside controller-signed member
  records (`wg_pub`), and possession of the private half is proven by every
  completed handshake — a forged `wg_pub` yields a peer that never comes
  up (fail closed). The `wg_pub`/`wg_stun_endpoint` request fields are
  UNSIGNED on the wire (the `Version`/`DedicatedHost` precedent: adding
  them to a binder would break every deployed binary's signature); the
  hardening option (binder inclusion under a rolling-upgrade plan) is
  recorded as an open item.
- **V65 WGR3 — the asymmetric relay-sign identity (2026-12-31,
  IMPLEMENTED + lab-proven):** every node additionally holds a durable
  ED25519 relay-SIGN keypair (`wg_relayid.json`, 0600, atomic, separate
  seed; the private half never leaves the node, never logged or
  transmitted). The public half (`wg_rsig_pub`) travels ONLY inside
  controller-signed member records, carried by heartbeat/enrollment with
  its OWN versioned "wg2" identity-key attestation — an unattested or
  misbound key is dropped and counted, never silently accepted. Relay
  frames migrate from the WGR2 shared-HMAC model (every member held
  every other member's relay key — any member could forge another's
  relay identity) to per-origin ed25519 signatures ("WGR3" wire format);
  freshness window and per-source nonce replay rings remain, and BOTH
  formats are accepted during the rolling upgrade (the sender picks WGR3
  only toward peers whose signed record publishes `wg_rsig_pub`).
  Verification state is a lock-free copy-on-write snapshot per node
  (never a peer-manager callback from the engine's send path — that lock
  inversion deadlocks Reconcile/refreshStats; found live in the full
  suite and fixed by design). Evidence: unit + pipeline + a REAL
  two-engine relay session over exclusively WGR3 frames
  (`TestTunnelWGR3RelayFallback`); fleet PASS_REAL awaits the next signed
  release vehicle.

## 4. Membership, P2P, self-healing

- Controller: durable registry (members.json, inventory.json), persisted
  writes are fail-visible (an enrollment that cannot persist is not
  acknowledged), health sweeper (suspect/offline transitions), heartbeats
  (signed, clock-skew-bounded, LastSeen durable), reachability probes
  (bounded, known members only, role-aware — isolated test-only controller fixtures are
  not native-probed; production Controller members are controller+node).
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
- **V61 overlay peer authorization (2026-12-31, IMPLEMENTED + PASS_LAB):**
  overlay peers exist ONLY from controller-signed member records carrying
  BOTH `wg_pub` and `wg_ip` — an address or public key alone never
  configures a peer; revoked or vanished members are removed on the next
  applied snapshot; duplicate pubkeys/tunnel IPs are rejected; the peer
  bound is 256. The controller allocates durable /32 tunnel IPs from the
  virtual coordination subnet (wg_alloc.json; stable per member; the
  subnet is purely in-process — no kernel route, interface or TUN device
  is ever created, so the host's default route and measurement plane are
  structurally out of reach). NAT traversal: direct UDP first (advertised
  + controller-relay-observed + STUN-observed candidates, native WireGuard
  roaming), an in-band multi-provider STUN client, and an
  encrypted-datagram relay fallback through the controller ("WGR1" frames
  — the relay forwards opaque datagrams and holds no key). Idle peers emit
  zero datagrams (adaptive keepalive); active paths stay NAT-warm.
- Topology evidence: 100-identity sparse-chain convergence test
  (node81→98→76→54→198 + 95 more in short chains) over real HTTP with
  one-record seeds; multi-process daemon e2e over independent 8080
  sockets (loopback-alias lab; true netns needs a privileged lab).

## 5. Administration and UAEG continuity

The Master Controller is the sole Swarm administrative authority and has full root-level administrative capability over every enrolled member host in this NetworkID. The owner grants this authority once through install-time acceptance of `tos-2026-12-10`; there is no optional `--admin-authorized` flag or per-command owner prompt.

The target administration channel supports the OS and project maintenance required for autonomous operations: system/package updates and upgrades, dependency repair, project/OoklaServer updates, configuration, systemd/service operations, project-required firewall/network changes, diagnostics, filesystem repair, reboot, rollback and recovery. The Controller may issue arbitrary root-level commands/scripts when necessary; the old typed-only action set is not the final capability boundary.

Required safeguards: authenticated/encrypted Controller-to-node transport; cryptographically signed task envelope; target NodeID and NetworkID binding; short bounded expiry; monotonic sequence/nonce and replay protection; durable audit of issuer, target, task metadata, timestamps, execution result and failure; protected output with secret redaction; and a root-owned privileged executor separated from the least-privilege network daemon.

The existing `POST /swarm/v1/admin/ops` typed-operation surface is legacy/intermediate. It may be retained temporarily during migration but cannot be treated as satisfying full root authority. P0 must replace or extend it without opening an unauthenticated shell. No shared root password or peer/Guest authority is allowed. Local leave disables the executor immediately even offline; Controller revocation blocks new tasks and expires queued work.

UAEG on VPS-0/VPS-1 remains protected owner-approved management infrastructure. Do not modify or expose its credentials as part of Swarm enrollment. UAEG is not a runtime dependency for new nodes and is not a substitute for the Controller's native administration channel. The ordinary OoklaServer/Swarm network-facing daemon remains least-privilege; only the isolated privileged executor runs root.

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

Two stable production entrypoints, `install-controller.sh` and `install-node.sh`, share one reviewed installer core and signed release chain. Every root-executed byte is independently verified: launcher pin, signed per-architecture release manifest, version/architecture/digest binding, and transactional rollback on failure.

**Mandatory one-invocation installation flow (P0 target):**
1. The installer presents the complete current ToS (`tos-2026-12-10`) and dedicated-host/no-mixed-workload commitment before changing the host.
2. The owner explicitly accepts in that same invocation. Decline/cancel exits before project mutation and leaves no project service, Agent, privileged executor, systemd unit or membership.
3. The installer performs host preflight: supported OS/architecture, dedicated-host suitability, required network, port ownership and no conflicting workload.
4. It gathers only essential metadata/configuration interactively and generates validated `.env` and `OoklaServer.properties`; normal installation must not require a config-first stop-and-rerun workflow or manual file editing.
5. It creates/restores the durable node identity, verifies/pins the Controller trust anchor and validates the signed release.
6. It installs the native service, Swarm Agent and root-owned privileged executor with separated privilege boundaries.
7. It starts the minimum required services, performs challenge/proof enrollment and automatically obtains the Controller-signed membership snapshot.
8. It verifies native health, member identity, Controller locator, peer/gossip readiness and privileged-channel trust; only then reports `ENROLLED` / `CONTROLLER_PLUS_NODE`.
9. If trust, install, enrollment or mandatory health verification fails, it rolls back the incomplete installation and reports a clear failure. A successful standalone/pending-unenrolled production install is forbidden.

There is no install-without-membership mode, no optional enrollment, no separate `--admin-authorized` consent, and no production Controller-only mode. An explicit `--accept-terms` flag may be supported only as an affirmative response to this exact ToS in the same invocation; it must never be inferred or applied to a later second run.

**Existing-host migration:** VPS-0 and VPS-1 are the only pre-existing project hosts and are already explicitly approved under `tos-2026-12-10` by the operator's 2026-12-10 decision. The migration must preserve their existing NodeIDs, persist the accepted current-version consent against those identities and the single canonical NetworkID, and enable the privileged executor only after the secure channel is verified; do not prompt for a second ToS acceptance. The old `tos-2026-11-29` records alone are not the source of approval. VPS-2 and every future project install must display and obtain explicit acceptance in the same invocation. No other pre-existing project VPS/user exists.

V10 trust bootstrap remains a prerequisite: manual pinned key or verified fetch of the Controller signer from signed discovery; invalid/unavailable trust fails closed. The bootstrap locator is `http://speedtest.yapsidarussalam.or.id:8080` at the last recorded audit and must be revalidated before deployment; switch to HTTPS only when the live TLS endpoint is actually configured and verified.

**Privilege separation:** the ordinary measurement/control daemon runs least-privilege. The privileged executor is a distinct root-owned, signature-verified component with a minimal IPC boundary, protected state, secure task validation and durable audit. Its systemd unit and files must be root-owned; it must not grant the unprivileged daemon arbitrary local root access.

**Updates:** signed update and maintenance are mandatory managed capabilities, not an opt-in hidden behind an unset `STS_MANIFEST_URL`. The Controller can stage/authorize OS and project updates, verify signatures/digests, drain when appropriate, apply, health-check and rollback. No unverified package, binary or script may execute as root.

The previous installer behavior (`CONFIG_REQUIRED` first run, manual edit of two files, second run with `--accept-terms`, optional `--admin-authorized`, or `NATIVE_READY_PENDING_ENROLLMENT` as a successful install) is legacy and must be removed from the production path. Current source still has that behavior at the audited baseline; P0 implementation and installer tests remain OPEN.

## 8. Compatibility and claims

OoklaServer protocol parity (NetGauge, HTTP surface, WS, TLS/ALPN, SSL
properties semantics, UDP, byte accounting, ipTracking) is implemented and
regression-tested against the official binary's empirically documented
behavior (docs/research/ssl-props, tests/e2e). Protocol parity is NOT
official Ookla platform acceptance. Per-session multi-node distribution
WITHIN one pinned endpoint is implemented (V8 owner decision §0.6) and
live-proven PASS_REAL (recorded 2026-12-07) as an INTERMEDIATE
ingress-relay implementation **[superseded: the relay was removed from
the product by V25 (F01) and from the fleet by V36 (2026-12-21) — see the
§0.6 status update; the PASS_REAL record is historical evidence]**; the
V9 §0.7 true-distributed-payload
target remains OPEN (INVESTIGATION; nothing validated — see
docs/architecture/distributed-data-plane-research.md); cross-endpoint or
DNS round-robin single-session schemes remain unsupported, and
multi-user aggregate capacity remains a separate real capability.
Measurement results are never manipulated.

## 9. What is explicitly NOT done yet (honest list)

- The V9 §0.7 target is NOT achieved: V8 relays every remote backend
  connection through the ingress node (measured live: aggregate DL
  bounded by the ingress egress pipe). **[Superseded 2026-12-16 (V25)
  and 2026-12-21 (V36): the ingress-relay implementation no longer exists
  in the product or on the fleet — the residual VPS-1 configuration was
  removed and verified; the §0.7 target is unchanged and remains open.]**
  The distributed data-plane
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
  half `templates/release.pub`; rotated at the v1.4.0-beta.3 release-prep
  commit 1c2020e) was generated in the agent
  sandbox — same custody model as beta.1/beta.2; ROTATE through a true
  offline ceremony before production-final promotion. SLSA provenance
  attestation and a full reproducible-build program remain PENDING
  (deterministic double builds + SBOM + provenance notes ARE in the kit).
  **Fingerprint correction (V18, 2026-12-13):** the previously documented
  DER SHA-256 `f60952f1…c727` never matched any live anchor (V18 F14). The
  VERIFIED keypair #5 anchor (repo `templates/release.pub` == the
  v1.5.0-beta.1 kit anchor == the operator's VPS-0 signer; the published
  v1.5.0-beta.1 manifest verifies against it) hashed to
  `e8f7142e533c94d5209189d9cad4c60c04e6e2160773694f6824e24834384bc9`.
  All installers verify against EMBEDDED anchor bytes, never this prose.
  **Signer rotation #5 → #6 (V18, 2026-12-13, F15):** the private half of
  keypair #5 was generated in the V14 agent sandbox and never persisted to
  any project host — the recycled sandbox lost it (the VPS-0 file
  `rel-key.pem.b64` turned out to be the raw PUBLIC half, not the seed).
  Since no v1.6.0-beta.1 release could be signed, the signer was rotated to
  keypair #6, generated and held ON the operator's VPS-0 (root-only; better
  custody than a sandbox, still NOT the true offline ceremony). The current
  anchor is keypair #6, DER SHA-256
  `c2dc77bdb30fc64e7d9d5c24b645b9518c8e428e9d60b78ecbe8844408960ee7`.
  The v1.5.0-beta.1 channel remains verifiable by nodes pinned to #5; the
  v1.6.0-beta.1 release and its installers carry #6. Live-node upgrades to
  v1.6.0-beta.1 go through the new INSTALLER (which carries the new
  anchor), not the old updater channel — fail-closed by design. The true
  offline rotation ceremony remains REQUIRED before PRODUCTION_FINAL.
- Cloudflare Guest deployment is operator-optional. F31/T20 (installer
  provisioning, authenticated registration, dynamic signed Guest-list
  propagation, origin rollover) is CLOSED at lab level (V7b; §0.3/§6);
  the live Worker has TRUST_PUB pinned and serves verified discovery.
  Additional live deployments are operator-optional, and a live
  deployment is never proof of a valid trust anchor or valid discovery
  without recorded verification.
- Official-client fresh-run evidence and the authorized VPS-0/VPS-1/VPS-2
  real-world gates (operator-gated; see §0.4). **Update (V22,
  2026-12-15):** the official-CLI fresh-run lane is now evidenced — two
  consecutive unmodified-CLI EXIT=0 sessions against the registered
  endpoint on the reconciled v1.6.0-beta.2 fleet
  ([report/2026-12-15-v22-fleet-reconciliation-and-acceptance.md](report/2026-12-15-v22-fleet-reconciliation-and-acceptance.md));
  the official web-client (U-14) and Host-Tester (U-15) acceptance and
  the VPSxxx deployment gates remain open.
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
