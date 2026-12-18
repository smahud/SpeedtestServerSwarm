# Pre-deploy backup VPS0/VPS1/VPS2 — tooling tervalidasi, eksekusi terblokir akses (kunci UAEG ditolak)

**Doc ID:** SSC-BACKUP-PRE-V28 · **Date:** 2026-12-18 (WIB)
**Mandat:** arahan operator 18 Desember 2026 — "Backup instalasi lama sebelum deploy ke VPS0 VPS1 VPS2" — dalam kerangka master prompt V28 §6.3 (syarat 1, 3, 4, 15) dan bagian "Rollback dan pengendalian perubahan".
**Method:** probe konektivitas/autentikasi read-only dari vantage audit eksternal + pengembangan dan validasi tooling backup pada fixture lokal (non-root). Tidak ada mutasi pada host, DNS, layanan, Cloudflare, atau registrasi Ookla pada sesi ini.

**Status:** `BACKUP_EXECUTED=NO — terblokir akses (§2–§3)` · `TOOLING: tools/predeploy-backup.sh — DIBUAT, TESTED (fixture lokal)` · `LIVE_MUTATION: TIDAK ADA`

---

## 1. Ringkasan eksekusi

Sesi ini diminta membuat backup instalasi lama pada VPS0/VPS1/VPS2 sebelum
deployment. Urutan kerja: (a) verifikasi mandat dan pemetaan instalasi dari
repositori (installer produksi, laporan fleet V22, runbook operasi);
(b) uji jalur akses UAEG MCP tiap host; (c) eksekusi backup; (d) dokumentasi.

Hasil (b): dua dari tiga jalur akses mencapai server UAEG tetapi MENOLAK
kredensial yang diberikan operator (HTTP 401, kode `-32001` "invalid or
revoked bearer token" pada semua bentuk presentasi kredensial yang didukung
UAEG); VPS0 tidak dapat dijangkau sama sekali dari vantage audit (TCP timeout
pada port 3902 dan 8080, dua kali percobaan). Karena tidak ada jalur eksekusi
yang sah, langkah (c) TIDAK dijalankan: tidak ada perintah yang dieksekusi
pada host mana pun dan tidak ada arsip backup yang dibuat.

