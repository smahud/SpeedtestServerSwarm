# V53 — Concurrent Session Capacity Analysis (Workstream G — audit implementasi nyata)

**Document ID:** SSC-V53-CAP · **Tanggal:** 2026-12-28 · **Mandat:** §11
**Dasar:** audit kode penuh ([evidence/v53-mandate/agent6-capacity/CAPACITY_AUDIT.md](evidence/v53-mandate/agent6-capacity/CAPACITY_AUDIT.md), semua klaim file:line).

## 1. Sebelas pertanyaan mandat §11 (ringkas; bukti di audit)

1. **Yang diukur:** hanya byte ukur nyata yang dilayani (counter atomik proses `netgauge.go:948,951-953`) → EWMA per arah (α=0,3; floor 0,05 Mbps; `distribution.go:94-131`) dalam heartbeat bertanda tangan (`agent.go:957`). Tidak ada probe/NIC counter/config maxima.
2. **Yang diestimasi:** segalanya selain itu — utilisasi sebagai proksi kapasitas; bobot = `min(dl,ul)/10+1` cap 4:1 (`routeplan.go:236-252`); kapasitas tak-dikenal → bobot 1.
3. **Headroom:** TIDAK dihitung di mana pun.
4. **DL/UL:** dilacak terpisah end-to-end (`swarm.go:47-48`) TAPI dilipat menjadi SATU bobot via `min()`.
5. **Sesi aktif per node:** dilacak node-lokal (`server.go:20-23`) — tidak pernah naik ke controller/scheduler.
6. **Reservasi:** TIDAK ADA (serialisasi mutex di `api.go:875-1006` hanya mencegah race status; ECMP weight = petunjuk; semua flow tetap bisa ke satu node — `distributionguard.go:7-10`).
7. **Fairness:** tidak ada — hanya batas anti-starvation 4:1 (`routeplan.go:60-62`, "never claiming byte-level fairness").
8. **Admission:** hanya cap node-lokal (MaxConnections 4096; ipTracking; sesi 64; drain=RST) — TIDAK kapasitas-aware, TIDAK antre. PONG-steering DIHAPUS (knob CONFIG_INVALID, AUD-35).
9. **Ketergantungan fabric:** scheduler HANYA announce shared VIP + bobot ECMP (`routeplan.go:5-12`) → dengan endpoint fisik langsung, penjadwalan TIDAK berefek distribusi; bertentangan dengan V30 §2 (fabric eksternal dilarang) — komponen ini praktis non-fungsional di bawah arsitektur beku.
10. **Lease/kesehatan/gagal:** fail-closed sehat (TTL 240 s + skew, sweep 15 s, restart re-verify, hysteresis parsial 90 s/300 s) — tetapi isolasi kegagalan hanya "berhenti meng-announce + klien failover"; tanpa migrasi sesi.
11. **Penempatan per-sesi:** TIDAK ADA — tidak ada UUID sesi masuk lease/direktif apa pun; penempatan murni seleksi klien; guard hanya bisa MEMBUNUH sesi terkonsentrasi (opt-in), bukan MENEMPATKAN.

## 2. Gap terbesar vs model kapasitas valid (mandat §11 daftar)

| Item | Status |
|---|---|
| Throughput fisik per node / kapasitas usable / headroom | ABSENT (EWMA utilisasi = proksi; **insentif terbalik**: node sibuk dapat porsi lebih, node idle bobot 1) |
| Utilisasi DL vs UL | PARTIAL (dilacak, dilipat) |
| CPU/NIC/queue pressure | ABSENT |
| Sesi aktif fleet / reservasi / admission fleet | ABSENT |
| Loss/RTT | data ada per-heartbeat metadata; TIDAK dipakai penjadwalan |
| Fairness / hysteresis / lease / health / isolasi | PARTIAL–BAIK di sisi keanggotaan; tidak di sisi kapasitas |

## 3. Kesimpulan G3-B

1. **G3-B TIDAK tercapai sebagai mekanisme terkendali hari ini**: distribusi sesi konkuren lintas fleet 100% hasil seleksi natural klien (geografi/latensi PONG), tanpa steering (AUD-35), tanpa model headroom, tanpa admission fleet. Scheduler yang ada menargetkan fabric VIP/ECMP yang justru dilarang — kelas komponen "warisan koridor yang sudah ditutup".
2. **Dalam kendala beku, tiga lever sah tersisa** (tidak butuh fabric, tidak menyentuh klien): (a) **admission fail-fast saat jenuh** — perluasan sah dari S4/B6 (node penuh → RST → klien pindah kandidat waktu-seleksi); (b) **re-aktivasi latency steering** (PONG-delay) — keputusan operator untuk membuka kembali AUD-35 dengan klasifikasi yang jujur sebagai "per-CLIENT distribution" (B2), bukan per-sesi; (c) **registrasi node tambahan** = menambah pulau kandidat (sama jalur dengan H52-10).
3. **Jangan mengklaim "scheduler lebih baik menyelesaikan G3-B" selama penempatan per-sesi tidak ada** — scheduler tanpa kontrol endpoint klien hanya mengatur meta-pengumuman. Rekomendasi: jadikan VIP/ECMP routeplane nonaktif-by-default (flag eksperimental), jujur di dokumentasi, dan bangun admission+headroom node-lokal (lihat IMPLEMENTATION_PLAN P2).
