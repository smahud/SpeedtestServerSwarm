# Operator Decision Addendum — Network Entropy & Node-Controlled Routing (2026-12-18)

**Tipe:** Addendum keputusan operator (merekam mandat V30 + V31 yang ditetapkan operator 18 Desember 2026 WIB)
**Prioritas:** mengikat untuk seluruh Reviewer/Executor · **Hierarki:** mengikuti ARCHITECTURE_CONSTITUTION.md (terkunci, tidak diubah sesi ini)
**Mandat sumber:** MASTER PROMPT V30 (NETWORK ENTROPY, NODE-CONTROLLED ENDPOINT DELEGATION & ZERO-RELAY PRODUCTION BETA) + MASTER PROMPT V31 (urutan eksekusi). Dokumen ini merekam keputusan operator; ia TIDAK menciptakan persetujuan baru.

## 1. Kondisi lapangan yang mengikat: Network Entropy

Seluruh VPS dan Swarm Node berada pada jaringan heterogen dan independen (ISP/ASN/public IP/NAT/firewall/MTU/kapasitas berbeda per node). Setiap node adalah **independent network island** yang hanya dapat dikendalikan melalui sistem operasinya sendiri plus koordinasi software SpeedtestServerSwarm. Dilarang mendesain seolah semua VPS berada pada satu provider/ASN/subnet/routing domain.

## 2. Keputusan arsitektur: network fabric provider BUKAN solusi (OUT OF SCOPE)

Sejak V30, yang berikut keluar dari lingkup sebagai jalur solusi maupun blocker yang menunggu persetujuan: BGP shared prefix, anycast lintas VPS, shared public VIP, shared L2/L3, provider BGP integration, provider pass-through L4, provider packet steering, pembelian ASN/prefix, ketergantungan kemampuan NOC provider. Dokumen lama yang menjadikan jalur tersebut sebagai rencana utama (mis. BYOIP+BGP pada zero-relay-physical-fabric.md dan rujukan di README/CONTRACT) berstatus **HISTORICAL / SUPERSEDED BY V30** — penanda ditambahkan pada dokumen terkait tanpa menghapus bukti historis. Jangan mengulang riset BGP/Anycast/L4 sebagai pekerjaan utama.

## 3. Prinsip solusi

Permasalahan jaringan diselesaikan lewat hal-hal yang dapat dikontrol software: Master Controller (VPS-0), endpoint resmi (VPS-1, Ookla Server ID 75239), VPS-0 sebagai controller+worker, VPS-2 dan node berikut sebagai worker independen, Swarm Agent, native server kompatibel Ookla, endpoint discovery/delegation bertanda tangan, dan manajemen socket/firewall/NAT lokal per node. **Control plane boleh membawa metadata; measurement payload TIDAK BOLEH transit melalui node anggota lain** (definisi zero-relay V30 §14–15 berlaku penuh).

## 4. Kandidat arsitektur utama: SAED (Server-Advertised Endpoint Delegation)

SAED adalah kandidat utama dengan **status INVESTIGATION** — lihat [docs/architecture/server-advertised-endpoint-delegation.md](../architecture/server-advertised-endpoint-delegation.md) dan [docs/research/official-client-endpoint-referral-feasibility.md](../research/official-client-endpoint-referral-feasibility.md). SAED hanya boleh dinyatakan IMPLEMENTED bila source code dan evidence mendukungnya; saat ini belum ada mekanisme referral yang terbukti dipahami official client. Kelayakan diuji lewat kandidat R1–R5 dengan standar bukti V30 §6–8 (client asli tanpa modifikasi; pcap; kontrol negatif/positif; replikasi). Jika seluruh kandidat terbukti tidak didukung client sasaran, Reviewer menyampaikan **TECHNICAL NO-GO UNDER CURRENT CONSTRAINTS** tanpa membangkitkan kembali relay dan tanpa mengubah kriteria zero-relay.

## 5. Larangan yang tetap berlaku

Official client tidak boleh dimodifikasi (termasuk LD_PRELOAD/mptcpify/wrapper/eBPF untuk mengklaim dukungan MPTCP); hasil tidak boleh direkayasa; sesi tidak boleh digabung; trafik buatan tidak boleh dicampur ke pengukuran; relay terselubung terlarang; registrasi Ookla tidak boleh digandakan/di-impersonasi; secret tidak boleh masuk Git/log CI/laporan. ToS, privasi, dan identitas resmi dijaga; alat kontrol diasingkan dari sesi resmi.

## 6. Target rilis yang tidak berubah

Production Beta tetap di-deploy secara manual oleh operator pada `VPSxxx` baru (bukan oleh agen; bukan host development). BETA_READY mengikuti CONTRACT §0.4 dan V30 §32–37 (implementasi, tes, keamanan, kesesuaian client, acceptance development, RC terverifikasi, runbook, tanpa blocker critical/high). Definisi kelulusan tidak boleh diturunkan.

## 7. Urutan eksekusi V31 yang direkam

(1) Sasaran A — pengganti OoklaServer independen berbasis Go, menutup selisih perilaku terhadap acuan resmi (addendum 2026-12-14), didahulukan bila sumber daya berbenturan; (2) sasaran B — direct serving fisik dua arah ≥2 host dalam satu sesi resmi yang dapat ditelusuri; (3) register AUD-01..20 menjadi wajib di traceability; (4) dokumen V30 §19 wajib ada di repo. Eksekusi 18 Desember 2026: AUD-10/11/12 CLOSED, AUD-01/13/14/15/16/19 tercatat parsial — lihat [report/2026-12-18-v31-installer-regressions-and-fleet-audit-executed.md](../../report/2026-12-18-v31-installer-regressions-and-fleet-audit-executed.md).
