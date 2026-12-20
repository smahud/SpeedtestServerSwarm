# MASTER PROMPT V35 — Buktikan tujuan unggah dan tutup hambatan Production Beta

20 Desember 2026 WIB · Untuk agent eksekutor dan reviewer · [SpeedtestServerSwarm](https://github.com/smahud/SpeedtestServerSwarm)

**Mulai eksekusi sekarang dalam lingkup yang sudah diotorisasi.** Baca [Master-Requirements](https://github.com/smahud/SpeedtestServerSwarm/blob/73aa70eca4469272e687480847b536290b71a310/docs/Master-Requirements) pada HEAD aktual, termasuk catatan koreksi V34, dan lampiran mandat lengkap di bawah. V35 meneruskan seluruh syarat tersebut. Penomoran V35 adalah nomor tugas. Gunakan nama laporan dan direktori bukti V35 untuk hasil baru. Pertahankan arsip V34. Jika ada mandat lebih baru, tunjukkan perubahan dan dampaknya sebelum bekerja. Jangan timpa pekerjaan agent lain.

## 1. Hasil yang harus dicapai

Satu CLI resmi asli memilih VPS1 ID 75239 secara eksplisit. Satu sesi memberikan satu hasil sah. Minimal dua VPS fisik mengirim download langsung dan minimal dua menerima upload langsung dalam sesi itu. Buktikan siapa yang menentukan alamat, siapa yang mengakhiri koneksi, byte mana yang diakui dan mengapa hasil dapat direproduksi saat anggota berubah.

Pertahankan seluruh Sasaran A dan B. Larang relay semua arah, jaringan bersama sebagai prasyarat, rekayasa DNS/BGP/rute, manipulasi seleksi atau PONG, modifikasi klien maupun profil, dan penggabungan sesi. Keunikan IP, operator, ASN, lokasi, kapasitas, latensi serta perubahan keanggotaan adalah kondisi normal. VPSxxx terkunci.

Pada awal tugas, rekam HEAD, remote, branch V35, diff sejak 73aa70e, PR, CI, release dan izin aktual. Saat prompt dibuat main dan v35/web-engine-parity sama-sama di 73aa70e. Verifikasi ulang. Buat pemetaan seluruh §1–15 Master-Requirements ke kode, tes, bukti dan kekurangan dalam report/REQUIREMENT_TRACEABILITY.md. Pertahankan AUD-01–44. Laporkan baseline singkat sebelum patch, lalu lanjutkan tanpa menunggu bila sudah berwenang.

## 2. Reverse engineering perilaku yang menghasilkan keputusan

Gunakan observasi pasif berizin dan pengujian interoperabilitas kotak hitam pada sistem sendiri. Pelajari report/evidence/v34/aud43-endpoint-decision-sources.md, docs/research/official-client-behavior-specification.md dan bukti primer terkait. Pisahkan observasi runtime, analisis statis, interpretasi dan klaim yang belum direproduksi. Jangan menyimpulkan perilaku runtime CLI 1.3.0.102 dari kemiripan statis dengan 1.2.0.84.

**Kerjakan terlebih dahulu analisis yang tetap bisa berlangsung offline.** Buat alat reproduktif pembaca log tersanitasi yang menyusun urutan kejadian per percobaan. Pakai data aktual bila tersedia. Jika arsip mentah hilang, tandai celahnya, buat fixture sintetis terpisah untuk tes parser saja dan jangan rekonstruksi data seolah observasi nyata.

- Keluaran per peristiwa mencakup attempt, sumber bukti dan posisi rekaman, versi, mode pemilihan, waktu dan ketidakpastian jam, tahap, ID server, UUID, ID hasil, koneksi, host fisik, tujuan, jenis aktivitas, byte unik UL/DL dan tingkat kepastian. Nilai tak diketahui harus eksplisit.
- Susun urutan kandidat awal → pilihan eksplisit → kontak pertama dengan server → koneksi tambahan → fase unggah → finalisasi. Bedakan endpoint yang sudah dikenal sebelum kontak pertama dari alamat yang baru digunakan setelah respons server. Urutan waktu saja tidak membuktikan sebab.
- Pisahkan probe, koneksi kontrol, failover, retry, transfer pengukuran dan kontribusi yang diakui hasil. Gunakan pencocokan dua sisi. IP yang sama, kedekatan waktu atau port berbeda tidak cukup untuk membuktikan identitas sesi atau host.
- Untuk setiap hipotesis tetapkan prediksi sebelum eksperimen, hasil yang membantah, data yang belum tersedia, serta satu perubahan material yang membenarkan pengulangan. Pertahankan hasil negatif.

| Prioritas | Pertanyaan pembeda | Keputusan |
|---|---|---|
| 1 | Adakah bukti CLI eksplisit membuka unggah pengukuran ke dua IP independen dan mempertahankan keduanya dalam satu hasil? | Jika hanya primer, hentikan implementasi distribusi untuk jalur itu. Periksa perubahan versi atau kemampuan resmi yang relevan. |
| 2 | Apakah software server berwenang menentukan anggota yang dipakai, termasuk alamat baru yang belum diketahui klien? | Bila pilihan berasal sepenuhnya dari daftar pihak lain, tandai syarat kontrol server belum terpenuhi. |
| 3 | Dapatkah VPS1 menjadi koordinator saja dengan kedua arah ditangani VPS0 dan VPS2? | Jika primary wajib menjadi kontributor, jelaskan akibatnya pada kombinasi 02. Jangan meluluskan 12 sebagai pengganti. |
| 4 | Apakah perilaku tetap berlaku dengan rotasi anggota dan kapasitas berbeda? | Buktikan pada variasi alami yang diizinkan. Tolak ketergantungan pada IP tetap, subnet bersama atau operator tertentu. |

Gunakan web resmi untuk U-14 dan sebagai pembanding perilaku. Bandingkan pemilihan otomatis dengan eksplisit berdasarkan data sah yang tersedia. Cari kesamaan semantik yang dapat diverifikasi kembali di CLI. Jangan memindahkan konfigurasi antarplatform. Jika hasil web hanya menunjukkan multiserver download, catat sebagai batas temuan. Web, desktop dan mobile tidak menggantikan CLI.

Jika ada fitur server yang didukung dan sah, uji kontrol → satu perubahan server → pengembalian kontrol. Pradaftarkan hasil yang diprediksi dan ulangi sesuai kontrak. Ukur UL dan DL dalam setiap sesi. Jangan membuat pesan protokol spekulatif. Jika bukti positif dapat direproduksi, implementasikan perubahan Go terkecil yang diperlukan, uji regresi lalu lakukan penerimaan fisik ulang pada RC. Jangan membangun scheduler baru sebelum ada bukti klien menggunakan tujuan tambahan.

## 3. Pencegahan publikasi dan keselamatan operasi

Implementasikan pemeriksaan offline sebelum peluncuran. Tanpa verifikasi target milik proyek, izin, profil asli, provenance dan mekanisme nonpublishing resmi yang berlaku untuk versi serta mode itu, tolak peluncuran. Uji dengan peluncur tiruan yang menghitung panggilan. Kasus gagal harus menghasilkan nol panggilan. Pastikan CI publik tidak menjalankan tes resmi. Tinjau insiden lama. Nilai persisted=false sesudah run saja tidak cukup.

Jika terblokir, siapkan pertanyaan tertulis kepada Ookla mengenai nonpublishing sebelum peluncuran, dukungan CLI eksplisit untuk UL dan DL multihost, kontrol endpoint oleh server termasuk koordinator tanpa payload, dan kelayakan daemon independen. Jangan kirim tanpa mandat. Dukungan vendor masih perlu dibuktikan secara fisik.

Inventaris 19 Desember adalah bukti historis. Periksa ulang secara baca-saja bila berwenang. Prioritaskan STS_DISTRIBUTOR_BACKENDS dan V8 ingress-relay pada VPS1. Jangan mengirim trafik ke alamat backend lama. Uji migrasi beta.2 di lab, termasuk penolakan konfigurasi lama, backup, restart dan pemulihan aman tanpa mengaktifkan relay. Perubahan layanan aktif hanya sesuai otorisasi dan rencana pemeliharaan. Verifikasi proses, konfigurasi efektif, identitas dan penghitung trafik. Tinjau cron VPS2, instalasi duplikat, layanan pendamping dan renewal sertifikat controller.

## 4. Hasil engineering wajib walau eksperimen resmi terblokir

1. **Sasaran A.** Bandingkan perilaku daemon Go dengan acuan 2.11.5.2 terverifikasi. Simpan data per skenario E1–E6 dan D1–D4 yang sebelumnya hanya diringkas. Uji NGP-12 tanpa byte, byte terlambat, batas 15 detik, koneksi paralel, perintah selama stream dan U-16. Pisahkan byte diterima, byte statistik dan hasil resmi. Jangan sengaja membuang payload demi mencocokkan angka. Tutup U-03/U-14/U-15 dan cakupan transport yang berlaku sejauh diizinkan. Sinkronkan matriks, komentar, tes dan dokumentasi.
2. **Keandalan.** Ulangi benturan port TCP/UDP, resume gagal dan retry, restart, kehilangan controller/discovery, rejoin, identitas persisten dan rollback. Pastikan Guest hanya untuk discovery. Pertahankan larangan relay dan PONG steering. Uji perbedaan kapasitas tanpa manipulasi jaringan.
3. **Performa.** Verifikasi log Actions 50532171536 dan 50575381759. Pada SHA identik penurunan throughput tercatat 21,94% dan 13,25%. Jalankan ulang berpasangan pada mesin dan beban setara dengan urutan dibalik. Laporkan seluruh run, median, rentang, CPU per MB dan kondisi runner. Jangan mengubah ambang kontrak atau mencampur hasil lab dengan internet fisik.
4. **Pemeriksa rilis.** Gunakan kembali sessioneval. Tambahkan pemeriksa agregat G1–G6 dengan keluaran JSON, alasan per syarat dan exit nonzero untuk semua kondisi selain PASS penuh. Ikat setiap bukti ke SHA, digest per arsitektur, host, run, izin, manifest terverifikasi dan hasil evaluator aktual. Wajibkan pemetaan host fisik dan UUID eksplisit. UUID harus konsisten di dalam satu attempt, sedangkan sesi berbeda tidak boleh digabung atau dipakai ulang untuk baris lain.
5. **Tes negatif wajib.** Uji data kosong, hash berubah, bukti kedaluwarsa atau salah SHA, dua proses satu mesin, pasangan salah, hanya tiga kombinasi, satu arah, probe, failover, transit satu arah, bukti sintetis, hasil terpublikasi, UUID bercampur, label PASS tanpa bukti serta ambang diturunkan. Jalankan tes pemeriksa di CI. Fixture yang menguji logika tidak pernah memberi status siap rilis pada produk.

## 5. Urutan keputusan dan laporan

Sesudah mekanisme lulus lab, siapkan RC development bertanda tangan sesuai prosedur. Jangan membuat siklus yang mewajibkan acceptance fisik final sebelum kandidat untuk pengujian tersedia. Bedakan izin menguji kandidat dari persetujuan rilis. Ikuti backup, restore dan urutan rollout development pada lampiran. Uji 12 → 02 → 01 → 012 dengan seluruh syarat §7. Bila satu jalur gugur, lanjutkan pekerjaan independen dan pertahankan status gagal.

Serahkan kode dan tes yang benar-benar dijalankan, report/V35-production-beta.md, report/evidence/v35/ dengan manifest SHA-256 dan register tunggal. Cantumkan perintah reproduksi, bukti gagal serta berhasil, URL CI exact SHA, perubahan terhadap baseline, keterbatasan akses dan keputusan operator yang benar-benar diperlukan. Jangan menaruh rahasia atau rekaman pengguna mentah dalam Git.

Akhiri dengan tabel G1–G6, Sasaran A/B, BETA_READY, VPSxxx_LOCKED, BETA_DEPLOYED dan PRODUCTION_FINAL. Jika masih buntu, nyatakan prasyarat teknis terkecil yang hilang, bukti yang dapat membalik kesimpulan dan tugas yang sudah selesai secara independen. Dilarang mengulang kesimpulan historis sebagai eksperimen baru. Tidak ada dispensasi atau izin deployment otomatis.

---

# Lampiran mengikat — Mandat V34 asli

Gunakan semua ketentuan berikut bersama tambahan V35. Simpan hasil baru secara terpisah agar arsip sebelumnya tetap utuh.

# MASTER PROMPT V34 — Satu sesi resmi, banyak VPS independen, tanpa relay

**Mandat eksekusi dan penerimaan Production Beta · 19 Desember 2026 WIB**  
Proyek OoklaServer_Project · [smahud/SpeedtestServerSwarm](https://github.com/smahud/SpeedtestServerSwarm) · Penerima Agent Executor dan Reviewer

## 1. Keputusan operator

Lanjutkan dari HEAD aktual sampai seluruh target terbukti. Kerjakan kode, eksperimen, tes, perbaikan dan verifikasi dalam batas otorisasi yang tersedia. Jangan berhenti pada rancangan jika masih ada pekerjaan yang bisa dilaksanakan. V34 adalah nomor mandat kerja. Tentukan nomor rilis sesuai prosedur repository.

**Target penentu adalah satu official Ookla Speedtest Client asli memilih VPS1 dengan Server ID 75239, menjalankan satu sesi dan menghasilkan satu hasil sah. Dalam sesi itu client menerima download langsung dari sedikitnya dua VPS fisik dan mengirim upload langsung ke sedikitnya dua VPS fisik. Tidak ada node yang meneruskan payload milik node lain, di arah mana pun.** Buktikan kontribusi tiap worker di setiap arah dan keterkaitan semua flow dengan sesi resmi yang sama.

- **Sasaran A** tetap wajib. Satu produk Go menggantikan seluruh perilaku fungsional OoklaServer yang berlaku. Pertahankan otoritas satu controller, satu NetworkID, identitas node persisten, keamanan, konfigurasi dan kompatibilitas client resmi. Saat sumber daya berbenturan, dahulukan A dan jaga jalur pembuktian B tetap berjalan.
- **Sasaran B** tetap wajib. VPS0 adalah controller sekaligus worker setara, VPS1 endpoint resmi sekaligus calon worker, VPS2 dan anggota baru worker independen. Server yang sekadar terdaftar, banyak koneksi ke satu mesin, failover tunggal, distribusi pengguna berbeda atau DL tersebar dengan UL tetap pada primer tidak memenuhi B.
- **VPSxxx terkunci.** Tidak ada pemasangan, enrollment, canary, uji coba atau perubahan pada VPSxxx sebelum seluruh syarat A, B dan gerbang pradeployment Production Beta lulus tanpa pengecualian. Gunakan VPS0/1/2 dan lab berizin untuk pembuktian. Sesudah BETA_READY dibuktikan dan diterima, operator sendiri memasang kandidat yang sama secara manual pada VPSxxx baru sesuai CONTRACT §0.4.

Jangan mengubah target saat eksperimen gagal. V34 menegaskan kembali batas V32. Pekerjaan V33 yang sah dipertahankan. Simpan hasil negatif sebagai histori. Koreksi kesimpulan yang melampaui bukti dan catat supersesi melalui addendum bertanggal pada dokumen non-locked. ARCHITECTURE_CONSTITUTION.md tetap read-only.

## 2. Anggapan jaringan dan larangan mutlak

Keunikan dan tingginya variasi jaringan tiap anggota adalah keadaan normal sepanjang umur proyek. Tidak ada jaminan kesamaan provider, ASN, IP family, public/private IP, NAT, port, firewall, MTU, jalur balik, latensi, bandwidth, waktu aktif atau hak administratif jaringan. Alamat dan kemampuan dapat berubah. Jangan menunggu penyatuan jaringan atau intervensi provider.

Gunakan hanya kemampuan aplikasi server, listener endpoint milik node, state sesi lokal, metadata swarm terautentikasi dan semantik resmi yang memang dipahami client bawaan. Gunakan jaringan yang sudah tersedia sebagaimana adanya. Pengamatan pasif terhadap resolusi normal dan aliran berizin diperbolehkan.

**Larangan berlaku di eksperimen pembuktian maupun produksi.**

- Tanpa BGP, Anycast, ECMP, shared VIP, shared subnet, provider L4, rekayasa route, DNS atau resolver, perubahan hosts file, NAT steering, spoofing, pengalihan paket, MITM atau manipulasi jalur lainnya.
- Tanpa relay, tunnel, proxy, gateway payload, port forwarding, replikasi stream, pengiriman payload backend atau pemindahan fungsi transit ke kernel, eBPF, cloud maupun layanan pihak ketiga. Larangan juga mencakup transit satu arah.
- Tanpa patch, plugin, hooking, injeksi, perubahan konfigurasi suite, trust store, lingkungan OS client atau layanan resmi. Jangan memaksa mode multi-server, mengganti ID, meniru server pihak lain atau meminta pendaftaran baru untuk mengakali satu sesi.
- Tanpa delay PONG, rekayasa ranking/latensi, error palsu, pemutusan untuk memancing pemilihan ulang, penambahan trafik atau manipulasi hasil. Uji gangguan terisolasi tidak dapat dijadikan bukti keberhasilan distribusi normal.
- Tanpa menggabungkan hasil client, beberapa UUID independen, retry terbaik atau data sintetis. Fixture internal hanya untuk uji alat, daemon dan evaluator. Tidak boleh mengubah batas kelulusan atau menghapus kegagalan.
- Tidak ada pencarian celah, eksploitasi, bypass autentikasi, pembongkaran proteksi atau pengambilan secret. Lakukan reverse engineering perilaku untuk interoperabilitas dengan observasi dan differential testing pada sistem yang diizinkan.

## 3. Mulai dengan baseline dan pencegahan publikasi

Lakukan pemeriksaan ringkas sebelum tindakan. Ambil HEAD, branch, diff, working tree, CI, release, tag ke commit, digest, izin host dan batas pengujian. Lindungi pekerjaan yang sudah ada. Baca aturan repository, CONTRACT §0, keputusan operator, START_HERE, CURRENT_STATE, REQUIREMENT_TRACEABILITY, matriks kompatibilitas, spesifikasi B1–B14 dan laporan V25–terbaru. Verifikasi setiap klaim yang memengaruhi keputusan. Jangan mengulang seluruh audit yang tidak berubah.

| Baseline historis saat prompt disiapkan | Makna untuk eksekusi |
|---|---|
| [HEAD 0d61f0599c727d4a2e5d613562eb9f64240d727e](https://github.com/smahud/SpeedtestServerSwarm/commit/0d61f0599c727d4a2e5d613562eb9f64240d727e) · [CI 50449392873](https://github.com/smahud/SpeedtestServerSwarm/actions/runs/50449392873) | Build-test dan scale-lab lulus. V9/V15 sudah keluar dari CI. Tidak ada acceptance fisik baru. |
| [Laporan V33](https://github.com/smahud/SpeedtestServerSwarm/blob/0d61f0599c727d4a2e5d613562eb9f64240d727e/report/V33-server-side-parity-per-client-steering-fleet-readiness.md) | Lifecycle diperbaiki. PONG steering masih opt-in. Tidak ada uji client resmi atau rollout baru. |
| [Riset B1–B14](https://github.com/smahud/SpeedtestServerSwarm/blob/0d61f0599c727d4a2e5d613562eb9f64240d727e/docs/research/official-client-behavior-specification.md) · [Laporan 19 Desember](https://github.com/smahud/SpeedtestServerSwarm/blob/0d61f0599c727d4a2e5d613562eb9f64240d727e/report/2026-12-19-client-behavior-foundation-executed.md) | CLI 1.2.0.84 Linux x86_64 dilaporkan tetap pada satu tujuan. UL dilaporkan tetap primer. Beberapa artefak mentah belum tersedia. NO-GO lama tetap berlaku untuk jalur yang telah diuji sampai bukti sah mengubahnya. |
| [Rilis v1.6.0-beta.2](https://github.com/smahud/SpeedtestServerSwarm/releases/tag/v1.6.0-beta.2) | Bedakan binary terpasang, source terbaru, kandidat dan artefak rilis. Verifikasi fleet read-only dengan akses yang sah. |

**Sebelum client diluncurkan**, verifikasi target, izin, provenance client, keaslian profil dan jalur nonpublishing yang diizinkan tanpa modifikasi client ataupun jaringan. Tujuh hasil lab terdahulu dilaporkan terpublikasi atas ID 43356. Jangan mengulang eksperimen itu. Tinjau insiden, simpan bukti tersanitasi dan uji preflight secara offline. Blokir peluncuran jika target bukan milik proyek atau pencegahan publikasi tidak dapat dibuktikan. Nilai persisted=false setelah run hanya konfirmasi tambahan. Nilai true, hilang atau ambigu tidak lulus. Jika terjadi publikasi tak diinginkan, hentikan seri dan laporkan.

Jika client yang sah tidak menyediakan mode pengujian sesuai ketentuan, tandai langkah tersebut BLOCKED. Kerjakan dahulu rekaman berizin, tes diferensial daemon, koreksi source dan uji evaluator. Jangan menciptakan mode nonpublishing melalui intersepsi atau manipulasi jaringan.

## 4. Jalur penelitian utama — buktikan keputusan tujuan upload terlebih dahulu

**Pertanyaan penentu** adalah apakah software server punya tindakan sah yang dapat menyebabkan client bawaan mengirim payload UL ke alamat fisik kedua sambil tetap mengirim UL ke alamat pertama dan mengakui keduanya dalam satu sesi 75239. Mulai dari UL karena bukti lama menunjukkan arah itu paling membatasi. Rekam DL dan UL dalam run yang sama agar tidak membuang peluang observasi.

Prioritas ini dipilih untuk menemukan hambatan dengan cepat. Belum ada dasar untuk memberi angka probabilitas keberhasilan. Jangan membangun scheduler, token atau protokol delegasi baru sebelum ada bukti bahwa client benar-benar dapat mencapai worker kedua.

### 4.1 Rekonstruksi asal tujuan socket

Lakukan reverse engineering perilaku berbasis bukti pada setiap iterasi. Mulai dari arsip yang sudah ada dan versi yang memiliki perubahan material. Verifikasi versi resmi yang tersedia, platform, asal dan hash. Bedakan CLI wajib dari web, desktop, dan mobile. Temuan platform lain adalah petunjuk penelitian dan harus diuji kembali pada client wajib. Jangan mengganti pengujian CLI dengan hasil platform lain.

1. Bentuk satu timeline per sesi dari log endpoint, pengamatan socket secara pasif bila diizinkan, PCAP dan hasil resmi. Amati seluruh tujuan yang relevan, bukan hanya trafik ke VPS1. Catat kualitas jam dan ketidakpastian temporal. Hindari merekam rahasia atau konten pengguna.
2. Pisahkan discovery, seleksi eksplisit 75239, handshake, kapabilitas, fase DL, penambahan koneksi, transisi UL, UPLOAD_STATS, UL awal dan tambahan, reconnect, kanal UDP loss dan finalisasi. Bedakan koneksi probe, statistik, metadata serta payload.
3. Untuk setiap socket, tulis sumber kandidat tujuan yang didukung bukti, waktu keputusan yang dapat diperkirakan, IP/port/family, koneksi induk bila ada, command sebelumnya, arah, host terminasi, byte, UUID dan keterkaitan result ID. Jangan menyamakan SERVERID, NodeID, ID numerik registrasi, HI UUID dan result ID tanpa bukti pemetaan.
4. Pisahkan observasi langsung, interpretasi dan bagian tak terlihat. Jika koneksi kedua sudah terbentuk sebelum respons yang dicurigai, respons tersebut gugur sebagai pemicu koneksi itu. Jika event terjadi setelah respons, urutan waktu saja belum membuktikan hubungan kausal.

### 4.2 Urutan hipotesis yang paling relevan

| Prioritas | Hipotesis yang boleh diteliti | Bukti untuk melanjutkan | Kapan jalur dihentikan |
|---|---|---|---|
| H1 | Pada client resmi default, penambahan stream UL atau transisi DL→UL memakai kembali kumpulan endpoint yang sudah diketahui secara sah di bawah identitas 75239. | Worker independen benar-benar menerima UL dari client dan hubungan ke sesi primer dapat dilacak. Telusuri pengaruh server pada pilihan ini. | Hanya socket baru ke alamat primer, endpoint telemetry, atau perubahan hanya muncul saat auto-select atau konfigurasi client diubah. |
| H2 | Ada kemampuan protokol resmi yang membuat client menerima atau memilih endpoint tambahan milik swarm. | Ditemukan semantik native yang sah dari referensi, dokumen atau jejak resmi, lalu efeknya terlihat pada socket dan byte. | Tidak ditemukan mekanisme penyampaian/pemilihan tujuan. GETIP/YOURIP, SERVERID atau CAPABILITIES saja bukan bukti referral. Jangan mengarang field. |
| H3 | Versi, platform, atau transport resmi lain menunjukkan perilaku tambahan yang tersedia secara bawaan dan berpotensi sama pada CLI wajib. | Bukti pengamatan baru dengan identitas tetap, dua terminator fisik dan perilaku yang bisa dikendalikan server. | Memerlukan pengaktifan di client, server resmi lain, subflow ke satu terminator, transfer stream antarnode, atau campur tangan provider. |

Setiap hipotesis adalah pertanyaan, bukan fitur yang diasumsikan ada. Gunakan hasil lama B8, B9, B11 dan B12 untuk memilih eksperimen. Bedakan initial, scaled dan reconnect sebagai fase observasi saja. Jangan menyunting connectionStrategies. Jangan mengulang multi-A, SVCB, PONG steering, fabric, pengaturan ulang koneksi atau jalur lama tanpa hipotesis baru yang memenuhi batas operator.

### 4.3 Eksperimen pembeda minimum

Gunakan endpoint A milik VPS1 dan B milik satu worker proyek yang benar-benar berbeda jaringan serta dapat diakses langsung. Jika tersedia, gunakan C sebagai pembanding kedua. Hanya gunakan endpoint yang bisa diperkenalkan secara sah dalam konteks layanan resmi tanpa perubahan eksternal.

- **Kontrol alat.** Buktikan pencatat mengenali koneksi terpisah ke B menggunakan fixture internal yang diberi label dan dipisahkan dari sesi client. Kendalikan kontaminasi log dengan direktori baru per attempt. Pastikan endpoint B sehat dari perspektif yang relevan.
- **Kontrol dasar.** Rekam satu run resmi tanpa aksi kandidat, dengan profil client asli dan ID eksplisit. Simpan semua tujuan, termasuk yang tidak diduga.
- **Varian.** Ubah tepat satu tindakan server yang sah dan telah memiliki bukti dukungan client. Client, konfigurasi, identitas, jaringan dan kondisi pengukuran tetap. Tulis prediksi perubahan tujuan sebelum pengujian. Jika tidak ada tindakan server yang sah, jangan memalsukan varian.
- **Pembalikan.** Bila semantik native memungkinkan, kembalikan kondisi awal atau ubah pilihan sah B menjadi C. Periksa apakah tujuan dan byte mengikuti keputusan tersebut. Ulangi secara terkontrol. Simpan seluruh hasil termasuk kegagalan. Hindari pengukuran publik berulang tanpa izin.
- **Kriteria bukti.** Satu koneksi kontrol baru tidak cukup. Tunjukkan socket measurement, payload aktual langsung, keterkaitan sesi, kontribusi hasil client, serta tidak adanya payload antarnode. Lakukan pembuktian setara untuk DL. Perubahan pada statistik tanpa perubahan jalur fisik harus ditolak.

Jika semua koneksi UL berakhir hanya di VPS1, jangan mengklaim VPS lain melayani UL hanya karena menerima statistik atau menjalankan perhitungan. Tanpa tujuan alternatif yang dipakai client atau mekanisme native setara, metadata antarnode tidak dapat mengubah jalur paket yang sudah dipilih client.

### 4.4 Keputusan setelah tiap eksperimen

- **Mekanisme terbukti pada satu arah** — simpan bukti, uji arah lain dan semantik sesi. Belum lulus B.
- **Dua arah dan kendali server terbukti** — terapkan implementasi minimum, ulangi pada alamat serta kondisi jaringan independen dan lanjutkan ke §5–8.
- **Bukti tidak cukup** — gunakan NOT_VERIFIED atau BLOCKED dengan bukti yang hilang dan eksperimen terkecil yang masih sah. Jangan mengubah kekurangan akses menjadi kesimpulan mustahil.
- **Semua jalur relevan terbantahkan untuk kombinasi yang diuji** — keluarkan NO-GO teknis terikat versi, platform, mode dan bukti. Catat persis dari mana tujuan DL dan UL berasal, mengapa server tidak punya kendali yang diperlukan, dan observasi baru apa yang dapat mengubah putusan. Jangan mengulangi percobaan identik tanpa alasan baru. Pertahankan target, selesaikan pekerjaan independen dan blokir VPSxxx.

## 5. Implementasi untuk anggota swarm heterogen

Implementasikan jalur distribusi hanya setelah §4 memberi bukti kemampuan client. Gunakan ulang identitas, trust, endpoint registry dan telemetry yang ada. Jangan membuat daftar backend statis. Setiap keputusan desain wajib menjelaskan siapa yang membuka socket, bagaimana tujuan diketahui client, siapa yang mengakhiri koneksi dan bagaimana satu hasil dihitung.

1. **Profil node per arah.** Rekam endpoint yang dimiliki secara sah, IP family, TCP/UDP, TLS, port, NAT, inbound yang teramati, freshness, latensi, loss, kestabilan, headroom DL dan UL, CPU, memori, sesi aktif serta umur pengukuran. Bedakan reachable dari controller dengan reachable dari client. Pengukuran lama bukan jaminan konektivitas saat ini.
2. **Eligibility per sesi.** Nilai setiap node berdasarkan fitur protokol, bukti keterjangkauan, kemampuan per arah dan kesehatan. Jika akses tidak terbukti, node tidak eligible untuk arah itu. Jangan mengubah jaringan agar node lolos. Anggota boleh tetap bergabung pada control-plane. Dokumentasikan penyebab pengecualian dan kapan node dinilai kembali.
3. **Alokasi.** Gunakan kapasitas aktual tiap arah. Jangan mengasumsikan bandwidth simetris atau membagi rata. Jika client membuat keputusan akhir, catat perbedaan worker yang ditawarkan, dipilih, benar-benar aktif dan berkontribusi. Jangan menunda respons, menahan payload atau mengubah angka pengukuran demi distribusi.
4. **Otorisasi.** Gunakan mekanisme terautentikasi yang telah tersedia. Bila delegasi memang diperlukan, ikat NetworkID, UUID, NodeID asal/tujuan, endpoint, arah, kuota, masa berlaku, nonce serta versi. Tolak pemalsuan, replay, duplikasi, salah identitas, endpoint tidak sah dan status kedaluwarsa. Client tidak boleh memerlukan token atau format baru buatan proyek.
5. **Kegagalan.** Uji worker pergi/kembali, perubahan endpoint yang diamati atau direproduksi di fixture, kapasitas asimetris, controller offline dan pulih, restart, dua client di balik NAT yang sama serta isolasi worker tidak tepercaya. Pertahankan sesi yang valid sejauh protokol mendukung. Hasil satu host ditandai single-node walaupun client EXIT=0. Dilarang memakai relay sebagai fallback.
6. **Akuntansi.** Ukur DL yang dihasilkan dan UL yang diterima masing-masing worker secara lokal. Kanal antarnode hanya membawa metadata kendali yang terukur. Deduplikasi berdasarkan sesi dan flow, bedakan byte aplikasi dari retransmisi, header, probe, koneksi putus dan state statistik. Pertahankan integritas loss tanpa merekayasa nilai.

## 6. Pekerjaan paralel yang tidak menunggu keberhasilan riset

Mulai segera setelah memeriksa baseline. Untuk setiap cacat, reproduksi pada source awal bila memungkinkan, buat regresi yang gagal, perbaiki pada lapisan pemilik masalah, uji ulang kemudian laporkan bukti. Pisahkan risiko hasil inspeksi dari cacat yang direproduksi.

### 6.1 Integritas hasil dan listener V33

- Hilangkan delay PONG yang sengaja memengaruhi pemilihan dari jalur produksi, wiring dan dokumentasi aktif. Pastikan konfigurasi lama tidak dapat menghidupkannya diam-diam. Pertahankan telemetry kapasitas yang sah. Uji bahwa perubahan beban tidak memicu waktu tunda buatan. Jangan mengaktifkan STS_PONG_STEER_CAPACITY_MBPS di fleet.
- Telusuri internal/swarm/agent.go, cmd/speedtestserver/main.go dan internal/native/mux.go. Reproduksi resume ketika salah satu port TCP atau UDP sibuk. Pastikan acknowledgment, status durable, readiness dan listener konsisten. Kegagalan rebind harus terlihat oleh controller dan dapat dipulihkan. Uji retry, restart pada state drain, crash di tengah transisi dan arahan ganda.
- Selesaikan bind semua endpoint sebelum melayani koneksi baru. Uji benturan pada port terakhir sambil mencoba koneksi ke port pertama. Periksa race antara startup, Suspend, Resume dan Close. Uji bahwa koneksi aktif yang sah tetap ditangani sesuai kebijakan drain termasuk pengaruh pada UDP loss.
- Bedakan penolakan TCP cepat dari timeout dan error lain. Periksa jenis error serta durasi. Uji perilaku UDP menurut semantiknya sendiri. Jangan menganggap setiap error dial sebagai RST.
- Pertahankan perbaikan Close dan R10. Rekonsiliasi artefak lama [F1](https://github.com/smahud/SpeedtestServerSwarm/actions/runs/50393120119/artifacts/17270145493) dengan manifest V33. Durasi dari pasangan timestamp mentah adalah 391,489 mikrodetik. Event mendahului capture dan tidak membawa UUID. Jangan menyimpulkan isi paket dari capture kosong. Uji lifecycle proses daemon lintas host lab yang sah, batas withdrawal, koneksi baru, drain lama, metadata, offset, jam mundur dan bukti tidak lengkap tanpa whitelist IP.

### 6.2 Sasaran A, CI dan fleet

- Jalankan siklus observasi acuan → prediksi → pembanding Go → regresi → patch minimum → pengulangan. Gunakan binary resmi terverifikasi sesuai pin 2.11.5.2 build 2026-06-04.1737.7d0993d dan pisahkan versi lain. Audit NGP-12, UPLOAD_STATS, dur/4 dan byte yang datang lewat koneksi paralel dibandingkan command dalam stream yang sama. Pulihkan evidence V31b yang hilang atau ulangi secara sah. Selaraskan matriks kompatibilitas, komentar, tes, status U-03 dan U-13–U-17, engine terenkripsi, TLS, WebSocket, loss, web client serta Host Tester.
- Jalankan gofmt, build, vet, unit, race, integration, E2E, cross-build, guest, parity, installer, updater, scale dan regresi. Pertahankan AUD-10–12 termasuk pemeriksaan lintas OpenSSL nyata. Tambah tes lifecycle proses dan bukti integritas. Siapkan acceptance resmi terpisah bila memerlukan akses berizin. Jangan menghidupkan kembali fabric V9/V15. Uji sintetis tidak menggantikan sesi resmi fisik. Jangan menghapus gate, menambah continue-on-error atau melonggarkan batas.
- Periksa selisih throughput 10,74% pada scale-lab lama melalui pengulangan berpasangan pada beban sebanding. Laporkan variasi, CPU/byte serta kondisi runner. Jangan memperlakukannya sebagai kecepatan internet fleet atau menetapkan ambang baru tanpa keputusan operator.
- Inventaris read-only VPS0/1/2 melalui akses resmi. Verifikasi digest proses aktif, konfigurasi, peran, identitas, trust, renewal TLS controller, cron pengukuran VPS2, layanan pendamping, backup tambahan, port, heartbeat dan residual relay. Catat tanggal snapshot. Jangan mengubah host, DNS, registrasi, kredensial atau workload di luar otorisasi.

## 7. Acceptance fisik sebelum VPSxxx

Laksanakan setelah mekanisme lulus lab dan RC development siap secara sah. Gunakan build identik dengan yang hendak diserahkan. Jika perbaikan mengubah build, kaitkan ulang seluruh bukti yang terdampak ke SHA dan digest baru. Satu attempt adalah satu sesi resmi. Simpan seluruh attempt, termasuk kegagalan dan retry. Kelulusan berikutnya tidak menghapus pelanggaran sebelumnya.

| Kombinasi fisik | Bukti minimum dalam satu sesi 75239 |
|---|---|
| VPS0 + VPS1 | Keduanya melayani DL dan UL langsung. VPS0 tetap controller dan satu identitas worker. |
| VPS1 + VPS2 | Keduanya melayani DL dan UL langsung tanpa perantara. |
| VPS0 + VPS2 | VPS1 tetap endpoint resmi awal dan koordinator. VPS0 dan VPS2 menyumbang kedua arah tanpa transit VPS1. |
| VPS0 + VPS1 + VPS2 | Uji ketiganya dalam kondisi eligible. Catat kontribusi ketiganya per arah dan sebab pengecualian. Minimal dua host fisik per arah. Klaim tiga kontributor hanya jika benar-benar terukur. |

Semua baris wajib diuji. Ketidakmampuan suatu kombinasi tetap menahan kelulusan. Jangan mengganti pasangan atau server ID. Gunakan ambang evaluator yang disepakati, termasuk baseline minimal 1.000.000 byte per host per arah untuk kualifikasi contributor dan setiap aturan yang lebih ketat. Jangan menggabungkan sesi. Pertahankan persyaratan stabilitas kontrak. Kaji ulang bukti ketika variasi jaringan mengubah outcome.

**Paket bukti per attempt**

- Provenance client, versi, platform, hash, mode eksplisit, registrasi, nonpublishing, EXIT=0, JSON hasil resmi, UUID dan pemetaan result ID, waktu UTC/WIB, SHA dan digest RC.
- Bukti pasif berizin di client dan tiap VPS sejak sebelum keputusan endpoint sampai finalisasi. Catat tuple, protokol, arah, waktu, listener pemilik, byte aplikasi, NIC, aktivitas antarnode, counter forwarding/transit VPS1 dan semua anggota, CPU, UDP loss, drop, filter serta batas capture. Lindungi informasi pengguna.
- Tabel per attempt × host × arah dengan status eligible/dipilih/aktual, bukti terminasi lokal, DL/UL unik, kontribusi persentase, overhead, interrupted bytes dan mismatch terhadap hasil client. Jelaskan selisih berdasarkan aturan evaluator yang sudah ditetapkan. Tolak double counting dan relay satu arah sekalipun.
- Bukti hasil negatif. Evaluator wajib menolak satu host, dua UUID bercampur, satu host per arah yang berbeda, DL saja, UL saja, probe, failover tanpa distribusi, atau transit. Data wajib hilang menghasilkan NOT_VERIFIED dan menahan rilis. Tunjukkan kegagalan kontrol negatif; jangan membuat trafik relay pada sistem nyata untuk mengujinya.

## 8. Keputusan rilis yang tidak dapat dilewati

Siapkan build RC dan paket verifikasi sebelum rollout development. Gunakan prosedur rilis resmi, SHA yang tepat, CI hijau, artefak amd64/arm64, manifest, signature, checksum, SBOM, provenance dan URL yang dapat diverifikasi. Uji upgrade dari beta.2, fresh install, satu invokasi, reinstall, signed update, penolakan signature salah, restart/reboot, restore, rollback, identitas tetap, discovery dan mode 8080-only pada lab atau development. Jangan menyimpan atau meminta kunci privat di Git, laporan, CI maupun chat.

Untuk development yang terotorisasi, siapkan backup terenkripsi terbaru, restore teruji dan kunci terpisah. Bila versi campuran aman, urutan VPS2 → VPS0 → VPS1. Jika tidak aman gunakan prosedur maintenance yang disetujui. Hentikan rollout pada kegagalan pertama dan pulihkan kondisi baik sesuai runbook. Jaga layanan resmi. Jangan memublikasikan kandidat sebagai Production Beta yang lulus sebelum verifikasi.

**BETA_READY hanya YES bila seluruh pemeriksaan berikut PASS untuk kandidat yang sama.** Satu status FAIL, BLOCKED, UNKNOWN, NOT_RUN atau NOT_VERIFIED pada persyaratan wajib menghasilkan NO-GO. Tidak ada pengecualian, dispensasi, kelulusan administratif ataupun pergantian target.

| Pemeriksaan | Syarat |
|---|---|
| G1 · Integritas | Client asli, identitas 75239, izin dan nonpublishing terbukti, insiden serta risiko relevan ditangani. |
| G2 · Sasaran A | Semua fungsi yang berlaku terbukti sesuai daemon acuan, bukti differential dapat diperiksa, seluruh acceptance resmi pradeployment terpenuhi. |
| G3 · Sasaran B | Empat kombinasi §7 lulus, payload langsung dua arah dalam satu sesi, tanpa relay atau rekayasa jaringan. |
| G4 · Ketahanan | Keamanan, outage, recovery, rejoin, rollback, stabilitas dan pengujian negatif lulus. Tidak ada blocker critical/high atau defect wajib yang terbuka. |
| G5 · Kandidat | CI exact SHA hijau dengan cakupan wajib, release signed terverifikasi, ketiga VPS development memakai artefak yang cocok, installer dan updater lulus. |
| G6 · Penyerahan | Traceability dan dokumen konsisten, reviewer memeriksa bukti primer, runbook VPSxxx selesai, operator menerima kesiapan. |

Terapkan keputusan ini pada pemeriksa readiness yang dapat diuji. Validasi keberadaan bukti, hash, SHA, matriks lengkap dan hasil individual. Berkas berisi kata PASS saja tidak memadai. Tambahkan regresi yang membuktikan pemeriksa menolak SHA berbeda, bukti hilang, empat kombinasi tidak lengkap, sesi berbeda, synthetic-only, transit dan status kosong. Keluaran pemeriksa tidak memberikan izin deployment otomatis.

BETA_READY adalah keputusan sebelum VPSxxx. BETA_DEPLOYED hanya dapat terjadi setelah pemasangan manual oleh operator pada VPSxxx baru serta bukti penerimaan yang ditentukan kontrak. PRODUCTION_FINAL memerlukan seluruh penerimaan operasional akhir dan keputusan operator. Jangan menempatkan VPSxxx dalam daftar host development atau menjadikannya laboratorium untuk menutup kekurangan.

## 9. Hasil yang harus diserahkan

Gunakan satu register REQUIREMENT_TRACEABILITY.md. Pertahankan AUD-01–31 dan petakan V33-01–12. Tambahkan temuan audit AUD-32–44 secara individual: 32 acknowledgment Resume, 33 RST/timeout, 34 bind multiport, 35 delay PONG, 36 cakupan uji resmi, 37 kesetaraan CI, 38 NGP-12, 39 bukti V31b, 40 rekonsiliasi register, 41 waktu F1, 42 throughput, 43 keputusan endpoint dan 44 preflight nonpublishing. Jangan memberi status CLOSED pada sasaran produk hanya karena investigasi ditutup.

Simpan laporan utama di report/V34-single-session-acceptance.md dan manifest di report/evidence/v34/. Sertakan bukti tersanitasi, checksum, tanggal, versi alat, perintah yang dapat direproduksi, commit dan tautan permanen. Simpan capture sensitif di lokasi terbatas yang sah dengan digest dan cara akses reviewer. Perbarui dokumen operasional dan addendum sesuai fakta. Jangan menimpa laporan lama. Lindungi perubahan pengguna dan ikuti izin Git tanpa force-push. Jika tidak dapat push, serahkan patch dan hasil lokal secara jujur.

Laporkan checkpoint ketika preflight selesai, ketika titik pemilihan endpoint ditemukan atau terbantahkan, serta setelah tes dan sebelum keputusan rilis. Jangan menghabiskan eksekusi untuk membuat master prompt berikutnya. Serahkan hasil dalam format berikut.

~~~text
HEAD / RC SHA / DIGEST / URL CI =
BUKTI CLIENT DAN PROFIL DEFAULT / ID 75239 =
SUMBER TUJUAN SOCKET UL DAN DL =
TINDAKAN SAH SERVER / HASIL KONTROL–VARIAN–PEMBALIKAN =
BUKTI YANG MEMBANTAH HIPOTESIS / BATAS KESIMPULAN =
UUID / HOST FISIK / BYTE PER ARAH / LOSS / TRANSIT =
MATRIKS 01 / 12 / 02 / 012 =
SASARAN A / SASARAN B =
AUD-01–44 / V33-01–12 / RISIKO TERSISA =
G1 / G2 / G3 / G4 / G5 / G6 =
BETA_READY / VPSxxx_LOCKED / BETA_DEPLOYED / PRODUCTION_FINAL =
BUKTI PRIMER / PEKERJAAN TERSISA / TINDAKAN OPERATOR YANG BENAR-BENAR DIPERLUKAN =
~~~

**Mulai eksekusi.** Prioritaskan bukti tujuan upload dan download pada client resmi. Kerjakan perbaikan independen selama investigasi berlangsung. Teruskan sampai seluruh syarat lulus atau semua langkah sah yang tersedia telah dikerjakan dan tersisa hambatan spesifik yang terdokumentasi. Jika bukti tidak memenuhi target, pertahankan NO-GO dan VPSxxx tetap terkunci.
