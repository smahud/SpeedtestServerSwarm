# V53 — Hypothesis Register (register hipotesis dengan status berlabel + kondisi reopening)

**Document ID:** SSC-V53-HYPOREGISTER · **Tanggal:** 2026-12-28 · **Mandat:** §15 (persistence), §16 (status discipline)
**Label status:** NEW / INVESTIGATING / EXPERIMENTAL / CONFIRMED / REJECTED / BLOCKED BY EXTERNAL AUTHORIZATION / REQUIRES NEW CLIENT VERSION / REQUIRES OFFICIAL PLATFORM ACCESS / DISPROVEN (runtime) · label bukti: VERIFIED / OBSERVED / INFERRED / NOT-TESTED / UNKNOWN.

## A. Audit register warisan (tidak diulang mekanis; sumber V52 register + register lama)

| ID | Status lama | Audit V53 | Catatan |
|---|---|---|---|
| R1–R5 (SAED/referral respons protokol) | REJECTED (RE-6 dinamis) | **HOLDS, diperkuat**: matriks 20 biner CLI + desktop + Android = nol parser endpoint; 4 plane data platform = nol field cluster/alias | ditutup permanen untuk klien ter-pin |
| X1–X5 (dial/multi-A CLI) | REJECTED (V45/V46 runtime) | **HOLDS** | — |
| B12/D5 (mesin multi-server CLI via config Ookla) | default OFF, WATCH | **HOLDS + diperluas**: engine TERBUKTI ada di 12 platform + desktop + Android; kunci tetap ABSENT live (probe 2026-12-27/28) | WATCH P0 |
| D6/W4 (http-download stage / addressLimit) | absent | **HOLDS** (addressLimit absen di 20 biner; config live tak berubah) | WATCH |
| url2/url3/host2 legacy | REJECTED | **HOLDS** (legacy API segar: nol; desktop XML: nol; config-sdk: nol) | — |
| S3/B5 multi-A (failover waktu-koneksi) | tersedia, keputusan operator P5/D3 | **HOLDS + BATASAN BARU untuk web**: failover/placement tetap; **per-sesi spreading DIBANTAH** (E-A/E-B2) | keputusan operator; lihat H53-01 |
| H52-01 (web DL round-robin) | CLIENT_SUPPORTED+OBSERVED | **CONFIRMED segar runtime** (E-D: 4 endpoint, byte per-endpoint, GUID tunggal) | mekanisme live |
| H52-02 (web UL multi) | REJECTED kode | **REJECTED kode+RUNTIME** (146/146 satu host) | reopen: `upload.connectionStrategies` di bundle baru |
| H52-03 (message.priority fatal) | OBSERVED; fatal NOT-TESTED | **HOLDS** (warning masih; fatal tetap NOT-TESTED — intersepsi config = manipulasi lingkungan, dilarang addendum 2026-12-19 §1) | WATCH risiko deprecasi |
| H52-05 (clientAuth+guid akan dikonsumsi engine berikutnya) | OBSERVED (diabaikan 3.1.3) | **HOLDS** (masih hadir, masih diabaikan) | WATCH bundle |
| H52-06 (single.speedtest.net) | OBSERVED-kode, runtime NOT-TESTED | **RUNTIME VERIFIED** (E-E: satu server penuh) | ditutup |
| H52-08 (mobile punya mekanisme berbeda) | UNKNOWN/BLOCKED | **DIJAWAB SEBAGIAN** (Android RE: engine SharedSuite + kanal config remote) → lihat H53-05..08 | iOS tetap BLOCKED |
| H52-10 (multi-registrasi satu-metro) | HYPOTHESIS | **HOLDS sebagai jalur operator utama arah download** (pondasi mekanisme E-D) | keputusan operator |

## B. Register baru V53

