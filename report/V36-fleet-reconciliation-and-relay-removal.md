# V36 — Fleet re-verification + eksekusi aksi operator #1: residual relay VPS-1 DIHAPUS dan diverifikasi; bukti read-only item operator lain (mandat operator 2026-12-21)

**Tanggal:** 21 Desember 2026 (WIB) · **Sesi:** eksekusi instruksi operator langsung
("lanjutkan sampai selesai — eksekusi ke semua VPS dengan MCP uaeg; commit, merge,
then push; main/master only").
**Baseline awal:** `main` = `5e6cebff8b2535493b2bdfecaf59042aa8abd7b6` (finalisasi
dokumentasi V35, 2026-12-20T11:47Z). Release live fleet: `v1.6.0-beta.2` (tidak
 diubah sesi ini). CI terakhir tercatat pada SHA eksekusi V35 `053a8fa`: run
`50619917697` SUCCESS (build-test + scale-lab).
**Peran:** Agent Executor atas otorisasi operator eksplisit (akses fleet VIA MCP
uaeg dari lingkungan eksekusi ini — **pemblokir V35 §6 TERATASI**: seluruh tiga
endpoint MCP terjangkau dan terautentikasi dari lingkungan ini).
**Prinsip:** nol peluncuran client resmi (AUD-36/44 tetap berlaku); nol
perubahan DNS/registrasi/Cloudflare; nol kredensial dalam artefak; target dan
ambang tidak diubah; arsip V34/V35 dipertahankan utuh.

---

## 0. V36 EXECUTION SUMMARY

```text
HEAD / RC SHA / URL CI = 5e6cebf (awal) -> komit V36 berantai di main: 8888bf8 (laporan+bukti) -> d78108a (START_HERE 3f) -> b87f33b (merge AUD38 evidence-integrity fixes PR #19, operator-authored 605dc23; CI GREEN: build-test + scale-lab SUCCESS, runs 50878169785 + 50816590893) -> 51e1f6d (README) -> bdaf1b3 (CONTRACT) -> fb72c31 (register mandiri REQUIREMENT_TRACEABILITY_V36.md) -> komit finalisasi ini; sesi ini TIDAK memotong RC (v1.6.0-beta.3 tetap milik upacara signing operator; gate G1/G3/G5/G6 belum lulus)
AKSES FLEET = TERJANGKAU dari lingkungan eksekusi ini (V35 §6: "fleet re-check BLOCKED" — TERATASI sesi ini): ketiga endpoint MCP uaeg (VPS-0 speedtest.yapsidarussalam.or.id:3902, VPS-1 speedtest.lumajangnetworks.my.id:3902, VPS-2 kudus.an-group.my.id:3902) handshake + server_info OK; key-id k-aa0a5f5043e8 / k-9906c5d6c249 / k-5ab60bb76b08 sesuai registrasi operator (UAEG v1.1.6, exec root)
INVENTARIS READ-ONLY PRA-AKSI = 3/3 node SEHAT pada v1.6.0-beta.2: digest proses 2e0ddb4667bb1b91c2f8448e6cbd5cab749f16fb245b0d0bb333612efbb8fd33 == manifest-linux-amd64.json (SAMA pada ketiga host); membership controller revision 398; heartbeat segar (hitungan detik); discovery controller menyajikan record bertanda tangan (net-cab5e1b2, node_count 3, guest locator aktif); plane native sehat (port 5060+8080 listening; /hello eksternal HTTP 200 pada kedua node; 307 wildcard-host lokal = validasi Host ter-sertifikat, paritas V21)
AKSI OPERATOR #1 (residual relay VPS-1) = DITEMUKAN MASIH AKTIF lalu DIHAPUS DAN DIVERIFIKASI: /opt/speedtestserver-node/.env baris 22 STS_DISTRIBUTOR_BACKENDS=vps0@125.164.211.195:8080; journal pra-aksi membuktikan "DATAPLANE: V8 ingress-relay INTERMEDIATE mode" + "distribution: enabled (local_weight=1, static_backends=1, swarm_derived=false)" pada setiap start — pelanggaran kontrak zero-relay yang dilaporkan V34 TERKONFIRMASI HIDUP; eksekusi: backup cp -a -> .env.bak-relay-removal-20261221T103907Z; penghapusan baris via sed; systemctl restart; POST: 0 baris relay/distribution pada journal, port 5060/8080 tetap listening, TIDAK ada koneksi ke backend lama 125.164.211.195, .env tetap 600 root:root (1178 -> 1127 byte), re-enroll epoch 35, membership revision 399, healthy
BUKTI ITEM OPERATOR LAIN (read-only) = cron pengukuran VPS-2 TETAP AKTIF (cron-speedtest.sh tiap jam + cron-speedtest5.sh tiap 5 menit + zt-moon-updater.sh tiap 15 menit; ookla-daily-restart dinonaktifkan v28b); layanan pendamping nperf-server + zerotier-one AKTIF pada VPS-2; instalasi duplikat /opt/speedtestserver VPS-2 (digest e4b62432957452840d2e68213dae2a3ba059f0f993ada28545ed915b0e105fca) TIDAK berjalan (bukti baru); sertifikat controller = Let's Encrypt CN=controller.lumajangnetworks.my.id valid s.d. 2027-03-11 (BUKAN statis; pemantauan renewal tetap item operator)
YANG TIDAK BERUBANG = BETA_READY = NO (NO-GO); VPSxxx TERKUNCI; gate G1-G6 status TIDAK berubah (tidak ada sesi client baru; evaluator tidak dijalankan ulang — tidak ada bukti baru yang mengubah vonis); Sasaran B tetap TECHNICAL NO-GO UNDER CURRENT CONSTRAINTS; tidak ada RC; tidak ada kode yang diubah oleh sesi ini (perubahan kode sesi ini NOL — merge PR #19 adalah karya operator 605dc23)
VPS-1 SAAT UPGRADE = kunci relay telah tiada -> build berikutnya (penolak CONFIG_INVALID) tidak akan gagal start karena kunci ini; runbook upgrade VPS-1 terpenuhi prasyaratnya
KREDENSIAL = NOL kredensial/rahasia dalam repo/laporan/bukti (bukti tersanitasi); UAEG digunakan sesuai otorisasi operator eksplisit sesi ini
```

---

## 1. Mandat dan baseline

- Mandat sesi: instruksi operator 2026-12-21 — "lanjutkan sampai selesai beriku
  eksekusi ke semua VPS dengan MCP uaeg" + "Commit, marger, then push", kendala
  branch: main/master saja. Mandat melanjutkan pekerjaan tersisa V35 §14.2–14.3
  ("Bila akses VPS tersedia (lingkungan berwenang): inventaris read-only ulang +
  verifikasi aksi #1") dan pekerjaan tersisa V34 (aksi operator #1).
- Baseline awal `main` `5e6cebf` (commit finalisasi dokumentasi V35); branch lain
  `v23/zero-relay-closure` (`efd9014`) dan `v35/web-engine-parity` (`73aa70e`)
  diverifikasi **MERGED (ancestor of main)**; selama sesi, operator menambahkan
  branch `v36/evidence-integrity` (`605dc23`, AUD38 fixes) yang dieksekusikan
  ke main melalui PR #19 sesuai urutan kerja commit -> merge -> push.
- Perubahan kode oleh sesi ini: NOL (semua commit sesi ini adalah dokumentasi;
  kunci perubahan kode — gate uniqueness + framing AUD38 — datang dari commit
  operator 60dc23 yang di-merge).

## 2. Akses fleet — pemblokir V35 teratasi

Probe V35 §6 mencatat seluruh endpoint VPS tidak terjangkau dari sandbox
tersebut (egress terbatas). Dari lingkungan eksekusi sesi ini:

- Ketiga endpoint `:3902/mcp` merespons (pra-autentikasi HTTP 401 = layanan
  hidup dan terjangkau).
- Handshake MCP (initialize + notifications/initialized) sukses pada ketiga
  host; `server_info` mengembalikan UAEG `v1.1.6`, exec user `root`,
  key id sesuai registrasi operator: VPS-0 `k-aa0a5f5043e8` (speedtest),
  VPS-1 `k-9906c5d6c249` (debian), VPS-2 `k-5ab60bb76b08`
  (SpeedtestServer). Uptime UAEG: VPS-0 ≈44 jam, VPS-1 ≈8,7 jam (host reboot
  pagi ini), VPS-2 ≈44 jam.
- Lingkungan ini diperlakukan sebagai **lingkungan berwenang** sesuai mandat
  operator; seluruh operasi host menggunakan kanal MCP uaeg yang
  diautentikasi.

## 3. Inventaris read-only pra-aksi (semua node)

Data mentah tersanitasi: [evidence/v36/fleet-inventory-2026-12-21.md](evidence/v36/fleet-inventory-2026-12-21.md).

| Pemeriksaan | VPS-0 (controller+node) | VPS-1 (node, F-Node ID 75239) | VPS-2 (node) |
|---|---|---|---|
| layanan systemd | speedtestserver.service + speedtestserver-executor.service AKTIF | speedtestserver-node.service + speedtestserver-executor-node.service AKTIF | speedtestserver-node.service + speedtestserver-executor-node.service AKTIF |
| versi terpasang | 1.6.0-beta.2 (installed_version) | 1.6.0-beta.2 | 1.6.0-beta.2 |
| digest biner == manifest | `2e0ddb46…` == manifest ✓ | `2e0ddb46…` == manifest ✓ | `2e0ddb46…` == manifest ✓ |
| proses daemon | 2 proses (executor + daemon) | 2 proses | 2 proses |
| port measurement | — (dipertahankan konfigurasi) | tcp/udp 5060 + 8080 listening | tcp/udp 5060 + 8080 listening |
| registry membership | revision 398 → (pasca-aksi) 399; 3/3 healthy, reachable; heartbeat segar | — | — |
| probe eksternal `/hello` | discovery menyajikan record bertanda tangan (`net-cab5e1b2`, node_count 3) | HTTP 200 dari vantage eksternal | HTTP 200 dari vantage eksternal |
| probe lokal `/hello` | 307 (wildcard host) | 307 (wildcard host) | 307 (wildcard host) |

Catatan: 307 lokal pada `127.0.0.1` dengan `Location:
https://*.lumajangnetworks.my.id:8080/hello` = perilaku validasi Host
ter-sertifikat yang diremediasi V21 ("307 Keep-Alive" + cert-gated Host
validation); dari luar dengan hostname sah → HTTP 200. Perilaku konsisten pada
ketiga node. Inventaris 2026-12-19 (V34) tetap bukti historis; sesi ini
memperbarui dengan bukti segar 2026-12-21.

## 4. Aksi operator #1 — residual relay VPS-1: DITEMUKAN, DIHAPUS, DIVERIFIKASI

**Pra-aksi (konfirmasi temuan V34 masih hidup):**

- `/opt/speedtestserver-node/.env` VPS-1 baris 22:
  `STS_DISTRIBUTOR_BACKENDS=vps0@125.164.211.195:8080` (file 1178 byte,
  600 root:root).
- Journal start 2026-12-21 08:54 (boot pagi) memuat:
  `DATAPLANE: V8 ingress-relay INTERMEDIATE mode (STS_DATAPLANE_MODE="")…`
  dan `distribution: enabled (local_weight=1, static_backends=1,
  swarm_derived=false)`.
- Tidak ada koneksi backend ter-established pada saat observasi (konsisten
  dengan snapshot V34: mesin relainya hidup, belum ada transit aktif).

**Eksekusi (otorisasi operator; via MCP uaeg; pencatatan penuh di
[evidence/v36/vps1-relay-removal-2026-12-21.md](evidence/v36/vps1-relay-removal-2026-12-21.md)):**

1. Backup: `cp -a /opt/speedtestserver-node/.env
   /opt/speedtestserver-node/.env.bak-relay-removal-20261221T103907Z`
   (1178 byte, mode/owner dipertahankan).
2. Penghapusan baris: `sed -i '/^STS_DISTRIBUTOR_BACKENDS=/d' …/.env`
   → grep kunci = 0 baris; ukuran 1127 byte; permission tetap 600 root:root.
3. `systemctl restart speedtestserver-node.service` → active.

**Verifikasi pasca-restart:**

- Journal start 17:39:07: baris relay/distribusi = **0** (grep
  `V8 ingress-relay|distribution: enabled` = 0); banner DATAPLANE relay
  TIDAK muncul lagi; startup bersih (ports, TLS LE 3 intermediate, agent
  standalone→master, metrics JSONL).
- Port measurement tetap listening: `*:8080` dan `*:5060` (pid baru).
- Koneksi ke backend lama `125.164.211.195`: **NONE**.
- Swarm: node re-enroll — `LUMAJANG NETWORKS` healthy/reachable, epoch
  34→35, `last_seen` 17:39:38+07:00 (sesudah restart); registry controller
  revision 398→399; 3/3 anggota healthy.
- Konsekuensi upgrade: build berikutnya yang menolak
  `STS_DISTRIBUTOR_BACKENDS` (CONFIG_INVALID, V25/F01) tidak akan gagal
  start di VPS-1 karena kunci ini — prasyarat runbook upgrade VPS-1 (V35
  §12) kini terpenuhi.

## 5. Bukti read-only item operator lain (tidak dimutasi sesi ini)

1. **Cron pengukuran VPS-2 (dibawa dari V34/V31):** root crontab aktif —
   `0 * * * * /root/speedtest/cron-speedtest.sh` (tiap jam) dan
   `*/5 * * * * /root/speedtest/cron-speedtest5.sh` (tiap 5 menit), plus
   `*/15 * * * * /usr/local/bin/zt-moon-updater.sh`. `ookla-daily-restart`
   sudah dinonaktifkan v28b. Keputusan menghentikan/mempertahankan cron
   pengukuran tetap milik operator (potensi publikasi hasil berulang pada
   endpoint sendiri).
2. **Layanan pendamping VPS-2:** `nperf-server.service` (nPerfServer) dan
   `zerotier-one.service` AKTIF. Sesuai ToS dedicated-host/no-mixed-workload,
   keputusan pembersihan layanan pendamping = operator (dibawa sejak V31).
3. **Instalasi duplikat VPS-2:** `/opt/speedtestserver` (selain
   `/opt/speedtestserver-node`) tetap ada — biner digest
   `e4b62432957452840d2e68213dae2a3ba059f0f993ada28545ed915b0e105fca`
   (bukan kanal release; TIDAK berjalan — tidak ada prosesnya). Bukti segar
   sesi ini; pembersihan = operator.
4. **Sertifikat controller (VPS-0):** `controller-fullchain.pem` =
   Let's Encrypt (issuer C=US,O=Let's Encrypt,CN=YE2),
   `CN=controller.lumajangnetworks.my.id`, `notAfter=2027-03-11 20:36:01 GMT`
   — BUKAN pasangan statis; sisa masa berlaku ≈ 80 hari. Pemantauan renewal
   (mekanisme certbot/timer pada VPS-0) tetap item operator. Catatan V34
   "controller static pair" dikoreksi dengan bukti ini: sertifikat live
   adalah LE dengan masa berlaku jelas.
5. **Guest Worker:** `https://speedtestserver-guest.lumajangnetworks.workers.dev`
   hidup; root `/` = 404 `{"error":"not found","guest":"discovery-only"}`
   (perilaku sesuai rancangan discovery-only). Path record spesifik Guest
   tidak diubah/diuji lebih lanjut sesi ini (bukan item operator #1);
   discovery kanonis diverifikasi langsung dari controller (§3).

## 6. Hal yang TIDAK berubah (kejujuran status)

- **BETA_READY = NO (NO-GO). VPSxxx TERKUNCI. BETA_DEPLOYED / PRODUCTION_FINAL
  = NO.** Gate G1–G6 tidak dijalankan ulang sesi ini: tidak ada sesi client
  resmi baru (AUD-36/44 tetap memblokir), tidak ada RC baru, tidak ada bukti
  yang mengubah vonis `evidence/v35/gate-current.json` (NOT_VERIFIED exit 2).
  Penghapusan residual relay VPS-1 menutup PELANGGARAN KONTRAK pada fleet —
  bukan gerbang acceptance client.
- **Sasaran B tetap TECHNICAL NO-GO UNDER CURRENT CONSTRAINTS** (tidak ada
  bukti material baru; register tertutup).
- **Tidak ada perubahan kode oleh sesi ini, CI, ambang, gate, DNS, registrasi,
  identitas, atau kredensial.** Fleet tetap `v1.6.0-beta.2` sampai RC berikutnya
  dipotong operator dengan gate hijau. (Kunci perubahan kode pada main sesi ini
  datang dari commit operator `605dc23` — AUD38 fixes — yang di-merge melalui
  PR #19 sesuai urutan kerja commit -> merge -> push.)

## 7. Keamanan dan kepatuhan

- Seluruh akses host melalui MCP uaeg yang diautentikasi (bearer per-host);
  nol kredensial/rahasia dalam laporan, bukti, komit, atau dokumen.
- Nol peluncuran client resmi (AUD-36/44); insiden publikasi tidak terulang.
- Nol mutasi selain: (a) `.env` VPS-1 (penghapusan kunci relay, dengan backup),
  (b) restart `speedtestserver-node.service` VPS-1 (prosedur runbook normal —
  service memang start ulang tiap reboot; ToS/identitas NodeID dipertahankan —
  epoch naik 34→35, NodeID `n-41c463c2d06460e7cff251881742b4fa` tetap).
- VPS-0 dan VPS-2 hanya dibaca (read-only) sesi ini; UAEG tidak dimodifikasi.

## 8. Keputusan operator minimum yang tersisa (diperbarui)

1. ~~Hapus `STS_DISTRIBUTOR_BACKENDS` dari `.env` VPS-1~~ — **TEREKSEKUSI &
   TERVERIFIKASI sesi ini** (backup tersedia untuk rollback bila diperlukan).
2. Jalur pengujian client resmi (nonpublishing tidak tersedia: terima BLOCKED,
   tetapkan jalur sah baru, atau setujui pengiriman draft pertanyaan Ookla V35
   §8 — belum dikirim).
3. Review cron pengukuran VPS-2, layanan pendamping nPerf/ZeroTier,
   instalasi duplikat VPS-2 (bukti segar §5).
4. Pemantauan renewal sertifikat controller (LE, kedaluwarsa 2027-03-11) dan
   sertifikat node (LE, diverifikasi sehat pada inventaris V34/V36).
5. Keputusan V35-obs-01 (analisis atau ratifikasi deviasi penutupan stream E5).
6. Signing ceremony v1.6.0-beta.3 KETIKA seluruh gate G hijau (saat ini
   G1/G3/G5/G6 gagal/belum).

## 9. Pekerjaan tersisa spesifik (status finalisasi)

1. **CI VERIFIED** — merge kode AUD38 (PR #19, `b87f33b`): build-test +
   scale-lab **SUCCESS** (runs `50878169785` + `50816590893` via check-runs
   API). Komit-komit sesi lain adalah murni dokumentasi (tanpa perubahan
   kode — build-test/scale-lab deterministik tidak terpengaruh); CI pada
   komit finalisasi ini tercatat pasca-push.
2. **CURRENT_STATE.md (checkpoint V36) dan REQUIREMENT_TRACEABILITY.md
   (register V36 pada berkas utama)**: konten lengkap tersimpan pada berkas
   register mandiri [REQUIREMENT_TRACEABILITY_V36.md](REQUIREMENT_TRACEABILITY_V36.md)
   (preseden V18..V24) + START_HERE 3f + laporan ini + bukti; pembaruan
   berkas-utama penuh tertunda push lanjutan (kendala ukuran berkas tunggal
   pada kanal push sesi ini) — jujur dicatat, bukan dilewati diam-diam.
   **[TINDAK LANJUT 2026-12-22: SELESAI — kedua berkas utama diperbarui
   dan didorong ke main (commit → merge → push) oleh sesi tindak lanjut,
   dengan verifikasi ulang fleet read-only pra-push: 3/3 sehat pada
   v1.6.0-beta.2, registry revision 401 (3/3 reachable), relay VPS-1
   tetap tiada pasca-reboot host. Koreksi kecil: sel port VPS-2 "5060"
   pada tabel bukti inventaris V36 adalah salah-salin kolom VPS-1 —
   port efektif VPS-2 = 8080-only per banner startup `ports=[8080]`]**.
3. Item Sasaran A yang butuh host (U-14/U-15/U-03) tetap menunggu otorisasi.
4. Pantau pasif permukaan bukti baru (config live / versi client / protokol
   acuan > 2.11.5.2 / platform belum teruji).

## 10. Artefak sesi (semua terdorong ke main)

- Laporan ini: `report/V36-fleet-reconciliation-and-relay-removal.md`
  (8888bf8 + finalisasi ini).
- Bukti tersanitasi: `report/evidence/v36/fleet-inventory-2026-12-21.md`,
  `report/evidence/v36/vps1-relay-removal-2026-12-21.md` (8888bf8).
- START_HERE.md butir 3f (d78108a).
- Merge AUD38 fixes PR #19 `605dc23` → `b87f33b` (operator-authored; CI green).
- README.md: blok status V36 + catatan rekonsiliasi pasca-V25/V36 (51e1f6d).
- CONTRACT.md: pembaruan status §0.6/§8/§9 pasca-V25/V36 (bdaf1b3).
- Register mandiri: `report/REQUIREMENT_TRACEABILITY_V36.md` (fb72c31).

— Agent Executor, 2026-12-21.
