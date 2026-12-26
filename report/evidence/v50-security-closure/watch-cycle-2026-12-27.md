# V50 — watch cycle (2026-12-27, fresh re-probe; artifact channel FIRST per the V49 Phase 8 continuity contract)

## A. CLI artifact channel (state: opaque-403 persists)

All CLI artifact GETs from this vantage return HTTP 403 (S3 AccessDenied):
1.3.0.102, 1.3.1, 1.4.0, 2.0.0. The H-V49-08 condition is UNCHANGED —
the channel remains opaque from every tried vantage (V49 could still
observe 403 on artifacts V48 downloaded; this session confirms the
persistence a day later). No new client version is observable.

## B. OoklaServer stable channel (H-V49-08 EXTENSION — honest new note)

The stable-channel tarball URL that returned byte-identical content in
V48/V49 now returns a 243-byte S3 AccessDenied XML from this vantage
(saved raw). Recorded as an extension of H-V49-08: BOTH official
artifact channels are now opaque from this execution environment. The
pinned reference artifacts remain in-repo/reproducible from prior
verified downloads; no claim depends on channel access.

## C. Live config (fresh capture: watch-live-config-2026-12-27.json)

- D5 keys ABSENT: connectionStrategies/reconnectionStrategy/
  firstServerIndex/serverCount — 0 hits.
- D6 keys ABSENT: http-download — 0 hits.
- W4 keys ABSENT: addressLimit/dialCandidates/maxAddresses/
  candidateCount — 0 hits.
- loadedLatency block ABSENT (unchanged since V47-continuation; not a
  watch key — loaded channels were REJECTED H-A8).
- dynamic.download scaling still ON (isScalingEnabled=true,
  maxConnections=32) — unchanged.
- saveTestResultUrl PRESENT (the AUD-44 basis — unchanged).

## Verdict

EVERY register-reopening condition UNMET. The closed negative-experiment
registers (Distribution C TECHNICAL NO-GO for the pinned client set,
R1–R5, D-series) remain closed. Watch continues next cycle.
