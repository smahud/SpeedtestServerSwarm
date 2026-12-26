# V49 Phase 2 — Reverse-Engineering Research and Hypothesis Register

**Document ID:** SSC-V49-PHASE2 · **Date:** 2026-12-27 · **Baseline pins:** OoklaServer 2.11.5.2 (`ce180aa3…` tarball / `f19e5ed2…` binary), official CLI 1.3.0.102 + 1.2.0.84 (Linux x86_64).

## A. Fresh watch cycle (2026-12-27, this session) — ALL REOPEN CONDITIONS UNMET

| Surface | Probe (this session) | Result |
|---|---|---|
| D5 (client multi-server engine keys) | fresh GET `cli.speedtest.net/api/cli/config` → `report/evidence/v49-hardening-cycle/live-config-fresh-2026-12-27.json` (sha256 `a77d7ea0…`) | `connectionStrategies` / `connectionStrategy` / `serverCount` / `firstServerIndex` / `reconnectionStrategy` / `serverHTTPFallback` — **ALL ABSENT** |
| D6 (http-download stage) | same capture; `suite.testStage` subtree = `latency{pingCount:5}` + `upload{...}` only | **ABSENT** |
| W4 (dial address-limit knob, V48 key) | grep `addressLimit` / `dialCandidates` / `maxAddresses` / `candidateCount` on the capture | **ABSENT** |
| `saveTestResultUrl` (AUD-44 nonpublishing basis) | same capture | PRESENT (unchanged) |
| `loadedLatency` block | same capture | ABSENT — consistent with the V48 HK-capture vantage delta (recorded there with both candidate explanations; still not a distribution surface, H-A8) |
| Server software channel | fresh download `install.speedtest.net/ooklaserver/stable/OoklaServer-linux-x86_64-static-musl.tgz` | sha256 `ce180aa3ed9b3c099713cf37ea2ded48c1f799f47c534ab732e21cea61598159` — **byte-identical to the pinned 2.11.5.2 baseline** (R-series reopen condition UNMET) |
| CLI channel | `install.speedtest.net/app/cli/ookla-speedtest-<v>-linux-x86_64.tgz` probes (v ∈ {1.3.0.102, 1.3.1, 1.4.0, 1.5.0, 1.6.0, 1.7.0, 1.7.1, 1.8.0, 2.0.0, 2.1.0, 2.5.0, 3.0.0}) from THIS sandbox + retried from VPS-0 and VPS-1 vantages; official apps page `www.speedtest.net/apps/cli` | **ALL artifact GETs return HTTP 403 S3 `AccessDenied` from every vantage tried — including 1.3.0.102 and 1.2.0.84, both of which V48 downloaded successfully on 2026-12-25.** The official apps page still advertises `ookla-speedtest-1.3.0` as current. Honest instrument note: an S3 AccessDenied cannot distinguish (a) vantage/UA-based CDN blocking from (b) channel removal; what IS established: the channel state CHANGED since the V48 probe, and no NEWER version is advertised anywhere official. 1.3.0.102 remains the newest published client per the apps page. |
| Digest continuity | operator's own pinned copies | parent-repo 1.2.0.84 x86_64 tarball sha256 == pin `5690596c…` ✓; VPS-0 `/root/v17lab-out/speedtest` binary sha256 == pin `31f1124c…` ✓ (used for the Phase-6 official session with digest verification) |

**Watch verdict:** every agent-observable reopen condition remains UNMET. The one material change (artifact-channel 403s) does not create a distribution surface; it is recorded as a channel-state observation with both candidate explanations preserved, exactly per the V48 vantage-delta discipline.

## B. Hypothesis register (V49)

| ID | Hypothesis | Class | Disposition |
|---|---|---|---|
| H-V49-01 | A NEW client version with multi-endpoint dial behavior is published | WATCH | **UNMET** — apps page still 1.3.0; artifact channel opaque (403 everywhere) |
| H-V49-02 | A live-config key raising the dial address-consideration limit above 1 appears (W4) | WATCH | **UNMET** — keys absent |
| H-V49-03 | The D5 multi-server engine activates by default | WATCH | **UNMET** — keys absent |
| H-V49-04 | The D6 http-download stage lane activates | WATCH | **UNMET** |
| H-V49-05 | A newer OoklaServer reference introduces an address-carrying server response | WATCH | **UNMET** — stable channel byte-identical to the 2.11.5.2 pin |
| H-V49-06 | Provider-side shared-address fabric becomes operator-authorized | OPERATOR-OWNED | Out of scope by the 2026-12-18 network-entropy addendum; not reopened |
| H-V49-07 | Some UNTESTED official client surface (web engine upload lanes, encrypted engine, mobile/desktop clients) dials multiple endpoints per session | UNDER_TEST (bounded) | The V40–V48 evidence corpus closed the pinned CLI surfaces; the web-engine upload/`UPLOAD_STATS` lanes were differentially pinned in V20/V21/V24/V45-U14. Mobile/desktop official clients are NOT pinned by this program and remain outside the tested set — the NO-GO verdict's scope (pinned CLI set, Linux) is stated precisely and does not cover them. No new evidence this session; no basis to reopen. |
| H-V49-08 | The 403'd artifact channel signals an imminent client re-release that could change dial behavior | WATCH (derivative of H-V49-01) | Speculative-only; recorded so the next cycle re-probes the channel FIRST and, if a new artifact appears, runs the pre-designed release-day hello differential (V47 instrument, zero patches needed) |

**Closed families NOT reopened (per master prompt 6.4):** X1, X4, X5, multi-A ordering, pre-session refusal, mid-session admission timeout, SYN-ACK delay races, PONG steering, provider fabric — no new evidence exists; each remains closed under the V45–V48 runtime/differential record.

## C. Reverse-engineering work executed this session (verification class)

1. **Full local replication in fresh environment #5** (all four pinned artifacts verified, suite ALL-PASS on clean HEAD before changes) — the V48 replication-stability claim holds.
2. **Live protocol behavior of the deployed beta.6 fleet re-verified on the wire** (Phase 6): official 1.2.0.84 session — hello/session registration (`initploss` exact mode), 256-datagram loaded loss channel with per-flow RECV echoes, UPLOAD_STATS web-lane idle-grace close, 13 DOWNLOAD lanes (3 completed 32 MiB + 10 client-aborted partials — the abort pattern is the official client's normal ramp/consolidation), 4 UPLOAD lanes, `ploss` exact-local-only merges. All observed behaviors match the pinned-reference differential corpus; zero protocol deviations observed.
3. **Client attribution semantics re-confirmed in production:** session UUID on the wire == UPPERCASE(result id) (`A622A3D3-6C31-4F62-AE00-F998C955DF75`); all TCP payload events carried the session UUID; zero unattributed TCP payload bytes.

## D. Conclusion

No new legitimate distribution mechanism exists in the agent-reachable space. The mechanism frontier is unchanged and remains owned by Ookla (D5/D6/W4/version watch) and the operator (fabric decisions, G3 formal disposition). The hypothesis register is current, honest, and adds two channel-state watch keys (artifact-channel opacity; derivative re-release watch) without reopening any closed family.
