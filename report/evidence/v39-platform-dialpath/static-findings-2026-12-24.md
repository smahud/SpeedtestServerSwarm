# Static findings — V39 (2026-12-24)

Method: strings (-n 4/-n 6, with `-t x` offsets), Itanium-RTTI/MSVC-RTTI
extraction, `readelf -S`, full `objdump -d` of the linux 1.3.0 binary
(388,325 insns) and the win64 PE (504,773 insns), RIP-relative xref
scanning (the V38 `xref_scan.py`), Mach-O fat-header parsing in pure
python. **ZERO binary execution** (same class as V37-cont2 / HTTP302 /
V38). Limits are recorded per finding.

Reference set (all digest-verified this session; see `SHA256SUMS`):

| Binary | sha256 | Notes |
|---|---|---|
| CLI linux 1.2.0.84 | `31f1124c…` | behavior baseline (B1–B14 scope) |
| CLI linux 1.3.0.102 | `84645c4e…` | V38 delta baseline |
| CLI win64 1.3.0 (`speedtest.exe`) | `dda7a5f1…` | PE32+ x86-64, 7 sections |
| CLI macosx-universal 1.3.0 | `e2ee51b7…` (tgz) | fat: x86_64 968,544 B + arm64 920,112 B |
| OoklaServer 2.11.5.2 | `f19e5ed2…` | protocol reference (parent repo pin, re-verified) |

## F-1 Cross-platform engine parity (STATIC-OBSERVED, fresh)

The multi-server engine and the expanded 1.3.0 config vocabulary are
present in ALL FIVE binaries (linux 1.2.0/1.3.0, win64 1.3.0, macosx
1.3.0 x86_64/arm64):

- Strategy classes (RTTI): `Ookla::{ConnectionStrategy,
  RoundRobinConnectionStrategy, SameServerConnectionStrategy,
  SingleServerConnectionStrategy}` + `Ookla::Config::LookupConnectionStrategy`
  — plus the `SameServerConnectionStrategy may only be used to reconnect`
  guard string, everywhere.
- 1.3.0 config keys: `reconnectionStrategy`, `firstServerIndex`,
  `serverCount`, `connectionStrategy` (win/mac carry 2 occurrences each —
  parser+serializer), `connectionStrategies` + `connectionStrategies:
  invalid scope '` guard, `single-server`/`round-robin`/`same-server`,
  `serverHTTPFallback`.
- Stage vocabulary: `http-download` stage name + `StageDownloadHttp` +
  `HttpEventHandler` RTTI on all 1.3.0 platforms.
- `DnsQueryRecorder` RTTI on all 1.3.0 platforms.

Consequence: the R1–R5/SAED closure's scope caveat ("tested combination =
Linux/x86_64 CLI") is now covered STATICALLY for win64 and macOS too — the
same client-config-gated, server-unreachable surfaces exist on every
official platform. No closed register is reopened (the reopen conditions
are about LIVE CONFIG / new versions, not about static presence).

## F-2 macOS transport stack (STATIC-OBSERVED, fresh) — D7 static closure

Linked dylibs of BOTH macos slices (LC_LOAD_DYLIB parsed):
`Foundation`, `libz.1`, **`Network.framework`**, `libSystem.B`,
**`libresolv.9.dylib`**, `libc++.1`, `CoreFoundation`, `libobjc.A`.

- The "native Apple networking socket implementation" (1.3.0 changelog) is
  **Network.framework**: `nw_connection` ×18, `nw_endpoint` ×4,
  `nw_protocol` strings present in both slices.
- **MPTCP is NOT used**: `mptcp`/`multipath` (case-insensitive) = 0
  occurrences; `nw_parameters_create_multipath`, `SO_MULTIPATH`,
  `multipath_tcp`, `MP_CAPABLE`, `MP_JOIN`, `MP_PRIO` all absent.
  Network.framework does not enable MPTCP implicitly — it must be
  requested; nothing in the binary does.
