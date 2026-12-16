# Reconciliation proposal — K §§7.6–7.7 and the Guest path (non-locked)

**Date:** 2026-12-16 · **Author:** V25 coding agent session · **Status:**
PROPOSAL for the operator (no locked document is amended here). This file
exists because the 2026-12-16 master prompt Phase 0 requires a minimum
reconciliation proposal OUTSIDE locked documents.

## 1. K §7.7 (V8 transitional relay/fallback) vs the zero-relay mandate

Conflict: ARCHITECTURE_CONSTITUTION.md v1.2 §7.7 permits retaining the V8
ingress-relay as a controlled intermediate/fallback and asks that a
working fallback is not removed before a direct-serving replacement
passes the full physical acceptance protocol. The 2026-12-16 operator
decision ("zero relay mutlak", CONTRACT §0.7 final target, F01) removes
the relay from the product.

Proposal (minimum):
1. The V25 session executed the removal at source: the distributor engine
   is deleted from the codebase (Git history retains the full V8
   evidence trail), every legacy relay configuration key
   (STS_DISTRIBUTOR_*, STS_DATAPLANE_MODE=ingress-relay,
   SPEEDTESTSERVER_EDGE_URL) is CONFIG_INVALID at startup, and the
   capacity measurement (ThroughputTotals) was preserved as mandated.
2. The F02 fail-closed serving gate (STS_SERVING_GATE=1) replaces
   "conservative local fallback" with SAFE CLOSURE: when serving
   prerequisites are lost, measurement is refused; the daemon never
   silently falls back to serving alone. This is the behavior the
   2026-12-16 decision requires and is the proposed reading of §7.6's
   "fail-safe" intent under the final no-relay architecture.
3. K §7.7's fallback-retention clause is recorded as superseded BY THE
   OPERATOR's 2026-12-16 decision for the product; the formal amendment
   of the locked Constitution is an operator action. Until that
   amendment lands, this proposal plus the V25 execution report are the
   binding record of the conflict and its resolution. No relay is
   re-enabled by any document conflict.

## 2. K §12.3 / Guest worker node-announcement verification (F15)

Conflict: K §12.3 requires the Guest worker to serve node-published,
node-signed announcements independently of the controller publication
key; CONTRACT.md (~230-240) describes Guest deployment as optional and
today's worker.ts only accepts controller-keyed publications.

Proposal (minimum):
1. Keep K §12.3 as the gate (no weakening): a node must be able to
   publish its signed announcement metadata and a peer must be able to
   retrieve it with the controller down (cold KV included).
2. Direction of implementation (NOT executed this session; F15 remains
   open P1): guest/src/worker.ts gains a second verification path —
   announcements carry per-node Ed25519 signatures verifiable with the
   node keys already distributed inside controller-signed snapshot
   envelopes; replay/expiry/revocation rules follow the existing
   controller-snapshot semantics. Guest never gains enrollment, policy or
   measurement authority.
3. Acceptance for F15 stays physical: node A publishes, node B retrieves
   during controller outage + cold KV; replay/revoked/wrong-NetworkID/
   expired announcements are refused.

## 3. What this proposal does NOT change

No locked document is edited; no relay is activated; no Cloudflare, DNS,
host, registration or certificate action is taken; ToS and consent state
is untouched.
