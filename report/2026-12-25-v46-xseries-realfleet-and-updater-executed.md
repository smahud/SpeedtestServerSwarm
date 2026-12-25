# 2026-12-25 — V46 — X-series tuntas di jalur nyata: koridor §0.7 kelas timeout & delay-race DIBANTAHKAN di fleet fisik; failover seleksi kelas-timeout TERBUKTI (sifat availabilitas); state-updater V46 §10.1 (penutupan temuan live V45-09) + RC/deployment; evaluator ketat pada keadaan aktual

**Sesi:** V46 · **Baseline awal:** `main` `00f32ae` (V45 final; CI run #51705882681 SUCCESS diverifikasi segar sesi ini; FETCH_HEAD == HEAD, nol commit pasca-V45) · **Prioritas operator:** CRITICAL · **Kredensial dipakai:** kanal MCP uaeg ketiga VPS (eksekusi fleet berwenang, addendum V45 §1.8), token push GitHub · **Disiplin P1 opsi (a)** (namespace-hosts nonpublishing, diratifikasi 2026-12-25) dipegang pada SEMUA peluncuran klien resmi sesi ini (`persisted=false` dari JSON klien sendiri pada semua run yang selesai; nol hasil terpublikasi).

## 0. Ringkasan satu paragraf

V46 menuntaskan pertanyaan-pertanyaan terakhir yang tersisa pada koridor
§0.7 (satu sesi klien resmi menerima kontribusi payload dari ≥2 node
fisik, tanpa relay) dengan bukti RUNTIME di jalur nyata, bukan lagi
inferensi statis: **kelas kegagalan TIMEOUT (SYN blackhole) DIBANTAHKAN
sebagai mekanisme distribusi mid-sesi** (sesi ABORT — keluaran yang sama
dengan kelas refusal X1), **kelas DELAY-RACE (netem SYN-ACK 250-2000 ms)
DIBANTAHKAN sebagai pembelah per-koneksi** (seluruh payload tetap pada
record terpilih pada empat sweep), dan **failover kelas-timeout PADA
SAAT SELEKSI TERBUKTI di fleet fisik** (satu sesi penuh pindah ke record
kedua — sifat availabilitas, bukan distribusi, konsisten register B4/B5).
Konsekuensi jujur: **Distribusi C = TECHNICAL NO-GO — REAL-FLEET
CONFIRMED untuk ketiga keluarga steering admission sisi-node** pada klien
ter-pin 1.2.0.84/1.3.0.102. Sesi ini juga menutup temuan live V45-09
(rollback binary-swap manual meninggalkan state basi) dengan perbaikan
produk V46 §10.1 (deteksi swap + penyelarasan atomik + subcommand
`--rollback` kelas pertama; lab U12/U13/U14 hijau), upacara RC
v1.6.0-beta.5 + deployment fleet ter-tanda tangan, dan evaluator ketat
pada keadaan aktual.

## 1. X-series jalur nyata (RUNTIME-OBSERVED; bukti: [report/evidence/v46-xseries-runtime/](evidence/v46-xseries-runtime/))

### 1.1 X4a — kelas timeout PADA SELEKSI: failover TERBUKTI (temuan baru 1.3.0)

Mock lane (namespace-hosts; A1 = alamat TEST-NET yang diverifikasi
blackhole SYN dari vantage ini; A2 = mock NetGauge v45 yang identik-byte
dengan bukti V45):

| Skenario | Hasil | Makna |
|---|---|---|
| **X4a** [blackhole, mock] | EXIT=0; seluruh sesi di record ke-2; DL 17,57 GB / UL 1,17 GB; `persisted=false` | **failover kelas connect-timeout PADA SELEKSI ada di 1.3.0.102** — melengkapi kelas refusal (S3/B5); kelas B6 lama ("blackhole → abort") TIDAK berlaku pada lapisan seleksi 1.3.0 |
| **X4a-ctrl** [mock, blackhole] | EXIT=0; pin-first ke mock; record kedua nol payload | kontrol urutan PASS |
| **X4a-2** [blackhole, blackhole2] | EXIT=2 (6,3 dtk) | kontrol abort dua-record PASS |

### 1.2 X4b — kelas timeout MID-SESI: DIBANTAHKAN (abort, kelas yang sama dengan X1)

Jalur fleet nyata (hosts = [VPS-1 publik, VPS-2 publik]; jendela admission
node-side lewat kanal uaeg berwenang + audit trail + verifikasi pembersihan):

- **v6 cold-gate** (admission VPS-1:8080 ditutup SEBELUM peluncuran):
  EXIT=0; `server_ip=VPS-2`; VPS-1 nol payload; VPS-2 (edge)
  DL 1,248 GB + UL 384 MB pada jendela 04:19 — **failover seleksi
  kelas-timeout terbukti di fleet fisik**.
- **v8 gate t+5,65** (instrumen terkoreksi: drop SYN + drain kontinu pool
  half-open): DL 352 MB terlayani pada koneksi established VPS-1 lalu
  **EXIT=2 `{"error":"Cannot open socket"}`** — mid-sesi, dial baru yang
  menghadapi admission-timeout membuat ENGINE ABORT (VPS-2 menerima 31
  koneksi edge, nol payload). **DIBANTAHKAN** — keluaran identik dengan
  kelas refusal X1 (V45).
- v2-v5: iterasi instrumen yang jujur direkam (lihat §1.4) — dua temuan
  lingkungan struktural lahir dari kegagalan-kegagalan ini.

### 1.3 X5 — delay-race per-koneksi: DIBANTAHKAN (empat sweep, nol pembelahan)

tc netem pada VPS-1 (delay SYN-ACK port 8080 saja, jitter, + drain pool):
**250 ms, 600 ms, 1200 ms, 2000 ms** — SEMUA run EXIT=0, `server_ip=VPS-1`,
SELURUH payload di VPS-1 setiap kali (jendela atribusi 04:27-04:32),
VPS-2 nol payload. Throughput menurun (sesuai delay) namun TIDAK SATU PUN
koneksi pengukuran pindah ke record kedua: **mesin engine tidak melakukan
race per-koneksi — sesi mem-pin seluruh koneksi pengukurannya pada record
terpilih.**

### 1.4 Temuan lingkungan struktural (register + operasional; jujur)

1. **Kedua provider memasang L4 edge dengan pool backend HALF-OPEN
   pra-buka** pada port 8080 (bukti: backend upload VPS-2 terbangun 11-15
   dtk SETELAH jendela drop SYN aktif; koneksi tunggal segar TERBLOKIR —
   pool hanya terisi sekitar burst sesi). Instrumen admission yang benar
   = drop SYN + drain `ss -K state syn-recv` (direkam di `x46-gate.sh`).
2. **VPS-2 menjalankan nPerfServer** (beban kerja tidak terkait pada host
   swarm — keprihatinan C5 host-dedicated; NAT :80/:443 milik provider) dan
   **cron operator speedtest loopback tiap 5 menit** (burst 200 GB DL /
   96 GB UL teramati pada satu jendela X5; ip=127.0.0.1). Atribusi node
   WAJIB memisahkan kelas peer (cron/edge/pihak ketiga).
3. **VPS-2 daemon berjalan TANPA SPEEDTESTSERVER_METRICS** (drift fleet;
   diperbaiki sesi ini via kanal berwenang + restart + rejoin, registry
   421→422; dicatat jujur) dan `.env`-nya masih memuat domain master
   V44-superseded (tanpa efek selama locator segar; drift tercatat).

### 1.5 Vonis gabungan V45+V46 untuk koridor §0.7

Ketiga keluarga steering admission sisi-node kini tertutup bukti runtime:
**refusal mid-sesi → abort (X1); timeout mid-sesi → abort (X4b-v8);
delay-race per-koneksi tidak ada di level engine (X5 ×4)**. Satu-satunya
perilaku multi-record pada klien resmi ter-pin adalah failover pada
SELEKSI (refusal S3; timeout X4a/v6) — sifat availabilitas yang mem-PIN
seluruh sesi ke SATU host fisik. **Distribusi C tetap TECHNICAL NO-GO —
kini REAL-FLEET CONFIRMED** (bukan lagi terikat-mock). Per peta jalan V42
§3.3: TIDAK ada fitur spekulatif dibangun dari pembantahan ini; tidak
ada evaluator/ambang yang diubah.

## 2. Perbaikan produk: V46 §10.1 — konsistensi state rollback updater (commit `c5f5837`)

Menutup temuan live V45-09 ("rollback binary-swap manual meninggalkan
installed_version basi; updater menolak konvergensi"):

- setiap simpan LKG kini menulis sidecar versi + sha256
  (`speedtestserver.lkg.ver/.sha256`) — state rollback self-describing;
- commit state atomik (tmp+rename) + sidecar digest state-commit
  (`installed_version.sha256`);
- **deteksi swap manual**: biner on-disk == digest LKG tercatat DAN ≠
  digest state-commit (guard anti-false-positive re-release re-tag —
  kasus sts-v9 di lab) → penyelarasan atomik ke versi LKG → run yang sama
  re-konvergensi lewat kanal ter-tanda tangan;
- subcommand **`--rollback`** kelas pertama (validasi LKG terhadap digest
  tercatat; gagal-tutup pada LKG ternoda/sidecar hilang);
- guard tamper tetap gagal-tutup (dengan carve-out re-release yang
  tercatat).

Lab: **U12/U13/U14/U14b** ditambah; installer+updater lab **ALL PASS
(227)**; go test penuh + vet + gofmt hijau lokal.

## 3. Upacara RC v1.6.0-beta.5 + deployment fleet ter-tanda tangan (TEREKSEKUSI)

Precedent V45 §5.1; signer keypair #6 di VPS-0; seluruh langkah tereksekusi
dan terekam di [evidence/v46-rc-beta5/](evidence/v46-rc-beta5/):

- release-prep commit `b2f63f2` (tag `v1.6.0-beta.5` pada SHA eksak,
  ter-push; VERSION + daemonVersion + installer RELEASE_TAG ×3 + launcher
  + release-pin re-run + T6p/M6) — **CI run #51731663271 SUCCESS pada SHA
  eksak** (check-run `build-test` + `scale-lab` hijau).
- Kit dua-arsitektur dibangun + ditandatangani DI VPS-0 (13 file di
  `/root/rc-v1.6.0-beta.5`; provenance menamai sumber `b2f63f2…`;
  double-build deterministik per arsitektur; digest amd64 `e7a4c3e7…` /
  arm64 `4ae24f7e…` / UPDATER `13bab5d7…` / anchor `b1c483c6…`; manifest
  Ed25519 per arsitektur, SBOM, SHA256SUMS). Transfer via kanal uaeg
  (base64 ter-chunk, ≤700 KiB per panggilan) — **13/13 file diverifikasi
  per digest terhadap inventaris node DAN SHA256SUMS kit**.
- **Rilis GitHub 496985302** (prerelease, 13 aset) dengan verifikasi URL
  hidup dari vantage publik: **seluruh 13 aset byte-identik** (sha256
  unduhan == kit lokal 13/13).
- **Deployment ketiga node via jalur update TER-TANDA TANGAN** (urutan
  VPS-1 → VPS-2 → VPS-0, 12:52 WIB): backup pra-update biner+`.env`+
  updater+`installed_version`+anchor per node; updater on-node disegarkan
  dari URL rilis hidup ter-pin digest `13bab5d7…`; ketiganya
  **`committed 1.6.0-beta.5 (probe passed, last-known-good kept)`**;
  unit aktif; biner on-disk `e7a4c3e7…` == manifest; **sidecar LKG V46
  §10.1 tertulis di ketiga node** (`lkg.ver=1.6.0-beta.4` + digest —
  perilaku baru kini terverifikasi LIVE); registry **3/3 `1.6.0-beta.5`
  healthy + reachable heartbeat segar**; **locator rev 7 terpelihara**
  + guest hidup (discovery ter-tanda tangan: locator_rev 7, node_count 3,
  lease segar s/d 2026-12-31 — lease-keeper V44 tetap hidup pada beta.5);
  hello:200 eksternal vantage nyata ×3. Catatan jujur (transien): pada
  pembacaan pertama ~20 dtk pasca-restart controller, AN-GROUP sempat
  `reachable=False` (health tetap healthy, heartbeat segar) — lag probe
  jendela restart, pulih `True` pada pembacaan berikutnya tanpa
  intervensi.

## 4. Evaluator ketat pada keadaan aktual (jalur yang dapat dieksekusi agen)

**Dieksekusi sebagai mesin** (precedent V45 §5.1): `sessioneval gate`
dibangun dari SHA kandidat eksak `b2f63f2` di VPS-0 dan dijalankan pada
paket keputusan [evidence/v46-rc-beta5/gate-bundle.json](evidence/v46-rc-beta5/gate-bundle.json)
— **keluaran: `overall NOT_VERIFIED` (exit 2)**:
[gate-result.json](evidence/v46-rc-beta5/gate-result.json).

G1 PASS (baris live lane nonpublishing segar; pin terverifikasi; nol
publikasi) · G2 PASS (paritas diferensial + nol item terbuka) ·
G3 **FAIL** (kombinasi 01/12/02/012 tak tertutup — kini dengan pembantahan
REAL-FLEET kelas timeout/delay di atas; disposisi formal tetap klausul
V30 milik operator, evaluator tidak diredam) · G4 PASS (drill V45 +
updater U12-U14) · G5 PASS (RC beta.5 eksak) · G6 NOT_VERIFIED (sign-off
operator). **Overall: NOT_VERIFIED (exit 2) — jujur: seluruh gerbang yang
dapat dieksekusi agen TERTUTUP; tersisa G3 (terblokir semantik dial klien
resmi — D5/D6 watch aktif) dan sign-off G6 operator.**

Catatan jujur tambahan dari eksekusi judge: baris attempt tunggal yang
jujur (`x5-d250-cli-lane`, run fleet X5-d250) membawa bukti klien lengkap
(exit 0, `persisted=false`, klien ter-pin, seleksi eksplisit 75239) dan
rekonsiliasi byte node-side yang UTUH (224.000.000 dl_done +
343.933.216 dl_interrupted + 32.000.000 ul_done + 43.377.244
ul_interrupted di VPS-1 ≈ total klien 529.144.436 / 73.494.756), namun
vonis judge-nya NOT_VERIFIED: jalur pengukuran TCP 1.3.0.102 tidak dapat
diatribusi-UUID-kan menurut perilaku protokol resmi (hello 3-arg
`HI <uuid> <RS256 JWT>` dijawab HELLO tanpa sesi — sesuai katalog wire
V40; UUID sesi `d3918737` hanya terlihat pada jalur udp_loss, 200 event).

## 5. Disiplin

Nol publikasi hasil (semua `persisted=false` dari JSON klien sendiri);
nol mutasi DNS/Cloudflare/registrasi/host publik; seluruh jendela
admission node-side melalui kanal uaeg berwenang dengan audit log +
verifikasi pembersihan (iptables/tc kosong pasca-sesi); nol modifikasi
klien; nol relay (instrumen hanya menyentuh timing ESTABLISHMENT koneksi,
bukan konten payload/latensi terukur/hasil); kredensial tak masuk
bukti; acceptance TIDAK diturunkan; BETA_READY tetap NO (G3 + G6).

## 6. Penutup sesi (pasca-push)

Commit bukti sesi `e8a5825` (upacara + evaluator mesin + register +
dokumen konteks) ter-push ke `main`; **CI run #51737240180 pada SHA eksak
= SUCCESS** (diverifikasi via API GitHub pasca-push; lihat
[REQUIREMENT_TRACEABILITY_V46.md](REQUIREMENT_TRACEABILITY_V46.md) §V46-11). Seluruh item eksekusi V46
tuntas: X-series jalur nyata, perbaikan updater §10.1, upacara RC
v1.6.0-beta.5 + deployment fleet ter-tanda tangan, evaluator ketat
mesin, dan rekonsiliasi dokumen konteks. Item yang tersisa tetap milik
operator (§V46-10): sign-off G6, disposisi formal G3 (klausul V30), dan
item host eksternal — dicatat jujur, tidak dipalsukan.