- The control/config lane on macOS is **URLSession/NSURLSession** (NOT
  libcurl: zero libcurl strings; `Location:`/`CURLOPT_`/`Enable redirect
  follow`/`Alt-Svc` all absent from the macOS slices). `cli.speedtest.net`
  and `app.saveTestResultUrl` ARE present → live-config fetch and
  default result publishing exist on macOS exactly as on linux/win
  (AUD-44 basis is cross-platform).
- DNS on macOS goes through `libresolv.9.dylib` (the `DnsQueryRecorder`
  path), not the BSD `getaddrinfo` path used on linux/win.

D7 verdict update: **MPTCP statically ruled out for macOS 1.3.0**. X6
(on-device probe) is downgraded to an optional runtime confirmation.

## F-3 Windows build (STATIC-OBSERVED, fresh)

- ABI: MSVC-style RTTI (`.?AV…` present; Itanium `N5Ookla…` absent) —
  the engine class set is nevertheless identical (found as plain
  substrings; MSVC type descriptors carry the same names).
- `WSAStartup` present (Winsock); the same NetGauge command tokens, the
  same config keys, the same `DnsQueryRecorder`/`HAPPY_EYEBALLS` family.
- The per-connect retry counter is **byte-identical logic** to linux:
  `incb 0x9(%rsi)` / `cmpb $0x5,0x9(%rsi)` / `ja …` at win64
  `0x140125dab` — retry budget 6 (0..5), same struct offset (see F-4).

## F-4 1.3.0 dial-layer architecture (linux deep-dive + win64 confirmation)

The 1.2.0 binary has NONE of the following strings; all are new in 1.3.0
(linux+win; macOS delegates to the OS stack):

- **Tunnel/proxy-aware connection layer**: attempt logging
  `happy eyeballing to %s %s:%u` with the first field selecting
  `"origin"` (`0x1ac593`) vs `"proxy"` (`0x1aa965`); adjacent strings
  `HTTP proxy`, `added SSL filter for origin`, `new tunnel state
  'failed'`.
- **Happy-Eyeballs state machine** (fn ≈ `0x10655e`–`0x108b00`, linux):
  `happy eyeballs timeout expired, start next attempt` (`0x1ac0f6`),
  `HAPPY_EYEBALLS timeout due, re-evaluate` (`0x1ac284`),
  `next HAPPY_EYEBALLS timeout in %ldms` (`0x1ac2ac`) — the next timeout
  is computed as a min-of (cmovle at `0x10714f`), not a fixed constant.
- **Address selection per attempt is FAMILY-SLOTTED**: the attempt
  starter (`0x107e94`–`0x107ee9`) picks between two pre-resolved address
  slots (+0x10/+0x20 of the resolved-address context) keyed by a family
  byte, and logs `Resolved address %d: %s` per address in the resolver
  (`0x96b3b`, the `DnsQueryRecorder` loop). No multi-A-record iteration
  was observed at the dial layer — the eyeballs machine races
  family/origin-vs-proxy candidates, not A-record lists.
- **Per-connect retry budget 6**: `retrying connect, %d. time`
  (`0x1ac59a`) — counter at struct +0x9, `cmp $0x5` → bail (linux
  `0x108989`–`0x1089a6`; win64 `0x140125dab`–`0x140125db2`).
- **Dual-stack DNS with bounded window**: `Disabling AAAA DNS records`
  (`0x1a1411`), `DNS lookup of %s didn't complete dual-stack in %d ms,
  using IPv4-only` (`0x1a142c`), `DNS lookup of %s failed but succeeded
  IPv4-only` (`0x1a1472`) — the changelog AAAA fix.
- connect() error handling treats errno 0 / 115 (EINPROGRESS) as
  in-progress (`0x95ce0`–`0x95cf4`) and logs `Connect failed` /
  `Timeout occurred in connect.` otherwise; the connection manager
  replaces failed connections (`Connection %d failed. Added connection
  and continuing test.` `0x1a12b7` vs `…Not adding connection since we
  are throttled.` `0x1a12f3`) through a ConnectionStrategy virtual call.

