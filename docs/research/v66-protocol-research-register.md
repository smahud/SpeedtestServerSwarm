# V66 Protocol Research Register

**Workstream:** V66 Parts 7/8 (active protocol discovery + independent UL research)
**Baseline:** `c9b698f` (V65 close-out, 2026-12-31)
**Supersedes for V66+:** `v65-protocol-research-register.md` (kept unchanged as the V65 record; every V65 verdict carries forward unless amended here)
**Scope:** one canonical record per mechanism/finding; scope-bound verdicts only (version/transport/stage); no universal impossibility claims; no refuted mechanism re-run without a material new hypothesis.

---

## A. Carried-forward state (from V65, unchanged)

Sections A–E of the V65 register remain canonical: established client behavior (CLI 1.2.0.84/1.3.0.102, web engine 3.1.3), the mechanism verdict table (B), the CLI UL no-mechanism finding scoped to the analyzed engines (C), watch status (D), and the honest conclusion (E). V66 amendments below.

## B. V66 records

### H-66-1 — Loss-channel ownership and the client-derived `packetLoss` (PROVEN, PASS_LAB)

- **Client/Version:** official CLI 1.2.0.84 (mechanism is protocol-descendant-level for the NetGauge family).
- **Transport:** UDP (INITPLOSS/PLOSS probe lane) alongside the TCP measurement lane.
- **Stage:** session init / liveness probes (before and around payload).
- **Claim:** `packetLoss` is computed by the CLIENT as (loss-channel round-trips with no completed RECV) / (round-trips with completed RECV); the server's own loss accounting is invisible to the reported number. In the C-3′ architecture the loss lane is NOT IPVS-steered (the service is TCP-only) — the loss plane terminates on the ingress daemon while the payload plane is steered: the two planes take different paths through the ingress.
- **Evidence:** exact-fraction derivation over three controlled instrumented runs (1/30, 1/300, 10/267 — matching 3.333…%, 0.333…%, 3.745318352059925% exactly); V65 CI daemon capture showing all phase-1 datagrams received and all RECV writes "ok" while the client reported 21%. Artifacts: `report/evidence/v66/c12-local-lab/`, analysis in `report/V66_DL_BASELINE_AND_REGRESSION.md`.
- **Consequences:** (1) loss-metric regression triage must look at reply-path queueing (fixed: 4 MiB socket buffers + lab qdisc); (2) any future multi-node loss-metric work must treat the loss plane as separate and un-steered; (3) a worker-side loss contribution cannot reuse ingress loss-plane assumptions.
- **Status:** PROVEN (lab class). Watch: none required.

### H-66-2 — Multi-A zones are legitimate but never serving-eligible for C-3′ (IMPLEMENTED + PROVEN at the observation layer)

- **Stage:** discovery/selection/resolution.
- **Claim:** a round-robined zone (multiple A records, vantages returning the same set in different order) is NOT split-horizon; but the client pins the first record of ITS resolver order, which the controller cannot predict — so a MultiA target is never serving-eligible for steering. Set-based consensus across vantages is the correct comparison; different SETS remain split-horizon.
- **Evidence:** client pin-first behavior established in V59/V60 (carried forward); V66 adds the controller-side set-consensus + `MultiA`/`DnsAllIPv4` record fields + hard serving gate (unit-proven).
- **Status:** IMPLEMENTED (target identity layer).

### H-66-3 — Worker capability evidence must be measured, direction-specific and fresh (IMPLEMENTED)

- **Stage:** worker admission / serving authorization.
- **Claim:** membership+health+reachability ("online") is never sufficient evidence of serving capability; qualification is five-axis (TARGET × WORKER × DIRECTION × CLIENT_FAMILY × TRANSPORT) with separated legs; capability evidence older than ~300 s never qualifies a worker.
- **Evidence:** `internal/control/workerqual.go` + negative tests (bare/stale/conflict/draining members refused).
- **Status:** IMPLEMENTED.

### R-66-1 — Scale-lab Mbps regression is runner-bound (ROOT-CAUSED, PASS_INFRA)

- **Claim:** the 100-node lab throughput drop (14.8–28.2% across CI runs; 27.5% in the V65 run the mandate quotes) is CI-runner resource contention, not serving-path degradation; the portable measure (server CPU-ms/MB) stays within the 5% gate in every recorded run; the drop is larger with the WG overlay OFF than ON.
- **Evidence:** paired CI JSONs (`report/2026-12-05-scale-lab-f23.json` wg-off vs `report/2026-12-31-scale-wg-100.json` wg-on); local shared-sandbox reproduction scaling as the contention model predicts. Analysis: `report/V66_REAL_FLEET_ACCEPTANCE.md` §2.
- **Status:** ROOT-CAUSED; no code change indicated.

### R-66-2 — WG connected fraction <100% is designed lazy connectivity (ROOT-CAUSED)

- **Claim:** `Connected` = handshake within 3 min; keepalive (25 s) only for active peers; idle peers pruned to zero datagrams — a converged-then-idle fleet's measured fraction decays toward the active subset (93–98.3% observed). Not a connectivity failure; paths re-handshake on demand.
- **Evidence:** `pruneIdleKeepalives` semantics + `TestRelayFailoverAndReplacement`; CI JSONs.
- **Status:** ROOT-CAUSED; by design.

## C. Open hypotheses (active watch — each with its falsifier)

| ID | Hypothesis | Falsifier / next step | Owner gate |
|---|---|---|---|
| OH-1 | A client family exists (web-first candidate) whose engine natively follows a server-controlled connection opener for the NEXT measurement connection (307-class), making server-side worker assignment possible WITHOUT any relay | cross-engine reconciliation matrix on an authorized browser environment (Chromium/Firefox/WebKit/Edge/mobile; DL+UL; WS fragmentation; HTTP/2) | operator (K2–K5) + test vantage |
| OH-2 | Official mobile engines expose session/connection vocabulary distinct from CLI (multi-server, endpoint selection, UL scaling) | authorized device/emulator capture | operator (test vantage) |
| OH-3 | A client > 1.3.0.102 changes endpoint-pinning or adds address-bearing emissions | periodic authorized listing/CLI watch during any fleet touch | watch |
| OH-4 | A desktop engine is web-like (redirectable) rather than CLI-like (pin-first) | lawful acquisition + isolated differential | operator |

## D. Refuted/rejected — no change from V65 (do not re-run without a material new hypothesis)

In-protocol referral (CLI emission surface), MPTCP, DNS multi-A per-session split, HTTP redirect on the CLI NetGauge lane, server-side delegation metadata; contract-banned: ingress payload relay, C-3′ UL transit counting, PONG-delay steering, shared-VIP resurrection, evaluator/threshold edits.

## E. V66 session watch items for the next agent

1. **CI on the pushed V66 SHA** — all jobs green, especially `v53-dsr-lab` C12 (the regression fix) and the WG scale matrix (V65 precedent: CI #975 required verification).
2. New client > 1.3.0.102 — not observed; re-check at the next authorized fleet touch.
3. The `--progress` incident class: every local mapping experiment MUST carry the `unshare` hosts-override wrapper, and the run must be aborted if the resolved server ID is not the pinned lab target (`V66_EXECUTION.md` §B).
4. Part 10 reconciliation checklist remains open (browser environment required).
