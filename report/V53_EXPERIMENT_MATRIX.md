# V53 — Experiment Matrix (matriks eksperimen; kelas E1–E10 mandat §12)

**Document ID:** SSC-V53-EXPMATRIX · **Tanggal:** 2026-12-28
**Konvensi record (§12):** tiap eksperimen punya Hipotesis-ID, pertanyaan, prosedur, hasil, bukti, limitasi — di V53_EXPERIMENT_RESULTS.md.

| Kelas mandat | Pertanyaan kelas | Eksperimen V53 | Status |
|---|---|---|---|
| **E1 Config control** | Bisakah klien resmi menerima/aktivasi konfigurasi multi-koneksi dari sumber resmi? | A1-config-probe: `cli.speedtest.net/api/cli/config` (UA klien, segar) · A2-config-sdk (7 varian) · L-winconfig: `api/windows/config.php` (UA desktop) · L-sdkcontract: kontrak kueri `sdk/v1/*` via error-oracle | SELESAI — tiga penerbit resmi diprobe; kunci strategi ABSENT di ketiganya; kanal mobile terpetakan, payload BLOCKED |
| **E2 Connection strategy** | Konfigurasi sah manakah yang membuat klien buka koneksi multi-endpoint fisik? | A1-matriks: strings sweep 20 biner CLI + desktop + Android (vocabulary) · RE-A engine desktop | SELESAI-statis — engine ADA semua; tanpa aktivasi platform: single. Runtime lintas-platform = menunggu aktivasi |
| **E3 Logical identity** | Bisa kah koneksi-koneksi itu berpartisipasi dalam SATU sesi resmi? | L-E-D (web auto: satu GUID lintas 4 host) · L-E-F (CLI: GUID == UUID server registry) | SELESAI — identitas sesi terbukti lintas-endpoint (web) dan end-to-end (CLI) |
| **E4 Download** | ≥1 node menyumbang byte download attributable per sesi? | L-E-D: per-IP byte totals (4 endpoint, 1,95 GB, CDP) | SELESAI — MEKANISME LIVE (pool platform); varian node-operator = kondisi H52-10 (belum, keputusan operator) |
| **E5 Upload** | ≥1 node menerima byte upload attributable per sesi? | L-E-D: 146/146 POST ke SATU host · kode 3.1.3 re-verified | SELESAI — REJECTED pada klien ter-pin |
| **E6 Concurrent sessions** | Sesi konkuren tersebar berbasis kapasitas nyata? | A6-audit: audit scheduler/capacity/admission/lease (kode) | SELESAI — mekanisme terkendali TIDAK ADA (audit kode); natural-selection only |
| **E7 Integrity** | Byte attributable ke sumber fisik tanpa relay/duplikasi? | L-E-F: rekonsiliasi klien↔server (dl 1,066×; ul 1,013×; GUID match; 38 koneksi) | SELESAI — model atribusi PROVEN (single-node); multi-node = tinggal koneksi (E-D client-side per-server bytes) |
| **E8 Failure behavior** | Kegagalan node hanya memengaruhi kontribusinya? | Tidak diulang (warisan E3/E4/X-series V45/V46 REPROVED runtime + S4/B6) | TIDAK DIPERLUKAN ulang; tidak ada perubahan |
| **E9 Cross-platform consistency** | Mekanisme bekerja lintas platform yang diklaim? | A1: 12 platform CLI (statis) + desktop (statis+config live) + Android (statis) | SELESAI-statis — universalitas engine; runtime menunggu aktivasi; iOS BLOCKED |
| **E10 Reproducibility** | Agent independen dapat mengulang? | Semua instrumen di `report/evidence/v53-mandate/lead-experiments/` (skrip lab lengkap: DNS server, server lab, test JS, hosts override) + auditor independen (V53_INDEPENDENT_AUDIT.md) | SELESAI — prosedur + alat + data mentah tersimpan |

## Eksperimen tambahan V53 di luar kelas (tetap dalam mandat)

| ID | Pertanyaan | Status |
|---|---|---|
| L-E-A | Browser pin-first atas multi-A? | DISPROVEN (24/24; kontrol swap 25/25) |
| L-E-B/B2 | TTL + rotasi menggerakkan pin intra-sesi? | DISPROVEN untuk window sesi (clamp ≥60 s; +63,09 s) |
| L-E-E | single.speedtest.net mode koneksi tunggal runtime? | VERIFIED (satu server penuh; 159 req) |
| L-parity | Fleet parity hari-ini? | 3/3 identik (/hello, /capabilities, sha daemon) |
| L-refchannel | Reference server baru? | TIDAK (sha == pin) |
