# V52 Static Mining — Code Fragments from TODAY's bundle (2027-12-27)

Source: `index-CdAqUtCa.js` (https://r.cdnst.net/assets/index-CdAqUtCa.js, 4.389.702 B,
sha256 3d1f6c24452be1841184e91f506c73d2430fc2138d4df1f9954631b69725939d)
Beautified: `index-CdAqUtCa.beauty.js` (238.032 lines) — line numbers below refer to it.
Engine: speedtestJsEngine SDK **3.1.3**, commit **b6ba2b05ea0c405913ffdb8982221159e4ea3b59**
(VERIFIED identical to 2026-11-26 baseline index-CUbMX1WR.js).

## 0. SDK version block (line ~minified: `We={app:{sdk:{commit:"b6ba2b05ea0c405913ffdb8982221159e4ea3b59",version:"3.1.3"}}`)

## 1. Engine defaults TODAY (lines 84856–84993) — VERIFIED unchanged vs 01_sdk_default_settings.json
```js
sampling: { numInitialConnections:1, maxConnections:1, maxConnectionsPerServer:1,
  connectionScalingBandwidthThreshold:75e4, connectionSoftTimeoutMillis:3e3,
  connectionHardTimeoutMillis:2e4, connectionHardTimeoutMillisFirstPing:1e4,
  maintenanceIntervalMillis:500, connectionProtocol:"ws",
  connectionStrategies: { default: "single-server" } }        // ← L84885
serverSelection: { isLoadedLatency:!1, numSamples:5, maxFailedConnections:1, maxAttempts:1 }
latency: { isLoadedLatency:!1, numSamples:10, maxFailedConnections:3, maxServers:10 }
loadedLatency: { enabled:!1, hasReservedConnection:!1, isLoadedLatency:!0, numSamples:1e3,
  maxFailedConnections:3, maxServers:10, aggregateIntervalMillis:500, maxXhrConnections:6 }
throughput: { connectionProtocol:"xhr", durationSeconds:15, progressIntervalMillis:50,
  maxTimeoutConnectionsPercent:100, messageTimeoutMillis:1e4, numInitialConnections:4,
  maxConnections:32, maxConnectionsPerServer:32, messageLengthMillis:1e3,
  startMessageSizeBytes:1e5, minMessageSizeBytes:5e4, maxMessageSizeBytes:1e6, messageSizeMultiplier:1 }
download: { bufferLengthMillis:3e3, reportConnectionStats:!0,
  connectionStrategies: { default: { type:"round-robin", numServers:4 } } }   // ← L84929
upload: { bufferLengthMillis:1e3 }                    // ← L84936 — NO connectionStrategies
connectionProtocols: { xhr:{ responseType:"arraybuffer",
    throughput:{maxConnections:6,maxConnectionsPerServer:6},
    upload:{ maxMessageSizeBytes:1e7, withRemoteStats:{startMessageSizeBytes:25e6,min:25e6,max:25e6,messageLengthMillis:5e3}},
    download:{ maxConnections:24, startMessageSizeBytes:25e6, min:25e6, max:25e7, messageLengthMillis:5e3 }},
  ws:{ upload:{ maxMessageSizeBytes:13e4 } } }
browsers: { firefox:{download:{connectionProtocol:"xhr"}}, edge:{upload:{numInitialConnections:1, connectionProtocol:"ws"}} }
sdkBaseUrl: "http://customer-subdomain.speedtestcustom.com",   // ← L84979 licensed custom-install surface
sdkBaseUrlMandatorySuffix: ".speedtestcustom.com"
// window.ENV === "test" (L84856, L85010) → host ws://localhost:8080, throughput ws 2 s
```

## 2. Strategy registry + stage base (lines 89383–89468)
```js
const Ge = { random: Ie.default, "round-robin": Ae.default, "single-server": Te.default }; // L89383
// Stage.start (base, L89410-89419):
start(ze) { ...
  super.start(), this.servers = ze,
  this.servers[0].selectionMethod !== "auto" && (this.connectionStrategies = { default: "single-server" }),  // ← L89417 MANUAL ⇒ single-server
  this.serverVersion = this.servers[0].version, this.serverCapabilities = this.servers[0].capabilities, ...
  this.connectionProtocol === "xhr" && this.serverVersion && version< "2.5" && this.setConnectionProtocol("ws") }
// getConnectionStrategy (L89452): missing key falls back to "default"; string type → new Ge[type](this.servers, {connectionProtocol,...})
```

