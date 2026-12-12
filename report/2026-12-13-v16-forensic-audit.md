# LAPORAN AUDIT FORENSIK INDEPENDEN V16 — SpeedtestServerSwarm

**Independent Forensic Audit, Official Speedtest Data-Plane Validation & Main Objective Feasibility Gate**

| Item | Nilai |
|---|---|
| Tanggal audit | 2026-12-13 (Asia/Jakarta) |
| Auditor | Agen audit independen (mode STRICT READ-ONLY) |
| Repositori target | `smahud/SpeedtestServerSwarm` @ `main` |
| Repositori referensi historis | `smahud/SpeedtestServer` (parent) |
| Repositori konteks | `smahud/uaeg` (tidak termasuk lingkup audit teknis; hanya state) |
| Baseline rekonsiliasi | V15, PR #15, `687eb0c1bfb710c158c316b82eaae2004ba7ede8`, CI `48962063005`, artifact `v15-anycast-lab-evidence.zip`, `report/2026-12-12-v15-zero-relay-data-plane.md` |
| Mode | READ-ONLY penuh. Tidak ada perubahan source, workflow, dokumentasi, merge, commit, PR, release, deployment, DNS, routing, atau akses/mutasi VPS live. Kredensial operator (uaeg/Cloudflare/PAT) tidak dicantumkan dan tidak digunakan untuk mutasi apa pun. |
| Verifikasi eksternal | DNS pasif + daftar server publik Ookla/speedtest.net + metadata CI publik GitHub + query DNS record Cloudflare READ-ONLY (disetujui operator) |
| Disiplin label | PASS / PASS_LAB / PASS_REAL / FAIL / UNKNOWN / NOT_RUN / SKIPPED. Tidak ada konversi UNKNOWN/SKIPPED menjadi PASS. |

Metode: clone read-only ketiga repositori pada HEAD terbaru, pembacaan source per-baris untuk seluruh workstream A–I, pemeriksaan langsung data mentah evidence historis (F8a/F8b, diverter, timeline), rekonsiliasi metadata CI/artifact melalui API publik, verifikasi eksternal pasif, dan perhitungan SHA-256 untuk setiap berkas bukti (ledger di Part 6). Setiap temuan menyertakan referensi `file:baris` yang dapat direproduksi.

---

## Part 1 — Executive Verdict

**Apakah target utama feasible?**

**Ya — secara arsitektur feasible, dan hanya pada satu kelas topologi: anycast/ECMP per-flow (kandidat C-1),** yaitu semua worker memegang VIP bersama sebagai alamat serving langsung (`/32` di `lo`), fabric provider meng-hash setiap koneksi (5-tuple) ke tepat satu worker, dan setiap worker mem-terminasi koneksi kliennya sendiri di kedua arah. Terdapat bukti level protokol bahwa ini kompatibel dengan client resmi: satu sesi CLI resmi 1.2.0.84 terdiri dari **34 koneksi TCP + 3 flow UDP yang semuanya independen**, mengumumkan satu UUID sesi tunggal pada probe pemenang, dan **tidak ada state lintas-koneksi wajib di server di luar UUID** (NETGAUGE_SESSION_MAP §2.3; F2a/F5-n22/F8a/F8b). Mesin kontrol V15 (lease bertanda tangan ed25519, scheduler otomatis, fail-closed node, fabric LAB) sudah terbukti di LAB CI dengan client resmi.

**Apakah source saat ini sudah dapat mencapainya?**

**Belum.** Penghalang bersifat dua lapis:

1. **Penghalang fundamental — fabric produksi tidak ada (V16-08).** Seluruh mekanisme anycast saat ini hanya ada sebagai emulasi LAB (`tests/v15/fabric-agent.go` di network namespace). Integrasi produksi (BGP/anycast/route-API provider) belum diimplementasikan di mana pun. V14 telah membuktikan dengan bukti live bahwa kedua provider saat ini berada di belakang NAT provider — tanpa routed prefix, tanpa sesi BGP, tanpa L2, tanpa hook DSR (CURRENT_STATE.md:26; V14 report §5 Test D) — sehingga pada infrastruktur sekarang target akhir **NO-GO terbukti**. Keputusan fabric adalah keputusan komersial operator yang belum diambil.
2. **Penghalang integritas bukti — asersi LAB V15 cacat (V16-01, V16-02, V16-10, V16-12).** Klaim "ALL CHECKS PASS" pada CI run 48962063005 mengandung: pembacaan field `packetloss` yang tidak pernah ada di JSON client resmi (field sebenarnya `packetLoss` — terbukti dari berkas `cli.json` mentah), sehingga asersi L1 *loss coherence* lolos secara vakum; rute ECMP untuk sesi terdistribusi diprogram manual, bukan otomatis end-to-end; batas no-transit terlalu longgar (2× share + 10 MB + 75% total, RX/TX digabung); dan tidak ada packet capture. Konsekuensinya: bukti LAB V15 valid pada level distribusi DL/UL, tetapi **belum valid pada level koherensi loss-channel dan bukti no-transit**.

**Apa yang sudah berhasil (dengan bukti):**

- Data plane native: paritas protokol NetGauge/TLS/HTTP/UDP terverifikasi terhadap client resmi dan binary resmi OoklaServer 2.11.5.2 (parent repo, battery + differential labs; v1.0.0 PASS_REAL pada VPS-1).
- Control plane zero-relay: `internal/routeplan` (lease ed25519 terikat NetworkID+NodeID+TTL+nonce), scheduler heartbeat-driven berkapasitas, mesin state fail-closed node (`routeagent.go`), op executor `routelink` yang di-typed, wiring fail-closed (`STS_ROUTE_ENABLED` default OFF), event atribusi `udp_loss`.
- LAB: S1 (3 worker enrolled + leased + announced; ECMP 3 nexthop berbobot), A0/D1 (sesi resmi EXIT=0; ≥2 worker DL dan UL dalam satu sesi), C1 (controller mati — sesi tetap selesai; renew otomatis), F1 (worker mati — fabric withdraw tanpa controller; pemulihan re-announce), RB (rollback satu jalur) — semua PASS_LAB di runner CI real-root.
- Live fleet: VPS-0 + VPS-1 berjalan `v1.5.0-beta.1` (V14 P0); **identitas resmi Ookla VPS-1 (ID 75239) utuh** — terbukti CLI resmi EXIT=0 dengan DNS nyata pada 2026-12-11/12 (CURRENT_STATE.md:25,47).
- Kejujuran label: V8 ingress-relay ditandai INTERMEDIATE secara eksplisit dan tidak pernah dipromosikan sebagai final; verdict V14 sendiri menyatakan FAIL untuk tujuan akhir no-relay pada fleet NAT — bukti disiplin yang baik.

**Apa yang belum berhasil:**

- Fabric produksi (V16-08/09) — belum ada sama sekali; keputusan provider tertunda.
- Koherensi loss-channel multi-worker (V16-02): state sesi per-worker in-memory; `INITPLOSS`/`PLOSS` memakai heuristik *latest-session-by-IP / global-latest*; PLOSS dan flow UDP dapat jatuh di worker berbeda tanpa permukaan bukti yang dapat mengatribusikannya.
- Transaksionalitas lifecycle route (V16-03/04/05/06): objek yang dipakai saat restart bukan objek hasil verifikasi signature; mutasi kernel tidak di-rollback saat persist gagal; kegagalan withdraw ditelan; revokasi memblokir cleanup keselamatan.
- Stabilitas established-flow saat kegagalan node (V16-11): TIDAK PERNAH diuji — semua uji outase dilakukan antar-sesi.
- Pemodelan kapasitas full-duplex (V16-13): `NormalizeWeight` = max(DL,UL), 10 Mbps/langkah; tidak ada pemodelan saturasi NIC/CPU/queue-drop.

**Kesimpulan Part 1:** target tidak menyimpang dan tetap dapat dicapai; sisi proyek (control plane) sudah jauh lebih maju daripada kebutuhan minimum; **penghalang menentukan adalah keputusan fabric/provider**, disertai koreksi P0 integritas bukti yang wajib diselesaikan sebelum pilot fisik dapat diterima sebagai PASS_REAL. Jalur tercepat menuju production beta dirinci di Part 9.

---

## Part 2 — Repository and CI State

Semua angka berikut diverifikasi ulang pada saat audit (bukan asumsi dari master prompt). Clone bersih (working tree bersih) dan identik dengan GitHub.

### 2.1 Repositori target — SpeedtestServerSwarm

