# V62 (sesi-2, 2026-12-31) — Rilis v1.6.0-beta.10 + deployment fleet + penerimaan WireGuard real-fleet + validasi klien official eksternal

Sesi lanjutan V62 setelah penutupan CI (d82cdcd). Semua artefak pada direktori ini
dikalikan dari node via UAEG MCP (root) atau sandbox eksternal; timestamp UTC/WIB
sesuai label node (VPS-0/VPS-1 WIB, VPS-2 UTC-Proxmox).

## A. Rilis SIGNED + PUBLISHED + VERIFIED

- **Sumber**: tag `v1.6.0-beta.10` == `d82cdcd8f5bd81101e2960cf67f3a300f2d1ac1d`
  (CI tag-SHA 52863490034 hijau 3/3). Pohon produk `d82cdcd` ↔ main `cae2636`
  **identik byte** (diff `cmd/ internal/ templates/ installer/` kosong — main hanya
  bergerak di tests/CI/docs setelah tag).
- **Kit** dibangun di VPS-0 (`/root/rc-v1.6.0-beta.10/`, signer kunci #6
  `/root/rel-key-kp6.pem`, GOCACHE hangat): double-build deterministik amd64+arm64,
  manifest Ed25519 round-trip VERIFIED, tamper-negative REFUSED, launcher
  CORE_SHA256 pin cocok, anchor cocok — `vps0-build-beta10.log`.
- **GitHub release v1.6.0-beta.10** (id 504779434): 13 aset diunggah dari VPS-0 —
  `vps0-upload-beta10.log` (13/13 uploaded).
- **Verifikasi byte-identical 13/13**: seluruh aset di-refetch dari URL publik
  dari sandbox eksternal dan sha256 dibandingkan terhadap kit — SEMUA cocok
  (amd64 `6ba17f330aa29939…` == manifest).
- **M11 (baris 100-node WG di CI) — koreksi klaim sesi-1 + penutupan asli**:
  `tests/scale/run.sh` sesi-1 mengandung `exit $rc` tak-bersyarat ⇒ blok matriks WG
  = DEAD CODE ⇒ klaim M11 PASS pada d82cdcd TIDAK terbukti (semua run sebelumnya
  hanya baseline WG-off, `wg_overlay:false`). Diperbaiki di `56f4ac9`; run
  **52879585117** pada 56f4ac9: baseline + WG 3/10/50/100 SEMUA TARGET MET
  (100-node: overlay converged 13,8 s, connected fraction 0,98) — bukti
  `report/2026-12-31-scale-wg-{3,10,50,100}.json` (CI-otoritatif, dari artifact
  scale-lab-report).

## B. Deployment fleet 3/3 (rolling VPS-1 → VPS-2 → VPS-0, dari main, signed update)

Per node: backup pre-update → `.env` STS_MANIFEST_URL render → `auto-update.sh`
(transaksional staged→swap→probe→commit) → verifikasi.

| Node | Backup | Hasil |
|---|---|---|
| VPS-1 | `/root/pre-beta10-backup-20261231T015221Z` (353 MB) | committed beta.10, bin sha256 == kit `6ba17f33…`, LKG beta.9, hello 2.11 — `vps1-evidence.txt` |
| VPS-2 | `/root/pre-beta10-backup-20261231T015341Z` (152 MB) | committed beta.10, bin == kit, LKG beta.9, hello 2.11 — `vps2-update-beta10.log` |
| VPS-0 (controller) | `/root/pre-beta10-backup-20261231T015505Z` (128 MB) | committed beta.10 role=controller, bin == kit, LKG beta.9 — `vps0-update-beta10.log` |

## C. Penerimaan WireGuard real-fleet (Part 19 mandat) — PASS

Snapshot controller `vps0-wg-final.json` (steady-state ~16 mnt pasca-deploy):
overlay running, self_ip 100.100.0.1; kedua peer **direct + connected +
handshake segar**, rx/tx bertumbuh (100.100.0.2: rx 127 kB / tx 123 kB;
100.100.0.3: rx 92 kB / tx 101 kB); **rpc_served 124** (RPC koordinasi in-tunnel
terautentikasi); relay authorized=3 / forwarded=0 (jalur langsung sehat, relay
siap-tak-diperlukan); `wg_attest_rejected` kosong.
Tabel fleet `vps0-nodes-final.json`: 3/3 beta.10 healthy+reachable; VPS-1 fnode
75239 verified+listed; VPS-2 fnode 16143 **verified+listed** (absen V61 ternyata
transien); VPS-0 pending (jujur — tanpa listing/deklarasi).

