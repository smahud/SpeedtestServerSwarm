# C-3' — Node-controlled steering with direct-server-return (candidate spec, V53)

**Status:** VALIDATION-IN-PROGRESS (V53; operator-authorized by the
2026-12-28 addendum). Companion of
[distributed-data-plane-research.md](distributed-data-plane-research.md) §3
C-3, which stays the historical register entry; THIS document is the V53
candidate spec + lab mapping. The research doc is unchanged (a one-line
pointer edit is deferred to the next docs session by design: no LOCKED file is
touched this session).

## 1. Mechanism (precise)

- The pinned identity endpoint (VPS-1 role) keeps the ONLY client-facing
  address. A node-local kernel steering component (IPVS in tunnel mode in the
  lab; the production form is the same primitive) steers each accepted flow
  PER CONNECTION either (a) into an IPIP tunnel to a chosen worker, or (b) to
  the local daemon (IPVS localnode) when the combination includes role 1.
- Each worker terminates its connections DIRECTLY and replies to the client
  with the VIP source address (direct server return). For TCP this is
  automatic (the accepted socket's local address is the connection's
  destination = VIP); for the UDP loss channel the source-address preservation
  is an explicit worker-side egress rule (the node-controlled stand-in for
  "the provider permits VIP-sourced egress" — the per-provider test).
- The steering schedule is metadata, not payload: in production it MUST be a
  controller-signed lease (route-lease machinery, V15+) with expiry/revocation,
  and cross-worker loss coherence rides the existing lossmeta gossip (V27+).
- No member ever SPLICES another member's payload (V8-class relay stays
  disqualified): the ingress never terminates or re-encrypts remote payload.

## 2. Honest capacity model (never hidden)

- DL: egresses the serving worker's own NIC directly to the client — the
  aggregate DL bound is the SUM of worker capacities toward the client, not
  the ingress pipe.
- UL: client→VIP packets arrive at the ingress and are tunneled to workers —
  the UL direction transits the ingress inbound. This is the documented
  HALF-DUPLEX asymmetry (strictly better than the removed V8 relay, which
  transited both directions). It is an INTERMEDIATE form; §0.7's final target
  (no single mandatory transit for ALL remote payload) stays open.

## 3. Lab mapping (tests/v53/dsr-lab.sh)

| Lab check | Verifies |
|---|---|
| V53-A0 | a full official session through pure tunnel+DSR (single worker) |
| V53-C01/12/02/012 | the G3 combination matrix with the evaluator floors (≥1MB DL AND UL per required role, EXIT=0, persisted=false) |
| V53-C02-coordinator | role 1 daemon carries ZERO measurement payload while roles 0+2 serve (evaluator row-02 semantics, server-side) |
| V53-DLT | with role 1 absent, the ingress client-facing egress carries no DL payload |
| loss-band | §0.7 criterion 4 (coherence vs in-lab baseline) |
| V53-RB | steering removal → working single path (§0.7 criterion 8) |

## 4. Known blockers (open, operator-gated)

1. Provider uRPF/egress filtering of VIP-sourced worker egress — per-provider
   test on the real fleet; never assumed.
2. IPVS/ipip modules on each VPS (operator-authorized host config, reversible;
   no new product service — CONTRACT standing rule).
3. The production signed-schedule wiring (executor ops + config keys +
   distribution-guard census extension) is the next engineering slice; the V53
   lab proves the data plane only.