Sesuai mandat ("pekerjaan implementasi ... harus terus berjalan ketika suatu
akses eksternal terhalang; jangan berhenti sesudah satu laporan"), sesi ini
menyelesaikan seluruh pekerjaan yang dapat dibuktikan tanpa akses host:
tooling backup pra-deploy yang lengkap dan tervalidasi — siap dieksekusi
dengan satu perintah per host (`tools/predeploy-backup.sh`, §4–§6) — beserta
diagnosis akses dan prosedur pemulihannya (§3).

## 2. Bukti probe akses (read-only, 2026-12-18 UTC)

| Host | Endpoint MCP (diberikan operator) | Resolusi DNS | TCP | TLS | Autentikasi | Key ID (dari output pembuatan) |
|---|---|---|---|---|---|---|
| VPS0 | `https://speedtest.yapsidarussalam.or.id:3902/mcp` | `125.164.211.195` | **TIMEOUT** (3902 dan 8080; 2× percobaan) | — | tidak terjangkau | `k-aa0a5f5043e8` "speedtest" — tidak terverifikasi |
| VPS1 | `https://45.126.249.250:3902/mcp` | (IP langsung) | OK | OK — cert `*.lumajangnetworks.my.id` (Let's Encrypt) | **401 `-32001` invalid or revoked** | `k-9906c5d6c249` "debian" — DITOLAK |
| VPS2 (LAN) | `https://192.168.50.253:3902/mcp` | `192.168.50.253` | unreachable dari vantage eksternal (RFC1918; sesuai desain) | — | — | — |
| VPS2 (publik) | `https://157.20.207.213:3902/mcp`, `https://kudus.an-group.my.id:3902/mcp` | kudus → `157.20.207.213` | OK | OK — cert `*.an-group.my.id` (Let's Encrypt) | **401 `-32001` invalid or revoked** | `k-5ab60bb76b08` "SpeedtestServer" — DITOLAK |

Respons penolakan (identik pada VPS1 dan VPS2; diuji melalui header Bearer
dengan inisialisasi MCP JSON-RPC penuh, query-param `?key=`, dan uji silang
ketiga kunci ke kedua endpoint — menyingkirkan kemungkinan kunci tertukar
antarendpoint):

```json
{"jsonrpc": "2.0", "error": {"code": -32001, "message": "Unauthorized: invalid or revoked bearer token"}, "id": null}
```

Catatan:

- Endpoint VPS2 yang diberikan operator (`192.168.50.253:3902`) hanya dapat
  dijangkau dari jaringan internal. Listener MCP publik VPS2 terbukti HIDUP
  di `157.20.207.213:3902` (serta `kudus.an-group.my.id:3902`) — jalur
  alternatif yang sah untuk eksekusi eksternal; sertifikat dan error UAEG
  standar terverifikasi.
- `125.164.211.195` adalah IP yang sama dengan record
  `controller.lumajangnetworks.my.id` pada laporan V22 (2026-12-15): resolusi
  DNS masih konsisten dengan observasi lama, tetapi host tidak merespons TCP
  dari vantage ini. Kemungkinan: IP publik dinamis telah berubah (DNS stale),
  port-forward/NAT berubah, atau host down — harus diverifikasi dari sisi
  operator.
- Semua probe bersifat read-only. Zona Cloudflare `lumajangnetworks.my.id`
  dan `an-group.my.id` TIDAK disentuh (tidak ada perubahan DNS; kredensial
  Cloudflare tidak digunakan pada sesi ini).

## 3. Bloker dan pemulihan (aksi operator)

1. **Kunci UAEG ditolak (VPS1, VPS2).** Server menjawab 401 standar UAEG
   untuk semua presentasi; probe tanpa kredensial mencapai server, sehingga
   kegagalan BUKAN pada jaringan vantage. Kemungkinan penyebab: kunci
   dicabut setelah disalin, UAEG di-reinstall (database kunci hilang), atau
   salah-salin secret. Pemulihan (di tiap host, dari konsol/akses lokal):
   `sudo uaeg keys rotate k-9906c5d6c249` (VPS1),
   `sudo uaeg keys rotate k-5ab60bb76b08` (VPS2),
   `sudo uaeg keys rotate k-aa0a5f5043e8` (VPS0) —
   atau `sudo uaeg generate --name <nama>` untuk kunci baru; simpan secret
   baru dengan aman lalu ulangi sesi backup.
2. **VPS0 tidak terjangkau dari luar.** Verifikasi dari sisi operator:
   `sudo uaeg status` / `sudo uaeg doctor` di VPS0; cek apakah IP publik masih
   `125.164.211.195` (`curl -4 ifconfig.me`). Bila IP berubah, perbarui DNS
   `speedtest.yapsidarussalam.or.id` — zona `yapsidarussalam.or.id` berada di
   luar dua zona Cloudflare yang diberikan sesi ini, jadi membutuhkan
   otorisasi zona terpisah.
3. **Endpoint LAN VPS2.** Untuk eksekusi dari luar gunakan
   `https://157.20.207.213:3902/mcp` (terbukti hidup); endpoint
   `192.168.50.253:3902` tetap sah dari jaringan internal.

## 4. Tooling yang disiapkan: `tools/predeploy-backup.sh`

Satu perintah per host; menutup syarat V28 §6.3 butir 4 ("Encrypted/verified
backup of configuration and required state; test restore/rollback path")
dan mencatat preflight butir 1/3/15 (identifikasi host, kondisi layanan/port,
digest release, identitas swarm, jurnal — tanpa rahasia).

Cakupan (ditemukan otomatis, gagal-tutup bila tidak ada sumber):

- `/opt/SpeedtestServerSwarm` — instalasi kanonik (binary, config).
- `/opt/speedtestserver` — duplikat legacy `1.6.0-beta.1` di VPS2
  (V19-C9/V22): di-ARSIPKAN, tidak dihapus, tidak diubah.
- `/root/data` — `.env`, `OoklaServer.properties`, state swarm
  (members/locator/metrics).
- `/var/lib/speedtestserver` — state legacy (bila ada).
- `/etc/systemd/system/speedtestserver*.service` — unit aktif.
- `/etc/letsencrypt` — sertifikat + kunci + konfigurasi renewal (bila ada;
  flag `--skip-letsencrypt` tersedia).
- Snapshot DB UAEG opsional via `uaeg db backup` (snapshot online konsisten;
  flag `--skip-uaeg-db`).

Sifat:

- Read-only terhadap sumber — tidak stop/restart/kill layanan apa pun.
- Arsip `tar.gz` → **AES-256-CBC (PBKDF2, 200.000 iterasi)**; kunci arsip
  `backup.key` mode 0600 root-only + instruksi menyalinnya ke luar host.
- `MANIFEST-on-disk.sha256`, `MANIFEST-restored.sha256`, `ARCHIVE_CONTENTS.txt`,
  `SHA256SUMS`, `PREFLIGHT.txt`, `VERIFY.txt`, `BACKUP_README.txt`.
- **Verifikasi restore otomatis**: dekripsi → ekstraksi 2× → digest identik →
  bandingkan dengan on-disk; drift berkas hidup (mis. `metrics.jsonl`)
  dicatat sebagai wajar, drift berkas kritis (binary, `.env`, properties,
  unit) = kegagalan (exit 5).
- PREFLIGHT tidak pernah mencatat isi kredensial — hanya digest sha256;
  identitas NodeID/NetworkID dicatat (bukan rahasia).
- Exit codes: `0` sukses · `2` kesalahan penggunaan · `4` tidak ada sumber
  (gagal-tutup) · `5` kegagalan backup/verifikasi.

## 5. Prosedur eksekusi per host (setelah akses pulih)

Di tiap host (VPS0, VPS1, VPS2) — via UAEG `shell_exec`, SSH/konsol, atau
checkout repositori:

```bash
# dari checkout repositori (main):
sudo bash tools/predeploy-backup.sh
# atau (repo publik) tanpa checkout:
curl -fsSL https://raw.githubusercontent.com/smahud/SpeedtestServerSwarm/main/tools/predeploy-backup.sh \
  -o /tmp/predeploy-backup.sh && bash -n /tmp/predeploy-backup.sh && sudo bash /tmp/predeploy-backup.sh
```

Contoh pemanggilan via UAEG MCP setelah kunci valid:

```json
{"name": "shell_exec",
 "arguments": {"command": "sudo bash tools/predeploy-backup.sh", "timeout_seconds": 600}}
```

Output: `/root/backups/SpeedtestServerSwarm/predeploy-<UTC>/`. Kriteria sukses:
exit 0, baris `SUMMARY verify=OK`, `critical_drift=0`, dan arsip `.tar.gz.enc`
ber-`SHA256SUMS`. Setelah selesai: salin `backup.key` (dan idealnya arsip)
ke penyimpanan luar host, lalu catat baris SUMMARY + digest arsip ke laporan
deployment (rahasia tidak boleh masuk laporan/repo).

Urutan yang disarankan sesuai V28 §"Urutan rollout": VPS2 (host pengembangan,
sekaligus merekonsiliasi duplikat legacy secara aman) → VPS0 (controller;
backup melindungi signer/registry/identitas) → VPS1 (F-Node resmi 75239,
terakhir, ports 5060+8080 dipertahankan). Skrip tidak melakukan mutasi
layanan, jadi urutan ini hanya urutan pembuatan backup, bukan deployment.

## 6. Bukti validasi lokal (fixture, lingkungan audit non-root)

Label: LAB/fixture (bukan host produksi). Fixture meniru layout produksi:
`opt/SpeedtestServerSwarm` (binary + properties + VERSION + consent),
`opt/speedtestserver` (legacy), `root/data` (`.env` uji berisi string
penanda rahasia, `OoklaServer.properties`, `members.json`, `metrics.jsonl`),
dua unit systemd tiruan.

- `bash -n`: lulus (0).
- Run penuh: exit 0; 9 artefak di direktori output; `backup.key` dan
  `*.tar.gz.enc` mode 0600.
- Anti-bocor: `grep` string penanda rahasia pada `PREFLIGHT.txt` → 0
  kecocokan; `.env` hanya muncul sebagai digest sha256.
- Round-trip dekripsi manual: `.env` dan binary legacy terpulihkan utuh
  (membuktikan arsip benar-benar restorable), `sha256sum -c SHA256SUMS` OK.
- Ekstraksi ganda: digest identik; drift 0; critical drift 0.
- `--dry-run`: exit 0, tidak ada arsip ditulis.
- Tanpa sumber (semua path absen): exit 4 (gagal-tutup terverifikasi).

```text
SUMMARY host=<fixture> label=predeploy-20261218T061552Z out=.../fixture/out/predeploy-20261218T061552Z
SUMMARY archive=<fixture>-speedtestserverswarm-20261218T061552Z.tar.gz.enc bytes=816 sha256=020c650907d9c1347996af42ae4a228559ee57797a0e70596e428195a89b571a
SUMMARY files_on_disk=11 files_in_archive=14 files_extracted=11 drift_lines=0 critical_drift=0
SUMMARY verify=OK restore_key=backup.key(0600) copy_key_offhost=REQUIRED
```

(`files_in_archive=14` = 11 berkas + 3 entri direktori pada `tar -t`.)

## 7. Batas dan kejujuran

- TIDAK ada backup yang dibuat pada VPS0/VPS1/VPS2 dalam sesi ini —
  `BACKUP_EXECUTED=NO`; prasyarat §6.3 butir 4 berstatus PREPARED, belum
  terpenuhi pada fleet nyata.
- Verifikasi restore tooling = dekripsi + ekstraksi + digest (round-trip),
  BUKAN uji rollback layanan penuh (stop/swap/restart binary) — itu bagian
  acceptance deployment dan hanya boleh berjalan pada maintenance window
  terotorisasi.
- Kunci/secret UAEG, Cloudflare, dan PAT GitHub tidak pernah dicetak,
  diarsip, atau dimasukkan ke repositori/laporan ini; hanya key ID
  (identifier non-rahasia) yang dirujuk.
- VPSxxx tidak termasuk sesi ini (menunggu penetapan host sesuai mandat).
- Diagnosis 401 dan TCP timeout adalah observasi dari vantage audit; akar
  penyebab (revoked / reinstall / salah-salin / IP berubah) harus
  dikonfirmasi operator dari sisi host.

## 8. Keterkaitan mandat

- Requirement → file → test → evidence: backup terenkripsi + verifikasi
  restore pra-deploy (V28 §6.3 butir 4) → `tools/predeploy-backup.sh` →
  validasi fixture §6 → dokumen ini.
- Status lain tidak berubah: `BETA_READY=NO`, `BETA_DEPLOYED=NO`,
  `PRODUCTION_FINAL=NO` (putusan awal V28). Backup nyata di ketiga host
  tetap PRASYARAT deployment dan harus dijalankan ulang setelah akses
  UAEG pulih; hasil eksekusinya (baris SUMMARY per host) dicatat pada
  laporan rollout yang akan datang, bukan di dokumen persiapan ini.
