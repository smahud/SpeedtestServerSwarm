# ANDROID STATIC RE — Speedtest by Ookla 7.1.6 (org.zwanoo.android.speedtest, versionCode 267030)
V53-A3 · strings-level static reverse engineering only · labels: OBSERVED / VERIFIED / INFERRED / NOT-TESTED / BLOCKED

Artifact: `artifacts/speedtest_7.1.6_aptoide.apk` (sha256 `8ef7ab13a60770716794712d0e2f3a311e4e5e0283d96817452e19921266c3b2`),
signed by Ookla's own certificate (see EVIDENCE-INVENTORY §1). Built 2026-12-05.

---

## 1. Engine identification

The Android measurement engine is a **native C++ library**, OBSERVED at:

    lib/x86_64/libandroidsharedsuite.so   (2,951,368 bytes; this Aptoide build ships x86_64 only)

- Self-identification string (OBSERVED, offset 0x105cf8): **`Ookla SharedSuite/1.0 UPnP Query`**
  → engine lineage is **"SharedSuite" v1.0**, NOT the CLI's netgauge 1.x and NOT web engine 3.1.3. Distinct lineage,
  shared OoklaSuite C++ core (see below).
- Build paths (OBSERVED, e.g. 0xfc519, 0xfc648, 0xfcbfa, 0xfd939, 0xfe009, 0xff0c9, 0x105c70, 0x10625d):
  `/opt/jenkins/workspace/ookla_android-sharedsuite_master/submodules/speedtest-sharedsuite/suite/OoklaSuite/*.cpp`
  → product is the `speedtest-sharedsuite` submodule; source files OBSERVED: `Suite.cpp`, `Stage.cpp`,
  `ThreadedStage.cpp`, `SmoothingProgressListener.cpp`, `Posix/NameResolver.cpp`, `Posix/Socket.cpp`,
  `INameResolver.cpp`, `StageLatency.cpp`, `StageUploadTCP.cpp`, `StageLoadedLatency.cpp`, `StageTraceroute.cpp`,
  `StagePacketLossReceive.cpp`, `PacketLossSendStage.cpp`, `PacketLossGetReportStage.cpp`,
  `DeviceDiscovery/SSDPQuery.cpp`, `RandomBuffer.cpp`. Stage classes also include **`Ookla::StageDownloadTCP`**
  (symbol 0xa75f7 — its ctor takes `ConnectionResolver` + `ThroughputCalculator` + `EngineStats::ThroughputStats`,
  i.e. the connection-strategy resolver is wired into the download stage) and `Ookla::ConnectionResolver`
  (0x100173).
- JNI binding package (OBSERVED): `com.ookla.sharedsuite.internal.libooklasuiteJNI` (SWIG-generated),
  mirrored as Java classes in classes5.dex (`Lcom/ookla/sharedsuite/internal/...`), consumed by the Kotlin app
  `com.ookla.mobile4.*` (classes6.dex).
- Java-side QoE SDK additionally present (OBSERVED): `com.ookla.sdk.qoe.*` (tti/pageload/trafficprofile/address
  models incl. `com.ookla.sdk.qoe.tti.models.OoklaServer`, `ClientAuth`) — used for video/page-load QoE tests.
- RTTI namespace (OBSERVED): `N5Ookla…` (e.g. `_ZN5Ookla6Config…`, `_ZTVN5Ookla17IProgressListenerE`).
- Compiler string: Android clang 21.0.0 (r563880) — modern 2025/2026 toolchain (OBSERVED 0x2cffa0).

App Java layer package: `com.ookla.mobile4` (4th app generation) — OBSERVED (`com.ookla.mobile4.screens.main.MainActivity`).

## 2. MULTI-SERVER / MULTI-ENDPOINT ENGINE VOCABULARY — **PRESENT** (core finding)

All OBSERVED in `libandroidsharedsuite.so` strings (hex = file offsets in the .so):

