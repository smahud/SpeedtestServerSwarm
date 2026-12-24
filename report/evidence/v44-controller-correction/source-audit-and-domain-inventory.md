# V44 evidence — Source-code audit + domain-reference inventory + locator lifecycle (2026-12-25)

**Kelas:** SOURCE-VERIFIED (audit statis pada baseline `c9d0fa1c099234f6912040ae8c8b5f67bc3df2fb` + tree hasil koreksi).

## A. Inventaris domain (mandat §5.1) — klasifikasi per referensi

Pencarian penuh `controller.lumajangnetworks.my.id` pada tree sumber
(mengecualikan report/ = sejarah bukti):

| Lokasi (baseline V43) | Klasifikasi | Perlakuan V44 |
|---|---|---|
| `templates/env.controller:41` STS_ADVERTISE_ENDPOINT | **Controller locator (SALAH)** | Dikoreksi → domain kanonik VPS-0 |
| `templates/env.node:29` STS_MASTER_API | **Controller locator (SALAH)** | Dikoreksi → domain kanonik VPS-0 |
| `installer/install-core.sh:1145` DEFAULT_MASTER | **Controller locator (SALAH)** | Dikoreksi → domain kanonik VPS-0 |
| `.env.example:34,50` | Contoh terkomentar (SALAH) | Dikoreksi → domain kanonik VPS-0 |
| `tests/config/parity.sh` §6 guard | **CI guard yang MELARANG domain kanonik + mewajibkan domain salah muncul** (guard V19 "stale pre-V18 HTTP locator") | Direkonsiliasi: guard V44 — domain kanonik WAJIB, domain VPS-1-zone LARANG, installer default diverifikasi |
| `docs/operations/configuration-reference.md:52` | Dokumentasi konfigurasi (SALAH) | Dikoreksi + konteks V44 |
| `docs/operations/vpsxxx-runbook.md:101,111` | Runbook install (SALAH) | Dikoreksi |
| `docs/architecture/network-entropy-and-node-controlled-routing.md:30` | Deskripsi fleet (SALAH dalam daftar endpoint) | Dikoreksi + penanda SUPERSEDED |
| `docs/context/CURRENT_STATE.md` (baris sejarah V19-V43) | **Historical evidence (dipertahankan)** | Judul + checkpoint V44 ditambah; sejarah tidak dihapus |
| `docs/context/START_HERE.md` 3p (V43) | **Historical evidence (dipertahankan)** | Penanda superseded pada V43-dns-01 + entry 3q baru |
| `docs/operations/operator-decision-queue-2026-12-25.md` V43-dns-01 | Keputusan operasional SALAH | **SUPERSEDED — INCORRECT CONTROLLER IDENTITY ASSUMPTION** (banner + item dicabut; teks asli dipertahankan) |
| `report/**` (V14–V43 evidence/laporan) | **Historical evidence (tidak disentuh)** | Dibiarkan sebagai rekam sejarah |
| Domain VPS-1/VPS-2 sah untuk fungsi sendiri (`speedtest.lumajangnetworks.my.id`, `kudus.an-group.my.id` sebagai endpoint node) | **Node's own endpoint (SAH)** | Tidak dihapus |
| `OoklaServer.edgeHandoffUrl` pada properties legacy VPS-1 (artefak instalasi lama) | Artefak legacy (tidak dipakai kontrol-plane) | Tidak diubah sesi ini (milik host VPS-1; dicatat) |

