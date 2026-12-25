# V47 Execution Report

**Document ID:** SSC-V47-REPORT · **Date:** 2026-12-25 · **Baseline:** `main` `3567968` (V46 final, CI #51737240180 SUCCESS) · **Priority:** CRITICAL

This is the PART 16 final report. The dated series entry (report/) is
`report/2026-12-25-v47-session-identity-differential-and-attribution-closure.md`;
the full evidence bundle is
`report/evidence/v47-re-hello-differential/`.

## A. Understanding

The project replaces the official OoklaServer with a native Go daemon
operating as one cooperative Swarm, with the immutable product objective
(CONTRACT §0.7 / Constitution §0.1): ONE unmodified official client
session receiving real Download AND Upload payload DIRECTLY from ≥2
physical Swarm nodes, each node serving its own payload, zero relay /
proxy / tunnel / payload forwarding. Allowed: full reverse engineering,
isolated experiments, direct serving, metadata-only coordination.
Forbidden: relay in any form, client modification or client-config
tampering, provider-fabric dependence, measurement manipulation, DNS
steering for payload, acceptance-threshold changes, unproven success
claims.

## B. Reverse engineering — what V47 discovered

1. **The 3-token client-auth hello fully decoded (E1):** `HI U <JWT>`
   where U is the session UUID (UPPERCASE result id) and the JWT is an
   RS256 client-authentication token addressed to servers
   (`aud: ookla-server`, `iss: ookla`, kid `ServerTokenDev-0`,
   `data.guid == U`, claims app/version/deviceId/model/ip/ua,
   `exp = iat + 180 s`).
2. **The reference registers the session from that form (E2b/E5):**
   HELLO + synchronous `reg(U)` (INITPLOSS → OK at t=0; the no-HI control
   answers ERROR — F3 gate re-proven).
3. **The reference validates asynchronously and retracts on failure
   (E5):** from ~t+5 s INITPLOSS → ERROR while the connection keeps
   serving other commands; with `denyInvalid=true` the daemon logs
   "Connection disallowed due to invalid client token" and poisons the
   connection. The lab cannot fetch the verification key (same 401 class
   as its LE-cert failure), so production success-path behavior is
   inferred by consistency.
4. **The token gate is a structural parse (E6c):** header/claims
   segments must be base64url JSON; the signature segment is
   unconstrained (may be empty); charset-valid-but-non-JSON shapes close.
5. **The loss registry is case-sensitive (E6)** and official clients send
   UPPERCASE UUIDs on BOTH TCP and UDP (E1i — the historical lowercase
   appearance was a mock artifact; instrument corrected).
6. **Corrected assumption:** the pre-V47 native arm (HELLO without
   session registration) was a parity defect on the accept-path, not
   reference behavior. **Confirmed assumptions:** T03 garbage-close;
   F3 session gate; fixed-form responses; pin-first dialing.
7. **Unknowns remaining:** the reference's key-fetch endpoint (not
   observable offline; immaterial to the native); the production
   success-path timing (inferred); future client behavior (watch).

## C. Experiments

E1–E8 + watch re-probe: see `V47_EXPERIMENT_MATRIX.md`. Nothing was
tested without a falsifiable expectation; all raw evidence retained;
rejected results recorded honestly (cold-start stall hazard E4;
deny-instance lab limitation). What should be tested next: only the
watch items (D5/D6/channel) and the operator-gated fleet row — no further
node-side steering experiments (closed families stay closed).

## D. Architecture

No viable native distribution mechanism exists for the pinned clients
under the frozen constraints — the NO-GO is reconfirmed with completed
protocol knowledge (`V47_ARCHITECTURE_CANDIDATES.md`). The zero-relay
and client-integrity invariants are untouched (the V47 changes are
server-internal: session bookkeeping and registry feeding). Limitations:
unchanged — one session, one pinned physical endpoint.

## E. Implementation

