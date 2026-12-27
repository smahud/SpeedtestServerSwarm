# STATIC-SWEEP-FINDINGS — V53-A1: Ookla Speedtest CLI, cross-platform strings sweep

Workstream A1 of V53 (closes the V52 "cross-platform untested" verdict limit for the official CLI channel).
Scope: 20 binaries / 12 platforms / 2 versions, all downloaded from `https://install.speedtest.net/app/cli/...` on 2026-12-27 (see `EVIDENCE-INVENTORY.md`).
Method: `strings -t x -n 4` per binary (raw evidence in `sweeps/strings-*.txt`), scripted pattern battery (groups a–f, per-mission) in `sweeps/answers-*.txt`, unique-string diffs vs same-version linux-x86_64 in `sweeps/new-vs-baseline-*.txt`. Offsets below are hex file offsets from the strings output. Supplementary `strings -n 2` was used to check sub-4-char protocol tokens.

**Evidence labels (repo convention):**
- **VERIFIED** — direct string-offset evidence in this sweep.
- **OBSERVED** — HTTP/channel-level observation (see EVIDENCE-INVENTORY).
- **INFERRED** — reasoned from string-level evidence only (no disasm).
- **NOT-TESTED** — deliberately not examined (PE/Mach-O disassembly, runtime behavior).

No binary was executed; no speedtest was run. Linux-x86_64 disassembly claims referenced here are V52's, not re-derived.

---

## 1. Baseline parity check (VERIFIED)

- 1.2.0-linux-x86_64 binary sha256 `31f1124c…` and 1.3.0-linux-x86_64 `84645c4e…` match V52's recorded hashes exactly → same artifacts.
- Baseline sweep reproduces V52's key offsets: 1.3.0 `connectionStrategies` @0x1a04a8 (V52: 0x1a04a8 ✓), 1.2.0 @0x1d5bf6 (V52: 0x1d5bf6 ✓); `numServers` @0x1a053f (1.3.0) / @0x1d5ab3 (1.2.0); 1.3.0 `firstServerIndex` @0x1a1f9d, `reconnectionStrategy` @0x1a1fae, `failed-exceeds-scaled` @0x1a041a, `clientAuthToken` @0x1a17c1, config URL @0x19b85d, legacy embed URL @0x19da82, `app.licenseKey` @0x19da73, version `1.3.0.102` @0x19d25d, build tag `1.bcc05cbb15` @0x19ea71, platform marker `speedtest-cli-linux-x86_64` @0x19eb15.
- No url2/url3/host2/host3/alternate/addressLimit/dialCandidates/maxAddresses/candidateCount/endpoints/getResponseHeader strings in either baseline (VERIFIED, matches V52). "Location" hits are curl HTTP-header handling only (1.3.0 adds "Multiple Location headers" @0x1a931f — curl 8.22 behavior; 1.2.0 has none).

Everything below EXTENDS this to the other 11 platforms.

## 2. Multi-server engine per platform — 1.3.0 (build 1.3.0.102, hash `bcc05cbb15`) — VERIFIED on all 12 platforms

Key offsets (first hit per binary; macosx = x86_64 slice / arm64 slice):

| platform | connectionStrategies | numServers | firstServerIndex | reconnectionStrategy | failed-exceeds-scaled | clientAuthToken | SERVER_HOST_AUTH |
|---|---|---|---|---|---|---|---|
| linux-x86_64 | 1a04a8 | 1a053f | 1a1f9d | 1a1fae | 1a041a | 1a17c1 | absent |
| linux-aarch64 | 19e27e | 19e310 | 19fa85 | 19fa96 | 19e1f0 | 19f597 | absent |
| linux-armel | 1aa14e | 1aa1e0 | 1ab923 | 1ab934 | 1aa0d4 | 1ab0a0 | absent |
| linux-armhf | 1a6dc0 | 1a6e52 | 1a8595 | 1a85a6 | 1a6d46 | 1a7d12 | absent |
| linux-i386 | 19efc2 | 19f059 | 1a07b8 | 1a07c9 | 19eeef | 19febb | absent |
| win64 (PE32+) | 1df938 | 1dfb58 | 1e1100 | 1e10d0 | 1dfa80 | 1e0e80 | absent |
| macosx-universal (x86_64 slice) | c9f1f | ca004 | c9aec | c9b10 | c9b31 | c9890 | absent |
| macosx-universal (arm64 slice) | 1ab089 | 1ab16e | 1aac33 | 1aac57 | 1aac78 | 1aa9be | absent |
| freebsd13-x86_64 | 2c015 | 37981 | 2c02a | 2fbea | 36fe4 | 2c9a8 | absent |
| freebsd14-x86_64 | 2c0bc | 3796c | 2c0d1 | 2fd05 | 36fcf | 2ca4c | absent |
| freebsd14-arm64 | 2c451 | 37ed2 | 2c466 | 300e8 | 3761b | 2ce7a | absent |
| freebsd15-x86_64 | 2c081 | 3775f | 2c0bf | 2fc6f | 36e14 | 2ca01 | absent |
| freebsd15-arm64 | 2c3cf | 37e32 | 2c3e4 | 30066 | 3757b | 2cdf8 | absent |