### 2.1 Connection strategies (four classes, per-scope map)
| Item | Evidence (offset) |
|---|---|
| `Ookla::Config::ConnectionStrategy` base + `Scope` enum | 0x3adca, 0x3af04 (RTTI); `std::map< enum Ookla::Config::ConnectionStrategy::Scope, boost::shared_ptr<Ookla::Config::ConnectionStrategy> >` 0x1034f2 |
| Scope string literals: **`connect`** / **`reconnect`** / **`lookup`** / **`speedtest`** | 0x104425 / 0x10464d / 0x105c12 / 0x106223 |
| `Ookla::Config::LookupConnectionStrategy` (IP-lookup-phase strategy) | 0x1067e6 |
| `Ookla::Config::SingleServerConnectionStrategy` | 0x42781, 0x106834 |
| `Ookla::Config::RoundRobinConnectionStrategy` | 0x42abc, 0x106888 |
| **Multi-server ctor**: `Ookla::RoundRobinConnectionStrategy(std::vector<Ookla::Config::Server>, shared_ptr<ILock>, uchar, uchar)` | 0x61c82 |
| Single-server ctor: `(Ookla::Config::Server const&, shared_ptr<ILock>, uchar, uchar)` | 0x61bbf |
| `Ookla::Config::SameServerConnectionStrategy` — "may only be used to reconnect" | 0xfdf7f; strategy `'same-server'` "only valid for the reconnect scope" 0xfd488, literal `same-server` 0xfd913 |
| **`numServers`** + **`skip`** configurable on `RoundRobinConnectionStrategyConfig` | JNI `…RoundRobinConnectionStrategyConfig_1numServers_1set/get` 0x428bc/0x42925, `…_1skip_1set/get` 0x4298e/0x429f1; Java mirror `RoundRobinConnectionStrategyConfig_numServers_get/set`, `_skip_get/set` (classes5.dex 0x65a23e–0x65a2d1) |
| `RoundRobinConnectionStrategy_nextServer` (SWIG 0/1) | 0x61d0b, 0x61d74 |
| Strategy type names in Java: `TypeRoundRobin`, `TypeSameServer`, `TypeSingleServer` | classes5.dex 0x686336–0x686356 |
| `StageConfig::createDefaultConnectionStrategies()` / `parseConnectionStrategies(boost::property_tree)` | 0x56388 / 0x56e16 — **strategies are JSON-config-parseable** |
| Error: `No connection strategy defined for scope` | 0xfc0f1 |
| Errors: `connectionStrategies: invalid scope '` 0x102933; `Attempt to dereference null Ookla::Config::ConnectionStrategiesMap` 0xfbf09 |

### 2.2 JSON config schema keys the engine parses (property_tree/JSON)
OBSERVED literals: `connectionStrategies` 0x100701 · `connectionStrategy` 0x101822 · `reconnectionStrategy` 0x10226f ·
**`firstServerIndex`** 0x100716 · **`round-robin`** 0x106234 · `same-server` 0xfd913 · **`serverHTTPFallback`** 0x10186f ·
`blockSizeStrategy` 0x105268 · `super-speed` 0x105b58 · `maxConnectionCount` 0x102284 · `maxBytesPerConnection` 0x105b42 ·
`tcpUploadBufferBytes` 0x105b2d · `recvBufferSizeKiB` 0x105b76 · `perConnectionBytes` 0xfea21 ·
`suite.stages` "expected an array" 0xfe3d3 · `suite.testStage.latency` 0xfd470 · `suite.testStage.latency.pingCount` 0x1011fe ·
`suite.testStage.serverSelection` 0x1046e2 · `suite.testStage.packetLoss` 0x105739 · `suite.global.engine` 0x1042e2 ·
`suite.global.dynamic` 0x1042f6 · `suite.global.loadedLatency` 0x104b54 · `suite.global.dns` 0x10061a ·
`suite.global.deviceDiscovery` 0x100bbd · `config.includeRawUPnP` 0xfea5e · `config.multicast` 0x1062d1 ·
`application/json` 0xfbb70. Also `sponsorAdjustment:` 0x10620e, `upload.latency.udp.graphSamples` 0x105bde,
`latency.udp.graphSamples` 0x106240, `max-sustainable-throughput` 0xfc08f.

→ The engine consumes a **complete suite plan (stages array + per-scope strategies + per-server endpoint rules) as
JSON** — i.e. the measurement topology is data-driven and therefore **server-/config-deliverable**.

