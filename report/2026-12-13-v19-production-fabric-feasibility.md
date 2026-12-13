# V19 PRODUCTION FABRIC FEASIBILITY REPORT — SpeedtestServerSwarm

**Document ID:** SSC-REP-V19-FABRIC  
**Date:** 2026-12-13 (WIB)  
**Mandate:** V19 Part 7 (production fabric resolution)  
**Status:** BLOCKED on operator-owned network assets — **re-confirmed with
live evidence** (fleet audit 2026-12-13); decision package refreshed with
provider documentation verified online 2026-12-13. No purchases made, none
may be made without explicit operator authorization (V19 Part 14).

---

## 1. The requirement (unchanged, exact)

One official CLI session (1.2.0.84, unmodified) pins ONE endpoint and opens
34 TCP + 3 UDP flows sharing one session UUID (protocol evidence: V16/V18
labs). The only final topology class that satisfies zero-relay same-session
distribution remains **Class A: shared VIP + BGP announcement + per-flow
ECMP** — each worker holds the VIP (/32) as a direct serving address; the
fabric router hashes each 5-tuple to exactly one worker; each worker
terminates its own flows in both directions. No transit node. (Constitution
§7.5 C-1; the V18 fabric report's rejection of DNS RR, LVS-DR,
overlay/tunnel, Cloudflare proxy, one-origin anycast and client
modification remains in force.)

## 2. Live capability of the three hosts (V19 fleet audit, 2026-12-13)

| Host | Network (verified live) | Routed prefix? | BGP session? | Shared VIP possible? |
|---|---|---|---|---|
| VPS-0 | 172.16.103.103/23 RFC1918 behind NAT (egress 125.164.211.195, AS7713 Telkom broadband) | No | No product | No |
| VPS-1 | 45.126.249.250/29 provider-owned (AS154197), egress SNAT asymmetry | No (provider prefix) | No BGP-for-VPS product documented; NOC contact only | Not without provider exception |
| V2-2 | 192.168.50.253/24 LXC behind NAT (public 157.20.207.213, AS152436; only 8080 forwarded) | No | No | No |

**Verdict: BLOCKED — live-proven again on 2026-12-13 (V18-F10 unchanged).
No software change on the project side can alter this: the missing assets
are network assets (prefix, ASN, BGP sessions), not code.**

## 3. Decision package (refreshed, provider docs verified 2026-12-13)

### Option A — BYOIP /24 + ASN + BGP at ≥2 providers (the full target path)

| Component | Requirement | Verified reference (2026-12-13) | Indicative cost |
|---|---|---|---|
| IPv4 prefix | globally-announcable /24 minimum (smaller is not internet-routable) | Vultr BGP docs: "You will need at minimum a /24 of IPv4 space" (docs.vultr.com/configuring-bgp-on-vultr, updated 2026-04) | lease ~US$100–250/mo (broker/LIR-dependent) |
| ASN | public AS for anycast across providers | via LIR sponsorship | ~US$10–100/yr |
| BGP sessions | Vultr: free, setup form + ownership verification; neighbor 169.254.169.254 AS 64515, multihop 2, BIRD/FRR examples provided in-console; also available with Vultr-allocated prefixes (no own IP) for single-provider ECMP | docs.vultr.com (verified) | US$0 at Vultr; NetActuate "Basic BGP" with product; OVH Labs BGP Service (≤4 hosts) alternatives |
| Instances | 2–3 fabric workers, ideally ONE location for guaranteed per-flow ECMP + 1 second location/provider for AS redundancy | — | ~US$6/instance/mo (1 GB class) |
| DNS | A-record `speedtest.lumajangnetworks.my.id` → new VIP (operator/Cloudflare — read-only-verified working API access 2026-12-13) | — | US$0 |
| **Indicative total** | | | **~US$130–300/mo + setup** |

