# Bukti: handoff 307 dengan klien web resmi, 31 Desember 2026

**Kelas: LAB.** Bukan PASS_REAL. Semua mesin di sini adalah namespace jaringan di satu
komputer, tanpa rute ke internet. Tidak ada hasil yang terkirim ke Ookla.

Semua run di `runs/` memakai commit `b39c64d` tanpa perubahan lokal, kecuali dua run
pembanding yang disebut di bawah. Evaluator adalah `cmd/sessioneval` dari commit yang
sama, tanpa perubahan. Cara mengulang: [tests/web-handoff](../../../tests/web-handoff/README.md).

## Hasil

RTT 60 ms, 100 Mbps per node per arah, server 75239 dipilih manual di halaman (browser
ponsel memilih otomatis). MB adalah byte payload yang dicatat tiap node.

| Klien | Kombinasi | DL / UL Mbps di klien | VPS-1 DL / UL MB | VPS-0 DL / UL MB | VPS-2 DL / UL MB | Antar-node MB | Cocok DL / UL % | Evaluator |
|---|---|---|---|---|---|---|---|---|
| Chromium 159 | tanpa handoff | 96,4 / 99,8 | 188,1 / 198,4 | 0,0 / 0,0 | 0,0 / 0,0 | 0,00 | 108,0 / 106,4 | FAILED |
| Chromium 159 | 01 | 183,1 / 184,1 | 177,3 / 185,3 | 175,0 / 181,0 | 0,0 / 0,0 | 0,05 | 105,8 / 106,5 | PASS |
| Chromium 159 | 12 | 187,6 / 181,3 | 185,8 / 173,5 | 0,0 / 0,0 | 175,4 / 183,2 | 0,05 | 106,4 / 106,2 | PASS |
| Chromium 159 | 02 | 183,8 / 188,5 | 0,0 / 0,0 | 173,9 / 179,2 | 177,9 / 190,4 | 0,06 | 104,6 / 104,9 | PASS |
| Chromium 159 | 012 | 259,5 / 270,0 | 172,5 / 186,6 | 158,6 / 175,7 | 160,5 / 170,0 | 0,05 | 104,2 / 105,5 | PASS |
| Firefox 155 | tanpa handoff | 93,8 / 94,7 | 188,4 / 186,6 | 0,0 / 0,0 | 0,0 / 0,0 | 0,00 | 107,7 / 105,5 | FAILED |
| Firefox 155 | 01 | 177,3 / 172,9 | 174,5 / 180,5 | 171,5 / 166,9 | 0,0 / 0,0 | 0,06 | 106,4 / 107,5 | PASS |
| Firefox 155 | 12 | 181,6 / 185,9 | 177,6 / 173,1 | 0,0 / 0,0 | 172,6 / 180,6 | 0,06 | 106,2 / 103,4 | PASS |
| Firefox 155 | 02 | 181,9 / 178,5 | 0,0 / 0,0 | 177,4 / 177,8 | 172,5 / 171,0 | 0,07 | 106,2 / 104,5 | PASS |
| Firefox 155 | 012 | 271,7 / 258,0 | 175,4 / 158,6 | 168,9 / 175,1 | 164,8 / 166,0 | 0,06 | 104,5 / 103,6 | PASS |
| WebKit 26.6 (Linux) | tanpa handoff | 94,6 / 94,4 | 186,5 / 178,7 | 0,0 / 0,0 | 0,0 / 0,0 | 0,00 | 107,8 / 102,1 | FAILED |
| WebKit 26.6 (Linux) | 01 | 182,2 / 177,5 | 178,8 / 161,6 | 164,5 / 181,5 | 0,0 / 0,0 | 0,06 | 105,0 / 103,5 | PASS |
| WebKit 26.6 (Linux) | 12 | 180,5 / 178,9 | 173,4 / 172,1 | 0,0 / 0,0 | 165,6 / 169,8 | 0,06 | 105,7 / 102,3 | PASS |
| WebKit 26.6 (Linux) | 02 | 176,5 / 175,5 | 0,0 / 0,0 | 166,3 / 160,6 | 174,5 / 168,2 | 0,07 | 105,2 / 102,9 | PASS |
| WebKit 26.6 (Linux) | 012 | 241,5 / 234,5 | 167,4 / 159,8 | 150,7 / 150,0 | 148,5 / 150,0 | 0,06 | 105,2 / 107,3 | PASS |
| Edge (user agent) | tanpa handoff | 95,2 / 50,3 | 187,8 / 78,2 | 0,0 / 0,0 | 0,0 / 0,0 | 0,00 | 107,1 / 100,8 | FAILED |
| Edge (user agent) | 02 | 177,5 / 51,7 | 0,0 / 80,3 | 181,2 / 0,0 | 164,7 / 0,0 | 0,00 | 105,9 / 100,8 | FAILED |
| Edge (user agent) | 012 | 263,4 / 49,2 | 168,3 / 77,5 | 159,7 / 0,0 | 166,4 / 0,0 | 0,00 | 104,8 / 100,8 | FAILED |
| Browser ponsel (user agent) | tanpa handoff | 95,4 / tidak ada | 188,3 / 0,0 | 0,0 / 0,0 | 0,0 / 0,0 | 0,00 | 0,0 / 0,0 | NOT_VERIFIED |
| Browser ponsel (user agent) | 02 | 184,2 / tidak ada | 0,0 / 0,0 | 176,2 / 0,0 | 172,7 / 0,0 | 0,00 | 0,0 / 0,0 | NOT_VERIFIED |
| Browser ponsel (user agent) | 012 | 269,2 / tidak ada | 177,1 / 0,0 | 163,0 / 0,0 | 163,9 / 0,0 | 0,00 | 0,0 / 0,0 | NOT_VERIFIED |
| NetGauge (tiruan protokol) | tanpa handoff | 82,1 / 81,2 | 114,0 / 112,0 | 0,0 / 0,0 | 0,0 / 0,0 | 0,00 | 100,0 / 100,0 | FAILED |
| NetGauge (tiruan protokol) | 012 | 83,6 / 80,8 | 114,0 / 112,0 | 0,0 / 0,0 | 0,0 / 0,0 | 0,00 | 100,0 / 100,0 | FAILED |

