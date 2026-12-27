# V52 — Logical Identity & Endpoint Delegation (pemisahan identitas dan delegasi endpoint — analisis berbasis bukti)

**Document ID:** SSC-V52-IDENTITY · **Tanggal:** 2026-12-27/28 · **Mandat:** V52 §1.3, §5
**Basis bukti:** V47_SESSION_IDENTITY_ANALYSIS.md (E1–E8) · trace CLI segar (`data.guid == result.id`, satu `Opening socket`) · lab `host.id→SERVERID` (S4) · kode web (`this.server`, guid lintas server, corsToken) · API list (13 field; nol url2/url3) · SAED gate `docs/architecture/server-advertised-endpoint-delegation.md`.

## 1. Inventaris identitas satu sesi klien resmi (empat sisi: CLI 1.2.0 / CLI 1.3.0 / Web 3.1.3 / server)

| Identitas | Fungsi | Diterbitkan oleh | Muncul di mana | Kasus wire | Umur | Label |
|---|---|---|---|---|---|---|
| **Session UUID** `U = UPPERCASE(result.id)` | identitas pengukuran | **config API Ookla** (JWT `data.guid`; CLI 1.3.0 & kini juga `guid` top-level config-sdk web — dibaca, web 3.1.3 abaikan) | hello 3-token SETIAP koneksi TCP; `HI <guid>`/`guid=` SEMUA XHR web (lintas 4 server download!); kanal UDP loss `LOSS t seq U` | UPPERCASE | seluruh sesi | OBSERVED (reproduksi segar 2026-12-27: `F6166C36-…` == result.id) |
| **Client auth JWT** (RS256, kid ServerTokenDev-0, iss ookla, aud ookla-server, exp=iat+180s) | bukti sesi sah | config API Ookla | token ke-3 hello (1.3.0+; 1.2.0 = 2-token) | lowercase-b64 | ≤180 s | OBSERVED |
| **Server ID** (integer, mis. 75239) | identitas server logis terdaftar | **platform Ookla** (registrasi host) | server list API; pilihan `-s`; payload hasil | — | perpanjang registrasi | OBSERVED |
| **Logical service host** (`host:8080` per server) | tujuan dial | platform Ookla (field `host`) | dial client (pin A pertama) | — | per registrasi | OBSERVED |
| **Instance UUID** (`SERVERID`, di-override `OoklaServer.host.id`) | identitas instans server (daemon) | server (knob operator) | respons `SERVERID` | lowercase | umur daemon | OBSERVED (lab S4) |
| **Loaded-channel UUID** (per kanal UDP loaded latency) | identitas kanal bufferbloat | client | datagram LOSS/RECV | UPPERCASE | per kanal (2 per sesi teramati) | OBSERVED (V47) |
| **Connection/socketId** (web `socketId`, CLI internal) | identitas koneksi/worker | client | sampel progres web (`serverId`+`socketId`) | — | per koneksi | OBSERVED |
| **serverSelectionGuid** (web) | identitas PERCOBAAN sort kandidat (bukan sesi ukur) | client (uuid4 per percobaan) | payload save | lowercase | per percobaan sort | VERIFIED (kode L100285) |
| corsToken `ct=` | izin CORS khusus deployment | **API Ookla** (header `x-cors-token` config-sdk) | query param koneksi web | — | per config | VERIFIED |

## 2. Jawaban 11 pertanyaan wajib §5.1

