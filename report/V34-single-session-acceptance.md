# V34 — Single-session acceptance: mandat satu sesi resmi, banyak VPS independen, tanpa relay

**Tanggal:** 19 Desember 2026 (WIB) · **Sesi:** eksekusi MASTER PROMPT V34 dari HEAD aktual
**Baseline awal:** `main` = `0d61f0599c727d4a2e5d613562eb9f64240d727e` (diverifikasi live: CI run `50449392873` hijau; release `v1.6.0-beta.2`; tag terakhir `v1.6.0-beta.2`)
**Peran:** Agent Executor sekaligus Reviewer · **Mode:** evidence-first, read-only pada fleet, tanpa mutasi host produksi
**Prinsip:** target tidak diubah, acceptance criteria tidak diturunkan, VPSxxx terkunci.

---

## 0. V34 EXECUTION SUMMARY (format §9 mandat)

```text
HEAD / RC SHA / DIGEST / URL CI = 0d61f05 (awal) -> 78d12ba7c5bce27491a8ed027d6dfcebf1b5c77c (akhir, 3 commit sesi ini); CI run 50476702719 pada exact SHA 78d12ba = SUCCESS (build-test + scale-lab, https://github.com/smahud/SpeedtestServerSwarm/actions/runs/50476702719); RC TIDAK dipotong (signing key di bawah operator + gate G1/G3/G5/G6 gagal)
BUKTI CLIENT DAN PROFIL DEFAULT / ID 75239 = TIDAK ADA sesi client resmi baru (peluncuran DIBLOKIR — AUD-44: tidak ada mode nonpublishing pada CLI 1.2.0.84 maupun 1.3.0.102; mocking hosts/DNS dilarang V34 §2; insiden 7-hasil-ter-publish tidak diulang). Profil default diverifikasi ulang secara PASIF: config LIVE 2026-12-19 (evidence AUD-43 §3) — tanpa connectionStrategies, tanpa field baru
SUMBER TUJUAN SOCKET UL DAN DL = rantai 7 mata rantai berbukti (evidence/v34/aud43-endpoint-decision-sources.md): daftar kandidat = config LIVE milik Ookla (bukan server); seleksi = latensi PONG terendah; resolusi SEKALI + pin A record PERTAMA; SEMUA koneksi DL/UL/loss/stats ke alamat ter-pin; reconnect ke server yang sama; failover antar-alamat hanya saat RST connect-time (memindahkan seluruh sesi); UL 100% primer bahkan saat mesin multi-server native dipaksa. SERVER TIDAK PUNYA KENDALI atas pilihan tujuan
TINDAKAN SAH SERVER / HASIL KONTROL–VARIAN–PEMBALIKAN = TIDAK ADA varian sah yang tersisa: protokol tanpa field alamat (RE-6 + verifikasi statis segar), config client di luar kendali server, DNS ter-pin. Eksperimen differential DAEMON tetap dijalankan sah (AUD-38: acuan ter-pin LIVE di lab) — kontrol-vs-kandidat penuh dengan bukti primer
BUKTI YANG MEMBANTAH HIPOTESIS / BATAS KESIMPULAN = H1 TERBANTAH (B3/B4/S1/S2 pin-first; B7/E3/E4 retry alamat sama; S3 failover memindahkan seluruh sesi); H2 TERBANTAH (B9/RE-6; mesin multi-server client-side RE-1..4; UL tetap primer E6h/E6i); H3 DITELITI tanpa perubahan material (client 1.3.0.102 bcc05cbb15 dianalisis statis: changelog hanya perbaikan platform/transport; mesin strategi/protokol/opsi identik). Batas: terikat kombinasi teruji (CLI 1.2.0.84 + 1.3.0.102 Linux x86_64, protokol 2.11.5.2)
UUID / HOST FISIK / BYTE PER ARAH / LOSS / TRANSIT = TIDAK ADA sesi resmi baru (lihat G1); inventaris fleet read-only 2026-12-19T09:25Z: 3/3 node sehat, digest proses 2e0ddb46… == manifest beta.2, heartbeat segar; TRANSIT: VPS1 menjalankan ingress-relay V8 ENABLED (residual STS_DISTRIBUTOR_BACKENDS) — TIDAK ada koneksi backend aktif pada snapshot, machineries hidup (temuan kritikal, aksi operator #1)
MATRIKS 01 / 12 / 02 / 012 = TIDAK DIUJI (butuh sesi client resmi = BLOCKED AUD-36/44) — seluruh baris §7 menahan kelulusan
SASARAN A / SASARAN B = A: differential baru terhadap acuan ter-pin DIEKSEKUSI (AUD-38): 1 divergensi perilaku BARU ditemukan dan DITUTUP (cap ~15 s stream UPLOAD_STATS + baris sampel pertama segera), 1 deviasi U-16 dipertajam (swallow ~64 KiB per-UUID deterministik), sisanya MATCH (dur/4, discard in-stream, atribusi lintas koneksi, ERROR upload kedua, interval di-clamp 100 ms); item terbuka tetap U-14/U-15/U-03/engine terenkripsi (BLOCKED host/otorisasi). B: TECHNICAL NO-GO UNDER CURRENT CONSTRAINTS (ditegaskan dengan bukti primer segar; TIDAK digantikan distribusi populasi — fitur steering V33 DIHAPUS, AUD-35)
AUD-01–44 / V33-01–12 / RISIKO TERSISA = AUD-32..44 dieksekusi individual (register §V34); AUD-01–31 dipertahankan; V33-01..12 dipertahankan dengan supersesi tercatat (V33-06/07 -> AUD-35); risiko tersisa: VPS1 residual relay (operator), cron pengukuran VPS2 (operator), nPerf/ZeroTier companion (operator), cert controller statis (operator), U-16 swallow (deviasi terdaftar), PASS_REAL lifecycle (butuh host)
G1 / G2 / G3 / G4 / G5 / G6 = G1 FAIL (BLOCKED nonpublishing) / G2 PARTIAL (differential hijau, acceptance resmi pradeployment belum lengkap) / G3 FAIL (NO-GO, matriks §7 tidak teruji) / G4 PARTIAL (regresi baru lulus; keamanan/outage lab lulus; tanpa blocker code baru; fleet temuan residual relay menunggu operator) / G5 FAIL (RC belum dipotong — signing operator; CI SHA final diverifikasi pasca-push) / G6 FAIL (runbook VPSxxx + penerimaan operator belum)
BETA_READY / VPSxxx_LOCKED / BETA_DEPLOYED / PRODUCTION_FINAL = TIDAK (NO-GO) / TERKUNCI / TIDAK / TIDAK
BUKTI PRIMER / PEKERJAAN TERSISA / TINDAKAN OPERATOR YANG BENAR-BENAR DIPERLUKAN = evidence/v34/ (manifest SHA-256); lihat §13–14 di bawah
```

