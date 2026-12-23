# 2026-12-23 — Riset forensik HTTP 302 (redirect) & kelayakan zero-relay — laporan eksekusi

**Tanggal:** 23 Desember 2026 (WIB) · **Mandat:** arahan operator 2026-12-23 (master prompt "HTTP 302 REDIRECT FORENSIC RESEARCH & ZERO-RELAY FEASIBILITY") · **Peran:** Principal Protocol Reverse Engineer / Network Architect / Evidence Auditor
**Mode:** penyelidikan berbasis bukti — TIDAK ada implementasi produk, TIDAK ada deployment, TIDAK ada mutasi host.
**Baseline mandat:** `main` `b02a293c0459c485bff7a0eca84920a6830f277a` (V37 continuation-2, 22 Des 2026) — **diverifikasi ULANG dan MASIH menjadi HEAD `main` saat eksekusi** (verifikasi §1); tidak ada commit, PR terbuka, rilis, atau keputusan operator baru yang menimpanya.
**Perjanjian acuan:** OoklaServer `2.11.5.2` build `2026-06-04.1737.7d0993d` (pin `f19e5ed2…`) + observasi produksi `2.11.7` (U-17). **Klien acuan:** CLI resmi `1.2.0.84` (pin `31f1124c…`) + `1.3.0.102` (pin `84645c4e…`), keduanya direproduksi segar sesi ini (§3).

---

## Ringkasan eksekutif (vonis)

> **Tidak ditemukan traffic HTTP pengukuran yang dapat dialihkan pada client resmi Ookla Speedtest CLI 1.2.0.84 maupun 1.3.0.102 (Linux/x86_64): seluruh fase pengukuran (latency, download, upload, loss, stats) berjalan di atas NetGauge native TCP/TLS dengan NOL permintaan HTTP, dan 302 tidak applicable untuk jalur tersebut.** Karena target proyek (CONTRACT §0.7 / Constitution §12.4) mensyaratkan satu sesi client resmi tak dimodifikasi tersebar ke ≥2 host fisik per arah tanpa relay, mekanisme HTTP 302 **tidak menutup blocker utama** dan **tidak mengubah vonis TECHNICAL NO-GO UNDER CURRENT CONSTRAINTS** yang sudah tertutup di register R1–R5 / AUD-03 / AUD-43.

Pernyataan terikat lingkup (§13.1 disiplin redaksi):

1. **Jalur pengukuran CLI (kedua versi):** `NO-HTTP-MEASUREMENT-SURFACE`. Bukti wayar ulang terikat bukti lama yang mengikat (0 permintaan HTTP selama fase NetGauge: dossier V23, EXP-0, E-suite 12 skenario, tangkapan 42 aliran TCP ke satu endpoint ter-pin) + verifikasi statis segar sesi ini pada KEDUA biner ter-pin (RTTI mesin strategi identik, tanpa permukaan alamat; §4).
2. **Jalur HTTP milik CLI (konfigurasi/telemetri):** `HTTP-REDIRECT-ONLY-NONMEASUREMENT`. Kedua biner menyematkan stack HTTP libcurl lengkap dengan mesin redirect (`CURLOPT_*`, `Enable redirect follow`, `Maximum (%ld) redirects followed`, `Location:` — STATIC-OBSERVED segar), tetapi seluruh endpoint jalur ini (`https://cli.speedtest.net/api/cli/config`, embed API, `saveTestResultUrl`) adalah **infrastruktur milik Ookla** yang tidak boleh dimanipulasi proyek (addendum operator 2026-12-19; Constitution §7.1) — kapabilitas redirect di sana tidak dapat dipakai dan tidak relevan terhadap target.
3. **Jalur web client resmi (XHR `/download` / `/upload.php`, `/ws`):** jalur ini NYATA di server ([WEB], U-14), tetapi (i) BUKAN client target acceptance (target = CLI), (ii) tidak pernah diuji end-to-end dengan web client resmi untuk redirect mana pun, dan (iii) untuk arah upload, 302 secara struktural merusak semantik (konversi POST→GET standar browser + body hilang; server menjawab 404 untuk GET pada keluarga upload) — alasan historis lane Direct Edge memakai **307, bukan 302**. Vonis per baris di §9; klasifikasi `NOT-TESTED/BLOCKED` untuk uji end-to-end dan `NOT_SUPPORTED` struktural untuk upload-302.
4. **Sisi server acuan:** TIDAK ADA jalur 302 di biner referensi ter-pin — tabel frasa-alasan Poco 3xx berisi 300/301/303/304/305/307/308 tanpa frasa 302 "Found" berdiri-sendiri di seluruh biner (dengan batas metode dicatat jujur, §5), tidak ada `hostMatches`/`handoff` apa pun, dan baterai diferensial 96+59 probe + matriks Host V25 tidak pernah mengamati satu pun respons 3xx dari 2.11.5.2. Satu-satunya perilaku redirect infrastruktur resmi yang pernah teramati adalah **307** versi-qualified pada 2.11.7 produksi (Host mismatch, cert-gated, U-17) — normalisasi Host, BUKAN serah terima payload.
5. **Gerbang keputusan:** Gate A **FAIL** untuk jalur pengukuran CLI → penyelidikan 302-untuk-CLI berhenti pada stop-condition §12.1 mandat (dibatasi, tanpa memanufaktur jalur HTTP). Gate B–E mengikuti (§12). Gate F tidak berubah: **BETA_READY = NO, VPSxxx TERKUNCI, ALL_TARGETS_PASSED = NO**.
6. **Rekomendasi (format §14 mandat): A. NO-GO — 302 not applicable** untuk target proyek; register R1–R5/AUD-03/AUD-43 tetap tertutup dengan syarat pembukaan ulang yang sudah tercatat (§15). Tidak ada proposal implementasi terpisah yang layak diajukan dari mekanisme ini.

---

## 1. Baseline repositori (revalidasi)

| Item | Nilai terverifikasi sesi ini |
|---|---|
| HEAD `main` | `b02a293c0459c485bff7a0eca84920a6830f277a` (2026-12-22T13:17:59Z, "docs(v37): finalize continuation-2") — identik dengan baseline mandat; tidak tersupersesi |
| `VERSION` | `1.6.0-beta.2` |
| Rilis terakhir | tag `v1.6.0-beta.2` (2026-12-14, prerelease) — tidak ada RC baru; `v1.6.0-beta.3` belum dipotong (signing operator) |
| PR terbuka | NOL (API repositori diperiksa) |
| CI pada SHA baseline | hijau, run `51062245144` (build-test + scale-lab SUCCESS, diverifikasi via jobs API sesi V37 continuation-2; dicatat di pesan commit finalisasi) |
| Riwayat | 468 commit seluruh cabang (`git log --all`) telah dicari pickaxe untuk istilah redirect (§8.3) |

