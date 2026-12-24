# V44 evidence — LIVE controller-identity correction on VPS-0 + automatic fleet migration (2026-12-25)

**Kelas:** RUNTIME-OBSERVED (eksekusi live diotorisasi mandat operator V44
P5/§6 — koreksi konfigurasi host controller + operator announce + verifikasi
fleet; via MCP uaeg terautentikasi). **Tersanitasi: token operator dibaca
in-memory dalam shell jauh dan TIDAK pernah dicetak/disimpan.** Semua waktu
WIB (+07:00). Backups on-host dengan penanda waktu (`.bak-v44-20261225T051000Z`).

## A. Pra-koreksi (diagnosis terakhir sebelum mutasi)

- Hairpin NAT VPS-0 → IP publiknya sendiri: TCP 8080 **OPEN**; TLS ke domain
  kanonik GAGAL hanya oleh mismatch hostname sertifikat (`curl: (60) SSL: no
  alternative certificate subject name matches target hostname` — pasangan
  lama CN=controller.lumajangnetworks.my.id); dengan -k: HTTP 200.
- Pasangan kanonik `/etc/speedtestserver/tls/le-*.pem` valid (CN=
  speedtest.yapsidarussalam.or.id, 2026-11-27 → 2027-02-25, modulus match,
  certbot /etc/letsencrypt/live/speedtest.yapsidarussalam.or.id/ ada).
- Temuan izin: pasangan lama root:**speedtestserver** 0640 (terbaca layanan),
  pasangan kanonik le-* root:**speedtest** 0640 → TIDAK terbaca oleh user
  layanan (speedtestserver) — sumber kegagalan muat TLS pada restart pertama
  (daemon jatuh ke self-signed parity, terdeteksi dari jurnal dan langsung
  diperbaiki).

## B. Koreksi yang dieksekusi (urutan waktu nyata)

1. **05:31:47** — restart #1 dengan .env + properties terkoreksi:
   `STS_ADVERTISE_ENDPOINT=https://speedtest.yapsidarussalam.or.id:8080`;
   `openSSL.server.certificateFile/privateKeyFile = /etc/speedtestserver/
   tls/le-*.pem`. Hasil: TLS gagal muat (grup file salah — lihat §A) →
   daemon hidup dengan self-signed parity (jurnal tercatat; kelakuan fail
   fallback resmi). TIDAK ada announce pada tahap ini (preflight akan gagal
   TLS — dijaga).
2. **05:32:39** — perbaikan kepemilikan: `chgrp speedtestserver` pada
   le-*.pem (mirror model pasangan lama; 644/640) + restart #2. Hasil:
   **"TLS context initialized using user-defined certificate"**; sertifikat
   dilayani = CN=speedtest.yapsidarussalam.or.id; **hairpin full-TLS: HTTP
   200** (preflight announce terpenuhi).
3. **05:33:01** — **operator announce** `POST /swarm/v1/admin/discovery/
   announce {"master_api":"https://speedtest.yapsidarussalam.or.id:8080"}`:
   `{"ok":true,"locator_rev":6,"master_api":"https://speedtest.
   yapsidarussalam.or.id:8080","known_members":3,"pushed":2,"push_failed":1,
   "guests":0, "preflight":"ok: verified same NetworkID net-cab5e1b2 and
   signer at https://speedtest.yapsidarussalam.or.id:8080"}` — preflight
   penuh (DNS publik + TLS valid + dokumen bertanda tangan + NetworkID sama)
   LULUS. locator.json durable: rev 6, master kanonik, lease baru
   (expires 2027-01-01), prev_master = domain lama, source=announce.
   **pushed:2** = kedua node menerima direct push bertanda tangan.
   **guests:0 — DEFECT ditemukan live**: restart membuang daftar Guest
   dari memori (loadLocator tidak memulihkan a.guests) → publisher Guest
   mati dan announce rev 6 tidak mem-publish ke worker (bug fixed di sumber
   sesi ini + test TestV44RestartRestoresApprovedGuestList; live
   dipulihkan lewat langkah 4).
4. **05:34:09** — **operator guests approve** `POST /swarm/v1/admin/guests
   {"approve":["https://speedtestserver-guest.lumajangnetworks.workers.dev"]}`:
   `{"ok":true,"locator_rev":7,"pushed":2,"guests_pushed":1,"guests_failed":
   0}` — daftar Guest dipulihkan + re-announce rev 7 + **publikasi ke
   Guest Worker diterima (guests_pushed:1)**. locator.json rev 7 dengan
   guests; dokumen discovery dilayani membawa master_api kanonik + rev 7 +
   lease baru + guest list.

## C. Migrasi fleet OTOMATIS (bukti per node; NOL edit manual per-node,
NOL restart layanan node)

| Saat (WIB) | Peristiwa |
|---|---|
| 05:33:01 | direct push announce rev 6 → **master_locator.json VPS-1 DAN VPS-2 bermigrasi instan** ke `master_api=https://speedtest.yapsidarussalam.or.id:8080` (locator_rev 6; via inbound gossip terverifikasi → adoptLocator → persist) |
| 05:34:09 | re-announce rev 7 (dengan guests) → kedua node memperbarui locator_rev 7 + guest_locators dipulihkan di master_locator.json kedua node |
| 05:39:41 | **VPS-1 state=enrolled** (self-enroll loop sendiri; tanpa restart) |
| 05:43:09 | **VPS-2 state=enrolled** (idem) |
| 05:40:43+ | registry: kedua node healthy + reachable; last_seen maju tiap heartbeat; heartbeats bertanda tangan diterima |

