# V52 — Client-Server Control Point Map (peta seluruh titik interaksi yang memengaruhi alokasi koneksi & worker)

**Document ID:** SSC-V52-CONTROLMAP · **Tanggal:** 2026-12-27/28 · **Mandat:** V52 §2 (pra-sesi, inisiasi, download, upload, sesi aktif), §4.4
**Label:** OBSERVED / VERIFIED / INFERRED / HYPOTHESIS / UNKNOWN / NOT-TESTED / BLOCKED.

## 1. Peta per fase lifecycle (semua klien resmi ter-pin)

### 1.1 Pra-sesi (sebelum pemilihan server)

| Control point | Pengendali | Efek pada klien | Endpoint berubah? | Label |
|---|---|---|---|---|
| `GET cli.speedtest.net/api/cli/config` (suite/app/servers/message) | Ookla | memprogram engine (thread, durasi, scaling, pingCount, metode upload), daftar kandidat, UUID sesi+JWT (CLI) | HANYA melalui isi `servers[]` (milik Ookla) | OBSERVED |
| `GET /api/js/config-sdk` (+`clientAuth`, `guid`, corsToken) | Ookla | daftar kandidat web; token CORS; (clientAuth JWT diabaikan 3.1.3) | melalui `servers[]` | OBSERVED |
| Registrasi host di platform (id, host, https_functional, geo) | Ookla + operator (pengajuan) | keberadaan kandidat; urutan via latency nyata | INI satu-satunya cara operator menambah endpoint yang sah | OBSERVED |
| DNS hostname registrasi (multi-A / AAAA) | operator | 1.3.0 pin-first (limit 1); 1.2.0 pin-first runtime (S1/S2); TIDAK ada rotasi mid-sesi | multi-A tidak memfan-out | VERIFIED-prior |
| Legacy url2/url3/host2 | — | **MATI**: tidak ada di API mana pun (3 endpoint diprobe 2026-12-27), nol parser di biner, nol kemunculan di bundle | — | VERIFIED |

### 1.2 Inisiasi sesi (hello, autentikasi, UUID)

| Control point | Pengendali | Efek | Label |
|---|---|---|---|
| JWT 3-token hello (`data.guid`) | Ookla (diterbitkan di config) | identitas sesi diumumkan di setiap koneksi; server register/validasi async (denyInvalid → poison) | OBSERVED (V47 + trace segar) |
| `INITPLOSS` session-gate | server | tanpa hello → ERROR; dengan hello → OK (lab) | OBSERVED |
| Admission server (terima/tolak/putus) | operator | koneksi diterima atau gagal; gagal seleksi → kandidat berikut (S3/B5); gagal mid-sesi → retry host sama (B7) | VERIFIED-prior |
| `CAPABILITIES` server | operator (knob software) | CLI: TIDAK diparse (VERIFIED dua-sisi); web: hanya `UPLOAD_STATS` dicek → metode ukur upload | VERIFIED |
| `userAgentFilterEnabled` | operator | 500 untuk UA terkenal-buruk di seluruh HTTP+WS | OBSERVED (lab) |
| `allowedDomains` CSP/crossdomain | operator | menentukan origin web mana yang boleh terhubung | OBSERVED (lab) |
| `OoklaServer.host.id` | operator | override instance UUID pada `SERVERID` (metadata) | OBSERVED (lab) |

### 1.3 Download (lihat dokumen alokasi download untuk detail)

| Control point | Pengendoli | Efek | Label |
|---|---|---|---|
| Jumlah koneksi/scaling | Ookla (config) + client | 4→32 (CLI), 4→24/6-per-server (web) | OBSERVED |
| Strategi multi-server download | **client (default web: round-robin×4; CLI: single-server; D5 absent)** | web menyebarkan DL ke 4 server; CLI 1 server | VERIFIED |
| `HELLO` versi server `<2.5` | operator (versi software) | web: fallback protokol per-server xhr→ws | VERIFIED |
| Ukuran chunk / kecepatan penyajian / pemutusan | operator | byte & umur koneksi; retry ke host sama | OBSERVED |

### 1.4 Upload (lihat dokumen alokasi upload)

