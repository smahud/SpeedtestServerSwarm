# S3/S4 artifact recovery manifest — sesi V70-3E (2027-01-02)

## Status pemulihan

Artifact sesi V70-3D (`g3-web-handoff-307-v70d.bundle`,
`g3-s3-loopback-evidence.tar.gz`) **tidak ditemukan** di sandbox yang
didaur ulang (artifact asli hilang bersama daur ulang — status
ARTIFACT_UNAVAILABLE untuk bundle lama). Pemulihan TIDAK dari nol:
**branch lokal `g3/web-handoff-307-v70d` dan seluruh direktori evidence
masih utuh** di working copy sesi ini — sumber implementasi dan bukti
dipulihkan dari situ, lalu artifact BARU diregenerasi dan diverifikasi.

## Artifact baru (diserahkan via sandbox deliverables)

| Artifact | SHA256 |
|---|---|
| `g3-web-handoff-307-v70e.bundle` | `3f96adca26fa43127d485562a570f02ac1f269d7bbb9d4b7992ebf825cee7515` |
| `g3-s3-s4-loopback-evidence-v70e.tar.gz` | `9bb25de5284ee3276671561fbbc80ae0539003949347cd5d0dac5561723be043` |

## Bundle

- Branch: `g3/web-handoff-307-v70d`, tip `56872abbc1f383e1b774bc6f4b15050cb0fa6336`
  (S4 dynamic assignment + least-privilege delegation, sesi V70-3E).
- Basis eksklusi: `main` (`2d5dfb6`) — bundle berisi seluruh commit branch
  di atas main saat sesi ini; `git bundle verify` lulus.
- Pemulihan operator: clone/pull `main`, lalu
  `git fetch g3-web-handoff-307-v70e.bundle g3/web-handoff-307-v70d:recovered`.
- Branch TIDAK di-push ke GitHub (instruksi PAT operator: hanya
  main/master) — bundle adalah jalur integrasi.

## Evidence archive (kelas jujur: LAB-LOOPBACK, satu mesin)

Isi (5 run, evaluator kanonis `sessioneval` via `report.py judge`):

- `chromium-012-v703e2` — **PASS**: 3 kontributor fisik DL (2640.8/2524.0/2472.1
  MB) + UL (2094.6/1939.8/1938.2 MB); klien 4186.6/3097.4 Mbps; atribusi
  100.5/100.6; exit 0; persisted PASS; s4.jsonl: 6 reservasi (3 worker × 2 arah).
- `chromium-01-v703e2` — **PASS** (VPS-2 jujur 0 — di luar pool kandidat).
- `chromium-02-v703e2` — **PASS** (dispatcher jujur payload-0 — 02 = node0+node2).
- `chromium-012-v703e-ctl` — kontrol negatif `VPS0_CAP_DL=0`: s4_assign
  **mengecualikan node0 dari DL saja** (UL tetap 3 node); VPS-0 terukur
  **DL 0 byte / UL 1.284.914.304 byte**; reservasi 5 (bukan 6); klien exit 0
  dengan 2 kontributor DL; evaluator PASS pada sisa topologi sah.
- `netgauge-012-v703e` — kontrol CLI jujur **FAILED** (seluruh payload pada
  dispatcher tunggal; CLI tidak mengikuti 307 — konsisten register no-go
  CLI-native 3-level).

## Batas jujur

- LAB-LOOPBACK (satu mesin, alias loopback) — BUKAN PASS_LAB netns kanonis,
  BUKAN PASS_REAL. Reproduksi netns kanonis (`run.sh`) tersedia di runner
  yang sama (vantage netns/CI berikutnya).
- K2–K5 belum diputuskan operator; produk default-OFF.
- WAN relay tidak diverifikasi mandiri di loopback (tanpa emulator) —
  status UNKNOWN di summary, bukan nol.
