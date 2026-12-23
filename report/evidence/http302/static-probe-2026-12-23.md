# HTTP302 — Bukti probe statis biner resmi (2026-12-23)

**Sesi:** riset forensik HTTP 302 (mandat operator 2026-12-23) · **Lingkungan:** sandbox eksekusi (Linux x86_64, kernel 5.10) · **Disiplin:** unduhan + sha256 + `strings`/`readelf`/`file` SAJA — **nol eksekusi biner resmi** (preseden V37 continuation-2; AUD-36/44 dipegang). Tidak ada kredensial/rahasia dalam berkas ini.

## 1. Perintah reproduksi (urutan penuh)

```bash
# 1) OoklaServer referensi ter-pin (salinan repo induk; aud43: byte-identik kanal resmi)
curl -sS -o OoklaServer-linux-x86_64 \
  https://raw.githubusercontent.com/smahud/SpeedtestServer/master/OoklaServer-linux-x86_64
sha256sum OoklaServer-linux-x86_64   # == f19e5ed2…

# 2) CLI 1.2.0 resmi (salinan repo induk == arsip kanal resmi)
curl -sS -o ookla-speedtest-1.2.0-linux-x86_64.tgz \
  https://raw.githubusercontent.com/smahud/SpeedtestServer/master/speedtest-cli_official/ookla-speedtest-1.2.0-linux-x86_64.tgz
sha256sum ookla-speedtest-1.2.0-linux-x86_64.tgz   # == 5690596c…
tar -xzf ookla-speedtest-1.2.0-linux-x86_64.tgz && sha256sum speedtest   # == 31f1124c…

# 3) CLI 1.3.0 resmi (kanal resmi, probe pasif)
curl -sS -o ookla-speedtest-1.3.0-linux-x86_64.tgz \
  https://install.speedtest.net/app/cli/ookla-speedtest-1.3.0-linux-x86_64.tgz
sha256sum ookla-speedtest-1.3.0-linux-x86_64.tgz   # == e0ab79b6…
tar -xzf ookla-speedtest-1.3.0-linux-x86_64.tgz && sha256sum speedtest   # == 84645c4e…

# 4) Dump statis (biner TIDAK pernah dijalankan)
strings -a OoklaServer-linux-x86_64 > ooklaserver.strings
strings -a speedtest                > cli120.strings   (1.2.0.84)
strings -a v13/speedtest            > cli130.strings   (1.3.0.102)
file …; readelf -h …; readelf -d …
```

## 2. Hasil verifikasi pin (semua COCOK dengan pin proyek)

| Artefak | sha256 | Ukuran (B) | `file` |
|---|---|---|---|
| OoklaServer `2.11.5.2` (`2026-06-04.1737.7d0993d`) | `f19e5ed240dc185bcaf6ca96e0fa40d5ee53e3a543f4c562082ac0d8d92f027a` | 15.550.832 | ELF 64-bit, static-pie, stripped |
| CLI `1.2.0.84` (`ea6b6773cf`) biner | `31f1124c5ab8acdae6b9fe1741e704df420f9f2e7d429679fabe62075453c051` | 2.613.400 | ELF 64-bit, statically linked, stripped (musl) |
| CLI 1.2.0 arsip tgz | `5690596c54ff9bed63fa3732f818a05dbc2db19ad36ed68f21ca5f64d5cfeeb7` | 1.106.829 | — |
| CLI `1.3.0.102` (`bcc05cbb15`) biner | `84645c4e3daa44787ede1dc8225abcbbbc71b42703634a1dea3bf1bf1b63442f` | 2.137.408 | ELF 64-bit, static-pie, stripped |
| CLI 1.3.0 arsip tgz | `e0ab79b62393c1d8950ac35cbf49385544b7bc515b6d2c354475dbccca055a7d` | 1.013.225 | — |

Probe pasif kanal: `install.speedtest.net` menyaji arsip 1.3.0 x86_64 HTTP 200 (digest == basis data URL 2026-12-22) — konsisten V37-11/V37-17 (1.3.0.102 masih terbaru; kanal byte-identik). Tidak ada klaim perilaku dari probe ini.

## 3. Manifest artefak sesi (dump lengkap disimpan di workspace sesi, tidak di-commit — disiplin ukuran)

