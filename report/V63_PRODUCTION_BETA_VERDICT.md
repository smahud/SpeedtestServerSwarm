# V63 PRODUCTION BETA VERDICT — PHASE 6 (2026-12-31)

Gate dijalankan pada keadaan aktual sesi V63. Tidak ada G1–G6, evaluator,
threshold, atau kontrak yang diubah. Label standar V63 Part 13.

## A. Ringkasan eksekutif

| Gerbang | Hasil | Dasar |
|---|---|---|
| **DL_REFERENCE_LOCK** | **DONE (LOCKED)** | Addendum V63 + audit; C-3' = arsitektur rujukan; baseline ACCEPTED |
| **DL-01 Reproduce** | **PASS** | CI dsr-lab hijau same-day pada HEAD eksak 944d3a2 (run 52887321500) |
| **DL Reference A (web RR)** | **PASS_REAL** (mekanisme platform) | 2 sesi same-day (auto 4-endpoint 3,41 GB; pinned single-server); multi-identitas; ko-okurensi node operator NOT_RECORDED |
| **DL_PASS_REAL (C-3' lintas node)** | **BLOCKED_EXTERNAL** | Matriks edge lengkap V62-s2; tidak ada pasangan target/worker viable; prasyarat host kelas egress-permisif (VPSxxx). Kriteria TIDAK diturunkan. |
| **UL-01/02 reproduce+diferensial** | **PASS / SEMUA KANAL QUIET** | 2 sesi runtime + 5 kanal probe fresh; seluruh kondisi buka ulang TIDAK terpenuhi |
| **UL_PASS_REAL** | **NOT_VERIFIED** | Tidak ada mekanisme multi-node UL yang sah pada client ter-pin; mobile payload BLOCKED 401 licensee |
| **Web DL session attribution** | **FIXED in-code** (temuan baru sesi ini) | `?guid=` kini diatribusi; menunggu kendaraan rilis |
| **S0 WS counting** | **FIXED in-code** (cherry-pick + regresi) | Diferensial referensi 9 baris; 307 tetap OFF |
| **Relay-view transport** | **FIXED in-code** (in-tunnel + freshness) | Audit V62 temuan-2; +bug fungsional URL ditemukan |
| **WGR2 relay-key exposure** | **OPEN — desain fix komplet** (WGR3) | Audit V62 temuan-1 berlaku di HEAD; implementasi = slice berikutnya |
| **VPS0 Node Intelligence** | **RECONCILED LIVE** | hnode/operator_confirmed sesuai V57; backup ada |
| **WireGuard/8080/OoklaServer.properties** | **UTUH** | Nol perubahan konfigurasi host; nol port baru; layanan existing sehat |
| **CI penuh** | **HIJAU lokal penuh (build/vet/unit/race/suite rc=0)** | Push sesi ini akan menjalankan CI eksak-SHA (disiplin: setiap SHA pushed hijau) |

## B. Verdict per gate beku

- **G1 (klien official, identitas, validitas): PASS** — dua sesi web official
  unmodified dipublikasikan normal; listing kedua F-Node `host_functional:1`.
- **G2 (infrastruktur Swarm): PASS** — 3/3 beta.10 healthy; WG overlay
  PASS_REAL; nol regresi.
- **G3 (distribusi payload dua arah, evaluator beku): **FAIL — jujur**:
  - DL dua-node dalam SATU sesi: belum terbukti real (BLOCKED_EXTERNAL —
    bukan kegagalan mekanisme; lab PASS, resep PASS_INFRA, edge terkarakterisasi).
  - UL dua-node: mekanisme tidak tersedia pada client ter-pin (NOT_VERIFIED).
  - Baris 01/12/02/012 tetap tak tertutup oleh attempt real yang valid.
- **G4 (regresi): PASS** — matriks lokal penuh hijau; perubahan bersifat
  additive + test regresi; fungsi lulus terpelihara.
- **G5 (rilis): RC beta.10 tetap kendaraan terakhir yang SIGNED+DEPLOYED.**
  Perubahan sesi ini (S0, relay-view, atribusi /download) menunggu kendaraan
  rilis berikutnya (kandidat beta.11) — keputusan operator.
- **G6 (sign-off operator): NOT_VERIFIED** (tetap).

## C. PRODUCTION_BETA_READY = **NO**

Sesuai Part 1.2: DL dan UL boleh berbeda status, dan Production Beta belum
boleh dinyatakan siap bila salah satu arah gagal memenuhi ketentuan wajib.
Hari ini: DL real dua-node = BLOCKED_EXTERNAL (prasyarat node), UL real
dua-node = NOT_VERIFIED (prasyarat mekanisme/platform). **NO-GO jujur untuk
gate distribusi; infrastruktur dan akurasi justru bertambah kuat.**

## D. Yang benar-benar dibutuhkan operator (keputusan, bukan pekerjaan agent)

1. **VPSxxx (P0):** satu host kelas egress-permisif (dedicated VPS tanpa
   uRPF / NAT 1:1-DMZ) sebagai worker untuk target 16143 — membuka DL-05..06
   real (resep V61 siap; 12 kriteria Part 4.7 siap dijalankan).
2. **UL jalur observasi mobile (P1):** perangkat/emulator Android operator
   untuk observasi payload `sdk/v1/config` (scope `speedtest`) — satu-satunya
   permukaan UL yang belum teramati.
3. **R1 (opsional, DL web ko-okurensi):** registrasi node tambahan same-metro
   relatif vantage klien sasaran (approval Ookla per node).
4. **Kendaraan rilis beta.11:** membawa S0 + relay-view in-tunnel + atribusi
  /download (+ item kosmetik V60); signed, CI eksak-SHA, rolling deployment.
5. **WGR3:** persetujuan implementasi (desain teraudit; rolling-upgrade-safe).
6. **G6 sign-off** ketika seluruh gerbang lain hijau.

## E. Perubahan source sesi ini (untuk kejelasan audit)

- `internal/native/ws.go` + `ws_fragment_test.go` + `mux.go` (1 baris) —
  cherry-pick `adfe6b2` (S0) + 2 regresi V63.
- `internal/wgtunnel/wgtunnel.go`, `peers.go`, `relayselect.go` (komentar) —
  relay-view in-tunnel + issued_at freshness + 3 test baru.
- `internal/httpapi/httpapi.go`, `respond.go` + `download_attrib_test.go` —
  atribusi `/download` per-GUID (additive).
- `cmd/speedtestserver/main.go` — wiring registry download.
- Dokumen: addendum keputusan, 8 laporan, traceability, evidence v63-dl/v63-ul,
  CURRENT_STATE + START_HERE.
