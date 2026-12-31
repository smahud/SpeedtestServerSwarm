# V63 UL HYPOTHESIS REGISTER (2026-12-31)

Register hipotesis UL — status, bukti, dan kondisi buka ulang. Label mengikuti
standar bukti V63 Part 13. Semua klaim dibuktikan atau ditandai; tidak ada
UNKNOWN yang dinaikkan tanpa bukti baru.

## Register aktif

| ID | Hipotesis | Status | Bukti / kondisi buka ulang |
|---|---|---|---|
| R-UL-1 | Payload `sdk/v1/config` Android (scope `speedtest`) mengaktifkan strategi multi-server tingkat sesi yang mencakup upload | **UNKNOWN (BLOCKED)** | Vocabulary SharedSuite ADA (V53: `connectionStrategies`, scope `connect/reconnect/lookup/speedtest`, `firstServerIndex`, `round-robin`); payload live tertutup 401 API-key licensee (probe 2026-12-31, tidak difabrikasi). Jalur sah satu-satunya: observasi dari perangkat/emulator operator (UL-03). Preseden gating sisi-server: iOS 7.0.0 VPN remotely-disabled (H53-08). |
| R-UL-2 | Platform mengirim `suite.testStage.<stage>.connectionStrategies` untuk CLI / plan mobile / `upload.connectionStrategies` web baru | **NOT_MET (semua kanal)** | Diferensial 5-kanal 2026-12-31: CLI config nol kunci D5; bundle byte-identik (upload.connectionStrategies ABSENT); artefak 1.3.1+ belum dipublikasikan; desktop config.php nol strategi. Watch P0 tetap berjalan (tools/v53-watch.sh + probe manual). |
| R-UL-3 | Arsitektur final UL bebas transit-mandatory pada client ter-pin | **NOT_FOUND (ruang lingkup teruji)** | TCP: tujuan koneksi = alamat yang dilihat client (satu VIP) ⇒ worker-termination nyata menuntut fabrik shared-address (V30 §2 TERTUTUP) atau steering ingress (transit, non-final). Tidak ada mekanisme ketiga pada client ter-pin (V55 §0.7; rekonfirmasi V63). Terbuka HANYA via: (a) perubahan sisi platform (R-UL-2), (b) kelas node dengan kemampuan jaringan yang belum ada di fleet, atau (c) keputusan operator atas bentuk intermediate C-3' half-duplex yang DINYATAKAN eksplisit bukan final. |
| R-UL-4 | C-3' half-duplex sebagai eksperimen intermediate UL | **CANDIDATE (lab-proven DL; UL-transit belum diukur real)** | Lab membuktikan tunnel+DSR; pilot V61 PASS_INFRA steering. Real-fleet UL transit ingress belum dieksekusi (butuh pasangan viable — prasyarat sama dengan DL). Wajib jika dieksekusi: akuntansi terpisah ingress-inbound / ingress-tunnel / worker-inbound; transit tidak dihitung sebagai kontribusi worker; tanpa double-count; laporan eksplisit asimetri. |
| R-UL-5 | Multi-A / failover / delay-race / family-split untuk UL per-sesi | **DISPROVEN/REJECTED (class)** | X1/X4/X5/X7 (V45–V55b): pin-first 24/24; refusal/timeout membatalkan sesi; delay hanya menurunkan throughput; family-split men-pin satu family. Berlaku dua arah (UL sama lane TCP). Tidak diulang tanpa hipotesis baru. |
| R-UL-6 | Upload web multi-server via bundle baru | **REJECTED (bundle saat ini)**; watch aktif | 3.1.3: 5 blok upload tanpa strategi; `this.server=this.servers[0]`; `upload-stats` WSS di-pin server sama. Buka ulang: bundle resmi baru membawa `upload.connectionStrategies` (H52-02). |

## Register tertutup (tidak dibuka ulang tanpa material-evidence source baru)

- Endpoint referral server→client (R1–R5): TECHNICAL NO-GO (register V55).
- Redirect/302 pada jalur ukur: NO-GO (forensik V23/V52).
- PONG-latency steering: REJECTED (AUD-35, mandate V34).
- Payload relay bentuk apa pun: DILARANG absolut (Part 3.2; tetap berlaku).

## Disiplin

- Threshold evaluator UL tidak berubah (floor 1 MB per role; 12 kriteria
  Part 5.5). Tidak ada PASS yang diklaim untuk hipotesis mana pun.
- Setiap eksperimen UL berikutnya wajib: bukti per-node dari akuntansi
  independen, UPLOAD_STATS koheren, loss channel utuh, rekonsiliasi byte,
  tanpa double-count, tanpa transit-dikontribusikan.
