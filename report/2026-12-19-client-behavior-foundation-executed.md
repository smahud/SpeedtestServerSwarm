# 2026-12-19 — Fondasi perilaku klien resmi: analisis eksekusi + penutupan SAED (TECHNICAL NO-GO under current constraints)

**Tanggal:** 19 Desember 2026 (WIB) · **Mandat:** arahan operator 2026-12-19 + MASTER PROMPT V30/V31 (addendum [OPERATOR_DECISION_ADDENDUM_2026-12-19_CLIENT_BEHAVIOR_FOUNDATION.md](../docs/context/OPERATOR_DECISION_ADDENDUM_2026-12-19_CLIENT_BEHAVIOR_FOUNDATION.md)) · **Peran:** Agent Executor/Reviewer
**Subjek:** analisis perilaku CLI resmi speedtest (klien tak dimodifikasi, konfigurasi resmi LIVE dari internet) sebagai pijakan desain sisi-server; penutupan register kelayakan referral endpoint R1–R5.
**Klien uji:** Ookla Speedtest CLI `1.2.0.84` (build `ea6b6773cf`, Linux/x86_64, musl statis), sha256 `31f1124c5ab8acdae6b9fe1741e704df420f9f2e7d429679fabe62075453c051` — terverifikasi identik dengan klien yang dipakai lab sebelumnya.
**Protokol acuan:** OoklaServer `2.11.5.2` (NetGauge profile, `PROTOCOL_CONTRACT.md` repo induk).

---

## 1. Ringkasan eksekusi

1. **Rekonstruksi state:** seluruh artefak lab sesi-sesi sebelumnya utuh; suite eksperimen sisi-server E0–E6i (12 skenario diferensial, klien resmi vs 3 node mock) ternyata SUDAH dieksekusi di sesi sebelumnya dengan laporan terkonsolidasi — direbut, diverifikasi, dan ditranskripsi di sini. Eksperimen R3 lama (DNS SVCB) terbukti gagal pada level setup (klien tidak pernah me-resolve host uji; `NoServers`, exit 2) — tidak menghasilkan bukti.
2. **Eksperimen baru (multi-A, S1–S4 + replikasi):** pertanyaan yang menggantung sejak awal proyek — apakah klien resmi mendistribusikan koneksi tes bila satu hostname me-resolve ke banyak A record — terjawab DEFINITIF dengan klien stok + konfigurasi resmi LIVE: **pin ke record pertama, tanpa rotasi**; **failover otomatis antar-alamat hanya saat alamat pertama menolak (RST)**; **blackhole mematikan sesi**.
3. **Penutupan register R1–R5/SAED:** seluruh kanal yang dapat membawa alamat worker ke klien stok tertutup bukti (protokol: berbentuk tetap tanpa field alamat; konfigurasi: mesin multi-server klien config-gated dan upload tetap di primer; DNS: pin-first). Vonis **TECHNICAL NO-GO UNDER CURRENT CONSTRAINTS** per tangga keputusan V31 §3.B untuk kombinasi teruji.
4. **Dokumen pijakan baru:** [docs/research/official-client-behavior-specification.md](../docs/research/official-client-behavior-specification.md) (B1–B14 + konsekuensi sisi-server per perilaku).
5. **Tidak dilakukan:** modifikasi klien (biner/konfigurasi/DNS produksi), mutasi host/DNS/Cloudflare/registrasi Ookla, relay, perubahan dokumen terkunci, pemotongan rilis. Deviasi diakui: 7 hasil tes lab ter-publish ke speedtest.net (lihat §6).

## 2. Metodologi

