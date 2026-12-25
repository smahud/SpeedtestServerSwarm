# V47 Rejected Hypotheses Register (permanent)

**Document ID:** SSC-V47-REJECTED · **Date:** 2026-12-25
Cumulative register per MASTER PROMPT V47 PART 6.3. A row may only be
revisited if new evidence materially changes its underlying assumptions
— state that evidence before re-testing.

## Carried from V30–V46 (verbatim scope; see their registers for evidence)

1. Multi-A selection as single-session distribution (client pins first
   A record; resolve-once).
2. Pre-session refusal as distribution (availability failover, not
   distribution — S3/X4a).
3. Mid-session refusal as distribution (X1 → abort EXIT=2).
4. Mid-session timeout as distribution (X4b-v8 → abort EXIT=2).
5. SYN-ACK delay race as per-connection distribution (X5 ×4 — no race
   at engine level).
6. Client-population distribution as G3 (Objective A ≠ Objective C).
7. Multiple independent sessions presented as one session.
8. Relay / proxy / tunnel / payload-forwarding architecture (prohibited,
   V30 §14–15; removed from product F01 and fleet V36).
9. Artificial PONG / latency steering (banned AUD-35).
10. Provider fabric paths (BGP/anycast/shared VIP/pass-through L4/
    packet steering) — out of scope V30 §2 / network-entropy addendum.
11. Client modification / client-environment tampering / client-config
    activation of the multi-server engine (CONTRACT §0.1; V30 §5).
12. DNS round-robin or DNS-based payload steering (Constitution §7.5;
    R3).
13. MPTCP forcing on the client (client-environment tampering; statically
    closed on macOS 1.3.0, D7).
14. HTTP redirect on the NetGauge measurement lane (no HTTP on the lane,
    R4; 302-on-upload method-breaking, 2026-12-23 row 9).

## Added by V47

15. **Async client-token validation as a distribution surface (H-A7).**
    Tested because PART 6.1 requires asking whether any server-controlled
    lifecycle can introduce multi-node participation. REJECTED with
    evidence: the validation only gates serving on the SAME connection
    (E5: PING keeps PONGing after retraction; no client-visible state
    change, no new dial is induced). No address channel exists for the
    client to act on (fixed-form responses, R1).
16. **Per-channel-UUID steering of loaded-latency channels to a second
    node (H-A8).** REJECTED: loaded channels dial the single pinned
    address like every other connection; per-channel UUIDs do not create
    a referral surface (R1–R5 closure + E1 flow model).
17. **Treating the V45/V46 mock's lowercase UDP uuid records as wire
    fact.** REJECTED as an INSTRUMENT ARTIFACT: the mock lowercased
    `parts[3]` before logging; raw capture shows UPPERCASE on the wire
    (E1i). Recorded as a research-integrity correction: historical
    evidence files remain untouched, but no future analysis may cite the
    lowercase appearance as client behavior.
18. **Charset-only JWT shape gate as reference parity (pre-V47 native
    behavior).** REJECTED: the reference PARSES the token (header/claims
    must be base64url JSON; E6c) — `a.b.c`-class tokens close on the
    reference but passed the pre-V47 native gate. Fixed in V47.
19. **"The reference does not register a session from the 3-token hello"
    (implicit pre-V47 native design assumption).** REJECTED: the
    reference registers it synchronously (E5 M1 t=0 vs C0 control). The
    native's no-registration arm was a parity defect; fixed in V47.

## Non-claims (explicit)

- V47 does NOT claim Distribution C is now achievable: no distribution
  mechanism was found; the NO-GO under current constraints stands
  (reconfirmed with the new session-identity knowledge).
- V47 does NOT reproduce the reference's async RS256 validation
  (offline daemon; documented deviation — see
  `V47_SESSION_IDENTITY_ANALYSIS.md` §4).
- V47 does NOT change any acceptance gate, threshold, or evaluator rule.
