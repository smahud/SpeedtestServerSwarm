# OOKLASERVER BINARY COMPATIBILITY MATRIX

**Document ID:** SSC-ARCH-COMPAT-V21
**Date:** 2026-12-15 (V21 differential campaign update)
**Status:** OPERATIVE (V20 mandate; V21 differential evidence applied)
**Canonical inventory for the 100% behavioral replacement objective (OPERATOR_REQUIREMENT_ADDENDUM_2026-12-14).**

## 0. Scope, evidence classes and counting rules

- **Reference artifact:** OoklaServer `2.11 (2.11.5.2) build 2026-06-04.1737.7d0993d` (binary SHA-256 `f19e5ed240dc185bcaf6ca96e0fa40d5ee53e3a543f4c562082ac0d8d92f027a`, tarball `ce180aa3ed9b3c099713cf37ea2ded48c1f799f47c534ab732e21cea61598159`) — see `docs/research/rea/REFERENCE_ARTIFACT_MANIFEST.md`. The binary itself is NOT present in this repository and was NOT re-analyzed in the V20 agent session; every "official behavior" fact below is carried by the pinned upstream evidence (class in the Evidence column).
- **Official-client references:** Speedtest CLI `1.2.0.84 (ea6b6773cf)`; speedtest.net web client (speedtestJsEngine 3.1.3) — both unmodified, production-observed 2026-11-26/27.
- **Evidence classes:** `[V]` verified by direct byte-level differential against the reference daemon; `[P]` verified in prior captures and reproduced; `[WEB]` verified against production OoklaServer 2.11.5/2.11.7 during the 2026-11-26/27 web-client reverse-engineering; `[STATIC]` static/decompiled evidence from the reference binary; `[D]` documented deviation; `[EXT]` project extension; `INFERENCE`/`UNKNOWN` — not evidence.
- **Statuses:** `PASS_LAB` (implemented + tested against the verified contract in this repo's CI), `PASS_OFFICIAL_CLIENT` (real official-client run against the Go daemon), `IMPLEMENTED` (present in code, not yet contract-tested), `IMPLEMENTED_WITH_DEVIATION` (deviation documented; counts toward parity ONLY with operator approval), `NOT_IMPLEMENTED`, `INVESTIGATION`, `BLOCKED`, `NOT_RUN`.
- **Counting rules (Part 10):** verified coverage = PASS_LAB + PASS_OFFICIAL_CLIENT. Deviations count separately and NEVER silently as parity. NOT_TESTED/BLOCKED/INVESTIGATION never count as completed.

## 1. Native measurement protocol (NGP)

| ID | Feature | Official behavior | Evidence | Go implementation | Status | Test |
|---|---|---|---|---|---|---|
| NGP-01 | HI (bare) | `HELLO 2.11 (2.11.5) 2026-06-04.1737.7d0993d\n` | [V] | `netgauge.go:243` | PASS_DIFF (V21) | `TestHIHelloLine` |
| NGP-02 | HI \<uuid\> | registers session + HELLO; UUID-shape gate | [V] | `netgauge.go:245-252` | PASS_DIFF (V21) | `TestHIBadArgNoStrike` etc. |
| NGP-03 | HI ≥3 tokens (bad JWT) | close, no reply (`JWT parsing failed`) | [V] | `netgauge.go:256-263` | PASS_DIFF (V21) | netgauge tests |
| NGP-04 | GETIP strictness | exact raw line only; any variant mutes | [V] | `mux.go:332-334` | PASS_DIFF (V21) | `TestGetIpStrict*` |
| NGP-05 | CAPABILITIES | `CAPABILITIES SERVER_HOST_AUTH UPLOAD_STATS\n` | [V] | `netgauge.go:271` | PASS_DIFF (V21) | netgauge tests |
| NGP-06 | SERVERID | `SERVERID <lowercase-uuid>\n` | [V] | `netgauge.go:272` | PASS_DIFF (V21) | netgauge tests |
| NGP-07 | UPTIME | `UPTIME <seconds>\n` | [V] | `netgauge.go:273-275` | PASS_DIFF (V21) | netgauge tests |
| NGP-08 | PING | arg REQUIRED (bare → ERROR); server epoch-ms reply | [V] | `netgauge.go:276-280` | PASS_DIFF (V21) | netgauge tests |
| NGP-09 | INITPLOSS | WITH a HI-UUID session every variant answers OK (args unchecked); WITHOUT one every variant answers ERROR (F3/F3b) | [V]+[D-V21] | session gate in netgauge.go | PASS_DIFF (V21) | TestInitplossRequiresSession, TestInitplossWithSessionAllVariantsOK |
| NGP-10 | PLOSS | `PLOSS <count> <dupes> <maxseq>` | [V] | `netgauge.go:293-312` | PASS_DIFF (V21) | lossmeta tests |
| NGP-11 | UPLOAD_STATS (argless) | `ERROR` even with a session | [WEB] | `netgauge.go:382-401` | PASS_DIFF (V21) | `TestUploadStatsArglessError` |
| NGP-12 | UPLOAD_STATS \<dur\> \<int\> [\<idx\>] | TCP lane (V25 re-verification, pinned ref): ack `{"t":"u"}`; WITH attributed bytes: immediate first line `{"b":N,"e":idx*100,"i":idx}`, then one line per 100 ms (e+=100, i+=1), NO dur close, NO idle close, any other command closes cleanly; quiet session: ack only, NO close (racy official close suppressed); ~64 KiB first-read b-swallow + i=0 lag + dead-stream windows are non-replicated races (U-16). WS lane (V21): line per interval, transport CLOSED (WS 1000) after dur | [V] pinned ref | `startUploadStatsWS` + `startUploadStatsTCP` (`netgauge.go`) | REVERIFIED PASS_DIFF (V25, pinned ref; U-16 deviations registered) | `TestTCPUploadStatsQuietNoLinesNoClose`, `TestTCPUploadStatsStreamsLinesWhenBytesAttributed`, `TestTCPUploadStatsIdxAnchors`, `TestTCPUploadStatsCommandDuringStreamCloses` |
| NGP-13 | DOWNLOAD n | exactly n bytes incl. `DOWNLOAD ` prefix + trailing `\n`; n=0 → `\n` | [V] | `sendDownloadTo` | PASS_DIFF (V21) | netgauge tests |
| NGP-14 | DOWNLOAD unparsable/negative | official streams UNBOUNDED data (probe OOM-killed) | [V]+[D] | Go answers ERROR | IMPLEMENTED_WITH_DEVIATION (safety; inherited upstream decision) | netgauge tests |
| NGP-15 | UPLOAD n | reads n bytes incl. command line; `OK <n> <epoch-ms>`; n\<lineLen → ERROR | [V] | `netgauge.go:413-446` | PASS_DIFF (V21) | netgauge tests |
| NGP-16 | UPLOAD non-numeric/negative | silently ignored | [V] | `netgauge.go:414-419` | PASS_DIFF (V21) | netgauge tests |
| NGP-17 | QUIT (TCP) | close, no reply | [V] | `netgauge.go:460` | PASS_DIFF (V21) | netgauge tests |
| NGP-18 | three strikes | 3rd cumulative ERROR closes (TCP only; HI-bad-arg exempt) | [V] | `mux.go:351-356` | PASS_DIFF (V21) | `TestThreeStrikes` |
| NGP-19 | CRLF tolerance | exactly one trailing `\r` stripped pre-dispatch | [V] | `mux.go:335-337` | PASS_DIFF (V21) | netgauge tests |
| NGP-20 | encrypted-binary handshake | official per-connection AES engine (Ookla::AESEncryptor) | [STATIC] | NOT implemented — answered `ERROR`, clients fall back to plaintext | NOT_IMPLEMENTED — APPROVED DEVIATION (D-2; fallback verified CLI 3/3 exit-0 + production web client) | `tests/e2e/battery_test.go` |
| NGP-21 | WS raw upload frames | frame payload starting `UPLOAD ` = DATA by full frame length → `OK <len> <epoch>` | [WEB] | `ws.go` rawUploadFramePrefix (V20) | PASS_DIFF (V21) | `TestWSRawUploadFrame` |
| NGP-22 | WS DOWNLOAD 0 | `ERROR` (TCP stays `\n`) | [WEB] | `ws.go` DOWNLOAD intercept (V20) | PASS_DIFF (V21) | `TestWSDownloadZeroError` |
| NGP-23 | WS DOWNLOAD payload | streams as BINARY frames | [P] | `sendDownloadTo` + `writeWSFrameBinary` (V20) | PASS_DIFF (V21) | `TestWSDownloadFramedBinary` |
| NGP-24 | WS HELLO frame | no trailing newline (43 B) | [P] | `ws.go` HELLO strip (V20) | PASS_DIFF (V21) | `TestWSHelloFrameNoNewline` |
| NGP-25 | WS QUIT | `ERROR`, session stays open | [V] | `ws.go` | PASS_DIFF (V21) | ws tests |
| NGP-26 | WS one-command-per-frame | first line only; no-newline frames complete | [V] | `ws.go` | PASS_DIFF (V21) | ws tests |
| NGP-27 | WS no three-strikes | limit not enforced over WS | [V] | `ws.go` | PASS_DIFF (V21) | ws tests |
| NGP-28 | UDP LOSS 4-field | counted, NO response | [V] | `udploss.go` | PASS_DIFF (V21) | udp tests |
| NGP-29 | UDP LOSS 5-field | `RECV <seq> <clientTimer> [<count> <seq> <dupes>]\n` | [V] | `udploss.go` | PASS_DIFF (V21) | udp tests |
| NGP-30 | UDP anti-spoof | source IP must match session owner | [V] | `udploss.go` spoof guard | PASS_DIFF (V21) | udp tests |
| NGP-31 | UDP session registration | official requires announcement; fallback needs auto-register | [D] (D-3) | auto-register bound to sender IP | IMPLEMENTED_WITH_DEVIATION (required for plaintext fallback; invisible to well-behaved clients) | lossmeta tests |
| NGP-32 | WS frame > frameSizeLimitBytes | no reply, no close frame, TCP RST | [V] | `ws.go` + configurable limit (V20) | PASS_DIFF (V21) | `TestWSFrameLimitConfigured`, `TestWSOversizedFrameRST` |
| NGP-33 | command-line cap 1 MiB | line cap then drop | [EXT] | `netgauge.go` | IMPLEMENTED (EXT) | fuzz tests |

## 2. HTTP surface (HEP)

| ID | Feature | Official behavior | Evidence | Go implementation | Status | Test |
|---|---|---|---|---|---|---|
| HEP-01 | `GET /` | 200, exact 109-B body | [V] | `httpapi.go` | PASS_DIFF (V21) | parity tests |
| HEP-02 | `/` keep-alive | honors keep-alive | [V] | V20 fix (was hard-coded Close) | PASS_DIFF (V21) | `TestRootKeepAlive` |
| HEP-03 | `GET /hi` + `/hello` | `hello <version>\n` (exact alias) | [V] | `httpapi.go` (+/hello V20) | PASS_DIFF (V21) | `TestHelloAlias` |
| HEP-04 | `GET /getip` | `<peer-ip>\n` text/plain | [WEB] | V20 | PASS_DIFF (V21) | `TestGetIpEndpoint` |
| HEP-05 | `GET /ping` | `pong\n` (5 B, lowercase) | [WEB] | V20 | PASS_DIFF (V21) | `TestPingEndpoint` |
| HEP-06 | `GET /capabilities` | `capabilities SERVER_HOST_AUTH UPLOAD_STATS\n` | [WEB] | V20 | PASS_DIFF (V21) | `TestCapabilitiesEndpoint` |
| HEP-07 | `GET /latency.txt`, `/speedtest/latency.txt` | `test=test\n` | [V] | present | PASS_DIFF (V21) | parity tests |
| HEP-08 | `*/crossdomain.xml` | one entry per effective domain, to-ports = TCP list | [V] | present | PASS_DIFF (V21) | parity tests |
| HEP-09 | `random{N}x{N}.jpg` | 14 verified sizes, image/jpeg, real JPEG content (ff d8), generated INTERNALLY (no assets dir) | [V]+[D-V21] | present (+legacy byte-exact assets) | PASS_DIFF sizes/type (V21); CONTENT-CLASS DEVIATION: deterministic pool bytes | parity + hosttester tests |
| HEP-10 | `POST */upload.php|/upload` | `size=<bytes>\n` | [V] | present (keep-alive fix V20) | PASS_DIFF (V21) | `TestUploadFullBodyKeepAlive` |
| HEP-11 | upload OPTIONS/GET/HEAD | OPTIONS 200 CL 0; GET/HEAD 404 | [V] | present | PASS_DIFF (V21) | parity tests |
| HEP-12 | `GET /download?size=N` | exactly N bytes, application/octet-stream, exact CL | [WEB] | V20 | PASS_DIFF (V21) | `TestDownloadEndpoint` |
| HEP-13 | /download unparsable size | official streams 10 GiB default (CL 10737418240); unparsable/negative DOWNLOAD streams unbounded (re-confirmed) | [WEB]+[D]+[D-V21] | Go answers CL 0 / ERROR | IMPLEMENTED_WITH_DEVIATION (safety; official behavior re-confirmed) | `TestDownloadEndpoint` |
| HEP-14 | `GET /upload-stats` | 400, empty body | [WEB] | V20 | PASS_DIFF (V21) | `TestUploadStats400` |
| HEP-15 | `/ws` upgrade | 101 only on /ws; other paths 404 | [V] | present | PASS_DIFF (V21) | parity tests |
| HEP-16 | unknown path 404 | exact header shape, no body/CL, close | [V] | present | PASS_DIFF (V21) | parity tests |
| HEP-17 | method matrix | PUT/DELETE/PATCH (and POST outside upload) → 404 | [V] | present | PASS_DIFF (V21) | parity tests |
| HEP-18 | Host validation | pinned 2.11.5.2 (V25 re-verification, custom pair verified loaded): serves EVERY Host — missing/mismatched/IP/SNI all 200 (2.11.7 production: mismatch→307 Keep-Alive, missing→minimal 500 — version-qualified, NOT the pinned reference) | [V] pinned ref | present | REVERIFIED PASS_DIFF (V25, pinned ref) | `TestMissingHostCertServes`, `TestHostMismatchCertServes`, `TestHostWildcardBareDomainServes` |
| HEP-19 | User-Agent required | missing → minimal 500; empty value = present | [V] | present | PASS_DIFF (V21) | parity tests |
| HEP-20 | UA blocklist (11 patterns) | 500 WITH Date; OWS-trimmed; full-string regex | [V] | present | PASS_DIFF (V21) | parity tests |
| HEP-21 | Authorization Bearer | non-JWT-shaped → minimal 500; other schemes uninspected | [V] | present | PASS_DIFF (V21) | parity tests |
| HEP-22 | CORS Origin reflection | ACAO reflected when host matches effective domains + `Vary: Origin`; `null` never; ports ignored; case-insensitive | [V]/[WEB] | V20 (was MISSING — official web client REQUIRES it) | PASS_DIFF (V21) | `TestCorsReflection` |
| HEP-23 | CSP connect-src | effective domain list | [V] | V20 fix (was always `*`) | PASS_LAB | `TestCSPReflectsEffectiveDomains` |
| HEP-24 | effectiveDomains wildcard collapse | `*` collapses the whole list | [V] | V20 fix | PASS_LAB | `TestCSPReflectsEffectiveDomains` |
| HEP-25 | security header set + order | exact set and order on 2xx/4xx | [V] | present | PASS_DIFF (V21) | parity tests |
| HEP-26 | keep-alive semantics | HTTP/1.1 default; `Connection: close` honored | [V] | present | PASS_DIFF (V21) | parity tests |
| HEP-27 | path normalization | `//`, `.`, `..` resolved; trailing slash kept | [V] | present | PASS_DIFF (V21) | parity tests |
| HEP-28 | OPTIONS/HEAD | OPTIONS CL 0; HEAD real CL no body | [V] | present | PASS_DIFF (V21) | parity tests |
| HEP-29 | Range | ignored, full 200 | [V] | present | PASS_DIFF (V21) | parity tests |
| HEP-30 | chunked upload body | official: NEVER answers; the connection is held silently (still held at the probe 6 s give-up) | [D-V21] | hold: drain + read-hold (bounded 1 h), no reply | PASS_DIFF (V21) | TestChunkedUploadHold |
| HEP-31 | maxHeadersSize | PER-HEADER-VALUE bound of 8192 bytes (two 5 KB headers pass; an 8193-byte value gets the minimal 47-B 400 Bad Request shape); the documented key is INERT in the binary (F4d: 65536 configured, still rejects at 8192) | [D-V21 F4b/F4c/F4e/F4d] | enforced exactly (per-header-value 8192, official 400 shape) | PASS_DIFF (V21) — U-02 CLOSED | TestMaxHeadersPerHeaderValue |
| HEP-32 | 307 keep-alive (first pipelined) | official 307 is Connection: Keep-Alive and the connection CONTINUES serving (pipelined next request answered) | [D-V21] | Keep-Alive + connection continues | PASS_DIFF (V21) — D-10 CLOSED | TestHostMismatch307KeepsServing |
| HEP-33 | urlencoded upload accounting | official counts RAW body bytes (key1=value1&key2=value22 -> size=24; the legacy formula in this row was a misread — F5 series, 7 bodies) | [D-V21] | Go counts raw bytes | PASS_DIFF (V21) — the registered deviation is DISSOLVED (Go was already correct) | httpapi upload tests |
| HEP-34 | slow-upload early answer | upstream [D] EXT behavior | [D] | present | IMPLEMENTED (EXT) | hosttester tests |

## 3. TLS (TLS)

| ID | Feature | Official behavior | Evidence | Go implementation | Status | Test |
|---|---|---|---|---|---|---|
| TLS-01 | pair load + NetGauge-in-TLS + HTTPS on all ports | chain load | [V] | `buildTLS` | PASS_LAB | sslprops tests |
| TLS-02 | invalid/mismatched pair → self-signed fallback (keeps serving) | fallback parity | [V] (empirical ssl-props evidence) | `buildTLS` | PASS_LAB | sslprops tests |
| TLS-03 | incomplete pair → fallback | [V] | `buildTLS` | PASS_LAB | sslprops tests |
| TLS-04 | useLetsEncrypt=false + no pair → TLS disabled | [V] | `buildTLS` | PASS_LAB | sslprops tests |
| TLS-05 | TLS 1.2 floor; 1.0/1.1 rejected | [V] | minVersion + `minimumTLSProtocol` | PASS_DIFF (V21) | `TestMinTLSVersion` |
| TLS-06 | ALPN http/1.1 only | [V] | NextProtos | PASS_DIFF (V21) | `TestTLSh2ALPN` |
| TLS-07 | SAN harvest drives Host allowlist | [V] | buildTLS → httpapi | PASS_DIFF (V21) | parity tests |
| TLS-08 | SAN covers advertised https hostname | operational requirement (Constitution §7.1) | — | V20: installer fail-closed `-checkhost` + runtime loud warning | PASS_LAB | installer T6 |
| TLS-09 | expiry checks | installer <24h refused; runtime loud diagnostics | [V] | V20 | PASS_LAB | installer T5 |
| TLS-10 | certificate reload | official reloads; Go restarts (`systemctl restart`) | [STATIC] | restart semantics | IMPLEMENTED_WITH_DEVIATION (documented in config reference §9) | — |
| TLS-11 | automatic provisioning (LE/host-mgmt) | official provisions via Ookla host management post-registration | [STATIC] | no internal issuer; operator ACME documented | BLOCKED (vendor-controlled contract; no public API) | — |

## 4. Transport (TRN)

| ID | Feature | Official behavior | Evidence | Go | Status | Test |
|---|---|---|---|---|---|---|
| TRN-01 | TCP listeners per tcpPorts | [V] | `mux.go` | PASS_LAB | e2e |
| TRN-02 | UDP listeners per udpPorts (independent) | [V] | V20 (was bound to TCP list) | PASS_LAB | `TestUDPPortsIndependentBinding` |
| TRN-03 | httpPorts | official daemon itself serves HTTP on every TCP port (httpPorts inert) | [V] | same | PASS_LAB (parity) | parity tests |
| TRN-04 | IPv4/IPv6 dual-stack + family gating | [V] (F-29) | V20 `useIPv4`/`useIPv6` | PASS_LAB | config tests |
| TRN-05 | addresses | official behavior is a verified DEFECT (F-28) | [V] | Go accepts only the default wildcard; anything else CONFIG_INVALID | IMPLEMENTED_WITH_DEVIATION (operator fail-closed choice V20) | config tests |
| TRN-06 | first-byte protocol detection (TLS/HTTP/NetGauge) | [V] | `muxConn` | PASS_LAB | mux tests |
| TRN-07 | plaintext + TLS same port | [V] | mux | PASS_LAB | tls tests |
| TRN-08 | per-IP admission + caps | [V] | ipstats | PASS_LAB | ipstats tests |
| TRN-09 | maxConnectionSeconds deadline | [V] 3600 | mux/ws deadlines | PASS_LAB | mux tests |

## 5. Configuration (CFG) — OoklaServer.properties

| ID | Key | Official default | Go status | Note |
|---|---|---|---|---|
| CFG-01 | tcpPorts | 5060,8080 | IMPLEMENTED + tested | 8080 mandatory (project policy) |
| CFG-02 | udpPorts | 5060,8080 | IMPLEMENTED + tested (V20) | independent bind; was dead config |
| CFG-03 | httpPorts | 8080 | IMPLEMENTED (parity: inert in official too) | project documents it as extension key |
| CFG-04 | useIPv4/useIPv6 | true/true | IMPLEMENTED + tested (V20) | family gating |
| CFG-05 | addresses | 0.0.0.0, :: | IMPLEMENTED_WITH_DEVIATION | non-default rejected fail-closed (F-28 defect) |
| CFG-06 | allowedDomains | * (absent) | IMPLEMENTED + tested | CSP/crossdomain/CORS |
| CFG-07 | excludeDefaultDomains | false | IMPLEMENTED + tested | |
| CFG-08 | userAgentFilterEnabled | false (commented) | IMPLEMENTED + tested | |
| CFG-09 | workerThreadPool.capacity/stackSizeBytes | 30000/102400 | N/A by design | Go scheduler; documented |
| CFG-10 | ipTracking.gcIntervalMinutes | 5 | IMPLEMENTED + tested (V20) | GC now actually scheduled |
| CFG-11 | ipTracking.maxIdleAgeMinutes | 35 | IMPLEMENTED | |
| CFG-12 | ipTracking.slidingWindowBucketLengthMinutes | 5 | IMPLEMENTED | |
| CFG-13 | ipTracking.metricTopIpCount | 5 | UPSTREAM REFERENCE ONLY | metrics uploader decommissioned |
| CFG-14 | ipTracking.maxConnPerIp | 500 | IMPLEMENTED + tested | |
| CFG-15 | ipTracking.maxConnPerBucketPerIp | 20000 | IMPLEMENTED | |
| CFG-16 | maxConnectionSeconds | 3600 | IMPLEMENTED | |
| CFG-17 | http.maxHeadersSize | 65536 | INVESTIGATION | parsed, not enforced (HEP-31) |
| CFG-18 | websocket.frameSizeLimitBytes | 5242880 | IMPLEMENTED + tested (V20) | was hard-coded |
| CFG-19 | clientAuthToken.denyInvalid/additionalValidationFields | true/– | IMPLEMENTED_WITH_DEVIATION | hard-wired shape-only gate (verified profile never requests tokens) |
| CFG-20 | ssl.useLetsEncrypt | true (commented) | UPSTREAM REFERENCE ONLY | no internal issuer (TLS-11) |
| CFG-21 | openSSL.server.certificateFile/privateKeyFile | – | IMPLEMENTED + tested | + V20 installer gates |
| CFG-22 | openSSL.server.verificationMode | none | IMPLEMENTED (never requests client certs) | |
| CFG-23 | openSSL.server.minimumTLSProtocol | 1.2 | IMPLEMENTED + tested | 1.0/1.1 refused |
| CFG-24 | logging.loggers.* | Console/EventLog | UPSTREAM REFERENCE ONLY | stderr → journald |
| CFG-25 | host.id / adminPassword | unset | UPSTREAM REFERENCE ONLY / N/A | |
| CFG-26 | resultEndpointUrl/hostApiUrl/apiUrl/sendStatsInterval | Ookla endpoints | UPSTREAM REFERENCE ONLY | client-side / vendor services |
| CFG-27 | performTraceroutes | true | UPSTREAM REFERENCE ONLY | traceroute decommissioned (fabricated data) |
| CFG-28 | enableAutoUpdate/binaryAutoUpdate | true | UPSTREAM REFERENCE ONLY | project: signed manifest updater |
| CFG-29 | netgaugeVersionString | – | IMPLEMENTED (EXT) | byte-identical banner default |
| CFG-30 | slowUploadResponseMs | – | IMPLEMENTED (EXT) | early answer |
| CFG-31 | duplicate active keys | official POCO: silent last-win | OPERATOR-APPROVED DEVIATION (V20): CONFIG_INVALID with both line numbers | fail-closed on ambiguity |
| CFG-32 | legacyAssetsDir (edgeHandoffUrl lane REMOVED by V25/F01: `SPEEDTESTSERVER_EDGE_URL`/`OoklaServer.edgeHandoffUrl` = CONFIG_INVALID — correction HTTP302-11, 2026-12-23) | – | IMPLEMENTED (EXT) | byte-exact legacy assets |

## 6. Process & lifecycle (LIF)

| ID | Feature | Official behavior | Go status | Note |
|---|---|---|---|---|
| LIF-01 | signal handling / graceful stop | SIGTERM/SIGINT | IMPLEMENTED | ctx cancel, listener close |
| LIF-02 | supervision (Manager/Ward multi-process) | parent/ward restart | IMPLEMENTED_WITH_DEVIATION | single process + systemd `Restart=always` + `RestartPreventExitStatus=78`; operational equivalent |
| LIF-03 | instance locking | InstanceLocker | IMPLEMENTED_WITH_DEVIATION | systemd single-unit discipline (no in-daemon lock) |
| LIF-04 | PID files | `--pidfile`/`--parent-pidfile` | IMPLEMENTED_WITH_DEVIATION | systemd owns PIDs |
| LIF-05 | connection expiry | maxConnectionSeconds | IMPLEMENTED | read deadline per command |
| LIF-06 | crash/restart durability | shared-memory state | IMPLEMENTED (project) | atomic 0600 durable state files |
| LIF-07 | worker/thread pool | workerThreadPool | N/A by design | Go scheduler |
| LIF-08 | resource limits (openFileLimit) | rlimit | NOT_IMPLEMENTED | systemd `LimitNOFILE` instead (documented) |
| LIF-09 | self-update | binary update from install.speedtest.net | IMPLEMENTED (project mechanism) | signed manifest updater, anti-rollback |
| LIF-10 | evidence accounting | – | IMPLEMENTED (EXT) | JSONL sink, actual-byte attribution |

## 7. Security (SEC)

| ID | Feature | Status | Note |
|---|---|---|---|
| SEC-01 | client auth token gate | IMPLEMENTED_WITH_DEVIATION (V21: STRUCTURAL JWT gate — base64url+JSON header/payload; garbage.token.value gets the minimal 500, HEP-21 differential; cryptographic validation = vendor infra) | structural JWT gate (verified profile: no tokens) |
| SEC-02 | per-IP rate limits | PASS_LAB | maxConnPerIp + bucket caps, silent refuse |
| SEC-03 | TLS private-key permissions | PASS_LAB (V20) | installer gate + `root:$SYS_USER 0640` strategy; never world-readable |
| SEC-04 | service privilege split | PASS_LAB | least-privilege daemon + root-owned signed executor |
| SEC-05 | systemd hardening | PASS_LAB | NoNewPrivileges/ProtectSystem=strict/ReadWritePaths |
| SEC-06 | credentials in repo | PASS | never committed (audited) |

## 8. External service interactions (EXT)

| ID | Interaction | Official behavior | Go status | Note |
|---|---|---|---|---|
| EXT-01 | host registration / Host API | `host-api.speedtest.net` | BLOCKED | Ookla vendor contract; no public API; never invented |
| EXT-02 | metrics upload | `/api/servers/metrics` | BLOCKED (same) | local JSONL instead |
| EXT-03 | error reporting | `/api/servers/errors` | BLOCKED (same) | |
| EXT-04 | traceroute reporting | performed+reported | NOT IMPLEMENTED (decommissioned) | official feature produced fabricated data upstream; documented |
| EXT-05 | binary auto-update | install.speedtest.net | IMPLEMENTED (project signed updater) | different, documented mechanism |
| EXT-06 | cert provisioning | via host management | BLOCKED (TLS-11) | operator ACME documented |
| EXT-07 | outbound connections | official makes them | IMPLEMENTED (deviation: zero outbound from the measurement daemon) | swarm control plane is the only project-internal outbound |

## 9. Coverage computation (from the inventory above)

See `report/2026-12-14-v20-compatibility-audit.md` for the computed percentages and the counting script. Rows that are `UPSTREAM REFERENCE ONLY`, `N/A by design`, or project `EXTENSION` are excluded from the applicable denominator (they document intentional scope), and are listed in full so nothing is hidden.

**The applicable-rows verdict (2026-12-15, after the V21 differential campaign):** the differential campaign EXECUTED (U-12 closed) against the pinned reference (2.11.5.2, f19e5ed2, verified on the VPS-2 lab) and the live 2.11.7. The differentially re-verified rows now carry **PASS_DIFF (V21)** — see `report/2026-12-15-v21-differential.md` for the probe inventory (96-battery + 59 refinement probes, MATCH 85/96 with every remaining diff accounted for as comparator artifact or REGISTERED deviation). Registered deviations now: NGP-14 (unbounded-stream safety), NGP-31/U-04 (auto-register fallback), HEP-09-content-class (pool bytes vs JPEG), HEP-13 (10-GiB/unbounded safety), CFG-05, CFG-17-key-inertness (documented upstream defect), CFG-19 (structural JWT, no vendor crypto), TLS-1.3-cipher-order (Go runtime limitation), WS-DOWNLOAD >16 MiB frame split, LIF-02/03/04/08, plus the vendor-blocked rows (TLS-11/EXT-*). HEP-30 and HEP-32 are NO LONGER deviations (fixed to official parity); HEP-33 is dissolved (Go was already correct — the legacy formula was wrong). A 100% replacement claim still requires real official-client runs against the V21 build (U-13/U-14 — fleet still on v1.6.0-beta.1) and operator ratification of the remaining registered deviations.
