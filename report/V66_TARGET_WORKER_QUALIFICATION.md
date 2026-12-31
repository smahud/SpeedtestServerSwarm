# V66 — Target/Worker Qualification and the Infrastructure P0 Gap Closure

**Workstream:** V66 Part 11 (P0-01..P0-06) + Part 14 (taxonomy discipline)

---

## 1. The five-axis qualification matrix (P0-04) — IMPLEMENTED

`internal/control/workerqual.go`. One verdict per cell of:

```
TARGET × WORKER × DIRECTION × CLIENT_FAMILY × TRANSPORT
```

with the twelve mandated concerns separated into independently-evaluated, individually-recorded legs:

| Leg | Meaning | Fail condition (examples) |
|---|---|---|
| Membership | controller-SIGNED registry member, not revoked, not the target node, not outside the operator allow-list (`STS_C3_WORKERS` RESTRICTS — never expands) | ghost, revoked, target itself, unlisted |
| Classification | node-intelligence record not in CONFLICT; role is worker-capable | `ClsStateConflict`, non-serving role |
| Health | member self-report | not `healthy` |
| Reachability | controller-verified external path | not reachable |
| Measurement | DIRECTION-SPECIFIC measured capacity evidence exists | no measured DL capacity (for a DL cell) |
| Direct-client | member accepting new work | `draining` |
| Provider | no restriction signal recorded | classification conflict or draining |
| TLS identity | the PAIR's target identity carries an intact, unexpired served certificate | missing/expired TLS evidence |
| DL eligibility | lease-backed DL serving authority exists for this pair (V65-8.2 form) | missing capacity evidence |
| UL eligibility | worker-side UL serving authority requires a client-side steering mechanism not yet proven | always today (honest, per-pair, not universal) |
| Current capacity | measured direction capacity ≥ 1 Mbps floor (weight-bearing evidence) | sub-floor/zero |
| Session load | capability evidence FRESH (last heartbeat within 300 s ≈ 10 missed 30 s heartbeats) | stale evidence |

**"Online" is not qualification** — a healthy+reachable member with no measured capacity (test `TestSteerSchedulerDynamicEligibilityDefault` extension: `n-bare`) or stale evidence (`n-stale`) receives NOTHING.

**Client-family axis:** qualification evidence exists only for the official CLI family today (the V66 lab runs); web/android/ios/desktop cells fail closed with the recorded reason `no qualification evidence for client family …` — honest per-family status, revisited as evidence lands (mirrors Part 8; never a universal no-go).

**Direction axis:** the dl×cli cell is the only eligible cell today; the ul×cli cell records the exact mechanism gap. The scheduler's withdraw path now carries the failed-leg reasons in the directive note (audit surface).

**Operator surface:** `QualificationMatrixLocked` + `FormatQualificationMatrix` render the full grid (members × 2 directions × 5 families under the configured transport).

## 2. P0-01 — Worker DNS TTL consistency — CLOSED

`TargetFresh` (`internal/swarm/steeragent.go`) previously floored the TTL at 60 s and added `LeaseSkewSec = 300`, so a 1-second TTL could read "fresh" for ~360 s. Now: `age < 0` rejected (future-dated observation fails closed), TTL ≤ 0 → conservative 300 s default, > 3600 → clamp, otherwise **the observed TTL honored exactly** — no floor, no skew. `TestTargetFreshTTLConsistency` (13 cases) pins the semantics, including ttl=1 stale at age 2 and age 61.

## 3. P0-02 — Explicit TargetNodeID validation — CLOSED

`SetSteerScheduler` validates the configured `STS_C3_TARGET_NODE_ID` when present: the member must exist, must not be revoked, and its endpoint host must EQUAL the target hostname exactly (`endpointHostMatches` — URL-parsed hostname comparison; the substring-thief class is regression-tested). Resolution-time (`resolveTargetNodeIDLocked`) re-validates.

## 4. P0-03 — DNS observation hardening (multi-address) — CLOSED

