# V53 — Android Reverse Engineering (Agent 3)

**Document ID:** SSC-V53-ANDRE · **Tanggal:** 2026-12-28 · **Mandat:** V53 §7 (C1, C3)
**Objek:** aplikasi Android resmi "Speedtest by Ookla" v7.1.6 (versionCode 267030), paket `org.zwanoo.android.speedtest`.
**Artifacts:** [evidence/v53-mandate/agent3-mobile/](evidence/v53-mandate/agent3-mobile/) (inventaris kanal, temuan RE statis; raw strings TIDAK dikurasi — mengandung token aplikasi bawaan, nilai tidak direproduksi di sini).

## 1. Akuisisi artefak (kanal sah dari lingkungan eksekusi)

- Kanal yang BERHASIL: **Aptoide** (store "appupdater", ws75 API → pool.apk.aptoide.com) — 59.306.855 B, sha256 `8ef7ab13a607…66c3b2`, md5 == katalog; **signature apk = sertifikat Ookla sendiri (CN=Ookla; v1+v2+v3), SHA-1 sertifikat cocok katalog** → biner resmi. Catatan: bundle-id Android yang benar adalah `org.zwanoo.android.speedtest` (bukan com.ookla.speedtest — itu iOS).
- 12+ kanal lain (apkpure, apkcombo, apkfab, apkmirror, uptodown, play.google, evozi, apk.support, apk-dl, …) terblokir/403/404 dari vantage ini — terdokumentasi per kanal di inventaris (bukti status BLOCKED-nya V52 + jalur yang kini terbuka).
- Cross-check hash dua mirror TIDAK tercapai (mirror kedua terblokir); integritas bertumpu pada md5-katalog + signature Ookla asli.

## 2. Engine terukur (VERIFIED-strings pada `lib/x86_64/libandroidsharedsuite.so`)

- Identitas engine: **"Ookla SharedSuite/1.0"** (SWIG binding JNI `Java_com_ookla_sharedsuite_internal_libooklasuiteJNI_*`) — **garis keturunan BERBEDA dari CLI 1.x maupun web 3.1.3**; sekelas dengan `libooklasuite.dll` aplikasi desktop (lihat laporan CLI §3).
- **Mesin multi-server HADIR dan LEBIH KAYA dari web 3.1.3:** kunci JSON `connectionStrategies` (0x100701); **`RoundRobinConnectionStrategy` dengan konstruktor `std::vector<Ookla::Config::Server>`** (0x61c82); setter JNI **`numServers`/`skip`** (0x428bc); **`firstServerIndex`** (0x100716); `round-robin` (0x106234); `same-server` reconnect-only (0xfd913); `reconnectionStrategy` (0x10226f); **empat scope: `connect/reconnect/lookup/speedtest`** (super-set dari CLI initial/scaled/reconnect — ADA scope tingkat-sesi); `LookupConnectionStrategy`; `StageConfig::parseConnectionStrategies` dengan plan JSON `suite.stages`/`suite.global.*` (keluarga plan yang sama dengan CLI).
- **Kendali endpoint per-server yang TIDAK ada di klien lain:** `ServerSelection` dengan feature flag (`SharedSuiteServerSelectionEnabled`, `serverSelectionMethod`, `SelectEndpointMode`), per-server `resolveEndpointMode/MaxConnectCount/ConnectTimeout/DisableAAAA`; resolver `getaddrinfo` (TANPA DoH internal engine); `serverFallback`/`serverHTTPFallback` (listener callback serverStart/Cancel/Complete/Fail/Fallback/complete).
- Unik mobile: **SSDP/UPnP "Speedtest Device Discovery"** (penemuan server LAN) — permukaan yang tidak dimiliki CLI/web; dicatat, bukan jalur G3 (scope LAN perangkat).
- Protokol: HI/HELLO/PING/DOWNLOAD/UPLOAD/UPLOAD_STATS/PLOSS/YOURIP/TRACEROUTE hadir; CAPABILITIES/GETIP/INITPLOSS/QUIT/BYE absen pada strings engine (mungkin diimpor dinamis; TIDAK diklaim).
- Kanal alamat alternatif literal (url2/url3/host2/addressLimit): ABSENT — namun keluarga `resolveEndpoint*` + `serverFallback` adalah padanan fungsional yang lebih kaya (resolusi per-server dapat DIALIHKAN KEPUTUSAN KLIEN berdasar config).

