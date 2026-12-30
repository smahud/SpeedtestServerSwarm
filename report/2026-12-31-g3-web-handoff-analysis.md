# Analisis G3: kenapa buntu, dan jalur yang terlewat

**Tanggal:** 31 Desember 2026 (WIB) · **Basis kode:** `main` pada `95b1277` (rilis `v1.6.0-beta.9`), digabung dengan V61 (`155db3b`, hanya dokumen)
**Branch:** `g3/web-handoff-307` · **Kelas bukti:** LAB, kecuali disebut lain

Dokumen pendamping: [desain](../docs/architecture/web-handoff-307.md) ·
[matriks semua klien](../docs/research/all-client-distribution-matrix.md) ·
[keputusan operator](../docs/context/OPERATOR_DECISION_ADDENDUM_2026-12-31_ALL_CLIENTS.md) ·
[bukti](evidence/g3-web-handoff-2026-12-31/README.md) ·
[traceability](REQUIREMENT_TRACEABILITY_G3_WEB_HANDOFF.md)

## 1. Kesimpulan

1. G3 buntu karena jalur klien web ditutup dengan alasan yang hanya berlaku untuk CLI.
2. Satu sesi klien web resmi **bisa** dilayani langsung oleh dua sampai tiga node, dua
   arah, tanpa relay. Di lab keempat kombinasi G3 PASS di tiga mesin browser: Chromium,
   Firefox, dan WebKit. Evaluator proyek tidak diubah.
3. CLI dan aplikasi **tidak bisa** dari sisi server. Vonis lama untuk CLI tetap benar.
4. Operator menyetujui jalur web dengan syarat berlaku untuk semua jenis klien. Dalam arti
   harfiah (banyak node, dua arah, setiap klien) syarat itu tidak bisa dipenuhi tanpa
   perubahan dari Ookla. **G3 tetap FAIL sampai operator menegaskan maksudnya.**

## 2. Kenapa G3 buntu

**Di CLI, buntunya nyata.** CLI resmi mengukur lewat TCP NetGauge ke satu IP yang dikunci
sejak awal sesi. Tidak ada respons server yang membawa alamat lain. Upload baru bisa sampai
ke node kedua lewat relay atau anycast, dan keduanya dilarang.

**Di klien web, buntunya keliru.** Halaman speedtest.net mengukur lewat HTTPS. Browser
mengikuti pengalihan HTTP sendiri, di bawah kode mesin Ookla. VPS-1 cukup menjawab `307`
berisi alamat node lain, lalu browser membuka koneksi langsung ke sana.

## 3. Yang terlewat

Bukti pembuka jalan sudah ada di repo induk sejak 27 November, tetapi tidak pernah masuk
register G3. Sesudah itu satu penutupan keliru disalin dari sesi ke sesi.

