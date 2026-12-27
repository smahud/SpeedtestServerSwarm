# V52 Agent 1 — Static Sweep Findings (CLI 1.2.0.84 & 1.3.0.102, Linux x86_64)
Metode: `strings -t x -n 4` (offset file), `objdump -d` penuh, xref string manual (rip-relatif utk 1.3.0 PIE; absolute utk 1.2.0 non-PIE, vaddr = offset+0x400000).
Offset format: [file-offset 1.3.0] / [vaddr 1.2.0 = offset+0x400000].

## A. Multi-server engine (2a)
| Kunci/string | 1.2.0 | 1.3.0 | Status |
|---|---|---|---|
| `connectionStrategies` | 0x1d5bf6 | 0x1a04a8 | OBSERVED |
| `connectionStrategies: invalid scope '` | 0x1d5b24 | 0x1a04bd | OBSERVED |
| `Connection strategy '`/`': invalid scope '`/`': no type provided` | 0x1d5a57+ | 0x1a04e3+ | OBSERVED |
| Nilai tipe: `single-server`, `round-robin`, `skip`, `same-server` | 0x1d5a94..0x1d5abe | 0x1a0520..0x1a054a | OBSERVED |
| `numServers` | 0x1d5ab3 | 0x1a053f | OBSERVED |
| `same-server` hanya utk scope reconnect: "Connection strategy 'same-server' is only valid for the reconnect scope" | 0x1d5aca | 0x1a0556 | OBSERVED |
| Scope `initial` / `scaled` + "No connection strategy defined for scope " | 0x1d3726/0x1d3758 | initial @0x1a0313; `failed-exceeds-scaled` @0x1a041a | OBSERVED |
| `firstServerIndex` | ABSENT | 0x1a1f9d | OBSERVED (1.3.0 only) |
| `reconnectionStrategy` | ABSENT | 0x1a1fae | OBSERVED (1.3.0 only) |
| `SameServerConnectionStrategy may only be used to reconnect` | 0x1d4fc7 | 0x1a2104 | OBSERVED |
| RTTI: `N5Ookla6Config18ConnectionStrategyE`, `LookupConnectionStrategy`, `SingleServerConnectionStrategy`, `RoundRobinConnectionStrategy`, `SameServerConnectionStrategy` | 0x1d3b00+ | 0x18f640+ | OBSERVED |
| `serverHTTPFallback` | 0x1d2339 | 0x1a2e80 | OBSERVED |
| `serverCount` (dalam konteks LoadedLatency) | 0x1d9f63 | 0x1a17d1 | OBSERVED |
| Changelog md: "Added experimental support for multi-server testing" = rilis 1.2.0 (2022-07-27) | speedtest.md:246 | speedtest.md:256 | OBSERVED |
| `multi-server`/`multiserver` literal | ABSENT | ABSENT (hanya di speedtest.md changelog) | OBSERVED-absent |

