# Pre-deploy backup + rekonsiliasi fleet VPS0/VPS1/VPS2 — DIEKSEKUSI dan TERVERIFIKASI (akses UAEG dipulihkan dengan kredensial yang dirotasi operator)

**Doc ID:** SSC-DEPLOY-V28-EXEC · **Date:** 2026-12-18 (WIB)
**Mandat:** arahan operator 18 Desember 2026 — "ulangi dan eksekusi semua perintah sebelumnya; keys dan data saya perbarui" — melanjutkan [SSC-BACKUP-PRE-V28](2026-12-18-pre-deploy-backup-vps0-vps1-vps2.md): (1) backup pra-deploy V28 §6.3 pada tiga host, (2) deploy/rekonsiliasi SpeedtestServerSwarm, (3) konfigurasi DNS Cloudflare. VPSxxx tetap DITUNDA sampai proyek siap (sesuai mandat; tidak disentuh).
**Method:** eksekusi nyata via UAEG MCP (port 3902, Bearer kunci dirotasi operator, hak root di ketiga host), API Cloudflare (token terbatas zona `lumajangnetworks.my.id`; global key zona `an-group.my.id`), dan git `main` (PAT sekali pakai operator, alur commit → merge → push).
**Status:** `BACKUP_EXECUTED=YES 3/3 (verify=OK, drift kritis 0; checksum terverifikasi ulang 21:30 WIB)` · `DNS=controller dikoreksi ke IP publik baru VPS-0; dua record fleet lain diverifikasi benar` · `DEPLOY=VPS2 STATUS=ENROLLED, VPS0 STATUS=CONTROLLER_PLUS_NODE, VPS1 STATUS=ENROLLED; registry revision 393 semua healthy+reachable` · `V28b TINDAK LANJUT EKSEKUSI (§10): advertise VPS-2 ke https domain, deploy-hook LE VPS-1+VPS-2 terpasang teruji, cron legacy VPS-2 dinonaktifkan — registry revision 395 3/3 healthy+reachable dengan endpoint domain penuh` · `VPSxxx=TIDAK DISENTUH`

---

## 1. Ringkasan eksekusi

Sesi kemarin terblokir akses (401 `-32001` di VPS1/VPS2; VPS0 TCP timeout — dokumen §2–§3 laporan tersebut). Operator merotasi kredensial + memperbarui endpoint MCP ke domain; sesi ini mengulang seluruh alur dan mengeksekusinya sampai tuntas:

1. **Verifikasi akses**: ketiga endpoint MCP menerima kredensial baru; `shell_exec` berjalan sebagai root di VPS0/VPS1/VPS2 (hostname `speedtest` / `debian` / `SpeedtestServer`).
2. **Inventaris pra-deploy**: ketiga host menjalankan binary **identik** `v1.6.0-beta.2` (sha256 `2e0ddb4667bb1b91c2f8448e6cbd5cab749f16fb245b0d0bb333612efbb8fd33` == digest aset rilis) — tetapi **kedua node offline dari controller sejak 2026-12-16 13:35 WIB** (locator TLS `controller.lumajangnetworks.my.id` menunjuk IP publik lama VPS-0 `125.164.211.195`; IP publik VPS-0 kini `36.90.174.87`, host Telkom NAT-fronted), VPS-2 gagal memuat pasangan TLS LE (`permission denied` → fallback self-signed), dan layanan legacy OoklaServer masih hidup di VPS-2:5060.
3. **Tooling backup diperbaiki di `main` lebih dulu** (2 commit, sesuai temuan inventaris — detail §3), lalu **backup tereksekusi 3/3**, lalu **DNS dikoreksi**, lalu **deployment/rekonsiliasi via installer pinned**, lalu **verifikasi end-to-end**.

## 2. Pemulihan akses (rotasi kredensial operator)

