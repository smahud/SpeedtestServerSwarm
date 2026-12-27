# V52 — Server Response Control Matrix (katalog seluruh respons server yang dikonsumsi klien resmi)

**Document ID:** SSC-V52-CONTROLMATRIX · **Tanggal:** 2026-12-27/28 · **Mandat:** V52 §2, §6
**Basis bukti:** lab dinamis OoklaServer 2.11.5.2 pin `f19e5ed2…` (551 record respons, 150.482 byte, TCP/TLS/HTTP/WS/UDP, run ganda — `artifacts/agent3-server/`) · sweep statis kedua biner CLI (`artifacts/agent1-cli/STATIC-SWEEP-FINDINGS.md`) · mining bundle web 3.1.3 TODAY (`artifacts/agent2-web/static_mining_code_fragments.md`) · capture runtime web 2026-11-26 · V47 hello differential (E1–E8).
**Label:** OBSERVED / VERIFIED / INFERRED / HYPOTHESIS / UNKNOWN / NOT-TESTED / BLOCKED.

## 1. Pertanyaan inti mandat §6

**"Adakah field atau response yang ketika diubah secara sah oleh server membuat client melakukan tindakan jaringan yang berbeda?"**

**Jawaban: YA untuk tindakan DI DALAM host yang sama (admission, protokol, metode ukur, umur koneksi); TIDAK untuk TUJUAN/endpoint koneksi berikutnya.** Tidak ada satu pun field respons yang membawa alamat/URL/host/port, dan tidak ada satu pun parser sisi-klien yang membaca endpoint dari respons server ukur. (VERIFIED dua-sisi: katalog emisi dinamis + absennya parser.)

## 2. Matriks lengkap — respons yang dikonsumsi CLI resmi (1.2.0.84 / 1.3.0.102)

| # | Pesan/field | Pengirim | Parser klien (fungsi/string bukti) | State klien yang dipengaruhi | Request/koneksi berikutnya | Dampak endpoint | Label |
|---|---|---|---|---|---|---|---|
| C1 | `HELLO 2.11 (2.11.5) <build>\n` | server ukur | `Protocol error: Did not receive HELLO; input:%s result:%s key:%s` | sesi siap; (web lane: version → fallback) — CLI: versi HELLO tidak mengubah dial CLI | lanjut di koneksi YANG SAMA | TIDAK | OBSERVED |
| C2 | `YOURIP <ip-klien>\n` | server ukur | `Failed parse ip response: %s [%s]` → `interface.externalIp` | metadata hasil (IP klien sendiri) | — | TIDAK | OBSERVED |
| C3 | `PONG <epoch-ms>` | server ukur | parser PING/PING stage | sampel latency/RTT | — | TIDAK | OBSERVED |
| C4 | `CAPABILITIES <list>` | server ukur | **TIDAK ADA parser klien**: 1.3.0 = string absen; 1.2.0 = 1 pointer data tanpa referensi kode (vaddr 0x669340) | TIDAK ADA | — | TIDAK | VERIFIED (dua-sisi) |
| C5 | `OK <n> <ms>` (akhir upload) | server ukur | parser hasil upload | byte upload dihitung (isServerUploadEnabled) | — | TIDAK | OBSERVED |
| C6 | `PLOSS <c> <d> <m>` / `PLOSS 0` (micro-shape session) | server ukur | parser loss | statistik loss | — | TIDAK | OBSERVED (lab) |
| C7 | `RECV <seq> <ms> [...]` (UDP) | server ukur | parser loss UDP | statistik loss | — | TIDAK | OBSERVED (lab) |
| C8 | byte payload `DOWNLOAD <n>` (n exact; n unparsable → stream ∞) | server ukur | pembacaan ukuran-terkirim client | byte download | — | TIDAK | OBSERVED (lab) |
| C9 | putus koneksi / RST / timeout | server ukur | retry engine | retry ke server SAMA (B7); budget habis → EXIT=2 | koneksi ulang ke SAMA host | TIDAK (justru menegaskan pin) | VERIFIED-prior (E3/E3b/E4, X1) |
| C10 | config API: seluruh suite (`threadCount`, `maxConnections`, `pingCount`, `isServerUploadEnabled`, `stableStop`, `loadedLatency.enableUdp/Tcp`, `packetSizeBytes`) | **Ookla** (cli.speedtest.net) | boost ptree parse; engine mematuji (trace: nilai live == perilaku run) | seluruh stage | TIDAK berubah endpoint; hanya parametrik | TIDAK (bagi operator: nol kontrol) | OBSERVED |
| C11 | config API: `servers[]` (`{id,host,name,country,sponsor,sponsored,host_functional}` — 1 host per server) | **Ookla** | regex `^([a-zA-Z]+):\/\/([^\/:]+)[:]…`, log `Added server:` | universe kandidat | SATU-SATUNYA sumber endpoint | — (bukan milik operator) | OBSERVED |
| C12 | config API: `engine.clientAuthToken` (JWT RS256, `data.guid` = UUID sesi UPPERCASE) | **Ookla** | parser JWT; hello 3-token | identitas sesi diumumkan per koneksi | — | TIDAK | OBSERVED (trace segar) |
| C13 | config API: `message.text`/`message.priority` (`warning`,`fatal`) | **Ookla** | parser app.message | tampilan pesan; semantik `fatal` NOT-TESTED (INFERRED abort) | UNKNOWN | TIDAK | OBSERVED live+strings |
| C14 | config API: `app.saveTestResultUrl` | **Ookla** | parser app | publish hasil by default (AUD-44) | — | TIDAK | OBSERVED |
| C15 | `SERVERID <uuid>` (instance; di-override `OoklaServer.host.id`) | server ukur | tidak dikonsumsi klien (metadata) | — | — | TIDAK | OBSERVED (lab S4) |

