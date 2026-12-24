# V42 evidence — Inventaris fleet baca-saja + penemuan OUTAGE CONTROLLER (2026-12-25)

**Kelas:** RUNTIME-OBSERVED, READ-ONLY (via MCP uaeg terautentikasi pada
VPS-1/VPS-2 dari lingkungan eksekusi berwenang; kredensial disediakan
mandat operator sesi ini; nol mutasi — hanya systemctl show/ss/sha256/
cat/journalctl baca-saja). **Tersanitasi: tanpa kredensial/token/secret.**
Semua waktu WIB (+07:00) kecuali ditandai UTC.

## A. Handshake MCP (sesi ini, ~02:15–02:20 WIB)

| Host | endpoint | hasil |
|---|---|---|
| VPS-0 | https://speedtest.yapsidarussalam.or.id:3902/mcp | **GAGAL — connection refused (TCP 3902)** |
| VPS-1 | https://speedtest.lumajangnetworks.my.id:3902/mcp | OK — UAEG v1.1.6 (key k-9906c5d6c249 / debian) |
| VPS-2 | https://kudus.an-group.my.id:3902/mcp | OK — UAEG v1.1.6 (key k-5ab60bb76b08 / SpeedtestServer) |

## B. TEMUAN UTAMA — Master Controller (VPS-0 / 36.90.174.87) TIDAK TERJANGKAU

Bukti dari TIGA titik pandang independen (sandbox eksekusi, VPS-1 di jaringan
Lumajang, VPS-2 di jaringan Kudus/AN-Group):

- `https://controller.lumajangnetworks.my.id:8080/swarm/v1/discovery` →
  HTTP 000 (no TCP connect) dari VPS-1, VPS-2, dan sandbox.
- `http(s)://36.90.174.87:8080/hello` → 000 dari sandbox.
- MCP `speedtest.yapsidarussalam.or.id:3902` → connection refused dari sandbox.
- DNS controller.lumajangnetworks.my.id = speedtest.yapsidarussalam.or.id =
  36.90.174.87 (resolusi sehat dari semua vantage; jadi kegagalan bukan
  resolusi — host/port tidak merespons).

**Konsekuensi pada node (terverifikasi baca-saja):**

- VPS-1 `agent_state.json`: `state=pending`, last_error
  `challenge: Get "https://controller.lumajangnetworks.my.id:8080/swarm/v1/challenge…":
  context deadline exceeded`, at 2026-12-25 02:16 WIB (loop retry ENAKTIF).
- VPS-2 `agent_state.json`: `state=pending`, kelas error yang sama,
  at 2026-12-25 02:02 WIB.
- `agent_seq.json` masih bertambah (VPS-1 seq 35871 @ 01:02 WIB;
  VPS-2 seq 51171 @ 02:01 WIB) — enrollLoop/heartbeatLoop tetap mencoba.
- Snapshot registry lokal node: revision terakhir dengan `last_seen`
  seluruh anggota **2026-12-22 03:26 WIB** — heartbeat sukses terakhir
  tercatat pada snapshot node (verifikasi fleet baca-saja V37 pada
  08:25 WIB 22 Des menegaskan layanan aktif 3/3 saat itu).
- Guest Worker `speedtestserver-guest.lumajangnetworks.workers.dev` HIDUP
  (respons `{"error":"not found","guest":"discovery-only"}`) — tembolok
  discovery kospan/tidak tersedia (konsisten dengan outage controller;
  guest hanya memforward yang didorong controller).

**Plane pengukuran TIDAK terpengaruh (desain konforman):**

| Pemeriksaan | VPS-1 | VPS-2 |
|---|---|---|
| speedtestserver-node.service | active (sejak 2026-12-22 03:25:43 WIB, post-reboot bersih) | active (sejak 2026-12-18 14:20:34 UTC) |
| binary berjalan sha256 | `2e0ddb4667bb1b91…fd33` == manifest v1.6.0-beta.2 | `2e0ddb4667bb1b91…fd33` == manifest v1.6.0-beta.2 |
| port listening (TCP) | `*:8080`, `*:5060` | `*:8080` (8080-only, koreksi V36 berlaku) |
| `/hello` eksternal | **HTTP 200** | **HTTP 200** |
| journal start terbaru | bersih (nol baris relay/distribution; TLS LE 3 intermediate; agent standalone anchor) | bersih (idem) |

Artinya: kontrol plane (controller) DOWN sejak ± 2026-12-22 (setelah
verifikasi V37) s.d. sekarang; plane pengukuran kedua node tetap melayani
persis seperti desain degraded-mode yang diwajibkan arsitektur
("node harus tetap melayani ketika controller tidak tersedia, sepanjang
kapabilitas lokal sehat" — START_HERE §2; agent.go: "native service runs
regardless"). BUKTI RUNTIME PERTAMA di atas fleet fisik untuk properti
ini sejak fleet-rekonsiliasi V36/V37.

## C. Observasi operator lainnya (baca-saja, tidak dimutasi)

1. **Load VPS-2 tinggi** (load average 5.82/5.79/6.07) dengan konsumen CPU
   teratas zerotier-one 1% — tidak ada proses speedtest yang membebani;
   dugaan I/O-wait/penjadwal host (Proxmox VE host, kernel 6.17.2-1-pve);
   disarankan diperiksa operator (host-level, di luar wewenang project).
2. **sshd brute-force dari LAN** pada VPS-2 dari `192.168.50.1`
   (jurnal 24 Des: "Failed password for root") — observasi lingkungan
   operator, di luar lingkup project, dilaporkan apa adanya.
3. **Instalasi duplikat/berkas usang** (item V36 yang belum dibersihkan
   operator): VPS-1 `/opt/speedtestserver/` (backup v0.3.1/v1.0.0/
   pre-alpnfix + VERSION 1.1.0 — TIDAK berjalan), VPS-2 `/opt/speedtestserver/`
   (biner lama `e4b62432…` — TIDAK berjalan; digest running tetap
   `2e0ddb46…`). Status: tidak berubah dari V36/V37.
4. **autoupdate.log** pada VPS-1 (`/var/lib/speedtestserver-node/`) —
   jejak pembaruan-otomatis historis; binary berjalan tetap v1.6.0-beta.2
   (manifest cocok), tidak ada versi lebih baru yang terpasang.
5. **metrics.jsonl VPS-1** mencatat `tls_handshake` + `conn_close` dari
   45.126.249.249 pada 24 Des 19:19 UTC (probe eksternal tak dikenal —
   kelas observasi, bukan sesi pengukuran).

## D. Dampak acceptance

TIDAK BERUBAH (G1/G3/ALL_VPS/G5/G6 NOT_VERIFIED, G2/G4 FAIL, ADAPTIVE
NOT_RUN → BETA_READY NO / VPSxxx LOCKED). Temuan outage controller menjadi
**item operator BARU (V42-obs-01)**: pemulihan host VPS-0 adalah prasyarat
praktis bagi setiap lane bukti G-gate dan drill P7; pemulihan host-level
(power/jaringan/hosting) di luar wewenang agent sesuai CONTRACT §0.5 —
diserahkan ke antrean keputusan operator yang sudah tersedia
(docs/operations/operator-decision-queue-2026-12-25.md ditambah catatan
V42 oleh sesi ini).
