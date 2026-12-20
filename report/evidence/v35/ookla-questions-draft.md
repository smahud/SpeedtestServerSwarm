# Pertanyaan tertulis untuk Ookla — DRAFT (V35 §3, 20 Desember 2026)

**Status: DRAFT — TIDAK DIKIRIM.** Mandat V35 §3: "siapkan pertanyaan tertulis kepada Ookla
mengenai nonpublishing sebelum peluncuran, dukungan CLI eksplisit untuk UL dan DL multihost,
kontrol endpoint oleh server termasuk koordinator tanpa payload, dan kelayakan daemon
independen. Jangan kirim tanpa mandat." Tidak ada mandat pengiriman hingga dokumen ini
ditinjau operator.

Konteks yang akan disertakan bersama pertanyaan bila operator menyetujui pengiriman:
lisensi/kepemilikan server terdaftar (Server ID 75239, speedtest.lumajangnetworks.my.id),
swarm server mandiri milik sendiri pada jaringan yang terpisah (independent network islands),
kebijakan internal zero-relay (tidak ada node perantara payload), tidak ada modifikasi client
resmi, tidak ada manipulasi DNS/BGP/rute, tidak ada manipulasi hasil pengukuran.

---

1. **Nonpublishing.** Apakah tersedia cara resmi dan terdokumentasi untuk menjalankan
   official Speedtest CLI (khususnya 1.2.0.84 dan 1.3.0.102, Linux x86_64; juga platform
   lain) dalam mode pengujian yang TIDAK menerbitkan dan TIDAK menyimpan hasil —
   mis. tanpa pengiriman ke `saveTestResultUrl` — bagi pemegang lisensi OoklaServer yang
   melakukan acceptance internal atas perubahan perangkat lunak server mereka sendiri?
   Bila ya, mekanisme persisnya untuk versi/mode tersebut apa; bila tidak, apakah ada
   rencana penyediaannya?

2. **UL dan DL multihost dalam satu sesi.** Apakah ada konfigurasi atau kemampuan protokol
   resmi (saat ini atau terencana) yang menyebabkan client resmi bawaan mengirim payload
   unggah DAN unduh satu sesi ke lebih dari satu alamat fisik, dengan hasil tetap menjadi
   SATU sesi resmi — mis. aktivasi `connectionStrategies` dari sisi konfigurasi resmi,
   atau field referral endpoint pada versi protokol di atas 2.11.5.2? Kami menemukan
   respons protokol 2.11.5.2 tidak memuat field alamat/host/port dan mesin multi-server
   hanya aktif dari konfigurasi client; apakah pembacaan kami tepat, dan apakah ada
   permukaan resmi lain yang belum terdokumentasi?

3. **Kontrol endpoint oleh server / koordinator tanpa payload.** Apakah model yang kami
   sebut "koordinator" didukung secara resmi: satu server memengaruhi pemilihan endpoint
   client, sementara server lain membawa payload pengukuran (server koordinator sendiri
   tanpa payload)? Bila model semacam itu tidak ada pada protokol saat ini, apakah ada
   jalur resmi lain untuk memindahkan pemilihan tujuan dari client ke sisi server tanpa
   menyentuh client maupun infrastruktur jaringan?

4. **Daemon independen (drop-in).** Apakah pemegang lisensi OoklaServer diizinkan
   menjalankan implementasi server sendiri yang kompatibel protokol (fungsi setara,
   zero-manipulasi hasil) di depan/dari pada record server terdaftar mereka, dan apakah
   tersedia test kesesuaian (conformance) resmi yang dapat kami jalankan untuk membuktikan
   kompatibilitas tanpa menerbitkan hasil uji ke publik?

5. **Rencana protokol.** Apakah ada perubahan terencana pada protokol OoklaServer
   (kelanjutan dari 2.11.5.2) yang menambahkan field alamat/host pada respons server
   (keluarga HELLO/PING/UPLOAD_STATS), atau mode nonpublishing pada CLI?

Dua puluh empat jam setelah operator menyetujui pengiriman, jawaban atas butir 1–5 akan
dituangkan ke register endpoint-decision sebagai bukti permukaan baru (atau konfirmasi
penutupan) sesuai syarat pembukaan ulang register R1–R5.
