# V53 — Server Protocol Reverse Engineering (Agent 5-lead + paritas fleet segar)

**Document ID:** SSC-V53-SRVRE · **Tanggal:** 2026-12-28 · **Mandat:** V53 §8 (Workstream D)
**Objek:** reference OoklaServer 2.11.5.2 (pin) vs daemon native operator (3 node produksi) + platform server-list/config planes.
**Metode:** probe pasif + fleet read-only via MCP uaeg + SATU sesi klien resmi genuine (publish normal, disiplin V52) + rekonsiliasi sisi-server. Nol mutasi produksi.

## 1. Kanal reference — UNCHANGED (VERIFIED)

- `install.speedtest.net/ooklaserver/stable/OoklaServer-linux-x86_64-static-musl.tgz` diunduh penuh segar 2026-12-28: sha256 `ce180aa3ed9b3c099713cf37ea2ded48c1f799f47c534ab732e21cea61598159` — **== pin proyek**. Tidak ada versi reference baru; katalog emisi 51-field V40/V52 tetap being the protocol truth (setiap emisi field-classified; NOL field alamat).

## 2. Paritas fleet segar (OBSERVED 2026-12-28, read-only via MCP)

| Node | daemon sha256 | /hello | /capabilities | catatan |
|---|---|---|---|---|
| VPS-1 (75239) | `aa6128a3e693…` | `hello 2.11 (2.11.5) 2026-06-04.1737.7d0993d` | `SERVER_HOST_AUTH UPLOAD_STATS` | speedtestserver 1.6.0-beta.8; port 5060+8080; state di `/var/lib/speedtestserver-node/` |
| VPS-2 (16143) | `aa6128a3e693…` (identik) | identik byte | identik | uptime 18 hari |
| VPS-0 (Controller+node) | (layout berbeda: `/opt/speedtestserver*`) | identik byte | identik | anchor rev 7 (state) |

Paritas daemon referensi-native TERJAGA pada ketiga node — tidak ada regresi; klaim "drop-in binary replacement" tetap berdiri pada bukti hari-ini.

## 3. Rekonsiliasi sesi resmi end-to-end (E-F — atribusi per-sesi per-node, kelas E7)

Sesi resmi CLI 1.3.0.102 `-s 75239` dari lingkungan eksekusi (EXIT=0; dl 629.749.792 B / 12,605 s; ul 163.030.575 B; latency 66,307 ms; loss 0,382%; result GUID `4ac2606c-ba04-4e3e-9df3-83ecd0d23672`; publish normal `result/c/4ac2606c…`).

Sisi server (`metrics.jsonl` VPS-1, read-only): **353 event di bawah UUID UPPERCASE `4AC2606C-…`** (persis GUID hasil, bentuk V47), **38 koneksi berbeda (36 TCP ukur + 2 port lane UDP loss)**, window 22:02:41,5→22:03:07,4 UTC. Distribusi event: `initploss` 1 · `udp_loss` 252 (14.002 B) · `dl_done` 7 (224.000.000 B) · `dl_interrupted` 62 (447.217.952 B) · `ploss` 24 · `upload_stats_done` 1 · `ul_done` 2 (64.000.000 B) · `ul_interrupted` 4 (101.147.413 B).

**Rekonsiliasi byte (aturan §13 mandat: selisih sah dijelaskan, tidak dipaksakan 100%):**
- Download server 671.217.952 B vs klien 629.749.792 B → **1,066×** (server menghitung penuh blok 32 MB per koneksi termasuk blok ter-interrupt yang klien hitung sebagian + framing; kelas selisih sama dengan baris X5 V46 dan baris attributed V47-continuation: 106,4%/101,1%).
- Upload server 165.147.413 B vs klien 163.030.575 B → **1,013×** (uploadBatchSize framing + interrupt tails).

**Konsekuensi Workstream D:** model identitas+atribusi server-side (session registry V47 + metrics per-UUID) TERBUKTI bekerja pada fleet produksi dengan klien resmi segar. Untuk G3, yang hilang BUKAN atribusi — melainkan koneksi lintas-node dalam satu sesi (kendali klien, lihat vonis). Kapabilitas server-side delegation: tetap NOL (RE-6; tidak ada field/property baru pada kanal stable yang unchanged).

## 4. Catatan protocol-plane dari temuan V53 lain yang relevan di sini

1. **Format daftar server desktop** (`api/windows/config.php` live) = XML legacy satu `host:port` per server — konfirmasi ke-4 (CLI JSON / config-sdk 13-field / legacy js array / desktop XML) bahwa model data platform selalu SATU endpoint per server ID. Tidak ada representasi cluster/multi-endpoint pada satu identitas di manapun.
2. **Behavior mobile loss/latency lanes** tidak diuji ulang (B10 tetap: loss channel harus co-located dengan engine serving — tidak berubah oleh V53).
3. Catatan lingkungan: vantage eksekusi teramati share /24 dengan VPS-1 (egress 45.126.249.249 vs node .250) — dicatat demi reproducibility; jalur ukur tetanggung-jawabkan sebagai sesi genuine normal (latensi 66 ms konsisten jalur wajar).

## 5. Penutupan Workstream D

- Pertanyaan mandat "apakah server dapat me-represent 1 identitas logis + N endpoint fisik / worker multi-endpoint": **TIDAK ADA mekanisme pada protokol reference yang unchanged** — katalog emisi V52 (dinamis 551 respons) tetap; tiga control plane tambahan (config.php desktop / sdk-api-router mobile / config-sdk) tidak membawa field cluster. Semua hipotesis kelas D (delegasi via respons server) tetap REJECTED.
- Yang BARU dari V53: bukti bahwa model atribusi per-sesi per-node (sisi server) siap menopang bukti G3 di masa depan hari-platform-aktivasi — atribusi bukan lagi bottleneck.