| Host | Endpoint MCP (baru) | Hasil hari ini |
|---|---|---|
| VPS0 | `https://speedtest.yapsidarussalam.or.id:3902/mcp` | initialize + `shell_exec` OK (root); host up 1d11h (reboot ~17 Des) |
| VPS1 | `https://speedtest.lumajangnetworks.my.id:3902/mcp` | OK (root); sertifikat `*.lumajangnetworks.my.id` (LE) |
| VPS2 | `https://kudus.an-group.my.id:3902/mcp` | OK (root); sertifikat `*.an-group.my.id` (LE) |

Konsisten dengan diagnosis laporan kemarin §3 (kunci dicabut/UAEG reinstall). Semua operasi host pada sesi ini melalui jalur resmi UAEG ini.

## 3. Backup pra-deploy (V28 §6.3) — EXECUTED 3/3, verify=OK

### 3.1 Perbaikan tooling di `main` (prasyarat eksekusi)

- **`1de40c0` — coverage layout nyata**: tooling kemarin disusun buta (tanpa akses host) memakai asumsi layout installer; inventaris nyata menemukan controller di `/opt/speedtestserver` (bin/), node di `/opt/speedtestserver-node`, state `/var/lib/speedtestserver{-node,-executor,-node-executor,-migration}`. Sumber lama hanya akan mengarsipkan 6/16 berkas fixture — seluruh instalasi node + bukti executor/migrasi hilang. Fix menambahkan semua path itu (fixture 16/16, anti-bocor 0, round-trip OK).
- **`038b580` — `STS_TMP`**: verifikasi restore (dekripsi + ekstraksi ganda) membutuhkan ~3-4× ukuran sumber; `/tmp` VPS-1 adalah tmpfs 451 MB vs sumber 326 MB → run pertama gagal jujur di ekstraksi (exit 5, tanpa sukses palsu). `mktemp` dengan template `/tmp` eksplisit mengabaikan `TMPDIR`, maka workspace kini dapat dipilih via `STS_TMP` (VPS-1 dieksekusi dengan `STS_TMP=/var/tmp`, 105 GB bebas).

### 3.2 Eksekusi (urutan VPS2 → VPS0 → VPS1 sesuai V28)

Skrip dieksekusi dari URL ter-pin SHA (`raw.githubusercontent.com/.../038b580/tools/predeploy-backup.sh`, sha256 `6f8baf2b…` terverifikasi di host) — URL branch `main` kena cache CDN basi pada percobaan pertama VPS-1 (hash lama `56b43f4e…` tersaji); pola pin-SHA sama seperti F26.

| Host | Label | Sumber | Berkas | Arsip (B) | sha256 arsip | drift | exit |
|---|---|---|---|---|---|---|---|
| VPS2 | `predeploy-20261218T135303Z` | 10 path (31 MB) | 41 | 16.317.072 | `ebac92d3b018998a9605b1b5c6a102589519c33b0ca747779843072b1845d569` | 0 / kritis 0 | 0 |
| VPS0 | `predeploy-20261218T135325Z` | 7 path (83 MB) | 32 | 35.723.664 | `ec5b8d69cd483959b5d02b0db834bf0950c034eece7945feb54e60187af36e0c` | 2 / kritis 0 | 0 |
| VPS1 | `predeploy-20261218T135618Z` | 10 path (326 MB) | 57 | 233.663.776 | `387c72c6310d6a3176020631adf81e7da689b527d6d4e45ff9c2e2a1f8d37c06` | 2 / kritis 0 | 0 |

Semua: `SUMMARY verify=OK`, `critical_drift=0` (drift non-kritis = berkas hidup `members.json`/`metrics.jsonl`), snapshot DB UAEG ikut terarsip, `backup.key` 0600 root-only. Dua run VPS-1 yang gagal (tmpfs + CDN) dibiarkan sebagai jejak bukti yang jujur di host (direktori `predeploy-…T135355Z` / `…T135636Z` parsial tanpa VERIFY).

**Kunci arsip disalin KE LUAR HOST** (mandat "copy_key_offhost=REQUIRED") melalui deliverable sandbox operator (3 berkas .key 65-byte + panduan restore); kunci TIDAK dimasukkan ke repo/laporan ini.

