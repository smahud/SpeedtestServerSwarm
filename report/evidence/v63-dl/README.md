# V63 DL evidence — Web Native Round-Robin same-day reproduction (2026-12-31)

Dua sesi web official (Chromium headless stock via `agent-browser`, engine
3.1.3 commit `b6ba2b05` — bundle sha256 `3d1f6c24…939d` byte-identical pin),
dari vantage sandbox HK (egress 8.212.10.159, Alibaba). Client tidak
dimodifikasi; hasil dipublikasikan normal.

## Sesi 1 — PINNED (manual server selection: LUMAJANG NETWORKS / 75239)

- Result: <https://www.speedtest.net/result/20084867851>
- GUID sesi: `b0792ca3-dae2-4286-b766-66403959ba29`
- 334,83 Mbps DL / 104,07 Mbps UL
- Tombol start berlabel "**connection type multi single-server**" — pin manual
  memaksa single-server untuk seluruh stage (konfirmasi runtime atas analisis
  kode V52 "mode manual memaksa single").
- Browser network log (`web-pinned-session-network.json`): **60 request :8080,
  SEMUANYA ke speedtest.lumajangnetworks.my.id** — 24 GET `/download`
  (size 25.000.000 + skala dinamis; total diminta ≈ 628 MB), 16 GET `/hello`,
  10 OPTIONS + 10 POST `/upload`.
- Server-side VPS-1 (`vps1-session-events.jsonl`): 49 conn_open (semua dari
  45.126.249.249 = SNAT edge provider VPS-1, sesuai temuan V61), 7 ws_open,
  **upload teratribusi penuh**: 2× `upload_stats_done` lane `ws`, frame
  terakhir `b=185.221.120` (≈ UL 104,07 Mbps × ~15 s ✓).
- **GAP ATRIBUSI (temuan baru)**: **NOL** event akuntansi per-sesi untuk ~628 MB
  download. Engine web MENYERTAKAN `?guid=<uuid-sesi>` pada SETIAP request
  download (`GET /download?nocache=…&size=25000000&guid=b0792ca3-…`), tetapi
  lane `/download` (internal/httpapi) mengabaikannya — berbeda dengan lane
  upload yang memanfaatkan `?guid=` (V45). **Fixed in-code sesi ini**
  (cherry-pick-lane `DownloadSessions`; lihat
  [V63_DL_REAL_FLEET_EXECUTION.md](../../../report/V63_DL_REAL_FLEET_EXECUTION.md) §4).
- VPS-2: nol koneksi sesi ini.

## Sesi 2 — AUTO (tanpa pin, pemilihan otomatis)

- Result: <https://www.speedtest.net/result/20084909854>
- GUID sesi: `ea9a6f7f-4dd8-45c9-a70c-4697d16dfe15`
- Browser network log (`web-auto-session-network.json`), difilter per-GUID:
  - **DL: 103 GET `/download` ke 4 endpoint HK** (native round-robin pool,
    `numServers:4` hardcoded):
    - speedtest21.hkbn.net (65463): 1.218.102.579 B
    - hk1.speedtest.gslnetworks.com (48446): 833.599.993 B
    - speedtest.hkg.fdcservers.net (28912): 793.807.084 B
    - kami.smartone.com (35791): 565.791.029 B
    - **Total 3.411.300.685 B (≈3,41 GB)**
  - **UL: 78 OPTIONS + 78 POST `/upload` 100% ke SATU host** (hk1.speedtest
    .gslnetworks.com — pemenang PONG) — upload tetap single-server pada sesi
    yang download-nya 4-endpoint. Reproduksi persis pola V53 E-D (146/146).
  - 29 GET `/hello` (probe kandidat).
- **Kedua F-Node operator MENERIMA NOL trafik** — server-side VPS-1 dan VPS-2:
  0 event untuk GUID `ea9a6f7f` (diverifikasi dari metrics.jsonl offset
  baseline 216.147 / 317.996). Dari vantage HK, kandidat config-sdk = 10 server
  HK (`config-sdk-vantage-hk.json`); node operator berjarak 2105/2025 km —
  tidak masuk top-4 (konsisten baris G3-A V53).

## Interpretasi (batas jujur)

1. **Reference A (Web Native RR) reproduced same-day**: mekanisme hidup —
   download auto tersebar ke 4 endpoint, GUID tunggal, hasil valid.
2. **Ko-okurensi 2 node operator dalam satu pool web: masih NOT_RECORDED** —
   prasyarat R1 (registrasi same-metro relatif vantage klien) belum terpenuhi.
3. **Pin manual = single-server total** — Reference A hanya relevan pada sesi
   auto; pengguna yang mem-pin server tidak mendapat distribusi.
4. Bukti server-side per-sesi untuk sesi web kini mungkin SETELAH fix atribusi
   lane `/download` (sebelumnya hanya UL yang teratribusi).