---

## 1. Executive summary dan verdict

Sesi ini mengeksekusi mandat V34 dari HEAD nyata tanpa menurunkan satu pun acceptance criteria:

1. **Pertanyaan penentu §4 dijawab ulang dengan bukti primer segar** — bukan dengan pengulangan eksperimen terlarang, melainkan verifikasi RE statis pada biner client ter-pin (provenance CDN resmi diverifikasi), observasi pasif config LIVE, dan analisis diferensial client resmi TERBARU (1.3.0.102, ditemukan pada CDN; VPS2 sendiri memakainya). Hasil: **tidak ada tindakan sah server yang dapat memindahkan payload UL (atau DL) satu sesi ke alamat fisik kedua.** H1/H2 terbantahkan untuk kombinasi teruji; H3 diteliti tanpa perubahan material. Vonis NO-GO teknis ditegaskan; register R1–R5 tetap tertutup; kondisi pembukaan ulang tercatat presisi (evidence §5).
2. **AUD-32..44 dieksekusi penuh** (register §V34): tiga defek lifecycle REPRODUSI + DIPERBAIKI dengan regresi red/green (ack palsu Resume; konflasi RST/timeout; partial port set), satu penghapusan fitur sesuai larangan mandat (delay PONG — fail-closed untuk nilai knob lama), satu kampanye diferensial terhadap biner acuan ter-pin yang menemukan dan menutup satu divergensi perilaku baru (cap ~15 s UPLOAD_STATS) plus mempertajam deviasi U-16, dan satu pengulangan berpasangan scale-lab (AUD-42).
3. **Inventaris fleet read-only pertama sejak V31** — menemukan **residual relay V8 yang MASIH AKTIF pada VPS1** (endpoint resmi 75239): temuan kontraktual kritikal yang menjadi aksi operator #1 (akses sesi ini read-only sesuai mandat).
4. **Rilis TIDAK dipotong** (nomor berikutnya per prosedur: v1.6.0-beta.3): kunci penandatanganan di bawah operator, akses fleet read-only, dan gate G1/G3 gagal — BETA_READY = NO-GO, VPSxxx tetap terkunci.