**Catatan pelengkap (jujur)**: sesi operator antara (~20:20 WIB, setelah rotasi kredensial, sebelum sesi ini) juga telah membuat backup online TAMBAHAN tanpa enkripsi di `/root/backup-instalasi-lama-20261218-*/` (tar.gz + sidecar sha256, layanan tetap berjalan; terverifikasi utuh di ketiga host saat sesi ini: VPS0 35 MB/148 entri, VPS1 223 MB/154 entri, VPS2 26 MB/212 entri; bukti tersimpan di deliverable operator `backup-instalasi-lama-20261218/`). Arsip V28 §6.3 terenkripsi di atas tetap artefak-of-record pra-deploy (verifikasi restore ganda + kunci off-host); backup tambahan itu tidak dihapus dan tidak mengganggu.

## 4. DNS Cloudflare — dikoreksi dan diverifikasi

- **PATCH** `controller.lumajangnetworks.my.id` A `125.164.211.195` → **`36.90.174.87`** (record id `8b44c8a862e4cd435a96e8c974552c81`, DNS-only dipertahankan, 2026-12-18T13:57:36Z, token API operator). Akar masalah: IP publik VPS-0 berubah (dinamis Telkom). Verifikasi: resolusi otoritatif + TLS-SNI benar dari vantage eksternal mengembalikan discovery bertanda tangan penuh; node dapat kembali menjangkau controller.
- **Verifikasi tanpa perubahan**: `speedtest.lumajangnetworks.my.id` → `45.126.249.250` (= IP antarmuka publik VPS-1) dan `kudus.an-group.my.id` → `157.20.207.213` (= IP publik VPS-2) sudah benar.
- Catatan: record placeholder `speedtest.an-group.my.id` → `1.1.1.1` tidak dipakai fleet, dibiarkan apa adanya.
- Zona `yapsidarussalam.or.id` berada di luar dua zona Cloudflare sesi ini (record `speedtest.yapsidarussalam.or.id` sudah benar di kelola pihak lain).

## 5. Deployment / rekonsiliasi fleet (kanal rilis pinned `v1.6.0-beta.2`)

Semua host sudah menjalankan binary release identik pra-deploy, jadi eksekusi yang benar adalah **rekonsiliasi resmi via installer satu-invokasi** (idempoten, rotation-safe, `.env`/properties dipertahankan byte-for-byte, verifikasi trust+enrollment+health dalam invokasi yang sama) — urutan rollout V28: **VPS2 → VPS0 → VPS1**. Launcher pin sha256 core `2f4f3325…` terverifikasi cocok di ketiga host.

**VPS2 (node) — STATUS=ENROLLED.**
- Preflight dedicated-host menolak dulu (fail-closed, tanpa mutasi): `postfix`/`master` (:25) + `nPerfServer` (:8443/:8081, `nperf-server.service`) — workload pra-existing yang menurut keputusan operator terdokumentasi (V18/V19 F04-F07) diizinkan → rerun dengan `--dedicated-allow="master nPerfServer nperf-server postfix"`.
- **Migrasi legacy OoklaServer DIEKSEKUSI oleh mesin migrasi V18 Part 7**: unit `ooklaserver.service` stopped+disabled (terverifikasi); proses residual `/root/speedtest/OoklaServer` (7 pid, 2 resisten TERM → KILL) dimatikan; port 8080 tcp+udp dilepas untuk proyek; properti lama diawetkan (sha `b461b03f…`); inventaris tercatat `/var/lib/speedtestserver-migration/ookla-migration.json`.
- Gerbang TLS gagal-tutup: pasangan LE tidak terbaca user layanan (`/etc/letsencrypt/{live,archive}` 0700 root) → diperbaiki persis sesuai instruksi installer (`chgrp speedtestserver-node` + 0750/0640; teruji `runuser` OK) → rerun **lulus**: binary dipertahankan (proven intact by trust record), consent idempoten, executor+layanan aktif, health OK, native HI→HELLO OK, **heartbeats+gossip aktif**.

