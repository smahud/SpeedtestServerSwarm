# V52 — Final Technical Verdict (vonis teknis final mandat V52)

**Document ID:** SSC-V52-VERDICT · **Tanggal:** 2026-12-27/28
**Objek vonis:** seluruh control point sisi-server pada klien resmi Ookla (CLI 1.2.0.84 / 1.3.0.102 Linux x86_64; web speedtestJsEngine 3.1.3 commit b6ba2b05) terhadap reference OoklaServer 2.11.5.2 dan fleet native operator.
**Label dasar:** seluruh klaim kunci OBSERVED/VERIFIED; batas vonis dinyatakan eksplisit.

---

## A. Technical discovery (hasil A mandat §20)

1. **Rantai penutupan V47–V50 BERTAHAN dan kini diperkuat dua sisi:**
   - RE-6 ("tidak ada respons server yang membawa alamat") naik kelas dari statis menjadi **dinamis**: 551 respons / 150.482 byte dari binary resmi di lab lokal — TCP/TLS/HTTP/HTTPS/WS/UDP — nol field alamat/endpoint/URL/Location/302/307. Satu-satunya "address" adalah echo IP klien, refleksi Origin CORS, allowlist domain operator sendiri di CSP/crossdomain, dan UUID instans (SERVERID) yang kini terbukti bisa di-override `OoklaServer.host.id` (koreksi X15).
   - Sisi klien tertutup paralel: nol parser endpoint di CLI 1.2.0 + 1.3.0 (grep programatik atas strings+disasm; url2/url3/host2/alternate/candidates = nol hit), dan nol `getResponseHeader`/`Location` di engine web 3.1.3.
   - Resolver 1.3.0 pin-first terverifikasi ulang hingga instruksi eksak (`movl $0x1` @ `0x9634e`, override hanya via objek config internal); temuan REFINED: 1.2.0 tidak memiliki bound tersebut (runtime tetap pin-first — S1/S2).
   - Kanal artefak: 1.3.0.102 tetap versi terakhir yang dipublikasikan (dari vantage ini berhasil diunduh segar; 1.3.1+ = 403).
2. **Upload web client multi-server: REJECTED pada level baris kode** (bukan lagi hanya teramati runtime): section upload tanpa `connectionStrategies` → inherit `sampling` single-server → `numServers:1` → `this.server=this.servers[0]` → koneksi `upload-stats` dibuat ke server yang sama; mode manual memaksa single-server untuk semua stage. Tanpa modifikasi klien, upload TIDAK dapat multi-node pada engine 3.1.3.
3. **Download web client multi-server: SATU-SATUNYA mekanisme multi-endpoint yang hidup** pada klien resmi mana pun: mode auto, default ON, round-robin 4 server terdekat, SATU session GUID ke semua host (reproduksi runtime: `260ca42b…` lintas 3–4 host), atribusi byte per `serverId` di payload hasil, tanpa relay, tanpa DNS steering, tanpa modifikasi. Ini properti CLIENT (pool = daftar resmi Ookla), bukan mekanisme yang dapat dipicu oleh server pengukuran; identitas logis TIDAK tunggal (klien melihat beberapa server); dan TIDAK meliputi upload.
4. **Dua permukaan platform baru terdokumentasi:** (i) kanal pesan versi di config API (`message.text`/`message.priority` dengan kosakata `warning`/`fatal` yang memang diparse kedua biner CLI — sinyal deprecasi "minimum version supported is 3.6.0" teramati live; semantik `fatal` NOT-TESTED); (ii) field `clientAuth{token JWT}` + `guid` kini muncul di config-sdk web namun DIABAIKAN engine 3.1.3 — preseden kuat bahwa engine berikutnya dapat mengonsumsinya (WATCH).
5. **Koreksi katalog reference** (nilai paritas): HSTS tidak pernah dikirim; minimal-500 dipicu missing User-Agent (bukan missing Host); `INITPLOSS` session-gated; `PLOSS 0` micro-shape; `DOWNLOAD` unparsable = stream tak terbatas; "307 host-redirect" historis BUKAN perilaku reference (milik reimplementation legacy); `maxConnections`/`openFirewall` bukan knob binary; `userAgentFilterEnabled`/`allowedDomains`/`host.id`/`frameSizeLimit` = knob client-visible yang sah.
6. **Node operator (fleet Go native) ter-verifikasi segar:** `/hello` + `/capabilities` byte-identical vs reference; validasi guid paritas; satu sesi penuh klien resmi 1.3.0.102 `-s 75239` EXIT=0 (dl 726.117.749 B / 13,4 s; ul 131.123.885 B; latency 65,9 ms; loss 5,17%) dengan `result.id == JWT data.guid` — model identitas V47 reproduksi prima.

## B. Implementable architecture (hasil B mandat §20)