**Dokumen binding yang dibaca penuh / diaudit ulang:** `CONTRACT.md` (§0.1, §0.4–0.7, §8, §9), `ARCHITECTURE_CONSTITUTION.md` v1.2 (terkunci; §1 invarian 15–19, §7.1, §7.5, §12, §15–16), `README.md` (blok status via register), `docs/context/START_HERE.md` (entri 1–19 + 3b–3i), `docs/context/CURRENT_STATE.md` (checkpoint V37 + continuation-1/2 ke bawah), kedua addendum keputusan operator 2026-12-18 (network entropy) dan 2026-12-19 (client behavior foundation), `report/V37-all-vps-production-beta.md` (via register §V37), `report/REQUIREMENT_TRACEABILITY.md` (register P0 → V37, khususnya AUD-03, AUD-35..44), `SECURITY.md` (rujukan silang), `docs/research/official-client-behavior-specification.md` (B1–B14), `docs/research/official-client-endpoint-referral-feasibility.md` (R1–R5 CLOSED), `docs/research/official-client-zero-relay-reverse-engineering.md` (dossier V23), `docs/research/rea/UNKNOWN_BEHAVIOR.md` (U-01..U-17), `report/evidence/v34/aud43-endpoint-decision-sources.md`, `docs/architecture/feasibility.md`, `docs/architecture/server-advertised-endpoint-delegation.md`, `docs/architecture/OOKLASERVER_BINARY_COMPATIBILITY.md`, `report/2026-12-19-client-behavior-foundation-executed.md`, `report/2026-12-15-v21-differential.md`, `report/2026-12-16-v25-execution.md`, `report/2026-12-14-v20-rea-investigation.md`, induk `smahud/SpeedtestServer` (`speedtest-cli_analysis/KESIMPULAN-FINAL.md`, `ookla-url-database.json` pada repo Swarm), `ookla-url-database.json` (basis data kanal resmi, dicek 2026-12-22), serta repo metodologi `morluto/rea` (standar REA, kelas bukti) dan `smahud/uaeg` (platform akses fleet — TIDAK digunakan sesi ini; lihat §17).

**Konflik dokumen (source-of-truth discipline).** Tidak ada konflik antar-dokumen binding: CONTRACT §8 ("cross-endpoint or DNS round-robin single-session schemes remain unsupported"), Constitution §7.5 (DNS RR ditolak untuk target sesi tunggal), addendum 2026-12-19 (R1–R5 tertutup), dan register AUD-03/AUD-43 saling konsisten. **Satu sel basi ditemukan** di dokumen non-binding `docs/architecture/OOKLASERVER_BINARY_COMPATIBILITY.md` baris CFG-32 ("edgeHandoffUrl/legacyAssetsDir … IMPLEMENTED (EXT) direct-edge lane") — bagian `edgeHandoffUrl` basi karena jalur Direct Edge DIHAPUS dari produk oleh V25/F01 (`Options.EdgeHandoffURL` dihapus; `SPEEDTESTSERVER_EDGE_URL` = CONFIG_INVALID; komentar `httpapi.go`: "The DIRECT EDGE 307 handoff lane was REMOVED"). Sel ini DIKOREKSI pada commit sesi ini (bagian `legacyAssetsDir` tetap benar/IMPLEMENTED). Jebakan sejarah yang dijaga tetap terpisah (mandat §2.2): V8 relay ≠ solusi (dihapus V25/F01, residual fleet ditutup V36); Direct Edge memakai **307 bukan 302**, bukti sandbox "node 307 → worker 200" bukan bukti sesi end-to-end; 307-Host-mismatch adalah perilaku 2.11.7 versi-qualified (U-17), acuan ter-pin 2.11.5.2 melayani semua Host; register R1–R5 tertutup NO-GO untuk kombinasi teruji dan tidak dibuka ulang oleh riset sempit ini.

---

## 2. Disiplin sesi & kelas bukti

Sesi ini murni riset baca-saja + analisis statis biner resmi. **Nol eksekusi biner resmi** (hanya unduhan + sha256 + `strings`/`readelf` — disiplin yang sama dengan V37 continuation-2), **nol peluncuran client resmi** (AUD-36/44 dipegang; insiden 7-hasil-ter-publish 2026-12-19 tidak diulang), **nol akses host fleet** (endpoint MCP uaeg VPS-0/1/2 TIDAK disentuh), **nol mutasi** DNS/Cloudflare/registrasi/layanan (mandat §1.1.11; kredensial operator tidak pernah masuk artefak). Kelas bukti mengikuti taksonomi REA proyek: STATIC-OBSERVED (artefak biner/kode), WIRE-OBSERVED (tangkapan paket/permintaan-respons mentah dari bukti arsip), RUNTIME-OBSERVED (aplikasi resmi dijalankan + log, dari bukti arsip), DIFFERENTIAL-OBSERVED (stimulus identik pada acuan vs kandidab), INFERRED (penalaran; TIDAK boleh jadi bukti dukungan), NOT-TESTED/BLOCKED. Setiap klaim penting di laporan ini diberi kelas; klaim INFERRED tidak pernah dipakai sebagai bukti dukungan (§9, §10).

---

## 3. Inventaris biner resmi (reproduksi pin segar dari lingkungan eksekusi ini)

Sumber unduhan sesi ini: salinan repo induk `smahud/SpeedtestServer` (branch `master`, raw.githubusercontent) untuk CLI 1.2.0 + biner OoklaServer (repo induk = salinan terverifikasi kanal resmi, aud43: "byte-identik dengan salinan repo induk"), dan kanal resmi `install.speedtest.net` untuk arsip CLI 1.3.0. Semua digest **cocok dengan pin proyek**:

| Artefak | Kanal | sha256 terverifikasi sesi ini | Pin proyek | Ukuran |
|---|---|---|---|---|
| Speedtest CLI `1.2.0.84` (build `ea6b6773cf`) biner | repo induk `speedtest-cli_official/ookla-speedtest-1.2.0-linux-x86_64.tgz` | `31f1124c5ab8acdae6b9fe1741e704df420f9f2e7d429679fabe62075453c051` | == pin | 2.613.400 B |
| — arsip tgz | sama | `5690596c54ff9bed63fa3732f818a05dbc2db19ad36ed68f21ca5f64d5cfeeb7` | == pin | 1.106.829 B |
| Speedtest CLI `1.3.0.102` (build `bcc05cbb15`) biner | `https://install.speedtest.net/app/cli/ookla-speedtest-1.3.0-linux-x86_64.tgz` | `84645c4e3daa44787ede1dc8225abcbbbc71b42703634a1dea3bf1bf1b63442f` | == bukti V34 aud43 | 2.137.408 B |
| — arsip tgz | sama | `e0ab79b62393c1d8950ac35cbf49385544b7bc515b6d2c354475dbccca055a7d` | == basis data URL 2026-12-22 | 1.013.225 B |
| OoklaServer `2.11.5.2` build `2026-06-04.1737.7d0993d` (x86_64, ELF static-pie, stripped) | repo induk `OoklaServer-linux-x86_64` | `f19e5ed240dc185bcaf6ca96e0fa40d5ee53e3a543f4c562082ac0d8d92f027a` | == pin mandat | 15.550.832 B |

