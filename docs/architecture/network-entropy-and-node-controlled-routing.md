# Network Entropy and Node-Controlled Routing — Canonical Architecture

**Status:** CANONICAL (operator decision V30, 2026-12-18) · **[V55 update 2026-12-29:**
the operator addendum
[OPERATOR_DECISION_ADDENDUM_2026-12-29_V55_FINAL_ARCHITECTURE_LOCK.md](../context/OPERATOR_DECISION_ADDENDUM_2026-12-29_V55_FINAL_ARCHITECTURE_LOCK.md)
permits WireGuard-inspired and equivalent COORDINATION channels (control-plane only) on
top of this field condition — it does NOT reopen the prohibited provider-fabric family
(BGP / shared public VIP / Anycast / provider packet steering / DNS payload manipulation /
MITM stay out of scope as production paths), and no coordination channel may carry another
member's measurement payload (V55-05 functional relay definition). The ~100-node
heterogeneous fleet premise (V55-01/02: guaranteed public TCP/UDP 8080, NAT-fronting
allowed) extends exactly this field condition to real scale.** · supersedes the provider-fabric path
as a solution route (see [OPERATOR_DECISION_ADDENDUM_2026-12-18_NETWORK_ENTROPY.md](../context/OPERATOR_DECISION_ADDENDUM_2026-12-18_NETWORK_ENTROPY.md))
**Language note:** repository architecture docs are kept in English; the binding operator text is the
Indonesian addendum above.

## 1. Field condition (binding)

Every VPS/Swarm Node lives on a DIFFERENT, independent network ("network entropy"):
different ISP/ASN, public IPv4/IPv6, NAT/firewall policies, MTU, latency, loss and capacity.
No assumption of a shared provider, ASN, subnet or routing domain is valid. Each node is an
**independent network island** controlled only through its own OS plus Swarm coordination.

## 2. What is IN and OUT of scope

| IN (node/server-controllable) | OUT OF SCOPE (V30 §2) |
|---|---|
| Node-local listeners, firewall, NAT, socket management | BGP shared prefix / cross-VPS anycast |
| Dynamic endpoint registry with signed membership | Shared public VIP / L2 / L3 network |
| External (out-of-node) reachability verification | Provider pass-through L4 / packet steering |
| Signed session/endpoint records, expiry, revocation | Provider NOC steering the datapath |
| Capacity-aware, direction-aware scheduling | Purchasing ASN/prefix to unify networks |
| Control-plane metadata exchange | Carrying measurement payload through a member node |

## 3. Current implementation truth (what exists TODAY, verified live 2026-12-18)

- **Fleet:** 3 members on one NetworkID, controller on VPS-0 (controller+node), official F-Node
  on VPS-1 (Server ID 75239), third development node on VPS-2. Registry rev 395, all healthy and
  reachable through per-node public endpoints (`speedtest.yapsidarussalam.or.id` — the VPS-0
  canonical Controller locator since the V44 correction of 2026-12-25; the V19-era
  VPS-1-zone controller hostname is SUPERSEDED,
  `speedtest.lumajangnetworks.my.id`, `kudus.an-group.my.id`). Heartbeats are signed; discovery
  is signed and serves admin_pub; TLS is per-node Let's Encrypt (wildcard) with automated
  renewal hooks; the VPS-0 controller pair is a static copy expiring 2027-03-11 (AUD-13 open;
  the VPS-0 domain's own Let's Encrypt pair `/etc/speedtestserver/tls/le-*.pem`, valid to
  2027-02-25, is the canonical-domain pair the V44 correction switches to).
- **Control plane (IMPLEMENTED):** membership, signed discovery, signed heartbeat with
  endpoint/capacity/epoch (registry rev/epoch observed live), executor task channel, per-session
  UUID attribution, typed evaluator (`internal/sessioneval`, `cmd/sessioneval`), route leases +
  capacity-weighted scheduler (V15, PASS_LAB only — requires a fabric lease to serve), and the
  opt-in runtime distribution guard `internal/native/distributionguard.go` (F04, PASS_LAB).
- **Data plane today:** each node terminates its own connections; single-session distribution
  only ever worked through a provider-emulating ECMP fabric in LABS (V9/V15) — that fabric path
  is OUT OF SCOPE as a production solution per V30. **No referral mechanism to make the
  unmodified official client open measurement connections to additional worker endpoints has
  been evidenced** (see the referral feasibility research). Therefore physical multi-node
  serving of one official session is NOT currently achievable on the production fleet — the
  zero-relay §0.7 verdict stays NO-GO/BLOCKED pending that proof.

## 4. Target architecture (design, status per element)

1. **Dynamic endpoint registry (partially IMPLEMENTED):** nodes publish endpoint + capability;
   the controller keeps freshness/health and must treat "online", "reachable" and
   "serving-eligible" as separate states. Gap: automated external reachability verification and
   per-endpoint expiry/revocation are not yet enforced as a serving gate.
2. **Signed endpoint verification (IMPLEMENTED for control plane; serving gate partial):**
   membership/discovery/heartbeat are Ed25519-signed today; endpoint records themselves need
   expiry + external probe proof before eligibility.
3. **Worker eligibility (partially IMPLEMENTED):** health/heartbeat exist; serving gate
   `STS_SERVING_GATE`/route-lease logic exists but production templates do not mandate it.
4. **Signed session delegation (NOT IMPLEMENTED — design only):** see
   [server-advertised-endpoint-delegation.md](server-advertised-endpoint-delegation.md). Blocks
   on the R1–R5 proof.
5. **Capacity-aware scheduler (IMPLEMENTED, PASS_LAB):** direction-aware weights exist; must be
   re-pointed from fabric leases to direct-serving eligibility once SAED is proven.
6. **Direct client-to-worker serving (BLOCKED on feasibility):** the client must be able to
   open measurement connections to worker endpoints by itself, per session, without payload
   transiting VPS-1 or any other member.
7. **Failure and recovery model (partial):** controller-outage behavior, peer census fail-open
   semantics and evaluator honesty are implemented and lab-tested; full physical recovery drills
   (AUD-18/20) remain open.

## 5. Zero-relay invariants (unchanged, V30 §14–15)

A member node may never carry another worker's measurement payload; metadata/control may
traverse the controller. Any relay/proxy/tunnel/splice/kernel-forward path that makes a member
a payload transit is DISQUALIFIED as zero-relay regardless of naming.

## 6. Failure honesty requirements

Under-distributed sessions must not PASS (evaluator + guard); a technical NO-GO is a valid,
reportable outcome; PASS_LAB and PASS_REAL remain distinct labels; no requirement may be
lowered to obtain a green report.