```
f19e5ed240dc185bcaf6ca96e0fa40d5ee53e3a543f4c562082ac0d8d92f027a  OoklaServer-linux-x86_64
5690596c54ff9bed63fa3732f818a05dbc2db19ad36ed68f21ca5f64d5cfeeb7  ookla-speedtest-1.2.0-linux-x86_64.tgz
be69203659c53bd1eaba360e18a41ea764a624c2ee8087749f89e4f021f16f44  ooklaserver.strings
5ef3ba0de52f0d2b1981e776ff97c5f394c25d6c698f096039e64e3c79deb683  cli120.strings
e0ab79b62393c1d8950ac35cbf49385544b7bc515b6d2c354475dbccca055a7d  ookla-speedtest-1.3.0-linux-x86_64.tgz
84645c4e3daa44787ede1dc8225abcbbbc71b42703634a1dea3bf1bf1b63442f  v13/speedtest
4bf481ace8021a4db901cfed6781f0ca98f2adc549ef7fcbe799f4310f0e4355  cli130.strings
```

## 4. Temuan strings kunci (nomor baris = baris pada berkas dump §3)

### 4.1 CLI 1.2.0.84 (`cli120.strings`, 20.421 baris)

| Baris | String | Kelas/makna |
|---|---|---|
| 17445 | `Enable redirect follow` | kapabilitas follow-location stack HTTP (libcurl) |
| 18411 | `Number of redirects hit maximum amount` | batas redirect stack |
| 18531–18532 | `Clear auth, redirects to port from %u to %u` / `Clear auth, redirects scheme from %s to %s` | kebijakan auth saat redirect lintas-port/skema (libcurl) |
| 18533 | `Maximum (%ld) redirects followed` | batas redirect (libcurl) |
| 18830 | `Location:` | header redirect |
| 19750 | `mbed TLS 3.1.0` | stack TLS 1.2.0 |
| 16683 | `https://cli.speedtest.net/api/cli/config` | endpoint config live (milik Ookla) |
| 17147 | `http://www.speedtest.net/api/embed/api.php` | endpoint embed (milik Ookla) |
| 17148 | `app.saveTestResultUrl` | basis statis AUD-44 (publikasi default) |
| 17565 | `serverHTTPFallback` | field daftar-server milik Ookla (absen di config live) |
| 17155/17614–17736/17803/17889/17977/18063–18064 | RTTI `Ookla::{ServerSelection*,ConnectionResolver,ResolverCache,ResolvedAddresses,RoundRobin/SameServer/SingleServer/LookupConnectionStrategy}` + `connectionStrategies`, `connectionStrategies: invalid scope '`, `SameServerConnectionStrategy may only be used to reconnect` | mesin strategi klien (RE-1..RE-4 direproduksi) |

### 4.2 CLI 1.3.0.102 (`cli130.strings`, 16.384 baris)

| Baris | String |
|---|---|
| 13843 | `Enable redirect follow` |
| 14592 | `(in redirect)` |
| 14659 | `PGRS-REDIRECT` |
| 14744 | `Number of redirects hit maximum amount` |
| 15140 | `The redirect target URL could not be parsed: %s` |
| 15141 | `Maximum (%d) redirects followed` |
| 14694/14891/14926/15325 | `CURLOPT_PIPEWAIT`, `CURLOPT_SSLVERSION`, `CURLOPT_RESOLVE`, `CURLOPT_SOCKS5_AUTH` (libcurl definitif) |
| 15293–15294 | `Location:` / `Multiple Location headers` |
| 13281/13524–13525 | `https://cli.speedtest.net/api/cli/config`, `http://www.speedtest.net/api/embed/api.php`, `app.saveTestResultUrl` |
| 12243–12344 | set RTTI strategi/selection/resolver identik dengan 1.2.0.84 |

### 4.3 OoklaServer 2.11.5.2 (`ooklaserver.strings`, 73.225 baris)

