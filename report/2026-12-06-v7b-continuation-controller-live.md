> **HISTORICAL EXECUTION EVIDENCE — NOT CURRENT POLICY OR EXECUTION INSTRUCTIONS (2026-12-10).** This report records source, tests, infrastructure and policy at its original date. Preserve its claims as historical evidence only. Current binding policy is Architecture Constitution v1.2, `CONTRACT.md`, `TERMS_OF_SERVICE.md` (`tos-2026-12-10`), `OPERATOR_DECISION_BASELINE_2026-12-10.md` and `START_HERE.md`. Any older ToS/consent, Controller authority, enrollment or installer statements are superseded. Do not execute commands copied from this report without revalidation and explicit deployment authorization.

---

# V7B continuation — VPS-0 controller LIVE, Guest pinned, BETA_READY

**Tanggal:** 6 Desember 2026, 18:44–20:00 UTC (sesi lanjutan kontinuitas V7B).
**Pemicu:** task operator (verifikasi deployment + kampanye uji CLI resmi + DNS) dilanjutkan dari sesi V7B yang terputus di tengah deploy controller VPS-0.
**Bahasa:** Indonesia. Label status mengikuti konvensi repo. Tidak ada credential/secret di dokumen ini.

## Ringkasan eksekusi

1. **Kampanye CLI resmi (TEST-A) 9 server Surabaya — VERIFIED-AUTO.** CLI resmi 1.2.0.84 (sha256 31f1124c…453c051) dari `speedtest-cli_official/`, namespace terisolasi (`unshare` + bind-mount mockhosts), non-publishing (`persisted=false` di semua run), `server.ip=45.126.249.250` di semua run (bukti hosts-redirect). 9/9 exit 0; DL 455–497 Mbps; ping 59–64 ms (konsisten kampanye 24 Nov). Bukti sisi VPS-1: PID daemon 744 tidak berubah (A1), delta eth0 rx +3,08 GB / tx +8,38 GB, `metrics.jsonl` tanpa error. Server 72945 (BLiP) dikecualikan (host tidak resolve — sama dengan 24 Nov). Temuan packetLoss UDP: artefak jeda pendek (V-1) pada 66281/68214 (re-test terisolasi → 0,49%/0,38%); 73025 fluktuatif intermiten (16,5% → 30,3% → 0,39%) dengan DL/ping konsisten dan sisi server bersih — dicatat jujur, bukan kegagalan server.
2. **Controller VPS-0 LIVE — VERIFIED-AUTO.** Melanjutkan deploy yang terputus: investigasi via audit trail uaeg menunjukkan installer V7B sebelumnya gagal (INSTALL_FAILED → rollback otomatis) dengan akar masalah berlapis: (a) kunci LE tak terbaca user daemon; (b) fundamental — daemon beta.3 mem-fallback self-signed TLS bila tanpa pasangan sertifikat, sementara probe health installer `install-core.sh` hardcoded `http://127.0.0.1:8080/swarm/v1/health` → selalu gagal. Solusi kanonik sesuai tata bahasa properties: template + `OoklaServer.ssl.useLetsEncrypt = false` (plaintext) + `STS_ADVERTISE_ENDPOINT=http://speedtest.yapsidarussalam.or.id:8080`. Hasil: `STATUS=CONTROLLER_READY` exit 0; unit aktif (PID 15329); `/swarm/v1/health` = ok (lokal + eksternal 200); `/swarm/v1/discovery` 200 bertanda tangan (network_id `net-cab5e1b2`, locator_rev 2); admin `/swarm/v1/members` 200; consent durable node `n-878cd6ff…` dan identitas/state dipertahankan lintas rollback. Backup daemon lama tetap tersedia di `/root/legacy-speedtestserver-backup-20261206*` (opsi restore).
3. **Guest trust pin — VERIFIED-AUTO.** `TRUST_PUB` (secret binding additif via API, tanpa menyentuh zona/DNS) = kunci publik penandatangan controller `112e5f2e17b393beaacd38e577ca586a83a2073de9620a7caf742a0419e9f7fd`. Setelah refresh origin TTL: `/healthz` → `trust_pinned:true, cached:true, verified:true`; `/discovery` menyajikan dokumen discovery controller yang diverifikasi tanda tangan (dokumen di-refresh dan di-re-sign oleh controller, di-serve Guest).
4. **DNS Cloudflare — VERIFIED-AUTO (read-only, tidak diubah).** A `speedtest.lumajangnetworks.my.id` → 45.126.249.250, `proxied=false` (DNS-only), TTL 300 — sesuai invariant §3.1.
5. **VPS-1 — read-only terjaga.** Nol modifikasi; hanya observasi + sesi uji jendela pendek (semua jam mulai/selesai dicatat di evidence `campaign-final.log`).

## Verdict BETA_READY

| Gate (README) | Status |
|---|---|
| Release v1.4.0-beta.3 bertanda tangan dari commit main hijau | DONE (6 Des 14:57 UTC, commit `1c2020e`, CI `47663317254`) |
| VPS-0 controller LIVE dan terverifikasi | DONE (sesi ini; plaintext HTTP :8080) |
| VPS-1 read-only qualification | DONE (V7B) |
| Guest trust pin (operator-opsional) | DONE (sesi ini) |
| Kit handoff VPS-2 | LIVE (13 aset release + alur install README) |

**VPS-2 tetap TIDAK di-deploy oleh agent** — deploy adalah aksi operator tunggal (CONTRACT §0.4). Parameter handoff: `install-node.sh` @ tag beta.3, `STS_MASTER_API=http://speedtest.yapsidarussalam.or.id:8080`, `STS_TRUST_PUB=112e5f2e17b393beaacd38e577ca586a83a2073de9620a7caf742a0419e9f7fd`, ToS `tos-2026-11-29` via `--accept-terms`, disusul acceptance manual + soak 7 hari.

## Temuan produk (untuk rilis berikutnya)

1. **Probe installer vs mode TLS tidak konsisten** (P1): `install-core.sh` mem-probe plain HTTP selalu, sementara daemon default self-signed TLS bila tanpa pasangan sertifikat — pasangan installer+template bawaan tidak dapat lolos verifikasi health. Solusi saat ini: `OoklaServer.ssl.useLetsEncrypt = false` (plaintext) di properties. Perbaikan hulu: probe scheme-aware (deteksi TLS dari properties) atau template default plaintext; mode TLS custom + installer saat ini tidak kompatibel.
2. **Kunci LE ownership**: pasangan TLS custom harus terbaca oleh user sistem `speedtestserver` (kasus VPS-0: `root:speedtest 0640` gagal) — preflight installer hanya memeriksa keterbacaan root; pertimbangkan memvalidasi sebagai user daemon.
3. **Cleanup minor**: symlink wants menggantung tercipta ulang tiap rollback installer — installer sebaiknya membersihkannya sendiri saat rollback.

## Evidence

- Kampanye: `results-final/` + `results-pass1/` + `campaign-final.log` + `summary-table.txt` + `infra_check.txt` (arsip sesi, diserahkan ke operator via deliverable sandbox `download/campaign-evidence-2026-12-06/`).
- Audit uaeg VPS-0 (exec_logs id 212–228): backup+stop 14:59:55Z, install attempt 15:01:12Z (INSTALL_FAILED), remediasi sesi ini 19:39–19:45 UTC.
- Guest: `/healthz` + `/discovery` sebelum/sesudah pin (dicatat di `infra_check.txt`).
