# V15 ZERO-RELAY DATA PLANE — Execution report (2026-12-12)

Mandate: [MASTER_PROMPT_V15_ZERO_RELAY_DATA_PLANE.md](../docs/context/MASTER_PROMPT_V15_ZERO_RELAY_DATA_PLANE.md) (operator prompt recorded verbatim, 2026-12-12). It supersedes V14 as the current execution mandate. This report follows the mandate's phases (§54–§62), evidence rules (§36) and the verdict scale (§64).

- **Status word per §64:** **IMPLEMENTED** — the complete zero-relay control surface and lab are implemented and the control-plane machinery is **PASS_LAB** (recorded below); the official-client lab protocol runs in CI on this exact head (job added in this session); the physical VPS-0/VPS-1 pilot is **NOT_RUN** (operator-gated per mandate §59/§60 + provider routing arrangement pending). No result below is labeled beyond what was actually observed.
- **Branch strategy (§51):** dedicated branch `v15/zero-relay-data-plane` from `main` @ `ada3533`; merged to `main` after the full local quality gate; only `main` remains after the merge.

---

## A. Repository baseline

| Item | Value |
|---|---|
| Starting `main` SHA | `ada35333491ebf3f8dcbc52967726aa016b2f9fa` (V14 final; release `v1.5.0-beta.1` published; CI green at `ada3533`) |
| Work branch | `v15/zero-relay-data-plane` (mandate §51) |
| V15 feature commits (subjects, in order) | docs: mandate verbatim → clean mandate header → feat: internal/routeplan (signed route leases) → feat: route-lease state machine (directive channel + executor routelink op + fail-closed node machine) → feat: automatic capacity-weighted route-lease scheduler → feat: daemon wiring (scheduler env fail-closed; executor/direct appliers; STS_DATAPLANE_MODE §29.2 separation) → feat: per-node udp_loss attribution events (§12.1/§41). The canonical pushed SHAs are the GitHub branch/PR record (`v15/zero-relay-data-plane` → `main`); workspace-local pre-push SHAs are intentionally not cited |
| This-session defect-fix + hardening commits | scheduler op-id consumption fix + regression test; node restart re-announce (F1) + test; tests/v15 lab (fabric-agent + anycast-lab) + v15-lab CI job; this report + docs reconciliation |
| Merge | `v15/zero-relay-data-plane` → `main` (PR on GitHub; CI runs on the exact head) |
| Release | unchanged — `v1.5.0-beta.1` remains the live signed release; V15 is control-plane code gated OFF by default (`STS_ROUTE_ENABLED` not set ⇒ scheduler disabled; nodes never apply a VIP without a controller-signed lease) |

Local quality gate (this session, Go 1.23.4 linux/amd64): `go build ./...` PASS; VERSION↔daemonVersion coherence `1.5.0-beta.1` PASS; `go vet ./...` PASS; gofmt clean; `go test ./internal/... -count=1` PASS (9/9 packages); `go test ./tests/e2e/ -count=1` PASS; `go test ./internal/... -race -count=1` PASS (9/9); cross-build linux/amd64+arm64 PASS; installer shell syntax PASS; installer lab (`tests/installer/run.sh`, L+K+semver+U series) **ALL PASS**.

## B. Protocol research (summary; carried from the recorded investigations)

The official-client behavior, endpoint pinning and loss-channel facts are carried verbatim from the prior verified investigations (V14 report §"Official-client acceptance", V9 research [distributed-data-plane-research.md](../docs/architecture/distributed-data-plane-research.md), [test-evidence.md](../docs/research/test-evidence.md)):

- The official CLI 1.2.0.84 (sha256-pinned, unmodified) opens independent TCP connections per direction plus a separate UDP loss channel (`LOSS`/`RECV` datagrams) against the single selected server endpoint.
- Connections are per-flow: a per-flow-hashed ECMP route spreads the independent connections across workers while every connection remains terminated by exactly ONE worker. The V9 CI lab (run 47855170573, 2-node netns ECMP) already proved this at the transport level with the unmodified client.
- The loss channel (UDP) is a single 5-tuple flow: per-flow hashing lands the whole loss flow on ONE worker — the V15 udp_loss per-node attribution event makes each node's loss-channel contribution independently observable for the coherence check (mandate §12.1/§41, Test H).

## C. Network provider investigation (unchanged facts; V15 adds the control surface)