Pemeriksaan lintas-vantage pasca-migrasi: dari KEDUA jaringan node —
canonical `https://speedtest.yapsidarussalam.or.id:8080/swarm/v1/discovery`
= **HTTP 200 dengan verifikasi TLS PENUH** (tanpa -k); domain lama
`controller.lumajangnetworks.my.id` = 000/unreachable (record basi tetap
menunjuk IP mati — tidak diperbaiki dan tidak diperlukan; item V43-dns-01
dicabut).

## D. Status akhir terverifikasi (05:44:11 WIB)

- Registry members.json rev 410: `node healthy reachable last_seen 05:44:04`
  (VPS-1) · `controller+node healthy 05:44:09` · `node healthy 05:43:43`
  (VPS-2) — **3/3 sehat**.
- Operator discovery status: network_id net-cab5e1b2 (TIDAK berubah —
  identitas Controller dipertahankan), locator_rev 7, master_api kanonik,
  source=announce, guests=[worker], known_members 3, **acked 2** (kedua
  node ack rev 7; anggota "pending" 1 = record controller+node sendiri —
  tanpa loop agent sendiri, perilaku desain), offline_stale 0.
- Dokumen discovery dilayani: master_api kanonik, locator_rev 7,
  expires_at 1798756449 (2027-01-01, lease SEGAR — jalur pemulihan Guest
  hidup kembali), node_count 3, guest list hadir.
- TLS 8080: CN=speedtest.yapsidarussalam.or.id (SAN kanonik; pair Let's
  Encrypt le-*; berlaku hingga 2027-02-25).
- Guest Worker (vantage node): /discovery = master_api kanonik, rev 7,
  lease segar, guest list, x-guest-verified: ed25519.
- Identitas: NetworkID net-cab5e1b2 dan signer TIDAK berubah sepanjang
  koreksi (bukti: discovery doc ditandatangani signer sama; node NodeID
  sama — n-41c463c2…, n-d9da0edc1… — terdaftar dan heartbeating);
  tidak ada InsecureSkipVerify yang ditambahkan (node control client =
  verifikasi TLS penuh; koreksi justru mengaktifkan verifikasi hostname
  kanonik yang sebelumnya mustahil).
- Node `.env` STS_MASTER_API lama (domain salah) TIDAK disentuh — seed lama
  tetap mati di urutan kandidat terakhir dan TIDAK menghalangi migrasi
  (aktif locator kanonik dipakai lebih dulu) — sesuai desain "seed tidak
  boleh mengalahkan signed locator terbaru".

## E. Observasi terbuka (jujur, dengan follow-up)

1. **Kronologi retry enroll lebih lambat dari ceiling nominal backoff**:
   VPS-1 enrolled ~7 menit pasca-announce (ceiling nominal 50 dtk), VPS-2
   ~10 menit (ceiling nominal 300 dtk). Kedua node konvergen TANPA restart
   dan TANPA edit manual (bukti C); mekanisme persisnya (attempt
   terhenti/lambat pada loop enroll di proses yang sudah berjalan sejak
   era outage) belum terurai dari log yang tersedia — dicatat sebagai
   item investigasi lanjutan (bukan blocker; bukan gerbang acceptance).
2. **Bug restart-hilangkan-Guest-list** (guests:0 pada announce rev 6
   live) — FIXED di sumber (loadLocator memulihkan a.guests; test
   TestV44RestartRestoresApprovedGuestList); live dipulihkan lewat aksi
   guests-approve operator. Binari live (v1.6.0-beta.2) belum memuat fix —
   sampai rilis bertanda tangan berikutnya dideploy (ceremony RC milik
   operator), setiap restart controller diikuti aksi guests-approve
   (runbook sementara; dicatat di laporan §H).
3. **Lease keeper** (StartAnnouncementLeaseKeeper) ada di sumber sesi ini
   tetapi belum di binari live — lease rev 7 saat ini segar hingga
   2027-01-01; rilis berikutnya menjaga lease otomatis.
4. **Guest Worker live = v3** (repo = v4 dengan policy V7b penuh;
   consumer policy sisi node menegakkan keamanan secara mandiri) —
   redeploy Worker = keputusan operator (tidak dimutasi sesi ini).
5. **Renewal hygiene pair le-***: pair adalah SALINAN statis dari
   /etc/letsencrypt — pembaruan certbot (jatuh tempo 2027-02-25) harus
   menyegarkan salinan + restart (kelas AUD-13; UAEG memakai certbot mode
   pada live yang sama — hook deploy milik operator).
6. Sertifikat `controller-fullchain.pem` lama tetap di host (backup pair
   lama; tidak dipakai lagi oleh layanan; rotasi/penghapusan milik operator).

## F. Keamanan yang dipertahankan selama koreksi

- Token operator: dibaca in-memory dalam shell jauh, tidak pernah
  dicetak/tersimpan di repo/log/laporan.
- Tidak ada kredensial/privat kunci yang ditulis ke mana pun.
- Preflight announce menolak menyimpang: DNS harus publik, TLS harus valid
  (tanpa skip), redirect ditolak, dokumen harus ditandatangani signer sendiri
  dengan NetworkID sama.
- Kontrol-plane dan data-plane tetap terpisah; Guest hanya menerima
  metadata bertanda tangan; tidak ada byte payload pengukuran yang transit
  Guest/node lain (tidak ada perubahan data-plane pada koreksi ini).
- Backups on-host sebelum mutasi: .env + OoklaServer.properties
  (.bak-v44-20261225T051000Z) + salinan locator.json implisit dalam sejarah
  rev (prev_master tercatat).