## 2. Baseline exact SHA, CI, release, artefak

- `main` HEAD awal `0d61f05` bersih (tanpa perubahan tak terkomit); branch lain `v23/zero-relay-closure` tidak disentuh.
- CI run terbaru awal sesi: `50449392873` pada `0d61f05` = SUCCESS (build-test + scale-lab; job fabric sudah dihapus V33).
- Release `v1.6.0-beta.2` (2026-12-14) tidak diubah; tidak ada tag baru sesi ini.
- Mandat disimpan in-repo: `docs/context/MASTER_PROMPT_V34_SINGLE_SESSION_ZERO_RELAY.md` + transkrip verbatim `report/evidence/v34/mandate-transcript.md`.

## 3. Preflight nonpublishing (AUD-44) — peluncuran client resmi DIBLOKIR

- CLI 1.2.0.84: halaman opsi (man page bundel) TIDAK memuat opsi nonpublishing; config LIVE selalu membawa `saveTestResultUrl` (hasil dipublish secara default).
- CLI 1.3.0.102 (baru): halaman opsi IDENTIK dengan 1.2.0.84 (diff hanya changelog + lisensi zlib) — tidak ada mode nonpublishing baru.
- V34 §2 melarang mocking hosts-file/resolver/intersepsi — jalur nonpublishing artifisial tidak tersedia.
- Konsekuensi: sesi client resmi baru TIDAK dijalankan; matriks fisik §7 dan G1 tertahan. Insiden 7-hasil-ter-publish (ID 43356) tidak terulang. Status: BLOCKED, bukan diakali.

## 4. Penelitian §4 — sumber keputusan endpoint (bukti primer segar)

Dokumen bukti lengkap: [evidence/v34/aud43-endpoint-decision-sources.md](evidence/v34/aud43-endpoint-decision-sources.md). Ringkasan vonis:

| Hipotesis | Vonis | Dasar penentu |
|---|---|---|
| H1 — pool endpoint diketahui dipakai ulang untuk UL tambahan | **TERBANTAH** (kombinasi teruji) | Pin-first A record (S1 3/3, S2 order-flip); retry/reconnect selalu alamat sama (B7/E3/E4); failover RST memindahkan SELURUH sesi (B5/S3) — tidak pernah memecah |
| H2 — semantik protokol resmi menerima endpoint tambahan | **TERBANTAH** (kombinasi teruji) | Respons protokol berbentuk tetap tanpa field alamat (RE-6 + verifikasi strings/RTTI segar); mesin multi-server (`connectionStrategies`) client-side, default OFF (config LIVE 2026-12-19 tanpa field itu); UL tetap primer meski dipaksa (E6h/E6i) |
| H3 — versi/platform/transport lain berperilaku tambahan bawaan | **DITELITI — tidak ada perubahan material** | 1.3.0.102 (bcc05cbb15, 2026-11-11) dianalisis statis: changelog = perbaikan platform/transport semata; RTTI strategi identik; set protokol identik; `serverHTTPFallback` (field daftar milik Ookla) ada di KEDUA versi dan absen dari config live |

