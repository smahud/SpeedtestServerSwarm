# Operator Decision Addendum — 2026-12-30 (V59)

**Session:** SSC-V59. This addendum records the operator's NEW V59 master
prompt requirements (supplied 2026-12-30, labeled "MASTER PROMPT V59 —
CONNECTION LIFECYCLE BREAKTHROUGH, VERIFIED NODE INTELLIGENCE, TRUE
DISTRIBUTED MEASUREMENT & ENTERPRISE PRODUCTION BETA COMPLETION") as
binding project requirements, AND the fresh fleet information supplied
with it. As with every addendum of this series, operator statements are
recorded faithfully; agent interpretations are labeled as such. The
master prompt text itself is preserved in the session record, not
re-pasted here.

## 1. Operator-supplied fleet information (Part 2 of the prompt)

1. **VPS-1 HAS RETURNED ONLINE** — "The operator confirms that VPS1 has
   returned online." The V56 outage is NOT to be assumed as the current
   state; it remains valid historical evidence. **Agent verification
   (2026-12-30, read-only): CONFIRMED** — host up (boot ~08:45 WIB),
   daemon + executor active, membership healthy at rev 484 with the
   PRE-OUTAGE NodeID `n-41c463c2…` preserved (epoch 66), TCP/UDP 8080
   (+5060 per deployed properties) serving, `/hello` 200 external, TLS
   valid to 2027-03-10, **and official Server ID 75239 has RETURNED to
   the platform config API listing** ("LUMAJANG NETWORKS",
   host_functional=1). See
   [report/evidence/v59-node-intelligence/](../../report/evidence/v59-node-intelligence/).
   Q-V56-1 RESOLVED (operator console recovery); Q-V56-2 observationally
   closed: the listing returned with the host (labeled OBSERVED —
   authoritative confirmation belongs to Ookla/operator records).
2. Fleet classification table confirmed (VPS-0 H-Node + sole Master
   Controller; VPS-1 F-Node 75239; VPS-2 F-Node 16143) — consistent with
   the binding node-model addendum 2026-12-29 and the V57 taxonomy
   reconciliation.
3. VPSxxx remains reserved for operator-controlled Production Beta
   deployment ("VPSxxx adalah beta tester sebelum production massal") —
   unchanged from V55.
4. Standing credential supply for authorized fleet operations (UAEG keys,
   Cloudflare zone credentials, disposable GitHub PAT for main-branch
   commit/merge/push) — recorded as session-supplied operational
   authorization; NO credential material enters the repository (rule
   unchanged since V53 §16).

## 2. New mandatory product requirement — VERIFIED NODE INTELLIGENCE (prompt Part 5)

The operator requires (agent interpretation of Part 5, faithful to the
prompt's own words):

1. **The product must KNOW the classification and verified status of every
   existing and future native member through its actual runtime
   inventory** — "Documentation-only classification is insufficient" and
   V57's "source code contains no classification logic" must NOT be read
   as the requirement already being met.
2. The canonical F/STC/H/E matrix (registration requirements, assistance
   capability, promotion rules) governs authorized product capability —
   as already bound by the 2026-12-29 node-model addendum (§3.7–3.12).
3. Classification is INDEPENDENT of administrative authority, membership,
   registration, reachability, health, capability, capacity, eligibility.
   No authority from classification; pending-verification is a STATE,
   never a fifth class; no E-Node/Guest measurement work ever.
4. The Controller must AUTOMATICALLY discover and verify classification
   for existing, newly enrolled, rejoining, endpoint-changed,
   stale-evidence and recovering members. Automatic enrollment stays
   mandatory; incomplete verification never reintroduces per-node manual
   membership approval.
5. F-Node verification must correlate legitimate platform-sourced
   evidence (Server ID, sponsor, listed host) with the member's own
   enrollment-bound endpoint — hostname match alone proves nothing,
   self-declared Server IDs are not authoritative, conflicts (duplicate
   Server-ID claims, declared-vs-platform mismatches) must be detected.
6. No fabricated missing information; no sensitive owner data through
   public discovery; no automatic external registration submission or
   CAPTCHA bypass; temporary external failures never corrupt
   classification (the V56 incident class).
7. Reuse the existing product (one Go product, one daemon, one generic
   installer; no new database/microservice/protocol; additive, signed
   surface compatibility preserved).

## 3. Connection-lifecycle research clarification (prompt Part 3.2 / Part 6)

The operator clarifies that the frozen payload floors ("at least two
physical nodes contribute actual download/upload measurement payload")
are FINAL ACCEPTANCE CONDITIONS, not a restriction of research scope:
the mechanism may originate at ANY legitimate stage of the connection
lifecycle; connection establishment, handshake, connection ownership,
connection scaling, session identity and native protocol behavior are
first-class research subjects. This DOES NOT reopen the closed
multi-record corridors (all carry their recorded runtime refutations
and reopening conditions) — it directs the research lens at the complete
lifecycle (P01–P25) with the earliest legitimate decision point as the
target question. Agent execution for V59: consolidated lifecycle
specification from the existing evidence base
([docs/research/official-client-connection-lifecycle-v59.md](../research/official-client-connection-lifecycle-v59.md)).

## 4. Execution and acceptance discipline (prompt Parts 19–27)

The V59 execution order (Phase 0 state recovery → Phase 1 node
intelligence → Phase 2 lifecycle research → Phase 3 mechanism discovery →
… → Phase 8 handoff) is recorded as the operative work order. Gates
G1–G6, the frozen 01/12/02/012 matrix, evaluator floors, prohibited
failure patterns and the final verdict conditions are UNCHANGED from
the standing contract; BETA_READY may become YES only when every
mandatory condition is genuinely satisfied — the honest NO-GO verdict
stays until then.
