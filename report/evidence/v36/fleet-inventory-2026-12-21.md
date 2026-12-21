# V36 evidence — Fleet read-only inventory (pra- dan pasca-aksi) — 2026-12-21

Sesi: [V36-fleet-reconciliation-and-relay-removal.md](../../V36-fleet-reconciliation-and-relay-removal.md).
Sumber: probe read-only via MCP uaeg terautentikasi dari lingkungan eksekusi
berwenang (mandat operator 2026-12-21). **Tersanitasi: tidak berisi kredensial,
token, private key, atau isi utuh berkas `.env`.** Semua waktu WIB (+07:00)
kecuali ditandai UTC.

## A. Handshake MCP (semua sukses; UAEG v1.1.6, exec user root)

| Host | endpoint (dari server_info) | key id | name | uptime uaeg |
|---|---|---|---|---|
| VPS-0 | https://speedtest.yapsidarussalam.or.id:3902/mcp | k-aa0a5f5043e8 | speedtest | ≈159.741 s |
| VPS-1 | https://45.126.249.250:3902/mcp (domain speedtest.lumajangnetworks.my.id) | k-9906c5d6c249 | debian | ≈31.360 s |
| VPS-2 | https://192.168.50.253:3902/mcp (domain kudus.an-group.my.id) | k-5ab60bb76b08 | SpeedtestServer | ≈159.803 s |

Platform: VPS-0/VPS-1 Debian 13 (kernel 6.12.118+deb13); VPS-2 kernel
6.17.2-1-pve (host Proxmox VE).

## B. Layanan & biner (pra-aksi)

| Pemeriksaan | VPS-0 | VPS-1 | VPS-2 |
|---|---|---|---|
| systemd | speedtestserver.service + speedtestserver-executor.service: active/running | speedtestserver-node.service + speedtestserver-executor-node.service: active/running | speedtestserver-node.service + speedtestserver-executor-node.service: active/running |
| installed_version (VPS-0) | `1.6.0-beta.2` | — | — |
| sha256 biner jalankan | `2e0ddb4667bb1b91c2f8448e6cbd5cab749f16fb245b0d0bb333612efbb8fd33` | `2e0ddb4667bb1b91c2f8448e6cbd5cab749f16fb245b0d0bb333612efbb8fd33` | `2e0ddb4667bb1b91c2f8448e6cbd5cab749f16fb245b0d0bb333612efbb8fd33` |
| manifest-linux-amd64.json | version `1.6.0-beta.2`, sha256 sama, signature base64 `w2Zsm5vm…CHBA==`, URL rilis GitHub resmi | sama (file identik) | sama (file identik) |
| proses | executor + daemon (argumen standar P0 layout) | executor + daemon | executor + daemon |
| port listening | — (controller plane) | `*:8080`, `*:5060` TCP | `*:8080`, `*:5060` TCP |

Digest biner pada ketiga host identik satu sama lain DAN identik dengan
`trust/manifest-linux-amd64.json` di masing-masing host — rekonsiliasi
v1.6.0-beta.2 (V22) tetap utuh.

## C. Registry membership controller (VPS-0, /var/lib/speedtestserver/members.json)

- Pra-aksi (17:38 WIB): revision **398**; tiga anggota:
  - controller+node `n-878cd6ff2a32e6a8b76c0e269f057335` (endpoint
    controller.lumajangnetworks.my.id:8080) healthy/reachable, epoch 1,
    last_seen 17:39:57 (heartbeat segar terus).
  - `LUMAJANG NETWORKS` `n-41c463c2d06460e7cff251881742b4fa`
    (speedtest.lumajangnetworks.my.id:8080; city Lumajang) healthy/reachable.
  - `AN-GROUP` `n-d9da0edc1df3399a8c4737151f94a82e`
    (kudus.an-group.my.id:8080; city Kudus; capacity_dl 6,09 Gbps /
    capacity_ul 0,097 Gbps — telemetry ThroughputTotals tetap hidup pasca-V25)
    healthy/reachable, epoch 339.
  - Semua `version` `1.6.0-beta.2`; heartbeat `last_seen` dalam hitungan
    detik dari waktu observasi.
- Pasca-aksi (setelah restart VPS-1, 17:40 WIB): revision **399**;
  `LUMAJANG NETWORKS` healthy/reachable, **epoch 35**, last_seen 17:39:38 —
  re-enroll sukses.

## D. Discovery & plane pengukuran

- `GET /swarm/v1/discovery` (dari VPS-0 lokal dan dari vantage eksternal):
  record bertanda tangan tersaji — `network_id` `net-cab5e1b2`,
  `master_api` `https://controller.lumajangnetworks.my.id:8080`,
  `node_count` 3, `regions ["Indonesia"]`, guest locator
  `https://speedtestserver-guest.lumajangnetworks.workers.dev`,
  `admin_pub` terpajan (kunci publik).
- `/hello`: eksternal `https://speedtest.lumajangnetworks.my.id:8080/hello` =
  **HTTP 200**; `https://kudus.an-group.my.id:8080/hello` = **HTTP 200**.
  Lokal `127.0.0.1:8080/hello` = HTTP 307, `Location:
  https://*.lumajangnetworks.my.id:8080/hello` (validasi Host ter-sertifikat,
  paritas V21; konsisten ketiga node).
- Journal daemon VPS-1 pasca-aksi: startup bersih — ports tcp/udp [5060 8080],
  TLS LE 3 intermediate, agent standalone master controller anchor, metrics
  JSONL — **tanpa** banner DATAPLANE relay dan **tanpa** `distribution:`.

## E. Item operator (bukti read-only, tidak dimutasi)

1. Cron root VPS-2 (`crontab -l`): `0 * * * * /root/speedtest/cron-speedtest.sh`;
   `*/5 * * * * /root/speedtest/cron-speedtest5.sh`;
   `*/15 * * * * /usr/local/bin/zt-moon-updater.sh`; baris `ookla-daily-restart`
   berkomentar `[dinonaktifkan v28b 2026-12-18: legacy dimigrasi ke
   SpeedtestServerSwarm]`. /etc/cron.d: autoreboot, certbot, cron-apt,
   e2scrub_all (standar distro).
2. Layanan pendamping VPS-2: `nperf-server.service` (nPerfServer) AKTIF;
   `zerotier-one.service` (ZeroTier One) AKTIF.
3. Instalasi duplikat VPS-2: `/opt/speedtestserver/bin/speedtestserver`
   sha256 `e4b62432957452840d2e68213dae2a3ba059f0f993ada28545ed915b0e105fca`
   — TIDAK ada prosesnya (hanya node jalur resmi yang berjalan).
4. Sertifikat controller VPS-0: `/etc/speedtestserver/tls/controller-fullchain.pem`
   — issuer `C=US, O=Let's Encrypt, CN=YE2`; subject
   `CN=controller.lumajangnetworks.my.id`; notAfter `2027-03-11 20:36:01 GMT`.
   (File lain di dir tls: le-fullchain.pem 2026-11-29.)
5. Guest Worker: root `/` = HTTP 404 `{"error":"not found","guest":"discovery-only"}`
   (rancangan discovery-only; hidup).

## F. Catatan sanitasi

- Tidak ada token bearer UAEG, STS_CONTROL_TOKEN, kunci privat, atau isi utuh
  `.env` yang direkam. Kunci publik, NodeID, endpoint, digest, dan nama
  layanan dicatat karena non-rahasia dan diperlukan verifikasi.
- Kredensial MCP uaeg hanya berada di lingkungan eksekusi (tidak di repo).