**Sasaran B tetap TECHNICAL NO-GO UNDER CURRENT CONSTRAINTS** untuk kombinasi teruji. Target TIDAK diubah menjadi distribusi populasi; justru sebaliknya — satu-satunya mekanisme distribusi-populasi buatan (PONG delay) kini DILARANG dan dihapus (AUD-35). Kondisi pembukaan ulang register: (1) client resmi baru yang mengubah mesin strategi/default, (2) perubahan config live resmi yang mengaktifkan connectionStrategies/field tujuan, (3) perubahan protokol acuan dengan field alamat, (4) platform belum teruji yang menunjukkan pemilihan endpoint terkendali server — masing-masing menunggu otorisasi operator.

## 5. AUD-35 — penghapusan delay PONG (larangan V34 §2)

- `internal/native/pongsteer.go` + `pongsteer_test.go` DIHAPUS; diskriminator probe-shape dihapus dari `netgauge.go`/`mux.go`/`server.go`; wiring `main.go` dihapus.
- `STS_PONG_STEER_CAPACITY_MBPS` = **CONFIG_INVALID untuk SEMUA nilai** (`validateNoSelectionDelayConfig`, dipanggil berdampingan guard F01) — `.env` lama tidak dapat menghidupkannya diam-diam.
- Telemetry kapasitas sah DIPERTAHANKAN (capacityTracker EWMA heartbeat tidak berubah).
- Regresi: matriks penolakan 7 nilai (termasuk nilai yang SAH di V33) + `TestPongNeverArtificiallyDelayed` (25 PING probe-shaped beruntun; RTT terburuk terukur 51,674 µs << ambang 150 ms) + `TestPongImmediateAfterSessionCommandsToo`.
- Dokumen aktif diselaraskan (`.env.example`, configuration-reference, START_HERE, CURRENT_STATE, komentar CI). Supersesi V33-06/V33-07 dicatat di register.

## 6. AUD-32/33/34 — integritas lifecycle (reproduksi → regresi merah → perbaikan → hijau)

**AUD-32 (acknowledgment Resume).** Defek direproduksi merah: pada kode pra-perbaikan, Resume dengan rebind gagal (port sibuk) tetap memajukan watermark ack (`applied=2 opHigh=2`) dan menghapus status drain durable sementara port tetap tertutup — controller menerima "applied" palsu. Perbaikan: transisi listener masuk KE DALAM critical path aplikasi durable (`OnDirective` kini mengembalikan error; kegagalan menolak direktif seluruhnya — tanpa penulisan durable, tanpa ack, status drain dipertahankan, controller mengirim ulang; retry setelah port bebas berhasil bersih — teruji); kegagalan persist SETELAH transisi sukses dikompensasi (revert listener agar tidak pernah menyimpang dari durable). Regresi: `resume_ack_lifecycle_test.go` (3 tes, red/green terbukti) + `TestResumeWithBusyPortKeepsAllClosed` (native: kedua port tetap tertutup saat satu port sibuk; pemulihan setelah port bebas).

**AUD-33 (RST vs timeout vs error lain).** Helper bukti fail-fast lama (`dialRefused`) memperlakukan SEMUA error dial sebagai "refused" — port blackhole (timeout) akan LULUS suite fail-fast, padahal blackhole adalah kondisi pembunuh B6/S4 yang justru harus dicegah. Kini hanya `ECONNREFUSED` (RST cepat) yang dihitung refused; timeout/error lain gagal tutup (fail-closed); durasi diperiksa (refusal lambat ditolak). UDP tetap diuji menurut semantiknya (bounded-wait silence). Regresi: `TestDialClassificationSeparatesRefusedFromTimeout`.

**AUD-34 (bind semua endpoint sebelum melayani).** `bindAllLocked` lama memulai accept loop SEGERA setelah tiap bind sukses — jendela partial port set ada (benturan port terakhir bisa menyisakan port pertama melayani). Refactor: seluruh set TCP+UDP di-bind dulu (lokal), accept loop + responder UDP baru berjalan SETELAH semua terikat; kegagalan menutup semua bind lokal tanpa merekam apa pun. Regresi: benturan port TCP terakhir dan benturan UDP (port TCP tidak pernah melayani). Red-proof jujur: varian eager lama menunjukkan koneksi kernel-backlog pada jendela bind (dial connect) namun koneksi TERLAYANI (balasan HELLO) tidak berhasil direproduksi dalam 12 percobaan (jendela µs) — fix tetap menghapus kelas cacat secara struktural; artifact kernel-backlog didokumentasikan di komentar tes.