| ID | Hipotesis | Kelas | Status | Bukti/asal | Reopening / tindak lanjut |
|---|---|---|---|---|---|
| H53-01 | Browser (web client) menyebarkan koneksi paralel lintas A record multi-A hostname sendiri | klien-lain | **DISPROVEN (E-A RUN 1/2 ter-arsip)** — pin-first 24/24 dan 24/24 saat swap | lead-experiments E-A | tertutup untuk Chromium; Firefox/Safari NOT-TESTED (dicatat) |
| H53-02 | Re-resolusi DNS mid-sesi (TTL pendek + rotasi) memindahkan pin node di tengah sesi web | klien-lain | **DISPROVEN sebagai jalur per-sesi (E-B2)** — TTL di-clamp ≥60 s (kueri ke-2 +63,09 s; beralih gelombang 9–15), pin berpindah menyeluruh ANTAR-epoch, sesi speedtest hidup dalam satu epoch | lead-experiments E-B/B2 | hanya relevan jika sesi > epoch resolusi; bukan kasus speedtest |
| H53-03 | Kanal config desktop resmi (`api/windows/config.php`) mengaktifkan mesin multi-server desktop | platform | **REJECTED-UNTUK-HARI-INI (OBSERVED live)** — 200, XML geo-list 100 server, TANPA connectionStrategies; engine vocabulary ADA | lead probe + RE desktop | WATCH: differential tiap rebuild MSI/config (P0) |
| H53-04 | Aplikasi desktop resmi = keluarga engine ketiga dengan mesin multi-server | klien | **CONFIRMED (strings)** — `libooklasuite.dll` (build 2026-04): RoundRobin/numServers/connectionStrategies/serverFallback/resolveEndpoint*; runtime NOT-TESTED | cab_extracted | runtime capture saat kanal eksekusi Windows tersedia |
| H53-05 | Engine Android SharedSuite punya mesin multi-server + kanal config remote | klien | **CONFIRMED (strings)** — vocabulary lengkap + plan `suite.stages` + endpoint `sdk/v1/config` | agent3 | — |
| H53-06 | Payload config mobile live mengirim kunci strategi hari ini | platform | **UNKNOWN/BLOCKED** — kontrak kueri terpetakan; payload butuh konteks device sah | lead probe (301-no-Location; 404) | eksperimen kunci berikutnya (device/emulator operator) |
| H53-07 | Scope `speedtest` pada strategi mobile = mekanisme distribusi tingkat sesi (calon upload multi-node) | klien | **HYPOTHESIS** — vocabulary ADA; semantik UNKNOWN | agent3 | menunggu H53-06 + disasm ARM64 |
| H53-08 | Platform melakukan remote feature-gating pada klien mobile (precedent) | platform | **OBSERVED (publik)** — iOS v7.0.0 VPN "remotely disabling"; token statis embedded | listing App Store + dex | menaikkan plausibilitas aktivasi platform tanpa update |
| H53-09 | Speedtest Custom Premium dapat menjadikan node operator pool resmi klien Ookla ("own private servers") | platform-komersial | **DOCUMENTED-CONDITIONAL** — klaim produk Ookla (halaman resmi); perilaku engine 3.1.3 (round-robin DL 4) berlaku pada pool licensee | web resmi Ookla | verifikasi saat lisensi: kendali server-list licensee + versi engine custom |
| H53-10 | Admission fail-fast saat jenuh menyebar klien konkuren antar kandidat (per-CLIENT) | server | **HYPOTHESIS-DESAIN** (B5/B6/S3 konsisten) — belum diimplementasi | kapasitas audit | P2 IMPLEMENTATION_PLAN (lab dulu) |
| H53-11 | Routeplane VIP/ECMP saat ini non-fungsional di bawah V30 §2 dan harus dinonaktifkan default | arsitektur | **VERIFIED-dari-kode** (`routeplan.go`) — satu-satunya aksi scheduler bergantung fabric terlarang | audit kapasitas | keputusan operator + P2 |
| H53-12 | Atribusi per-sesi per-node siap menopang bukti G3 di hari aktivasi | server | **CONFIRMED (E-F)** — GUID match + 353 event + rekonsiliasi 1,066×/1,013× | lead E-F | model siap; tinggu endpoint-control klien |

### B-tambahan (dari sesi paralel V53 — delegated distribution)

| ID | Hipotesis | Kelas | Status | Bukti/asal |
|---|---|---|---|---|
| H53-13 | C-3' node-controlled steering (IPVS-on-ingress + IPIP + DSR) memenuhi kombinasi G3 dengan klien resmi tanpa modifikasi, koordinator payload-free, DL no-transit | server/node | **OPERATOR-AUTHORIZED + PASS_LAB (CI #918)**; PASS_REAL menunggu pilot real-VPS (uRPF per provider) + gate operator | addendum 2026-12-28 + `tests/v53/dsr-lab.sh` + `report/2026-12-28-v53-delegated-distribution-executed.md` (sesi paralel) |
| H53-14 | Asimetri C-3 (UL transit inbound ingress; DL direct return) dapat dijelaskan jujur tanpa mengklaim §0.7 final | kejujuran-bukti | CONFIRMED (addendum §2.3 "half-duplex intermediate"; §0.7 tetap OPEN) | addendum + lab V53-UL note |

## C. Disiplin status

Tidak ada status dinaikkan melewati bukti; tidak ada mekanisme server-side baru yang diklaim; DISPROVEN hanya untuk kondisi teruji (platform/browser eksplisit dicatat). Enam hipotesis warisan naik kelas (H52-01 CONFIRMED-runtime, H52-06 RUNTIME-VERIFIED, H52-02 REJECTED-runtime, H52-08 terjawab-sebagian); dua asumsi operator-side terakhir (multi-A per-sesi web) DIBANTAH dengan eksperimen; sisanya WATCH.
