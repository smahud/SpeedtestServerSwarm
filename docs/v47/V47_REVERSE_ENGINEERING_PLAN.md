# V47 Reverse Engineering Plan (executed)

**Document ID:** SSC-V47-RE-PLAN · **Date:** 2026-12-25

Master prompt V47 PART 4/5 define the investigation method and the nine
technical dimensions. This document records the plan as executed and maps
each dimension to its evidence. Everything ran in isolated lab
environments (this sandbox + the pinned reference binary); the fleet was
not touched.

## 1. Method

1. **Full repository audit first** (PART 1): mandatory reading executed
   via three parallel audit passes (contracts/constitution; research
   history; source tree) — findings in `V47_EXECUTIVE_BASELINE.md` §1.
2. **Evidence-before-implementation:** the only unresolved mechanism
   inherited from V46 was the 3-token client-auth hello (PART 4.3). All
   V47 experiments target it and its surroundings; no code changed before
   the differential verdict (E2/E5/E6 series) was on file.
3. **Differential, black-box, byte-exact:** the same probe harness ran
   unchanged against the pinned reference binary and against the native
   daemon (before and after the patch), recording raw bytes, timings,
   and daemon logs.
4. **Instrument integrity:** a pre-existing instrument defect was found
   and corrected — the V45/V46 mock lowercased UDP uuids before logging
   (`parts[3].lower()`), masking the wire case. The V47 mock records
   `uuid_raw` alongside the normalized key. Lesson recorded: instruments
   must preserve raw wire bytes in at least one channel.

## 2. The nine dimensions (PART 5.2) — status after V47

| Dimension | Question | V47 status | Evidence |
|---|---|---|---|
| 1 Protocol semantics | Do messages carry meanings not yet understood? | **Advanced materially:** 3-token HI session semantics fully decoded; JWT structure gate pinned; denyInvalid semantics pinned (async, log line, ERROR-poisoning) | `V47_SESSION_IDENTITY_ANALYSIS.md`; E2/E5/E6c |
| 2 Session lifecycle | How is a session created/associated/completed? | Closed for the hello step: uuid argument binds the connection and the loss registry; INITPLOSS gates on it; async validation may retract (reference) | E5 M-series |
| 3 Server instance behavior | Does the client distinguish physical/logical/connection identity? | Unchanged from V45/V46: one logical endpoint, one pinned address; the session UUID is the only cross-connection identity; no referral surface | R1–R5 register (still closed) |
| 4 Reference architecture | Shared session state? | Local per-instance; no inter-instance referral surface (byte-level response profile unchanged) | E2 series; V40 catalog |
| 5 Connection concurrency | How are concurrent connections created/assigned? | Unchanged: client-side parallel self-contained connections; per-connection hello; client-side aggregation | E1 flow model; V23 dossier |
| 6 Measurement workload | Distinct DL/UL state machines? | Unchanged: DOWNLOAD/UPLOAD/UPLOAD_STATS per-connection; upload attribution registry now session-keyed for ALL hello forms (V47 fix) | E8 byte reconciliation |
| 7 Native parity | Where does native differ from reference? | **One defect found and fixed** (3-token hello session registration + parse gate); one product defect found and fixed (WS-lane download registry blindness); documented deviation retained (no async RS256 validation offline) | E7; `netgauge.go`, `ws.go` |
| 8 Version behavior | Differences across client versions? | 1.2.0.84 vs 1.3.0.102: same UPPERCASE session-uuid convention; 1.3.0 adds the JWT (guid == session uuid); no newer CLI published (channel re-probe: 1.3.1/1.4.0 → 403) | E1b/E8b; watch re-probe |
| 9 Server-side extensibility | Server-controlled multi-physical-server mechanism? | **None found; NO-GO re-confirmed with new evidence.** The only server-controllable surface on the measurement lane remains the fixed-form response set (no address channel); the async token validation cannot influence endpoint choice | `V47_ARCHITECTURE_CANDIDATES.md` |

## 3. Excluded by discipline

- No repetition of closed experiment families (refusal/timeout/delay
  steering) — the V42 roadmap §3.3 rule, restated by V46.
- No provider-fabric experiments (out of scope since V30).
- No client-side configuration or modification experiments (forbidden,
  CONTRACT §0.1 / V30 §5). The multi-server engine (`connectionStrategies`)
  remains client-config-gated; the live-config re-probe (first-party,
  this session) shows the activation keys still absent — D5 watch stays
  the only lawful path there.
