# Operator Decision Addendum 2026-12-28 — V53 DELEGATED DISTRIBUTION (mandate: distribution must RUN)

**Status:** BINDING operator decision (recorded from the operator's live mandate,
2026-12-28, chat session with the executing agent). Supersedes no identity,
membership, or evaluator rule; it disposes the solution-path deadlock and
authorizes the C-3' candidate for validation.

## 1. The mandate (operator's words, condensed)

"Continue the unfinished work of smahud/SpeedtestServerSwarm. Steer the
reverse engineering toward the target, by any means. Understand the target of
this project. Do not stop until the deadlock has a real solution. Clients:
speedtest CLI, web, Android, and iOS. Payload distribution does NOT have to be
even — but ensure that distribution CAN RUN. For example the target node is
vps1, yet other VPS/nodes may act ON BEHALF of vps1 using the existing swarm
coordination path."

## 2. Dispositions

1. **The runnable distribution is ordered.** The evaluator G3 matrix
   (combinations 01/12/02/012) may be satisfied through node-controlled
   delegation: the pinned identity endpoint (VPS-1 role) remains the ONLY
   client-facing endpoint, and other swarm nodes act on its behalf as serving
   workers. Uneven per-node distribution is explicitly accepted by the
   operator.
2. **C-3' is the authorized candidate** (docs/architecture/
   distributed-data-plane-research.md): node-controlled kernel steering on the
   ingress node itself (IPVS/tunnel or equivalent), with direct worker→client
   return for the DL direction. Node-local firewall/NAT/socket/kernel steering
   is IN scope per the V30 network-entropy table; nothing here re-opens the
   provider-fabric path.
3. **The C-3 asymmetry is honestly labeled, permanently.** The UL direction
   transits the ingress inbound; DL does not. This is the documented
   HALF-DUPLEX intermediate (a strict improvement over the removed V8 relay,
   which transited both directions). It must NEVER be presented as the §0.7
   final form; §0.7 (no single mandatory transit for ALL remote payload)
   remains the open final target, and the research document keeps that status.
4. **Validation discipline unchanged:** lab first (this repository, official
   client, per-node counters, loss-band coherence, rollback), then a real-VPS
   pilot under explicit operator authorization. The known real-world blocker —
   provider uRPF/egress filtering of VIP-sourced worker egress — is a
   per-provider, operator-authorized test and is never assumed away.
5. **Zero-relay invariants (V30 §5) keep their scope:** no member may be made
   a RELAY of another member's payload (V8-style splicing stays disqualified).
   C-3' is steering with source-address preservation, not splicing: the
   serving node terminates its own connections; the ingress never terminates
   or re-encrypts remote payload. The honest NIC asymmetry is reported, never
   hidden (the §0.6-era bound documentation is the model).
6. **Loss-channel coherence in production rides the EXISTING swarm
   coordination** (lossmeta gossip / peerloss, V27+), which is precisely the
   "existing swarm coordination path" the mandate points at; the steering
   schedule in production must be controller-signed (route lease machinery,
   V15+) so that worker selection is auditable and revocable.
7. **Client scope:** CLI, web, Android, iOS. Because C-3' is a transport-level
   mechanism under the pinned endpoint, it applies to ANY unmodified official
   client family, including mobile (docs/research/
   mobile-clients-delegation-reachability.md records the artifact-channel
   status and verification plan for the mobile clients).

## 3. Immediate engineering consequences (V53 session)

- tests/v53/dsr-lab.sh — the C-3' validation lab (netns, official client,
  attempt matrix mirroring the G3 combinations, coordinator payload-free proof
  for combination 02, DL zero-transit proof, loss-band coherence, rollback).
- CI job v53-dsr-lab (LAB evidence; every pushed SHA stays green or fails
  loudly with public annotations).
- tools/v53-watch.sh — the V52 P0 watch-cycle automation (executed here).
- Traceability: report/REQUIREMENT_TRACEABILITY_V53.md; session report:
  report/2026-12-28-v53-delegated-distribution-executed.md.

## 4. What this addendum does NOT decide

- It does not approve a production fleet deployment (VPSxxx stays LOCKED;
  G6 operator sign-off and the existing release discipline still apply).
- It does not lower any evaluator floor or touch the LOCKED evaluator.
- It does not declare G3 PASS: the evaluator decides from real attempt
  evidence, and PASS_LAB/PASS_REAL stay distinct.
