# V44 evidence — P1 UAEG endpoint matrix + live controller/node locator state (2026-12-25, READ-ONLY, pre-correction)

**Kelas:** RUNTIME-OBSERVED (MCP uaeg terautentikasi, baca-saja; via
`shell_exec` pada ketiga host — `systemctl is-active`, `cat` state/config,
`curl` diagnostik lokal, `openssl` pemeriksaan sertifikat, `grep` .env).
**Tersanitasi: tanpa kredensial/token/secret** (STS_CONTROL_TOKEN dan
STS_TRUST_PUB tidak dicetak; kunci .env hanya nama-nama kunci yang
ditampilkan). Semua waktu WIB (+07:00). **Tidak ada mutasi host/DNS/
Cloudflare/fleet pada tahap bukti ini** — probe ini dilakukan SEBELUM
koreksi live (evidence "after" dicatat pada berkas terpisah setelah
koreksi dijalankan).

## A. Matriks endpoint UAEG (handshake 3/3 sehat)

| Host | endpoint MCP/UAEG | UAEG | Peran project |
|---|---|---|---|
| VPS-0 | https://speedtest.yapsidarussalam.or.id:3902/mcp | v1.1.3 | Master Controller + node (speedtestserver.service, NodeActive=1, listener *:8080) |
| VPS-1 | https://speedtest.lumajangnetworks.my.id:3902/mcp | v1.1.6 | Node (speedtestserver-node.service active, *:8080 + *:5060) |
| VPS-2 | https://kudus.an-group.my.id:3902/mcp | v1.1.6 | Node (speedtestserver-node.service active, 8080) |

Distinguishment endpoint (mandat §2): MCP/UAEG = port 3902 per host;
Master Controller API = 8080 kontrol-plane di VPS-0 (signed
/swarm/v1/discovery + /swarm/v1/challenge dsb.); layanan pengukuran
native = 8080/5060 per node; Guest Discovery Worker =
https://speedtestserver-guest.lumajangnetworks.workers.dev (eksternal,
Cloudflare); domain milik node dipakai untuk endpoint node sendiri
(VPS-1 speedtest.lumajangnetworks.my.id:8080; VPS-2
kudus.an-group.my.id:8080) — bukan untuk Controller.

## B. Konfigurasi Controller VPS-0 SEBELUM koreksi (akar salah konsep)

- `.env` (kunci + nilai non-rahasia): `STS_ROLE=controller`,
  `NodeActive=1`, `STS_ADVERTISE_ENDPOINT=https://controller.lumajangnetworks.my.id:8080`
  (**salah: domain zone VPS-1**), STS_MANIFEST_URL=v1.6.0-beta.2,
  STS_EXECUTOR_SOCKET, SPEEDTESTSERVER_METRICS. (Kunci lengkap:
  STS_ROLE, STS_CONTROL_TOKEN, STS_ADVERTISE_ENDPOINT, NodeActive,
  SPEEDTESTSERVER_METRICS, STS_MANIFEST_URL, STS_EXECUTOR_SOCKET —
  tidak ada STS_GUEST_URLS.)
- `locator.json` (durable, /var/lib/speedtestserver/locator.json):
  `{"revision":5,"master_api":"https://controller.lumajangnetworks.my.id:8080",
  "guests":["https://speedtestserver-guest.lumajangnetworks.workers.dev"],
  "issued_at":1797024981,"expires_at":1797629781,
  "prev_master":"https://controller.lumajangnetworks.my.id:8080","source":"announce"}`
  → issued 2026-12-12 04:36 WIB, **lease BERAKHIR 2026-12-19 04:36 WIB
  (KEDALUWARSA 6 hari saat probe)**, source=announce.