- Klien dijalankan **sepenuhnya stok**: konfigurasi LIVE ditarik dari `cli.speedtest.net` melalui internet publik (tanpa proxy); pemilihan server memakai opsi resmi `-o <hostname-server-resmi>` (dipilih dinamis dari `speedtest -L`).
- **Instrumen lab** (preseden hosts-override runbook V9, diperketat): berkas `/etc/hosts` berisi **2 A record** untuk hostname server resmi (127.0.0.2, 127.0.0.3) di-mount **hanya di dalam user+mount namespace privat** proses uji (`unshare -Urm` + bind-mount) — tidak menyentuh `/etc/hosts` sistem, tidak ada server DNS, tidak ada intersepsi.
- Dua node mock NetGauge (`ngserver.py`, paritas protokol terbukti EXP-0 EXIT=0) berjalan di 127.0.0.2:8080 dan 127.0.0.3:8080 dengan log JSONL per node (atribusi koneksi/perintah presisi).
- Replikasi: S1 3/3, S3 3/3, S4 3/3 (plus kontrol urutan S2 1×). Semua run memakai klien sha256 terverifikasi.
- Analisis biner (RE-1..RE-7) dari disassembly + RTTI (dipelihara dari sesi sebelumnya, dirujuk ulang).

## 3. Transkripsi suite sisi-server E0–E6i (klien resmi vs 3 node mock, sesi sebelumnya — direbut)

| Kode | Skenario | Vonis |
|---|---|---|
| E0 | baseline auto-select | probe SEMUA server (2 koneksi/node, HI+3 PING); server terpilih melayani SELURUH tes (16 koneksi, dl 3.42 Gbps, ul 6.05 Gbps); tidak ada distribusi default |
| E1 | server teratas blackhole | klien pindah ke server lain di TAHAP SELEKSI saja; tes selesai exit=0 |
| E2 | seleksi eksplisit `-s` ke server mati | error exit=2 dalam 3,2 dtk — tanpa fallback |
| E3/E3b | server menutup koneksi mid-tes (tiap-2 / tiap-20) | 12 koneksi pengganti SEMUANYA ke server yang sama → abort exit=2 setelah budget retry habis |
| E4 | server mati total mid-tes | 4 koneksi baru ke server mati → abort exit=2; tanpa failover |
| E5/E5b | PONG +200 ms pada pemenang natural | **STEERING TERBUKTI**: klien memilih node lain; metrik seleksi = latensi PONG murni |
| E5c | HELLO ditunda 2000 ms | klien TETAP memilih node itu — delay handshake tidak memengaruhi seleksi |
| E6a | config round-robin (initial+scaled) | DOWNLOAD terdistribusi ke 3 node (135/327/123) — mesin multi-server native BEKERJA; upload tetap 100% primer |
| E6c | scope invalid di lokasi parse benar | klien SIGABRT — lokasi schema `suite.testStage.<stage>.connectionStrategies` terbukti diparse |
| E6f | RR(initial+scaled) + primer flaky | exit=0; download n1=631/n2=671/n3=4 — distribusi + resiliensi aktif bila dikonfigurasi |
| E6g | `-s` + RR | seluruh trafik tetap di primer — RR hanya pada himpunan hasil auto-select |
| E6h/E6i | isolasi upload | upload TETAP 100% di primer untuk semua scope/strategi — terpaku arsitektural |

## 4. Eksperimen multi-A (baru, sesi ini) — angka kunci

| Skenario | Hosts (urutan) | Node hidup | exit | Durasi | koneksi A/B | Kesimpulan |
|---|---|---|---|---|---|---|
| S1 (3/3) | [.2, .3] | A+B | 0 | 18,9–23,4 s | **14 / 0** | seluruh sesi ke record PERTAMA |
| S2 (1×) | [.3, .2] | A+B | 0 | 25,0 s | **0 / 14** | urutan dibalik → node terbalik: pin ke pertama, sensitif urutan |
| S3 (3/3) | [.2, .3] | hanya B | 0 | 20,6–25,2 s | **0 / 14** | alamat pertama RST → klien otomatis ke record kedua, tes SELESAI |
| S4 (3/3) | [.2, .3] | A blackhole + B | **2** | 3,3 s | 2 / 0 | blackhole → abort, tanpa failover |

