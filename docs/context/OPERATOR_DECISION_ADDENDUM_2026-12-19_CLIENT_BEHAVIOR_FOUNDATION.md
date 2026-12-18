# Operator Decision Addendum — Analisis Perilaku Klien Resmi sebagai Pijakan (2026-12-19)

**Tipe:** Addendum keputusan operator (merekam arahan operator 19 Desember 2026 WIB)
**Prioritas:** mengikat untuk seluruh Reviewer/Executor · **Hierarki:** melanjutkan dan memperjelas addendum network-entropy 2026-12-18 (V30/V31); tidak mengubah ARCHITECTURE_CONSTITUTION.md.
**Arahan sumber:** operator, 2026-12-19: *"anda melakukan kesalahan berulang, semua server side, tidak ada BGP, modifikasi DNS, MITM, dll. yg butuh anda cari tahu adalah perilaku client resmi speedtest apa yg bisa dianalisa dan menjadi pijakan mewujudkan target dari project. bukan over engineering. jangan ada modifikasi yg tidak perlu. project harus bisa menangani perilaku client dari sisi server side dimana project ini dijalankan menggantikan OoklaServer binary official yg di kembangkan dengan swarm"*

## 1. Penegasan larangan (diperluas dari V30)

Seluruh jalur yang menyentuh sisi klien atau fabric dilarang sebagai jalur solusi: BGP/anycast/VIP bersama (V30 §2, tetap), **modifikasi DNS** (termasuk intersepsi resolver klien, pemaksaan resolver, dan manipulasi lingkungan resolusi klien sebagai mekanisme produksi), **MITM** (termasuk injeksi/penulisan konfigurasi live klien dalam bentuk apa pun), dan **over-engineering**. Instrumen lab (mis. hosts-override privat pada namespace, preseden runbook V9) hanya boleh dipakai untuk MENGUKUR perilaku klien, tidak pernah menjadi bagian arsitektur produksi. Klien resmi tetap tanpa modifikasi (V30 §5).

## 2. Pijakan analitis: spesifikasi perilaku klien

Dokumen pijakan baru: [docs/research/official-client-behavior-specification.md](../research/official-client-behavior-specification.md) — seluruh perilaku klien resmi yang terverifikasi (B1–B14) beserta bukti (RE-1..RE-7, suite E0–E6i, F-series, EXP-0, S1–S4) dan konsekuensi sisi-server per perilaku. Seluruh desain swarm wajib merujuk perilaku terverifikasi ini, bukan asumsi.

## 3. Penutupan SAED / register R1–R5

Berdasarkan bukti 2026-12-19, register kelayakan referral endpoint DITUTUP dengan vonis **TECHNICAL NO-GO UNDER CURRENT CONSTRAINTS** (kombinasi teruji: CLI resmi 1.2.0.84 Linux/x86_64 + protokol OoklaServer 2.11.5.2): tidak ada kanal alamat yang dapat diarahkan server ke klien stok — respons protokol berbentuk tetap tanpa field alamat (RE-6), mesin multi-server klien hanya aktif via konfigurasi sisi-klien (RE-1..RE-4; upload bahkan tetap di primer bila dipaksakan — E6h/E6i), dan resolusi DNS dipaku ke A record pertama untuk seluruh sesi (S1–S4). Sasaran B V31 sebagaimana dirumuskan (satu sesi resmi tersebar ke ≥2 host fisik tanpa relay) **tidak dapat dicapai dengan klien resmi tak dimodifikasi di bawah kendala saat ini**. Laporan lengkap: [report/2026-12-19-client-behavior-foundation-executed.md](../../report/2026-12-19-client-behavior-foundation-executed.md).

## 4. Perumusan ulang target yang dapat dicapai (semua murni sisi-server)

1. **Pengganti drop-in binary resmi (sasaran A, prioritas V31):** daemon Go menangani SELURUH perilaku klien terverifikasi (paritas NetGauge, kanal loss tunggal, fallback terenkripsi, batas timeout, fail-fast).
2. **Distribusi per-klien (bukan per-sesi):** tiap node = pulau jaringan independen; klien memilih berdasar latensi PONG — steering latensi (E5b) adalah lever murni sisi-server untuk menyebarkan populasi klien lintas swarm.
3. **Failover waktu-koneksi (S3, opsional):** bila operator memutuskan hostname registrasi membawa beberapa A record node, klien stok otomatis pindah ke record berikutnya bila node menolak koneksi (RST). Sifat: ketersediaan, BUKAN distribusi satu sesi (S1/S2). Keputusan pemakaian tetap pada operator karena menyentuh record DNS hostname milik registrasi sendiri.
4. **Fail-fast wajib (S4):** node tidak sehat HARUS menutup port (RST), bukan menerima lalu diam — blackhole mematikan tes klien dalam ~3 detik tanpa pemulihan.

## 5. Yang tidak berubah

Zero-relay penuh (payload pengukuran tidak boleh transit node lain), klien resmi tanpa modifikasi, hasil tidak direkayasa, registrasi Ookla tidak digandakan, secret tidak masuk Git/log/laporan, dan kriteria kelulusan tidak diturunkan. Tidak ada relay yang dibangkitkan kembali; vonis NO-GO dilaporkan jujur dengan bukti dan contoh reproduksi.

## 6. Eksekusi yang dituntut selanjutnya

1. Spesifikasi perilaku (B1–B14) dijadikan acuan wajib penutupan selisih perilaku daemon Go vs binary resmi (sasaran A).
2. Supervisor node: translate health-failure menjadi closed port (RST), uji dengan skenario S3/S4.
3. Uji riil di VPS-1 (CLI resmi vs daemon Go menggantikan binary resmi) menunggu kredensial akses; bukti riil dicatat ke report/ sebagaimana konvensi.
4. Keputusan operator menunggu: pemakaian multi-A pada hostname registrasi (§4.3) — ya/tidak.
