# V52 — Download Worker Allocation Analysis (CLI + Web, menjawab 10 pertanyaan wajib mandat §2.3)

**Document ID:** SSC-V52-DLWORKERS · **Tanggal:** 2026-12-27/28 · **Mandat:** V52 §2.3
**Basis bukti:** trace CLI segar `-s 75239` (`artifacts/agent5-exp/cli_75239_verbose.log`) · config API live (`agent1-cli/live-probe/`) · kode engine web 3.1.3 (`agent2-web/static_mining_code_fragments.md`) · capture runtime web 2026-11-26 (4 server download, GUID lintas host) · prior S1/S2/X-series.

## 1. CLI resmi (1.2.0.84 / 1.3.0.102)

| Pertanyaan wajib §2.3 | Jawaban | Label |
|---|---|---|
| 1. Apakah client mendukung >1 koneksi download? | **YA** — `threadCount:4` awal, `dynamic.download.{isScalingEnabled:true, maxConnections:32}`, `testDurationSeconds:15`; run segar: 726.117.749 byte dalam 13,4 s | OBSERVED (config live + trace) |
| 2. Apakah seluruh koneksi harus menuju satu endpoint? | **YA** — seluruh stage ke IP pin pertama (trace: satu `Opening socket to '45.126.249.250'`; `server.ip` tunggal; pin-first runtime S1/S2 3/3; 1.3.0 resolver limit-1 @0x9634e) | OBSERVED + VERIFIED-prior |
| 3. Apakah tiap worker bisa punya endpoint berbeda? | **TIDAK** — tidak ada struktur worker→endpoint; universe endpoint = `servers[]` config dan HANYA satu yang terpilih per sesi | VERIFIED (statis dua biner) |
| 4. Apakah endpoint diberikan server? | **TIDAK** — RE-6 dinamis (551 respons, nol alamat) + nol parser endpoint | VERIFIED |
| 5. Hostname berbeda dari logical server? | `server.host` dipakai untuk dial; `host` berasal dari API Ookla; tidak ada jalur hostname lain | VERIFIED |
| 6. Apakah client mengikat seluruh worker ke satu server identity? | **YA** — `SameServerConnectionStrategy` reconnect-only (string+RTTI); mid-sesi gagal → retry server sama (B7) | VERIFIED |
| 7. Mekanisme URL/endpoint dari respons server? | **TIDAK ADA** | VERIFIED |
| 8. Pemisahan control vs data endpoint? | TIDAK ADA — satu host:8080 multiplex (NetGauge/TLS/HTTP/WS via byte-first sniffing) | VERIFIED (lab) |
| 9. Apakah client mampu menerima data dari beberapa server dalam satu pengujian? | **TIDAK untuk CLI** (satu sesi = satu server) | VERIFIED |
| 10. Alokasi worker: client atau server? | **CLIENT** (konfigurasi Ookla-side menyetel parameternya; server hanya menerima jumlah koneksi yang datang) | OBSERVED |

Perilaku per koneksi: koneksi NetGauge dibuka client → `HI`/`HELLO` (3-token 1.3.0: `<uuid> <JWT>`) → perintah `DOWNLOAD <n>`; server mem-*stream* byte; atribusi byte per koneksi diketahui server per UUID sesi (V47 closure, kini reproduksi segar: JWT `data.guid` == `result.id`). Ada pola ramp/konsolidasi client (10 lane selesai 32 MiB + 10 partial aborted — V49 Phase-6) — normal client, bukan error server.

## 2. Web client resmi (engine 3.1.3) — **satu-satunya jalur multi-endpoint yang hidup**

| Pertanyaan wajib §2.3 | Jawaban | Label |
|---|---|---|
| 1. >1 koneksi? | YA — 4 XHR awal, scaling sampai cap efektif **24 XHR total / 6 per server** | VERIFIED (kode+capture) |
| 2. Semua ke satu endpoint? | **TIDAK** — pool koneksi di-**round-robin atas 4 SERVER** (`download.connectionStrategies:{default:{type:"round-robin",numServers:4}}`) | VERIFIED |
| 3. Tiap worker endpoint beda? | Koneksi i dialihkan iterator `serversIterator.next()` ke server (i mod 4) — alokasi per-KONEKSI oleh client, bukan per-worker | VERIFIED (kode L115394+) |
| 4. Endpoint dari server? | **TIDAK** — 4 server = 4 kandidat teratas daftar sorted dari API Ookla (sort latency; preferredServer auto dipindah ke depan) | VERIFIED |
| 5. Hostname berbeda? | YA — 4 hostname berbeda (4 identitas server BERBEDA, bukan 1 identitas logis dengan 4 endpoint) | OBSERVED (capture: misaka + hkbn + hkt + netvigator) |
| 6. Terikat satu identity? | **TIDAK** untuk download; TAPI `selectionMethod!=="manual"` — mode manual memaksa single-server untuk SEMUA stage | VERIFIED (L89417) |
| 7. URL dari respons server? | TIDAK ADA (nol header read; nol Location) | VERIFIED |
| 8. Control vs data terpisah? | YA — latency/PING via WSS `/ws` ke winner; download data via XHR `/download` (jalur HTTP), tiap koneksi diawali `GET /hello?guid=&nocache=`; fallback xhr→ws per-server bila versi <2.5 | VERIFIED |
| 9. Menerima data dari beberapa server dalam satu tes? | **YA — TERAMATI RUNTIME**: 1 sesi auto = download dari 4 host berbeda; SATU `guid` sesi dipakai ke semua host; per-connection byte attribution per `serverId` masuk payload hasil | OBSERVED (capture 2026-11-26; GUID `260ca42b…` ke 3+ host) |
| 10. Alokasi oleh client atau server? | **CLIENT sepenuhnya**; server hanya memengaruhi protokol koneksi per-server (versi HELLO) dan kecepatan penyajian | VERIFIED |

## 3. Dampak ke G3 (kontra kriteria §11 V52)

- **Kombinasi Download ≥2 physical node dalam SATU sesi GUID:** TERSEDIA secara native **hanya di web client mode auto**, dengan syarat ≥2 node operator masuk 4 teratas kandidat client (registrasi + kedekatan latency). Node operator hari ini: 75239 (Lumajang) dan 16143 (Kudus) — kota berbeda (~600 km); satu klien nyata tidak akan mendapat keduanya dalam top-10 kecuali berada di antara/atau operator menambah registrasi di metro yang sama. INFERRED.
- Identitas logis: jalur ini TIDAK memenuhi framing "client memilih layanan VPS-1" (§1.1) — client justru memperlakukan 4 node sebagai 4 server berbeda; identitas logis tunggal TIDAK dijaga. Kriteria teknis byte/UUID/atribusi terpenuhi untuk arah DL; arah UL tidak (lihat dokumen Upload).
- CLI: download tetap 1 node per sesi — TIDAK ada jalur multi-endpoint (D5 absent; universe satu host; pin-first). VERIFIED.

## 4. Simpulan

Alokasi worker download pada kedua klien resmi sepenuhnya client-side. Server tidak punya kanal alokasi. Perbedaan fundamental satu-satunya: **web membagi koneksi lintas 4 identitas server terdekat (round-robin, default ON); CLI mengikat seluruh worker ke satu identitas terpilih.** Tidak ada kandidat kontrol server→klien baru yang muncul dari analisis ini. (VERIFIED)