## 3. RoundRobin strategy (module L105270, exact)
```js
class ee extends K.default {
  constructor(re, ne = {}) {
    super(re, ne), this.numServers = ne.numServers || 1, this.skip = ne.skip || 0;
    const ie = this.servers.slice(this.skip, this.numServers + this.skip);   // ← first N servers of stage's list
    if (ie.length < 1) throw new Error(`Not enough servers (${this.servers.length}) for skip (${this.skip})`);
    this.servers = ie, this.serversIterator = new V.default(ie)              // circular iterator
  }
  getConnections(re, ne, ie) { /* iterates serversIterator.next() one connection per server in turn,
     skips servers with no remaining allowance, returns Map<connectionKey, count> */ }
}
// connectionKey (L105245): {protocol, serverId: ne.id, host: ne.hostname, port: ne.port, handlerType, httpsFunctional}
//   — per-server protocol fallback: xhr→ws if server.version < "2.5" (L105247)
// "single-server" class (L115394): same base, numServers FORCED to 1 ⇒ iterator over [servers[0]]
// "random" class (L115316): servers.slice(0,numServers), pick servers[J(len)]
```

## 4. Config merge order (L96104 + L84890/L105611)
```js
applyConfigSectionsTo(ne, ie, oe, le) {
  const ae = {};
  forEach(this.configSections, ue => merge(ae, ie[ue])),      // ["sampling","throughput","download"|"upload"]
  merge(ae, ie[this.stageName], ...oe), le && le(ae), merge(ne, ae) }
// Download stage sections: ["sampling","throughput","download"] → download.connectionStrategies (round-robin,4) WINS over sampling's single-server
// Upload stage sections:   ["sampling","throughput","upload"]   → upload section has NO connectionStrategies
//   ⇒ upload inherits sampling.connectionStrategies = {default:"single-server"}   ← DECISIVE: upload is single-server BY CONFIG STRUCTURE
```

## 5. Upload stage (module L116148–116227) — DECISIVE UPLOAD EVIDENCE
```js
class ue extends re.default {                                    // re = ThroughputStage
  constructor(de = {}) { super({...de, {stageName:"upload", handlerType:"upload"}}, ["upload"]), this.usePipeline = !1 }
  start(...de) {
    if (this.stopped) return;
    super.start(...de), this.server = this.servers[0];          // ← L116157 PIN to servers[0] (latency winner)
    const he = this.server.version;
    this.hasServerCapability(this.server.hostname, "UPLOAD_STATS") &&
      (this.connectionProtocol !== "ws" || he && version(he.version,"2.7.0") > 1) &&
      (this.calculators.remote = ..., this.calculator = this.calculators.remote,
       this.useRemoteStats = !0, merge(this, this.withRemoteStats)) }
  getMinReadyConnections() {                                    // ← L116202 UPLOAD_STATS WSS target = SAME single server
    ... merge(new Map([[new ConnectionSpec({
        protocol: "ws", serverId: this.server.id, host: this.server.hostname,
        port: this.server.port, handlerType: "upload-stats",
        httpsFunctional: this.server.httpsFunctional }), 1]])) }
  calculateDesiredConnections(...) { /* also merges upload-stats spec on this.server */ }
}
```

## 6. nextStage: which stages get the server list (L100299–100307)
```js
const He = []; Ze instanceof me.default && He.push(this.servers);   // ALL sampling-subclass stages (latency, download, upload)
(0, K.default)(() => this._startStage(We, ...He))                    // → stage.start(this.servers)
// Upload+download receive the FULL sorted list; strategy then slices: download→4 servers, upload→servers[0]
```

## 7. remapServerObject (L103476) — full field consumption
```js
$.remapServerObject = function(ne) {
  return ne.hostname && ne.port || ([ne.hostname, ne.port] = re(ne)),  // re = parseServerHost: host "h:p" → [h, p||8080]
    te({ id: ie => parseInt(ie, 10) },                                // id → int
      ee({ https_functional: "httpsFunctional" }, ne))                 // https_functional → httpsFunctional; ALL other fields passed through
}
```
- `url2`/`url3`/`ipv6`/`host2`: **ZERO occurrences** in the whole bundle (`rg -c 'url2|url3'` → NONE).
- The API `url` field (legacy upload.php URL) is carried on the object but NEVER used for connections (host/port from `host` field drive everything).