**VPS0 (controller+node) — STATUS=CONTROLLER_PLUS_NODE.**
- Pra-gerbang lulus semua (SAN `controller.lumajangnetworks.my.id` OK, terbaca user `speedtestserver`, berlaku s.d. 2027-03-11) → installer **idempoten: tanpa restart layanan** (controller tetap hidup selama proses), health/native/executor OK.

**VPS1 (node, F-Node resmi 75239) — STATUS=ENROLLED.**
- `--dedicated-allow="nPerfServer nperf-server nperf"` (workload pra-existing yang sama).
- Gerbang SAN V20 5.3 menolak advertise `http://45.126.249.250:8080` (IP) terhadap sertifikat domain (lihat §7.2) → **perubahan konfigurasi yang disengaja dan jujur**: `STS_ADVERTISE_ENDPOINT` diubah ke **`https://speedtest.lumajangnetworks.my.id:8080`** (backup inline `.env.bak-advertise-v28` + arsip terenkripsi; alasan: domain resmi registrasi Ookla 75239, tercakup SAN sertifikat, tahan perubahan IP). Rerun lulus: binary dipertahankan, layanan direstart oleh installer, kebijakan port 5060+8080 terjaga, **STATUS=ENROLLED**.

## 6. Verifikasi pasca-deploy (registry revision 393, 21:05–21:06 WIB)

| Anggota | Peran | health | reachable | last_seen | endpoint |
|---|---|---|---|---|---|
| `n-878cd6ff…` (VPS0) | controller+node | healthy | true | 21:05:57 | `https://controller.lumajangnetworks.my.id:8080` |
| `n-41c463c2…` (VPS1) | node | healthy | true | 21:06:00 | `https://speedtest.lumajangnetworks.my.id:8080` |
| `n-d9da0edc…` (VPS2) | node | healthy | true | 21:05:53 | `http://157.20.207.213:8080` |

- Discovery bertanda tangan valid dari vantage eksternal via TLS (`node_count: 3`); health endpoint tiap node menjawab `ok` (VPS1 via TLS domain; VPS2 via http).
- **TLS VPS-2 kini memuat pasangan LE asli**: `TLS context initialized using user-defined certificate (NetGauge-in-TLS + HTTPS on all ports)` — sebelumnya permission-denied → fallback self-signed.
- Journal `err` kosong di ketiga host; seluruh unit aktif (node+executor). Controller tidak direstart (idempoten).

## 7. Temuan baru (jujur; perlu tindak lanjut)

1. **`installer/install-core.sh` baris 1342**: `trap_no: command not found` pada ketiga host (dua locale) — kosmetik, non-fatal, tapi nyata di kanal rilis `v1.6.0-beta.2`.
2. **Gerbang SAN V20 5.3 bergantung versi OpenSSL**: `openssl x509 -checkhost` di **OpenSSL 3.0.22 (VPS-2) SELALU exit 0** walau "does NOT match" → gerbang lolos diam-diam (itulah sebabnya VPS-2 lolos dengan advertise IP + sertifikat domain); di **OpenSSL 3.5.10 (VPS-1)** exit-code benar → gerbang menegakkan. Akibatnya VPS-2 masih advertise `http://157.20.207.213:8080` (IP) dengan sertifikat domain — berfungsi, tapi reinstall di OpenSSL ≥3.5 akan ditolak; **rekomendasi operator**: selaraskan advertise VPS-2 ke `https://kudus.an-group.my.id:8080` (sertifikat wildcard `*.an-group.my.id` sudah mencakup) dan perbaiki gerbang agar tidak bergantung exit-code (parse output atau `-ext subjectAltName`).
3. **tmpfs `/tmp` VPS-1 451 MB** vs kebutuhan verifikasi 3-4× sumber (fixed `038b580`; dieksekusi `STS_TMP=/var/tmp`).
4. **Cache CDN raw URL branch** menyajikan bytes basi ±menit — eksekusi host harus memakai URL ter-pin SHA/tag (pola F26; dilakukan di sesi ini).
5. **Renewal LE VPS-2**: certbot akan menulis `privkey<N+1>.pem` baru `root:root 0600` → keterbacaan layanan rusak lagi; rekomendasi deploy-hook (`chgrp speedtestserver-node && chmod 0640`) setelah renewal.
6. Coverage tooling backup lama 6/16 berkas fixture (fixed `1de40c0`) — bukti bahwa tooling yang tidak pernah menyentuh host nyata wajib diverifikasi ulang begitu akses tersedia.