Catatan provenance: probe pasif kanal resmi sesi ini (tanpa klaim perilaku): arsip CLI 1.3.0 x86_64 tersaji HTTP 200 dengan digest == basis data URL — konsisten dengan V37-11/V37-17 bahwa 1.3.0.102 masih menjadi versi terbaru yang dipublikasikan dan kanal byte-identik; tidak ada permukaan pembuka-ulang yang terpenuhi. CLI 1.2.0.84: ELF statis musl, stripped; CLI 1.3.0.102: ELF static-pie, stripped; OoklaServer: ELF static-pie, stripped (string proteksi "Multiple valid salt blocks found in binary" mengindikasikan pelindung biner — membatasi RE statis lebih dalam, konsisten dengan blocker U-01). Biner 2.11.7 TIDAK tersedia untuk analisis statis sesi ini (hanya bukti produksi arsip: V21 differential + probe protokol induk); statusnya tetap observasi versi-qualified (U-17).

---

## 4. Reverse engineering klien resmi (STATIC-OBSERVED segar, kedua versi)

Metode: `strings -a` + RTTI/mangled-name + `readelf` pada kedua biner ter-pin (nol eksekusi). Dump lengkap disimpan di workspace sesi; manifest di §16; temuan kunci:

**(a) Stack HTTP ada dan punya mesin redirect lengkap — tetapi untuk jalur non-pengukuran.** Kedua biner mengandung keluarga string libcurl yang definitif: `CURLOPT_PIPEWAIT`, `CURLOPT_SSLVERSION`, `CURLOPT_RESOLVE`, `CURLOPT_SOCKS5_AUTH` (1.3.0), `Enable redirect follow`, `Number of redirects hit maximum amount`, `Maximum (%ld) redirects followed` / `Maximum (%d) redirects followed`, `Clear auth, redirects to port from %u to %u`, `Clear auth, redirects scheme from %s to %s`, `Location:`, `Multiple Location headers`, `(in redirect)`, `PGRS-REDIRECT` (1.3.0). TLS stack: `mbed TLS 3.1.0` pada 1.2.0.84 (aud43: 1.3.0.102 changelog deps mbed TLS 4.1.0 / libcurl 8.22.0 / Boost 1.90.0 / zlib — perbaikan platform/transport saja). **Kesimpulan (STATIC):** kapabilitas mengikuti redirect ada di stack HTTP yang disematkan; apakah aplikasi menyetel follow-location saat runtime TIDAK dapat dipastikan secara statis (UNKNOWN/INFERRED — bukan bukti dukungan). Yang pasti dari bukti wayar: **jalur pengukuran tidak memakai stack ini sama sekali** (0 permintaan HTTP selama fase NetGauge — WIRE/RUNTIME: EXP-0, E-suite 12 skenario, S1–S4, tangkapan V23 42 aliran TCP semua ke endpoint ter-pin).

**(b) Mesin strategi koneksi & resolver (kunci jawaban §3.3 mandat).** RTTI kedua versi identik dan mereproduksi RE-1..RE-7: `Ookla::ConnectionStrategy`, `Ookla::RoundRobinConnectionStrategy`, `Ookla::SameServerConnectionStrategy`, `Ookla::SingleServerConnectionStrategy`, `Ookla::Config::LookupConnectionStrategy`, `Ookla::Config::{SingleServer,RoundRobin,SameServer}ConnectionStrategy`, `Ookla::ResolverCache`, `Ookla::ResolvedAddresses`, `Ookla::ConnectionResolver`, `Ookla::ServerSelection{,Listener,Result}`, `Ookla::Speedtest::ServerSelectionListener`, plus string semantik `connectionStrategies`, `connectionStrategies: invalid scope '`, `SameServerConnectionStrategy may only be used to reconnect`, `serverHTTPFallback`, dan (aud43) `getaddrinfo() thread failed to start`. Interpretasi terikat bukti lama: mesin multi-server ADA tetapi config-gated sisi-klien dan default OFF (RE-1..RE-4, E6c); `serverHTTPFallback` adalah field daftar-server milik Ookla (tidak hadir di config live — V37-11); tidak ada field alamat pada protokol (RE-6).

**(c) Endpoint non-pengukuran milik Ookla.** `https://cli.speedtest.net/api/cli/config` (config live), `http://www.speedtest.net/api/embed/api.php` (embed API), `app.saveTestResultUrl` — hadir di KEDUA biner. `app.saveTestResultUrl` adalah bukti statis pihak-pertama atas basis AUD-44: hasil dipublikasikan secara default dan tidak ada opsi CLI nonpublishing pada kedua versi (halaman opsi identik — aud43).

**(d) Jawaban per pertanyaan statis §3.3 mandat (ringkas, versi 1.2.0.84 + 1.3.0.102):** (1) stack HTTP = libcurl statis + mbed TLS; fingerprint Boost/zlib; (2) pengenal redirect ada di stack (kapabilitas); kebijakan per-jalur tidak dapat ditentukan statis; (3) otomatis-vs-manual: UNKNOWN secara statis; (4) batas/loop/host-izin: string batas redirect ada (`Maximum (%ld) redirects followed`, `Clear auth, redirects …`); kebijakan lintas-host UNKNOWN statis; (5) semantik metode/body saat redirect: milik libcurl (per standar pustaka) — tidak dipakai jalur pengukuran; (6) POST-302: tidak applicable untuk jalur pengukuran (tidak ada HTTP); (7) hostname-baru → resolve/koneksi baru: hanya relevan untuk jalur libcurl; jalur NetGauge mem-pin A record pertama sepanjang sesi (S1–S3) dan tidak pernah re-resolve; (8) redirect hanya relevan untuk trafik config/telemetri/ancillary; (9) endpoint HTTP payload TIDAK dipakai CLI ini selama tes resmi (bukti wayar); (10) DOWNLOAD/UPLOAD diangkut NetGauge native TCP/TLS (B8); (11) per-request vs bootstrap: tidak ada permintaan HTTP pengukuran yang bisa dialihkan; koneksi pengukuran independen (34 paralel) tetap SEMUANYA ke alamat ter-pin (B3/B4); (12) tidak ada field referral/alamat di protokol NetGauge (RE-6 + verifikasi segar §5); (13) retry mid-sesi ke server yang SAMA (B7/E3/E4); failover antar-alamat hanya saat RST waktu-koneksi (B5/S3); blackhole = abort exit 2 (B6/S4); (14) result JSON melaporkan `server.ip` yang benar-benar terpakai (B14) — sesi sah exit 0 terbukti di jalur resmi terdaftar (V22/V24), dan preflight nonpublishing tetap MENOLAK untuk pengujian terisolasi (AUD-44).

---

## 5. Reverse engineering OoklaServer acuan (2.11.5.2 ter-pin, STATIC-OBSERVED segar)

**(a) Stack penyaji.** Poco Net (`N4Poco3Net11HTTPServer…`, `HTTPServerRequest/ResponseImpl`, `N4Poco3Net9WebSocket`, `WebSocketImpl`, frasa handshake `Sec-WebSocket-*`) + lapisan aplikasi `OoklaWebSocket`/`WebSocketLoggerContext` (RTTI mangled) — konsisten dengan matriks kompatibilitas (HEP/NGP/WS). Demultiplexing byte-pertama (TLS ClientHello → NetGauge-TLS; kepala metode HTTP → permukaan HTTP/WS; lainnya NetGauge plaintext) adalah perilaku terverifikasi diferensial (TRN-06, V21) dan direproduksi di `internal/native/mux.go`.

