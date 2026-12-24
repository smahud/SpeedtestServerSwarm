# 2026-12-25 — V44 — Koreksi identitas Controller, domain kanonik VPS-0, Guest Discovery sebagai distributor locator & rekonsiliasi menyeluruh — EXECUTED

**Mandat operator (master prompt V44):** "CONTROLLER IDENTITY CORRECTION,
VPS-0 CANONICAL ENDPOINT, AUTOMATIC GUEST DISCOVERY & ARCHITECTURE-WIDE
RECONCILIATION — Status: EXECUTION AUTHORIZED. Jangan berhenti pada laporan
atau rekomendasi. Lakukan pekerjaan sampai seluruh koreksi yang dapat
dikerjakan selesai, diuji, didokumentasikan, dan dipush dengan CI hijau."

**Baseline SHA sebelum sesi:** `c9d0fa1c099234f6912040ae8c8b5f67bc3df2fb`
(main V43 final; dua commit pasca-V41 milik V42 + dua milik V43 — diverifikasi
dari clone segar; tidak ada commit lain). Addendum keputusan operator baru:
[OPERATOR_DECISION_ADDENDUM_2026-12-25_V44_CONTROLLER_LOCATOR.md](../docs/context/OPERATOR_DECISION_ADDENDUM_2026-12-25_V44_CONTROLLER_LOCATOR.md).

**SHA sesudah sesi:** lihat §J (closing commit; CI hijau diverifikasi
pasca-push).

## A. Ringkasan eksekusi (urutan mandat §13 diikuti)

- **P0** baseline + dokumen pengarah — selesai (START_HERE/CONTRACT/
  CURRENT_STATE/Constitution/controller-discovery dibaca penuh).
- **P1** UAEG seluruh VPS dibaca (MCP uaeg terautentikasi, tersanitasi) —
  matriks endpoint + konfigurasi aktual + state live. Bukti:
  [evidence/p1-endpoint-matrix-and-pre-correction-state.md](evidence/v44-controller-correction/p1-endpoint-matrix-and-pre-correction-state.md).
- **P2** audit locator + Guest Discovery end-to-end pada source — selesai
  (mesin V7b berdiri: locator.json durable + revision monoton + preflight +
  push + publish; agent masterCandidates/adoptLocator/guestLearnedMaster;
  worker v4 full policy). Temuan: **dua defect nyata** — (1) lease
  announcement tidak pernah diperbarui siapa pun (rev 5 live KEDALUWARSA
  sejak 12-19 sementara dokumen terus dilayani); (2) restart membuang
  daftar Guest dari memori (loadLocator tidak memulihkan `a.guests`).
- **P3** inventaris domain salah — selesai (tabel lengkap di
  [evidence/source-audit-and-domain-inventory.md](evidence/v44-controller-correction/source-audit-and-domain-inventory.md)):
  akar = `templates/env.controller`, `templates/env.node`,
  `installer/install-core.sh` DEFAULT_MASTER, `.env.example`, +
  **guard CI `tests/config/parity.sh` yang sampai V43 MELARANG domain
  kanonik muncul** (kesalahan konsep ter-encode di CI sejak V19,
  2026-12-13). Kode Go/guest/tests BERSIH dari domain salah.
- **P4** amendment operator diformalkan (addendum V44-01…V44-07).
- **P5** koreksi sumber + migrasi + installer + konfigurasi (daftar §C).
- **P6** seluruh test dijalankan (matriks lokal penuh; §E).
- **P7/P8** rekonsiliasi dokumentasi + V43-dns-01 SUPERSEDED (§F).
- **P9** CI + push + verifikasi remote + laporan ini (§J).
- **Koreksi LIVE pada fleet** (dalam mandat P5/§6, eksekusi host sesuai
  otoritas Controller atas VPS-0 + verifikasi read-only atas seluruh fleet):
  [evidence/live-correction-and-fleet-migration.md](evidence/v44-controller-correction/live-correction-and-fleet-migration.md).

## B. Bukti UAEG yang benar-benar diperiksa (jawaban mandat §14)

