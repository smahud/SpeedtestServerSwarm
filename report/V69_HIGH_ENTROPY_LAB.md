# V69 HIGH ENTROPY LAB — Workstream D: implementasi, eksekusi, coverage

Deliverable wajib Part 9 — **bukan rekomendasi**: laboratorium
benar-benar dibangun dan dijalankan sesi ini.
Implementasi: `tests/entropy-lab/` (profiles.py, lab.py, listener.py,
probe.py, run-scales.sh, README.md). Evidence: `report/evidence/v69/entropy-lab/`.

## 1. Desain

- **Isolasi**: seluruh lab di dalam satu `unshare -rmn` (user+mount+net);
  orchestrator = backbone "internet publik" (bridge L2 `br0`); setiap
  node = netns tersendiri via veth; teardown selalu; nol jejak di host.
- **100 profil unik seeded** (`--seed 20270101`, deterministik): attach
  direct/ISP-group (5 grup shared-uplink), MTU {1280..9000}, IPv6 ~30%,
  DL/UL asimetris dari bucket 10 Mbps–10 Gbps, RTT 1–200 ms, jitter
  0–10 ms, loss 0–2%, reorder ~10%, + 20 profil fault (6 jenis).
- **WAN emulation**: `tc netem` per arah pada kedua ujung veth (delay
  rtt/2, jitter, loss, rate per-arah → asimetri DL/UL nyata).
- **Shared bottleneck (Part 9.5)**: grup ISP = bridge dalam netns ISP +
  satu uplink veth yang di-shape agregatnya (kapasitas shared 250–1000
  Mbps per grup) — dilalui seluruh traffic anggota grup.
- **Layer separation (Part 9.9)**: infra (listener banner/echo) ·
  control-plane (daemon + controller nyata) · synthetic (HTTP daemon)
  — masing-masing dilabel eksplisit; synthetic ≠ bukti official-client.

## 2. Hasil eksekusi (2027-01-01, sandbox; evidence terkomit)

| Uji | Hasil |
|---|---|
| Skala infra 1,2,3,5,10,20,50,100 | **1/1 … 100/100 TCP+UDP OK dari client ns eksternal** (100 node = 16,5 s) |
| 6 fault types @skala 5 | target mati dengan signature benar (link_down/oneway_drop = timeout; daemon_kill = refused; udp_silent = TCP ok UDP dead; rate_collapse/loss_burst = tetap hidup, throughput terdampak) · lainnya **4/4 OK** · recovery kembali PASS |
| Daemon-mode verify | 3/3, 5/5, 6/6 OK (HTTP lane + UDP-bound check) |
| **Control-plane join nyata** | consent installer → challenge → enroll: **6/6 member** (5 node `state=enrolled` + controller); endpoint policy private-range jujur ditangani via posture lab `STS_ALLOW_PRIVATE_ENDPOINTS=1`; trust anchor = `STS_TRUST_PUB` (publik signer controller) — node memverifikasi setiap envelope controller |
| Bench dua arah (UUID guid) | DL+UL per node dengan fisika profil: node loss 1–2% runtuh ke ~2 Mbps (bound Mathis 1,22·MSS/(RTT·√p) ✓), node 250 Mbps/rendah-loss mendekati cap |
| Concurrent C=5 (shared-ISP) | **agregat 112,33 Mbps**; spread per-klien 1,6–65,8 Mbps sesuai fisika masing-masing node — bottleneck yang diamati = per-node entropy, bukan cap uplink 500 Mbps |

## 3. Coverage matrix (ringkas; lengkap di evidence/coverage.json)

- 18 run · **240 node ter-provision** · baseline **240/240** · fault 6/6
  benar · bench 3 run (2 daemon-per-node + 1 concurrent) · 1 control-plane.
- Sumbu tercakup (dari 100 profil): attach 2 kelas · MTU 4 nilai ·
  DL 9 bucket · UL 10 bucket · RTT 10 bucket · loss 5 nilai · IPv6 2.
- Pairwise/worst-case: shared-ISP run (semua anggota satu grup) =
  worst-case shared-uplink; loss_burst + rate_collapse = worst-case path.

## 4. Blocked emulation (jujur; lihat juga README lab)

1. **NAT/CGNAT**: tidak ada binary nftables/iptables di sandbox → semua
   baseline = kelas "publik langsung di interface". Profil NAT tercatat
   di profiles.json, provisioning-nya butuh vantage dengan nft.
2. **Routing L3 kernel** (ip_forward sysctl tidak writable di userns
   sandbox ini): backbone = bridge L2; kegagalan satu-arah dimodelkan
   oneway_drop per-port. BGP/anycast terlarang Part 2.4.
3. **cgroup** (CPU/mem limit) tidak tersedia di userns ini → sumbu
   resource tidak teremulasi.
4. **rate ≥ 5 Gbps** = efektif tak dibatasi (pacer netem akan jadi
   bottleneck artifak; dicatat, tidak disembunyikan).

## 5. WireGuard / control-plane dalam entropy (Workstream G awal)

Semua node daemon menjalankan overlay (log `wg_started` + `overlay
started` per node); enrollment + heartbeat + membership bekerja di atas
path yang di-shape (RTT/loss beragam). Pengujian entropy WG penuh
(roaming endpoint, mixed-version, controller outage, relay selection)
= antrean Workstream G lanjutan — infrastruktur untuk itu kini ada.

## 6. Konsekuensi untuk produk

- Kontrak Part 3 dapat **divalidasi otomatis dari client ns eksternal**
  pada 100 node heterogen dalam ~17 detik — calon dasar qualification
  mandiri worker.
- Fisika loss/RTT heterogen terbukti mendominasi throughput per-klien
  (bukan hanya agregat) — tepat motivasi Part 10: distribusi harus
  mengurangi bottleneck penyedia, bukan memindahkannya.
- Control-plane nyata (consent→enroll→heartbeat) terbukti jalan di atas
  entropy path — fondasi scheduler Part 12.
