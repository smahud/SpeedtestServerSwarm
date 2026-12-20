# Evidence V35 — manifest, alat, dan cara reproduksi

Direktori bukti sesi V35 (mandat 20 Desember 2026). Register tunggal berkas bukti ada pada
`manifest.json` (SHA-256 per berkas). Semua akses bersifat baca-saja atas sistem sendiri;
tidak ada client resmi yang diluncurkan (AUD-44 berlaku); tidak ada rahasia pada bukti.

## Isi

| Berkas | Isi | Cara reproduksi |
|---|---|---|
| `aud38-campaign/raw.json` | Kampanye diferensial segar 10 skenario (S1, E1–E6, D1–D3) × 2 engine: acuan ter-pin OoklaServer 2.11.5.2 (sha256 f19e5ed2…) vs engine native Go. Per-skenario: `scenarios/<label>.json` | `python3 tests/differential/aud38_campaign_v35.py --ref-bin <OoklaServer-linux-x86_64> --cand-bin <cand_native> --out report/evidence/v35/aud38-campaign`; kandidat dibangun `go build -o cand_native ./tests/differential/cand_native`; biner acuan dari repo induk `smahud/SpeedtestServer` (sha256 diverifikasi driver sebelum start) |
| `gate-bundle-current.json` + `gate-current.json` | Paket keputusan status aktual + keluaran evaluator gerbang G1–G6 (jujur: NOT_VERIFIED, exit 2) | `sessioneval gate -bundle report/evidence/v35/gate-bundle-current.json -json report/evidence/v35/gate-current.json` |
| `preflight-demo-current-reality.txt` | Demo preflight offline pada realita AUD-44: client 1.3.0.102 tanpa mekanisme nonpublishing resmi → DITOLAK (exit 1, nol peluncuran) | `preflight -file <request.json>` (lihat `cmd/preflight`) |
| `attempttimeline-demo-synthetic.json` | Demo alat pembaca log tersanitasi pada fixture sintetis berlabel SYNTHETIC (bukan observasi nyata) | `attempttimeline -bundle tests/fixtures/attempttimeline-synthetic-a1.json -json <out>` |
| `scale-lab-paired-reversed-2026-12-20.json` | Analisis berpasangan 6 run (CI×2 + lokal V34×2 + lokal V35×2, salah satunya urutan DIBALIK) | `python3 tools/v35_scale_analysis.py` (script sesi, angka sumber dicantumkan di dalam berkas) |
| `scale-lab-run1-normal-30n.json` / `scale-lab-run2-reversed-30n.json` | Laporan mentah dua run berpasangan V35 (30 node, sandbox): run-1 urutan normal, run-2 `-ab-reverse` (fase swarm diukur lebih dulu) | `STS_SCALE_NODES=30 bash tests/scale/run.sh` dan `scalelab -bin <daemon> -work <dir> -nodes 30 -ab-reverse -report <out>` |
| `ookla-questions-draft.md` | Draft pertanyaan tertulis kepada Ookla (§3) — TIDAK dikirim tanpa mandat | — |

## Penjelasan penting

- **Data per skenario E1–E6 dan D1–D3 kini tersimpan mentah** (gap V34: hanya S1–S5 mentah;
  E/D hanya diringkas). Pemetaan label V35 → label kampanye V34: E1 idle-close, E2/E3 cap-15s
  (dur 2000/8000, interval di-clamp), E4 byte terlambat t=10 s pada koneksi paralel, E5
  perintah selama stream, E6 koneksi paralel, D1 swallow first-burst + koneksi kedua tidak
  ditelan ulang, D2 ERROR UPLOAD kedua, D3 chunk kecil pertama + lanjutan (≈ D4 V34).
- **Bukti mentah arsip V34 tidak dimodifikasi** — arsip `report/evidence/v34/` utuh.
- Run CI pada SHA yang sama (73aa70e): `50532171536` (regresi throughput 21,9388%) dan
  `50575381759` (13,2492%) — keduanya SUCCESS; angka diverifikasi dari log job scale-lab.
