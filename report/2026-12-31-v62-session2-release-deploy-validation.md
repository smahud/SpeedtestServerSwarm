# V62 SESI-2 — Eksekusi: M11 closure asli + kendaraan rilis beta.10 + deployment fleet 3/3 + penerimaan WG real-fleet + validasi klien official eksternal + matriks pembatas edge fleet LENGKAP

**Tanggal:** 2026-12-31 (WIB) · **Mandat:** Master Prompt V62 (Part 6, 15–20, 23–25) — lanjutan dari
penutupan CI sesi-1 (main `d82cdcd`, tag `v1.6.0-beta.10`). **Baseline awal:** `origin/main` `b09f7b4`
(close-out V60 oleh sesi paralel: fleet 3/3 beta.9, VPS-0 pulih+ter-deploy, 16143 listing KEMBALI).
**Evidence:** [v62-release-beta10/](evidence/v62-release-beta10/README.md)

---

## A. Ringkasan eksekutif

1. **Koreksi klaim M11 (audit mandiri menemukan):** `tests/scale/run.sh` sesi-1 berisi `exit $rc`
   tak-bersyarat setelah baseline — blok matriks WG 3/10/50/100 adalah DEAD CODE. Seluruh run CI
   yang diberi label sukses (52861451648/52863490034/52871438799) hanya mengeksekusi baseline
   WG-off (`wg_overlay:false`). **M11 "PASS" pada d82cdcd keliru; gerbang dibuka kembali**, diperbaiki
   di akar (`56f4ac9` — fail-fast baseline dipertahankan, matriks dieksekusi, exit agregat), dan
   **ditutup ASLI** di CI run 52879585117 pada 56f4ac9: WG 3/10/50/100 SEMUA TARGET MET
   (**100-node: overlay converged 13,8 s, connected fraction 0,98**) — pertama kalinya baris itu
   benar-benar berjalan di CI. Bukti JSON CI-otoritatif di-commit.
2. **Kendaraan rilis v1.6.0-beta.10 (Part 18):** kit dibangun di VPS-0 dari tag `d82cdcd`
   (deterministik dua-arsitektur + manifest Ed25519 round-trip + tamper-negative + pin launcher —
   semua lulus), GitHub release 504779434 dengan 13 aset, **verifikasi 13/13 aset byte-identical**
   dari vantage eksternal. Pohon produk tag == main (diff kosong).
3. **Deployment fleet rolling VPS-1 → VPS-2 → VPS-0** via updater ter-tanda-tangan (transaksional,
   probe, commit, LKG beta.9 terjaga): **3/3 committed 1.6.0-beta.10**, bin sha256 == kit
   (`6ba17f33…`) di semua node, hello parity 2.11, backup pre-update per node.
4. **Penerimaan WG real-fleet (Part 19) — PASS:** overlay hidup di 3/3 (tunnel IP 100.100.0.1/.2/.3);
   kedua peer controller **direct+connected+handshake segar** dengan rx/tx bertumbuh; **rpc_served
   124** (RPC koordinasi in-tunnel terautentikasi); pasangan ketiga VPS-1↔VPS-2 dibuktikan empiris
   (capture UDP 8080: keepalive 32 B + frame data 1452/976/944 B dua arah); relay authorized=3,
   forwarded=0 (jalur langsung sehat); `wg_attest_rejected` kosong; serving TCP 8080 tetap normal
   (hello parity) dengan UDP 8080 bersama WG aktif. Wart: `stun_err` transien boot-race + defek
   kosmetik `enabled:false` (V60) dicatat jujur untuk rilis berikutnya.
5. **Validasi klien official eksternal (Part 15/16):** official CLI 1.3.0.102 dari sandbox eksternal,
   pemilihan server resmi, kedua F-Node: **75239 PASS** (693 MB DL / 172,5 MB UL, result c/4f2c1529…)
   dan **16143 PASS** (942,9 MB DL / 114,7 MB UL, result c/ce1d1b7e…). Kedua sesi SOLO (100% node
   target) — basis resmi terbukti; distribusi belum aktif di produksi (lihat C/F).