Bukti pasangan ketiga (VPS-1↔VPS-2, tak terlihat dari status controller):
capture `vps1-evidence.txt` — UDP 8080 dua arah antara 45.126.249.250 ↔
157.20.207.213: **keepalive 32 B** + **frame data 1452/976/944 B** (warm-ping RPC
in-tunnel) — sesi WireGuard node↔node hidup dan membawa trafik koordinasi.

Wart jujur: `stun_err` controller ("native UDP socket not attached (suspended or
starting)") — probe STUN boot-racing socket-attach, transien, tak-fatal (kedua
peer tetap direct via endpoint teriklankan). Kandidat perbaikan kosmetik rilis
berikutnya, bersama `enabled:false` intel-status (temuan close-out V60).

## D. Validasi klien official dari sandbox eksternal (Part 15/16) — SOLO PASS

Client: **official Ookla CLI 1.3.0.102 (bcc05cbb15)** linux/x86_64 dari
install.speedtest.net, dijalankan dari sandbox z.ai (vantage eksternal; tanpa
DNS override / hosts / modifikasi). Target dipilih via pemilihan server resmi
(`-s <id>`; keduanya terverifikasi terdaftar `host_functional=1`).

| Target | Bukti | DL | UL | Result ID |
|---|---|---|---|---|
| VPS-1 / 75239 | `cli-75239.json` | 693,0 MB @ 73,1 Mbps | 172,5 MB @ 15,3 Mbps | c/4f2c1529-0998-4cc2-a87d-1d58794b4ee2 |
| VPS-2 / 16143 | `cli-16143.json` | 942,9 MB @ 79,1 Mbps | 114,7 MB @ 11,4 Mbps (packetLoss 2,6% pada jalur) | c/ce1d1b7e-89b7-4203-8ed3-5ea2965b9f97 |

Catatan vantage: egress sandbox = 45.126.249.249 (kelas jaringan sama dengan edge
penyedia VPS-1, Alibaba); sesi 16143 sepenuhnya lintas-provider. Kedua sesi SOLO
(kontribusi 100% node target — tak ada mekanisme distribusi aktif di produksi;
lihat E). `packetLoss` 2,6% pada sesi 16143 = pengukuran loaded-latency jalur
klien, dicatat apa adanya.

## E. Matriks pembatas edge fleet — LENGKAP (temuan baru sesi-2)

Eksperimen penentu (semua log ada di direktori ini): sender SYN raw-socket
spoofed-source dari VPS-1 (source=157.20.207.213:8080 → dst=125.163.136.19:8080):

- **VPS-1 egress uRPF (BARU)**: 6+3 SYN **egress eth0 VPS-1 terkonfirmasi
  terkirim** (`vps1-evidence.txt` egress-check: 3/3 captured) tetapi **NOL
  tiba di VPS-0** (`vps0-spooftest2.log`: 0 packets, filter presisi) ⇒ edge
  penyedia VPS-1 membuang paket egress bersumber asing (anti-spoof uRPF).
  ⇒ VPS-1 TIDAK PERNAH bisa jadi worker DSR untuk VIP node lain.
- Dikombinasikan dengan V61: (a) edge VPS-1 RST-membunuh sesi inbound yang
  balasannya non-/29 (Q-V61-1 — memblokir target VPS-1); (b) router rumah VPS-0
  menulis-ulang sumber spoofed via conntrack (V54/V61 — memblokir worker VPS-0);
  (c) Proxmox VPS-2 mempertahankan sumber spoofed (VERIFIED-STRONG V61 — satu-satunya
  node egress-kuat).
- **Konklusi topologi**: pada fleet 3-node SAAT INI tidak ada pasangan
  target/worker yang mendukung distribusi DSR sesi official — DL_PASS_REAL =
  **BLOCKED_EXTERNAL** dengan matriks pembatas lengkap terdokumentasi. Prasyarat:
  satu host kelas egress-permisif tambahan (kelas VPSxxx) sebagai worker untuk
  target VPS-2/16143 (atau target baru untuk worker VPS-2). Resep steering
  V61 (fou-IPIP + vxlan-DR + nft DNAT + larangan VIP-on-lo) siap dipakai ulang.

## F. Watch cycle

`tools/v53-watch.sh` = QUIET (alarms=0, infra_failures=0; evidence
`/home/z/my-project/report/evidence/v53-watch/2026-12-31`): kanal CLI artifact
NOT PUBLISHED, web-bundle UNCHANGED_VERIFIED, config-sdk 13-field pin utuh,
ooklaserver sha256 dicatat.