## 7. AUD-38/39 — diferensial NGP-12/UPLOAD_STATS/dur-4/byte-paralel terhadap acuan ter-pin

Biner acuan **OoklaServer 2.11.5.2 build 2026-06-04.1737.7d0993d** (sha256 `f19e5ed240dc185bcaf6ca96e0fa40d5ee53e3a543f4c562082ac0d8d92f027a` — tersedia pada repo induk, diverifikasi) **dijalankan LIVE berdampingan dengan daemon Go** (alias loopback terpisah). Kampanye: S1–S5 + E1–E6 + D1–D4 (transkrip mentah: [aud38-ngp12-differential-raw.json](evidence/v34/aud38-ngp12-differential-raw.json)).

Hasil:
- **MATCH**: handshake penuh (HELLO/GETIP/CAPABILITIES/SERVERID/UPTIME/PING byte-identik); ack `{"t":"u"}`; kadens sampel 100 ms (argumen interval di-clamp); idle close dur/4 (E1: 1000 ms kedua engine); discard senyap command in-stream (S4); ERROR untuk UPLOAD kedua pada koneksi sama (D2); atribusi per-UUID lintas koneksi paralel (struktur b/e/i).
- **DIVERGENSI BARU — DITUTUP**: stream UPLOAD_STATS dengan byte tersertifikasi **ditutup acuan pada ~15 s dari mulai stream** (151 sampel e=0..15000; close bersih 15011–15016 ms; robust terhadap dur 2000/4000/8000 dan upload terlambat t=10 s) — daemon Go semula stream TANPA batas. Klaim V31b "berjalan sampai client disconnect" **DIGUGURKAN**. Fix: `uploadStatsStreamCap = 15 s` + baris sampel pertama SEGERA saat byte ada di awal (sesuai bukti waktu-presisi acuan). Regresi: `TestUploadStatsStreamCap15s` (151 sampel; close 15,0007 s) + `TestUploadStatsIdleGraceUnchanged`.
- **U-16 DIPERTAJAM**: swallow ~64 KiB acuan adalah **deterministik per-UUID first-burst** (bukan "race" seperti klasifikasi lama): koneksi upload PERTAMA sesi menelan 65502–65549 byte (tergantung chunking TCP); koneksi kedua TIDAK ditelan ulang (D1); chunk kecil pertama ditelan + ~14 byte lanjutan (D4); balasan `OK n` tidak terpengaruh. Tetap deviasi terdaftar — replikasi byte-exact lintas chunking mustahil; tidak diimplementasikan approximate (itu malah menciptakan divergensi deterministik baru).
- **AUD-39**: klaim-klaim V31b (dur/4 deterministik, discard in-stream, atribusi paralel) DIULANGI SAH dengan bukti primer segar — kekosongan evidence tertutup.

## 8. AUD-42 — pengulangan berpasangan scale-lab

Bukti: [scale-lab-paired-2026-12-19.json](evidence/v34/scale-lab-paired-2026-12-19.json). Dua run berpasangan back-to-back, beban sama (30 node — kontainer eksekusi 4 GB/2-CPU tidak memuat konfigurasi 100-node CI; percobaan 100-node gagal sumber daya dan didokumentasikan):

| Metrik | run1 | run2 |
|---|---|---|
| throughput regression (swarm vs standalone) | 6,04% | 6,49% |
| server CPU ms/MB (baseline / swarm) | 0,1106 / 0,1131 | 0,1104 / 0,1131 |
| CPU overhead | 2,0% | 2,4% |
| konvergensi 30 anggota | 6,0 s | 6,0 s |
| pemulihan controller | 1,0 s | 1,0 s |

- Spread antar-run 0,44 pp — jauh di bawah delta itu sendiri: regresi 6,0–6,5% STABIL pada runner ini pada skala 30; bukan noise pengukuran.
- Angka 10,74% yang dirujuk operator berasal dari run lama dengan beban/runner berbeda; arsip F23 100-node CI (2026-12-05) mencatat 28,24% dengan overhead CPU 4,10% pada generasi runner berbeda — **delta throughput bersifat runner- dan beban-dependent** (didominasi penjadwalan runner), sedangkan metrik beban-independen (CPU/byte, 2,0–2,4%, target ≤5%) konsisten hijau.
- Sesuai mandat: TIDAK dijadikan kecepatan internet fleet; TIDAK ada ambang baru ditetapkan (keputusan operator).

