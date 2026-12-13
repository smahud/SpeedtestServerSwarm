# LAPORAN FABRIC PRODUKSI V18 — SpeedtestServerSwarm

**Production Beta Closure | Phase B: Resolusi Fabric Data-Plane Produksi (Zero-Relay Same-Session)**

| Item | Nilai |
|---|---|
| Tanggal | 2026-12-13 (Asia/Jakarta) |
| Mandat | V18 Part 5 (bloker produksi), Part 5.2–5.4, Part 17 |
| Basis bukti | Audit live Phase A ([2026-12-13-v18-initial-audit.md](2026-12-13-v18-initial-audit.md)) + riset V9/V16 ([distributed-data-plane-research.md](../docs/architecture/distributed-data-plane-research.md), V16 Part 7) + verifikasi vendor daring 2026-12-13 |
| Label kejujuran | BLOCKED pada infrastruktur sekarang — **terbukti live**, bukan asumsi |

---

## 1. Persyaratan teknis eksak (tidak bisa dinegosiasikan)

Satu sesi CLI resmi (1.2.0.84, tanpa modifikasi) mem-pin SATU endpoint host:port dan membuka **34 koneksi TCP + 3 flow UDP independen** yang mengumumkan satu UUID sesi; tidak ada state lintas-koneksi wajib di server selain UUID, kecuali koherensi kanal loss (PLOSS↔UDP satu worker — kelas F8a/F8b; V17 menutupnya dengan korelasi UUID per-koneksi + metadata loss lintas-worker ter-tanda tangan). Maka satu-satunya kelas topologi final yang memenuhi target zero-relay same-session adalah:

**Kelas A — VIP bersama + BGP anycast + ECMP per-flow**: setiap worker memegang VIP (/32) sebagai alamat serving langsung; fabric router meng-hash 5-tuple setiap koneksi ke tepat satu worker; worker mem-terminasi koneksinya sendiri di kedua arah (DL dan UL). Tidak ada transit node. (Kandidat C-2 provider-native per-flow VIP identik secara semantik bila jalur paketnya terbukti per-flow sampai worker akhir.)

Ditolak sebagai final (V16 Part 7, tetap berlaku): DNS round-robin (client mem-pin satu endpoint, resolve sekali), LVS/DR (UL transit director), overlay/tunnel via anggota (relay), Cloudflare proxy (relay + manipulasi RTT), provider anycast yang hanya failover-ke-satu-node, modifikasi klien.

## 2. Kapabilitas jaringan aktual ketiga host (bukti live Phase A)

| Host | Jaringan aktual (live) | Prefix ter-route? | Sesi BGP? | Anycast VIP? |
|---|---|---|---|---|
| VPS-0 | NAT broadband Telkom (AS7713, 172.16.103.103/23 → 125.164.211.195, Ponorogo) | **Tidak** (RFC1918 di host, DHCP) | **Tidak ada produk BGP** | **Mustahil** |
| VPS-1 | IP publik langsung /29 **milik provider** (AS154197 PT Reload Media Telematika, Jakarta; egress SNAT 45.126.249.131) | Tidak (prefix provider: 2 prefix, 768 alamat per bgp.tools) | **Tidak ada produk BGP-for-VPS** (AS kecil; hanya jalur komunikasi NOC — tanpa jaminan) | **Mustahil tanpa persetujuan khusus provider** |
| VPS-2 | Kontainer LXC di belakang NAT (AS152436 PT Erajaya Telco Indonesia, Kudus; 192.168.50.253 → 157.20.207.213; 8080 diforward) | **Tidak** | **Tidak ada** | **Mustahil** |

**Verdict fabric: BLOCKED — terbukti live pada infrastruktur sekarang.** Tidak ada ASN milik operator, tidak ada prefix milik operator, 2 dari 3 host di belakang NAT, host ketiga memegang prefix milik provider. Tidak ada mekanisme pada ketiga host ini yang dapat mendistribusikan flow satu sesi CLI resmi ke beberapa node tanpa relay. (Konfirmasi live atas NO-GO V14 Test D dan V16 Part 7 — bukan asumsi.)

## 3. Paket keputusan operator (Part 17: tanpa pembelian tanpa otorisasi)

