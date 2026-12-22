# V37 — Matriks verifikasi lokal penuh pada kandidat hasil integrasi (22 Desember 2026)

Lingkungan: sandbox eksekusi (2 vCPU, 4 GB RAM), go1.23.12 (baris
toolchain CI), pohon kerja = `main` 69a2fc9 + perubahan sesi V37
(internal/sessioneval gate + tes, tests/differential replay, ci.yml —
**tanpa** perubahan pada internal/native / httpapi / cmd/speedtestserver
secara fungsional). CI pada SHA final push tetap gerbang otoritatif.

## 1. Matriks Go (meniru job build-test CI) — SEMUA HIJAU

| Gerbang | Hasil |
|---|---|
| gofmt -l cmd internal | bersih (setelah normalisasi gofmt pada berkas yang diedit sesi ini) |
| go build ./... | OK |
| go vet ./... | OK |
| Unit internal+cmd (`go test ./internal/... ./cmd/... -count=1`) | ok semua paket (incl. sessioneval + tes V37 baru) |
| E2E daemon suite (`go test ./tests/e2e/ -count=1`) | ok |
| Race (`go test ./internal/... ./cmd/... -race -count=1`) | ok semua paket |
| Cross-build CGO=0 linux amd64 / arm64 | OK / OK |
| Config parity (`bash tests/config/parity.sh`) | ALL PASS |
| R15 evaluator-integrity regression (`bash tests/v15/r15_regression.sh`) | ALL COUNTEREXAMPLE REJECTIONS HOLD |
| Installer/updater lab | tidak diulang lokal sesi ini (berjalan penuh di CI pada SHA final; tanpa perubahan installer sesi ini) |
| Guest worker (npm) | tidak diulang lokal sesi ini (berjalan penuh di CI pada SHA final; tanpa perubahan guest sesi ini) |
| scale-lab lokal | TIDAK DIJALANKAN lokal (sandbox 2 vCPU — kelas lingkungan yang sama dengan V27 "not reproducible"; gerbang otoritatif = job scale-lab CI pada SHA final; run #852 pada b87f33b dianalisis terpisah pada baseline-ci-verification-2026-12-22.md) |

## 2. Tes evaluator gate V37 (§6) — semua LULUS

`go test ./internal/sessioneval/ -run TestGate -count=1 -v`:

```text
--- PASS: TestGateHappyPathAllPass              (jalur-bahagia tetap lulus DENGAN logika V37 yang lebih ketat)
--- PASS: TestGate012PartialPerDirectionCoverageFails   (BARIS V37: DL 0+1 / UL 1+2 ditolak)
--- PASS: TestGateRow02CoordinatorPayloadFails          (BARIS V37: koordinator ber-payload ditolak)
--- PASS: TestGateRow02CoordinatorUndeclaredFails       (BARIS V37: koordinator tak dideklarasikan = fail-closed)
--- PASS: TestGateHostOneByteBelowFloorFails            (BARIS V37: 999.999 < 1.000.000)
--- PASS: TestGateHostSwapAfterSnapshotFails            (BARIS V37: host berubah pasca-snapshot)
--- PASS: (20 kasus negatif V35 + bundle-level; semuanya tetap LULUS)
ok  github.com/smahud/SpeedtestServerSwarm/internal/sessioneval
```

Analisis celah yang ditutup: logika kombinasi V35 memeriksa UNION
(DL ∪ UL) terhadap peran kombinasi — baris 012 dengan DL={0,1} dan
UL={1,2} memenuhi union + minimum dua-host-per-arah dan akan LULUS pada
logika lama. V37 §6 pseudocode `required ⊆ dl AND required ⊆ ul` kini
dipaksakan eksplisit (gate.go), plus `coordinator_payload_bytes == 0`
untuk baris 02 (koordinator wajib dideklarasikan; payload apa pun
termasuk sub-ambang → GAGAL). Kedua penyempurnaan juga menutup celah
minor: peran host yang hanya muncul di sisi UL kini ikut tervalidasi
(sebelumnya dilewati senyap).

## 3. Regresi replay arsip E3 (§4) — 15 ukuran potongan, semua OK

`python3 tests/differential/test_e3_replay.py` (berkas baru sesi ini;
di-wire ke CI):

```text
source=report/evidence/v35/aud38-campaign/scenarios/E3.json
ack='{"t":"u"}' samples=151 stream_bytes=5526
chunk=1      feeds=5526  records=152 first_idx=0 last_idx=150 leftover=0 OK
chunk=2      feeds=2763  records=152 first_idx=0 last_idx=150 leftover=0 OK
chunk=4      feeds=1382  records=152 first_idx=0 last_idx=150 leftover=0 OK
chunk=8      feeds=691   records=152 first_idx=0 last_idx=150 leftover=0 OK
chunk=16     feeds=346  records=152 first_idx=0 last_idx=150 leftover=0 OK
chunk=32     feeds=173  records=152 first_idx=0 last_idx=150 leftover=0 OK
chunk=64     feeds=87    records=152 first_idx=0 last_idx=150 leftover=0 OK
chunk=128    feeds=44    records=152 first_idx=0 last_idx=150 leftover=0 OK
chunk=256    feeds=22    records=152 first_idx=0 last_idx=150 leftover=0 OK
chunk=512    feeds=11    records=152 first_idx=0 last_idx=150 leftover=0 OK
chunk=1024   feeds=6     records=152 first_idx=0 last_idx=150 leftover=0 OK
chunk=2048   feeds=3     records=152 first_idx=0 last_idx=150 leftover=0 OK
chunk=4096   feeds=2     records=152 first_idx=0 last_idx=150 leftover=0 OK
chunk=8192   feeds=1     records=152 first_idx=0 last_idx=150 leftover=0 OK
chunk=None   feeds=1     records=152 first_idx=0 last_idx=150 leftover=0 OK
Ran 3 tests in 0.011s — OK
  test_151_samples_survive_every_chunk_size  (tanpa kehilangan/duplikasi; urutan & isi persis)
  test_truncated_tail_is_leftover_not_loss   (EOF + record terpotong → leftover ≠ kosong; 150 sampel utuh)
  test_first_samples_not_counted_twice        (40 posisi potong melintasi batas ack/sampel)
```

## 4. Self-test framing AUD38 (regresi V36) + NGP-12 — tetap hijau

- `python3 tests/differential/test_aud38.py` → Ran 4 tests OK
  (ACK terfragmentasi, ACK+sampel menyatu, baris menyatu, jam stream).
- `python3 tests/differential/test_ngp12_probe.py` → NGP12 PROBE
  SELF-TEST: ALL PASS (termasuk truncated tail / RST / urutan burst).

## 5. Kampanye diferensial AUD38 ULANG pada kandidat hasil integrasi (§4)

Driver: `tests/differential/aud38_campaign_v35.py`; acuan diverifikasi
driver sebelum start: sha256 `f19e5ed240dc185b…` (2.11.5.2 build
2026-06-04.1737.7d0993d) — byte-exact pin. Kandidat: `cand_native`
(internal/native) dibangun dari pohon sesi ini. Lab loopback; nol client
resmi (AUD-44). Data mentah lengkap:
[aud38-campaign/raw.json](aud38-campaign/raw.json) + per-skenario
[aud38-campaign/scenarios/](aud38-campaign/scenarios/) (mulai
2026-12-22T01:27:47Z, durasi total 171,1 s).

| Skenario | Acuan (2.11.5.2 ter-pin) | Kandidat Go | Vonis |
|---|---|---|---|
| S1 handshake | HELLO `2.11 (2.11.5) 2026-06-04.1737.7d0993d` | sama | MATCH |
| E1 idle tanpa byte | eof ~1000,2 ms, 0 sampel (dur/4) | eof ~1001,2 ms | MATCH |
| E2 cap dur 2000 | 151 sampel, eof ~15012,6 ms | 151 sampel, eof ~15000,2 ms | MATCH (~15 s cap) |
| E3 cap dur 8000 interval 50→clamp 100 | 151 sampel, eof ~15012,0 ms; i=0..150, e=i*100, b konstan 84498 | 151 sampel, eof ~15001,0 ms; b konstan 150000 | MATCH (cap & bentuk); U-16 (b absolut — deviasi terdaftar) |
| E4 atribusi terlambat t≈10 s | 51 sampel pasca-atribusi, eof ~15010 ms | 50 sampel, eof ~15000,6 ms | MATCH perilaku; U-16 |
| E5 perintah selama stream | dibuang senyap; 130 sampel; terminal **rst** | dibuang senyap; 131 sampel; terminal **eof** | MATCH semantik; **V35-obs-01 tetap** (beda kelas terminal — terdaftar, tidak diubah tanpa bukti) |
| E6 koneksi paralel | b kumulatif per-UUID lintas koneksi (134484); eof | b kumulatif; eof | MATCH perilaku; U-16 |
| D1 first-burst | swallow ~64 KiB kelas terukur (b pertama 134484) | tanpa swallow (b=200000) | U-16 terdaftar (tidak direplikasi buatan) |
| D2 UPLOAD kedua | ERROR | ERROR | MATCH |
| D3 chunk kecil | swallow kelas ~112 byte terukur | b=1100 penuh | U-16 terdaftar |

Kesimpulan kampanye ulang: perilaku kandidat hasil integrasi
MEREPRODUKSI baseline arsip V35 pada seluruh 10 skenario inti (dengan dua
deviasi yang memang terdaftar: U-16 dan V35-obs-01) — tidak ada divergensi
baru yang ditemukan pada pohon hasil integrasi V36+V37.

Catatan metode jujur: variabel `repo_sha` pada raw.json terisi
"unrecorded" (env STS_V35_SHA tidak diset saat run); kandidat dibangun
dari pohon kerja sesi ini (69a2fc9 + perubahan sessioneval/tes V37 —
internal/native tidak diubah oleh sesi ini, sehingga data-plane identik
dengan main 69a2fc9).
