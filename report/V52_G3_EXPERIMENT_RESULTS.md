# V52 — G3 Experiment Results (hasil eksperimen sesi ini + rekonsiliasi bukti runtime sebelumnya; tanpa klaim §0.7)

**Document ID:** SSC-V52-EXPRESULTS · **Tanggal:** 2026-12-27/28 · **Mandat:** V52 §7, §11, §15
**Semua artefak:** `report/evidence/v52-mandate/` (in-repo; manifest sha256 menyertai) · workspace penuh `work/v52/artifacts/`.

## 1. Hasil eksekusi sesi V52 (ringkas, berlabel)

| # | Eksperimen | Hasil inti | Label |
|---|---|---|---|
| 1 | Verifikasi pin biner (CLI 1.2.0 tarball+biner, CLI 1.3.0 fresh-dl, OoklaServer) | `5690596c…`/`31f1124c…`/`84645c4e…`/`f19e5ed2…` SEMUA cocok pin proyek | VERIFIED |
| 2 | Kanal artefak | 1.3.0 = 200 dari vantage ini; 1.3.1+ = 403 S3 AccessDenied; 1.3.0.102 tetap terbaru dipublikasikan; apps page konsisten | OBSERVED |
| 3 | Config API live (UA×7) | suite/app/servers terkonfirmasi; D5/D6/W4 SEMUA absent; `message` (priority warning/fatal) muncul untuk UA ber-versi; `saveTestResultUrl` present | OBSERVED |
| 4 | Sweep statis CLI (strings/objdump penuh) | kandidat control point sisi-server: config-programming (Ookla), message-priority, encrypted-hello fallback, admission/reconnect-same-server, capa-send-only; **nol** parser endpoint/alamat dari respons; url2/url3 nol hit | VERIFIED |
| 5 | Resolver limit 1.3.0 | `movl $0x1` @ `0x9634e` + gate override config; loop `jle 0x96fa8`; 1.2.0 (0x492420) TANPA bound | VERIFIED |
| 6 | Bundle web TODAY | `index-CdAqUtCa.js` (sha256 `3d1f6c24…`), engine 3.1.3 commit `b6ba2b05` — UNCHANGED vs 2026-11-26; default engine ter-VERIFIED; upload single-server (rantai kode 5 langkah); nol getResponseHeader; nol Location; corsToken hanya API Ookla; `clientAuth{token}+guid` BARU di config-sdk, diabaikan engine | VERIFIED |
| 7 | Probe API server list (3 endpoint) | 13 field (web)/7 field (CLI); nol url2/url3; node operator: **75239** LUMAJANG (`speedtest.lumajangnetworks.my.id:8080`, https_functional=1), **16143** AN . NET (`kudus.an-group.my.id:8080`, https_functional=1) | OBSERVED |
| 8 | Lab server referensi lokal | binary resmi jalan; manager/ward; 551 respons terkatalog TCP/TLS/HTTP/HTTPS/WS/UDP; 51-case prior ter-VERIFIED; koreksi: HSTS tidak pernah dikirim; minimal-500 = missing UA (bukan missing Host); INITPLOSS session-gate; PLOSS 2-field micro-shape; `DOWNLOAD` unparsable → stream ∞; prior "307 host-redirect" REFUTED sebagai perilaku reference | OBSERVED |
| 9 | RE-6 scan dinamis | 51 hit terklasifikasi: echo IP klien / refleksi Origin / allowlist `allowedDomains` / UUID instans. **NOL** address/Location/302/307/URL/endpoint | VERIFIED |
| 10 | Knob battery server | ports→to-ports crossdomain; allowedDomains→CSP/crossdomain; excludeDefaultDomains; userAgentFilterEnabled→500; host.id→SERVERID (koreksi X15); frameSizeLimit→RESET >5MiB; `maxConnections`/`openFirewall` BUKAN knob binary; denyInvalid no-effect pada shape diprobe | OBSERVED |
| 11 | Spot-check node operator (read-only) | `/hello?guid=<uuid>` 200 44B byte-identical reference; `guid=probe` → 400 kosong (parity validasi); `/capabilities` 200 43B byte-identical; `:443` refused (TLS multiplex 8080 — normal OoklaServer) | OBSERVED |
| 12 | **Run resmi CLI 1.3.0.102 `-s 75239` (genuine test, publish normal, single attempt + satu run `-vvv`)** | EXIT=0; server.ip=45.126.249.250 (satu A; pin trivial); `Ping 1..5` 65,77–66,30 ms; dl 726.117.749 B / 13,409 s (≈434 Mbps); ul 131.123.885 B / 10,309 s; loss 5,17%; `result.id f6166c36-…` == JWT `data.guid F6166C36-…` (UPPERCASE); SATU `Opening socket to '45.126.249.250'`; save ke results.speedtest.net 200 | OBSERVED |
| 13 | Run resmi CLI auto (baseline HK) | EXIT=0; terpilih 48446 GSL Networks HK; dl bandwidth 446.007.842 B/s; ul 124.954.189 B/s; pin 1 IP | OBSERVED |

