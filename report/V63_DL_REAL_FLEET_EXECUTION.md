# V63 DL REAL-FLEET EXECUTION — PHASE 2 (2026-12-31)

Eksekusi jalur real-fleet yang tersedia secara sah pada fleet 3-node hari
ini, plus perbaikan produk yang ditemukan langsung oleh eksperimen.
Target mandat: `DL_PASS_REAL`. Hasil jujur: **tetap BLOCKED_EXTERNAL untuk
C-3' DSR lintas node** (matriks edge V62-s2 berdiri), tetapi sesi ini
menghasilkan (a) reproduksi same-day Reference A dua mode dengan bukti
server-side, (b) **penutupan gap atribusi per-sesi lane download web** di
kode, (c) konfirmasi nol-regresi baseline solo.

## 1. Eksperimen ko-okurensi Reference A (dua sesi official, same-day)

Lengkap di [evidence/v63-dl/README.md](evidence/v63-dl/README.md). Ringkas:

| | PINNED (20084867851) | AUTO (20084909854) |
|---|---|---|
| Mode | manual: LUMAJANG NETWORKS 75239 | otomatis (HK pool) |
| DL | 24 GET `/download` ≈ 628 MB → **100% VPS-1** | 103 GET → **4 endpoint HK** 3,41 GB (RR native; nol ke node operator) |
| UL | 10 POST → 100% VPS-1 (185.221.120 B, `upload_stats_done` ws) | 78 POST → 100% gslnetworks (pemenang PONG) |
| Server-side node operator | VPS-1: upload teratribusi; **download NOL event** (gap §3); VPS-2: nol | VPS-1 & VPS-2: **NOL event** GUID (terverifikasi) |
| Hasil | valid, dipublikasikan | valid, dipublikasikan |

Konfirmasi perilaku: **pin manual = single-server total** (label tombol
"connection type multi single-server"; 60/60 request ke node pinned) —
distribusi RR hanya pada sesi auto. Ko-okurensi 2 node operator dalam satu
pool: NOT_RECORDED (jarak metro; prasyarat R1).

## 2. Bukti baru yang mengikat DL-05 (prasyarat pasangan viable)

Tidak ada perubahan kondisi edge: VPS-1 edge RST-kill inbound (Q-V61-1) +
uRPF egress (V62-s2); VPS-0 conntrack rewrite; VPS-2 egress-kuat namun
sendirian. Pengujian C-3' dua-node pada sesi official **tidak dieksekusi**
— menjalankannya akan menghasilkan sesi yang dipastikan dibunuh edge
(RST ~60 ms) dan tidak membuktikan apa pun di luar matriks yang sudah
terkarakterisasi penuh; mandate Part 9 melarang percobaan bypass. **Tidak ada
penurunan kriteria.** Prasyarat tetap: satu host kelas egress-permisif
(kelas VPSxxx — Q-V54-2; keputusan operator).

## 3. TEMUNAN PRODUK BARU — gap atribusi lane download web (fixed)

- **Temuan live:** ~628 MB GET `/download` pada sesi pinned meninggalkan NOL
  akuntansi per-sesi, padahal engine web menyertakan `?guid=<uuid-sesi>` pada
  SETIAP request download (bukti: network log; `?size=25000000&guid=b0792ca3-…`).
  Lane upload sudah memanfaatkan `?guid=` (V45 UploadAttributer); lane
  download TIDAK — `serveDownloadEndpoint` tidak menerima registry.
- **Konsekuensi tanpa fix:** sesi web TIDAK dapat memenuhi standar bukti V63
  Part 13 ("per-node actual DL bytes dari measurement accounting independen")
  — DownloadSummaries/F04 census buta terhadap lane XHR; generalisasi DL ke
  Web (DL-07) akan tertutup pada tahap bukti.
- **Fix (sesi ini):** `internal/httpapi` Opts baru `DownloadSessions`
  (antarmuka `DownloadAttributer` → `native.UploadSessionRegistry.AddBytes`
  — registry yang sama dengan lane NetGauge/WS, preseden V47); atribusi =
  byte YANG BENAR-BENAR ditulis (jalur interrupted pun tercatat); guid wajib
  UUID-shaped; **respons byte-identik dengan/tanpa guid** (murni observability;
  bentuk guid-400 paritas hanya milik keluarga upload per diferensial V24).
  Wiring `cmd/speedtestserver/main.go` (registry bersama native server).
  Regresi: `download_attrib_test.go` (atribusi-eksak; negative guid
  hilang/cacat/registry-nil). Suite httpapi+native+wgtunnel hijau; race hijau;
  suite penuh rc=0.
- **Status:** FIXED in-code (menunggu kendaraan rilis berikutnya untuk live —
  disiplin: tidak deploy eksperimental tanpa backup/rollback/otorisasi).

## 4. Konfirmasi nol-regresi layanan (selama eksperimen)

Endpoint 75239 melayani kedua sesi official sampai tuntas (EXIT publish
normal, listing tetap `host_functional:1` pasca-eksperimen, daemon tidak
di-restart, nol perubahan konfigurasi host). Watch cycle 02:12Z QUIET;
listing 16143 tetap.

## 5. Status akhir Phase 2 (jujur)

```text
DL_PASS_REAL = BLOCKED_EXTERNAL  (C-3' lintas node; prasyarat host VPSxxx-kelas)
DL_WEB_REFERENCE_A = PASS_REAL (mekanisme platform, multi-identitas — bukan klaim G3)
DL_WEB_SESSION_ATTRIBUTION = FIXED in-code (bukti per-sesi web kini mungkin pasca-rilis)
DL-01 REPRODUCE = PASS (CI same-day hijau pada HEAD eksak)
```

Bukti yang menunggu operator: pasangan target/worker viable (VPSxxx) untuk
menjalankan DL-05..DL-06 sesuai 12 acceptance criteria V63 Part 4.7.
