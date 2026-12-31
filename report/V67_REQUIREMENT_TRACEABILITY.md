# REQUIREMENT TRACEABILITY — V67

Master prompt V67 (2027-01-01) → implementation, evidence, reports. Statuses: TARGET / IMPLEMENTED / PASS_LAB / PASS_REAL / INTERMEDIATE / INVESTIGATION / NOT_RUN / BLOCKED / WITHDRAWN (repository's classification).

| Mandate item | Status | Implementation / evidence | Report |
|---|---|---|---|
| **§1 core objective** — distributed measurement, not infra | INTERMEDIATE (web engine: PASS_LAB-LOOPBACK on main, evaluator-judged; CLI: mechanism absent, empirically bounded) | 307 web-handoff runs (chromium 01/02/012 PASS, base FAIL control); CLI multi-A experiments | V67_DL_BREAKTHROUGH, V67_UL_BREAKTHROUGH |
| **§2.1** official client unmodified | HELD | stock Chromium/CLI 1.3.0.102 (hash-pinned); archived page+engine sha256-checked; no client patching anywhere | all evidence files |
| **§2.2** zero relay absolute | HELD + PROVEN per run | every loopback run records `between nodes 0.00 MB`; the dispatcher carries no payload (307-only in 02/012); the CLI lab never relayed | V67_DL/UL_BREAKTHROUGH |
| **§2.3/2.4** frozen architecture, ports, properties | HELD | controller/locator/taxonomy untouched; no new ports (8080 everywhere; loopback stub on 8443 is LAB-only, client-side); no OoklaServer.properties change | — |
| **§2.5** locked docs, thresholds | HELD | no threshold/evaluator change; evaluator binary rebuilt from main source, unmodified; locked docs untouched | — |
| **§4.1** five-endpoint question | CLOSED for CLI 1.3.0.102 (empirical) | V67_PROTOCOL_DISCOVERY §1 | ditto |
| **§4.2** hypothesis tree A–E | COMPLETED with evidence per node of the tree | V67_PROTOCOL_DISCOVERY §2 | ditto |
| **§5 P0 DL** | PASS_LAB-LOOPBACK (web engine, 2–3 nodes, evaluator PASS) / mechanism-absent (CLI, empirically closed) | loopback evidence dir | V67_DL_BREAKTHROUGH |
| **§5** C-3′ reference preserved | HELD (hooks inert; CI v53-dsr-lab green at V66 SHA; no CAP_NET_ADMIN here to re-run) | — | V67_DL_BREAKTHROUGH §1 |
| **§6 P0 UL** | PASS_LAB-LOOPBACK (web engine XHR-upload class: both nodes multi-GB UL, evaluator PASS); Edge-class open (WS); CLI closed negative; branch reconciliation done (no blind merge) | loopback evidence + g3 reconstruction commit `3ebb687` | V67_UL_BREAKTHROUGH |
| **§7.1** worker qualification corrections | IMPLEMENTED (tri-state, assignment classes, real session load, honest UNKNOWNs) + 7 new/updated tests | commit `c9434dd` | V67_WORKER_QUALIFICATION |
| **§7.2** WGR3 retirement correction | IMPLEMENTED (WGR3-ready predicate, same-heartbeat retirement, deferral counter) + rewritten test + retained adversarial suite | commit `c9434dd` | V67_WGR3_SECURITY_CORRECTION |
| **§7.3** C12 separation | PARTIAL: buffer effective value verified by readback (425,984 on this kernel — the 4 MiB request is clamped by `net.core.rmem_max`; operator sysctl needed for the full effect); qdisc/TX separation NOT_RUN here (no CAP_NET_ADMIN) — CI authoritative | `TestTuneUDPBuffers` readback | V67_EXECUTION §A |
| **§7.4** scale separation | MAINTAINED from V66 (CI vs sandbox already separated; sandbox failure evidence preserved; no regression) | — | V66 reports carry; unchanged |
| **§8** safe official-client protocol | IMPLEMENTED (9-point wrapper) + 5 runs + refusal path exercised | `tests/official-cli/` | V67_OFFICIAL_CLIENT_TESTING |
| **§9** branch reconciliation | COMPLETED: 6 branches diffed; g3's 8 unique commits reconstructed precisely; other 5 fully merged (0 unique); prior results re-classified | commits `3ebb687` | V67_PROTOCOL_DISCOVERY §3 |
| **§10** control/measurement plane separation | STRENGTHENED (dispatcher = control+307 only; workers = measurement; WG coordination-only untouched) | — | ditto |
| **§11.A** protocol discovery rigor | every candidate has falsifier + reproducible runs (evidence dirs carry run.json with the commit SHA) | — | V67_PROTOCOL_DISCOVERY |
| **§11.B/C** DL/UL acceptance | PASS_LAB-LOOPBACK (web engine; 2–3 nodes, direct payload, byte reconciliation, valid client result, evaluator PASS, negative control FAIL) — NOT PASS_REAL | evidence dirs | V67_DL/UL_BREAKTHROUGH |
| **§11.D** swarm requirements | direction-specific qualification with real session load (§7.1); no hardcoded workers (dynamic registry preserved); WG coordination intact | — | V67_WORKER_QUALIFICATION |
| **§11.E** compatibility order | CLI (closed negative, empirical), Web (PASS_LAB-LOOPBACK + cross-engine rows), Android/iOS (BLOCKED_TEST_VANTAGE), Desktop (NOT_RUN) | — | V67_ALL-CLIENT content in the UL/DL reports |
| **§11.F** regression | gofmt clean; go build; full go test ./... + race on touched packages (pre-push); CI on pushed SHA = next-agent first check | — | V67_EXECUTION §F |
| **§11.G** Production Beta | G3 remains the gate (web-engine mechanism now on main with lab evidence; operator gates K2–K5 + fleet wiring + external vantage remain) — **BETA_READY: NO** | — | V67_EXECUTION §A |
| **§12** agent method (hypothesize → test → negative control → reproduce) | FOLLOWED (base-combination negative control; both-alive/failover/mid-kill experiment triad; confound caught and rerun clean — the port-collision incident is disclosed in §E) | — | V67_EXECUTION |
| **§13** deliverables | 8 reports + evidence dirs + register + CURRENT_STATE (this set) | — | this file |

**Not done (honest):** cross-engine rows beyond edge (mobile/firefox/webkit in flight at write time — their harness is committed and the evidence dir will carry them); qdisc separation (CAP_NET_ADMIN); any PASS_REAL (operator-gated).
