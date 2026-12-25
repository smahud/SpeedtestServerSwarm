# V47 Experiment Matrix (executed)

**Document ID:** SSC-V47-EXPERIMENTS · **Date:** 2026-12-25
All experiments ran in the isolated V47 lab (this sandbox): pinned
reference OoklaServer 2.11.5.2, patched/unpatched native daemon, pinned
official CLIs, P1 option (a) nonpublishing lane. Raw evidence:
`report/evidence/v47-re-hello-differential/`.

| ID | Question (hypothesis) | Setup | Expected | Observed | Verdict | Evidence |
|---|---|---|---|---|---|---|
| E1 | What exactly does 1.3.0.102 send in the 3-token hello? | Official client → instrumented mock (full-hello capture), namespace-hosts, nonpublishing | uuid arg + JWT captured; compare to result id | uuid arg == UPPERCASE(result id); JWT claims decoded (guid==U, exp=iat+180 s) | **H-A1 CONFIRMED** | `E1b-*/`, `E1i-*/` |
| E1i | Raw wire case of UDP uuids | Mock records `uuid_raw` | case observed raw | ALL UPPERCASE (loaded + unloaded) | **H-A5 basis; mock lowercasing = artifact** | `E1i-*/attribution-A1.jsonl` |
| E2 | Reference: 3-token hello with real fresh JWT | probe1 vs pinned ref (denyInvalid unset) | HELLO? session? | HELLO + INITPLOSS OK; garbage 3rd token → close (T03 re-verified); fake-signature and expired tokens also got HELLO + OK (shape-only, denyInvalid unset) | **H-A2 first signal** | `E2-ref-jwt/` |
| E2b | Same, with session-gate control + live anchors | probe2: C0 no-HI control, C3L real-JWT flow | C0 ERROR vs C3L OK | Confirmed; UDP-after-close not counted | **H-A2 CONFIRMED** | `E2b-ref-liveanchor/` |
| E2c | Case matrix + denyInvalid=true instance | probe3: D1–D7 + G1–G4 | distinguish case vs IP effects | cold-start stalls shifted some D-case reads (recorded as instrument hazard, E4); deny instance: "Connection disallowed" ×3 incl. REAL fresh token (lab key-fetch fails) + JWT-parse exception for garbage | **H-A3 evidence** | `E2c-ref-casematrix/` |
| E4 | Async validation model | probe4 longitudinal PING series | transition visible | first 3-token hello delayed ~20 s on cold daemon, then full service — cold-start stall documented | **instrument hazard pinned** | `E4-ref-async/` |
| E5 | DEFINITIVE: session registration + retraction timeline | probe5 M-series, fresh token, fresh daemon, 25 s INITPLOSS series | OK at t=0, then? | **OK at t=0; ERROR from t=+5 s; PING keeps PONGing** — registration synchronous, validation async+retracting | **H-A2/H-A3 CONFIRMED** | `E5-ref-session/` |
| E6 | Case sensitivity of the loss registry | probe6 N-series (upper/lower × same/other IP) | — | upper-announce + lower-UDP → dropped; same-case → RECV + PLOSS counts (N2/N3); other-IP counted when same-case announce | **H-A5 CONFIRMED** | `E6-ref-case/` |
| E6b | Edge hello forms | probe7: notauuid+jwt, jwt+extra, lower-uuid+jwt | — | bad uuid → ERROR (no strike); extra token tolerated; lowercase uuid accepted | boundary closed | `E6b-ref-edge/` |
| E6c | JWT parse boundary | probe8: 8 shapes (S1–S8) | — | S1–S4 (non-JSON/empty segments) → close; S5 (empty signature) → HELLO; S6–S8 (mutated/truncated/real) → HELLO | **H-A4 CONFIRMED** | `E6c-ref-jwtboundary/` |
| E7 | Patched native vs the same probes | probe5+probe8 against the fixed native | accept-path parity, no retraction | M1: INITPLOSS OK at ALL t (deviation as designed); boundary S1–S8 IDENTICAL to reference | **parity proven** | `E7-native-session/` |
| E8 | End-to-end: official client → patched native | `v47_native_run.py`, both pinned clients | EXIT=0 + attributed events | 1.3.0.102: EXIT=0, persisted=false, **unattributed TCP payload = 0**, session UUID on TCP+UDP events; 1.2.0.84 control: same | **H-A6 CONFIRMED (lab)** | `E8-native-130/`, `E8b-native-120/` |
| W | D5/D6 watch re-probe (first-party) | `curl cli.speedtest.net/api/cli/config` + CLI channel | keys absent | no watch keys; 1.3.1/1.4.0 → 403; 1.3.0 → 200 | **watch UNMET** | `v47-live-config-2026-12-25.json` |

## Quality controls exercised

- Pin gates: every official-client launch refused to run on hash
  mismatch; both pins verified each run.
- Nonpublishing: `persisted=false` from the client's own JSON on every
  run (E1×9, E8, E8b).
- Reference pin: `f19e5ed2…` verified at every probe launch.
- Negative/positive controls: C0 (no-HI gate), T03 (garbage close),
  N2/N3 (same-case working flows), S5/S8 (accept shapes).
- Replication: E1 across nine runs; E2/E5 across independent daemon
  instances; E7 boundary matrix identical to E6c.
