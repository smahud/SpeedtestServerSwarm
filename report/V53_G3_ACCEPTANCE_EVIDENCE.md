# V53 — G3 Acceptance Evidence (peta bukti per gate; evaluator resmi TIDAK dijalankan/dilemahkan)

**Document ID:** SSC-V53-G3EV · **Tanggal:** 2026-12-28 · **Mandat:** §20 (acceptance gates), §13 (what counts as real proof)
**Prinsip:** gate hanya LULUS bila kriteria eksaknya didemonstrasi; daftar terlarang §20 (handshake/PONG/metadata/DNS/jumlah-socket/satu-sesi-satu-node/arsitektur-teoretis/klien-uji-custom) TIDAK dipakai sebagai dasar klaim di dokumen ini.

## Status gate per 2026-12-28

| Gate | Status | Bukti eksak | Yang diperlukan untuk PASS |
|---|---|---|---|
| **G1** Kendala beku terjaga | **PASS (proses)** | Nol mutasi produksi (semua fleet probe read-only via MCP); instrumen lab = namespace/nonpublishing (preseden V9/S-series); sesi resmi = klien-side genuine publish normal (E-D/E-E/E-F); nol perubahan dokumen LOCKED/evaluator/ambang; secret-scan evidence hijau | tetap dipertahankan |
| **G2** Klien resmi tanpa modifikasi | **PASS (proses)** | Semua sesi: CLI resmi ter-pin 1.3.0.102 (sha `84645c4e…`); Chromium stock untuk web (tanpa flag non-standar kecuali instrumentasi CDP pasif); APK/dll hanya dianalisis strings (tidak dieksekusi/dipatch) | tetap dipertahankan |
| **G3-A** Download multi-node fisik dalam SATU sesi resmi | **FAIL (untuk node operator)** — mekanisme hidup, peserta belum node operator | Mekanisme terbukti umum: E-D — 4 endpoint fisik berbeda menyumbang 1,95 GB download dalam satu GUID (per-IP byte; publish `20072990416`). Node operator belum masuk top-4 kandidat dari vantage yang tersedia (75239/16143 berbeda metro) | (jalur R1) ≥2 node operator dalam top-4 kandidat klien (H52-10: registrasi satu-metro; keputusan operator) → run ulang E-D dari vantage sasaran dengan atribusi per-node server-side (model E-F siap) |
| **G3-B** Upload multi-node fisik dalam SATU sesi resmi | **FAIL — REJECTED klien ter-pin** | Kode 3.1.3 (rantai 5-langkah, VERIFIED ulang) + runtime E-D (146/146 upload ke satu host) + CLI forced-on historis (E6h/E6i); multi-A DISPROVEN (E-A/E-B2) | (jalur R3) engine web baru dengan `upload.connectionStrategies` resmi ATAU plan mobile/desktop platform yang mencakup upload multi-server — terdeteksi watch P0 |
| **G3-C** Identitas sesi + atribusi per-node | **MODEL PROVEN; gate penuh belum terbentuk** | E-F: GUID hasil == UUID server registry; 353 event/38 koneksi di bawah satu UUID; rekonsiliasi dl 1,066×/ul 1,013× dijelaskan framing. E-D: satu GUID lintas 4 host; byte per serverId pada payload save (V52). Atribusi BUKAN bottleneck | terbentuk otomatis saat G3-A/G3-B terbentuk (model siap; bukti per-node tinggal direkam ulang dari sisi server) |
| **G3-D** Zero-relay mutlak | **PASS pada seluruh bukti V53** | E-D/E-E/E-F: semua koneksi klien→endpoint langsung (CDP remoteIPAddress per request; metrics node menerima langsung); nol proxy/tunnel/forwarding pada jalur ukur | tetap dipertahankan |
| **G4** Sesi konkuren memakai kapasitas aggregate melalui mekanisme sah | **FAIL sebagai mekanisme terkendali** | Audit kapasitas: tanpa model headroom/reservasi/admission fleet; scheduler = VIP/ECMP (fabric terlarang; non-fungsional); PONG steering dihapus (AUD-35); distribusi konkuren saat ini = seleksi natural klien saja | P2 (admission fail-fast saat jenuh → distribusi emergent antar kandidat, tanpa fabric) ATAU keputusan operator re-buka steering latensi (Q-V53-5); bukti menuntut uji lab (a)-(c) |
| **G5** Reproduksi & audit independen | **PASS (proses)** | Auditor independen menjalankan verifikasi silang atas deliverable V53 (temuan + koreksi dicatat di V53_INDEPENDENT_AUDIT.md); seluruh instrumen + data mentah di evidence/ | tetap dipertahankan tiap sesi |
| **G6** Keamanan/higiene/operasional | **AUDIT PASS; sign-off OPERATOR menunggu ROTASI UAEG** | §16 dieksekusi penuh: scan kategori-lengkap, 26 file sanitasi + manifest, rotasi direkomendasikan dengan prosedur; nol hit residual (selain fixture uji yang dijelaskan) | operator mengeksekusi rotasi secret UAEG VPS-1 (P0) → sign-off |

## Konteks addendum operator 2026-12-28 (V53 DELEGATED DISTRIBUTION)

Per [addendum yang mengikat](../docs/context/OPERATOR_DECISION_ADDENDUM_2026-12-28_V53_DELEGATED_DISTRIBUTION.md), evaluator matrix G3 kini BOLEH dipenuhi via delegasi node-controlled (C-3'; lab `tests/v53/dsr-lab.sh`; CI run #918 hijau; PASS_LAB). Dokumen ini TIDAK menandai gate dari bukti lab tersebut — pemilik evaluator tetap memutuskan dari attempt-evidence nyata; sesi paralel juga eksplisit TIDAK mengklaim PASS (PASS_LAB/PASS_REAL dijaga). Baris attempt jujur sesi ini (E-D/E-E/E-F, client-level) dan lab C-3' (node-level) akan digabung oleh evaluator ketika attempt real tersedia.

## Disiplin anti-klaim-palsu (§20 daftar terlarang — dipatuhi)

Tidak ada gate yang ditandai berdasarkan: handshake sukses, PONG, metadata server/DNS, jumlah koneksi ke satu node, sesi tunggal di 75239, arsitektur dokumen, atau klien uji buatan. Satu-satunya klaim mekanisme hidup (E-D round-robin) didukung byte per-endpoint nyata + GUID lintas host — dan tetap TIDAK digunakan untuk menandai G3-A karena pesertanya belum node operator dan identitasnya multi-server.

## Catatan baris-attempt jujur (warisan format V46/V47)

- `ed_run1` (web-auto HK): kelas bukti — mekanisme client-platform multi-endpoint DL; BUKAN baris G3 node-operator.
- `ef_75239_20261228` (CLI genuine, publish normal): dl 629.749.792 B / ul 163.030.575 B; atribusi per-UUID server-side LENGKAP; rekonsiliasi 1,066×/1,013×; satu node (bukan klaim G3).
- `ee_single_20072995990` (single host): mode koneksi tunggal platform; bukan klaim distribusi.
