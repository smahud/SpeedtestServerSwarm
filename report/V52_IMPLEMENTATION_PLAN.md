# V52 — Implementation Plan (pekerjaan konkret yang layak sekarang, berurutan nilai, tanpa overengineering)

**Document ID:** SSC-V52-IMPLPLAN · **Tanggal:** 2026-12-27/28 · **Mandat:** V52 §12 P0–P3, §17 PHASE 7–8 (pra-syarat)
**Prinsip prioritas mandat §12:** jangan habiskan waktu untuk refactoring kosmetik; kerjakan yang mendekatkan proyek ke target atau kejujuran bukti.

## P0 — Watch-cycle otomatis (instrumentasi; nilai tertinggi, biaya kecil)

Satu-satunya jalur sah menuju distribusi penuh yang tersisa adalah perubahan di sisi platform/klien. Otomasi ini mengubah "tunggu" menjadi "deteksi hari-rilis".

1. **Skrip `tools/v52-watch.sh`** (jadwalkan mingguan; hasil ke `report/evidence/v52-watch/<date>/`):
   - `curl` `https://cli.speedtest.net/api/cli/config` (UA `speedtest-cli/1.3.0.102`) → diff terhadap pin; ALARM bila muncul: `connectionStrategies|connectionStrategy|serverCount|firstServerIndex|reconnectionStrategy|serverHTTPFallback|addressLimit|dialCandidates|maxAddresses|message.priority=fatal|suite.testStage.download` (apa pun kunci http-download stage).
   - Probe kanal artefak `install.speedtest.net/app/cli/ookla-speedtest-<v>-linux-x86_64.tgz` untuk v ∈ {1.3.0.102,1.3.1,1.4.0,2.0.0,3.6.0} + halaman `/apps/cli` → catat status; ALARM bila versi baru muncul.
   - `curl https://www.speedtest.net/` → ambil hash bundle; bila berubah: unduh, grep `speedtestJsEngine` version+commit, `upload.connectionStrategies`, `clientAuth`, `getResponseHeader`; ALARM bila commit ≠ `b6ba2b05` ATAU muncul strategi upload.
   - Probe `www.speedtest.net/api/js/config-sdk?engine=js&limit=10` → verifikasi 13 field; ALARM bila field baru (url2/url3/ipv6/alternate/endpoint).
   - Probe `OoklaServer` stable channel (`install.speedtest.net/ooklaserver/stable/OoklaServer-linux-x86_64-static-musl.tgz`) → sha256 vs pin `ce180aa3…`; ALARM bila berubah.
   - Probe capa dua node produksi: `/capabilities` + `/hello?guid=<uuid>` → bandingkan byte-identical (regresi paritas).
2. **Prosedur hari-rilis** (siap pakai, merujuk instrumen V47 `report/evidence/v47-re-hello-differential/lab-tools/`): jalankan hello-differential + dial-path capture terhadap binary baru SEBELUM perubahan lain.

## P1 — Paritas daemon: verifikasi item koreksi lab V52 (audit kecil, bukan refactor)

Cek terhadap sumber daemon (internal/native), item demi item dari koreksi katalog; perbaiki bila melebihi:

| Item | Ekspektasi reference | Tindakan |
|---|---|---|
| HSTS | TIDAK PERNAH dikirim reference | pastikan daemon tidak mengirim (koreksi docs/parity yang menyebut sebaliknya) |
| Minimal-500 | 57B tanpa `Date`, dipicu **missing User-Agent** (bukan missing Host) | samakan; tambahkan uji |
| UA-filter 500 | 94B dengan `Date` untuk UA blokir (curl, Go-http-client) bila knob aktif | samakan bentuk |
| `host.id` knob | `SERVERID` mengikuti `OoklaServer.host.id` (client-visible) | tambahkan property `OoklaServer.host.id` di daemon + tes paritas |
| `INITPLOSS` gate | tanpa session → `ERROR`; dengan session → `OK` (args bebas) | verifikasi (dipercaya sudah sesuai NGP-09/X17) |
| `PLOSS` micro-shape | session tanpa INITPLOSS → `PLOSS 0\n` (8B) | verifikasi |
| `DOWNLOAD` unparsable | `-1/abc/overflow` → stream ∞ (bare `DOWNLOAD` → ERROR) | verifikasi; koreksi dokumen parity baris-30 |
| `crossdomain.xml` `to-ports` | mengikuti `httpPorts` | verifikasi |
| WS frameSizeLimit | >5MiB → RESET | verifikasi |
| `/hello` validasi guid | invalid → 400 body kosong | TER-VERIFIKASI paritas via spot-check node (tetap tambahkan uji unit) |
| `denyInvalid` | no-effect pada shape diprobe | tidak ada tindakan (deviasi V47-Q3 tetap (a)) |
| "307 host-redirect" | BUKAN perilaku reference | hapus referensi parity historis dari dokumen aktif (catatan koreksi) |

## P2 — Web-lane parity checklist (kecil)

Verifikasi daemon melayani: `/hello` regex case-insensitive; `/upload-stats` NDJSON `{"b","e","i","t"}`; `pong\n` pada `/ping?nocache=`; CORS refleksi `Origin` + `Vary: Origin`; CSP/crossdomain dari allowedDomains; jalur `/ws`,`/ws/download`,`/ws/upload`,`/ws/latency` (101; path lain 404; handshake tanpa UA → close).

## P3 — Keputusan operator yang menunggu (bukan pekerjaan agent; antrean P lama tetap)

- **P1 (AUD-44 ratifikasi)**, **P4 (definisi G1 nonpublishing)**, **P5/D3 (multi-A registrasi)**, **P8 (RC beta.9)**, **P9 (G6 sign-off)**, **G3 formal disposition (klausul V30)** — status tidak berubah oleh V52; temuan V52 (H52-01/02/03/05) justru MEMPERKUAT dasar keputusan G3-disposition: kombinasi penuh tetap tertutup untuk klien ter-pin.
- Keputusan baru yang direkomendasikan untuk masuk antrean: **(a) adopsi watch-cycle P0 sebagai prosedur resmi; (b) keputusan tindak lanjut H52-10** (multi-registrasi satu-metro untuk jalur DL-web — eksplisit bahwa ini BUKAN pemenuhan §0.7/§1.1 dan hanya relevan bila operator menghendaki bukti kelas-D PASS_REAL).

## P4 — Yang TIDAK dikerjakan (disiplin §12)

- Tidak ada implementasi SAED/delegasi/delegation-token (gerbang protokol belum lolos).
- Tidak ada relay/distributor apa pun (CONFIG_INVALID tetap).
- Tidak ada fitur dashboard/SPA baru; tidak ada perubahan evaluator/ambang/dokumen LOCKED.
- Tidak ada pekerjaan spekulatif pada klien mobile/desktop sampai ada kanal artefak sah.

## P5 — Acceptance criteria pekerjaan

- P0: skrip berjalan end-to-end dari repo; output ber-diff; CI hijau pada SHA terpush; satu siklus manual dicatat sebagai contoh.
- P1/P2: setiap item = uji (atau catatan "sudah paritas, bukti: <file>"); race+unit hijau; koreksi dokumen parity ter-commit.
- Semua commit: pesan jelas + rujukan dokumen V52; evidence masuk `report/evidence/v52-mandate/` (bukan hanya pesan commit — CONTRACT §0.5).
