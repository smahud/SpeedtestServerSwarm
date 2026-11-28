# Architecture & trust model

## One binary, four planes

The same native executable (`cmd/speedtestserver`) runs every role; the role
is configuration (`-role node|master|node+guest`), not a different product.

1. **Authority (offline):** the operator's root ed25519 key never appears on
   any server. It signs: policy documents, release manifests, and the master
   key delegation. The repository and every node embed only the root PUBLIC
   key as the trust anchor.
2. **Control:** Master (initially VPS-0) serves authenticated HTTPS
   (`/swarm/v1/*`): challenge/enroll, members, signed manifest, health.
   Enrollment is automatic after explicit consent — no manual approval
   (binding decision). Guests (optional CF Worker, TypeScript) mirror only
   this metadata plane within Free quotas (100k req/day, 10 ms CPU/inv —
   fetched 2026-11-27) and never carry payload.
3. **Cooperation (P2P):** every node gossips membership + network
   intelligence with bounded neighbor sets (≤32 peers, ≤6 exchanges/peer/min,
   dedup by seenAt, anti-entropy push-pull). No full mesh, no O(N²)
   heartbeats. Nodes keep serving standalone when the Master is unreachable.
4. **Native data:** each node is an independent, complete OoklaServer-
   compatible endpoint. Payload NEVER crosses the Master or a Guest.

## Trust rules

- Manifests: signed, monotonically versioned; rollback / same-revision
  conflict / expiry / foreign network-ID all rejected (tested).
- Trust keys are distinct: root (offline) ≠ master online key ≠ release
  signing key. Rotation/recovery documented in operations/RECOVERY.md.
- Revocation staleness: privileged actions fail closed when trust data is
  stale; the native speedtest service continues standalone.
- Guests cannot enroll, promote themselves, or issue commands.

## Feasibility-informed data plane (P0 conclusion)

Single-session multi-VPS aggregation is UNSUPPORTED for the official CLI
(client pins one endpoint; no redirect surface) — see
`docs/architecture/feasibility.md`. The real cooperative capability shipped
is **multi-user aggregate capacity** (independent sessions land on
independent nodes, e.g. via DNS round-robin), plus shared health/capacity
intelligence. No code path claims per-session aggregation.

## Deployment shape (initial)

- VPS-0 (Master): native daemon + master control API. 8080 TCP/UDP public;
  the master control API rides the SAME 8080 multiplexer under the
  authenticated /swarm/v1/* namespace (fail-closed bearer auth) — there is
  NO separate 8443 listener; that older draft text was removed as a doc
  drift fix (S08). Optional hardening is an authenticated reverse proxy in
  FRONT of 8080, not a second bound port.
- VPS-1 (production reference): untouched in this milestone; cutover plan
  and rollback gate in docs/operations/.
- New members: one binary, one systemd unit, one consent flag at enrollment.