## 2. Rekonsiliasi bukti runtime sebelumnya (diadopsi, tidak diulang, tanpa penurunan standar)

| Bukti lama | Status adopsi |
|---|---|
| S1/S2/S3 (pin-first, multi-A tidak merotasi; failover seleksi) | HOLDS; diperkuat statis 1.3.0 (limit-1) + REFINED untuk 1.2.0 (tanpa bound; runtime tetap pin) |
| B7/E3/E4/X1 (mid-sesi retry host sama → abort) | HOLDS (X-series runtime V45/V46) |
| V47 E1–E8 (identitas sesi; 3-token; case discipline) | REPRODUCED segar (trace `-vvv`) |
| V49 Phase-6 wire session fleet (hello/initploss, 13 DOWNLOAD lanes, 4 UPLOAD lanes, ploss merge) | HOLDS; konsisten lab V52 |
| E6h/E6i (multi-server dipaksa: DL menyebar, UL tetap primer) | HOLDS; kini didukung analisis web-engine yang menunjukkan struktur single-server upload adalah DESAIN, bukan kebetulan config |
| V50 gate (G1 PASS, G2 PASS, G3 FAIL, G4 PASS, G5 PASS, G6 NOT_VERIFIED) | TIDAK BERUBAH oleh sesi ini; tidak ada klaim §0.7 |

## 3. Verdict eksperimen terhadap syarat G3 (§11 V52, evaluator tidak disentuh)

| Syarat G3 | Status | Label |
|---|---|---|
| Satu klien resmi tak dimodifikasi | terpenuhi pada semua run | OBSERVED |
| Satu session UUID | terpenuhi (web: lintas 4 server; CLI: satu host) | OBSERVED |
| ≥2 VPS fisik untuk **Download** (per sesi) | **HANYA web-auto**: tersedia secara client-native bila ≥2 node operator masuk pool 4 teratas; belum pernah terjadi dengan node hari ini (2 node beda kota) | CLIENT_SUPPORTED; REALISASI = HYPOTHESIS (H52-10, keputusan operator) |
| ≥2 VPS fisik untuk **Upload** (per sesi) | **TIDAK TERSEDIA** pada klien ter-pin manapun (kode web 3.1.3; CLI single-endpoint) | REJECTED (kode) |
| Payload langsung (tanpa relay) | terpenuhi pada seluruh jalur yang diuji | VERIFIED |
| Atribusi per node | tersedia (per-UUID/per-serverId; reproduksi segar) | VERIFIED |
| Kombinasi 01/12/02/012 + evaluator PASS | **TIDAK DAPAT DIBENTUK** — evaluator tidak dijalankan; tidak ada klaim | NOT-RUN (jujur) |

## 4. Perubahan pada pemahaman (dibanding V50)

1. RE-6 naik kelas: statis dua-sisi → **dinamis 551-record** + parser absen tiga klien (CLI×2, web).
2. Verdict upload web naik kelas: teramati runtime → **VERIFIED level baris kode** (struktur config + class + pin).
3. Dua permukaan platform BARU terdokumentasi: `message.text/priority` (kanal pesan versi Ookla; kosakata `fatal` di biner) dan `clientAuth{token}+guid` di config-sdk (diabaikan 3.1.3; sinyal engine baru akan mengonsumsinya).
4. Koreksi katalog: HSTS tidak pernah dikirim reference; minimal-500 karena missing UA; `host.id` → SERVERID terlihat klien; "307 host-redirect" lama bukan perilaku reference.
5. `single.speedtest.net` mode koneksi tunggal terdokumentasi (permukaan resmi multi/single milik platform).
