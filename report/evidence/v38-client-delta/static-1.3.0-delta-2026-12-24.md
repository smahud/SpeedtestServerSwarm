# Static 1.3.0 delta — fresh STATIC-OBSERVED evidence (2026-12-24, session V38)

Scope: byte-level static comparison of the two pinned official CLI Linux/x86_64
binaries (1.2.0.84 `31f1124c…` vs 1.3.0.102 `84645c4e…`, both digest-verified
against the project pins and the official CDN before analysis; OoklaServer
2.11.5.2 `f19e5ed2…` re-verified as protocol reference). Method: `strings -n 6`
dumps, RTTI/mangled-name diff, `readelf -S` section mapping, full `objdump -d`
disassembly of both binaries (19.3 MB / 24.4 MB listings) with a custom
RIP-relative xref scanner (lab-tools/xref_scan.py). ZERO binary execution of
the server reference; the two CLI binaries were executed only for the separate
genuine registered-endpoint runs (see live-runs-2026-12-24.md).

## 1. New in 1.3.0 — engine/config surface (not present in 1.2.0 strings)

| Item | Evidence (1.3.0) | Class |
|---|---|---|
| Config key `reconnectionStrategy` | string @0x1a1fae; parser/serializer xref @0x9e949 | STATIC-OBSERVED |
| Config key `firstServerIndex` | string @0x1a1f9d; serializer xref @0x9e8ba (per-stage, serialized after `serverCount` @0x1a17d1) | STATIC-OBSERVED |
| Config key `serverCount` | string @0x1a17d1, same serializer block | STATIC-OBSERVED |
| Config key `connectionStrategy` (singular) | string @0x1a1fb0, adjacent to `reconnectionStrategy` | STATIC-OBSERVED |
| Stage name `http-download` | string @0x1a1eca; jump-table case 3 of the stage-name switch (base 0x192338): latency=2 → 0x19e21d, **http-download=3 → 0x1a1eca**, download=4 → 0x1a5632, upload=5 → 0x1a4a58, packet-loss=8 → 0x1a1e9c; xref @0x9e0de | STATIC-OBSERVED |
| `HAPPY_EYEBALLS` engine strings | `happy eyeballs timeout expired, start next attempt`, `HAPPY_EYEBALLS timeout due, re-evaluate`, `next HAPPY_EYEBALLS timeout in %ldms`, `HAPPY-EYEBALLS` — all ABSENT from the 1.2.0 dump | STATIC-OBSERVED |
| Man-page changelog 1.3.0 (2026-11-11) | macOS native Apple networking socket implementation; IPv4/IPv6 interface binding fixes; AAAA non-responding DNS fix; mbed TLS 4.1.0, libcurl 8.22.0, Boost 1.90.0, zlib 1.3.2; gcc 15.1 + musl 1.2.6 | STATIC-OBSERVED |

Interpretation (bounded): the multi-server engine's config vocabulary EXPANDED
in 1.3.0 (per-stage `reconnectionStrategy` / `firstServerIndex` / `serverCount`),
and a distinct HTTP download stage type exists in the 1.3.0 stage model. None
of these keys appear in the live config (both live-config captures 2026-12-24:
`suite` has no `connectionStrategies`/`http-download`/`serverCount` keys), so
they remain Ookla-side, client-config-reachable only — consistent with B12 and
the 2026-12-23 report §4(b). No claim is made that any of them is
server-activatable.

**Wire correlation (RUNTIME cross-check of the enum insert):** the two genuine
runs' engine logs show the stage-type numbering SHIFTED exactly as the static
switch table predicts — 1.2.0.84 logs `Starting stage 2 of type 3` (download)
and `Starting stage 3 of type 4` (upload), while 1.3.0.102 logs `Starting
stage 2 of type 4` (download) and `Starting stage 3 of type 5` (upload): the
`http-download` type was INSERTED at 3, shifting download/upload by one.
Both runs also log `Running TCP test suite` — the NetGauge lane — live-
confirming the lane-selection branch (§3) takes the TCP path on live config.

## 2. New RTTI classes in 1.3.0 (absent from the 1.2.0 dump)

