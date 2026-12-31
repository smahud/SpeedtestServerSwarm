# V66 — Active Protocol Discovery: Lifecycle Stages Before and Around Payload

**Workstream:** V66 Part 7 (ACTIVE protocol discovery)
**Register:** `docs/research/v66-protocol-research-register.md` (this session's additions: H-66-1..H-66-3)
**Discipline:** no conclusion restated from V65 without new evidence; no mechanism called universally impossible; per-version/per-transport/per-stage specificity maintained.

---

## 1. New proven knowledge this session (V66 contributions)

### 1.1 H-66-1 — Loss-channel ownership and the true meaning of `packetLoss` (PROVEN, CLI 1.2.0.84)

**Stage:** session init → capability/liveness probes (INITPLOSS/PLOSS), before and around payload.

**Finding (exact-fraction proof, see `V66_DL_BASELINE_AND_REGRESSION.md` §2.2):**

- `packetLoss` is derived BY THE CLIENT as the fraction of loss-channel round-trips that produced no completed RECV among those that did: three controlled runs matched 1/30, 1/300, 10/267 exactly (3.333…%, 0.333…%, 3.745318352059925%).
- The INITPLOSS/PLOSS UDP exchange is a client-timed probe; the server's accounting of it is invisible to the reported metric.
- In the C-3′ architecture the IPVS steering service is TCP-only — **the UDP loss plane is never steered; it terminates on the ingress daemon.** The TCP and UDP planes of the same session take DIFFERENT paths through the ingress.

**Why it matters:** (a) any multi-node claim involving the loss metric must now treat the loss channel as a separate, un-steered plane with client-side derivation; (b) loss regression triage must look at reply-path queueing, not daemon counters; (c) a future worker-side loss contribution (if ever proven) cannot reuse the ingress's loss plane assumptions.

**Evidence class:** PASS_LAB (instrumented local lab; exact fraction derivation; no fleet dependency).

### 1.2 H-66-2 — Client address pinning under multi-A zones (PROVEN for the DNS observation surface)

**Stage:** discovery → selection → resolution.

**Finding:** the client resolves the chosen hostname ONCE and pins the FIRST A record for the whole session (established V59/V60). V66 added the controller-side consequence: a round-robin zone (multiple A records) is **legitimate** (not split-horizon) — but it is **never serving-eligible for C-3′ steering**, because the controller cannot predict which address the client's resolver order will pin. Implemented as `MultiA`/`DnsAllIPv4` on the target identity with a hard serving gate (P0-03). The DNS observation itself is now set-based: two vantages returning the same set in different order agree; different sets are split-horizon.

**Evidence class:** IMPLEMENTED + unit-proven (test-level); the client-side pin behavior itself was already PROVEN (V59/V60 research, register section A).

### 1.3 H-66-3 — Worker-side capability evidence must be fresh and measured (P0-04 finding)

**Stage:** worker admission → serving authorization.

**Finding (implementation-level, not client protocol):** "member online" is not a proxy for any serving capability. The qualification matrix now requires direction-specific measured capacity evidence inside a freshness window (300 s ≈ 10 missed 30 s heartbeats) and separates membership/classification/health/reachability/measurement/direct-client/provider/TLS/DL-eligibility/UL-eligibility/capacity/session-load as independent recorded legs.

**Evidence class:** IMPLEMENTED (12-leg matrix; negative tests prove each leg fails closed).

## 2. Boundary audit of prior research (mandate §7.1) — reclassification

The V65 register (`docs/research/v65-protocol-research-register.md` §B/§C) remains the canonical verdict set. V66 re-audits the boundary conditions:

| Family of findings | Version-bound | Transport-bound | Stage-bound | Contract | Untested / external |
|---|---|---|---|---|---|
| 51-case emission catalog (zero address-bearing fields) | CLI 1.2.0.84 (+1.3.0 dial-path deltas documented separately) | NetGauge TCP (CLI lane) | P04..completion emission surface | — | web/mobile engines have their OWN emission surfaces (not covered by the catalog) |
| Client pins first A record, no multi-A rotation | CLI 1.2.0.84/1.3.0.102, web engine 3.1.3 | any (resolver behavior) | resolution | — | desktop engines NOT analyzed |
| Happy-Eyeballs dial + retry budget 6, resolver limit 1 | CLI 1.3.0.102 | TCP dial | connection establishment | — | older CLI versions out of scope |
| Web 307 handoff | web engine 3.1.3 (g3 branch evidence) | HTTP(S) | next-connection opening | K2–K5 operator decisions pending | Chromium/Firefox/WebKit/Edge/mobile re-verification NOT_RETESTED this session |
| In-protocol referral refuted | CLI only | NetGauge | all emissions | — | does NOT refute server-controlled mechanisms in other engines |
| UL client-side mechanism absent | CLI (analyzed), web engine (analyzed) | — | UL connection formation | — | Android/iOS/desktop runtime analysis BLOCKED_TEST_VANTAGE (authorized devices/API keys unavailable this session) |
| C-3′ DSR in lab | any client that resolves+connects (kernel-level) | TCP steered, UDP NOT steered (see H-66-1) | data plane | research-only posture enforced (P0-05) | real-fleet PASS_REAL not claimed |

**Restraint rule honored:** no mechanism is called universally impossible; every refutation is scoped to the analyzed engine/version/stage; no refuted mechanism was re-run this session without a material new hypothesis (the only new experiments were the loss-channel derivation — new ground).

## 3. Differential vs the reference server (mandate §7.2) — maintained

The V24/V25 pinned-reference differential (OoklaServer 2.11.5.2, sha256 `f19e5ed2…`) remains the reference baseline; V66 made no protocol-surface changes to the daemon's native lane (the C12 fix changes socket buffer sizing only — behavior-neutral on the wire). The differential ledger stays closed with zero unexplained deltas on the probed surface (V25 conclusion, unchanged).

## 4. Watch channels (unchanged, kept honest)

- New client > 1.3.0.102: not observed this session (no platform listing re-fetch was performed; next agent may re-check the official listing during any authorized fleet touch).
- Platform config surfaces (D5/D6): unchanged — externally gated.
- Web engine auto-mode RR (client-side, platform-config-gated): unchanged.

## 5. Conclusion

V66 produced three substantive protocol-research results (H-66-1 loss-channel ownership with exact client-side formula; H-66-2 multi-A/pin-first DNS semantics closed into a serving gate; H-66-3 worker capability-evidence freshness), closed a CI regression with a root cause that is itself new lifecycle knowledge, and re-audited every prior verdict's boundary conditions without overreach. The Level-2 gap (native connection assignment the client actually obeys) remains open — see the UL/client-compatibility reports for the per-family status.