- **VPS-0 (Controller):** MCP `https://speedtest.yapsidarussalam.or.id:3902/mcp`
  (UAEG v1.1.3). `.env` (STS_ADVERTISE_ENDPOINT = domain VPS-1-zone — SALAH);
  `locator.json` rev 5 source=announce master_api SALAH + lease kedaluwarsa
  (12-19); dokumen discovery bertanda tangan yang dilayani (master_api SALAH,
  updated_at segar, expires_at lampau); layanan aktif; IP publik
  125.163.142.97; binari == manifest v1.6.0-beta.2; TLS 8080 = pair CN
  domain VPS-1-zone; **pair kanonik le-* valid ada di host yang sama**;
  registry members.json; audit jurnal. Endpoint yang dibedakan: MCP=3902,
  API Master Controller=8080 (kontrol-plane), layanan native=8080 (NodeActive),
  Guest Worker=eksternal workers.dev, domain node sendiri (VPS-1/VPS-2) sah
  untuk endpoint node — BUKAN Controller.
- **VPS-1:** MCP `https://speedtest.lumajangnetworks.my.id:3902/mcp` (UAEG
  v1.1.6). `.env` STS_MASTER_API salah + STS_ADVERTISE_ENDPOINT node sendiri
  (sah); master_locator.json (LKG salah + guest list dipelajari);
  agent_state.json; agent_seq; jurnal; state dir aktif
  /var/lib/speedtestserver-node/.
- **VPS-2:** MCP `https://kudus.an-group.my.id:3902/mcp` (UAEG v1.1.6). Setara
  VPS-1 (LKG salah + guest list).
- **Guest Worker live:** healthz (v3, trust_pinned, kv_bound) + /discovery
  (dokumen bertanda tangan — sebelum koreksi: master_api SALAH + lease
  kedaluwarsa; sesudah: kanonik + segar).

**Endpoint Controller aktual VPS-0 (kini):**
`https://speedtest.yapsidarussalam.or.id:8080` — domain VPS-0 sendiri
(sertifikat Let's Encrypt SAN kanonik; announce rev 7 source=announce;
dilayani di 8080 kontrol-plane). **TIDAK ada endpoint Controller lain;
tidak ada domain/dns record Controller kedua; tidak ada perubahan DNS oleh
sesi ini.**

## C. File sumber yang diubah (1–10) + dokumentasi (11–21)

1. `templates/env.controller` — STS_ADVERTISE_ENDPOINT → kanonik.
2. `templates/env.node` — STS_MASTER_API → kanonik.
3. `installer/install-core.sh` — DEFAULT_MASTER → kanonik.
4. `.env.example` — dua contoh → kanonik.
5. `internal/control/locator.go` — **lease keeper** baru
   (StartAnnouncementLeaseKeeper + renewLeaseIfNeeded; margin 1/4 lease,
   cek 30 mnt) + **fix restart-Guest-list** (loadLocator memulihkan a.guests
   dari locator.json — defect terbukti live: announce rev 6 guests:0).
6. `cmd/speedtestserver/main.go` — start keeper pada KEDUA jalur controller.
7. `tests/config/parity.sh` — guard V44 (kanonik WAJIB; domain VPS-1-zone
   LARANG pada permukaan aktif; installer default diverifikasi; guard
   pre-V10 lama dipertahankan).
8. `internal/control/v44_lease_keeper_test.go` (BARU) — 5 test.
9. `internal/swarm/v44_migration_test.go` (BARU) — Test G migrasi fleet.
10. `docs/context/OPERATOR_DECISION_ADDENDUM_2026-12-25_V44_...` (BARU).
11. `docs/operations/configuration-reference.md` (baris locator kanonik).
12. `docs/operations/vpsxxx-runbook.md` (dua perintah install).
13. `docs/architecture/network-entropy-and-node-controlled-routing.md` (daftar
    endpoint fleet + catatan pair TLS kanonik).
14. `docs/architecture/controller-discovery.md` (banner rekonsiliasi V44 +
    lease-keeper).
15. `docs/operations/operator-decision-queue-2026-12-25.md` — **V43-dns-01
    SUPERSEDED — INCORRECT CONTROLLER IDENTITY ASSUMPTION** (banner + item
    dicabut; teks asli dipertahankan sebagai sejarah).
