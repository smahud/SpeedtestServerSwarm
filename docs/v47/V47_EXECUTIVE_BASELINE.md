# V47 Executive Baseline

**Document ID:** SSC-V47-BASELINE · **Date:** 2026-12-25 · **Session start:** `main` `3567968` (V46 closing commit — CI run #51737240180 SUCCESS on that SHA) · **Priority:** CRITICAL · **Mandate:** MASTER PROMPT V47 (reverse-engineering-driven architecture breakthrough)

## 1. Baseline state at session start (all claims verified this session)

| Item | State at `3567968` | Evidence |
|---|---|---|
| Working tree | clean; zero commits post-V46 | `git status` at session start |
| Gates (machine-run, V46 §4) | G1 PASS · G2 PASS · G3 FAIL · G4 PASS · G5 PASS · G6 NOT_VERIFIED → overall NOT_VERIFIED exit 2 | `report/evidence/v46-rc-beta5/gate-result.json` |
| Distribution C (§0.7) | TECHNICAL NO-GO — REAL-FLEET CONFIRMED for all three node-side admission-steering families (refusal X1; timeout X4b; delay-race X5×4) on pinned clients 1.2.0.84/1.3.0.102 | V45/V46 reports; dial-cursor research + addendum V46 |
| R1–R5 referral register | CLOSED 2026-12-19 (client 1.2.0.84; re-validated classes extended to 1.3.0 in V45/V46) | `docs/research/official-client-endpoint-referral-feasibility.md` |
| D5/D6 watch | ACTIVE; reopen conditions unmet (no live-config keys, no new CLI) | V39 §5; re-probed first-party this session |
| TCP-path attribution | **V46-09 gap:** 1.3.0.102 TCP payload events carried no session UUID because the native's 3-token hello arm answered HELLO without registering a session — honest X-series rows judged NOT_VERIFIED | V46 report §4; `netgauge.go` (pre-V47) |
| Release | v1.6.0-beta.5 deployed on all three fleet nodes via the signed update path | V46 report §3 |
| BETA_READY | NO (G3 + G6) | V46 gate result |

## 2. The one unresolved mechanism V47 inherited (MASTER PROMPT V47 PART 4.3)

V46 closed the §0.7 steering corridors but left the session-identity
semantics of the official client's 3-token client-auth hello
(`HI <uuid> <RS256 JWT>`, introduced by CLI 1.3.0) **unresolved**: the uuid
argument had never been captured (the V45 mock recorded `jwt_len` only),
and the reference daemon's behavior for that form had never been
differentially probed with a real, valid-shaped token (the V40 wire
catalog tested `HI <uuid> garbage` → close, T03, nothing else).

## 3. What V47 found (one paragraph)

V47 closed that gap with an isolated-lab differential program against
the pinned reference OoklaServer 2.11.2 plus full-hello wire captures of
the unmodified official CLI: the 3-token hello's uuid argument **is the
client session UUID** (uppercase form of the result id), the reference
**registers the session from that form exactly like the 2-token form**
(INITPLOSS answers OK immediately; the RS256 validation is asynchronous
and retracts only on failure — unobservable in production with genuine
tokens), the reference's token gate is a **structural parse** (header and
claims must be base64url JSON; the signature segment is unconstrained),
and the loss registry is **case-sensitive** with the client sending
UPPERCASE UUIDs on both TCP and UDP paths (the V45/V46 mock's
lowercasing was an instrument artifact). The native daemon's pre-V47
arm (HELLO, no session) was therefore a **parity defect on the
accept-path**; V47 fixes it (session registration + the reference's parse
gate), which closes the V46-09 TCP-path attribution gap end-to-end:
official 1.3.0.102 and 1.2.0.84 sessions against the patched native now
produce payload events with the session UUID and **zero unattributed
TCP bytes** (E8), with all reject-path behavior byte-identical to the
reference (E7). No distribution mechanism was found — Distribution C
remains TECHNICAL NO-GO under the frozen constraints; what changed is
that any future G3 evidence now has a protocol-legitimate attribution
chain.

## 4. Evidence base

`report/evidence/v47-re-hello-differential/` (E1–E8, lab tools, watch
re-probe) · source changes: `internal/native/netgauge.go`,
`internal/native/ws.go` · tests:
`internal/native/v47_jwthello_test.go`,
`internal/native/v47_wsdownload_test.go` · documentation:
`docs/v47/` (this package).

## 5. Change scope discipline

Frozen requirements untouched (zero-relay, client integrity, network
restrictions, measurement integrity, Constitution). No client
modification; no relay; no DNS/Ookla-registration mutation; no evaluator
floor or threshold change (G3 remains ≥2 physical hosts per direction,
≥1,000,000 bytes per host per direction, four §7 combinations). All
official-client launches nonpublishing (P1 option (a)); `persisted=false`
verified from each client's own JSON.
