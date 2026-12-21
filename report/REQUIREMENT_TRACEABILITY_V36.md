# REQUIREMENT TRACEABILITY — V36 register (fleet re-verification + operator action #1)

Standalone register snapshot for session V36 (2026-12-21), following the
REQUIREMENT_TRACEABILITY_V18/V19/V20/V21/V23/V24 snapshot precedent. The live
register remains [REQUIREMENT_TRACEABILITY.md](REQUIREMENT_TRACEABILITY.md)
(the V36 section is appended there and pushed to main by the 2026-12-22
follow-up session; this standalone file remains the preserved register
snapshot per the V18..V24 precedent).

Sesi referensi: [V36-fleet-reconciliation-and-relay-removal.md](V36-fleet-reconciliation-and-relay-removal.md).
Bukti: [evidence/v36/](evidence/v36/). Baseline `5e6cebf` (finalisasi V35; CI
terakhir tercatat `50619917697` pada `053a8fa` SUCCESS). Mandat: instruksi
operator langsung — eksekusi ke semua VPS via MCP uaeg dari lingkungan
berwenang; commit/merge/push main only. Status dievaluasi dari bukti nyata;
tidak ada syarat yang diturunkan. Penutupan V35-09 ("next action: verifikasi
read-only dari lingkungan berwenang") dan aksi operator #1 V34/V35 dieksekusi
sesi ini.

| ID | Requirement | Status | Bukti / sumber | Tes | Residual risk | Next action |
|---|---|---|---|---|---|---|
| V36-01 | Akses fleet dari lingkungan eksekusi (pemblokir V35 §6/V35-09) | **CLOSED (akses terverifikasi)** | ketiga endpoint MCP uaeg handshake + server_info OK (UAEG v1.1.6; key id k-aa0a5f5043e8 / k-9906c5d6c249 / k-5ab60bb76b08 sesuai registrasi operator) | probe pra-autentikasi HTTP 401 = hidup | lingkungan eksekusi dapat berubah antar-sesi (dicatat jujur, bukan klaim permanen) | sesi berikutnya memverifikasi ulang akses sebelum klaim fleet |
| V36-02 | Inventaris read-only ulang seluruh fleet | **CLOSED** | evidence/v36/fleet-inventory-2026-12-21.md: 3/3 sehat v1.6.0-beta.2; digest `2e0ddb46…` == manifest pada ketiga host; membership revision 398; heartbeat segar; discovery bertanda tangan (net-cab5e1b2, node_count 3); port 5060/8080; `/hello` eksternal 200 | — | inventaris = snapshot 2026-12-21 (bukan jaminan keberlanjutan) | re-verifikasi berkala / pra-upgrade |
| V36-03 | Aksi operator #1: hapus `STS_DISTRIBUTOR_BACKENDS` dari `.env` VPS-1 + konfirmasi | **CLOSED (EXECUTED & VERIFIED)** | evidence/v36/vps1-relay-removal-2026-12-21.md: pra-aksi baris 22 kunci + banner journal "V8 ingress-relay"/"distribution: enabled" (temuan V34 terkonfirmasi hidup); eksekusi backup `cp -a` → `.env.bak-relay-removal-20261221T103907Z`, `sed` hapus baris, restart; pasca: 0 baris relay/distribusi, port listening, tanpa koneksi backend, `.env` 600 root:root (1178→1127 byte) | grep journal pasca-restart = 0; `ss` port/koneksi; registry controller | backup tersedia (rollback bila dikehendaki); NodeID/consent tidak berubah (epoch 34→35 wajar pasca-restart) | — |
| V36-04 | Kebersihan relay fleet seluruhnya (VPS-0/VPS-2) | **CLOSED** | grep `STS_DISTRIBUTOR` pada `.env` VPS-2 = 0; journal VPS-2 = 0 baris relay; VPS-0 jalur controller tanpa kunci relay | — | — | — |
| V36-05 | Membership pulih pasca-restart VPS-1 | **CLOSED** | registry controller revision 399; `LUMAJANG NETWORKS` healthy/reachable epoch 35, last_seen setelah restart; 3/3 healthy | — | — | — |
| V36-06 | Bukti segar item operator (cron VPS-2, nPerf/ZeroTier, duplikat, cert controller) | **CLOSED (laporan; keputusan tetap operator)** | evidence/v36/fleet-inventory-2026-12-21.md §E: cron-speedtest.sh/jam + cron-speedtest5.sh/5 mnt + zt-moon-updater/15 mnt; nperf-server + zerotier-one AKTIF; `/opt/speedtestserver` VPS-2 digest `e4b62432…` TIDAK berjalan; cert controller LE `CN=controller.lumajangnetworks.my.id` notAfter 2027-03-11 (bukan statis — koreksi atas catatan V34) | — | item keputusan operator tidak dieksekusi sesi ini (mandat = aksi #1 saja) | keputusan operator atas tiap item (§8 laporan V36) |
| V36-07 | Prasyarat runbook upgrade VPS-1 (V35 §12) | **CLOSED** | kunci relay telah tiada → build berikutnya (penolak `CONFIG_INVALID` V25/F01, `TestValidateNoRelayConfig`) tidak gagal start di VPS-1 | — | upgrade belum dieksekusi (RC belum dipotong) | signing ceremony v1.6.0-beta.3 oleh operator saat gate hijau |
| V36-08 | Kepatuhan keamanan sesi | **CLOSED** | nol kredensial/rahasia dalam artefak; nol peluncuran client resmi (AUD-36/44 dipegang); nol perubahan DNS/registrasi/identitas/kode/CI/ambang; mutasi host terbatas aksi #1 + restart dengan backup | — | — | — |
| V36-09 | Dokumentasi rekonsiliasi narasi relay V8 (catatan cross-check Master-Requirements A.12) | **CLOSED** | README (blok status V36 + catatan pasca-V25/V36 pada bagian naratif), CONTRACT §0.6/§8/§9 (catatan status: implementasi ingress-relay DIHAPUS V25; bukti PASS_REAL 2026-12-07 tetap histori; residual fleet dihapus V36) | — | — | — |
| V36-10 | Status acceptance tidak berubah (kejujuran) | **CLOSED (dinyatakan)** | BETA_READY = NO; VPSxxx TERKUNCI; gate G1–G6 tidak dijalankan ulang (tanpa bukti baru yang mengubah vonis `v35/gate-current.json` = NOT_VERIFIED); Sasaran B tetap TECHNICAL NO-GO | — | — | jalur per §8 laporan V36 |
