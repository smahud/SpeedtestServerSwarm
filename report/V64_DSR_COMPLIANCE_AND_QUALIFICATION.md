# V64 DSR Compliance and Qualification (Phase 2)

**Mandate:** PART 6 — formal reconciliation of C-3′ DSR against the V30
network-entropy and V55 final-architecture-lock decisions, the
source-address authorization question, and the fleet qualification
matrix. No provider bypass, no silent interpretation.

## 1. The compliance matrix

| Persyaratan | V30 (2026-12-18) | V53 (2026-12-28) | V55 (2026-12-29) | C-3′ (V63 lock / V64) | Verdict |
|---|---|---|---|---|---|
| Shared public VIP / anycast / BGP prohibited | OUT OF SCOPE as solution path | C-3′ authorized as RESEARCH (delegated serving on behalf of VPS-1) | S-2: research authorization stands; production acceptance does NOT follow | VIP = the TARGET's OWN registered address (single owner); no multi-node announcement, no ECMP, no fabric | **NOT the prohibited construct** — but same-family resemblance means production needs explicit operator ratification (this report, §2) |
| Measurement payload must not transit another member | Binding (V30 §14–15) | DL payload via worker DSR = no-transit PROVEN (lab) | V55-05 functional relay definition; transit prohibition BINDING | DL: only the connection ADMISSION transits the ingress; payload egresses worker→client directly. UL: client payload MUST transit the ingress | **DL: compliant within the authorized C-3′ form. UL: NON-COMPLIANT for production** (the documented half-duplex INTERMEDIATE — research-only, V55 S-2) |
| Coordination tunnels allowed, payload tunnels not | — | — | V55-04 permitted; V55-05 payload transit banned | WireGuard overlay = coordination only (re-verified live this session, rev 496, 2/2 direct peers) | **COMPLIANT** (standing) |
| No provider packet steering / NOC dependency | Binding | — | §97 restriction set stands | C-3′ is node-controlled (IPVS + tunnels on operator hosts); zero provider involvement | **COMPLIANT** |
| No source-address spoofing without network authority | — | — | implied by §97/§9 | Worker replies carry the target's address (conntrack reverse translation of DNAT) — the ADDRESS OWNER is the operator, but the PROVIDER edges treat non-/29 returns as spoofing (V61 RST-kill; V62-s2 uRPF) | **BLOCKED_EXTERNAL on the current fleet** (VPS-1 edge) — provider-side, not fixable by software |
| Official client unmodified / results authentic | Binding | Binding | Binding | V64-D1/D2: full official session EXIT=0 persisted=false with target identity ≠ serving node (PASS_REAL) | **COMPLIANT** (and newly proven at the TLS layer) |
| OoklaServer.properties untouched | — | Binding | Binding | No properties change anywhere (V64 changed zero fleet properties) | **COMPLIANT** |

## 2. The eight PART 6 questions, answered with evidence

1. **Apakah DSR dengan source IP target merupakan penggunaan shared public VIP?**
   NO — mechanically different: the V30/V55 prohibition targets an
   address ANNOUNCED BY MULTIPLE NODES simultaneously (fabric ECMP/anycast
   class). C-3′ never announces anything; the target's address appears
   only as the reverse-translated source of connections that were
   addressed to the target, from the node the controller authorized.
   Verdict: not the prohibited construct — but because the family
   resemblance is real (a client sees one address served by several
   hosts), **production use requires the operator's explicit
   ratification of this interpretation. No such ratification is presumed
   by this session.**
2. **Apakah penggunaan source IP target oleh worker sah (pemilik + provider)?**
   Owner side: YES — the operator owns the target, the workers and the
   domain (intra-fleet delegation is an operator decision, which the V53
   delegated-distribution mandate already is). Provider side: BLOCKED —
   VPS-1's edge RST-kills non-/29 return paths (V61, replicated from two
   client vantages on 8080 AND production 8080) and VPS-1 egress is uRPF
   (V62-s2); VPS-0's home router conntrack rewrites foreign sources
   (V54/V61). The only provider-permissive host is VPS-2 (Proxmox,
   VERIFIED-STRONG) — and VPS-2 cannot be its own worker.