## 3. Control plane mobile (BARU — belum pernah dipetakan V52)

- Endpoint (strings dex): **`https://speedtest-sdk-api-router.speedtest.net/sdk/v1/{config, servers/cqoe/ookla, time, reports}`** — pengiriman **config + daftar server** remote ke engine; plus `www.speedtest.net/api/android.php`, `mobileapi.speedtest.net/androidextra`, mapi/user-api/results; `clientAuth` + `SignedPermissionClaims(jwt=)` pada model SDK. TIDAK ada `cli.speedtest.net`/`api/cli/config`/`ooklaserver.net`/`speedtestcustom`/`licenseKey` — control plane mobile sepenuhnya terpisah.
- DoH Java (`com.ookla.networkstatus` via Cloudflare/Google/Quad9) — VERIFIED decode kueri A www.speedtest.net.
- Token bearer statis ter-embed dalam dex (issuer "api", HS512, kid o2w7oojlvj; tanpa exp terlihat) — **nilai TIDAK direproduksi**; dicatat karena (a) preseden gating remote, (b) kategori yang harus ditangkap secret-scan V53 (§16); rotasi milik Ookla.
- **Kontrak kueri API terpetakan via error-oracle** (lead, 2026-12-28): `/sdk/v1/servers/cqoe/ookla` menuntut `appName, platform, appVersion, deviceGuid, deviceModel` (urutan field ditemukan iteratif); setelah field lengkap → 301 `{"message":"Moved Permanently"}` TANPA Location; `/sdk/v1/config` → 404 tanpa konteks device lebih lanjut; Authorization bearer aplikasi tidak mengubah bentuk. → Payload config live (apakah `connectionStrategies` DIKIRIM ke mobile hari ini) = **UNKNOWN/BLOCKED** dari sandbox; rute pembuka sah: capture trafik aplikasi resmi pada perangkat/emulator milik operator (bukan MITM produksi) — dicatat sebagai eksperimen paling menjanjikan berikutnya.

## 4. Preseden perilaku platform pada mobile (OBSERVED publik)

- iOS release note (via listing App Store): **v7.0.0 "sunsetting the VPN feature and remotely disabling it on older versions"** — preseden KuAT bahwa Ookla melakukan **remote feature-gating** pada aplikasi mobile lewat kanal config mereka. Meningkatkan plausibilitas bahwa mesin multi-server mobile dapat DIAKTIFKAN/dimatikan dari sisi platform tanpa update aplikasi penuh (HYPOTHESIS; tidak diklaim lebih).
- Scope `speedtest` pada vocabulary strategi mobile adalah kandidat mekanisme distribusi tingkat-sesi (termasuk kemungkinan upload) YANG PALING KAYA yang pernah teramati pada klien resmi mana pun — status UNKNOWN sampai payload config live teramati.

## 5. Batas jujur

1. Analisis = strings statis + inventaris; TIDAK ada dekompilasi dalam, TIDAK ada eksekusi APK, TIDAK ada patch/injeksi (§C3 mandat dipatuhi).
2. Abi yang disapu: x86_64 (lib utama); abi lain (arm64-v8a dsb.) TIDAK disapu (satu binary engine dianggap representatif; keterbatasan dicatat).
3. Aktivasi runtime multi-server mobile: NOT-TESTED (butuh device/emulator resmi + capture kanal config).
4. Versi teranalisis 7.1.6 (rilis terkini pada kanal yang berhasil); versi lain mungkin berbeda — watch hash APK masuk siklus P0.
