# V31 — Regresi installer (trap_no + gerbang SAN) ditutup, fleet diaudit read-only, register AUD dibuka

**Tanggal:** 18 Desember 2026 (WIB) · **Mandat:** MASTER PROMPT V31 (+ V30 terlampir) · **Peran:** Agent Executor
**Baseline awal:** `main @ 24757fd1a7ff7e506c75b39b0785b16f382c675e` (CI [50315813471](https://github.com/smahud/SpeedtestServerSwarm/actions/runs/50315813471) 4/4 hijau)
**Baseline akhir sesi:** `main @ 93ab1b3ca9678fdb1442fa94bad7ed6210608801` (perbaikan + regresi AUD; CI [50338038192](https://github.com/smahud/SpeedtestServerSwarm/actions/runs/50338038192))
**Sasaran yang dipilih urutan kerja:** Jalur A.1 + A.2 (cacat installer konkret) → Jalur C (inventaris fleet read-only) → register AUD + rekonsiliasi dokumen V30 §18–19 → laporan ini.

---

## 1. Ringkasan eksekusi

1. **Jalur A.1 (AUD-10) — CLOSED.** Pemanggilan `trap_no` yang tidak terdefinisi di jalur sukses validasi TLS `installer/install-core.sh` (sisa merge era V19, tercatat live oleh V28b §7.1 pada ketiga host, ikut terkirim di kanal `v1.6.0-beta.2`) dihapus. Audit tujuan cleanup/trap: `tls_tmp_cleanup` didefinisikan dan dipanggil di SEMUA jalur gagal, tetapi jalur sukses tidak pernah memanggilnya — `trap_no` bukan pendaftaran trap dan tidak ada `trap` lain yang menanganinya. Perbaikan: `tls_tmp_cleanup` kini juga dipanggil di jalur sukses. Efek pra-patch yang hilang: `bash: trap_no: command not found` di stderr (exit 0) + kebocoran tiga file `mktemp` per instalasi dengan pasangan TLS AKTIF.
2. **Jalur A.2 (AUD-11/12) — CLOSED.** Gerbang SAN V20 5.3 tidak lagi memercayai exit code `openssl x509 -checkhost` (bukti live V28b §7.2: inert di OpenSSL 3.0.22 — VPS-2 pernah lolos advertise IP + sertifikat domain; enforced di 3.5.10). Fungsi baru `tls_san_covers()` mengurai ekstensi SAN dari dump `x509 -noout -text` yang sudah diambil preflight dan mencocokkan sendiri: **DNS SAN dan IP SAN dipisah** (literal IP hanya dicocokkan ke IP SAN secara kanonik IPv4/IPv6; hostname ke DNS SAN exact atau wildcard label-kiri tunggal), **CN bukan fallback** (SAN-only, fail-closed tanpa SAN), dan parsing host kini menghasilkan `2001:db8::1` untuk `https://[2001:db8::1]:8080` (pra-patch: `2001` karena `%%:*` memotong kolon pertama) serta menolak bracket tak tertutup sebagai input cacat. Sebuah **cacat tambahan yang tidak tercatat sebelumnya** terbukti pra-patch: advertise **IP literal** dengan **IP SAN sah justru DITOLAK** oleh `-checkhost` di OpenSSL 3.5.x (checkhost hanya membandingkan DNS SAN) — kini dicocokkan benar.
3. **Regresi-first terbukti.** Seri AUD baru (`tests/installer/run.sh`, 19 asersi) diverifikasi **GAGAL sebelum patch** pada OpenSSL 3.5.9 lokal: 10 baris FAIL (9 cacat produk + 1 artefak fixture `--bind` yang diperbaiki di tes), dan **LOLOS SETELAH patch** dengan seluruh lab installer/updater `ALL PASS` (207 PASS / 0 FAIL). Stderr diperiksa **terpisah** meski proses exit 0 (mandat V31); TMPDIR diisolasi untuk membuktikan nol kebocoran file scratch; kegagalan preflight terbukti terjadi **sebelum mutasi** (.env tidak tersentuh, layanan hidup tetap 200).
4. **Jalur C — inventaris fleet READ-ONLY dieksekusi** ketiga host via UAEG MCP resmi (tanpa mutasi apa pun): 3/3 layanan aktif, 3/3 binary aktif cocok digest manifest bertanda tangan beta.2 (AUD-01 terekam), registry rev 395 3/3 sehat, **VPS-2 menjalankan OpenSSL 3.0.22** (gerbang baru kini versi-independen), sertifikat controller VPS-0 masih salinan statis s.d. **11 Mar 2027** (AUD-13 tetap terbuka). Temuan baru dilaporkan (§5): cron speedtest legacy tiap 5 menit + `nPerfServer` di VPS-2, beban non-proyek di VPS-1.
5. **Register AUD-01..AUD-20 dibuka** di traceability dengan status per ID; AUD-10/11/12 CLOSED dengan bukti, AUD-01 OPEN dengan bukti parsial (RC belum dipotong), selebihnya OPEN/BLOCKED sesuai bukti nyata.
6. **Dokumen V30 §18–19 direkonsiliasi/dibuat:** addendum network-entropy 2026-12-18, arsitektur canonical network-entropy, riset kelayakan referral endpoint (R1–R5, status eksplisit), dokumen SAED (status INVESTIGATION), penanda SUPERSEDED pada dokumen fabric lama, README/CONTRACT direkonsiliasi, CURRENT_STATE/START_HERE diperbarui.
7. **Tidak ada:** rilis baru dipotong, mutasi host/DNS/Cloudflare, perubahan registrasi Ookla, sesi official-CLI baru, modifikasi client, secret di Git/log/laporan, perubahan dokumen terkunci.

## 2. Kebenaran awal (dibaca ulang sebelum bertindak)

| Objek | Hasil verifikasi ulang |
|---|---|
| HEAD/branch | `main @ 24757fd1` (branch lain hanya `v23/zero-relay-closure`, tidak disentuh) |
| CI baseline | run 50315813471 lulus 4/4 (build-test, scale-lab, v15-lab, v9-lab) pada 24757fd |
| Tag/rilis | `v1.6.0-beta.2` → `41b5ad94` (beda dari main, VERSION sama `1.6.0-beta.2`, koheren `daemonVersion`); manifest amd64 bertanda tangan sha256 `2e0ddb46…` diverifikasi terhadap binary live (§5) |
| Working tree | bersih; tidak ada perubahan pengguna yang tertimpa |
| Dokumen wajib | CONSTITUTION (tetap terkunci, tidak diedit), CONTRACT §0, START_HERE, CURRENT_STATE, addendum 2026-12-10/13/14, V28b, dossier riset — dibaca |

## 3. Jalur A — detail teknis dan bukti

### 3.1 AUD-10 `trap_no` (installer/install-core.sh baris 1342 lama)

- **Lokasi diperiksa ulang di HEAD terbaru:** `installer/install-core.sh` 1342 (diperkenalkan `4dfdbe6e`, 13 Des; juga ada di tag beta.2 — terverifikasi `git grep trap_no 41b5ad94`).
- **Tujuan cleanup/trap dipastikan sebelum menghapus:** `tls_tmp_cleanup` (1311 lama) membersihkan `cert_pub/key_pub/cert_txt`; dipanggit di semua jalur gagal (1313/1316/1319/1322/1327/1338); `trap_no` tidak cocok dengan pendaftaran trap mana pun; tidak ada `trap` lain di file untuk blok ini.
- **Perbaikan:** hapus `trap_no`; panggil `tls_tmp_cleanup` di jalur sukses setelah membaca `enddate`.
- **Tiga jalur diverifikasi lewat installer NYATA pada fixture terisolasi:** sukses (AUD1: exit 0, baris expiry dengan tanggal nyata, stderr bersih, nol file scratch tersisa), gagal (AUD2: CONFIG_INVALID exit 11 sebelum mutasi; .env tidak berubah; health 200 tetap), cleanup (AUD1/AUD2/AUD5: TMPDIR terisolasi `tmp.*` = 0 tersisa di semua jalur).
- **Tes menolak error di stderr meski exit 0:** AUD1/AUD4a memisahkan stdout/stderr dan gagal bila muncul `command not found`/`trap_no` — pra-patch AUD4a menangkap `rc=0` dengan `stderr_errs=1`.

### 3.2 AUD-11 exit-code SAN + pemisahan DNS/IP

- **Sebab akar (bukti V28b §7.2, live):** `openssl x509 -checkhost` exit 0 walau mismatch pada OpenSSL 3.0.22 (VPS-2), exit benar pada 3.5.10 (VPS-1). `set -o pipefail` tidak membantu karena exit code inilah yang diperiksa.
- **Perbaikan:** `tls_san_covers()` (bash + python3; python3 sudah dependensi wajib installer pada trust-bootstrap) mengurai blok `X509v3 Subject Alternative Name` dari `cert_txt` (indentasi-relatif, toleran posisi `critical`), memisahkan entri `DNS:` dan `IP Address:`, dan gagal-tutup (rc 2) bila tanpa SAN/tidak terbaca.
- **Vektor yang diuji (unit 21/21 + lab):** nama persis, wildcard sah satu label (apex dan dua label ditolak), mismatch, IPv4, IPv6 literal kurung siku + port, IPv6 kanonik longgar (`2001:0db8:0:0:0:0:0:1`) dan case-insensitive, DNS-SAN senama string IP TIDAK mencocokkan literal IP (AUD7a), IP SAN tidak mencocokkan hostname (AUD7b), sertifikat tanpa SAN ditolak meski CN sama (AUD8 — pra-patch fallback CN lolos), input cacat bracket tak tertutup ditolak eksplisit (AUD6), dan pasangan tidak sesuai sudah ditolak gerbang 5.2 sebelumnya.
- **Independensi versi OpenSSL dibuktikan dua jalur:** (a) stub `openssl` yang meniru cacat 3.0.22 (`-checkhost` selalu exit 0) — mismatch TETAP ditolak pasca-patch (AUD3), pra-patch lolos; (b) lingkungan eksekutor memakai OpenSSL 3.5.9 asli. VPS-2 live (3.0.22) kini terlindungi tanpa bergantung versi: konfigurasi aktifnya (advertise `https://kudus.an-group.my.id:8080`, SAN `*.an-group.my.id`) lolos gerbang baru secara sah.
- **Preflight sebelum mutasi:** semua kasus penolakan (AUD2/4b/5b/6/7/8) terbukti tanpa mutasi (md5 .env tetap, health 200, tidak ada unit/layanan tersentuh).

### 3.3 Gerbang lain yang dijalankan lokal (semua hijau, tanpa melebarkan toleransi)

`go build ./...`, `gofmt -l cmd internal` (kosong), `go vet ./...`, unit `go test ./internal/... ./cmd/... -count=1` (12 paket ok), koherensi VERSION==daemonVersion (1.6.0-beta.2), `bash -n` per file seluruh `*.sh`, lab installer/updater penuh `ALL PASS`. Race/E2E/scale/v15-lab/v9-lab/config-parity/R15/differential-probe/guest dijalankan CI pada SHA terdorong (lihat §8).

## 4. Jalur C — inventaris fleet read-only (2026-12-18 ~23:29 WIB, via UAEG MCP resmi; HANYA baca)

| Pemeriksaan | VPS-0 (controller+node) | VPS-1 (official F-Node) | VPS-2 (kudus) |
|---|---|---|---|
| Hostname/kernel | `speedtest` · 6.12 deb13 | `debian` · 6.12 deb13 | `SpeedtestServer` · 6.17 pve |
| OpenSSL | **3.5.10** | **3.5.10** | **3.0.22** (inert `-checkhost` — kini tidak relevan, gerbang baru bebas exit-code) |
| Layanan | `speedtestserver` + executor aktif | `speedtestserver-node` + executor-node aktif | `speedtestserver-node` + executor-node aktif; OoklaServer legacy `inactive` |
| Listener | uaeg :3902, daemon *:8080 (TCP+UDP) | sama | sama |
| Binary aktif + sha256 | `/opt/speedtestserver/bin/…` `2e0ddb46…` | `/opt/speedtestserver-node/bin/…` `2e0ddb46…` | `/opt/speedtestserver-node/bin/…` `2e0ddb46…` (+ duplikat lama `/opt/speedtestserver/bin/…` `e4b624…` **tidak berjalan**, kandidat pembersihan operator) |
| Advertise/role | `https://controller.lumajangnetworks.my.id:8080` (NodeActive=1) | `https://speedtest.lumajangnetworks.my.id:8080` | `https://kudus.an-group.my.id:8080` (`.env` duplikat lama masih memuat `http://157.20.207.213:8080` — tidak dipakai layanan aktif) |
| TLS | CN `controller.…` (SAN DNS) **notAfter 11 Mar 2027 — salinan statis** (AUD-13) | LE `*.lumajangnetworks.my.id` s.d. 10 Mar 2027, deploy-hook `speedtestserver` | LE `*.an-group.my.id` s.d. 3 Feb 2027, deploy-hook `speedtestserver-node-tls.sh` |
| Registry | `members.json` rev **395**, 3 member (semua endpoint domain) | cache node-registry: VPS-2 healthy/reachable epoch 339 v1.6.0-beta.2 | idem; diri sendiri healthy |
| Health lokal | 200 | 200 | 200 |
| Cron | certbot, e2scrub (bersih); LE-hook `uaeg.sh` | `zt-moon-updater` (*/15) + cron.d php/certbot | **`/root/speedtest/cron-speedtest.sh` (jaman) + `cron-speedtest5.sh` (TIAP 5 MENIT, `speedtest -o kudus.an-group.my.id`, CPUQuota 10%)** + zt-moon-updater + cron.d autoreboot/cron-apt/certbot/e2scrub |
| DNS (getent) | controller→36.90.174.87 ✓; speedtest→45.126.249.250; kudus→157.20.207.213 | idem (speedtest→127.0.0.1 lokal) | idem |
| Sumber daya | disk 4%, mem 901/351 MB, load 0.00 | disk 11%, mem 900/343 MB, load 0.07 | disk 42% (4.4G bebas), mem 1024/215 MB, **load 4.05/4.39/4.55** |

**AUD-01 (bukti parsial):** digest binary aktif ketiga host == `sha256` manifest bertanda tangan `v1.6.0-beta.2/manifest-linux-amd64.json` (`2e0ddb46…`). Tanda tangan manifest diverifikasi oleh installer saat pemasangan (kanal pinned beta.2, V28); pencocokan digest live↔manifest diverifikasi sesi ini. Status tetap OPEN sampai artefak RC ada (definisi AUD-01 menyebut RC).

## 5. Temuan baru fleet (dilaporkan, TIDAK ditindaki — di luar otorisasi mutasi sesi ini)

1. **VPS-2: cron official-CLI legacy tiap 5 menit** (`cron-speedtest5.sh` menjalankan `speedtest -o kudus.an-group.my.id`; wrapper "bagian6_automaintenance.sh" pra-proyek). Menambah trafik pengukuran berkelanjutan ke host resmi; perlu keputusan operator (pertahankan sebagai self-test atau matikan saat pengukuran acceptance).
2. **VPS-2: `nPerfServer` berjalan di :8081/:8443** (user `nperf-s+`) — beban kerja pengukur pihak lain pada host yang ToS-nyatakan dedikasi (CONTRACT §3/START_HERE §3). Tidak mengganggu jalur 8080 proyek; keputusan dedicated-host ada pada operator.
3. **VPS-2: load 4.0+** pada VM kecil (2 vCPU terlihat dari mem); proses sampling tidak menunjukkan pemakan CPU konstan — kandidat penyebab burst cron 5-menit; layanan proyek tetap healthy/reachable (registry epoch 339).
4. **VPS-1: cron `zt-moon-updater` + cron.d php** — agen jaringan/sistem; klasifikasi infrastruktur vs beban lain terserah operator.
5. **VPS-0: pasangan TLS controller statis** (renewal manual; notAfter 11 Mar 2027) — AUD-13 tetap OPEN: prosedur renewal + uji pemuatan sertifikat belum teruji end-to-end di replika.
6. **VPS-2: duplikat lama** `/opt/speedtestserver/` (binary `e4b624…`, `.env` advertise IP lama) tidak berjalan namun membingungkan audit — kandidat pembersihan operator yang sudah tercatat sejak V19.

## 6. Jalur B / R1–R5 — status jujur (tidak berubah, kini terdokumentasi eksplisit)

- **Tidak ada pengujian kelayakan protokol baru yang dijalankan sesi ini.** Eksperimen penentu V31 §3.B memerlukan lab berizin dengan endpoint yang dikuasai proyek, official client terverifikasi versi terbaru, dan pcap — tidak tersedia di lingkungan eksekutor ini dalam batas sesi. SAED tetap **INVESTIGATION**.
- Dossier lama (§4: client mem-pin satu alamat; 0 HTTP request selama NetGauge; tidak ada re-resolution) tetap bukti historis, tetapi kesimpulan "fabric adalah satu-satunya titik steering" kini **SUPERSEDED** oleh keputusan V30 §2 (fabric provider OUT OF SCOPE) — penanda ditambahkan, isi historis dipertahankan.
- Dokumen baru `docs/research/official-client-endpoint-referral-feasibility.md` memuat matriks R1–R5 dengan status bukti saat ini dan eksperimen minimum yang belum dijalankan. **NO-GO teknis TIDAK dinyatakan** — bukti belum memenuhi standar V31 untuk menyatakan maupun menolak; sesuai V31, penyelidikan dinyatakan selesai pada tahap dokumentasi, hasil teknisnya tetap menunggu uji.
- **Sasaran B (direct-serving dua arah ≥2 host fisik) tidak tercapai sesi ini; status tidak diturunkan.**

## 7. Register AUD (dibuka sesi ini; detail baris per ID di REQUIREMENT_TRACEABILITY.md)

CLOSED: **AUD-10, AUD-11, AUD-12** (regresi + bukti). OPEN dengan bukti parsial: **AUD-01** (3/3 live cocok manifest beta.2; menunggu RC), **AUD-13/14** (renewal/controller IP-DNS; data live tercatat). OPEN: AUD-02, 03, 04, 05, 06, 07, 08, 15 (laporan ini menutup sebagian), 16 (rekonsiliasi sesi ini menutup sebagian), 17, 18, 19, 20.

## 8. CI dan status push

- SHA pertama terdorong: `93ab1b3` (perbaikan + regresi). CI run [50338038192](https://github.com/smahud/SpeedtestServerSwarm/actions/runs/50338038192): saat laporan ini ditulis v9-lab dan scale-lab **success**; build-test dan v15-lab masih berjalan. Status akhir diverifikasi ulang di jawaban akhir sesi (lihat blok wajib V31 §6) — setiap SHA terdorong wajib hijau sebelum dinyatakan selesai.
- SHA kedua (dokumen + laporan ini + traceability) didorong setelah laporan ini selesai; status CI-nya dilaporkan pada blok akhir.

## 9. Batas dan kejujuran

- Tidak ada mutasi host, DNS, Cloudflare, registrasi Ookla, key, atau layanan; inventaris fleet sepenuhnya read-only; endpoint UAEG diakses dengan kredensial resmi operator dan secret tidak pernah disimpan ke repo/log/laporan (file bukti tersanitasi; session-id MCP dikecualikan dari bukti).
- Sesi ini tidak memotong rilis (RC), tidak menjalankan differential register 2.11.5.2 tambahan (jalur CI differential-probe framing tetap hijau; U-03/U-13..U-17 tetap terbuka), tidak menjalankan sesi official-CLI, tidak menyentuh VPSxxx.
- `AUD2 service disturbed` pada run pra-patch adalah artefak fixture (daemon fixture tidak di-bind), diperbaiki di tes — bukan cacat produk; dicatat apa adanya di log bukti.

## 10. Tautan bukti

- Kode: [93ab1b3](https://github.com/smahud/SpeedtestServerSwarm/commit/93ab1b3ca9678fdb1442fa94bad7ed6210608801) (fix installer + seri AUD)
- Log pra-patch (GAGAL di titik cacat): [prepatch-installer-24757fd-with-v31-aud-tests.plain.log](evidence/v31-installer-regressions/prepatch-installer-24757fd-with-v31-aud-tests.plain.log)
- Log pasca-patch (ALL PASS): [postpatch-installer-93ab1b3-all-pass.plain.log](evidence/v31-installer-regressions/postpatch-installer-93ab1b3-all-pass.plain.log)
- Vektor unit SAN/parsing: [tls-san-covers-unit-vectors.txt](evidence/v31-installer-regressions/tls-san-covers-unit-vectors.txt)
- Inventaris fleet: [vps0](evidence/v31-installer-regressions/fleet-inventory-vps0-controller.txt) · [vps1](evidence/v31-installer-regressions/fleet-inventory-vps1-official-node.txt) · [vps2](evidence/v31-installer-regressions/fleet-inventory-vps2-kudus-node.txt) · [followup VPS-2](evidence/v31-installer-regressions/fleet-vps2-legacy-cron-followup.txt) · [SHA256SUMS](evidence/v31-installer-regressions/SHA256SUMS)
