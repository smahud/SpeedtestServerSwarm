# URL-database verification — operator task `ookla-url-database.json` — 2026-12-22 (V37 continuation-2)

**Sumber tugas:** berkas `ookla-url-database.json` diunggah operator ke `main`
(commit `6413b65b2c56b1311e8a1e5d2368bbc7af3ee414`, "Add files via upload",
2026-12-22T04:23:06Z) — database URL resmi Ookla berisi `agent_instructions`
tertanam yang memerintahkan: (1) cek versi terbaru pada sumber resmi per
kategori; (2) tambah entri versi baru tanpa menghapus histori bila
terverifikasi; (3) bandingkan versi numerik, jangan menebak
URL/versi; (4) verifikasi URL unduhan & arsitektur terhadap sumber resmi;
(5) untuk OoklaServer: **baca installer resmi sebagai teks** dan ekstrak
URL biner / pola URL dari kodenya, **jangan eksekusi skrip**; (6) bila
verifikasi gagal, pertahankan data dan laporkan status; JSON tetap valid;
tanggal pemeriksaan hanya diperbarui setelah pemeriksaan berhasil.

**Lingkungan eksekusi:** sandbox eksekutor (this session), egress ke kanal
resmi Ookla tersedia. **Waktu pemeriksaan: 2026-12-22 12:30–12:50 UTC**
(19:30–19:50 WIB). **Disiplin:** murni pasif — unduh + sha256 + analisis
statis (`strings`); **nol eksekusi biner yang diunduh** (lebih ketat dari
probe sesi sebelumnya yang menjalankan `--version` metadata-only); nol
peluncuran client uji (AUD-36/44 tetap mengikat); nol kontak host uji.

## 1. Speedtest CLI (kanal resmi)

### 1.1 Probe versi (HEAD ke `install.speedtest.net`, linux x86_64)

| Versi diuji | HTTP | Vonis |
|---|---|---|
| 1.2.0 | 200 | dipublikasikan (acuan lama) |
| 1.3.0 | 200 | dipublikasikan — **tetap terbaru** |
| 1.2.1 / 1.3.1 / 1.3.2 / 1.4.0 / 1.4.1 / 1.5.0 | 403 | tidak dipublikasikan |

(1.4.2 = 403 pada probe sesi sebelumnya 02:56Z; set probe sesi ini
mencakup 1.2.1–1.5.0.) Halaman resmi `www.speedtest.net/apps/cli` masih
merujuk `1.3.0` pada perintah instalasi terkini (FreeBSD) dan tetap
menyebut lima arsitektur Linux: i386, x86_64, armel(arm32),
armhf(arm32hf), aarch64(arm64). **Kesimpulan numerik: 1.3.0 (build
1.3.0.102) tetap versi CLI linux terbaru per 2026-12-22.**

### 1.2 Verifikasi unduhan 5 arsitektur + acuan lama (digest segar)

| Artefak | tgz sha256 | ukuran tgz | biner `speedtest` sha256 | ukuran biner | build string (statis) |
|---|---|---|---|---|---|
| 1.3.0 linux i386 | `97356b34b36f81a0bb943c199c138dc58f7b030dc7c5d0251ef7ef44c1e4b1a7` | 1.029.122 | `817f7e810a829f1f402849d0f7cc1da79b5d75a4f4c5ff6312499478767a9994` | 2.122.140 | 1.3.0.102 |
| 1.3.0 linux x86_64 | `e0ab79b62393c1d8950ac35cbf49385544b7bc515b6d2c354475dbccca055a7d` | 1.013.225 | **`84645c4e3daa44787ede1dc8225abcbbbc71b42703634a1dea3bf1bf1b63442f`** | 2.137.408 | 1.3.0.102 |
| 1.3.0 linux armel | `674354a1a2dbb52a5d4d91391307ab03a4956ba1b7cb8bd822631ae228b8d364` | 958.400 | `53bca0b151d47e2ae7b08503a833b267b934979dbb6c0c97bdfb8bbfa83df877` | 1.967.632 | 1.3.0.102 |
| 1.3.0 linux armhf | `bc184230c0597b5c6c29c92d8087f517064697ee002d529143d6a65ed6fb373c` | 955.646 | `aa388599053876aba172a03491e441e01bea1135334b0de8afd68f6d6005a86c` | 1.951.252 | 1.3.0.102 |
| 1.3.0 linux aarch64 | `ef97c6f3c3717744e71ea986452599251c2f66105b84186fe7a364ebcb2279a6` | 1.031.946 | `99ff9b62bb0b38c4c5656f97f4d0ad7906c2d5796eae0707a8d81d516238eb4b` | 2.235.248 | 1.3.0.102 |
| 1.2.0 linux x86_64 | `5690596c54ff9bed63fa3732f818a05dbc2db19ad36ed68f21ca5f64d5cfeeb7` | 1.106.829 | **`31f1124c5ab8acdae6b9fe1741e704df420f9f2e7d429679fabe62075453c051`** | 2.613.400 | 1.2.0.84 |

**Reproduksi pin:** biner 1.2.0 x86_64 `31f1124c…` == PIN MANDAT V37 §3.1
(CLI 1.2.0.84); biner 1.3.0 x86_64 `84645c4e…` == bukti V34 aud43 (CLI
1.3.0.102); digest tarball x86_64 1.2.0/1.3.0 == probe sesi sebelumnya
(02:56Z) byte-identik — **kanal tidak berubah sepanjang hari ini**.

## 2. OoklaServer (baca installer sebagai teks — TANPA eksekusi)