## B. Address/endpoint handling (2b)
| Kunci | 1.2.0 | 1.3.0 | Status |
|---|---|---|---|
| `url2`,`url3`,`host2`,`host3` | ABSENT | ABSENT | OBSERVED-absent |
| `alternate`*, `candidates`, `addressLimit`, `dialCandidates`, `maxAddresses`, `candidateCount` | ABSENT | ABSENT | OBSERVED-absent |
| `endpoints`,`addresses` (sebagai config key) | ABSENT | ABSENT | OBSERVED-absent |
| `getaddrinfo() thread failed to start` | 0x1df9b7 | — | OBSERVED |
| RTTI `N5Ookla13INameResolver15m_getAddrInfoFn...` + `Ookla::Posix::startLookup` (lambda thread state) | — | 0x191a80/0x191d60 | OBSERVED |
| `Resolved address %d: %s` | 0x1d8561 | 0x1a14a2 | OBSERVED |
| `Failed to convert resolved address #%d to a ip string` | 0x1d8579 | 0x1a14ba | OBSERVED |
| `Disabling AAAA DNS records` | 0x1d780f | 0x1a1411 | OBSERVED |
| `DNS lookup of %s didn't complete dual-stack in %d ms, using IPv4-only` | — | 0x1a142c | OBSERVED (1.3.0) |
| HAPPY_EYEBALLS strings (`happy eyeballs timeout expired, start next attempt`, `next HAPPY_EYEBALLS timeout in %ldms`, `happy eyeballing to %s %s:%u`, `HAPPY-EYEBALLS`) | ABSENT | 0x1ac0f6..0x1ac5b5 | OBSERVED (1.3.0 only) |
| DoH: `Could not DoH-resolve: %s`, `DoH: %s type %s for %s`, `DoH A:`, `DoH AAAA:`, `[DoH] error creating addrinfo` | 0x1e1b10+ | 0x1a6d18/0x1aa7d4+ | OBSERVED |
| `cache negative name resolve for %s:%d type=%s`, `Host %s:%u resolved IPv%c: %s`, `re-queueing query %s for AF_UNSPEC resolve` | — | 0x1a6c68+ | OBSERVED |
| Regex URL parse: `^([a-zA-Z]+):\/\/([^\/:]+)[:]?(\d*)((?:[^\/]*\/)+)(.*)$` | 0x1d5070 | 0x1a017a | OBSERVED |

### B.1 Resolver limit (disassembly, klaim V40 "0x9634e limit=1")
1.3.0 @0x9634e: `movl $0x1,-0x388(%rbp)` — VERIFIED (instruksi persis ada).
  - 0x9635d: `cmpb $0x0,0x9d(%rbx)`; 0x96366: `mov 0x98(%rbx),%eax` → limit DIOVERRIDE dari objek config (u32 @+0x98, gated bool @+0x9d) — VERIFIED.
  - Kepala loop 0x9637c-0x96388: counter @-0x380 dibandingkan limit @-0x388; `jle 0x96fa8` (exit) bila limit<=i → hanya `limit` (default 1) alamat ter-resolve yang diproses/diumumkan — VERIFIED (struktur loop), semantik "address consideration limit = 1" INFERRED-kuat.
  - Logging "Resolved address %d: %s" (ref 0x96b3b) berada DI DALAM loop ter-limit → jumlah alamat yang diumumkan juga terpotong oleh limit — OBSERVED (loop); konsistensi dengan klaim V40 "daftar penuh tetap direkam (DnsQueryRecorder)" = PARTIAL (RTTI `N5Ookla16DnsQueryRecorderE` @0x18fd60 ada, tapi jalur perekaman penuh tidak terbukti di fungsi ini).