## 9. Inventaris fleet read-only (§6.2)

Snapshot **2026-12-19T09:25Z** via UAEG MCP resmi (bundle read-only; TIDAK ada mutasi host). Bukti: [fleet-inventory-vps0/vps1/vps2-2026-12-19.txt](evidence/v34/). Temuan:

1. **3/3 node sehat**: VPS0 (controller+node `n-878cd6ff…`), VPS1 (node resmi `n-41c463c2…`, endpoint speedtest.lumajangnetworks.my.id), VPS2 (node `n-d9da0edc…`, kudus.an-group.my.id) — semuanya v1.6.0-beta.2, digest proses `2e0ddb46…` == manifest rilis, heartbeat/membership segar, kapasitas terlapor (VPS2 DL 154/UL 47 Mbps dari cron pengukuran).
2. **TEMUAN KRITIKAL — residual relay V8 AKTIF di VPS1**: `.env` memuat `STS_DISTRIBUTOR_BACKENDS=vps0@125.164.211.195:8080`; journal membuktikan `DATAPLANE: V8 ingress-relay INTERMEDIATE mode` + `distribution: enabled` pada SETIAP start (≥2026-12-18). Binari beta.2 (pra-guard-F01-final) masih menghormati kunci itu. Pada snapshot TIDAK ada koneksi backend terbentuk (tidak ada transit berlangsung), tetapi mesin relay hidup di endpoint resmi 75239 — pelanggaran mandat zero-relay di produksi. **Akses sesi read-only sesuai mandat → aksi operator #1: hapus kunci itu dari `.env` VPS1** (build baru menolaknya CONFIG_INVALID — DAFTAR PENTING untuk runbook upgrade: tanpa penghapusan, daemon baru akan menolak start).
3. TLS: VPS0 controller pair statis (notAfter 2027-03-11 — keputusan renewal operator tertunda sejak V31); VPS1 `*.lumajangnetworks.my.id` 2027-03-10; VPS2 `*.an-group.my.id` 2027-02-03 (certbot).
4. Cron pengukuran VPS2: official CLI 1.3.0.102 `/usr/bin/speedtest` setiap 5 menit (CPU-quota 10%) + per jam, `-o kudus.an-group.my.id` — ±288 hasil ter-publish/hari ke speedtest.net atas endpoint sendiri. Menunggu review operator (kebijakan dedicated-host + risiko persyaratan hosting Ookla).
5. Layanan pendamping pihak ketiga: nPerfServer (VPS1+VPS2, port 8081/8443), ZeroTier + zt-moon cron — menunggu review operator (lanjutan temuan V31).
6. Residual: direktori instalasi duplikat VPS2 (`/opt/speedtestserver`, service inactive) menunggu pembersihan operator (temuan V19); tree OoklaServer legacy VPS1 (termasuk `edgeHandoffUrl` pada properties legacy yang TIDAK dipakai daemon aktif).

## 10. Sasaran A — status dan item terbuka

Differential campaign AUD-38 menutup satu divergensi perilaku baru dan mempertajam satu deviasi; matriks tunggal tetap [OOKLASERVER_BINARY_COMPATIBILITY.md](../docs/architecture/OOKLASERVER_BINARY_COMPATIBILITY.md). Item terbuka TIDAK berubah (BLOCKED host/otorisasi): U-14 (web client resmi), U-15 (Host Tester), U-03, engine terenkripsi, ratifikasi deviasi. AUD-10–12 tetap hijau (installer lab ALL PASS sesi ini). U-16 refined tercatat di register.

## 11. Keamanan, kepatuhan mandat, dan deviasi sesi

