# V52 — G3 Hypothesis Register (register hipotesis distribusi; status berlabel, dengan kondisi reopening)

**Document ID:** SSC-V52-HYPOREGISTER · **Tanggal:** 2026-12-27/28 · **Mandat:** V52 §10 (rekonsiliasi), §16 (aturan status)
**Label status:** DISCOVERED / OBSERVED / PROTOCOL_SUPPORTED / CLIENT_SUPPORTED / SERVER_CONTROLLABLE / EXPERIMENTALLY_CONFIRMED / IMPLEMENTABLE / REJECTED / UNKNOWN (+ label bukti OBSERVED/VERIFIED/INFERRED/…).

## A. Register warisan (audit ulang, tanpa mengulang mekanis)

| ID | Hipotesis | Status lama | Audit V52 | Catatan |
|---|---|---|---|---|
| R1–R5 | SAED: referral endpoint via respons protokol (native referral, MPTCP subflow, SVCB/HTTPS, dsb.) | INFEASIBLE (RE-6) | **REJECTED — diperkuat dua sisi baru**: (1) katalog emisi dinamis 551 record (lab binary resmi, TCP/TLS/HTTP/WS/UDP) nol field alamat; (2) parser endpoint absen di CLI 1.2.0+1.3.0; (3) web engine nol header-read/nol Location. | RE-6 kini VERIFIED dinamis, bukan sekadar statis |
| X1 | Refusal-poisoning per-dial mid-sesi di bawah multi-A memindahkan koneksi berikutnya ke record A berikut | RUNTIME_PENDING (V42) | **REJECTED (runtime V45/V46)** — penolakan mid-sesi → retry host sama → abort; tidak pernah maju node | dikuatkan verifikasi statis limit-1 @0x9634e (1.3.0) |
| X4/X5 | Failover seleksi antar-server; delay race per-koneksi | tersedia (seleksi) / tertutup (race) | **tidak berubah** — failover seleksi = availability bukan distribusi; netem ×4 menutup race | V49 link 3/5 HOLDS |
| B12/D5 | Engine multi-server CLI diaktifkan config Ookla | default OFF | **HOLDS** — kunci D5 SEMUA absent pada config live 2026-12-27 (probe segar); mesin ADA di biner (round-robin/numServers/firstServerIndex/reconnectionStrategy + scope initial/scaled/reconnect; `failed-exceeds-scaled` baru di 1.3.0) | WATCH: hanya Ookla yang bisa menyalakan |
| D6/W4 | Jalur http-download stage; knob addressLimit | absent | **HOLDS** — probe segar; `addressLimit` tidak ada di biner; override limit-1 hanya objek config internal (u32@+0x98 gated bool@+0x9d) | WATCH |
| url2/url3/host2 | Multi-host legacy Flash-era | mati | **REJECTED definitif** — 3 API diprobe hari ini: tidak ada field; parser nol di biner; nol di bundle | ditutup permanen untuk klien ter-pin |
| 302/307 redirect | Delegasi endpoint via HTTP redirect | N/A untuk CLI (jalur ukur bukan HTTP) | **REJECTED diperkuat**: lab binary resmi NOL respons 3xx (semua string redirect = Poco outbound); web upload POST→GET struktural rusak; web engine nol penanganan redirect | koreksi: "307 host-redirect" lama = milik reimplementation javascript/, BUKAN perilaku reference |
| MPTCP (D7) | Subflow lintas node | tertutup statis | **REJECTED (tidak berubah)** | — |
| Provider fabric / shared VIP / anycast | lapisan jaringan | out-of-scope operator | **tidak dibuka** (V30 §2) | — |
| S3/B5 multi-A registrasi | failover waktu-seleksi | tersedia | **HOLDS**; keputusan pakai = operator (P5/D3); pin-first menahan fan-out | — |

## B. Register baru V52

