# V52 — Upload Worker Allocation Analysis (independen dari Download; menjawab 7 pertanyaan wajib mandat §2.4)

**Document ID:** SSC-V52-ULWORKERS · **Tanggal:** 2026-12-27/28 · **Mandat:** V52 §2.4
**Basis bukti:** kode engine web 3.1.3 TODAY (rantai kode decisive, `agent2-web/static_mining_code_fragments.md` §4–§5) · capture runtime web 2026-11-26 (158 POST /upload SEMUA ke 1 winner) · config API CLI live (`suite.testStage.upload`) · trace CLI segar (`total upload bytes: 131123885`, stage 10.3 s) · V47 session-identity differential.

## 1. Prinsip independensi (dipatuhi)

Mandat §2.4 melarang memakai bukti download sebagai bukti upload. Analisis ini dibangun dari jalur upload sendiri. Hasilnya berbeda dari download secara tegas: **upload TIDAK punya jalur multi-endpoint pada kedua klien resmi.**

## 2. CLI resmi (1.2.0.84 / 1.3.0.102)

| Pertanyaan §2.4 | Jawaban | Label |
|---|---|---|
| 1. Tiap upload worker destination sendiri? | TIDAK — seluruh worker ke IP pin yang sama dengan seluruh sesi (trace: `server.ip` tunggal) | OBSERVED |
| 2. Mekanisme endpoint upload tambahan? | TIDAK ADA — universe endpoint = `servers[]` (1 host per server); nol parser endpoint dari respons | VERIFIED |
| 3. Endpoint via respons server? | TIDAK (RE-6 dinamis; parser absen) | VERIFIED |
| 4. Server mengalokasikan worker ke node lain? | TIDAK ADA kanal | VERIFIED |
| 5. Session UUID dipertahankan? | YA — hello 3-token `<uuid-UPPER> <JWT>` pada SETIAP koneksi upload; `data.guid == result.id` (reproduksi segar) — atribusi byte upload per koneksi per node TERSEDIA (V47 closure) | OBSERVED/VERIFIED |
| 6. Penggabungan hasil multi-worker lintas node? | Tidak relevan (1 node); penggabungan multi-KONEKSI satu node dilakukan client | OBSERVED |
| 7. Beda CLI vs browser? | YA — mendasar (lihat §3) | VERIFIED |

Mekanik upload CLI: worker mengirim `UPLOAD <n>` + n byte data (baris perintah dihitung inklusif — lab: `UPLOAD 4` dengan n < len → ERROR; server menunggu hingga n byte terpenuhi); metode ukur utama sisi server (`isServerUploadEnabled:true, isClientPrimaryMeasureMethod:false` — config live); perintah `UPLOAD_STATS %1% %2% %3%` ada di biner; server menjawab `OK <n> <epoch-ms>`. Data tidak dikompresi (`No libz support available` — OBSERVED trace). VERIFIED/OBSERVED.

## 3. Web client resmi (engine 3.1.3) — verdict kode

**Upload multi-server: TIDAK MUNGKIN tanpa modifikasi.** Rantai bukti kode (semua VERIFIED, baris beautified):

1. Section config upload = `upload:{bufferLengthMillis:1000}` — **tanpa `connectionStrategies`**; urutan merge `applyConfigSectionsTo` (sampling→throughput→upload) ⇒ upload **mewarisi** `sampling.connectionStrategies={default:"single-server"}`.
2. Kelas strategi single-server = kelas round-robin dengan `numServers` dipaksa `1` (L115394–115398) ⇒ iterator hanya `servers.slice(0,1)`.
3. Pin eksplisit: `start(...de){super.start(...de), this.server=this.servers[0]; …}` (L116157).
4. Koneksi UPLOAD_STATS (remote stats) dibuat ke server YANG SAMA: `new Spec({protocol:"ws", serverId:this.server.id, host:this.server.hostname, port:this.server.port, handlerType:"upload-stats"})` (L116202–116213).
5. Mode manual memaksa single-server untuk SEMUA stage (`selectionMethod!=="auto"` → L89417).

Runtime 2026-11-26 mengonfirmasi: 158 `POST /upload` + seluruh koneksi upload-stats → HANYA `hk-hkg12.speed.misaka.one` (winner latency); 12 request `/hello` di dua server lain = handshake koneksi download (bukan upload). OBSERVED. Override `upload.connectionStrategies` via config-merge teknis mungkin di level SDK, TAPI bukan surface resmi (tidak masuk daftar override terdokumentasi) dan mengaktifkannya di www resmi = modifikasi client = TERLARANG (B12). VERIFIED (negative finding).

| Pertanyaan §2.4 | Jawaban web | Label |
|---|---|---|
| 1. destination per worker? | SEMUA ke servers[0] | VERIFIED |
| 2. mekanisme endpoint tambahan? | TIDAK ADA | VERIFIED |
| 3. endpoint via respons server? | TIDAK (nol header read; body `size=N` pun tidak diparse) | VERIFIED |
| 4. alokasi worker lintas node? | TIDAK ADA | VERIFIED |
| 5. UUID sesi? | SATU guid dipakai ke semua lane (hello/download/upload, lintas server download); upload tetap satu server | VERIFIED |
| 6. merge hasil beberapa worker sah? | Merge dilakukan client untuk koneksi-koneksi SATU server; tidak ada mekanisme lintas server | VERIFIED |
| 7. beda CLI vs browser? | YA: CLI = 1 node (NetGauge TCP); web = 1 node (XHR POST + UPLOAD_STATS remote via WSS); keduanya single-server — kesamaan struktural, jalur transport berbeda | VERIFIED |

## 4. Kanal loss wajib satu backend (B10) — tetap berlaku

Unggah/loaded-latency dan kanal loss UDP harus koheren pada satu backend per sesi (F8a/F8b prior; lab V52 mereproduksi `INITPLOSS` session-gate + `PLOSS`/`RECV` per-session). Menyebarkan upload lintas node akan merusak koherensi loss/latency-loaded yang diukur client pada kanal server-yang-sama. VERIFIED-prior + OBSERVED (lab).

## 5. Dampak ke G3

- Kriteria "minimal dua physical VPS untuk Upload" **TIDAK terpenuhi** oleh klien resmi mana pun yang di-pin (CLI 1.2.0/1.3.0, web 3.1.3). VERIFIED.
- Jalan satu-satunya agar upload multi-node = mekanisme yang diaktifkan pihak Ookla (engine baru / config D5-untuk-upload / klien generasi baru) atau pelanggaran larangan (modifikasi client / relay) — keduanya di luar koridor. UNKNOWN untuk yang pertama (WATCH), REJECTED untuk yang kedua.
- Tanpa jalur upload multi-node, **G3 kombinasi (01/12/02/012) tetap TIDAK dapat dipenuhi** — vonis konsisten dengan V42/V49/V50, kini diperkuat bukti kode level baris di sisi web (yang sebelumnya hanya teramati runtime).