### Opsi A — BYOIP /24 + BGP multi-provider (jalan menuju target PENUH)

| Komponen | Kebutuhan | Biaya terverifikasi (daring, 2026-12-13) |
|---|---|---|
| Prefix IPv4 sendiri | /24 globally-announcable (sewa broker/LIR — mis. larus.net, IPXO dlsb.) | ~US$100–250/bulan (bervariasi; verifikasi saat eskalasi) |
| ASN publik | Untuk anycast lintas provider | ~US$10–100/tahun via sponsorship LIR (RIPE/ARIN) |
| VPS dengan sesi BGP | ≥2 provider, ≥2 lokasi | **Vultr: BGP gratis** (form + tiket; tetangga 169.254.169.254 AS64515, contoh BIRD resmi — docs.vultr.com/configuring-bgp-on-vultr); alternatif: NetActuate Basic BGP gratis dengan produk; OVH Labs BGP Service (≤4 host); pufferfish/virtua.cloud dlsb. |
| Instance | 2–3 worker | ~US$6/instance/bulan (Vultr 1 GB) — ~US$18/bulan untuk 3 |
| DNS | A-record hostname resmi 75239 → VIP baru | gratis (Cloudflare sudah terverifikasi valid read-only) |
| **Total kasar** | | **~US$130–300/bulan berjalan + set-up** |

Catatan penting (dari dokumen resmi Vultr): distribusi anycast **antar-lokasi tidak dijamin merata** (carrier mix berbeda per lokasi). Formasi teraman yang menjamin distribusi per-flow: worker-worker **di lokasi yang sama** dengan ECMP per-flow antar instance (pola Reserved IP + BGP, docs resmi "High Availability on Vultr with Floating IP and BGP"), plus 1 worker di lokasi/provider kedua untuk redundansi AS-level. Sesi BGP tidak aktif pada instance lama sampai reboot via panel (dokumen resmi).

### Opsi B — NetActuate Shared Anycast IP (tanpa ASN/IP sendiri)

US$100/bulan per IP + compute (netactuate.com/shared-anycast-ip). **Perlu verifikasi langsung sebelum dipakai**: apakah VIP mendistribusikan **per-flow ke ≥2 VM kita** (bukan failover satu-origin); bila hanya one-origin aktif → tidak memenuhi target same-session. Platform BGP penuh NetActuate (US$2.500/bulan) berlebihan untuk kebutuhan ini.

### Opsi C — Provider saat ini (Reload AS154197) dihubungi langsung

Tidak ada produk BGP-for-VPS terdokumentasi; AS kecil (2 prefix, 18 peer, 3–4 upstream, PeeringDB ada). Kemungkinan persetujuan khusus untuk sesi BGP + pengumuman /24 sewaan dari host VPS-1 **tidak dapat diasumsikan** — hanya lewat komunikasi NOC (cs@rmt-lumajangnetwork.net per PeeringDB). Dicatat sebagai kemungkinan, bukan rencana.

### Opsi D — Tetap pada infrastruktur sekarang

Same-session multi-node tetap berjalan pada mode **INTERMEDIATE V8 (ingress-relay)** yang live hari ini di VPS-1 (backend VPS-0) — jujur dilabel INTERMEDIATE, TIDAK memenuhi gerbang final zero-relay (CONTRACT §0.7). Semua gerbang lain tetap dikerjakan tanpa fabric.

### Rekomendasi (untuk keputusan operator)

**Opsi A dengan formasi minimum**: 1 prefix /24 sewaan + ASN publik + **2–3 worker Vultr di SATU lokasi (ECMP per-flow antar instance fisik — distribusi per-flow terjamin)** + 1 worker di lokasi/provider kedua (redundansi multi-provider). Setelah worker fabric siap: A-record `speedtest.lumajangnetworks.my.id` → VIP; review registrasi hosting Ookla 75239 (host berpindah IP — operator/portal Ookla). Estimasi ~US$150–300/bulan. **Menunggu otorisasi operator; tidak ada pembelian yang dilakukan.**

## 4. Integrasi Swarm ↔ fabric (apa yang sudah ada; apa yang menempel saat fabric tersedia)

Tidak ada komponen baru yang diperlukan (rekomen­dasi V16; mandat "no over-engineering"):

