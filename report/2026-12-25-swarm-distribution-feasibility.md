# 2026-12-25 — V42 — Kelayakan distribusi Swarm: pemisahan tegas tiga jenis distribusi

**Sesi:** V42 · **Metode:** sintesis bukti register yang ada (B1–B14,
S1–S4, E-suite, F-series, D-series, X-series, V40 emission closure) +
audit sumber scheduler/gate + observasi fleet runtime (outage controller
sebagai bukti degraded-mode). Nol peluncuran klien resmi.

Mandat §7 menuntut tiga jenis distribusi dilaporkan TERPISAH dan tidak
dicampur. Status berikut memakai label bukti repository
(TARGET/IMPLEMENTED/PASS_LAB/PASS_REAL/RUNTIME_PENDING/BLOCKED/NO-GO).

## A. Client-population distribution (antarclient / antar-sesi)

**Definisi:** klien berbeda dilayani node berbeda melalui mekanisme
seleksi yang didukung klien resmi (B2: pilih latency PONG terendah;
B11: failover antar-server saat seleksi auto).

**Status: BISA, dan SUDAH BERTINDAK RUNTIME pada fleet.**

- Mekanisme tersedia untuk klien stok (tanpa modifikasi):
  1. **Beberapa server terdaftar terpisah** (setiap node mendaftar
     sebagai server resmi Ookla dengan hostname registrasinya
     sendiri — milik operator; klien auto-select memilih berdasarkan
     latency; failover seleksi B11).
  2. **Kesiapan/availabilitas per node** (port terbuka = ikut
     kompetisi seleksi; port tertutup (drain/sakit) = keluar dari
     kandidat secara alami — B6/S4 fail-fast).
  3. **Ciri jaringan alami** (latency nyata antar pulau jaringan) —
     entropi jaringan justru menyebarkan populasi klien geografis
     ke node terdekat. TANPA manipulasi (PONG-delay buatan dihapus
     AUD-35).
- Bukti runtime: fleet saat ini (2 node melayani mandiri /hello 200)
  + telemetry throughput per-node (registry fleet V36:
  capacity terukur per node). Kelas: capaian arsitektur yang sah,
  bukan klaim distribusi satu sesi.
- Batas jujur: distribusi ini TIDAK membuktikan satu sesi memakai
  banyak node (B3/B4).

## B. Connection distribution (koneksi berbeda dari satu sesi → beberapa node)

**Definisi (mandat §7.B):** hanya boleh dinyatakan bila koneksi
benar-benar berakhir DAN dilayani langsung pada physical node berbeda;
"koneksi banyak pada satu IP/node" TIDAK termasuk.

**Status: TIDAK TERBUKTI untuk klien stok; menunggu X1 (RUNTIME_PENDING
P1).**

- Dasar bukti saat ini:
  - S1/S2 (1.2.0, 3/3 replikasi): seluruh 14–16 koneksi pengukuran
    menuju alamat A pertama yang di-pin; multi-A tidak merotasi (B4).
  - V40 statis (1.3.0): limit pertimbangan alamat resolver default = 1
    (pin-first struktural) — X3 prior naik kelas.
  - X1 (kandidat koridor terakhir): penolakan listener MID-SESI di
    bawah multi-A mungkin memicu poisoning cache percobaan per-family
    sehingga dial berikutnya maju ke record A berikutnya — nol-relay,
    node-controlled. Jangkar statis V40 ada (budget 6, 0x51, gagal-cepat
    ECONNREFUSED); **runtime-decisive; menunggu ratifikasi AUD-44 (P1)**.
  - Konfigurasi engine multi-server klien (round-robin/same-server,
    scope initial/scaled/reconnect) = sisi-klien; dipaksa menyala =
    modifikasi klien = DILARANG (B12; Tier 2 watch D5).
- Catatan historis: bukti PASS_REAL 2026-12-07 (V8/V9) tercatat di
  CONTRACT §0.6 sebagai **bukti historis intermediate super-ceded** —
  jalur ingress-relay DIHAPUS dari produk (V25/F01) dan fleet (V36).
  Tidak boleh dikutip sebagai kemampuan hidup saat ini.
- Preseden runtime yang ADA dan sah: **failover waktu-KONEKSI saat
  SELEKSI (S3/B5)** — klien yang RST-refused pada record pertama
  melanjutkan ke record berikutnya sebelum sesi dimulai. Ini
  availability antar-attempt, bukan distribusi koneksi dalam satu
  sesi yang berjalan; dan penerapannya (multi-A pada hostname
  registrasi milik operator) adalah keputusan operator P5/D3.

## C. Single-session payload distribution (satu sesi → kontribusi DL+UL dari ≥2 node fisik)

**Definisi (mandat §7.C):** kontribusi payload Download DAN Upload
dalam SATU sesi klien resmi dari minimal dua physical node, tanpa relay.

**Status: TECHNICAL NO-GO UNDER CURRENT CONSTRAINTS (berdiri dari
bukti 2026-12-19; register R1–R5/SAED TERTUTUP; dikuatkan dua-sisi oleh
V40).**