1.2.0 fungsi padanan @0x492420: `movl $0x1,-0x118(%rbp)` di 0x49243e HANYA indeks log (mulai #1), `incl` di 0x4925ce; TIDAK ADA pembanding limit pada kepala loop (exit saat iterator vtable+0x10 NULL) → 1.2.0 memproses SELURUH daftar addrinfo — VERIFIED (absennya bound check). Caller 0x48b16f hanya mengoper 1 arg (tanpa objek config limit) — VERIFIED.
→ Perbedaan versi: limit-alamat = 1 adalah struktur 1.3.0; 1.2.0 mengumumkan semua A record (pemakaian di dialer 1.2.0 tidak dianalisis dinamis — NOT-TESTED).

## C. Protocol messages (2c) — kedua biner
(1.2.0: offset file = vaddr−0x400000; contoh: file 0x1d8854 = vaddr 0x5d8854. 1.3.0 PIE: offset ≈ vaddr.)
Netgauge: `HI` (1.2.0 file 0x1d88ba, 1.3.0 ~0x1a2c8f raw), `Protocol error: Did not receive HELLO; input:%s result:%s key:%s` (1.2.0 file 0x1d88bf / 1.3.0 0x1a2cff), `PING `, `DOWNLOAD ` (1.2.0 file 0x1d8a2a / 1.3.0 0x1a2dc5), `UPLOAD ` (1.2.0 file 0x1d9b1a / 1.3.0 0x1a30dc), `GETIP` (1.2.0 file 0x1d2629 / 1.3.0 0x1a2e1b), `YOURIP` (1.2.0 file 0x1d2640 / 1.3.0 0x1a2e22), `Failed parse ip response: %s [%s]` (1.3.0 0x1a2e29), `CAPABILITIES` (1.2.0 file 0x1d8854 / 1.3.0 0x1a2fd8), `UPLOAD_STATS` + format `UPLOAD_STATS %1% %2% %3%` (1.2.0 file 0x1d84b2/0x1d8f90; 1.3.0 0x1a2fe6/0x1a2ff3), `PLOSS `/`INITPLOSS` (1.2.0 file 0x1d9991/0x1d997c; 1.3.0 0x1a302d/0x1a33ea) + UDP `ME %d %d`/`LOSS %d %d %s %lld`/`RECV %d %lld`, `TRACEROUTE ` + ` CONFIG ` (1.3.0 0x1a2fad/0x1a2fb9), `Loaded latency: Hello handshake failed with the server` (1.2.0 file 0x1d8d18 / 1.3.0 0x1a3371). `QUIT`/`BYE`: ABSENT kedua biner. `extcredentials`: ABSENT. `jwt`: ABSENT. `clientAuthToken`: hanya 1.3.0 @0x1a17c1. Status: OBSERVED.
Catatan emisi server (OoklaServer 2.11.5.2): `CAPABILITIES ` + tabel 2 entri `SERVER_HOST_AUTH`(0xc056d9) + `UPLOAD_STATS`(0xc056ea) — OBSERVED.
Konsumen klien: `SERVER_HOST_AUTH` ABSENT di 1.3.0 strings (VERIFIED, count=0); di 1.2.0 hadir 1x di string (0x1d84a1) dengan tepat-satu pointer di data pada file-offset 0x269340 (vaddr 0x669340) dan NOL referensi kode (grep disasm `0x669` = 0) + nol pointer lain → tabel pointer tak-teregolasi. VERIFIED (klaim V40-3 terkonfirmasi ulang).

## D. Config/endpoint URLs (2d)
- `https://cli.speedtest.net/api/cli/config` — 1.2.0 @0x1c66df, 1.3.0 @0x19b85d. OBSERVED
- `http://www.speedtest.net/api/embed/api.php` (fallback save legacy) — 0x1ccfca/0x19da82. OBSERVED
- `www.speedtest.net` (host pengecekan) — 0x1cd405/0x19e55c. OBSERVED
- `install.speedtest.net`: ABSENT di kedua biner (hanya kanal download). OBSERVED-absent
- Kunci config `app.*` yang diparse: `app.traceLevel`, `app.customerName`, `app.ispName`, `app.licenseKey`, `app.saveTestResultUrl`, `app.resultFormat`, `app.gdpr.message`, `app.gdpr.acceptTimeout`, `app.license.message`, `app.license.version`, `app.identifier`, `app.version`, `app.build`, `app.platform`; ditambah `message.text`, `message.priority` (nilai `warning`, `fatal`) — 1.2.0 @0x1ccdc5+, 1.3.0 @0x19e4ad+. OBSERVED
- Kunci suite: `suite.global.engine`, `suite.global.dynamic`, `suite.global.loadedLatency`, `suite.global.deviceDiscovery`(1.3.0), `suite.global.dns`+`attempts`(1.3.0), `suite.testStage.serverSelection`, `suite.testStage.latency`(+`pingCount` 1.3.0), `suite.testStage.packetLoss`, `suite.testStage.upload`, `suite.testStage.download`, `suite.stages`(1.3.0, "expected an array"; nilai stage: `primer`,`httpDownload`,`traceroute`,`metadata`,`packetloss`,`cpumetrics`,`loadedlatencyTcp`,`loadedlatencyUdp`), `testDurationSeconds`, `networkTimeout`, `transferFlags`, `packetLossDelayMicroseconds`, `packetLossSendCutoffPercentage`, "Engine config json parsing failed." OBSERVED
- Field objek server (log debug "Added server:"): `id`, `port`, `url`, `host`, `name`, `sponsor`, `country`, `rank`, `lat`, `lon`, `isSponsored`/`sponsored`, `adjustment`/`sponsorAdjustment` — 1.2.0 @0x1d51ad..0x1d523c; 1.3.0 @0x1a037b..0x1a03e1. OBSERVED
- `server_ids`/`search` sebagai parameter API: ABSENT (`search` @0x19ad4c 1.3.0 = token resolv.conf musl). OBSERVED-absent
- Opsi CLI (man 1.3.0): `-L/--servers` (list), `-s/--server-id=id`, `-o/--host=hostname` ("Specify a server from the server list using its hostname"), `--selection-details`, `-f/--format`, `--progress`, `-I/--interface`, `-i/--ip`, `--ca-certificate`; 1.3.0 tambah `listen` ("Start a local server, listening on the specified port, instead of running a test"), `cpu-metrics`, `tcp-info`, `delta-perf`. `-o`/`-s` hanya memilih DARI daftar config (error strings: "Cannot find host in configuration", "Cannot find serverid in configuration", "Cannot find url in configuration"). OBSERVED
- `settings.json` lokal: "Retrieving configuration from file: settings.json" (kedua biner) — OBSERVED (kontrol point lokal, bukan server-side).

## E. Resolver/dial behavior (2e)
- Sudah dibahas B.1. Tambahan 1.3.0: `Host %s:%u resolved IPv%c: %s`, `Name '%s' family %d resolved to '%s' family %d`, `cache negative name resolve`, `announcing resolve to application`, `application aborted resolve`, `Resolve IP address '%s' found is illegal`, `happy eyeballing to %s %s:%u`, `check for next AAAA address: %s`, `[%s] still waiting %ldms for AAAA result` — OBSERVED.
- 1.2.0: `getaddrinfo() thread failed to start` — OBSERVED; string happy-eyeballs ABSENT — OBSERVED-absent.

## F. Feature flags / env vars (2f)
- `SPEEDTEST_*`, `OOKLA_*`, `getenv` literal: ABSENT di kedua biner → tidak ada env-var spesifik produk yang di-dokumentasi oleh strings. OBSERVED-absent (TIDAK menutup kemungkinan var libc standar via musl).

## G. Apakah CLIENT mem-parse endpoint dari respons SERVER per-koneksi? (2g — pertanyaan decisif)
- Semua sumber endpoint client berasal dari JSON config Ookla: objek server (id/host/url/...) diparse dari `cli.speedtest.net/api/cli/config` (boost::property_tree; regex URL; log "Added server:"). OBSERVED
- Kanal netgauge per-koneksi (HI/HELLO/GETIP/YOURIP/CAPABILITIES/PING/DOWNLOAD/UPLOAD/PLOSS/UPLOAD_STATS) TIDAK memiliki string indikatif parse host/url/port dari respons server. YOURIP hanya mem-parse IP klien sendiri ("Failed parse ip response", field `interface.externalIp` di laporan hasil). OBSERVED strings; INFERRED semantics.
- `SERVER_HOST_AUTH` (satu-satunya token kapabilitas yang membawa nama "HOST") TIDAK dikonsumsi kedua versi (lihat §C). VERIFIED.
- Tidak ada string "redirect/moved/alternative host" pada jalur netgauge (string redirect yang ada milik libcurl utk HTTP API). OBSERVED.
→ VONIS (statis): TIDAK ADA bukti bahwa client mem-parse alamat/URL/endpoint dari respons server per-koneksi; satu-satunya endpoint universe = config API Ookla. INFERRED-kuat (statis; tanpa dynamic trace).
