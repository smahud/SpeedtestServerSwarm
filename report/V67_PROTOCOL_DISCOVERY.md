# V67 Protocol Discovery — Reverse Engineering, Hypothesis Tree, Evidence

**Workstream:** V67 §4/§5/§6 (the core investigation)
**Method:** every claim below carries its falsification condition and evidence pointer. No conclusion is stated beyond its evidence class. Prior results were re-classified per §9 (VALIDATED / REPRODUCED / PARTIALLY VALIDATED / SUPERSEDED / FALSIFIED / NOT REPRODUCED) where this session touched them.

---

## 1. The five-endpoint question (§4.1) — answered for the CLI

The mandate asked whether these five are always identical: (1) the server the client SELECTS, (2) the server that INITIALIZES measurement, (3) the endpoint used for PAYLOAD, (4) endpoints usable for PARALLEL connections, (5) the endpoint that VALIDATES the result.

**CLI 1.3.0.102 (empirical, this session, evidence `report/evidence/v67/official-cli/`):**
- Selection (1) = platform list + `-s <id>`; the borrowed identity resolves via /etc/hosts.
- Initialization (2) = the pinned address (127.0.0.2 with multi-A present — `multiA-both-alive`).
- Payload (3) = the same pinned address (the client's own JSON reports `server.ip`).
- Parallel endpoints (4) = NONE: all ~34 measurement connections go to the pinned address; the second A record is never used while the first is alive.
- Validation (5) = the same session's counters over those connections; the result POST goes to the (sinkholed) platform domain — it never depends on a second endpoint.
- The ONLY degree of freedom: connect-time failover to the next A record when the first refuses the connection (`multiA-failover2`), and even that evaporates once a session is under way (`multiA-midsession-kill` → `Cannot write`).

**Falsification condition for the whole block:** a CLI version that re-resolves or re-dials mid-session, or spreads connections across A records. Watch: new CLI releases.

## 2. Hypothesis tree (§4.2) — tested this session

### A. DNS-based mechanisms
- **A1 multi-A distribution**: FALSIFIED for CLI 1.3.0.102 (empirically, this session — pin-first; see §1). Already carried for web engine 3.1.3 (client-side RR is platform-config-gated, not server-controlled).
- **A2 multi-A connect-time failover**: VALIDATED (CLI, empirical). Class: availability, not split. Useful operationally (a worker's outage at connect time is survivable) — but it can never satisfy G3's multi-node requirement.
- **A3 mid-session recovery via multi-A**: FALSIFIED for CLI 1.3.0.102 (empirical: total failure on serving-node death mid-session).
- **A4 address ordering / TTL / cache invalidation / family selection**: not re-run this session (no new hypothesis); the pin-first result bounds all of them — ordering only changes WHICH single address wins.

### B. Native protocol mechanisms
- **B1 in-protocol endpoint referral**: remains REFUTED for the CLI emission surface (51-case catalog; unchanged). The loss-channel ownership finding (H-66-1) added the last known lane's semantics; no address-bearing field exists in any emission.
- **B2 session-init server-issued connection info**: same evidence class — no such field; not re-run.
- **B3 reconnect/connection expansion**: partially answered by A3 (no mid-session re-dial). The CLI's per-connect retry budget (6, pending-status only) was already documented for 1.3.0's dial path; this session's kill test confirms the budget does not re-enter once the session is established.

### C. HTTP/WebSocket mechanisms — **the session's positive result**
- **C1 web 307 handoff**: REPRODUCED FROM MAIN BASELINE (LAB-LOOPBACK, this session): dispatcher 307s GET /download and POST /upload per measurement request; the browser re-issues method+body to the payload node; cross-origin (`Origin: null`) is reflected ONLY for delegated session UUIDs; per-UUID accounting feeds the evaluator. Chromium: 2-node and 3-node splits, DL AND UL, evaluator PASS; negative control (base) correctly FAILS. Between-node payload: 0.00 MB.
- **C2 Edge/WS upload**: REPRODUCED FROM MAIN: the Edge engine uploads over WebSocket; browsers do not follow redirects on a WS upgrade → UL stays single-node while DL splits (edge-01 row). **The UL handoff for Edge-class engines needs a WS-capable mechanism — an open research item** (see V67_UL_BREAKTHROUGH.md).
- **C3 mobile page behavior**: the archived page on a phone UA has no server picker and no upload stage (documented in the canonical lab); the DL side follows the same engine rules (mobile run row in the evidence dir).
- **C4 HTTP/2 307-before-body**: the dispatcher's per-stream receive window bounds what can leak before the redirect is seen (labnode `-window`); on HTTP/2 the browser sends the upload body AFTER the 307 per RFC 9113 §8.1 ordering — the lab's design premise, now exercised on main.

### D. Network-level mechanisms
- **D1 direct client→worker reachability**: the loopback lab cannot evidence real-WAN reachability; the qualification's `direct_client_reachability` leg is honestly UNKNOWN until a fleet mechanism carries an evidence channel (7.1 correction).
- **D2 shared-port TCP/UDP**: unchanged (C-3′ evidence; loss plane un-steered per H-66-1).

### E. Server-side coordination
- **E1 target-as-coordinator**: the dispatcher's delegation map (UUID → payload nodes) + per-UUID accounting is the proven shape (C1). The lab's metadata channel is plain HTTP; the product form is the signed swarm channel (already exists — the qualification matrix's native-direct class is what will consume it).
- **E2 worker exit under capacity pressure**: not re-tested this session (needs the WAN-capped canonical lab); recorded in the design doc's slices.

## 3. Re-classification of prior results (§9)

| Prior result | Class after V67 |
|---|---|
| g3 web 307 three-browser PASS (12/12, WAN-capped, multi-machine) | VALIDATED (historical; branch) + REPRODUCED (mechanism level, main baseline, loopback — this session) |
| g3 Edge UL single-node (WS) | REPRODUCED (main baseline, loopback — this session) |
| WS-fragment single-message accounting (Edge 2.4× fix) | VALIDATED — already on main since V63 (re-verified: ws_fragment_test green in this session's full suite) |
| CLI pin-first (binary analysis) | VALIDATED AND EXTENDED to empirical session-level proof (hosts multi-A) |
| CLI 1.3.0 address-consideration=1 (dial-path RE) | CONSISTENT with A1/A2 empirical results (not directly re-derived) |
| C-3′ lab greens (C01/C12/C02/C012) | UNTOUCHED this session (no CAP_NET_ADMIN here); CI v53-dsr-lab green at V66 SHA; unchanged on main by construction (hooks inert) |
| V66 qualification 12-leg matrix | SUPERSEDED by the corrected tri-state + assignment-class model (7.1) |
| V66 WGR2 retirement-by-version | SUPERSEDED by WGR3-ready retirement (7.2) |

## 4. What remains genuinely open (with falsifiers)

1. **Edge-class WS UL handoff** — hypothesis: a WS-capable handoff (e.g. the engine accepting a redirect at UPGRADE time on some engines, or a WS-level re-connect hint) — falsifier: a cross-engine WS upgrade-behavior matrix (needs the canonical lab or browsers under operator-authorized control).
2. **Client > 1.3.0.102** — same watch as before.
3. **Mobile engines' real runtime vocabulary** — BLOCKED_TEST_VANTAGE (unchanged).
4. **Web engine on the REAL platform config (D5/D6)** — the loopback lab uses the archived config; the production auto-mode RR is platform-gated (K-series) — unchanged.

## 5. Evidence index

- `report/evidence/v67/web-handoff-loopback/` — the loopback runs (chromium-01/02/012 incl. r2/r3, base, edge, netgauge; each with summary.json, evaluator.json, node metrics, client.json, stub log, run.json carrying the commit SHA).
- `report/evidence/v67/official-cli/` — the four CLI experiments + sanity, each with command, binary hash, hosts file, stdout JSON, meta (verdict + notes).
- `report/evidence/g3-web-handoff-2026-12-31/` — the canonical multi-machine historical evidence (carried to main this session).
