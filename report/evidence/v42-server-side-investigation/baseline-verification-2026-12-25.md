# V42 evidence — Baseline verification (2026-12-25)

**Sesi:** V42 — server-side deep investigation (mandat operator: master prompt
"SERVER-SIDE DEEP REVERSE ENGINEERING, NATIVE OOKLASERVER REPLACEMENT &
INTELLIGENT SWARM DISTRIBUTION", diterima 2026-12-25).
**Kelas bukti:** RUNTIME-OBSERVED (API GitHub + fetch git segar) untuk
verifikasi baseline; seluruh sesi ini BACA-SAJI untuk host/DNS/Cloudflare/
registrasi/fleet/UAEG (nol peluncuran klien resmi — AUD-36/44 dipegang).

## 1. Baseline SHA

- `git fetch origin main` (segar, sesi ini): `origin/main` =
  `02ebb2456687e7463cd9d3aa12a60f9732c901ae` — SAMA dengan HEAD lokal.
- `git rev-parse HEAD` = `02ebb2456687e7463cd9d3aa12a60f9732c901ae`
  (commit final V41, 2026-12-24T18:34Z).
- **Nol commit setelah V41** — V41 tetap menjadi sesi terbaru; baseline
  prompt (V41) = keadaan terbaru (tidak ada rekonsiliasi pasca-V41 yang
  belum tercatat).

## 2. CI pada SHA final V41

- GitHub Actions API (autentikasi PAT, sesi ini):
  run **#51644812745** head `02ebb245` — `completed / success` (ci),
  created 2026-12-24T18:34:12Z.
- Rantai hijau terkonfirmasi sampai HEAD (run #51644274002 `eeafbae`
  SUCCESS; #51632399328 `2db7ed4` SUCCESS; #51630543407 `5529168`
  SUCCESS; #51628446024 `61c95a9` SUCCESS; #51621462118 `1c7f1c7`
  SUCCESS — keenam SHA teratas diperiksa segar sesi ini).

## 3. Pull requests terbuka

- `GET /repos/smahud/SpeedtestServerSwarm/pulls?state=open` (autentikasi
  PAT, sesi ini): **0 PR terbuka**.

## 4. Status pin (tidak diubah sesi ini)

- Pin klien: 1.2.0.84 (`31f1124c…`) / 1.3.0.102 (`84645c4e…`); pin
  OoklaServer acuan: 2.11.5.2 (`f19e5ed2…`). Seluruh permukaan
  pembuka-ulang register di-probe UNMET oleh V40 pada hari yang sama
  (kanal CLI s.d. 1.7.0 = 403; kunci watch config live absen; kanal stabil
  byte-identik pin) — sesi ini TIDAK meluncurkan klien resmi dan tidak
  mengulang probe pasif (tidak ada alasan pembuka; disiplin V40 berlaku).

## 5. Kesimpulan baseline

Baseline V41 terverifikasi segar: `main` = `02ebb245`, CI hijau, nol PR,
nol commit pasca-V41. Seluruh keputusan operator yang mengikat tetap
berlaku (Constitution terkunci; addendum 2026-12-18/2026-12-19; V34 §2;
AUD-36/44 belum ter-ratifikasi). Acceptance tercatat V41: G1/G3/ALL_VPS/
G5/G6 NOT_VERIFIED, G2/G4 FAIL, ADAPTIVE NOT_RUN → BETA_READY = NO,
VPSxxx LOCKED.

## 6. Verifikasi pasca-push (commit penutup sesi V42)

- SHA push utama sesi V42: `7be6234` → **CI run #51652777134
  completed/success** (diverifikasi via API segar ±10 menit pasca-push;
  rantai hijau berkelanjutan `02ebb245` → `7be6234`).
- Commit penutup ini hanya dokumentasi (bukti verifikasi); CI-nya
  diverifikasi pasca-push dengan cara yang sama.