## 8. Batas dan kejujuran

- **Tidak ada rilis baru dipotong** (upacara operator; kanal tetap `v1.6.0-beta.2`; main berisi pekerjaan V23+ yang belum dirilis).
- **Tidak ada sesi official-CLI baru** pada sesi ini (upacara operator; acceptance klien resmi tercatat terakhir V22/U-13 PASS_REAL).
- Kunci/secret (UAEG, Cloudflare, PAT, kunci arsip) tidak pernah dicetak/diarsipkan ke repo/laporan; hanya identifier non-rahasia (key ID, digest, record ID) yang dirujuk.
- **Rollback tersedia**: arsip terenkripsi + kunci off-host + `BACKUP_README.txt` per host; rollback deployment harus memulihkan binary known-good + config TANPA meregenerasi identitas (mandat V28).
- VPSxxx tidak termasuk sesi ini (menunggu penetapan host; runbook `docs/operations/vpsxxx-runbook.md` tetap current).

## 9. Keterkaitan mandat

- V28 §6.3 kondisi 4 (backup terenkripsi + verifikasi restore pra-deploy) → `tools/predeploy-backup.sh` @ `038b580` + eksekusi §3 → dokumen ini. **Prasyarat deployment terpenuhi.**
- "Urutan rollout" V28 (VPS2 → VPS0 → VPS1) → dieksekusi §5, hasil terverifikasi §6.
- Bagian "Rollback dan pengendalian perubahan" → arsip + kunci + panduan restore §3.2, perubahan konfigurasi tercatat §5.
- Status sebelumnya dari dokumen persiapan: `BACKUP_EXECUTED=NO` → kini **YES 3/3**; temuan akses kemarin (401/timeout) terkonfirmasi teratasi oleh rotasi kredensial operator.

## 10. Tindak lanjut eksekusi (v28b, 2026-12-18 21:14–21:30 WIB) — temuan §7.2/§7.5 dieksekusi + dua risiko laten baru ditemukan dan dinetralkan

Mandat operator: "lanjutkan sampai selesai dan pastikan target tercapai tanpa kendala dan masalah apapun". Sesi lanjutan memverifikasi ulang seluruh hasil §3–§6 dari vantage eksternal dan internal (registry, health, discovery, native plane, integritas checksum seluruh arsip backup — semua LULUS), lalu mengeksekusi perbaikan berikut di host:

**10.1 Advertise VPS-2 disejajarkan ke domain HTTPS (mengeksekusi rekomendasi §7.2).**
`STS_ADVERTISE_ENDPOINT` `http://157.20.207.213:8080` → **`https://kudus.an-group.my.id:8080`** (backup inline `/opt/speedtestserver-node/.env.bak-advertise-v28b-20261218-142033`; perpindahan via konfigurasi dengan pola §5-VPS1). SAN wildcard `*.an-group.my.id` diverifikasi mencakup `kudus.an-group.my.id`. Registry revision 393 → 394: endpoint anggota `n-d9da0edc…` berpindah via signed heartbeat (epoch 338→339), tetap healthy+reachable. Verifikasi eksternal CA-validated: `https://kudus.an-group.my.id:8080/swarm/v1/health` → 200 `ok` (rantai Let's Encrypt, CN `*.an-group.my.id`, valid s.d. 2027-02-03). Node kini tahan perubahan IP publik (akar masalah offline 16 Des tidak terulang selama record DNS kudus dijaga operator).

**10.2 Deploy-hook certbot VPS-2 (mengeksekusi rekomendasi §7.5).**
`/etc/letsencrypt/renewal-hooks/deploy/speedtestserver-node-tls.sh` (0755 root): setelah renewal `an-group.my.id` (dns-cloudflare), re-apply `chgrp speedtestserver-node` + 0750/0640 pada `live`/`archive` (berkas arsip renewal baru default `root:root 0600`), lalu restart `speedtestserver-node.service`. **Teruji end-to-end saat pemasangan**: perms dipulihkan, layanan restart, pasangan LE asli dimuat ulang (`TLS context initialized using user-defined certificate`), health `ok`, privkey terbaca user layanan (`runuser` OK), native HI→HELLO `HELLO 2.11 (2.11.5)`.

**10.3 RISIKO BARU (belum tercatat §7) — cron legacy `ookla-daily-restart` di VPS-2.**
`restart_if_running()` pada `ooklaserver.sh` resmi Ookla ternyata `stop_if_running` + `start` dengan **start tidak bersyarat** → cron `0 0 * * *` akan MENYALAKAN legacy `OoklaServer` pada 8080 tcp+udp setiap tengah malam — tabrakan langsung dengan node swarm (jendela bahaya nyata bila layanan sedang restart tepat saat itu; berkala setiap malam). **Dinonaktifkan** dengan penanda terdokumentasi di crontab; backup `/root/crontab.bak-v28b-20261218-142033`; pid basi `OoklaServer.pid` (276924, tidak hidup) dihapus (mencegah `kill` pada pid daur ulang). Cron monitoring operator pra-existing (`cron-speedtest.sh` jam-an, `cron-speedtest5.sh` 5-menitan — klien resmi ke endpoint kudus) dan `zt-moon-updater` sengaja dibiarkan. VPS-0/VPS-1 diperiksa bersih (crontab legacy sudah dikomentari / tidak ada).

**10.4 RISIKO LATEN (baru) — deploy-hook lama VPS-1 menarget jalur mati.**
Hook pra-existing `/etc/letsencrypt/renewal-hooks/deploy/speedtestserver` (23 Nov) menyalin hasil renewal ke `/var/lib/speedtestserver/certs/` milik user `speedtestserver` (era controller lama) — jalur yang **tidak dipakai layanan aktif** (`speedtestserver-node` membaca `/etc/speedtestserver/tls/le-*.pem`). Akibat: renewal ~8 Feb 2027 (cert berlaku s.d. 10 Mar 2027) tidak akan memperbarui sertifikat aktif → HTTPS advertise VPS-1 kedaluwarsa diam-diam. **Diganti** hook yang menginstal pasangan baru ke jalur aktif (`root:speedtestserver-node` 0644/0640) + restart layanan; hook lama diarsipkan `/root/speedtestserver-deploy-hook-legacy-20261218.sh`. **Teruji end-to-end**: layanan restart, LE asli dimuat, health `ok`, native `HELLO 2.11 (2.11.5)`, heartbeat lanjut (registry rev 395 healthy+reachable).

**10.5 Catatan maintenance operator (jujur; tidak menghalangi hari ini).**
- Pasangan TLS controller VPS-0 (`/etc/speedtestserver/tls/controller-*.pem`, CN `controller.lumajangnetworks.my.id`, berlaku s.d. **2027-03-11**) adalah **salinan statis** — tidak dikelola certbot VPS-0 mana pun (certbot VPS-0 hanya mengelola `speedtest.yapsidarussalam.or.id` untuk UAEG, dengan hook `uaeg.sh` tersendiri). Perlu penyegaran manual operator sebelum kedaluwarsa agar jalur controller TLS tetap sehat.
- Native plane terverifikasi `HELLO 2.11 (2.11.5)` di **ketiga** node; journal `err` kosong; registry rev 395 3/3 healthy+reachable; seluruh checksum backup (plain `instalasi-lama` + terenkripsi `predeploy`) LULUS di ketiga host (`sha256sum -c`).

**10.6 Yang tetap terbuka (jujur).** Sisi-kode dari §7.1 (`trap_no` baris 1342) dan §7.2 (gerbang SAN exit-code OpenSSL) menunggu kanal rilis berikutnya — keduanya tidak menghalangi operasi fleet saat ini. Tidak ada rilis baru dipotong, tidak ada sesi official-CLI baru, VPSxxx tidak disentuh.
