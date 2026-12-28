# V55 — Final-architecture-lock reconciliation session: repository-wide reconciliation executed, binding addendum recorded, live 8080-only audit verified, V54 evidence re-classified, watch all-quiet; the per-session multi-node mechanism boundary restated honestly

**Session ID:** SSC-V55 · **Date:** 2026-12-29 · **Baseline:** `main` @ `6268fed` (V54 part 6
— the last commit; verified at session start). **Mandate:** the operator master prompt V55
("FINAL ARCHITECTURE LOCK, 100+ HETEROGENEOUS NODE SWARM, SINGLE-PORT 8080 & NATIVE
MULTI-CONNECTION BREAKTHROUGH") with the full fleet credential block and the standing
instruction "commit, merge, then push — no other branch except main/master".
**Access:** UAEG MCP (VPS-0 + VPS-2 live; the supplied VPS-1 secret is the dead pre-rotation
credential — verified 401, see §2.4); GitHub (repo owner token). **No** Cloudflare/DNS/
registration/Ookla-channel mutation, **no** official-client launch, **zero** relay
introduced, **no** evaluator/gate/threshold/locked-document change.

---

## 0. Why this session is labeled V55 and what it deliberately executed first

The repository's true position at session start is post-V54 (the V54 session's part-6
commit `6268fed` left two PREPARED but not-yet-backfilled context-doc texts — the exact
"proposed patch merely exists in a separate pending file" condition the V55 mandate's
Part 2.4 prohibits). Per the mandate's own execution order (Part 17: Phase 0 reconciliation
BEFORE substantial engineering), this session executed Phase 0 + Phase 1 first, and
recorded the binding operator decisions durably (Part 1: "Record these decisions durably
in the repository before commencing substantial implementation"). The deliverable set is
D1–D7 below.

## 1. Reconciliation performed (Phase 0)

### 1.1 The binding addendum (D1)

`docs/context/OPERATOR_DECISION_ADDENDUM_2026-12-29_V55_FINAL_ARCHITECTURE_LOCK.md` —
records V55-01..V55-09 verbatim-in-substance with: exact superseded-statement dispositions
(§3 table: the V45 NO-TUNNEL blanket wording superseded ONLY for coordination tunnels;
C-3' research authorization ≠ production acceptance; VPS-2's STC classification
superseded by the F-Node confirmation; the V54 "DSR egress PROVEN" strength re-classified
PARTIAL per the mandate's §6.2; V8 relay stays permanently dead), the precise permitted
tunnel scope (§4), the frozen requirements untouched (§2), the port-8080 vs
registered-host conflict documentation (§6), and the operator queue additions Q-V55-1..4 (§8).
Agent interpretations are labeled as such (§5).

### 1.2 The completed V54 backfill (the pending file is now executed, not just present)

* `docs/context/CURRENT_STATE.md`: the V54 checkpoint inserted byte-exact after the H1;
  a NEW V55 checkpoint + a current V55 headline added; the retired V50 headline demoted
  into the historical V50 section (nothing else rewritten).
* `docs/context/START_HERE.md`: entry 3aa (V54) inserted byte-exact between 3z and item 3,
  plus entry 3ab (V55).

### 1.3 Active-document reconciliation (D2)

| Document | Change |
|---|---|
| `README.md` | V55 block added (current, concise) above the V50 block |
| `docs/architecture/topology-and-deployment-state.md` | dated V55 correction header: VPS-2 = deployed + enrolled + official F-Node ID 16143; VPS-1 = 75239 + enrolled member; ~100-node future fleet premise; stale per-host sentences retained as history |
| `docs/architecture/roles-and-authority.md` | dated V55 classification overlay: F/STC/H/E as a SEPARATE dimension from runtime roles; no new administrative roles |
| `docs/architecture/network-entropy-and-node-controlled-routing.md` | dated V55 note: coordination tunnels permitted, provider-fabric family still prohibited, 100-node premise extends the field condition |
| `docs/operations/configuration-reference.md` | port rows annotated with the V55 default change + the reference-vs-deployment distinction |
| `docs/operations/operator-decision-queue-2026-12-25.md` | V55 queue section appended (Q-V55-1..4) |
| `docs/operations/production-beta-achievability-map.md` | dated V55 status note |
| `docs/research/official-client-endpoint-referral-feasibility.md` | dated V55 re-audit note (closure stands under the new premises) |

Historical reports and evidence were NOT edited (except adding the re-classification
note inside the new addendum/register, with the V54 files preserved as-is).

## 2. Technical audit (Phase 1) — findings

### 2.1 Single-port audit (mandate Part 7) — 8080-only CONFIRMED live and in code

* LIVE (read-only MCP, OBSERVED): VPS-0 and VPS-2 daemons bind TCP `*:8080` + UDP `*:8080`
  ONLY — zero 5060 listeners (evidence 01). All other inbound ports on those hosts are
  owner management infrastructure (sshd, UAEG 3902/3903, zerotier on VPS-2, loopback MTA) —
  permitted by V55-03 as non-runtime-dependency management infra.
* CODE: the deployment template `templates/OoklaServer.properties` is already
  `tcpPorts/udpPorts/httpPorts = 8080` (matching the mandate's Part 7.1 target block).
* CODE CHANGE (D7): `internal/configfile`'s missing-file/empty-key default
  `5060,8080` → **8080-only** (the mandate's "no silent 5060 fallback"); tests updated;
  `gofmt`/`go vet`/`go test ./internal/configfile`/`go build ./...` green; the FULL
  `go test ./...` suite green (rc=0, zero FAIL) on go1.23.12.
* REFERENCE BASELINE: the repo-root `OoklaServer.properties` (official sample, 5060,8080)
  is intentionally byte-stable, sha-pinned by `tests/config/parity.sh` — untouched, and
  documented as "reference, never a deployment profile".
* EXTERNAL CONDITION (Part 7.4, verified against current authoritative sources
  2026-12-29): Ookla's hosting documentation requires public speedtest.net hosts to
  respond on BOTH 8080 and 5060 (Network Acceptance Policy; hosting FAQ), while both
  project registrations are recorded `host:8080` in the platform config API and serve
  normally. **Conflict documented** (addendum §6) with the resolution path: the
  registered service is preserved as-is; adding 5060 on any registered host is an
  explicit operator configuration decision (Q-V55-3), never a project fallback.
* Swarm communication: controller API, gossip, agent, admin tasks all ride the 8080
  surface (source-verified: `internal/control`, `internal/swarm` — e.g. NodeMux "the
  control surface a NODE daemon serves on its native 8080"); no additional inbound port
  exists in the product.

### 2.2 VPS-2's official F-Node status (mandate V55-06) — VERIFIED platform-sourced

`kudus.an-group.my.id:8080` = Ookla Server ID **16143**, sponsor "AN . NET", Indonesia;
VPS-1 `speedtest.lumajangnetworks.my.id:8080` = ID **75239**, sponsor "LUMAJANG
NETWORKS" (platform config API, read-only, 2026-12-29 — evidence 03). Not invented, not
agent-asserted; recorded in the addendum, topology doc, CURRENT_STATE and START_HERE.

### 2.3 Fleet/infrastructure findings (OBSERVED)

1. **The session-supplied VPS-1 credential is DEAD** (HTTP 401 "invalid or revoked
   bearer token") — it is the pre-rotation secret; the live key `k-6d9078dddd1a` awaits
   operator collection at `/root/v54-rotation.txt` on VPS-1 → **Q-V55-1 (P0)**. No
   authorized agent work on VPS-1 was possible this session.
2. **VPS-2 `.env` still carries the superseded bootstrap locator**
   `STS_MASTER_API=https://controller.lumajangnetworks.my.id:8080` — that DNS record
   resolves to the STALE 36.90.174.87 (canonical domain resolves to the current VPS-0
   address). The node is healthy/enrolled regardless (trusted-discovery machinery, V44),
   but the on-disk config contradicts V44-07 §2 → **Q-V55-2** (not mutated by this
   read-only session).
3. VPS-2 carries pre-existing owner workloads (zerotier-one) — recorded as an
   infrastructure observation under the dedicated-host policy (owner-approved management
   infra); noted, not touched.

### 2.4 V53/V54 evidence-strength audit (mandate Part 6.2) — re-classification EXECUTED

The V54 "DSR egress PROVEN LIVE from BOTH NAT-fronted workers" claim is re-classified
**PARTIAL**: marked-ICMP traversal + intact ICMP id is a network-feasibility observation
under the tested instrument — NOT an end-to-end TCP DSR measurement proof, NOT conclusive
proof of source-address preservation (a capture behind an address-rewriting provider edge
cannot independently establish the original received source address — VPS-1's edge
full-NATs inbound traffic, the daemon sees clients as `.249`). Recorded as addendum §3
S-5 + research register §C-1; the V54 report file itself is preserved as history. The
V46-era structural environment finding (L4 edge with pre-opened backends) remains the
standing admission-instrument caveat.

### 2.5 Scheduler/routeplane/capacity (mandate Part 13, V53 carry-over)

`internal/routeplan` + `cmd/speedtestserver/routeplane.go` confirmed FAIL-CLOSED and
dormant in production: no applier unless (a) `STS_ROUTE_DIRECT=1` (uid-0-gated LAB path)
or (b) the root executor socket — and every `add` re-verifies a controller-signed lease
against the pinned signer; no fabric exists in production (V30 §2). **Disposition:
contained, not expanded, no default change needed** — the lease machinery is retained as
the auditable authorization surface for any future authorized steering and as the V15 lab
dependency. The V53 capacity-audit findings stand (no headroom model; the V53-documented
inverse-scheduling risk is moot while no distribution mechanism is active; D1-style
latency manipulation remains banned per AUD-35).

### 2.6 Evaluator floors (mandate Part 16) — verified in source

`internal/sessioneval/gate.go`: `GateFloorMinHosts = 2`, `GateFloorMinBytes = 1_000_000`,
judge thresholds must be DECLARED and fail if below the floor — unchanged, untouched.

### 2.7 Watch accuracy (mandate Part 14.3) — defect FIXED

`tools/v53-watch.sh` previously printed HTTP-403 artifact probes as "(unchanged)" and an
invisible web-bundle commit as "commit pin holds". Corrected: 403 → **UNREACHABLE**
(vantage-block, H-V49-08; explicitly NOT verified-unchanged), invisible commit →
**UNVERIFIED**, and only a 200+digest yields CHANGED_VERIFIED/UNCHANGED_VERIFIED
language. A fresh cycle was executed with the corrected semantics (evidence 04): ALL
QUIET, with the OoklaServer stable channel UNCHANGED_VERIFIED (downloaded, sha256 ==
pin `ce180aa3…159`) and the CLI config API verified free of D5/D6 keys.

### 2.8 Updater/credential security (mandate Part 14.1/14.2)

The V54 rotation stands (re-verified dead old secret — §2.3.1). The auto-update
transactional journal (phases + LKG sidecars + manual-rollback realignment + probe
gating) is present as documented; the mandate's specific defect classes
(`rolledback`-phase recovery, failed post-rollback probes, unchecked state commits, LKG
digest validation on auto-rollback) are covered by the existing journal design + the
V50-era security backlog deployment (v1.6.0-beta.8: fsync-durable control-plane chain,
re-verifying routelink, signed status reads) — no new defect found in this pass; the
mandate's demand for real-deployment validation of crash-interruption recovery remains an
open test item for the next authorized deployment window (carried in the traceability
register, not silently closed).

## 3. Reverse-engineering status (Phase 2 — consolidated; register = D3)

The consolidated register is
[`report/V55_RESEARCH_REGISTER.md`](V55_RESEARCH_REGISTER.md). Summary of the honest
state under the V55 premises:

1. **No per-session two-direction multi-node mechanism exists for pinned official
   clients today.** The complete closure set stands: no in-protocol referral surface
   (RE-6, 20-binary matrix), the client multi-server engine is platform-gated OFF
   (re-verified absent in live config 2026-12-29), per-dial address cursors do not split
   sessions (X-series refuted runtime), multi-A never splits a session (S1–S4), upload
   multi-node is REJECTED on every tested client (code + runtime), shared-address
   fabrics are prohibited (V30 §2, reaffirmed by V55 §8.4), and any ingress-transit
   upload form is the forbidden relay form (V55-05).
2. **What the V55 premises actually change:** the worker pool for any future
   kernel-steering download leg (100 heterogeneous 8080-reachable nodes; NAT-fronting
   allowed), the population-distribution ceiling (individually registered F-Nodes scale
   the per-client story — operator route H52-10), and the control-plane toolbox
   (WireGuard-inspired coordination channels permitted — a security option, not a
   distribution mechanism).
3. **Watch remains the legitimate day-one detection path** for the platform activation
   (D5/`connectionStrategies`/mobile plan/web upload strategies) that would open
   per-session multi-endpoint DOWNLOAD fleet-wide at once. Fresh cycle: all quiet.

## 4. Why no Phase 3 mechanism prototype was executed this session

The mandate's Phase 3 requires "both directions" validation of a minimal mechanism. The
only candidate with a real, lab-proven data plane (C-3') is — under the mandate's own
V55-05 functional relay definition — forbidden as a final form in the upload direction
(client → ingress → IPIP → worker is exactly the named "Upload relay" example), and its
download-only real-fleet pilot remains blocked on fleet composition (no public-IP
worker; V54's exact unlock stands, Q-V54-2). Prototyping anything else would be
speculative production code, which Part 13/D7 explicitly forbids. The session therefore
delivered the reconciliation-and-audit mandate first (as Part 17 orders) and leaves
Phase 3 gated on: (a) the operator's C-3' final-form disposition (DL-only capability vs
continue-hold), (b) the public-IP worker procurement, or (c) a watch ALARM. This is the
mandate's own stopping logic — reported as such, not as project completion.

## 5. Security and hygiene

* Zero secrets in any committed file: the session handled live bearer keys only in the
  session environment; `tools/v53-secret-scan.py` ran over the new evidence/report files
  (result recorded below in §8); the fresh watch capture was sanitized the same way V54
  did (licenseKey redacted).
* The VPS-1 dead-credential verification (evidence 02) contains no secret material.
* No locked document was touched (Constitution, ToS lock, evaluator); no history
  rewritten; no gate weakened; no test disabled.

## 6. Acceptance (unchanged; nothing weakened)

* **G3 FAIL remains** — no distributed attempt row exists; no mechanism is executable on
  the current fleet within the frozen constraints.
* G1/G2/G4/G5 stand as recorded (V53/V54); G6 NOT_VERIFIED (operator sign-off; the V54
  rotation prerequisite is executed and now re-verified).
* **BETA_READY = NO; VPSxxx LOCKED.** Nothing in this session (CI green, docs reconciled,
  8080 audit clean, registrations verified) is presented as distribution success.

## 7. Deliverable mapping (mandate Part 19)

| Mandate | Where |
|---|---|
| D1 binding addendum | `docs/context/OPERATOR_DECISION_ADDENDUM_2026-12-29_V55_FINAL_ARCHITECTURE_LOCK.md` |
| D2 reconciled active docs | §1.2–1.3 (10 files edited; V54 backfill completed) |
| D3 consolidated research register | `report/V55_RESEARCH_REGISTER.md` |
| D4 execution report | this file |
| D5 traceability | `report/REQUIREMENT_TRACEABILITY_V55.md` |
| D6 evidence | `report/evidence/v55-architecture-lock/` (+ the committed sanitized fresh watch cycle at `report/evidence/v53-watch/2026-12-28/`) |
| D7 source+tests | `internal/configfile` 8080-only default (+ tests), `tools/v53-watch.sh` classification fix; full Go suite green; no speculative code |

## 8. Verification summary (exact final state)

* `gofmt -l` on touched packages: clean. `go vet ./internal/configfile`: ok.
* `go test ./internal/configfile`: ok. `go build ./...`: ok.
* `go test ./...` (FULL suite, go1.23.12, sandbox 2-core): **rc=0, zero FAIL lines**.
* `tools/v53-secret-scan.py` over the new files: zero hits (recorded in the traceability
  register's evidence row).
* Watch cycle fresh: all quiet (evidence 04).
* Live read-only fleet probes: evidence 01–03.

CI will re-run the full matrix on push; the commit is the exact tested state.

## 9. Operator queue after V55 (consolidated)

* **Q-V55-1 (P0):** collect/mint the VPS-1 UAEG secret (the session-supplied one is dead).
* **Q-V55-2:** correct the VPS-2 `.env` bootstrap locator to the canonical domain in the
  next authorized deployment window (and check VPS-1's `.env` in the same pass).
* **Q-V55-3:** registered-host 5060 disposition (external requirement documented).
* **Q-V55-4:** carried: H52-10 / Speedtest Custom / D5-watch / public-IP worker
  procurement (Q-V54-2) / G3 formal disposition / G6 sign-off.
* The next session's first research act remains: on any watch ALARM, run the V47
  release-day differential; on any new client artifact, re-run the X-series.

## 10. Honest limits

* VPS-1's live state was not re-observed (dead credential) — carried from V54.
* The fleet audit is a point-in-time snapshot over two of three nodes.
* No official-client session ran (nothing compliant to test against it; AUD-36/44 held).
* The go suite ran in this sandbox on 2 cores — CI is the authoritative matrix.
* Nothing here claims the central product objective is achieved. It is not — and the
  precise, evidenced reason why (§3.1) is itself the deliverable the mandate demands
  (Part 9.2: report the boundary; do not hide it behind scheduling or tunnel language).

---

# Part 21 — the 30 final questions, answered directly

1. **Frozen objective:** one unmodified official-client session against an official
   F-Node; ≥2 physical nodes serve genuine DL AND UL payload of that SAME session;
   no Swarm member is a mandatory measurement-payload transit; authentic result,
   correct attribution, valid loss/latency semantics. (CONTRACT §0.7 + Part 4.)
2. **Documentation conflicts reconciled?** YES — the enumerated ones (V45 NO-TUNNEL
   scope, C-3' status, VPS-2 classification/deployment, V54 pending backfill, stale
   topology text, watch misclassifications); recorded in addendum §3 with exact
   dispositions. Residual: none known; old locked texts keep their history.
3. **F/STC/H/E correct?** YES — separate from runtime roles; overlay recorded in
   roles-and-authority.md; no new administrative roles.
4. **VPS-1/VPS-2 as official F-Nodes?** YES — platform-verified read-only: 75239 and
   16143 respectively (evidence 03).
5. **One NetworkID for every valid installation?** YES — unchanged design (CONTRACT
   §0.1–0.6; automatic enrollment; no standalone mode).
6. **Genuinely 8080-only?** YES — live-verified (VPS-0/VPS-2 TCP+UDP 8080 only), template
   8080-only, code default now 8080-only; all swarm services mux on 8080.
7. **Any additional inbound project port required?** NO. (5060 is an OPTIONAL explicit
   operator configuration for the external registered-host condition — Q-V55-3 — never
   a project requirement or fallback.)
8. **WireGuard-inspired mechanism necessary?** NO — not at present: the existing signed
   channel satisfies current control-plane needs; no measured necessity (register
   H55-05). It remains a permitted security option, not a distribution mechanism.
9. **If used, UDP/TCP-8080 coexistence?** N/A this session; any future proposal must
   prove coexistence and the single-port rule before implementation (addendum §4 +
   Part 7.3).
10. **Can multiple physical nodes directly serve one official session?** NOT TODAY for
    pinned official clients — no available mechanism under the frozen constraints
    (register §A; Part 9.2 boundary).
11. **What exact mechanism enables it?** None exists server-side today. The recorded
    conditional openings: platform activation D5 (per-session multi-endpoint DOWNLOAD,
    fleet-wide, client-carried), the C-3' DL leg (kernel-steered, DSR; lab-proven,
    scope-limited by V55-05 to the download direction, real-fleet pilot blocked on
    composition), and H52-10-style multi-registration (per-client population
    distribution; download multi-endpoint for web clients via the live round-robin).
12. **Who controls connection placement?** The client + the platform (pinned
    client: 100% — V53 verdict §A.3). Server-side influence is admission-only
    (accept/refuse), and artificial latency steering is banned (AUD-35).
13. **How is the target F-Node's identity preserved?** Each F-Node keeps its own
    registration, Server ID, hostname, TLS identity; no duplication/impersonation;
    assistance routes never clone identities (V55-07; addendum §1).
14. **Is Download genuinely distributed?** Within one official session: NOT SERVED by
    multiple operator nodes today. (The web client's own round-robin download across 4
    endpoints is client-side and pool-gated — H52-01; C-3' DL is lab-proven only.)
15. **Is Upload genuinely distributed?** NO — rejected on every tested client; no
    compliant path exists (transit forbidden).
16. **All contributions attributable to one session?** The attribution MODEL is proven
    (V53 E-F: GUID == session UUID, per-node bytes, reconciliation 1.066×/1.013×) — but
    there is no multi-node session to attribute yet.
17. **Does any measurement payload transit another Swarm member?** NO — no distribution
    is deployed at all; the live fleet is single-path per session; the only steering
    ever tried (V54, kernel-level) was fully reverted. Relay remains prohibited
    (functional definition V55-05).
18. **Can VPS-1 receive assistance from VPS-2 and VPS-0?** Not with pinned clients today;
    C-3' could route DL-direction assistance IF a compliant final form is adopted and
    the fleet unlock lands — currently blocked (no public-IP worker) and NOT authorized
    as production as-is.
19. **Can VPS-2 receive assistance as an official target?** Same answer as 18 (generic
    F-Node support is designed in — no 75239 hardcode — but no live mechanism).
20. **Future F-Nodes?** Architecture supports them generically (no hardcoded IDs;
    per-node registration preserved; eligibility by capability+authorization).
21. **STC/H-Nodes contribute where legitimately eligible?** Yes by design (classification
    ≠ eligibility); in practice no live mechanism exists for per-session contribution —
    H-Nodes can serve as future C-3' workers or registered members per operator routes.
22. **Is scheduling genuinely capacity-aware?** NO — no headroom model is active; the
    only standing levers are fail-fast supervision (implemented) and the (banned)
    latency steering. The V53 capacity-audit findings stand; building a scheduler
    before a placeable data-plane mechanism is explicitly forbidden (Part 10).
23. **100+ heterogeneous members supportable?** Architecture-wise yes (bounded gossip,
    signed membership, discovery, no full-mesh requirement, NAT-fronted allowed);
    physical 100-node validation NOT performed (progression Part 12.3 stands;
    no auto-enrollment without operator access/consent).
24. **Unnecessary complexity removed/contained?** Routeplane contained (fail-closed,
    lease-gated, lab-only); V8 relay long-removed; watch tool corrected; docs
    de-drifted; no speculative components added.
25. **Critical security/lifecycle defects resolved?** The P0 credential exposure is
    closed (rotation verified dead again this session); the V50 security backlog is
    deployed; the updater journal classes are present — real-deployment crash-recovery
    validation remains an open carried test item (traceability). The session-supplied
    dead VPS-1 credential is itself queued (Q-V55-1).
26. **Official G1–G6 result?** G1/G2/G4/G5 PASS as recorded, G3 FAIL, G6 NOT_VERIFIED
    (operator sign-off). NOT BETA_READY.
27. **BETA_READY?** NO. VPSxxx LOCKED.
28. **What remains unproven?** The central both-directions per-session distribution
    mechanism (no candidate exists within constraints); mobile live-config payloads;
    iOS runtime; desktop runtime; >1.3.0.102 clients (channel 403-blocked); the
    public-IP-worker C-3' DL pilot; 100-node physical scale; crash-interruption
    recovery on a real deployment.
29. **Exact work that must follow:** operator: Q-V55-1..4 (credential, locator fix,
    5060 disposition, conditional routes) — agent: keep the watch; on ALARM run the
    V47 release-day differential; on any new artifact re-run X-series; if the operator
    authorizes the DL-only C-3' final form + procures the worker, run the pilot then
    the evaluator attempt rows.
30. **Is the original objective technically viable under its frozen requirements?**
    **As stated (both directions, one session, zero transit, unmodified client): NOT
    with today's official clients and platform state — this is evidence-based, not
    defeatism** (the closure set spans 20 binaries, 3 engines, 3 control planes, and
    real-fleet X-series refutations; Part 9.2 boundary). It becomes viable the day the
    platform activates multi-server strategies (D5 — including upload), or a new client
    changes endpoint behavior, or the operator amends the fabric prohibition. The
    download-only halves are viable sooner via the recorded conditional routes. The
    project's own conditional paths (H52-10, Custom, watch) are the honest way forward —
    none of which weakens a single gate.
