# LAPORAN AUDIT AWAL V18 — SpeedtestServerSwarm

**Production Beta Closure — Real Multi-Node Zero-Relay | Phase A: Audit Forensik Repositori + Infrastruktur Live (READ-ONLY)**

| Item | Nilai |
|---|---|
| Tanggal eksekusi | 2026-12-13 (Asia/Jakarta) |
| Mandat | V18 (MASTER_PROMPT_V18; operator in-session) |
| Repositori | `smahud/SpeedtestServerSwarm` |
| SHA awal (baseline mandat) | `0d6a5dd3a0cf2e0ffaaf9dfefc91e6b790081ba7` (main; CI hijau 4/4 job: build-test, scale-lab, v9-lab, v15-lab — diverifikasi via check-runs API) |
| SHA saat laporan ini | `c57070d` (perbaikan port-policy docs yang di-commit saat audit; CI dipantau) |
| Mode | READ-ONLY terhadap host live. Tidak ada mutasi layanan live pada Phase A. Perbaikan repo yang di-commit: port policy (install.sh, vpsxxx-runbook) + tools/host-inspect.sh |
| Akses | UAEG MCP (root) ke VPS-0/VPS-1/VPS-2; API Cloudflare read-only; DNS publik; probe protokol eksternal dari sandbox (47.57.232.232, AS-HK) |
| Disiplin label | PASS / PASS_LAB / PASS_REAL / FAIL / UNKNOWN / NOT_RUN / BLOCKED — tidak ada konversi |

---

## A. Repositori (verifikasi ulang, bukan asumsi)

1. **HEAD `main` = `0d6a5dd`** — sesuai baseline mandat. Hanya branch `main`. CI hijau pada SHA persis tersebut (check-runs: build-test/scale-lab/v9-lab/v15-lab semua success).
2. **Release**: 12 tag (`v0.1.0` … `v1.5.0-beta.1`, rilis terakhir 2026-12-11). `VERSION` = `1.6.0-beta.1`, `RELEASE_TAG` di `install-node.sh`/`install-controller.sh`/`install-core.sh` = `v1.6.0-beta.1`, **tetapi tag/rilis `v1.6.0-beta.1` TIDAK ADA** — temuan rilis V17 belum ditutup; launcher satu-perintah yang terdokumentasi akan 404. (V18-F11)
3. **Laporan V17**: `report/2026-12-13-v17-execution.md` §D (deployment fisik), §E (acceptance fisik), §G (verdict) **masih kosong** — fase fisik V17 tidak pernah dijalankan/direkam. Kontras dengan temuan live di §B.3: deployment VPS-2 ternyata SUDAH terjadi (tanpa rekam repo).
4. **Port policy**: referensi 5060 yang bertentangan ada di `install.sh` (default 5060,8080) dan `vpsxxx-runbook.md` (opsional 5060) → **DIPERBAIKI pada Phase A ini** (commit `f025d9f`, `c57070d`): 8080-only. Referensi 5060 lainnya adalah catatan paritas protokol/ historis yang sah (e2e parity test, configfile default paritas binary resmi, deployment-vps1 historis) dan dipertahankan.
5. **tools/host-inspect.sh** ditambahkan (commit `2d16464`) — alat inventaris read-only yang dipakai laporan ini (dapat direproduksi operator).

## B. Fleet live (inventaris read-only via UAEG, 2026-12-13 15:39–15:53 WIB)

### B.1 VPS-0 — Master Controller + Node (`speedtest`)