```
N5Ookla10IUDPSocketE            N5Ookla9Discovery10UPnPDeviceE
N5Ookla11SystemClockE           N5Ookla9Discovery12SSDPResponseE
N5Ookla16DnsQueryRecorderE     N5Ookla9Discovery7ManagerE
N5Ookla16HttpEventHandlerE     N5Ookla9Discovery9SSDPQueryE
N5Ookla17StageDownloadHttpE    N5Ookla9Discovery9UPnPQueryE
N5Ookla6Config10SerializerE
```

Notes: `DnsQueryRecorder` + the HAPPY_EYEBALLS strings corroborate the
changelog's DNS-path rework — the resolution/connection path changed after
1.2.0, which is why the S1–S4 behavioral re-test on the current client remains
owed (X3 in the methods register). `StageDownloadHttp` + `HttpEventHandler`
implement the http-download stage class. `Discovery::*` (SSDP/UPnP multicast
queries; `Ookla SharedSuite/1.0 UPnP Query`) is a LAN-discovery subsystem with
no swarm-visible surface (LOCAL network only; no referral semantics).
The connection-strategy class set is IDENTICAL across versions
(`Ookla::{ConnectionStrategy, RoundRobinConnectionStrategy,
SameServerConnectionStrategy}` + `Ookla::Config::{Lookup, SingleServer,
RoundRobin, SameServer}ConnectionStrategy`), reproducing RE-1..RE-4 and the
2026-12-23 §4(b) finding.

## 3. Lane-selection branch (suite runner)

The suite runner logs "Running TCP test suite" (string @0x19e73e) or
"Running HTTP test suite" (@0x19e755) depending on a stage-type field:
`cmpl $0x0, 0x8(%rbx)` @0x56819 → `jne 0x5689b` (HTTP suite) / fallthrough
(TCP/NetGauge suite). The stage type is produced by the config-side stage-name
parser (§1 jump table) — i.e. lane selection is CLIENT-CONFIG driven
(cli.speedtest.net), not server-triggered. No evidence of any NetGauge
server response flipping the lane (fixed-form profile RE-6 unchanged).

## 4. Redirect machinery placement (re-verification, consistent with 2026-12-23)

`Location:`, `Alt-Svc:`, `Enable redirect follow`, `Maximum redirects`
strings exist ONLY inside the embedded libcurl stack (control plane: config
fetch, embed API, saveTestResultUrl) in both versions. The measurement-lane
HTTP suite (`HTTPLatency`/`HTTPTest`/`HTTPUpload`, `latency.txt`,
`random4000x4000.jpg`, `upload.php`) has its own minimal HTTP client with NO
observed `Location`/redirect handling — redirect-following on that lane is
UNKNOWN and only reachable if Ookla ever ships the http-download stage in the
live config (experiment X5 in the methods register).

## 5. Reproducibility

```
# pin verification (all match the project pins / ookla-url-database.json)
sha256sum speedtest  # 1.2.0.84: 31f1124c5ab8acdae6b9fe1741e704df420f9f2e7d429679fabe62075453c051
sha256sum speedtest  # 1.3.0.102: 84645c4e3daa44787ede1dc8225abcbbbc71b42703634a1dea3bf1bf1b63442f
strings -n 6 speedtest-1.3.0 > s130.txt   # 7614 lines (this session)
strings -n 6 speedtest-1.2.0 > s120.txt   # 8916 lines
# RTTI delta
comm -13 <(grep -o "N5Ookla[0-9]*[A-Za-z0-9]*E" s120.txt | sort -u) \
         <(grep -o "N5Ookla[0-9]*[A-Za-z0-9]*E" s130.txt | sort -u)
# xref (vaddr == file offset for .rodata in this static-PIE; readelf -S to confirm)
objdump -d speedtest-1.3.0 > dis130.txt
python3 lab-tools/xref_scan.py dis130.txt 0x1a1eca 0x19e755
```

Binary formats: 1.2.0 ELF static (non-PIE), 2,613,400 B; 1.3.0 ELF static-PIE,
2,137,408 B (toolchain change per changelog: gcc 15.1 / musl 1.2.6).
