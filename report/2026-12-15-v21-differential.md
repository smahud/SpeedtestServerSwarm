# V21 Differential Campaign — Execution Report

**Date:** 2026-12-15 · **Mandate:** V20 follow-through — the P0 differential campaign (reference daemon vs Go daemon under equivalent stimuli) that U-12 blocked, executed against the operator-provided authorized lab.

## 1. Environment and authorization (the U-12 precondition, met)

- **Reference artifact (PINNED):** OoklaServer `2.11 (2.11.5.2) build 2026-06-04.1737.7d0993d`, binary SHA-256 `f19e5ed240dc185bcaf6ca96e0fa40d5ee53e3a543f4c562082ac0d8d92f027a` — verified ON DISK at the operator's VPS-2 (`/root/speedtest/OoklaServer.previous`, sha256 re-verified during the campaign) and run as an isolated lab instance on `127.0.0.1:15060` (Manager+Ward, lab properties, auto-update disabled, IPv4-only).
- **Secondary reference (LIVE):** the official `2.11 (2.11.7) build 2026-10-26.2035.bc130b4` production daemon on VPS-2 port 5060 (operator-started 2026-12-14; probed read-only, never restarted).
- **Go daemon under test:** built from the working tree at the V21 remediation state (ports 5060/8080 on the campaign sandbox, official-default properties).
- **Harness:** four stdlib-only Python probe batteries (96-probe wire battery + 31 follow-up + 20 refine + 8 final probes), byte-exact evidence recording, identical scripts run on both sides. Scripts and raw JSON evidence are preserved under the campaign workspace (not committed: they contain host-local data only; every conclusion below cites the probe rows).
- **REA conformance:** every conclusion is classed DIFFERENTIAL (stimulus+response observed on both daemons); no decompilation, no strings-only claims, no guesses. The campaign is the U-12 differential exactly as specified.

## 2. The differential findings (pre-remediation) and their dispositions

