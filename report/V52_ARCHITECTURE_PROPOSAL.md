# V52 — Architecture Proposal (arsitektur yang dapat diimplementasikan SAAT INI, dengan status jujur per pola mandat §8)

**Document ID:** SSC-V52-ARCH · **Tanggal:** 2026-12-27/28 · **Mandat:** V52 §8, §20B
**Prinsip:** tidak ada arsitektur yang diklaim bekerja sebelum mekanismenya terbukti (§16). Pola A–F dievaluasi; pola yang tidak didukung bukti dinyatakan REJECTED, bukan "direncanakan dengan harapan".

## 1. Verdict per pola mandat §8

| Pola | Verdict | Bukti kunci |
|---|---|---|
| A — Logical service dengan delegated measurement endpoints | **REJECTED (saat ini)** — tidak ada kanal referral; SAED tetap INVESTIGATION tergagal gerbang R1–R5 | RE-6 dinamis; parser absen; url2/url3 mati |
| B — Server-directed worker allocation | **REJECTED** — tidak ada instruksi alokasi di protokol | E07/E09 |
| C — Control endpoint + distributed data endpoints | **REJECTED (saat ini)** — server tidak bisa memperkenalkan data endpoint | RE-6; nol getResponseHeader web |
| D — Multi-endpoint session (satu UUID, banyak node) | **PARTIAL-CLIENT-NATIVE (web, DL saja)** — satu guid ke 4 server DL adalah FAKTA engine web; upload single-server | capture + kode |
| E — Protocol-supported service identity delegation | **REJECTED (saat ini)** — identitas logis ↔ endpoint tetap 1:1 pada registrasi | identitas dokumen §3 |
| F — Native multi-server client capability | **SPLIT**: web = DEFAULT-ON untuk download (round-robin×4); CLI = engine ada, default-OFF, hanya dapat diaktifkan Ookla (D5) | kode + config live |

## 2. Arsitektur yang dapat diimplementasikan hari ini (tanpa melanggar satu pun larangan)

### 2.1 Fondasi (sudah hidup, dipertahankan)

Topology tetap sesuai CONTRACT §0: Master Controller VPS-0 (+NodeActive=1) + native Swarm Nodes (VPS-1 F-Node terdaftar; VPS-2) + Guest Discovery Worker opsional. Daemon Go = pengganti native OoklaServer (paritas terverifikasi byte-level; spot-check V52: node operator byte-identical pada permukaan yang diprobe). Zero-relay tetap invariant (V25/F01). Tidak ada perubahan identitas/registrasi/topologi yang diusulkan sesi ini.

### 2.2 Jalur distribusi yang SAH dan hidup (klarifikasi status, bukan fitur baru)

1. **Client-population distribution (kelas A)** — tetap tersedia: setiap node terdaftar melayani populasi klien berdasarkan seleksi latency alami; admission gate + fail-fast mengatur kesiapan. (PASS sejak V36.)
2. **Web-auto multi-server DOWNLOAD (kelas D, satu sesi)** — properti client bawaan: klien resmi web DAPAT mengambil payload DL dari hingga 4 node terdaftar terdekat dalam SATU sesi GUID dengan atribusi per-server. Peran arsitektur swarm: **memastikan node-node operator berada dalam pool kandidat klien** — murni lewat registrasi resmi + kesehatan + latency jujur. TIDAK ada komponen baru; TIDAK ada delegasi; identitas logis TIDAK tunggal (harus dinyatakan jujur: klien melihat beberapa server).
   - Syarat manfaat: ≥2 node operator dalam 4 teratas kandidat klien nyata (kedekatan geografis/latency + https_functional + CORS benar).
   - Batas: bagian UL G3 tetap TIDAK terpenuhi; framing "client memilih VPS-1" TIDAK terpenuhi.
3. **Failover waktu-seleksi multi-A (S3/B5)** — tetap tersedia sebagai properti availabilitas (keputusan pakai = operator P5/D3).

### 2.3 Yang TIDAK diusulkan (dengan alasan)

- Tidak ada relay/proxy/fallback/forwarding (V25; larangan §9.1 V52).
- Tidak ada SAED/delegation token diimplementasikan (gerbang R1–R5 belum lolos; mandat §16 melarang loncat DISCOVERED→IMPLEMENTABLE).
- Tidak ada DNS steering/multi-A fan-out/host.id-identity-trick (pin-first; larangan §9.2; host.id = metadata, bukan referral).
- Tidak ada modifikasi klien/patch bundle/env injection (§9.3).
- Tidak ada perubahan evaluator/ambang (§11).

## 3. Desain target-state (bersyarat — aktif hanya jika kondisi watch terpicu)

```
KONDISI P1: Ookla mengaktifkan D5 pada config CLI (connectionStrategies round-robin)
  → CLI akan menyebar DL lintas server terdaftar (E6h membuktikan jalurnya); 
    UL tetap primer (E6i) → evaluasi ulang G3-UL; tidak ada pekerjaan swarm pra-syarat.
KONDISI P2: Engine web baru mengonsumsi upload multi-server / clientAuth
  → jalur D untuk UL terbuka; differential hari-rilis (instrumen V47) menjadi prosedur wajib.
KONDISI P3: Operator menyetujui multi-registrasi satu-metro (H52-10)
  → web-auto pool mendominasi node operator; DL multi-node operator per sesi menjadi REAL;
    tetap TIDAK mengubah UL; hasil = bukti kelas PASS_REAL untuk kombinasi DL saja.
KONDISI P4: Klien generasi baru (mis. 3.6.0 sesuai pesan platform) muncul di kanal
  → jalur differential lengkap (dial path, D5/D6/W4, capa parser) wajib dijalankan HARI ITU.
```
Setiap kondisi punya pemilik keputusan (Ookla/operator) dan instrumen siap-pakai; arsitektur swarm TIDAK berubah oleh P1–P4 — hanya berpindah status kelas distribusi.

## 4. Skema keanggotaan dan pertumbuhan (mandat §20B: tidak terkunci pada 3 VPS)

- Node baru bergabung via installer + auto-enrollment NetworkID (sudah implementasi) dan — bila akan melayani klien resmi — WAJIB melalui registrasi host resmi Ookla (server ID sendiri). Identitas logis per node = per registrasi; TIDAK ada node "mewakili" node lain.
- Capacity-weighted route scheduler + health/fail-fast tetap menjadi pengatur eligibilitas serving (metadata), bukan pembagi payload satu sesi.
- Guest Discovery Worker tetap discovery-only (CONTRACT §0.3).

## 5. Evaluator & kejujuran

Semua klaim di atas diberi label; TIDAK ada klaim G3 PASS; kombinasi 01/12/02/012 tetap milik evaluator resmi yang TIDAK dijalankan sesi ini (fleet run = operator). Arsitektur ini sengaja TIDAK memperluas cakupan melampaui bukti — sesuai §14.15/§18 mandat dan Constitution.