6. **Matriks pembatas edge fleet — kini LENGKAP dengan temuan baru:** egress VPS-1 menjatuhkan paket
   bersumber asing (uRPF — dibuktikan: SYN spoofed terkirim dari eth0 VPS-1, nol tiba di observer
   VPS-0). Dikombinasikan dengan Q-V61-1 (RST-kill inbound VPS-1) dan V54/V61 (conntrack rewrite
   VPS-0), serta egress Proxmox VPS-2 yang kuat: **pada fleet 3-node saat ini tidak ada pasangan
   target/worker yang mendukung distribusi DSR sesi official ⇒ DL_PASS_REAL = BLOCKED_EXTERNAL**
   (prasyarat: satu host kelas egress-permisif — kelas VPSxxx).
7. **Gate berdiri:** G1 PASS · G2 PASS · **G3 FAIL (matriks edge eksternal — kini terkarakterisasi
   penuh)** · G4 PASS (flake test locator diperbaiki test-side di akar; run CI 52881612265
   dikonfirmasi flake: kode identik-kandidat, lokal 5/5 hijau, re-run hijau; dsr-lab C01
   loss-outlier 13,7% pada run 52884772616 [docs-only commit] → re-run job yang sama 3/3 SUCCESS —
   kelas flake runner yang sama dgn sesi-1, bukan regresi) · G5 RC beta.10
   SIGNED+PUBLISHED+DEPLOYED 3/3 · G6 NOT_VERIFIED. **BETA_READY NO.**

## B. Matriks rekonsiliasi branch (Part 4 — verifikasi ulang sesi-2)

| Branch | Commit unik vs main | Disposisi |
|---|---|---|
| main (`cae2636`) | — | Baseline produk; CI hijau (56f4ac9 run 52879585117; run 127f510 flake-test → diperbaiki `cae2636`) |
| v23/v35/v36/v53/dsr | 0 | Tetap 0 unik (tidak di-merge ulang; fitur hidup di main) |
| feature/native-wireguard-v61 (`f33ff5a`) | 0 (sudah di-merge via 5cf7905) | Selesai sesi-1 |
| **g3/web-handoff-307 (`8cf12d5`) — BARU terdeteksi sesi-2** | 8 (basis 155db3b pra-V62) | **TIDAK di-merge** (gerbang operator): hook web-lane 307 dormant (default nil, tak ter-wire di cmd/), LAB-saja (Chromium/Firefox/WebKit PASS lab; Edge/mobile/NetGauge FAIL/NOT_VERIFIED), addendum operator di branch: default-OFF boleh, enable fleet DILARANG, G3 tetap FAIL. Satu perbaikan produk nyata di dalamnya (WS upload terpecah dihitung satu pesan, commit `adfe6b2` — "slice S0") = kandidat cherry-pick rilis berikutnya. Konflik merge nyata di CURRENT_STATE.md; mux.go/server.go berubah dua sisi (adjacent, auto-mergeable) |

## C. WireGuard readiness (Part 19/20 — real-fleet)

| Aspek | Status | Bukti |
|---|---|---|
| Engine aktif 3/3 + tunnel IP | PASS_REAL | journal wg_started ×3; self_ip 100.100.0.1/.2/.3 |
| Handshake aktual tiap pasangan | PASS_REAL | controller status (2 peer direct+connected, hs segar); VPS1↔VPS2 capture empiris |
| Koordinasi lewat WG (bukan jalur publik lama) | PASS_REAL | rpc_served 124 dan bertumbuh; rx/tx per-peer ~100 kB steady-state |
| RX/TX terukur, status relay/direct diketahui | PASS_REAL | admin/wireguard snapshot |
| Kunci/identitas persisten + atestasi wg1 | PASS_REAL | wg_attest_rejected {} (tidak ada substitusi/rotasi ditolak); state /var/lib terselamat lintas update |
| UDP 8080 bersama serving (TCP 8080 sehat saat WG + relay + STUN aktif) | PASS_REAL | hello parity 2.11 ×3 pasca-deploy + sesi official klien D. berjalan di atasnya |
| Relay failover/return-to-P2P real-fleet | NOT_EXERCISED (jalur langsung sehat; diuji lab — TestRelayFailoverAndReplacement dsb.) | — |
| Catatan jujur | `stun_err` boot-race transien (kosmetik, tercatat) | — |

## D. Active fleet (Part 24-D)

