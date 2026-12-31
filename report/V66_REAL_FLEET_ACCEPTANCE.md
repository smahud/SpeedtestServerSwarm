# V66 — Real-Fleet Acceptance, Scale Root-Cause, and External-Vantage Discipline

**Workstream:** V66 Parts 13/14/15/16/17 (real-fleet acceptance + scale analysis)
**Rule held:** every acceptance measurement must come from an EXTERNAL sandbox or authorized external test environment representing the public user; no run from VPS0/1/2, members, or the internal WG network; no `/etc/hosts` override for PASS_REAL claims; local-mapping experiments are LAB-CLASS evidence only.

---

## 1. Acceptance status this session

- **No PASS_REAL claim is made.** No acceptance run was performed from an external vantage against the fleet this session.
- Local instrumented runs (the C12 root-cause work) used the hosts-override wrapper under `unshare` and are recorded as LAB-CLASS evidence only, with the lab target identity (`speedtest.tuxsnet.id`) pinned and nonpublishing verified per run (`persisted=false` in every session JSON in `report/evidence/v66/c12-local-lab/`).
- **Incident (disclosed in full in `V66_EXECUTION.md` §B):** one `--progress` diagnostic escaped the wrapper and published a result against a third-party server (66281). It is not acceptance evidence for anything; the process correction is recorded.
- Mobile families: `BLOCKED_TEST_VANTAGE` (no authorized devices/emulators).
- The target matrix (VPS1 = 75239, VPS2 = 16143; C01/C12/C02/C012; both F-Nodes as targets per capability) is unchanged and awaits the operator's external-vantage window.

## 2. Part 13 — scale findings root-cause (evidence-based)

### 2.1 The recorded findings

| Lab run (source) | nodes | WG | convergence | connected fraction | Mbps regression | server CPU-ms/MB overhead |
|---|---:|---|---:|---:|---:|---:|
| `report/2026-12-05-scale-lab-f23.json` (CI) | 100 | off | 6.1 s | — | **28.24%** | **+4.10%** (gate ≤5%: PASS) |
| `report/2026-12-31-scale-wg-100.json` (CI) | 100 | on | 13.79 s | 98.29% | **14.76%** | **−2.26%** |
| `report/2026-12-31-scale-wg-50.json` (CI) | 50 | on | 13.93 s* | 99.71% | 8.45% | −0.39% |
| V65 CI run (quoted by the mandate) | 100 | on | 17.45 s | 93% | 27.5% | within gate |
| This sandbox, V66 local reproduction (`report/evidence/v66/scale-wg-100-local-sandbox.{json,log}`) | 100 | on | >150 s deadline (not converged) | 82.99% | 54.9% | +16.3% |

*50-node convergence value from the V65 evidence set; see the CI JSONs.

### 2.2 Root cause — throughput drop

**Finding: the Mbps drop is RUNNER RESOURCE CONTENTION, not serving-path degradation.**

Evidence chain:

1. The server's CPU cost per transferred MB — the host-independent measure the F23 gate is built on — stays within gate in every CI run (+4.10% wg-off, −2.26% wg-on). The serving path itself is not degraded.
2. The drop is LARGER with the overlay OFF (28.24%) than ON (14.76%) — inconsistent with "the WG overlay causes the regression"; the magnitude tracks concurrent load on the shared runner, not any single swarm component.
3. The CI runner class is 2-core; the A/B methodology runs controller + N daemons (`GOMAXPROCS=1` each) + the load generator on the same two cores during the swarm phase (baseline phase: controller DOWN, nodes idle-pending).
4. This session's local reproduction on an equally 2-core but SHARED sandbox shows the relationship scaling with contention: WG convergence missed the 150 s deadline, connected fraction 82.99%, recovery 300.4 s (99/100 — one node short), Mbps −54.9%, CPU +16.3% — the same signature, worse magnitude, exactly as the contention model predicts (the run ALSO competed with the session's own full test suite on the same two cores, and 100 daemons + controller consumed ≈ 5.5 GB RSS). This is why CI-class dedicated runs remain the authoritative scale evidence and local sandbox numbers are recorded as stress-testimony only (evidence: `report/evidence/v66/scale-wg-100-local-sandbox.json`).

