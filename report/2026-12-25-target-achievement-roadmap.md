# 2026-12-25 — V42 — Peta jalan pencapaian target menuju Production Beta

**Sesi:** V42 · **Basis:** peta ketercapaian V40 (graf P1–P9), antrean
keputusan operator 2026-12-25, status V42 (baseline terverifikasi;
harness reproduksi lingkungan-4; **penemuan outage controller**), dan
tiga-gate CONTRACT §0.4. Dokumen ini TIDAK mengubah satu pun gerbang/
ambang; seluruh keputusan tetap milik operator.

## 1. Posisi hari ini (keadaan setelah sesi V42)

- Sisi agent: **tidak ada blok** — matriks uji lokal + race hijau; CI
  hijau pada `02ebb245`; harness X-series tervalidasi di EMPAT
  lingkungan; evaluator ketat; peta ketercapaian + antrean keputusan
  tersedia.
- Sisi operator: P1 (ratifikasi AUD-44) + P4/P5 (definisi gerbang,
  multi-A) + P6–P9 (item G2, drill G4, RC, penerimaan) — semuanya
  menunggu jawaban operator.
- **BARU (V42-obs-01): host VPS-0 (controller) DOWN** sejak ±22 Des —
  pemulihan host-level menjadi prasyarat praktis seluruh lane bukti
  G-gate (dan drill P7). Ini item operasional di luar wewenang agent;
  tidak mengubah definisi gerbang.

## 2. Urutan implementasi yang benar-benar diperlukan (jalur kritis)

```
[OPERATOR-0] Pulihkan host VPS-0 (power/jaringan/hosting)
      │  (verifikasi ulang fleet pasca-pemulihan — lane baca-saja V36/V37/V42)
      v
[P1] Ratifikasi kelas prosedur AUD-44  ← KUNCI SEGALANYA
      │  (opsi a instrumen namespace-hosts + nonpublishing genuine-run;
      │   opsi b bentuk V22 murni — format jawaban siap-isikan)
      v
[P2] X-series runtime X1/X2/X3 (harness SIAP — 4 lingkungan)
      │   X1 = kandidat terakhir koridor §0.7 (per-dial failover
      │   refusal-poisoning di bawah multi-A, nol-relay)
      ├── bila X1 TERBUKTI ─────────────┐
      │                                v
      │                      [P5/D3] operator: multi-A pada hostname
      │                      registrasi + [EVD] bukti steering gate
      │                      serving → baris bukti G3/ALL_VPS terjangkau
      v                                │
      ├── bila X1 TERBANTAHKAN ─────────┤
      │                                │
      v                                v
[OPERATOR] disposisi gerbang G3 (tunggu D5/D6 aktif ATAU disposisi   │
      klausul V30 bertanggal) — bukan keputusan agent               │
                                     │                             │
[P4] definisi G1 nonpublishing (opsi a jalur P1-ratifikasi /         │
     opsi b menunggu mekanisme resmi Ookla)                         │
      v                                                            │
[P8] upacara RC v1.6.0-beta.3 (cut+sign dari main hijau;            │
     signer keypair #6 di VPS-0 — BUTUH VPS-0 PULIH) → G5           │
      v                                                            │
[P6] item G2: U-14 rerun live-lane web (terikat RC+rekonsiliasi      │
     fleet), U-15 Host Tester (operator+portal), ratifikasi U-16     │
     + V35-obs-01, U-01 (vendor)                                   │
      v                                                            │
[P7] drill resiliensi G4 kelas AUD-18/20 nyata pada cluster          │
     development (BUTUH fleet 3/3 — VPS-0 pulih)                    │
      v                                                            │
[P9] penerimaan G6 (kelengkapan runbook — sudah V41; reviu bukti     │
     primer; sign-off operator)                                    │
      v                                                            │
BETA_READY (ALL gates PASS) → operator deploy manual VPSxxx →        │
BETA_DEPLOYED → PRODUCTION_FINAL                                    │
```

## 3. Pekerjaan engineering yang masih relevan setelah P1 (urutan nilai)

1. **Ekseskusi X1/X2/X3** (P2 — otomatis pasca P1; hasil dicatat
   terpisah per skenario; setiap percobaan dicatat; nonpublishing).
2. Jika X1 terbukti: implementasi terkecil dari primitif steering
   per-dial (penolakan listener terkendali kondisi = kebijakan
   node-controlled yang sah — BAGIAN dari admission yang sudah ada;
   tidak ada komponen baru) + bukti G3-baris per kombinasi 01/12/02/012
   (evaluator G3 sudah mengikat dua-arah per kombinasi — V37
   penyempitan).
3. Jika X1 terbantahkan: JANGAN membangun fitur spekulatif; laporkan
   NO-GO jujur; fokus pada lane A (client-population) + item operator.
4. Item ringan berikutnya yang sah tanpa P1: tidak ada yang material
   tersisa sisi-agent (register, peta, antrean, bukti half-G6 sudah
   ter-deliver V41; backfill konteks ditutup sesi ini).

## 4. Risiko yang tercatat (tanpa mengubah gerbang)

1. VPS-0 down → seluruh lane bukti + RC signer terblok praktis
   (V42-obs-01). Pemulihan milik operator.
2. X1 terbantahkan → G3 menunggu kemampuan pihak Ookla (D5/D6 watch,
   probe pasif murah tetap terpasang) atau disposisi operator.
3. U-15/U-01 vendor-gated → hanya dapat didisposisikan formal.
4. Outage berulang: degraded-mode sudah TERBUKTI runtime (plane
   pengukuran bertahan); namun lease habis + gate F02 terpasang akan
   menutup serving — perilaku fail-closed sesuai desain; konfigurasi
   saat ini (gate tidak terpasang di node dev) adalah pilihan operator
   yang sah.

## 5. Kapan BETA_READY tercapai

Vonis V40 tetap berlaku dan diperkuat sesi ini: **BETA_READY terjangkau
IFF keputusan operator diambil** (P1 → P2 → P4/P5 → P8 → P6/P7 → P9),
dengan satu prasyarat operasional baru: pemulihan host VPS-0. Tidak ada
blok sisi source/CI/installer/evaluator (matriks lokal V42 hijau;
harness 4 lingkungan). Production Beta TIDAK otomatis tercapai karena
investigasi selesai (mandat §14) — seluruh gerbang G1–G6 tetap
mengikat sampai terbukti.