- **Pola A/B/C/E (delegasi endpoint / alokasi worker / control+data / identity delegation): REJECTED untuk klien ter-pin hari ini** — tidak ada kanal protokol maupun parser klien; SAED tetap INVESTIGATION tergagal gerbang R1–R5, dan V52 menutup gerbang itu lebih rapat (dinamis + tiga klien). Tidak ada implementasi delegasi yang sah; memaksakan = pelanggaran batasan.
- **Pola D (multi-endpoint session):** hidup HANYA untuk arah download pada web client, kendali penuh di client, pool dari daftar resmi — bukan delegasi; tidak membentuk "VPS-1 sebagai identitas logis yang dilayani banyak node" (§1.1 TIDAK terpenuhi oleh jalur ini).
- **Pola F:** CLI multi-server engine ada (1.2.0 "experimental", 1.3.0 + scope reconnect + `failed-exceeds-scaled`) namun default OFF dan hanya dapat dinyalakan oleh config Ookla (D5 — absent lagi hari ini); web = ON untuk DL, OFF untuk UL (struktur).
- **Arsitektur yang diimplementasikan & dipertahankan:** swarm kontrak §0 (Controller VPS-0 + native nodes + Guest Worker), zero-relay, admission/health paritas, atribusi per-UUID — ditambah instrumentasi watch-cycle otomatis (P0) dan checklist paritas koreksi (P1/P2) pada rencana implementasi V52. Jalur pertumbuhan node baru tetap registrasi-resmi per node.
- **Jalan menuju G3 penuh** tinggal tiga, semuanya di luar kendali agent: (1) platform menyalakan D5/engine baru (download DAN upload multi-server resmi); (2) klien generasi baru dengan mekanisme referral; (3) keputusan operator atas pembatasan (mis. disposisi V30, multi-registrasi DL-web). Watch P0 + differential hari-rilis adalah satu-satunya tindakan engineering yang sah untuk menunggunya.

## C. Vonis G3 (§11 mandat; evaluator resmi tidak disentuh, tidak dijalankan)

- Kombinasi `01` / `12` / `02` / `012` **TIDAK dapat dibentuk** pada klien ter-pin: arah Upload tidak memiliki jalur multi-node pada CLI maupun web (VERIFIED kode + runtime), sehingga syarat "≥2 physical VPS untuk Upload" TIDAK terpenuhi, dan tidak ada mekanisme delegasi untuk mengubahnya.
- Bagian Download multi-node per sesi tersedia HANYA via web-auto dengan syarat pool kandidat berisi ≥2 node operator (H52-10 — keputusan registrasi operator; hari ini 2 node operator berbeda kota).
- **Tidak ada klaim PASS; G3 tetap FAIL** (konsisten gate V50); tidak ada lowering threshold; tidak ada klien pengganti.

## D. Jawaban langsung perintah final operator (§21)

- "Jangan berhenti di V48/DNS/initial connection": investigasi menjangkau SELURUH lifecycle dua keluarga klien + reference server + tiga API platform + lab dinamis; hasil tetap: satu-satunya mekanisme multi-endpoint yang didukung klien = round-robin download web (client-side), yang tidak memenuhi framing identitas-logis-tunggal dan tidak menyentuh upload.
- "Jangan mengarang mekanisme": tidak ada field/protokol yang diimprovisasi; semua klaim berlabel; koreksi justru dilakukan terhadap dua klaim lama (X15, 307-redirect).
- "Buktikan, bangun, validasi": dibuktikan (dinamis + statis + runtime); yang dapat dibangun secara sah = instrumentasi watch + paritas koreksi (P0–P2); validasi fleet terhadap node fisik = milik operator (fleet run / VPSxxx tetap LOCKED).
- Batas vonis yang eksplisit: klien mobile/desktop resmi TIDAK tercakup (BLOCKED — tanpa kanal artefak sah di lingkungan ini); lintas-platform CLI tidak diaudit ulang; vonis terikat pada klien ter-pin di atas. Bila platform merilis klien/engine baru, prosedur differential hari-rilis wajib dijalankan sebelum vonis diperbarui.

## E. Lampiran status label (disiplin §18)

VERIFIED (primer diulang): pin biner ×4; resolver 0x9634e; upload-single-server kode; RE-6 dinamis; 13-field API; identitas sesi. OBSERVED: config live + message channel; bundle TODAY unchanged; node spot-check; sesi resmi `-s 75239`; kanal artefak. INFERRED: implikasi arsitektural (semua diberi tanda). NOT-TESTED: fatal semantics; single.speedtest.net runtime; live TLS-terminated capture. BLOCKED: mobile/desktop. UNKNOWN: perilaku platform masa depan (watch). REJECTED: relay, modifikasi klien, DNS steering, SAED-implementation, upload multi-server (3.1.3).
