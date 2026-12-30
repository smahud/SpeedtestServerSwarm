# Server-Advertised Endpoint Delegation (SAED) — Architecture (INVESTIGATION)

**Status:** **INVESTIGATION** — NOT IMPLEMENTED. No source code implements SAED. Nothing in
this document may be cited as evidence that the official client supports endpoint referral.
Feasibility gate: [official-client-endpoint-referral-feasibility.md](../research/official-client-endpoint-referral-feasibility.md)
(R1–R5 register; decisive experiment not yet run). Binding operator text:
[OPERATOR_DECISION_ADDENDUM_2026-12-18_NETWORK_ENTROPY.md](../context/OPERATOR_DECISION_ADDENDUM_2026-12-18_NETWORK_ENTROPY.md).

**Catatan 2026-12-31:** untuk keluarga klien **web**, syarat pertama di §2 (mekanisme yang benar-benar diikuti klien
resmi) terpenuhi di lab lewat HTTP 307. Bentuk konkretnya: [web-handoff-307.md](web-handoff-307.md), status USULAN,
belum dipasang. Untuk CLI dan aplikasi, status dokumen ini tidak berubah.

## 1. Concept (V30 §5 target state)

```
                        OFFICIAL OOKLA CLIENT (unmodified)
                                  |  initial session
                                  v
                     VPS1 — OFFICIAL ENDPOINT (Server ID 75239)
                                  |  session / worker coordination (metadata only)
                    signed worker delegation, advertise worker endpoints
                    +----------------+----------------+
                    v                v                v
                  VPS1            VPS0              VPS2
               (worker)        (worker)          (worker)
                    |                |                |
               direct payload  direct payload   direct payload
                    +----------------+----------------+
                                  v
                       client-side aggregation (one session)
```

VPS1 is the logical official endpoint and session coordinator. VPS1 is NOT a router, proxy or
NAT for measurement payload. Each worker terminates its own connections, serves payload
locally, and reports real bytes per direction and session UUID. No node transits another
worker's payload (zero-relay invariants, V30 §14–15).

## 2. Prerequisites (hard gates, in order)

1. **Protocol proof (blocking):** R1–R5 decisive experiment must show a mechanism the
   unmodified official client actually follows (native referral, MPTCP subflow to an
   advertised address, SVCB/HTTPS, or equivalent) with session-identity continuity. Absent
   this, SAED stays a design only, and Objective B reports its honest status.
2. **Dynamic endpoint registry + external verification:** worker endpoints must be
   freshness-bound and externally probed before serving eligibility (V30 §10).
3. **Signed delegation (V30 §11):** delegation tokens bind NetworkID, session UUID, origin and
   worker NodeIDs, worker endpoint, direction(s), weight/quota, nonce, issued-at, expiry and
   authority signature.

## 3. Delegation token — conceptual fields (design; no schema shipped yet)

NetworkID · session UUID · origin endpoint ID · origin NodeID · worker NodeID · worker public
endpoint · allowed measurement direction · allocation weight · max allocated bytes/quota ·
token+nonce · issued-at · expiry · protocol version · authority signature.

A worker MUST reject: unauthorized sessions, expired tokens, invalid signatures, NodeID
mismatch, foreign NetworkID, replay, duplicate unapproved allocations, endpoints the node does
not itself advertise. A delegation token authorizes inter-node trust; it is NEVER evidence of
client capability.

## 4. Scheduler, recovery and honesty rules (V30 §12, §28–29, §31)

- Direction-aware capacity scheduling from live node capability (existing weights/telemetry are
  reusable; fabric-lease gating must be re-pointed to serving eligibility).
- Controller outage must not strand live sessions; census semantics stay fail-open-honest
  (the existing distributionguard pattern is the reference).
- An under-distributed session must never PASS: the typed evaluator plus the distribution guard
  (both lab-proven today) apply unchanged to SAED sessions.
- VPS0 may serve as a worker without duplicating identity (NodeActive=1 already models this);
  workers never impersonate or re-register Ookla identities (Server ID 75239 stays VPS1's).

## 5. What exists today that SAED will reuse (verified live 2026-12-18)

Signed discovery + heartbeat (registry rev 395), per-UUID byte attribution, typed session
evaluator, capacity-weighted route scheduler (PASS_LAB), opt-in distribution guard (F04),
per-node public HTTPS endpoints with LE certs. Missing: any client-usable referral surface
(R1–R5 proof), endpoint expiry/external verification as a serving gate, delegation tokens,
per-direction direct-serving scheduler wiring.

## 6. Explicit non-claims

No claim is made that the official client: accepts alternate endpoints, validates them,
maintains one session across hosts, preserves loss semantics across hosts, or aggregates
multi-host results. Until pcap-level evidence says otherwise, this document is a hypothesis.
