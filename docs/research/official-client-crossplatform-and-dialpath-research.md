# Official-Client Cross-Platform Surface and the 1.3.0 Dial Path (V39 research register)

**Status:** RESEARCH REGISTER (session V39, 2026-12-24; the operator's
2026-12-24 mandate continued: "lanjutkan reverse engineering pada client
speedtest official — cari cara … distribusi payload secara cerdas oleh
semua member swarm … jangan terpaku pada 1 metode … masih di batas
koridor yang diizinkan oleh batasan project ini").
**Position in the document hierarchy:** additive research under the
D-series register; re-opens NOTHING. The R1–R5/AUD-03/AUD-43 closures,
the 2026-12-23 HTTP302 verdict, the 2026-12-19 client-behavior
foundation (B1–B14) and all operator decisions stand unchanged. Every
finding carries its evidence class; predictions are labeled as such.
**Pins:** CLI `1.2.0.84` (`31f1124c…`), CLI `1.3.0.102` (`84645c4e…`),
OoklaServer `2.11.5.2` (`f19e5ed2…`) — all re-verified fresh this
session; NEW verified platforms: win64 1.3.0 (`speedtest.exe`
`dda7a5f1…`), macosx-universal 1.3.0 (tgz `e2ee51b7…`; slices
`2710465f…` x86_64 / `7208ddfe…` arm64), five FreeBSD 1.3.0 pkgs.
Evidence: [report/evidence/v39-platform-dialpath/](../../report/evidence/v39-platform-dialpath/)
· execution record: [report/2026-12-24-v39-crossplatform-dialpath-executed.md](../../report/2026-12-24-v39-crossplatform-dialpath-executed.md)
· register: [report/REQUIREMENT_TRACEABILITY_V39.md](../../report/REQUIREMENT_TRACEABILITY_V39.md).

## 1. Why this register exists (what V39 adds to the V38 D-series)

The V38 session's honest-limits note recorded that ALL its findings were
bound to the two Linux/x86_64 binaries ("platform lain tidak terjangkau
sesi ini") and that its owed X-series experiments could not run in its
sandbox (all local TCP intercepted). V39 fills precisely those two gaps,
plus one delivery gap:

1. **Cross-platform static coverage** (STATIC-OBSERVED, fresh): win64
   1.3.0 + macOS 1.3.0 (both universal slices) — the closed registers'
   "tested combination" caveat is now statically covered for every
   official CLI platform.
2. **The 1.3.0 dial-path deep-dive** (STATIC-OBSERVED + labeled
   predictions): the connection layer that replaced the 1.2.0 dialer —
   tunnel/proxy-aware Happy-Eyeballs state machine, family-slotted
   address selection, per-connect retry budget 6, dual-stack DNS with a
   bounded window — the machinery behind the still-unverified B3–B7
   behaviors on 1.3.0.
3. **The config-schema cluster** (STATIC-OBSERVED): the full
   `suite.*`-facing vocabulary of the 1.3.0 client (498 strings mapped)
   — the authoritative watch list for the D5/D6 reopen conditions.
4. **Harness delivery + machinery validation** (HARNESS-SELFTEST): the
   V38-designed X-series harness is now actually in the repository and
   validated (25/25 protocol conformance, 7/7 scenarios) — the V38
   manifest gap (three missing programs + missing context-doc updates)
   is recorded honestly and closed.
5. **Live-config watch + channel probes + fleet DNS** (passive): every
   reopen condition remains unmet; 1.3.0.102 still newest; all fleet
   hostnames still single-A.

## 2. Cross-platform parity matrix (condensed)

| Surface | linux 1.2.0 | linux 1.3.0 | win64 1.3.0 | macOS 1.3.0 (both slices) |
|---|---|---|---|---|
| Multi-server engine RTTI (`RoundRobin/SameServer/SingleServer/Lookup`) | yes | yes | yes (MSVC `.?AV`) | yes |
| `connectionStrategies` + scope guard + `single-server/round-robin/same-server` | yes | yes | yes | yes |
| 1.3.0 keys `reconnectionStrategy`/`firstServerIndex`/`serverCount`/`connectionStrategy` | no | yes | yes | yes |
| `serverHTTPFallback` | yes | yes | yes | yes |
| `http-download` stage + `StageDownloadHttp`/`HttpEventHandler` | no | yes | yes | yes |
| `DnsQueryRecorder` RTTI | no | yes | yes | yes |
| `HAPPY_EYEBALLS` engine strings | no | yes (6) | yes (6) | **no** (OS-delegated) |
| Legacy HTTP classes `HTTPLatency/HTTPTest/HTTPUpload` + `random*.jpg`/`upload.php` | yes | yes | **no** | **no** |
| libcurl + redirect machinery (`Location:`/`CURLOPT_`/`Enable redirect follow`) | yes | yes | yes | **no** (URLSession instead) |
| `cli.speedtest.net` config API + `saveTestResultUrl` | yes | yes | yes | yes |
| NetGauge command tokens (`GETIP`/`PING`/`INITPLOSS`/`PLOSS`/`DOWNLOAD`/`UPLOAD`/`UPLOAD_STATS`/`YOURIP`/`CAPABILITIES`) | yes | yes | yes | yes |

Key derivations (details + addresses in the evidence file):

- **The engine is cross-platform.** If Ookla ever activates the
  multi-server engine or the http-download stage in the live config,
  every official platform receives it at once. The D5 watch condition is
  unchanged but its blast radius is now measured: platform-wide.
- **macOS does not embed libcurl at all** — the control/config lane is
  Apple URLSession; the measurement lane is Network.framework
  (`nw_connection`) + libresolv. The 2026-12-23 redirect verdict is
  unaffected (that lane is Ookla-owned infrastructure either way).
- **The HTTP measurement lane is platform-divergent** (legacy classes +
  endpoint strings only on Linux) — X5's scope must be per-platform if
  the stage ever ships.

## 3. D-register updates (evidence-qualified; no tier changes)

| ID | Update (V39) | Class |
|---|---|---|
| **D5** (native multi-server engine) | Engine + EXPANDED 1.3.0 vocabulary (`reconnectionStrategy`, `firstServerIndex`, `serverCount`, per-stage `connectionStrategy`) confirmed present on ALL platforms. Official first-party acknowledgment found: the bundled 1.2.0 man-page release notes say "**Added experimental support for multi-server testing**" — the engine is officially experimental since 1.2.0. Still OFF by default, still client-config-reachable only (live config carries none of the keys — re-verified today). Watch extended with the F-5 vocabulary. | STATIC-OBSERVED |
| **D6** (`http-download` lane) | Lane internals mapped: minimal hand-rolled HTTP client; URLs built as `http://%s%s%s` from the server entry's `serverHTTPFallback` URL; `GET … HTTP/1.1` + `Host:` + `Content-Length:` parsing; **no `Location:` handling anywhere on the lane** (consistent with the 2026-12-23 §4(a) verdict). Platform divergence recorded (legacy classes Linux-only). Still Ookla-config-activated only. | STATIC-OBSERVED |
| **D7** (MPTCP) | **Statically closed for macOS 1.3.0**: Network.framework stack; zero `mptcp`/`multipath`/`nw_parameters_create_multipath`/`SO_MULTIPATH`/`MP_CAPABLE`/`MP_JOIN`/`MP_PRIO` occurrences in either slice. MPTCP is NOT used. X6 downgraded to optional on-device confirmation. | STATIC-OBSERVED |
| **D8** (web steering) | No new evidence; unchanged OPEN-NONACCEPTANCE. | — |
| Tier 1 (D1–D4) | Unchanged — verified client behavior only; D4 (fail-fast) already implemented (V33). Today's passive fleet-DNS check reconfirms all hostnames single-A (D3 still operator-pending). | RUNTIME (prior) |

## 4. The 1.3.0 dial path — architecture and what it predicts

STATIC-OBSERVED (linux disassembly + win64 confirmation; macOS
strings-only, no Mach-O disassembler in this environment):

1. **Tunnel-aware connection layer**: attempt log
   `happy eyeballing to %s %s:%u` selects the label `"origin"` vs
   `"proxy"`; adjacent strings `HTTP proxy`, `added SSL filter for
   origin`, `new tunnel state 'failed'`. The 1.3.0 client has a
   proxy/tunnel-capable transport (corporate-network feature class).
2. **Happy-Eyeballs state machine** (linux fn ≈ `0x10655e`–`0x108b00`):
   timed next-attempt scheduling (`next HAPPY_EYEBALLS timeout in %ldms`,
   dynamically computed), attempt evaluation, failure advancing
   (`adding happy eyeballs failed -> %d`).
3. **Family-slotted address selection**: the attempt starter picks
   between two pre-resolved address slots (+0x10/+0x20) keyed by a family
   byte; the resolver (`DnsQueryRecorder`, `0x96b3b`) logs every
   resolved address with an index. **No multi-A-record iteration was
   observed at the dial layer.**
4. **Per-connect retry budget 6** (`retrying connect, %d. time`; counter
   at struct +0x9; `cmp $0x5` → bail; IDENTICAL on linux and win64).
5. **Dual-stack DNS** with a bounded dual-stack window then IPv4-only
   fallback (`Disabling AAAA DNS records`, `DNS lookup of %s didn't
   complete dual-stack in %d ms, using IPv4-only`) — the changelog AAAA
   fix; `suite.global.dns.attempts` is client-config-side.
6. **Connection-manager replacement logic**: a failed connection is
   replaced (`Connection %d failed. Added connection and continuing
   test.` — or not, when throttled) via a ConnectionStrategy virtual
   call — the multi-server engine's integration point, also visible in
   the manager at `0x907xx` (linux).

**Predictions for the owed runtime experiments (labeled PREDICTED —
not behavioral claims):**

| Experiment | Static prior from V39 |
|---|---|
| X3 (S1–S4 on 1.3.0) | Pin-first likely PRESERVED: family slots ≠ A-record iteration; `ResolverCache`/`ResolvedAddresses` class set unchanged from 1.2.0. The refused→next-record failover (S3) and blackhole→abort (S4) shapes remain to be re-proven at runtime. |
| X1 (mid-session refusal under multi-A) | The dialer retries the SAME connect up to 6 times; whether a REFUSED address advances to the next A record within one dial (per-dial failover) is NOT determined statically — X1 remains THE decisive open question, now with concrete code-level anchors. |
| X2 (mid-session refusal, single-A) | Same retry budget anchors the abort-bound measurement; the manager-level budget (~10, B7) still needs runtime confirmation on 1.3.0. |

## 5. Watch list (reopen conditions; all UNMET as of 2026-12-24)

- Live config keys (extended by F-5): `connectionStrategies`,
  `reconnectionStrategy`, `firstServerIndex`, `serverCount`,
  `http-download`/`httpDownload`, `serverHTTPFallback`,
  `usePrimaryServerOnly`, `latencyMethod`, `usePlatformSockets`,
  `enableKmod`, `suite.global.dns`, `clientAuthToken`, stage-array types
  (`primer`, `traceroute`, `cpumetrics`, `loadedlatencyTcp/Udp`,
  `metadata`) — **none present** in today's capture.
- CLI channel: 1.3.1–1.6.0 all HTTP 403; **1.3.0.102 still newest**.
- OoklaServer stable channel: pinned 2.11.5.2 (per the 2026-12-22 check;
  not re-probed this session — no session mandate to re-download).
- Fleet DNS: all four project hostnames single-A today; two hostnames
  again carry IPv4-mapped AAAA artifacts (`::ffff:` records on
  `kudus.an-group.my.id` and `speedtest.yapsidarussalam.or.id` — the
  RFC 4291 violation class V22 once deleted; recorded for the operator).

## 6. Non-claims (explicit)

- No closed register is reopened; no per-session §0.7 claim is made; the
  D-series tiering is unchanged (Tier 1 = per-user/availability
  distribution with verified client behavior; §0.7 stays OPEN).
- No official client was launched (AUD-36/44 held); no binary was
  executed; no host/DNS/Cloudflare/registration/fleet/UAEG mutation.
- The HARNESS-SELFTEST results validate mock/orchestration machinery
  ONLY — the internal test client's dialing policy is configurable, so
  those runs are not evidence about official-client behavior.
- macOS findings are strings/load-command level only (no Mach-O
  disassembler in this environment); the linux+win64 code-level claims
  do not transfer to macOS beyond what the strings establish.
