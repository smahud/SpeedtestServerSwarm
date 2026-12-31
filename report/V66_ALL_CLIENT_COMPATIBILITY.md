# V66 — All-Client Compatibility Matrix

**Workstream:** V66 Parts 8/10/16.2 (client-family compatibility)
**Rule honored:** a PASS in one family is never reported as a PASS in another; Web PASS_LAB is not CLI PASS, not mobile PASS, not all-client PASS, not Production-Beta-READY.

---

## 1. Matrix (V66 close-out state)

| Family | DL multi-node | UL multi-node | Server-controlled assignment | V66 delta |
|---|---|---|---|---|
| **CLI 1.2.0.84 / 1.3.0.102** | LAB: C-3′ DSR steering proven in lab (C01/C02/C12/C012 historically green in CI; C12 regression root-caused + fixed this session). REAL FLEET: `BLOCKED_EXTERNAL` (VPSxxx prerequisite) + `BLOCKED_TEST_VANTAGE` for new acceptance runs this session (no external vantage was used for acceptance; local runs are LAB-CLASS only) | `NOT_SOLVED` (mechanism absent client-side; ingress-transit asymmetry is research-only) | none proven (refuted on the analyzed emission surface) | H-66-1 (loss plane un-steered, client-derived metric); C12 fix verified in lab |
| **Web engine 3.1.3** | `PASS_LAB` auto-mode RR (client-side, platform-config-gated — NOT server-controlled) | `PASS_LAB` reference: 307 handoff (`g3/web-handoff-307`) | **the only proven native handoff** (307) — browser-only, K2–K5 gated | NOT_RETESTED this session (no browser env); evidence + branch preserved |
| **Android (official app)** | `UNKNOWN` | `UNKNOWN` | not analyzed at runtime | offline doc re-verification only; `BLOCKED_TEST_VANTAGE` |
| **iOS (official app)** | `UNKNOWN` | `UNKNOWN` | not analyzed at runtime | `BLOCKED_TEST_VANTAGE` |
| **Desktop (official)** | `NOT_VERIFIED` | `NOT_VERIFIED` | not analyzed | no lawful distribution channel exercised |

## 2. Compatibility facts that hold across every analyzed family

1. The client decides the endpoint set at selection time; everything after P04 pins to ONE endpoint (CLI, web engine auto-mode excepted — its RR is client-side).
2. The loss metric is client-derived from round-trip probes (H-66-1; proven for CLI, architecture-level for the others' protocol descendants).
3. No family's engine has been shown to accept per-connection server assignment EXCEPT the web engine's 307-observable behavior (reference only).

## 3. What would change each row (kept honest)

- CLI row: a VPSxxx egress-permissive host (operator) for DL PASS_REAL attempts; a client-side mechanism discovery for UL.
- Web row: K2–K5 operator decisions + the cross-engine reconciliation matrix (this session did not advance it — no browser environment).
- Mobile rows: authorized device/emulator + API-key class access (operator) — specific, not generic, requests (Part 8.4 discipline).
- Desktop row: lawful client acquisition + isolated environment.

## 4. Incident note (applies to the client matrix)

One `--progress` diagnostic CLI run escaped the hosts-override wrapper and tested + published a result against a real third-party server (details: `V66_EXECUTION.md` §B). Consequence for the matrix: none of the families' statuses was derived from that run; it is disclosed as a process failure, not evidence. All matrix rows above rest on the V59–V65 research corpus plus this session's instrumented local runs (which were correctly wrapped except the one disclosed).
