# VPS1 outage forensic RCA — sesi V70-3E (2027-01-02, WIB)

## Ringkasan

| Item | Nilai |
|---|---|
| Node | VPS1 = `n-41c463c2d06460e7cff251881742b4fa` (LUMAJANG NETWORKS, `speedtest.lumajangnetworks.my.id`, wg 100.100.0.3, epoch 78, versi 1.6.0-beta.10) |
| Outage terkonfirmasi | YA (CONFIRMED) |
| Root cause | **UNKNOWN** — bukti level-host tidak dapat diakses tanpa konsol provider |
| Klasifikasi bukan-build | TIDAK ADA bukti aktivitas build pada VPS1 dari sesi-sesi agent (semua lab berjalan di sandbox agent, bukan VPS1) |
| Status F-Node | Dipertahankan sesuai taksonomi (offline ≠ hilangnya klasifikasi) |

## Timeline (evidence mentah)

- **2027-01-01 21:35:40.317 WIB (14:35:40 UTC)** — heartbeat aplikasi terakhir
  VPS1 yang terekam Controller (`members.json`: `last_seen` persis ini — cocok
  dengan catatan penutupan sesi V70-3D; verifikasi ulang sesi ini, bukan
  asumsi dari laporan).
- 21:38:12 → 21:46:52 WIB — journal `speedtestserver` VPS0 masih mencatat
  aktivitas plane WireGuard untuk `n-41c463c2` (`wg_peer_relay_engaged`,
  `wg_peer_direct_reprobe`) — jejak kernel-WG host masih hidup ±22 menit
  setelah heartbeat aplikasi berhenti.
- 21:57:12 WIB — entri terakhir yang menyebut node tersebut
  (`wg_peer_direct_reprobe next_in 10m`). Setelah 22:30 WIB: **nol entri**.
- 2027-01-02 ±00:52 WIB (probe sesi ini) — VPS1 tetap unreachable total.

## Bukti reachability (tiga vantage, 2027-01-02 sesi ini)

| Vantage | 45.126.249.250 (host) | 45.126.249.131 (edge publik) |
|---|---|---|
| Sandbox agent (publik) | `no route to host` (L3) | TCP 8080 = RST ditolak (0,06 dtk) |
| VPS0 (Controller) | ping 0/1 + TCP 8080 CLOSED | ping 1/1 (ICMP dijawab) + TCP 8080 CLOSED |
| Endpoint uaeg VPS1 (45.126.249.250:3902) | `no route to host` | — |

Pembacaan: **perangkat edge/NAT tetap hidup** (ICMP publik dijawab, port
ditolak cepat = jawaban RST dari edge), **host backend .250 mati total**
(tidak ter-route, tidak menjawab ICMP). Ini pola host-down, bukan gangguan
menyeluruh jaringan provider.

## Kondisi VPS0 (sehat — bukan sumber masalah)

`speedtestserver.service` aktif sejak 2026-12-31 08:55 WIB; RSS 31,3 MB;
disk 5,5G/124G (5%); RAM 901 MB tersedia 485 MB; health lokal 8080 = 200;
heartbeat VPS0 sendiri berjalan (last_seen segar). VPS2 (AN-GROUP) healthy,
heartbeat segar, epoch 382.

## Kesimpulan forensic (jujur)

1. **CONFIRMED**: VPS1 offline sejak 14:35:40 UTC 01-01 (heartbeat berhenti
   + unreachable dari tiga vantage + edge tetap hidup).
2. **Root cause UNKNOWN**: bukti internal host (journalctl -b -1, OOM,
   hung task, watchdog, jejak power/hypervisor provider) **tidak dapat
   diambil** karena host tidak dapat diakses lewat jalur yang diotorisasi
   (uaeg mati bersama host). Konsol provider adalah satu-satunya jalur bukti
   tersisa — daftar pemeriksaan untuk operator ada di bawah.
3. **Dugaan operator "aktivitas build menyebabkan hang" — TIDAK TERKONFIRMASI**:
   tidak ada jejak build pada VPS1 dari sesi agent (seluruh kompilasi dan lab
   berjalan di sandbox agent; VPS1 hanya menjalankan daemon produksi
   binary-only). Klasifikasi tetap UNKNOWN sampai bukti konsol tersedia.
4. Pola waktu (heartbeat aplikasi berhenti lebih dulu, jejak kernel-WG
   bertahan ±22 menit lalu senyap) konsisten dengan host-hang atau
   power-loss/hypervisor-event pada rentang 14:35–14:57 UTC — tetap
   konsisten dengan beberapa penyebab; tidak memilih satu.

## Pemeriksaan konsol provider (untuk operator — jalur bukti tersisa)

Bila konsol tersedia, ambil sebelum mutasi apa pun:

- `journalctl -b -1 --no-pager | tail -100` dan `journalctl -b 0` (rentang
  21:30–23:00 WIB 01-01)
- `last -x | head` (waktu reboot/panic), `dmesg -T | grep -iE 'oom|hung|panic|watchdog'`
- `uptime`, kondisi power/provider di panel, log hypervisor provider bila ada.

## Tindakan korektif sesi ini

- Binary-only mandate diaudit + diperkuat di jalur produksi (laporan
  addendum terpisah): satu defect nyata ditemukan dan DITUTUP — installer
  melanjutkan upgrade tanpa salinan rollback (kini fail-closed, regresi
  K10). Ini berlaku terlepas dari hasil RCA.
- Tidak ada reinstall/reboot/penghapusan log (evidence dipertahankan).
- VPS1 tetap di-keep sebagai anggota terdaftar + F-Node sesuai taksonomi;
  controller melanjutkan relay-probe otomatis.

## Anchor historis

- Insiden V56 (29 Des 2026): VPS1 pernah offline dan kemudian pulih —
  pola serupa; bukti root cause insiden itu juga tidak pernah terkumpul
  (kategori yang sama: butuh konsol).
- Heartbeat V70-3D 14:35:40 UTC = awal insiden ini (bukan waktu laporan).