### 2.3 Server selection & fallback
- `Ookla::Config::ServerSelection`, `Ookla::ServerSelectionResult` (0x101b53, 0x10670b)
- `Ookla::IServerSelectionListener` with events: `start`, `serverStart`, **`serverFallback`**, `serverCancel`,
  `serverComplete`, `fail`, `complete` (SwigDirector strings 0xfca52, 0xfca84, 0xfd72b, 0xfdb49…)
- Telemetry event names: `serverSelectionStart` 0x103dba, `serverSelectionHostStart` 0x10370e,
  **`serverSelectionHostFail`** 0xfcbb5, `serverSelectionFail` 0x105bfe, `serverSelectionCancel` 0xfe409, `serverFallback` 0xfe642
- Java/app config surface (classes6.dex, OBSERVED): **`setSharedSuiteServerSelectionEnabled`/`is…`** 0x769bde/0x74560c
  (feature flag), **`get/setServerSelectionPingAlgorithm`** 0x73dcba/0x769b17, `serverSelectionMethod` 0x7675de,
  `get/setSelectEndpointMode` 0x73da59/0x7699ef, `get/setSelectServerLatencySampleCount`, `setServerSideUploadEnabled`,
  `setRetryOnConnectionFailure`
- Telemetry schemas (classes3.dex, OBSERVED): `GameInfoMetric` & `TimeToInteractionMetric` SQL columns include
  **`serverSelectionAlgorithm`**, **`forcePingSelect`**, `isFullServerList`, **`isParallel`**, **`numberOfParallelThreads`**,
  `loadedLatencyTestFileTransferUrl` → parallel multi-thread game/TTI measurements against **full server lists** are
  recorded in official telemetry.

### 2.4 Per-server endpoint/connection control (the "pin/alternate/resolver" family)
Per-`Ookla::Config::Server` properties exposed via JNI (OBSERVED, 0x5ca69–0x5cd89):
- `Server_resolveEndpointMode_set/get`
- `Server_resolveEndpointMaxConnectCount_set/get` (constant `Ookla::Config::kDefaultResolveEndpointMaxConnectCount` 0x40be7)
- `Server_resolveEndpointConnectTimeout_set/get`
- `Server_resolveEndpointDisableAAAA_set/get` (+ runtime string "Disabling AAAA DNS records" 0x1003ce)
- `Ookla::Config::Dns` with `parse(property_tree)` + `attempts` (0x477aa, 0x478f7, 0x47945); resolver =
  `Ookla::Posix::NameResolver(SuiteClock, DnsQueryRecorder, Config::Dns)` (0x621a6) — **imports `getaddrinfo@LIBC`**
  (readelf UND confirmed; string at 0x9ba48). Strings: "Unable to resolve host" 0xfd0ea, "Failed to resolve host"
  0xfec79, "Empty address list" 0x1003b1, "No current address." 0x100727.
- Connection scaling: `Ookla::Config::kMaxConnections` 0x419ce; `ConnectionScaling_maxConnections_set/get` 0x54366/0x543c2;
  Java: `get/setDownloadConnectionScaling{Enabled,MaxConnections,EstimatedWindowSize}`, upload equivalents,
  `get/setDownloadMaxBytesPerConnection`, `get/setUploadMaxBytesPerConnection` (classes6.dex); engine-side
  `Engine_downloadMaxBytesPerConnection_*` / `Engine_uploadMaxBytesPerConnection_*` (classes5.dex 0x5a10e3/0x5a148d).
- Engine stats for connections: `Ookla::EngineStats::ConnectionStats`, `ConnectionSample`, `LoadedLatency::AggregatedMeasurement`
  (0x105f70, 0x105fc1, 0xfdc83).

### 2.5 Local-network server discovery (NOT present in CLI or web)
OBSERVED: `Ookla::Discovery::SSDPQuery` (0x8e865), `Ookla::Config::DeviceDiscovery` (0xfd359),
"Starting multicast discovery" 0x104be2, `MAN: "ssdp:discover"` 0x1057f3, `ST: ssdp:all` 0x10630a,
**`USER-AGENT: Speedtest Device Discovery`** 0x1062e2, **`Ookla SharedSuite/1.0 UPnP Query`** 0x105cf8,
config keys `config.includeRawUPnP` / `config.multicast`, UPnP device-type URNs (urn:schemas-upnp-org:device:MediaServer,
WANDevice, WirelessRouter, …), `runSSDPQuery` 0x105368, "Failed to convert UPNP response to json: %s" 0x10537c.
→ the engine can **discover servers/endpoints on the LAN via SSDP/UPnP multicast** — a capability neither the CLI
nor the web engine exposes. Whether the consumer app drives this path in production: NOT-TESTED (strings-only).