Also VERIFIED on every platform: type strings `single-server`, `round-robin`, `same-server`; engine messages `Connection strategy '` , `Connection strategy 'same-server' is only valid for the reconnect scope`, `No connection strategy defined for scope `, `SameServerConnectionStrategy may only be used to reconnect`, `connectionStrategies: invalid scope '`; and the full RTTI strategy family:
- Itanium-mangled (linux/freebsd/macosx): `N5Ookla6Config18ConnectionStrategyE` (base, e.g. macosx @0xb2985; 1.2.0-linux-x86_64 @0x1d3b00), `N5Ookla6Config24LookupConnectionStrategyE`, `N5Ookla6Config30SingleServerConnectionStrategyE`, `N5Ookla6Config28RoundRobinConnectionStrategyE`, `N5Ookla6Config28SameServerConnectionStrategyE` + boost `sp_ms_deleter/sp_counted_impl_pd` wrappers + non-Config `N5Ookla28RoundRobinConnectionStrategyE` / `N5Ookla28SameServerConnectionStrategyE` (e.g. 1.3.0-linux-x86_64 @0x18f840–0x18fac0, 0x190e60, 0x1911a0).
- MSVC-mangled (win64): `.?AUConnectionStrategy@Config@Ookla@@`, `.?AULookupConnectionStrategy@Config@Ookla@@` @0x24e640, `.?AUSingleServerConnectionStrategy@Config@Ookla@@` @0x24f190, `.?AURoundRobinConnectionStrategy@Config@Ookla@@` @0x24e910, `.?AUSameServerConnectionStrategy@Config@Ookla@@` @0x24f150.
- Scope tokens: win64 standalone `initial` @0x1df7b8 / `scaled` @0x1df7c0 / `reconnect` @0x1df7c8; macosx `initial` @0xca0b0 / `scaled` @0xca0b8 / `reconnect` @0xca0bf (+arm64 slice). Linux/freebsd builds show standalone `initial` (e.g. 1.3.0-linux-x86_64 @0x1a0313) but no standalone `scaled`/`reconnect` token — **INFERRED** compiler suffix-merging (`scaled` = tail of `failed-exceeds-scaled` @0x1a041a; `reconnect` = tail of "…may only be used to reconnect" @0x1a2104), i.e. presentation artifact, not a functional difference (the scope-parsing messages are present on all platforms).

## 3. Multi-server engine per platform — 1.2.0 (build 1.2.0.84, hash `ea6b6773cf` per FreeBSD +MANIFEST) — VERIFIED on all 8 platforms

| platform | connectionStrategies | numServers | firstServerIndex / reconnectionStrategy / failed-exceeds-scaled | SERVER_HOST_AUTH | clientAuthToken |
|---|---|---|---|---|---|
| linux-x86_64 | 1d5bf6 | 1d5ab3 | all absent | 1d84a1 | absent |
| linux-aarch64 | 1d0a4c | 1d0904 | all absent | 1d2ca1 | absent |
| linux-armel | 1e5d1e | 1e5bd6 | all absent | 1e7d0d | absent |
| linux-armhf | 1e3ed6 | 1e3d8e | all absent | 1e5ec5 | absent |
| linux-i386 | 1eaa36 | 1ea8f3 | all absent | 1ed135 | absent |
| win64 | 186f90 | 1870b0 | all absent | 1894d8 | absent |
| macosx-universal (x86_64/arm64 slices) | 10335f / 25c343 | 103455 / 25c439 | all absent | 10357c / 25c560 | absent |
| freebsd13-x86_64 | a03f | d6e7 | all absent | a054 | absent |

