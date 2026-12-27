# V53 Evidence Inventory (kurasi bukti mandat V53)

**Tanggal:** 2026-12-28 · **Manifest hash:** MANIFEST.json (sha256 per file).
**Disiplin:** seluruh file dikurasi SETELAH `tools/v53-secret-scan.py` (kategorilengkap: JWT/bearer/license/private-key/auth-header/cookie/operator-prefix/firebase); nilai rahasia TIDAK direproduksi. Binari resmi (CLI 20 platform, MSI/APK) TIDAK dikurasi (sha256 di inventaris agent); raw-strings dex TIDAK dikurasi (mengandung token aplikasi bawaan — keberadaan+offset dicatat di laporan).

## Isi

| Path | Isi | Asal |
|---|---|---|
| `agent1-cli/` | inventaris kanal (129 URL), tabel artefak 12 platform, 20 sweep-answers, findings matriks lintas platform | Agent 1 (Task V53-A1) |
| `agent2-web/` | inventaris + fresh-diff findings (engine unchanged) + raw responses config-sdk/legacy/homepage (TER-SANITASI) | Agent 2 (Task V53-A2) |
| `agent3-mobile/` | inventaris kanal APK (12+ kanal), RE statis Android (SharedSuite), status iOS | Agent 3 (Task V53-A3) |
| `agent6-capacity/` | CAPACITY_AUDIT.md — 11 jawaban + knob-table + gap-table (file:line) | Agent 6 (Task V53-A6) |
| `lead-experiments/` | E-A/E-B2 (instrumen: lab_a_test.js, lab_b_dns.py, lab_b_test3.js, hosts override, log server), E-D/E-E (measurements.json per-IP), E-F (result klien ter-sanitasi + server_session_events.json), probe config CLI (ter-sanitasi), winconfig_response.xml, ooklaserver sha, headers (ter-sanitasi) | Lead (Technical Director) |
| `security/` | SECRET_SCAN_V53.json (kategorilengkap; prefix-only), SANITIZATION_MANIFEST.json (sha256 asli 26 file repo) | Lead §16 |
| `MANIFEST.json` | sha256 + size semua file kurasi | otomatis |

## Catatan sanitasi

- `cli_config_fresh.json`, agent2 raw config-sdk, homepage, headers: JWT/licenseKey/clientSecret/firebaseKey/cookies → `[REDACTED:*]` (asli di workspace sesi, tidak di-repo).
- `ef_session_result.json`: hasil ukur klien (tanpa kredensial; result GUID publik via URL hasil).
- Semua jalur eksekusi: MCP fleet = read-only; klien web resmi = browser stock; instrumen DNS/hosts = user-namespace nonpublishing.