## 3. PROTOCOL VOCABULARY (NetGauge-family command set) — OBSERVED literals

From `libandroidsharedsuite.so` (n≥2 pass where noted):

| Command / string | Offset | Note |
|---|---|---|
| `HI` (client hello) | 0x105c3a | n2 |
| `Protocol error: Did not receive HELLO; input:%s result:%s key:%s` | 0xfc11b | server HELLO handshake |
| `Hello handshake failed with the server` | 0x103230 (and loaded-latency variant 0xffba2) | |
| `PING ` | 0xfd0b1 | |
| `DOWNLOAD ` | 0x1003c4 | |
| `UPLOAD ` | 0xfd0b7 | |
| `UPLOAD_STATS` + format `UPLOAD_STATS %1% %2% %3%` | 0xff533 / 0x105d44 | capability `Ookla::Capabilities::kUploadStats` 0x402d0 |
| `PLOSS` query/response messages | 0xfea43, 0xffa99, 0x10230e, 0x10435b, 0x104bb1 | "Failed to write/read PLOSS query/response" |
| `YOURIP` | 0x103208 | |
| `TRACEROUTE ` | 0x103874 | `Ookla::TraceRouteSocket`, `ENABLE_TRACEROUTE` JNI 0x391b9 |
| `SERVER_HOST_AUTH` | 0x1031ef | capability `Ookla::Capabilities::kServerHostAuth` 0x40341 |

NOT PRESENT in the Android engine literals (searched n≥2): **`CAPABILITIES`, `GETIP`, `INITPLOSS`, `PONG`, `QUIT`, `BYE`**
— the Android suite speaks a reduced NetGauge command set (no explicit CAPABILITIES command string; capability
constants exist as C++ symbols kUploadStats/kServerHostAuth). NOT-TESTED at runtime; strings-level conclusion.

## 4. AUTH / CREDENTIAL VOCABULARY

Native engine: only `SERVER_HOST_AUTH` literal + `Ookla::Capabilities::kServerHostAuth` (above). No clientAuth/jwt/
licenseKey literals in the .so (OBSERVED absence).

Java layer (dex strings, OBSERVED): **`clientAuth`** literals — `GlobalConfiguration(clientAuth=`, `OoklaSDKConfiguration(clientAuth=`,
`, clientAuth=` (classes5.dex 0x5a3511, 0x6561a3, 0x590c56; classes3.dex 0x86be1d) — same field name family as the
Speedtest CLI config `clientAuth`; `com.ookla.sdk.qoe.tti.models.ClientAuth`; **`SignedPermissionClaims(jwt=`** 0x67cb3c;
`authToken` 0x6914bf, `claims` 0x693c0a, `permissions` 0x6c4f69, `OoklaServer(id=` server model; `sdk/v1` config carries
client auth/permission claims (INFERRED from model names).

NOT PRESENT anywhere in APK: `extcredentials`, `licenseKey`, `speedtestcustom`, `message.priority` (as JSON key),
`ooklaserver.net`, `cli.speedtest.net`, `api/cli/config` — i.e. **no CLI/SpeedtestCustom vocabulary**; the Android
client's control plane is completely different from the CLI's (OBSERVED absence).

## 5. CONFIG / SERVER-LIST DELIVERY ENDPOINTS (dex strings, OBSERVED)

Full URLs (absolute) in classes5/6.dex:
- **`https://speedtest-sdk-api-router.speedtest.net/sdk/v1/config`** — SDK/global configuration
- **`https://speedtest-sdk-api-router.speedtest.net/sdk/v1/servers/cqoe/ookla`** — **server-candidate list delivery**
- `https://speedtest-sdk-api-router.speedtest.net/sdk/v1/time` — time sync
- `https://speedtest-sdk-api-router.speedtest.net/sdk/v1/reports` — result reporting
- **`/api/js/servers`** (classes5.dex 0x5969a5, relative; paired with `https://www.speedtest.net` base) — the **web
  engine's server-list API is also known to the Android app** (used by video/TTI server config per
  "TTI: No servers returned in server config" 0x68312d; usage split INFERRED, not runtime-tested)