**(b) Tidak ada jalur 302.** Temuan kunci statis sesi ini: tabel frasa-alasan HTTP Poco pada biner (blok `strings` berurutan; lampiran bukti §16) memuat `Continue(100)`, `Switching Protocols(101)`, `Processing(102)`, `Created(201)`, `Accepted(202)`, `Non-Authoritative Information(203)`, `No Content(204)`, `Reset Content(205)`, `Partial Content(206)`, `Multi Status(207)`, `Already Reported(208)`, `IM Used(226)`, `Multiple Choices(300)`, `Moved Permanently(301)`, **[tidak ada frasa 302]**, `See Other(303)`, `Not Modified(304)`, `Use Proxy(305)`, `Temporary Redirect(307)`, `Permanent Redirect(308)`, `Bad Request(400)` … `Not Implemented(501)`. Pencarian string berdiri-sendiri `^Found$`/`^302$`/`Moved Temporarily` di SELURUH dump (73.225 string) **negatif** — satu-satunya kemunculan "Found" adalah "Not Found" (404) dan pesan error regex/JSON. Batas metode dicatat jujur: (i) `strings` default min-4-karakter (frasa "OK" 2 karakter tak terlihat — artefak metode, bukan bukti); (ii) "Found" dapat di-merge akhir (tail-merging) ke literal "Not Found" oleh kompiler, sehingga ketiadaan string mandiri bukan bukti mutlak ketiadaan pemetaan; (iii) biner terproteksi membatasi disassembly (U-01). Namun bukti perilaku menutup celahnya: **baterai diferensial V21 (96 probe + 31+20+8 lanjutan) dan matriks Host V25 (7 keluarga probe × HTTP/TLS/SNI × cert/allowedDomains) tidak pernah mengamati SATU PUN respons 3xx dari 2.11.5.2 ter-pin** — semua varian Host dijawab 200 OK. Kesimpulan gabungan (STATIC + DIFFERENTIAL): **tidak ada jalur 302 — dan tidak ada jalur 3xx pengukuran sama sekali — pada biner acuan ter-pin.**

**(c) Mesin redirect yang ADA di biner server adalah milik jalur KELUAR (outbound), bukan penyaji.** String `N4Poco14URIRedirection`, `Too many URI redirects`, `Unsupported HTTP redirect (protocol change)`, `; redirected from ` = Poco HTTPClientSession (client HTTP Poco); `redirection_ok`, `missing redirect location`, `redirection from https to http`, `redirection not enabled`, `too many redirections` di tengah klaster `OSSL_HTTP_REQ_CTX_*`/`OSSL_HTTP_open`/`OSSL_HTTP_get` = **OpenSSL OSSL_HTTP** (klien HTTP untuk OCSP/CMP). Kedua mesin melayani fitur keluar server (EXT-01..05: `https://host-api.speedtest.net`, `https://results.speedtest.net/reports/server/`, auto-update) — bukan permukaan yang melayani klien pengukuran.

**(d) Tidak ada `hostMatches`, tidak ada `handoff`.** Grep `hostMatches` dan `(?i)handoff` pada dump: NEGATIF. Konsisten dengan perilaku ter-pin "serve-all Hosts" (V25/HEP-18) dan dengan fakta bahwa mekanisme edge/hand-off hanyalah ekstensi proyek (CFG-32 era V20, dihapus V25) — bukan perilaku hulu. Perilaku 307 cert-gated pada Host-mismatch adalah milik **2.11.7 produksi** (bukan biner ter-pin), teramati sebagai `307 … Connection: Keep-Alive` dengan koneksi tetap melayani (U-06/HEP-32; kualifikasi versi U-17), plus probe protokol induk 2026-11-04: `GET / HTTP/1.1` ke server produksi → `307 Temporary Redirect` ke host https kanonik — **normalisasi Host, bukan serah terima payload**.

**(e) Demultiplexing non-HTTP.** Koneksi NetGauge yang mengirim byte biner tidak pernah masuk jalur HTTP (TRN-06); menulis byte `HTTP/1.1 302 …` ke koneksi NetGauge bukan respons protokol yang sah — akan diparse sebagai data protokol (jawab `ERROR`/three-strikes, NGP-18) dan tidak pernah menggerakkan koneksi mana pun. Ini kontrol-negatif kelas protokol (§6.5 mandat), TIDAK diuji ulang runtime sesi ini (AUD-36/44) dan tidak perlu — bentuk protokol sudah terkunci diferensial.

---

## 6. Peta trafik nyata klien resmi (rekonstruksi berbasis bukti)

Model terverifikasi (B1–B14; EXP-0; E-suite; S1–S4; tangkapan V23; aud43 rantai 7 mata-rantai):

| Fase | Transport | Tujuan | Permintaan khas | Muatan | Relevansi 302 |
|---|---|---|---|---|---|
| 1. Config + daftar server | HTTP(S) libcurl → `cli.speedtest.net` / embed API | Milik Ookla | GET config/servers | metadata | Tidak dapat disentuh proyek (terlarang dimanipulasi); redirect di sini bukan milik swarm |
| 2. Seleksi server (probe) | NetGauge TCP (2 koneksi/kandidat) | host:port terdaftar | `HI`+`HELLO`, `PING`×3–5→`PONG` | kontrol | Bukan HTTP — 302 tidak berlaku (B2/E0) |
| 3. Resolve + pin | getaddrinfo sekali → pin A record pertama | DNS | — | — | Multi-A tidak memecah sesi (S1/S2); failover hanya saat RST (S3) |
| 4. Download | NetGauge TLS/TCP, ~34 koneksi paralel | alamat ter-pin | `HI <uuid>`,`DOWNLOAD n` per koneksi | payload DL | **0 HTTP — tidak ada permintaan untuk dialihkan** (B3/B4; E0 16 koneksi satu host; E6a: mesin RR native hanya via config klien) |
| 5. Upload | NetGauge TCP | alamat ter-pin | `UPLOAD n`→`OK n ms`; `UPLOAD_STATS` | payload UL | **0 HTTP**; upload TERPAKU 100% di primer bahkan saat RR dipaksa (E6h/E6i) |
| 6. Loss | TCP `INITPLOSS`/`PLOSS` + UDP `LOSS`/`RECV` | backend yang sama | — | loss | UDP tidak dapat di-redirect 302; koherensi loss wajib satu backend (F8a/F8b/B10) |
| 7. Stats | TCP/WS `UPLOAD_STATS` | alamat ter-pin | `{"b":N,…}` stream | stats | Bukan HTTP pada CLI |
| 8. Result | libcurl → `saveTestResultUrl` | Milik Ookla | POST hasil | metadata | Publikasi default (AUD-44); bukan permukaan swarm |

