# C-3' — Node-controlled steering with direct-server-return (candidate spec, V53)

**Status:** VALIDATION-IN-PROGRESS (V53; operator-authorized by the
2026-12-28 addendum) — **V64 PRODUCTION MACHINERY IMPLEMENTED (§5)**.
Companion of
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
   lab proves the data plane only. — **CLOSED by the V64 §5 machinery
   (steerlink + targetid + the steer scheduler); see the V63 DL reference
   lock's honest gap note for what remains manual (the ingress-side IPVS
   provisioning).**

## 5. V64 production machinery (IMPLEMENTED; PASS_LAB/unit+integration tests)

The master prompt V64 (Workstreams A + C) productionized the worker-side
chain. Statuses per the project's evidence labels:

- **`internal/targetid` (Workstream A — DNS-bound target identity):**
  controller-SIGNED identity records binding {NetworkID, NodeID, official
  Server ID, registered hostname, port, resolved public IPv4, served TLS
  identity (sha256/SANs/notAfter), DNS TTL + observation timestamp +
  resolver consensus, reachability, revision, bounded life, nonce}.
  Multi-vantage resolution (host resolvers + 1.1.1.1/8.8.8.8/9.9.9.9) with
  split-horizon/poisoning disagreement failing CLOSED; raw-wire DNS for TTL
  capture; full-verification TLS probe (DNS alone never proves an address
  serves). Signed with the SAME controller identity key + envelope
  discipline as route leases. (class: IMPLEMENTED; unit tests green.)
- **`routeplan.SteeringLease` (target-bound lease v2):** binds worker
  NodeID + the audited target identity (hostname/ServerID/NodeID/resolved
  VIP + identity revision + sha256 digest) + the worker serving contract
  (transport, steering iface, local port) + capacity weight; namespace-
  disjoint from the V15 shared-VIP lease (a V15 envelope never verifies as
  a steer lease and vice versa — tested).
- **Executor op `steerlink` (the V61 DNAT-to-local form, NOT VIP-on-lo):**
  strictly-typed {action, vip, iface, local_ip, local_port, backend};
  "add" re-verifies the signed steering lease against the root-owned
  pinned controller signer (V50-S3 discipline) with exact field match and
  a LOCAL-ADDRESS gate on the DNAT destination; both tcp+udp lanes
  (NetGauge + loss); `iptables` and `nft` backends (the VPS-2 LXC class),
  idempotent, journaled; `del` stays the safety-cleanup direction on a
  disabled node (V16-06 analog). (class: IMPLEMENTED; unit tests incl.
  stub-backend idempotency.)
- **`internal/swarm` steer agent:** `steer_announce`/`steer_withdraw`
  directive actions inside the SAME durable-before-ack critical path as
  the V15 route actions, with kernel compensation on persist failure, a
  durable `steer_lease.json`, restart re-verification, and a fail-closed
  expiry/target-staleness loop (an expired OR target-stale lease removes
  the DNAT automatically). (class: IMPLEMENTED; unit tests green.)
- **`internal/control` steer scheduler + target keeper:** heartbeat-driven
  lease issuance to the OPERATOR allow-listed workers (per-worker serving
  authority — never implied by membership), capacity-weighted, refreshed
  near expiry, rebound automatically when the target identity rotates,
  withdrawn on eligibility loss OR target-identity staleness; the keeper
  re-observes (DNS + TLS) on a bounded cadence and re-signs. (class:
  IMPLEMENTED; unit tests green.)
- **TLS cross-hostname serving (Workstream D):** PROVEN ON THE REAL FLEET
  (V64-D1/D2, PASS_REAL) — the official CLI 1.3.0.102 completed a full
  session against target identity 75239 fully served by VPS-2's daemon
  presenting its own `*.an-group.my.id` certificate: the measurement lane
  does not enforce hostname-matching certificates, so a worker needs NO
  target-hostname certificate and no key sharing
  ([evidence](../../report/evidence/v64-c3-tls/)).

What this machinery does NOT do (honest scope):

- The INGRESS side (the target node's IPVS/tunnel provisioning) remains
  the operator-authorized V61 manual recipe (fou-IPIP / vxlan-DR) — the
  steering lease authorizes and manages the WORKER side only.
- The V61 provider-edge blocker (RST-kill of non-/29 return paths on
  VPS-1's edge) stands unchanged: `DL_PASS_REAL=BLOCKED_EXTERNAL` per the
  V63 reference lock until a VPSxxx-class egress-permissive host exists.
- The UL inbound asymmetry (client→worker payload transiting the ingress)
  remains RESEARCH-ONLY — no production claim is made or implied (V63
  addendum status quo; V64 §Upload workstream verdict).
