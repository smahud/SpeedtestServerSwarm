# V67 Execution Report — Native Connection Orchestration Breakthrough, Server-Controlled Distribution, Zero-Relay DL/UL Closure

**Workstream:** V67 (master prompt V67, 2027-01-01)
**Baseline:** `f819b85608bbeff2ec7c28b3b309a634dc9a6be7` (V66 close-out; verified == origin/main at session start, clean tree; CI runs 52998031263 (f819b85) and 52995657340 (3715aa9) both green)
**Branch policy:** main only (operator standing instruction)
**Session environment:** the agent Linux sandbox — **no CAP_NET_ADMIN** (`/dev/net/tun` absent; `unshare -rm` grants mount namespaces only). Root-netns labs (`tests/v53/dsr-lab`, the canonical `tests/web-handoff/run.sh`) are therefore **BLOCKED in this environment**; everything was reproduced through mount-namespace + loopback-alias variants (documented per run).

---

## A. Executive verdict

| Item | State after V67 |
|---|---|
| **Web-handoff 307 mechanism RECONSTRUCTED ON MAIN and REPROVEN** | `3ebb687` — the g3 branch's inert hooks (WebEvent / DelegatedSession / TLSNextProto) + lab cherry-picked precisely (no mass merge, conflicts resolved preserving V63's guid attribution). go build + full httpapi/native suites green on main. |
| **Distributed-measurement PROOF on main baseline (LAB-LOOPBACK class)** | The official web page + engine 3.1.3 (sha256-verified archive) driven by a stock **Chromium**: **one session, one target F-Node (75239), TWO and THREE physical-lane nodes each serving multi-GB DL and UL directly**, dispatcher carries ZERO payload (307-only), the project's own sessioneval judge: **PASS** (combinations 01, 02, 012). The negative control (base, no handoff) correctly **FAILED** (single node). |
| **CLI multi-A hypothesis closed with NEW primary evidence** | Official CLI 1.3.0.102 (hash-pinned): both-addresses-alive → **PIN to first address** (no spread); first address down → **connect-time failover** to second (session completes normally); serving node killed mid-session → **`{"error":"Cannot write"}` — total failure, no re-dial**. Multi-A is availability-only: never distribution, not even mid-session recovery. |
| §7.1 worker qualification corrections | CLOSED — tri-state legs (PASS/FAIL/UNKNOWN), assignment classes with per-class required sets, REAL session load (armed sessions via new `Member.ActiveSessions`), honest UNKNOWNs (direct-client reachability, headroom) that fail closed for native-direct assignments and are never promoted to PASS |
| §7.2 WGR3 retirement correction | CLOSED — retirement now REQUIRES a valid attested relay-SIGN key in the record (version alone is not proof); deferral counted; mixed-version compat preserved |
| §7.3 C12 separation | BUFFER EFFECTIVE VALUE VERIFIED BY READBACK: this kernel clamps the 4 MiB request to **425,984 bytes** (`net.core.rmem_max=212992`) — the V66 fix's real effect on default kernels is 208K→416K + qdisc, and the full 4 MiB needs an operator sysctl (`net.core.rmem_max`). `TestTuneUDPBuffers` now carries the readback as evidence. qdisc/TX separation: NOT_RUN here (needs CAP_NET_ADMIN) — CI v53-dsr-lab remains the authority. |
| §7.4 scale separation | Carried from V66 (CI dedicated runner vs shared sandbox already separated; sandbox failure evidence preserved); nothing regressed |
| §8 official-client testing | CLOSED — `tests/official-cli/run.sh`: the ONE sanctioned CLI runner (mount-ns + hosts pin + results sinkhole + `-s <id>` + hash pin + post-run server-id/ip/persisted verification + full evidence). The V64/V66 incident class is now structurally impossible in any run that uses it. |
| §9 branch reconciliation | All 6 research branches compared: only `g3/web-handoff-307` had unique commits (8); ws-fragment fix was already on main via V63; the 4 mechanism commits reconstructed; the other 5 branches: 0 unique (fully merged). Historical g3 evidence + docs carried into main. |
| G1/G2/G4 | Maintained (full local regression green pre-push; CI on the pushed SHA = next-agent first check) |
| G3 | **STILL FAIL** — but the mechanism gap is now sharply isolated: the WEB engine has a PROVEN, on-main, evaluator-judged native server-controlled endpoint assignment (307); the CLI has none (multi-A now empirically closed as availability-only). Production gating remains: K2–K5 operator decisions + fleet wiring + external-vantage acceptance. |
| Production Beta | **NOT READY** (unchanged; no gate relaxed) |

## B. What was actually achieved toward the CORE objective (§1's "distributed measurement")

**The first on-main, evaluator-judged demonstration that ONE official client session receives payload directly from multiple nodes with the server in control — for the web engine family, in both directions:**

| Run (LAB-LOOPBACK, one machine, Chromium 153, commit recorded per run.json) | Client result | VPS-1 DL/UL MB | VPS-0 DL/UL MB | VPS-2 DL/UL MB | Evaluator |
|---|---|---|---|---|---|
| chromium-01 | 4558.8 / 3597.7 Mbps | 4016.5 / 3390.8 | 3957.1 / 3372.5 | 0 / 0 | **PASS** (100.4/100.6%) |
| chromium-02-r2 | 4247.4 / 3409.9 Mbps | 0 / 0 (307-only) | 3877.2 / 3197.8 | 3863.3 / 3213.4 | **PASS** (100.4/100.6%) |
| chromium-012-r3 | 4405.3 / 1455.5 Mbps | 31094.2 / 50521.1 | 2757.0 / 925.0 | 2697.6 / 916.5 | **PASS** (100.4/100.4%) |
| chromium-base (control) | 4004.0 / 2511.6 Mbps | 7363.1 / 4554.1 | 0 / 0 | 0 / 0 | **FAILED** (single node — correct) |
| netgauge-01 (native lane) | 33270 / 18761 Mbps | 41620 / 23598 | 0 / 0 | 0 / 0 | FAILED (expected: native lane is never handed off) |