| Baris | String | Makna |
|---|---|---|
| 50653–50671 | tabel frasa-alasan Poco berurutan: `Continue(100)`, `Switching Protocols(101)`, `Processing(102)`, `Created(201)`, `Accepted(202)`, `Non-Authoritative Information(203)`, `No Content(204)`, `Reset Content(205)`, `Partial Content(206)`, `Multi Status(207)`, `Already Reported(208)`, `IM Used(226)`, `Multiple Choices(300)`, `Moved Permanently(301)`, `See Other(303)`, `Not Modified(304)`, `Use Proxy(305)`, `Temporary Redirect(307)`, `Permanent Redirect(308)` — **tanpa frasa "Found" (302) berdiri-sendiri** | tidak ada jalur 302 yang teridentifikasi |
| seluruh dump | pencarian `^Found$`, `^302$`, `Moved Temporarily` = NEGATIF; "Found" hanya sebagai `Not Found` (50676) + pesan error regex/JSON (49613–49625, 50097) | idem |
| 50724–51004 | `N4Poco3Net{HTTPServer,HTTPServerRequest(Impl),HTTPServerResponse(Impl)}`, `N4Poco3Net9WebSocket`, `WebSocketImpl`, `Sec-WebSocket-*`, handshake WS | stack penyaji |
| 49025/49764 | `WebSocketLoggerContext`, `OoklaWebSocket` (RTTI aplikasi) | lapisan WS aplikasi |
| 50742/50804/50822/52061/52111/52395 | `N4Poco14URIRedirection`, `Unsupported HTTP redirect (protocol change)`, `Too many URI redirects`, `; redirected from ` | **klien HTTP Poco (outbound)** — bukan penyaji |
| 66870–66907 | `OSSL_HTTP_REQ_CTX_nbio/exchange`, `OSSL_HTTP_open/set1_request/get`, `redirection_ok`, `missing redirect location`, `redirection from https to http`, `redirection not enabled`, `too many redirections` | **OpenSSL OSSL_HTTP (outbound OCSP/CMP)** — bukan penyaji |
| 49366/49379 | `https://host-api.speedtest.net`, `https://results.speedtest.net/reports/server/` | endpoint keluar vendor (EXT-01..02) |
| 49841 | `…Multiple valid salt blocks found in binary - cannot safely determine which to use` | indikasi pelindung biner (membatasi RE dalam; konsisten U-01) |
| seluruh dump | `hostMatches` = NEGATIF; `(?i)handoff` = NEGATIF | tidak ada validasi Host ala 2.11.7 / mekanisme hand-off hulu di biner ter-pin |

## 5. Batas metode (jujur)

1. `strings` default minimum 4 karakter — frasa pendek (mis. `OK`, 200) tidak teramati (artefak metode, bukan bukti ketiadaan).
2. String literal dapat di-merge-ekor (tail-merging) kompiler — ketiadaan string mandiri `Found` bukan bukti mutlak ketiadaan pemetaan frasa; namun baterai diferensial (96+59 probe; matriks Host V25) tidak pernah mengamati respons 3xx dari biner ter-pin, sehingga vonis gabungan STATIC+DIFFERENTIAL tetap: tidak ada jalur emisi 302.
3. Biner terproteksi (indikasi §4.3 baris 49841) membatasi disassembly/statik lebih dalam (U-01 berlanjut).
4. Apakah aplikasi klien menyetel follow-location saat runtime TIDAK dapat ditentukan statis (UNKNOWN) — dan tidak relevan: jalur pengukuran tidak memakai HTTP (bukti wayar B1–B14), dan jalur config milik Ookla.
5. Biner 2.11.7 tidak tersedia sesi ini; status 307-nya tetap observasi produksi versi-qualified (U-17).

## 6. Pencarian riwayat git (pelengkap, 468 commit seluruh cabang)

`git log --all -S<term>`: `StatusFound` hanya `internal/control/v6_test.go:122` (uji-negatif probe anti-redirect F29); `writeRedirect307`/`writeEdgeRedirect307`/`EdgeHandoffURL` diperkenalkan 4c39e62/63e628a, dihapus 0bb590b; `SPEEDTESTSERVER_EDGE_URL` kini hanya penolak CONFIG_INVALID + tes; `StatusTemporaryRedirect`/`MovedTemporarily` = NOL; pesan commit "302" hanya substring waktu-log. **Tidak pernah ada mekanisme 302 di riwayat produk.**