- `https://www.speedtest.net/api/android.php` — legacy Android API
- `https://mobileapi.speedtest.net/androidextra` — "androidextra" remote config
- `https://mapi.speedtest.net/reports`, `/reports/`, `/feedback`, `/surveys/provider/android/result`
- `https://user-api.speedtest.net/v1/` — accounts
- `https://results.speedtest.net/reports`
- `https://consumer-downdetector-api.speedtest.net/v1`, `https://intelligence-maps-tiles.speedtest.net/` — features
- appvestor ad platform: `https://ookla.traffic.platform.appvestor.com/config`, `https://ookla.stats.platform.appvestor.com/stats`

**DoH (OBSERVED, Java layer, `com.ookla.networkstatus.business.DOHRequestFactoryImpl`):** hardcoded
`https://cloudflare-dns.com/dns-query?dns=…`, `https://dns.google/dns-query?dns=…`, `https://dns.quad9.net/dns-query?dns=…`
(classes5.dex 0x6b5ba9/0x6b5c37/0x6b5c89) — the base64 payload decodes to an **A-record query for `www.speedtest.net`**
(decoded and VERIFIED in-session). Purpose: network-status/DNS-hijack detection (INFERRED). The measurement engine
itself resolves via `getaddrinfo` (no DoH strings in .so; OBSERVED absence).

## 6. ENGINE CLASSIFICATION

- **Lineage:** Ookla SharedSuite **1.0** — a distinct, newer C++ engine family, sharing the OoklaSuite core concepts
  (netgauge-style TCP protocol + stages) but with a **suite-plan architecture**: multi-stage test plans
  (`suite.stages` array), per-stage connection strategies, per-server endpoint policies, server selection with
  fallback, loaded-latency, packet-loss, traceroute stages, and SSDP device discovery.
- **Multi-server capability: YES** — RoundRobinConnectionStrategy with **vector&lt;Server&gt; constructor**, `numServers`,
  `skip`, `firstServerIndex`, per-scope maps (connect/reconnect/lookup/speedtest), `serverFallback`,
  `serverHTTPFallback`, `isFullServerList` telemetry — **the full web-3.1.3-style `connectionStrategies/numServers/
  round-robin` vocabulary is compiled into the official Android engine, plus MORE (fallback, endpoint-mode, UPnP
  discovery, feature-flagged selection algorithm)**.
- Config delivery: **remote** — the app pulls config/servers from `speedtest-sdk-api-router.speedtest.net/sdk/v1/{config,servers/…}`,
  `mobileapi.speedtest.net/androidextra`, and can read the web-style `/api/js/servers` list; a Java-side feature flag
  (`SharedSuiteServerSelectionEnabled`) gates the engine's own selection path.

## 7. COMPARISON TABLE — Android 7.1.6 engine vs CLI 1.2.0/1.3.0 vs web engine 3.1.3

