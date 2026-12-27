# V53 — Upload Distribution Analysis (analisis distribusi upload)

**Document ID:** SSC-V53-UL · **Tanggal:** 2026-12-28 · **Mandat:** §2 G3-A arah upload, §5 A5 (diinvestigasi independen dari download)

## 1. Vonis untuk klien ter-pin: REJECTED (kode + runtime)

1. **Web 3.1.3 — rantai kode 5-langkah (VERIFIED ulang pada bundle TODAY yang byte-identik):** section upload tanpa `connectionStrategies` → mewarisi `sampling` single-server → `numServers:1` → **`this.server = this.servers[0]`** → Spec `upload-stats` (WSS/XHR) dibuat ke server yang sama; mode manual memaksa single untuk semua stage. **Konfirmasi runtime segar (E-D):** seluruh 146 request POST /upload dari satu sesi multi-server → **SATU host** (pemenang latensi, 203.185.10.2). Tidak ada satu byte upload yang pergi ke server lain. (E-E: single.speedtest.net konsisten by-design.)
2. **CLI 1.2.0/1.3.0 — mesin dipaksa pun upload tetap primer** (V52 E6h/E6i; matriks V53: tidak ada string upload-multi-endpoint baru pada 20 biner; `SameServerConnectionStrategy` reconnect-only berdiri lintas platform).
3. **Desktop `libooklasuite.dll` — vocabulary upload multi TIDAK ADA** (single default; tidak ada key upload-strategy yang ditemukan; runtime NOT-TESTED).
4. **Android SharedSuite — UNKNOWN (satu-satunya celah yang belum bisa ditutup dari sandbox):** scope strategy `speedtest` (tingkat sesi) ADA di vocabulary; apakah plan config live mengandung strategi upload multi-server = UNKNOWN sampai payload `sdk/v1/config` teramati dari perangkat resmi. TIDAK diklaim lebih.

## 2. Mengapa upload berbeda secara struktural dari download di web engine

- Download = banyak koneksi paralel dari pool → strategi per-server round-robin MURAH diimplementasikan (tiap koneksi XHR GET dapat dilayani siapa pun).
- Upload = satu server tujuan dengan N koneksi POST + kanal `upload-stats` (remote stats WSS) yang DIPIN ke server yang sama (`serverId:this.server.id, host:this.server.hostname`); hasil upload dihitung dari progress events request itu — desain identitas upload adalah SATU server per sesi. (VERIFIED-kode; konsekuensi arsitektural INFERRED.)

## 3. Kondisi reopening (dipertahankan dari V52 + diperluas)

1. Bundle web baru membawa `upload.connectionStrategies` pada surface resmi (P0 watch: bundle hash + grep).
2. Platform mengirim strategi multi-server pada plan mobile/desktop yang mencakup arah upload (P0 watch: kontrak sdk-api-router + config.php; trigger versi baru).
3. Klien generasi baru dengan mekanisme referral (RE-6 berubah) — belum ada permukaannya.
Upload multi-node TIDAK mungkin lewat: relay (terlarang), multi-A (DIBANTAH E-A/E-B2 untuk web; pin-first CLI), redirect (REJECTED V52), modifikasi klien (terlarang).

## 4. Konsekuensi untuk G3

- Kombinasi G3 mandatori "download + upload keduanya multi-node satu sesi" tetap TIDAK dapat dibentuk pada klien ter-pin → **G3 (dua arah) FAIL**, konsisten V45/V46/V50/V52. Evaluator tidak disentuh.
- Yang BERUBAH dari V53: kandidat reopening terbaik kini TERUKUR — vocabulary mobile (scope `speedtest`) + preseden remote-gating (v7.0.0 VPN) menjadikan payload config mobile pertanyaan kunci berikutnya; watch P0 diperluas untuk menjawabnya tanpa tindakan operator.
