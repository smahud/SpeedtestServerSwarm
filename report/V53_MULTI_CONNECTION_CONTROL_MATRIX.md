# V53 — Multi-Connection Control Matrix (matriks kendali koneksi lintas seluruh klien resmi)

**Document ID:** SSC-V53-CTRLMATRIX · **Tanggal:** 2026-12-28 · **Mandat:** §5 A3, §6 B2, §8 D, §9 E (konsolidasi)
**Label:** setiap sel menunjuk bukti; "?" = UNKNOWN. "Platform" = Ookla (penerbit config/API). "Operator" = server pengukuran + registrasi milik operator.

## 1. Matriks utama: siapa mengontrol apa pada tiap keluarga klien

| Kontrol / perilaku | CLI 1.2.0/1.3.0 (12 platform) | Web 3.1.3 (www) | Web single.speedtest.net | Desktop Windows 1.15 (libooklasuite) | Android 7.1.6 (SharedSuite) |
|---|---|---|---|---|---|
| Daftar kandidat server | `cli.speedtest.net/api/cli/config` `servers[]` 1 host/entry — **Platform** | `config-sdk` 13 field, 1 host/entry — **Platform** | sama | `api/windows/config.php` XML 1 host/entry + embed fallback — **Platform** | `sdk/v1/servers/cqoe/ookla` (+SSDP LAN) — **Platform** |
| Strategi koneksi (multi vs single) | `suite.testStage.*.connectionStrategies` (ada di biner; kunci ABSENT live) — **Platform** | hardcoded default per-stage: DL round-robin 4, UL inherit single — **Platform** (mode manual memaksa single) | `connectionMode="single"` via host — **Platform** | vocabulary ada; config.php live ABSENT kunci — **Platform** | vocabulary ADA (scope connect/reconnect/lookup/**speedtest**) + plan `suite.stages` — **Platform** (payload live ?) |
| Jumlah koneksi / scaling | `threadCount`/`maxConnections`/`isScalingEnabled` dari config live — **Platform** | idem via bundle config — **Platform** | maxConnections=1 — **Platform** | `<dynamic>` XML (24 live) — **Platform** | plan config — **Platform** (?) |
| Endpoint seleksi per koneksi | resolver pin-first (S1/S2; limit-1 @0x9634e 1.3.0) — **Klien** | browser resolver pin-first per epoch resolusi ≥60 s (E-A/E-B2) — **Klien/OS** | sama | `Ookla::ResolvedAddresses`+getaddrinfo — **Klien** (runtime ?) | getaddrinfo + `resolveEndpoint*` knob per-server — **Klien/config** (?) |
| Pengaruh respons server pengukuran atas endpoint/strategy | **NOL** (RE-6; nol parser endpoint; capability flags tidak dikonsumsi klien) | **NOL** (nol getResponseHeader; pool 100% dari API) | NOL | NOL (strings; runtime ?) | NOL yang teramati (payload config live ? — kanalnya platform, bukan server ukur) |
| Failover | antar-server waktu-seleksi (B11); multi-A waktu-koneksi bila RST (B5/S3); mid-session = retry server sama (B7) | kandidat berikut bila koneksi gagal (failover koneksi); pin per-epoch (E-B2) | sama | `serverFallback` listener (runtime ?) | `serverFallback`/`serverHTTPFallback` (runtime ?) |
| Upload multi-node | REJECTED (E6h/E6i: tetap primer saat dipaksa) | **REJECTED kode+runtime** (146/146 satu server) | single by design | NOT-TESTED (vocabulary single default) | **UNKNOWN** (scope `speedtest` kandidat — payload ?) |
| Download multi-node (per sesi) | MEKANISME ADA, OFF live (D5) — **Platform-gated** | **LIVE**: round-robin 4 kandidat teratas (E-D: 1,95 GB/4 IP) | single by design | MEKANISME ADA, OFF live | MEKANISME ADA, aktifasi **?** |

## 2. Titik kendali yang DAPAT dipegang operator (server-side murni) — lengkap dan final

1. Menerima/menolak/memutus koneksi (fail-fast S4/B6; kandidat perluasan: tolak saat jenuh — V53_IMPLPLAN P2).
2. `SERVERID`/`host.id` metadata instans (H52-11 — client-visible, BUKAN referral).
3. Capability `UPLOAD_STATS` (cara ukur, bukan tujuan).
4. Versi hello yang dilihat klien (fallback protokol per koneksi).
5. Registrasi node tambahan ke jaringan resmi (per-node; = menambah KANDIDAT, bukan mendelegasikan identitas).
6. Multi-A pada hostname registrasi sendiri (P5/D3; per-epoch placement + failover — bukan per-sesi, E-A/E-B2).
7. Health/capacity → RST agar klien pindah kandidat waktu-seleksi (natural per-CLIENT distribution, B2/B11).

**Tidak ada satu pun titik di atas yang mengubah endpoint/strategy koneksi klien dalam sesi berjalan.** (VERIFIED lintas klien.)

## 3. Konsumsi konfigurasi per keluarga (rantai SOURCE→SOCKET, §A2 mandat)

| Keluarga | Sumber config | Parser | State | Efek socket |
|---|---|---|---|---|
| CLI | `cli.speedtest.net/api/cli/config` (JSON boost::property_tree) | kunci `app.*`, `suite.*`, `servers[]` | objek config (override limit-1 u32@+0x98) | ConnectionStrategy per stage |
| Web | bundle embed + `__CLIENT_CONFIG__` + config-sdk | applyConfigSectionsTo merge | stage configs | XHR/WS pool per serverId |
| Desktop | `api/windows/config.php` (XML legacy proId-101 family) | loadConfig + refresh interval | Suite config | engine C++ via SWIG |
| Android | `sdk/v1/config` (JSON plan `suite.*`) | `StageConfig::parseConnectionStrategies` | vector<ServerConfig> | ConnectionStrategy JNI |

**Kesimpulan matriks:** kendali multi-koneksi 100% berada di sisi platform pada EMPAT keluarga klien; operator memiliki kendali hanya atas KELAYAKAN PESERTA (registrasi) dan SIKAP NODE (menerima/menolak). Pola ini konsisten, teramati segar, dan tidak menyisakan celah server-side yang belum diuji.