See `V66_ACTIVE_PROTOCOL_DISCOVERY.md` §1.2 for the research finding. Implementation: `parseA`/`queryA`/`queryAOnce` now return the COMPLETE address list (per-message dedup; chain-min TTL); `Resolve` compares per-vantage address SETS (canonical dedup+sort key) — same set in different order is NOT split-horizon; union > 1 address sets `MultiA` and the record is NEVER serving-eligible (`ServingEligible` gate names the addresses); `DnsAllIPv4` (sorted) recorded for audit; the keeper re-records on MultiA state change. AAAA handling remains as established in V64/V65 (the record is IPv4; v6 observations are recorded-not-served) — the multi-A closure removes the last false-positive class on the v4 surface.

## 5. P0-05 — Production transport enforcement — CLOSED

Every C-3′ transport (fou-ipip | vxlan | direct) is RESEARCH-ONLY: the ingress remains a transit for steered packets (not the zero-relay final form). A WARNING is no longer enough — `steerSchedulerConfigFromEnv` REFUSES to enable the scheduler without `STS_C3_RESEARCH=1` (CONFIG_INVALID, exit 78). The lab (`tests/v53`) sets it deliberately; a production .env carrying `STS_C3_*` without the acknowledgment fails closed. Postures are now explicitly separated: research-only mechanism / controlled-lab mechanism / production-eligible mechanism (none of the C-3′ transports is production-eligible today). `STS_C3_LOCAL_PORT` remains bounded to the operator's declared local serving port and opens NO additional public listener (the daemon's public surface stays TCP/UDP 8080).

## 6. P0-06 — Executor verification — CLOSED

1. **Actual Linux backend:** the iptables/nft backends invoke the resolved system binaries (`iptablesBinary`/`nftBinary`, closed path set, never caller-supplied); the REAL netfilter exercise is the `v53-dsr-lab` CI job (root, netns, real iptables — the same job that caught C12). This sandbox has no iptables/nft binaries — honestly recorded: local coverage uses the stateful stub (simulated kernel), CI is the actual-backend authority.
2. **Rule ownership:** every iptables rule now carries the same `sts-c3 <vip>` comment marker the nft backend uses (`-m comment --comment "sts-c3 <vip>"`) — `TestSteerLinkIPTablesRulesCarryOwnershipMarker`.
3. **Restart reconciliation + stale rule removal:** new typed `steerreconcile` op — the daemon passes its LIVE (re-verified durable) keep-set; every MARKED rule not in the set is deleted (iptables: `-S` parse + exact-spec `-D`; nft: marker handles). FOREIGN unmarked rules are NEVER touched. Wired at every daemon-restart path: valid lease → keep-set carries it; invalid/expired → empty sweep; never-applied → empty sweep; corrupt state → empty sweep before the error surfaces (`loadSteerLease` + `steerStartupReconcile`; `TestSteerStartupReconciliation`).
4. **Partial application failure + transaction rollback:** V65-4.7 transactionality retained (`TestSteerLinkIPTablesAddIsTransactional` — second-lane failure rolls back the first lane; `TestSteerLinkIPTablesDelFailureIsFailVisible`).
5. **Cleanup verification / idempotency:** absent-as-success deletes with post-probe; duplicate add = present-check success; reconcile is idempotent (re-run removes 0) — all covered in the new `TestSteerReconcile*` suite.
6. **Delete-only direction:** `steerreconcile` grants no privilege and stays available while acceptance is disabled (V16-06 precedent; `TestSteerReconcileRunsWhileDisabled`).

## 7. Taxonomy discipline (Part 14) — restated in implementation terms

H-Node (VPS0) remains the controller; F-Node status (VPS1/VPS2) is official registration, never synthetic. The qualification matrix's classification leg reads the verified node-intelligence record (conflict blocks serving); membership/classification/official-registration/worker-eligibility are never conflated — a member can be fully swarm-eligible and still not F-Node, and promotion needs the official Ookla process (out of our hands).

## 8. What remains open (honest)

- The five-axis matrix's client-family axis has exactly one evidence-backed family (CLI); the others fail closed by design until evidence lands.
- `STS_C3_RESEARCH` acknowledgment is configuration-level; a signed per-network research authorization token was NOT implemented (recorded as a possible future hardening; not mandated).
- Executor "actual backend" evidence remains CI-dependent (see §6.1).
