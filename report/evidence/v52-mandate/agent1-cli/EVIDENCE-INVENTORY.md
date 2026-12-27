# V52 Agent 1 (CLI RE) — Evidence Inventory
Tanggal: 2026-12-27 · Vantage: sandbox egress via Cloudflare HKG (cf-ray ...-HKG)

## 1. Biner & hash (sha256)
| Item | Nilai | Pin | Status |
|---|---|---|---|
| Tarball CLI 1.2.0 x86_64 | 5690596c54ff9bed63fa3732f818a05dbc2db19ad36ed68f21ca5f64d5cfeeb7 | 5690596c… | VERIFIED |
| Biner CLI 1.2.0.84 (dalam tarball) | 31f1124c5ab8acdae6b9fe1741e704df420f9f2e7d429679fabe62075453c051 | 31f1124c… | VERIFIED |
| Biner CLI 1.3.0.102 (fresh download) | 84645c4e3daa44787ede1dc8225abcbbbc71b42703634a1dea3bf1bf1b63442f | 84645c4e… | VERIFIED |
| Tarball CLI 1.3.0 (fresh download) | e0ab79b62393c1d8950ac35cbf49385544b7bc515b6d2c354475dbccca055a7d | — | OBSERVED |
| OoklaServer-linux-x86_64 | f19e5ed240dc185bcaf6ca96e0fa40d5ee53e3a543f4c562082ac0d8d92f027a | f19e5ed2… | VERIFIED |
- `speedtest --version`: 1.2.0 → "Speedtest by Ookla 1.2.0.84 (ea6b6773cf)"; 1.3.0 → "Speedtest by Ookla 1.3.0.102 (bcc05cbb15)". VERIFIED
- CLI 1.2.0: ELF64 static non-PIE, stripped; CLI 1.3.0: ELF64 static-PIE, stripped; OoklaServer: static-pie, stripped. OBSERVED (file(1)).

## 2. Probe download CLI (https://install.speedtest.net/app/cli/...)
| Versi | HTTP | Catatan |
|---|---|---|
| 1.3.0 | 200 | Tarball gzip valid (1013225 B), diekstrak, hash biner cocok pin 84645c4e… |
| 1.3.1 | 403 | Body: S3 `AccessDenied` XML |
| 1.4.0 | 403 | idem |
| 1.5.0 | 403 | idem |
| 2.0.0 | 403 | idem |
→ 1.3.0.102 tetap versi terbaru yang dipublikasikan. Dari vantage ini 1.3.0 TIDAK 403 (sesi sebelumnya melaporkan 403 dari vantage mereka) — perbedaan vantage tercatat. OBSERVED
(Berkas: downloads/, 403 bodies disimpan di downloads/*.tgz — isi XML AccessDenied)

## 3. Artefak statis
- strings-1.2.0.txt / strings-1.3.0.txt (strings -t x -n 4)
- disasm-1.2.0.txt / disasm-1.3.0.txt (objdump -d penuh)
- STATIC-SWEEP-FINDINGS.md (temuan per kategori + offset)

## 4. Probe live
- live-probe/config_normal_ua.json, config_cli_ua.json (cli.speedtest.net/api/cli/config, 2 UA)
- live-probe/probe_*.json (5 varian UA)
- live-probe/legacy_servers_js.json (301) + legacy_servers_js_followed.json (engine=js, 200) + legacy_servers_ookla.json (engine=ookla, 200)
- live-probe/api_v2_servers.json (404) + v2_servers_search.json (404)
- Header HEAD config: 405; allow: OPTIONS, GET; server: cloudflare; x-ookla-version: 1.1.1.
