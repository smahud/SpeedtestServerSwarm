# V52 — Independent Audit (Agent 6: audit silang klaim, asumsi tersembunyi, area yang belum diperiksa)

**Document ID:** SSC-V52-AUDIT · **Tanggal:** 2026-12-27/28 · **Mandat:** V52 §13 Agent 6, §15 poin 12, §18
**Metode audit:** (1) pembacaan penuh tiga draf agent (16,9/18,8/22,0 KB) dengan cek label; (2) verifikasi ulang primer atas klaim-klaim decisive LANGSUNG dari artefak oleh auditor independen ( Technical Director sesi ini ) — bukan menerima laporan agent mentah; (3) pemindaian integritas; (4) audit kepatuhan batasan.

## 1. Verifikasi primer silang (dilakukan ulang oleh auditor, bukan dipercaya dari laporan)

| Klaim agent | Verifikasi auditor | Hasil | Label |
|---|---|---|---|
| A1: resolver 1.3.0 `movl $0x1` @ `0x9634e` | grep disasm: `9634e: c7 85 78 fc ff ff 01 movl $0x1,-0x388(%rbp)` | **CONFIRMED (byte-instruksi eksak)** | VERIFIED |
| A1: pin biner (tarball/biner/1.3.0/OoklaServer) | sha256 dihitung ulang di sesi ini oleh auditor (run CLI memakai biner hasil verifikasi) | CONFIRMED | VERIFIED |
| A2: upload pin `this.server = this.servers[0]` | grep bundle beautified: ditemukan (2 lokasi) + `ws/upload-stats-socket-handler.js` | **CONFIRMED** | VERIFIED |
| A2: field API 13 item tanpa url2/url3 | parse ulang `api_configsdk_limit10.json`: field = {cc,country,distance,host,https_functional,id,isp_id,lat,lon,name,preferred,sponsor,url} | **CONFIRMED (13 field, nol multi-host)** | VERIFIED |
| A2: engine 3.1.3 commit b6ba2b05 unchanged | bundle baru `index-CdAqUtCa.js` digunakan langsung dalam grep di atas (bukan salinan lama) | CONFIRMED | VERIFIED |
| A3: `host.id → SERVERID` (koreksi X15) | `session2_findings.json` S4 memuat eksperimen terkontrol :8082 (`SERVERID aaaabbbb-…`) + probe record `SERVERID 871ae16b-…` baseline | **CONFIRMED** | OBSERVED |
| A5: `data.guid == result.id` (identitas sesi) | decode JWT dari trace log oleh auditor: `F6166C36-2208-4C4E-80F8-5B2CF84E137F` vs result.id `f6166c36-…` → **MATCH** | **CONFIRMED** | OBSERVED |
| A5: satu `Opening socket` ke 45.126.249.250, EXIT=0 | file exit + log diinspeksi langsung | CONFIRMED | OBSERVED |

## 2. Audit asumsi tersembunyi / risiko overclaim (dari pembacaan penuh draf)

| Area | Temuan audit | Koreksi yang diterapkan |
|---|---|---|
| "RE-6 dinamis 551 record" | Berlaku untuk binary 2.11.5.2 (pin) — bukan bukti untuk versi server masa depan; draf server sudah menulis demikian | Status tetap VERIFIED-untuk-pin; watch P0 menutup versi baru |
| "Upload multi-server TIDAK MUNGKIN" | Berlaku untuk engine 3.1.3 yang di-pin; generalisasi lintas-versi dilarang | Draft verdict dibatasi "di engine 3.1.3, tanpa modifikasi" — sudah benar; register H52-02 menyimpan kondisi reopen |
| "Nol parser endpoint CLI" | Berbasis statis (strings/disasm) — bukti kuat tapi bukan bukti formal; runtime tidak dapat menambah parser yang tidak ada di biner | Label VERIFIED-string/INFERRED-kuat dipertahankan; tidak dinaikkan |
| Trace `-vvv` | Satu run tunggal (n=1) — cukup untuk observasi perilaku, tidak untuk statistik | Semua klaim dari trace diberi label OBSERVED |
| "message.priority=fatal" | Jangan dianggap kill-switch terbukti; hanya kosakata parser | Eksplisit NOT-TESTED di semua dokumen |
| Sintaks "Tanggal: 2027-12-27" pada draf web (typo) | Ditangkap audit | Diperbaiki ke 2026-12-27 pada versi final |
| Judul draf web mengandung "(DRAFT, Agent 2)" | Ditangkap audit | Dibersihkan pada versi final |
| `ss` sampling gagal menangkap tujuan (egress via proxy internal sandbox) | Sampel tidak dipakai sebagai bukti apa pun | `ss_samples.log` DIKELUARKAN dari evidence repo; bukti tujuan = `server.ip` client + trace engine + spot-check node |

