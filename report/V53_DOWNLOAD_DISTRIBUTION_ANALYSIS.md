# V53 — Download Distribution Analysis (analisis distribusi download)

**Document ID:** SSC-V53-DL · **Tanggal:** 2026-12-28 · **Mandat:** §2 G3-A arah download, §5 A4/A5

## 1. Mekanisme yang hidup hari ini (satu-satunya di klien resmi manapun)

**Web engine 3.1.3 mode auto: round-robin 4 server kandidat teratas per sesi.** Direproduksi segar 2026-12-28 (E-D) dengan atribusi byte per-endpoint level wire (CDP): 93 koneksi download ke 4 IP berbeda, total 1,95 GB, SATU GUID, per-server byte 202–693 MB, publish normal. Persyaratan mekanis (semua VERIFIED/OBSERVED):
1. Kandidat = `config-sdk` (latency.maxServers=10) → top-4 by PONG (`sortServers`; preferredServer diangkat ke depan).
2. https_functional=1 + CORS + hello/capabilities benar pada tiap peserta.
3. Pool 100% ditentukan platform; server pengukuran TIDAK bisa menambah/mengurangi peserta.

## 2. Kondisi supaya pesertanya = node operator (H52-10)

- Perlu ≥2 node operator berada dalam 4 kandidat teratas klien → menuntut registrasi node tambahan pada metro yang sama dengan vantage klien sasaran (node hari ini Lumajang vs Kudus ±600 km; keduanya terdaftar; masuk top-4 bersama bergantung geo klien).
- Rute: registrasi server baru (approval Ookla per node; prosedur resmi help.speedtest.net) — **keputusan operator**, bukan pekerjaan lab.
- Sifat hasil: download multi-node operator per sesi (PASS-REAL kelas G3-A-DL untuk framing multi-identitas; TIDAK memenuhi framing identitas-tunggal §1.1; upload tetap single — lihat laporan upload).

## 3. Yang dibantah V53 (baru — menutup asumsi terakhir arah download di bawah kendali operator)

1. **Spreading multi-A pada klien web: DISPROVEN.** Lapisan browser pin-first (E-A RUN 1: 24/24 ke record pertama; RUN 2 swap: 24/24 ke record kedua) dan TTL-clamp ≥60 s dengan pin per-epoch (kueri ke-2 tepat +63,09 s; pin berpindah menyeluruh tanpa campur) → multi-A pada hostname registrasi sendiri TIDAK menghasilkan download lintas node dalam satu sesi pada klien web. (CLI sudah tertutup S1/S2.) Nilai multi-A tetap: placement per-epoch + failover (konsisten P5/D3).
2. **HTTP fallback/D6/W4:** tetap ABSENT live (probe segar; `addressLimit` tidak ada di 20 biner).
3. **`firstServerIndex`/reconnect-engine CLI (F):** mesin ada di semua platform, hanya bisa dinyalakan platform (D5 absent segar).

## 4. Kapasitas arah download per sesi (klarifikasi "performance clarification" mandat §2)

Per sesi: agregat dibatasi (a) link klien, (b) jumlah koneksi per server (engine: 24 total/6 per server web; CLI 32 dinamis ke SATU server), (c) RTT per endpoint. Distribusi 4-endpoint (E-D: 202–693 MB per server) mengikuti scaling berbasis throughput per server — server lambat menerima koneksi lebih sedikit (VERIFIED-kode V52 `speed/750000` + OBSERVED E-D). Tidak ada jaminan split merata; attribution tetap per koneksi (socketId+serverId).

## 5. Kesimpulan arah download

- **Mekanisme multi-node per-sesi: LIVE (client-side, platform-pool)** — bukan server-controlled, bukan delegasi.
- **Jalur operator untuk mengisinya dengan node sendiri: multi-registrasi (H52-10)** — tersedia, download-only, multi-identitas.
- **Jalur platform (D5) akan menambah CLI+desktop+mobile** ke daftar klien yang bisa download multi-server — dengan pool kandidat platform pula.
- Tidak ada mekanisme download-distribution lain yang lolos kendala beku setelah V53: relay/DNS-steering/MITM terlarang; multi-A dibantah; delegasi protokol nihil.
