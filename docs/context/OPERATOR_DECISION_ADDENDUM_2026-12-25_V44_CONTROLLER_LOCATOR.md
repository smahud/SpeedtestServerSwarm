# Operator Decision Addendum — Koreksi Identitas Controller, Domain Kanonik VPS-0 & Distribusi Locator via Guest Discovery (2026-12-25, V44)

**Tipe:** Addendum keputusan operator (merekam arahan operator 25 Desember 2026 WIB — master prompt V44)
**Prioritas:** mengikat untuk seluruh Reviewer/Executor · **Hierarki:** melanjutkan dan mengoreksi kesalahan konsep Controller-locator yang terlanjur masuk konfigurasi (V19, 2026-12-13) dan diagnosis V43; tidak mengubah target pengukuran V9/V15/zero-relay maupun acceptance gate G1–G6.
**Arahan sumber:** operator, 2026-12-25 (master prompt V44, "CONTROLLER IDENTITY CORRECTION, VPS-0 CANONICAL ENDPOINT, AUTOMATIC GUEST DISCOVERY & ARCHITECTURE-WIDE RECONCILIATION").

## 1. Penegasan koreksi (V44-01)

1. **VPS-0 adalah SATU-SATUNYA Master Controller.** Tidak ada Controller kedua, Controller bayangan, atau domain khusus yang dibuat hanya untuk Controller.
2. **Domain kanonik Controller berasal dari domain VPS-0 sendiri.** Domain kanonik yang tercatat dalam evidence V43: `speedtest.yapsidarussalam.or.id` (domain yang sudah dipakai untuk akses VPS-0 dan kanal UAEG/3902). Nilai ini kembali konsisten dengan CONTRACT.md §0.2.1 ("The initial bootstrap locator is `speedtest.yapsidarussalam.or.id:8080`") yang tidak pernah berubah.
3. **`controller.lumajangnetworks.my.id` (zone Cloudflare milik akun VPS-1) BUKAN dan TIDAK BOLEH menjadi endpoint/identitas Controller.** Penggunaannya sebagai `STS_ADVERTISE_ENDPOINT` (controller), `STS_MASTER_API` (node), default installer, dan `master_api` pada announcement bertanda tangan adalah **kesalahan konsep** yang terbukti menyebabkan split-brain kontrol-plane ketika IP publik VPS-0 berubah (V42/V43).
4. Temuan V43 bahwa konfigurasi node memakai hostname `controller.lumajangnetworks.my.id` tetap valid sebagai **temuan konfigurasi basi (stale configuration)**; diagnosis arsitektur V43 dan rekomendasi perbaikannya (memperbarui record A domain tersebut) **salah dan dicabut** (lihat §5).

## 2. Locator adalah properti dinamis VPS-0 (V44-02)

1. Operator memiliki kendali penuh atas domain/IP publik VPS-0 dan boleh mengubahnya kapan pun; IP publik VPS-0 bersifat dinamis (NAT ISP).
2. Perpindahan domain/IP kanonik VPS-0 TIDAK membuat NetworkID baru, TIDAK meregenerasi identitas node, TIDAK mengganti Controller signer (Ed25519), dan TIDAK meminta re-enrollment manual per-node.
3. Perubahan locator dicatat dengan `locator_revision` monoton + signature Controller (mekanisme V7b yang sudah berdiri: `POST /swarm/v1/admin/discovery/announce`, preflight, persist-before-publish, audit, push terbatas ke anggota, publikasi ke Guest yang disetujui).
4. VPS-0 memublikasikan locator terbaru melalui Guest Discovery; Guest menyimpan dan mendistribusikan metadata terverifikasi (signature + NetworkID + freshness + anti-rollback); seluruh anggota memperoleh locator terbaru secara otomatis (direct push, heartbeat/sync, P2P anti-entropy, Guest bootstrap) dan melakukan reconnect/re-enrollment tanpa konfigurasi manual per-node.
5. Node bersifat pasif terhadap perubahan lokasi Controller — tidak ada edit `.env` per-node, tidak ada record DNS node yang perlu diperbarui operator saat Controller berpindah.

## 3. Peran Guest Discovery (V44-03)

1. Guest Discovery Worker adalah **infrastruktur discovery metadata bersama**: menerima publikasi locator dari Controller yang sah, memverifikasi signature dan revision, menyimpan locator terbaru (KV last-known-good), menyajikannya kepada node yang melakukan discovery, mendukung recovery/propagation saat konektivitas langsung terganggu, dan menolak data lama/palsu/tidak sah/rollback revision.
2. Guest Discovery BUKAN: Controller kedua, sumber otoritas membership, pemilik NetworkID, penerbit policy, pengganti Controller, relay measurement, proxy payload, tunnel, atau layanan forwarding data-plane. Guest tidak dapat mempromosikan dirinya menjadi Controller; P2P juga tidak dapat menciptakan identitas Controller baru.
3. Sumber kebenaran: **VPS-0** = satu-satunya sumber identitas dan locator Controller; **Guest** = mekanisme publikasi/cache/distribusi metadata locator bertanda tangan; **P2P** = distribusi metadata dan anti-entropy antaranggota yang sah; **node** = konsumen locator dengan pemeliharaan koneksi otomatis.
4. URL Guest yang sudah disetujui (`https://speedtestserver-guest.lumajangnetworks.workers.dev`, TRUST_PUB terpasang, KV terikat) tetap merupakan infrastruktur discovery bersama yang sah. Keberadaannya TIDAK berarti boleh menciptakan domain Controller kedua.

