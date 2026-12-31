# V64 Target Identity Audit (Workstream A — DNS-bound target identity)

**Mandate:** PART 5 — bind each F-Node's official domain identity to its
live public address, dynamically and safely; every F-Node selectable as a
target independently; secure against DNS changes, stale records and
poisoning.

## 1. Live DNS evidence (the audit this workstream demanded)

Collected fresh this session (see V64_BASELINE_AUDIT.md §2): multi-vantage
resolution agrees on every fleet domain (no split-horizon observed today);
both F-Node A records are the HOST addresses (not NAT pool IPs — clients
reach the edge-NAT'd daemon through them); TTLs 300 (lumajangnetworks),
1 (kudus), 300 (yapsidarussalam DDNS); the platform listings map
{hostname → Server ID} = {lumajangnetworks → 75239, kudus → 16143}; both
endpoints serve valid LE certificates with correct SANs on 8080.

Key dynamic-identity fact proven live: VPS-0's attachment IP was stale
while DNS was current — the system MUST bind targets by hostname +
fresh resolution, never by remembered addresses.

## 2. The threat model this design must close (per the mandate)

| Threat | Closure (implementation) |
|---|---|
| IP changes under a hostname | records carry DnsTTL + DnsObservedAt; a record is only serving-eligible while `now − DnsObservedAt ≤ clamp(TTL, 60..3600)`; the keeper re-observes on a bounded cadence and leases re-bind automatically on rotation |
| Stale/bogus record from a node's self-announcement | identity records are CONTROLLER-SIGNED (ed25519, same anchor discipline as membership/leases); a node announcing an IP is never trusted — the controller's own multi-vantage observation is the only source |
| DNS poisoning / split-horizon | resolution cross-checks the host resolvers + 1.1.1.1/8.8.8.8/9.9.9.9; ANY disagreement sets the split-horizon flag and the record FAILS CLOSED for serving |
| Replay/rollback | per-target monotonic `rev` + `nonce`; expiry (`ExpiresAt` with ±300s skew); NetworkID binding |
| "DNS answered but nothing serves there" | every record's `reachable` bit requires a successful TCP + FULL-VERIFICATION TLS probe (ServerName = the target hostname, system roots) against the resolved address; the served leaf's sha256/SANs/notAfter are captured into the record |
| Hardcoded IPs | the scheduler config takes a HOSTNAME and refuses IP literals at validation (`STS_C3_TARGET_HOSTNAME`); the resolved address lives ONLY in signed, TTL-bounded records |

## 3. Implementation (IMPLEMENTED; unit tests green; race clean)

- **`internal/targetid/targetid.go`** — the signed `Record` (identity
  triple {NodeID, ServerID, Hostname} + IPv4/port + TLS identity + DNS
  evidence {TTL, observedAt, resolvers, split-horizon} + reachability +
  rev/issued/expires/nonce), `Envelope` + `SignRecord`/`VerifyRecord`
  (routeplan-identical discipline), multi-vantage `Resolve` with raw-wire
  DNS queries (TTL capture needs the wire — `net.Resolver` hides it;
  compression-pointer parsing with loop guards), `ProbeTLS`
  (full-verification handshake, leaf capture), `Observe`, and the
  `ServingEligible` fail-closed gate.
- **Controller keeper** (`internal/control/steerscheduler.go`
  `StartC3TargetKeeper`): background observation cycle (DNS + TLS probe
  OUTSIDE the API lock, commit under it), re-signs on change/near-expiry,
  persists `c3_target.json`, audits every observation; a failed
  observation keeps the previous record only until ITS OWN freshness gate
  lapses — then the scheduler withdraws every steering lease (fail
  closed, never frozen open).
- **Lease binding** (`routeplan.SteeringLease`): every worker lease
  carries the target identity triple, the resolved VIP, and the record's
  `rev` + sha256 digest — an auditable, verifiable chain
  worker-lease → exact target-identity revision. Rotation rebinds;
  staleness withdraws.
- Node-side, the steer agent additionally enforces the target-observation
  freshness window LEASE-SIDE (defense in depth: even a consumer that
  only checks the lease cannot serve a target whose DNS observation has
  lapsed).

## 4. The mandate's four deliverable questions

1. **Apakah domain official sudah dapat diikat secara dinamis dengan IP
   publik target?** YES — implemented and unit-proven (freshness gates,
   rotation rebind test, split-horizon fail-closed test); live DNS data
   for all three fleet domains banked as baseline evidence.
2. **Apakah setiap F-Node dapat menjadi target secara independen?** YES
   — the target is a config value (`STS_C3_TARGET_HOSTNAME` +
   `STS_C3_SERVER_ID`), resolved per-scheduler; nothing is pinned to
   VPS-1; the V63 "VPS1 as permanent target" anti-pattern is structurally
   impossible (hostname + fresh DNS each time).
3. **Apakah target identity aman terhadap perubahan DNS?** YES within the
   recorded model: TTL-bounded freshness (clamped 60..3600s), keeper
   cadence, automatic rebind, lease-side backstop, and the withdrawal
   path when the identity lapses. A DNS change is picked up within one
   keeper cycle + TTL window; the stale address is never served past its
   own record's window.
4. **Signed-control-plane requirements** (expiry, revocation, replay,
   NetworkID/NodeID binding): all present (see §2 table); verified by
  `TestRecordSignVerifyRoundtrip`, `TestSteerSchedulerTargetRotationRebinds`,
   `TestSteerSchedulerStaleTargetWithdraws`,
   `TestSteerLinkLeaseNetworkBinding`, namespace-disjointness tests.

## 5. Honest limits

- `Observe` runs from the CONTROLLER's network vantage(s). A
  split-horizon that ALSO fooled 1.1.1.1/8.8.8.8/9.9.9.9 simultaneously
  would not be detected by this design (recorded residual; the TLS probe
  still requires the address to serve the target's protocol+cert, which
  raises the bar for a useful attack).
- The TLS probe verifies the cert CHAIN; the official client's own
  acceptance is LAXER (V64-D1/D2 proved cross-hostname certs are
  accepted — see the C-3' report), so the identity record's TLS gate is
  STRICTER than the client it protects. That is the correct direction.
- This workstream makes no production-deployment claim: the keeper +
  scheduler are exercised in unit/integration tests; fleet activation
  rides the release + operator gates (default OFF).
