# OPERATOR DECISION ADDENDUM — V63 DL REFERENCE LOCK (2026-12-31)

**Status: LOCKED (keputusan arsitektur V63, dicatat oleh agent sesi V63 sesuai
mandat Master Prompt V63 Part 4.4).** Dokumen ini IMMUTABLE setelah ratifikasi.
Tidak ada dokumen LOCKED sebelumnya yang diubah oleh penambahan ini.

## 1. Keputusan

```text
DL_REFERENCE_ARCHITECTURE = C3_PRIME_NODE_CONTROLLED_DSR
DL_MECHANISM_BASELINE     = ACCEPTED
DL_PASS_LAB               = PASS (CI v53-dsr-lab hijau pada HEAD 944d3a2,
                            run 52887321500, 2026-12-31; reproduce same-day)
DL_PASS_REAL              = BLOCKED_EXTERNAL (matriks pembatas edge fleet
                            V62-s2 berlaku penuh; belum ada pasangan
                            target/worker viable pada fleet 3-node)
```

## 2. Dua mekanisme DL yang dibuktikan — status pembuktian masing-masing

### 2.1 Reference A — Web Native Round-Robin (native platform)

- **Terbukti real** (V53 E-D: 93 koneksi, 4 endpoint, ~1,95 GB, satu GUID,
  hasil dipublikasikan; **direproduksi same-day V63**: sesi auto 2026-12-31
  result 20084909854 — 103 GET `/download` ke 4 endpoint HK, 3,41 GB,
  UL 78/78 POST ke satu host).
- **Batasan (fakta terkunci, tidak boleh diubah):**
  1. Pool 100% ditentukan platform (config-sdk → PONG top-4,
     `download.connectionStrategies={default:{type:"round-robin",numServers:4}}`
     hardcoded dalam bundle). Server pengukuran tidak dapat menambah/mengurang
     peserta.
  2. Setiap endpoint MEMILIKI identitas servernya sendiri — ini multi-identitas,
     BUKAN delegasi identitas tunggal (klien melihat beberapa server ID).
  3. Ko-okurensi ≥2 node operator dalam satu pool web **NOT_RECORDED** —
     menuntut ≥2 node operator masuk top-4 kandidat dari vantage klien
     (prasyarat R1: registrasi same-metro relatif vantage sasaran).
  4. Pin manual (Change Server) memaksa **single-server untuk seluruh stage**
     (konfirmasi runtime V63 sesi pinned result 20084867851: 60/60 request ke
     node pinned; konsisten analisis kode V52).
  5. Upload selalu single-server pada sesi yang sama.
- **Peran arsitektur:** mekanisme native DL Web yang real, tetapi BUKAN
  jalur ke identitas-tunggal §1.1 dan tidak dapat dikendalikan operator.

### 2.2 Reference B — C-3' Node-Controlled DSR (arsitektur rujukan UTAMA)

- **Kanonis:** [c3-prime-node-controlled-steering.md](../architecture/c3-prime-node-controlled-steering.md)
  (tidak diubah sesi ini); lab [tests/v53/dsr-lab.sh](../../tests/v53/dsr-lab.sh);
  laporan [2026-12-28-v53-delegated-distribution-executed.md](../../report/2026-12-28-v53-delegated-distribution-executed.md).
- **Kontrak arsitektur (wajib dipertahankan):** client official terhubung ke
  endpoint F-Node target; identitas layanan tetap milik F-Node; keputusan
  steering di kernel node ingress per-connection; worker menjadi endpoint
  nyata yang melayani; **payload DL keluar dari NIC worker langsung ke client
  (Direct Server Return)**; ingress TIDAK meneruskan payload DL worker; tanpa
  user-space relay; controller hanya mengoordinasikan membership, kapasitas,
  eligibility, dan signed steering schedule.
- **Asimetri half-duplex yang terdokumentasi:** UL client→VIP transit inbound
  ingress (C-3' §2) — dilaporkan jujur, bukan arsitektur final UL.
- **Yang sudah dibuktikan (lab + pilot):** kombinasi 01/12/02/012 dengan floor
  evaluator; koordinator payload-free (02); DL zero-transit; loss coherence;
  rollback; PASS_INFRA steering fou-IPIP (VPS-0) + vxlan-DR (VPS-2) pada pilot
  V61 (resep rollback-verified).
- **Yang BELUM (bloker eksternal, jujur):** pasangan target/worker viable pada
  fleet saat ini TIDAK ADA — matriks edge lengkap V62-s2: edge VPS-1
  RST-kill inbound (Q-V61-1) + uRPF egress; router home VPS-0 conntrack
  rewrite; hanya Proxmox VPS-2 yang egress-kuat. **Prasyarat: satu host kelas
  egress-permisif (kelas VPSxxx)** — spesifikasi Q-V54-2.

## 3. Status yang TIDAK berubah

- `DL_PASS_REAL` tidak boleh diubah sebelum bukti real baru memenuhi SELURUH
  acceptance criteria V63 Part 4.7 (12 butir) pada official client.
- Threshold/floor evaluator (1 MB per role per arah, min 2 host fisik per
  arah; baris 01/12/02/012 semantic V37) tetap dibekukan.
- Reference A tidak dapat diklaim sebagai bukti keberhasilan Reference B,
  dan sebaliknya.
- WireGuard tetap jalur koordinasi; measurement payload tetap dilarang
  transit WireGuard (Part 3.4).

## 4. Pekerjaan turunan (urutan DL-01…DL-07 V63 tetap mengikat)

DL-01 reproduce (CI same-day hijau — selesai sesi ini, run 52887321500) ·
DL-02 matriks kelayakan jaringan per node (dasar: matriks edge V62-s2;
automated qualification = slice berikutnya) · DL-03 controller steering
end-to-end (audit V63: scheduler routescheduler.go + executor routelink
ter-wire, tetapi primitif executor HANYA `ip addr add/del VIP` — aturan
steering kernel penuh IPVS/IPIP/FOU/VXLAN belum otomatis; resep V61 manual) ·
DL-04 capacity-aware scheduling (NormalizeWeight DL/UL arah-lemah sudah
diterapkan pada lease) · DL-05 official CLI real test (prasyarat pasangan
viable) · DL-06 concurrency · DL-07 generalisasi lintas client.