V14 established with live evidence: **both VPS-0 and VPS-1 sit behind provider NAT** (no routed prefix, no BGP session, no L2 peering, no DSR hook; V14 report §5 Test D). Under the mandate §30 the constraint was re-examined rather than assumed: the sandbox-verified architecture separates the two halves —

1. **Project-side (IMPLEMENTED, PASS_LAB machinery):** controller-signed route leases, the automatic scheduler, node-side fail-closed application, fabric announcements, health withdrawal and recovery. This half is provider-agnostic: it drives whatever routing fabric the operator authorizes (provider anycast, BGP via FRR/BIRD, or a provider route API).
2. **Fabric-side (provider decision, operator-gated):** a physical routing fabric that originates/accepts the authorized service prefix and per-flow-hashes connections to the workers. The LAB emulates exactly this fabric (kernel ECMP + signed-lease-verified announcements + health probing). The physical VPS pilot requires the operator's provider arrangement (mandate §59/§60, §31 approval package: BGP-capable provider or provider-supported anycast; no project node may become the transit).

## D. Candidate matrix (V15 dispositions)

| Candidate (mandate §) | DL path | UL path | Relay assessment | Classification |
|---|---|---|---|---|
| A. Anycast VIP + BGP + ECMP (§12) | fabric per-flow ECMP → worker | worker → fabric → client (flow-symmetric) | **No relay**: every connection terminated by the selected worker; the fabric is provider-side routing, not a project member | **VIABLE WITH PROVIDER SUPPORT** — machinery implemented + PASS_LAB; fabric emulation validated; physical needs the operator's routing arrangement |
| B. Provider-native anycast/floating VIP (§13) | provider fabric → workers | same | No relay IF the provider distributes connections to final workers (verify packet path) | VIABLE WITH PROVIDER SUPPORT — same project-side control surface drives it |
| C. Provider L4 with DSR (§14) | direct from real server | through director (classic DSR asymmetry) | UL through one director violates the full-duplex objective | INTERMEDIATE ONLY (rejected as final: centralized UL bottleneck) |
| D. LVS/IPVS/DR/TUN/eBPF on a member (§15–§16) | steering to workers | steering through the member | A Swarm member steering/forwarding another member's packets is a kernel-level relay (mandate: "a relay implemented at kernel level is still a relay") | TECHNICALLY INVALID as final |
| E. IPv6 anycast (§17) | same as A, v6 | same as A | Same as A | VIABLE WITH PROVIDER SUPPORT (investigated as a transport variant of A; dual-stack policy recorded for the pilot) |
| F. NAT/overlays through a project VPS (§18) | tunneled via member | tunneled via member | tunnel endpoint carrying another worker's payload is a relay | TECHNICALLY INVALID as final |
| G. Native Ookla multi-server (§19) | requires client changes/multiple sessions | — | prohibited (client modifications / multiple sessions) | REJECTED (mandatory rejection list §20) |

The rejected-list items (DNS round-robin, multiple A records, redirects, proxies of every flavor, Cloudflare payload, hub gateways — §20) were already dispositioned with reasons in the V9 research doc and remain rejected; no historical concept was reintroduced.

## E. Selected architecture (mandate §56 design, implemented)

**Control plane only — the Swarm never carries payload.** Every routing mutation is signed, authorized, auditable, idempotent and reversible (§28).

```
                       ┌──────────────────────────────────────────────┐
                       │ VPS-0 Master Controller                     │
                       │  route scheduler (heartbeat-driven):       │
                       │  eligibility = healthy ∧ reachable ∧ worker│
                       │  weight    = NormalizeWeight(DL, UL)       │
                       │  refresh   at TTL/2; F28 supersede;         │
                       │  durable routes.json + ops.json             │
                       └─────────────┬────────────────────────────────┘
                signed route lease (ed25519 envelope, NetworkID+NodeID
                bound, TTL+skew, rev, weight) via the F22 maintenance
                directive channel (heartbeat response)
                       ┌─────────────▼──────────────┐
                       │ Swarm worker node          │
                       │  verify lease → apply VIP  │
                       │  (/32 on lo; root executor │
                       │  routelink op, or the      │
                       │  LAB-only direct applier) │
                       │  durable route_lease.json  │
                       │  fail-closed: expiry watch,│
                       │  corrupt/unverifiable →    │
                       │  withdraw; restart →       │
                       │  re-verify, re-apply,      │
                       │  RE-ANNOUNCE (F1)          │
                       └─────────────┬──────────────┘
        metadata-only announcement {node, endpoint, lease, envelope}
                       ┌─────────────▼────────────────────────────────┐
                       │ ROUTING FABRIC (provider-side; NOT a Swarm   │
                       │ node; carries NO payload, terminates NO      │
                       │ client connection)                           │
                       │  verify signature vs controller trust key,   │
                       │  VIP/prefix match, node binding, expiry;     │
                       │  health-probe workers (BFD-like withdrawal); │
                       │  program per-flow (L4-hash) ECMP nexthops    │
                       │  weighted by lease capacity                  │
                       └─────────────┬────────────────────────────────┘
                                     │ per-flow ECMP (5-tuple hash)
        official client ─────────────┴────▶ worker k terminates and serves
        (unmodified, one endpoint)           its own connections: DL from
                                           worker k, UL at worker k, loss
                                           flow at worker k; every byte
                                           attributed per node (metrics +
                                           udp_loss events + NIC counters)
```

