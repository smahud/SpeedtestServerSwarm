# 2026-12-25 — V42 — Analisis kapabilitas server native (pengganti OoklaServer) pada baseline V41

**Sesi:** V42 · **Metode:** audit sumber (`internal/native` + kawat daemon
`cmd/speedtestserver`) terhadap perilaku klien terverifikasi B1–B14 dan
bukti diferensial/katalog yang sudah ada di register (V21 diferensial 56
baris; V35 kampanye ulang; V37 re-run 10/10; V40 katalog emisi 51 kasus
byte-exact + penutupan dua-sisi RE-6). Nol pengukuran biner acuan baru
dieksekusi sesi ini (kelas: AUDIT-SOURCE + register-evidence; matriks uji
lokal hijau pada pohon yang sama).
**Pertanyaan mandat 6.2 dijawab per-butir di §3.**

## 1. Inventaris kapabilitas plane pengukuran (apa yang SUDAH dimiliki daemon Go)

| Kapabilitas | Implementasi (file) | Status bukti |
|---|---|---|
| Paritas profil NetGauge penuh (HI/HELLO, GETIP/YOURIP strict, CAPABILITIES tetap 2-entri, SERVERID, UPTIME, PING space-only parser→PONG epoch-ms, INITPLOSS session-gate, PLOSS, UPLOAD_STATS TCP+WS, DOWNLOAD byte-exact "DOWNLOAD " prefix+pool+\n, UPLOAD drain + "OK n ms", QUIT, ERROR, three-strikes, HI-JWT silent-close, encrypted-hello→ERROR→plaintext-fallback) | `internal/native/netgauge.go` (975 baris; dispatchCommand L649–866) | Diferensial hijau V21/V35/V37; uji unit hijau (matriks lokal V42) |
| UDP loss responder (LOSS/RECV + binding UUID + drop unannounced-UUID) | `internal/native/udploss.go` (371 baris) | Uji unit + paritas daemon acuan (V40 kategori "UDP RECV client-echo") |
| Mux satu-port multi-protokol (NetGauge plaintext / TLS-wrapped / HTTP / WebSocket di listener yang sama) | `internal/native/mux.go` (501 baris; muxConn/muxPlain/isHTTPHead) + `ws.go` (387 baris, close-code 1000) | Uji unit mux_bind/tls/v20_webclient hijau |
| Kanal loss koheren (INITPLOSS/PLOSS + UDP) harus satu backend dengan engine serving | `netgauge.go` L726–761 + `udploss.go`; `RemoteLossLookup` merge metadata antar-worker (V17 §5) | Uji lossmeta/peerloss hijau; F8a/F8b paritas |
| UPLOAD_STATS per-run GUID (b/e/i frame, 100 ms, cap ~15 s ref; dur/4 idle-grace) | `netgauge.go` + `uploadsessions.go` | uploadstats_cap (V35) hijau; AUD-38 tertutup |
| Manajemen koneksi & batas resmi (MaxConnections 4096, per-IP cap, MaxLine 1 MiB, MaxConnSeconds 3600, ipTracking + GC 5 menit — paritas `OoklaServer.ipTracking.*`) | `server.go` + `ipstats.go` | Uji unit ipstats/bind_all hijau |
| Admission control + gate serving fail-closed (F02): setiap jalur masuk pengukuran (TCP accept termasuk TLS/HTTP/WS + setiap datagram UDP) ditolak hingga callback allowed=true | `server.go` (gate) + `netgauge.go` L487 acquireConn | servinggate_test hijau |
| Fail-fast / port tertutup (V33 Phase 4): StartSuspended — node yang restart ke drain durable TIDAK membuka port (RST) sampai Resume(); Suspend/Resume listener | `mux.go` L26–49 | failfast_lifecycle_test hijau |
| Kesehatan native jujur (F29): ready = semua listener TCP+UDP terikat; selfHealth controller memakai sinyal nyata, bukan status enrollment | `server.go` Ready() + `main.go` nativeReadyHook | F29 terverifikasi register |
| Kapasitas terukur nyata (bukan fabrikasi): ThroughputTotals dari counter atomik send/recv plane native → medan heartbeat CapacityDL/UL | `capacity.go` + `main.go` NativeStats | hijau; telemetry terlihat pada registry fleet (V36) |
| Guard distribusi F04 (opt-in STS_DISTRIBUTION_GUARD=1): sesi terkonsentrasi ditutup bila sensus P2P bertanda-tangan membuktikan nol-bagi; gagal-TERBUKA bila sensus tak lengkap | `distributionguard.go` (248 baris) | distribution_guard_test hijau |
| Web client lane (HTTP legacy assets + /hello 307 host-validasi + fallback cert) | `httpapi` + `fallback_cert.go` | v20/v24-u14 test hijau |

## 2. Kapabilitas kendali plane per-node yang menyentuh perilaku client

1. **Penghematan beban via port tertutup (B6/S4):** satu-satunya jalur
   sah menolak klien baru bagi node tidak sehat = menutup listener
   (Suspend → RST), TIDAK menahannya diam (blackhole membunuh tes ±3 s).
   Tersedia end-to-end (drain directive → StartSuspended/Suspend).
2. **Steering latensi PONG (E5b)** — kelas TERSEDIA pada kode? **TIDAK
   pada produk**: kontrol probe-shape + delay PONG terbatas DIHAPUS
   (AUD-35, V34 §2 — manipulasi seleksi dilarang di produksi DAN run
   bukti). PONG dijawab langsung selalu (netgauge.go L671–675). Yang
   tersisa: bentuk **non-manipulatif** — node sibuk/overload menolak
   koneksi baru via port tertutup (di atas) sehingga populasi klien
   bermigrasi saat seleksi/kegagalan (B5/B11).