| Item | Temuan live |
|---|---|
| OS/sumber daya | Debian 13 (trixie), 4 core, 901 MB RAM, 124 GB disk, uptime 12 hari |
| Jaringan | eth0 **172.16.103.103/23 (RFC1918, DHCP) → NAT**; egress publik **125.164.211.195, AS7713 PT Telekomunikasi Indonesia** (Ponorogo, broadband). Tanpa IPv6 egress. **Tidak ada prefix ter-route / BGP — mustahil anycast dari host ini** |
| Paparan publik | 22/tcp (sshd), **3902/tcp (UAEG — otorisasi operator, dipertahankan)**, 8080/tcp+udp (speedtestserver) — kebijakan port OK untuk VPS-0 |
| Layanan | `speedtestserver.service` + `speedtestserver-executor.service` aktif+enabled — layout P0 `/opt/speedtestserver`, **v1.5.0-beta.1**, `STS_ROLE=controller`, NodeActive aktif, consent ok, locator TLS rev-5 |
| Kontroler | Discovery HTTPS valid (LE cert `controller.lumajangnetworks.my.id`, kedaluwarsa 2027-03-11); `/swarm/v1/health` = ok (internal + eksternal); signer + NetworkID **net-cab5e1b2** utuh; 3 member terdaftar; guest worker terdaftar (`speedtestserver-guest.lumajangnetworks.workers.dev`) |
| Member diri | `reachable=false` **permanen** — record self tidak pernah diprobe (jalur probe hanya dipicu heartbeat HTTP dari member lain; update self tidak lewat handleHeartbeat) → V18-F02. `capacity_dl≈1.9 Mbps / capacity_ul≈0.001 Mbps` = kebocoran telemetri EWMA trafik kontrol (fix lantai V17 belum ada di build live 1.5.0-beta.1) → V18-F13 |
| Sisa V17 lab | `/root/v17lab-*`: CLI resmi **1.2.0.84 sha256 `31f1124c…` terverifikasi**, artefak sesi lab; runbook acceptance Phase G tinggal memakai |

### B.2 VPS-1 — F-Node resmi (`debian`)

| Item | Temuan live |
|---|---|
| OS/sumber daya | Debian 13, 6 core, 900 MB RAM, uptime 3 hari |
| Jaringan | eth0 **45.126.249.250/29 — IP publik LANGSUNG di interface** (AS154197 PT Reload Media Telematika, Jakarta); **egress SNAT ke 45.126.249.131** (asimetri provider). Prefix /29 milik provider — **tanpa BGP/produk routed-prefix pada kelas layanan ini** |
| Paparan publik | 22, **3902 (UAEG)**, **8080 (swarm)**, **5060 (swarm — dari properties resmi warisan)**, 8081/8443 (nPerfServer) + redirect 80→8081 & 443→8443 (nftables, nPerf), 9993 (ZeroTier) |
| Layanan proyek | `speedtestserver-node.service` + executor aktif — layout P0 `/opt/speedtestserver-node`, **v1.5.0-beta.1**, enrolled `n-41c463c2d06460e7cff251881742b4fa` (LUMAJANG NETWORKS), **reachable=true, epoch=8 stabil** — member referensi sehat |
| Ingress V8 | `STS_DISTRIBUTOR_BACKENDS` aktif (backend VPS-0) — mode INTERMEDIATE live sesuai V14 |
| OoklaServer resmi | `ooklaserver.service` (unit custom `/root/speedtest/ooklaserver.sh`) **disabled, tidak berjalan**; properties resmi ter-backup (`/root/backup-pre-p0-20261212/…`, sha256 `9b0264d7…`, tcpPorts 5060,8080). Migrasi V14 bersih |
| Beban campur | **nPerfServer** (8081/8443 + redirect 80/443) dan ZeroTier — pra-ada, TIDAK dibunuh (Part 2.3), dicatat sebagai pelanggaran dedicated-host yang melekat → V18-F05 |
| Kebijakan port | 5060 masih LISTENING tcp+udp dari properties resmi → ketegangan V18 Part 9 (8080-only) vs kebijakan hosting resmi Ookla (5060+8080 wajib) vs mandat "preserve official properties" → **keputusan operator** (rekomendasi di §E) → V18-F06 |

### B.3 VPS-2 — F-Node ketiga (`SpeedtestServer`, kudus.an-group.my.id)

