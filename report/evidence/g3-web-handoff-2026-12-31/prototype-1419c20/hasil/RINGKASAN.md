# Ringkasan run lab

RTT 60 ms, port 100 Mbps per node per arah, Chromium 159.0.8154.112, server 75239 dipilih manual. MB = byte aplikasi yang dicatat tiap node (selesai + terpotong).

| Run | Isi | DL Mbps | UL Mbps | VPS-1 DL/UL MB | VPS-0 DL/UL MB | VPS-2 DL/UL MB | Antar-node MB | Klien ke VPS-1 MB | Evaluator | Cocok DL/UL % |
|---|---|---|---|---|---|---|---|---|---|---|
| w0_single_base | pembanding: repo apa adanya, satu node, tanpa handoff | 93.8 | 99.9 | 0.0 / 0.0 | 0.0 / 0.0 | 0.0 / 0.0 | 0.00 | 210.93 | NOT_VERIFIED | 0.0 / 0.0 |
| s01 | desain akhir (jendela 16 KB, jalur payload terpisah), kombinasi 01 | 181.9 | 189.2 | 178.6 / 188.3 | 171.9 / 180.5 | 0.0 / 0.0 | 0.05 | 199.03 | PASS | 106.2 / 104.3 |
| s12 | desain akhir, kombinasi 12 | 186.3 | 185.3 | 178.3 / 187.1 | 0.0 / 0.0 | 175.0 / 176.0 | 0.05 | 197.52 | PASS | 105.8 / 104.9 |
| s02 | desain akhir, kombinasi 02 | 181.7 | 187.2 | 0.0 / 0.0 | 177.5 / 185.6 | 177.0 / 175.3 | 0.06 | 0.39 | PASS | 105.7 / 103.2 |
| s012 | desain akhir, kombinasi 012 | 272.1 | 258.8 | 173.7 / 178.8 | 163.4 / 173.2 | 165.6 / 162.1 | 0.05 | 188.56 | PASS | 103.9 / 106.3 |
| w01 | desain awal (h2 bawaan Go), kombinasi 01 | 177.8 | 183.4 | 174.6 / 178.7 | 161.1 / 177.5 | 0.0 / 0.0 | 0.06 | 191.30 | PASS | 104.4 / 103.9 |
| w01_r2 | desain awal (h2 bawaan Go), kombinasi 01 | 179.6 | 183.5 | 176.3 / 180.5 | 162.6 / 174.6 | 0.0 / 0.0 | 0.06 | 192.85 | PASS | 103.9 / 103.6 |
| w01_r3 | desain awal (h2 bawaan Go), kombinasi 01 | 186.0 | 186.8 | 176.9 / 183.2 | 170.9 / 177.4 | 0.0 / 0.0 | 0.06 | 195.52 | PASS | 104.9 / 103.3 |
| w12 | desain awal, kombinasi 12 | 176.1 | 184.2 | 175.4 / 179.4 | 0.0 / 0.0 | 163.8 / 176.8 | 0.06 | 191.59 | PASS | 104.2 / 103.5 |
| w12_r2 | desain awal, kombinasi 12 | 180.2 | 186.6 | 175.4 / 180.6 | 0.0 / 0.0 | 164.9 / 178.9 | 0.06 | 192.96 | PASS | 104.7 / 103.1 |
| w12_r3 | desain awal, kombinasi 12 | 184.9 | 185.0 | 176.1 / 178.8 | 0.0 / 0.0 | 166.0 / 179.7 | 0.06 | 190.97 | PASS | 104.6 / 103.7 |
| w02 | desain awal, kombinasi 02 | 188.0 | 186.6 | 0.0 / 0.0 | 176.7 / 187.7 | 175.9 / 181.5 | 0.05 | 13.86 | PASS | 104.0 / 105.8 |
| w02_r2 | desain awal, kombinasi 02 | 184.0 | 192.9 | 0.0 / 0.0 | 179.7 / 189.3 | 176.0 / 178.9 | 0.06 | 15.30 | PASS | 106.3 / 107.3 |
| w02_r3 | desain awal, kombinasi 02 | 181.6 | 186.5 | 0.0 / 0.0 | 183.4 / 188.6 | 174.1 / 180.6 | 0.06 | 15.09 | PASS | 107.3 / 105.9 |
| w012 | desain awal, kombinasi 012 | 269.2 | 267.5 | 175.5 / 176.4 | 155.7 / 175.7 | 159.9 / 165.3 | 0.06 | 191.78 | PASS | 103.3 / 103.5 |
| w012_r2 | desain awal, kombinasi 012 | 263.3 | 260.9 | 174.2 / 178.2 | 162.2 / 173.9 | 140.2 / 163.5 | 0.06 | 193.48 | PASS | 103.8 / 105.8 |
| w012_r3 | desain awal, kombinasi 012 | 272.7 | 267.8 | 175.7 / 176.5 | 160.9 / 173.2 | 157.1 / 167.4 | 0.06 | 192.23 | PASS | 102.9 / 103.3 |
| w02_meta1s | desain awal 02, hitungan UL antar-node tiap 1 detik | 186.8 | 202.5 | 0.0 / 0.0 | 174.5 / 200.3 | 173.0 / 194.1 | 0.01 | 17.10 | PASS | 104.1 / 114.5 |
| w012_meta1s | desain awal 012, hitungan UL antar-node tiap 1 detik | 274.2 | 256.8 | 176.0 / 176.3 | 163.4 / 172.2 | 159.5 / 163.6 | 0.01 | 190.98 | PASS | 104.0 / 106.7 |
| kill_dl | desain awal 012, VPS-2 dimatikan paksa di tengah download | 188.3 | 183.4 | 176.1 / 177.7 | 161.9 / 174.7 | 25.0 / 0.0 | 0.04 | 192.60 | PASS | 102.8 / 102.8 |
| alt_a | Alt-Svc ke VPS-0 lewat HTTP/3 | 68.3 | 97.8 | 100.0 / 0.0 | 28.3 / 186.7 | 0.0 / 0.0 | 0.07 | 2.47 | FAILED | 100.4 / 102.1 |
| alt_b01 | Alt-Svc, VPS-0 menjawab clear | 104.0 | 25.3 | 176.7 / 0.0 | 26.0 / 42.7 | 0.0 / 0.0 | 0.08 | 1.35 | FAILED | 103.7 / 103.0 |
| alt01 | Alt-Svc bergantian per respons | 93.4 | 142.0 | 177.1 / 180.9 | 0.0 / 93.6 | 0.0 / 0.0 | 0.07 | 190.55 | FAILED | 102.6 / 103.5 |
| alt01c | Alt-Svc, antrean jaringan 300 ms | 94.1 | 96.7 | 175.4 / 183.0 | 2.7 / 0.0 | 0.0 / 0.0 | 0.07 | 193.10 | FAILED | 101.9 / 101.2 |
| alt01d | Alt-Svc bergantian, antrean 300 ms | 65.9 | 152.0 | 100.0 / 100.0 | 23.9 / 188.9 | 0.0 / 0.0 | 0.05 | 104.94 | FAILED | 100.4 / 101.7 |
| alt02 | Alt-Svc dengan drain (GOAWAY) antar dua node | 105.2 | 95.8 | 171.4 / 180.7 | 26.1 / 0.0 | 0.0 / 0.0 | 0.07 | 190.68 | FAILED | 102.7 / 101.0 |
