# 2026-12-25 — V47-continuation — RC v1.6.0-beta.6 ter-upacara penuh + deployment fleet ter-tanda tangan + BARIS PRODUKSI PERTAMA TER-ATRIBUSI PENUH (nol byte TCP tak-teratribusi di jalur nyata; rantai bukti V47-Q2 tertutup, BUKAN klaim G3); watch diprobe ulang

**Sesi:** lanjutan V47 (sesi penutup antrean operator) · **Baseline awal:** `main` `44d42f8` (V47 final; CI run #51753032238 SUCCESS pada `e0fa1bc` terekam di traceability; nol commit pasca-V47) · **Mandat operator:** `lanjutkan sampai selesai` (kelas mandat penyelesaian penuh — preseden addendum V45 §1; antrean V47-Q1..Q4 dieksekusi sesuai rekomendasi agen yang tercatat) · **Kredensial dipakai:** token push GitHub, kanal MCP uaeg ketiga VPS, signer keypair #6 di VPS-0 (semuanya kanal berwenang yang sudah ada) · **Disiplin P1 opsi (a)** dipegang pada SATU-SATUNYA peluncuran klien resmi sesi ini (`persisted=false` dari JSON klien sendiri; nol hasil terpublikasi).

## 0. Ringkasan satu paragraf

Sesi ini mengeksekusi keputusan antrean operator V47-Q1/Q2 persis seperti
rekomendasi agen yang tercatat: **RC v1.6.0-beta.6 di-upacara penuh**
(release-prep `a907ab6` pada `main` hijau baterai penuh; CI run
**#51787355463 SUCCESS** pada SHA tag eksak dengan satu catatan jujur
flake kelas starvation yang di-re-run tanpa perubahan apa pun; kit
dibangun + ditandatangani DI VPS-0 dengan signer keypair #6, deterministik
dua-arsitektur, semua self-check lolos; transfer uaeg terverifikasi
13/13; **GitHub release 497334313** dengan 13 aset — seluruh URL unduhan
live terverifikasi byte-identik), **deployment fleet via jalur ter-tanda
tangan** pada urutan VPS-1 → VPS-2 → VPS-0 (backup per node; updater
digest-pinned; manifest Ed25519 + sha256 + anti-rollback diverifikasi;
ketiga node `committed 1.6.0-beta.6`, digest on-disk == kit `e344ad7a…`,
LKG sidecars hidup), **verifikasi pasca-deploy** (registry 3/3 beta.6
sehat + reachable + heartbeat segar; locator rev 7; dokumen discovery
ter-tanda tangan segar; hello 200 eksternal ketiga endpoint), lalu
**baris produksi pertama ter-atribusi penuh** (V47-Q2): satu sesi klien
resmi 1.3.0.102 nonpublishing terhadap VPS-1 nyata via hostname
registrasi — EXIT=0, `persisted=false`, result
`95cab2ee-b944-4daf-9ce0-ad47e5a9f253`, **seluruh 865.602.402 byte
payload node ter-atribusi ke UUID sesi yang diumumkan (3-token hello
registration) — UNATTRIBUTED = 0, rekonsiliasi byte dalam toleransi
(DL 106,4% / UL 101,1%)** — celah V46-09 DITUTUP DI JALUR NYATA.
**Evaluator ketat pada keadaan aktual: G1 PASS · G2 PASS · G3 FAIL
(jujur — kombinasi 01/12/02/012 tetap tak tertutup) · G4 PASS · G5 PASS ·
G6 NOT_VERIFIED (sign-off operator).** Watch diprobe ulang segar: D5/D6
kunci tetap absen; kanal CLI 1.3.0.102 tetap terbaru; satu delta jujur
non-material dicatat (`loadedLatency` absen dari config live — blok itu
bukan kunci watch dan kanal loaded-latency sudah REJECTED sebagai permukaan
distribusi H-A8).

## 1. Upacara RC v1.6.0-beta.6 (V47-Q1; bukti: [report/evidence/v47-cont-20261225/](evidence/v47-cont-20261225/))

1. **Release-prep `a907ab6`** pada `main`: bentuk diff identik preseden
   beta.5 `b2f63f2` (VERSION + daemonVersion → 1.6.0-beta.6; F26 re-pin —
   CORE_SHA256 menyegarkan ke `6a21d3da…`, UPDATER_SHA256
   `13bab5d7…`/anchor `b1c483c6…` TIDAK berubah sejak beta.5 karena
   auto-update.sh tak tersentuh; referensi M6/T6p diperbarui). Baterai
   lokal penuh pada SHA eksak: SEMUA HIJAU (build, koherensi versi,
   gofmt, paritas config, R15, ngp12/AUD38/E3, vet, unit -count=1, e2e,
   race 14 paket, cross-build dua arsitektur, sintaks shell, lab
   installer+updater TERMASUK T6p kedua pin == inti tag lokal dan M6
   binary ter-upgrade == 1.6.0-beta.6, guest tsc + 16 vitest). Scale lab
   sandbox: catatan jujur lingkungan (batas pids-cgroup kontainer
   membunuh pembuatan thread pada beban 100 node —
   `fatal error: newosproc` errno=11 — baris 50-node ALL TARGETS MET;
   baris otoritatif 100-node = job CI scale-lab GitHub runner 4-core:
   SUCCESS).
2. **CI pada SHA tag eksak:** workflow `ci` run **#51787355463** —
   SUCCESS. Catatan jujur flake (tercatat di
   `evidence/v47-cont-20261225/ci-verification.txt`): percobaan pertama
   gagal di langkah unit pada
   `TestUDPPortsIndependentBinding`("starvation beyond 30 s") — kelas
   flake runner-starvation yang terdokumentasi pada sumber tes itu
   sendiri (preseden run 49380210839; delta e0fa1bc→a907ab6 TIDAK
   menyentuh internal/native); job di-re-run melalui mekanisme re-run
   GitHub (SHA sama, nol perubahan kode/tes/asersi) dan run selesai
   SUCCESS. Tidak ada tes yang dimatikan/dilemahkan.
3. **Kit VPS-0:** `tools/build-release.sh a907ab6 /root/rc-v1.6.0-beta.6
   /root/rel-key-kp6.pem` — dua-arsitektur double-build deterministik,
   manifest Ed25519 per arsitektur, SHA256SUMS, SBOM, BUILD_PROVENANCE,
   verifikasi round-trip + tamper-negative + pin launcher + anchor:
   semua lolos. (Catatan operasional jujur: percobaan pertama gagal
   `no space left on device` karena tmpfs /tmp 451M penuh sisa sesi
   lama; dibersihkan lalu rebuild dengan TMPDIR=/root/build-tmp — tanpa
   perubahan sumber.) Transfer uaeg terverifikasi 13/13 terhadap
   inventaris node DAN SHA256SUMS kit.
4. **Release GitHub 497334313** (`v1.6.0-beta.6`, prerelease): 13 aset;
   SETIAP URL unduhan live di-fetch ulang dan terverifikasi
   byte-identik 13/13. Body rilis =
   `release-notes-v1.6.0-beta.6.md` (verbatim).
5. **Deployment ter-tanda tangan** (urutan V45 §5.1: VPS-1 → VPS-2 →
   VPS-0): backup pre-update per node (biner + .env + updater +
   installed_version + trust anchor); updater on-node disegarkan dari
   rilis live (digest-pinned); `STS_MANIFEST_URL` — tanda tangan
   manifest Ed25519 + sha256 biner + anti-rollback SemVer diverifikasi
   terhadap trust anchor on-node. Ketiga node: `committed
   1.6.0-beta.6 (probe passed, last-known-good kept)`, unit aktif,
   hello 200, digest biner on-disk == kit amd64 `e344ad7a…`.
6. **Pasca-deploy:** registry 3/3 `1.6.0-beta.6` sehat+reachable
   (heartbeat segar; satu catatan transien jujur kelas yang sama dengan
   V46: reachable=False pertama ~2 menit pasca-restart controller,
   pulih True siklus probe berikutnya tanpa intervensi); locator rev 7
   sumber announce master_api kanonik V44; dokumen discovery ter-tanda
   tangan live di guest worker (updated 2026-12-25T13:11:03Z oleh
   controller beta.6; lease segar s.d. 2026-12-31); hello 200 eksternal
   ketiga endpoint dari vantage publik nyata.

## 2. Baris produksi pertama ter-atribusi penuh (V47-Q2; bukti: [report/evidence/v47-cont-20261225/v47q2-attempt/](evidence/v47-cont-20261225/v47q2-attempt/))

Satu peluncuran klien resmi ter-pin 1.3.0.102 (sha256 `84645c4e…`)
terhadap VPS-1 nyata melalui hostname registrasi resmi
(`speedtest.lumajangnetworks.my.id` — single-A ke 45.126.249.250,
identik keadaan DNS publik hostname itu) pada jalur instrumen nonpublishing
P1 opsi (a) ter-ratifikasi; results.speedtest.net ditolak di loopback
namespace privat.

Hasil: **EXIT=0** · `persisted=false` (diverifikasi dari JSON klien
sendiri) · result id `95cab2ee-b944-4daf-9ce0-ad47e5a9f253` · server
`45.126.249.250` (75239) · klien DL 663.080.083 / UL 158.486.904 byte.

Jendela metrik byte-eksak kedua node (13:13:04–13:13:36Z):
- **VPS-1: 865.602.402 byte payload (11 dl_done + 63 dl_interrupted +
  3 ul_done + 4 ul_interrupted) — 100% TER-ATRIBUSI ke UUID sesi
  `95CAB2EE-B944-4DAF-9CE0-AD47E5A9F253` (bentuk UPPERCASE dari result
  id, sesuai disiplin kasus registry). UNATTRIBUTED = 0.**
- VPS-2: nol payload (hanya conn_open/conn_close/tls_handshake
  latar).
- Rekonsiliasi byte dalam toleransi judge: node DL 705.370.400 vs
  klien 663.080.083 = 106,4% (toleransi 95..110%); node UL 160.232.002
  vs klien 158.486.904 = 101,1% (toleransi 90..115%).
- UUID kanal loaded-latency per-kanal (dua) tercatat terpisah dengan
  dl=0/ul=0 — TIDAK digabung ke atribusi sesi (kelas hitung-kontrol
  UDP, sesuai taksonomi identitas V47).

**Makna:** celah atribusi V46-09 tertutup di jalur produksi — perbaikan
beta.6 (registrasi sesi dari 3-token hello) terbukti bekerja end-to-end
pada klien resmi nyata. **Bukan klaim G3**: distribusi tetap 1-host
per arah (judge jujur FAIL pada syarat ≥2 host per arah; kombinasi
01/12/02/012 tetap tak tertutup). Baris ini memvalidasi RANTAI BUKTI
yang dibutuhkan baris G3 masa depan (mis. bila Ookla mengaktivasi D5)
— dari "NOT_VERIFIED jika terpicu" menjadi "SIAP".

## 3. Evaluator ketat pada keadaan aktual (machine verdict)

`sessioneval gate` dibangun dari SHA kandidat eksak `a907ab6`, dijalankan
terhadap `gate-bundle.json` (kandidat beta.6 + baris attempt pertama
ter-atribusi + g1/g2/g4/g6):

**OVERALL NOT_VERIFIED (exit 2): G1 PASS · G2 PASS · G3 FAIL · G4 PASS ·
G5 PASS · G6 NOT_VERIFIED (sign-off operator).**

G3 FAIL dengan alasan eksak: kombinasi "01"/"12"/"02"/"012" tak tertutup
attempt non-sintetik valid penuh. Perbedaan dari gerbang V46: baris
attempt HONEST kini lolos evaluasi per-attempt G1 dengan rantai atribusi
LENGKAP (baris V46 NOT_VERIFIED pada atribusi). BETA_READY tetap NO.

## 4. Watch re-probe segar (first-party, ~12:03–12:10 UTC)

- Kanal CLI: 1.3.0 tgz → HTTP 200 (last-modified 2026-12-09, tak
  berubah); 1.3.1/1.4.0 → 403. **1.3.0.102 tetap terbaru (H-V47-W3
  UNMET).**
- Config live (4 fetch, UA klien ter-pin): TANPA kunci watch
  (`connectionStrategies`, `reconnectionStrategy`, `firstServerIndex`,
  `serverCount`, `http-download`, `serverHTTPFallback`,
  `clientAuthToken`). **D5/D6 UNMET** — tangkapan mentah:
  `watch-reprobe-live-config-2026-12-25T1203Z.json`.
- Delta jujur non-material: blok `suite.global.loadedLatency` (hadir
  pada tangkapan pagi V47, vantage sekelas) KINI absen pada keempat
  fetch; seluruh struktur lain identik (server ids sama). Materialitas
  bagi target beku: NOL (kanal loaded-latency REJECTED sebagai
  permukaan distribusi — H-A8; blok itu bukan kunci watch) — dicatat
  demi disiplin diff-config.

## 5. Disiplin yang dipegang

Nol publikasi (satu peluncuran klien resmi, `persisted=false`
terverifikasi); nol modifikasi klien; nol relay (semua perubahan
internal server); nol mutasi DNS/registrasi/Cloudflare; nol perubahan
evaluator/ambang; kredensial tak masuk repo (signer key tetap off-repo
di VPS-0); semua perubahan kode sudah tertelusur ke keputusan antrean
operator yang tercatat (V47-Q1/Q2 di-resolve persis rekomendasi agen).

## 6. Sisa item (jujur)

- **G6 sign-off operator** — tetap milik operator (BETA_READY NO).
- **Disposisi formal G3** (klausul V30) — tetap milik operator.
- Item eksternal yang tak berubah: U-15 Host Tester, U-01 engine
  terenkripsi, multi-A publik permanen (keputusan DNS operator),
  VPSxxx deploy manual, higien VPS-2 (workload nPerf + cron loopback +
  duplikat lama `/var/lib/speedtestserver` versi beta.1 yang masih
  menjawab `cat installed_version`).
- Watch D5/D6/kanal: lanjut pada kadensi sesi-agen berikut.