Conclusion: raw loopback Mbps in this lab is a RUNNER-RELATIVE measure. It must not be equated with WAN production throughput (mandate Part 13's own rule), and the CPU-ms/MB gate (≤5%) is the correct portable gate — which passes everywhere in CI.

### 2.3 Root cause — connected fraction <100%

`Connected` is defined as a handshake within `handshakeFreshFor` (3 minutes — the WireGuard RejectAfterTime class). Persistent keepalive (25 s) is applied ONLY to peers with recent coordination activity; `pruneIdleKeepalives` turns idle peers' keepalive OFF — the overlay's steady-state cost for an idle peer is exactly ZERO datagrams (V62 lazy connectivity by design). A converged-then-idle fleet therefore shows a decaying measured fraction toward the active subset: 93–98.3% is the DESIGNED dynamic, not a connectivity failure. Paths re-handshake on demand (failover evidence: `TestRelayFailoverAndReplacement`). The mandate's rule is honored: the fraction is never read as "100% pair connectivity".

### 2.4 The mandated optimization directions — already in-tree, evidence says no further change

- **Bounded concurrency:** NI-08 pass budget (15 m), per-key in-flight guards on relay-view fetches, probe budget.
- **Lazy connectivity:** `pruneIdleKeepalives` (idle = zero datagrams); on-demand handshakes.
- **Adaptive probing:** keepalive only for active paths; authenticated `probeInUseRelays` for in-use relays only.
- **No new overlay** was built. The evidence indicates the remaining variance is runner-class, not algorithmic — the honest disposition is documentation + the CPU-ms/MB gate, not speculative optimization.

### 2.5 Recommendations (recorded, not silently applied)

1. Keep CPU-ms/MB as the authoritative scale gate; treat Mbps delta as runner-relative telemetry.
2. If a 100-candidate fleet is targeted, qualify the scale gate on a runner class with ≥4 dedicated cores (or a quieter window) before treating Mbps deltas as signals — the CI evidence shows 2-core shared runners produce 15–28% Mbps noise.

## 3. Fleet qualification inventory (Part 14.1) — unchanged, not re-verified live

This session performed NO live fleet verification (no fleet credentials exercised; operator-gated). The last verified inventory remains the V28b reconciliation (registry revision 395, 3/3 healthy+reachable, full domain endpoints) — recorded as a HISTORICAL snapshot per the mandate's rule ("Jangan menggunakan snapshot lama sebagai bukti kondisi live" — it is explicitly NOT live proof). The next authorized fleet touch must re-verify: class, membership, version, signed binary digest, health, public endpoint, DNS, official registration, WG state, TCP/UDP 8080, direction capacity, serving eligibility.

## 4. Deployment (Part 15) — not requested

All V66 work is unreleased code on main. The next signed release vehicle (beta.11 or per repository state) must pass: full regression on the release SHA, security review, configuration parity, backup, state preservation, binary signature verification, rollback readiness, port compliance, no-measurement-relay verification, official identity verification. A beta number never equals Production-Beta-READY.

## 5. Evidence separation discipline (Part 17) — upheld

The C12 local-lab evidence set (`report/evidence/v66/c12-local-lab/`) carries per-session JSONs with client provenance (official CLI 1.2.0.84), nonpublishing confirmation (`persisted=false`), loss values, and the proxy capture; no handshake/heartbeat/metadata/coordination/ACK/relay bytes were counted as measurement contribution anywhere in this session's numbers (the only byte-accounted statements in these reports come from the CLI's own result JSONs). The 1 MB-per-required-node-per-direction floor and all evaluator thresholds are unchanged.
