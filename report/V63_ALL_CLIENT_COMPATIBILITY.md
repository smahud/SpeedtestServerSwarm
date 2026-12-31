# V63 ALL-CLIENT COMPATIBILITY MATRIX — PHASE 4 (2026-12-31)

Matriks kompatibilitas implementasi terhadap DL reference (C-3' node-controlled
DSR) + native web RR, dan status UL, per client official. Dasar: korpus
RE V34–V53 + probe fresh V63. Label: PASS/FAIL/UNKNOWN + kelas bukti
(PASS_LAB / PASS_REAL / NOT_VERIFIED / BLOCKED_EXTERNAL).

## Matriks

| Client (versi ter-pin) | DL C-3' compat | DL native web-RR | UL multi-node | Prioritas |
|---|---|---|---|---|
| **CLI 1.3.0.102** (sha `84645c4e…`) + 1.2.0.84 (`31f1124c…`) | **PASS_LAB** (dsr-lab: sesi official penuh melalui tunnel+DSR; kombinasi 01/12/02/012; koordinator payload-free; DL zero-transit; rollback) — real-fleet BLOCKED_EXTERNAL (edge) | n/a (bukan engine web) | Mesin ADA, platform-GATED (kunci D5 ABSENT — probe same-day); SameServer reconnect-only | P0 |
| **Web 3.1.3** (commit `b6ba2b05`, bundle `3d1f6c24…`) | Compat struktur: satu host:port VIP; koneksi HTTPS/WS per-connection ⇒ steering kernel tidak melihat perbedaan protokol. **NOT_VERIFIED pada C-3'** (belum ada uji tunnel+DSR real dengan web — menunggu pasangan viable; lab dsr-lab memakai CLI). Perhatian: engine XHR `/download` + WSS — keduanya TCP per-connection ⇒ aman untuk DSR per-connection. | **PASS_REAL** (V53 E-D + reproduksi same-day 2 mode; numServers:4; pin manual = single-server) | **REJECTED pada 3.1.3** (code+runtime; bundle byte-identik same-day); watch H52-02 | P1 |
| **Android 7.1.6** (SharedSuite, APK Ookla-signed `8ef7ab13…`) | Vocabulary endpoint-resolution ADA (`resolveEndpoint*`, `DisableAAAA`, `serverFallback`) — perilaku runtime terhadap VIP tunggal NOT-TESTED (butuh perangkat/emulator operator) | n/a (bukan web) | **UNKNOWN** — scope `speedtest` ADA di vocabulary; payload live 401 licensee (BLOCKED) | P1 |
| **iOS 7.1.4** (id300704847) | NOT-TESTED (artefak IPA sah butuh Apple ID operator; jalur terdokumentasi) | n/a | NOT-TESTED (keluarga SharedSuite ter-inferensi; bukan bukti) | P1 |
| **Windows/Desktop 1.15** (`libooklasuite.dll` build 2026-04-17) | Vocabulary resolve-endpoint ADA; config.php live nol strategi; runtime NOT-TESTED | n/a | Vocabulary upload-multi TIDAK ADA; live config single-server | P2 |
| **Client lain** | Diferensial per-rilis (disiplin watch) | — | Diferensial per-rilis | P2 |

## Bukti per baris (ringkas)

- **CLI**: 20 biner / 12 platform (V53) — mesin multi-server universal,
  vocabulary 1.3.0 (`firstServerIndex`/`reconnectionStrategy`); dial limit-1
  struktural (0x9634e); koneksi measurement = satu endpoint per sesi
  (X-series runtime). dsr-lab = bukti PASS_LAB C-3'. F04/akuntansi per-sesi
  terverifikasi end-to-end (V47: unattributed=0).
- **Web**: same-day dua mode (pinned=single-server total 60/60; auto=4-endpoint
  DL 3,41 GB, UL single 78/78). Gap atribusi DL web ditemukan dan fixed
  in-code (bukti per-sesi pasca-rilis). Batas: pool platform-controlled;
  ko-okurensi node operator NOT_RECORDED (R1).
- **Android**: hanya x86_64 ABI tersapu V53; `sdk/v1/config` 401 — payload
  plan tetap satu-satunya permukaan UL yang belum teramati dari mana pun.
- **iOS**: listing 7.1.4 (2026-12-08); release notes 6.2.0→7.1.4 nol
  multiple-server; VPN sunset 7.0.0 = preseden gating server-side.
- **Desktop**: MSI resmi `speedtestbyookla_x64.msi` (install.speedtest.net);
  config.php XML live `enableServerUploadMeasurement=true`, nol strategi;
  fallback embed proId=101 era Seattle.

## Yang TIDAK diklaim

- Tidak ada klaim dukungan universal dari keberhasilan CLI.
- Baris NOT-TESTED tidak dinaikkan tanpa artefak + runtime resmi yang sah
  (AUD-36/44 tetap mengikat: launch client hanya nonpublishing yang
  diratifikasi atau sesi publish normal yang tidak merusak apapun).
- Seluruh baris mengikuti protokol official tanpa modifikasi client
  (Part 3.1 utuh).

## Pekerjaan berikutnya per client

1. CLI: pasangan viable → DL-05 real (12 kriteria Part 4.7).
2. Web: pasca-rilis fix atribusi → sesi web auto dari vantage baru (ko-okurensi
   terukur); uji C-3' web setelah pasangan viable.
3. Android/iOS: artefak + observasi runtime operator (queue operator).
4. Desktop: runtime uji ketika lingkungan Windows sah tersedia.
