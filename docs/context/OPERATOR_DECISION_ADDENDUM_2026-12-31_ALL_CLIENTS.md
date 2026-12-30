# Addendum keputusan operator, 2026-12-31: jalur web disetujui, syaratnya semua jenis klien

**Status:** pencatatan pernyataan operator dari sesi chat 31 Desember 2026 (WIB).
Pernyataan operator dikutip utuh. Tafsir agen diberi label tafsir.

Dokumen ini tidak mengubah `ARCHITECTURE_CONSTITUTION.md`, batas evaluator, empat
kombinasi G3, atau status gate mana pun.

## 1. Pertanyaan yang dijawab

Laporan [analisis G3](../../report/2026-12-31-g3-web-handoff-analysis.md) menyimpulkan
bahwa satu sesi klien web resmi bisa dilayani langsung oleh beberapa node, dua arah,
tanpa relay. CLI tidak bisa. Pertanyaannya: apakah sesi klien web resmi sah untuk G3?
Saran agen saat itu: setujui, dengan catatan bahwa sesi CLI tetap dilayani satu node.

## 2. Jawaban operator, dikutip utuh

> Saya setujui, tapi project harus bisa dilakukan untuk semua jenis client tanpa
> pengecualian. Lakukan commit and push agar agent lain bisa melihat perubahan dan
> perkembangan yg anda buat sebelumnya . Buat branch terpisah agar memudahkan
> implementasi nantinya

## 3. Yang diputuskan

1. Jalur klien web disetujui sebagai jalur yang dikerjakan.
2. Syarat yang mengikat: proyek harus berlaku untuk semua jenis klien, tanpa
   pengecualian. Catatan "CLI cukup satu node" dari agen tidak diterima begitu saja.
3. Pekerjaan ditaruh di branch terpisah, `g3/web-handoff-307`, dan dibuka untuk agen lain.
   Tidak ada penggabungan ke `main` dan tidak ada deployment dalam keputusan ini.

## 4. Yang belum diputuskan

**4.1 Arti "semua jenis klien".** Syarat ini bisa dibaca dengan dua cara, dan hasilnya
berbeda jauh. Faktanya ada di
[matriks semua klien](../research/all-client-distribution-matrix.md).

| Tafsir | Isi | Keadaan |
|---|---|---|
| A | Setiap klien resmi bisa menguji ke 75239 dan mendapat hasil yang benar. Sesi dibagi ke banyak node di setiap klien yang memang mendukungnya | Bisa dicapai. Satu cacat di Microsoft Edge ditemukan dan diperbaiki di branch ini |
| B | Setiap klien resmi harus dilayani banyak node dalam satu sesi, download dan upload | Tidak bisa dicapai dari sisi server dengan aturan sekarang. CLI, aplikasi, dan upload Edge memerlukan perubahan dari Ookla. Halaman web di ponsel tidak punya upload |

**Bawaan sampai operator menegaskan: tafsir yang ketat.** Agen tidak boleh menulis G3
PASS hanya dari sesi klien web, dan tidak boleh memakai addendum ini sebagai dasar
BETA_READY.

**4.2 Keputusan K2 sampai K5** (307 ke anggota swarm, ALPN `h2`, cara nonpublishing untuk
klien web, konfirmasi Ookla). Operator belum menyebutnya. Daftarnya di
[web-handoff-307.md §6](../architecture/web-handoff-307.md).

## 5. Akibat untuk agen berikutnya

- Boleh: mengerjakan irisan S1 sampai S7 di branch terpisah dengan fitur bawaan OFF,
  menjalankan lab, dan membuka PR bila operator meminta.
- Tidak boleh: menyalakan handoff di fleet, menurunkan batas evaluator, menyebut lab
  sebagai PASS_REAL, atau membuka VPSxxx.
- Setiap perubahan wajib diuji terhadap semua keluarga klien di matriks, bukan hanya
  Chromium. Itulah sebabnya cacat upload Edge baru ketahuan sekarang.
- Status gate tetap: G1 PASS, G2 PASS, **G3 FAIL**, G4 PASS, G5 PASS, G6 NOT_VERIFIED,
  BETA_READY=NO, VPSxxx LOCKED.
