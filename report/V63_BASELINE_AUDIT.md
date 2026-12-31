# V63 BASELINE AUDIT — PHASE 0 (2026-12-31)

**Mandat:** Master Prompt V63 Part 12 Phase 0. **Baseline:** `origin/main`
`944d3a2` (HEAD terverifikasi fresh; `git fetch` — nol commit baru; sesuai
baseline audit V63 "terakhir diketahui HEAD 944d3a2").

## 1. Repository & CI

| Item | Bukti | Status |
|---|---|---|
| main HEAD | `944d3a2` == origin/main | VERIFIED |
| CI pada HEAD eksak | run 52887321500 → 3/3 jobs SUCCESS (build-test, scale-lab, **v53-dsr-lab**) | VERIFIED (jobs API fresh) |
| Branch lain | v23/v35/v36/v53/dsr = 0 unik; `feature/native-wireguard-v61` merged (5cf7905); `g3/web-handoff-307` 8 commit pra-V62 **TIDAK merged** (gerbang operator) — berisi slice S0 `adfe6b2` (kini cherry-picked, lihat §5) | RECONCILED |
| Untracked saat mulai | `report/evidence/v53-watch/2026-12-31/` — watch cycle 02:12:47Z alarms=0 infra=0 dari sesi V62-s2 (sha256 capture sah); di-commit sesi ini setelah sanitasi | CLOSED |
| Worktree bersih | hanya direktori watch di atas | VERIFIED |

## 2. Fleet re-probe (VPS-1 DULU — direktif operator binding)

| Node | Probe | Hasil |
|---|---|---|
| **VPS-1** (75239) | host up 1d4h; svc active×2; beta.10; /hello 200; 8080/3902 listen; WG peers aktif (2 direct); **listing platform `host_functional:1`** | **HEALTHY** |
| **VPS-0** | controller active; beta.10; WG overlay running self 100.100.0.1, 2 peer direct+connected handshake segar; `classifications.json` rev 36 — **VPS0 tampil `state:pending`** (inkonsistensi §8.1 V63) | HEALTHY + FINDING (§3) |
| **VPS-2** (16143) | svc active×2; beta.10; /hello 200; load 4-5 (nPerf? — kelas fluktuasi normal Proxmox) | HEALTHY |
| Listing 16143 | platform `host_functional:1` | VERIFIED |

## 3. Rekonsiliasi VPS0 (V63 Part 8.1) — DIEKSEKUSI LIVE

- **Temuan terkonfirmasi:** snapshot Node Intelligence menampilkan
  `n-878cd6ff` (VPS0) `state:pending`, note "no platform listing and no
  operator declaration" — bertentangan dengan deklarasi operator binding V57
  (VPS0 = H-Node, Controller + Native Swarm Node).
- **Akar:** tidak ada deklarasi operator yang pernah dimasukkan lewat route
  `PUT /swarm/v1/admin/classification` (mesin deklarasi V59 ada dan sehat;
  hanya belum pernah dipakai untuk VPS0).
- **Remediasi (reversible, dengan backup `/root/classifications.json.bak-v63-20261231T133802Z` di VPS0):**
  deklarasi `class:hnode` untuk `n-878cd6ff` → hasil `class:hnode`,
  `state:operator_confirmed`, `basis:assistance_candidate`, note "operator
  declaration recorded"; VPS1/VPS2 tetap `fnode/verified` (platform listing
  reproduced). **VPS0 TIDAK menjadi F-Node.** Taxonomy V57 utuh.
- Persistensi: `classifications.json` rev naik; deklarasi tahan restart
  (durable). Bukti: [V63_SECURITY_AND_RESILIENCE.md](V63_SECURITY_AND_RESILIENCE.md) §2.

## 4. Status gerbang berjalan (dari V62-s2, tidak berubah tanpa bukti baru)

- `DL_MECHANISM_BASELINE = ACCEPTED`; `DL_PASS_LAB = PASS` (CI same-day);
  **`DL_PASS_REAL = BLOCKED_EXTERNAL`** (matriks edge: VPS-1 edge RST-kill
  inbound + uRPF egress; VPS-0 router conntrack rewrite; hanya VPS-2
  egress-kuat ⇒ tidak ada pasangan target/worker viable; prasyarat host kelas
  VPSxxx).
