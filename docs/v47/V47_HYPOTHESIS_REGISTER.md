# V47 Hypothesis Register

**Document ID:** SSC-V47-HYPOTHESES · **Date:** 2026-12-25
Register format per MASTER PROMPT V47 PART 5.1. Confidence: H=high,
M=medium, L=low. Every row cites its evidence.

## H-V47-A1 — The 3-token hello's uuid argument is the client session UUID

- Explanation: CLI 1.3.0+ sends `HI U <JWT>` where U identifies the
  measurement session, like the 2-token form of 1.2.0.
- Protocol evidence: E1 full-hello capture — uuid argument
  `3CE86410-…` == uppercase(result id `3ce86410-…`); JWT `data.guid`
  duplicates it.
- Why it may fail / may work: announced per-connection by the client
  itself; nothing to fail structurally.
- Test: E1 (capture) + E5 (reference registers it) + E8 (native
  attribution end-to-end).
- Falsification: a run where the hello uuid ≠ result id.
- **CONFIRMED (H)** — replicated across 8 independent capture runs
  (E1, E1b, E1c, E1d, E1e, E1f, E1g, E1h, E1i, E1j).

## H-V47-A2 — The reference registers the session from the 3-token hello

- Explanation: the accept-path treats tokens 1/2 as (uuid, client token)
  and registers the uuid like the 2-token form.
- Evidence: E5 M1 `INITPLOSS → OK` at t=0 vs C0 `ERROR` without hello
  (the F3 gate); E2b C3L replicate.
- Falsification: INITPLOSS answering OK without any hello (would mean an
  unconditional gate — disproven by C0).
- **CONFIRMED (H)**. Corollary: the native's pre-V47 no-registration arm
  was a parity defect → fixed this session.

## H-V47-A3 — The reference's token validation is asynchronous and retracting

- Explanation: HELLO + registration happen at hello time; the RS256
  validation runs afterwards and, on failure, removes the session and
  (with `denyInvalid=true`) poisons the connection.
- Evidence: E5 M1 time series (OK at t=0, ERROR from t=+5 s while PING
  still PONGs); E2c deny-instance log lines.
- Falsification: registration never observable after a valid token (not
  producible in the offline lab — the key fetch fails; the model explains
  both the E2b early-accept and E2c late-poison observations).
- **CONFIRMED (H)** for the failure path; the success path (genuine token
  + working key fetch) is production-only and **HYPOTHESIS (M)** by
  consistency (clients measurably complete against production servers).

## H-V47-A4 — The token gate is a structural parse, not a signature check

- Explanation: segments 0/1 must be base64url JSON; signature segment
  unconstrained.
- Evidence: E6c — `a.b.c`/`aaa.bbb.ccc`/non-JSON-claims/empty-claims →
  close; empty signature → HELLO; mutated signature → HELLO.
- **CONFIRMED (H)** — 8-shape boundary matrix, replicated on reference
  and (post-fix) native.

## H-V47-A5 — The loss registry is case-sensitive; clients send UPPERCASE everywhere

- Evidence: E6 N1 (upper-announce + lower-datagram → dropped) vs N2/N3
  (same-case → RECV + PLOSS counts); E1i raw-case capture.
- **CONFIRMED (H)**. Consequence: no case normalization belongs in the
  native registry (as-sent storage is both reference-parity and
  client-correct); the mock's historic lowercasing was an instrument
  artifact (recorded as a research-integrity finding).

## H-V47-A6 — Registering U from the 3-token hello closes the V46-09 attribution gap

- Explanation: with `cs.uuid` set, dl_done/ul_done/dl_interrupted/
  ul_interrupted/upload_stats_done events carry U → judge R7
  (unattributed payload) no longer trips for 1.3.0+ attempts.
- Evidence: E8 (1.3.0.102: EXIT=0, unattributed TCP payload = 0, session
  events attributed) + E8b (1.2.0.84 control) + unit tests
  (`v47_jwthello_test.go`).
- **CONFIRMED (H)** (lab lane). Real-fleet confirmation is a forward
  item (see `V47_OPERATOR_DECISION_QUEUE.md`).

## H-V47-A7 — A distribution mechanism exists in the 3-token hello's async validation

- Explanation (tested because PART 6.1 asks): could the validation
  state influence the client's endpoint choice or connection set?
- Evidence against: validation only gates serving on the SAME connection
  (E5: PING still PONGs after retraction; no new dial is induced; the
  client never learns of it in-protocol).
- **REJECTED (H)** — no distribution surface; recorded in
  `V47_REJECTED_HYPOTHESES.md`.

## H-V47-A8 — The loaded-latency channels could be steered to a second node

- Explanation (residual §0.7 idea): loaded channels carry per-channel
  UUIDs; if a second node announced them… — but the client resolves one
  address (pin-first) and there is no referral surface (R1–R5), so the
  loaded channels' destination is fixed by the same pin.
- Evidence: R1–R5 closure + E1 (channels dial the pinned host).
- **REJECTED (H)** — reconfirmed impossible under frozen constraints.

## H-V47-A9 — The native's WS-lane DOWNLOAD was invisible to the session registry

- Explanation: `ws.go` fed `ipStats` but not `downloadSessions` — the
  F04 guard census and `DownloadSummaries` under-counted WS-lane bytes.
- Evidence: source audit (pre-V47 `ws.go`); regression test
  `v47_wsdownload_test.go` fails pre-fix, passes post-fix.
- **CONFIRMED (H)** — product defect fixed this session.

## Standing watch hypotheses (unchanged, owner: operator/Ookla)

- **H-V47-W1 (D5):** Ookla activates the client's multi-server engine
  via live config (`connectionStrategies`, download-only). Re-probed
  2026-12-25 (first-party): keys absent. **UNMET (M)**.
- **H-V47-W2 (D6):** Ookla activates the `http-download` stage lane
  (redirect-following unknown). Keys absent. **UNMET (M)**.
- **H-V47-W3:** a future CLI changes the hello or adds a referral
  surface. Channel re-probed 2026-12-25: 1.3.0.102 still newest
  (1.3.1/1.4.0 → 403). **UNMET (M)**.

## Addendum V48 (2026-12-25) — watch cycle refresh + replication + one new key

All three watch rows re-probed fresh in the V48 cycle
(`report/evidence/v48-independent-verification/` §2): D5 keys absent,
D6 keys absent, CLI channel 1.3.1 → 2.0.0 all 403 (1.3.0.102 still
newest), OoklaServer stable channel byte-identical to the pinned
2.11.5.2 — **all UNMET**. The V47 finding chain (H-A1..A6, A9)
**independently reproduced in a fourth fresh environment** (both client
generations, reference + native, zero unattributed TCP payload bytes).

- **H-V48-W4 (NEW, low prior):** the dial resolver's
  address-consideration limit (V40 static: defaults to 1, overridable
  via `ctx+0x98` under flag `ctx+0x9d`) could be raised by a future
  live-config key of the D5 class — multiple dial candidates with
  HAPPY-EYEBALLS racing would become a per-connection multi-address
  surface. Watch greps extended: `addressLimit`, `dialCandidates`,
  `maxAddresses`, `candidateCount`. **UNMET (L — STATIC-derived,
  speculative, no key observed).**
- Instrument note: the 2026-12-25 HK-vantage config capture lacks the
  `loadedLatency` flags the V47 capture carried (vantage/bucket
  hypothesis; not a distribution surface — H-A8 stands).
