# V42 evidence — Reproduksi harness X-series di lingkungan segar KEEMPAT (2026-12-25)

**Kelas:** HARNESS-SELFTEST (klien INTERNAL; BUKAN bukti perilaku klien resmi
dan bukan substitusi run AUD-44 — CONTRACT §0.1). Nol peluncuran klien resmi
(AUD-36/44 dipegang). Alat diambil byte-exact dari repo pada `main`
`02ebb245` (bundel V39 `report/evidence/v39-platform-dialpath/lab-tools/`
+ `v40_envtest.py` dari bundel V40). Lingkungan: Linux sandbox segar,
Python 3.12.16 — lingkungan keempat setelah V39, V40, V41.

## 1. Battery konformasi protokol (mock vs PROTOCOL_CONTRACT rev 4)

`python3 mock_conformance_check.py` → **25/25 checks passed** (exit 0),
set hasil identik dengan V39/V41 (C1..C22, termasuk HI bad-uuid tidak
dihitung strike, JWT silent-close, GETIP strict-mute, CAPABILITIES
byte-exact, PING space-only parser, three-strikes, DOWNLOAD 0/5/1000,
UPLOAD too-small, UPLOAD_STATS ERROR, INITPLOSS session-gate, PLOSS shape,
CRLF, empty-line, QUIT, UDP loaded-latency RECV, JSONL integrity).

## 2. Selftest skenario (klien internal; baris perintah identik V41)

`python3 swarm_dns_lab.py --scenario <S> --outdir out/<S> --selftest`
untuk S ∈ {P, S1, S2, S3, S4, X1, X2} → **7/7 SELFTEST: PASS**:
P (4.000.000 B DL / 400.000 B UL / 7 koneksi), S1 (multi-A both-up),
S2 (order-flip), S3 (first-refused → seluruh sesi dilayani node kedua),
S4 (blackhole: internal client abort; total 0/0), X1 (penolakan listener
mid-sesi di bawah multi-A), X2 (penolakan mid-sesi single-A).

Catatan jujur: satu eksekusi X2 dengan `--gate-after 0.05` (gate ditutup
sebelum klien mulai memutar) menghasilkan abort "no reachable address"
— artefak baris-perintah (gate < delay start klien 0.3 s), BUKAN defek
harness; dengan parameter default (`--gate-after 2.0`, identik V39/V41)
seluruh 7/7 PASS.

## 3. Kapabilitas lingkungan (V40 T1–T4)

`python3 v40_envtest.py` → **ALL_PASS** (T1 tcp_listener, T2
econnrefused, T3 udp_listener, T4 two_listeners).

## 4. Gerbang `--official` gagal-tertutup (AUD-44)

`python3 swarm_dns_lab.py --scenario X1 --official --bin /nonexistent
--outdir lab/offx1` → menolak: "REFUSING: --ratify-aud44 not given
(AUD-36/44 discipline)" dengan **exit code 2** (gagal-tertutup terverifikasi
ulang).

## 5. Kesimpulan

Vonis "P2 siap, hanya menunggu P1 (ratifikasi AUD-44)" kini berdiri di
EMPAT lingkungan independen (V39, V40, V41, V42). Harness tidak diubah
sesi ini (nol diff terhadap bundel repo).
