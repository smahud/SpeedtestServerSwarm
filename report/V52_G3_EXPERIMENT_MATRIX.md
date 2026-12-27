# V52 — G3 Experiment Matrix (matriks eksperimen: dijalankan, direkonsiliasi, dan yang tidak dapat dijalankan — beserta alasannya)

**Document ID:** SSC-V52-EXPMATRIX · **Tanggal:** 2026-12-27/28 · **Mandat:** V52 §7 (experiment matrix E01–E10), §17 PHASE 6
**Label:** EXECUTED / RECONCILED (bukti runtime dari program sebelumnya diadopsi dengan rujukan) / NOT-RUN (alasan presisi) / BLOCKED.

## 1. Matriks mandat E01–E10

| # | Eksperimen | Control point yang diuji | Metode | Hasil / status | Payload result | Label |
|---|---|---|---|---|---|---|
| E01 | Metadata server (daftar) | isi `servers[]` config API + config-sdk + legacy list | probe API live 3 endpoint; simpan respons; bandingkan field | 13 field web / 7 field CLI; **nol url2/url3/host2/ipv6**; `servers[]` CLI 1 host per server; node operator terdaftar (75239, 16143; https_functional=1) | `agent1-cli/live-probe/`, `agent2-web/api_*.json` | EXECUTED |
| E02 | Capability negotiation | `CAPABILITIES` respons + parser klien | lab dinamis (binary resmi) + grep parser di biner CLI + bundle web | server mengirim `CAPABILITIES SERVER_HOST_AUTH UPLOAD_STATS`; CLI TIDAK mem-parse (1.3.0 absen; 1.2.0 pointer tanpa kode); web hanya cek `UPLOAD_STATS`; SERVER_HOST_AUTH inert web | `agent3-server/probe_*.jsonl`, sweep statis | EXECUTED |
| E03 | Session initialization | hello 3-token, JWT, INITPLOSS, SERVERID | trace CLI `-vvv` segar vs node operator + lab session-gate + V47 E1–E8 | `data.guid==result.id` UPPERCASE reproduksi segar; INITPLOSS session-gated; SERVERID = host.id knob | `agent5-exp/cli_75239_verbose.log` | EXECUTED |
| E04 | Worker allocation | strategi koneksi (D5 vs web default) | statis (RTTI/strings/objdump CLI; kode web) + config live probe | CLI: engine multi-server ADA, default OFF (D5 absent); web: DL round-robin×4 default ON, UL single-server (rantai kode) | draft CLI §3.1, web §6 | EXECUTED |
| E05 | Download endpoint | endpoint per koneksi | trace CLI segar (satu socket/ satu IP; `server.ip` tunggal) + capture web 2026-11-26 (4 host DL) + kode | CLI: semua koneksi ke 1 endpoint; web: 4 endpoint berbeda per sesi (client-side) | trace + capture | EXECUTED |
| E06 | Upload endpoint | tujuan upload + UPLOAD_STATS | capture web (158 POST /upload → 1 winner) + kode (`this.server=servers[0]`, Spec upload-stats ke server sama) + trace CLI (satu IP) | upload TIDAK pernah multi-endpoint pada klien ter-pin | capture + kode | EXECUTED |
| E07 | Secondary endpoint | adakah respons yang memperkenalkan endpoint kedua | lab dinamis 551 record + RE-6 scanner + statis parser + bundle grep | **nol** template respons beralamat; nol parser; redirect = outbound-only (Poco) | `re6_scan_results.json` | EXECUTED |
| E08 | Session continuation | mid-sesi: koneksi tambahan ke host lain / perpindahan | runtime program sebelumnya (X-series, E3/E4; V45/V46 fleet) | mid-sesi gagal → retry host SAMA → abort (EXIT=2); tidak pernah pindah node | report V45/V46 | RECONCILED (tidak dapat diulang dari sandbox — butuh fleet; tertutup dua sisi statis) |
| E09 | Dynamic worker assignment | instruksi server mengubah alokasi worker | — | tidak ada kanal (E07) ⇒ eksperimen tak punya dasar protokol — DILARANG mengarang pesan (§7.0) | — | NOT-RUN (tanpa dasar protokol; tertutup oleh E02/E07) |
| E10 | Multi-endpoint session | ≥2 node fisik kontribusi DL dan UL dalam SATU sesi GUID | web: capture runtime 4-node DL satu guid + kode; UL single ⇒ kombinasi penuh TIDAK dapat dibentuk | DL-lintas-node: CLIENT_SUPPORTED (web auto); UL: REJECTED (kode 3.1.3); CLI: single-endpoint | capture + kode | EXECUTED (verdict: kombinasi G3 penuh TIDAK TERBENTUK) |

