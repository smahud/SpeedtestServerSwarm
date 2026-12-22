# V37 — Verifikasi baseline & CI pada SHA integrasi V36 (22 Desember 2026)

Mandat V37 §1: "Verifikasi ulang remote, ancestry, working tree, PR, tag,
CI, release dan izin host. Bandingkan isi patch bila ada squash. Bila
belum terintegrasi, bawa perbaikan yang relevan ke cabang kerja…
Jalankan CI pada SHA hasil integrasi."

Metode: GitHub REST API terautentikasi (listing run + jobs + log job),
check-runs API PR #19, `git merge-base --is-ancestor` + `git diff` pada
clone lokal repo. Semua klaim di bawah menunjuk run/job/SHA aktual.

## 1. Status integrasi V36 — SUDAH TERINTEGRASI (tanpa squash)

- `main` HEAD saat pemeriksaan: `69a2fc9681df7290b7310a0bc338865747e8f283`
  (2026-12-21T21:43:30Z, docs-only: checkpoint CURRENT_STATE + register
  REQUIREMENT_TRACEABILITY).
- Commit operator `605dc23ee0fba5a2c2a788e8d9d41495d45f282a`
  ("Fix AUD38 fragmented and coalesced reads, preserve phase timing and
  reject repeated gate evidence IDs", 2026-12-21T13:58:20Z) terverifikasi
  **ANCESTOR dari main** (`git merge-base --is-ancestor 605dc23 69a2fc9`
  → 0).
- Integrasi via **PR #19** (head `v36/evidence-integrity` @ `605dc23`,
  base `main`; dibuat 2026-12-21T19:14:39Z, merged 19:15:56Z).
  Merge commit `b87f33bdcdca9fd7b4fb16f0e7e1b58b8c28538a` punya **dua
  parent** (`d78108a` + `605dc23`) → merge sejati, **BUKAN squash**.
- **Perbandingan isi patch** (mandat: "bandingkan isi patch bila ada
  squash"): `git diff 605dc23 69a2fc9 -- .github/workflows/ci.yml
  internal/sessioneval/gate.go internal/sessioneval/gate_test.go
  tests/differential/aud38_campaign_v35.py tests/differential/test_aud38.py`
  = **KOSONG** — kelima berkas pada main identik byte-dengan commit
  operator; tidak ada konten yang hilang/timpa.
- Branch lain: `v23/zero-relay-closure` (`efd9014`) dan
  `v35/web-engine-parity` (`73aa70e`) juga ancestor main (verifikasi
  merge-base). Tidak ada PR terbuka (19 PR, semua closed; terakhir #19).
- Tag/rilis terkini: `v1.6.0-beta.2` (2026-12-14). Tidak ada rilis baru
  dipotong — nomor mandat ≠ nomor rilis, sesuai mandat.

## 2. CI pada SHA hasil integrasi — bukti lengkap (termasuk yang GAGAL)

Run API (branch/SHA → status), diambil 2026-12-22 ~01:10Z:

| Run ID | # | event | SHA | job build-test | job scale-lab |
|---|---|---|---|---|---|
| 50906252246 | 857 | push main | 69a2fc9 | success | success |
| 50882302320 | 856 | push main | 7b66a55 | success | success |
| 50881681242 | 855 | push main | fb72c31 | success | success |
| 50880281454 | 854 | push main | bdaf1b3 | success | success |
| 50879163172 | 853 | push main | 51e1f6d | success | success |
| **50878411235** | **852** | **push main** | **b87f33b (merge SHA)** | **success** | **FAILURE** |
| 50878169785 | 851 | pull_request #19 | 605dc23 (merge-ref) | success | success |
| 50864279947 | 850 | push main | d78108a | success | success |
| 50830387635 | 849 | push main | 8888bf8 | success | success |
| 50816590893 | 848 | push v36/evidence-integrity | 605dc23 | success | success |

### Forensik kegagalan run 50878411235 (push main pada SHA merge b87f33b)

- build-test job `157043315196`: SUCCESS (19:16:04Z → 19:25:47Z).
- scale-lab job `157043315739`: **FAILURE** (19:16:19Z → 19:17:55Z).
  Log job (diunduh penuh; ekstrak laporan scale):
  - `download_baseline_mbps: 82678.12` vs `download_swarm_mbps: 65766.69`
  - `throughput_regression_pct: 20.45454545454546` (diagnostik)
  - `server_cpu_overhead_pct: 7.383491057537217` → **> 5% bound** →
    `regression_ok_le_5pct: false` → "SCALE LAB: TARGET(S) MISSED", exit 1.
  - Runner `ip-10-0-132-155`; laporan tersimpan sebagai artifact
    `17471362123` (scale-lab-report.zip).

### Interpretasi jujur (tanpa menurunkan ambang)

Kegagalan tunggal ini terjadi **bersamaan dengan run PR 50878169785 yang
berjalan pada menit-menit yang sama** (19:14–19:25) pada kelas runner
bersama, dan kode yang identik hijau pada: (a) run branch 50816590893
(605dc23), (b) run PR 50878169785 (merge-ref), (c) **lima run main
berikutnya** dalam <3 jam (50879163172 pada 51e1f6d empat menit
kemudian, lalu bdaf1b3, fb72c31, 7b66a55, dan 69a2fc9). Enam run hijau
dari pohon kode yang sama pada hari yang sama vs satu merah.

Kesimpulan: kegagalan bersifat **transient/runner-load-dependent** pada
kelas variansi yang sudah terdokumentasi (V34 §AUD-42; V35 §5: sebaran
CPU/byte overhead −3,10%..+2,40% lokal dan runner-dependent pada CI;
overhead 7,38% di luar sebaran normal = kondisi runner terbebani, bukan
perubahan kode — tree antara b87f33b dan 51e1f6d tidak mengandung
perubahan kode Go sama sekali, hanya dokumentasi).

**Catatan integritas bukti:** laporan V36 §9.1 mengutip run 50878169785 +
50816590893 sebagai "CI GREEN" tetapi **tidak mencatat run push pada SHA
merge b87f33b yang gagal** (50878411235). Bukti ini menutup celah
tersebut. Kandidat saat ini (69a2fc9) terverifikasi hijau penuh pada
50906252246; run 50878411235 tetap tercatat sebagai bagian dari sejarah
yang jujur.

## 3. Working tree

Clone `main` 69a2fc9 bersih (`git status` kosong) sebelum pekerjaan V37
dimulai; seluruh perubahan V37 bersifat aditif di atas pohon tersebut
(sesi ini: internal/sessioneval + tests/differential + ci.yml +
dokumentasi — lihat laporan V37).

## 4. Izin host

Akses host via MCP uaeg terverifikasi dari lingkungan eksekusi ini
(handshake + server_info OK pada ketiga endpoint; UAEG v1.1.6). Seluruh
operasi host sesi ini baca-saja (lihat fleet-inventory-2026-12-22.md).
