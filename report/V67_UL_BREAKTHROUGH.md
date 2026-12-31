# V67 UL Breakthrough — Independent Upload Distribution

**Workstream:** V67 §6 (P0: UL independent distribution breakthrough)
**Rule held:** UL researched independently of DL; no assumption copied; web 307 re-examined FROM BASELINE MAIN; no relay, no threshold change.

---

## 1. The result — UL handoff WORKS for the standard web engine, on main

The session's headline for UL: **the 307 handoff carries UPLOADS as well as downloads** — for the engine family that uploads over XHR (the standard web engine; Chromium/Firefox/WebKit class):

- the browser POSTs the upload to the registered endpoint;
- on HTTP/2 the dispatcher's 307 is emitted BEFORE the body arrives (per-stream receive window bounds what is already in flight; RFC 9113 §8.1 ordering);
- the browser re-issues method+body to the payload node — the upload body flows client→worker DIRECTLY;
- per-UUID `ul_done` accounting at the worker; the dispatcher carries no body.

Loopback rows (evidence `report/evidence/v67/web-handoff-loopback/`):

| Run | UL per node (MB) | Judge |
|---|---|---|
| chromium-01 | VPS-1 3390.8 + VPS-0 3372.5 | **PASS** (UL attribution 100.6%) |
| chromium-02-r2 | VPS-0 3197.8 + VPS-2 3213.4 | **PASS** (100.6%) |
| chromium-012-r3 | VPS-1 50521.1 + VPS-0 925.0 + VPS-2 916.5 | **PASS** (100.4%) |
| firefox-01 (clean rerun) | VPS-1 1262.6 + VPS-0 1271.3 | **PASS** (101.4%) — the GECKO engine follows the 307 upload handoff too |

(The 012 row's lopsided node totals are the engine's abort behavior at loopback speed — see the honest-limitations section of V67_DL_BREAKTHROUGH.md; the client's own result and the evaluator's attribution are the gates.)

Cross-engine UL summary (loopback, combo 01): Chromium PASS · **Firefox PASS** · Edge single-node (WS rule, judge FAILED correctly) · Mobile no upload stage · WebKit BLOCKED in this sandbox.

## 2. The Edge exception — reproduced from main, and what it means

**Edge-class engines upload over WebSocket, and browsers do not follow redirects on a WS upgrade.** The `edge-01` run (Edge UA on the same engine): DL split correctly (VPS-1 6050 MB DL), UL single-node (VPS-1 1244 MB, VPS-0 zero) → the evaluator FAILED the UL side, correctly.

This was the g3 branch's finding; this session reproduced it from the main baseline. **The UL gap for Edge-class engines is a genuine open research item**, not a closed door:

- candidate mechanisms (all untested, all falsifiable): (a) engine-level: does the WS connect attempt honor an HTTP redirect at upgrade time on any engine? (b) server-side: a WS-capable assignment surface (the engine chooses its WS URL from the page's config — platform-config-gated, K-series); (c) hybrid: serve Edge-class UL on the chosen node without handoff while DL splits (a per-family assignment matrix — the qualification's client-family axis exists for exactly this).
- falsifier: the cross-engine WS upgrade-behavior matrix (needs the canonical multi-machine lab or operator-controlled browsers).

## 3. The CLI's UL — unchanged and now empirically bounded

The CLI UL remains mechanism-absent (the 51-case emission surface has no address-bearing field; the UL stream terminates at the pinned endpoint). This session ADDED the empirical bound: even with two A records present, the pinned-address death mid-session kills the session (`Cannot write`) — so no DNS-based UL distribution and no mid-session re-assignment exists for CLI 1.3.0.102. The C-3′ UL ingress-transit remains a research-only asymmetry that is never counted as contribution (contract).

## 4. Web 307 branch reconciliation (§6's mandate) — done

- The 8 unique commits were audited (not blind-merged): the WS-fragment fix was ALREADY on main since V63; the mechanism commits (hooks + lab + evidence + docs) were reconstructed precisely (`3ebb687`), with the respond.go/httpapi.go conflicts resolved to preserve BOTH V63's guid attribution and the g3 return values.
- The lab now runs from the main baseline (this session's loopback variant + the canonical root/netns lab unchanged).
- K2–K5 remain operator decisions; the mechanism evidence for them is now on main and reproducible by the next agent with one command.

## 5. Mobile

The archived official page on a phone UA has no upload stage at all (documented in the canonical lab; the engine's phone rule) — mobile UL research remains BLOCKED_TEST_VANTAGE at the runtime level. The loopback mobile run's DL-side behavior is in the evidence dir.

## 6. UL acceptance bar (unchanged, restated)

The 11-condition UL bar (unmodified client; one session; ≥2 physical nodes; independent actual UL bytes; canonical floor; no mandatory transit; no measurement relay; UPLOAD_STATS coherence; authentic loss/latency; normal completion; independently verifiable evidence) is MET by the loopback rows for the web-CLI-family engines **at LAB-LOOPBACK class only** — web families at PASS_REAL require K2–K5 + fleet wiring + external vantage, exactly as the DL report states.
