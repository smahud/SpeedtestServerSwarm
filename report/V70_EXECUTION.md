# V70 EXECUTION — sesi V70 (2027-01-01): session/capacity correction, harness integrity, clean-checkout web repro, entropy re-run

> **Sesi V70-2 (lanjutan, commit f6d95b6):** menuntaskan antrean V70-1 yang
> actionable — P0.4 kapasitas (headroom), P0.6 resilience WG (outage/restart),
> penutupan OH-5 WS-UL dengan bukti, dan re-run matriks entropy pada biner
> baru. Rincian di bagian "Sesi V70-2" di bawah.

Baseline audited: `20c101ff4cb84a68b2d286e73b1488f5b48e64a4` (operator work-plan
lock, verified == HEAD; tree clean). Kerja sesi ini pada `6308a1d` (setelah
perbaikan defect nyata, dirinci di bawah). Dokumen LOCKED
(`OPERATOR_DECISION_ADDENDUM_2027-01-01_V70_WORK_PLAN_LOCK.md`) dibaca penuh
dan dipatuhi; tidak ada perubahan pada dokumen locked/evaluator/gate.

## P0.4 — Session registry & capacity correction (SELESAI, kode)

`internal/native/sessions.go` ditulis ulang semantiknya (bukan scheduler baru):

| Koreksi | Implementasi |
|---|---|
| Control-only ≠ active payload | HI/PING/GETIP/PLOSS/UPLOAD_STATS/`/hello`//`/ping`//`/upload-stats` → `TouchControl` (terlihat untuk korelasi/GC, TIDAK dihitung) |
| Arah-spesifik | `TouchDownload`/`TouchUpload` + `ActiveDL`/`ActiveUL`; NetGauge verb DOWNLOAD/UPLOAD diklasifikasi saat dispatch; httpapi hook menjadi `(guid, kind)` |
| Completion dikenali | `dl_done`/`ul_done`/`*_interrupted` → `Done*`; lega selesai setelah `SessionDoneGrace` 15 dtk (bukan menunggu idle window); payload baru setelah done mengaktifkan kembali |
| GC periodik + bounded | sweeper 30 dtk diikat `ListenAndServe`/`Close`; `MaxTrackedSessions` 100k + evict oldest-idle |
| Idle = safety saja | window 90 dtk tetap sebagai pembersih sesi hilang, bukan definisi aktif |

Heartbeat: `MeasurementSessionsDL/UL` + attest **"msess2"** TERPISAH (field
di luar base Binder; V68 "msess" attest tidak tersentuh → mixed-version
aman; controller verify msess2 → `Member.ActiveSessionsDL/UL`; forge =
refused + counter). Bukti: `sessions_test.go` (8 kasus) +
`TestHeartbeatMeasurementSessionsAttestV2`. Suite native/control/httpapi/swarm
HIJAU (`-count=1`).

Catatan kapasitas (P0.4 kedua): laporan operator 02a2ee6 mengonfirmasi
CapacityDL/UL masih utilization-EWMA — **didokumentasikan, TIDAK diubah
sesi ini** (perubahan field telemetri memerlukan desain terpisah agar tidak
menabrak kompatibilitas mixed-version; dicatat sebagai antrean).

## P0.7 — Evidence & harness integrity (SELESAI, kode + re-run)

Entropy lab (`tests/entropy-lab/lab.py`) — SEMUA temuan audit ditutup:

1. **Run dir unik per-run** (bukti tak tercampur lintas-run); verify-*.json /
   bench.json / iface-counters.json menulis ke dir run masing-masing.
2. **Provenance**: `source_sha` + `daemon_sha256` di SETIAP run record
   (stale reuse terlihat); `run-scales.sh` rebuild bila source lebih baru.
3. **Teardown dijamin**: `try/finally` di semua exit path; kegagalan
   DIREKAM (`run_error` + traceback head) bukan dimasking.
4. **IPv6 masuk verdict** (profil dual-stack: tcp6 wajib true).
5. **Shaping readback**: netem attached diverifikasi per-interface
   (`shaping_ul/dl`) + flag `rate_applied` jujur (≥5 Gbps = unbounded,
   pacer-artifact dicatat).
6. **Counter before/after delta** + **ISP uplink counter** independen
   per grup.