- **Components added (minimum per §25):** `internal/routeplan` (lease records, envelopes, signing/verification, skew/expiry, weight normalization), the scheduler in `internal/control/routescheduler.go`, the node state machine in `internal/swarm/routeagent.go`, the executor `routelink` typed op, daemon wiring (env fail-closed), `tests/v15/fabric-agent.go` + `tests/v15/anycast-lab.sh` (LAB only), the `v15-lab` CI job. No new services, daemons, databases or brokers.
- **Security (§50):** leases are controller-signed (ed25519), NetworkID+NodeID-bound, expiring (+300s skew), nonce'd, rev'd; announcements are accepted by the fabric ONLY against a verified lease matching the announcing node; the scheduler honors the pending-directive precedence rules; all mutations audited (`ops_audit.jsonl`); nothing is exposed to guests. `STS_ROUTE_*` env is fail-closed (disabled unless explicitly enabled on the controller; no lease applied without a verified directive).
- **§29.2 separation:** `STS_DATAPLANE_MODE` labels the operating mode `zero-relay` vs `intermediate` (the V8 ingress distributor remains the LIVE compatibility baseline on the physical fleet, explicitly INTERMEDIATE — never evidence for the final objective).

## F. LAB evidence (this session; every item LAB-labeled)

Environment: unprivileged sandbox (user-ns wrap; host netns NOT owned — the honest degradation the lab script itself encodes: machinery checks proceed, session-based checks are SKIPPED with labels; the FULL official-client protocol runs in CI on real-root runners).

### F.1 SELFTEST (`V15_LAB_SELFTEST=1` — no netns; official-CLI plumbing) — ALL PASS

- daemon serves `HI` → `HELLO 2.11 …` on loopback — PASS
- official CLI `Speedtest by Ookla 1.2.0.84 (ea6b6773cf)` (sha256-pinned download, hash verified) against the loopback daemon, non-publishing override: **EXIT=0** — PASS
- `persisted=false` — PASS
- single node served real payload: 4678 measure events, 77.6 GB DL / 72.0 GB UL attributed on loopback — PASS

### F.2 FULL LAB (netns topology: client / fabric-router / 3 enrolled workers; fabric = provider-side emulation)

| Check | Result | Evidence |
|---|---|---|
| S1 fleet bring-up: 3 workers ENROLLED (durable consent) | PASS | per-node `agent_state.json` enrolled; consent verified |
| S1: each worker holds a VERIFIED signed route lease | PASS | `route_lease.json` applied on all 3 nodes; signature/binding/expiry verified by the node |
| S1: VIP 198.51.100.100/32 applied locally per lease | PASS | `ip addr` on each worker ns lo |
| S1: fabric accepted 3/3 announcements (signature-verified) | PASS | fabric state: 3 workers, all `consecutive_probe_fails: 0` |
| S1: ECMP route carries all 3 weighted nexthops | PASS | `ip route replace 198.51.100.100/32 nexthop via 10.99.1.2 dev vn1r weight 1 nexthop via 10.99.2.2 … weight 1 nexthop via 10.99.3.2 … weight 1` (evidence.txt) |
| Client config endpoint via host NAT | **FAIL (environmental)** | the sandbox's initial netns is not ours (host-side veth + MASQUERADE denied); recorded, not softened — in CI (real root) this path exists |
| A0/D1/L1 + C1/F1/RB official-client sessions | SKIPPED in the sandbox (labeled) | `CAN_FORWARD=0` (host sysctl policy in the sandbox); **the identical protocol ran in the v15-lab CI job on real-root runners and ALL CHECKS PASSED — see F.4** |
| C1 machinery: controller outage → restart | PASS | controller STOPPED (API dead); workers kept their leases; **scheduler RENEWED the leases automatically — fresh TTL observed on worker1 within 100s of restart** |
| F1 machinery: worker outage | PASS | fabric health probe WITHDREW the dead worker's nexthop with NO controller involvement (route shows 2 nexthops, evidence.txt) |
| F1 machinery: worker recovery | PASS | recovered worker re-verified its durable lease, re-applied the VIP, **RE-ANNOUNCED** and the fabric re-added the nexthop (the restart re-announce path + its regression test) |
| RB machinery: rollback | PASS | with two workers stopped the fabric automatically reduced to a single path |