Rantai pembuktian penutupan (semua berlabel bukti di register):
1. B3 — klien men-resolve hostname terpilih SEKALI dan mem-pin A
   pertama untuk SELURUH sesi (S1/S2/S3 + F-series).
2. B4 — multi-A tidak merotasi koneksi (S1 3/3; S2 order-flip control).
3. B7 — kegagalan mid-sesi di-retry ke server yang SAMA (E3/E3b/E4,
   RE-5); budget habis = abort (EXIT=2), bukan pindah node.
4. RE-6 (duua-sisi V40) — TIDAK ada field respons server yang membawa
   alamat (katalog wire 51 kasus byte-exact: nol field pembawa alamat;
   klien 1.3.0 tanpa parsing flag capability sama sekali) → referral/
   SAED/R1–R5 INFEASIBLE pada lapisan protokol.
5. B12 — engine multi-server native klien ada tetapi default
   single-server, dikendalikan konfigurasi sisi-klien; dipaksa =
   modifikasi klien = terlarang; dan bahkan dipaksa: DOWNLOAD menyebar,
   UPLOAD tetap 100% primer (E6h/E6i) → distribusi dua-arah arsitektur-
   tidak-tersedia via jalur itu.
6. B10 — kanal loss harus koheren pada satu backend (F8a/F8b).
7. Relay sebagai jalan pintas = DILARANG dan sudah dihapus dari produk
   (V25/F01) + fleet (V36, terverifikasi bertahan reboot).
8. Jalur riset TERSISA dalam koridor: **X1** (connection-level
   refusal-poisoning) — bila terbukti runtime, kontribusi per-dial bisa
   multi-node TANPA relay; ini kemudian mengangkat C ke kelayakan
   berlabel RUNTIME_PENDING. Saat ini belum terbukti → tetap blocker
   jujur (peta ketercapaian V40 §4.3: bila X1 terbantahkan, keputusan
   gerbang G3 milik operator — tunggu D5/D6 aktif, ATAU disposisi
   formal klausul V30).
9. D7 MPTCP tertutup statis platform-luas (V39; macOS tanpa simbol
   MPTCP; pemaksaan = modifikasi lingkungan klien — terlarang).

**Yang TIDAK dihitung sebagai bukti C (mandat §7.C — daftar larangan
mengutip):** banyak node aktif; banyak koneksi control-plane; banyak
traffic; banyak TCP connections; Download-saja tersebar; ada relay;
simulasi namespace. Seluruhnya dipatuhi laporan ini.

## D. Algoritma distribusi beban: evaluasi terhadap pekerjaan yang BENAR-BENAR dapat dialokasikan server

Mandat 6.4 melarang klaim scheduler membagi payload satu sesi bila
klien tidak menyediakan mekanisme — evaluasi jujur per kandidat:

| Algoritma | Objek alokasi yang sah | Status |
|---|---|---|
| Weighted capacity (NormalizeWeight arah-lemah, bukti 0.1 Mbps bertanda-tangan pada lease) | Alokasi ANNOUNCEMENT/eligibilitas node pada fabric kendali (route lease) + bobot telemetry | IMPLEMENTED (routescheduler.go; PASS_LAB) |
| Least active connections / least utilization / direction-aware | POSITUR: keputusan admission node lokal (gate F02 menolak klien baru saat beban tinggi) | KERANGKA tersedia (health/capacity/conns terlaporkan di heartbeat); kebijakan penuh = beban sisi-policy pasca bukti X1/P5 |
| Health-aware admission (node sakit tidak menerima pekerjaan baru) | Admission + fail-fast port tertutup | IMPLEMENTED (selfHealth draining→gate; StartSuspended; PASS_LAB; paritas desain diperkuat observasi fleet outage) |
| Capacity reservation / congestion-aware / failure-aware | Metadata kontrol-plane (capacity/health/error rate per heartbeat) | Sebagian IMPLEMENTED (heartbeat membawa seluruh sinyal; P2P sensus F04); pemakaian penuh untuk ARAH sesi tidak mungkin sebelum X1 |

**Batas tegas (dipatuhi laporan ini):** scheduler TIDAK dinyatakan
membagi payload satu sesi; scheduler mengelola (i) eligibilitas serving
per node, (ii) bobot pada fabric kendali, (iii) metadata pengambilan
keputusan. Distribusi payload satu sesi tetap mengikuti status C di
atas.

## E. Ringkasan vonis

- A (client-population): TERSEDIA & bertindak (tanpa manipulasi).
- B (connection): belum terbukti untuk klien stok; X1 satu-satunya
  kandidat koridor, menunggu P1; S3/B5 failover waktu-koneksi pada
  seleksi tersedia (keputusan operator P5/D3).
- C (single-session payload): TECHNICAL NO-GO UNDER CURRENT CONSTRAINTS
  (register tertutup; X1 = satu-satunya pintu pembuka yang tersisa,
  statusnya RUNTIME_PENDING P1, TIDAK dianggap tercapai).
- Tidak ada ambang/gerbang diubah; tidak ada klaim tanpa bukti.