16. `docs/context/CURRENT_STATE.md` — judul + checkpoint V44 (+penanda pada
    checkpoint V43).
17. `docs/context/START_HERE.md` — entry 3q (V44) + penanda superseded pada 3p.
18. Laporan ini + `REQUIREMENT_TRACEABILITY_V44.md`.
19. `report/evidence/v44-controller-correction/` — 3 berkas bukti.

**Dokumen yang SENGAJA tidak diubah + alasan:**
`ARCHITECTURE_CONSTITUTION.md` (LOCKED; tidak pernah memuat domain salah —
tidak ada klausul yang bertentangan dengan keputusan V44 → tidak ada
amendment yang diperlukan; keputusan direkam pada addendum V44 + laporan ini —
mandat §9.1 hanya mengotorisasi amendment atas ketentuan yang BERTENTANGAN);
`CONTRACT.md` (§0.2.1 sudah benar sejak awal — justru acuan koreksi);
README/TERMS/SECURITY (tidak memuat domain salah); seluruh report/ lama +
evidence lama (rekam sejarah — dijaga, tidak diedit); `guest/src/worker.ts`
(v4 sudah benar); `OoklaServer.properties` template (bersih).

## D. Domain/konfigurasi lama yang ditemukan + perlakuan

- `controller.lumajangnetworks.my.id:8080` sebagai Controller locator:
  templates (2), installer default, .env.example (2), parity-guard CI,
  live .env VPS-0 + locator.json VPS-0 + .env kedua node + master_locator.json
  kedua node + dokumen discovery bertanda tangan. Semua permukaan sumber
  dikoreksi; live dikoreksi lewat announce (rev 6→7); record DNS domain itu
  TIDAK disentuh (dicabut sebagai prasyarat; basi = tidak dipakai lagi).
- `STS_MASTER_API` lama pada .env node TIDAK diubah oleh sesi (seed mati di
  urutan kandidat terakhir; aktif locator kanonik dipakai lebih dulu —
  bukti live C). Instalasi mendatang menerima seed kanonik dari template.
- `OoklaServer.edgeHandoffUrl` pada properties legacy VPS-1 (artefak era
  relay V8, sudah tidak dipakai kontrol-plane) — tidak diubah sesi ini.

## E. Hasil test (matriks lokal penuh pada tree hasil koreksi)

- gofmt: clean · go vet: clean · **go test ./internal/... ./cmd/...: 13/13
  package ok** (satu flake sandbox UDP-bind + satu orphan-process e2e port
  collision — keduanya didiagnosis sebagai artefak lingkungan, lulus saat
  diulang terisolasi; bukti+catatan di local-test-matrix.txt).
- **V44 baru (6):** TestV44LeaseKeeperNoRenewalWhileHealthy /
  RenewsExpiredAnnouncement / RenewalRefusesDeadEndpoint / LoopRenews-
  Automatically / RestartRestoresApprovedGuestList — PASS;
  TestV44LegacyLocatorFleetMigrationViaGuest — PASS (~0,56–0,76 dtk: node
  test bermigrasi via jalur Guest pada kondisi live-fleet eksak).
- V7b regression (locator/guest matrix): PASS. race (control+swarm): PASS.
- e2e: PASS. Installer lab: ALL PASS. Guest worker: tsc + 16/16: PASS.
  Config parity (guard V44): ALL PASS.
- **Pemetaan Test A–I mandat §7:** A bootstrap → v7b tests (bootstrap +
  anchor + enroll otomatis) + Test G baru; B domain Controller berubah →
  v7b relocation (identity/revision preserved) + live announce rev 6→7
  (NetworkID + signer sama); C IP publik berubah → live (VPS-0 IP baru;
  domain kanonik mengikuti; node tidak memakai domain VPS-1) + v7b; D stale
  locator → v7b monotonic refusals + lease-keeper tests (rev lama tidak
  menimpa; lease basi diperbarui; endpoint mati ditolak); E Guest
  unavailable → v7b guest outage recovery + degraded-mode live V42 (node
  tetap melayani); F forged locator → v7b forged/foreign-network/rollback
  refusals + worker v4 policy tests; G existing fleet migration → **Test
  V44LegacyLocatorFleetMigrationViaGuest + LIVE: kedua node bermigrasi +
  enrolled tanpa intervensi manual (05:39:41/05:43:09)**; H no additional
  DNS → parity V44 guard (kanonik wajib; domain VPS-1-zone larang;
  installer default) + nol perubahan DNS oleh sesi; I security & failure →
  TLS penuh (tanpa skip) terverifikasi live + nol kebocoran kredensial +
  tidak ada fallback senyap (seed mati tidak menghalangi) + tidak ada
  takeover (anchor/NetworkID/signer dijaga).