**Jalur web client resmi (speedtestJsEngine 3.1.3, [WEB] 2026-11-26/27; U-14):** setelah memilih server terdaftar (mis. ID 75239), web client memakai XHR `GET /download?size=N` (HEP-12), `POST /upload.php|/upload` (HEP-10, gate `?guid=`), `GET /ws` upgrade 101 (HEP-15) lalu NetGauge-over-WS (NGP-21..27), plus `/hi` `/getip` `/ping` `/capabilities` `latency.txt` `crossdomain.xml` `random*.jpg` (HEP-01..09). Inilah satu-satunya permukaan HTTP yang benar-benar dipakai client resmi untuk pengukuran — dan dipakai oleh WEB client, bukan CLI. Server swarm melayani seluruh permukaan ini secara paritas (PASS_DIFF V21; U-14 closed at code level dengan dua sesi web client nyata ID 20029240626/20029247201).

---

## 7. Semantik 302 per kelas trafik (analisis §5 mandat, terikat bukti)

| Kode/status | Perilaku yang dibuktikan/diketahui | Kelas bukti |
|---|---|---|
| **302 Found** pada jalur NetGauge CLI | Tidak ada permintaan HTTP untuk menerima 302; byte 302 bukan respons NetGauge sah | WIRE + DIFFERENTIAL (0 HTTP; profil protokol tetap) |
| **302** pada XHR download web client | Browser mengikuti 302 untuk XHR GET (semantik platform); uji end-to-end dengan web client resmi TIDAK PERNAH dijalankan; jalur bukan client acceptance | INFERRED (platform) + NOT-TESTED |
| **302** pada XHR upload web client | Semantik platform: POST→GET, body dibuang; keluarga upload server menjawab 404 untuk GET (HEP-11) → handoff upload 302 rusak struktural; lane Direct Edge memakai 307 justru untuk mempertahankan metode/body | INFERRED (platform) + STATIC (bentuk server) |
| **307 Temporary Redirect** | Satu-satunya redirect yang pernah teramati dari infrastruktur resmi: 2.11.7 Host-mismatch cert-gated (Keep-Alive, koneksi lanjut — U-06/U-17; probe induk 2026-11-04); pernah diimplementasikan proyek (Direct Edge 63e628a; hosttester 7eb4ea1) lalu DIHAPUS (0bb590b/V25) | DIFFERENTIAL + RUNTIME (arsip) |
| **303/308/301** | Tidak ada jejak implementasi/observasi di seluruh 468 commit riwayat maupun baterai diferensial | bukti negatif riwayat + DIFFERENTIAL |
| **Per-request vs per-sesi (§5.5)** | Redirect adalah per-transaksi HTTP; ia tidak memindahkan sesi, soket yang sudah terbuka, koneksi NetGauge, kanal loss, maupun koneksi paralel lain; untuk CLI tidak ada transaksi HTTP pengukuran sama sekali | WIRE (B3/B4/B7) |

**Pembedaan pin-hostname vs target redirect (§4.2 mandat):** pin A-record-pertama terbukti berlaku pada jalur NetGauge (S1–S3, `ResolverCache`/`ResolvedAddresses` di RTTI); stack libcurl (jalur config) punya resolusi/resesi sendiri dan tidak pernah dipakai untuk pengukuran. Tidak ada bukti bahwa redirect HTTP apa pun "menembus" pin NetGauge — memang tidak ada permintaan HTTP pada jalur itu.

---

## 8. Protokol & matriks eksperimen (apa yang diuji, apa yang tidak, dan mengapa)

### 8.1 Eksperimen R302-* mandat vs bukti yang tersedia

| Eksperimen mandat | Status | Dasar |
|---|---|---|
| R302-GET-A/B (client resmi ikut redirect GET?) | **BLOCKED** (tidak ada permintaan GET pengukuran dari CLI; web client = jalur berbeda, NOT-TESTED) | AUD-36/44 (nol peluncuran klien); Gate A FAIL |
| R302-POST-A/B (POST tetap POST + body replay?) | **NOT_SUPPORTED (struktural) / NOT-TESTED** (web client) | §7 baris 302-upload; AUD-36/44 |
| R302-PARALLEL (distribusi lintas worker via 302 per-request) | **BLOCKED** (tidak ada jalur; evaluasi Gate E taktersedia) | Gate A FAIL |
| R302-SESSION (sesi lengkap via 302) | **BLOCKED** | Gate A/D FAIL-by-absence |
| R302-FAIL/R302-LOOP (perilaku gagal/loop) | **BLOCKED** (tidak ada jalur untuk diuji; disiplin AUD-36/44) | §6.6 mandat: jalur nonpublishing sah TIDAK ADA (AUD-44: kedua versi CLI tanpa opsi nonpublishing; `saveTestResultUrl` selalu ada; V34 §2 melarang mocking hosts/DNS) |
| Kontrol-negatif NetGauge (§6.5) | **TIDAK DIULANG — sudah terkunci diferensial** | Bentuk respons tetap (NGP-01..33); byte 302 bukan pesan NetGauge sah; pengulangan eksperimen negatif tertutup dilarang mandat (V37: permukaan pembuka-ulang tidak terpenuhi) |

### 8.2 Bukti arsip eksperimen terkait yang MENGIKAT (tidak diulang)

- **S1–S4 + replikasi (2026-12-19):** pin-first 3/3; order-flip kontrol; failover RST 3/3; blackhole abort 3/3.
- **E0–E6i (12 skenario):** tanpa distribusi default; PONG = metrik seleksi (E5b — kini delay buatan DIHAPUS, AUD-35); mesin RR native bekerja hanya via config klien (E6a/E6f), upload tetap primer (E6h/E6i).
- **Baterai diferensial V21/V25/V35/V37 (10/10 × 2 engine):** MATCH 85/96 dengan setiap selisih terjelaskan; tanpa 3xx dari acuan ter-pin.
- **U-14 (V24):** dua sesi web client resmi penuh vs build Go (persisted — sesi resmi di endpoint terdaftar memakai hasil resmi secara normal, CONTRACT §0.1); empat divergensi web-lane diperbaiki.

### 8.3 Pencarian riwayat lengkap (§2.3 mandat) — pickaxe 468 commit seluruh cabang

`StatusFound`: satu-satunya kemunculan di seluruh pohon = `internal/control/v6_test.go:122` — **fixture uji-negatif yang membuktikan probe endpoint swarm MENOLAK mengikuti redirect** (F29: probe tanpa redirect + wajib HTTP 200 + guard SSRF dial-time). `writeRedirect307`/`writeEdgeRedirect307`/`EdgeHandoffURL`: diperkenalkan 4c39e62/63e628a, DIHAPUS 0bb590b (V25). `SPEEDTESTSERVER_EDGE_URL`: kini hanya penolak CONFIG_INVALID + tes penolakan (distribution.go/distribution_test.go) + dokumen historis. `307 Temporary Redirect`: 3e4e8dd (tes paritas HEP-32) + 0bb590b. `StatusTemporaryRedirect`/`MovedTemporarily`: NOL. Commit-message grep "302": hanya substring waktu-log ("13:02:55Z") — **tidak pernah ada mekanisme 302 di riwayat produk**. Batas pencarian dicatat: pickaxe + grep pesan commit menjangkau seluruh objek riwayat cabang yang tersedia; binary besar (repo induk) tidak dicari isinya per-revisi (out of scope repo target).

