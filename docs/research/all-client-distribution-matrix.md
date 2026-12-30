# Matriks distribusi untuk semua jenis klien resmi

**Tanggal:** 31 Desember 2026 · **Branch:** `g3/web-handoff-307`
**Pertanyaan:** untuk tiap keluarga klien resmi Ookla, bisakah satu sesi dilayani langsung
oleh beberapa node, per arah, tanpa melanggar aturan proyek?
**Kenapa ada:** operator mensyaratkan proyek berlaku untuk
[semua jenis klien tanpa pengecualian](../context/OPERATOR_DECISION_ADDENDUM_2026-12-31_ALL_CLIENTS.md).

## 1. Jawaban singkat

- **Semua klien bisa dilayani dengan benar oleh 75239.** Itu bisa dijamin dari sisi server.
  Satu cacat ditemukan dan diperbaiki di branch ini: upload Microsoft Edge terbaca hampir
  lima kali bacaan server resmi (§5).
- **Tidak semua klien bisa dibagi ke banyak node dua arah.** Browser desktop dan tablet
  bisa, lewat handoff 307. CLI, aplikasi, dan upload Edge tidak bisa dari sisi server.
  Browser ponsel tidak punya tahap upload.

## 2. Matriks

"Bisa" berarti langsung dari node ke klien, tanpa relay.

| Klien resmi | Cara mengukur | Download banyak node | Upload banyak node | Kelas bukti |
|---|---|---|---|---|
| Chrome dan browser Chromium desktop selain Edge | HTTPS, `GET /download`, `POST /upload` | **Bisa** (307) | **Bisa** (307) | LAB, 4 kombinasi PASS |
| Firefox desktop | sama | **Bisa** | **Bisa** | LAB, 4 kombinasi PASS |
| Safari macOS dan iPadOS | sama | Bisa di mesin WebKit Linux | Bisa di mesin WebKit Linux | LAB, 4 kombinasi PASS; Safari asli belum diuji |
| Microsoft Edge | download HTTPS, **upload WebSocket** | **Bisa** | **Tidak.** Browser tidak mengikuti redirect untuk WebSocket | LAB, user agent Edge |
| Browser ponsel, Android dan iOS | HTTPS, **tanpa tahap upload** | **Bisa** | Tidak ada upload untuk dibagi | LAB, user agent ponsel |
| CLI 1.2.0 dan 1.3.0 | NetGauge lewat TCP ke satu IP | Tidak lewat handoff. C-3' lulus di lab, terhalang di fleet nyata (§4) | **Tidak** | RUNTIME (B1 sampai B14, E6h/E6i) |
| Aplikasi Windows | mesin SharedSuite, NetGauge | Hanya bila Ookla menyalakannya | Hanya bila Ookla menyalakannya | STATIC; konfigurasi live tanpa kunci multi-server (C60-06) |
| Aplikasi Android | mesin SharedSuite, NetGauge | sama | sama | STATIC; konfigurasi live tidak bisa dibaca, butuh kunci API (C60-04) |
| Aplikasi iOS, aplikasi macOS | belum pernah dianalisis | UNKNOWN | UNKNOWN | [Biner iOS belum diperoleh secara sah](../../report/V53_IOS_REVERSE_ENGINEERING.md) |

Browser tablet diperlakukan mesin web seperti desktop, jadi punya upload dan ikut baris
browsernya.

Bukti lab: [report/evidence/g3-web-handoff-2026-12-31](../../report/evidence/g3-web-handoff-2026-12-31/README.md).

## 3. Kenapa upload CLI dan aplikasi tidak bisa dibagi dari sisi server

1. Klien memilih satu server, me-resolve satu IP, dan semua koneksi menuju IP itu
   ([B1 sampai B14](official-client-behavior-specification.md)).
2. Server tidak punya cara menyebut alamat lain. 551 respons referensi resmi diperiksa,
   nol berisi field alamat
   ([V52](../../report/V52_SERVER_RESPONSE_CONTROL_MATRIX.md)).
3. Mesin multi-server memang ada di klien, tetapi dinyalakan oleh konfigurasi Ookla. Saat
   dipaksa aktif di lab pada CLI, upload tetap 100% ke server pertama (B12, E6h/E6i).
4. Tahap `http-download` di klien 1.3.0 punya klien HTTP sendiri yang tidak mengenal
   header `Location`
   ([D6](official-client-crossplatform-and-dialpath-research.md), baris 87). Jadi 307 juga
   tidak menolong di sana, sekalipun Ookla menyalakannya.
5. Sisanya adalah meneruskan paket lewat VPS-1 atau memindahkan IP. Itu relay atau
   anycast, dan keduanya dilarang (V34 §2, V55-05).

## 4. Yang masih mungkin untuk klien native

| Jalur | Arah | Siapa yang memutuskan | Keadaan |
|---|---|---|---|
| C-3' khusus download: node lain menjawab langsung ke klien, VPS-1 hanya meneruskan permintaan dan ACK | Download | Operator ([H55-04](../../report/V55_RESEARCH_REGISTER.md)) dan penyedia VPS-1 | Lulus di lab V53. Di 75239 terhalang edge penyedia VPS-1, yang memutus sesi dengan balasan dari node lain ([V61](../../report/2026-12-31-v61-execution.md), Q-V61-1) |
| Ookla menyalakan strategi multi-server untuk 75239, atau merilis klien baru | Keduanya, tergantung isi strateginya | Ookla | Belum ada. V60 memeriksa semua kanal, tidak bergerak |

C-3' tidak menyelesaikan upload: paket upload klien tetap masuk ke VPS-1 lebih dulu, dan
meneruskannya adalah relay.

## 5. Yang bisa dan harus dijamin untuk semua klien

Ini berlaku tanpa kecuali, dan setiap perubahan jalur web wajib membuktikannya lagi:

1. Sesi ke 75239 selesai dengan hasil yang benar, dengan handoff menyala maupun mati.
2. Klien yang tidak mendukung handoff tidak merasakan perbedaan apa pun. Mereka tetap di
   jalur native atau WebSocket yang sama; `h2` hanya diberikan kepada klien yang
   memintanya.
3. Angka yang dilihat pengguna sesuai dengan byte di kabel.

Butir 3 gagal di Microsoft Edge sebelum branch ini. Penyebabnya bukan handoff: daemon
menjawab setiap potongan pesan WebSocket sebagai pesan tersendiri, sementara mesin web
menghitung satu paket per jawaban.

| Edge, jalur 100 Mbps, tanpa handoff | Upload di layar pengguna |
|---|---|
| Daemon di `main` | 244,8 Mbps |
| Daemon di branch ini | 50,3 Mbps |
| OoklaServer resmi 2.11.5.2 | 49,2 Mbps |

Angka sekitar 50 Mbps itu batas mesin web sendiri: di Edge ia memulai dengan satu koneksi
dan menunggu jawaban sebelum mengirim pesan berikutnya, pada RTT 60 ms.

## 6. Yang belum diuji

- Safari di perangkat Apple, Edge asli di Windows, dan browser di ponsel sungguhan.
- CLI resmi terhadap node dengan handoff menyala. Di lab hanya protokolnya yang ditiru.
  Jalankan lewat jalur nonpublishing V45 P1 pada irisan S2.
- Klien resmi lain yang belum masuk register mana pun, misalnya aplikasi Apple TV.
