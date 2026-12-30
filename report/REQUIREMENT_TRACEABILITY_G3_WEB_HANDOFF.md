# Traceability: handoff web G3, 31 Desember 2026

Lingkup: branch `g3/web-handoff-307`. Narasi:
[2026-12-31-g3-web-handoff-analysis.md](2026-12-31-g3-web-handoff-analysis.md).
Kode run dan bukti: commit `b39c64d`.

## A. Permintaan operator

| Permintaan | Keadaan | Bukti |
|---|---|---|
| Analisis kenapa G3 buntu dan bagian yang terlewat | SELESAI | Laporan §2, §3 |
| Bagian yang perlu reverse engineering lebih dalam | SELESAI | Laporan §4 |
| Jalur klien web | DISETUJUI bersyarat | [Addendum](../docs/context/OPERATOR_DECISION_ADDENDUM_2026-12-31_ALL_CLIENTS.md) |
| Berlaku untuk semua jenis klien | DIPETAKAN. Arti syaratnya perlu ditegaskan operator | [Matriks](../docs/research/all-client-distribution-matrix.md) |
| Branch terpisah, terlihat agen lain | Branch `g3/web-handoff-307` | Riwayat branch |

## B. Syarat G3 (CONTRACT §0.7) terhadap bukti lab klien web

| No | Syarat | Lab | Bukti | Nyata |
|---|---|---|---|---|
| 1 | Minimal dua node melayani DL | PASS_LAB, 12 dari 12 run | `evidence/g3-web-handoff-2026-12-31/runs/*/evaluator.json` | NOT_RUN |
| 2 | Minimal dua node melayani UL | PASS_LAB, 12 dari 12 run | sama | NOT_RUN |
| 3 | Byte dihitung mandiri di tiap node | PASS_LAB | `vps*.jsonl` | NOT_RUN |
| 4 | Klien selesai, tanpa publikasi | PASS_LAB, penyimpanan hasil ditolak 503 | `client-result.json` | NOT_RUN, butuh K4 |
| 5 | Tidak ada node yang meneruskan payload node lain | PASS_LAB, antar-node paling banyak 0,07 MB per sesi | `wan.json` | NOT_RUN |
| 6 | Tanpa penggelembungan hasil | PASS_LAB, upload cocok 102 sampai 108% | `evaluator.json` | NOT_RUN, butuh S5 |
| 7 | CPU dan utilisasi antarmuka dicatat | BELUM di lab ini | - | NOT_RUN |
| 8 | Skala node fisik bertambah | BELUM | - | NOT_RUN |

12 run: Chromium, Firefox, WebKit, masing-masing kombinasi 01, 12, 02, 012.

Packet loss (bagian dari syarat 4): halaman web resmi tidak punya tahap itu. `stagesList` di
arsip berisi latency, download, upload, dan save. Jalur UDP untuk CLI tidak disentuh branch ini.

## C. Perubahan kode

| Perubahan | Uji | Keadaan |
|---|---|---|
| Upload WebSocket terpecah, close frame, `/ws?` | `internal/native/ws_fragment_test.go` (gagal sebelum perbaikan), `ws-differential/`, run `edge-*` | PASS, sama dengan referensi 2.11.5.2 di 12 dari 12 perilaku |
| `Options.WebEvent`, `Options.DelegatedSession` | `internal/httpapi/webevent_test.go` | PASS, tidak dipasang di produk |
| `Config.TLSNextProto` | `internal/native/tlsnextproto_test.go` | PASS, tidak dipasang di produk |

## D. Gate

Tidak ada gate yang berubah dari V61: G1 PASS, G2 PASS, **G3 FAIL**, G4 PASS, G5 tidak
dinilai (bukan kandidat rilis), G6 NOT_VERIFIED, BETA_READY=NO, VPSxxx LOCKED.
