# VPSxxx runbook — G6 completeness check + V41 reconciliation (2026-12-25)

## Scope

G6 (per the V35-coded gate table) requires: traceability consistent +
reviewer checked primary evidence + **VPSxxx runbook complete** + operator
acceptance. This session executed the runbook-completeness review (the
agent-executable half; final acceptance remains the operator's).

## Findings (pre-fix)

1. **Stale release-tag literal (§2/§3).** The runbook pinned its example
   commands and out-of-band verification to the `v1.6.0-beta.1` tag — a
   V17-era placeholder. The recorded release procedure targets
   `v1.6.0-beta.3` as the next RC (V34 §8 note; CONTRACT §9 signer state),
   and the source `install-node.sh` at current `main` pins
   `RELEASE_TAG="v1.6.0-beta.2"`. Following the §3 commands verbatim would
   install an outdated build — a real acceptance hazard if left unmarked.
2. **V30-superseded passages (§4/§5/§8).** The route-lease/serving-VIP
   bullets (§4), the "Real contribution where the fabric permits … per-worker
   attribution including VPSxxx" checklist row (§5) and the "production
   anycast/ECMP fabric (BYOIP+BGP …)" paragraph (§8) predate the
   2026-12-18 network-entropy operator decision (provider fabric OUT OF
   SCOPE as a solution path; serving-eligibility via node-controlled signed
   control-plane state; no BETA gate may rely on multi-worker payload
   contribution until a client-usable referral mechanism is proven).
   They read as live instructions — inconsistent with a BETA package doc.
3. **Architecture note.** The §1 preconditions table lists amd64 only; the
   release chain supports amd64 and arm64 (gate G5).

## Fix executed (this session, additive — historical text preserved)

- A dated **V41 update (2026-12-25)** reconciliation note inserted after
  the V19 note at the top, covering: tag binding at the RC ceremony
  (P8), the V30 supersession scope, the arch note, and the VPSxxx LOCKED
  reminder.
- Four inline `[V41 2026-12-25]` markers at the live spots: after the §2
  release-tag bullet, after the §4 bullet list, on the §5 checklist row,
  and after the §8 fabric paragraph.
- Construction discipline: the new file was built programmatically from
  the byte-exact original (git blob SHA-1 `36ee98fa…` verified against the
  repo listing before construction); unified diff = **41 added lines,
  0 removed**.
- **Post-push byte-diff result (recorded precisely):** the pushed file
  equals the constructed artifact except for **two incidental extra blank
  lines** adjacent to the inserted §2 and §8 markers (paragraph separators
  introduced by the manual content upload). Cosmetic only: zero original
  lines removed or altered; every marker and the additive guarantee hold.

## Residual (honest)

- The tag remains a placeholder BY DESIGN until the RC ceremony binds it
  (operator decision P8); the runbook cannot and must not guess the tag.
- "Complete and VERIFIED" in the BETA_READY sense additionally requires the
  operator's BETA_DEPLOYED execution of this runbook on the real VPSxxx —
  not achievable from any agent session.
- The §5 checklist as a whole still reflects the pre-V30 fabric wording in
  its unmarked rows (e.g. "where the fabric permits"); the V41 top note +
  markers bound the reading. A future full rewrite (operator-approved) may
  restructure the checklist to the V30 reality; this session deliberately
  chose the additive-marker convention over rewriting.
