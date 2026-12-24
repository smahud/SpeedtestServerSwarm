# REQUIREMENT_TRACEABILITY_V44 — Controller identity correction, canonical VPS-0 locator, Guest Discovery distribution

**Sesi:** V44 · **Tanggal:** 2026-12-25 (WIB) · **Mandat:** master prompt V44
(EXECUTION AUTHORIZED) · **Baseline SHA:** `c9d0fa1c099234f6912040ae8c8b5f67bc3df2fb`
· **Laporan:** [2026-12-25-v44-controller-identity-and-guest-discovery-correction.md](2026-12-25-v44-controller-identity-and-guest-discovery-correction.md)
· **Addendum operator:** [OPERATOR_DECISION_ADDENDUM_2026-12-25_V44_CONTROLLER_LOCATOR.md](../docs/context/OPERATOR_DECISION_ADDENDUM_2026-12-25_V44_CONTROLLER_LOCATOR.md)

Label kelas bukti: STATIC-OBSERVED · SOURCE-VERIFIED · TEST-PASS ·
LAB-OBSERVED · RUNTIME-OBSERVED · NOT-VERIFIED · BLOCKED.

## V44-01 — Konsep salah Controller locator terverifikasi dari bukti runtime

| Aspek | Nilai | Kelas |
|---|---|---|
| Live `.env` VPS-0 STS_ADVERTISE_ENDPOINT = domain VPS-1-zone | ditemukan (pre-correction) | RUNTIME-OBSERVED |
| Live `locator.json` rev 5 source=announce master_api = domain VPS-1-zone | ditemukan (pre) | RUNTIME-OBSERVED |
| Dokumen discovery bertanda tangan yang dilayani memuat master_api salah | ditemukan (pre) | RUNTIME-OBSERVED |
| Kedua node `STS_MASTER_API` + `master_locator.json` = domain salah | ditemukan (pre) | RUNTIME-OBSERVED |
| CONTRACT §0.2.1 selalu memuat bootstrap locator kanonik VPS-0 | diverifikasi | SOURCE-VERIFIED |
| Kesalahan konsep lahir V19 (2026-12-13) + ter-encode pada guard CI parity | diverifikasi | SOURCE-VERIFIED |
| Bukti | p1-endpoint-matrix-and-pre-correction-state.md | — |

## V44-02 — Koreksi permukaan konfigurasi sumber (templates/installer/env/CI guard)

| Item | Perubahan | Kelas |
|---|---|---|
| templates/env.controller STS_ADVERTISE_ENDPOINT | → `https://speedtest.yapsidarussalam.or.id:8080` | SOURCE-VERIFIED |
| templates/env.node STS_MASTER_API | → idem | SOURCE-VERIFIED |
| installer/install-core.sh DEFAULT_MASTER | → idem | SOURCE-VERIFIED |
| .env.example (2 contoh) | → idem | SOURCE-VERIFIED |
| tests/config/parity.sh | guard V44: kanonik WAJIB hadir; domain VPS-1-zone LARANG pada permukaan aktif; installer default diverifikasi; guard lama (pre-V10 note) dipertahankan | TEST-PASS |

## V44-03 — Lease-keeper announcement (defect baru ditemukan + diperbaiki)

| Item | Hasil | Kelas |
|---|---|---|
| Defect: lease rev 5 kedaluwarsa 2026-12-19 sementara dokumen dilayani/dipublish hidup | ditemukan live | RUNTIME-OBSERVED |
| StartAnnouncementLeaseKeeper (margin 1/4 lease; cek 30 mnt; URL sama; revision maju; preflight/persist/audit/push/publish penuh) | implementasi `internal/control/locator.go` | SOURCE-VERIFIED |
| Wire keeper di kedua jalur controller main.go | implementasi | SOURCE-VERIFIED |
| TestV44LeaseKeeperNoRenewalWhileHealthy | PASS | TEST-PASS |
| TestV44LeaseKeeperRenewsExpiredAnnouncement (rev +1; URL sama; lease segar; durable) | PASS | TEST-PASS |
| TestV44LeaseKeeperRenewalRefusesDeadEndpoint (fail-visible; state tak berubah) | PASS | TEST-PASS |
| TestV44LeaseKeeperLoopRenewsAutomatically | PASS | TEST-PASS |

