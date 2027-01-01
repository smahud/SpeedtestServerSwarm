# SpeedtestServerSwarm

Native, cooperative speedtest server infrastructure in Go. One project fleet and one NetworkID cover VPS-0, VPS-1, VPS-2 and every future project VPS. Each project host is dedicated; the Master Controller has full root-level administration authority over every project VPS, including itself. 8080 is the only mandatory inbound Swarm port.

**V55b continuation (2026-12-29, executed):** the same-session
"continue until finished" mandate pushed the agent-executable frontier to
its evidence limit: **X7 — the dual-stack (A+AAAA) family-split variant,
owed since V39 and never runtime-tested — closed by runtime evidence**
([evidence](report/evidence/v55b-x7-dualstack/); 7/7 official-client runs,
persisted=false, both pinned clients): with an A record on one mock node
and an AAAA record on another, the official client pins ONE family for the
whole session (IPv6 every time, order-independent) and the other endpoint
receives **zero connections and zero payload** — no cross-family session
split exists; the multi-record corridor is now closed by evidence in
every recorded variant. New runtime facts: whole official sessions
complete over pure IPv6 (DL + UL + UDP loss channel) on both clients; a
published AAAA is a per-CLIENT placement lever, never distribution. Also
executed: the VPS-2 stale bootstrap locator fixed live and verified
(Q-V55-2); the updater's Part-14.1 defect classes fixed (rolledback
journal recovery, LKG digest validation on automatic rollback, honest
post-rollback probes, checked commits, pre-swap journaling, fail-fast
LKG save, dir-fsync durability) with regression tests U18–U21; the watch's
web channel upgraded to REAL verification (the engine commit is verified
inside the content-addressed app bundle — was "not visible"). Acceptance
unchanged: **G3 FAIL (honest), BETA_READY NO, VPSxxx LOCKED.** Execution
record:
[report/2026-12-29-v55b-continuation-executed.md](report/2026-12-29-v55b-continuation-executed.md).

**V55 (2026-12-29, executed):** the final-architecture-lock reconciliation
session (operator master prompt V55: 100+ heterogeneous node target,
single-port 8080, native multi-connection research mandate). Binding
[operator addendum](docs/context/OPERATOR_DECISION_ADDENDUM_2026-12-29_V55_FINAL_ARCHITECTURE_LOCK.md)
records V55-01..09: ~100 candidate nodes as a real deployment premise
(public TCP/UDP 8080 guaranteed; NAT-fronting allowed), 8080-only product
ports (5060 is never a silent fallback — the external Ookla hosting
requirement of 8080+5060 for registered hosts is verified against current
sources and documented as an operator decision), WireGuard-inspired
coordination tunnels permitted while measurement-payload transit stays
forbidden, **VPS-2 confirmed official F-Node (Server ID 16143, verified
read-only; VPS-1 = 75239)**, generic future F-Nodes, uneven distribution
accepted, G3 floors unchanged. Delivered: repository-wide reconciliation
(the V54 context-doc backfill completed byte-exactly), live read-only
fleet audit (daemon binds TCP+UDP `*:8080` only on VPS-0/VPS-2; the
session-supplied VPS-1 credential verified DEAD — operator must collect
the rotated secret; VPS-2 `.env` carries a superseded bootstrap locator
— queued), the code port-default changed to 8080-only (full build + test
suite green), the watch tool's 403-classification corrected
(UNREACHABLE ≠ verified-unchanged), a fresh all-quiet watch cycle
(OoklaServer stable channel byte-identical to the pin), the V54 DSR
egress evidence re-classified PARTIAL per the mandate's §6.2, and the
consolidated research register with the honest boundary restated
(per-session two-direction multi-node serving for pinned official
clients has no available mechanism today — platform-gated D5 watch
remains the legitimate detection path). Acceptance unchanged:
**G1/G2/G4/G5 PASS, G3 FAIL (honest), G6 NOT_VERIFIED → BETA_READY =
NO, VPSxxx LOCKED.** Execution record:
[report/2026-12-29-v55-final-architecture-lock-executed.md](report/2026-12-29-v55-final-architecture-lock-executed.md)
· register: [V55_RESEARCH_REGISTER.md](report/V55_RESEARCH_REGISTER.md)
· traceability: [REQUIREMENT_TRACEABILITY_V55.md](report/REQUIREMENT_TRACEABILITY_V55.md).

