# V69 EXECUTION — sesi kedelapan belas (2027-01-01): karantina lisensi, entropy lab 100-node, baseline forensik

Umbrella report V69 (FORENSIC_BASELINE + SESSION_CAPACITY_CORRECTNESS +
WIREGUARD_ENTROPY_VALIDATION + SECURITY_AND_COMPLIANCE digabung di sini;
NATIVE_CLI_DISCOVERY dan HIGH_ENTROPY_LAB ada di laporan sendiri).

**Baseline audited:** `8ac3a73ea3837d32764a16ded8f69f173ee4a720` (VERIFIED ==
HEAD, tree bersih saat mulai). Pull berikutnya membawa tepat SATU commit
operator: `02a2ee6` — laporan RE CLI 1.2.0 dari sesi operator lain (dirinci
di V69_NATIVE_CLI_DISCOVERY). Semua kerja sesi ini di atas `02a2ee6`.

## 1. §4.2 — Penutupan penelitian lisensi (quarantine)

Eksekusi penuh perintah Part 4.2:

- `tests/official-cli/lab/relay-fetch.py` → dipindah ke
  `tests/official-cli/quarantine/` + README dasar otorisasi (jangan
  dieksekusi; forensic-traceability saja).
- `run-netns.sh`: seluruh jalur LAB_RELAY dihapus; runner netns kini
  murni (default-deny, identitas lab 999001) dan melaporkan hasil
  negatif jujur LICENSE_ERROR **tanpa kontak platform**.
- `lab/configserver.py`: mode relay dihapus (serve-only).
- `lab/cli-config.json`: **clientAuthToken JWT dan licenseKey sesi hasil
  relay V68 disanitasi** (placeholder) — kredensial platform tidak
  tersimpan di repo.
- Banner supersession V69 §4.2 ditambahkan ke `V68_LICENSE_RE.md` dan
  `V68_OFFICIAL_CLIENT_RESEARCH.md`.
- **Audit data sensitif repo** (grep seluruh file terlacak): deviceId/sid/
  hid sandbox = NOL file; egress IP historis `47.57.x` (15 file evidence
  V46/V52 — IP transien cloud, bukan kredensial) dan JWT ServerTokenDev
  di evidence V47/V63/V48 (artefak sesi berizin, session-bound, expired)
  = **evidence historis, DIPERTAHANKAN** sesuai V69 §4.2 tanpa perluasan
  metode.
- Koreksi satuan (Part 14.2) diumumkan di banner: `bandwidth` CLI =
  byte/detik → angka V68 "17,9 Gbps" sebenarnya 17,9 GB/s ≈ 143 Gbit/s
  (loopback). Semua laporan sesi ini memakai bit/s = byte×8/elapsed.

## 2. Checkpoint workstream (Part 5)

| Workstream | Status sesi ini | Bukti |
|---|---|---|
| A — native CLI orchestration | **Ditutup di level biner** oleh laporan operator 02a2ee6 (tidak ada field referral; DSR = fisika jaringan) + audit meja register V46–V68 | V69_NATIVE_CLI_DISCOVERY.md |
| B — DL preservation | Referensi A (web round-robin) & B (C-3′ DSR PASS_REAL V64) tak tersentuh; C12 readback = catatan V67 tetap | §3 laporan discovery |
| C — UL | CLI UL = technical no-go routing (02a2ee6, konsisten V52/V63/V64); jalur riset UL aktif = Web 307 (K2–K5 operator) | V69_NATIVE_CLI_DISCOVERY.md |
| D — entropy lab | **IMPLEMENTED + DIJALANKAN**: 100 profil unik seeded; skala 1–100; 240/240 baseline PASS; 6 fault deterministik; control-plane enroll nyata; bench dua arah + concurrent | V69_HIGH_ENTROPY_LAB.md + evidence |
| E — web 307 integration | Tidak dikerjakan sesi ini (alokasi 15% dipakai karantina + lab); clean-checkout repro = antrean berikutnya | §5 antrean |
| F — session/capacity correctness | ActiveSessions lifecycle V68 dipertahankan; audit CapacityDL/UL (rec #4 02a2ee6) dikonfirmasi masih utilization-EWMA → dirinci di §4 | §4 |
| G — WireGuard entropy | Control-plane join + overlay terbukti dalam lab (enrolled; overlay start di semua node); pengujian entropy WG penuh = antrean | V69_HIGH_ENTROPY_LAB.md §4 |
| H — evidence/regression | Evidence lab dikomit (22 file, tersanitasi); tidak ada perubahan Go → suite tak terdampak; CI diverifikasi pada SHA terdorong | §6 |

## 3. Unit reconciliation (Part 14.2) — koreksi V68

- CLI JSON `bandwidth` = **byte/detik** (bukan bit/s): DL relay4
  17 926 053 622 B/s = 143,4 Gbit/s; UL 8 560 000 000 B/s = 68,5 Gbit/s.
  Laporan V68 menulis "Gbps" — salah satuan, dikoreksi di banner
  V68_OFFICIAL_CLIENT_RESEARCH dan di sini.
- 6633×32 MB nominal-chunk V68 = 212,26 GB vs klien 212,16 GB — untuk
  masa depan: pakai actual bytes per event (field `bytes`), bukan
  nominal×count (Part 14.2); kali ini selisih < 0,05% karena chunk penuh.

## 4. Workstream F audit singkat (bukan perubahan kode)

- `internal/native/sessions.go` (V68): registry per-UUID window 90 s,
  di-Touch semua lane; GC per-access — tanpa GC periodik mandiri;
  **bounded?** map tumbuh hanya selama UUID unik aktif dalam window;
  abuse-resistance = validUUID-gated. Catatan Part 12.2 (GC periodik,
  bound eksplisit) = pekerjaan lanjutan yang sah (belum diubah sesi ini
  — tidak ada perubahan Go dalam sesi ini sama sekali).
- CapacityDL/UL (laporan operator rec #4): masih EWMA utilization, bukan
  kapabilitas — dikonfirmasi membaca kode (laporan 02a2ee6 §6.4);
  perbaikan = kandidat commit berikutnya (field terpisah), BUKAN
  dikebut sesi ini tanpa desain (jangan over-engineering).

## 5. Regression & CI

Tidak ada perubahan kode Go pada sesi ini (semua deliverable =
tests/entropy-lab Python/bash + karantina harness + docs + evidence).
`go build ./...` bersih. CI pada SHA terdorong diverifikasi di commit
docs terakhir sesi ini.

## 6. Kejujuran status

- ENTROPY_LAB_READY: **YA** (100 unique logical profile + runner jalan).
- ENTROPY_EXECUTED: **YA** (18 run; 240 node; coverage.json) — dengan
  scope blocker jujur (NAT/routing L3/cgroup tidak teremulasi di sandbox
  ini; lihat README lab).
- CLI_NATIVE_NEGOTIATION: **negatif di level biner** (tidak ada field
  alamat di jalur ukur; DSR satu-satunya mekanisme sisi-server).
- DL_PASS_REAL / UL_PASS_REAL / WEB_INTEGRATION_READY / BETA: TIDAK
  berubah (operator-gated). G3 tetap FAIL.
