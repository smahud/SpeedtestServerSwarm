# V52 — Reference Server Reverse Engineering (Agent 3): lab dinamis OoklaServer 2.11.5.2 + pemetaan control surface

> Mandat V52, Task ID 3 — retry setelah backend timeout. Semua artefak di
> `/home/z/my-project/work/v52/artifacts/agent3-server/`. Label klaim:
> **OBSERVED** (dilihat langsung di lab ini), **VERIFIED** (diuji ulang dan cocok
> dengan katalog sebelumnya), **INFERRED** (kesimpulan mekanisme),
> **HYPOTHESIS**, **UNKNOWN**, **NOT-TESTED**, **BLOCKED**.

## 1. Ringkasan Eksekutif

- Lab resmi **RUN** (bukan BLOCKED): binary resmi OoklaServer 2.11.5.2 dijalankan
  lokal, seluruh permukaan respons (TCP NetGauge plain+TLS, HTTP/HTTPS,
  WebSocket/WSS, UDP) diprobe dua kali independen (run-1 sesi sebelumnya +
  run-2 fresh), total **551 record respons / ±150.482 byte respons** discan.
- **RE-6 RE-VERIFIED/KONFIRMASI**: tidak ada satu pun respons server yang
  membawa address/host/endpoint/URL selain vocabulary tetap. Satu-satunya
  "address" yang pernah muncul: (a) echo IP klien (`YOURIP`, body `/getip` =
  `127.0.0.1`), (b) refleksi `Origin` klien pada CORS, (c) domain allowlist
  operator sendiri di CSP `connect-src` + `crossdomain.xml`, (d) UUID instance
  pada `SERVERID` (opaque, bukan address). **Tidak pernah ada header `Location`,
  302, 307, atau template redirect sisi-server.** [OBSERVED + VERIFIED strings]
- Temuan baru penting: **`OoklaServer.host.id` TERLIHAT OLEH KLIEN** — nilainya
  menjadi instance ID yang dikembalikan command `SERVERID` (mengoreksi klaim
  run-1 X15 "host.id not client-visible"). [OBSERVED, eksperimen terkontrol]
- Katalog prior (`protocol-parity.md`) 95% ter-VERIFIED; ada 4 koreksi/delta
  (HSTS, minimal-500 di-atribusi-ulang ke User-Agent, `INITPLOSS` session-gate,
  `DOWNLOAD <unparsable>` stream tak terbatas) + beberapa ADDITIONAL.

## 2. Binary & Lab

| Item | Nilai |
|---|---|
| Binary | `/home/z/my-project/work/SpeedtestServer/OoklaServer-linux-x86_64` → disalin ke `artifacts/agent3-server/lab/OoklaServer` |
| sha256 | `f19e5ed240dc185bcaf6ca96e0fa40d5ee53e3a543f4c562082ac0d8d92f027a` (cocok prefix `f19e5ed2…`) [VERIFIED] |
| Version banner | `OoklaServer version 2.11 (2.11.5.2) build number 2026-06-04.1737.7d0993d` [OBSERVED console] |
| Properties minimal | `lab/OoklaServer.properties`: `tcpPorts=udpPorts=httpPorts=8080`, `useIPv4=true`, `useIPv6=false`, `addresses=0.0.0.0`, `allowedDomains=*`, `userAgentFilterEnabled=false`, auto-update off, ConsoleChannel `information` |
| Start | `cd lab && nohup ./OoklaServer > server_console_run2.log 2>&1 &` |
| Status | RUN — manager (PID, argv `./OoklaServer`) mem-spawn ward child `--ward --server-id=<instance-uuid>`; ward listen `0.0.0.0:8080`; plaintext + TLS (self-signed) di port yang sama via protocol sniffing [OBSERVED] |

Catatan operasional lab [semua OBSERVED]:
- Config di-resolve **relatif terhadap direktori binary** (bukan cwd).
- **InstanceLocker**: instance kedua dari path binary yang sama hanya mencetak
  banner lalu exit diam-diam (singleton); salinan binary di direktori lain
  jalan bersamaan di port lain (diuji :8082).