1. **Server ID mewakili layanan multi-endpoint?** TIDAK. Entri registrasi = TEPAT satu `host` (13 field, tanpa url2/url3/host2/ipv6/alternate — VERIFIED API live 2026-12-27 di tiga endpoint API). Tidak ada representasi multi-endpoint per ID.
2. **Metadata server memuat >1 endpoint?** TIDAK (sama seperti di atas). Field `url` legacy (upload.php) dibawa objek web tapi tidak dipakai untuk koneksi (VERIFIED kode).
3. **Endpoint berbeda untuk Download vs Upload?** PADA CLI: tidak (satu host semua arah). PADA WEB: **sebagian, oleh client**: download → 4 server (round-robin), upload+UPLOAD_STATS → servers[0], latency WSS → servers[0]. Ini pemisahan arah-pada-level-server-list, BUKAN pemisahan endpoint untuk satu identitas logis. VERIFIED.
4. **Respons server mengalokasikan worker ke endpoint lain?** TIDAK ADA kanal (RE-6 dinamis 551 record; nol parser CLI; nol header read web). VERIFIED.
5. **Client memverifikasi endpoint terhadap identitas logis?** Client memverifikasi TLS untuk hostname yang DI-DIAL (dari daftar), bukan binding identitas-logis→endpoint selain itu. `-o` harus cocok FQDN daftar (`Cannot find host in configuration`). Tidak ada mekanisme "identitas logis terpisah dari host yang didial". VERIFIED.
6. **Mekanisme delegation resmi?** TIDAK DITEMUKAN pada klien ter-pin. SAED (Pattern A/C) tetap INVESTIGATION, tergagal di gerbang R1–R5 (bukti protokol) — V52 menutup gerbang itu lebih rapat lagi (RE-6 dinamis + parser absen dua versi CLI + web). VERIFIED-negative.
7. **Endpoint lain memakai identitas layanan yang sama secara sah?** Satu-satunya mekanisme sah yang ada: **DNS multi-A pada hostname registrasi** (operator punya kendali DNS) — namun pin-first client meniadakan fan-out (B3/B4; 1.3.0 limit-1; runtime S1/S2/X-series). Kecuali itu, TIDAK ADA. VERIFIED.
8. **Session UUID dipakai lintas endpoint?** WEB: **YA secara native** — SATU guid dikirim ke 4 server download berbeda dalam satu sesi (OBSERVED capture; VERIFIED kode). CLI: guid ke semua KONEKSI tapi satu endpoint. Artinya: properti "UUID lintas node" SUDAH dimiliki web client untuk arah download — yang tidak ada adalah pengikatan UUID lintas node ke SATU identitas logis.
9. **Agregasi hasil worker lintas endpoint?** WEB: YA untuk download — payload `connections.download[]` per `serverId`+byte; `servers.download[]` agregat. Server pengukuran tidak bisa "menyerahkan" bytenya ke server lain (atribusi dibangun client). VERIFIED.
10. **Client mensyaratkan server ID sama di seluruh koneksi?** CLI: ya (satu server). WEB: tidak — 4 server ID berbeda dalam satu sesi download. VERIFIED. ⇒ menunjukkan protokol/plattform TIDAK melarang multi-server per sesi; batasnya bukan pada UUID maupun agregasi, melainkan pada **cara pool server disusun** (client-side dari daftar).
11. **Koordinasi server-to-server yang didukung protokol?** TIDAK ADA pesan antar-server di protokol klien. Koordinasi swarm tetap di luar protokol (heartbeat/gossip milik proyek). VERIFIED.

## 3. Tabel pemetaan desain §5.2 (diminta mandat) — status riil

| Identity | Fungsi | Authority (nyata) | Validation (nyata) | Label |
|---|---|---|---|---|
| Logical Server ID | identitas layanan | platform Ookla | daftar resmi; TLS pada host terdaftar | OBSERVED |
| Logical Service Host | host yang didial | platform Ookla (field `host`) | pin A pertama client; TLS SNI = host | OBSERVED |
| Session UUID | identitas pengukuran | config API Ookla (JWT guid) | server register `reg(U)`; case-sensitive UPPERCASE | OBSERVED |
| Worker/Connection ID | identitas koneksi | client | sampel `serverId`+`socketId` | OBSERVED |
| Physical Node ID | identitas VPS | swarm (proyek) | heartbeat ter-tanda-tangan | IMPLEMENTED (fleet) |
| Measurement Endpoint | tujuan koneksi langsung | **daftar Ookla (bukan delegation)** | dial client | OBSERVED |
| Instance UUID (SERVERID) | identitas instans daemon | knob operator `host.id` | tidak dikonsumsi client | OBSERVED |

**Kesimpulan pemisahan identitas:** keenam/sembilan identitas memang TERPISAH secara teknis (client tidak menyatukan session UUID dengan instance UUID, misalnya), TETAPI tidak ada satupun mekanisme resmi yang menghubungkan identitas layanan logis ke lebih dari satu measurement endpoint. Pemisahan identitas YANG DIBUTUHKAN untuk delegasi = "logical server ↔ banyak endpoint" — dan justru hubungan itulah yang tidak disediakan platform manapun hari ini. (VERIFIED-negative; konsisten RE-6, url2/url3 mati, D5 off)

## 4. Implikasi ke arsitektur operator (§1.1 V52)

- Framing "VPS-1 adalah identitas logis; VPS-0/VPS-2 melayani atas namanya" TIDAK dapat direalisasikan pada klien ter-pin hari ini: tidak ada kanal pengikatan identitas→endpoint lain (TLS/protokol/registrasi semuanya 1:1).
- Yang TERSEDIA: (a) setiap node = identitas resminya sendiri (registrasi per node) dan client-lah yang menyebarkan download lintas beberapa identitas (web auto) — identitas logis tunggal TIDAK dijaga; (b) pin-first menahan multi-A; (c) upload satu server.
- `host.id`→SERVERID dan JWT/corsToken adalah instrumen AUTHENTIKASI/identitas instans, bukan delegation — tidak boleh disajikan sebagai mekanisme referral (anti-halusinasi).