**V50 (2026-12-27, executed):** the closure session under the operator's
full-completion mandate — the V49-Q1/Q2/Q3 operator queues are EXECUTED.
**v1.6.0-beta.7 is LIVE fleet-wide** (the N1 CRITICAL remote-crash fix:
release 498829674, 13/13 byte-identical live URLs, signed deployment
VPS-1→VPS-2→VPS-0, all three nodes committed, registry healthy). **The
entire V49-Q2 security backlog is IMPLEMENTED and deployed as
v1.6.0-beta.8** (release 498923720; CI green on the exact SHA == tag):
signed status queries close the unauthenticated task-read hole (proven
LIVE: unsigned reads now 401), plain-HTTP TOFU fails closed, the
routelink op re-verifies controller-signed leases itself, gossip is
per-IP rate-limited (CI scale-lab green with the limiter live), and the
control-plane transaction chain is fsync-durable with root-owned update
state. **Fleet hygiene executed under the locked dedicated-host term**
(legacy beta.1 tree removed, measurement crons removed, nPerfServer
stopped on both workers — all reversible with documented backups; VPS-1
.env normalized to the canonical domain). Fresh watch: ALL reopening
conditions UNMET (both official artifact channels now AccessDenied from
the execution vantage — honest H-V49-08 extension). Strict gate:
G1/G2/G4/G5 PASS, G3 FAIL (honest — the distribution mechanism remains
absent), G6 NOT_VERIFIED (operator) → **BETA_READY = NO, VPSxxx LOCKED**
(the remaining path is the operator's G6 sign-off + G3 disposition).
Execution record:
[report/2026-12-27-v50-security-closure-executed.md](report/2026-12-27-v50-security-closure-executed.md)
· register: [REQUIREMENT_TRACEABILITY_V50.md](report/REQUIREMENT_TRACEABILITY_V50.md)
· evidence: [report/evidence/v50-security-closure/](report/evidence/v50-security-closure/).

**V42 (2026-12-25, executed):** server-side investigation session (mandate: native OoklaServer replacement + intelligent swarm distribution). Baseline `main` = `02ebb245` (V41 final) verified fresh — CI run #51644812745 green on that exact SHA, zero open PRs, zero commits after V41. Full local Go matrix + race clean on the baseline tree; the X-series harness reproduced in a FOURTH fresh environment (25/25 conformance, 7/7 scenario selftests, T1–T4 ALL PASS, `--official` refuses exit 2 without `--ratify-aud44`); the client-behavior register re-reviewed with NO new findings (B1–B14 stand). Delivered: native-server capability analysis, swarm distribution feasibility (A client-population available / B connection-distribution pending X1+P1 / C single-session payload stays TECHNICAL NO-GO UNDER CURRENT CONSTRAINTS — reported separately), swarm coordination & scheduling, target-achievement roadmap and the investigation verdict. **NEW fleet finding (read-only, three independent vantage points): the Master Controller VPS-0 (36.90.174.87) is UNREACHABLE on 3902/8080 since ~Dec 22 — both worker nodes' agents sit `pending` with the retry loop alive while BOTH nodes keep serving `/hello` = 200 with the manifest-matching v1.6.0-beta.2 binary (the first physical runtime proof of the designed degraded-mode); controller restoration is a new operator item.** The V41-disclosed pending backfills are closed (CURRENT_STATE V41+V42 checkpoints, START_HERE 3o, main register §V38–§V42, this README block). Sessions V38–V41 (client 1.3.0 delta + D-series methods, cross-platform/dial-path + harness delivery, X1 dial-path deep-dive + two-sided emission closure + achievability map, baseline-closure + G6 evidence-half + the operator decision queue) are recorded in their registers: [V38](report/REQUIREMENT_TRACEABILITY_V38.md) · [V39](report/REQUIREMENT_TRACEABILITY_V39.md) · [V40](report/REQUIREMENT_TRACEABILITY_V40.md) · [V41](report/REQUIREMENT_TRACEABILITY_V41.md) · [V42](report/REQUIREMENT_TRACEABILITY_V42.md). Zero official-client launches (AUD-36/44), zero host/DNS/Cloudflare/fleet mutation, no evaluator/threshold/locked-doc/RC change. Acceptance unchanged: **BETA_READY = NO, VPSxxx LOCKED** (P1 AUD-44 ratification remains the keystone operator decision; see the [decision queue](docs/operations/operator-decision-queue-2026-12-25.md)).

**V37 (2026-12-22, executed):** baseline verification + evaluator-hardening
session. The V36 integration is re-verified complete (`605dc23` is an
ancestor of main via merge commit `b87f33b` — a true two-parent merge, no
squash, patch content byte-identical), and the CI record on the
integration SHA is now complete and honest, including push run
`50878411235` at `b87f33b` whose scale-lab job FAILED once (CPU/byte
overhead 7.38% > 5% on a shared runner carrying two concurrent
workflows) while the same tree is green on six other runs that day — the
documented runner-variance class; no threshold was touched. The
G3/ALL_VPS gate is TIGHTENED per the V37 mandate: every required fleet
role must now qualify as a direct host in BOTH directions (a 012 row
with DL on 0+1 and UL on 1+2 is rejected — "two of three" no longer
passes), and row 02 requires the coordinator (VPS-1) to be DECLARED with
ZERO measurement payload (fail-closed; sub-threshold bytes are rejected
too) — five new negative tests, all green. A new CI regression replays
the archived 151-sample E3 reference record through the production
FramedReader at 15 chunk sizes (1 byte per chunk up to the whole record
at once) with zero losses and zero duplications; the AUD38 differential
campaign was re-run on the integrated candidate against the pinned
reference (10/10 scenarios match; the registered deviations U-16 and
V35-obs-01 unchanged). Official CLI provenance re-verified from the
official channel (1.2.0.84 `31f1124c…` and 1.3.0.102 `84645c4e…` match
the pins; 1.3.0.102 remains the newest published CLI — no material
evidence change since V34, so the closed negative experiments were not
re-run). Fleet re-verified read-only 2026-12-22 08:25 WIB: 3/3 healthy
on `v1.6.0-beta.2` (digest == manifest on every host), relay-cleanliness
survived the VPS-1 reboot, controller certificate valid to 2027-03-11.
No official client launched (AUD-36/44 still binding), no RC cut,
acceptance unchanged: **BETA_READY = NO, VPSxxx LOCKED, gates
NOT_VERIFIED** (Objective B stays TECHNICAL NO-GO UNDER CURRENT
CONSTRAINTS). Execution record:
[report/V37-all-vps-production-beta.md](report/V37-all-vps-production-beta.md)
· evidence: [report/evidence/v37/](report/evidence/v37/).

**V37 continuation (2026-12-22, executed):** post-report closure pass. All three register-reopening surfaces re-probed passively and UNCHANGED: 1.3.0.102 remains the newest official CLI (1.2.1–1.5.0 unpublished; both pinned digests verified), the live config still has `saveTestResultUrl` present and `connectionStrategies` absent, and the official OoklaServer stable channel still ships the pinned 2.11.5.2 binary byte-identical — so the closed negative experiments stay closed and the TECHNICAL NO-GO verdict for the tested combination stands. Read-only fleet re-verification: 3/3 healthy on `v1.6.0-beta.2` (uniform digest, relay-clean on every host). Register corrections recorded: U-03 was already RESOLVED by V24 (re-verified green this session) and U-14 was closed at code level by V24 — the stale blocker cells are corrected (G2 still FAIL on the true remaining list). V35-obs-01 is now ANALYZED with fresh primary evidence (the reference never reads the socket during an UPLOAD_STATS stream, so mid-stream bytes stay unread and close() aborts with RST per RFC 1122, while the Go daemon reads-and-discards and closes FIN — official clients never send mid-stream input, so the official path is unaffected; ratification remains the operator's). Full local matrix 14/14 green. Acceptance unchanged: **BETA_READY = NO, VPSxxx LOCKED**. Evidence: [continuation](report/evidence/v37/continuation-2026-12-22.md) · [raw evidence](report/evidence/v37/cont/) · [V35-obs-01 analysis](report/evidence/v37/v35-obs-01-analysis-2026-12-22.md).

**V36 (2026-12-21, executed):** fleet re-verification and the execution of
operator action #1. The V35 session's environment blocker (fleet endpoints
unreachable) is resolved: all three uaeg MCP endpoints are reachable and
authenticated from the authorized execution environment, the read-only
inventory is refreshed (3/3 nodes healthy on `v1.6.0-beta.2`, binary digest ==
release manifest on every host, membership revision 399, fresh heartbeats,
signed discovery serving, native planes externally reachable), and the
**residual V8 relay configuration on VPS-1 is REMOVED and VERIFIED**: the
`STS_DISTRIBUTOR_BACKENDS` key in `/opt/speedtestserver-node/.env` (present
with the "V8 ingress-relay / distribution: enabled" journal banner at every
start — the V34 critical finding) was deleted with a byte-exact backup
(`cp -a`), the node service restarted, and the journal is now clean of every
relay/distribution line while membership re-enrolls normally (epoch 35) —
the zero-relay contract violation on the official endpoint 75239 is CLOSED
on the fleet, and the VPS-1 upgrade prerequisite is satisfied. No official
client was launched (AUD-36/44 still binding), no RC was cut, and the
acceptance status is unchanged: **BETA_READY = NO, VPSxxx LOCKED, gate G1–G6
NOT_VERIFIED** (Objective B stays TECHNICAL NO-GO UNDER CURRENT
CONSTRAINTS). Execution record:
[report/V36-fleet-reconciliation-and-relay-removal.md](report/V36-fleet-reconciliation-and-relay-removal.md)
· evidence: [report/evidence/v36/](report/evidence/v36/).
**Reconciliation note (2026-12-21):** the V8 ingress-relay implementation was
REMOVED from the product by the V25 zero-relay mandate (F01) — the
`STS_DISTRIBUTOR*` keys are CONFIG_INVALID (exit 78) on any build after
beta.2 — and the last fleet residual (VPS-1) was removed on 2026-12-21. The
V8 PASS_REAL proof (2026-12-07) below remains historical evidence; every
"V8 ingress-relay is live/INTERMEDIATE data plane" statement predating V25
reads as history, not current product state.

**V23 (2026-12-15, executed):** P0 correctness closure + the official-client
reverse-engineering dossier + the canonical zero-relay physical-fabric
architecture. Two real defects found at HEAD are closed: the IPv6-unsafe
listener construction (`mux.go` now uses `net.JoinHostPort` on both TCP and
UDP sets) and the synchronous controller lookup inside the UPLOAD_STATS/
PLOSS hot paths (loss/upload peer aggregation is now a non-blocking,
single-flight, bounded async refresh — a controller outage can no longer
stall a session). The other V23-named areas (strict config, ToS
`tos-2026-12-10`, sealed root authority, the 4:1 route-weight clamp) were
re-verified as already closed. A fresh unmodified-CLI session (1.2.0.84,
EXIT=0) against registered server 75239 captured the client model from a
new external vantage — 42 TCP flows, peak 34 concurrent, one pinned
endpoint — consolidating the
[dossier](docs/research/official-client-zero-relay-reverse-engineering.md)
and the
[fabric architecture](docs/architecture/zero-relay-physical-fabric.md)
with its operator decision package (BYOIP+BGP or a provider pass-through
L4) — **[SUPERSEDED 2026-12-18, V30 §2 network entropy: the provider-fabric
path is OUT OF SCOPE as a production solution; see
[OPERATOR_DECISION_ADDENDUM_2026-12-18_NETWORK_ENTROPY.md](docs/context/OPERATOR_DECISION_ADDENDUM_2026-12-18_NETWORK_ENTROPY.md)]**.
The §0.7 zero-relay physical target remains honestly NO-GO — blocked
on the operator fabric decision; V8 stays the labeled INTERMEDIATE.
Evidence: [report/2026-12-15-v23-execution.md](report/2026-12-15-v23-execution.md) ·
[baseline matrix](report/2026-12-15-v23-baseline-matrix.md).

**V22 (2026-12-15, executed):** the fleet reconciliation to
`v1.6.0-beta.2` is EXECUTED and verified on all three live nodes
(byte-identical published binaries, controller registry all-healthy at
revision 386, locator_rev 5 acked, no error-priority journal entries),
and the official-client acceptance for the V21 build ran live: two
consecutive unmodified-CLI sessions against registered server 75239,
both EXIT=0 (≈410/403 Mbps DL, 82/124 Mbps UL, loss 4.19%/0.37%), with
client↔server session-UUID coherence and the §0.6 INTERMEDIATE
distribution serving both sessions across VPS-1 (ingress+local) and
VPS-0 (backend). U-13 CLOSED PASS_REAL. Evidence:
[report/2026-12-15-v22-fleet-reconciliation-and-acceptance.md](report/2026-12-15-v22-fleet-reconciliation-and-acceptance.md).
U-14/U-15 (web client, Host Tester), the fabric decision and the VPSxxx
beta deployment remain honestly open. **[Update 2026-12-18: the fabric
decision is closed by V30 §2 — out of scope; the open technical question
is client-usable endpoint referral
([research](docs/research/official-client-endpoint-referral-feasibility.md)),
and the V31 execution closed the installer AUD-10/11/12 defects
([report](report/2026-12-18-v31-installer-regressions-and-fleet-audit-executed.md)).]**

**V21 (2026-12-15, executed):** the V20 P0 differential campaign ran —
the pinned reference binary (2.11.5.2, `f19e5ed2…`, verified on the
operator's VPS-2) and the live 2.11.7 daemon were probed with identical
harnesses (96-battery + 59 refinement probes). 21 real divergences were
found and remediated: INITPLOSS session gating, cert-gated Host
validation, 307 Keep-Alive, WS reply framing + `
`-glue rules,
single-frame WS DOWNLOAD, official UPLOAD_STATS semantics (absolute `b`,
TCP no-lines), per-header-value 8192 enforcement (the `maxHeadersSize`
key is inert upstream), cert-gated HSTS/CSP with dynamic max-age,
structural JWT gate, HEAD-404 keep-alive, HTTP/1.0 status echo,
chunked-upload hold, no-ALPN parity, and the official-parity X509v1/
SHA-1 `CN=localhost` fallback certificate. Post-fix verdict: MATCH 85/96
with zero unexplained differences. Evidence:
[report/2026-12-15-v21-differential.md](report/2026-12-15-v21-differential.md).
U-02/U-04/U-06/U-12 closed in the matrix. Official-client acceptance for
the V21 build (CLI lane, U-13) and the fleet reconciliation are DONE —
see V22 above and
[report/2026-12-15-v22-fleet-reconciliation-and-acceptance.md](report/2026-12-15-v22-fleet-reconciliation-and-acceptance.md).

**V20 (2026-12-14, executed):** the binary-replacement lane landed —
the full production-verified web-client surface (CORS reflection, CSP
effective domains, `/hello`, `/getip`, `/ping`, `/capabilities`,
`/download?size=`, `/upload-stats`, the `UPLOAD_STATS` JSON stream, raw WS
upload frames), independent TCP/UDP listener lists, fail-closed properties
duplicates, installer ATOMIC `.env` rendering, TLS SAN-coverage and
service-user readability gates, and tag-consistent launcher pins. The
authoritative inventory is
[docs/architecture/OOKLASERVER_BINARY_COMPATIBILITY.md](docs/architecture/OOKLASERVER_BINARY_COMPATIBILITY.md)
(verified coverage 81.8% of applicable rows; official-client acceptance for
the V20 SHA still NOT_RUN). Execution record:
[report/2026-12-14-v20-execution.md](report/2026-12-14-v20-execution.md).
No new release was cut (operator ceremony).

**V18 (2026-12-13, executed):** release `v1.6.0-beta.1` is PUBLISHED and
running on ALL THREE live nodes (VPS-0/VPS-1/VPS-2, all healthy and
reachable, identities preserved; VPS-2 reconciled onto the official P0
layout). The installer now ships the generic legacy OoklaServer migration,
one-invocation input collection, rotation-safe upgrades, and the
reachability-probe fixes. The zero-relay fabric remains live-proven BLOCKED
on the current NAT-fronted infrastructure — the operator decision package
is in [report/2026-12-13-v18-production-fabric.md](report/2026-12-13-v18-production-fabric.md);
the V8 ingress-relay stays the honest INTERMEDIATE production data plane.
Full execution record: [report/2026-12-13-v18-execution.md](report/2026-12-13-v18-execution.md).

**V17 (2026-12-13):** the current execution mandate is the MULTI-NETWORK
ZERO-RELAY FABRIC + THREE-NODE PHYSICAL DEVELOPMENT + VPSxxx MANUAL
PRODUCTION BETA (operator decisions recorded in
[docs/context/OPERATOR_DECISION_ADDENDUM_2026-12-13.md](docs/context/OPERATOR_DECISION_ADDENDUM_2026-12-13.md)):
VPS-0/VPS-1/VPS-2 are the physical development cluster (VPS-2 newly
authorized as the third development F-Node), the Production Beta is a
FUTURE operator-selected host (`VPSxxx`) deployed manually by the operator,
and the fabric must support heterogeneous ISP/provider/ASN membership with
capacity-aware, zero-relay payload distribution. **[SUPERSEDED 2026-12-18,
V30 §2: the multi-worker public-endpoint objective no longer requires a
provider fabric decision — that path is out of scope; the objective now
rests on node-controlled endpoint delegation whose feasibility is not yet
proven ([network-entropy architecture](docs/architecture/network-entropy-and-node-controlled-routing.md)).]**
The final multi-worker public-endpoint objective previously required a
provider fabric decision (BYOIP+BGP or provider anycast) — see
[docs/architecture/distributed-data-plane-research.md](docs/architecture/distributed-data-plane-research.md).

**Read first:** [CONTRACT.md](CONTRACT.md) is the binding product contract.
Every contributor/agent MUST read CONTRACT §0, this README,
[docs/architecture/roles-and-authority.md](docs/architecture/roles-and-authority.md),
[docs/architecture/controller-discovery.md](docs/architecture/controller-discovery.md),
and [docs/context/START_HERE.md](docs/context/START_HERE.md) before changing
code. These documents define the canonical terms and authority boundaries;
historical prompts never override them.

HISTORICAL NOTE (V7b era, 2026-12-07; the live release is `v1.6.0-beta.1`): Source/release was **v1.4.0-beta.3** (published 6 Dec 2026 from the exact
green main commit `1c2020e`, CI run 47663317254). **VPS-2 is NOT deployed
— operator-only next step.** NOTE (V10, 2026-12-07): beta.3 predates the
V8 distribution engine, the V9 lab and the V10 trust bootstrap; the VPS-2
deployment release is a NEW signed release cut from a green main SHA with
signer keypair #5 (operator-gated; see CONTRACT §9). beta.3 remains the
verified BETA_READY artifact of record for the V7b gates. The V7b session implemented and lab-verified
F30/T19 and F31/T20
([docs/context/MASTER_PROMPT_V7B_PRODUCTION_BETA_CLOSURE.md](docs/context/MASTER_PROMPT_V7B_PRODUCTION_BETA_CLOSURE.md)),
and the 6 Dec continuation session
([report/2026-12-06-v7b-continuation-controller-live.md](report/2026-12-06-v7b-continuation-controller-live.md))
closed the remaining BETA_READY gates: signed beta.3 PUBLISHED; VPS-0
controller LIVE and verified (discovery 200 signed); VPS-1 read-only
qualification re-verified (official CLI campaign 9/9, EXIT=0,
non-publishing); Guest Worker TRUST_PUB pinned and verified; VPS-2
handoff kit LIVE. BETA_READY is established; the operator alone deploys
VPS-2 with a new P0-compliant signed installer, explicit same-invocation ToS acceptance and automatic membership, then the required real-host soak.
**V8 (2026-12-07):** single-session multi-node distribution (CONTRACT
§0.6) is implemented, deployed live on the VPS-0 ingress and
official-client-proven (PASS_REAL) as an INTERMEDIATE ingress-relay
implementation **[historical: the relay was removed from the product by
V25 (F01) and from the fleet by V36]**; the FINAL V9 target (CONTRACT §0.7: actual DL/UL payload
on multiple physical nodes with no single-node payload-transit
bottleneck) is OPEN — see
[docs/architecture/single-session-distribution.md](docs/architecture/single-session-distribution.md),
[docs/architecture/distributed-data-plane-research.md](docs/architecture/distributed-data-plane-research.md)
and the V9 audit/execution reports in `report/`.

**What it is:** an OoklaServer-compatible native speedtest server plus a cooperative swarm control plane: durable Ed25519 node identities, explicit install-time ToS acceptance, automatic membership, a signed Controller plane (members, policy, manifest, discovery), heartbeats, self-healing P2P membership exchange and a Controller-authorized full root-level administration channel for every project VPS — while every node remains a complete native speedtest endpoint.

**What it is not:** not a fork of `smahud/SpeedtestServer` (read-only
reference). It never relays measurement payload through the controller,
peers, or the Cloudflare guest as an authority; measurement results are
never manipulated. Single-session multi-node distribution WITHIN one
pinned endpoint was implemented per the V8 owner decision (CONTRACT
§0.6), deployed live on the VPS-0 ingress and live-proven (PASS_REAL,
recorded 2026-12-07) as an INTERMEDIATE ingress-relay implementation —
**[SUPERSEDED 2026-12-16, V25 zero-relay mandate F01: the ingress-relay
was REMOVED from the product (keys are CONFIG_INVALID on post-beta.2
builds) and the last fleet residual (VPS-1) was removed 2026-12-21 (V36);
the 2026-12-07 PASS_REAL record remains historical evidence only]** —
the FINAL V9 target (CONTRACT §0.7: no single-node payload-transit
bottleneck) remains open; see `docs/architecture/single-session-distribution.md`,
`docs/architecture/distributed-data-plane-research.md` and
`docs/architecture/feasibility.md`.

## Binding product target (CONTRACT §0)

- **Official Ookla clients only:** authentic unmodified Speedtest CLI
  is the mandatory end-to-end measurement standard; preserve official
  web, mobile and desktop compatibility. No custom/modified client,
  substitute measurement protocol, synthetic results or manipulation.
  Internal probes/tests are diagnostics, never official-client acceptance.
- **One cooperative swarm:** centralized administrative authority,
  decentralized verified discovery, independent native measurement.
  Every authorized member automatically learns, persists and exchanges
  topology, peer and controller locators, roles/capabilities, freshness
  and membership/revocation information; transitive P2P recovery after
  outages, IP changes, long offline periods and restart whenever a
  trusted reachable path exists. No manual full-registry injection.
- **Together serving real clients:** eligible nodes serve authentic
  independent official-client sessions as one cooperating infrastructure;
  verify selection/distribution against real client behavior. No relay
  through controller/peer/Guest as authority, no unsupported cross-endpoint
  or DNS round-robin single-session schemes, no inflated results. The V8
  single-session multi-node distribution (CONTRACT §0.6) works within the
  one pinned endpoint and is live-proven (PASS_REAL, recorded 2026-12-07)
  as an INTERMEDIATE ingress-relay implementation; the V9
  no-transit-bottleneck target (CONTRACT §0.7) is the open acceptance
  gate. If official protocol prevents a desired property, record the
  limitation and seek operator decision, not a custom-client workaround.
- **Guest Discovery:** zero or more optional Cloudflare Workers run outside
  the VPS fleet and provide shared, discovery-only caches for controller-
  signed public records. Any authorized node's operator may provision or
  associate a Worker using that operator's own scoped Cloudflare access;
  the Worker is shared by all nodes, not a node role or second controller.
  Installer provisioning, authenticated registration, dynamic locator-list
  propagation and origin rollover are CLOSED at lab level (V7b,
  2026-12-06) and the live Worker has TRUST_PUB pinned and serves verified
  discovery; further live deployments are operator-optional. No-CF
  operation remains fully functional. See the
  [canonical roles and authority model](docs/architecture/roles-and-authority.md).
- **VPS-0** persistent controller (seed speedtest.yapsidarussalam.or.id)
  — H-Node classification (helper; not an Ookla-registered host);
  **VPS-1** existing reference, reported registered Ookla ID 75239 (F-Node;
  host temporarily DOWN since 2026-12-29 — V56 incident, provider-console
  recovery pending);
  **VPS-2** official registered F-Node, Server ID 16143 (verified
  platform-sourced; the historical "STC Functional" milestone wording below
  is the 2026-12-01 snapshot, superseded by the operator's decisions
  V55-06 + 2026-12-30) — deployed, enrolled, and the temporary replacement
  official target while VPS-1 is out.
  Read the [cross-repo milestone](docs/context/OPERATOR_MILESTONE_2026-12-01.md).
  F/STC/H/E classes are distinct from controller/node/Guest authority.
  UAEG is protected existing infrastructure, not a new-node dependency.
- **Keep it simple:** Go, one binary, systemd, existing state, two role
  entrypoints/common core, one signed updater, bounded gossip, one
  controller authority. Enterprise quality through evidence, not
  extra frameworks. Hybrid payload migration stays frozen.
- **Release gates:** BETA_READY = all mandatory pre-deployment gates
  closed and verified signed installer available. BETA_DEPLOYED =
  operator installs VPS-2 with the new script and the network
  automatically learns/shares and cooperatively serves real official
  clients. PRODUCTION_FINAL = same functional beta passes manual and
  required real-world acceptance; defects require fix/retest. Official
  hosting acceptance is separate. Neither green CI nor publication
  alone is production beta. See CONTRACT §0.4.

## Controller identity and discovery

The Master Controller runs on VPS-0. Its **Master Discovery API** is the
`/swarm/v1/discovery` endpoint served by that controller; it is not a
separate VPS or Cloudflare service. The initial bootstrap locator is
`speedtest.yapsidarussalam.or.id:8080`. This address is mutable and is
not the cryptographic trust anchor. The persistent controller signer and
NetworkID remain stable across ordinary domain/IP/TLS changes.

The target controller dashboard/API provides **Change / Force Re-announce
Controller Locator**. It must validate the new primary/fallback endpoint,
advance a durable signed `locator_revision` independently of membership
revision, publish to reachable nodes and approved Guest Workers, and rely
on bounded P2P gossip for transitive propagation. Every node must apply
and persist the locator through every ingress path and acknowledge the
revision. Offline members update when a trusted path returns; no system can
reach a node when all trusted paths are down.

A **Guest Discovery Worker** is a separate Cloudflare Worker, not a VPS
node, controller replica or daemon role. It serves a bounded, last-known-
good controller-signed discovery record and has no policy, signing,
enrollment, administrative or measurement authority. Any authorized
node's operator may provision/associate a Worker with permission; the
resulting approved URL is shared by the whole Swarm.

**Current state (V7b, 2026-12-06):** F30/T19 and F31/T20 are CLOSED at
lab level — the durable independent `locator_revision`, the operator
announce/status routes (`POST /swarm/v1/admin/discovery/announce` +
`GET .../status`), all-ingress Agent locator adoption, signed Guest-list
propagation, Worker origin rollover and optional installer provisioning
are implemented and lab-tested; the VPS-0 controller runs them LIVE
(locator_rev observed 2, Guest TRUST_PUB pinned and verified). Remaining
operator-optional items: any additional live Worker deployments; see
[controller discovery](docs/architecture/controller-discovery.md) and
[canonical roles](docs/architecture/roles-and-authority.md).

## Roles

| Production role | What runs | Selection |
|---|---|---|
| controller+node | Master Controller + native Ookla measurement service + Swarm Agent + privileged executor; one member record | Mandatory on VPS-0 |
| node | Native Ookla-compatible service + Swarm Agent + privileged executor | VPS-1, VPS-2 and every later member host |

A production Controller-only installation is forbidden. `NodeActive=1` is mandatory for VPS-0; absent/0 is legacy and must fail production validation. Controller-only processes may exist only in isolated test harnesses.

**Guest Discovery Worker is NOT a runtime role.** It runs on Cloudflare, outside the VPS fleet, and may be shared by all Swarm Nodes. It is discovery-only and has no host-administration authority.

## Install (P0 release v1.6.0-beta.8 — LIVE since 2026-12-27)

The signed P0 release **`v1.6.0-beta.8`** (published 2026-12-27 from green
`39116b7` == tag, CI green on the exact SHA; kit built and signed on the
operator's VPS-0 with signer keypair #6 — the rotation and its full custody
history are recorded in CONTRACT §9) is the current release channel. It
carries the full V21 differential-campaign parity fixes, the V49 hardening
cycle (incl. the N1 remote-crash fix), and the V50 security-backlog closure
(signed status queries, plain-HTTP TOFU refusal, routelink lease
verification, gossip rate limiting, fsync-durable control-plane state —
[report/2026-12-27-v50-security-closure-executed.md](report/2026-12-27-v50-security-closure-executed.md)).
Older releases remain verifiable by nodes pinned to the same anchor but
upgrades travel through this release's installer (rotation-safe by design).
The fleet is DEPLOYED and verified on all three live nodes
(VPS-0/VPS-1/VPS-2, 2026-12-27 — registry 3/3 healthy, digest == kit);
the next new host (VPSxxx) is deployed manually by the operator per
[docs/operations/vpsxxx-runbook.md](docs/operations/vpsxxx-runbook.md)
(LOCKED while BETA_READY = NO).

The required install experience is one invocation:
1. Run the verified role entrypoint from the new signed P0 release.
2. For VPS-0/VPS-1, the operator-approved `tos-2026-12-10` acceptance is persisted against their existing identities without another prompt. For VPS-2 and future installs, the installer displays the complete ToS and dedicated-host/no-mixed-workload declaration before making changes.
3. VPS-2/future owners explicitly accept in that same invocation. If declined/cancelled, no project installation is left behind.
4. The installer validates the dedicated host, gathers minimum metadata, generates configuration, verifies release and Controller trust, installs the native service/Agent/root executor and automatically enrolls the host.
5. Success is reported only after signed membership, native health and secure administration-channel verification. Failure rolls back; no standalone or pending-unenrolled success state is permitted.

There is no optional enrollment, no config-first second run, no separate `--admin-authorized` flag and no per-command owner prompt. VPS-0 and VPS-1 are the only existing project hosts and are already deemed to have accepted `tos-2026-12-10` by the operator's 2026-12-10 decision; the implementation must persist that acceptance for their existing identities without another prompt. VPS-2 and all future installs explicitly accept in the same installer invocation.

Use only the exact URL/tag published in a verified P0 signed release (currently `v1.6.0-beta.2`). Do not copy historical beta.3 URLs as current deployment commands. The four live-rollout defects found during the 2026-12-12 migration are fixed at `9ad3d1b` and ship in the NEXT release; the deployed hosts' configs were corrected in place (see the V14 report §3–§4).

## Controller membership role

VPS-0 is always Controller+Node and is counted once. The old optional `NodeActive` controller-only behavior is a legacy implementation detail to remove from production. Every valid installation of this project automatically joins the same NetworkID.

## Configuration reference

### V8 single-session distribution (opt-in ingress)

One unmodified official client session can be served by multiple
physical nodes (CONTRACT §0.6): the ingress distributes DOWNLOAD/UPLOAD
connections across healthy weighted backends while control, loss and
UDP stay local. Absent keys = the classic single-node path (the default
everywhere). Requires the native plane (`STS_ROLE=node` or controller
with `NodeActive=1`); anything else is CONFIG_INVALID (exit 78). Live
official-client proof: RECORDED (2026-12-07, PASS_REAL — evidence in
`report/2026-12-07-v9-execution.md`; V8 is an INTERMEDIATE
ingress-relay implementation per CONTRACT §0.7; runbook in
[docs/architecture/single-session-distribution.md](docs/architecture/single-session-distribution.md)).

| Key | Role | Meaning |
|---|---|---|
| `STS_DISTRIBUTOR_BACKENDS` / `STS_DISTRIBUTOR_FROM_SWARM` / `STS_DISTRIBUTOR_LOCAL_WEIGHT` / `STS_DISTRIBUTOR_PROBE_BYTES` | — | REMOVED (V25, zero-relay mandate F01): the V8 ingress-relay no longer exists in the product; setting any of these keys is CONFIG_INVALID (exit 78) at startup. |

Nodes still report REAL measured DL/UL throughput in their signed
heartbeats (`capacity_dl`/`capacity_ul`), which the controller persists
into member records — the capacity measurement (ThroughputTotals) was
PRESERVED through the V25 relay removal, as mandated. The V8 ingress-relay
topology property (relayed backend traffic transiting the ingress, session
throughput bounded by the ingress port capacity) no longer applies: no
relay path exists in the current codebase.

Active templates: `templates/env.controller`, `templates/env.node`,
`templates/OoklaServer.properties`. `.env.example` carries the legacy-key
mapping table (STS_DISCOVERY→STS_MASTER_API, etc.) and both roles'
reference sections. Never commit `.env`; parse as data; mode 600.

**V19 (2026-12-13): the installer RENDERS the role template** (same
invocation that collects the required values) instead of printf-generating
a parallel `.env` — the templates are the actual configuration source; the
rendered file is structurally verified against the template. Existing
`.env`/properties are preserved byte-for-byte on upgrades; the legacy-key
repair (`STS_MANIFEST_URL`/`STS_EXECUTOR_SOCKET`) is atomic, per-key backed
up and validated. The root-level `OoklaServer.properties` is the
byte-stable OFFICIAL REFERENCE BASELINE (never a deployment profile — its
TLS placeholders and `/root/speedtest` logging path are reference values);
the deployment template stays 8080-only with documented deviations,
guarded by `tests/config/parity.sh` in CI. The installer validates TLS
pairs (placeholder rejection, certificate↔key match, expiry) and refuses
`https://` advertise endpoints without a verified pair.
Full reference — required/optional values, defaults, permissions, the
per-property support matrix, TLS provisioning and reload semantics:
[docs/operations/configuration-reference.md](docs/operations/configuration-reference.md).
Port policy (5060+8080 on REGISTERED speedtest.net hosts vs 8080-only
Swarm nodes): see
[report/2026-12-13-v19-port-policy-decision.md](report/2026-12-13-v19-port-policy-decision.md).

### V15 zero-relay route-lease data plane (control plane; DISABLED by default)

The V15 mandate (2026-12-12,
[docs/context/MASTER_PROMPT_V15_ZERO_RELAY_DATA_PLANE.md](docs/context/MASTER_PROMPT_V15_ZERO_RELAY_DATA_PLANE.md))
targets CONTRACT §0.7: the final NO-RELAY data plane — one unmodified
official-client session, multiple workers each serving their OWN connections
directly through a per-flow ECMP routing fabric, zero Swarm payload transit.
Status: **IMPLEMENTED, control-plane machinery PASS_LAB; physical pilot
operator-gated** — evidence and the architecture in
[report/2026-12-12-v15-zero-relay-data-plane.md](report/2026-12-12-v15-zero-relay-data-plane.md).
The V8 ingress above remains the LIVE **INTERMEDIATE** baseline (rollback
path); it is never evidence for the final objective.
**[SUPERSEDED 2026-12-16, V25: the V8 ingress-relay no longer exists in
the product — the INTERMEDIATE rollback path is gone from current code;
see the V36 reconciliation note above.]**

**V17 update (2026-12-13):** the V16 forensic audit's P0/P1 corrections are
implemented (see [report/2026-12-13-v17-evidence-integrity-corrections.md](report/2026-12-13-v17-evidence-integrity-corrections.md)):
node capacity weights now use the WEAKER direction min(DL,UL); every
measurement/loss event carries session UUID + source port
(`tcp_initploss`/`tcp_ploss`/`udp_recv`/`udp_loss_invalid` added); the LAB
fabric agent verifies at announce time that the worker actually serves the
VIP (policy-routed per-worker probe), sweeps expired announcements and
self-heals route divergence; the acceptance harness reads the official
`packetLoss` field (missing = FAIL), proves per-UUID loss coherence,
captures east-west packets (tcpdump, byte-based) for the no-relay proof,
drives A0/D1/G1 route changes only through the fabric's own pin/unpin
control, and pins the LAB session to the operator's registered server
75239. V17b: capacity weights are fleet-clamped to a 4:1 ratio
(`STS route` anti-monopoly — measured-throughput weights are
self-fulfilling without the clamp), and the lab proves the kernel's L4
per-flow hashing LIVE (S1b) before the acceptance sessions depend on it.

The Swarm side is CONTROL PLANE ONLY: the controller issues controller-SIGNED,
NetworkID+NodeID-bound, expiring route leases (capacity-weighted, refreshed
at TTL/2, durable across restarts); a worker applies the shared VIP `/32`
locally ONLY while holding a verified lease (root-executor `routelink` op;
fail-closed on expiry/corruption/unverifiable; restart re-verifies,
re-applies and re-announces) and announces ONLY lease metadata to the
provider-side routing fabric, which health-probes workers and programs
per-flow ECMP. No node ever forwards another node's payload.

| Key | Role | Meaning |
|---|---|---|
| `STS_ROUTE_ENABLED` | controller | `1` enables the automatic route-lease scheduler (fail-closed default: OFF) |
| `STS_ROUTE_VIP` | controller | the authorized shared serving VIP the scheduler leases to eligible workers |
| `STS_ROUTE_IFACE` | controller | interface workers apply the VIP on (default `lo`) |
| `STS_ROUTE_TTL_SEC` | controller | lease lifetime seconds (refresh at half-life; expiry fail-closed) |
| `STS_ROUTE_ANNOUNCER` | node | OPTIONAL fabric-side announcement endpoint (metadata-only POST; production = the operator's routing-fabric integration) |
| `STS_ROUTE_DIRECT` | node | LAB ONLY direct netlink applier (production uses the root-owned executor `routelink` op) |
| `STS_DATAPLANE_MODE` | both | honest label `zero-relay` vs `intermediate` (§29.2 of the V15 mandate: the V8 path stays labeled INTERMEDIATE) |

### C-3′ research machinery (V64/V65 — default OFF, research-only)

The C-3′ target-bound steering machinery (target identity keeper + worker
steering leases) is RESEARCH TOOLING, not a production data plane: the
ingress side remains a transit for steered packets, which the zero-relay
final form does not accept. It is default OFF fleet-wide and every key is
fail-closed. V65 tightened the operator surface:

| Key | Role | Meaning |
|---|---|---|
| `STS_C3_ENABLED` | controller | `1` enables the C-3′ scheduler + target-identity keeper (default OFF) |
| `STS_C3_TARGET_HOSTNAME` | controller | the OFFICIAL registered FQDN of the target F-Node (REQUIRED when enabled; an IP literal is refused — DNS-bound identity is the whole point) |
| `STS_C3_SERVER_ID` | controller | the official Ookla Server ID (REQUIRED when enabled — V65: an official target without its Server ID is unaudited, fail closed) |
| `STS_C3_TRANSPORT` | controller | `fou-ipip` \| `vxlan` \| `direct` — NO DEFAULT (V65 removed the V64 silent fou-ipip default; tunnel transports are research-only non-production paths and require an explicit operator choice) |
| `STS_C3_IFACE` | controller | the worker-side steering interface (REQUIRED when enabled — no silent default) |
| `STS_C3_WORKERS` | controller | OPTIONAL operator restriction: explicit worker NodeID allow-list. Empty (the default) = dynamic eligibility from the controller-SIGNED registry (healthy + reachable + worker-capable + not the target) — V65: no manual per-node lists required |
| `STS_C3_LOCAL_PORT` / `STS_C3_TTL_SEC` / `STS_C3_LOCAL_IP` / `STS_C3_BACKEND` / `STS_C3_TARGET_NODE_ID` | controller/node | as in V64 (measurement port 8080, lease TTL, DNAT destination pin, iptables/nft backend, explicit target NodeID binding) |


| Key | Role | Meaning |
|---|---|---|
| `STS_ROLE` | both | node / controller |
| `STS_MASTER_API` | node | controller discovery seed |
| `STS_ADVERTISE_ENDPOINT` | both | advertised endpoint (moves under node key via signed heartbeat) |
| `STS_TRUST_PUB` | node | controller signer pubkey (64 hex) — pins trust, enables P2P gossip and signed locator updates |
| `STS_CONTROL_TOKEN` | controller | operator admin bearer (members/inventory routes) |
| `STS_HEARTBEAT_INTERVAL` / `STS_GOSSIP_INTERVAL` / `STS_ENROLL_INTERVAL` | node | seconds |
| `STS_BIND_HOST` | both | bind one address (multi-homed hosts; lab aliases) |
| `NodeName`/`NodeAddress`/`NodeCity`/`NodeProvince`/`NodeCountry` | node | inventory (T16); exact address is protected |
| `NodeActive` | controller only | mandatory `1` on VPS-0 production install; absent/0 is invalid (test-only controller fixtures are separate) |
| `STS_MANIFEST_URL` | both | signed per-arch update manifest configured by the installer/Controller; managed updates are mandatory, health-checked and rollback-capable — no opt-in idle production updater |
| `STS_ALLOW_ROLLBACK` | both (recovery) | `1` = explicit operator-approved recovery downgrade (anti-rollback is otherwise monotonic) |
| `STS_GUEST_URLS` | controller (bootstrap seed) | Initial comma-separated Guest URLs; the durable approved list lives in locator.json and is managed by the authenticated registration route `POST /swarm/v1/admin/guests` (persist + force re-announce) |
| `STS_GUEST_BOOTSTRAP` | node (last-resort seed) | Static comma-separated last-resort Guest URLs; the controller-ANNOUNCED signed Guest list is learned automatically from snapshots (durable, no .env edits) and takes precedence |
| `STS_EXTRA_ENDPOINT_PORTS` | controller | optional advertised ports admitted by the endpoint policy besides 8080 (comma-separated; default: 8080 only) |
| `STS_ALLOW_PRIVATE_ENDPOINTS` | controller (LAB ONLY) | `1` admits loopback/private node endpoints — loud, for the on-host loopback lab; never in production |

## Trust, consent, and how nodes join

1. For VPS-0/VPS-1, persist the operator-approved `tos-2026-12-10` acceptance against their existing NodeIDs without another prompt. For VPS-2/future installs, present `TERMS_OF_SERVICE.md` version `tos-2026-12-10` and the dedicated-host/no-mixed-workload commitment before project changes.
2. VPS-2/future owner explicitly accepts during that same install invocation; decline means no project installation.
3. Installer creates/restores the durable node identity and verifies/pins the Controller trust anchor.
4. The node automatically enrolls into the same NetworkID through the Controller challenge → full-metadata signed proof → Controller-signed membership snapshot flow. There is no manual per-node approval or opt-out enrollment.
5. VPS-0 always enrolls its native measurement role as controller+node; VPS-1, VPS-2 and all future project installations are normal Swarm members.
6. If the Controller/trust path cannot be verified, installation rolls back; no successful standalone or pending-unenrolled state is allowed.
7. The Controller is the only host-administration authority. Its full root-level authority applies to every project VPS (VPS-0, VPS-1, VPS-2 and future nodes); VPS-0 is included for self-administration. The project has no installed non-member VPS state.
8. The Controller may update/upgrade OS and packages, manage dependencies, update/configure/restart/repair project and OoklaServer services, manage systemd and firewall/network settings, diagnose, recover, reboot and roll back. These are examples, not an exhaustive allowlist: arbitrary root-level commands/scripts are within the delegated host authority.
9. Privileged tasks must use authenticated/encrypted transport, Controller-signed target-bound envelopes, expiry/replay protection, durable audit and a root-owned executor separated from the least-privilege daemon. No shared root password or unauthenticated public shell.
10. Peers and Guest Workers cannot issue host-admin tasks. Guest remains discovery-only.
11. The operator explicitly approved `tos-2026-12-10` for existing development hosts VPS-0 and VPS-1. Persist the accepted ToS against their existing NodeIDs without a second prompt. No other pre-existing project VPS/users exist. VPS-2 and future installs accept the current ToS in the same install invocation.
12. The currently implemented typed `POST /swarm/v1/admin/ops` is a legacy intermediate and does not yet satisfy this P0 target. The source ToS constant and installer are also not yet migrated. Do not claim P0 compliance until tests and CI prove it.

## Building and testing

```bash
go build ./... && go vet ./...
go test ./... -count=1            # full unit + e2e (harness builds the daemon)
go test ./... -race -count=1
tests/installer/run.sh            # installer + updater lab (L1-L10 + K1-K10 + semver + U0-U8)
bash tests/scale/run.sh           # F23 scale lab: 100 real daemons + 1000-identity stress
cd tests/entropy-lab && bash run-scales.sh 1 2 3 5 10 20   # V69 high-entropy lab (netns+veth+netem; INFRA_FULL=1 adds 50 100)
cd guest && npm ci && npx tsc --noEmit && npx vitest run   # CF guest typecheck + RUNTIME tests (workerd)
```

## Documents

- [CONTRACT.md](CONTRACT.md) — binding product contract
- [docs/architecture/roles-and-authority.md](docs/architecture/roles-and-authority.md) — canonical role, entity and authority glossary
- [docs/architecture/controller-discovery.md](docs/architecture/controller-discovery.md) — controller/Guest discovery and relocation
- [TERMS_OF_SERVICE.md](TERMS_OF_SERVICE.md) — approved P0 ToS (`tos-2026-12-10`)
- [OPERATOR_DECISION_BASELINE_2026-12-10.md](docs/context/OPERATOR_DECISION_BASELINE_2026-12-10.md) — immutable P0 policy decisions
- [MASTER_PROMPT_V11_P0_HOST_AUTHORITY.md](docs/context/MASTER_PROMPT_V11_P0_HOST_AUTHORITY.md) — mandatory next-agent execution prompt
- [SECURITY.md](SECURITY.md), [NOTICE](NOTICE)
- [docs/architecture/](docs/architecture/) — architecture, feasibility,
  protocol parity, ADR-001
- [docs/operations/](docs/operations/) — runbook, deployment notes,
  migration (frozen), VPS-0 gate
- [docs/context/](docs/context/) — historical prompts/audit (superseded)
- [report/](report/) — phase reports,
  [FINAL_SWARM_READINESS.md](report/FINAL_SWARM_READINESS.md) (V3 gate
  matrix) and
  [REQUIREMENT_TRACEABILITY.md](report/REQUIREMENT_TRACEABILITY.md)
  (current requirement/evidence matrix; see its update date and exact baseline)