Static PRIORS for the owed runtime experiments (predictions, not
behavioral claims):
- **X3 (S1–S4 re-run on 1.3.0)**: pin-first likely PRESERVED (family
  slots ≠ A-record iteration; ResolverCache/ResolvedAddresses class set
  unchanged from 1.2.0).
- **X1/X2 (mid-session refusal)**: the dialer retries the SAME connect
  up to 6 times; whether a refused address advances to the next A record
  within one dial is NOT determined statically — the runtime experiment
  stays decisive.

## F-5 The `suite.*` config-schema cluster (STATIC-OBSERVED, fresh)

498 contiguous rodata strings at `0x1a0000–0x1a3000` (linux 1.3.0.102)
map the full live-config-facing vocabulary (raw dump preserved with the
session deliverables; digest `a52732b6…` in SHA256SUMS). Highlights
beyond the V38 register:

- Stage-array element types: `primer`, `httpDownload`, `traceroute`,
  `metadata`, `packetloss`, `cpumetrics`, `loadedlatencyTcp`,
  `loadedlatencyUdp` (block `0x1a08b3`–`0x1a0902`) — a richer stage model
  than the V38 testStage switch mapped.
- Loaded-latency scope carries **`usePrimaryServerOnly`** (`0x1a079e`) —
  config-side confirmation of the loss-channel single-server shape (B10).
- `suite.global.dns` + **`attempts`** (`0x1a086c/0x1a087d`) — DNS retry
  count is client-config-side.
- **Kernel-accelerator surface**: `enableKmod`, `/dev/speedtest`,
  `Detected kernel accelerator module.`, `Kernel module version %d,
  expected %d.`, `SO_OFFLOAD`, Broadcom `TCP_DISCARD` handling.
- `usePlatformSockets` (`0x1a1787`) — the switch behind the macOS
  Network.framework stack; QoS `serviceClass` values
  (Default/BestEffort/Background/InteractiveVideo/InteractiveVoice/
  ResponsiveData/Signaling) and `interfaceType` (WiFi/Cellular/Wired/
  Loopback).
- **http-download lane internals**: `Start HTTP Download stage on thread
  %d`, `Begin HTTP Download of http://%s%s%s`, `GET %s%s HTTP/1.1`,
  `Host: %s`, `Content-Length:` handling, `HTTP_DOWNLOAD_ERROR` family,
  `No HTTP URL available`, `Server url invalid` — a minimal hand-rolled
  HTTP client that constructs `http://` (not https) URLs; **no
  `Location:`/redirect handling exists anywhere on this lane**
  (consistent with V38 §4 / the 2026-12-23 §4(a) verdict).
- **Platform divergence inside the HTTP lane** (new): the legacy
  `HTTPLatency`/`HTTPTest`/`HTTPUpload` classes and the
  `random4000x4000.jpg`/`upload.php` endpoint strings exist ONLY in the
  linux builds; win64/macOS carry `StageDownloadHttp`/`HttpEventHandler`
  and `latency.txt` but NOT the legacy endpoint strings. If Ookla ever
  ships the http-download stage in live config, the per-platform endpoint
  surface must be re-verified (X5 scope extension).
- `serverHTTPFallback` (`0x1a2e80`) — the per-server field feeding the
  HTTP lane's URL (the legacy `url`/`url2` server-list surface, which
  the daemon already serves in parity).

## Method limits (honest)

- Mach-O slices were analyzed strings/RTTI/load-command level only — no
  Mach-O disassembler exists in this environment (objdump lacks the
  target); the F-5/F-4 code-level claims are linux+win64 only.
- Static absence of strings is strong but not absolute (tail-merging,
  protector packing on the server reference binary — known U-01 class);
  every load-bearing verdict above is additionally grounded in either
  cross-platform replication or prior wire evidence.
- No behavioral claim about the official client is made from this file;
  the owed runtime experiments (X1/X2/X3) remain decisive.
