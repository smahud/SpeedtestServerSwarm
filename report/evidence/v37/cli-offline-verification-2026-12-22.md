# V37 — Verifikasi offline CLI resmi & permukaan versi terbaru (22 Desember 2026)

Mandat V37 §3.1: "Verifikasi versi, platform, asal dan SHA-256… Periksa
1.3.0.102 dan versi resmi terbaru yang tersedia secara terpisah.
Pertahankan acuan lama untuk reproduksi."

Metode: unduhan **hanya dari kanal resmi Ookla**
(`install.speedtest.net`), verifikasi sha256, dan pemeriksaan metadata
(`--version`: cetak versi lalu keluar — tanpa sesi, tanpa jaringan,
tanpa pengukuran). **Nol peluncuran client resmi** untuk pengukuran
(AUD-36/44 tetap dipegang; insiden publikasi tidak diulang).

## 1. CLI 1.2.0.84 (acuan lama — dipertahankan untuk reproduksi)

- Sumber: `https://install.speedtest.net/app/cli/ookla-speedtest-1.2.0-linux-x86_64.tgz`
  (diunduh 2026-12-22 ~01:15Z, 1.106.829 B, HTTP 200).
- Biner `speedtest` (2.613.400 B):
  **sha256 `31f1124c5ab8acdae6b9fe1741e704df420f9f2e7d429679fabe62075453c051`**
  — **identik dengan pin** yang dipakai seluruh bukti historis B1–B14 /
  E0–E6i / S1–S4 / AUD-43.
- Kesimpulan: pasangan acuan lama tetap tersedia dan tidak berubah pada
  kanal resmi.

## 2. CLI 1.3.0.102

- Sumber: `https://install.speedtest.net/app/cli/ookla-speedtest-1.3.0-linux-x86_64.tgz`
  (1.013.225 B, HTTP 200).
- Biner `speedtest` (2.137.408 B):
  sha256 `84645c4e3daa44787ede1dc8225abcbbbc71b42703634a1dea3bf1bf1b63442f`
  — **identik dengan digest yang tercatat pada bukti primer V34**
  (`report/evidence/v34/aud43-endpoint-decision-sources.md` §4).
- `--version` (metadata saja): "Speedtest by Ookla 1.3.0.102
  (bcc05cbb15) Linux/x86_64-linux-musl" — cocok dengan build id V34.

## 3. Versi resmi TERBARU yang tersedia (diperiksa terpisah, 2026-12-22)

Probe kanal resmi `install.speedtest.net/app/cli/ookla-speedtest-<ver>-linux-x86_64.tgz`:

| Versi diuji | Hasil |
|---|---|
| 1.3.0 | 200 (tersedia) |
| 1.3.1 | 403 (tidak dipublikasikan) |
| 1.3.2 | 403 |
| 1.4.0 | 403 |
| 1.4.1 | 403 |
| 1.2.1 | 403 |

**Kesimpulan: 1.3.0.102 tetap versi CLI linux-x86_64 terbaru pada kanal
resmi per 2026-12-22** — konsisten dengan temuan V34 (1.4.0/1.3.1 tidak
ada). Tidak ada sumber bukti material baru (versi/protokol/config
platform) sejak V34; syarat pembukaan ulang register (bukti material
baru) BELUM terpenuhi.

## 4. Implikasi terhadap pertanyaan penentu §3 (status, tidak diubah tanpa bukti baru)

| Pertanyaan V37 §3 | Status |
|---|---|
| Q1: CLI resmi + pilihan eksplisit 75239 dapatkah mempertahankan transfer UL langsung ke alamat worker kedua sambil mengakui keduanya dalam satu hasil? | **TIDAK** untuk kombinasi teruji (CLI 1.2.0.84 + 1.3.0.102 Linux x86_64, protokol 2.11.5.2): UL 100% ke endpoint ter-pin (B3/S1–S2/E6h-i; rantai keputusan 7 mata rantai aud43; register R1–R5/SAED tertutup). Tidak ada perubahan versi baru → tidak ada alasan mengulang eksperimen negatif lama tanpa perubahan material (mandat §3.3). |
| Q2: Dapatkah swarm menentukan worker melalui kemampuan resmi yang dipahami client, termasuk saat primer tidak membawa payload? | **TIDAK ADA jalur terbukti** pada kombinasi teruji: tidak ada field referral alamat pada protokol (B9/RE-6); multi-A tidak round-robin (B4); multi-server engine dikendalikan konfigurasi client, bukan server (B12). |
| Q3: Apakah jumlah tujuan aktif dan volume per arah cukup untuk seluruh worker? | Terikat hasil Q1/Q2: dengan satu endpoint ter-pin per sesi, jumlah tujuan aktif = 1 → TIDAK cukup untuk N worker wajib. Bukti fisik baris 01/12/02/012 tetap BLOCKED (AUD-36/44: tanpa mode nonpublishing resmi, peluncuran client dilarang). |

## 5. Batas kejujuran

- Ini verifikasi OFFLINE (unduhan + digest + metadata). Tidak ada sesi
  pengukuran, tidak ada kontak ke server uji, tidak ada publikasi.
- Rekam-jepret versi hanya untuk arsitektur linux-x86_64; versi/platform
  lain (mis. macOS/Windows/mobile) bukan jalur pembuktian mandat (hasil
  platform lain hanya membuka hipotesis yang harus diuji ulang pada CLI
  wajib — mandat §3.3).
- Pantauan permukaan baru (config live resmi / protokol acuan >
  2.11.5.2) tetap item pasif berkelanjutan; draft pertanyaan vendor
  V35 §8 tetap TIDAK DIKIRIM tanpa mandat operator.