| Item | Nilai terverifikasi |
|---|---|
| HEAD `main` (satu-satunya branch) | `687eb0c1bfb710c158c316b82eaae2004ba7ede8` — "docs(report): record CI green on the merged V15 head — PR #15 merged at 08a3ebbe" (2026-12-12 10:14:45 UTC) |
| Merge PR #15 | Merge commit `08a3ebbe79cce2f39d8aa1864e59758a7c741e2c`, head PR `4965acda8f9b76bde49d380ca6133f1928f3e26d`, merged 2026-12-12T10:12:13Z; branch `v15/zero-relay-data-plane` dihapus — hanya `main` tersisa (kebijakan §51 terpenuhi) |
| Perubahan setelah PR #15 | Tepat satu commit dokumen (`687eb0c`). **Tidak ada perubahan implementasi setelah V15** — tidak ada temuan audit yang pernah ditangani pada HEAD ini. |
| PR terbuka | Tidak ada. PR #1–#15 semuanya closed; #12 dan #13 ditutup sebagai draft tanpa merge (tercatat historis). |
| Release | 12 tag: `v0.1.0` … `v1.5.0-beta.1` (2026-12-11T20:30:19Z, dipotong dari `1fcaeecca477776d17ddd74209f711d9d31023f4`). **Pekerjaan V15 tidak termasuk dalam rilis mana pun** — `v1.5.0-beta.1` dipotong sebelum merge PR #15. |
| CI | 683 run total. Dua terbaru: `48962063005` (push `main` @ `687eb0c`, success, 2026-12-12T10:14:48Z→10:21:08Z) dan `48961836009` (push `main` @ `08a3ebb`, success). Run `48957178816` (push branch @ `4965acd`) dan `48959592014` (PR #15) juga success — konsisten dengan laporan V15 §F.4. **CI terbukti berjalan pada commit yang benar-benar menjadi HEAD** (head_sha API = `687eb0c…`). |
| Artifact (run 48962063005) | `v15-anycast-lab-evidence` (id 16610978417, 304.496 B, 2026-12-12T10:17:29Z, belum expired), `v9-ecmp-lab-evidence` (73.402 B), `scale-lab-report` (628 B). Unduhan isi artifact memerlukan autentikasi dan tidak dilakukan pada audit ini — dicatat sebagai keterbatasan (Part 6); verifikasi isi mengandalkan source harness + log yang direkonstruksi dari kode. |
| Integritas bukti vs baseline master prompt | Cocok: HEAD = `687eb0c`, CI = 48962063005, artifact = `v15-anycast-lab-evidence.zip`, laporan = `report/2026-12-12-v15-zero-relay-data-plane.md`, PR #15 — semuanya tepat seperti baseline yang ditetapkan master prompt. |

### 2.2 Repositori referensi — SpeedtestServer (parent)

- HEAD: `05bc77687961e0a75542cca7719c1bd6fe78c067` (2026-12-12 10:13:22 UTC). Berisi binary resmi OoklaServer (linux-x86_64/aarch64, windows, macosx), hasil reverse engineering (objdump/readelf/rizin/ghidra/gdb/strings), implementasi TS/JS, laboratorium validasi differential, `hybrid/` (arsitektur gateway+Workers lama yang digantikan), `speedtest-cli_official` (CLI resmi 1.2.0 — sumber pin SHA256 untuk LAB), dan `validation/diversion-lab` (peta sesi + evidence mentah F0–F8).
- Anomali penting untuk V16-01: seluruh berkas `cli.json` asli CLI resmi memakai field **`packetLoss`** (contoh: `hybrid/lab/evidence/e-k-speedtest-front/t1-official-cli-74964.json:1` — `"packetLoss":0`); string `packetloss` hanya muncul di internal binary (`reverse-engineering-batch/method3-strings/strings_8plus.txt:8054`), bukan di output JSON.

### 2.3 Repositori konteks — uaeg

- HEAD: `d9eeb22193a758730857b56c3c88919e435a6c05` (2026-12-12 15:22:55 UTC). Di luar lingkup audit teknis V16 (tidak dirujuk master prompt); dicatat hanya sebagai state.

### 2.4 Verifikasi eksternal pasif (2026-12-13)

| Pemeriksaan | Hasil |
|---|---|
| DNS `speedtest.lumajangnetworks.my.id` | A → `45.126.249.250` (VPS-1) — **unproxied/DNS-only** (Cloudflare, proxied=False, TTL 300). Endpoint resmi Ookla TIDAK melewati proxy Cloudflare — tidak ada relay CF pada data plane resmi. |
| Cloudflare (read-only) zone `lumajangnetworks.my.id` | 13 record; `controller.` → 125.164.211.195 (VPS-0, unproxied); `gw.` → 45.126.249.250 (proxied=True — kanal gw, bukan data plane speedtest); `local.speedtest.` → 127.0.0.1; apex → 34.128.166.114. |
| DNS `kudus.an-group.my.id` | A → `157.20.207.213` (VPS-2); `speedtest.an-group.my.id` → **placeholder `1.1.1.1`** (VPS-2 memang belum dideploy — konsisten dengan dokumen; ada pula record AAAA `::ffff:157.20.207.213` — IPv4-mapped, ganjil tetapi tidak berbahaya). |
| Daftar server resmi Ookla (ID 75239) | API publik `www.speedtest.net/api/js/servers` memakai geolokasi IP (lat/lng diabaikan; dari titik audit terdeteksi Oregon) — **verifikasi independen posisi hari ini tidak dimungkinkan**. Bukti terkuat terakhir dari repo: 2026-12-11/12 CLI resmi `-s 75239` dengan DNS nyata EXIT=0 (CURRENT_STATE.md:25,47). Catatan: snapshot daftar Surabaya 2026-11-24 (`server-list-surabaya.json`) memuat 66281 dan 74964 tetapi **tidak memuat 75239** — anomali pencatatan yang layak diverifikasi operator dari jaringan Indonesia (lihat Part 6 keterbatasan). |
| Identitas IP fleet | VPS-0 = 125.164.211.195 (rentang broadband — konsisten dengan temuan "NAT-fronted" V14); VPS-1 = 45.126.249.250; VPS-2 = 157.20.207.213. |

---
## Part 3 — Official CLI Reverse Engineering (Output A: Official Client Protocol and Session Map)

Sumber: pemeriksaan langsung data mentah parent repo — `validation/diversion-lab/reports/NETGAUGE_SESSION_MAP.md`, `evidence/c1-all-b/` (34 koneksi + 3 UDP, CLI 1.2.0.84, exit 0), `evidence/f8a/`, `evidence/f8b/`, `analysis/EXPERIMENT_MATRIX.md`, `hybrid/lab/evidence/e-k-speedtest-front/*.json` (berkas `cli.json` resmi), disilangkan dengan implementasi `internal/native/netgauge.go`, `udploss.go`, `distributor.go` pada HEAD Swarm.

### 3.1 Peta sesi CLI resmi (per satu sesi pengujian)

CLI resmi (Ookla CLI 1.2.0.84, tanpa modifikasi, sha256 terpin `31f1124c…`) membuka **34 koneksi TCP + 3 flow UDP** ke SATU endpoint terpin (host:port tunggal, tidak pernah re-resolve; config di-fetch tepat satu kali per sesi):

| # | Jenis koneksi | Perintah teramati | Volume (c→s / s→c) | Umur | Identitas sesi | Konsekuensi bila dilayani worker berbeda |
|---|---|---|---|---|---|---|
| 1,3,5,7,9,11,13,15,16,18,21 (11 koneksi) | zero-byte (warm-up) | — (buka-tutup tanpa data) | 0/0 | 0–4 ms | — | Tidak relevan untuk routing; tetap harus dihitung dalam kebijakan per-N |
| 2,4,6,8,10,12,14,17,19,20 (10) | probe seleksi (terenkripsi) | hello biner terenkripsi → `ERROR` (fallback) → `HI` → `GETIP` → `PING`×3 → close | ~80–95 B / 124 B | 3–10 ms | per-kandidat server | Aman di worker mana pun |
| 22 (1) | probe pemenang (terenkripsi) | hello biner → `ERROR` → `HI <UUID>` → `GETIP` → `PING`×5 | 202/162 B | 2 ms | **mengumumkan UUID sesi tunggal** | Aman; UUID dipelajari worker mana pun yang menerimanya |
| 23 (1) | koneksi loss (long-lived, SELALU plaintext) | `HI <UUID>` → `INITPLOSS` → `PLOSS` setiap ~500 ms | 56/63 B | 12,8 s (seumur sesi) | UUID | **Kritis**: untuk akuntansi server-side yang benar, koneksi ini harus se-worker dengan flow UDP (lihat 3.2) |
| 24,29 (2) | ping-monitor (fase DL dan UL) | `HI <UUID>` → `PING` berulang | ~3–7 KB | 10–15 s | UUID | Aman per-flow |
| 25–28 (4) | worker download | `HI <UUID>` → `DOWNLOAD 32000000` berulang ~100 ms | ~1,8 KB / **GB-scale** | 12,3 s | UUID | Beban DL berat — target utama distribusi per-flow |
| 30 (1) | kontrol upload | `HI <UUID>` → `CAPABILITIES` → `UPLOAD_STATS 15000 16 0` (→ `ERROR`, ditoleransi) | 77/93 B | 9,5 s | UUID | Aman |
| 31–34 (4) | worker upload | `HI <UUID>` → `UPLOAD 32000000 15000 16` + payload 31.999.975 B | **GB-scale** / ~1,6 KB | 9,5 s | UUID | Beban UL berat — target distribusi per-flow |
| UDP ×3 endpoint | stream loss / loaded-latency | `LOSS <timer> <seq> <uuid> [<clientTimer>]` | 244+245+188 datagram; 244+0+188 RECV | seumur sesi | 3 UUID berbeda; **endpoint tengah = UUID result-id, tanpa RECV (init), diakuntansikan via PLOSS** | 2 endpoint echo → RECV dibalas worker pemegang flow; 1 endpoint no-echo → bergantung pada PLOSS se-worker |

Fakta terverifikasi yang menentukan kelayakan arsitektur (EVIDENCE_RECONCILIATION §1a, semua VERIFIED dengan ≥3 reproduksi):

1. **UUID sesi tunggal** diumumkan pada probe pemenang dan dipakai ulang oleh SEMUA koneksi pasca-seleksi dan datagram UDP. **Tidak ada state lintas-koneksi wajib di server di luar UUID** — backend mana pun yang menerima `HI <UUID>` dapat melayani koneksi itu (terbukti F2a 3/3, F5-n22 3/3). Inilah dasar matematis kelayakan per-flow routing.
2. **Pembelajaran enkripsi per-koneksi**: probe seleksi mencoba hello terenkripsi; bila dijawab `ERROR`, CLI fallback ke plaintext **pada koneksi itu** (F5-n22 conn 24 membuktikan fallback per koneksi di tengah sesi). Daemon resmi menerima hello terenkripsi → seluruh koneksi pengukuran run itu terenkripsi; **koneksi loss SELALU plaintext** (F0: enc=true semua kecuali conn 23).
3. CLI mem-pin SATU endpoint; tepat 1 fetch config per sesi; tidak ada re-resolve/re-fetch di tengah sesi (semua `proxy.jsonl`).
4. Output JSON CLI memakai field **`packetLoss`** top-level; `persisted` di `result.persisted`.

### 3.2 Loss-channel — temuan kunci dari data mentah F8a/F8b (dibuka langsung)

- **F8a** (`evidence/f8a/analysis.txt`): TCP semua → A, UDP → B. PLOSS dijawab oleh A yang tidak pernah melihat UDP; RECV datang dari B (240 datagram masuk, 160 RECV kembali — endpoint tengah memang tanpa balasan). Hasil: **CLI exit=0, loss=true(0)**. Client **toleran** terhadap akuntansi PLOSS lintas-backend; angka loss klien tampaknya didominasi endpoint echo (yang dibalas langsung oleh worker pemegang flow UDP).
- **F8b** (`evidence/f8b/analysis.txt`): TCP semua → B, UDP → A (daemon resmi). Tidak ada RECV sama sekali (`be→cli=0`; B: udpRecv 0). Hasil: **`loss=false(null)`, VERDICT `complete:false`, namun CLI tetap exit=0**. Artinya: (a) daemon resmi tidak membalas RECV bila `INITPLOSS` tidak pernah sampai ke dia — konsistensi PLOSS↔UDP satu backend adalah syarat pada sisi server; (b) CLI dapat menyelesaikan sesi dengan EXIT=0 **tanpa angka packet loss** — kelas kegagalan persis yang menghasilkan *vacuous pass* pada harness V15 (V16-01).
- Kesimpulan protokol untuk arsitektur multi-worker: (i) flow UDP echo dapat dilayani worker mana pun yang menerima flow itu (RECV dibalas langsung ke klien) — aman; (ii) endpoint no-echo (result-id) membutuhkan PLOSS se-worker — bila terpisah, angka server-side salah (F8a) atau loss hilang sama sekali (F8b bila sisi UDP-nya bukan daemon yang auto-register); (iii) daemon Swarm (implementasi saat ini) auto-register sesi dari UUID pada datagram LOSS pertama (`udploss.go:140-171`), sehingga perilakunya kelas-F8a (toleran) — tetapi tidak ada permukaan bukti yang dapat membuktikannya per-sesi (V16-02/V16-16).

### 3.3 Implikasi terhadap target utama

Jawaban atas pertanyaan penentu Workstream A: **ya — client resmi menghasilkan cukup banyak aliran independen** (4 worker DL + 4 worker UL + 2 ping-monitor + 1 loss TCP + 3 UDP = flow yang secara hash 5-tuple tersebar ke worker berbeda) **tanpa shared application state** di luar UUID. Per-flow ECMP menyebar aliran itu ke worker, dan setiap aliran di-terminasi tepat satu worker — terbukti di LAB (V9 CI run 47855170573; V15 CI run 48962063005, D1). Namun klaim "distribusi" hanya boleh dibuktikan dengan atribusi per-node yang memuat identitas sesi/flow — yang saat ini belum ada (V16-02/V16-16) — dan kestabilan established flow saat perubahan keanggotaan ECMP belum pernah diuji (V16-11).

---

## Part 4 — End-to-End Data-Plane Architecture (Output B)

### 4.1 Dua mode data plane yang ada hari ini (pemisahan §29.2)

**Mode INTERMEDIATE (LIVE di fleet produksi, `STS_DATAPLANE_MODE=ingress-relay`):**

```
client resmi ── TCP :8080 ──▶ VPS-1 (ID resmi 75239) = INGRESS
                               │ distributor V8 mem-terminasi SETIAP koneksi
                               │ TCP klien, lalu meng-splice:
                               │   CONTROL/loss/UDP → engine LOKAL
                               │   MEASURE (DOWNLOAD/UPLOAD) → weighted RR
                               ├──────────▶ backend vps0@125.164.211.195:8080
                               └ engine lokal
```

- `internal/native/distributor.go:1-39`: ingress mem-terminasi semua koneksi TCP klien lalu menjembatani (splice) koneksi ukur ke backend — **setiap byte remote transit NIC ingress di KEDUA arah** (`proxyMeasure`). Live 2026-12-07: UL 156→226 Mbps, tetapi DL 486→151 Mbps (egress ingress = batas agregat). Ini relay yang disanksi dengan label INTERMEDIATE — **bukan bukti target akhir** dan dilarang dipromosikan sebagai final (CONTRACT §0.7).
- LIVE saat ini: VPS-1 = ingress (endpoint resmi), backend = VPS-0 (CURRENT_STATE.md:25; verifikasi CLI resmi 404–439 Mbps DL, split NIC terverifikasi 40–44% DL / 52,6–75,6% UL oleh VPS-0).

**Mode FINAL zero-relay (target, machinery PASS_LAB, OFF secara default):**

```
                     ┌────────────────────────────┐
                     │ VPS-0 Master Controller    │
                     │ scheduler heartbeat:       │
                     │ lease ed25519 (NetworkID+  │
                     │ NodeID+TTL+nonce+weight)   │
                     └──────────┬─────────────────┘
          signed route lease via kanal direktif F22/F28 (respons heartbeat)
                     ┌──────────▼─────────────────┐
                     │ Worker node (VPS-1 dst.)   │
                     │ verify → apply VIP/32 (lo) │
                     │ → announce ke fabric       │
                     │ durable route_lease.json   │
                     │ fail-closed expiry watch   │
                     └──────────┬─────────────────┘
       metadata-only announcement {node, endpoint, lease, envelope}
                     ┌──────────▼─────────────────┐
                     │ ROUTING FABRIC (provider-  │
                     │ side; BUKAN anggota Swarm; │
                     │ tanpa payload)             │
                     │ verify signature, VIP,     │
                     │ binding, expiry; health-   │
                     │ probe; program ECMP L4     │
                     └──────────┬─────────────────┘
                                │ per-flow ECMP (hash 5-tuple)
   client resmi ────────────────┴─▶ worker k mem-terminasi & melayani
   (satu endpoint VIP)              koneksinya sendiri: DL dari k,
                                    UL di k, loss-flow di k
```

### 4.2 Jalur DL dan UL (mode final)

- **Ingress**: client → VIP:8080 → fabric hash 5-tuple → worker k (koneksinya DL/UL/ping/loss mendarat di k).
- **Egress**: worker k membalas **dari NIC-nya sendiri** dengan source VIP (VIP /32 di `lo`; `rp_filter=0` diperlukan karena jalur asimetris — LAB: anycast-lab.sh:507-514). Tidak ada hop lain: **payload tidak pernah transit node proyek lain**.
- Control plane (gossip/discovery/direktif/announce) tidak pernah membawa payload; Guest CF worker hanya metadata discovery (dan jalur DIRECT EDGE 307 untuk lane HTTP `/download`//`upload.php` — client mengambil langsung dari edge CF; bukan relay).

### 4.3 Katalog relay yang musti dibuktikan TIDAK terjadi (dan buktinya hari ini)

| Mekanisme potensial relay | Status bukti saat HEAD |
|---|---|
| V8 ingress splice (LIVE intermediate) | TERJADI hari ini di produksi — disanksi, berlabel INTERMEDIATE, rollback baseline (V16-21) |
| Fabric membawa payload | Tidak — fabric hanya routing; LAB fabric-agent `fabric-agent.go` tidak pernah membaca/menulis payload; router netns hanya mem-forward (bukti NIC per worker) |
| Payload transit antar-worker (east-west) | Di LAB dibatasi dengan bound NIC (longgar — V16-12); **tanpa packet capture**; RX/TX digabung; east-west vs client-facing tidak dipisah pada topologi LAB |
| Tunnel/proxy TCP/UDP terpusat via anggota | Tidak ada di jalur final (`STS_DATAPLANE_MODE=anycast-ecmp` menolak konfigurasi relay — distribution.go:88); mode ingress-relay eksplisit ditolak bila konfigurasi V8 diset |
| Cloudflare sebagai payload | Endpoint resmi **unproxied** (terverifikasi DNS + API CF read-only); DIRECT EDGE hanya lane HTTP legacy via 307 (client fetch langsung) |

### 4.4 Sifat-sifat data plane yang wajib dijaga (pemeriksaan Workstream B)

| Sifat | Status di HEAD |
|---|---|
| VIP bersama / return path | VIP /32 di `lo`; balasan dari NIC worker (asimetris) — terbukti LAB; produksi bergantung fabric provider (belum ada) |
| Distribusi TCP per-flow | PASS_LAB (kernel `fib_multipath_hash_policy=1`; D1) |
| Distribusi UDP per-flow | PASS_LAB secara afinitas (flow tunggal mendarat 1 worker); koherensi PLOSS↔UDP tidak dibuktikan (V16-02) |
| NAT provider | Fleet saat ini NAT-fronted (V14 Test D live) — fabric anycast tidak mungkin pada infrastruktur ini; VIP bersama lintas provider menuntut prefix milik sendiri |
| Session affinity | Tidak diperlukan lintas-koneksi (bukti protokol Part 3) — satu-satunya afinitas wajib: loss-channel PLOSS↔UDP satu worker (belum dijamin, V16-02) |
| Worker independence | Ya — tanpa shared state lintas-node (by design); state loss in-memory per-worker (V16-02) |
| Asymmetric routing | `rp_filter=0` di LAB; di produksi perlu konfigurasi uRPF per provider — belum didokumentasikan untuk fabric produksi |
| Withdrawal / recovery worker | PASS_LAB (fabric probe withdraw; re-announce pada restart); kegagalan withdraw node-side ditelan (V16-05); probe fabric menguji underlay bukan layanan VIP (V16-18) |
| Established-flow saat kegagalan | **NOT_RUN** (V16-11) |
## Part 5 — Findings Register

### 5.1 Konfirmasi temuan V15 (daftar pemeriksaan master prompt §16) terhadap HEAD `687eb0c`

| ID | Temuan V15 | Prioritas master prompt | Hasil verifikasi mandiri pada HEAD |
|---|---|---|---|
| V16-01 | packetloss/packetLoss false PASS | P0 | **TERKONFIRMASI + diperketat** — bukti definitif: JSON CLI resmi memakai `packetLoss` (berkas `cli.json` asli); harness membaca `packetloss` → selalu None → asersi L1 lolos vakum bila baseline juga None |
| V16-02 | UDP multi-flow & TCP PLOSS coherence | P0 | **TERKONFIRMASI** — heuristik latest-by-IP/global-latest; udp_loss tanpa UUID & diemit pra-validasi; echo tidak membuktikan RECV; WriteToUDP diabaikan; tanpa atribusi PLOSS |
| V16-03 | Signed lease vs local record mismatch | P0 | **TERKONFIRMASI** — jalur restart memverifikasi envelope tetapi memakai field file lokal; hasil VerifyLease dibuang |
| V16-04 | Apply/persist non-transactional | P0 | **TERKONFIRMASI + diperluas** — node (kernel mutasi tanpa kompensasi) dan controller (rollback memori tak lengkap + ops.json tak re-persist) |
| V16-05 | Withdrawal error swallowed | P0 | **TERKONFIRMASI** — event-only, record dikosongkan, tanpa retry, ack tetap sukses |
| V16-06 | Revocation vs route cleanup | P0 | **TERKONFIRMASI** — executor disable menolak `del` juga; cleanup keselamatan mustahil |
| V16-07 | Lease expiry vs fabric lifetime | P0 | **TERKONFIRMASI** — node fail-closed TTL+skew 300s; fabric tanpa sweeper expiry; withdraw announcement best-effort tanpa retry |
| V16-08 | Production fabric belum tersedia | P0 | **TERKONFIRMASI** — hanya emulasi LAB; integrasi produksi nihil; provider live terbukti NAT-fronted (V14) |
| V16-09 | Fabric authentication & announcement integrity | P0 | **TERKONFIRMASI (parsial)** — LAB: verifikasi signature OK, transport plaintext; produksi: belum ada subjek yang bisa diautentikasi |
| V16-10 | D1 manual ECMP, bukan bukti routing otomatis end-to-end | P0 | **TERKONFIRMASI** — rute sesi terdistribusi diprogram manual (`ip route replace`); fabric hanya terbukti pada level keberadaan (S1) |
| V16-11 | Established TCP flow stability | P0 | **TERKONFIRMASI sebagai NOT_RUN** — semua outase diuji antar-sesi; tidak ada kill mid-session |
| V16-12 | NIC no-transit terlalu longgar | P0 | **TERKONFIRMASI** — 2× share + 10 MB + 75% total; RX+TX digabung; tanpa capture; tanpa pemisahan east-west |
| V16-13 | Full-duplex capacity weighting | P1 | **TERKONFIRMASI** — max(DL,UL), 10 Mbps/langkah; tanpa pemodelan duplex/saturasi |
| V16-14 | Scheduler membership cleanup | P1 | **TERKONFIRMASI** — dropRouteLocked dead code; handleLeave tidak membersihkan routes |
| V16-15 | Restart route reapply error | P1 | **TERKONFIRMASI (dengan nuansa)** — idempotensi EEXIST kini ditangani; sisa celah: tanpa re-announce & retry saat reapply gagal |
| V16-16 | Metrics/session attribution | P1 | **TERKONFIRMASI** — tanpa UUID/port; kolisi sesi se-IP tak terbedakan |
| V16-17 | Documentation/evidence reconciliation | P1 | **TERKONFIRMASI** — klaim V15 §F.4 melampaui bukti; matriks F8a/F8b tertinggal; alias LAB 66281 vs kebijakan 75239 |

### 5.2 Findings Register lengkap (temuan lama terkonfirmasi + temuan baru)

| ID | Severity | File/Component | Finding | Evidence | Impact | Required Action |
|---|---|---|---|---|---|---|
| V16-01 | P0 | tests/v15/anycast-lab.sh:651,688; cli_field | Harness membaca `d.get('packetloss')` — field tidak ada di JSON CLI resmi (yang benar `packetLoss` top-level); bila baseline & distributed sama-sama tanpa angka, L1 mencetak "PASS … no packet-loss figure in either run" | Parent `cli.json` asli (`"packetLoss":0`); strings_8plus.txt:8054 (hanya internal binary); anycast-lab.sh:783-784 | Asersi L1 CI 48962063005 vakum; klaim "loss coherent" V15 §F.4 tanpa dasar data | Baca `packetLoss`; angka hilang = FAIL/UNKNOWN sesuai konteks; tolak kelas F8b (packetLoss null + complete:false) |
| V16-02 | P0 | internal/native/udploss.go:30-63,101-135,118-121,133; metrics.go:92-105 | INITPLOSS=latest-by-IP; PLOSS=global-latest tanpa filter IP; udp_loss diemit sebelum validasi; `echo` bukan bukti RECV terkirim; WriteToUDP error diabaikan; tanpa event PLOSS TCP | F8a/F8b mentah; file:baris | Akuntansi loss server-side salah diam-diam multi-worker; acceptance D (session coherence) tak terpenuhi | Korelasi UUID+port di semua event; RECV dicatat hasil; L1 memverifikasi PLOSS↔UDP se-worker; uji 2 klien se-IP |
| V16-03 | P0 | internal/swarm/routeagent.go:144-200 | Restart: signature `rec.Envelope` diverifikasi (168) tetapi parse-nya dibuang; apply/withdraw pakai `rec.Lease.*` dari file lokal tak terverifikasi; ValidateVIP tak diulang untuk rec.Lease | routeagent.go:168-193 | Integritas data bertanda tangan rusak di jalur restart (butuh akses tulis stateDir) | Objek hasil VerifyLease = sumber tunggal kebenaran untuk seluruh keputusan restart |
| V16-04 | P0 | internal/swarm/agent.go:1194-1231; internal/control/routescheduler.go:165-176 | Node: mutasi kernel (RouteApply) sebelum persist; gagal persist → rollback memori tanpa kompensasi kernel; tanpa sweep startup VIP-yatim. Controller: saveRoutes gagal → routes-entry tak di-rollback; pending dihapus dari memori tanpa re-persist ops.json; komentar "retry next heartbeat" salah (has=true menghalangi) | file:baris | Kernel/durable/controller/fabric dapat saling bertentangan; orphan VIP pada crash window | Transaksi persist-atau-kompensasi; sweep startup; perbaiki rollback controller + re-persist ops.json |
| V16-05 | P0 | internal/swarm/routeagent.go:84-99,205-229 | Withdraw (direktif & expiry): kegagalan RouteApply(del) hanya event; record dikosongkan → tanpa retry; ack tetap sukses ("wedged link" diutamakan atas correctness) | routeagent.go:88-97,218-224 | VIP dapat tertinggal di kernel selamanya sementara durable bilang withdrawn | Retry terbatas; jangan ack/kosongkan sebelum kernel terbukti bersih (verifikasi post-del) |
| V16-06 | P0 | main.go:760-769; executor.go:362-383,560-581; routelink.go:55-57 | OnRevoked → DisableRequest → marker → opRouteLink menolak SEMUA op termasuk `del`; routeLeaseLoop gagal cleanup (ditelan V16-05) | file:baris | Node tercabut kehilangan kemampuan cleanup keselamatan; VIP menetap sampai reboot/manual | Izinkan `del`-saja saat disabled, atau jalur cleanup revokasi khusus tanpa privilege baru |
| V16-07 | P0 | routeplan.go:43,102-107,258; fabric-agent.go:135-151,183-206 | Node pertahankan VIP sampai TTL+skew 300s (≤9 mnt pasca revokasi — by design); fabric: expiry dicek hanya saat announce; probeLoop tanpa sweeper; withdraw announcement best-effort tanpa retry (routeagent.go:236-292) | file:baris | Jendela serving pasca-revokasi; stale nexthop bila withdraw hilang | Sweeper expiry fabric; retry berkala withdraw; selaraskan TTL fabric↔lease |
| V16-08 | P0 | (absen) — tidak ada integrasi fabric produksi | Fabric produksi tidak diimplementasikan; hanya emulasi LAB netns; `STS_ROUTE_ANNOUNCER` HTTP satu-satunya antarmuka; V14 bukti live provider NAT-fronted | routeplane.go:19-22; CURRENT_STATE.md:26; distributed-data-plane-research.md §3 | Target akhir mustahil di infrastruktur sekarang; pilot fisik tertunda | Keputusan fabric operator (Part 7) + implementasi integrasi + uji produksi |
| V16-09 | P0 | fabric-agent.go (LAB); produksi N/A | LAB: announcement terverifikasi signature tetapi HTTP plaintext; produksi: belum ada mekanisme autentikasi fabric sama sekali | fabric-agent.go:108-164 | Keamanan fabric produksi belum terdefinisi | Definisikan autentikasi (TCP-MD5 BGP / mTLS / OAuth route-API) bersama V16-08 |
| V16-10 | P0 | anycast-lab.sh:638-671 | A0 menimpa rute secara manual; D1 "restore ECMP" manual `ip route replace` (komentar kode mengakui fabric agent tak bisa direprogram); fabric hanya terbukti di level keberadaan rute (S1:621-625) | anycast-lab.sh:661-671 | Tidak ada bukti end-to-end otomatis announce→fabric→sesi | Fabric reprogram idempoten via announce; larang manipulasi rute manual di jalur acceptance; uji ulang D1 otomatis |
| V16-11 | P0 | anycast-lab.sh:796-922 | C1/F1/RB membunuh node/controller ANTAR sesi lalu menjalankan sesi baru; tidak ada kill mid-session; ECMP rehash/route-flap tak diuji | anycast-lab.sh | Syarat acceptance E (established connection) UNKNOWN | Uji mid-session kill + route change; verifikasi flow lama tetap hidup |
| V16-12 | P0 | anycast-lab.sh:697-703,748-769 | No-transit: gagal hanya bila nic > 2×share+10 MB atau > 75% total; RX+TX dijumlah; tanpa packet capture; ambang kontribusi > 1 MB vs sesi 44 GB | anycast-lab.sh | Bukti no-transit lemah; relay < 2× share lolos | Perketat bound (≈ share + margin); pisah RX/TX; packet capture; kuantifikasi share |
| V16-13 | P1 | routeplan.go:209-225; routescheduler.go:113-123 | NormalizeWeight = max(DL,UL) linear 10 Mbps/langkah; tanpa pemodelan full-duplex/saturasi/CPU/queue-drop; ECMP mendistribusikan flow bukan byte | file:baris | Node UL-lemah ter-overweight; fairness payload tak terjamin | Bobot per-arah atau min(DL,UL) — pilih desain paling sederhana yang terbukti cukup (Part 9) |
| V16-14 | P1 | routescheduler.go:228-238 (dead code); api.go:1089-1138 | dropRouteLocked tak pernah dipanggil; handleLeave tidak membersihkan routes; revoked tak bisa heartbeat → entri routes.json mengendap | grep repo: nol pemanggil | State membengkak; inkonsistensi durable | Panggil dropRouteLocked dari leave/revokasi; bersihkan stale saat loadRoutes |
| V16-15 | P1 | routeagent.go:178-189; routelink.go:77-81; routeplane.go:93-97 | Reapply gagal → route_reapply_error tanpa re-announce (hanya cabang else) & tanpa retry langsung; pemulihan menunggu refresh ±TTL/2. EEXIT/EEXIST kini idempoten (kelas "Address already assigned" historis tak lagi memicu error palsu) | file:baris | Node VIP-less ±TTL/2 dengan lease durable valid | Retry terbatas + re-announce setelah reapply sukses |
| V16-16 | P1 | netgauge.go:249,272; metrics.go:92-105; udploss.go:118-121 | Event ukur hanya {ip,bytes}; tanpa UUID/port; kolisi sesi se-IP tak terbedakan; rekonstruksi sesi lintas-worker mustahil | file:baris | Acceptance C tak bisa dibuktikan | UUID+port di semua event; agregasi read-only di controller |
| V16-17 | P1 | report/2026-12-12-v15 §F.4; CURRENT_STATE.md:5; START_HERE.md; parent EXPERIMENT_MATRIX.md | Klaim V15 melebihi bukti (L1 vakum); CURRENT_STATE/START_HERE memuat klaim "ALL CHECKS PASS" yang mengandung asersi cacat; matriks F8a/F8b tertinggal ("BLOCKED" padahal evidence ada; "splitting corrupts" tak persis sesuai data mentah); alias LAB 66281 vs kebijakan 75239 | file/baris | Dokumentasi lebih kuat daripada bukti | Koreksi setelah harness diperbaiki; perbarui matriks dari data; nyatakan alias LAB |
| V16-18 (baru) | P1 | fabric-agent.go:183-215 | probeOK menguji underlay NodeIP:8080, bukan layanan VIP; tanpa sweeper expiry — worker yang withdraw VIP lokal tapi hidup di underlay tetap memegang nexthop → flow klien ke VIP blackhole di worker itu | fabric-agent.go | Kelas blackhole data plane mode kegagalan | Probe ke layanan VIP (atau VIP wajib terpasang saat announce diterima); sweeper expiry |
| V16-19 (baru) | P2 | anycast-lab.sh:177-201 | "conns" = jumlah event (dl_done+ul_done), bukan koneksi TCP; conn_open/conn_close tak dipakai; ambang kontribusi >1 MB sangat longgar | anycast-lab.sh | Metrik menyesatkan; share tak terkuantifikasi | conn_open per port + kuantifikasi share per worker |
| V16-20 (baru) | P2 | anycast-lab.sh:71-72 | LAB mem-pin CLI ke server ID 66281 (tuxsnet — pihak ketiga; DNS kini 160.25.58.7); `-s 66281` bergantung pada registrasi pihak ketiga di daftar live Ookla; berbeda dari kebijakan acceptance operator (75239) | anycast-lab.sh; server-list-surabaya.json | CI acceptance rapuh terhadap pihak ketiga | Alias ke server milik operator (75239, hosts-override non-publishing) |
| V16-21 (status) | P0-status | distribution.go:96; CURRENT_STATE.md:25 | Fleet LIVE saat ini adalah relay V8 (VPS-1 ingress splice ke backend VPS-0) — berlabel INTERMEDIATE jujur; bukan defect kode melainkan status quo yang menutup jarak ke target final | file:baris | Produksi belum menyentuh target final; tidak boleh disebut production-final | Transisi anycast-ecmp setelah fabric + pilot PASS_REAL (Part 9) |
| V16-22 (baru) | P2 | routescheduler.go:110 | `m.Health != "revoked"` redundan | routescheduler.go | Tanpa dampak | Bersihkan |
| V16-23 (baru) | P2 | routescheduler.go vs api.go | Kontrak penulis-tunggal OpID tersebar di dua jalur — risiko regresi | file:baris | Kecil | Satukan di satu fungsi |
| V16-24 (baru) | P2 | routelink.go:77-81 vs routeplane.go:93-97 | Set idempotensi del berbeda antara executor dan direct | file:baris | Perilaku beda LAB vs produksi pada edge-case | Satukan tabel idempotensi di routeplan |

Catatan severity: P0 = menghalangi target utama / keamanan / ketepatan data plane; P1 = menghalangi reliabilitas/production-readiness; P2 = kualitas. "P0-status" = status quo terdokumentasi yang menghalangi target (bukan cacat kode). Semua bukti dapat direproduksi dari clone pada HEAD yang dicantumkan di Part 2; SHA-256 di Part 6.

---
## Part 6 — Evidence Ledger

### 6.1 Berkas sumber yang diaudit (clone read-only pada HEAD; SHA-256 dihitung mandiri)

| Berkas (asal) | Commit | SHA-256 | Cara memperoleh / memverifikasi | Kesimpulan | Keterbatasan |
|---|---|---|---|---|---|
| internal/native/netgauge.go (Swarm) | 687eb0c | `1ec44bf3…2904dc` | `git clone` publik; `sha256sum`; baca per baris | Protokol NetGauge; heuristik sesi loss cacat (V16-02) | — |
| internal/native/udploss.go (Swarm) | 687eb0c | `6875a362…ae655` | idem | Emit udp_loss pra-validasi; WriteToUDP diabaikan; anti-spoof per-IP ada | — |
| internal/native/metrics.go (Swarm) | 687eb0c | `a030dc0d…49191` | idem | Event tanpa UUID/port (V16-16) | — |
| internal/native/distributor.go (Swarm) | 687eb0c | `6189343c…d1312` | idem | V8 ingress-relay: splice koneksi; label INTERMEDIATE | — |
| internal/routeplan/routeplan.go (Swarm) | 687eb0c | `83a78ad0…6421` | idem | Lease ed25519; NormalizeWeight max(DL,UL) (V16-13) | — |
| internal/swarm/routeagent.go (Swarm) | 687eb0c | `750f9c14…1cea` | idem | Jalur restart pakai record tak terverifikasi (V16-03); withdraw ditelan (V16-05) | — |
| internal/control/routescheduler.go (Swarm) | 687eb0c | `9485c59e…3d74` | idem | dropRouteLocked dead code (V16-14); rollback parsial (V16-04) | — |
| internal/executor/routelink.go (Swarm) | 687eb0c | `ff0704c4…43b47` | idem | Idempotensi add/del; menolak semua op saat disabled (V16-06) | — |
| cmd/speedtestserver/routeplane.go (Swarm) | 687eb0c | `e067e6b1…2571` | idem | STS_ROUTE_DIRECT (LAB, uid 0); env fail-closed | — |
| cmd/speedtestserver/main.go (Swarm) | 687eb0c | `85f1ef8c…dc8` | idem | OnRevoked→DisableRequest (V16-06); wiring metrics | — |
| internal/swarm/agent.go (Swarm) | 687eb0c | `8ca5c2f3…0c373` | idem | applyDirectiveOp rollback memori tanpa kompensasi kernel (V16-04) | — |
| internal/control/api.go (Swarm) | 687eb0c | `8a4b58ee…a8f41` | idem (targeted) | handleLeave menombolkan revoked; tanpa dropRoute | Bagian file dibaca terarah (bukan utuh) |
| tests/v15/anycast-lab.sh (Swarm) | 687eb0c | `8a47a15f…309b` | idem; baca utuh 950 baris | V16-01/02/10/11/12/19/20 | — |
| tests/v15/fabric-agent.go (Swarm) | 687eb0c | `e9e59e54…5e64` | idem | Emulasi LAB; probe underlay (V16-18) | — |
| .github/workflows/ci.yml (Swarm) | 687eb0c | `3d3c055b…8c88a` | idem | Job v15-lab real-root sudo; artifact terdefinisi | — |
| report/2026-12-12-v15-zero-relay-data-plane.md | 687eb0c | `e495ec26…6e4f` | idem | Klaim §F.4 melebihi bukti (V16-17) | — |
| docs/context/CURRENT_STATE.md | 687eb0c | `7adea3fc…8e68` | idem | Status live fleet; V14 NO-GO NAT | — |
| CONTRACT.md | 687eb0c | `dc1dd31c…0cce` | idem | §0.6 intermediate; §0.7 final (mandat pemilik) | — |
| docs/architecture/distributed-data-plane-research.md | 687eb0c | `275b821e…0a7e` | idem | Matriks kandidat C-1..C-6; V8 bound terukur | — |
| report/REQUIREMENT_TRACEABILITY.md | 687eb0c | `adb35bfb…d21e` | idem (terarah) | Label PASS_LAB/PASS_REAL/INTERMEDIATE | — |
| README.md | 687eb0c | `2e2ab0d2…c2044` | idem (terarah) | Tabel env; §29.2 label | — |
| validation/diversion-lab/reports/NETGAUGE_SESSION_MAP.md (parent) | 05bc776 | `3cc0b181…c983` | idem; baca utuh | Peta 34 koneksi + 3 UDP; UUID tunggal | — |
| validation/diversion-lab/analysis/EVIDENCE_RECONCILIATION.md (parent) | 05bc776 | `0f50eb79…32bc` | idem | Klasifikasi VERIFIED/PREDICTED; koreksi label historis | — |
| validation/diversion-lab/analysis/EXPERIMENT_MATRIX.md (parent) | 05bc776 | `81502f85…527d` | idem | F8a/F8b masih "BLOCKED" — tertinggal vs evidence | — |
| evidence/f8a/analysis.txt + cli.json (parent) | 05bc776 | `5346abf0…93d7` / `c88e1f09…23bf` | dibuka langsung (mandat: data mentah) | PLOSS blind di A, UDP di B → exit 0, `packetLoss=0` (field camelCase ADA) | — |
| evidence/f8b/analysis.txt + cli.json (parent) | 05bc776 | `ecdce5e3…cf56` / `60a94e48…d86f` | dibuka langsung | UDP tanpa RECV → `packetLoss` TIDAK ADA di JSON; complete:false; exit 0 | — |
| hybrid/probe-client/server-list-surabaya.json (parent) | 05bc776 | `0a72f20e…5704` | dibuka langsung | Snapshot 2026-11-24: 66281 & 74964 ada; 75239 tidak | Snapshot satu titik waktu |
| speedtest-cli_official/ookla-speedtest-1.2.0-linux-x86_64.tgz (parent) | 05bc776 | `5690596c…feeb7` | unduh publik; hash | CLI resmi yang dipin LAB (`31f1124c…` untuk binary ekstrak) | — |

### 6.2 Bukti runtime (repository/CI/eksternal)

| Bukti | Asal | Cara memperoleh | Verifikasi | Kesimpulan | Keterbatasan |
|---|---|---|---|---|---|
| HEAD/branch/PR/release/tag Swarm | GitHub (clone + API) | `git ls-remote`, MCP GitHub, REST publik | cross-check 3 sumber cocok | HEAD `687eb0c`; hanya `main`; PR habis; 13 release | — |
| CI runs 48962063005/48961836009/48957178816/48959592014/47855170573 | GitHub Actions API publik | WebFetch `…/actions/runs` | head_sha cocok dengan HEAD | CI hijau tepat pada HEAD baseline | Log run tidak diunduh (cukup untuk kebutuhan audit) |
| Artifact `v15-anycast-lab-evidence` (id 16610978417, 304.496 B) | Actions API publik | WebFetch `…/artifacts` | nama/ukuran/waktu cocok baseline master prompt | Artifact ADA dan belum expired | **Isi tidak diunduh** (perlu auth); verifikasi isi mengandalkan source harness — limitasi terbesar audit ini |
| DNS pasif (9 hostname) | resolver publik | `socket.getaddrinfo` | — | speedtest.lumajangnetworks.my.id → 45.126.249.250 unproxied; controller → 125.164.211.195; kudus → 157.20.207.213 | Resolver sandbox (geolokasi Oregon) |
| Cloudflare DNS records (2 zone) | API CF read-only (disetujui operator) | GET `/zones/{id}/dns_records`; kredensial tidak dicetak | zone meta active | Endpoint resmi DNS-only (proxied=False); VPS-2 placeholder 1.1.1.1 | Query read-only semata; tidak ada mutasi |
| Daftar server Ookla (75239) | API publik + snapshot repo | 2 percobaan varian parameter + WebSearch | API memakai geolokasi IP | **Tidak dapat diverifikasi independen hari ini** dari titik ini; bukti terkuat: repo 2026-12-11/12 (CLI resmi `-s 75239` DNS nyata EXIT=0) | Perlu verifikasi dari jaringan Indonesia oleh operator |

---

## Part 7 — Architecture Decision (Output E: Production Fabric Architecture and Provider Feasibility)

### 7.1 Matriks kandidat (verifikasi ulang terhadap HEAD + riset)

| Kandidat | Jalur DL | Jalur UL | Penilaian relay | Disposisi |
|---|---|---|---|---|
| **A. Anycast VIP + BGP + ECMP per-flow** (§12; C-1) | fabric → worker k (koneksi DL milik k) | worker k → fabric → klien (simetris per-flow) | **Tanpa relay** — fabric hanya routing provider; bukan anggota Swarm | **VIABLE — satu-satunya kelas final**; machinery PASS_LAB; menunggu fabric produksi |
| B. Provider-native anycast / floating VIP (§13) | fabric provider → worker | idem | Tanpa relay jika provider mendistribusikan koneksi per-flow ke worker akhir (bukti jalur paket wajib) | VIABLE dengan dukungan provider — dikendalikan surface kontrol yang sama |
| C. Provider L4 + DSR (§14) | langsung dari real server | melalui director (asimetri klasik) | UL transit director — melanggar tujuan full-duplex | HANYA INTERMEDIATE (ditolak sebagai final) |
| D. LVS/IPVS/DR/TUN/eBPF di anggota (§15–16) | steering ke worker | steering melalui anggota | Anggota yang men-steer paket anggota lain = relay level kernel ("relay di level kernel tetap relay") | **TEKNIS INVALID sebagai final** |
| E. IPv6 anycast (§17) | sama dengan A (v6) | idem | sama dengan A | Varian transport A; kebijakan dual-stack dicatat untuk pilot |
| F. NAT/overlay via VPS anggota (§18) | terowongan via anggota | idem | endpoint tunnel membawa payload anggota lain = relay | **TEKNIS INVALID sebagai final** |
| G. Native multi-server Ookla (§19) | butuh ubah klien / sesi ganda | — | dilarang (klien dimodifikasi/sesi ganda) | DITOLAK (daftar tolak §20) |

Daftar tolak (§20) tetap berlaku: DNS round-robin, multi-A, redirect, segala proxy, payload Cloudflare, hub gateway — semuanya sudah didisposisi di riset V9 dan tidak ada yang dihidupkan kembali pada HEAD (diverifikasi: `distribution.go:88` menolak konfigurasi relay pada mode final).

### 7.2 Masalah identitas resmi (hal yang tidak boleh diabaikan)

VIP bersama TIDAK BISA berupa `45.126.249.250` (IP milik provider VPS-1 saat ini) — prefix itu tidak dapat diumumkan dari VPS-0/VPS-2 tanpa kepemilikan. Konsekuensinya salah satu dari:

1. **Prefix milik sendiri (BYOIP)**: sewa/miliki blok IP publik (mulai /24 untuk announcements global; /24–/32 tergantung kebijakan upstream), ASN (atau gunakan ASN provider), lalu umumkan /32 VIP dari semua worker melalui sesi BGP. Endpoint resmi Ookla (hostname terdaftar server 75239) harus menunjuk ke VIP baru (perubahan A-record DNS + kemungkinan review registrasi hosting Ookla — V15 report §I.2 sudah menandai ini sebagai keputusan operator). Identitas F-Node tetap: server ID 75239 tetap terdaftar, host-nya berpindah ke VIP anycast.
2. **Provider-native anycast/L4 VIP**: bila provider menawarkan VIP bersama lintas PoP dengan hashing per-flow — verifikasi jalur paketnya (harus per-flow ke worker, bukan ke satu anggota lalu di-relay).

Tanpa salah satu dari dua ini, target akhir **terbukti mustahil pada fleet sekarang** (V14 Test D: kedua provider NAT-fronted — tanpa routed prefix, tanpa BGP, tanpa L2, tanpa DSR).

### 7.3 Opsi provider yang terdokumentasi resmi (untuk paket keputusan operator)

| Opsi | Bukti resmi | Catatan |
|---|---|---|
| **VPS BGP + BYOIP lintas lokasi** | Vultr: panduan BGP resmi `docs.vultr.com/configuring-bgp-on-vultr`; anycast multi-lokasi `docs.vultr.com/support/products/network/bgp/can-i-implement-anycast-with-vultr`; komunitas BGP `vultr.com/docs/as20473-bgp-customer-guide` | "bring your own IP space and use it across any of our locations" — kandidat paling langsung untuk kelas A |
| BYOIP managed | NetActuate: `netactuate.com/docs/guides/byoip` | "configure BGP sessions on your VMs"; cocok bila ingin prefix dikelola pihak lain |
| Panduan komunitas anycast | RIPE Labs: `labs.ripe.net/author/samir_jafferali/build-your-own-anycast-network-in-nine-steps` | Pola VPS multi-provider + BIRD/FRR — model integrasi yang tepat untuk `STS_ROUTE_ANNOUNCER` produksi (driver FRR/BIRD per worker, di-otorisasi lease terverifikasi) |
| Anycast terkelola edge | Gcore docs `docs.gcore.com` (jaringan anycast PoP) | Menanggung prefix/anycast di sisi mereka — perlu diverifikasi hashing per-flow sampai worker akhir (bukan satu origin) |

Semua angka biaya/ketersediaan/SYARAT (ukuran prefix minimum, kebijakan uRPF, dukungan ECMP berbobot, kestabilan rehash) wajib diverifikasi ulang terhadap dokumen provider pada saat eskalasi — dokumen di atas adalah bukti dukungan kelas layanan, bukan penawaran final. **Rekomendasi arsitektur: tetap kelas A (BGP + ECMP per-flow + lease-authorized announce), jalur integrasi = driver FRR/BIRD per worker yang hanya mengumumkan VIP selama lease terverifikasi valid — surface kontrol yang ada hari ini (`routeplan`/`routeagent`) sudah cukup untuk mengendarainya; tidak perlu komponen baru lainnya.** Tidak ada alasan meredesain: kontrol-plane V15 memang dibangun untuk kelas ini; yang belum ada hanyalah sisi fabric.

## Part 8 — Main Objective Gap Analysis

| Requirement (master prompt §14) | Current Implementation | Evidence | Gap | Status |
|---|---|---|---|---|
| A. VPS-1 tetap server resmi Ookla; klien memilih resmi; ID 75239 terverifikasi; klien tak dimodifikasi; identitas tak disamarkan | Live fleet `v1.5.0-beta.1`; endpoint unproxied 45.126.249.250:8080; CLI resmi sha256-terpin | CURRENT_STATE.md:25,47; DNS+CF read-only 2026-12-13; f8a/f8b + e-k cli.json (klien resmi) | Verifikasi independen posisi daftar server hari ini tak dimungkinkan dari titik audit (API Ookla geo-IP); anomali snapshot Surabaya (75239 tak muncul) | **PASS** (dengan catatan verifikasi berkala oleh operator) |
| B. Satu sesi: ≥2 worker DL; ≥2 worker UL; teridentifikasi; ≥3 worker diukur; satu proses CLI | LAB CI v15-lab: D1 EXIT=0; node DL 44,7 GB vs klien 44,5 GB (100,5%); UL 100,1% | CI 48962063005 (§F.4 laporan V15); anycast-lab.sh | Rute sesi D1 diprogram manual (V16-10); ambang kontribusi >1 MB longgar (V16-19); tanpa kuantifikasi share; bukti hanya di LAB | **PASS_LAB** (dikoreksi dulu sebelum dikutip) |
| C. Direct payload serving: tanpa relay antar-worker; tanpa forwarding terpusat; bukti packet-level | Bound NIC per worker di LAB | anycast-lab.sh:748-769 | Bound 2× share + 10 MB + 75% total; RX/TX digabung; tanpa packet capture; east-west vs client-facing tak dipisah | **PASS_LAB LEMAH** — bukti harus diperketat sebelum pilot |
| D. Session coherence: TCP teratribusi; UDP teratribusi; identitas sesi konsisten; loss channel valid; hasil klien benar; tanpa kolisi | Event dl_done/ul_done per node (agregat); udp_loss per node | netgauge.go/metrics.go; CI artifact | Tanpa UUID/port (V16-16); heuristik latest-by-IP (V16-02); asersi loss vakum (V16-01); kolisi sesi tak diuji | **PARTIAL / NOT PROVEN** |
| E. Dynamic distribution: worker otomatis gabung; controller tak wajib aktif; worker gagal ditarik; pulih kembali; tanpa stale route; established connection terukur; single-path fallback | S1/C1/F1/RB PASS_LAB di CI | anycast-lab.sh §C1/F1/RB; §F.4 | Sweeper expiry fabric absen + probe underlay (V16-07/18); established-flow mid-session NOT_RUN (V16-11) | **PASS_LAB (machinery)**; established flow **NOT_RUN** |
| F. Production feasibility: fabric nyata; provider mendukung; return path; lifecycle aman; no-relay terbukti; deployment/rollback operasional | Emulasi LAB saja; provider live NAT-fronted (V14 Test D) | routeplane.go:19-22; CURRENT_STATE.md:26 | Fabric produksi nihil (V16-08/09); lifecycle defect P0 (V16-03..06); rollback fabric belum terdefinisi | **BLOCKED** |

---

## Part 9 — Recommended Next Execution

Urutan ini dirancang agar proyek **secepat mungkin memasuki fase production beta** tanpa melanggar satu pun acceptance gate — kecepatan datang dari tidak mengulang bukti yang cacat dan tidak menumpuk pekerjaan yang bergantung pada keputusan yang belum diambil.

### 1. P0 corrections (1–2 sesi implementasi; tidak menunggu keputusan provider)

a. **Harness bukti** (tests/v15 + v15-lab):
   - baca `packetLoss` (top-level); angka hilang/session-incomplete = FAIL/UNKNOWN — hapus cabang vakum (V16-01);
   - L1 memverifikasi PLOSS↔UDP se-worker dengan atribusi UUID; uji dua klien se-IP (V16-02);
   - no-transit: bound ≈ share + margin kecil, RX/TX dipisah, tambahkan packet capture (tcpdump) atau bukti setara, pisahkan payload-client vs east-west (V16-12);
   - D1 di atas rute otomatis fabric (larang `ip route` manual di jalur acceptance) + kuantifikasi share per worker (V16-10/19);
   - tambahkan uji mid-session (kill controller/worker DI TENGAH sesi; route rehash) dan verifikasi established flow tetap hidup (V16-11);
   - ganti alias server LAB dari 66281 (pihak ketiga) ke 75239 dengan hosts-override non-publishing (V16-20).

b. **Lifecycle route** (internal/): objek VerifyLease sebagai sumber tunggal di restart (V16-03); kompensasi kernel saat persist gagal + sweep startup VIP-yatim (V16-04); retry terbatas & ack gagal-sampai-bersih untuk withdraw (V16-05); `del` diizinkan saat executor disabled (V16-06); hubungkan dropRouteLocked ke leave/revokasi (V16-14); re-announce setelah reapply sukses (V16-15).

c. **Atribusi**: UUID sesi + port sumber pada semua event ukur; agregasi read-only di controller (V16-16).

### 2. P1 (menyusul, 1 sesi)

Bobot per-arah yang sederhana (mulai dari min-berbobot arah — jangan bangun scheduler kompleks sebelum terbukti perlu) (V16-13); sweeper expiry fabric + probe ke layanan VIP (V16-07/18); penyatuan tabel idempotensi (V16-24); pembersihan V16-22/23.

### 3. Provider/fabric work (keputusan operator — **jalur kritis menuju beta**)

Paket keputusan berdasarkan Part 7: pilih (i) BYOIP + BGP lintas lokasi (Vultr/NetActuate — sumber resmi tercantum) atau (ii) anycast terkelola — verifikasi ulang harga/kebijakan saat eskalasi. Implementasi: driver FRR/BIRD per worker yang mengumumkan VIP hanya selama lease terverifikasi (surface kontrol yang ada sudah cukup; tanpa komponen baru). Uji produksi fabric: withdrawal, rehash, expiry sweeper, return path, uRPF.

### 4. LAB validation ulang

Jalankan ulang v15-lab penuh dengan asersi terkoreksi + uji G (mid-session) + ≥3 worker terukur; setiap run dicatat; PASS_LAB hanya bila semua asersi baru lulus.

### 5. Physical pilot VPS-0/VPS-1 (operator-gated)

Pilot di atas fabric produksi dengan identitas resmi: hostname server 75239 menunjuk VIP anycast (review registrasi hosting Ookla bila diperlukan); prosedur non-publishing; kriteria PASS_REAL sesuai CONTRACT §0.7; rollback = kembali ke mode intermediate V8 (rollback baseline tetap dipertahankan sampai PASS_REAL).

### 6. VPS-2/VPSxxx deployment (production beta)

Baru setelah PASS_REAL: deploy VPS-2/VPSxxx sebagai beta tester sesuai arah operator — kontrak §0.4 tetap berlaku (beta dimulai saat deployment terverifikasi, bukan sebelumnya). Selama fabric belum ada, `STS_ROUTE_ENABLED` tetap OFF di produksi (fail-closed sudah menjaga ini).

**Jangan dicampur:** pekerjaan 1–2 boleh berjalan paralel dengan 3 (paket keputusan), tetapi 5 tidak boleh dimulai sebelum 3 selesai dan 4 lulus; 6 tidak boleh dimulai sebelum 5 PASS_REAL.

---

## Part 10 — Final Gate Decision

# BLOCKED — PROVIDER/FABRIC FEASIBILITY REQUIRED

**Alasan dan bukti:**

1. **Fabric produksi adalah penghalang menentukan yang terbukti.** Pada HEAD `687eb0c` tidak ada satu baris pun integrasi fabric produksi — hanya emulasi LAB (`tests/v15/fabric-agent.go`, netns). V14 membuktikan dengan bukti live (Test D) bahwa kedua provider fleet saat ini NAT-fronted: tanpa routed prefix, tanpa BGP, tanpa L2, tanpa DSR — sehingga pada infrastruktur sekarang target akhir **NO-GO terbukti** (CURRENT_STATE.md:26). Tanpa keputusan fabric (Part 7.3), tidak ada pekerjaan implementasi apa pun yang dapat mengubah status ini; sebaliknya arsitektur TIDAK perlu redesain — kelas A (anycast/ECMP per-flow) tetap satu-satunya kelas final yang valid dan kontrol-panenya sudah siap mengendarainya.
2. **Koreksi P0 integritas bukti wajib berjalan paralel dan tuntas sebelum pilot fisik.** V16-01/02 (loss), V16-10 (ECMP manual), V16-12 (no-transit longgar) membuat klaim LAB V15 belum dapat dipakai sebagai dasar keputusan; V16-03..06 membuat lifecycle route belum aman untuk dioperasikan. Semua dapat diselesaikan tanpa menunggu keputusan provider (Part 9.1) — dan tanpa itu, pilot fisik tidak boleh diterima sebagai PASS_REAL.
3. **Yang TIDAK menjadi alasan blocking:** CI hijau, PR merged, node enrolled, lease bertanda tangan, ECMP muncul di LAB, CLI EXIT=0, throughput tinggi, beberapa node menghasilkan metrics — semuanya hanya bukti parsial (master prompt §18); tidak satu pun menggantikan satu sesi resmi yang benar-benar dilayani beberapa node secara langsung tanpa relay di atas fabric produksi.

**Kondisi pembuka gate berikutnya:** (a) keputusan fabric operator + implementasi integrasi teruji; (b) seluruh koreksi P0 tuntas dengan regression test; (c) LAB ulang lulus dengan asersi terkoreksi; (d) pilot fisik VPS-0/VPS-1 memenuhi CONTRACT §0.7 dengan bukti packet-level. Setelah itu status dapat naik ke READY FOR V16 IMPLEMENTATION (implementasi produksi penuh) dan jalan menuju production beta terbuka sesuai urutan Part 9.

Menunggu persetujuan operator sebelum mandat implementasi berikutnya. Tidak ada source code, deployment, atau perubahan live system yang dilakukan pada audit ini.