- Dokumen discovery bertanda tangan yang dilayani hidup
  (GET https://127.0.0.1:8080/swarm/v1/discovery): master_api =
  `https://controller.lumajangnetworks.my.id:8080` (salah), network_id
  net-cab5e1b2, node_count 3, guest_locators = [workers.dev],
  locator_rev 5, **expires_at 1797629781 (kedaluwarsa), updated_at = NOW
  (segar)** — dokumen hidup membawa announcement lease yang lampau:
  konsumen (agent adoption / guest consumer policy) akan MENOLAK
  dokumen ini untuk adopsi locator (akar matinya jalur pemulihan Guest
  tanpa re-announce operator).
- Layanan: `speedtestserver.service` **active** (PID 673; start
  2026-12-25 04:32:15 WIB; "controller+node registered once
  (id=n-878cd6ff…)", "administration channel: executor anchor pinned").
- IP publik VPS-0 = **125.163.142.97** (api.ipify.org). Binari ==
  manifest v1.6.0-beta.2 (V43 evidence).
- TLS 8080 saat probe: `/etc/speedtestserver/tls/controller-fullchain.pem`
  = CN=controller.lumajangnetworks.my.id (SAN tunggal domain VPS-1-zone;
  Let's Encrypt; 2026-12-11 → 2027-03-11) dipakai lewat
  `openSSL.server.certificateFile` pada OoklaServer.properties.
- **Pasangan sertifikat domain kanonik SUDAH ADA di host yang sama**:
  `/etc/speedtestserver/tls/le-fullchain.pem` = CN=**
  speedtest.yapsidarussalam.or.id** (Let's Encrypt YE1; 2026-11-27 →
  2027-02-25; certbot `/etc/letsencrypt/live/speedtest.yapsidarussalam.or.id/`
  ada; UAEG 3902 memakai sertifikat yang sama). Tidak perlu sertifikat
  baru untuk koreksi.

## C. Konfigurasi node SEBELUM koreksi (VPS-1, VPS-2)

- VPS-1 `.env`: `STS_MASTER_API=https://controller.lumajangnetworks.my.id:8080`
  (seed salah), `STS_ADVERTISE_ENDPOINT=https://speedtest.lumajangnetworks.my.id:8080`
  (endpoint sendiri — sah), STS_ENROLL_INTERVAL=5, HEARTBEAT=30,
  GOSSIP=60; **tidak ada STS_GUEST_BOOTSTRAP**.
- VPS-1 `master_locator.json` (/var/lib/speedtestserver-node/):
  `{"master_api":"https://controller.lumajangnetworks.my.id:8080",
  "revision":16,"updated_at":1797884743,"locator_rev":5,
  "guest_locators":["https://speedtestserver-guest.lumajangnetworks.workers.dev"]}`
  → LKG salah + daftar Guest terpelajari ADA.
- VPS-2 `.env`: `STS_MASTER_API=https://controller.lumajangnetworks.my.id:8080`
  (seed salah), `STS_ADVERTISE_ENDPOINT=https://kudus.an-group.my.id:8080`
  (sah untuk node sendiri); tidak ada STS_GUEST_BOOTSTRAP.
- VPS-2 `master_locator.json`:
  `{"master_api":"https://controller.lumajangnetworks.my.id:8080",
  "revision":20,"updated_at":1797603640,"locator_rev":5,
  "guest_locators":["https://speedtestserver-guest.lumajangnetworks.workers.dev"]}`.
- `agent_state.json` kedua node: `state=pending`, last_error =
  challenge context-deadline-exceeded ke
  `https://controller.lumajangnetworks.my.id:8080/swarm/v1/challenge`
  (@ 04:48/04:40 WIB 25 Des) — loop retry HIDUP (agent_seq maju:
  35878/51188 saat probe).
- Kesimpulan: **kedua node terkunci pada locator mati** (domain VPS-1-zone
  → IP lama 36.90.174.87 yang sudah tidak dihosting) dengan daftar Guest
  terpelajari di tangan — jalur pemulihan Guest adalah kunci migrasi
  otomatis pasca-koreksi (persis skenario uji Test G).

## D. Guest Discovery Worker (live, eksternal)

- URL disetujui (dalam locator.json + discovery doc):
  `https://speedtestserver-guest.lumajangnetworks.workers.dev`.
- `/healthz` dari vantage node VPS-1: `{"guest":"speedtestserver-guest/3",
  "origin_configured":true,"trust_pinned":true,"kv_bound":true,
  "storage":"kv+memory"}` — **versi live = v3** (sumber repo =
  speedtestserver-guest/4 dengan policy V7b penuh; keputusan redeploy
  Worker = operator, tidak dilakukan sesi ini; policy konsumen sisi node
  (v1.6.0-beta.2) tetap menegakkan NetworkID/freshness/expiry/anti-
  rollback secara mandiri — lihat laporan §D).
- `/discovery` dari vantage node: 200, `x-guest-verified: ed25519`,
  payload = dokumen bertanda tangan yang dipublikasikan controller
  (master_api = domain VPS-1-zone yang salah, locator_rev 5,
  updated_at = NOW — controller mempublish berkala via StartGuestPublisher;
  guest menerima dan menyimpan KV).
- Konektivitas dari jaringan node VPS-1: domain lama
  `controller.lumajangnetworks.my.id:8080` → **000/unreachable**;
  domain kanonik VPS-0 `speedtest.yapsidarussalam.or.id:8080` →
  **HTTP 200 (discovery)**. Sertifikat pada 8080 saat ini (CN domain
  VPS-1-zone) TIDAK mencakup domain kanonik — koreksi live wajib
  menukar pasangan TLS ke `le-*.pem` (yang mencakup) SEBELUM announce.

## E. Pemeriksaan pra-announce (hairpin NAT)

Preflight announce dieksekusi DARI VPS-0 sendiri (controller GET ke
endpoint publiknya sendiri). Bukti sejarah: announce rev 5 pada
2026-12-12 berhasil dari host ini (source=announce) — hairpin NAT
pernah bekerja. Sebelum eksekusi live, sesi memverifikasi ulang
VPS-0 → endpoint kanonik publik (dicatat pada evidence "after").

## F. Sumber nilai per temuan (mandat §5: sumber nilai, persistensi,
propagasi, verifikasi, konsumsi)

| Temuan | Sumber nilai | Persistensi | Propagasi | Verifikasi | Konsumsi |
|---|---|---|---|---|---|
| STS_ADVERTISE_ENDPOINT (VPS-0) = domain salah | .env (installer V19-era render) | — | SetMasterAPI startup → locator.json | loadLocator | SetMasterAPI / announce preflight |
| locator.json master_api rev 5 | operator announce 2026-12-12 (source=announce) | atomic tmp+rename 0600 | signedSnapshot/discovery | signer Ed25519 + preflight | node adoptLocator / guestLearnedMaster |
| STS_MASTER_API node = domain salah | .env (template V19 + installer DEFAULT_MASTER) | — | seed kandidat dial | SafeLocatorURL + proof-by-interaction | masterCandidates() |
| master_locator.json node = domain salah | snapshot adoption (dari announce rev 5) | atomic 0600 | — | anchor verify | loadLocator → kandidat aktif |
| guest_locators node | snapshot discovery (rev 5) | master_locator.json | guestCandidates() | signature + policy | guestLearnedMaster |
| parity.sh CI melarang domain kanonik | V19 Part 6 (tests/config/parity.sh) | repo | CI gate | — | CI build-test |