### 8.4 Topologi lab §6 mandat (tidak dijalankan — alasan presisi)

Lab multi-worker dengan redirector tidak dijalankan karena: (1) Gate A gagal di jalur CLI — tidak ada kandidat permintaan; (2) peluncuran client resmi DIBLOKIR AUD-36/44 (jalur nonpublishing sah tidak ada; insiden 7-hasil-ter-publish tidak boleh terulang); (3) eksperimen negatif tertutup tidak boleh diulang tanpa bukti material baru (mandat V37 3.3; ketiga permukaan pembuka-ulang tetap UNMET — diperbarui pasif sesi ini: kanal CLI byte-identik). Harness §6.2 karenanya TIDAK dibangun (mandat §1.3: jangan over-engineer; §12.1: berhenti pada stop-condition).

---

## 9. Tabel vonis terkonsolidasi (§10 mandat)

Kolom: Client/Server · Fase · Transport · Permintaan · Muatan · Status · Diikuti · Koneksi baru · Metode/body · Identitas sesi · Atribusi worker · Payload koordinator · Hasil client · Vonis · Bukti (ID §16/rujukan).

| # | Kombinasi | Vonis | Inti |
|---|---|---|---|
| 1 | CLI 1.2.0.84 ↔ acuan 2.11.5.2 · seleksi · NetGauge TCP · `HI`/`PING` · kontrol · tanpa HTTP | **NO-HTTP-MEASUREMENT-SURFACE** | 302 tidak applicable; B2/E0 |
| 2 | CLI 1.2.0.84 · download · NetGauge TLS (34 koneksi paralel) · `DOWNLOAD n` · payload DL | **NO-HTTP-MEASUREMENT-SURFACE** | 0 HTTP; semua koneksi ke alamat ter-pin (B3/B4; V23 42 flows) |
| 3 | CLI 1.2.0.84 · upload · NetGauge TCP · `UPLOAD n`/`UPLOAD_STATS` · payload UL | **NO-HTTP-MEASUREMENT-SURFACE** | upload terpaku primer bahkan dengan RR dipaksa (E6h/E6i) |
| 4 | CLI 1.2.0.84 · loss · TCP `INITPLOSS`/`PLOSS` + UDP | **NOT_SUPPORTED** | UDP tak teralihkan 302; koherensi loss satu backend (B10/F8a/F8b) |
| 5 | CLI 1.2.0.84 · config/telemetri · HTTPS libcurl → `cli.speedtest.net` · metadata | **HTTP-REDIRECT-ONLY-NONMEASUREMENT (non-actionable)** | Kapabilitas redirect libcurl STATIC-terbukti; endpoint milik Ookla; perilaku ikut = UNKNOWN |
| 6 | CLI 1.2.0.84 · result · `saveTestResultUrl` (Ookla) | **HTTP-REDIRECT-ONLY-NONMEASUREMENT (non-actionable)** | Publikasi default (AUD-44) |
| 7 | CLI 1.3.0.102 · baris 1–6 yang sama | **SAMA dengan 1.2.0.84** | Static parity penuh (aud43 + §4); changelog platform/transport saja; tanpa mode nonpublishing baru |
| 8 | Web client (speedtestJsEngine 3.1.3) · XHR `GET /download?size=N` · HTTP(S) · payload DL | **NOT-TESTED (end-to-end) — bukan client acceptance** | Browser ikut 302 (INFERRED platform); uji resmi tidak pernah ada; Direct Edge memakai 307 (sandbox-only, dihapus) |
| 9 | Web client · XHR `POST /upload.php?guid=` · HTTP(S) · payload UL | **NOT_SUPPORTED (struktural, basis INFERRED platform + STATIC server)** | 302→GET, body hilang; GET pada keluarga upload = 404; 307 yang mempertahankan metode — itulah sebabnya lane historis memilih 307 |
| 10 | Web client · `GET /ws` upgrade · HTTP→WS | **NOT-TESTED; cenderung NOT-FAILED-follow (INFERRED platform: WS handshake menolak non-101)** | Tidak ada jalur 3xx di kedua implementasi server (Poco/`serveWSUpgrade` → 101 langsung) |
| 11 | Web client · frame WS pasca-upgrade | **NOT_SUPPORTED (transport)** | Frame WS ter-establisd tidak dapat dialihkan |
| 12 | Client mana pun ↔ server acuan 2.11.5.2 ter-pin (permukaan HTTP mana pun) | **HTTP-302-NOT-FOLLOWED (tidak pernah teramati; tidak ada jalur emisi)** | Tabel frasa tanpa "Found" mandiri; 0 3xx pada 96+59 probe + matriks Host; 307 = 2.11.7 versi-qualified |
| 13 | Hypotesis produk: origin swarm → 302 ke worker | **NOT_SUPPORTED (dihapus dari produk; dihidupkan ulang = pelanggaran F01 + perlu otorisasi terpisah)** | `SPEEDTESTSERVER_EDGE_URL` CONFIG_INVALID; EDGE lane dihapus 0bb590b; koreksi CFG-32 |

### 9.1 Kesimpulan per kelas trafik (§10.1 mandat)

- **CLI NetGauge:** 302 tidak pernah bisa dikonsumsi pada jalur pengukuran — tidak ada permintaan HTTP; byte 302 bukan pesan NetGauge. (WIRE+DIFFERENTIAL)
- **CLI ancillary HTTP:** redirect hanya mungkin di jalur config/telemetri milik Ookla — di luar jangkauan sah swarm. (STATIC + kebijakan)
- **Web client download:** permintaan HTTP nyata ada; 302 dapat diikuti browser (INFERRED); TIDAK PERNAH dibuktikan end-to-end; bukan jalur acceptance. (NOT-TESTED)
- **Web client upload:** 302 merusak metode/body → tidak dapat dipakai; 307 adalah varian yang dipertahankan metode — lane-nya sendiri sudah dihapus dari produk. (INFERRED + STATIC; NOT-TESTED runtime)
- **Permintaan paralel independen:** pada CLI tidak ada permintaan HTTP pengukuran; pada web client, redirect per-request tidak mendistribusikan seluruh sesi dan tetap bukan target acceptance. (§5.5)
- **WebSocket:** redirect hanya mungkin pra-upgrade; tidak ada jalur 3xx di kedua implementasi; pasca-upgrade mustahil. (STATIC + INFERRED platform)
- **UDP/loss:** tertutup secara transport + semantik koherensi. (WIRE F8a/F8b)

### 9.2 Klasifikasi mekanisme (§10.2 mandat — satu per kelas)