## 3. Area yang BELUM diperiksa (jujur; batas vonis)

1. **Klien mobile/desktop resmi** — BLOCKED (kanal artefak sah tidak tersedia di sandbox). Vonis NO-GO tidak mencakup mereka.
2. **Lintas platform CLI** (macOS/Windows/arm) — hanya Linux x86_64 ter-audit ulang; klaim resolver-limit = 1.3.0 Linux.
3. **Jalur terenkripsi pada sesi produksi dengan terminasi TLS operator** — byte-level lab identik (plain==TLS); live-capture dengan key NOT-TESTED (instrumen fleet ada).
4. **Semantik `priority=fatal`** — NOT-TESTED (mensimulasikan = manipulasi lingkungan).
5. **Engine web > 3.1.3** — belum ada; watch siap.
6. **Perilaku `single.speedtest.net` runtime** — NOT-TESTED (jalur kode cukup jelas untuk tujuan dokumentasi).
7. **Registrasi satu-metro (H52-10)** — HYPOTHESIS; butuh keputusan + approval pihak ketiga; bukan pekerjaan lab.

## 4. Audit kepatuhan batasan (mandat §9, §18)

| Batasan | Status |
|---|---|
| Nol relay/proxy/tunnel/forwarding | DIPATUHI — tidak ada implementasi; jejak produk tetap zero-relay (V25/V36) |
| Nol manipulasi DNS/routing/BGP/anycast/VIP | DIPATUHI — tidak ada perubahan DNS; tidak ada steering; probe DNS hanya baca |
| Nol modifikasi klien | DIPATUHI — biner di-hash; run resmi tanpa flag selain opsi bawaan; nol patch/LD_PRELOAD/injection |
| Integritas pengukuran | DIPATUHI — nol payload manipulasi; hasil run dibiarkan apa adanya (publish normal, genuine test; 2 run + 1 run -vvv, di node operator sendiri + 1 auto baseline) |
| Independensi provider | DIPATUHI — tidak ada fabrik/berlangganan baru |
| Dokumen terkunci / evaluator | DIPATUHI — evaluator tidak disentuh; CONTRACT/Constitution/keputusan operator tidak diubah |
| Kredensial | **DIPATUHI + TERVERIFIKASI**: pemindaian regex rahasia (`uaeg_`, `cfk_`, `github_pat_`, key-id `k-…`, alamat MCP, email) atas seluruh drafts/artifacts/scripts = **NOL HIT**; kredensial operator tidak pernah ditulis; Cloudflare/MCP tidak pernah dipakai sesi ini |
| Produksi fleet | DIPATUHI — nol mutasi VPS; probe node = GET tunggal per endpoint (read-only); MCP fleet tidak disentuh |

## 5. Verdict audit (§15.12)

Investigasi V52 **lengkap sesuai definisi mandat §15** untuk ruang lingkup yang dapat dijangkau secara sah dari sandbox + bukti warisan program: CLI (dua versi, statis penuh + runtime segar + rekonsiliasi), web client (bundle TODAY + kode + capture warisan + API live), reference server (lab dinamis penuh + koreksi katalog), matriks kontrol (dua klien), identitas (reproduksi segar), register hipotesis (warisan + baru), eksperimen (13 eksekusi sesi ini + 6 rekonsiliasi + NOT-RUN berargumentasi). Area yang tersisa UNKNOWN dan MATERIAL terhadap distribusi: hanya klien mobile/desktop (H52-08, BLOCKED) dan perilaku platform masa depan (watch) — keduanya di luar jangkauan teknis sesi ini dan **tidak mengubah** arah vonis karena keduanya adalah sisi yang TIDAK dikendalikan operator server. Tidak ditemukan klaim tanpa bukti pada deliverable final; dua typo draf diperbaiki; satu artefak (ss_samples) dikeluarkan karena berisiko noise.
