# V64 Production Beta Verdict (Phase 7)

**Session:** V64, 2026-12-31 (continuation of V63; master prompt V64 —
C-3′ productionization, DNS-bound target identity, native upload
breakthrough). Baseline `3352bf9` → this session's tree (see the commit).
**Answer to the fourteen PART 16 questions**, each with its source:

1. **Apakah domain official sudah dapat diikat secara dinamis dengan IP
   publik target?** YES — `internal/targetid` (signed records, TTL-bounded
   freshness, multi-vantage consensus, TLS-verified reachability) +
   the controller keeper; unit-proven. (V64_TARGET_IDENTITY_AUDIT.md)
2. **Apakah setiap F-Node dapat menjadi target secara independen?** YES —
   the target is a hostname config (`STS_C3_TARGET_HOSTNAME`), resolved
   live; IP literals refused; nothing is pinned to VPS-1.
   (V64_TARGET_IDENTITY_AUDIT.md §4)
3. **Apakah target identity aman terhadap perubahan DNS?** YES within the
   recorded model (TTL-window freshness + rotation rebind + lease-side
   backstop + split-horizon fail-closed); the recorded residual is a
   simultaneous compromise of ALL vantage resolvers.
   (V64_TARGET_IDENTITY_AUDIT.md §5)
4. **Apakah C-3′ sesuai dengan keputusan V30/V55?** The compliance matrix
   is delivered: DL-form compliant + node-controlled; the source-address
   interpretation requires EXPLICIT operator ratification for production
   (requested, not presumed — the machinery ships default-OFF).
   (V64_DSR_COMPLIANCE_AND_QUALIFICATION.md §1–2)
5. **Apakah ada pasangan target-worker yang benar-benar eligible?** NO on
   the current 3-node fleet (evidence-based matrix; the VPS-1 edge RST,
   VPS-0 conntrack rewrite, VPS-2 has no eligible partner). The
   prerequisite remains the VPSxxx-class egress-permissive host; the
   authorization machinery to onboard it is now implemented.
   (V64_DSR_COMPLIANCE_AND_QUALIFICATION.md §3)
6. **Apakah DSR real-fleet berhasil sampai client?** PARTIALLY: V61 proved
   worker→client DSR replies arrive (two client vantages); the SESSION is
   then killed by the VPS-1 provider edge (external block). On a
   different axis, V64-D1/D2 proves the client happily accepts a
   different-host server for the target identity (the client-side half
   of DSR acceptance). (evidence/v64-c3-tls + V61 register)
7. **Apakah TLS hostname valid pada worker?** MOOT in the best way: the
   official measurement client does not enforce hostname-matching
   certificates — the worker's own valid certificate suffices (PASS_REAL,
   V64-D1/D2). No SNI-selection, key sharing or properties change needed.
   (evidence/v64-c3-tls/README.md)
8. **Apakah DL multi-node berhasil pada official CLI?** NO —
   BLOCKED_EXTERNAL (the provider edge; unchanged per the V63 reference
   lock `DL_PASS_REAL=BLOCKED_EXTERNAL`). The implementation is now
   production-ready for the first eligible fleet.
   (V64_C3_REAL_FLEET_EXECUTION.md §4)
9. **Apakah UL multi-node berhasil pada official CLI?** NO — mechanism
   absent for stock clients (runtime-proven on both web and CLI lanes;
   the only unobserved surface remains the mobile suite payload).
   TECHNICAL NO-GO UNDER CURRENT CONSTRAINTS, restated with the full
   closure table. (V64_UPLOAD_BREAKTHROUGH.md)
10. **Apakah seluruh payload benar-benar dilayani node fisik yang
    diklaim?** YES for every session recorded this session (full
    UUID-attributed server-side byte reconciliation on VPS-2; zero
    unattributed bytes). (V64_OFFICIAL_CLI_ACCEPTANCE.md)
11. **Apakah WireGuard tetap berfungsi sebagai coordination-only?** YES —
    re-verified live: overlay RUNNING, 2/2 direct peers, fresh
    handshakes, relay idle, zero in-tunnel drops; no payload in the
    tunnel; UDP 8080 compatibility unchanged. (V64_BASELINE_AUDIT.md §4)
12. **Apakah tidak ada measurement payload transit?** Confirmed for every
    production surface today (single-node serving everywhere; the C-3′
    DL form transits only connection admission when activated — and UL
    stays unactivated). (V64_DSR_COMPLIANCE_AND_QUALIFICATION.md §1)
13. **Apakah seluruh layanan existing tetap normal?** YES — fleet 3/3
    healthy on beta.10 through the session; both F-Node listings live;
    production endpoints served full official sessions (this session's
    own rows); no configuration, DNS, properties or host mutation
    beyond read-only observation; zero rollback events needed.
14. **Apakah project layak memasuki Production Beta?** **BETA_READY:
    NO** — the same two hard blockers as V63 stand (DL: external edge
    blocker needing the VPSxxx-class host; UL: platform mechanism
    absent), plus the now-explicit operator ratification item for the
    C-3′ source-address interpretation. Production Beta remains gated
    on the operator's VPSxxx deployment decision — which the V64
    mandate itself says waits for project readiness. **What V64 changed:
    the moment such a host exists and the interpretation is ratified,
    the target-identity + steering machinery is code-complete to
    authorize, bind, serve, attribute and roll back without further
    engineering.**

## Gate evaluation (unchanged floors)

- G1 PASS · G2 PASS · **G3 FAIL (honest: DL blocked-external; UL
  mechanism-absent)** · G4 PASS · G5 process PASS (session fixes are the
  beta.11 candidate: the C-3′ machinery + target identity; the WGR3
  relay-key hardening from V63 remains queued) · G6 NOT_VERIFIED
  (operator sign-off).
- Evaluator untouched; no floor, threshold, or G-definition changed.

## Carried operator queue (updated)

| Item | Status after V64 |
|---|---|
| VPS-1 provider edge RST-kill (Q-V61-1) | UNCHANGED external P0 |
| VPSxxx-class egress-permissive host (procurement) | UNCHANGED — now the ONLY DL_PASS_REAL prerequisite; machinery ready |
| C-3′ source-address production interpretation | NEW — formally requested with the compliance matrix (V64_DSR_COMPLIANCE §2.1) |
| WGR3 asymmetric relay signing keys | designed (V63), implementation still queued (not forgotten; lower priority than the mandate's A/C/E slices) |
| VPS-0 stale `controller.lumajangnetworks.my.id` record | cosmetic (nothing consumes it); operator cleanup optional |

## Evidence classification used in this session

IMPLEMENTED (targetid + steer machinery, unit/integration/race-proven) ·
PASS_REAL (V64-D1/D2 TLS cross-hostname + attribution; watch cycle) ·
BLOCKED_EXTERNAL (DL multi-node) · TECHNICAL_NO-GO (UL multi-node under
current constraints) · NOT_RECORDED (web-lane TLS re-test; live
pair-qualification probing subsystem; ingress-side IPVS automation).
No classification was mixed or softened.