## 8. corsToken (L95459–95471, L100230–100239, L104997, L115223)
```js
getTestConfig(oe) {
  return axios.get(this.getUrl("/api/js/config-sdk"), { params: remapKeys(snake_case, oe) }).then(le => ({
    corsToken: le.headers?.["x-cors-token"],            // ← read from speedtest.net API response ONLY
    serverList: le.data.servers.map(remapServerObject),
    geoIpLocation: le.data.location,
    clientAuthToken: le.data.clientAuth.token,            // read, but NOT consumed by engine (see §9)
    guid: le.data.guid,                                  // read, but NOT consumed by engine
    ispName: le.data.ispName }))
}
// _findServers (L100230): const {corsToken, serverList, geoIpLocation, ispName} = await getTestConfig(...);
//   We && (this.corsToken = We)     ← clientAuth.token & data.guid DESTRUCTURED AWAY = IGNORED
// WS connect (L104997): this.corsToken && (de.ct = this.corsToken); url = `${ws|wss}://${host}:${port}/ws?ct=...`
// XHR send (L115223): this.corsToken && (ae.ct = this.corsToken)
// XHR connection class (L115203–115299): listeners = readystatechange,progress,abort,error,timeout,load —
//   NO getResponseHeader anywhere ⇒ a MEASUREMENT SERVER response can NOT set corsToken (or anything header-based)
```

## 9. SERVER_HOST_AUTH
- `rg -c 'SERVER_HOST_AUTH|HOST_AUTH|hostAuth'` on today's bundle → **0 matches**.
- Capability strings are stored per host (`setServerCapabilities(host, list.split(" "))` L89667 / `ue.trim().split(" ")` L92795) into an object; the ONLY capability ever queried is `"UPLOAD_STATS"` (L116159). SERVER_HOST_AUTH is inert for the web engine.

## 10. WS message parsing (L89667) — ALL server-driven stage behavior
```js
(ie = ne.match(/^HELLO ([^ ]+)(?: \(([^ ]+)\))? (.+)$/)) ? ... stage.setServerVersion(host, ver, build)
: (ie = ne.match(/^YOURIP (.*)/)) ? stage.setClientAddress(ie[1])
: (ie = ne.match(/^CAPABILITIES (.*)$/)) ? stage.setServerCapabilities(host, ie[1].split(" "))
: ne.match(/^PONG/) ? (gotPingResponse = !0, stage.getServerVersion(host) || stage.setServerVersion(host,"2.3","unknown"), connection.setReady())
: this.handleMessage(ne)   // PING <ms> samples; DOWNLOAD/UPLOAD handled by throughput handlers
```
- `setServerVersion` (L89496): finds server in stage list BY HOSTNAME, sets {version, build} → only effects: per-server xhr→ws fallback if <2.5 (L89419, L105247); UPLOAD_STATS remote if >2.7.0 on ws (L116159).
- XHR equivalents (L92787–92796): /hello text parsed with /^HELLO ...$/i (lowercase "hello" ok) → version only; /getip → clientAddress; /capabilities → capabilities.
- **No message or response carries host/url/port/endpoint data. No Location/redirect handling exists in the engine connection layer** (all "redirect"/"Location" hits are AWS-Cognito/axios-app code, unrelated).
- UPLOAD_STATS JSON stream (L115813–115827): `t` must === "u"; only `i`, `e`, `b` consumed (delta bytes + elapsed); no endpoint fields.

## 11. GUID handling
```js
startTest(Ve, We) { this.guid = We, this.guid || (this.guid = uuid4()),   // L100285
  this.result.guid = this.guid, this.result.serverSelectionGuid = this.serverSelectionGuid }
