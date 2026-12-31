# V66 — Independent Upload (UL) Research: Per-Family Statuses

**Workstream:** V66 Part 8 (independent UL breakthrough)
**Standing rule honored:** NO universal TECHNICAL NO-GO; statuses are per client family, per transport, per stage; no payload relay was used or proposed as a shortcut.
**Acceptance definition (Part 8.6, 11 conditions) — unchanged and unreduced.**

---

## 1. Status matrix (after V66)

| Client family | UL status | What V66 added | Blocker (specific) |
|---|---|---|---|
| **CLI (official 1.2.0.84/1.3.0.102)** | `NOT_SOLVED` — mechanism absent client-side; the C-3′ UL path (UL transits the ingress) remains a RESEARCH-ONLY asymmetry, never counted as contribution | H-66-1: the UDP loss plane is un-steered and client-derived — newly relevant to any future UL-lane design (UL connection formation unchanged: client opens UL sockets to the SAME pinned endpoint) | client-side: no endpoint-delegation vocabulary in the analyzed engines (51-case emission catalog: zero address-bearing fields); UL connection set decided by the client |
| **Web (engine 3.1.3)** | `PASS_LAB (reference mechanism)` — 307 handoff on `g3/web-handoff-307` remains the only proven server-controlled next-connection opener | NOT_RETESTED this session (no browser environment in sandbox); evidence preserved; K2–K5 operator decisions pending | K2–K5 (operator) + cross-engine re-verification (Chromium/Firefox/WebKit/Edge/mobile) |
| **Android (official app)** | `BLOCKED_TEST_VANTAGE` | offline re-verification of the delegation-reachability doc (`docs/research/mobile-clients-delegation-reachability.md`): no new runtime evidence without authorized devices/API access | authorized device/emulator + API-key class access (operator) |
| **iOS (official app)** | `BLOCKED_TEST_VANTAGE` | same | same |
| **Desktop (official)** | `NOT_VERIFIED` | no lawful distribution channel exercised this session | obtainable official desktop client + isolated test environment |

## 2. What was actually done for UL this session (honest list)

1. **Loss-channel ownership (H-66-1)** — new knowledge directly adjacent to UL: the client's liveness/loss probes and the UL data plane take different ownership than the DL plane. Any future UL breakthrough must account for the client-side derivation of the loss metric (the UL lane's socket ownership would move the probe's round-trip path).
2. **P0-04 qualification matrix** — the UL axis is now an explicit, honestly-recorded cell: **no worker is UL-qualified today** because worker-side UL serving authority requires a client-side steering mechanism that is not yet proven. This is recorded PER-PAIR in the qualification verdict (reason string names the exact gap), NOT as a universal no-go: the moment a family-specific mechanism is proven, the leg flips for that family only.
3. **Web 307 reference preserved** (Part 10): the branch, its evidence, and its reconciliation checklist (engine × direction × HTTP/2 × WebSocket fragmentation × origin/method semantics) are untouched. The 307 mechanism remains the ONLY proven server-controlled connection handoff in any family.
4. No UL acceptance was claimed; no UL session was run; the 11-condition bar was not relaxed.

## 3. Why the CLI UL asymmetry is not "solved" by C-3′ (re-stated with the V66 precision)

The C-3′ lease gives workers DL serving authority via ingress TCP steering (IPVS per-connection) — the client's DL sockets are steered to workers, workers serve with DSR. The client's UL sockets terminate at the address the client pinned (the ingress). Today UL payload therefore transits the ingress — which is a transit, and the zero-relay final form does not accept it. That is why UL-eligibility in the qualification matrix fails closed with the exact reason recorded. No evaluator, gate, or accounting was bent to make this look better.

## 4. Next concrete research steps (ranked, no shortcuts)

1. **Web family (highest leverage):** re-run the 307 handoff matrix in an isolated environment across Chromium/Firefox/WebKit/Edge + mobile browsers, DL and UL both, with WebSocket-fragmentation and HTTP/2 variants — the ONLY family with a proven native handoff. Requires an operator-authorized browser test environment (this sandbox has none).
2. **Desktop:** obtain the official desktop client lawfully, run the isolated differential (selection → UL connection formation) to establish whether its engine is CLI-like (pin-first) or web-like (redirectable).
3. **Mobile:** authorized device/emulator capture of session initiation and UL connection scaling (`Upload connection scaling`, `Session GUID`, `Actual socket ownership` — the Part 8.4 list).
4. **CLI:** no re-run of refuted mechanisms without a material new hypothesis; the watch channel stays on client releases > 1.3.0.102.