## F. Rekonsiliasi dokumentasi + status V43-dns-01

Lihat §C 11–19 dan bukti source-audit §A (tabel klasifikasi lengkap +
baris per dokumen dengan klasifikasi Historical/Node-own/UAEG/Guest/
Controller-locator/Stale). **V43-dns-01 ditandai SUPERSEDED — INCORRECT
CONTROLLER IDENTITY ASSUMPTION** pada antrean keputusan (banner + dicabut
pada item; operator TIDAK diminta memperbarui record A domain VPS-1);
temuan konfigurasi-basi V43 tetap valid sebagai bukti. Riwayat keputusan
lama tidak dihapus — ditandai. Constitution: tidak ada ketentuan yang
bertentangan (tidak ada amendment; keputusan direkam di addendum).

## G. Bukti live migration + Guest Discovery (ringkas — penuh di evidence)

1. 05:32:39 controller VPS-0 melayani sertifikat kanonik (pair le-*;
   chgrp speedtestserver setelah kegagalan izin pertama terdeteksi +
   diperbaiki); hairpin full-TLS 200.
2. 05:33:01 announce kanonik rev 6 (preflight LULUS: DNS publik + TLS
   valid + signer + NetworkID sama); direct push → kedua node memigrasikan
   master_locator.json instan.
3. 05:34:09 guests-approve → rev 7 + publish ke Guest Worker diterima
   (guests_pushed:1) — jalur Guest kembali hidup penuh (worker kini
   menyajikan dokumen kanonik + lease segar).
4. 05:39:41 VPS-1 **enrolled**; 05:43:09 VPS-2 **enrolled** — keduanya
   otomatis (tanpa restart node, tanpa edit .env node).
5. 05:44:11 registry 3/3 healthy; acked 2 (rev 7); heartbeats maju;
   NetworkID net-cab5e1b2 + signer + NodeID tidak berubah.

## H. Masalah yang belum selesai (jujur)

1. **Observasi kronologi retry** (lihat evidence §E.1): enroll loop node
   konvergen lebih lambat dari ceiling nominal backoff (7/10 menit vs
   50/300 dtk) — kedua node tetap konvergen OTOMATIS; mekanisme persisnya
   belum terurai (proses agent sudah berjalan sejak era outage); item
   investigasi lanjutan, bukan blocker.
2. **Fix binari belum live:** lease-keeper + restart-Guest-list-fix ada di
   sumber sesi ini; binari live masih v1.6.0-beta.2 → sampai rilis
   bertanda tangan berikutnya (ceremony RC = operator/P8): (a) lease
   announcement dijaga manual (runbook: re-announce periodik atau terima
   pemulihan via direct push/P2P — jalur Guest butuh lease segar);
   (b) setiap restart controller diikuti aksi guests-approve (runbook
   sementara) — atau deploy binari berisi fix.
3. **Guest Worker live = v3** (repo v4): consumer policy sisi node tetap
   menegakkan keamanan; redeploy = keputusan operator.
4. **Renewal pair le-***: salinan statis dari /etc/letsencrypt (jatuh tempo
   2027-02-25) — hook deploy certbot harus menyegarkan salinan + restart
   (kelas AUD-13; milik operator).
5. Sertifikat controller lama (CN domain VPS-1-zone) masih di host sebagai
   file — rotasi/penghapusan milik operator.
6. VPS-2 `.env` masih memuat `STS_MASTER_API` lama (domain mati) — seed
   tidak menghalangi (bukti live); pembersihan .env node = opsional
   operator (install ulang/upgrade akan menulis seed kanonik).