| Capability | Android SharedSuite 1.0 (7.1.6) | CLI 1.2.0/1.3.0 (mission context) | Web 3.1.3 (mission context) |
|---|---|---|---|
| Engine identity | "Ookla SharedSuite/1.0" (OBSERVED) | netgauge/CLI 1.x, single-server pin-first | web engine 3.1.3 |
| `connectionStrategies` JSON key | **YES** (0x100701) | NO (single-server resolver) | YES |
| `round-robin` strategy | **YES** (class + literal 0x106234) | NO | YES (download round-robin top-4) |
| `numServers` config | **YES** (JNI set/get 0x428bc/0x42925; Java 0x65a23e) | NO | YES (implied by round-robin) |
| Multi-server ctor (vector&lt;Server&gt;) | **YES** (0x61c82) | NO | YES (client-side list) |
| `firstServerIndex` | **YES** (0x100716) | NO (pin-first differs) | n/a |
| `same-server` reconnect strategy | **YES** (0xfd913, reconnect scope) | n/a | upload single-server ≈ same-server (INFERRED) |
| Server fallback (serverFallback / serverHTTPFallback) | **YES** (0xfe642 / 0x10186f) | NO | partial (candidate retry) |
| Server-list delivery endpoint | **YES** — sdk/v1/servers/cqoe/ookla + /api/js/servers (OBSERVED) | cli.speedtest.net api/cli/config (single) | api/js/servers |
| Per-server endpoint mode / maxConnectCount / connectTimeout / disableAAAA | **YES** (0x5ca69–0x5cd89) | pin-first resolver only | NO (not in vocab) |
| Connection scaling maxConnections/maxBytesPerConnection | **YES** (engine + Java setters) | YES (CLI settings) | YES (engine settings) |
| DNS resolution | getaddrinfo via Posix::NameResolver + Config::Dns(attempts); DoH in Java app for www.speedtest.net reachability | getaddrinfo pin-first | browser resolver |
| SSDP/UPnP LAN server discovery | **YES** (DeviceDiscovery/SSDPQuery) | NO | NO |
| Protocol commands | HI, HELLO(handshake), PING, DOWNLOAD, UPLOAD, UPLOAD_STATS, PLOSS, YOURIP, TRACEROUTE | + CAPABILITIES/GETIP/INITPLOSS/QUIT/BYE family (fuller NetGauge set) | web subset |
| clientAuth field | YES (Java SDK config: GlobalConfiguration/OoklaSDKConfiguration) | YES (CLI config) | n/a |
| licenseKey / speedtestcustom / ooklaserver.net | **ABSENT** | present (SpeedtestCustom/host-auth domain) | ABSENT |
| Feature flags driving selection | **YES** (SharedSuiteServerSelectionEnabled, serverSelectionPingAlgorithm, serverSelectionMethod, SelectEndpointMode) | NO | NO |

## 8. FINDINGS SUMMARY (labeled)

1. **OBSERVED** — Official Android client's native engine contains the complete multi-server vocabulary
   (`connectionStrategies`, per-scope map, `RoundRobinConnectionStrategy` with vector&lt;Server&gt; + `numServers`/`skip`,
   `firstServerIndex`, `same-server`, `reconnectionStrategy`) — i.e. **more than web 3.1.3, absent from CLI 1.x**.
2. **OBSERVED** — Engine test plans are JSON-parseable (`suite.stages`, `suite.global.*`, `suite.testStage.*`) and the
   app fetches config + server lists from `speedtest-sdk-api-router.speedtest.net/sdk/v1/{config,servers/cqoe/ookla}`
   and can use web-style `/api/js/servers` → **measurement topology is remotely deliverable** (new mechanism vs CLI).
3. **OBSERVED** — Server-selection behavior is flag-driven at app level (`SharedSuiteServerSelectionEnabled`,
   `serverSelectionMethod`, `serverSelectionPingAlgorithm`, `SelectEndpointMode`) → server-controllable client
   behavior surface beyond anything in CLI/web.
4. **OBSERVED** — Per-server endpoint controls (`resolveEndpointMode/MaxConnectCount/ConnectTimeout/DisableAAAA`) +
   getaddrinfo resolver with configurable `attempts` → richer endpoint steering than CLI's pin-first.
5. **OBSERVED** — SSDP/UPnP "Speedtest Device Discovery" (multicast) compiled in — LAN endpoint discovery capability
   unique to mobile engine.
6. **OBSERVED** — Reduced protocol literal set (no CAPABILITIES/GETIP/INITPLOSS/QUIT/BYE literals) — Android suite
   speaks a subset of NetGauge; capability negotiation still referenced via kUploadStats/kServerHostAuth symbols.
7. **INFERRED** — Android `clientAuth`/`SignedPermissionClaims(jwt=)` in SDK config models mirror CLI's clientAuth
   concept under a different (sdk/v1) control plane; no `cli.speedtest.net`/`ooklaserver.net` usage at all.
8. **NOT-TESTED** — Runtime behavior: whether production Android tests actually receive multi-server round-robin
   plans from the router, actual values of numServers/firstServerIndex in shipped configs, and UPnP path activation.
9. **BLOCKED** — Second independent mirror for byte-identical hash cross-check (all channels Cloudflare-gated; see
   EVIDENCE-INVENTORY §2). Single-source integrity rests on catalog-MD5 match + Ookla signing certificate (v1+v2+v3
   verified in-file).
10. **VERIFIED** — DoH endpoints in app decode to `www.speedtest.net` A-queries (base64 payload decoded).