## 3. Matriks lengkap — respons yang dikonsumsi Web client resmi (engine 3.1.3)

| # | Pesan/field | Pengirim | Parser (baris bundle beautified) | Perilaku yang dipicu | Dampak endpoint | Label |
|---|---|---|---|---|---|---|
| W1 | `HELLO <ver>…` (WS) / body `/hello` (XHR, regex `/^HELLO…$/i`) | server ukur | L89667 / L92787 | simpan versi server → (a) fallback protokol xhr→ws untuk server itu jika `<2.5`; (b) izin UPLOAD_STATS jika ws & `>2.7.0` | per-SERVER protokol saja, host tetap | VERIFIED |
| W2 | `YOURIP <ip>` / `/getip` | server ukur | L89667/L92792 | `clientip` di hasil | TIDAK | VERIFIED |
| W3 | `CAPABILITIES <list>` / `/capabilities` | server ukur | L89667/L92795/L89504–89512 | satu-satunya yang dicek: `UPLOAD_STATS` → aktifkan pengukuran upload remote + koneksi upload-stats | metode ukur, bukan tujuan | VERIFIED |
| W4 | `PONG <epoch>` | server ukur | L89667 | sampel RTT; tanpa HELLO → versi diasumsikan "2.3" | TIDAK | VERIFIED |
| W5 | stream `UPLOAD_STATS` JSON `{"b","e","i","t"}` | server ukur | L115813–115827 | byte/elapsed/index; `t` harus `"u"`; selain itu diabaikan | TIDAK | VERIFIED |
| W6 | body upload `size=<N>\n` | server ukur | **TIDAK diparse** (L115724–115737: byte dihitung dari progress event) | — | TIDAK | VERIFIED |
| W7 | header respons XHR server mana pun | server ukur | **NOL `getResponseHeader`** di seluruh engine (L115287–115299) | — | TIDAK | VERIFIED |
| W8 | `Location:`/redirect dari server ukur | — | **TIDAK ADA** penanganan redirect di engine (grep nihil) | — | TIDAK | VERIFIED |
| W9 | corsToken (`ct=`) | **API Ookla** (header `x-cors-token` config-sdk, L95465) — bukan server ukur | L104997/L115223 | token diappend ke koneksi | — | VERIFIED |
| W10 | `clientAuth{token}`+`guid` top-level config-sdk (BARU vs baseline) | **Ookla** | dibaca getTestConfig, **DIABAIKAN** engine 3.1.3 | — (WATCH untuk engine baru) | — | OBSERVED |
| W11 | server list API (13 field; `host` → hostname+port) | **Ookla** | `remapServerObject` L— | universe endpoint + kandidat pool | satu-satunya sumber tujuan | VERIFIED |
| W12 | `ping`/`pong` HTTP (`GET /ping?nocache=` → `pong\n`) | server ukur | L— (loaded latency XHR lane) | sampel bufferbloat | TIDAK | OBSERVED |

