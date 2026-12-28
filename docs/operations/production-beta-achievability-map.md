# Production-Beta Achievability Map — decision-by-decision path from the V39 baseline to BETA_READY

**[V55 status note 2026-12-29:](../context/OPERATOR_DECISION_ADDENDUM_2026-12-29_V55_FINAL_ARCHITECTURE_LOCK.md)** the map's decision
structure is unchanged and remains the authoritative operator path; the V55 reconciliation
(a) recorded the binding final-architecture-lock decisions (100+ node fleet premise,
8080-only, coordination tunnels permitted, VPS-2 = official F-Node ID 16143, VPS-1 = 75239
— both verified read-only), (b) confirmed the honest boundary unchanged (no per-session
two-direction multi-node mechanism for pinned official clients today; D5 platform watch
open; operator conditional routes H52-10 / Speedtest Custom / C-3'-DL-only carried), and
(c) extended the operator queue with Q-V55-1..4 (VPS-1 credential collection, VPS-2
bootstrap-locator correction, registered-host 5060 disposition, carried routes). See
[report/REQUIREMENT_TRACEABILITY_V55.md](../../report/REQUIREMENT_TRACEABILITY_V55.md).

**Status:** OPERATIONS DECISION MAP (session V40, 2026-12-25; operator mandate
2026-12-25: "pastikan semua batasan wajib ditaati … dan target project ini apa
hingga dinyatakan production beta ready. Anda wajib memastikan target masuk ke
production beta bisa tercapai dengan cara apapun dan dimulai dengan metode
reverse engineering antara speedtest client official <> OoklaServer binary
official").
**Position in the hierarchy:** additive operations document below CONTRACT; it
changes NO gate, NO threshold and NO architectural invariant, and where it
summarizes a binding rule the CONTRACT/dated-decision text wins. Every status
quote below is evidence-qualified per CONTRACT §0.
**Evidence basis:** CONTRACT.md (rev. current at `main` `1c7f1c7`), the
Architecture Constitution v1.2, the dated operator decisions (V25/F01 zero-relay
2026-12-16, V30 network entropy 2026-12-18, V34 §2 test discipline 2026-12-19,
V36 fleet closure 2026-12-21, V37 gate tightening 2026-12-22, V38/V39 RE
registers 2026-12-24), `internal/sessioneval/gate.go` (the G1–G6 evaluator as
coded), and this session's V40 evidence bundle.

---

## 1. What "production beta ready" IS (the target, from the docs)

Three distinct gates exist (CONTRACT §0.4) and are never conflated:

1. **BETA_READY (installer handoff)** — all mandatory implementation and
   pre-deployment lab/security/compatibility gates evidenced; zero known
   unresolved critical/high blockers; V16 findings resolved or formally
   dispositioned with evidence; full CI green on the exact release SHA; signed
   tested release candidate at real verified URLs; README/CONTRACT accurate;
   VPS-0 controller live with signed discovery/stable identity/current locator;
   deployed Guest (if present) verified; VPS-1 official F-Node validated
   read-only without disturbing Ookla/UAEG; the three-node development cluster
   passes the physical development acceptance **where network capability
   permits**; generic one-invocation installer + manual VPSxxx runbook complete
   and verified. No beta-ready claim from green CI/kit/tag alone.
2. **BETA_DEPLOYED** — the OPERATOR manually deploys the RC on a fresh VPSxxx
   via the generic installer; automatic same-NetworkID join; automatic
   serving-eligibility evaluation (per V30: through node-controlled, signed
   control-plane state); real results proven, not just enrollment.
3. **PRODUCTION_FINAL** — operator manual acceptance + stability/compatibility
   gates on the same functional build.

The release-gate operationalization (V34 §8 table, coded in
`internal/sessioneval/gate.go`): **G1** client integrity (pinned clients,
explicit selection of 75239, exit 0, an OFFICIAL nonpublishing mechanism,
publication incidents resolved) · **G2** Sasaran-A parity (differential
evidence + ZERO open acceptance items) · **G3** four physical combinations
(01/12/02/012) each covered by a valid non-synthetic official-client attempt
with ≥2 physical hosts per direction ≥1 MB per host, every required role
qualified in BOTH directions, row-02 coordinator payload-free · **ALL_VPS /
ADAPTIVE** tracked alongside · **G4** resilience suite all-PASS with zero open
blockers · **G5** signed RC (amd64+arm64 digests + signed manifest + exact-SHA
green CI + installer/updater labs) · **G6** traceability consistent + reviewer
checked primary evidence + VPSxxx runbook complete + operator acceptance.
Aggregate: ALL gates PASS, else NO-GO. The gate cannot grant deployments by
itself.

Current verdict (V39, unchanged by V40): G1/G3/ALL_VPS/G5/G6 NOT_VERIFIED,
G2/G4 FAIL, ADAPTIVE NOT_RUN → **BETA_READY = NO, VPSxxx LOCKED**.

## 2. The binding constraint corridor (what is allowed / forbidden, from the docs)

| # | Constraint (production-beta class) | Source |
|---|---|---|
| C1 | Official, unmodified Ookla clients ONLY; server adapts to client, never the reverse; no custom/patched clients, no synthetic results, no measurement manipulation | CONTRACT §0.1 |
| C2 | **NO relay / NO proxy / NO tunnel / splice / kernel-forward** — a member node may never carry another worker's measurement payload; any such path is disqualified regardless of naming; `STS_DISTRIBUTOR*` keys are CONFIG_INVALID; the V8 ingress-relay was removed from product (V25/F01) and fleet (V36) | CONTRACT §0.6/§0.7 status updates; network-entropy §5 (V30 §14–15) |
| C3 | **Network entropy**: every node is an independent network island (different ISP/ASN/IP/NAT); provider fabric (BGP/anycast/shared VIP/pass-through L4/NOC steering) is OUT OF SCOPE as a solution path; the solution space is node/server-controlled only | V30 §2; network-entropy-and-node-controlled-routing.md §1–2 |
| C4 | Nodes must be UNIQUE members: one NetworkID, one member record per host, automatic membership, no installed non-member state, controller+node mandatory on VPS-0 (`NodeActive=1`) | CONTRACT §0.2/§0.2.2/§1 |
| C5 | Dedicated hosts: no unrelated/mixed workloads on any swarm host | CONTRACT §0.2.2 |
| C6 | No artificial selection delay / PONG steering (removed, AUD-35); no client-environment tampering for isolated/candidate testing (hosts/DNS/config interception ban, V34 §2); no result misattribution | V34 §2; AUD-35/36/44; D-series Tier 3 |
| C7 | Official-client launch discipline: zero launches until the operator ratifies the AUD-44 procedure class; genuine tests against the intended registered endpoint may use the official result normally (§0.1) | CONTRACT §0.1; AUD-36/44; V38 §3 |
| C8 | Single Controller authority; signed membership/discovery; Guest Worker discovery-only; no new architecture/dependency/infrastructure without measured necessity + approval | CONTRACT §0.2/§0.3/§0.5 |
| C9 | Evidence discipline: LAB vs REAL labels distinct; every pushed SHA CI-green; evidence must reach report/; a technical NO-GO is a valid, reportable outcome; no threshold lowered for a green report | CONTRACT §0.5; network-entropy §6 |
| C10 | DNS round-robin is NOT a per-session split (B4, wire-refuted); multi-A is an availability property only (B5/S3, 1.2.0-proven; 1.3.0 re-test owed) | Constitution §7.5; D-series D3 |

V40 session compliance: all ten constraints held (zero client launches, zero
downloaded-binary executions, zero host/DNS/Cloudflare/registration/fleet/UAEG
mutation, no evaluator/threshold/locked-doc change, no RC, no relay path
touched).

## 3. The dependency graph to BETA_READY (who can close what, in what order)

Legend: [OP]=operator-only decision/ceremony · [EVD]=evidence work (agent-executable
once unblocked) · [VND]=vendor/third-party · [DONE]=already closed.

```
                    ┌────────────────────────────────────────────────┐
                    │ P1  [OP]  Ratify the AUD-44 procedure class     │
                    │      (namespace-hosts instrument + nonpublish- │
                    │      ing genuine-run lane; V38 §3 proposal)    │
                    └───────────────┬────────────────────────────────┘
                                    │ unlocks
        ┌───────────────────────────┼────────────────────────────┐
        v                           v                            v
┌───────────────────┐   ┌───────────────────────┐   ┌─────────────────────┐
│ P2 [EVD] X-series │   │ P3 [EVD] official-    │   │ P4 [OP] G1 nonpub-  │
│ runtime: X1/X2/X3 │   │ client fresh-run lane │   │ lishing gate decision│
│ (harness READY,   │   │ for the RC (G1 lane;  │   │ (gate requires Non- │
│ env CAPABLE)      │   │ U-14-class web lane)  │   │ publishing=="offi-  │
└─────────┬─────────┘   └───────────┬───────────┘   │ cial"; no official  │
          │ X1 outcome              │               │ mechanism exists in │
          v                         │               │ 1.2.0.84/1.3.0.102) │
┌───────────────────────┐           │               └─────────┬───────────┘
│ X1 = per-dial failover│           │                         │
│ PROVEN?               │           │                         │
└───────┬───────┬───────┘           │                         │
   YES  │       │  NO (B7 confirmed)│                         │
        v       v                   v                         v
┌──────────────┐ ┌────────────────────────────────────────────────────┐
│ P5 [OP] D3   │ │ §0.7 per-session stays TECHNICAL NO-GO UNDER       │
│ multi-A on   │ │ CURRENT CONSTRAINTS (valid outcome, C9); G3/ALL_VPS│
│ registered   │ │ then requires an explicit operator gate decision:  │
│ hostname +   │ │ wait for X1-alternative / D5 activation / vendor   │
│ [EVD] steer- │ │ roadmap — OR formally disposition the combination  │
│ ing serving- │ │ gate under the V30 "no BETA gate may rely on       │
│ gate evidence│ │ multi-worker contribution" clause (dated rationale,│
│ → G3/ALL_VPS │ │ CONTRACT §0). NOT the agent's call.                │
│ attempts     │ └────────────────────────────────────────────────────┘
└──────┬───────┘
       │ with P2..P5 resolved → G1/G3 evidence rows become producible
       v
┌─────────────────────────────────────────────────────────────────────┐
│ P6 [OP] close the G2 open items: U-14 live-lane rerun (tied to the  │
│ next RC + fleet reconciliation), U-15 Host Tester (needs operator + │
│ Ookla portal involvement), ratify U-16 + V35-obs-01 (analysis      │
│ delivered V37 §11.4; option A recommended there), U-01 encrypted    │
│ engine [VND] — vendor-gated, formally dispositionable.              │
│ P7 [OP] G4: real-host resilience drills (real-systemd reboot/crash  │
│ soak AUD-18/20 class) on the three-node dev cluster.                │
│ P8 [OP] RC ceremony: cut + sign v1.6.0-beta.3 from a green main SHA │
│ (signer keypair #6 on VPS-0) → G5 (installer/updater labs re-run).  │
│ P9 [EVD+OP] G6: runbook completeness check + reviewer primary-      │
│ evidence pass + operator acceptance sign-off.                       │
└─────────────────────────────────────────────────────────────────────┘
```

**Critical path summary:** P1 (AUD-44) is the keystone — every G1/G3 evidence
row and the entire X-series hang on it. P2 answers the corridor's last open
behavioral question (X1). P4/P5 are the two gate-definition decisions only
the operator can make. P6–P9 are the standing operator items already recorded
in CONTRACT §9 and the V36–V39 pending lists.

## 4. The honest achievability verdict (2026-12-25)

1. **With the current pinned clients (1.2.0.84 / 1.3.0.102) and the current
   gate table, BETA_READY is REACHABLE if and only if the operator takes the
   pending decisions.** Nothing in the source, CI, evaluator or installer
   blocks it agent-side: the harness is delivered and validated (V39), the
   execution environment class is proven capable (V40 T1–T4), the reference
   pins reproduce fresh (V40), the evaluator is strict and green-tested
   (V37), and the fleet is healthy on the beta.2 build (V36/V37 read-only).
2. **The §0.7 per-session multi-node target has exactly ONE live candidate
   mechanism left in the corridor** — X1's per-dial failover (multi-A +
   refuse-under-load, node-controlled, zero-relay). This session's static
   deep-dive (V40) sharpened both sides of that question: the resolver's
   address-consideration limit defaults to 1 (pin-first is structural in
   1.3.0), the dial layer retries only 0x51-pending statuses within a budget
   of 6 and treats ECONNREFUSED as non-retryable at the dial layer, and the
   per-family attempt cache carries status fields that a refusal could
   poison. Both outcomes remain statically possible: the runtime experiment
   (post-P1) is decisive, as recorded.
3. **If X1 disproves per-dial failover**, then under the CURRENT gate table
   BETA_READY blocks on G3 until either an Ookla-side capability change
   (D5/D6 watch — the multi-server engine vocabulary is present in every
   official platform binary and is under active Ookla engineering, but
   config-gated and absent from live config; reopen probes stay cheap and
   passive) or an explicit, dated operator gate decision. Presenting that
   trade-off is this document's job; making it is the operator's.
4. **No constraint may be bent to force the target** (mandate: "dengan cara
   apapun" operates INSIDE the corridor). The corridor's Tier-3 list (relay,
   fabric, client modification, environment tampering, artificial delay,
   result manipulation, DNS-RR-as-split) stays forbidden; every path above
   is node-controlled and evidence-first.

## 5. Cheap standing watches (already wired, no new infrastructure)

- CLI channel version probe (now through 1.7.0): passive HEAD, ~seconds.
- Live-config watch keys (`connectionStrategies`/`serverCount`/`http-download`/
  `serverHTTPFallback`/…): passive GET, ~seconds.
- OoklaServer stable-channel digest: passive download + sha256.
All three re-verified UNMET this session (evidence/passive-probes-2026-12-25.md).