| Node | Kelas | Versi | Health | WireGuard | Eligibilitas pengukuran |
|---|---|---|---|---|---|
| VPS-0 | H-Node (controller+node) | 1.6.0-beta.10 | healthy/active | overlay running, self 100.100.0.1 | pending (jujur: tanpa listing/deklarasi) |
| VPS-1 | F-Node 75239 | 1.6.0-beta.10 | healthy+verified+listed | running, 100.100.0.3, direct ke kedua peer | assistance_candidate (serving normal) |
| VPS-2 | F-Node 16143 | 1.6.0-beta.10 | healthy+verified+**listed** | running, 100.100.0.2, direct ke kedua peer | assistance_candidate (serving normal) |

## E. Download / Upload readiness (Part 24-E/F)

- **DL_MECHANISM_BASELINE**: ACCEPTED (tetap — lab v53 dsr-lab hijau di CI + pilot V61 PASS_INFRA;
  bukti V61 direstorasi utuh). **DL_PASS_LAB**: PASS (CI v53-dsr-lab hijau 3/3 run terakhir).
- **DL_PASS_REAL**: **BLOCKED_EXTERNAL** — matriks pembatas edge lengkap (E.6 di atas): VPS-1 edge
  RST-kill inbound (Q-V61-1) + egress uRPF (BARU sesi-2); VPS-0 router conntrack-rewrite; hanya
  Proxmox VPS-2 egress-kuat. Prasyarat: host kelas egress-permisif (VPSxxx) sebagai worker untuk
  target 16143 (atau target baru untuk worker VPS-2). Mekanisme + resep terdokumentasi; TIDAK ada
  pelemahan gerbang.
- **UL**: **NOT_VERIFIED** (solo terbukti di atas sesi official; kontribusi multi-node UL belum
  mungkin di fleet ini — batas edge sama berlaku dua arah; jalur riset: branch g3 web-handoff-307
  (LAB) + perbaikan WS-fragment Edge `adfe6b2` = kandidat cherry-pick berikutnya).

## F. Verdict akhir (Part 24-H — berdasarkan bukti aktual)

| Gate | Result |
|---|---|
| DL_MECHANISM_BASELINE | ACCEPTED (baseline V53/V61 terpelihara) |
| DL_PASS_REAL | **BLOCKED_EXTERNAL** (matriks edge; prasyarat VPSxxx-kelas) |
| DL_BETA_READY | NO |
| UL_PASS_REAL | NOT_VERIFIED |
| UL_BETA_READY | NO |
| WIREGUARD_NATIVE_READY | **PASS_REAL** (3/3 engine, direct handshakes, koordinasi in-tunnel, identitas persisten) |
| INTELLIGENT_RELAY_READY | PASS_LAB (lab-lulus, tervalidasi adversarial; real-fleet NOT_EXERCISED — jalur langsung sehat, forwarded=0) |
| SCALE_100_READY | **PASS** (CI 52879585117 — matriks WG asli, 100-node 13,8 s frac 0,98) |
| MAIN_RECONCILED | PASS (b09f7b4→cae2636 ter-audit; g3 branch diaudit & tetap tertahan gerbang operator) |
| FULL_CI_PASS | PASS (52879585117 pada 56f4ac9 3/3; flake 52881612265 diperbaiki test-side `cae2636` + re-run) |
| ACTIVE_FLEET_READY | PASS (3/3 beta.10 healthy; kedua F-Node listed+verified; watch QUIET) |
| G1–G6 | G1 P · G2 P · G3 FAIL (eksternal) · G4 P · G5 RC SIGNED+DEPLOYED · G6 NOT_VERIFIED |
| PRODUCTION_BETA_READY | **NO** |

## G. Antrean operator (sesi-2)

1. **VPSxxx (prasyarat DL/UL_PASS_REAL):** satu host kelas egress-permisif (dedicated VPS tanpa uRPF /
   1:1 NAT) sebagai worker untuk target VPS-2/16143, atau target baru untuk worker VPS-2 — resep
   steering V61 siap. Fleet 3-node saat ini terbukti tak punya pasangan viable.
2. Tinjauan keamanan independen atas WGR2/attest (WG-SEC-06) — operator gate yang tetap terbuka.
3. Kandidat rilis berikutnya: `enabled:false` NI (V60) + `stun_err` kosmetik + cherry-pick
   `adfe6b2` (WS-fragment Edge) dari g3/web-handoff-307.
4. Q-V61-4 (diskriminator netem) — nilai prioritas turun: temuan egress uRPF sesi-2 membuat
   worker se-metro/29 tidak relevan untuk DSR lintas-VIP; netem tetap berguna untuk membedakan
   kelas pemblokir di masa depan.
