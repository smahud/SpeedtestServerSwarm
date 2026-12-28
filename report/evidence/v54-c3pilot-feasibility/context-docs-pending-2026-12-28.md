# context-docs-pending-2026-12-28 (V54) — prepared checkpoint texts for mechanical backfill

**Why this file exists (V41-class deliberate deferral):** `docs/context/CURRENT_STATE.md` (~155 KB) and
`docs/context/START_HERE.md` (~73 KB) require only small insertions for V54, but a full-file rewrite
through the file-contents channel carries the documented V31b transcription-corruption risk (the same
reason the V41 session deferred its checkpoint — see START_HERE entry 3n / CURRENT_STATE's V41 note).
The prepared texts below are byte-exact and ready for mechanical insertion by any session or the
operator with a local clone.

## 1. CURRENT_STATE.md — insert this block immediately after the H1 line
(the current H1 begins `# Current state — V50 TUNTAS: …`)

```markdown
## 2026-12-28 — V54 checkpoint (mandat: charter operator terlampir [berlabel V48, dieksekusi sebagai V54 — repo pasca-V53] + kredensial fleet penuh; fokus: kelayakan real-fleet jalur C-3' delegated-distribution + penutupan P0 rotasi)

**V54 (bukti: [report/2026-12-28-v54-c3pilot-feasibility-executed.md](../report/2026-12-28-v54-c3pilot-feasibility-executed.md) + [REQUIREMENT_TRACEABILITY_V54.md](../report/REQUIREMENT_TRACEABILITY_V54.md) + [report/evidence/v54-c3pilot-feasibility/](../report/evidence/v54-c3pilot-feasibility/)):**
1. **Kelayakan real-fleet C-3' terjawab per-kaki dengan eksperimen:** kaki DSR/egress (worker→klien dengan sumber VIP 45.126.249.250) **TERBUKTI HIDUP dari KEDUA worker yang di-NAT** — paket raw-socket bertanda payload dari VPS-2 (Proxmox LXC) dan VPS-0 (router rumah) melintasi NAT+internet dan TERSAMPAI di segmen VPS-1; salinan VPS-2 dengan **id ICMP utuh = nol pemrosesan conntrack** (masquerade per-subnet tidak menyentuh sumber palsu) — asumsi lama "NAT membunuh DSR" DIBANTAH untuk NAT masquerade yang match-per-subnet. Kaki inbound IPIP **TERBLOKIR untuk semua worker saat ini**: VPS-2 bahkan tak bisa membuat device ipip ("No such device", modul tak tersedia di LXC) + NAT-nya per-port; VPS-1 terbukti memancarkan paket proto-4 terenkapsulasi (tcpdump) namun TAK ADA yang tiba di VPS-0 (listener proto-4 = nol; inner ping 0/6) — proto-4 mati di hop NAT. **Pilot PASS_REAL C-3' TIDAK dieksekusi pada komposisi fleet saat ini; unlock = SATU member baru ber-IP publik langsung (non-NAT) + ip_vs/ipip** (spesifikasi pengadaan di antrean operator Q-V54-2; antrean V53 pilot `tests/v53/dsr-lab.sh` tetap hijau CI).
2. **Ingress VPS-1 TERBUKTI siap:** ipvsadm v1.31 terpasang (tabel IPVS tidak pernah diisi — endpoint resmi 75239 melayani normal sepanjang sesi, /hello 200 lokal+eksternal tiap langkah), modul dimuat-dihapus bersih, semua perubahan direversi penuh.
3. **Watch cycle segar — SEMUA kanal TENANG:** kunci D5/D6/W4 absen pada config live; kanal artefak CLI 403 (H-V49-08 menetap); config-sdk 13-field pin bertahan; **kanal stabil OoklaServer byte-identik dengan pin `ce180aa3…159`** (dapat diunduh dari vantage ini). Semua kondisi pembuka-ulang register UNMET.
4. **P0 keamanan DITUTUP:** secret UAEG VPS-1 yang terpapar di riwayat publik **di-ROTASI dan diverifikasi MATI** (k-9906c5d6c249 → k-6d9078dddd1a; HTTP 401 "invalid or revoked" pada secret lama); secret baru hanya tersimpan di /root/v54-rotation.txt (600) di VPS-1 menunggu pengambilan operator (Q-V54-1); daemon tak terpengaruh; riwayat git tidak ditulis-ulang. Prasyarat audit G6 tereksekusi — sign-off tetap milik operator.
5. Fleet sehat 3/3 pada v1.6.0-beta.8 (digest identik `aa6128a3…`); temuan higienis: "load 8.3" VPS-2 = beban kernel host Proxmox bersama (proses kontainer sendiri idle — caveat kapasitas); klien resmi CLI 1.2.0.84 pin `31f1124c…` tersedia di VPS-1. Nol peluncuran klien resmi sesi ini (tak ada mekanisme yang bisa diuji terhadapnya; AUD-36/44 dipegang). **Acceptance tidak berubah: G3 FAIL jujur · BETA_READY NO · VPSxxx LOCKED.** Antrean operator: Q-V54-1..6 (ambil secret baru; procurkan satu worker ber-IP-publik; jalankan ulang instrumen sesi ini → pilot; disposisi G3 formal; item Q-V53 terbawa; penempatan ulang LXC VPS-2 bila ingin worker-role).
```

## 2. START_HERE.md — insert this entry between entry `3z.` (V53) and `3. [CONTRACT.md]`

```markdown
3aa. [V54 execution (EXECUTED 2026-12-28; operator-supplied standing charter labeled V48 — executed as the V54 continuation since the repository is post-V53 — with full fleet credentials; focus: the binding delegated-distribution decision's real-fleet path)](../../report/2026-12-28-v54-c3pilot-feasibility-executed.md) — the C-3' real-fleet feasibility session over UAEG MCP on all three nodes: **the DSR/egress leg is PROVEN LIVE from BOTH NAT-fronted workers** (payload-verified VIP-source packets traverse the Proxmox NAT and the home-router NAT and arrive at VPS-1's edge; VPS-2's copy with ICMP id intact = zero conntrack rewriting — the "NAT kills DSR" assumption is DISPROVEN for source-subnet-matched masquerade NATs) **while the IPIP inbound steering leg is BLOCKED for every current non-ingress member** (VPS-2 LXC cannot create an ipip device at all + its NAT is port-based; VPS-1 demonstrably emits encapped proto-4 packets but nothing reaches VPS-0) → **the C-3' PASS_REAL pilot is NOT executable on the current fleet composition; the unlock is ONE member with a directly-attached public IPv4 + ip_vs/ipip (operator procurement spec Q-V54-2)**; VPS-1 ingress readiness fully proven (ipvsadm v1.31 installed — table never populated, endpoint 75239 healthy throughout, every change reverted); watch cycle: all five channels quiet (OoklaServer stable channel byte-identical to the pin `ce180aa3…159`); **P0 security exposure CLOSED: the repo-exposed VPS-1 agent secret rotated and verified dead (HTTP 401), new key k-6d9078dddd1a awaiting operator collection at /root/v54-rotation.txt (Q-V54-1)**; fleet healthy 3/3 on v1.6.0-beta.8; zero official-client launches (none warranted); acceptance unchanged (G3 FAIL, BETA_READY NO, VPSxxx LOCKED). Register: [REQUIREMENT_TRACEABILITY_V54.md](../../report/REQUIREMENT_TRACEABILITY_V54.md); evidence: [report/evidence/v54-c3pilot-feasibility/](../../report/evidence/v54-c3pilot-feasibility/).
```

## 3. Verification after backfill

* CURRENT_STATE.md: the new heading appears at line 2; the V53 checkpoint and all historical content unchanged below it.
* START_HERE.md: exactly one new list entry between 3z and item 3; nothing else changed.
* Both files must remain valid Markdown with no re-wrapping of existing lines (byte-preserving insertion only).