3. **Failover waktu-koneksi multi-A (B5/S3)** — kemampuan server-side =
   kelangsungan availabilitas node (port terbuka saat sehat; RST saat
   tidak) — menempatkan beberapa A record pada hostname registrasi
   adalah keputusan operator (P5/D3), bukan mekanisme server.
4. **Identitas & telemetry per sesi:** setiap peristiwa pengukuran
   membawa (ip, port, uuid, bytes aktual) — atribusi jujur byte-nyata
   (dl_done tidak mendahului transfer; upload putus dilaporkan, tidak
   ditelan).

## 3. Jawaban eksplisit pertanyaan mandat §6.2 (satu endpoint logical)

| Pertanyaan mandat 6.2 | Jawaban berbasis bukti |
|---|---|
| Apakah satu daemon dapat mengelola beberapa local serving process? | Arsitektur memungkinkan (executor terpisah root-owned + daemon least-privilege; listener per-port), tetapi BUKTI saat ini = satu proses daemon per node melayani seluruh kanal (TCP+UDP+HTTP+WS) — multi-proses per-endpoint tidak diperlukan oleh perilaku klien dan tidak menambah kemampuan distribusi (klien hanya melihat satu socket). |
| Apakah satu endpoint dapat memiliki beberapa independent local handlers? | YA pada tingkat koneksi: mux.go men-demultiplex plaintext/TLS/HTTP/WS per-koneksi pada port yang sama; setiap koneksi = handler independen. TETAPI handler hanya berbagi SATU physical host — tidak mengubah batasan B3/B4. |
| Apakah koneksi pengukuran dapat dialokasikan berdasar kondisi node tanpa mengubah client? | YA untuk POSITUR: klien yang datang bisa ditolak (gate F02/conn-limit/per-IP cap) atau dilayani penuh — keputusan admission murni sisi-server. TIDAK untuk ARAH: klien memutuskan endpoint yang di-dial (B1–B4); server tidak dapat mengarahkan koneksi ke host lain (RE-6 tertutup dua-sisi). |
| Apakah seluruh koneksi client selalu harus dilayani satu physical host? | UNTUK SATU SESI: ya (B3 pin-first A record; B4 tanpa rotasi; B7 retry ke server sama; RE-6 tanpa kanal alamat; X1 = kandidat terakhir RUNTIME-DECISIVE menunggu P1). ANTAR SESI: tidak — populasi klien tersebar antar node via seleksi B2/B11. |
| Apakah ada mekanisme resmi flow berbeda → backend berbeda tanpa koneksi endpoint baru? | TIDAK ADA pada protokol NetGauge yang dipahami klien pin (katalog emisi 51 kasus: nol field pembawa alamat; RE-6 tertutup dua-sisi V40). Mekanisme demux mux.go hanya memilih TRANSPORT (plaintext/TLS/WS/HTTP), bukan host. |
| Apakah mekanisme itu direct serving atau relay? | N/A — tidak ada mekanisme arah; dan setiap jalur backend = relay = DILARANG (C2; V25/F01 menghapus produk V8; V36 membersihkan fleet). |
| Apakah ada kemampuan belum diperiksa pada source server? | Audit sumber sesi ini: tidak ditemukan kanal baru yang dapat mengarahkan klien stok. `OoklaServer.*` statis: tidak ada kunci yang menyuntik konten pengukuran (V40); CAPABILITIES = tabel tetap; `netgaugeVersionString` satu-satunya teks kanal pengukuran yang dapat diubah server (validasi handshake saja). |
| Apakah ada perilaku client yang mengizinkan server mengarahkan koneksi baru tanpa ubah DNS/client/jaringan? | Kandidat TERSISA dalam koridor = X1 (poisoning cache per-family oleh penolakan mid-sesi di bawah multi-A) — STATIC_SUPPORTED sebagian (jangkar V40: budget 6 retry dial, 0x51 pending, ECONNREFUSED gagal-cepat di dial-layer, limit pertimbangan alamat default 1) namun RUNTIME-DECISIVE — hanya dapat dijalankan pasca-P1. Di LUAR koridor: tidak ada. |

## 4. Kesenjangan paritas yang masih terbuka (honest)

1. **U-16** — deviasi swallows first-burst ±64 KiB per UUID terhadap acuan
   (menunggu ratifikasi operator; analisis V37 §11.4).
2. **V35-obs-01** — penutupan ref passive-discard RST vs Go FIN (idem,
   menunggu ratifikasi; bukti V37-continuation).
3. **U-15** — Host Tester manual (operator + portal Ookla).
4. **U-14** — live-lane web client rerun (terikat RC berikutnya).
5. **U-01** — engine terenkripsi (vendor-gated).
Semua item G2 ini adalah item operator/vendor — tidak ada yang dapat
ditutup agent tanpa keputusan/ratifikasi.

## 5. Vonis

Implementasi native Go pada baseline V41 **memenuhi seluruh perilaku
klien terverifikasi B1–B14** (paritas diferensial hijau berulang) dan
**melebihi** OoklaServer acuan pada kapabilitas operasional sisi-server
yang tidak dimiliki biner resmi (admission gate fail-closed, fail-fast
lifecycle, health jujur, telemetry byte-nyata per sesi, guard distribusi,
koordinasi metadata antar-node — lihat laporan koordinasi). Sisi kendali
arah koneksi (mengarahkan klien stok ke host lain) tetap TIDAK tersedia
pada protokol — sesuai penutupan RE-6 dua-sisi; jalur riset satu-satunya
yang tersisa dalam koridor adalah X1 (menunggu P1).

Tidak ada temuan baru yang mengubah acceptance (BETA_READY NO / VPSxxx
LOCKED).
