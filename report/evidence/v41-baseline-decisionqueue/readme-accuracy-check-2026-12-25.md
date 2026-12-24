# README accuracy check — V41 (2026-12-25)

## Method

`README.md` at `main` `2db7ed4` (40,319 bytes) fetched byte-exact and
audited for status accuracy against the current acceptance state.

## Findings

1. **Latest status block = V37 continuation (2026-12-22)** — followed by
   V37, V36 (+ its relay-reconciliation note), V23, V22, V21, V20 …
2. **Acceptance statements are accurate**: every block through V37-cont
   states BETA_READY = NO / VPSxxx LOCKED / gates NOT_VERIFIED — still true
   at V41 time (V38/V39/V40/V41 all left acceptance unchanged). No false
   claim found.
3. **Supersession brackets intact**: the V23 fabric sentence carries the
   "[SUPERSEDED 2026-12-18, V30 §2 network entropy …]" bracket; the V8
   relay narrative carries the V25/V36 supersession notes; the
   `STS_DISTRIBUTOR*` configuration row documents CONFIG_INVALID (exit 78).
4. **Install section heading** "P0 release v1.6.0-beta.2 — LIVE since
   2026-12-15" — matches the fleet state (last read-only verification
   2026-12-22: 3/3 healthy on v1.6.0-beta.2).
5. **Gap (not an accuracy defect):** sessions V38/V39/V40/V41 have no
   README status block, and the README does not yet point to the
   production-beta achievability map or the operator decision queue.
   Because acceptance is unchanged and all claims remain true, this is a
   currency gap, not an inaccuracy. Recommended successor action: one
   additive status block "V38–V41" pointing to the research registers, the
   map and the decision queue (a small full-file edit; deliberately not
   attempted this session for the same transcription-risk reason recorded
   in V41-10).

## Verdict

README is ACCURATE as recorded (V37-continuation latest); the BETA_READY
"README/CONTRACT accurate" criterion is not violated by staleness of
session blocks; the currency item is recorded for the next doc session.
