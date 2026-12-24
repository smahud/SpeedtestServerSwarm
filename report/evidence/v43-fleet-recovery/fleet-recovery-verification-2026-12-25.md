# V43 evidence — Verifikasi pemulihan VPS-0 + akar kaus split-brain kontrol-plane (2026-12-25)

**Kelas:** RUNTIME-OBSERVED, READ-ONLY (via MCP uaeg terautentikasi pada
VPS-0/VPS-1/VPS-2 dari lingkungan eksekusi berwenang; kredensial mandat
operator). **Tersanitasi: tanpa kredensial/token/secret.** Semua waktu WIB
(+07:00) kecuali ditandai UTC. Nol mutasi host/DNS/Cloudflare/fleet/UAEG —
hanya `systemctl show/is-active`, `ss`, `cat`, `stat`, `sha256sum`,
`journalctl` baca-saja, `getent`, `curl GET` diagnostik, dan satu `curl`
keluar (api.ipify.org) dari VPS-0 untuk memastikan IP publik.

Konteks: operator menyatakan "VPS0 sudah bisa di akses" (2026-12-25) —
item V42-obs-01 (pemulihan host controller). Sesi ini memverifikasi ulang
fleet secara baca-saja atas pernyataan tersebut dan menutup diagnosis
sampai akar kaus terverifikasi.

## A. Matriks handshake MCP (semua 3/3 sehat)

| Host | endpoint | hasil |
|---|---|---|
| VPS-0 | https://speedtest.yapsidarussalam.or.id:3902/mcp | **OK** — UAEG v1.1.3 (key k-aa0a5f5043e8) |
| VPS-1 | https://speedtest.lumajangnetworks.my.id:3902/mcp | OK — UAEG v1.1.6 (key k-9906c5d6c249) |
| VPS-2 | https://kudus.an-group.my.id:3902/mcp | OK — UAEG v1.1.6 (key k-5ab60bb76b08) |

Catatan operator (baca-saja, tidak dimutasi): versi UAEG VPS-0 (1.1.3)
lebih rendah daripada VPS-1/VPS-2 (1.1.6) — item pemutakhiran host milik
operator, di luar wewenang project.

## B. PEMULIHAN HOST VPS-0 TERKONFIRMASI (operational state)

- Host hidup: `uptime` = 03:17 WIB 25 Des, `up 10:51` → boot ± 16:26 WIB
  24 Des (konsisten dengan `ExecMainStartTimestamp` layanan
  `2026-12-24 16:25:57 WIB`).
- `speedtestserver.service` (controller, role=controller nodeActive=true,
  ports=[8080]) **active**, PID 674, listener `*:8080`.
- Biner `2e0ddb4667bb1b91…fd33` == manifest v1.6.0-beta.2 (sama dengan
  seluruh fleet).
- `curl https://127.0.0.1:8080/swarm/v1/discovery` → **HTTP 200**
  (0,017 dtk) — controller melayani discovery.
- Jurnal bersih: hanya 7 baris startup (TLS 3 intermediate termuat,
  NodeActive=1, executor anchor, metrics JSONL) — **nol tantangan/
  heartbeat masuk sejak boot** (konsisten dengan node belum bisa
  menjangkau controller; lihat §C).
- Firewall host TERBUKA PENUH: `iptables INPUT` policy ACCEPT tanpa rule,
  `nat` kosong, `nft` kosong, `ufw` tidak aktif — **kegagalan ketercapaian
  BUKAN berasal dari firewall host**.
- Registry `members.json` rev 405; mtime terus bertambah (self-heartbeat
  controller `last_seen` 2026-12-25T03:21:28+07:00 maju tiap interval) —
  proses controller sehat secara lokal.

## C. AKAR KAUS SPLIT-BRAIN KONTROL-PLANE: SATU A-record DNS basi (TERVERIFIKASI)

Rantai bukti (semua baca-saja):

1. **IP publik VPS-0 BERUBAH**: resolusi `speedtest.yapsidarussalam.or.id`
   = `125.163.142.97`; `curl api.ipify.org` dari VPS-0 = `125.163.142.97`;
   antarmuka `eth0` = `172.16.103.103/23` (host di belakang NAT ISP).
   IP lama `36.90.174.87` tidak lagi dihosting mesin ini: `curl` dari
   VPS-0 sendiri ke `https://36.90.174.87:8080/hello` = 000/timeout 8 dtk;
   tes TCP `/dev/tcp/36.90.174.87/8080` dari VPS-0 GAGAL.
2. **Record DNS `controller.lumajangnetworks.my.id` masih menunjuk IP LAMA**:
   resolusi dari VPS-0 (getent) = `36.90.174.87`. Inilah hostname yang
   dipakai KEDUA node untuk kontrol-plane: `master_locator.json`
   (`master_api` = `https://controller.lumajangnetworks.my.id:8080`) dan
   `STS_MASTER_API` pada `.env` kedua node.
3. **Node tidak dapat menjangkau controller via hostname (IP lama)**: dari
   VPS-1 dan VPS-2 — TCP 8080/3902/5060 ke `36.90.174.87` semuanya GAGAL
   (timeout; curl `connection timed out`, resolusi IPv4 36.90.174.87).
4. **IP BARU terjangkau SEMPURNA dari kedua jaringan node**: dari VPS-1
   (jaringan Lumajang) DAN VPS-2 (jaringan Kudus/AN-Group):
   `/dev/tcp/125.163.142.97/8080` = OPEN; `curl -k
   https://125.163.142.97:8080/swarm/v1/discovery` = **HTTP 200**
   (~0,1 dtk).