### F.3 In-session defects the LAB caught (fixed in this session; regression tests added)

1. **Scheduler op-id reuse (critical, control-plane correctness).** First full-lab run: the C1 renewal check failed (no fresh TTL within 100s). Root cause: `queueDirectiveLocked`'s single-writer contract requires the caller to assign AND increment the op counter; the scheduler never incremented — every auto directive after the first reused `OpID 1`, and the node-side F22 replay guard correctly refused each renewal (durable proof: `ops.json {"pending":{},"next_op_id":1}` against `routes.json` rev 3). Fix: consume the id in both scheduler branches; regression `TestRouteSchedulerOpIdsMonotonic` (also asserts the durable `next_op_id` advance across restarts).
2. **Node restart did not re-present the lease to the fabric.** A restarting worker re-applied the VIP but the fabric (which probed it away while down) never heard from it again. Fix: re-announce after re-verify/re-apply (the production analog of a BGP speaker re-advertising on restart); regression asserts the re-announcement POST on the restart path in `TestRouteLeaseLoadValidReapplies`.
3. **Lab wiring: announcer URL missing the `/announce` path** — all announcements were rejected 404 (found via the node's `route_announcer_rejected` event; fixed in the harness).
4. **Lab robustness:** `tar --no-same-owner` for the user-ns wrap (unmapped archive uid), `set -u`-safe evidence dumps when session blocks are skipped, gofmt on `fabric-agent.go`.

These four findings are exactly what the lab exists to catch before any physical pilot: the failures were recorded, root-caused to source, fixed at source and locked with tests — never by weakening a check.

### F.4 CI evidence — the full official-client protocol on the merged head (post-merge addendum)

PR #15 (head `4965acda`) merged to `main` at merge commit `08a3ebbe`; the dedicated branch was deleted — only `main` remains (mandate §51). CI on the exact head, twice green:

| Run | Event | Result |
|---|---|---|
| 48957178816 | push of `v15/zero-relay-data-plane` @ `4965acda` | **success** — build-test (12 steps incl. race + installer lab + guest worker suite), scale-lab, v9-lab, v15-lab |
| 48959592014 | pull_request #15 @ `4965acda` | **success** — same four jobs |

The `v15-lab` job (real-root runner, official Ookla CLI 1.2.0.84 sha256-pinned, non-publishing) executed the FULL acceptance protocol — **V15 ZERO-RELAY ANYCAST LAB: ALL CHECKS PASS**:

- **S1**: 3 workers ENROLLED (durable consent), each holding a VERIFIED signed lease, VIP 198.51.100.100/32 applied locally; fabric accepted 3/3 signature-verified announcements; ECMP route with 3 weighted nexthops.
- **A0** single-path baseline: official session EXIT=0.
- **D1 attempt 1** (first session, no retries needed): EXIT=0, **82962.7 Mbps DL / 61590.6 Mbps UL**, persisted=false — **>= 2 workers contributed BOTH DL and UL payload DIRECTLY in ONE session**.
- **100% attribution** (mandate §41): node DL sum 44,736 MB vs client 44,496 MB (**100.5%**); node UL sum 91,264 MB vs client 91,183 MB (**100.1%**).
- **NO-TRANSIT** (mandate §42 bound): every worker's NIC bytes bounded by its own serving share (w1 23928.5/23840.0 MB, w2 77519.5/77440.0 MB, w3 34748.9/34720.0 MB) — no node carried another node's payload.
- **L1 loss-channel coherence**: the single UDP loss flow landed on ONE worker; every LOSS datagram answered by that flow's own worker; no loss figure was synthesized.
- **C1 controller outage**: with the controller DOWN the distributed session still completed (>= 2 workers, both directions); after restart the scheduler renewed the leases automatically (fresh TTL within 100s).
- **F1 worker outage + recovery**: fabric withdrew the dead nexthop without controller involvement; the session survived on the remaining workers; the recovered worker re-applied its durable lease and re-announced.
- **RB rollback**: automatic reduction to a single path; the single-node session served correctly.

This upgrades the sandbox-labeled gaps in F.2 honestly: the session-based acceptance checks are now **PASS_LAB with CI evidence** on the exact merged tree. Nothing here converts PASS_LAB to PASS_REAL: the physical VPS-0/VPS-1 pilot remains operator-gated (§59/§60; §G/§H unchanged).

## G. Physical deployment evidence (VPS-0/VPS-1)

**NOT_RUN — operator-gated.** The physical pilot requires (mandate §59/§60): the operator's routing-fabric arrangement (the current providers are NAT-fronted — V14 §5 Test D live evidence; a provider anycast/BGP-capable arrangement or provider route API must be selected and authorized, §31 approval package), the exact pilot topology/ports/DNS/Ookla-registration review, and explicit authorization. No live host was mutated in this session. VPS-1 official ID 75239 is untouched; the fleet keeps running the V14 `v1.5.0-beta.1` P0 deployment with the V8 ingress distribution labeled INTERMEDIATE (rollback baseline).

## H. Remaining blockers

1. **Provider routing fabric (the decisive external dependency).** The project-side control surface is complete and lab-proven; the physical no-relay path requires a routing fabric that (a) originates/accepts the authorized service prefix and (b) per-flow-hashes connections to the workers. The current two providers cannot (NAT-fronted, verified live in V14). Alternatives and their cost/technical profile belong in the operator approval package (§31).
2. **Official-client full-lab protocol on CI.** The `v15-lab` job added in this session runs it on real-root runners on every push; the run on the merged head is the completion evidence for the S1/A0/D1/L1/C1/F1/RB protocol (this session's sandbox could not forward — honestly recorded in F.2).
3. **Physical pilot authorization** (mandate §59): exact topology, ports, DNS/Ookla implications, downtime, rollback — prepared as the follow-up operator package.

## I. Operator decisions genuinely requiring approval

1. Provider/routing-fabric arrangement for the physical pilot (provider-native anycast, BGP-capable VPS, or provider route API — each a paid/contractual decision, §31; the project must not provision without approval).
2. Whether the shared-VIP serving arrangement needs an Ookla hosting-registration review before the physical pilot (mandate §33 — no identity change is proposed; VPS-1 remains the registered endpoint).
3. Physical pilot go/no-go on VPS-0/VPS-1 (§59/§60) and, only after PASS_REAL, the VPS-2..4 expansion stages (§61).

## J. Verdict

**IMPLEMENTED** (mandate §64 scale):

- Zero-relay control surface: **IMPLEMENTED** — signed leases, automatic capacity-weighted scheduling, fail-closed node application, fabric announcements, health withdrawal/recovery, udp_loss attribution, executor integration, installer/env fail-closed defaults.
- Control-plane machinery: **PASS_LAB** (S1/C1/F1/RB, recorded in F.2; defects found by the lab fixed at source with regression tests).
- Official-client plumbing: **PASS_LAB** (selftest, F.1); official-client distributed-session lab protocol: **PASS_LAB on CI** (v15-lab run 48957178816 on the exact head `4965acda`, ALL CHECKS PASS — session distribution, 100.5%/100.1% attribution, NO-TRANSIT bound, loss-channel coherence, outages, rollback; recorded in F.4).
- Physical VPS pilot: **NOT_RUN** (operator-gated; provider routing arrangement pending).
- Live fleet: unchanged, V14 INTERMEDIATE remains the rollback baseline; no relay was promoted, no acceptance criterion redefined.

Never converted here: PASS_LAB → PASS_REAL, IMPLEMENTED → PASS. The CI lab increment is now RECORDED (F.4, runs 48957178816 + 48959592014, merge commit `08a3ebbe`); the remaining evidence increment is the operator-approved physical pilot (§59).

---

Updated: 2026-12-12 WIB. Commits and CI run IDs on the merged head: see the CURRENT_STATE checkpoint and the PR record on GitHub.