- **Nol mutasi host**: seluruh akses fleet read-only (sesuai mandat §6.2). Tidak ada perubahan DNS/registrasi/kredensial/workload.
- **Nol kredensial di repo/laporan/CI**: bukti fleet tersanitasi (kunci identitas di-redact; scan pola secret bersih); mandat tersimpan tanpa bagian kredensial.
- Tidak ada gate CI yang dihapus/dilonggarkan; regresi baru DITAMBAH; tidak ada `continue-on-error`.
- Eksperimen client resmi TIDAK dijalankan (AUD-44 BLOCKED); insiden publikasi tidak terulang.
- Deviasi tercatat jujur: red-proof AUD-34 (koneksi TERLAYANI pada varian eager tidak ter-reproduksi; artifact backlog didokumentasikan); U-16 tetap deviasi; scale-lab lokal 30-node (bukan 100) karena batas kontainer.

## 12. Verifikasi dan CI

Matriks lokal lengkap pada pohon akhir (pra-push): gofmt bersih; build; vet; unit ×12 paket (×2 run); race ×12 paket; e2e daemon suite (4/4 bersih — kegagalan awal terbukti environmental: server lab diferensial memegang port; baseline 0d61f05 3/3 sebagai kontrol); installer+updater lab ALL PASS (M7–M9 termasuk); config parity; r15 evaluator-integrity (R1–R11+R10c); NGP-12 probe self-test; cross-build amd64+arm64; scale-lab berpasangan.

**CI pasca-push: run [50476702719](https://github.com/smahud/SpeedtestServerSwarm/actions/runs/50476702719) pada exact SHA `78d12ba` = SUCCESS** (build-test hijau penuh — termasuk regresi baru pong-ban/resume-ack/bind-all/cap-15s — dan scale-lab 100-node CI hijau dengan seluruh target F23 terpenuhi). Setiap push sesi ini hijau (disiplin CONTRACT §0.5).

## 13. Release engineering

- Nomor rilis berikutnya per prosedur: **v1.6.0-beta.3** (sumber berubah sejak beta.2: V33 fail-fast/lifecycle + V34 AUD-32..38). VERSION/daemonVersion sengaja TIDAK digeser sesi ini (konvensi repo: geser saat rilis-prep bersama signing ceremony).
- RC **tidak dipotong**: (a) kunci penandatanganan (keypair #6) dipegang operator di VPS-0 dan akses fleet sesi ini read-only; (b) gate G1 (nonpublishing) dan G3 (Sasaran B) GAGAL — memublikasikan kandidat sebagai Production Beta yang lulus dilarang mandat §8.
- Runbook upgrade (untuk operator, saat gate hijau): **VPS1 wajib menghapus `STS_DISTRIBUTOR_BACKENDS` sebelum/menyerempet upgrade** (daemon baru menolak kunci itu fail-closed; tanpa penghapusan, service menolak start — perilaku sesuai rancangan).

## 14. Keputusan operator minimum yang masih diperlukan

1. **(KRITIKAL) Hapus `STS_DISTRIBUTOR_BACKENDS` dari `/opt/speedtestserver-node/.env` VPS1** — residual relay V8 aktif di endpoint resmi.
2. Review cron pengukuran VPS2 (CLI resmi tiap 5 menit atas endpoint sendiri, hasil ter-publish) — kebijakan dedicated-host + persyaratan hosting Ookla.
3. Review layanan pendamping (nPerf VPS1+VPS2, ZeroTier/zt-moon) dan residual duplikat instalasi VPS2.
4. Keputusan renewal cert controller statis VPS0 (notAfter 2027-03-11).
5. Keputusan jalur pengujian client resmi (nonpublishing tidak tersedia — terima BLOCKED, atau tetapkan jalur sah baru).
6. Signing ceremony v1.6.0-beta.3 KETIKA seluruh gate G hijau (saat ini G1/G3/G5/G6 gagal/belum).

## 15. Next actions spesifik

1. Verifikasi CI hijau pada SHA push sesi ini (setiap push wajib hijau).
2. Pantau pasif permukaan bukti baru §4 (config live / versi client / protokol acuan) — tanpa membuka ulang register tanpa bukti material.
3. Item Sasaran A yang butuh host (U-14/U-15/U-03) menunggu otorisasi akses development.
4. Setelah aksi operator #1: verifikasi ulang read-only bahwa residual relay VPS1 hilang.