| Kelas | Klasifikasi |
|---|---|
| CLI 1.2.0.84 — pengukuran | **5. NO-HTTP-MEASUREMENT-SURFACE** |
| CLI 1.3.0.102 — pengukuran | **5. NO-HTTP-MEASUREMENT-SURFACE** (paritas statis; bukti wayar 1.2.0 + aud43 H3) |
| CLI 1.2.0/1.3.0 — config/telemetri | **3. HTTP-REDIRECT-ONLY-NONMEASUREMENT** |
| Web client — XHR download | **6. NOT-TESTED/BLOCKED** (end-to-end; kapabilitas platform INFERRED; jalur di luar target acceptance) |
| Web client — XHR upload | **6. NOT-TESTED/BLOCKED** dengan catatan struktural **NOT_SUPPORTED** (302 mengubah metode) |
| Web client — WS | **6. NOT-TESTED/BLOCKED** (pra-upgrade; pasca-upgrade NOT_SUPPORTED transport) |
| Server acuan ter-pin (emisi 302) | **4. HTTP-302-NOT-FOLLOWED / tidak ada permukaan emisi** (STATIC+DIFFERENTIAL) |
| Mekanisme produk origin→worker | **NOT_SUPPORTED** (F01; terhapus; dilarang dihidupkan tanpa otorisasi) |

---

## 10. Gerbang keputusan A–F (§11 mandat, fail-closed)

| Gerbang | Vonis | Dasar |
|---|---|---|
| **A — Permukaan HTTP pengukuran nyata (CLI)** | **FAIL** | Fase pengukuran = NetGauge native; NOL permintaan HTTP (WIRE: EXP-0, E-suite, S1–S4, tangkapan V23). Stop-condition §12.1 tercapai → penyelidikan 302-CLI berhenti di sini. Penilaian web-lane dilanjutkan hanya sebagai lingkup terpisah non-acceptance. |
| **B — Client mengikuti 302 pada permintaan pengukuran nyata** | **FAIL (CLI: tidak ada permintaan)**; web-lane NOT-TESTED/BLOCKED (AUD-36/44) | §9 baris 8–11 |
| **C — Koneksi langsung ke worker** | **BLOCKED/MOOT** | Gate A/B gagal; tidak ada jalur untuk membuktikan |
| **D — Integritas protokol/sesi** | **FAIL-by-absence (CLI)**; upload-302 web merusak metode/body (INFERRED); loss tetap satu-backend | §7; B10 |
| **E — Kontribusi multi-worker + zero-relay via evaluator saat ini** | **FAIL/BLOCKED** | Tidak ada mekanisme penghasil sesi kualifikasi; lantai evaluator TIDAK diubah: `GateFloorMinHosts=2`, `GateFloorMinBytes=1.000.000`, required ⊆ DL ∧ ⊆ UL per kombinasi (V37-03), koordinator baris 02 wajib payload-nol (V37-04), nonpublishing wajib "official" + seleksi `explicit:75239` + `persisted=false` |
| **F — Acceptance proyek** | **TIDAK BERUBAH** | Riset ini tidak mengubah satu pun gerbang: G1/G3/ALL_VPS/G5/G6 NOT_VERIFIED, G2/G4 FAIL, ADAPTIVE NOT_RUN → ALL_TARGETS_PASSED = NO, BETA_READY = NO, VPSxxx TERKUNCI (register V37-10/16/20) |

---

## 11. Analisis keamanan & kegagalan (§8 mandat, terikat bukti tersedia)

- **Kepercayaan target redirect:** tidak ada mekanisme → tidak ada permukaan baru. Bila di masa depan operator mengotorisasi desain referral terpisah, prasyarat yang sudah ada di repo tetap berlaku: keanggotaan bertanda tangan + discovery bertanda tangan (rev 401, 3/3 sehat), verifikasi eksternal + kedaluwarsa endpoint (V30 §10), token delegasi bertanda tangan terikat NetworkID/UUID/NodeID/arah/kuota (SAED §3), dan SERTA TIDAK pernah membawa payload (Constitution §1.20).
- **Permukaan yang sudah dilindungi hari ini:** probe endpoint menolak redirect + wajib 200 + guard SSRF resolved-IP (F29; `internal/control/v6_test.go:122` adalah bukti negatifnya); `SPEEDTESTSERVER_EDGE_URL` dan kunci relay ditolak CONFIG_INVALID sebelum bind (F01); CSP/HSTS cert-gated + CORS reflektif efektif-domain (HEP-10/22/23/25); UA-blocklist + gate JWT struktural (HEP-19..21); batas header per-nilai 8192 (HEP-31).
- **Perilaku gagal yang mengikat (bukti arsip):** node wajib fail-fast RST (B6/S4; Suspend/Resume V33-04); blackhole mematikan sesi tanpa pemulihan (S4); retry mid-sesi ke server sama lalu abort jujur exit 2 (B7/E3/E4); klien tidak pernah "gagal diam-diam sukses". Node tidak boleh memperkenalkan blackhole/hasil palsu (§8.2 mandat) — dan memang tidak ada jalur 302 yang bisa membuatnya.
- **Kebocoran informasi:** tidak ada mekanisme baru → tidak ada kebocoran baru. Catatan untuk desain masa depan: `Location` ke worker mengekspos endpoint publik worker + GUID sesi (jika ada) — wajib token terikat-sesi berkedaluwarsa, tanpa kredensial di URL, dengan logging tersanitasi (disiplin rahasia §1.1.12 tetap: nol kredensial dalam artefak).

---

## 12. Evaluator & dampak proyek (§14 mandat)

- **Evaluator saat ini tidak disentuh dan tidak dilonggarkan**: `internal/sessioneval` (judge/gate) tetap otoritatif; `evidence/v35/gate-current.json = NOT_VERIFIED` tetap vonis terakhir. Riset ini menghasilkan **nol sesi fisik baru** (AUD-36/44) — PASS lab tidak diklaim, apalagi PASS fisik.
- **Dampak terhadap vonis CLI:** tidak ada perubahan — **TECHNICAL NO-GO UNDER CURRENT CONSTRAINTS** untuk distribusi multi-node satu sesi dengan klien resmi tak dimodifikasi tetap berdiri, kini dengan audit 302 yang menutup pertanyaan residual R4 secara forensik.
- **Rekomendasi (format §14 mandat): A. NO-GO — 302 not applicable.** Tutup hipotesis sempit ini dengan bukti. Jangan mengusulkan proxy, client modifikasi, pembungkus HTTP palsu, trik DNS, atau relay bernama lain. Tidak ada proposal implementasi terpisah yang layak dari mekanisme ini. Jalur yang tersisa untuk Sasaran B tetap persis seperti yang tercatat: bukti material baru (versi klien resmi baru yang mengubah mesin endpoint/protokol; perubahan config resmi; protokol acuan > 2.11.5.2 dengan field alamat; platform belum teruji — masing-masing menunggu otorisasi operator dan preflight nonpublishing), BUKAN pengulangan eksperimen tertutup.

---

## 13. Pertanyaan terbuka & bukti yang dibutuhkan (hanya yang material)