- 1.2.0 key set on every platform: `connectionStrategies`, `numServers`, `single-server`, `round-robin`, `same-server`, scopes `initial` (linux-x86_64 @0x1d3726) and `scaled` (linux-x86_64 @0x1d3758; win64 @0x186ed8), plus reconnect-scope handling messages (`SameServerConnectionStrategy may only be used to reconnect` 1.2.0-linux-x86_64 @0x1d4fc7; `Connection strategy 'same-server' is only valid for the reconnect scope` @0x1d5aca). Win64/macosx additionally have a standalone `reconnect` scope token (win64 @0x186ee0) — see §6 refinements.
- **SERVER_HOST_AUTH (VERIFIED):** present exactly once per 1.2.0 binary/arch-slice on ALL 8 platforms (offsets above; macosx once per slice), absent from ALL 12 1.3.0 binaries. It is version-bound, not platform-bound. Extends V52's linux finding ("present once in data, zero code refs").

## 4. Endpoint / alternate-address channels — VERIFIED absent everywhere (all 20 binaries)

`url2`, `url3`, `host2`, `host3`, `addressLimit`, `dialCandidates`, `maxAddresses`, `candidateCount`, `endpoints`, `getResponseHeader`: **0 hits in every binary**. `alternate`: only Windows schannel TLS string "CryptDecodeObjectEx() returned no alternate name information." (win64 1.2.0 @0x198630, 1.3.0 @0x1f15b0) — certificate alt-name, unrelated to server addresses. `Location`: 1.2.0 = 2 hits (HTTP header handling: `Location` + `Location:`), 1.3.0 = 3 hits (adds `Multiple Location headers`, curl 8.22) — redirect handling, no alternate-server semantics. **No platform carries an address-expansion or candidate-list mechanism at string level.**

## 5. Protocol, config-source, resolver, and version evidence (cross-platform)

**Protocol set — VERIFIED identical on all 20 binaries:** `PING `, `DOWNLOAD `, `UPLOAD `, `GETIP`, `YOURIP`, `CAPABILITIES`, `UPLOAD_STATS` (+ format `UPLOAD_STATS %1% %2% %3%`), `INITPLOSS`, `PLOSS` (+ messages `Unexpected PLOSS response.`, `Invalid PLOSS response, …`, `Failed to read/write PLOSS …`), UDP `RECV %d %lld [%d %d %d]`, `ME %d %d`, `LOSS %d %d %s %lld` / `LOSS %d %d %s`, `TRACEROUTE `, ` CONFIG `, handshake `Protocol error: Did not receive HELLO; input:%s result:%s key:%s`. The `HI ` command token is 3 chars (below `-n 4`); `strings -n 2` finds `HI ` in 1.3.0-linux-x86_64 @0x1cfe0 (VERIFIED); standalone `HI` bytes exist in macosx/freebsd/win64 binaries too (OBSERVED, ambiguous code-vs-data). macOS additionally wraps the handshake as `Hello handshake failed with the server` (@0xcb871; already present in 1.2.0 @0x1041a7) and `Loaded latency: Hello handshake failed with the server`. **`PONG`, `QUIT`, `BYE`: 0 hits, case-insensitive, in all 20 binaries (VERIFIED). `extcredentials`, `jwt`: 0 hits everywhere (VERIFIED).**

**Config source — VERIFIED identical everywhere:** `https://cli.speedtest.net/api/cli/config` (1.3.0-linux-x86_64 @0x19b85d; win64 @0x1d4b38; macosx @0xc5311/0x1a6439; freebsd15-arm64 @0x31292), legacy `http://www.speedtest.net/api/embed/api.php` (@0x19da82 etc.), `app.licenseKey`, `message.text`, `message.priority`, `fatal`, `warning`. No server-list URL string (e.g. `api/js/servers`) in any binary — server list comes via the config fetch, uniformly.

**Resolver / connection-stack hints (this is where platforms differ — implementation only):**