Catatan: dl_bw 2,78–3,00 GB/s dan ul_bw 5,06–6,28 GB/s pada S1–S3 (mock loopback) — sesi penuh sah (result JSON berisi `server.ip` alamat yang dipakai). Replikasi S3: angka A pada `report-rep.json` adalah artefak berkas log nodeA yang tidak terhapus dari skenario sebelumnya (nodeA tidak dijalankan di S3); run S3 pertama (bersih) menegaskan 0 koneksi ke A. Kesimpulan S3 tidak berubah: 3/3 exit=0 dengan seluruh trafik di B.

## 5. Analisis: vonis per kanal alamat (penutupan SAED)

| Kanal | Bukti | Vonis |
|---|---|---|
| Protokol NetGauge | semua respons berbentuk tetap (HELLO/YOURIP/CAPABILITIES/SERVERID/UPTIME/PONG/OK/PLOSS/UPLOAD_STATS/DOWNLOAD n/OK n ms/ERROR/QUIT) — tanpa field alamat (RE-6) | tidak ada permukaan referral |
| Konfigurasi klien | mesin multi-server ada (round-robin, numServers=10, 3 scope) namun default OFF (RE-1), hanya via config sisi-klien (RE-4), upload tetap primer (E6h/E6i) | tidak dapat diaktifkan dari server tanpa memodifikasi klien — terlarang |
| DNS | resolve sekali → pin A record pertama sepanjang sesi (S1–S3); urutan record menentukan node (S2) | multi-A tidak memecah satu sesi |
| HTTP | 0 permintaan HTTP selama fase NetGauge (dossier + observasi sesi penuh) | tidak ada permukaan redirect |
| MPTCP | soket TCP polos; memaksa adopsi = modifikasi klien (terlarang V30 §5) | ditolak |

**Vonis gabungan (V31 §3.B):** TECHNICAL NO-GO UNDER CURRENT CONSTRAINTS untuk distribusi multi-node satu sesi dengan klien resmi tak dimodifikasi (kombinasi teruji CLI 1.2.0.84 Linux/x86_64). Batas dilaporkan jujur; relay tidak dibangkitkan; kriteria zero-relay tidak diubah.

## 6. Deviasi & kejujuran

- **7 hasil tes ter-publish** ke speedtest.net (URL result.id tercatat di artefak S1–S3 + replikasi) karena lab ini tidak memasang mocking `results.speedtest.net` (berbeda dari konvensi non-publishing runbook V9). Dampak: 7 baris hasil dengan server resmi id 43356 yang kebetulan jadi target `-o`; tidak dapat ditarik; diungkap apa adanya. Run berikutnya wajib memakai mode non-publishing.
- Eksperimen R3 lama (SVCB/HTTPS) gagal di level setup dan tidak menghasilkan bukti; kegagalan didokumentasikan, tidak disembunyikan.
- Tidak ada akses VPS sesi ini (kredensial UAEG tidak tersedia di sesi ini) → uji riil VPS-1 (CLI resmi vs daemon Go) tetap tertunda dan dicatat sebagai kewajiban terbuka.

## 7. Konsekuensi arsitektur yang dibawa bukti (semua sisi-server)

1. Daemon Go = pengganti drop-in binary resmi (sasaran A) — menangani B1–B14.
2. Distribusi populasi klien via steering latensi PONG (E5b) — satu-satunya bentuk "distribusi cerdas" yang tersedia bagi klien stok.
3. Fail-fast supervisi wajib (S4): node tidak sehat = port tertutup (RST).
4. Failover waktu-koneksi opsional via multi-A hostname registrasi (S3) — keputusan operator; bukan mekanisme distribusi sesi.
5. Batas fisik jujur (S1): satu sesi = satu NIC node layan; tanpa relay tidak ada agregat lintas-node untuk satu klien.

## 8. Artefak

- Lab (di luar repo, artefak sesi): `lab/runs/multiA/report.json`, `lab/runs/multiA/report-rep.json`, `lab/runs/serverside/report-full.json`, `lab/runs/serverside/re-findings.json`, `lab/runs/live-config.json`.
- Repo: dokumen pijakan (research), register R1–R5 versi penutupan, addendum keputusan, laporan ini. PDF laporan Bahasa Indonesia: `docs/report/2026-12-19-client-behavior-foundation-report.pdf`.
