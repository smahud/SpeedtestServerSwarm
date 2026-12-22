# V37 — Inventaris fleet read-only (22 Desember 2026, WIB)

Sesi V37 §7 (mandat: "Konfirmasi kondisi VPS0/1/2 secara baca-saja bila
berizin"). Seluruh pemeriksaan melalui kanal MCP uaeg operator
(handshake + `server_info`: UAEG v1.1.6 pada ketiga host) dan HANYALAH
perintah baca-saja: status layanan, digest biner, port listening, baca
journal, listing cron, tanggal sertifikat. Nol mutasi host; nol
kredensial dalam bukti; nol peluncuran client resmi (AUD-36/44 dipegang).

Waktu pengambilan: 2026-12-22T01:25Z–01:26Z (08:25–08:26 WIB).
Jam host terverifikasi seragam (UTC 2026-12-22T01:25:4xZ pada ketiga host).

## Ringkasan

| Pemeriksaan | VPS-0 (controller+node) | VPS-1 (node, F-Node 75239) | VPS-2 (node) |
|---|---|---|---|
| layanan systemd | speedtestserver.service + speedtestserver-executor.service ACTIVE | speedtestserver-node.service + speedtestserver-executor-node.service ACTIVE | speedtestserver-node.service + speedtestserver-executor-node.service ACTIVE |
| digest biner aktif | `2e0ddb46…` == manifest v1.6.0-beta.2 | `2e0ddb46…` == manifest | `2e0ddb46…` == manifest (jalur `/opt/speedtestserver-node`) |
| versi journal | 1.6.0-beta.2 role=controller nodeActive=true | 1.6.0-beta.2 role=node | 1.6.0-beta.2 role=node |
| port listening (ss, TCP) | `*:8080` | `*:8080` + `*:5060` | `*:8080` (satu-satunya — konsisten koreksi V36) |
| `STS_DISTRIBUTOR_BACKENDS` di `.env` | 0 baris | 0 baris | 0 baris (kedua direktori) |
| baris relay journal sejak 2026-12-21 17:30 UTC | 0 | 0 | 0 |
| catatan khusus | cert LE controller valid s.d. 2027-03-11 | startup bersih pasca-reboot 2026-12-22 03:25:43 WIB; `.env` 1127 B 600 root:root; backup relay-removal utuh 1178 B | cron pengukuran + pendamping AKTIF (keputusan operator tetap terbuka); instalasi duplikat TIDAK berjalan |

## Bukti per host (keluaran tersanitasi)

### VPS-0 — speedtest.yapsidarussalam.or.id:3902 (hostname `speedtest`)

```text
===services===
speedtestserver-executor.service loaded active running SpeedtestServerSwarm controller privileged executor (P0-C)
speedtestserver.service          loaded active running SpeedtestServerSwarm controller
===digest===
2e0ddb4667bb1b91c2f8448e6cbd5cab749f16fb245b0d0bb333612efbb8fd33  /opt/speedtestserver/bin/speedtestserver
===ports===
LISTEN 0 4096 *:8080 *:*
===journal=== (sampel baris yang cocok, 5 terakhir)
Des 17 08:56:27 speedtest speedtestserver[672]: 2026/12/17 08:56:27 speedtestserver 1.6.0-beta.2 starting: role=controller nodeActive=true ports=[8080]
===relaykey===
/opt/speedtestserver/.env STS_DISTRIBUTOR_BACKENDS lines: 0
===relayjournal===
speedtestserver relay lines since removal: 0 (journal grep 'V8 ingress-relay|distribution: enabled' sejak 2026-12-21 17:30 = 0)
===cert===
subject=CN=controller.lumajangnetworks.my.id
notAfter=Mar 11 20:36:01 2027 GMT   (sisa ≈ 79 hari; pemantauan renewal tetap item operator)
===clock=== 2026-12-22T01:25:45Z
```

### VPS-1 — speedtest.lumajangnetworks.my.id:3902 (hostname `debian`)

```text
===services===
speedtestserver-executor-node.service loaded active running SpeedtestServerSwarm node privileged executor (P0-C)
speedtestserver-node.service          loaded active running SpeedtestServerSwarm node
===digest===
2e0ddb4667bb1b91c2f8448e6cbd5cab749f16fb245b0d0bb333612efbb8fd33  /opt/speedtestserver-node/bin/speedtestserver
===ports===
LISTEN 0 4096 *:8080 *:*
LISTEN 0 4096 *:5060 *:*
===journal===
Des 22 03:25:43 debian speedtestserver[732]: 2026/12/22 03:25:43 speedtestserver 1.6.0-beta.2 starting: role=node nodeActive=false ports=[5060 8080]
(startup bersih pasca-reboot; tanpa banner relay/distribusi)
===relaykey===
/opt/speedtestserver-node/.env STS_DISTRIBUTOR_BACKENDS lines: 0
===relayjournal===
speedtestserver relay lines since removal: 0 ; speedtestserver-node relay lines since removal: 0
===clock=== 2026-12-22T01:25:46Z
===envperms===
/opt/speedtestserver-node/.env 1127 600 root:root
/opt/speedtestserver-node/.env.bak-relay-removal-20261221T103907Z 1178 600 root:root
```

### VPS-2 — kudus.an-group.my.id:3902 (hostname `SpeedtestServer`)

```text
===services===
speedtestserver-executor-node.service loaded active running SpeedtestServerSwarm node privileged executor (P0-C)
speedtestserver-node.service          loaded active running SpeedtestServerSwarm node
===digest===
2e0ddb4667bb1b91c2f8448e6cbd5cab749f16fb245b0d0bb333612efbb8fd33  /opt/speedtestserver-node/bin/speedtestserver
e4b62432957452840d2e68213dae2a3ba059f0f993ada28545ed915b0e105fca  /opt/speedtestserver/bin/speedtestserver  (instalasi duplikat, TIDAK berjalan)
===ports===
LISTEN 0 4096 *:8080 *:*      (satu-satunya port TCP measurement; koreksi V36 terkonfirmasi segar)
===journal===
Dec 18 14:20:34 SpeedtestServer speedtestserver[304994]: 2026/12/18 14:20:34 speedtestserver 1.6.0-beta.2 starting: role=node nodeActive=false ports=[8080]
===relaykey=== 0 pada /opt/speedtestserver/.env dan /opt/speedtestserver-node/.env
===relayjournal=== 0 pada kedua unit sejak 2026-12-21 17:30
===clock=== 2026-12-22T01:25:47Z
===cron===
0 * * * * /root/speedtest/cron-speedtest.sh
*/5 * * * * /root/speedtest/cron-speedtest5.sh
*/15 * * * * /usr/local/bin/zt-moon-updater.sh
===companions=== nperf-server.service: active ; zerotier-one.service: active
===duplicate-install=== proses yang berjalan hanyalah executor + daemon node dari /opt/speedtestserver-node (pid 304349/304994); tidak ada proses dari /opt/speedtestserver
```

## Kesimpulan verifikasi (dibaca-saja, 2026-12-22 08:25 WIB)

1. Fleet 3/3 sehat pada v1.6.0-beta.2 dengan digest biner aktif identik
   pada ketiga host dan sesuai manifest rilis.
2. Kebersihan relay **bertahan**: `STS_DISTRIBUTOR_BACKENDS` = 0 baris pada
   semua `.env` fleet; 0 baris journal relay/distribusi pada semua unit
   sejak penghapusan V36 — termasuk melintasi reboot host VPS-1
   (startup 2026-12-22 03:25:43 WIB tetap bersih).
3. Item keputusan operator yang TIDAK dieksekusi sesi ini (mandat
   baca-saja): cron pengukuran VPS-2, layanan pendamping nPerf/ZeroTier,
   instalasi duplikat `/opt/speedtestserver` VPS-2, pemantauan renewal
   sertifikat controller (LE, notAfter 2027-03-11).
4. Metode: kanal MCP uaeg (baca-saja); tidak ada perubahan konfigurasi,
   layanan, DNS, identitas, atau data host dalam sesi ini.