| Item | Temuan live |
|---|---|
| Platform | **Kontainer LXC di Proxmox** (Debian 12), 12 core terlihat, 1 GB RAM, disk 7.8 GB (33%) |
| Jaringan | eth0 **192.168.50.253/24 (RFC1918) → NAT**; publik egress **157.20.207.213, AS152436 PT Erajaya Telco Indonesia** (Kudus). **Port 8080 DI-FORWARD dan dapat dijangkau publik** (health + HI→HELLO ok dari luar). Tanpa BGP |
| Paparan publik | 22, **3902 (UAEG)**, **8080 (swarm)**, 8081/8443 (nPerfServer) + redirect 80/443, 9993 (ZeroTier); postfix 25 hanya loopback |
| Layanan proyek | `speedtestserver-node.service` + executor aktif — **tetapi layout MANUAL non-P0**: path `/opt/speedtestserver` + `/var/lib/speedtestserver` (bukan `*-node`), tanpa `trust/`, tanpa `auto-update.sh`, tanpa `STS_MANIFEST_URL`/`STS_EXECUTOR_SOCKET`, executor dengan arg default, unit tanpa hardening P0. **Build 1.6.0-beta.1 TIDAK bertanda tangan** (tidak lewat rantai rilis) → V18-F03 |
| Keanggotaan | **Enrolled `n-d9da0edc1df3399a8c4737151f94a82e` (AN-GROUP) — deployment SUDAH terjadi hari ini 10:48 WIB** (agent_state enrolled 03:48 UTC; re-enroll 15:24 WIB) — **TIDAK terdokumentasi di repo mana pun** (laporan V17 §D kosong). Health healthy, heartbeat jalan |
| Osilasi member | **epoch naik terus (190→197 dalam ~7 mnt; revision 213→216)** = osilasi health suspect↔healthy (heartbeat kadang >90s di bawah load) → **`reachable` macet false** (guard epoch di probeReachable selalu kalah balapan dengan bump epoch) — padahal endpoint sehat (200 OK 0.05–0.4s antar-host) → **V18-F01 (defect P0: node sehat salah dilabeli tidak-reachable; scheduler serving-eligibility mengecualikannya)** |
| OoklaServer resmi | `ooklaserver.service` **disabled tetapi status FAILED** (berhenti tidak bersih); instalasi legacy `/root/speedtest` + properties resmi ada (sha256 `b461b03f…`). Butuh rekonsiliasi migrasi Part 7 → V18-F09 |
| Beban campur | nPerfServer + postfix + ZeroTier; **load average 5.5** — pelanggaran dedicated-host pra-ada (tidak dibunuh; Part 2.3) → V18-F04 |

### B.4 Fleet (lintas host)

- Ketiga node: `/swarm/v1/health` = ok; protokol native HI→HELLO benar (banner `HELLO 2.11 (2.11.5) 2026-06-04.1737.7d09`) di 45.126.249.250:8080 dan 157.20.207.213:8080; TLS kontroler valid.
- Inter-host: VPS-0→VPS-2, VPS-0→VPS-1, VPS-0→self (hairpin TLS), VPS-1→VPS-2 semuanya **200 OK** (0.05–1.2s) — jalur antar-host sehat.
- DNS publik: `speedtest.lumajangnetworks.my.id`→45.126.249.250 (unproxied, serving resmi), `controller.lumajangnetworks.my.id`→125.164.211.195, `speedtest.yapsidarussalam.or.id`→125.164.211.195, `kudus.an-group.my.id`→157.20.207.213, `speedtest.an-group.my.id`→**placeholder 1.1.1.1** (belum dipakai).
- **Identitas Ookla resmi 75239 belum terverifikasi dari vantage fleet hari ini**: API daftar server `www.speedtest.net/api/js/servers` menolak 403 dari jaringan VPS-0/VPS-1 (CDN), dan **CLI resmi rate-limited ("Too many requests") dari IP VPS-0 dan VPS-2** (kamusaye kampanye lab V17 + V13/V14). CLI terverifikasi berfungsi dari vantage segar (sandbox HK, `-L` OK, tanpa run uji). → **V18-F08: kendala operasional acceptance Phase G** (butuh pacing/jeda rate-limit atau vantage klien baru; identitas 75239 terakhir terbukti hidup 2026-12-11/12 via CLI EXIT=0 — CURRENT_STATE).

## C. Verifikasi eksternal (sandbox, 47.57.232.232)

| Pemeriksaan | Hasil |
|---|---|
| TCP 45.126.249.250:8080 / :5060 | OPEN / OPEN |
| TCP 157.20.207.213:8080 | **OPEN** (NAT VPS-2 meneruskan 8080) |
| TCP 125.164.211.195:8080 / :3902 | OPEN / OPEN (8080 VPS-0 diforward Telkom NAT) |
| TCP :3902 di VPS-1 & VPS-2 | **OPEN** → V18-F07: port manajemen UAEG publik di semua host (kanal otorisasi operator; Part 9 melarang port manajemen tambahan untuk VPS-1/VPS-2 — **dicatat jujur, keputusan operator untuk memindah ke non-publik/bind terbatas**) |
| TLS controller | CN=controller.lumajangnetworks.my.id, valid s/d 2027-03-11 |
| Cloudflare | Token VPS-1 (zone lumajangnetworks.my.id) VALID + read OK (14 record terbaca, `speedtest.` unproxied, `gw.` proxied, `controller.` unproxied). Global API Key VPS-2 (zone an-group.my.id, email tercatat) VALID + read OK. Tidak ada mutasi. |
| Daftar server Ookla | curl 403 dari jaringan ID; CLI `-L` OK dari sandbox (43356 dll., HK) |