Tidak ada pertanyaan material baru yang dibuka riset ini. Yang tetap terbuka adalah persis daftar yang sudah tercatat: (1) jalur pengujian client resmi yang sah (mekanisme nonpublishing resmi dari vendor, atau keputusan operator atas jalur pengujian lain — AUD-44); (2) permukaan pembuka-ulang register (pantau pasif periodik: kanal CLI, config live, kanal stabil OoklaServer); (3) ratifikasi operator atas V35-obs-01 dan deviasi terdaftar (U-16/U-17) — tidak berubah. Analisis disassembly penuh biner acuan (U-01/U-05) tetap diblokir pelindung biner + lingkungan REA berwenang; ketiadaan frasa 302 mandiri sudah cukup untuk vonis karena dikonfirmasi perilaku diferensial.

---

## 14. Pernyataan tanpa perubahan (§13.19 mandat)

**Tidak ada** perubahan pada: kode produk, rilis/tag, konfigurasi live VPS mana pun (VPS-0/VPS-1/VPS-2 TIDAK diakses — endpoint MCP uaeg tidak digunakan sama sekali sesi ini), DNS produksi, konfigurasi Cloudflare produksi, registrasi Ookla, layanan fleet, ambang acceptance, dokumen terkunci (Constitution v1.2 tidak disentuh), CI, maupun peluncuran client resmi / publikasi hasil. Artefak sesi = laporan ini + berkas bukti statis + pembaruan register/checkpoint/START_HERE + koreksi satu sel basi (CFG-32) — semuanya dokumentasi. Satu-satunya mutasi repositori adalah commit dokumentasi ini ke `main` sesuai instruksi operator eksplisit ("commit → merge → push, main only") dan preseden finalisasi dokumentasi-untuk-`main` (mis. `b02a293c`); mandat §15 "do not create commits" dibaca konsisten sebagai larangan mutasi selama penyelidikan (penyelidikan sesi ini baca-saja) — pengiriman laporan akhir adalah tindakan pengantaran yang diinstruksikan operator.

---

## 15. Kepatuhan protokol agent (Constitution §16)

Dibaca penuh sebelum eksekusi: Constitution v1.2 (terkunci), CONTRACT, START_HERE, CURRENT_STATE, addendum operator, register traceability, spesifikasi perilaku B1–B14, register R1–R5, dossier V23. Pemahaman satu-paragraf: satu NetworkID; VPS-0 = Master Controller + node; VPS-1 = F-Node resmi (ID 75239) + anggota; VPS-2 = node pengembangan ketiga; Guest = discovery-only; control plane = metadata saja; data plane target = payload DL/UL satu sesi resmi dilayani langsung ≥2 node fisik tanpa transit wajib. Target acceptance tepat: sesi CLI resmi tak dimodifikasi di endpoint terdaftar, ≥2 host per arah, atribusi jujur, zero-relay, loss koheren, exit 0 nonpublishing. Kesenjangan saat ini: mekanisme referral klien tidak ada (NO-GO); G1–G6 sesuai register. Berkas yang diubah: rinci di §16. Tidak ada konflik dengan Constitution; tidak ada dependensi berbayar; tindakan operator-only: tidak ada yang baru (daftar §13 tetap).

---

## 16. Manifest integritas & rujukan bukti

### 16.1 Artefak statis baru sesi ini (disimpan di workspace sesi, TIDAK di-commit penuh — disiplin ukuran; manifest di-commit)

| Berkas lokal sesi | sha256 |
|---|---|
| `OoklaServer-linux-x86_64` (pin `f19e5ed2…`) | `f19e5ed240dc185bcaf6ca96e0fa40d5ee53e3a543f4c562082ac0d8d92f027a` |
| `ookla-speedtest-1.2.0-linux-x86_64.tgz` | `5690596c54ff9bed63fa3732f818a05dbc2db19ad36ed68f21ca5f64d5cfeeb7` |
| biner CLI 1.2.0.84 `speedtest` | `31f1124c5ab8acdae6b9fe1741e704df420f9f2e7d429679fabe62075453c051` |
| `ookla-speedtest-1.3.0-linux-x86_64.tgz` | `e0ab79b62393c1d8950ac35cbf49385544b7bc515b6d2c354475dbccca055a7d` |
| biner CLI 1.3.0.102 `speedtest` | `84645c4e3daa44787ede1dc8225abcbbbc71b42703634a1dea3bf1bf1b63442f` |
| `ooklaserver.strings` (73.225 baris) | `be69203659c53bd1eaba360e18a41ea764a624c2ee8087749f89e4f021f16f44` |
| `cli120.strings` (20.421 baris) | `5ef3ba0de52f0d2b1981e776ff97c5f394c25d6c698f096039e64e3c79deb683` |
| `cli130.strings` (16.384 baris) | `4bf481ace8021a4db901cfed6781f0ca98f2adc549ef7fcbe799f4310f0e4355` |

Manifest lengkap + perintah reproduksi + temuan baris-per-baris: [evidence/http302/static-probe-2026-12-23.md](evidence/http302/static-probe-2026-12-23.md). (sha256 dump dihitung ulang saat penulisan manifest; nilai di berkas bukti adalah otoritatif.)

### 16.2 Rujukan bukti repo (ID yang dipakai di laporan ini)

`B1–B14` spesifikasi perilaku · `RE-1..RE-7` dossier RE klien · `E0–E6i` suite sisi-server · `S1–S4` multi-A · `EXP-0` paritas penuh · `F-series` diversion lab induk · `HEP-01..34`, `NGP-01..33`, `TRN-06`, `CFG-32`, `TLS-*` matriks kompatibilitas · `U-06`, `U-16`, `U-17` register unknown-behavior · `AUD-03/35/36/43/44` register traceability · `V37-03/04/08/10/11/16/17/18/20` register V37 · commit riwayat `4c39e62`, `63e628a` (Direct Edge 307), `7eb4ea1` (hosttester 307), `0bb590b` (V25 removal), `cf18230` (probe anti-redirect), `b02a293c` (HEAD) · `evidence/07_protocol_probe.txt` (induk) · `evidence/v23-official-client-capture/` · `evidence/v25-differential-pinned-ref/` · `evidence/v34/aud43-endpoint-decision-sources.md` · `evidence/v35/aud38-campaign/` · `evidence/v37/*` · `ookla-url-database.json`.

---

## 17. Register eksekusi

Register baris-per-baris ditambahkan ke [REQUIREMENT_TRACEABILITY.md](REQUIREMENT_TRACEABILITY.md) §HTTP302 (HTTP302-01..12). Checkpoint [CURRENT_STATE.md](../docs/context/CURRENT_STATE.md) dan entri START_HERE 3j diperbarui pada commit yang sama. CI pada SHA commit ini diverifikasi pasca-push (disiplin CONTRACT §0.5; hasil dicatat di bawah).

---

*Disusun sesuai mandat operator 2026-12-23; seluruh vonis terikat kombinasi teruji (CLI resmi 1.2.0.84 + 1.3.0.102 Linux/x86_64; protokol acuan ter-pin OoklaServer 2.11.5.2; observasi produksi 2.11.7 versi-qualified). Tidak ada ambang yang diturunkan; tidak ada relay yang dibangkitkan; tidak ada klien yang dimodifikasi.*