## I. Acceptance V44 (mandat §12) — status per klausul

| Klausul | Status | Bukti |
|---|---|---|
| VPS-0 satu-satunya Controller, domain kanonik dari VPS-0 | **PASS-LIVE** | announce rev 7; locator.json; discovery doc; registry |
| Tidak ada custom domain Controller tambahan | **PASS** | nol domain baru; nol record DNS diubah oleh sesi |
| Guest Discovery menyebarkan locator terbaru otomatis | **PASS-LIVE** | guests_pushed:1; worker menyajikan kanonik+lease segar |
| Node memperoleh locator tanpa intervensi manual | **PASS-LIVE** | migrasi instan via direct push + enrolled otomatis |
| Perubahan domain/IP Controller tanpa edit per-node | **PASS-LIVE** | .env node tidak disentuh; migrasi tetap jalan |
| Existing fleet bermigrasi aman | **PASS-LIVE** | 3/3 healthy; heartbeats; identitas tetap |
| NetworkID + signer tetap | **PASS-LIVE** | net-cab5e1b2; signer sama; NodeID sama |
| Tidak ada TLS/security bypass | **PASS** | verifikasi TLS penuh diaktifkan (bukan dilemahkan); nol skip |
| Tidak ada relay/proxy/tunnel | **PASS** | nol perubahan data-plane; Guest hanya metadata |
| Semua dokumen terkait direkonsiliasi | **PASS** | §C/F; dua sumber kebenaran tidak hidup berdampingan |
| CI hijau | lihat §J | post-push diverifikasi |
| V44 ≠ Production Beta | **DICATAT** | G1–G6/toleransi klien/distribusi multi-node tetap terpisah |

**Dampak target Production Beta:** kontrol-plane kembali utuh (prasyarat
praktis seluruh lane bukti G-gate + drill P7 + upacara RC P8 terpenuhi TANPA
aksi DNS operator); peta jalan achievability tetap berlaku — P1 (ratifikasi
AUD-44) tetap kunci segalanya; BETA_READY **NO** / VPSxxx **LOCKED** tetap.

## J. CI dan push

- **Commit sesi:** `3abafc64f4c001e90b0b54726b7b4307a94e3dca` (sumber + test
  + docs + evidence + laporan) di-push ke `main` (PAT operator, hanya main;
  `git status` bersih sebelum commit; 21 berkas: 13 modifikasi + 8 baru).
- **CI pasca-push diverifikasi via API GitHub:** run **#51681040493**
  (`ci`) pada SHA final sesi `3abafc6` = **SUCCESS** (completed; seluruh
  job: build, version coherence, gofmt, config parity V44, R15, framing
  self-tests, AUD38, E3 replay, vet, unit, e2e, race, cross-build,
  installer syntax, installer lab, guest typecheck + vitest; job scale-lab
  menyertai).
- Closing commit (evidence ini + penanda register) menyusul pada SHA
  berikutnya dengan verifikasi CI hijau lanjutan (pola penutupan V42/V43).

## K. Batas kejujuran

- Bukti live = RUNTIME-OBSERVED via MCP uaeg terautentikasi (tersanitasi;
  token operator dibaca in-memory di shell jauh, tidak pernah dicetak).
- Koreksi live = mutasi konfigurasi host VPS-0 (`.env` + properties TLS +
  izin berkas + restart layanan + dua aksi API operator-bearer) — dalam
  mandat P5/§6; backups on-host; nol mutasi DNS/Cloudflare; nol perubahan
  kode sisi node (migrasi murni jalur discovery terpercaya).
- Tidak ada klien resmi diluncurkan (AUD-36/44 terjaga); tidak ada
  evaluator/ambang/gerbang/dokumen-terkunci/RC yang diubah.
- Sesi TIDAK mengambil keputusan operator selain yang eksplisit mandat V44;
  tidak ada ambang diturunkan; tidak ada klaim tanpa bukti.

Register mandiri: [REQUIREMENT_TRACEABILITY_V44.md](REQUIREMENT_TRACEABILITY_V44.md).
Bukti: [report/evidence/v44-controller-correction/](evidence/v44-controller-correction/).