## V44-04 — Fix restart-hilangkan-daftar-Guest (defect kedua; ditemukan live)

| Item | Hasil | Kelas |
|---|---|---|
| Defect live: restart controller → a.guests kosong → announce rev 6 `guests:0` + publisher inert | ditemukan (live, announce rev 6) | RUNTIME-OBSERVED |
| Fix: loadLocator memulihkan a.guests dari locator.json (bounded) | implementasi | SOURCE-VERIFIED |
| TestV44RestartRestoresApprovedGuestList (announce pasca-restart membawa guests; durable mempertahankan) | PASS | TEST-PASS |
| Pemulihan live via aksi operator guests-approve (rev 7; guests_pushed:1) | dieksekusi + diverifikasi | RUNTIME-OBSERVED |

## V44-05 — Migrasi fleet otomatis via trusted discovery (Test G + LIVE)

| Item | Hasil | Kelas |
|---|---|---|
| Test V44LegacyLocatorFleetMigrationViaGuest (kondisi live-fleet eksak: node pending + seed/LKG mati + guest list dipelajari; migrasi via Guest; identitas tetap; durable; ack) | PASS (~0,6–0,8 dtk) | TEST-PASS |
| LIVE: direct push announce rev 6 → master_locator kedua node bermigrasi instan (05:33:01) | terverifikasi | RUNTIME-OBSERVED |
| LIVE: VPS-1 enrolled otomatis (05:39:41) tanpa restart/edit | terverifikasi | RUNTIME-OBSERVED |
| LIVE: VPS-2 enrolled otomatis (05:43:09) tanpa restart/edit | terverifikasi | RUNTIME-OBSERVED |
| LIVE: registry 3/3 healthy; acked 2 pada rev 7; heartbeats maju | terverifikasi (05:44:11) | RUNTIME-OBSERVED |
| NetworkID net-cab5e1b2 + signer + NodeID tidak berubah | terverifikasi | RUNTIME-OBSERVED |
| Observasi: konvergensi lebih lambat dari ceiling backoff nominal (7/10 mnt) — mekanisme belum terurai | dicatat (bukan blocker) | RUNTIME-OBSERVED |

## V44-06 — Koreksi live VPS-0 (config + TLS + announce) dalam mandat

| Item | Hasil | Kelas |
|---|---|---|
| .env STS_ADVERTISE_ENDPOINT → kanonik; properties TLS → pair le-* (SAN kanonik); backups on-host | dieksekusi | RUNTIME-OBSERVED |
| Izin pair (grup salah) terdeteksi dari jurnal + diperbaiki (chgrp speedtestserver) → TLS kanonik melayani | dieksekusi | RUNTIME-OBSERVED |
| Hairpin full-TLS VPS-0 → endpoint kanonik = 200 (pra-announce) | terverifikasi | RUNTIME-OBSERVED |
| Announce kanonik rev 6 (preflight penuh LULUS) + guests-approve rev 7 (guests_pushed 1) | dieksekusi | RUNTIME-OBSERVED |
| Guest Worker kini menyajikan dokumen kanonik + lease segar + guest list (vantage node) | terverifikasi | RUNTIME-OBSERVED |
| Nol mutasi DNS/Cloudflare oleh sesi; nol edit .env node | dicatat | RUNTIME-OBSERVED |

## V44-07 — Test A–I mandat §7 (pemetaan)

