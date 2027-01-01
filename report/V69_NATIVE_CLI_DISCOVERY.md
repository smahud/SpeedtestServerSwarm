# V69 NATIVE CLI DISCOVERY — Workstream A+B+C: audit kegagalan, temuan biner, verdict UL

Sumber utama: `report/2027-01-01-cli-payload-distribution-findings.md`
(commit operator `02a2ee6`, sesi 2026-12-31 23:08, CLI 1.2.0.84/1.3.0.102)
— diverifikasi konsisten dengan register riset V46–V68 yang ada di repo.
Laporan ini TIDak mengulang eksperimen; ia merangkum status hypothesis
ledger dan consequence-nya bagi V69.

## 1. Hasil RE biner (meneruskan laporan 02a2ee6)

| Kandidat vektor server-controlled | Verdict | Bukti |
|---|---|---|
| Field alamat/referral di protokol ukur | **ABSENT** | Katalog 51-kasus + RE biner 1.2.0: verb NetGauge tak membawa field host/alamat |
| HTTP redirect di jalur ukur | control-plane saja | `Location`/redirect-follow hanya di lane HTTP libcurl (config/save) |
| Multi-server engine (`numServers`, strategi koneksi) | ada, **bukan server-controllable** | ditentukan server-list platform + suite config (license-gated) |
| DNS multi-A | **negative preserved** (V67: pin-first; failover connect-time saja; mid-session = gagal total) | — |

**Konsekuensi:** tidak ada mekanisme protokol yang bisa dipicu server
untuk memindahkan koneksi klien ke node lain. Distribusi CLI = fisika
jaringan (DSR), bukan protokol.

## 2. DSR (Workstream B preservation + skalabilitas baru)

- PASS_REAL V64-D1/D2 tetap jangkar (CLI resmi 1.3.0.102 dilayani
  lintas-host oleh VPS-2, EXIT=0, atribusi UUID penuh, nonpublishing).
- 02a2ee6 menambah skala LAB (dumb router + uRPF nyata + steering
  kernel node target): target 100 Mbps → klien 1 Gbps mendapat ~952
  Mbps dengan 6+ worker egress-permisif; **smart (probe-qualified) 951
  Mbps 0-error vs naive 856 Mbps 27-koneksi-mati**; entropi nyata
  (~25% ASN permisif) mengubah masalah menjadi **seleksi**, bukan
  pembelian.
- C-3′ tetap research-reference: ingress masih transit UL → dilarang
  produksi (V55); IPIP/FOU/VXLAN tetap bukan fabric produksi.

## 3. Upload (Workstream C) — verdict independen

- **CLI UL = TECHNICAL NO-GO** (routing): byte UL klien dialamatkan ke IP
  ter-pin → tiba di NIC target; meneruskannya = relay (dilarang V55-05)
  dan tetap dibatasi pipe inbound target. Lab 02a2ee6: 1 node = 92 Mbps,
  6 node = 92 Mbps (tak berubah). Konsisten V52/V63/V64.
- **Web UL = jalur riset aktif**: 307 handoff V67 (Chromium/Firefox
  PASS_LAB, Edge UL masih single-WS-node). Item riset terbuka (Part 8.3/
  8.4): HTTP/2 stream lifecycle, byte-yang-sudah-terkirim-ke-dispatcher
  sebelum redirect diterima (ukur, jangan berasumsi), WebSocket upload
  orchestration. K2–K5 tetap gate produksi operator.
- Mobile/Desktop (Part 8.5): BLOCKED_TEST_VANTAGE (perangkat otorisasi
  belum tersedia) — kebutuhan spesifik: Android/iOS asli + desktop app.

## 4. Item tindak lanjut dari 02a2ee6 (rekomendasi → antrean V69)

1. **Egress-permissiveness self-probe (default OFF)** + catat verdict di
   heartbeat ter-tanda-tangan → qualification DL worker.
2. **Perbaikan pelaporan CapacityDL/UL** (masih EWMA utilization;
   idle 1Gbps terbaca ~0) — prasyarat sebelum scheduling berbobot.
3. Jangan buka ulang CLI-UL sebagai mekanisme server-side; pantau hanya
   (a) klien multi-endpoint UL masa depan, (b) pertumbuhan inbound node
   terdaftar — keduanya event eksternal/operator.

## 5. Status ledger (ringkas, per hypothesis family Part 6.3)

| Family | Status | Kondisi membuka ulang |
|---|---|---|
| Native endpoint delegation | REFUTED (biner, dua versi CLI) | versi klien baru yang membawa field alamat |
| Native multi-server | REFUTED sebagai server-controlled | perubahan platform Ookla (suite config) |
| DNS multi-A | availability-only (V67) | — |
| HTTP redirect jalur ukur | REFUTED CLI; **terbuka untuk Web** (307 terbukti lab) | — |
| Kernel DSR node-controlled | **PROVEN (lab-scale, PASS_REAL single)** | egress-permisif worker (seleksi fleet) |
| UL native | NO-GO (routing, dua versi + lab) | klien multi-endpoint UL |

Tidak ada gate yang berubah: G3 tetap FAIL (DL = mekanisme + dependency
seleksi eksternal; UL = mechanism-absent untuk CLI; Web = K2–K5).