7. **Fault throughput diukur**: rate_collapse → 5,03 Mbps; loss_burst →
   1,68 Mbps pada target (bukan reachability saja).

Harness web-lab (`tests/web-handoff/run-loopback.sh`) — **defect nyata
ditemukan dan difix**: stub jalan dalam wrapper `unshare -rm`; `kill $!`
membunuh wrapper saja → node yatim memegang 8443 → stub combo berikutnya
EADDRINUSE → halaman dilayani stub tua → www.log kosong → **"client exit 1"
PALSU pada combo ke-2+**. Fix: `pkill -9 -f "stub-loopback.js $out/certs"`
sebelum port-wait. (Defek ini menjelaskan mengapa repro pertama saya pada
SHA 20c101f gagal; bukti diagnosa lengkap di bawah.)

## P0.3 — Web 307 clean-checkout reproduction (SELESAI, PASS_LAB)

Fresh `git clone` → checkout `6308a1d` → build → canonical loopback lab,
browser baru (playwright 1.63: **chromium 153.0.8010.12, firefox 155.0**),
evaluator kanonis tak tersentuh:

| run | verdict | catatan |
|---|---|---|
| chromium base | **FAILED** (kontrol negatif benar) | dispatcher sendirian; node lain 0 byte |
| chromium 01 | **PASS** | 2 node DL+UL penuh (~3,8/3,4 + 3,7/3,4 GB) |
| chromium 012 | **PASS** | 3 node DL+UL penuh (~2,5-4,2 GB per node) |
| firefox base | **FAILED** (benar) | |
| firefox 01 / 012 | **PASS** | multi-node DL+UL; relay 0; atribusi ~100% |

Provenance penuh (source SHA, binary sha256, browser version) di
`report/evidence/v70/web-307-clean-repro/` (README + runs/ per kombinasi).
Kelas LAB-LOOPBACK jujur (satu mesin; bukti multi-machine tetap g3).

## P0.5/P0.6 — Entropy lab re-run + WG under entropy

Re-run matriks penuh dengan harness terkoreksi (evidence
`report/evidence/v70/entropy-lab/`, 18 run unik + s20-ctrl):

- infra 1/2/3/5/10/20/50/100: **semua PASS** (100 node = 17,4 dtk);
  total 240/240 baseline; IPv6 kini bagian verdict.