| # | Finding (official vs pre-V21 Go) | Evidence | Disposition |
|---|---|---|---|
| D-1 | INITPLOSS requires a HI-UUID session on the connection: without one the official answers `ERROR` for every variant (bare/1/2/3-arg/garbage); with one, every variant answers `OK` (args not shape-checked) | F3 + F3b (2.11.5.2 + 2.11.7) | **FIXED** — session gate implemented; the old latest-by-IP fallback arm removed |
| D-2 | Host-header validation is CERT-GATED: cert-less official serves EVERY Host (127.0.0.1, evil.com, missing Host all 200); cert-bearing official 307s mismatches (incl. IP hosts) and answers missing-Host with the minimal 500 | battery HEP-01..29 (lab) + F9c/2.11.7 (valid host) | **FIXED** — `HasCustomCert` gate; cert-less serves all; the old `certHosts = allowedDomains` fallback removed |
| D-3 | The official 307 is `Connection: Keep-Alive` and the connection CONTINUES serving (a pipelined next request is answered) | HEP-32 pipelined + 2.11.7 redirect capture | **FIXED** — D-10 closed: 307 Keep-Alive + loop continues |
| D-4 | WS reply framing: CAPABILITIES / SERVERID / UPTIME carry NO trailing newline (like HELLO); PONG/YOURIP/ERROR/OK keep theirs | F1d (2.11.5.2 + 2.11.7) | **FIXED** — per-reply framing table |
| D-5 | WS frame line rules: single-token frame + trailing `\n` → stripped; multi-token frame keeps the `\n` GLUED to the last argument — the official's strict parsers (HI uuid gate, UPLOAD_STATS ints) then answer ERROR; its tolerant parsers (DOWNLOAD size, PING value) accept | F1c + F1d matrix | **FIXED** — glue semantics + strict-parser rejection implemented |
| D-6 | An empty command line (`"\n"` frame) answers ERROR over WS (not silence) | F1d | **FIXED** |
| D-7 | WS DOWNLOAD payload streams as ONE binary frame (10 KB / 300 KB / 1 MB observed single-frame) | F1e (2.11.5.2 + 2.11.7) | **FIXED** — single-frame assembly (16 MiB bound, documented) |
| D-8 | UPLOAD_STATS semantics: ack immediately; FIRST data line at the FIRST TICK only if bytes were attributed (e=0, clock starts AT the first line; `b` = ABSOLUTE session bytes — production capture first line `{"b":8192,"e":0}` carries pre-stream bytes); one line per tick; close (WS 1000) at dur from the first line; NO bytes at first tick → silent close. Over TCP the official NEVER emits data lines (close on upload quiescence / one idle interval) | F1/F2/F2b/F2c/F2d + production transcripts 2026-11-26 | **FIXED** — both lanes rewritten (TCP no-lines + quiescence close; WS official stream rules; absolute `b`) |
| D-9 | maxHeadersSize (U-02): the official DOES enforce — a PER-HEADER-VALUE bound of **8192** bytes (two 5 KB headers pass; one 8193-byte value rejected) answering the minimal `400 Bad Request\r\nConnection: Close\r\n\r\n` (47 B); **the documented `OoklaServer.http.maxHeadersSize` key is INERT in the binary** (65536 configured — still rejects at 8192) | F4b/F4c/F4e/F4d | **FIXED** — per-header-value 8192 enforcement + exact 400 shape; key inertness documented (upstream defect class, F-28-like) |
| D-10 | HSTS + CSP `upgrade-insecure-requests` are CERT-GATED: cert-less serves NEITHER (and the CSP has a double space after `object-src 'none';`); cert-bearing serves HSTS with a DYNAMIC max-age = seconds to certificate expiry (observed 4356446 ≈ 50.4 days) + the CSP suffix | lab battery + 2.11.7 valid-host header capture | **FIXED** — cert-gated headers + dynamic max-age + byte-exact CSP |
| D-11 | Authorization bearer gate: the official PARSES the token — `Bearer garbage.token.value` (three-dot shape, non-JSON segments) answers the minimal 500 | HEP-21 differential | **FIXED** — structural JWT gate (base64url + JSON-object header/payload; cryptographic validation stays vendor infra, CFG-19) |
| D-12 | A 404 answering a HEAD request keeps the connection alive (`Connection: Keep-Alive`) | HEP-11c differential | **FIXED** — method-aware 404s |
| D-13 | The status line ECHOES the request's HTTP version (`HTTP/1.0 200 OK` for an HTTP/1.0 request) | HEP-26b differential | **FIXED** — per-request version echo |
| D-14 | Chunked upload (HEP-30): the official NEVER answers — the connection is held silently (still holding at the probe's 6 s give-up) | HEP-30 differential | **FIXED** — hold implemented (drain + read-hold, bounded 1 h) |
| D-15 | ALPN (TLS-06): the official does NOT negotiate ALPN at all — no ALPN extension, an h2-only client still completes the handshake; the pre-V21 Go aborted h2-only handshakes (`no_application_protocol`) and advertised `http/1.1` | F7 + TLS-06 battery | **FIXED** — NextProtos removed from both TLS lanes |
| D-16 | Fallback certificate byte-shape: official = **X509v1, serial 1, sha1WithRSA, C=US/O=OoklaServer/CN=localhost, RSA-2048, 2-year validity, no SAN**; pre-V21 Go = v3, SHA-256, CN=<first allowedDomain>, 30-day | F6/F6b openssl -text of both | **FIXED** — hand-assembled v1/SHA-1 DER generator (Go's x509 cannot emit v1) |
| D-17 | HEP-33 formula: the official counts RAW urlencoded body bytes (`key1=value1&key2=value22` → `size=24` = raw length; the registered Σ(k+v+3)=27 formula was WRONG — upstream legacy evidence misread) | F5 series (7 bodies, 2.11.5.2) | **MATRIX CORRECTED** — Go already counted raw bytes; the registered deviation is dissolved, not implemented |
| D-18 | UDP unannounced-UUID (U-04): official stays silent (no auto-register); Go auto-registers + replies RECV | UDP-02 (2.11.5.2 + 2.11.7) | **REGISTERED DEVIATION CONFIRMED** (NGP-31/D-3, unchanged — required for the plaintext-fallback lane) |
| D-19 | UDP announced-session loss accounting: byte-identical (`PLOSS 7 1 6`, `RECV 6 <ct> [7 6 1]` on both daemons) | UDP-01 | **PASS_DIFF** — no action |
| D-20 | WS oversized frame > frameSizeLimitBytes: both reset mid-send (RST) | NGP-32 | **PASS_DIFF** — no action |
| D-21 | `OoklaServer.addresses`-class parity retained; official serves legacy images internally (real JPEG, ff d8 magic, deterministic sizes 245388/1986284 B — no assets dir on disk); Go serves the deterministic printable pool for the same sizes | F9b/F9c | **REGISTERED DEVIATION** (content class: pool bytes vs JPEG) — sizes/content-type verified equal |

## 3. Post-remediation verdict (the closed loop)

The remediated Go daemon was re-probed with the identical battery:

**MATCH 85 / DIFFERS 11 (of 96 probes)** — and every one of the 11 is accounted for:

- **Comparator artifacts** (byte-identical observable behavior; the diff is in volatile bytes the normalizer keeps): NGP-13a + HEP-12 (random payload/pool bytes), HEP-08 (to-ports digit count changes Content-Length), HEP-31×2 (elapsed-ms timing; the 47-byte 400 responses are byte-identical), HEP-15 (Sec-WebSocket-Accept per-nonce), NGP-05ws (PONG epoch-ms), NGP-12 (EOF-observation timing on the idle close).
- **Registered deviations, intentionally retained**: NGP-14a/b (official streams UNBOUNDED data on unparsable/negative DOWNLOAD — the operator-approved Go safety deviation) and UDP-02/U-04 (NGP-31 auto-register for the plaintext-fallback lane).

**Zero unexplained behavioral differences remain on the probed surface.** The follow-up (31), refine (20) and final (8) probe sets all match (INITPLOSS gating, urlencoded raw accounting, ALPN absence, header threshold 8192/8193, cert-gated headers).

## 4. Statuses upgraded by the campaign

- The differentially verified rows move **PASS_LAB → PASS_DIFF** (the matrix §9 denominator uses these): the NGP handshake/latency/download/upload/strikes/CRLF battery, UDP-28/29/30 announced-session flow, the WS surface (framing, raw upload frames, DOWNLOAD-0, single-frame payload, oversized RST), the HEP surface (root, /hi, /hello, /getip, /ping, /capabilities, latency, crossdomain shape, upload.php accounting, OPTIONS/HEAD/404 forms, CORS, CSP, keep-alive semantics, HTTP/1.0 echo, maxHeaders enforcement), TLS-05 floor + TLS-06 no-ALPN + TLS-07 fallback-cert byte-shape, and HEP-30 chunked hold.
- **U-02 RESOLVED** (per-header-value 8192, key inert). **U-04 RESOLVED** (silence; deviation retained). **U-06 RESOLVED** (307 Keep-Alive, connection continues). **U-12 EXECUTED** (this campaign). U-03 (expired-cert-on-load) remains open — requires an expired-pair lab run; the runtime loud-warning parity and the installer's fail-closed gate remain the operative protections.

## 5. Known Go-runtime limitation (registered)

- **TLS 1.3 cipher preference order** is not configurable in Go's crypto/tls (the `CipherSuites` field does not order 1.3 suites): Go offers `TLS_AES_128_GCM` first; the official picks `TLS_AES_256_GCM`. Both negotiate with every mainstream client; registered as a fingerprint-class deviation (matrix TLS-10 note).
- **WS DOWNLOAD single-frame assembly** is bounded at 16 MiB (above it the payload frame-splits); the official's >1 MiB framing was not observable with bounded memory.

## 6. Honest scope statement

This campaign covers the wire-observable surface of a single lab configuration (default ports, cert-less fallback, one HTTP lane) plus the cert-bearing observations from the production 2.11.7 (valid-host serving, 307/Keep-Alive, HSTS/CSP). NOT covered: official-client acceptance runs for the V21 build (U-13/U-14 — the fleet still runs v1.6.0-beta.1), Host Tester (U-15), zero-relay fabric (U-16), and the encrypted-binary engine (NGP-20, unchanged posture). The campaign ran read-only against the production reference; the only VPS-2 mutations were the isolated lab daemon in `/root/lab-diff/` (still running on 15060 for future verification; auto-update disabled) and its properties file (restored to the original after the configured-limit test).