Unggah seluruhnya terikat servers[0]/host terpilih pada SEMUA klien ter-pin; kontrol operator = admission, `size=N` (web tidak mem-parse body), stream `UPLOAD_STATS` (capa), umur koneksi. Capa `UPLOAD_STATS` mengubah METODE ukur (remote), bukan TUJUAN. VERIFIED.

### 1.5 Sesi aktif (mid-session)

| Mekanisme yang DICARI (mandat §2.5) | Status | Label |
|---|---|---|
| Client membuka koneksi TAMBAHAN ke endpoint lain saat sesi berjalan | **TIDAK ADA** — koneksi tambahan web (scaling XHR) tetap dalam pool 4 server yang sama (client-side); CLI tetap satu host | VERIFIED |
| Instruksi server memindahkan alokasi worker mid-sesi | TIDAK ADA kanal | VERIFIED |
| Endpoint update / re-assignment / notification | TIDAK ADA pesan | VERIFIED |
| Reconnect | CLI: `SameServerConnectionStrategy` (reconnect-only, satu host); web: koneksi baru di pool yang sama | VERIFIED |
| Retry mid-sesi | ke host SAMA; budget habis → abort | VERIFIED-prior |
| `message.priority=fatal` (config API) | kanal pesan Ookla; semantik fatal NOT-TESTED — bukan milik operator | OBSERVED |

## 2. Matriks kapabilitas CLI vs Web (mandat §4.4)

| Kapabilitas | CLI 1.2.0/1.3.0 | Web 3.1.3 | Server-controlled? | Bukti |
|---|---|---|---|---|
| Multiple connections | YA (≤32, satu host) | YA (≤24, multi host) | parametrik oleh config Ookla; bukan server ukur | OBSERVED |
| Multiple endpoints per sesi | TIDAK | **YA — 4 server download (auto)** | TIDAK (client-side; pool dari daftar Ookla) | VERIFIED |
| Worker allocation | client | client | TIDAK | VERIFIED |
| Endpoint delegation | TIDAK ADA | TIDAK ADA | TIDAK | VERIFIED |
| Session UUID sharing lintas endpoint | n/a (satu endpoint) | **YA (satu guid → 4 server DL)** | client-side | OBSERVED |
| Download endpoint separation (control/data) | tidak dipisah (satu host multiplex) | dipisah jalur (WSS latency vs XHR data), host sama untuk latency, host 4-untuk-data | struktur client | VERIFIED |
| Upload endpoint separation | tidak | tidak (semua servers[0]) | TIDAK | VERIFIED |
| Server capability negotiation | CAPABILITIES dikirim, TIDAK diparse CLI | `UPLOAD_STATS` dicek (metode ukur) | capa = knob operator, efek non-endpoint | VERIFIED |
| Dynamic endpoint update | TIDAK | TIDAK | TIDAK | VERIFIED |
| Redirect/Location dari server | nol permintaan HTTP ukuran (jalur ukur); libcurl redirect hanya config/hasil (milik Ookla) | nol penanganan | TIDAK | VERIFIED |
| Multi-server engine (konfig) | ADA (D5 keys di biner), default OFF, penerbit = Ookla | ADA default ON untuk DL (round-robin), OFF untuk UL (struktur) | Ookla (D5) / client default | VERIFIED |
| Mode single-connection | `-s`/auto (bukan mode koneksi) | `single.speedtest.net` (HOST_SUBDOMAIN_SINGLE) → 1 server DL+UL | platform Ookla | OBSERVED |

## 3. Simpulan peta

- **Dua keluarga control point:** (i) milik Ookla-platform (config, daftar, token, pesan, versi klien) — menentukan PARAMETER dan POOL; (ii) milik operator server (admission, capa, UA-filter, domain, TLS, versi HELLO, payload, putus) — semuanya bekerja DALAM satu endpoint.
- **Nol control point operator→klien yang memindahkan endpoint.** Kandidat yang pernah dianggap (redirect 302/307, url2/url3, capa flag, SAED referral, multi-A, refusal-poisoning, delay race, MPTCP) semuanya tertutup dengan bukti masing-masing (lihat register hipotesis).
- Konsekuensi arsitektural: distribusi payload multi-node hanya dapat datang dari (a) perilaku bawaan client pada POOL daftar resmi (web auto round-robin — DL saja), atau (b) keputusan platform di masa depan (D5/engine baru/klien baru) — keduanya BUKAN mekanisme delegasi server.