- 6 fault: deterministik semua; throughput fault terukur (P0.7 #7).
- daemon bench dua arah: fisika konsisten (loss 1-2% → ~2 Mbps ≈ Mathis).
- shared-ISP + concurrent C=5: agregat 141,15 Mbps (bit/s = byte×8/elapsed
  interval bersama) dengan spread per-klien 1,4–57,3 Mbps sesuai fisika
  node masing-masing (sintetik infrastruktur — BUKAN bukti official-client,
  sesuai P0.7).
- **WG-under-entropy**: daemon nyata + controller (consent installer →
  challenge → enroll) pada profil heterogen bershape — hasil di bagian
  s20 di bawah (menyelesaikan saat penulisan laporan).

## P0.1/P0.2 — Rekonsiliasi & native breakthrough

P0.1 klasifikasi dikonfirmasi tanpa perubahan (DSR = reference; 952 Mbps =
wire-stand-in LAB; V64 = cross-host observation). P0.2: status CLI tetap
negative-by-binary (tidak ada field alamat di jalur ukur — 02a2ee6; tidak
ada hipotesis material baru → tidak dibuka ulang sesuai locked doc §P0.2).
Jalur riset aktif yang sah = Web 307 (P0.3 di atas) + WebSocket UL (8.4 —
sockets list repro kini menunjukkan engine membuka WS ke dispatcher +
node lain: `wss://…kudus…/ws` muncul di client.json sockets; analisis
lifecycle WS = antrean lanjutan dengan bukti ini).

## Gate verdict (tidak berubah)

G1 P · G2 P · G3 **FAIL** (web 307 = PASS_LAB dua-engine clean-repro;
K2–K5 operator; CLI/UL tetap terkunci) · G4 P · G5 P (CI akan diverifikasi
pada SHA terdorong — lihat commit docs) · G6 NOT_VERIFIED. **BETA_READY NO.**

## Sisa blocker spesifik

1. K2–K5 (otorisasi produksi web-handoff) — operator.
2. CLI-native: butuh dukungan platform (field alamat) — eksternal,
   didokumentasikan; bukan blocker jalur web.
3. Mobile/desktop vantage resmi (BLOCKED_TEST_VANTAGE).
4. L3/NAT emulation (sandbox tanpa nftables/ip_forward) — perlu vantage
   otorisasi (runner siap).
5. CapacityDL/UL terpisah dari utilization — desain field telemetri (antrean).


---

## Sesi V70-2 (lanjutan sampai selesai) — P0.4 kapasitas, P0.6 resilience, OH-5

### P0.4 selesai penuh: pemisahan kapasitas dari utilisasi (f6d95b6)

Defect laporan 02a2ee6 (CapacityDL/UL = EWMA utilisasi; node idle 1 Gbps
terbaca ~0; node sibuk 20 Mbps terbaca 20) DIPERBAIKI sebagai produk:

1. **capacityTracker** menambah peak-follower per arah: high-water mark
   naik instan ke rate observasi baru, decay lambat (alpha 0.002 @
   30 dtk ≈ ingatan ber-jam) = **estimasi kapabilitas link**; 0 = belum
   pernah teramati = UNKNOWN (tak pernah difabrikasi). Load EWMA tetap
   `capacity_dl/ul` (semantik tak berubah).
2. **Heartbeat** membawa `link_capacity_dl/ul` baru DI LUAR base Binder
   (wire-compat, postur field V68); **Member** + controller mencatat
   `LinkCapacityDL/UL`.
3. **INVERSI BOBOT DIPERBAIKI**: routescheduler + steerscheduler kini
   menimbang **HEADROOM** (`NormalizeHeadroom`: estimasi − load, clamp 0,
   arah lebih lemah membatasi) — bukan load mentah (lama: node makin sibuk
   makin berat, node idle-mampu di lantai). Daemon pra-V70 (tanpa estimasi)
   jujur jatuh ke MinWeight. WeightDL/UL ter-tanda-tangan mencatat
   headroom; Note diperbarui jujur.
4. **workerqual** kaki headroom: PASS dengan nilai saat estimasi teramati
   (est−load per arah), UNKNOWN tanpa estimasi. Verdict +HeadroomMbpsDL/UL.

Test: tracker load-vs-estimate (pemisahan + tak difabrikasi) ·
NormalizeHeadroom{,DL} (urutan idle>busy, unknown/saturated=MinWeight) ·
TestQualificationHeadroomFromLinkEstimate (3 kasus) · TestRouteScheduler
diupdate ke semantik headroom (+ legacy MinWeight). Suite control/routeplan/
swarm/cmd/native HIJAU; gofmt bersih.

### P0.6 selesai: resilience WG under entropy (wg-resilience.py)

Skenario layer-2 pada lab entropy (5 node bershape, daemon f6d95b6,
evidence `entropy-lab/wg-resilience-s5-*`):

- **Controller outage**: native plane tetap MELAYANI 5/5 selama controller
  MATI (independensi — klaim produk kunci); agent mendeteksi dalam 50 dtk
  (3 heartbeat gagal) → pending.
- **Controller restart** (state dir sama → identitas + NetworkID sama):
  5/5 re-enroll dalam 30 dtk, member ID IDENTIK, tanpa duplikat.
- **Node restart** (identitas durable): refused saat mati (signature jujur),
  re-enroll sebagai member YANG SAMA (6→6, nol ID baru), final serving 5/5.

### OH-5 (WS-UL non-dispatcher) DITUTUP dengan bukti

Analisis seluruh client.json repro (enam run, dua engine): WS kedua ke
server non-terpilih (`kudus`) muncul pada SEMUA kombinasi termasuk **base
(kontrol negatif)** — dan pada base kudus **0 byte**. Kesimpulan: WS ekstra
= probe pemilihan server engine (kontrol, tanpa payload) — BUKAN jalur
distribusi UL. Falsifikasi bersih; register diperbarui; reopening condition
dicatat (engine baru dengan WS endpoint negotiation).

### Re-run matriks entropy pada biner baru (f6d95b6/686c4eaaf)

infra 1–100 SEMUA PASS ulang (evidence run dir 20270101T13*); daemon bench:
C=5 agregat **587,02 Mbps** dalam window bersama 33,5 dtk (spread per-klien
1,9–241,9 Mbps = fisika loss/RTT tiap member; rumus byte×8/interval bersama).