## D. Register temuan V18 (baru; selain 24 temuan V16 yang sudah RESOLVED di V17)

| ID | Severity | Temuan | Bukti | Aksi |
|---|---|---|---|---|
| V18-F01 | **P0** | `reachable` member macet false akibat race guard-epoch probe vs osilasi epoch (health suspect↔healthy) — VPS-2 sehat & dapat dijangkau tetapi dianggap unreachable oleh kontroler → dikecualikan dari serving eligibility | api.go:1043 guard `cur.Epoch == m.Epoch`; epoch AN-GROUP 190→197 dalam 7 mnt; probe manual 200 OK | Perbaiki probeReachable (update field reachable tanpa syarat epoch sama / re-lock), + regression test; redam osilasi (hysteresis) |
| V18-F02 | P1 | Self-member kontroler tidak pernah diprobe (reachable=false permanen; tidak ada jalur probe untuk update self) | api.go:967 (probe hanya via heartbeat member lain); live admin view | Probe self pada siklus ticker self-capacity |
| V18-F03 | **P0** | VPS-2 terdeploy MANUAL non-P0 (path menyimpang, tanpa rantai rilis bertanda tangan, tanpa updater, executor default) dan **tidak terdokumentasi** | layout /opt/speedtestserver, tanpa trust/, installed_version 1.6.0-beta.1, .env tanpa STS_MANIFEST_URL | Rekonsiliasi Phase F: reinstall melalui jalur P0 (setelah rilis v1.6.0-beta.1 terbit) dengan preservasi identitas NodeID |
| V18-F04 | P1 | VPS-2 beban campur (nPerf, postfix, ZeroTier; load 5.5) — pelanggaran dedicated-host pra-ada; tidak dibunuh (Part 2.3) | ss, ps, nft, load | Keputusan operator: relokasi/pematian beban non-proyek sebelum acceptance |
| V18-F05 | P1 | VPS-1 beban campur (nPerfServer 8081/8443 + redirect 80/443, ZeroTier) — pra-ada | ss, nft | Dicatat; keputusan operator |
| V18-F06 | P1 | Ketegangan kebijakan port: 5060 live di VPS-1 (properties resmi Ookla: 5060+8080 wajib untuk server speedtest.net) vs V18 Part 9 (8080-only) vs mandat preserve official properties | listener 5060; properties resmi; dokumen hosting Ookla | **Keputusan operator**: rekomendasi = pertahankan properties resmi VPS-1 (host terdaftar resmi), 8080-only untuk node baru (installer sudah menegakkan) |
| V18-F07 | P1 | UAEG 3902 publik di KETIGA host (Part 9 melarang port manajemen tambahan pada VPS-1/VPS-2) | probe TCP eksternal | Keputusan operator (rekomendasi: pertahankan untuk sesi ini — kanal otorisasi operator; catat sebagai pengecualian resmi) |
| V18-F08 | **P0 (operasional)** | CLI resmi rate-limited dari IP VPS-0 & VPS-2 ("Too many requests") — acceptance Phase G terhambat | output CLI live | Pacing/jeda; vantage klien segar; coba ulang berkala (limit Ookla biasanya per-IP berjendela) |
| V18-F09 | P0 (migrasi) | Unit resmi `ooklaserver.service` VPS-2 berstatus FAILED (berhenti tidak bersih); instalasi legacy `/root/speedtest` belum direkonsiliasi oleh mekanisme migrasi (Part 7 belum diimplementasikan) | systemctl status | Phase C: implementasi mesin migrasi; lalu bersihkan status unit VPS-2 |
| V18-F10 | **P0 (fabric)** | Fabric produksi MUSTAHIL pada ketiga host saat ini: VPS-0 NAT broadband Telkom (tanpa prefix), VPS-1 prefix /29 milik provider (AS154197, tanpa produk BGP), VPS-2 NAT LXC (AS152436) — konfirmasi live atas NO-GO V14/V16 | ip addr, ipinfo AS, listeners | Phase B: paket keputusan operator (BYOIP+BGP/anycast provider) — tidak ada alternatif teknis pada infrastruktur sekarang |
| V18-F11 | **P0 (rilis)** | `VERSION`/`RELEASE_TAG` = 1.6.0-beta.1 tetapi tag/rilis tidak ada; launcher terdokumentasi 404; VPS-2 menjalankan build 1.6.0-beta.1 tak bertanda tangan | list_releases (12 tag terakhir v1.5.0-beta.1); install-node.sh | Phase I: cut+sign+publish rilis dari SHA hijau (atau bump versi bila tag diperebutkan), verifikasi URL |
| V18-F12 | P2 | VPS-2 punya default route IPv6 RA link-local tanpa IPv6 global (cosmetic) | ip -6 route | Catatan |
| V18-F13 | P2 | Telemetri kapasitas VPS-0 bocor nilai mikro (1.9 Mbps DL / 0.001 Mbps UL) dari EWMA trafik kontrol — fix lantai V17 belum ada di build live 1.5.0-beta.1 | admin view live | Teratasi otomatis saat upgrade rilis V18 |