sortServers() { this.serverSelectionGuid = (0, ae.v4)() }                  // L100147 per sort attempt
_stageSetup(): latencyStage/downloadStage/uploadStage/saveStage = new ...({ guid: this.guid, corsToken, serverSelectionGuid })  // L100351 — SAME guid all stages
_pingServer: selection stage gets {guid: this.guid, serverSelectionGuid} — starts [singleServer]  // L100243
WS: connection.send(`HI ${this.stage.guid}`)            // L89634/L115467/L115552
XHR sampling: each message: params.nocache = uuid4(); params.guid = stage.guid; first message GET /hello  // L92760-92766, L92818
⇒ ONE session GUID shared across latency + ALL 4 download servers + upload server + save payload.
```

## 12. Engine flow specifics
- `_getServers` (L100191): params {engine:"js", limit: latency.maxServers=10, isVpn?, https_functional? (page https), server_ids?, search?} — camelCase→snake_case via remapKeys.
- `sortServers` (L100143): candidates = first `latency.maxServers`; `Promise.all(map(_pingServer))` parallel; sort by latency asc (error servers appended last); `sortedServers`, `minLatencyServer = serverList[0]`.
- Selection ping stage (L100243): settings `{...serverSelection (numSamples:5, maxFailedConnections:1, maxAttempts:1)}`, WS protocol, HI→GETIP→CAPABILITIES→PING×5; result: server.latency (3dp), server.pings, server.version, server.externalIp, server.jitter.
- App wrapper `startTest(list, preferredId, "auto")` (L116732): if preferredId && auto → **that server MOVED TO FRONT** of list (`Y=[J, ...rest]`, L116754-756); every server stamped `selectionMethod`.
- Download byte attribution: every progress sample carries `serverId: connection.serverId` (L115622, L115742); stage result: `servers: calculator.getServerStats(this.servers)`, `connections: pool.getConnectionStats(...)` (L105780-105792).
- Upload XHR payload: Blob application/octet-stream, bytes random 20–119 (L115711); POST /upload; response TEXT (incl. `size=N\n`) NOT parsed — byte counting via upload progress events + requested size (L115733-115737).
- Upload-stats XHR variant exists: GET /upload-stats?testDurationMillis&updatePeriodMillis&index, responseType text, newline-delimited JSON stream parsed identically (L115775-115827) — used when WS is unavailable; WS variant sends `UPLOAD_STATS <dur> <int> <idx>` after `HI <guid>` (L115547-115557).

## 13. window.ENV / init surfaces (2h)
```js
// SDK: const ee = typeof window < "u" ? window.ENV : "" (L84856); "test" → ws://localhost:8080 overrides (L85010)
// EngineApi.configure($): _config.override($) + engine selection: window.location.search.match(/engine=([^=&]+)\b/) → "js"|"mock" (L114461-114467)
// addConfigOverrides / setConnectionConfigs → _config.override (lodash-merge, unfiltered) (L114450-114457)
// Allowed-keys doc list (L114759): ["apiKey","automaticStageProgression","saveResults","sdkBaseUrl","shortTests","stagesList",
//   sampling.*, latency.{...}, throughput.*, download.*, upload.*, "serverSelection.maxAttempts"]
//   — NOTE: connectionStrategies NOT in the documented list (override() still accepts it technically)
// API URL: getUrl(path) — if settings.apiKey → absolute URL on settings.sdkBaseUrl + ?api_key=... (L95500-95504)
//   apiKeyValidation(): GET /api/js/validate-api-key (L95480)
// App wrapper: engineConfig = config$1.engine (L116679); config$1 = window.__CLIENT_CONFIG__ (L27139)
// www.speedtest.net __CLIENT_CONFIG__.engine (today): {engine:"js", requestWebLocation:true,
//   automaticStageProgression:false, shortTests:false, preferredServer:0, latency.maxServers:10,
//   loadedLatency.enabled:true, jsEngine.saveType:"speedtestnet-react",
//   connections:{selectionMethod:"auto", mode:"multi"}, stagesList:[latency,download,upload,save]}
```

## 14. NEW vs 2026-11-26 baseline: "single" host mode
```js
const HOST_SUBDOMAIN_SINGLE = "single";                          // L116645
function getHostSubdomain() { return window.OOKLA?.globals?.hostSubdomain ||
  ((window.location?.hostname?.split(".")[0]) === "single" ? "single" : "") }  // L116647
// configureEngine (L116684): mode = cfg.mode==="single"|"multi" ? cfg.mode : (subdomain==="single" ? "single" : "multi")
// SyncHostConnectionMode (L235048): subdomain==="single" → setConnectionMode({mode:"single", selectionMethod:"auto"})
// onStageStarted (L116823): mode==="single" && (stage==="download"||"upload") → EngineApi.setSingleConnectionTest(stage)
// setSingleConnectionTest (L114442): numInitialConnections=1, maxConnections=1, connectionStrategies={default:"single-server"}
// ⇒ single.speedtest.net (LIVE, HTTP 200, same bundle) runs download AND upload on ONE server.
```