5. **Registry controller mencatat kapan kontrol-plane terakhir sehat**:
   `last_seen` kedua node = **2026-12-23 10:03 WIB** (heartbeat diterima
   terakhir) → jendela outage kontrol-plane sesungguhnya: 23 Des ±10:03 →
   boot 24 Des 16:26 (koreksi estimasi "±22 Des" V42; bukan perubahan
   klaim apa pun — hanya pemeriksaan jendela dari data registry yang kini
   dapat dibaca). Entry controller+node pada registry: `reachable:false`
   — self-probe controller ke endpoint publiknya sendiri ikut gagal lewat
   hostname basi (konsisten dengan kaus tunggal).
6. **Loop retry node tetap HIDUP saat ini** (bukti pemulihan otomatis
   pasca-perbaikan DNS): VPS-1 `agent_state.json` `state=pending`,
   `last_error` challenge context-deadline-exceeded **@ 2026-12-25
   03:20:43 WIB** (menit-menit sebelum probe ini dibaca), seq 35873;
   VPS-2 `state=pending`, challenge-timeout **@ 03:15:13 WIB**, seq 51178
   (keduanya pada state dir yang benar `/var/lib/speedtestserver-node/`).
   Enroll interval 5 dtk (VPS-1) / 30 dtk (VPS-2), heartbeat 30 dtk —
   begitu record DNS diperbarui, re-enroll + heartbeat berlanjut otomatis
   tanpa restart layanan (desain konforman; nol tindakan agent diperlukan).
   Catatan metodologi: probe perdana sesi ini sempat membaca state dir
   warisan `/var/lib/speedtestserver/` (artefak instalasi lama, berkas
   Des 13) — dibetulkan ke state dir aktif pada probe kedua; seluruh
   temuan §C memakai jalur `/var/lib/speedtestserver-node/`.

**Kesimpulan akar kaus:** kontrol-plane split-brain BUKAN outage host
lagi (host pulih; layanan controller aktif dan melayani) dan BUKAN
firewall — melainkan **satu record A basi pada zone
`lumajangnetworks.my.id` (Cloudflare): `controller` → 36.90.174.87,
harusnya → 125.163.142.97**. Catatan: record `speedtest.yapsidarussalam.
or.id` sudah diperbarui operator ke IP baru (mengapa kanal MCP 3902 dan
plane pengukuran sehat) — hanya record controller yang tertinggal.

## D. Status plane pengukuran (tidak berubah dari V42, kini 3/3 host)

| Pemeriksaan | VPS-0 (controller) | VPS-1 | VPS-2 |
|---|---|---|---|
| layanan native | active (controller) | active | active |
| listener 8080 | ya (`*:8080`) | ya (+5060) | ya (8080-only) |
| biner == manifest v1.6.0-beta.2 | ya | ya | ya |
| `/hello` | 307 lokal (redirect kanonik; host-bridge measurement plane milik operator, tidak dimutasi sesi ini) | 307 lokal (eksternal 200 per V42) | 307 lokal (eksternal 200 per V42) |
| journal | bersih | bersih | bersih |

## E. Item operator BARU (V43-dns-01) — diperlukan, di luar wewenang agent

Menyentuh DNS = murni keputusan operator (addendum 2026-12-19 §4.3;
P5/D3 pada antrean keputusan). Format jawaban siap-isikan:

> **"V43-dns: SAYA PERBARUI record A `controller.lumajangnetworks.my.id`
> (zone Cloudflare lumajangnetworks.my.id) dari 36.90.174.87 menjadi
> 125.163.142.97, tanggal <…>."**

Sesudah itu: tidak ada tindakan lain yang diperlukan — loop retry node
hidup, re-enroll otomatis, heartbeat dilanjutkan; verifikasi ulang
fleet baca-saja dapat diminta sebagai konfirmasi pasca-perbaikan
(jalur V36/V37/V42/V43).

**Caveat struktural (dicatat untuk operator, bukan keputusan sesi ini):**
IP publik VPS-0 bersifat dinamis (NAT ISP; IP sudah berubah sekali dan
berkorelasi dengan outage kontrol-plane 23–24 Des). Record controller akan
kembali basi pada perubahan IP berikutnya. Opsi milik operator:
(a) perbaikan satu-kali sekarang; (b) otomasi pembaruan record (DDNS
operator-owned, mis. pekerjaan terjadwal yang memakai API Cloudflare —
milik operator, bukan komponen project); (c) IP statis / relokasi host
controller. Semua opsi di luar koridor agent; hanya dilaporkan.

## F. Dampak acceptance

TIDAK BERUBAH (G1/G3/ALL_VPS/G5/G6 NOT_VERIFIED, G2/G4 FAIL, ADAPTIVE
NOT_RUN → BETA_READY NO / VPSxxx LOCKED). Peta roadmap V42 §2 baris
OPERATOR-0 (pulihkan host VPS-0) kini berstatus: **host TELAH pulih;
sisa sub-item = pembaruan satu record DNS (V43-dns-01) sebelum seluruh
lane bukti G-gate dan drill P7 dapat berjalan pada kontrol-plane utuh.**
Tidak ada ambang/gerbang yang diubah; tidak ada klaim tanpa bukti.

## G. Batas kejujuran

- Seluruh temuan ini kelas RUNTIME-OBSERVED read-only; tidak ada mutasi
  apa pun yang dilakukan sesi ini pada host maupun DNS.
- Kaus "mengapa IP berubah" (reboot host 24 Des / siklus lease ISP) tidak
  dapat dipastikan dari bukti yang ada — dicatat apa adanya sebagai
  properti IP dinamis, bukan klaim kausal.
- Waktu probe: 03:17–03:21 WIB 25 Des 2026 (jam host masing-masing);
  bukti epoch dikonversi ke WIB dan dicatat di §C.