| platform family | DoH strings | HAPPY-EYEBALLS | resolver/stack evidence |
|---|---|---|---|
| 1.3.0 linux (all 5 arches) | 12 hits | 7 hits (e.g. `HAPPY-EYEBALLS` @0x1ac5b5, `happy eyeballing to %s %s:%u` @0x1ac3df) | static-pie stripped: no `getaddrinfo` string, but RTTI `N5Ookla13INameResolver15m_getAddrInfoFnMUlPKcS3_PK8addrinfoPPS4_E_E` @0x191a80, `N5Ookla5Posix12NameResolverE` @0x191bc0, `N5Ookla16DnsQueryRecorderE` @0x18fd60, `N5Ookla13ResolverCacheE`, `N5Ookla17ResolvedAddressesE` @0x191d40, `N5Ookla18ConnectionResolverE`, `N5Ookla23AddressResolutionReport11ReportEntryE` |
| 1.3.0 win64 | 12 hits | 8 hits (incl. `happy eyeballing to HTTP/3 proxy %s:%u` @0x1ee6b0) | `getaddrinfo`/`freeaddrinfo` imports @0x244e12/@0x244e50; MSVC RTTI `.?AVNameResolver@Windows@Ookla@@`, `.?AVSocketApi@Windows@Ookla@@`, `.?AUSocket@Windows@Ookla@@`, `.?AUDPSocket@Windows@Ookla@@`, `.?AUWinSockSession@Windows@Ookla@@`; same Ookla resolver classes as linux (DnsQueryRecorder/ResolverCache/ResolvedAddresses/ConnectionResolver/AddressResolutionReport) |
| 1.3.0 freebsd (all 4) | 12 hits | 8 hits | dynamic ELF: `getaddrinfo` import; `N5Ookla5Posix{9SocketApi,6Socket,9UDPSocket,12NameResolver,13ThreadFactory}` RTTI (e.g. freebsd15-arm64 @0x3c252–0x3c45b) — same Posix stack as linux |
| 1.3.0 macosx (both slices) | **0 hits** | **0 hits** | **No libcurl strings at all.** `Ookla::Cocoa::{HttpFactory,SocketFactory,Socket,HttpResponse,ThreadFactory}` RTTI (@0xb277d–0xb6da6); ObjC `NSURLSession/NSURL/NSMutableURLRequest/NSHTTPURLResponse`; Network.framework symbols `nw_connection_create/send/receive/start…`, `nw_endpoint_create_host` @0xe5a73, framework path `/System/Library/Frameworks/Network.framework/…/Network` @0x4bb8; libSystem `_getaddrinfo` @0xeddd6 |
| 1.2.0 linux/freebsd/win64 (7) | 8 hits | **0 hits** | same Posix/Windows stacks; curl 7.83-era strings |
| 1.2.0 macosx | 0 hits | 0 hits | NSURLSession + Cocoa classes already present in 1.2.0 (`@"NSURLSession"` @0x105e08; `Hello handshake failed…` @0x1041a7) |

**Version / build IDs (VERIFIED):** `1.3.0.102` in every 1.3.0 binary (linux-x86_64 @0x19d25d; win64 @0x1d78c8 + Jenkins `C:\Users\Jenkins\…_release-speedtest-cli-1.3.0.102\…` paths; macosx @0xc534b + `/Users/jenkins/workspace/_release-speedtest-cli-1.3.0.102/…`; build tag `1.bcc05cbb15` linux @0x19ea71, macosx @0xc92dd). `1.2.0.84` in every 1.2.0 binary (linux-x86_64 @0x1c6b84 + `/opt/jenkins/…` paths; macosx @0xfedde + `/Volumes/Jenkins/…`; win64 @0x176f78; freebsd13 via +MANIFEST `1.2.0.84-1.ea6b6773cf`). Platform markers: `speedtest-cli-linux-x86_64` @0x19eb15, `speedtest-cli-macosx-generic` @0xc5cd2, `arm64/` @0xc92ee, `freebsd` markers in FreeBSD builds, Windows `Windows`/schannel strings.

## 6. Refinements / corrections to the V52 record

1. **"reconnect" scope is not new in 1.3.0** (V52 implied 1.2.0 had only initial/scaled): reconnect-scope *messages* and (on win64/macosx) a standalone `reconnect` token exist in **1.2.0** on all platforms. Genuinely new in 1.3.0: the config keys `firstServerIndex`, `reconnectionStrategy`, and the `failed-exceeds-scaled` scope/type. (VERIFIED messages; INFERRED linux standalone-token absence = clang suffix-merge.)
2. **SERVER_HOST_AUTH is version-bound, not linux-bound** — present once in every 1.2.0 binary across all 8 platforms, absent from every 1.3.0 binary across all 12. (VERIFIED)
3. **DoH existed in 1.2.0** (8 hits on every curl-based platform); HAPPY-EYEBALLS strings arrive with the 1.3.0 curl upgrade (7–8 hits); macOS has neither in any version because it does not embed curl at all. (VERIFIED)
4. **macOS artifact shape:** `macosx-universal.tgz` = Mach-O universal (x86_64+arm64) — not a .pkg; both arch slices contain the identical engine key set. (VERIFIED)
5. **macOS 1.3.0 "native Apple networking socket implementation"** (changelog) is visible at string level: Network.framework `nw_*` + `Ookla::Cocoa::Socket*` RTTI; config fetch goes through NSURLSession. Engine keys and protocol set are nonetheless identical to other platforms. (VERIFIED strings; INFERRED functional equivalence of the strategy layer)

