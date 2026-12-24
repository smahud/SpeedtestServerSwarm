# 2026-12-25 — V42 — Vonis akhir investigasi sisi-server

**Sesi:** V42 · **Baseline:** `main` `02ebb245` (V41 final; diverifikasi
segar; CI hijau run #51644812745; nol PR; nol commit pasca-V41).
**Kelas sesi:** audit + dokumentasi + reproduksi lab + probe fleet
baca-saja. Nol peluncuran klien resmi (AUD-44 belum ter-ratifikasi);
nol mutasi host/DNS/Cloudflare/registrasi/fleet/UAEG; nol perubahan
evaluator/ambang/dokumen-terkunci/RC.

Jawaban langsung sepuluh pertanyaan mandat §12.G:

## 1. Apa yang sudah benar-benar berfungsi?

- **Pengganti native OoklaServer (sasaran A):** daemon Go memenuhi
  seluruh perilaku klien terverifikasi B1–B14 — paritas diferensial
  hijau berulang (V21 56 baris; V35; V37 10/10), katalog emisi 51 kasus
  byte-exact terhadap acuan 2.11.5.2 (V40), matriks uji lokal + race
  hijau pada baseline (V42). BERFUNGSI dan LEBIH dari acuan pada
  kapabilitas operasional sisi-server (admission gate, fail-fast,
  health jujur, telemetry byte-nyata).
- **Koordinasi Swarm (metadata):** heartbeat bertanda-tangan (health
  jujur + kapasitas terukur + loss metadata), scheduler lease
  capacity-weighted, gossip P2P snapshot ter-tanda-tangan, direktive
  pending-until-acked, sensus P2P, locator + guest. Seluruhnya
  ter-uji (uji unit + race hijau).
- **Fleet fisik 2/3 node melayani nyata saat ini** (VPS-1 + VPS-2
  `/hello` 200, biner v1.6.0-beta.2 manifest-cocok, journal bersih
  relay) — DAN degraded-mode controller-outage TERBUKTI RUNTIME
  (V42-obs: plane pengukuran bertahan sementara kontrol plane down).

## 2. Apa yang masih belum berfungsi?

- **Kontrol plane fleet:** controller VPS-0 DOWN sejak ±22 Des
  (agen node `pending`, loop retry hidup; guest cache kosong) —
  pemulihan host = operator.
- **Gate acceptance:** G1/G3/ALL_VPS/G5/G6 NOT_VERIFIED; G2/G4 FAIL;
  ADAPTIVE NOT_RUN → BETA_READY NO / VPSxxx LOCKED (tidak berubah).
- **Distribusi satu sesi:** belum ada mekanisme terbukti (lihat §5).

## 3. Apa yang dapat dilakukan server tanpa perubahan eksternal?

Murni sisi-server, tersedia hari ini: admission kontrol per koneksi
(gate F02, conn/per-IP cap), fail-fast port tertutup saat
drain/sakit (B6/S4), identitas/telemetry per sesi byte-nyata,
koordinasi metadata antar-node, scheduler eligibilitas berbobot
kapasitas terukur, steering populasi klien via seleksi latency yang
alami (tanpa manipulasi — PONG-delay DIHAPUS AUD-35), failover
waktu-koneksi saat seleksi bila operator memasang multi-A (B5/S3),
dan merge metadata loss/upload lintas worker. TIDAK tersedia: kanal
mengubah keputusan endpoint klien (RE-6 tertutup dua-sisi).

## 4. Bagaimana seluruh node dapat saling berkoordinasi?

Melalui heartbeat→controller (health/kapasitas/loss metadata, seq
durable, ack directive), snapshot membership ter-tanda-tangan yang
di-gossip antar-peer (berjalan di SEMUA state agen — outage controller
tidak membekukan pengetahuan P2P), direktive maintenance
pending-until-acked, route lease capacity-weighted (satu-satunya
otoritas = controller), dan sensus P2P per-UUID untuk guard — seluruh
METADATA; payload pengukuran tidak pernah transit node lain
(zero-relay dijamin produk + fleet + guard).

## 5. Bagaimana beban dapat didistribusikan secara sah? Satu sesi pakai banyak node?

Pemisahan tegas (deliverable D):
- **Client-population distribution: TERSEDIA** (seleksi B2/B11 +
  availabilitas node; tanpa manipulasi).
- **Connection distribution: belum terbukti untuk klien stok** —
  X1 (per-dial failover refusal-poisoning di bawah multi-A) =
  satu-satunya kandidat koridor, RUNTIME-DECISIVE, menunggu P1;
  S3/B5 failover waktu-koneksi (saat seleksi) tersedia sebagai sifat
  availabilitas dengan keputusan pemakaian multi-A milik operator.
- **Single-session payload distribution (sasaran §0.7): TECHNICAL
  NO-GO UNDER CURRENT CONSTRAINTS** berdiri dari bukti B3/B4/B7/RE-6/
  B12/B10 + larangan relay — satu-satunya pintu pembuka riset yang
  tersisa dalam koridor = X1; status TIDAK dinaikkan tanpa bukti
  runtime pasca-ratifikasi.

## 6. Hambatan yang berasal dari perilaku official client?

(1) Pin-first A record sepanjang sesi (B3/B4; 1.3.0 resolver limit=1
struktural — V40). (2) Retry mid-sesi ke server sama, tanpa
pindah-node (B7). (3) Nol kanal alamat pada protokol respons server
(RE-6 dua-sisi). (4) Engine multi-server = konfigurasi sisi-klien,
default off; dipaksa = modifikasi klien (B12) dan Upload tetap primer
bahkan saat dipaksa (E6h/E6i). (5) Loss channel wajib satu backend
(B10). (6) Blackhole membunuh tes tanpa pemulihan (B6) — server wajib
fail-fast. (7) Tidak ada mode nonpublishing resmi pada klien pin
(gerbang G1 → keputusan definisi P4).

## 7. Hambatan yang dapat diselesaikan oleh project?

- Paritas daemon: sudah selesai (sisa U-16/V35-obs-01 = ratifikasi
  operator; U-14 terikat RC; U-15/U-01 vendor).
- Harness + evaluator + peta + antrean keputusan: ter-deliver
  (V35–V41; reproduksi 4 lingkungan V42).
- Backfill konteks yang tertunda (CURRENT_STATE V41, register §V38–§V40,
  README): DITUTUP sesi ini.
- Yang tersisa adalah eksekusi pasca-P1 (X-series) — murni menunggu
  keputusan operator, bukan keterbatasan engineering.

## 8. Apa yang membutuhkan keputusan operator?

Seluruh antrean P1–P9 tetap berlaku (dokumen
operator-decision-queue-2026-12-25.md, format jawaban siap-isikan):
**P1 ratifikasi AUD-44 (keystone)**; P4 definisi G1 nonpublishing;
P5/D3 multi-A hostname registrasi + disposisi G3 bila X1 gagal; P6
item G2 (U-14/U-15/U-16/V35-obs-01/U-01); P7 drill G4; P8 RC
v1.6.0-beta.3; P9 penerimaan G6. **BARU V42-obs-01: pemulihan host
VPS-0** (prasyarat praktis seluruh lane bukti dan upacara RC — signer
keypair #6 ada di VPS-0).

## 9. Langkah implementasi berikutnya yang paling bernilai?

**Jawaban tunggal: P1 (ratifikasi AUD-44) + pemulihan VPS-0.** Setelah
itu P2 otomatis: eksekusi X1/X2/X3 dengan harness yang sudah tervalidasi
4-lingkungan; hasil menentukan apakah koridor §0.7 terbuka (X1 terbukti
→ bukti steering per-dial + baris G3 terjangkau) atau tetap NO-GO jujur
(X1 terbantahkan → disposisi G3 milik operator). Tidak ada pekerjaan
engineering spekulatif yang sah sebelum itu (mandat §13; larangan
overengineering).

## 10. Vonis akhir

- Investigasi selesai sesuai definisi mandat §14: baseline terverifikasi
  segar; aturan dipahami ulang; perilaku klien dipetakan ulang (tanpa
  temuan baru — B1–B14 tetap acuan); kapabilitas native dievaluasi;
  koordinasi dievaluasi; kandidat distribusi diuji terhadap batasan;
  status tiga jenis distribusi dilaporkan TERPISAH; nol klaim tanpa
  bukti; nol perubahan DNS/client/jaringan; nol relay; nol dokumen
  LOCKED tersentuh; roadmap ke Production Beta tersedia.
- **Production Beta TIDAK otomatis tercapai** — BETA_READY NO /
  VPSxxx LOCKED; seluruh acceptance G1–G6 tetap mengikat; jalur
  kini: pemulihan VPS-0 → P1 → P2 → P4/P5 → P8 → P6/P7 → P9.

Laporan pendukung: [baseline](2026-12-25-server-side-investigation-baseline.md) ·
[kapabilitas native](2026-12-25-native-server-capability-analysis.md) ·
[kelayakan distribusi](2026-12-25-swarm-distribution-feasibility.md) ·
[koordinasi swarm](2026-12-25-swarm-coordination-and-scheduling.md) ·
[roadmap](2026-12-25-target-achievement-roadmap.md) ·
bukti: [evidence/v42-server-side-investigation/](../../evidence/v42-server-side-investigation/).