- Ward mati otomatis setelah manager di-kill (string binary: "The manager is
  down. Will attemp…") [OBSERVED + VERIFIED strings].
- `strace` tidak tersedia di sandbox (lab/strace_out.txt) — TIDAK memengaruhi
  hasil (semua bukti dari socket probing + strings).
- Setiap ±5 menit muncul `Failed to generate LE certificate: 401 Unauthorized`
  (outbound Let's Encrypt, non-fatal; self-signed cert tetap dipakai) [OBSERVED].

## 3. Katalog Respons Lengkap (fresh run-2 + run-1; plain==TLS byte-identical)

### 3.1 TCP NetGauge engine (satu baris = ASCII + `\n`)

| Request | Response persis | Len | Address? | Label |
|---|---|---|---|---|
| `HI\n` / `HI <guid>\n` | `HELLO 2.11 (2.11.5) 2026-06-04.1737.7d0993d\n` | 44B | tidak | VERIFIED |
| `HI not-a-uuid\n` | `ERROR\n` (bukan strike) | 6B | tidak | VERIFIED |
| `HI <guid> extra junk\n` | close senyap | 0B | tidak | VERIFIED |
| `GETIP\n` | `YOURIP 127.0.0.1\n` (IP klien = echo) | 17B | echo IP klien | VERIFIED |
| `GETIP extra\n` | mute (0B) | 0B | — | VERIFIED |
| `CAPABILITIES\n` (± extra arg) | `CAPABILITIES SERVER_HOST_AUTH UPLOAD_STATS\n` | 43B | tidak | VERIFIED |
| `PING 1\n` (± extra arg) | `PONG <epoch-ms>\n` | 19B | tidak | VERIFIED |
| `PING\n` | `ERROR\n` | 6B | tidak | VERIFIED |
| `SERVERID\n` (± extra arg) | `SERVERID <instance-uuid>\n` — UUID = instance ID; **di-override `OoklaServer.host.id`** | 46B | UUID opaque, bukan address | VERIFIED + OBSERVED S4 |
| `UPTIME\n` | `UPTIME <detik>\n` | 11B | tidak | VERIFIED |
| `INITPLOSS\n` (tanpa session) | `ERROR\n` | 6B | tidak | VERIFIED (NGP-09; X17) |
| `HI <guid>\nINITPLOSS [args]\n` | `HELLO…\nOK\n` (args tidak divalidasi) | 47B | tidak | OBSERVED |
| `PLOSS\n` (conn fresh) | `PLOSS 0 0 0\n` | 12B | tidak | VERIFIED |
| `PLOSS\n` (session HI tanpa INITPLOSS) | `PLOSS 0\n` — **micro-shape 2-field** | 8B | tidak | OBSERVED (ADDITIONAL, X02; reproduksi fresh: 8B) |
| `UPLOAD_STATS\n` / `UPLOAD_STATS 1 10 0\n` (engine) | `ERROR\n` | 6B | tidak | VERIFIED |
| `DOWNLOAD 100\n` | tepat 100B (prefix `DOWNLOAD ` terpotong masuk hitungan, pool bytes, `\n` akhir) | 100B | tidak | VERIFIED |
| `DOWNLOAD 0\n` | `\n` | 1B | tidak | VERIFIED |
| `DOWNLOAD -1` / `abc` / `99999999999999999999` | **stream tak terbatas** (probe cap 4,2–8,4 MB, server terus kirim) | ∞ | tidak | OBSERVED (X18; koreksi parity-line-30) |
| `DOWNLOAD\n` (bare) | `ERROR\n` | 6B | tidak | OBSERVED |
| `DOWNLOAD 1000 extra\n` | tepat 1000B | 1000B | tidak | OBSERVED |
| `UPLOAD 100000\n` + 99.987B data | `OK 100000 <epoch-ms>\n` (hitung inklusif baris perintah) | 24B | tidak | VERIFIED |
| `UPLOAD 4\n` (n < lineLen) | `ERROR\n` | 6B | tidak | VERIFIED |
| `UPLOAD 64\n` + 32B (data kurang) | menunggu (0B sampai n terpenuhi) | 0B | tidak | OBSERVED |
| `QUIT\n` | close (0B) | 0B | tidak | VERIFIED |
| `BYE\n` | `ERROR\n` | 6B | tidak | VERIFIED |
| `FOOBAR\n`, empty line | `ERROR\n` | 6B | tidak | VERIFIED |
| garbage binary (0..63) | `ERROR\nERROR\n` (1 strike per parse) | 12B | tidak | VERIFIED |
| `A\nB\nC\n` | `ERROR\nERROR\nERROR\n` + close (3 strike kumulatif) | 18B | tidak | VERIFIED |
| `hi\n` (lowercase) | `ERROR\n` | 6B | tidak | VERIFIED |
| `HI\r\n` | `HELLO…\n` (satu `\r` di-strip) | 44B | tidak | VERIFIED |
| `HI\nHI\n` | 2× `HELLO…\n` | 88B | tidak | OBSERVED |

### 3.2 UDP loss lane

| Request | Response | Label |
|---|---|---|
| `LOSS <timer> <seq> <guid>\n` (4-field, atau tanpa session TCP `HI`+`INITPLOSS` sebelumnya) | no-reply | OBSERVED (X01) |
| `LOSS 111 7 <guid> 222\n` (5-field, setelah session) | `RECV 7 222 [1 7 0]\n` ; `LOSS 111 8 <guid> 223` → `RECV 8 223 [2 8 0]` | OBSERVED — VERIFIED vs NGP-28..31 |
| garbage / `HI` over UDP | no-reply | OBSERVED |

### 3.3 Multiplexer & coalesced-write edges

- Port sama melayani plaintext engine, TLS (byte 0x16), dan HTTP (prefix method)
  [VERIFIED]. Nuansa: `PING 3\nGETIP\n` satu write → PONG+YOURIP OK;
  `GETIP\nX` + `\n` → `HTTP/1.1 400 Bad Request` + close; `GET\nX\n` → engine
  `ERROR\nERROR`; `UPLOAD 20\n`+data satu write → OK. Aturan internal classifier
  UNKNOWN; tidak relevan untuk client resmi (satu perintah per write)
  [OBSERVED, X03/M01–M16].

### 3.4 HTTP (headers identik: `Date`, `Connection: Close`, `Cache-Control: no-store`,
`X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, CSP
`default-src 'none'; … connect-src <allowedDomains>`; **TANPA HSTS** [OBSERVED S5])

| Request | Status/Body | Len | Address? | Label |
|---|---|---|---|---|
| `GET /` | 200 `text/html`, body 109B `<html>…OoklaServer…It worked!…` | 434B | tidak | VERIFIED |
| `GET /hello?guid=<uuid>&nocache=v52lab` | 200, body 44B `hello 2.11 (2.11.5) 2026-06-04.1737.7d0993d\n` | 384B | tidak | VERIFIED |
| `GET /hello?guid=probe` (guid invalid/kosong) | 400, body kosong | 84B | tidak | OBSERVED (X10) |
| `GET /hello` (tanpa param guid) | 200 | 384B | tidak | OBSERVED |
| `GET /getip` | 200 `text/plain`, body `127.0.0.1\n` (IP klien) | 350B | echo IP klien | VERIFIED |
| `GET /capabilities` | 200, body 43B `capabilities SERVER_HOST_AUTH UPLOAD_STATS\n` | 383B | tidak | VERIFIED |
| `GET /ping?nocache=v52lab` | 200, body `pong\n` | 344B | tidak | VERIFIED |
| `GET /download?size=1000` | 200 `application/octet-stream`, 1000B acak | 1341B | tidak | VERIFIED |
| `POST /upload` (body 2048B) | 200, body `size=2048\n` | 350B | tidak | VERIFIED |
| `POST /upload?size=2048` (body 1024B) | 200, body `size=1024\n` | 350B | tidak | OBSERVED |
| `GET /upload-stats?dur=1&interval=10&index=0` | `400 Bad Request` (headers saja, body kosong) | 288B | tidak | VERIFIED |
| `GET /speedtest/latency.txt` & `/latency.txt` | 200, body `test=test\n` | 350B | tidak | VERIFIED |
| `POST /speedtest/upload.php` (512B) | 200, body `size=512\n` | 348B | tidak | VERIFIED |
| `GET /speedtest/random350x350.jpg` | 200 `image/jpeg`, `Content-Length: 245388`, JPEG acak | 245717B | tidak | VERIFIED (regex binary `/random([0-9]+x[0-9]+)\.jpg$`) |
| `GET /speedtest/crossdomain.xml` & `/crossdomain.xml` | 200 `text/xml`; `<allow-access-from domain="<allowedDomains>" to-ports="8080"/>` | 439B | domain allowlist operator | VERIFIED |
| `HEAD /` | headers saja (tanpa body) | 325B | tidak | VERIFIED |
| `GET /path-unknown` | `404 Not Found`, tanpa body | 286B | tidak | VERIFIED |
| `GET /hi` | 200, body 44B `hello …\n` | 384B | tidak | VERIFIED |
| `GET /` tanpa `Host:` (dengan UA) | 200 normal | 434B | tidak | OBSERVED |
| `GET /hello` `User-Agent: curl/7.68.0` (filter OFF) | 200 normal | 384B | tidak | OBSERVED |
| Request tanpa `User-Agent:` (path apa pun) | `HTTP/1.1 500 Internal Server Error\r\nConnection: Close\r\n\r\n` **57B minimal, tanpa Date** | 57B | tidak | OBSERVED (X11 — re-atribusi klaim lama "missing Host→500") |
| `OPTIONS /upload` + `Origin:` | 200 + `Access-Control-Allow-Origin: <Origin klien>` + `Vary: Origin` (refleksi CORS) | 411B | refleksi Origin klien | OBSERVED (X16) |

### 3.5 WebSocket (butuh header `User-Agent` di handshake; tanpa UA → close 0B [OBSERVED X04])

| Case | Response | Label |
|---|---|---|
| Upgrade `GET /ws`, `/ws/download`, `/ws/upload`, `/ws/latency` (dengan UA) | `HTTP/1.1 101 Switching Protocols` + `Sec-WebSocket-Accept` | VERIFIED (X05) |
| Upgrade path lain (`/anything/else`) | `404 Not Found` | OBSERVED |
| Frame text `HI` | frame 45B (`0x81 0x2B`), payload 43B `HELLO 2.11 (2.11.5) …` **tanpa newline** | VERIFIED |
| Frame `HI\n` (newline dalam frame) | frame `ERROR\n` | OBSERVED |
| Frame `GETIP` | `YOURIP 127.0.0.1\n` | OBSERVED |
| Frame `CAPABILITIES` | tanpa trailing newline | OBSERVED |
| Frame `PING 1` | `PONG <ms>\n` | OBSERVED |
| Frame `DOWNLOAD 100` | frame BINARY (`0x82`) 100B | OBSERVED |
| Frame `DOWNLOAD 0` | frame `ERROR\n` | VERIFIED |
| Frame upload (`UPLOAD `+data dalam payload) | `OK <len-payload-frame> <ms>\n` (menghitung seluruh payload frame) | OBSERVED (X07) |
| Frame `UPLOAD_STATS 1 10 0` (raw) | frame `ERROR` — **JSON stream katalog tidak ter-reproduksi di lab** (butuh bentuk session web-SDK) | OBSERVED / NOT-TESTED (X08) |
| Frame `QUIT` | `ERROR` (session tetap hidup) | VERIFIED |
| Frame unknown / opcode binary | identik dengan text frame | OBSERVED |
| Frame 4 MiB → diproses (ERROR reply); 6 MiB → connection RESET | guard `websocket.frameSizeLimitBytes` (default 5 MiB) efektif | OBSERVED (X09) |

### 3.6 Vocabulary tetap (fixed vocabulary) yang boleh muncul [VERIFIED]

`HELLO …`, `YOURIP <ip-klien>`, `CAPABILITIES/Capabilities SERVER_HOST_AUTH
UPLOAD_STATS`, `PONG <ms>`, `PLOSS …`, `RECV …`, `OK <n> <ms>`,
`SERVERID <uuid>`, `UPTIME <s>`, `ERROR`, `size=<n>`, `test=test`, `pong`,
HTML stub, `crossdomain.xml`, `hello …`. Keys JSON `{"b","e","i","t"}`
(upload-stats stream) **tidak muncul** di lab ini karena `/upload-stats` → 400
dan lane web-SDK tidak direproduksi [NOT-TESTED].

## 4. RE-6 Re-Verification (dynamic, menyeluruh)

Scanner `re6_scan.py`: regex `https?://…`, IPv4/IPv6, `Location:`, `Host:`,
token `endpoint|handoff|redirect|edge-url|serverUrl`, domain-like, di atas
**551 record / 150.482 byte respons** (run-1 + run-2, seluruh surface).

Hasil: **51 hit, semuanya dari battery knob**, terbagi 3 kelas:
1. `Access-Control-Allow-Origin: http://web.example-test.net` — **refleksi
   header `Origin` yang dikirim probe sendiri** (CORS). Bukan address buatan
   server. [OBSERVED]
2. Domain `*.ookla.com *.speedtest.net *.speedtestcustom.com
   *.probe.example-test.net` di header CSP `connect-src` dan body
   `crossdomain.xml` — **refleksi knob `allowedDomains` operator** (allowlist
   keamanan, bukan advertisement endpoint). [OBSERVED]
3. (dari baterai utama) `YOURIP 127.0.0.1` / body `/getip` — **echo IP klien**.

Di luar itu: **nol** URL, nol IP selain 127.0.0.1, nol `Location`, nol
302/307, nol token endpoint/handoff. Strings binary: seluruh `Location`,
`Temporary/Permanent Redirect`, `URIRedirection`,
`TooManyURIRedirectsException`, `UnsupportedRedirectException` adalah class
Poco **HTTPClient outbound**; tidak ada template redirect sisi-server, tidak
ada string `edgeHandoffUrl`. [VERIFIED static + OBSERVED dynamic]

**VERDICT RE-6: KONFIRMASI PENUH.** Tidak ada respons OoklaServer 2.11.5.2
yang membawa address/endpoint server lain. Konsekuensi G3: orkestrasi
multi-VPS (client memilih/menggunakan ≥2 VPS) harus datang dari lapisan
server-list/config (platform record, host.id, result endpoint), bukan dari
respons server; server murni "dumb pipe" payload. [INFERRED]

## 5. Server Control Surface (knob operator → efek client-visible → bukti)

| Knob (properties) | Efek client-visible | Bukti |
|---|---|---|
| `tcpPorts/udpPorts/httpPorts/useIPv4/useIPv6/addresses` | port & alamat listen; `to-ports` di `crossdomain.xml` mengikuti httpPorts | OBSERVED (console + crossdomain `to-ports="8080"`); strings VERIFIED |
| `allowedDomains` | isi `crossdomain.xml` (`<allow-access-from domain=…>`) + CSP `connect-src` di SEMUA respons HTTP | OBSERVED K01 (439→723B); template strings |
| `excludeDefaultDomains` | default `*.speedtest.net *.speedtestcustom.com *.ookla.com` dibuang dari crossdomain+CSP | OBSERVED K02 (459B) |
| `userAgentFilterEnabled` | seluruh HTTP+WS handshake menolak UA terkenal-buruk dengan `500` (dengan `Date`, 94B): `curl/7.68.0`, `Go-http-client/1.1` diblok; `Python-urllib/3.10`, `libcurl/8.0`, `Wget/1.21.1`, UA browser, `hgo` lolos | OBSERVED (K03 + battery uafilter, X12) |
| **`OoklaServer.host.id`** | **menjadi instance ID → dikembalikan verbatim oleh command engine `SERVERID`** (UUID 36-char). Tanpa knob → UUID acak per start | OBSERVED S4 (instance :8082, `host.id=aaaabbbb-…` → `SERVERID aaaabbbb-cccc-dddd-eeee-ffff00001111\n`) — **koreksi X15** |
| `clientAuthToken.denyInvalid` | pada shape yang diprobe (POST `/upload` + `X-Ookla-Client-Auth-Token: garbage`) → **tidak ada efek** (tetap 200 `size=8`); lane token/session lebih dalam | OBSERVED K04; lebih dalam NOT-TESTED |
| `websocket.frameSizeLimitBytes` | frame WS > 5 MiB (default) → connection RESET | OBSERVED X09; key ada di strings |
| `maxConnectionSeconds`, `workerThreadPool.*`, `ipTracking.*`, `http.maxHeadersSize` | batas operasional inbound; tidak pernah muncul di bytes respons | strings VERIFIED; efek respons NOT-TESTED |
| `enableAutoUpdate`, `binaryAutoUpdate` | hanya console ("Server updates were disabled.") | OBSERVED console |
| `openSSL.server.minimumTLSProtocol` | floor TLS (console "Defaulting to 1.2") | OBSERVED console; strings |
| `ssl.useLetsEncrypt` + `letsEncryptRetry/letsEncryptMaxRetries` | sertifikat; loop retry outbound 401 per ±5 menit; self-signed tetap melayani | OBSERVED X19; strings |
| `logging.*` | console/file log; ada pattern `AccessLog` — tidak client-visible | OBSERVED; template |
| `resultEndpointUrl`, `hostApiUrl`, `apiUrl`, `sendStatsInterval`, `performTraceroutes` | **OUTBOUND saja** (metrics upload, result reporting, traceroute). Tidak pernah muncul di respons. Template default `https://results.speedtest.net/reports/server/`, `https://host-api.speedtest.net` | strings VERIFIED (`Metrics upload failed: invalid url`, `OoklaServer.resultEndpointUrl`); nol kemunculan di 551 record |
| `maxConnections`, `openFirewall` | **BUKAN key binary 2.11.5.2** (tidak ada di strings); `maxConnections=2` → 7 koneksi konkuren tetap dilayani | OBSERVED K05/X14; strings VERIFIED |
| `OoklaServer.adminPassword` | Windows-only (tidak ditemukan di strings linux) | strings; NOT-TESTED |
| Header `X-OoklaServer-Id`, `X-OoklaServer-Ca…` (strings) | ada di binary tetapi **tidak pernah ter-observe** di respons lab | UNKNOWN (strings-only) |

Lifecycle/arsitektur [VERIFIED strings + OBSERVED]: Manager↔Ward
(`--ward --server-id=<uuid>`), `InstanceLocker` singleton per direktori binary,
config relatif direktori binary, ward mati saat manager mati, string
`ServerToken::isValid(): Token is invalid, guid %s doesn't match client guid %s`
(token terikat guid klien — inbound auth, bukan address).

## 6. Spot-check Node Operator (read-only, single GET per endpoint)

| Node | `https://…:443` | `http://…:8080/hello?guid=<uuid>&nocache=v52lab` | `…/hello?guid=probe` | `…/capabilities` |
|---|---|---|---|---|
| `speedtest.lumajangnetworks.my.id` | **closed** (connection refused) | **200**, 44B `hello 2.11 (2.11.5) 2026-06-04.1737.7d0993d` — **byte-identical** vs reference | **400**, body kosong (parity validasi guid) | **200**, 43B `capabilities SERVER_HOST_AUTH UPLOAD_STATS` — byte-identical |
| `kudus.an-group.my.id` | **closed** (connection refused) | **200**, 44B byte-identical | **400**, 0B | **200**, 43B byte-identical |

File: `spotcheck_https.txt`, `spotcheck_http8080.txt`, `session2_findings.json`.
Fleet (Go native daemon) **tidak menunjukkan perbedaan** vs binary reference
pada permukaan yang diprobe. [OBSERVED]

## 7. Delta vs Katalog Prior (`protocol-parity.md` / 51-case catalog)

| # | Item | Status |
|---|---|---|
| 1 | `protocol-parity.md` baris 38 menyebut **HSTS** di security headers — reference binary **tidak pernah** mengirim `Strict-Transport-Security` (run-1+run-2 nol kemunculan) | **DIFFERENT (koreksi)** |
| 2 | Klaim lama "missing Host → minimal 500" → di-lab ini minimal 500 (57B tanpa Date) terjadi saat **missing User-Agent**; missing Host (dengan UA) tetap 200. Berlaku untuk HTTP dan WS handshake | **DIFFERENT (re-atribusi)** |
| 3 | `protocol-parity.md` baris 30 "invalid n → ERROR" → untuk n unparsable/negatif/overflow server **stream tanpa batas**; `DOWNLOAD` bare saja → ERROR. (51-case NGP-14 sudah benar; baris parity stale) | **DIFFERENT (doc fix)** |
| 4 | `INITPLOSS → OK (touches session)` → sesungguhnya **session-gated**: tanpa `HI` → `ERROR`; dengan session → `OK` tanpa peduli args | **DIFFERENT (nuansa)** |
| 5 | `PLOSS` micro-shape **2-field** `PLOSS 0\n` setelah session HI tanpa INITPLOSS (sebelumnya hanya 3-field `PLOSS <count> <dupes> <maxseq>`) | **ADDITIONAL** |
| 6 | `OoklaServer.host.id` → client-visible via `SERVERID` (operator bisa mengatur UUID yang dilihat klien) | **ADDITIONAL (koreksi X15)** |
| 7 | Deviasi prior #2 "307 host-redirect" sebagai perilaku reference → **tidak ada** di binary reference: nol respons redirect (551 record), semua string redirect = Poco outbound client. Permukaan 307 kemungkinan berasal dari reimplementation `javascript/` legacy, bukan binary resmi | **DIFFERENT (refuted as server behavior)** |
| 8 | Validasi guid `/hello` (invalid → 400 body kosong) dan CORS `Vary: Origin` | **VERIFIED (X10/X16)** |
| 9 | WS path tambahan `/ws/download`, `/ws/latency` → 101 + engine penuh; path lain 404; handshake wajib UA | **ADDITIONAL confirmation** |
| 10 | `denyInvalid=true` tidak menolak token sampah `X-Ookla-Client-Auth-Token` pada `/upload` shape yang diprobe | **ADDITIONAL** |
| 11 | Block UA-filter = 500 **dengan** Date (94B), beda dari minimal-500 no-UA (57B) | **ADDITIONAL** |
| 12 | `UPLOAD_STATS` WS JSON stream `{"b","e","i","t"}` + close 1000 (klaim V20 production web-lane) → **tidak ter-reproduksi** dengan raw frames (frame → `ERROR`); butuh bentuk session web-SDK | **NOT-TESTED (catatan)** |
| 13 | `maxConnections`/`openFirewall` bukan knob binary; `Manager/Ward`+`InstanceLocker`+config-per-exe-dir | **ADDITIONAL (operational)** |
| 14 | Seluruh 51-case katalog lain (HELLO/GETIP/CAPABILITIES/PING/SERVERID/UPTIME/PLOSS/UPLOAD lane/DOWNWARD exact-size/3-strike/CR-strip/UDP RECV/404-no-body/upload.php/latency.txt/random jpg/WS shapes) | **VERIFIED ulang** (run-2 fresh byte-identical dgn run-1) |

## 8. Implikasi untuk G3 (Swarm Go native)

1. Daemon native harus byte-compatible pada vocabulary tetap §3.6 — tidak ada
   slot respons untuk "berpindah host". Multi-VPS = soal server-list/platform
   record + `host.id`, bukan respons. [INFERRED dari RE-6]
2. Wajib diimplementasikan agar identik: validasi guid `/hello` (400 kosong),
   minimal-500 no-UA, UA-filter 500, CSP/crossdomain dari `allowedDomains`,
   `host.id`→`SERVERID`, crossdomain `to-ports`, WS frameSizeLimit RESET. 
3. HSTS TIDAK boleh ditambahkan jika ingin parity penuh (koreksi protokol doc).
4. `denyInvalid` aman diabaikan untuk shape yang diprobe; jangan mengimplementasi
   307-redirect (tidak ada di reference).

## 9. Artefak

- `artifacts/agent3-server/lab/` — binary + properties + seluruh console log
  (K00–K05, hostid, uafilter, restored, run2, hostid_run2)
- `probe_client.py` (probe lengkap TCP/TLS/HTTP/HTTPS/WS/UDP),
  `knob_battery.py`, `mux_edge_battery.py`, `re6_scan.py`,
  `serverid_control_test.sh` (eksperimen S2/S3)
- Hasil: `probe_results*.jsonl` (run-1: 336 record), `probe_run2_*.jsonl`
  (run-2: 215 record), `re6_scan_results.json` (51 hit terklasifikasi),
  `interactive_findings.json` (run-1 X01–X20), `session2_findings.json`
  (run-2 S1–S7), `spotcheck_https.txt`, `spotcheck_http8080.txt`
