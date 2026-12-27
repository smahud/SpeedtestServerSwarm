# V53 — Logical Identity & Endpoint Delegation (identitas logis dan delegasi endpoint fisik)

**Document ID:** SSC-V53-IDENTITY · **Tanggal:** 2026-12-28 · **Mandat:** §9 (Workstream E)

## 1. Peta identitas lengkap (dengan bukti V53 segar)

| Entitas | Bentuk | Siapa yang mengeluarkan/mengonsumsi | Bukti |
|---|---|---|---|
| Official Server ID | `75239` (VPS-1) / `16143` (VPS-2) — SATU `host:port` per ID pada SEMUA plane data platform (JSON CLI, config-sdk 13-field, XML desktop, array legacy) | Ookla platform; dikonsumsi seluruh klien | probe segar 4 plane (A1/A2/L) |
| Identitas logis yang dilihat klien | server entry pilihan (id+host+name) → hasil `server.ip` klien | klien | E-F result JSON |
| Session UUID | GUID sesi (UPPERCASE di wire): `HI <uuid> [<JWT>]`; web: GUID lintas host pada sesi round-robin | klien membuat; server registry (V47) | E-F (GUID match 353 event); E-D (satu GUID 4 host) |
| `result.id` | GUID hasil == session uuid (bentuk kanonis) | klien → platform save | E-F |
| SERVERID server | respons metadata instan; menurut `OoklaServer.host.id` (H52-11) | server | lab S4 V52 |
| Physical Node ID | `n-41c463c2…` (swarm), registry controller | swarm | MCP spot-check |
| Connection / worker | port sumber klien per koneksi (38 koneksi per sesi CLI; 268 request web multi) | socket-level | E-F metrics; E-D CDP |

**Yang TIDAK ada di model data platform mana pun:** satu Server ID dengan ≥2 endpoint pengukuran; field cluster/alias/referral; token delegasi endpoint. (VERIFIED-absent pada empat plane data + katalog emisi V52 551 respons.)

## 2. Jawaban langsik pertanyaan mandat §9: "75239 → identitas VPS-1 → banyak endpoint fisik"

**TIDAK ADA mekanisme sah hari ini, di level manapun:**

1. **Level protokol (server→klien):** RE-6 (V52, dinamis) — nol field alamat; V53 menambah: nol parser endpoint pada 20 biner CLI + desktop + Android engine; nol `getResponseHeader` web. Kanal "server mengumumkan endpoint lain" tidak eksis.
2. **Level data platform:** satu host per server ID di semua plane (4 format data diprobe segar). Mengubah/menambah A record pada hostname registrasi = menambah alamat UNTUK HOSTNAME TERSEBUT (dipin per klien; E-A/E-B2; bukan endpoint terpisah yang dilihat klien sebagai server berbeda).
3. **Level konfigurasi klien:** strategy multi-server bekerja atas LIST server (round-robin `std::vector<Ookla::Config::Server>`) — mengubah "siapa saja dalam list", bukan "mewakili list oleh satu identitas".
4. **Level registrasi:** node tambahan = server ID baru (multi-identitas, bukan delegasi). Klien web auto yang round-robin MELIHAT beberapa identitas (E-D: 4 server berbeda; hasil disimpan dengan atribusi per serverId — klien tetap jujur bahwa 4 server terlibat).

## 3. Konsekuensi jujur atas bingkai "identitas logis tunggal"

- Jalur H52-10 (multi-registrasi) MEMBERIKAN distribusi multi-node per sesi (download) tetapi **BUKAN pemenuhan §1.1 mandat** ("klien harus melihat satu identitas logis"): klien melihat kandidat resmi yang berbeda-beda. Ini sudah dinyatakan V52 dan V53 menguji ulang pondasinya (E-D) — kesimpulan TIDAK berubah.
- Jalur Speedtest Custom Premium ("testing against your own private servers", documented Ookla) menyerahkan pool = jaringan node operator, dengan identitas tes = brand/licensee (BINGKAI IDENTITAS YANG SAH LAIN, resmi Ookla). Ini adalah satu-satunya mekanisme yang pernah terdokumentasi resmi di mana pemilik server mengendalikan pool multi-node pada klien resmi Ookla — namun mengganti bingkai identitas speedtest.net/75239. (CONDITIONAL; lihat ARCHITECTURE_PROPOSAL §4.)
- Delegasi identitas sejati (satu ID → N endpoint) membutuhkan permukaan platform yang belum ada; jika platform memperkenalkannya (mis. cluster API), watch P0 mendeteksinya (semua plane data diprobe tiap siklus).

## 4. Attribusi vs identitas (dipisah tegas untuk mencegah kebingungan G3-C)

Atribusi per-node dalam satu sesi TIDAK memerlukan identitas tunggal: E-D menunjukkan satu GUID lintas 4 host dengan byte per server (payload save `connections.download[]`), dan E-F menunjukkan server-side per-UUID accounting pada node tunggal. Maka "bukti kelas G3-C" tersedia pada hari mekanisme multi-node benar-benar hidup — atribusi BUKAN bottleneck; endpoint-control klienlah bottleneck (reversed dibanding dugaan awal proyek).