| Tanggal | Dokumen | Yang tertulis | Yang terlewat |
|---|---|---|---|
| 27 Nov | [Repo induk, `DIRECT_EDGE_LANE_2026-11-27.md`](https://github.com/smahud/SpeedtestServer/blob/1a7629f5f3eab814510d0583b74f8dfd74479134/docs/DIRECT_EDGE_LANE_2026-11-27.md) | Klien web resmi mengikuti 307 di VPS-1 produksi: 13 kali untuk DL (492 MB) dan 46 kali untuk UL, semuanya dilayani host lain | Bukti positif ini tidak dirujuk oleh satu pun register G3 |
| 19 Des | [Register R4](../docs/research/official-client-endpoint-referral-feasibility.md) | HTTP redirect dan Alt-Svc ditolak | Yang diuji hanya CLI 1.2.0.84 |
| 23 Des | [Laporan HTTP 302, baris 8](2026-12-23-http302-redirect-forensic-research.md) | Klien web: uji resmi tidak pernah ada | Keliru. Uji 27 November memakai SDK 3.1.3 dengan commit yang sama |
| 27–28 Des | [Register V52](V52_G3_HYPOTHESIS_REGISTER.md) | Ditolak: upload berubah dari POST ke GET, dan mesin web tidak menangani redirect | Perubahan itu berlaku untuk 302, bukan 307. Redirect diurus browser, bukan mesin web |
| 28 Des | [Addendum V53 §2.7](../docs/context/OPERATOR_DECISION_ADDENDUM_2026-12-28_V53_DELEGATED_DISTRIBUTION.md) | Lingkup klien: CLI, web, Android, iOS | Jalur web tidak dibuka ulang sesudah lingkupnya diperluas |
| 29–31 Des | [V55 H55-06](V55_RESEARCH_REGISTER.md), [V60](2026-12-31-v60-execution.md) | Tidak ada keluarga mekanisme keempat | Mewarisi penutupan V52 |

**Kaitannya dengan V61.** V61 menyimpulkan bahwa edge penyedia VPS-1 menghalangi setiap sesi
terdistribusi di 75239, dan setiap hipotesis berikutnya harus menjawab edge itu. Kesimpulan
itu berlaku untuk C-3', yang membalas klien dengan alamat VPS-1 dari node lain. Handoff 307
menjawabnya dengan cara lain: browser membuka koneksi sendiri ke node pelayan, dan node
membalas dari alamatnya sendiri. Belum diuji di fleet nyata.

Dua hal lain yang tidak pernah diperiksa:

- **Jalur web tidak mencatat payload.** Tanpa perubahan kode, evaluator membaca sesi web
  lengkap sebagai `sessions=0, NOT_VERIFIED`.
- **Microsoft Edge.** Mesin web mengunggah lewat WebSocket hanya di Edge. Tidak ada
  pengujian yang memakainya, jadi cacat hasil uploadnya tidak pernah terlihat (§5).

## 4. Di mana reverse engineering perlu lebih dalam

Yang perlu didalami adalah lapisan jaringan browser, bukan mesin Ookla dan bukan CLI.

| No | Yang diteliti | Keadaan |
|---|---|---|
| 1 | Browser asli di internet nyata: 307, HTTP/2, halaman speedtest.net live | Terbuka. Menentukan G3 |
| 2 | Hitungan upload lintas node lewat kanal P2P produk. VPS-0 kini dilewati `peerLossCandidates` | Terbuka. Menentukan G3 |
| 3 | Jendela aliran HTTP/2 dan penggabungan koneksi | Terjawab di lab: jendela 16 KB, sertifikat terpisah. Perlu dicek di Safari asli |
| 4 | Perbedaan antar-browser | Terjawab di lab untuk Firefox dan WebKit. Edge: download saja. Ponsel: tidak ada upload |
| 5 | Alt-Svc dengan HTTP/3 | Cadangan bila 307 ditolak. Enam varian di lab, semuanya FAILED |

CLI cukup dipantau. Pemicunya: aktivasi multi-server oleh Ookla (D5) atau versi klien baru.

## 5. Yang dikerjakan di branch ini

| Commit | Isi | Berlaku tanpa handoff? |
|---|---|---|
| `adfe6b2` | Perbaikan WebSocket: pesan upload yang terpecah dihitung sebagai satu, close frame dijawab benar, `/ws?` dikenali di jalur tanpa TLS | **Ya.** Mengubah hasil upload pengguna Edge |
| `153c449` | Hook akuntansi dan delegasi jalur web, plus pengambilalihan koneksi menurut ALPN | Tidak aktif. Semua bawaan nil |
| `b39c64d` | Lab satu perintah, `tests/web-handoff` | Bukan kode produk |
| sesudahnya | Bukti dan dokumen | - |

**Upload Edge.** Browser memecah pesan WebSocket besar menjadi beberapa frame. Server resmi
menjawab sekali per pesan. Daemon menjawab per frame, dan mesin web menghitung satu paket
per jawaban. Di jalur 100 Mbps, layar menampilkan 244,8 Mbps. Server resmi memberi 49,2,
branch ini 50,3. Pada 12 perilaku WebSocket yang dibandingkan, `main` berbeda di 9, branch
ini 0.

Hasil lab lengkap ada di [bukti](evidence/g3-web-handoff-2026-12-31/README.md). Ringkasnya
untuk satu sesi browser desktop:

| | Satu node | Dua node | Tiga node |
|---|---|---|---|
| Download, Mbps di klien | 94 sampai 96 | 177 sampai 188 | 242 sampai 272 |
| Upload, Mbps di klien | 94 sampai 100 | 173 sampai 189 | 235 sampai 270 |

## 6. Koreksi atas analisis pertama

Laporan pertama saya kepada operator memuat tiga hal yang keliru atau terlalu longgar:

1. **D6 tidak menolong.** Saya menulis bahwa handoff 307 layak diuji di CLI bila Ookla
   menyalakan tahap `http-download`. V39 sudah membuktikan tahap itu tidak menangani
   `Location`.
2. **"Cukup dengan pustaka standar Go" hanya benar mulai Go 1.24.** Repo dan CI masih
   Go 1.23. Perlu keputusan toolchain (irisan S2).
3. **Aplikasi iOS dan macOS belum pernah dianalisis.** Saya sempat menyamakannya dengan
   aplikasi Android dan Windows.

## 7. Jalur ke Production Beta

Per V61 yang belum lulus adalah G3 dan G6. Kode berubah, jadi G1 sampai G5 harus dinilai
ulang pada kandidat baru yang sama.

1. **Operator:** tegaskan arti "semua jenis klien" (tafsir A atau B di addendum) dan
   putuskan K2 sampai K5.
2. **Agen:** kerjakan irisan S1 sampai S7, semuanya bawaan OFF.
3. **Agen:** potong RC bertanda tangan, pasang di VPS-1, VPS-2, VPS-0. VPS-0 sudah hidup lagi
   per V61, tetapi masih `beta.8` (Q-V61-3).
4. **Operator:** siapkan hostname kedua untuk VPS-1 dengan sertifikat terpisah.
5. **Agen:** sesi nyata tanpa publikasi, urutan 12, 02, 01, 012.
6. **Operator:** tinjau bukti primer dan tanda tangani G6, lalu pasang RC yang sama di
   VPSxxx secara manual.

**Perbaikan Edge tidak perlu menunggu semua itu.** Kode WebSocket di fleet sama dengan `main`,
jadi hasil upload pengguna Edge di 75239 dan 16143 kemungkinan besar terlalu tinggi sejak
daemon ini dipasang. Itu disimpulkan dari lab, belum diukur di produksi. Perbaikannya berdiri
sendiri (`adfe6b2`) dan sebaiknya masuk rilis berikutnya.

## 8. Batas dan insiden

- Semua hasil di atas LAB: empat namespace jaringan di satu komputer, halaman dan mesin
  resmi dari arsip repo, sertifikat lab. Tidak ada node nyata yang disentuh.
- Di awal pekerjaan, browser lab sempat memuat www.speedtest.net asli satu kali. Tidak ada
  tes yang dimulai dan tidak ada hasil yang terkirim. Sesudah itu semua run berjalan tanpa
  akses internet.
- Dua run 27 November di repo induk mempublikasikan hasil atas server 66281 milik pihak
  lain, yaitu 19960621957 dan 19960764968. Keduanya hanya bukti mekanisme. Jangan diulang.
- Sikap Ookla terhadap handoff belum terverifikasi: halaman kebijakan servernya tidak bisa
  dibuka dari lingkungan kerja ini.
- Langkah CI dijalankan di mesin kerja dengan Go 1.23.12: build, gofmt, vet, paritas
  konfigurasi, R15, differential, unit, e2e, race untuk paket yang diubah, build silang,
  installer, dan guest worker. Tiga kasus gagal karena mesinnya, bukan karena branch ini:
  `TestDialClassificationSeparatesRefusedFromTimeout` (jaringan sandbox) dan
  `TestRouteLinkDisabledAllowsDelRefusesAdd` (perintah `ip` tidak ada), keduanya gagal juga
  pada `main` tanpa perubahan, serta kasus installer M9 (perintah `ss` tidak ada; berkas
  installer tidak disentuh). `scale-lab` dan `v53-dsr-lab` tidak dijalankan. CI GitHub pada
  SHA yang tepat tetap wajib hijau sebelum branch ini dipakai.
