# V36 evidence — Eksekusi aksi operator #1: penghapusan residual relay VPS-1 — 2026-12-21

Sesi: [V36-fleet-reconciliation-and-relay-removal.md](../../V36-fleet-reconciliation-and-relay-removal.md).
Otorisasi: mandat operator 2026-12-21 ("eksekusi ke semua VPS dengan MCP uaeg")
yang mengeksekusi aksi operator #1 V34/V35 (lihat CURRENT_STATE V34: "remove
the key"; V35 §13.1). **Tersanitasi: tanpa kredensial/rahasia.** Waktu WIB
(+07:00).

## 1. Pra-aksi — temuan V34 terkonfirmasi masih hidup (2026-12-21)

- Berkas: `/opt/speedtestserver-node/.env` (VPS-1; 1178 byte; mode 600
  root:root) — baris 22: `STS_DISTRIBUTOR_BACKENDS=vps0@125.164.211.195:8080`.
- Journal start terakhir pra-aksi (boot 2026-12-21 08:54:25):
  - `DATAPLANE: V8 ingress-relay INTERMEDIATE mode (STS_DATAPLANE_MODE=""): remote payload TRANSITS this ingress — this is the CONTRACT §0.6 intermediate, NOT the §0.7 final`
  - `distribution: enabled (local_weight=1, static_backends=1, swarm_derived=false)`
- Verifikasi kunci lain pada `.env` (pra-aksi, kunci non-rahasia saja):
  `STS_ROLE=node`, `STS_MASTER_API=https://controller.lumajangnetworks.my.id:8080`,
  `STS_ADVERTISE_ENDPOINT=https://speedtest.lumajangnetworks.my.id:8080`,
  interval enroll 5 / heartbeat 30 / gossip 60, `STS_MANIFEST_URL` kanal
  rilis resmi beta.2, `STS_TRUST_PUB=112e5f2e…` (anchor publik).
- State pra-aksi: service active; koneksi backend `125.164.211.195` TIDAK
  ada (mesin relay hidup tanpa transit aktif — konsisten V34).

## 2. Eksekusi (2026-12-21 17:39 WIB / 10:39 UTC; via MCP uaeg, root)

```text
1) cp -a /opt/speedtestserver-node/.env \
     /opt/speedtestserver-node/.env.bak-relay-removal-20261221T103907Z
   (backup 1178 byte; mode/owner dipertahankan cp -a)
2) sed -i '/^STS_DISTRIBUTOR_BACKENDS=/d' /opt/speedtestserver-node/.env
   (grep kunci = 0; ukuran 1127 byte; 600 root:root tetap)
3) systemctl restart speedtestserver-node.service  -> active
```

## 3. Verifikasi pasca-restart (semua diperiksa langsung)

| Pemeriksaan | Hasil |
|---|---|
| journal relay/distribusi sejak restart | **0 baris** — grep `V8 ingress-relay\|distribution: enabled` = 0; banner DATAPLANE relay tidak muncul |
| startup journal | bersih: ports tcp/udp [5060 8080]; TLS LE 3 intermediate; agent `state=standalone master=https://controller.lumajangnetworks.my.id:8080 anchor=true`; `speedtestserver 1.6.0-beta.2 starting: role=node nodeActive=false ports=[5060 8080]` |
| port listening | `*:8080` dan `*:5060` (pid daemon baru) |
| koneksi backend lama 125.164.211.195 | **NONE** |
| systemd | `speedtestserver-node.service` active (restart bersih; executor service tidak disentuh) |
| swarm | re-enroll sukses: `LUMAJANG NETWORKS` healthy/reachable, epoch 34→35, last_seen 17:39:38 (setelah restart 17:39:07) |
| registry controller | revision 398→**399**; 3/3 anggota healthy |
| `.env` pasca-aksi | 1127 byte; 600 root:root; md5 `a4a9d6a690806296e1d5dcf95cb9e362` (integritas file) |
| ToS/identitas | NodeID `n-41c463c2d06460e7cff251881742b4fa` tetap; consent tidak disentuh |
| `/hello` lokal (127.0.0.1) | HTTP 307 ke `https://*.lumajangnetworks.my.id:8080/hello` (validasi Host ter-sertifikat, paritas V21 — sama seperti pra-aksi) |
| `/hello` eksternal (dari vantage luar VPS) | HTTP 200 |

## 4. Konsekuensi dan catatan

- Pelanggaran kontrak zero-relay pada endpoint resmi (Server ID 75239) kini
  **TERTUTUP di fleet**: tidak ada lagi host fleet yang memuat kunci relay
  (VPS-0 `.env` dipilih bukan pengguna kunci; VPS-2 `.env` bersih — grep
  `STS_DISTRIBUTOR` = 0 dan journal 0 baris relay, diverifikasi sesi ini).
- Build berikutnya yang menolak kunci tersebut (`CONFIG_INVALID`, V25/F01,
  `TestValidateNoRelayConfig`) tidak akan gagal start pada VPS-1 — prasyarat
  runbook upgrade (V35 §12) terpenuhi.
- Rollback tersedia: `.env.bak-relay-removal-20261221T103907Z` (byte-identik
  pra-aksi) bila operator menghendaki pembalikan.
- Tidak ada perubahan lain pada host (identitas, trust, properties, port,
  firewall, DNS, workload tidak disentuh); VPS-0/VPS-2 read-only.
