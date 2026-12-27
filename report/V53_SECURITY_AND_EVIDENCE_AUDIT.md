# V53 — Security & Evidence Audit (§16 mandat: higiene bukti + audit rahasia kategori-lengkap)

**Document ID:** SSC-V53-SECAUDIT · **Tanggal:** 2026-12-28 · **Mandat:** §16 (audit file bukti V52 + prosedur ke depan)
**Alat:** `tools/v53-secret-scan.py` (kategor-lengkap: JWT/bearer, license keys, private keys, auth headers, cookies, prefix kredensial operator, firebase/apikey) — kategori yang luput dari scan V52 kini tercakup. **Tidak ada nilai rahasia yang direproduksi di dokumen ini.**

## 1. Hasil audit penuh repo (working tree 995 file + history 50 commit)

| Kategori | Jumlah file | Penilaian | Tindakan |
|---|---|---|---|
| **Secret UAEG operator (aktif)** | **1** — `report/evidence/v45-xseries-runtime/lab-tools/v45_live_run.py` (baris 31) | **CRITICAL** — secret kunci VPS-1 "debian" `k-9906c5d6c249` (akses root via MCP) masih VALID (terverifikasi live 2026-12-28), ter-commit 2026-12-25, ada di **24 commit** public | **ROTASI WAJIB** (P0; prosedur di IMPLEMENTATION_PLAN); file disanitasi in-place; history TIDAK di-force-push (di luar wewenang + §16 larangan destruktif diam-diam) |
| `app.licenseKey` (platform Ookla ke CLI) | 14 (live-config captures v37→v52 + verbose log) | MODERATE — terdistribusi-by-design ke semua instalasi CLI (semi-public), bukan milik operator; tetap tidak pantas di bukti | disanitasi in-place (`[REDACTED:license_key]`) |
| clientAuth JWT (aud=ookla-server, TTL ±180 s) + hello-capture JWT sesi | ±10 file (config-sdk v52, hello-capture v47, verbose log v52, mock v24) | RENDAH sekarang — ephemeral & kadaluarsa; tetap pola buruk | disanitasi in-place (`[REDACTED:jwt]`) |
| `clientSecret` firebase/amplify di homepage html | 4 raw capture baru V53 (agent2) | PUBLIK-by-design (web client Ookla) | disanitasi pada kurasi (`[REDACTED:client_secret]`/`[REDACTED:firebase_apikey]`) |
| PEM "PRIVATE KEY" | 1 — `internal/admintask/admintask_test.go` | BENIGN — fixture uji `Redact()` (kode sanitasi milik repo) | tidak disentuh (dijelaskan) |
| GitHub PAT / Cloudflare keys / secret VPS-0/VPS-2 | **0** | dipastikan: pickaxe `github_pat_`/`cfk_`/`cfut_` nol nilai-nilai (satu file hanya menyebut NAMA pattern dalam teks audit); prefiks secret VPS-0/VPS-2: nol commit | tidak ada tindakan |

**Total sanitasi:** 26 file working-tree (manifest + sha256 ASLI per file tercatat di `report/evidence/v53-mandate/security/SANITIZATION_MANIFEST.json` — memenuhi §16 "preserve a clear record of sanitized artifacts and their original hashes" tanpa mempertahankan nilai rahasia). Rescan final: **NOL HIT** selain fixture uji yang dijelaskan.

## 2. Kasus yang disebut mandat §16: `v52-mandate/agent5-exp/cli_75239_verbose.log`

Terkonfirmasi: memuat `clientAuth` JWT (API token; expired — TTL platform ±180 s) + `app.licenseKey` (license material semi-public). Keduanya disanitasi in-place; sha256 asli di manifest. **Validitas saat ini: token sudah kadaluarsa; license key tidak dapat di-rotasi operator (milik Ookla) — risiko residual rendah**, kategori ditangkap scanner baru. Rekomendasi tetap: jangan simpan verbose/trace klien tanpa sanitasi (P0 SOP).

## 3. Git history (penilaian jujur)

- Paparan paling serius (secret UAEG VPS-1) ADA di history (24 commit) dan repo bersifat publik → rotasi = satu-satunya remediasi efektif; rewrite history TIDAK dilakukan (butuh force-push di luar wewenang PAT commit/merge/push main, dan §16 melarang destruktif diam-diam). Setelah rotasi, nilai historis di history menjadi tidak berbahaya (kredensial mati).
- Tidak ada kredensial Cloudflare/GitHub/PAT/uaeg-VPS0/VPS-2 di history (verified).

## 4. Aturan higiene ke depan (SOP, efektif V53)

1. Scanner + sanitizer = gerbang pre-push untuk SEMUA evidence baru (tools committed).
2. Capture verbose/trace/headers dari klien/platform → sanitasi otomatis (JWT, license, cookie, auth header) sebelum masuk repo.
3. Instrumen lab yang membutuhkan kredensial (mis. MCP) menarik kredensial dari ENV/secret-store, TIDAK hard-code di skrip (pelajaran v45_live_run.py).
4. Token aplikasi pihak Ookla yang ditemukan di artefak resmi (mis. bearer statis APK): disebut keberadaannya+offset, nilai tidak direproduksi; raw-strings besar TIDAK dikurasi (dicatat di inventaris).
5. Setiap laporan keamanan berikut menuntut: kategori scan, hit, tindakan, validitas — format dokumen ini.

## 5. Status G6 (keamanan/higiene/operasional)

- Audit: SELESAI (repo + history + evidence baru V53).
- Remediasi kritis (rotasi): MENUNGGU OPERATOR — G6 sign-off operator sebaiknya menunggu rotasi tereksekusi. Tidak ada kelemahan lain yang ditemukan pada jalur eksekusi V53 (MCP read-only; nol mutasi produksi; nol kredensial baru ter-commit).
