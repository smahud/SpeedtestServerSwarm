# V63 UL RESEARCH — PHASE 3 (2026-12-31)

Penelitian upload independen (Part 5). Tidak menyimpulkan dari DL. Basis:
spesifikasi lifecycle P01–P25 (V59), korpus V52/V53, **diferensial 5-kanal
fresh sesi ini**, dan **dua reproduksi runtime same-day**.

## 1. Reproduksi runtime same-day (UL-01)

Kedua sesi web official hari ini mengonfirmasi baseline:

- PINNED 20084867851: UL 10 POST `/upload` → **100% satu host** (VPS-1);
  server-side `upload_stats_done` lane ws `b=185.221.120` — rekonsiliasi eksak
  (104,07 Mbps × ~15 s).
- AUTO 20084909854: pada sesi yang DL-nya tersebar 4 endpoint, **UL 78/78
  POST ke SATU host** (pemenang PONG). Pola V53 E-D (146/146) identik.

**Fakta awal V63 Part 5.1 dipertahankan penuh** — tidak ada satu byte
perubahan perilaku.

## 2. Diferensial 5-kanal fresh (UL-02/UL-04; UL-03/UL-05 sejauh yang sah)

Lengkap: [evidence/v63-ul/UL_DIFFERENTIAL_2026-12-31.md](evidence/v63-ul/UL_DIFFERENTIAL_2026-12-31.md).

| Kanal | Hasil | Kondisi buka ulang |
|---|---|---|
| Web bundle (engine 3.1.3) | sha256 `3d1f6c24…` **byte-identik** pin V52; commit `b6ba2b05` ada; `upload.connectionStrategies` **ABSENT**; pin `this.server=this.servers[0]` ada | H52-02 TIDAK TERPENUHI |
| CLI config API | 200; nol kunci baru; seluruh kunci D5/W4 ABSENT; 75239 tetap terdaftar | TIDAK TERPENUHI |
| CLI artefak | 1.3.0=200; 1.3.1…2.0.0 + 3.6.0 semua 403 | TIDAK TERPENUHI (1.3.0.102 masih terbaru) |
| config-sdk web | 13-field pin utuh; 10 id sama; nol field referral/strategy | TIDAK TERPENUHI |
| Mobile sdk-router | `config/android` **401 pada batas API-key licensee** (tidak difabrikasi; dihentikan jujur); kanal publik nol vocabulary strategy | UNKNOWN/BLOCKED (jalur sah: perangkat/emulator operator — UL-03) |
| OoklaServer stable | byte-identik pin `ce180aa3…159` | TIDAK TERPENUHI |

## 3. Analisis lifecycle — di titik mana dua node dapat menjadi endpoint UL?

Dari spesifikasi P01–P25 (V59), tahap paling awal yang dapat melibatkan
lebih dari satu endpoint adalah **P02/P03: seleksi server client-owned**
(berbasis kandidat + PONG). Setelah itu (P04+) client ter-pin pada satu
endpoint hingga sesi berakhir (bukti runtime X1/X4/X5/X7; multi-A = placement/
failover saja). Konsekuensi per arsitektur yang tersedia:

1. **Client-native multi-endpoint UL (tanpa modifikasi client):** engine
   web 3.1.3 `upload` mewarisi `sampling` single-server (5 blok konfigurasi
   upload tanpa `connectionStrategies`; `upload-stats` WSS di-pin ke server
   yang sama — `serverId:this.server.id`). CLI: mesin multi-server ADA
   (RoundRobin/SingleServer/SameServer; `firstServerIndex`/`reconnectionStrategy`
   1.3.0) tetapi aktivasi = kunci konfigurasi platform (`suite.testStage.<stage>
   .connectionStrategies`) yang ABSENT live; `SameServerConnectionStrategy`
   reconnect-only lintas platform. Desktop: vocabulary upload-multi TIDAK ADA;
   live config.php nol strategi. Android: vocabulary terkaya (scope `speedtest`
   tingkat sesi) — payload live UNKNOWN di balik 401.
2. **Server-side kernel steering (C-3' untuk UL):** sah sebagai eksperimen
   intermediate — client tetap melihat satu VIP; ingress mengarahkan koneksi
   UL ke worker via tunnel; **tetapi half-duplex: transit inbound ingress
   = transit mandatory untuk seluruh payload UL remote** (C-3' §2; Part 5.3
   V63 melarang menjadikannya final). Pengukuran terpisah V63 wajib: ingress
   inbound vs tunnel vs worker-inbound; transit TIDAK dihitung sebagai
   kontribusi; tanpa double-counting antar-interface.
3. **Kandidat "direct-worker termination" untuk UL final:** membutuhkan
   koneksi UL milik worker secara NYATA. Pada TCP, koneksi ditentukan oleh
   alamat tujuan client (satu VIP) ⇒ tanpa perubahan client, worker hanya
   bisa menerima koneksi bila paket SYN benar-benar tiba di NIC worker —
   butuh fabrik shared-address (terlarang V30 §2) ATAU steering ingress
   (kembali ke transit). **Tidak ada mekanisme ketiga yang ditemukan pada
   client ter-pin hari ini** — konsisten dengan vonis V55 §0.7.

## 4. Temuan yang memperbaiki kapasitas bukti UL (dari eksperimen DL sesi ini)

- Lane `POST /upload` dan `GET /download` web keduanya menyertakan
  `?guid=<uuid-sesi>`; upload SUDAH teratribusi server-side (V45); **download
  kini juga (fix sesi ini)** — pasca-rilis, sesi web resmi dapat direkonsiliasi
  dua arah per-sesi dari akuntansi independen (prasyarat bukti UL-10/G3-B
  saat mekanisme multi-node UL kelak tersedia).
- Rekonfirmasi: UPLOAD_STATS ws lane (`withRemoteStats`, `maxMessageSizeBytes:1e7`,
  `durationSeconds:3` per blok) di-pin ke server yang sama dengan POST —
  tidak ada kanal stats lintas-server pada 3.1.3.

## 5. Status UL (jujur)

```text
UL_PASS_REAL     = NOT_VERIFIED (tidak berubah)
UL-01 reproduce  = PASS (2 sesi same-day)
UL-02 diferensial = PASS (5 kanal; semua kondisi buka ulang TIDAK terpenuhi)
UL-03 mobile     = BLOCKED (401 licensee; menunggu perangkat/emulator operator)
UL-04 web engine = VERIFIED UNCHANGED (bundle byte-identik)
UL-05 desktop/iOS = desktop config live UNCHANGED; iOS tetap butuh artefak sah
UL-06..UL-10    = menunggu mekanisme (tidak dieksekusi tanpa hipotesis sah baru)
```

**Tidak ada solusi palsu.** Dua jalur riset yang masih terbuka dijabarkan di
register hipotesis (R-UL-1 scope `speedtest` Android; R-UL-2 aktivasi
platform D5/web-masa-depan; R-UL-3 arsitektur final bebas-transit yang hanya
mungkin dengan perubahan sisi platform atau kelas node baru — tidak ada
yang dapat dieksekusi agent dari sisi server saja hari ini).
