# V47 G3 Attribution Design (PART 8 — implemented)

**Document ID:** SSC-V47-G3ATTR · **Date:** 2026-12-25

## 1. The requirement (MASTER PROMPT V47 PART 8)

"V46 identified a major problem: the client transmitted total measurement
bytes, but the experiment could not validly attribute the payload to the
expected session UUID on the TCP measurement path. This must be solved."
Additionally, PART 8.3: the evaluator must keep failing closed and must
not lower the bar.

## 2. The design (what was implemented)

**Attribution key:** the session UUID announced by the client itself on
every TCP measurement connection — `HI U` (1.2.0.84) and `HI U <JWT>`
(1.3.0+) — normalized nowhere on the wire (reference-parity,
case-sensitive registry) and canonicalized to lowercase by the evaluator
(existing audit-2026-12-17 §2.2 rule) so server events join the client's
result id exactly.

**Server-side chain (native daemon):**

```
connection opens
  └─ dispatchCommand("HI U [JWT]")
       ├─ validUUID(U)?                      else ERROR (no strike)
       ├─ parsesAsClientJWT(token)?          else close, no reply
       ├─ cs.uuid = U                        (per-connection identity)
       ├─ registerSession(U, remote)         (loss registry + per-IP bounds)
       ├─ GuardRegisterConn(U, conn)        (F04 guard eligibility)
       └─ reply HELLO <banner>
  └─ every later payload event on this connection
     (dl_done / ul_done / dl_interrupted / ul_interrupted /
      upload_stats_done) carries uuid=U
  └─ UPLOAD/DOWNLOAD/WS frame accounting feed the per-session registries
     (TCP lane: pre-existing; WS lane: V47 fix for DOWNLOAD)
```

**Per-node evidence set produced for any session (unchanged evaluator
inputs, now actually populated for 1.3.0+):** event kind, ip, port, uuid,
bytes, requested, elapsed_ms — per event, per connection, per node;
byte reconciliation against the client's own totals (E8: 95,094,001,700
DL / 63,845,271,016 UL attributed server-side with zero unattributed
TCP payload bytes in the lab lane).

## 3. Evaluator impact (nothing weakened)

- The judge's R7 rule (payload events without a session identity can
  never be attributed; verdict NOT_VERIFIED) is UNCHANGED and now passes
  for honest attempts instead of failing.
- Gate floors unchanged: ≥2 physical hosts per direction, ≥1,000,000
  bytes per host per direction, four §7 combinations, persisted=true =
  violation, explicit selection, nonpublishing, single-attempt
  integrity, no cross-attempt merging, MaxAge binding.
- G3 remains FAIL: attribution closure ≠ distribution. No combination
  row becomes closable from this change.

## 4. Verification performed

| Layer | Check | Result |
|---|---|---|
| Unit | `v47_jwthello_test.go` (registration, attribution events, reject paths, guard/loss coherence), `v47_wsdownload_test.go` | PASS |
| Differential | Reference (E5/E6c) vs patched native (E7) on the same probes | accept-path parity; reject-path byte-identical; deviation (no async retraction) documented |
| End-to-end lab | Official 1.3.0.102 and 1.2.0.84 → patched native; EXIT=0; persisted=false; unattributed TCP payload = 0; session UUID on TCP + UDP events | PASS (E8, E8b) |
| Regression | Full unit suite, race suite, e2e battery, R15 evaluator-integrity regression, AUD-38, E3 replay, ngp12 self-test, config parity, gofmt, vet, shell syntax | ALL PASS |
| Evaluator | R15 counterexample battery re-run (rejections hold) | PASS |

## 5. Residual (forward) items

- Real-fleet attribution row (1.3.0.102 nonpublishing attempt against
  the deployed fleet after the next signed release) — operator-gated
  (release ceremony), see the decision queue.
- The reference's async retraction is intentionally not reproduced
  (offline daemon, no Ookla trust material) — documented deviation; if
  the operator ever wants denyInvalid parity, the daemon would need a
  verification-key source, which is an Ookla-trust decision (queue item).