Installer resmi `https://install.speedtest.net/ooklaserver/ooklaserver.sh`
(6.637 byte) diunduh dan dibaca **sebagai teks**; skrip TIDAK dieksekusi
(sesuai aturan tertanam dan disiplin sesi). Ekstraksi:

- Header: `# (C) 2024 Ookla` · `# Last Update 2026-06-04 for version 2.11.5.2`
- `BASE_DOWNLOAD_PATH="https://install.speedtest.net/ooklaserver/stable/"`
- Pemetaan platform pada `detect_platform()`: Darwin → `macosx`; Linux
  aarch64 → `linux-aarch64-static-musl`; Linux x86_64 →
  `linux-x86_64-static-musl`; FreeBSD → `freebsd13_64`.
- Pola URL unduhan biner: `{BASE_DOWNLOAD_PATH}OoklaServer-{platform}.tgz`
  (variabel `gzip_download_url` pada `download_install()`).

### 2.1 Verifikasi kanal stabil (unduhan nyata + digest)

| Platform (nama installer) | URL ter-resolusi | tgz sha256 | ukuran tgz | biner `OoklaServer` sha256 | ukuran biner |
|---|---|---|---|---|---|
| linux-x86_64-static-musl | `…/stable/OoklaServer-linux-x86_64-static-musl.tgz` | `ce180aa3ed9b3c099713cf37ea2ded48c1f799f47c534ab732e21cea61598159` | 4.911.401 | **`f19e5ed240dc185bcaf6ca96e0fa40d5ee53e3a543f4c562082ac0d8d92f027a`** | 15.550.832 |
| linux-aarch64-static-musl | `…/stable/OoklaServer-linux-aarch64-static-musl.tgz` | `c72b4f4380f5fed6d43a6a1460055de0d43149cba178c0ebde7ba6af12061615` | 5.270.518 | `f7fd93c377ac4b7640a8b1ddba1f87254cd731e6d0d73111588a6dda9780edaa` | 13.824.464 |
| macosx | `…/stable/OoklaServer-macosx.tgz` | `cb0d6b18a255d08ca6e926857a369b16c6752e3573c8aa278ce0b3975fb9b0cf` | 8.424.250 | `04a1e383df338dff554fcb7abbda70b4800c25ba9ef592222e17e1056169badf` | 21.849.608 |
| freebsd13_64 | `…/stable/OoklaServer-freebsd13_64.tgz` | **AccessDenied** | 263 (XML error, bukan tarball) | n/a | n/a |

**Reproduksi pin:** biner x86_64 `f19e5ed2…` == PIN MANDAT (OoklaServer
2.11.5.2, digest acuan); tarball x86_64 `ce180aa3…` == digest probe
sebelumnya (02:5xZ) — **kanal stabil byte-identik sepanjang hari ini**.
Konfirmasi versi statis dalam biner: string `2.11.5.2` dan
`OoklaServer build number:2026-06-04.1737.7d0993d` (== banner verifikasi
lab sesi sebelumnya).

`OoklaServer.properties.default` byte-identik pada ketiga platform
terunduh: `ec9227d8a308cecc09e1d417a6588f486d35364982541b09c8b7224cb58324a5`.

**freebsd13_64 (jujur):** URL sesuai nama platform pada installer
mengembalikan dokumen XML S3 `AccessDenied` 263 byte — bukan tarball.
Tidak ada URL alternatif yang ditebak (aturan #3); status `access_denied`
dicatat pada database; data lain dipertahankan.

## 3. Config live resmi (permukaan pembuka ulang kedua — probe pasif)

`https://cli.speedtest.net/api/cli/config` — HTTP 200 pada 12:5x UTC.
Kunci material **identik** dengan arsip 2026-12-22 03:00Z dan 2026-12-19
aud43: kunci atas `suite`/`app`/`servers`; `saveTestResultUrl` HADIR
(`https://results.speedtest.net/reports`); `connectionStrategies`,
`single-server`, `round-robin`, `numServers` SEMUA TIDAK ADA; 10 server
(ID sama, hanya urutan dua entri yang berbeda — non-material). Premis
AUD-44 tetap berlaku.

## 4. Kesimpulan untuk register

1. **Tidak ada versi CLI baru** (1.3.0/1.3.0.102 tetap terbaru; 1.2.1–1.5.0
   403) → permukaan pembuka ulang (a) TIDAK TERPENUHI.
2. **Config live tidak berubah material** → permukaan (b) TIDAK TERPENUHI.
3. **Kanal stabil OoklaServer byte-identik dengan pin 2.11.5.2** →
   permukaan (c) TIDAK TERPENUHI.
4. Eksperimen negatif tertutup TIDAK diulang (mandat §3.3 — tanpa
   perubahan material). Vonis NO-GO untuk kombinasi teruji **tetap**.
5. Database `ookla-url-database.json` diperbarui sesuai aturannya:
   histori dipertahankan; 1.3.0 diverifikasi penuh 5 arsitektur + entri
   acuan 1.2.0; OoklaServer 2.11.5.2 terisi dengan URL ter-resolusi per
   platform + digest + build; freebsd13_64 = `access_denied` jujur;
   tanggal pemeriksaan ditulis hanya setelah pemeriksaan berhasil; JSON
   valid (divalidasi `json.load`).

— V37 continuation-2, 2026-12-22 (sandbox eksekutor; bukti primer: unduhan
dan digest segar di atas; salinan arsip unduhan tidak disimpan dalam repo).