- `UL_PASS_REAL = NOT_VERIFIED` (solo terbukti; multi-node belum mungkin pada
  fleet ini — batas edge dua arah).
- WG overlay PASS_REAL 3/3 (beta.10); scale matrix CI asli PASS (100-node
  13,8 s frac 0,98, run 52879585117).
- G1 P · G2 P · G3 FAIL (eksternal, terkarakterisasi penuh) · G4 P ·
  G5 RC beta.10 SIGNED+DEPLOYED · G6 NOT_VERIFIED. **BETA_READY NO.**

## 5. Inventarisasi mekanisme DL/UL yang pernah diuji (mandat Phase 0)

| Mekanisme | Bukti | Label |
|---|---|---|
| Web native RR (auto) | V53 E-D + **reproduksi same-day V63** (§DL-REAL-FLEET) | PASS_REAL (mekanisme platform; multi-identitas; bukan milik operator) |
| C-3' DSR lab | dsr-lab CI hijau lintas run + same-day | PASS_LAB |
| C-3' steering real-fleet (fou-IPIP ke VPS-0; vxlan-DR ke VPS-2) | pilot V61, rollback-verified | PASS_INFRA |
| C-3' DSR full session pada 75239 | edge RST-kill + uRPF | BLOCKED_EXTERNAL |
| Multi-A browser / pin-first / failover / delay-race / family-split / mid-session refuse-timeout | X1/X4/X5/X7 runtime (V45–V55b) | DISPROVEN/REJECTED (distribusi per-sesi client-native) |
| PONG-latency steering | AUD-35 (dihapus V34) | REJECTED (mandat) |
| Endpoint referral R1–R5 | register tertutup | TECHNICAL NO-GO (ruang lingkup teruji) |
| Upload multi-server web/CLI/desktop | V52/V53 + diferensial fresh V63 (5 kanal QUIET) | REJECTED (web) / PLATFORM-GATED (CLI, kunci D5 absen) / UNKNOWN (Android payload, BLOCKED 401 licensee) |

## 6. Daftar hipotesis yang belum tertutup (umpan Phase 1-3)

1. **DL Reference A ko-okurensi 2 node operator** — menunggu prasyarat R1
   (registrasi same-metro) atau vantage klien yang menempatkan keduanya di
   top-4. Terukur ulang setiap sesi web auto dari vantage baru.
2. **DL C-3' real-fleet** — menunggu host kelas egress-permisif (VPSxxx)
   sebagai worker untuk target 16143 (atau target baru untuk worker VPS-2).
3. **UL scope `speedtest` Android** — payload `sdk/v1/config` tetap satu-satunya
   permukaan UL yang belum teramati (401 pada batas API-key licensee; jalur
   sah = perangkat/emulator operator).
4. **UL arsitektur final tanpa transit mandatory** — tidak ada kandidat baru
   yang sah pada client ter-pin; riset V63 (Part 5) menegaskan titik keputusan
   paling awal = P02/P03 seleksi client-owned (lifecycle V59) — setelah itu
   client ter-pin pada satu endpoint sampai sesi berakhir.
5. **WGR2 relay-key exposure** (audit V62 #1) — masih berlaku di HEAD
   (diverifikasi ulang sesi ini); desain perbaikan WGR3 (asymmetric signing)
   lengkap, implementasi = slice kode berikutnya. Relay-view plain-HTTP
   (audit #2) **FIXED sesi ini** (in-tunnel RPC + issued_at freshness).

## 7. Deliverable fase ini

Dokumen ini + [OPERATOR_DECISION_ADDENDUM_V63_DL_REFERENCE_LOCK.md](../docs/context/OPERATOR_DECISION_ADDENDUM_V63_DL_REFERENCE_LOCK.md)
+ [V63_DL_REFERENCE_AUDIT.md](V63_DL_REFERENCE_AUDIT.md). Audit tidak berhenti
di sini — eksekusi lanjutan sesi ini: DL real-fleet (eksperimen web-RR same-day
+ fix atribusi), UL diferensial 5-kanal, perbaikan kode S0/relay-view/
atribusi, dan laporan fase 1-6.