Cara membaca kolom evaluator:

- `PASS`: minimal dua node melayani lebih dari 1 MB di kedua arah, dalam satu sesi.
- `FAILED` pada "tanpa handoff", Edge, dan NetGauge: memang hanya satu node yang melayani
  salah satu arah atau keduanya. Sesinya sendiri selesai normal.
- `NOT_VERIFIED` pada browser ponsel: halaman resmi tidak punya tahap upload di ponsel,
  jadi evaluator tidak punya angka upload.

Pada kombinasi 02, VPS-1 tidak melayani payload. Total kiriman klien ke VPS-1, termasuk
header, ping, dan awal upload yang dibuang, adalah 0,41 MB (Chromium), 0,39 MB (Firefox),
dan 1,27 MB (WebKit). Lihat `wan.json` tiap run.

`chromium-02-peer1s` dan `chromium-012-peer1s` membaca hitungan upload node lain tiap
1 detik, seperti cache produk sekarang. Upload cocok 106,6% dan 107,7%. Pada prototipe
sebelumnya kombinasi 02 pernah mencapai 114,5% (batas evaluator 115%).

## Upload Microsoft Edge lewat WebSocket

Berlaku tanpa handoff, di jalur 100 Mbps:

| Run | Server di peran VPS-1 | Upload di klien | Dicatat node | Di kabel |
|---|---|---|---|---|
| `edge-base-nofix` | branch ini tanpa commit `adfe6b2`, jadi perilaku `main` | 244,8 Mbps | 50,8 MB | 212,7 MB |
| `edge-base` | branch ini | 50,3 Mbps | 78,2 MB | 85,5 MB |
| `edge-base-official` | OoklaServer resmi 2.11.5.2 (`f19e5ed2…`) | 49,2 Mbps | tidak ada metrik | 85,2 MB |

`ws-differential/` membandingkan jalur WebSocket kedua server perilaku demi perilaku:
9 dari 12 berbeda pada `main` (`main-95b1277.txt`), 0 dari 12 pada branch ini
(`branch.txt`). Angka di pesan commit `adfe6b2` berasal dari run pertama yang tidak
disimpan; run di tabel ini adalah ulangannya.

## Isi folder

- `runs/<klien>-<kombinasi>/`
  - `summary.json`: ringkasan, commit, dan byte per pasangan mesin.
  - `evaluator.json`: keluaran `sessioneval judge`.
  - `vps0.jsonl`, `vps1.jsonl`, `vps2.jsonl`: metrik tiap node.
  - `wan.json`: hitungan independen dari emulator jaringan.
  - `client.json`: permintaan yang dilihat browser. `client-result.json`: hasil yang hendak
    dikirim halaman resmi, ditolak dengan HTTP 503.
- `ws-differential/`: skrip dan keluaran perbandingan WebSocket.
- `prototype-1419c20/`: bukti dan patch prototipe pertama, sebelum branch ini. Memuat 16
  run kombinasi G3 yang PASS, node yang dimatikan di tengah download, dan uji Alt-Svc (enam
  varian, semuanya FAILED). Harness di dalamnya sudah digantikan oleh `tests/web-handoff`.

## Batas

- Chromium, Firefox, dan WebKit adalah build Playwright. WebKit di Linux bukan Safari:
  lapisan jaringan Apple berbeda, jadi Safari harus diuji di perangkat Apple.
- Edge dan ponsel di sini adalah Chromium dengan user agent dan layar tiruan. Yang diuji
  adalah aturan mesin web untuk mereka, bukan aplikasinya.
- CLI resmi tidak dijalankan. CLI memeriksa kunci lisensi dari layanan konfigurasi Ookla,
  dan salinan di arsip sudah disensor. `netgauge` hanya meniru protokolnya.
- Kanal hitungan antar-node di lab adalah HTTP biasa tanpa tanda tangan.
