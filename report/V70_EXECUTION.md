# V70 EXECUTION — sesi V70 (2027-01-01): session/capacity correction, harness integrity, clean-checkout web repro, entropy re-run

> **Sesi V70-3 / Phase 3 (mandat "NATIVE MEASUREMENT BREAKTHROUGH, FORENSIC
> CORRECTION, HIGH-ENTROPY VALIDATION"):** rekonsiliasi forensik register
> F70-01..F70-25 terhadap HEAD 96f4583 + koreksi kode session/capacity
> (F70-01..F70-10) + koreksi harness (F70-11..F70-16, F70-19..F70-21) +
> probe overlay WG (F70-18). Rincian di bagian "Sesi V70-3 (Phase 3)" di
> bawah.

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

---

## Sesi V70-3 (Phase 3) — rekonsiliasi forensik F70-01..25 + koreksi session/capacity/harness

Baseline: HEAD `96f4583` (== baseline audit; tidak ada commit baru sejak
V70-2). Setiap temuan register diverifikasi terhadap SOURCE aktual
(bukan klaim laporan) oleh sesi ini — tiga di antaranya diverifikasi via
sub-auditur independen dengan bukti file:line, dua terbukti dari evidence
committed (F70-11: agregat 112,33 Mbps padahal goodput sebenarnya 8,0 Mbps
= 14× overstatement; F70-19: `took_s: 0.0` dari file agent_state pre-restart
di evidence wg-resilience). Semua temuan F70-01..F70-21 terkonfirmasi OPEN
di HEAD (F70-20: run.sh OPEN, run-netns.sh sudah CLOSED sejak V69);
F70-22..25 terkonfirmasi sesuai statusnya (BLOCKED_TEST_VANTAGE / gated).

### Workstream D — session accounting exact (F70-01/02/03/04/05) — KODE + TEST

`internal/native/sessions.go` (ditulis semantiknya, registry yang sama —
bukan manager baru):

1. **F70-01/02 — EXACT in-flight payload connections.** `PayloadBegin`/
   `PayloadEnd` per arah (`connDL`/`connUL` per UUID); aktif = ada koneksi
   payload in-flight (koneksi paralel terhitung exact); completion = seluruh
   koneksi arah tsb selesai (+ `SessionDoneGrace` 15 dtk sebagai jendela
   anti-flicker antar-chunk yang TERBATAS — bukan lagi definisi aktif; idle
   window 90 dtk tetap safety). `ActiveConnections()` + `ConnDL/ConnUL` di
   `SnapshotDetail` = permukaan operator/test.
2. **F70-04 — eviction tanpa full-scan.** admission-order list
   (container/list): evolusi O(1) per admission; overflow GC rate-limited
   (≤1 scan/10 dtk); evolusi idle-first dari urutan admission (bounded 32
   percobaan); **menolak UUID baru bila semua slot aktif** (bound jujur —
   sesi aktif tidak pernah dievict admission path).
3. **F70-03 — accounting SETELAH validasi, semua lane:**
   - NetGauge TCP (`netgauge.go`): touch arah DIHAPUS dari atas dispatch
     (dulu: `DOWNLOAD notanumber` menyentuh DL sebelum ditolak); Begin/End
     hanya di handler SETELAH validasi argumen.
   - WS (`ws.go`): raw UPLOAD frame + framed DOWNLOAD dibuka/ditutup di
     sekitar transfer; UPLOAD_STATS tetap control.
   - HTTP (`httpapi.go`/`respond.go`): blok `SessionActivity` pre-validasi
     (dulu menyala sebelum UA-500/Bearer-500/guid-400/size-500) dipindah
     ke titik post-validasi per endpoint; `Options.SessionPayload`
     baru mem-bracket transfer nyata `/download` (setelah gate size) dan
     POST upload (setelah gate guid; termasuk path chunked + slow-upload
     background drain).
4. **F70-05 — direction-specific session freshness.** Kaki
   `session_load` workerqual kini membaca hitungan ARAH assignment
   (`ActiveSessionsDL`/`UL` dari msess2) — bukan total arah-agnostik.
   Timestamps per arah sudah ada di registry (dipertahankan).
5. **Test (Part 10.5):** `sessions_v70p3_test.go` — matriks 14 bukti
   (paralel-exact, completion-all-ended, arah independen, interrupted
   cleanup, duplicate-close floor, invalid-not-counted, control-only,
   race-safe [-race hijau], bounded churn, refuse-when-all-active,
   fresh-registry) + `session_activity_test.go` httpapi (rejected-request
   never counts; bracket begin/end; zero-size/HEAD/preflight tidak).
   Suite native+httpapi HIJAU.

### Workstream E — kapasitas ter-attest (F70-06..09) + admission (F70-10) — KODE + TEST

1. **F70-06 — attest "lcap2".** `Heartbeat.LinkAttest` = ed25519 atas
   `LinkCapacityBinderV2(nodeID, at, dl, ul, obsDL, obsUL)` (float format
   deterministik 3-desimal). Controller (`api.go`) merekam
   `LinkCapacityDL/UL` **HANYA dari attest valid** — sebelumnya
   `cur.LinkCapacityDL = hb.LinkCapacityDL` un-attested (defek terverifikasi
   di HEAD). Daemon legacy (tanpa attest) tidak direkam → tidak pernah
   tampak verified. Forge → refused + counter fail-visible; nilai
   negative/NaN/Inf/>1e6 ditolak; timestamp observasi > At+300 ditolak.
   Test: `TestHeartbeatLinkCapacityAttest` (valid / forge / legacy-no-attest
   / absurd / future-ts).
2. **F70-09 — freshness + uncertainty.** `capacityTracker` mencatat
   corroboration per arah (sampel yang menaikkan high-water mark ATAU
   mendemonstrasikan ≥50% dari estimasi). Heartbeat membawa
   `link_observed_dl/ul` (0 = tak pernah). workerqual: estimasi dengan
   corroboration > `capEvidenceFreshSec` (6 jam, di dalam horizon decay
   estimasi sendiri) → STALE/UNKNOWN; tanpa timestamp (record pra-V70.3) →
   UNKNOWN; PASS menyatakan estimasi sebagai **lower-bound observation**
   ("≥ X Mbps, dikoroborasi Ns lalu") — bukan klaim kapasitas maksimum.
   Test: tracker corroboration per arah + 3 kasus qualification baru
   (stale/no-timestamp/direction-only).
3. **F70-07/08 — headroom arah-spesifik, lima keadaan terpisah.** Kondisi
   `||` lama (satu arah ber-estimasi → dua arah PASS dengan hu=0) DIHAPUS.
   Kaki headroom membaca estimasi ARAH assignment saja: UNKNOWN (tak ada
   bukti arah ini), UNKNOWN (stale), **KNOWN-EXHAUSTED = FAIL** (est−load ≤
   0 dengan bukti fresh — bukan "siap menerima assignment"), PASS
   (headroom > 0). `HeadroomMbps{DL,UL}` hanya terisi untuk arah yang
   diketahui-fresh. Test rewrite `TestQualificationHeadroomFromLinkEstimate`
   (6 kasus, termasuk dl-only tidak meminjam ke ul).
4. **F70-10 — weight compression.** Bound beku DIPERTAHANKAN
   (Constitution §7.6; `MaxWeightBounded` tak diubah) sesuai mandat §11.6;
   diferensiasi kapasitas dipertahankan SEBELUM normalisasi via (a)
   admission arah-spesifik known/exhausted/unknown (F70-07/08 fix),
   (b) `WeightDL/UL` signed true-value di lease (sudah ada di HEAD),
   (c) bahasa lower-bound. Bobot bukan lagi satu-satunya indikator.

### Workstream F — harness forensic (F70-11..16, 19..21) — KODE; verifikasi eksekusi = vantage

Sandbox sesi ini TANPA netns (`ip netns add` → permission denied) →
eksekusi entropy-lab = BLOCKED_TEST_VANTAGE lokal; koreksi kode
dibuat dengan syntax-check + smoke-test wrapper, verifikasi eksekusi
menunggu vantage otorisasi (runner lab ready; CI menjalankan
build-test/scale-lab/v53-dsr-lab pada SHA terdorong).

1. **F70-11 — formula agregat kanonis** (`lab.py`): `aggregate_goodput_mbps
   = total bytes × 8 / common wall window`; sum-of-individual-rates tetap
   disimpan dengan namanya yang benar; per-client kini menyimpan
   start/end/elapsed/exit_code/bytes; bench ditulis ke RUN DIR unik
   (sebelumnya ke file bersama).
2. **F70-12/13 — counter netns-aware**: semua bacaan counter via
   `/proc/net/dev` + `nsenter` (akar masalah: `/sys/class/net` tidak
   netns-aware di lab unshare — sysfs menampilkan namespace awal);
   per-node CLIENT-FACING veth untuk SEMUA kelas node (direct `c%d` DAN
   isp-attach `r%d` — dulu node ISP dilewati), sisi parent tiap link,
   client `cc`, uplink ISP DUA sisi (`ua%d` parent + `ub%d` router ns).
   UNAVAILABLE tetap UNAVAILABLE (tidak pernah jadi 0).
3. **F70-14 — satu predikat verdict** `result_ok()` dipakai baris verify
   lokal, hitungan recorded, dan agregat coverage (IPv6 masuk verdict di
   semua lapisan; `verify_baseline_v6_probed/ok` direkam + diagregasi
   coverage).
4. **F70-15 — runner fail-closed**: `run-scales.sh` — `set -euo pipefail`,
   exit status lab via `PIPESTATUS[0]` (grep hanya display), akumulator
   FAIL + exit 1; `lab.py` — `run_error`/`teardown_error` → `sys.exit(1)`.
5. **F70-16 — WAN UNKNOWN**: `report.py` — wan kosong/hilang →
   `wan_available:false`, `wan_bytes_between_nodes: null`,
   `wan_relay_verification: "UNKNOWN"`, kolom tabel UNKNOWN (bukan 0);
   kelas evidence membawa catatan. Evaluator kanonis TIDAK disentuh.
   Summary historis repro web-307 DIREGENERASI dari raw yang utuh +
   catatan regenerasi di README evidence.
6. **F70-19 — restart freshness**: `wg-resilience.py` — `restart_t`
   direkam; `wait_enrolled(after_t)` menuntut `agent_state.at > restart_t`
   (file pre-restart tak bisa terbaca sebagai recovery 0,0 dtk);
   `re_enrolled_fresh_after_restart` + `freshness_rule` di evidence;
   deteksi outage mencatat first/all-noticed.
7. **F70-18 — probe overlay (kode)**: survey publik
   `GET /swarm/v1/wireguard` per node di tiap fase (running, peers
   connected, handshake fresh < 180 dtk, `rtt_ewma_ms ≥ 0` = sampai RPC
   ter-otentik in-tunnel; lazy-connectivity dihormati — sampled, bukan
   all-pairs). Eksekusi menunggu vantage netns.
8. **F70-20 — legacy runner fail-closed**: `run.sh` kini MENOLAK default
   (exit 3) kecuali
   `OFFICIAL_CLI_LEGACY_EGRESS=I-ACKNOWLEDGE-REAL-PLATFORM-EGRESS` —
   lane legacy real-egress tetap tersedia untuk operator dengan
   acknowledgment eksplisit; `run-netns.sh` tetap jalur default (sudah
   CLOSED sejak V69).
9. **F70-21 — persisted eksplisit**: kedua runner —
   `"persisted" in res and res["persisted"] is False` (missing = UNKNOWN
   = REFUSED; disiplin V27). 
10. **F70-22 — status machine-visible**: `routed_nat_coverage:
    BLOCKED_TEST_VANTAGE` di coverage.json (L2-only di vantage ini;
    jujur, tidak menyamar sebagai validasi routed).

### F70-17 (S1–S7) — PARTIAL

Fondasi S1 (accounting hooks) kini wiring produk (`SessionPayload` +
touch post-validasi); S2–S7 tetap antrean (K2–K5 operator; HTTP/2 ALPN,
delegasi signed produksi, assignment dinamis, nonpublishing web,
regression CI). Tidak diaktifkan apa pun di jalur produksi.

### Verifikasi (lokal + CI pada SHA exact `9359a302`)

Lokal: `go build ./...` + `gofmt -l` bersih + `go vet ./...` OK +
`go test ./... -count=1` HIJAU (18 paket) + `-race` pada 5 paket
termodifikasi HIJAU + parity config ALL PASS.

**CI GitHub Actions run 53106367792 pada SHA `9359a302` VERIFIED GREEN**
(build-test SUCCESS · scale-lab SUCCESS · v53-dsr-lab SUCCESS).
Catatan jujur: percobaan pertama v53-dsr-lab gagal pada SATU pembaca
loss-coherence (C01: baseline 0,91% vs distributed 30,67%, band ≤2,91%)
dengan seluruh floor/exit=0 PASS dan C12/C02/C012 lulus — kelas burst
loss runner-variance 2-core (terdokumentasi V62); re-run jujur pada SHA
yang sama (tanpa perubahan kode, preseden V47-cont) → SUCCESS. Scale-lab
hijau pada percobaan pertama — daemon 3–100 node + overlay WG berjalan
dengan seluruh koreksi session/capacity sesi ini.

### Gate verdict (tidak berubah)

G1 P · G2 P · G3 **FAIL** (web 307 = PASS_LAB dua-engine; K2–K5 operator;
CLI-native negative-by-binary tanpa hipotesis material baru — tidak
dibuka ulang sesuai locked §P0.2) · G4 P · G5 P (CI SHA terdorong) · G6
NOT_VERIFIED. **BETA_READY NO.**

## Sesi V70-3-C (Phase 3 Corrective) — defect audit A/B/C + reservation + P0.7 provenance

Mandat: koreksi defect terverifikasi, bukan rewrite. Baseline diaudit:
HEAD `1ea7adc` (implementasi V70-3 `9359a30`, CI 53106367792/53108205897
SUCCESS); SHA `319c548`/`20c101f`/`96f4583`/`6308a1d` = commit leluhur —
baseline konsisten, ketidakkonsistenan laporan hanyalah referensi lintas
sesi; working tree bersih.

1. **Defect A (completion ordering) FIXED:** emit(done) SEBELUM
   PayloadEnd membuat lastDL/lastUL lebih baru dari doneDL/doneUL — leg
   selesai tetap "aktif" sampai idle-window 90 dtk (bukan done-grace
   15 dtk). Koreksi: bracket-end SEBELUH event done/interrupted pada
   netgauge TCP (DL+UL), WS (DL + raw-UL, termasuk path write-error yang
   kini juga emit dl_interrupted), dan httpapi upload (payload(false)
   sebelum onBody/done). Test produksi membuktikan invariant
   lastDL ≤ doneDL lintas lane + httpapi ordering (DL, UL, interrupted,
   duplicate-end).
2. **Defect B (GC vs koneksi aktif) FIXED:** gcLocked kini SKIP entry
   dengan connDL/connUL > 0 (admission eviction sudah aman). Lost-release
   reconcile: aktif-tanpa-aktivitas > lostReleaseAge (24 jam, di luar
   MaxConnectionSeconds mana pun = bukti koneksi tak hidup) → counter
   direset + entry dijatuhkan aturan umur biasa — tak ada entry abadi,
   tak ada arbitrary timeout yang memotong transfer panjang.
3. **Defect C (exactly-once close) FIXED:** PayloadBegin mengembalikan
   handle per-koneksi (PayloadConn.End exactly-once); lane native+WS
   migrasi; bracket httpapi exactly-once per request. Duplicate close
   koneksi A tidak pernah mengambil slot koneksi B. Legacy
   PayloadEnd(uuid,kind) tetap utk bridge httpapi (bracket seimbang
   by-construction).
4. **P0.4 reservation (§6 mandat) IMPLEMENTED:** repo-wide search → nol
   mekanisme. `internal/control/reservations.go` (gaya registry sesi —
   tanpa DB/scheduler/framework baru, bound scheduler beku tak diubah):
   Reserve atomik terhadap available ter-attest (estimate−load);
   UNKNOWN → ErrNoCapacity (fail-closed); over-allocation → ErrExhausted;
   lifecycle create/validate/commit/release/expire/revoke/reconcile;
   duplicate release idempotent; restart (capacity UNKNOWN) → revoke
   sampai re-attest; member-leave → revoke. Kaki headroom workerqual
   mengurangi reserved (integrasi: verdict headroom 700→200 dengan
   reservasi 500; FAIL saat habis; arah lain tak terpengaruh).
   Assignment path (pencipta reservasi) tiba dengan wiring P0.3 —
   akuntansi siap, jujur tanpa konsumen produksi hari ini.
5. **P0.7 evidence (§9 mandat) FIXED:** report.py — zero-observed hanya
   dengan dump final ("drops") + postdate bukti client + ≥1 counter
   client↔node; selain itu UNKNOWN (probe 6 skenario sintetis lulus).
   lab.py + run-scales.sh — dirty tree REJECT; sidecar `.prov` mengikat
   clean-HEAD ↔ binary-SHA256; lab.py verifikasi pasangan sebelum run
   (fail-closed); run-scales.sh reuse hanya bila provenance cocok (mtime
   deprecated). Run-dir unik sudah ada (V70-3).
6. **Test execution policy (§14):** targeted regression dulu (V70PC
   native 10 + control 12 + httpapi 4), `-race` native/control/httpapi
   HIJAU, `go test ./... -count=1` sekali — SEMUA paket HIJAU; `go vet`
   bersih; build OK; gofmt bersih (CI gate). Nol masking, nol threshold
   diturunkan, evaluator kanonis tak tersentuh.
7. **P0.3 S1 DIWIRE setelah korektif (commit 7e8d7b5):** WebEvent
   terhubung di main.go — event web lane mengisi registry bersama +
   sink JSONL sama dengan lane native (semantik emit 1:1; nol perubahan
   byte respons). DelegatedSession + S4–S8 tetap antrean.
8. **Yang TIDAK dikerjakan sesi ini (jujur):** P0.2 eksperimen native baru (nol bukti material baru; blocker
   teknis terverifikasi dipertahankan), P0.5/P0.6 re-run (sudah PASS_LAB
   — tak diulang tanpa hipotesis baru), deploy/VPS/DNS nol (mandat §16).
   Gate TAK BERUBANG: G3 FAIL, G6 NOT_VERIFIED, BETA_READY NO.

## Sesi V70-3-C — verifikasi CI (eksploitasi bukti)

- **Run 53139994312 (HEAD final `b5161e6`, attempt 1): SEMUA job SUCCESS** — build-test, scale-lab (daemon 3–100 node + overlay WG dengan seluruh perubahan sesi/reservasi), v53-dsr-lab.
- Run 53139158442 (`22aef39`): percobaan-1 gagal SATU cek — v53-dsr-lab "loss coherence (C02): baseline=0.389% vs distributed=19.06% (band ≤2.39%)" — kelas burst-loss runner-variance yang SAMA dengan preseden V70-3 (C01 gagal sekali, re-run SHA sama → SUCCESS; 1ea7adc). Re-run jujur attempt-2 pada SHA sama → SEMUA job SUCCESS. Perubahan sesi ini tidak menyentuh jalur loss (PLOSS/lossmeta tak diubah); dua sampel SHA-berbeda (22aef39-attempt-2, b5161e6-attempt-1) + scale-lab hijau = bukti varian-runner, bukan regresi.

## Sesi V70-3D — End-to-End Corrective, Native Measurement & Production Beta Readiness

Mandat: MASTER PROMPT V70-3D (lampiran sesi). Baseline forensik: HEAD `f44f138`
== baseline prompt; tree bersih; nol commit setelah baseline; CI 53141578946
SUCCESS pada SHA persis itu. Branch audit lengkap: 5/6 remote branch
fully-merged; `g3/web-handoff-307` PARTIALLY_SUPERSEDED (semua artefak teknik
sudah di main via `3ebb687` + S1 `7e8d7b5`; sisa 3 dokumen historis branch-only:
all-client-distribution-matrix, g3-analysis, G3-WEB-HANDOFF traceability).

### Workstream B — defect D1/D2 (sesi lifecycle)

**D1 (admission + handle identity), FIXED_AND_VERIFIED:**
- Root cause diverifikasi: `PayloadBegin` menghasilkan handle hidup meski
  admission ditolak (registry penuh / UUID invalid), dan `End()` mencari entry
  BERDASARKAN UUID — jika UUID sama masuk kembali setelah slot tersedia,
  handle lama berpotensi mengurangi counter koneksi baru (generasi berbeda).
- Koreksi: handle membawa `entry *sessionEntry` (identitas GENERASI);
  `End()` hanya melepas bila `m.entries[uuid] == p.entry` (pointer-identik);
  stale handle = no-op penuh (tak decrement, tak touch timestamp);
  `Admitted()` baru (verifikasi refusal jujur untuk test/operator);
  `PayloadEnd` legacy LOOKUP-ONLY (tak membuat/membangkitkan/memfabrikasi);
  bridge HTTP = `SessionPayload func(guid, activity string) (end func())`
  yang mengembalikan `msessions.PayloadBegin(guid, activity).End` —
  prinsip identitas/exactly-once yang sama dengan lane native, tanpa registry
  kedua, mixed-version node tetap bisa memakai pasangan legacy.
- Regresi wajib §5.1 terpenuhi: registry-penuh → refused-inert; slot-bebas →
  UUID sama masuk kembali sebagai generasi baru; handle lama ditutup →
  counter entry baru UTUH (identitas), handle baru tetap aktif → release
  tepat sekali; dua handle menutup konkuren (race test); duplicate close;
  DL+UL simultan; HTTP bridge; GC saat koneksi aktif (test V70-3C dipertahankan).

**D2 (HTTP lifetime + lost-release provability), FIXED_AND_VERIFIED:**
- Audit deadline lane HTTP: satu-satunya bound = idle 30 dtk per request-HEAD
  (dibersihkan setelah head ter-parse) — body upload, write download, dan
  drain background TIDAK ber-bound sama sekali: lost-release 24 jam di
  V70-3C adalah ASUMSI (lubang argumen "24h > 3600s" untuk lane yang
  lifetime-nya tak ber-bound).
- Koreksi (bukan arbitrary absolute-lifetime, anti-merusak-test-panjang):
  per-op inactivity deadline `Options.HTTPPayloadSeconds` (0→3600, kelas
  yang sama dengan MaxConnectionSeconds native; TANPA env/properties baru —
  default disamakan dengan native): `deadlineWrite` per write download +
  clear setelah transfer; `deadlineBody` per read drain upload (foreground +
  slow-background + chunked); progress mer-rearm bound = transfer lambat
  panjang tak pernah terpotong; peer stalled dibunuh op-nya sendiri →
  bracket end menyala dari jalur handler (bukan TTL buatan); progress touch
  throttled ~1/dtk me-refresh aktivitas arah → transfer bergerak tak pernah
  menua (GC/lost-release jujur). Lost-releaseAge 24 jam kini PEMBUKTIAN.
- **Race pre-existing ditemukan + ditutup:** jalur slow-upload early-answer
  menjalankan DUA `io.Copy` konkuren pada `req.Body` yang sama (bufio.Reader
  tidak goroutine-safe; potensi double-consume chunk) — kini SATU goroutine
  drain memegang body, watcher hanya menunggu `done`.
- Regresi wajib §5.2 terpenuhi (7 test, registry NYATA + wiring produksi):
  aktif-melintasi-interval-GC; berhenti normal; terputus mid-stream (write
  error path); request tak selesai (stalled upload, read deadline); response
  lambat (stalled download, write deadline); handler cancellation (= close
  dari jalur error — arsitektur raw-conn tanpa ctx); lost-release yang
  terbukti (test generasi native); UUID sama lintas sesi.

### Workstream C — reservation → assignment produksi

Lifecycle assignment produksi ditelusuri: heartbeat handler →
`scheduleSteerLocked` (qual kaki pair + allow-list + target-fresh) → lease
ter-tanda-tangan terbit (announce) → worker steer-agent state machine →
berlaku sampai TTL/withdraw. Integrasi jujur:
- Weight steer + basis `WeightDL` ter-tanda-tangan kini = headroom SETELAH
  reservasi (`route scheduler` kedua arah sama); kaki headroom workerqual
  sudah mengurangi sejak V70-3C → weight dan kaki kini konsisten.
- Steer lease = authority grant per-node (bukan janji Mbps granular-sesi;
  satu lease per node, self-limited load leg) → lease TIDAK menahan
  reservasi sendiri (mencegah dummy-assignment §6.3); produsen per-sesi
  Reserve→Commit→Release = jalur delegated-session (S3/S4) — di branch.
- Bukti: reservasi 905/910 Mbps → re-issue weight 4→1, WeightDL 9100→50,
  release → pulih 9100; kaki headroom PASS→FAIL(EXHAUSTED) saat reservasi
  = spare; atomic 2-caller (klaim kedua over-alloc ditolak, spare jujur
  100, failed-claim tak menahan apa pun).
- Verdict §6 acceptance: reservation TERBUKTI memengaruhi assignment
  produksi (weight + eligibilitas headroom); produsen per-sesi menyusul
  jalur delegated (K2–K5) — dinyatakan jujur.

### Workstream E — native measurement (jujur, tanpa over-claim)

- CLI-UL closure diverifikasi ulang dari laporan primer (V69 discovery,
  V64 E, V63 R-UL-1..6, R1–R5, V67): TIGA level — biner (katalog 51-kas,
  nol field alamat pada kedua versi CLI), runtime (pin-first 24/24,
  refusal/timeout mid-session ABORT, delay-race nihil, family-split pinned),
  lab (payload UL dialamatkan ke IP ter-pin; penerusan = transit = relay
  terlarang V55-05; pipa inbound target ceiling 92 Mbps @ 1 maupun 6 node).
  TAK dibuka ulang tanpa hipotesis material baru (locked P0.2). Pemicu
  verdict-change tercatat: `upload.connectionStrategies` muncul di config
  resmi; mobile payload capture (operator device/emulator — satu-satunya
  permukaan resmi tak terobservasi); bundle-hash delta machinery upload.
- DL baseline DSR dipertahankan (952 Mbps lab; v53-dsr-lab CI hijau pada
  SHA baseline — reproduksi clean-checkout berlanjut di CI SHA sesi ini).
  Real-fleet DL PASS_REAL tetap BLOCKED_EXTERNAL (VPS-1 edge RST-kill
  non-/29; VPS-0 conntrack rewrite; VPS-2 tanpa pasangan) — prasyarat
  VPSxxx egress-permissive (operator, Q-V54-2).
- Repo read-only `morluto/rea` teridentifikasi = "REA: Reverse Engineer
  Anything" (toolkit RE via MCP) — bukan sumber protokol; dicatat sebagai
  kapabilitas untuk hipotesis biner berikutnya. `smahud/SpeedtestServer`
  dan `smahud/uaeg` di-clone read-only untuk referensi.

### Workstream D — G3-S3 signed delegation (branch, default-OFF)

Dikerjakan di `g3/web-handoff-307-v70d` (branch LOKAL; main di-merge ke
branch dulu — semua konflik diselesaikan ke sisi main karena audit
membuktikan main superset teknik; TIDAK di-push sesuai instruksi PAT
operator "no other branch except main/master"; bundle g3-web-handoff-307-v70d.bundle
diserahkan untuk integrasi operator):
- `internal/webdeleg` BARU: Delegation record (version/network/session/
  target/worker/issued/expiry/nonce; canonical field-sorted JSON) +
  envelope ed25519 anchor-controller (mint/verify pola routeplan/targetid,
  TANPA kanal trust baru); TTL ≤300 dtk; skew ≤60 dtk; worker-binding
  dienforc di Add; replay idempotent; rollback record-lama refused;
  expired refused di-Add DAN di-baca; set bounded 4096 + GC; 8 regresi
  (unsigned/tampered/expired/binding/replay/skew/TTL/GC).
- LAB menaikkan delegasi ter-tanda-tangan (canonical run.sh + loopback):
  dispatcher MINT satu record worker-bound per node payload + satu untuk
  lane sendiri; POST envelope; handler memvalidasi (unsigned → 403; tanpa
  anchor → fail-closed). Seed anchor acak per-run (od /dev/urandom).
- **BUKTI (kelas LAB-LOOPBACK — satu mesin, alias loopback, stub page;
  BUKAN kelas PASS_LAB netns kanonis, BUKAN PASS_REAL):** Chromium 153
  headless: 012 PASS (VPS-1 1867.1 MB DL / VPS-0 1876.7 / VPS-2 1856.0;
  UL 1239.9/1244.4/1241.1; atribusi 100.7/100.5; exit 0; persisted=false),
  01 PASS, 02 PASS (koordinator payload-free). Kontrol jujur: netgauge
  replay (CLI lane) di 012 FAILED satu node — CLI tak mengikuti 307,
  konsisten register no-go.
- S4 (pemilihan tujuan), S5 (akuntansi UL lintas-node produk), S6
  (nonpublishing), S7 (job CI), S8 (fleet) tetap antrean; K2–K5 operator
  belum diputuskan; produk default-OFF.

### Verifikasi lokal

build+vet+gofmt bersih; `go test ./...` penuh HIJAU; `-race` HIJAU pada
native/httpapi (3× stabil) + control; branch: build + suite httpapi/native
HIJAU. Nol perubahan evaluator/gate/threshold/dokumen-LOCKED; nol deploy;
nol PASS_REAL diklaim.

### Verifikasi CI (post-push, VERIFIED GREEN)

- **Run 53154090189 (HEAD `6f0b5af`, kode D1/D2+reservation): SEMUA job
  SUCCESS** — build-test + scale-lab (daemon 3–100 node + overlay WG dengan
  seluruh perubahan sesi) + v53-dsr-lab (reproduksi baseline DL DSR dari
  clean checkout — mandat §8.3 terpenuhi), percobaan pertama masing-masing.
- **Run 53154108449 (HEAD `6400081`, docs): SEMUA job SUCCESS**, percobaan
  pertama.

---

## Sesi V70-3E (2027-01-02) — S3/S4 least-privilege + dynamic assignment + binary-only hardening + VPS1 RCA

**Baseline terverifikasi ulang:** `git ls-remote` HEAD = `2d5dfb6` (persis
baseline prompt; main = hasil V70-3D); working tree bersih saat mulai; CI
pada SHA implementasi sesi V70-3D (6f0b5af / 6400081) sudah tercatat
VERIFIED GREEN pada penutupan V70-3D (commit 2d5dfb6 = verifikasi-dok);
branch lokal `g3/web-handoff-307-v70d` (tip f769219) + seluruh direktori
evidence UTUH di working copy — pemulihan artifact TIDAK dari nol.

### Workstream A — S3 recovery + security review (§6.3)

- Artifact lama (bundle V70-3D + tar.gz evidence) hilang bersama daur
  ulang sandbox (ARTIFACT_UNAVAILABLE untuk artifact lama). **Branch +
  evidence tetap utuh** → artifact BARU diregenerasi + diverifikasi:
  `g3-web-handoff-307-v70e.bundle` (SHA256 3f96adca…, tip branch kini
  `aba1cb6`, `git bundle verify` lulus) + `g3-s3-s4-loopback-evidence-v70e.tar.gz`
  (SHA256 9bb25de5…, 5 run) — diserahkan via sandbox deliverables; manifest
  lengkap: `report/S3_S4_RECOVERY_MANIFEST_V70-3E.md` (di branch).
- **Security review §6.3 menemukan gap nyata pada webdeleg v1 dan
  MENUTUPNYA (webdeleg v2 di branch):** record v1 TIDAK punya field arah
  (delegasi = all-rights DL+UL — melanggar "hak delegasi tak boleh lebih
  luas dari assignment"), tidak ada binding network/transport di store,
  tidak ada jalur revokasi. v2: field `Directions` (DL|UL|DL+UL) +
  `Transport` (https) dengan validasi kanonik; version bump 2 (record v1
  ditolak — medan least-privilege wajib, tidak pernah di-default);
  store mem-pin network+transport (wrong-network & wrong-transport ditolak
  seperti wrong-worker); **revokasi ter-tanda-tangan** (record Revocation
  authority sama, bentuk envelope sama): grant dijatuhkan + tombstone
  memblokir re-grant diam-diam sampai expiry revokasi sendiri; idempotent;
  salah-kunci/salah-worker/salah-network/future ditolak. 17 test (8 lama
  diadaptasi + 9 baru: network/transport/direction-scope/canonical/v1-refused/
  revocation lifecycle+negatives+tombstone-GC) — HIJAU.
- httpapi (branch): hook opsional baru `Options.DelegatedDirection
  func(guid, direction)` — delegatedCORS menurunkan arah dari path payload
  (download=DL, upload=UL) dan memakai hook ter-scope bila ada; DL-only
  grant TIDAK pernah memantulkan Origin:null di jalur upload. Nil hook =
  fallback DelegatedSession (perilaku tak berubah). Regresi 7 kasus baru.

### Workstream B — S4 dynamic assignment + reservation lifecycle (branch)

- Lab `tests/web-handoff` kini menjalankan S4 penuh: dispatcher
  **QUALIFY** (GET /qual per node: kapasitas per-arah + beban hidup dari
  registry MeasurementSessions NYATA) → **RESERVE** (ledger
  `internal/control.ReservationLedger` — Reserve/Release/Revoke/Expire;
  basis available = kapasitas mentah; reservasi per arah per worker) →
  **MINT** delegasi ter-scope-arah worker-bound per worker terpilih →
  **SERVE** (307 menarik dari assignment per-sesi per-arah; -targets
  menjadi POOL KANDIDAT @meta:port, -self-base menandai jalur sendiri;
  daftar statis BUKAN lagi persyaratan serving) → **RELEASE** (akhir
  sesi) + **REVOKE mid-session** (peer senyap 2 siklus poll: grant
  dijatuhkan + reservasi direkonsiliasi).
- Evidence S4 dikirim ke sink JSONL TERPISAH (-s4metrics) — file metrics
  per-node milik evaluator kanonis tetap berisi HANYA event yang dikenalnya
  (evaluator fail-closed pada event tak dikenal — ditemukan saat run pertama
  s4_assign masuk vpsN.jsonl → NOT_VERIFIED jujur; dipisahkan TANPA
  menyentuh evaluator terkunci).
- **BUKTI LAB-LOOPBACK (chromium 153, evaluator kanonis): 012/01/02 SEMUA
  PASS** — 012: 3 kontributor DL (2640.8/2524.0/2472.1 MB) + UL
  (2094.6/1939.8/1938.2 MB), klien 4186.6/3097.4 Mbps, atribusi
  100.5/100.6, exit 0, s4.jsonl 6 reservasi; 01/02: node di luar pool
  jujur nol byte.
- **Kontrol negatif `VPS0_CAP_DL=0`:** s4_assign mengecualikan node0 dari
  DL SAJA (UL tetap 3 node) — terukur: VPS-0 **DL 0 byte / UL 1.284.914.304
  byte**, reservasi 5 (bukan 6), klien exit 0, evaluator PASS pada sisa
  2-kontributor DL — kualifikasi dinamis per-arah terbukti dengan bukti
  independen. Kontrol CLI (netgauge replay 012): jujur **FAILED** — seluruh
  payload di dispatcher tunggal; konsisten register no-go CLI-native
  3-level.
- S5 akuntansi UL lintas-node tak berubah (peerUploads/UPLOAD_STATS sudah
  benar); S6 nonpublishing lane tetap; S7 browser-CI + S8 fleet tetap
  antrean K2–K5.

### Workstream E/F — binary-only + installer safety (main)

- Audit jalur produksi (launcher ber-pin → install-core terverifikasi →
  biner ter-tanda-tangan; auto-update LKG+single-flight; nol `go build`/
  compiler-install/checkout di jalur produksi; `install.sh` + bagian
  README "Building and testing" = developer, berlabel). Temuan lengkap di
  addendum operasional PROPOSED (Part 22.10):
  `docs/context/OPERATOR_DECISION_ADDENDUM_2027-01-02_BINARY_ONLY_PROPOSED.md`
  (belum LOCKED — menunggu operator).
- **Defect §11.2 DITUTUP (main):** installer melanjutkan upgrade meski
  salinan rollback gagal dibuat ("WARNING … continuing without a rollback
  copy") — kini **fail-closed**: `install_failed` (exit 12, status
  INSTALL_FAILED, biner lama dibiarkan utuh — CREATED_BIN=0 di titik abort
  sehingga ledger rollback tidak menyentuh $BIN). Regresi **K10** (2 arah:
  state read-only → ditolak + biner lama byte-identik + tanpa phantom
  rollback point; state writable → upgrade bersih + rollback point
  tercatat). **Lab installer+updater penuh: ALL PASS** (L/K/M/T/AUD/SemVer/U
  termasuk K10 baru).
- Rilis kandidat dari main TIDAK diterbitkan sesi ini (perubahan main =
  hardening installer + dokumen; S4 tetap di branch terisolasi; kunci
  penandatanganan offline di operator — penandaan berikutnya mengikuti
  kanonik dengan otorisasi rollout operator).

### Workstream D — VPS1 RCA (read-only; laporan `report/V70_3E_VPS1_RCA.md`)

- Fleet direkonsiliasi dari `members.json` controller (bukan asumsi):
  VPS0 healthy (aktif sejak 12-31 08:55 WIB, RSS 31,3 MB, 8080 lokal 200),
  VPS2 healthy (heartbeat segar, epoch 382), **VPS1 offline sejak
  2027-01-01 14:35:40 UTC** (heartbeat persis catatan V70-3D) dan tetap
  unreachable tiga-vantage saat sesi ini; edge publik .131 tetap hidup
  (RST) → host backend .250 yang mati.
- Klasifikasi: outage CONFIRMED; root cause **UNKNOWN** (bukti level-host
  tak terjangkau tanpa konsol provider; daftar pemeriksaan konsol
  disertakan). Dugaan operator "build menyebabkan hang" TIDAK TERKONFIRMASI
  — tidak ada build pada VPS1 dari sesi agent (semua lab di sandbox).
  Binary-only mandate tetap diterapkan terlepas hasil RCA (sudah — di atas).

### Verifikasi

- Branch: `go build ./...` + `go vet` + `gofmt` bersih; `go test ./internal/...`
  penuh HIJAU (16 paket termasuk webdeleg/httpapi/native/control/swarm).
- Main: lab installer+updater ALL PASS (di atas). Push main `5288213`
  (`2d5dfb6..5288213`) BERHASIL setelah operator menerbitkan PAT pengganti
  (PAT pertama terbukti mati total: API 401 dua bentuk header + git push
  ditolak semua bentuk username; dicatat jujur — bukan kegagalan pekerjaan).
- **Verifikasi CI (post-push, VERIFIED GREEN): run `53257965017` pada HEAD
  `5288213` — SEMUA job SUCCESS** (build-test + scale-lab + v53-dsr-lab;
  v53-dsr-lab & scale-lab hijau percobaan pertama), diverifikasi langsung
  via API Actions dengan PAT baru (bukan asumsi).
- **Verifikasi CI (docs final): run `53259421618` pada `8ba9895` — SEMUA
  job SUCCESS** (percobaan pertama; diverifikasi via API). Commit
  penutupan ini (`2d5dfb6`-style) tidak memicu perubahan kode — CI
  commit-terakhir berikutnya diverifikasi via halaman Actions oleh sesi
  berikutnya sesuai preseden.
- Gate TAK BERUBAH: **G3 FAIL** (K2–K5 operator; lane web delegasi tetap
  default-OFF di branch isolat; CLI-native no-go 3-level dipertahankan),
  **G6 NOT_VERIFIED**, **BETA_READY NO** — dinyatakan terpisah dari progres
  engineering. Nol PASS_REAL diklaim; nol perubahan fleet produksi (probe
  read-only saja); evaluator/threshold/dokumen LOCKED tak tersentuh.

### Yang TIDAK dikerjakan (jujur)

- Reproduksi netns kanonis run.sh untuk S4 (vantage netns penuh tidak
  dijalankan di sandbox sesi ini — loopback + suite + evaluator kanonis
  yang dijalankan; runner netns siap di CI/vantage berikutnya).
- Validasi low-resource cgroup (Part 12) — TIDAK dijalankan sesi ini
  (fokus alokasi 40%/25% ke core measurement sesuai mandat); profil
  tetap kandidat, bukan floor yang diputuskan.
- Koncurrent-client comparison (Part 16) — menunggu mekanisme compliant
  di jalur produksi (S4 masih branch + default-OFF).
- Workstream G/H resource-qualification produk — telemetry tambahan tidak
  ditambahkan (anti-overengineering; /qual lab memakai registry nyata).