## 4. DNS policy (V44-04)

DIIZINKAN: operator mengubah domain kanonik VPS-0 dan memperbarui DNS-nya (domain kanonik mengikuti IP publik VPS-0); software VPS-0 memublikasikan locator kanonik terbaru ke Guest; node menerima locator terbaru otomatis.

DILARANG: membuat custom domain Controller kedua; membuat DNS record khusus tambahan untuk Controller; meminta operator memperbarui DNS/`.env` node satu per satu; DNS round-robin untuk pembagian payload; DNS sebagai mekanisme distribusi multi-node satu sesi; memakai domain VPS-1/VPS-2 sebagai endpoint Controller; mengganti locator lewat perubahan manual per-node; mengandalkan IP publik hardcode sebagai identitas permanen Controller.

Agent tidak melakukan mutasi DNS/Cloudflare milik operator. Perubahan domain/IP dilakukan operator melalui mekanisme yang dimilikinya.

## 5. Pencabutan V43-dns-01 (V44-05)

Item V43-dns-01 (meminta operator memperbarui record A `controller.lumajangnetworks.my.id` 36.90.174.87 → 125.163.142.97) **DICABUT sebagai keputusan operasional** dan ditandai **SUPERSEDED — INCORRECT CONTROLLER IDENTITY ASSUMPTION**:

- akar masalah yang ditemukan V43 (record basi + hostname salah dipakai node) tetap valid sebagai temuan;
- diagnosis arsitektur (menganggap domain VPS-1 sebagai domain Controller yang "cukup diperbaiki record-nya") dan rekomendasinya salah;
- operator TIDAK diminta memperbarui record tersebut. Koreksi yang benar: Controller locator kembali ke domain kanonik VPS-0 (§1–§2), lewat operator announce; node bermigrasi otomatis via discovery terpercaya (direct push / heartbeat / P2P / Guest);
- record `controller.lumajangnetworks.my.id` menjadi tidak dipakai lagi oleh kontrol-plane Swarm; tindakan atas record itu (dibiarkan/dihapus) sepenuhnya milik operator dan tidak menjadi prasyarat apa pun.

## 6. Yang tidak berubah (V44-06)

Seluruh target dan batasan proyek tetap: native OoklaServer replacement; klien resmi tanpa modifikasi; satu sesi klien resmi menerima kontribusi Download DAN Upload dari ≥2 node fisik; payload dilayani langsung node fisik pemilik koneksi; **NO RELAY / NO PROXY / NO TUNNEL / NO PAYLOAD FORWARDING — absolut**; tidak ada manipulasi DNS untuk steering payload; tidak ada manipulasi PONG/latency/throughput/hasil; control-plane discovery dan measurement data-plane tetap terpisah (tidak satu byte payload pengukuran boleh transit Guest/node lain); tidak ada penurunan acceptance gate; Guest hanya menyebarkan metadata. V44 Controller correction PASS tidak otomatis berarti Production Beta PASS.

## 7. Eksekusi yang dituntut (V44-07)

1. Audit bukti + source-code + arsitektur + installer + konfigurasi + protokol discovery + dokumentasi (urutan P0–P9 master prompt V44 §13).
2. Koreksi seluruh permukaan konfigurasi (templates, installer default, `.env.example`) ke domain kanonik VPS-0; migrasi instalasi existing otomatis via trusted discovery tanpa edit manual per-node.
3. Lease announcement locator tidak boleh dibiarkan basi (akar matinya jalur pemulihan Guest setelah 7 hari tanpa re-announce operator): controller memperbarui lease secara periodik (re-announce URL sama, revision maju, audit tercatat).
4. Pengujian wajib Test A–I (master prompt V44 §7) + matriks CI penuh; evidence dan traceability V44.

## 8. Rekam sejarah (tidak dihapus)

Riwayat keputusan lama (V19 "canonical live locator" = `controller.lumajangnetworks.my.id:8080`; V43-dns-01) dipertahankan sebagai rekam sejarah di laporan/evidence lama dengan penanda SUPERSEDED, bukan dihapus; dokumen lama yang masih hidup direkonsiliasi agar tidak lagi menjadi dasar implementasi yang bertentangan dengan addendum ini.