Per-flow-distribution caveat (honest): anycast across DIFFERENT locations
relies on each location's upstream ECMP hashing and is not uniformly
guaranteed (per-flow hashing is a property of the ECMP layer; carrier mixes
differ — cf. "Local TCP Anycast Is Really Hard", ipspace.net, and Vultr's
own note that anycast distribution across locations is not guaranteed
even). The safe formation: workers in the SAME location with per-flow ECMP
between instances (Vultr Reserved-IP+BGP HA pattern; NetActuate's ECMP
load-balancing guide is the same class), plus one remote worker for
redundancy. This matches the V18 recommendation.

### Option B — managed shared anycast IP (no own ASN/IP)

NetActuate Shared Anycast IP: US$100/mo per IP + compute. MUST be verified
for per-flow distribution to ≥2 of OUR VMs before adoption (if it is
one-active-origin failover, it does not satisfy the same-session target).
The full BGP platform (US$2,500/mo) remains disproportionate.

### Option C — current provider NOC arrangement (Reload, AS154197)

No documented BGP-for-VPS product; small AS (2 prefixes, ~18 peers).
Possible only via direct NOC communication (cs@rmt-lumajangnetwork.net per
PeeringDB). Recorded as a possibility, not a plan.

### Option D — stay INTERMEDIATE

The live V8 ingress-relay (VPS-1 ingress, VPS-0 backend) remains the
INTERMEDIATE production data plane — honestly labeled, never presented as
the §0.7 final target. All non-fabric gates keep progressing under it.

**Recommendation (for the operator, unchanged in substance): Option A,
minimum formation** — leased /24 + own ASN + 2–3 workers co-located for
per-flow ECMP + 1 worker at a second provider/location; then the A-record
cutover and the Ookla registration review (host IP changes —
operator/portal action). Awaiting explicit authorization; nothing was
purchased.

## 4. Integration readiness on the project side (verified state)

No new component is required when the assets arrive (no over-engineering):

1. **Control machinery — PASS_LAB (V15/V17, unchanged)**:
   controller-signed Ed25519 route leases (NetworkID+NodeID+TTL+nonce,
   per-direction capacity weights with the anti-monopoly clamp), the
   worker applies the VIP /32 to `lo` only while the lease verifies,
   fail-closed on expiry/corruption, re-verify/re-apply/re-announce after
   restart, automatic withdrawal. `STS_ROUTE_ENABLED` stays OFF (default,
   fail-closed) until a real fabric exists and passes the acceptance
   protocol.
2. **Fabric announcement (attaches when assets exist)**: workers with BGP
   sessions run BIRD/FRR; export only the /32 while the VIP is applied
   (the V18 report's BIRD pattern: static blackhole route + export filter
   — withdrawal is automatic when the VIP detaches); `rp_filter=0` on
   fabric workers for the asymmetric return path (already part of the
   applier's lab configuration, re-documented in the fabric runbook).
3. **Loss-channel coherence**: per-flow ECMP can split the TCP PLOSS and
   UDP LOSS flows across workers; the V17 UUID-correlation + signed
   cross-worker loss metadata (`/swarm/v1/loss`) closes this on the Swarm
   side; the L1 harness remains a gate at every acceptance.
4. **Serving-eligibility ladder**: member / online / reachable /
   network-attached / fabric-attached / serving-eligible / serving /
   draining / degraded / offline / revoked — implemented states (V18-F01/F02
   fixes live-proven on the current fleet); capacity weights are
   per-direction and never fake eligibility (Constitution §7.6).

## 5. Honest closing statement (Part 7)

- Production zero-relay fabric on the current three hosts: **BLOCKED —
  live-proven** (no operator ASN, no operator prefix, two NAT-fronted
  hosts, one provider-owned /29).
- The Swarm control machinery is ready to drive a Class-A fabric the moment
  the operator acquires the network assets (prefix + ASN + BGP sessions)
  and authorizes the deployment; the recommended minimum formation and
  cost envelope are above.
- Everything not blocked by the fabric was executed in V19 (configuration
  architecture, installer/migration hardening, parity tests, docs) and is
  recorded in the execution report.
- Gate B ("production routing fabric implemented") in the traceability
  stays **BLOCKED** — no partial credit, no LAB-to-REAL conversion.