## 7. Platform-unique strings vs linux-x86_64 (keyword-filtered diffs, `sweeps/new-vs-baseline-*.txt`)

- **win64 (both versions):** Windows socket layer RTTI (`Windows@Ookla` classes), MSVC `Concurrency::` runtime RTTI, schannel TLS messages, `Authorization: Negotiate`, `%s socket %zu connected: [%s:%d] -> [%s:%d]`, `getaddrinfo` imports. No new engine/config/protocol keys.
- **macosx (both versions):** Cocoa/NSURLSession/Network.framework symbol names (listed above), error enums `BadServerResponse`, `BadUrl`, `ConnectionCancelled`, `ConnectionLost`, `DNSLookupFailed`, `HostConnectFailed`, `Failed to connect`, `Failed to read from socket (connection is closed)`, `Hello handshake failed…`. No new engine/config/protocol keys.
- **freebsd:** Posix stack RTTI (same family as linux), `getaddrinfo` imports, FreeBSD version markers; nothing engine-relevant beyond linux.
- **linux 32-bit/arm variants:** marker diffs only (`/aarch64-linux-musl`, `armel`, `armhf`, `i386`); engine keys identical (offsets in §2/§3).

**NOT-TESTED:** disassembly of PE (win64) and Mach-O (macosx) binaries — `objdump` was not used on them; deliverable here is strings-level (per mission). Disassembly of linux-aarch64/arm32/i386 and freebsd ELFs. All runtime behavior. The V52 linux-x86_64 resolver "pin to 1 address" (`movl $0x1` @0x9634e, 1.3.0) has no equivalent disasm check on other platforms here.

## 8. What this changes for the V53 verdict

1. **No platform binary exposes a multi-server or endpoint mechanism that linux-x86_64 does not.** The full engine (connectionStrategies + 4 strategy classes + numServers/firstServerIndex/reconnectionStrategy + scopes initial/scaled/reconnect/failed-exceeds-scaled + types single-server/round-robin/same-server) is present in **all 20 binaries across 12 platforms**, with identical key names. VERIFIED.
2. **No platform lacks the engine.** macOS included, despite having a completely different networking stack (no libcurl: NSURLSession + Network.framework). VERIFIED at string level.
3. **No new config keys and no new protocol strings anywhere.** The alternate-address channel space (url2/url3/host2/host3/alternate/addressLimit/dialCandidates/maxAddresses/candidateCount/endpoints/getResponseHeader) is empty on every platform and version. Cross-platform differences are implementation-only (TLS backend, socket API classes, MSVC runtime RTTI, Apple nw_*).
4. **Channel is static:** no version newer than 1.3.0.102 exists on install.speedtest.net for any of 21 platform name patterns (108 × 403 AccessDenied XML on 2026-12-27); the official page still links 1.3.0; win64 1.3.0 was rebuilt 2026-12-08 (same version/build hash bcc05cbb15). OBSERVED.
5. **Closing the verdict limit:** V52's server-selection conclusions drawn from linux-x86_64 strings (multi-server engine compiled-in but default single-server; no alternate-address keys; address resolution pinned to 1 address via code constant, not config) now generalize to **every** official CLI platform at the same evidence level. The single caveat: the address-limit *constant* was verified by disasm only on linux-x86_64 (V52); on win64/macosx/freebsd/linux-arm it is NOT-TESTED at disasm level, but no platform adds any string-visible knob that could raise the address limit, and the resolver class family (INameResolver/Posix|Windows|Cocoa stacks, ResolverCache, ResolvedAddresses, ConnectionResolver, DnsQueryRecorder, AddressResolutionReport) is the same engine everywhere. INFERRED: platform pinning behavior matches linux unless runtime evidence says otherwise.
6. **SERVER_HOST_AUTH** should be treated as a 1.2.0-era data remnant present on all platforms (not a linux-specific or code-referenced feature); `clientAuthToken` is a 1.3.0 feature on all platforms. Both VERIFIED.