3. **Bekerja tanpa provider packet steering?** YES — node-controlled only.
4. **Memenuhi larangan payload relay?** DL: yes (admission transits; payload
   DSRs — V53 lab proof + V61 live infrastructure proof). UL: NO — the
   client's upload payload must transit the ingress to reach workers
   (functional relay per V55-05). UL stays research-only.
5. **Koneksi benar-benar berakhir pada worker?** YES — V61: the production
   daemon on VPS-2 terminated steered connections (conn_open/handshake/data);
   V64-D1/D2: a FULL official session terminated on VPS-2 with complete
   server-side UUID attribution while the client saw target identity 75239.
6. **Client menerima source identity secara normal?** YES (PASS_REAL) —
   V64-D1/D2 completed EXIT=0; the client reports the TARGET identity with
   the serving node's IP and full attribution.
7. **TLS hostname tetap valid?** YES for the official CLI lane — V64-D1/D2
   prove the client accepts the worker's own valid certificate even with a
   different hostname (the lane does not enforce hostname matching).
   No key sharing, no properties change. (Web lane: not re-tested this
   session — recorded residual.)
8. **DL dan UL tanpa asimetri relay?** NO for UL on current evidence: the
   official clients' upload engines are single-server (V52/V63, runtime-
   proven both web and CLI lanes), so any multi-node UL under C-3′ implies
   ingress transit = the documented INTERMEDIATE. UL production remains
   blocked pending either a platform change (watch) or an explicit
   operator acceptance of the asymmetry (which the V64 mandate itself
   states does NOT exist).

## 3. Fleet qualification matrix (from PROVEN evidence; no bypass attempted)

`TARGET × WORKER × DIRECTION × TRANSPORT`, current 3-node fleet, all cells
from V54/V61/V62-s2/V64 evidence:

| Target | Worker | Transport | DL viable? | UL viable? | Binding constraint (proven) |
|---|---|---|---|---|---|
| 75239 (VPS-1) | VPS-0 | fou-IPIP via UDP-3902 forward (V61 recipe) | PASS_INFRA worker-side; **edge kills session** (RST ~60 ms after worker reply, TTL-51 middlebox) | same edge block | provider edge (Q-V61-1) |
| 75239 (VPS-1) | VPS-2 | vxlan-DR via UDP-8080 forward (V61 recipe) | PASS_INFRA worker-side (full steered connections to the production daemon); **edge kills session** | same edge block | provider edge |
| 16143 (VPS-2) | VPS-0 | fou-IPIP | worker replies rewritten by home-router conntrack (V54/V61) | same | NAT (VPS-0) |
| 16143 (VPS-2) | VPS-1 | any | VPS-1 egress uRPF drops foreign-source replies (V62-s2) | same | provider edge (VPS-1) |
| any | VPS-2 | — | VPS-2 is the ONLY egress-strong worker (VERIFIED-STRONG) — but with no eligible TARGET on this fleet | — | fleet composition |

**Conclusion (unchanged from V62-s2, now with the V64 identity layer
complete):** zero viable {target, worker} pairs on the current fleet.
The prerequisite remains ONE VPSxxx-class egress-permissive host
(operator procurement — planned). The V64 implementation is ready to
serve it: the moment such a worker enrolls, the operator allow-list
(`STS_C3_WORKERS`) + the target-identity keeper + the steerlink machinery
authorize and manage its serving without further code.

## 4. What this session did NOT do (honest scoping)

- The qualification matrix above is EVIDENCE-BASED (proven facts), not a
  live probing subsystem (per-pair automated probes of handshake/MTU/RST
  behavior). The authorization layer is code (allow-list + eligibility +
  identity gates); the measurement layer of qualification remains a
  documented future slice — recorded here so nobody mistakes the matrix
  for a product feature.
- No operator ratification of the §2.1 interpretation was sought or
  presumed (this report IS the request for it, per PART 6's instruction to
  document and ask before implementing production-dependent
  interpretations; the V64 implementation ships default-OFF).
