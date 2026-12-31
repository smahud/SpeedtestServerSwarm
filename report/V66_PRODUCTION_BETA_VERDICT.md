# V66 — Production Beta Verdict

**Workstream:** V66 final directive leg 7 (REAL-FLEET ACCEPTANCE → PRODUCTION BETA)
**Verdict: NOT READY. No gate was relaxed; no evaluator or threshold was touched.**

---

## 1. Gate state after V66

| Gate | State | Basis |
|---|---|---|
| G1 (repository/build) | PASS (in-session: gofmt clean, `go build ./...` clean, unit suites green) — CI on the pushed SHA is the authoritative confirmation (next agent's first check) | this session |
| G2 (unit/integration/e2e/race) | PASS locally on the packages touched (`targetid`, `control`, `executor`, `swarm`, `wgtunnel`, `cmd/...`); full `go test ./...` + race run before push; CI authoritative | this session |
| **G3 (multi-node real measurement)** | **FAIL — unchanged.** DL: blocked-external (VPSxxx prerequisite) and no external-vantage acceptance this session; UL: client-side mechanism absent. The Level-2 gap (native connection assignment the official client actually obeys) remains THE blocker. The only proven native handoff remains the web-engine 307 reference (browser-only, K2–K5 operator-gated). | V59–V66 corpus |
| G4 (zero-relay/contract) | PASS — untouched; the C-3′ research posture is now ENFORCED (P0-05: production refuses `STS_C3_ENABLED=1` without `STS_C3_RESEARCH=1`); UL ingress-transit remains research-only and is never counted | this session |
| G5 (scale) | PASS per CI evidence (convergence/recovery/locator + WG matrix within targets; CPU-ms/MB within the 5% gate at 3/10/50/100 nodes) with the Part-13 root-cause recorded (Mbps deltas are runner-relative) | CI + this session's analysis |
| G6 (fleet live) | NOT_VERIFIED — no live fleet touch this session; historical snapshots are not live proof | honest |

## 2. What V66 moved toward readiness (and what it deliberately did not)

**Moved:**
- The C12 regression that broke the CI DL gate is root-caused and fixed (product code + lab) — the DL lab baseline is restored to the V64 band.
- Infrastructure P0-01..P0-06 closed: worker TTL honesty, explicit target-node validation, multi-address DNS safety, the five-axis worker qualification, production transport enforcement, executor ownership/reconciliation.
- WGR3 security closure (Part 12.1/12.3/12.5 new tests; 12.2/12.4 verified).
- Scale findings root-caused with evidence (runner contention + designed lazy connectivity).

**Deliberately not moved:**
- G3's blockers are EXTERNAL (operator decisions K2–K5, VPSxxx host, authorized mobile/desktop test vantage) or require a CLIENT-SIDE mechanism discovery that does not exist in any analyzed engine today. Nothing in this session pretends otherwise: no acceptance was claimed, no fleet node was touched, no evaluator was bent.

## 3. The honest path to Production Beta (unchanged, now with V66 precision)

1. CI green on the pushed V66 SHA (all jobs, especially `v53-dsr-lab` C12).
2. Operator: external test vantage window → re-run the C01/C12/C02/C012 matrix against VPS1/VPS2 from the external sandbox (PASS_REAL attempts; honest failures allowed).
3. Operator: K2–K5 decisions on the web handoff; if green-lit, the cross-engine reconciliation matrix (this session could not advance it — no browser environment).
4. A signed release vehicle with full pre-deployment verification (Part 15.1 list) and rolling deployment preserving NodeID/WG keys/membership.
5. UL: no path exists without either a family-specific mechanism discovery (web-first is the evidence-backed candidate) — the per-family statuses in `V66_UL_INDEPENDENT_RESEARCH.md` are the tracking surface.

## 4. Standing verdict

**BETA_READY: NO.** The single gating item remains G3 (Level-2 native connection assignment), and its resolution requires operator-gated external actions or a genuine client-capability discovery — not code that this repository can add today. Everything V66 could do without relaxing a single gate has been done and verified at its evidence class.