## E. Fabric produksi (pratinjau Phase B — verdict terpisah di laporan fabric)

- Kelas arsitektur final yang valid tetap **C-1: anycast VIP + BGP + ECMP per-flow** (V16 Part 7; bukti protokol 34 TCP + 3 UDP per sesi dengan UUID tunggal). Machinery kontrol PASS_LAB.
- **Konfirmasi live hari ini**: ketiga host TIDAK BISA mengumumkan VIP bersama (V18-F10). Tidak ada ASN milik operator, tidak ada prefix milik operator, dua host di belakang NAT, satu host prefix provider.
- Konsekuensi jujur: **same-session multi-node zero-relay pada endpoint publik TIDAK DAPAT dicapai pada infrastruktur sekarang** — status BLOCKED (bukan NOT_RUN); bukti live lengkap. Opsi minimum yang mengubah status: (1) sewa prefix (BYOIP /24) + ASN + VPS dengan sesi BGP di ≥2 provider (mis. Vultr/NetActuate — dokumentasi resmi dirujuk di V16 Part 7.3), lalu A-record hostname resmi 75239 menunjuk VIP baru; atau (2) layanan anycast terkelola dengan bukti per-flow hashing. **Keputusan komersial operator; tidak ada pembelian tanpa otorisasi.**
- Yang TETAP bisa direalisasikan tanpa fabric: seluruh gerbang lain (deployment rekonsiliasi P0, migrasi Ookla, acceptance resmi VPS-1 sebagai node serving sehat + ingress INTERMEDIATE yang sudah live, kebugaran tiga node, rilis bertanda tangan, runbook VPSxxx) — dikerjakan berurutan di Phase C–I.

## F. Status gerbang V18 (setelah Phase A)

| Gerbang | Status |
|---|---|
| Audit repo + live | **SELESAI (laporan ini)** |
| Fabric produksi (B) | BLOCKED pada infrastruktur sekarang — paket keputusan menyusul (laporan fabric Phase B) |
| Migrasi Ookla (C) | NOT_RUN — mesin belum ada (V18-F09) |
| Deploy/rekonsiliasi VPS-0 (D) | Live v1.5.0-beta.1 sehat; upgrade ke rilis V18 menyusul setelah rilis terbit |
| Deploy/rekonsiliasi VPS-1 (E) | Live v1.5.0-beta.1 sehat; id 75239 utuh (bukti terakhir 2026-12-11/12; verifikasi ulang saat rate-limit clear) |
| Deploy VPS-2 (F) | **TERNYATA SUDAH TERDEPLOY (manual, non-P0, tak terdokumentasi)** → reclassify Phase F = rekonsiliasi ke jalur P0 |
| Acceptance fisik 3-node (G) | MENUNGGU: perbaikan F01 (reachability), keputusan fabric, rate-limit CLI |
| VPSxxx release readiness (H) | NOT_RUN (installer one-invocation perlu penguatan pengumpulan argumen; runbook sudah 8080-only) |
| Dokumentasi & rilis (I) | Terbuka — VERSION/tag mismatch (F11), rekonsiliasi CURRENT_STATE (deployment VPS-2 tak tercatat), laporan V17 §D/E/G kosong |

**Verdict Phase A: SELESAI. Lanjut Phase B (laporan fabric + paket keputusan) dan Phase C (implementasi) — tidak menunggu keputusan fabric untuk pekerjaan C.**