| Test mandat | Pemenuhan | Kelas |
|---|---|---|
| A bootstrap | v7b matrix (guest locator → controller → anchor → enroll otomatis) + Test G baru | TEST-PASS |
| B domain controller berubah (identitas + revision naik + node reconnect tanpa konfigurasi manual) | v7b relocation + live rev 6→7 | TEST-PASS + RUNTIME-OBSERVED |
| C IP publik VPS-0 berubah (node tidak pakai endpoint VPS-1; reconnect otomatis) | live (IP baru; kanonik mengikuti; node enrolled) | RUNTIME-OBSERVED |
| D stale locator (rev lama tidak menimpa; lease basi tidak diadopsi; diperbarui oleh keeper) | v7b monotonic refusals + lease-keeper tests | TEST-PASS |
| E guest unavailable (state sah; tak ada promosi diri; pasca pulih → konsumsi otomatis) | v7b guest outage matrix + degraded-mode live V42 | TEST-PASS + RUNTIME-OBSERVED (V42) |
| F forged locator (signature/NetworkID/rollback/endpoint palsu ditolak) | v7b forged matrix + worker v4 policy | TEST-PASS |
| G existing fleet migration | Test V44 + LIVE kedua node | TEST-PASS + RUNTIME-OBSERVED |
| H no additional DNS (nol domain/dns-record Controller kedua; nol per-node; nol round-robin; nol modifikasi DNS node) | parity guard V44 + nol aksi DNS sesi | TEST-PASS + RUNTIME-OBSERVED |
| I security & failure (TLS aktif; nol kebocoran; nol fallback senyap; nol downgrade; nol takeover) | verifikasi TLS penuh live; sanitasi token; monotonic guards | RUNTIME-OBSERVED + TEST-PASS |

## V44-08 — Rekonsiliasi dokumentasi + V43-dns-01 SUPERSEDED

| Item | Hasil | Kelas |
|---|---|---|
| 9 dokumen direkonsiliasi (configuration-reference, vpsxxx-runbook, network-entropy, controller-discovery, decision-queue, CURRENT_STATE, START_HERE, laporan+register ini) | selesai | SOURCE-VERIFIED |
| V43-dns-01 → SUPERSEDED — INCORRECT CONTROLLER IDENTITY ASSUMPTION (operator tidak diminta update record A; temuan basi tetap valid; teks asli dipertahankan) | selesai pada antrean keputusan + addendum §5 | SOURCE-VERIFIED |
| Constitution tidak diubah (tidak pernah memuat domain salah; tidak ada klausul bertentangan; keputusan direkam addendum) | keputusan terdokumentasi | SOURCE-VERIFIED |
| Dua sumber kebenaran tidak hidup berdampingan (semua permukaan aktif = kanonik; sejarah ditandai) | terverifikasi (sweep akhir: nol domain salah pada permukaan aktif) | SOURCE-VERIFIED |

## V44-09 — Matriks CI lokal

| Suite | Hasil | Kelas |
|---|---|---|
| gofmt / go vet | clean | TEST-PASS |
| go test ./internal/... ./cmd/... (13 paket) | ALL PASS (2 flake sandbox terdokumentasi: UDP-bind starvation + orphan-process port collision; lulus terisolasi) | TEST-PASS |
| race (control + swarm) | PASS | TEST-PASS |
| e2e | PASS | TEST-PASS |
| installer lab | ALL PASS | TEST-PASS |
| guest worker (tsc + 16 vitest) | PASS | TEST-PASS |
| config parity (guard V44) | ALL PASS | TEST-PASS |

## V44-10 — CI remote + hygiene (pasca-push)

| Item | Nilai |
|---|---|
| Commit sesi di-push ke main | `3abafc64f4c001e90b0b54726b7b4307a94e3dca` (21 berkas; `git status` bersih pra-commit) |
| CI run # + status pada SHA final sesi | run **#51681040493** (`ci`) = **SUCCESS** (diverifikasi via API GitHub pasca-push) |
| Verifikasi tidak ada file tertinggal | `git status` bersih setelah commit + push; seluruh deliverable sesi ada dalam commit (sumber/test/docs/evidence/laporan/register) |

## Acceptance V44 (ringkas)

**V44 Controller correction: PASS-LIVE** (seluruh klausul §12 mandat —
tabel lengkap di laporan §I). **TIDAK otomatis berarti Production Beta
PASS**: G1–G6, toleransi klien resmi, distribusi multi-node satu sesi dan
seluruh gerbang lain tetap harus dibuktikan terpisah. BETA_READY **NO** /
VPSxxx **LOCKED**. Item operator yang tetap terbuka: P1 (ratifikasi
AUD-44) tetap kunci; P2–P9 antrean 2026-12-25 tidak berubah kecuali
V43-dns-01 (dicabut) dan prasyarat kontrol-plane (kini TERPENUHI).
