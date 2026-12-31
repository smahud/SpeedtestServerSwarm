# V63 DL REFERENCE AUDIT — PHASE 1 (2026-12-31)

Audit kesesuaian implementasi terhadap dua mekanisme DL yang dikunci
([keputusan](../docs/context/OPERATOR_DECISION_ADDENDUM_V63_DL_REFERENCE_LOCK.md)).
Semua kutipan pada HEAD `944d3a2`.

## 1. Rekonsiliasi Reference A — Web Native Round-Robin

| Aspek | Bukti | Status |
|---|---|---|
| Mekanisme engine | bundle `index-CdAqUtCa.js` sha256 `3d1f6c24…` byte-identik pin V52; `download.connectionStrategies={default:{type:"round-robin",numServers:4}}`; `latency.maxServers=10` → PONG top-4 | UNCHANGED_VERIFIED (same-day, watch + probe fresh) |
| Runtime same-day | sesi auto result 20084909854: 103 GET `/download` → 4 endpoint HK, 3,41 GB, GUID tunggal; UL 78/78 POST satu host | **REPRODUCED** ([evidence](evidence/v63-dl/README.md)) |
| Pin manual | sesi pinned result 20084867851: 60/60 request ke node pinned (single-server semua stage) | REPRODUCED (batasan) |
| Pool platform-controlled | config-sdk vantage HK = 10 server HK; node operator distance 2105/2025 → tidak masuk top-4; `preferred:0` | UNCHANGED |
| Ko-okurensi node operator | tidak teramati dari vantage mana pun | NOT_RECORDED (prasyarat R1) |
| Atribusi server-side sesi web | **GAP DITEMUKAN**: `?guid=` disertakan client pada SETIAP GET `/download` tetapi lane httpapi mengabaikannya (upload TIDAK — V45) | **FIXED in-code sesi ini** (§4 laporan real-fleet) |

## 2. Rekonsiliasi Reference B — C-3' Node-Controlled DSR

### 2.1 Yang ADA dan SESUAI kontrak (source HEAD)

- **Scheduler kontrol (V15):** `internal/control/routescheduler.go` — hanya
  controller otoritas lease; lease signed dengan bobot kapasitas nyata
  (`routeplan.NormalizeWeight(m.CapacityDL, m.CapacityUL)` — arah-lemah);
  eligibility = healthy ∧ reachable ∧ workerCapable; withdraw otomatis saat
  tidak eligible; state durable `routes.json` (atomic 0600); kanal directive
  pending-until-acked.
- **Executor typed op:** `internal/executor/routelink.go` — permukaan TERTUTUP
  `{action, vip, prefix_len, iface}`; arah `add` mewajibkan lease
  controller-SIGNED dan diverifikasi ULANG executor-side (V50-S3: signature,
  binding network/node, expiry, kecocokan eksak {vip,prefix,iface} terhadap
  pinned controller signer); `del` lease-free (konvergensi keamanan);
  idempoten dua arah; journald penuh; tanpa shell.
- **IPVS/IPIP/FOU/VXLAN:** resep kernel pilot V61 terdokumentasi
  rollback-verified (fou-IPIP VPS-0; vxlan-DR VPS-2) — tetap RESEP MANUAL,
  bukan otomasi produk.
- **Lab:** `tests/v53/dsr-lab.sh` — matriks G3 01/12/02/012 + A0/DLT/loss-band/
  RB/NIC/UL; evaluator floor 1 MB per role per arah TIDAK berubah; CI hijau
  same-day pada HEAD.

### 2.2 GAP implementasi vs dokumen (jujur — DL-03)

1. **Primitif executor = `ip addr add/del VIP` SAJA.** Aturan steering kernel
   penuh (IPVS service/rs, IPIP/FOU encap, VXLAN FDB, nftables DNAT/redirect)
   YANG DIJANJIKAN C-3' §4.3 ("production signed-schedule wiring … next
   engineering slice") **belum menjadi op executor otomatis** — scheduler +
   lease + applier VIP sudah nyambung end-to-end, tetapi pemasangan IPVS/
   tunnel masih resep manual V61. Ini selaras catatan C-3' §4.3 (belum
   dijanjikan produk), dan TIDAK menyangkal PASS_LAB/PASS_INFRA yang ada.
2. **Konflik IPIP V53 vs resep V61/V62 (Part 4.5, diselesaikan):**
   - Lab V53: IPVS tunnel-mode murni antar netns (IPIP langsung, MTU 1600) —
     valid HANYALAH di lab (L2 penuh antar netns).
   - Real-fleet V61: IPIP mentah dibunuh NAT/provider (V54: proto-4 VPS-1→
     VPS-0 tidak pernah tiba) ⇒ resep produksi = **FOU (UDP-3902 home router
     static forward)** untuk VPS-0 dan **VXLAN-DR (UDP-8080 Proxmox forward)**
     untuk VPS-2 — keduanya melewati hanya port yang SUDAH dijamin
     (TCP/UDP 8080 + forward 3902 yang ada), tanpa port publik baru.
   - WireGuard tetap koordinasi + demux UDP 8080 (klasifikasi prefix "LOSS"
     vs header WG) — TIDAK diganggu mekanisme data plane; payload measurement
     TIDAK boleh pindah ke WireGuard (Part 3.4 dipatuhi; lab scale WG-off
     default tetap).
3. **rp_filter/asimetri:** lab mematikan rp_filter di netns; resep V61
   menanganinya per-node (decap + DNAT-to-local, bukan VIP-on-lo yang
   terbukti membajak tabel local pada worker real). Sudah direkonsiliasi.
4. **MTU/fragmentasi:** lab MTU 1600 veth; resep FOU/VXLAN produksi menambah
   overhead header — dokumentasi resep V61 mencatat bound; belum ada bukti
   masalah pada TCP MSS clamp di jalur tunnel (belum diuji real — menunggu
   pasangan viable).

### 2.3 Status real-fleet (tidak berubah)

Matriks edge V62-s2 berlaku penuh — **tidak ada pasangan target/worker
viable**; prasyarat tepat: **satu host kelas egress-permisif** (dedicated VPS
tanpa uRPF, NAT 1:1/DMZ) sebagai worker untuk target 16143, ATAU target baru
untuk worker VPS-2. Tidak ada pelemahan kriteria; tidak ada percobaan bypass
filtering provider (terlarang Part 9).

## 3. Perlindungan regresi (mandat Phase 1)

- dsr-lab CI hijau pada HEAD eksak (run 52887321500) — baseline terjaga.
- Fix atribusi lane `/download` (web) TIDAK menyentuh lane NetGauge/WS maupun
  evaluator; test regresi `internal/httpapi/download_attrib_test.go`
  (2 test, termasuk negative: guid hilang/cacat ⇒ respons tak berubah,
  registry tak tersentuh).
- Slice S0 (`adfe6b2`) cherry-picked HANYA perbaikan counting + 4 test branch
  + 2 test baru V63 (interleave control frame semantik referensi; negative
  pesan-terpisah). NOL kode 307/handoff ikut serta; branch G3 tetap tertahan
  gerbang operator.

## 4. Vonis Phase 1

`DL_REFERENCE_ARCHITECTURE = C3_PRIME_NODE_CONTROLLED_DSR` (LOCKED) ·
`DL_MECHANISM_BASELINE = ACCEPTED` · `DL_PASS_LAB = PASS` (same-day CI) ·
`DL_PASS_REAL = BLOCKED_EXTERNAL` (prasyarat VPSxxx-kelas, spesifik).