Honest scope notes: (1) LAB-LOOPBACK class — one machine, no WAN emulator, no physical separation (the canonical multi-machine evidence is the g3 branch's; the loopback lab reproduces the MECHANISM from main); (2) at loopback speed the engine aborts most upload streams it opens — node metrics count moved bytes while the client's result counts what it kept (the canonical WAN-capped lab does not show this spread); (3) `between nodes MB = 0.00` in every run — **no payload ever crossed a node**; the dispatcher's own byte counters stay at control-request sizes.

**Cross-engine (the V66 Part 10 item, closed this session):** Chromium PASS · **Firefox 155 PASS (DL and UL both split)** · Edge: DL split, UL single-node on WebSocket (judge FAILED correctly — engine rule, matches g3) · Mobile: DL split, no upload stage · WebKit: BLOCKED in this sandbox (missing system libraries). Full table in V67_DL_BREAKTHROUGH.md.

## C. CLI — new primary evidence (1.3.0.102, binary sha256 84645c4e3daa44787ede1dc8225abcbbbc71b42703634a1dea3bf1bf1b63442f, via the safe entrypoint)

| Experiment | Setup | Result |
|---|---|---|
| singleA2 (sanity) | hosts pins one address | server 66281 @ 127.0.0.2, valid session, persisted=false — the entrypoint's full loop works |
| multiA-both-alive | hosts carries BOTH 127.0.0.2 and 127.0.0.3 for the target | client reports ip **127.0.0.2** — **pin to the FIRST address, no spread** |
| multiA-failover2 | first address's daemon down | client connects to **127.0.0.3**, session completes normally (15676/9513 Mbps) — **connect-time failover works** |
| multiA-midsession-kill | serving daemon killed ~9 s in | **`{"error":"Cannot write"}` — total failure; NO re-dial, NO re-resolution** |

Conclusion (scoped to CLI 1.3.0.102, hosts-file multi-A): multi-A is an **availability** mechanism only — it can never distribute one session, and it cannot even recover a session whose pinned endpoint dies mid-flight. This upgrades the register's binary-analysis-derived conclusion to empirical session-level proof. The five-question §4.1 frame (selected server vs initializing server vs payload endpoint vs parallel endpoint vs validating endpoint) is answered for the CLI: all five are the SAME pinned address for the whole session, with connect-time failover as the only degree of freedom.

## D. Code changed this session (all on main)

| Commit | Content |
|---|---|
| `3ebb687` | g3 mechanism reconstruction: httpapi hooks (webevent.go, respond.go merged with V63 guid attribution, httpapi.go), native TLSNextProto + mux/server wiring, tests (webevent, tlsnextproto, parity), the full `tests/web-handoff/` lab, design doc, all-client matrix, operator addendum, historical g3 evidence |
| `c9434dd` | §7.1 workerqual tri-state rewrite (+ `Member.ActiveSessions/ActiveSessionsAt` populated from the heartbeat's armed-session reports), §7.2 WGR3-ready retirement (`wgr3Ready`, deferred counter + admin surface), 6 new qualification tests, corrected retirement-floor test, dynamic-eligibility test updated to corrected semantics |
| (this commit) | §8 entrypoint `tests/official-cli/` (+ lab.env.example), loopback web-handoff lab (run-loopback.sh, stub/web loopback variants), netgauge.py client-IP env, evidence dirs (web-handoff-loopback + official-cli), §7.3 buffer readback in TestTuneUDPBuffers |

## E. Honest not-done list

- Mobile / Firefox / WebKit loopback rows: in flight at report time if not in §B (the harness is committed; runs are one command).
- qdisc vs buffer separation (7.3): NOT_RUN in this environment (needs CAP_NET_ADMIN) — readback + unit evidence landed; CI v53-dsr-lab stays authoritative.
- C-3′ real-fleet re-acceptance, VPSxxx prerequisites, K2–K5: operator-gated, unchanged.
- The web-handoff mechanism remains UNWIRED in the product daemon (hooks nil by default — deliberate: wiring is K2–K5 gated; the labnode is the reference implementation).
- No fleet node was touched; no PASS_REAL claimed; evaluator untouched.

## F. CI verification (post-push)

| Commit | CI run | Result |
|---|---|---|
| `3ebb687` / `c9434dd` / `bd64673` / `a5cff5a` (pushed together as `f819b85..a5cff5a`) | **53026675567 on `a5cff5a`** | **ALL JOBS GREEN (verified 2027-01-01): build-test SUCCESS · scale-lab SUCCESS (WG matrix) · v53-dsr-lab SUCCESS** |

Local pre-push regression: gofmt clean · `go build ./...` clean · `go test ./...` 18/18 packages PASS · `-race` PASS on control/native/httpapi.

## G. Deliverables

`V67_EXECUTION.md` (this file), `V67_PROTOCOL_DISCOVERY.md`, `V67_DL_BREAKTHROUGH.md`, `V67_UL_BREAKTHROUGH.md`, `V67_WORKER_QUALIFICATION.md`, `V67_WGR3_SECURITY_CORRECTION.md`, `V67_OFFICIAL_CLIENT_TESTING.md`, `V67_REQUIREMENT_TRACEABILITY.md`, evidence in `report/evidence/v67/` (web-handoff-loopback/, official-cli/), updated register `docs/research/v67-protocol-research-register.md`, CURRENT_STATE checkpoint.