| ID | Hipotesis | Kelas | Status | Bukti/Asal | Kondisi reopening / tindak lanjut |
|---|---|---|---|---|---|
| H52-01 | **Web client auto menyebarkan DOWNLOAD ke 4 server berbeda dalam satu sesi dengan satu GUID** | client-supported, live | **CLIENT_SUPPORTED + OBSERVED (runtime 2026-11-26) + VERIFIED (kode TODAY)** | capture auto (misaka+hkbn+hkt+netvigator; guid `260ca42b` lintas host); kode round-robin numServers:4 unchanged | Selalu hidup; bukan mekanisme delegasi — pool dari daftar Ookla. Syarat manfaat G3-DL: ≥2 node operator dalam 4 teratas kandidat |
| H52-02 | Web client dapat menyebarkan UPLOAD ke ≥2 server | client-supported? | **REJECTED (kode 3.1.3)** — rantai 5 langkah (inherit single-server; numServers=1; `this.server=servers[0]`; upload-stats Spec ke server sama; manual memaksa single) | `agent2-web/static_mining_code_fragments.md` §4–§5 | Reopen HANYA jika engine web baru memuat `upload.connectionStrategies` di surface resminya — cek setiap rilis bundle |
| H52-03 | Kanal pesan config `message.text/priority` (`warning`,`fatal`) = kill-switch versi milik Ookla | platform | **OBSERVED (live+strings); semantik fatal NOT-TESTED** | config API menambah pesan "minimum version supported is 3.6.0" priority warning untuk UA ber-versi | WATCH + risiko deprecasi klien ter-pin; bukan control point operator |
| H52-04 | Perbedaan resolver 1.2.0 vs 1.3.0 (1.2.0 tanpa bound → mengumumkan seluruh addrinfo) membuka multi-A di 1.2.0 | refinement | **REFINED, bukan pembuka** — runtime S1/S2 (1.2.0, 3/3) sudah pin-first | disasm 0x492420 vs 0x9634e | Tidak ada tindak lanjut runtime baru yang dibutuhkan; generalisasi klaim X3 dipersempit ke 1.3.0 |
| H52-05 | Field baru config-sdk `clientAuth{token}` + `guid` akan dikonsumsi engine web berikutnya (paralel JWT CLI) | platform-watch | **OBSERVED (diabaikan 3.1.3)** | api_configsdk responses | Reopen differential saat bundle berubah (release-day instrument V47) |
| H52-06 | `single.speedtest.net` = mode koneksi tunggal resmi (HOST_SUBDOMAIN_SINGLE) | platform | **OBSERVED (host live; jalur kode `setSingleConnectionTest`)**; run penuh NOT-TESTED | bundle + host 200 | Dokumentasi permukaan resmi multi/single; relevan sebagai bukti bahwa mode koneksi dikendalikan PLATFORM |
| H52-07 | Sinyal re-rilis klien: peringatan "minimum 3.6.0" + kanal artefak yang berubah status antar-vantage | platform-watch | **OBSERVED** | config API + probe 403/200 lintas vantage | Re-probe kanal + differential hari-rilis (instrumen V47) |
| H52-08 | Klien mobile/desktop resmi punya mekanisme multi-endpoint yang berbeda | klien lain | **UNKNOWN/BLOCKED** — tidak ada kanal artefak sah dari sandbox | — | Butuh artefak resmi (APK/IPA/desktop) + analisis terpisah; di luar jangkauan sesi ini — dicatat sebagai batas vonis |
| H52-09 | Engine web berubah sejak 2026-11-26 | watch | **VERIFIED UNCHANGED** (3.1.3, commit b6ba2b05) | bundle TODAY sha256 3d1f6c24… | — |
| H52-10 | Multi-registrasi node operator di satu metro mendominasi pool 4-server web klien lokal → DL multi-node operator dalam satu sesi | arsitektur-operator | **HYPOTHESIS (INFERRED)** — node hari ini beda kota (Lumajang vs Kudus ~600 km) | logika pool + geolokasi entri | Percobaan hanya mungkin dengan registrasi baru (keputusan operator; hosting approval Ookla per node) — bukan pekerjaan lab |
| H52-11 | `OoklaServer.host.id` dapat jadi kanal identitas terlihat-klien (koreksi X15) | server-knob | **OBSERVED (lab S4)** — SERVERID mengikuti host.id | lab :8082 controlled | Hanya metadata instans; BUKAN referral (dilarang mengklaim sebagai mekanisme delegasi) |
| H52-12 | Engine 3.1.3 HTTPS: respons server `x-cors-token` disuntik ke klien via header XHR | control point | **REJECTED (VERIFIED)** — nol `getResponseHeader` di engine | kode L115287–115299 | — |

## C. Disiplin status (§16 dipatuhi)

Tidak ada mekanisme yang dinaikkan status melewati bukti. Tidak ada klaim IMPLEMENTABLE baru. Satu-satunya mekanisme multi-endpoint yang berstatus CLIENT_SUPPORTED + OBSERVED adalah H52-01 (web download round-robin) — dan itu BUKAN mekanisme yang dikendalikan server, bukan delegasi identitas logis, dan tidak menutup kebutuhan upload multi-node.
