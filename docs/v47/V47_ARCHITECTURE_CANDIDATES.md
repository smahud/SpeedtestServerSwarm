# V47 Architecture Candidates — R5 report

**Document ID:** SSC-V47-ARCH · **Date:** 2026-12-25

## 1. Question (MASTER PROMPT V47 PART 7 / GATE R5)

Is there a viable NATIVE server-side mechanism by which ONE unmodified
official client session receives real Download AND Upload payload
directly from multiple physical Swarm nodes, under the frozen
constraints (zero-relay, client integrity, network restrictions,
one-logical-endpoint registration)?

## 2. Verdict

**NO — the evidence-based NO-GO under current constraints is
reconfirmed, now with the session-identity layer fully decoded.** No new
candidate mechanism was found; the V47 contribution is the completion of
the protocol model (state machine, session identity, token semantics,
case discipline) and the closure of the attribution chain that any
future G3 evidence will need. Per the outcome ladder (V31 §3.B), this is
a mechanism-not-found verdict bound to the pinned client set
(1.2.0.84 / 1.3.0.102, Linux), NOT a claim of general impossibility.

## 3. Why the remaining candidate space is empty (shortest chain)

1. The client resolves one host, pins its first A record for the whole
   session, and never re-resolves (B3/B4; S1/S2).
2. Every server response is fixed-form — no message carries an address
   (byte-level profile, R1; reconfirmed on the 3-token-hello surface:
   the async validation gates serving only, H-A7 rejected).
3. Selection-time failover (refusal/timeout) pins the session to ONE
   host (S3/X4a — availability).
4. Mid-session refusal/timeout aborts (X1/X4b); there is no per-connection
   delay race (X5 ×4).
5. The client's own multi-server engine (download-only, upload pinned)
   is OFF by default and reachable only through the client's live
   config, which the Swarm may not modify (3.2 / V30 §5). Watch keys
   absent as of 2026-12-25 (first-party re-probe).
6. The `http-download` stage lane is not activated by the live config
   (D6 watch).
7. MPTCP: plain TCP on the wire; forcing it is client tampering (R2/D7).
8. Provider fabric paths are out of scope by operator decision
   (network-entropy addendum).

Therefore every connection of one session terminates on ONE physical
address, and the address is client-chosen before the server can speak.

## 4. What V47 changed (and why it matters despite the NO-GO)

- **Attribution closure (V46-09):** the session UUID is now recorded on
  the TCP measurement path for BOTH client generations (reference-parity
  3-token hello registration). Any future session that WOULD distribute
  (e.g., an Ookla-side D5 activation) will produce judge-eligible
  evidence instead of honest NOT_VERIFIED rows. This converts the
  remaining watch items from "unusable if triggered" to "ready".
- **Protocol model completion:** the state machine and identity taxonomy
  are now documented to the byte level on the hello/loss/token surfaces,
  eliminating the last "undocumented assumption" class in this area
  (Gate R1's mandate).
- **Two product defects fixed** (3-token parity defect; WS-lane download
  registry blindness) — hardening the existing product without touching
  frozen interfaces.

## 5. Conditions that would reopen the architecture question

1. **D5 activation** (Ookla ships `connectionStrategies` live): the swarm
   is prepared (individually registered members become the engine's
   server set; download-side distribution becomes client-native).
   WATCH ACTIVE.
2. **D6 activation** (`http-download` stage): redirect-following on that
   lane is still unknown — the pre-designed decisive experiment (V38
   X5-design) becomes runnable the day the stage appears. WATCH ACTIVE.
3. **A new client version** changes the dial/hello model. Channel watch
   ACTIVE (1.3.0.102 still newest as of 2026-12-25).
4. **Operator-authorized registration changes** (e.g., a second
   registered server id for another member) — still only Objective A/B
   (population/selection distribution), never §0.7 per-session
   distribution; listed for completeness.

## 6. Standing candidate summary

| Candidate | Status | Owner of the next move |
|---|---|---|
| Node-side admission steering (all families) | CLOSED by runtime refutation (V45/V46) | — |
| Protocol referral | CLOSED (R1; reconfirmed V47) | — |
| Client engine / stage activation (D5/D6) | WATCH ACTIVE — blocked on Ookla-side live config | Ookla |
| Provider fabric | OUT OF SCOPE (operator decision) | operator (amendment only) |
| Distribution C as specified | **TECHNICAL NO-GO under current constraints** | operator (formal G3 disposition remains the operator's per the V30 clause — see `V47_OPERATOR_DECISION_QUEUE.md`) |