TIDAK ADA referensi domain salah pada kode Go (cmd/internal), guest/,
atau tests/*.go — mesin locator V7b bersih; kesalahan murni pada
permukaan konfigurasi + dokumen + guard CI.

## B. Audit precedence locator (mandat §5.2) — kode yang berdiri

- Signed latest locator dengan revision tertinggi = sumber utama:
  `Agent.adoptLocator` (internal/swarm/agent.go:1602) — LocatorRev
  strictly-newer; equal/older/conflict ditolak; lease kedaluwarsa ditolak
  (fail-closed, LKG dipertahankan). SOURCE-VERIFIED.
- Last-known-good hanya pemulihan sementara tetap terverifikasi:
  `master_locator.json` ditulis hanya dari snapshot TERVERIFIKASI;
  restore unconditional di loadLocator (F16) tapi selalu berada di belakang
  kandidat aktif + diverifikasi ulang lewat proof-by-interaction enroll.
- Guest discovery = locator terbaru terverifikasi: `guestLearnedMaster`
  (agent.go:693) — signature (anchor) + NetworkID + freshness (7d) +
  expiry + locator-rev anti-rollback + SafeLocatorURL; hasil hanya
  kandidat yang harus lolos proof-by-interaction enroll. SOURCE-VERIFIED.
- P2P meneruskan metadata terverifikasi: `ApplyInbound` (agent.go:1153) —
  tanpa anchor → tolak (fail-closed); envelope diverifikasi sebelum merge.
- Env/seed lama tidak boleh mengalahkan signed terbaru:
  `SetMasterAPI` (control/locator.go:146) — source=="announce" + URL
  berbeda → env DIABAIKAN (announced wins); `masterCandidates()` urutan:
  aktif (LKG terverifikasi) → fallbacks → seed TERAKHIR.
- Hardcoded legacy hostname bukan fallback permanen: template default
  kini domain kanonik; seed hanya bootstrap terakhir di urutan kandidat.
- Revision lebih rendah tidak menimpa lebih tinggi: adoptLocator +
  worker validateDocAgainst (guest v4) + v7b test matrix (874 baris).

## C. Siklus hidup locator (end-to-end) — jalur V7b yang berdiri + tambahan V44

1. Operator: `POST /swarm/v1/admin/discovery/announce` (bearer operator)
   → `AnnounceLocator` (control/locator.go:497): validasi URL → preflight
   (DNS publik + TLS valid + tanpa redirect + discovery 200 +
   signature signer sendiri + NetworkID sama) → **persist atomik
   SEBELUM publish** (gagal → rollback, tidak diumumkan) → audit →
   sign snapshot → push terbatas (≤8 konkurensi, 10s/node) ke endpoint
   anggota → publish ke Guest disetujui.
2. Setiap jalur masuk node memperbarui locator aktif: enroll response,
   heartbeat/sync response, inbound/outbound P2P, Guest bootstrap,
   re-announce push (agent.go applyEnvelope/adoptLocator; NodeMuxApplier).
3. Guest menyimpan last-known-good (KV) + menyajikan + menolak
   rollback/konflik revision (worker.ts v4: validateDocAgainst).
4. **BARU V44 — lease-keeper:** `StartAnnouncementLeaseKeeper`
   (control/locator.go) — tiap 30 menit; sisa lease < 1/4 (42 jam dari
   168) → `AnnounceLocator(URL SAMA)` → revision maju + lease segar +
   audit + push + publish. Defect yang diperbaiki: sebelum V44, lease
   7 hari tidak pernah diperbarui siapa pun (announcement rev 5 live
   kedaluwarsa 2026-12-19 sementara dokumen terus dilayani/dipublish —
   jalur pemulihan Guest akan menolaknya; bukti runtime di
   p1-endpoint-matrix §B).

## D. Audit keamanan (mandat §5.3) — tidak ada yang dilemahkan

- Controller Ed25519 signer: tidak berubah (identity.json VPS-0 tetap);
  NetworkID net-cab5e1b2 tetap; NodeID node tetap (bukti C: identity.json
  tidak disentuh koreksi).
- TLS verification: nodeHTTPClient() default VERIFIKASI PENUH
  (STS_TLS_SKIP_VERIFY hanya lab, dicatat keras); preflight announce
  menuntut sertifikat valid untuk hostname endpoint (koreksi live justru
  MENGHIDUPKAN verifikasi penuh: sebelumnya sertifikat 8080 tidak
  mencakup domain kanonik).
- Anti-rollback: locator_rev monotonic (adopsi + guest worker); replay:
  agent_seq durable high-water (F18/F29); expiry: lease announcement
  dihormati kedua sisi; audit trail: appendAuditLocked per aksi
  (locator_announce / locator_env_change / locator_lease_renewal-class
  melalui announce); signature: tanda tangan Ed25519 konten persis.
- Tidak ada InsecureSkipVerify baru; tidak ada penonaktifan verifikasi;
  tidak ada bypass TLS untuk "menyelesaikan" masalah sertifikat —
  koreksi menggunakan pasangan Let's Encrypt yang VALID untuk domain
  kanonik yang sudah ada di host (le-*.pem).

## E. Daftar file sumber yang diubah sesi ini

1. `templates/env.controller` — STS_ADVERTISE_ENDPOINT → kanonik + komentar V44.
2. `templates/env.node` — STS_MASTER_API → kanonik + komentar V44.
3. `installer/install-core.sh` — DEFAULT_MASTER → kanonik + komentar V44.
4. `.env.example` — dua contoh terkomentari → kanonik.
5. `internal/control/locator.go` — lease-keeper (const margin +
   StartAnnouncementLeaseKeeper + renewLeaseIfNeeded).
6. `cmd/speedtestserver/main.go` — start keeper di kedua jalur controller.
7. `tests/config/parity.sh` — guard V44 (kanonik wajib; domain VPS-1-zone
   larang; installer default diverifikasi; guard lama dipertahankan).
8. BARU `internal/control/v44_lease_keeper_test.go` (4 test).
9. BARU `internal/swarm/v44_migration_test.go` (Test G).
10. BARU `docs/context/OPERATOR_DECISION_ADDENDUM_2026-12-25_V44_CONTROLLER_LOCATOR.md`.

Dokumentasi yang direkonsiliasi: configuration-reference.md,
vpsxxx-runbook.md, network-entropy-and-node-controlled-routing.md,
controller-discovery.md (catatan V44), operator-decision-queue-2026-12-25.md
(V43-dns-01 superseded), CURRENT_STATE.md (judul + checkpoint V44),
START_HERE.md (3q + penanda 3p), laporan ini + traceability V44.

Dokumen yang SENGAJA tidak diubah: ARCHITECTURE_CONSTITUTION.md (LOCKED —
tidak pernah memuat domain salah; tidak ada klausul yang bertentangan
dengan keputusan V44 → tidak ada amendment; keputusan dicatat pada
addendum V44 + laporan), CONTRACT.md (§0.2.1 sudah benar sejak awal —
dijadikan acuan koreksi), TERMS_OF_SERVICE.md, SECURITY.md, README.md
(tidak memuat domain salah), seluruh report/ lama + evidence lama (rekam
sejarah), OoklaServer.properties template (tidak memuat domain),
guest/src/worker.ts (v4 sudah benar — live Worker v3 TIDAK dideploy
ulang sesi ini: mutasi Cloudflare milik operator).