1. **Kontrol (ada, PASS_LAB)**: kontroler menerbitkan lease route ed25519 (NetworkID+NodeID+TTL+nonce+bobot per-arah min(DL,UL) + clamp anti-monopoli 4:1); worker memasang VIP /32 di `lo` **hanya selama lease terverifikasi** (fail-closed expiry/corruption; restart re-verify/re-apply/re-announce; V17 menutup transaksionalitas V16-03..07). `STS_ROUTE_ENABLED` default OFF di produksi (fail-closed) — tetap demikian sampai fabric nyata ada.
2. **Pengumuman fabric (menempel saat aset ada)**: worker dengan sesi BGP menjalankan BIRD/FRR; pola siap pakai (reference; divalidasi penuh saat fabric ada):

```bird
# /etc/bird/bird.conf (worker fabric; Vultr VPS: neighbor 169.254.169.254 as 64515)
router id <IP-PUBLIK-WORKER>;
protocol bgp vultr {
  local as <ASN-OPERATOR>;
  source address <IP-PUBLIK-WORKER>;
  multihop 2;
  neighbor 169.254.169.254 as 64515;
  password "<BGP-PASSWORD>";
  ipv4 { import none; export where net = <VIP>/32; };
}
protocol static vip {
  ipv4;
  route <VIP>/32 blackhole;   # routeagent memasang/melepas VIP /32 di lo;
}                              # ekspor hanya selama VIP menempel (lease valid)
```

   Pola: `routeagent` memasang/melepas VIP /32 di `lo`; filter ekspor hanya mengumumkan /32 selama VIP menempel — withdraw otomatis saat lease kedaluwarsa/dicabut (fail-closed by construction). Health-probe + sweep expiry sudah berjalan di fabric-agent LAB; pada fabric nyata, BGP withdraw alami saat host mati menutup kelas blackhole yang sama. Return path worker (balasan dari NIC sendiri bersumber VIP, asimetris) memerlukan `rp_filter=0` di worker fabric (sudah bagian dari applier LAB; didokumentasikan ulang di runbook deployment fabric).
3. **Koherensi loss-channel**: per-flow ECMP dapat mendaratkan TCP PLOSS dan UDP LOSS di worker berbeda — kelas F8a/F8b. Implementasi V17 (korelasi UUID per-koneksi + metadata loss lintas-worker via heartbeat bertanda tangan `/swarm/v1/loss`) menutupnya di sisi Swarm; harness L1 (per-flow affinity + koherensi loss) tetap gerbang di setiap acceptance.
4. **Defect serving-eligibility V18-F01 sudah diperbaiki di `main`** (probe guard epoch → guard endpoint; regression test) — tanpa ini, worker sehat dikecualikan dari lease oleh churn re-enroll. Self-member VPS-0 kini juga diprobe (V18-F02).

## 5. Pernyataan jujur penutup Phase B

- **Fabric produksi pada infrastruktur VPS-0/VPS-1/VPS-2 saat ini: BLOCKED — NO-GO terbukti live.** Tidak ada implementasi kode pada sisi proyek yang dapat mengubah status ini (kebutuhannya aset jaringan: prefix, ASN, sesi BGP — bukan perangkat lunak).
- Machinery kontrol Swarm (lease bertanda tangan, scheduler kapasitas per-arah dengan clamp, fail-closed, koherensi loss, transaksionalitas V17) **siap mengemudikan** fabric Kelas A begitu aset tersedia; pola integrasi BIRD di atas menempel tanpa komponen baru.
- Sampai operator memilih Opsi A/B (dan mengotorisasi biaya), jalur yang TIDAK diblokir dan tetap dieksekusi V18: perbaikan defect serving-eligibility (selesai), migrasi OoklaServer (diimplementasikan), rekonsiliasi deployment P0 tiga node, acceptance resmi pada mode yang tersedia (node sehat + ingress INTERMEDIATE yang live), rilis bertanda tangan v1.6.0-beta.1, dan runbook VPSxxx.
- Label gerbang final (tabel gerbang mandat: Gate B "Production routing fabric implemented") tetap **BLOCKED** — tidak diklaim sebagian. Status ini diharmoniskan di laporan verdict akhir.