- `internal/native/netgauge.go`: 3-token HI arm now registers the
  session (uuid validation, `cs.uuid`, `registerSession`,
  `GuardRegisterConn`); `validJWTShape` (charset-only) replaced by
  `parsesAsClientJWT` (the reference's parse gate); bad-uuid-arg →
  ERROR (no strike). Documented deviation: no async RS256 validation
  (offline daemon).
- `internal/native/ws.go`: WS-lane DOWNLOAD now feeds the per-session
  download registry (F04 guard census / DownloadSummaries were blind —
  audit finding, fixed).
- Tests: `internal/native/v47_jwthello_test.go` (registration,
  attribution events, 7-case reject-path matrix, guard/loss coherence),
  `internal/native/v47_wsdownload_test.go` (WS registry regression).
- No regressions: full unit suite, race suite, e2e battery, R15
  evaluator-integrity regression, AUD-38, E3 replay, ngp12 self-test,
  config parity, gofmt/vet/shell — ALL PASS locally; CI on the exact
  push SHA verified post-push (see traceability).
- Requirements served: PART 8 (attribution closure), PART 10 (product
  hardening items 11–12 class), PART 11 (this package), PART 12 (minimal
  implementation order respected — evidence preceded code).

## F. Acceptance (R1–R8, G1–G6)

| Gate | Status | Basis |
|---|---|---|
| R1 repository comprehension | **PASS** — audit executed (contracts, research history, source, evidence); zero undocumented assumptions in the session-identity area after V47 | this package; audit trail in-session |
| R2 protocol reverse engineering | **PASS** — state machine, identity analysis, reject-path catalog; evidence preserved (E1–E8) | `V47_PROTOCOL_STATE_MACHINE.md`, `V47_SESSION_IDENTITY_ANALYSIS.md` |
| R3 hypothesis register | **PASS** — register complete; rejected families reconciled; no prohibited mechanism included | `V47_HYPOTHESIS_REGISTER.md`, `V47_REJECTED_HYPOTHESES.md` |
| R4 experimental validation | **PASS** — controlled experiments executed with controls and replication; invalid hypotheses rejected honestly | `V47_EXPERIMENT_MATRIX.md` |
| R5 candidate architecture | **PASS (NO-GO documented)** — rigorous, evidence-based; direct-serving and zero-relay compliance of the fix demonstrated; no frozen constraint violated | `V47_ARCHITECTURE_CANDIDATES.md` |
| R6 G3 | **NOT MET — unchanged honestly.** Attribution closure ≠ distribution: no session receives payload from ≥2 nodes; the evaluator still fails the §7 combinations. What V47 adds: the evidence chain is now complete for any future qualifying session. | evaluator floors unchanged |
| R7 product quality | **PASS** — parity fix + WS registry fix; existing functionality preserved (all local suites + CI green); installer contract untouched; documentation reconciled | CI run on the exact SHA; this package |
| R8 operator acceptance | **NOT_VERIFIED — operator-only** (G6 sign-off, G3 formal disposition, release/deployment decision for the fix) | `V47_OPERATOR_DECISION_QUEUE.md` |

G-gates: G1/G2/G4/G5 unchanged from V46 (PASS); G3 FAIL; G6 NOT_VERIFIED
→ BETA_READY remains NO.

## G. Next steps (safest sequence)

1. Operator: decide the release vehicle for the attribution fix (RC
   v1.6.0-beta.6 ceremony + signed fleet deployment, precedent V45/V46)
   — then one honest 1.3.0.102 nonpublishing fleet attempt records the
   first fully-attributed production row (evidence-chain validation,
   NOT a G3 claim).
2. Operator: G3 formal disposition (V30 clause) — unchanged, still the
   operator's call.
3. Watch: D5/D6/channel re-probe cadence (next agent session or
   operator-triggered); the closure of the loaded-channel UUID taxonomy
   makes any future D5 activation immediately measurable.
4. Optional research (lawful, low-cost): differential-test a future CLI
   version's hello on release day (the V47 instrument is ready:
   `report/evidence/v47-re-hello-differential/lab-tools/`).