## 2. Eksperimen tambahan V52 (di luar E01–E10, berbasis temuan)

| ID | Eksperimen | Hasil | Label |
|---|---|---|---|
| X-A | Katalog emisi server referensi penuh di lab lokal (TCP/TLS/HTTP/HTTPS/WS/UDP, run ganda) | 551 record; 51-case katalog prior ter-VERIFIED; 4 koreksi + 4 tambahan (HSTS tidak pernah dikirim; minimal-500 = missing UA; INITPLOSS gate; PLOSS micro-shape; host.id→SERVERID; DOWNLOAD unparsable = stream ∞) | EXECUTED |
| X-B | RE-6 scan menyeluruh atas seluruh respons | 51 hit — semua: echo IP klien / refleksi Origin / allowlist domain operator / UUID instans. Nol Location/302/307/URL | EXECUTED |
| X-C | Spot-check node operator vs reference (`/hello`, `/capabilities`, validasi guid) | byte-identical pada seluruh permukaan yang diprobe; `https :443` tertutup (TLS memang multiplex di 8080) | EXECUTED |
| X-D | Run resmi CLI 1.3.0.102 vs node operator 75239 (`-s`; publish normal; genuine test) | EXIT=0; dl 726.117.749 B / 13,4 s; ul 131.123.885 B / 10,3 s; latency 65,9 ms; loss 5,17%; `result.id==JWT data.guid` | EXECUTED |
| X-E | Probe kanal artefak CLI lintas vantage | 1.3.0 = 200 dari vantage ini (sesi sebelumnya 403) — 1.3.1/1.4.0/1.5.0/2.0.0 = 403; 1.3.0.102 tetap terbaru yang dipublikasikan | EXECUTED |
| X-F | UA-filter + knob battery server (userAgentFilterEnabled, allowedDomains, host.id, frameSizeLimit, maxConnections) | lihat matriks knob; `maxConnections`/`openFirewall` BUKAN knob binary | EXECUTED |

## 3. Eksperimen yang TIDAK dijalankan (alasan presisi, tanpa jalan pintas)

| Kandidat | Alasan | Kelas |
|---|---|---|
| Delta-eksperimen respons server pada node produksi (mis. mengubah capa/versi HELLO di VPS-1 untuk mengamati client) | Menyentuh produksi terdaftar sebelum mekanisme terbukti = melanggar mandat V52 §17 (PHASE 6 sebelum perubahan produksi tidak diperbolehkan membeku ke fleet); lab lokal + katalog byte-exact sudah menjawab pertanyaannya | NOT-RUN (mandat) |
| Peluncuran klien resmi termodifikasi / intersepsi config API / trust-store injection | = modifikasi klien / manipulasi lingkungan (TERLARANG; bukti akan tercemar) | REJECTED (larangan) |
| Multi-A runtime pada hostname registrasi produksi | Keputusan DNS operator (P5/D3) + pin-first sudah tertutup runtime S1/S2/X | NOT-RUN (operator-owned) |
| Run penuh `single.speedtest.net` | Engine unchanged; jalur kode sudah jelas; hemat ~1 GB trafik | NOT-TESTED |
| Klien mobile/desktop | Tidak ada kanal artefak sah dari sandbox | BLOCKED |
| Pengulangan X1/X4/X5 di fleet | Tertutup runtime V45/V46; tanpa kontrol fleet dari sandbox ini | RECONCILED |

## 4. Rantai kausal §7.2 (dipakai untuk setiap klaim "distribusi")

Sesi ini TIDAK mengklaim distribusi baru. Satu-satunya rantai kausal multi-node yang lengkap adalah milik web-auto download (dari capture 2026-11-26, engine ter-VERIFIED sama hari ini): (1) daftar 10 kandidat dari API Ookla → (2) sort latency client-side → (3) iterator round-robin memilih 4 server → (4) client membuka XHR ke 4 hostname berbeda membawa SATU `guid` → (5) payload DL diterima langsung dari 4 node (byte attribution per serverId) → (6) GUID sama di seluruh lane. **Tanpa relay; tanpa modifikasi; tanpa DNS steering.** Tapi: upload tetap 1 node ⇒ rantai §7.2 untuk kombinasi DL+UL (syarat G3) TIDAK dapat dibentuk. (VERIFIED)