## 4. Knob operator (server) yang efeknya CLIENT-VISIBLE (dari lab)

| Knob | Efek client-visible | Bukti | Label |
|---|---|---|---|
| `tcpPorts/udpPorts/httpPorts/useIPv4/useIPv6/addresses` | port/alamat listen; `to-ports` crossdomain | lab K-serial | OBSERVED |
| `allowedDomains` | isi `crossdomain.xml` + CSP `connect-src` SEMUA respons HTTP → menentukan client mana yang BOLEH terhubung (web di origin lain ditolak browser) | lab K01 | OBSERVED |
| `excludeDefaultDomains` | buang default `*.speedtest.net/*.speedtestcustom.com/*.ookla.com` dari CSP/crossdomain | lab K02 | OBSERVED |
| `userAgentFilterEnabled` | seluruh HTTP+WS handshake menolak UA terkenal-buruk dengan 500 (curl, Go-http-client) | lab K03/X12 | OBSERVED |
| `OoklaServer.host.id` | mengoverride instance UUID yang dikembalikan `SERVERID` (koreksi klaim lama "not client-visible") | lab S4 (:8082 controlled) | OBSERVED |
| `websocket.frameSizeLimitBytes` | frame >5 MiB → RESET | lab X09 | OBSERVED |
| versi HELLO (`/hello` regex) | fallback protokol per-server di web | kode engine | VERIFIED |
| capa `UPLOAD_STATS` | metode ukur upload web (remote vs local) | kode engine + lab | VERIFIED |
| admission (terima/tolak/putus) | fail-fast; retry ke host SAMA; (seleksi: lanjut kandidat berikut) | S3/B5/B6/B7 prior | VERIFIED-prior |
| `minimumTLSProtocol`, `ssl.*` | floor TLS; LE loop 401 outbound (non-fatal) | lab X19 | OBSERVED |
| `resultEndpointUrl/hostApiUrl/apiUrl/sendStatsInterval/performTraceroutes` | OUTBOUND-only; nol kemunculan di respons | strings + 551 record | VERIFIED |
| `maxConnections`, `openFirewall` | BUKAN key binary 2.11.5.2 (absen di strings; maxConnections=2 tetap layani 7 koneksi) | lab K05/X14 | OBSERVED |
| `clientAuthToken.denyInvalid` | tanpa efek pada shape yang diprobe (token sampah tetap 200 `size=8`); lane lebih dalam NOT-TESTED | lab K04 | OBSERVED |

## 5. Simpulan kontrol

1. **Titik kontrol penuh milik operator server ukur:** admission/fail-fast, UA-filter, allowedDomains (CSP/crossdomain), port/alamat listen, versi HELLO (efek protokol per-server di web), capa UPLOAD_STATS, host.id→SERVERID, ukuran/chunk payload, umur koneksi, TLS floor. **Semuanya bekerja DI DALAM satu endpoint.** (VERIFIED)
2. **Titik kontrol milik Ookla-platform (bukan operator):** config API penuh (C10–C14), server list (W11), corsToken (W9), `clientAuth` JWT (C12/W10), `message.text/priority` (C13), artifact channel & versi klien. (OBSERVED)
3. **TIDAK ADA titik kontrol server→klien yang memindahkan endpoint.** Kanalnya tidak ada di wire (RE-6 dinamis), tidak ada parser di CLI (dua versi), tidak ada pembaca header/redirect di web engine. (VERIFIED dua/giga sisi)
4. Implikasi desain: koordinasi multi-node swarm tetap berada di **server-list/registrasi + perilaku klien bawaan** (populasi klien; round-robin download web), bukan di protokol per-koneksi. (INFERRED)
