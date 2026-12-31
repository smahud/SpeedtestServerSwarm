# V64 Official CLI Acceptance (Phase 5)

**Mandate:** PART 12 — official-client testing with full evidence per
session (GUID, target identity, DNS record, per-node bytes, attribution,
nonpublishing discipline).

## Sessions executed (official CLI 1.3.0.102, sha256-verified from the
official channel: tarball `e0ab79b6…` / binary `84645c4e…` == the V34/V48
pins; the ratified V45 nonpublishing namespace-hosts instrument for the
override runs)

| # | Run | Target identity | Serving node | EXIT | persisted | Client DL/UL | Server-side attribution |
|---|---|---|---|---|---|---|---|
| 1 | ctrl2-kudus (control) | 16143 / kudus.an-group.my.id | VPS-2 (its own endpoint; DNS A 157.20.207.213, TTL 1) | 0 | false | 56.0 MB / 96.0 MB | UUID-attributed on VPS-2 |
| 2 | d2-cross-host (V64-D1) | **75239 / speedtest.lumajangnetworks.my.id** | **VPS-2** (different host than the target; hosts-override per the ratified instrument) | 0 | false | 57.5 MB / 113.6 MB | FULL: `28CC5639…` → dl_interrupted 65.0 MB / ul 115.5 MB / 300 udp_loss / ploss 24 |
| 3 | ctrl-kudus, d1-cross-host (defect runs) | as above | as above | 0 | **true** (see defect) | see evidence | as above |

**Session facts (run 2, the acceptance-critical row):** GUID ==
UPPERCASE(result id) — `28CC5639-B59C-42EE-AFEB-995D90605501` — matching
the client's own JSON `result.id` (the V47 parity); the client reported
the TARGET identity {75239, speedtest.lumajangnetworks.my.id, LUMAJANG
NETWORKS, port 8080} while `server.ip` = the serving worker's address
157.20.207.213; byte reconciliation DL 113% / UL 101.7% (server-written vs
client-received, the established class); the UDP loss channel fully
served (300 loss events); zero unattributed bytes in the session window.

## What run 2 proves (first-of-kind rows)

1. **The first official-client session where the target identity (75239)
   and the serving node (VPS-2) are DIFFERENT hosts** — the C-3′
   identity/serving split at the TLS layer on the real fleet
   (PASS_REAL; see V64_C3_REAL_FLEET_EXECUTION.md and
   [evidence/v64-c3-tls](evidence/v64-c3-tls/)).
2. TLS acceptance of a cross-hostname (valid, non-target) certificate on
   the official measurement lane (Workstream D's decisive question).
3. Full per-direction connection decomposition on the real fleet (the
   upload-research input): ~4 DL + ~4 UL measurement connections, all to
   the single selected endpoint.

## What these sessions do NOT prove (honest)

- NOT a G3/distribution claim: every byte of run 2 was served by ONE
  physical node (VPS-2). Multi-node DL remains BLOCKED_EXTERNAL (the
  VPS-1 provider edge; VPSxxx prerequisite). Multi-node UL remains
  mechanism-absent (see V64_UPLOAD_BREAKTHROUGH.md).
- The hosts override is an INSTRUMENT (the ratified lane), not a
  production mechanism: production C-3′ routing runs via the steering
  leases, not via client-side name resolution.

## Instrument defect (disclosed in full)

Runs 3 (the first two launches) lacked the `results.speedtest.net`
loopback refusal in the namespace hosts file, so the client published
those two results (IDs `74b8d27d…`, `9608eae5…`). The nonpublishing
discipline of the ratified instrument was violated by the instrument
operator (this agent) — the sessions themselves were genuine
measurements of the operator's own nodes. Both runs were immediately
re-executed with the correct template (runs 1–2), reproducing the same
verdicts with `persisted=false`. The TLS-leniency conclusion is
independent of publishing (handshake + payload completed before any
publish attempt). Recorded in [evidence/v64-c3-tls/README.md](evidence/v64-c3-tls/README.md).

## Watch cycle (same session)

All channels QUIET (alarms=0): CLI config clean of D5/D6/W4 keys;
1.3.0.102 still newest (1.3.1+ all 403-not-published); the web bundle
engine commit UNCHANGED_VERIFIED with `connectionStrategies` standing
machinery-only; config-sdk 13-field pin intact; OoklaServer stable
channel sha `ce180aa3…` (pin match). Evidence:
[evidence/v64-upload-watch/](evidence/v64-upload-watch/).
