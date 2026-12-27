# V53 — Architecture Proposal (usulan arsitektur dari temuan V53)

**Document ID:** SSC-V53-ARCH · **Tanggal:** 2026-12-28 · **Mandat:** §18 (freedom with strict gates), §19 deliverable 16
**Prinsip:** tidak menyentuh dokumen LOCKED, tidak menurunkan evaluator/ambang, tidak membangun fitur yang gerbang protokolnya belum lolos (disiplin P4 V52 tetap). Yang berikut adalah tiga lapis usulan: (I) yang tetap, (II) yang boleh dibangun sekarang, (III) rute kondisional untuk operator.

## I. Arsitektur inti — TIDAK BERUBAH (komitmen eksplisit)

Swarm kontrak §0: Controller VPS-0 (anchor rev 7, signed discovery/locator keeper), native nodes VPS-1/VPS-2 + masa depan VPSxxx, zero-relay data plane, identitas/kepercayaan/enrollment/locator bertanda, Guest Worker metadata-only, atribusi per-UUID (V47) — semua terverifikasi segar (paritas 3/3 hari-ini, E-F end-to-end). Tidak ada Controller kedua, tidak ada NetworkID baru, tidak ada perubahan keputusan beku.

## II. Perubahan engineering yang SAH dan bernilai sekarang (rekomendasi build)

1. **Admission fail-fast saat jenuh (H53-10; perluasan sah S4/B6).**
   - Rancangan: node menghitung headroom lokal (EWMA utilisasi + cap sesi + cap koneksi + CPU threshold sederhana); ketika di atas ambang, listener **menutup koneksi baru (RST)** untuk sesi baru sampai di bawah hysteresis-bawah. Klien resmi yang ditolak pada waktu-seleksi pindah kandidat berikutnya (B11/S3) — distribusi konkuren antar node menjadi perilaku emergent tanpa fabric tanpa relay.
   - Kualitas bukti yang dituntut: skenario lab (2 node + klien resmi nonpublishing instrument per preseden V45 P1(a)) menunjukkan penolakan node-A memindahkan sesi ke node-B dengan atribusi per-UUID; failure isolation: node jenuh tidak memengaruhi sesi berjalan (E8).
   - Status: DESAIN (P2 IMPLEMENTATION_PLAN) — bukan dibangun hari ini.
2. **Routeplane VIP/ECMP → nonaktif-by-default (H53-11).**
   - Fakta audit: satu-satunya aksi scheduler saat ini mengumumkan shared VIP + bobot ECMP — mekanisme yang menuntut fabric eksternal yang DILARANG V30 §2; tidak berefek pada endpoint fisik langsung.
   - Usulan: flag eksperimental `STS_ROUTEPLANE_ECMP=off` default; jadwalkan deprekasi setelah persetujuan operator; dokumentasi arsitektur diperjujurkan ("penjadwalan per-flow fabric tidak lagi jalur aktif; distribusi = seleksi klien + admission").
   - Status: PROPOSAL keputusan operator (antrean).
3. **Watch-cycle P0 diperluas (instrumen, bukan fitur klien):**
   - Probe harian/mingguan: bundle web hash+grep (`upload.connectionStrategies`, `clientAuth`, `getResponseHeader`); CLI config keys; `api/windows/config.php` (diff kunci + daftar server); kanal CLI 12 platform versi baru; hash APK Android (Aptoide katalog) + listing iOS; `sdk/v1/*` kontrak (error-oracle ulang — perubahan kontrak = sinyal); reference channel sha; paritas node `/hello` `/capabilities`; **secret-scan** kategori-lengkap atas setiap evidence baru (tools/v53-secret-scan.py).
   - Trigger alarm → prosedur differential hari-rilis V47 (hello-differential + dial-capture) SEBELUM klaim apa pun.
4. **Instrumen lab reproduksi browser (baru, dari E-A/E-B2):** skrip DNS-lab + hosts-override + CDP capture dipertahankan di evidence; reusable untuk klien web generasi berikutnya.

## III. Rute kondisional (butuh keputusan/otorisasi — disusun agar operator tinggal memilih)

| Rute | Apa yang dicapai | Syarat eksplisit | Sifat |
|---|---|---|---|
| **R1 — H52-10 multi-registrasi satu-metro** | Download multi-node OPERATOR dalam satu sesi web resmi (mekanisme E-D; kandidat = node operator jika top-4 by latency) | Registrasi server tambahan (approval Ookla per node); node pada metro sasaran; keputusan operator; DICATAT: multi-identitas (bukan §1.1), download-only | Jalur paling dekat, tersedia hari-ini |
| **R2 — Speedtest Custom Premium** | Pool = "jaringan pribadi sendiri" (klaim produk resmi Ookla); engine web 3.1.3 → download round-robin lintas node operator; upload per-pemenang-latensi (per-CLIENT natural distribution); klien resmi Ookla tanpa modifikasi | Lisensi berbayar (otorisasi eksternal); verifikasi saat pra-jual: (a) licensee mengendalikan server-list? (b) versi engine custom? (c) apakah node saat ini memenuhi syarat hosting custom; keputusan operator atas perubahan bingkai identitas (bukan 75239/www) | Jalur produk resmi yang terdokumentasi; "own private servers" tercantum di halaman produk Ookla |
| **R4 — C-3' node-controlled steering (OPERATOR-AUTHORIZED 2026-12-28; PASS_LAB CI #918)** | Kombinasi G3 via delegasi: endpoint identitas ter-pin tetap satu-satunya client-facing; worker serve atas namanya (DL direct-return; UL transit-inbound jujur) | Addendum terikat + lab hijau; PASS_REAL = pilot real-VPS ter-gate operator (uRPF provider) + wiring kontrol ter-tanda (route-lease V15+ + lossmeta V27+; slice engineering berikut per sesi paralel) | **Jalur eksekusi utama saat ini** |
| **R3 — Aktivasi platform (D5 mobile/desktop/CLI/web-upload)** | G3-A PENUH berpotensi (jika plan mencakup kedua arah — khususnya scope `speedtest` mobile) tanpa perubahan klien | Otorisasi/keterlibatan resmi dengan Ookla; TIDAK ada jalur teknis operator; watch P0 mendeteksi; payload config mobile = pertanyaan kunci (H53-06) | Di luar kendali operator; dijaga aktif via watch |

**Yang TIDAK diusulkan (tetap REJECTED):** relay/proxy/tunnel/forwarding dalam nama apapun; steering DNS/intersepsi resolver; MITM config klien; modifikasi biner/apk/ipa klien; fabric VIP/anycast/BGP aktif; subtitusi evaluator/klien uji sebagai bukti; registrasi ganda tanpa approval per node.

## IV. Penempatan elemen di peta arsitektur

- Data plane: tidak berubah (direct, zero-relay — dibuktikan ulang semua run V53).
- Control plane swarm: heartbeat/metrics/lease/locator tetap; TAMBAHAN yang diusulkan: sinyal headroom-admission node-lokal di heartbeat (metadata sah), tanpa pernah membawa payload.
- Measurement plane: daemon native tetap drop-in paritas (pin reference unchanged).
- Identitas: model per-UUID tetap; TIDAK ada delegasi identitas baru (RE-6).
- Guest Worker: tetap metadata-only.
