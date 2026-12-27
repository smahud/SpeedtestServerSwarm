# EVIDENCE INVENTORY — V53-A1 (CLI Reverse Engineering, cross-platform)

**Task:** V53-A1 · Ookla Speedtest CLI cross-platform channel probe + static RE
**Date of probes:** 2026-12-27, ~21:06–21:15 UTC (fresh channel evidence; V52 last probed the linux-x86_64 pattern on 2026-12-27)
**Mode:** RESEARCH ONLY. No files under `/home/z/my-project/repo` were touched; nothing committed; NO speedtest measurement was run (no binary executed except none — all findings are static; `--version` runs were not needed since version strings were extracted statically).
**Channel:** `https://install.speedtest.net/app/cli/ookla-speedtest-<ver>-<platform>.<ext>` (S3-backed)
**UA used:** `Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36`
**Scripts:** `probe/matrix-probe.sh` (round 1), `probe/matrix-probe-round2.sh` (round 2, names discovered from official page), `probe/sweep.sh`, `probe/diffnew.sh`

---

## 1. Probe summary

- **129 URLs probed total** = 21 platform name patterns × 6 versions (1.2.0, 1.3.0, 1.3.1, 1.4.0, 2.0.0, 3.6.0) + 3 extra probes (channel directory listing, S3 root, official page).
- **20 artifact downloads (HTTP 200)** + 1 official-page fetch (200) + **108 × HTTP 403** (S3 `AccessDenied` XML — pattern: object unpublished/absent).
- **No directory listing** on the channel: `https://install.speedtest.net/app/cli/` → 403 (263-byte XML), same for `https://install.speedtest.net/`.
- **Newer versions:** `1.3.1`, `1.4.0`, `2.0.0`, `3.6.0` → **403 on ALL 21 platform patterns** (84 probes). **1.3.0 remains the newest published CLI on install.speedtest.net as of 2026-12-27.**
- Platform name patterns that **exist** (HTTP 200): `linux-x86_64.tgz`, `linux-aarch64.tgz`, `linux-armel.tgz`, `linux-armhf.tgz`, `linux-i386.tgz`, `win64.zip`, `macosx-universal.tgz`, `freebsd13-x86_64.pkg`, `freebsd14-x86_64.pkg`, `freebsd14-arm64.pkg`, `freebsd15-x86_64.pkg`, `freebsd15-arm64.pkg`.
  - 1.2.0 exists on 8 of these (no freebsd14/15 builds for 1.2.0); 1.3.0 exists on all 12.
- Platform name patterns that do **NOT** exist (403 for every version): `linux-arm64` (the aarch64 build is named `linux-aarch64`), `win32.zip`, `macos.pkg`, `macos-x86_64.pkg`, `macos-universal.pkg`, `macos-arm64.pkg`, `macos.tgz`, `macos-universal.tgz`, `macos-arm64.tgz`.
  - **Correction to the V53 task assumption:** the macOS artifact is a plain **`.tgz` named `macosx-universal.tgz`** containing a Mach-O universal binary (x86_64 + arm64). It is NOT a `.pkg`/XAR — so no XAR/bsdtar/xarfile tooling was needed (`xar`, `bsdtar`, `7z` are all absent in this sandbox; `tar` handles every artifact type we found).
- 403 body sample (identical shape for all 108): `<?xml version="1.0" encoding="UTF-8"?><Error><Code>AccessDenied</Code><Message>Access Denied</Message>...` (kept at `probe/bodies/`).

### Official page evidence
- `https://www.speedtest.net/apps/cli` (browser UA) → **200**, 76,577 bytes, saved to `probe/speedtest-apps-cli.html`.
- Page links exactly the 12 existing 1.3.0 artifacts (incl. a shell snippet `ookla-speedtest-1.3.0-freebsd$(freebsd-version | cut -d- -f1 | sed -e s/amd64/x86_64/).pkg` constructing the FreeBSD names). Page still presents **1.3.0** as current — confirms channel freshness.

### Fresh-channel observations
- `ookla-speedtest-1.3.0-win64.zip` internal member timestamps: **2026-12-08 18:30** (recent rebuild), vs 1.2.0-win64.zip = 2022-07-28.
- FreeBSD pkg `+MANIFEST` gives canonical versions/build-hashes: 1.3.0 = `1.3.0.102-1.bcc05cbb15`; 1.2.0 = `1.2.0.84-1.ea6b6773cf`.

---

## 2. Downloaded artifacts (all HTTP 200)

All bodies verified by sha256; archive members extracted to `extracted/`. Full table below; also machine-readable at `probe/matrix.tsv` and `probe/artifact-table.md`.

**Binary cross-check vs V52 (VERIFIED):** extracted linux-x86_64 binaries have sha256 `31f1124c5ab8acdae6b9fe1741e704df420f9f2e7d429679fabe62075453c051` (1.2.0) and `84645c4e3daa44787ede1dc8225abcbbbc71b42703634a1dea3bf1bf1b63442f` (1.3.0) — exact match with V52's recorded values.

### Archive contents (identical structure per artifact family)
- All `.tgz` (linux + macosx): `speedtest` (binary) + `speedtest.md` (changelog) + `speedtest.5` (man page).
- `win64.zip`: `speedtest.exe` + `speedtest.md`.
- FreeBSD `.pkg`: XZ-compressed tar (pkg(8) layout): `+COMPACT_MANIFEST`, `+MANIFEST`, `/usr/local/bin/speedtest`, `/usr/share/man/man5/speedtest.5`.
- Changelog + man page are byte-identical across all platforms per version: 1.2.0 `speedtest.md` sha256 `c3b75fa0…`, `speedtest.5` `2ba89162…`; 1.3.0 `speedtest.md` `0fb96a35…`, `speedtest.5` `28801f85…`. Changelog notes are therefore **platform-independent** (no per-platform release notes except: "1.3.0 — macOS: Added native Apple networking socket implementation"; "Fixed test failures and server lookup errors when DNS doesn't respond to IPv6 (AAAA) queries").

| Artifact | Status | Size (B) | sha256 | Type |
|---|---|---|---|---|
| ookla-speedtest-1.2.0-freebsd13-x86_64.pkg | 200 | 638832 | `23b20119066df5b08c4f3a8920334ccaab0783780f9b2494629394d1ef33e6f8` | XZ compressed data, checksum CRC64 |
| ookla-speedtest-1.2.0-linux-aarch64.tgz | 200 | 1082287 | `3953d231da3783e2bf8904b6dd72767c5c6e533e163d3742fd0437affa431bd3` | gzip compressed data, max compression, from Unix, original s |
| ookla-speedtest-1.2.0-linux-armel.tgz | 200 | 1040553 | `629a455a2879224bd0dbd4b36d8c721dda540717937e4660b4d2c966029466bf` | gzip compressed data, max compression, from Unix, original s |
| ookla-speedtest-1.2.0-linux-armhf.tgz | 200 | 1039260 | `e45fcdebbd8a185553535533dd032d6b10bc8c64eee4139b1147b9c09835d08d` | gzip compressed data, max compression, from Unix, original s |
| ookla-speedtest-1.2.0-linux-i386.tgz | 200 | 1191626 | `9ff7e18dbae7ee0e03c66108445a2fb6ceea6c86f66482e1392f55881b772fe8` | gzip compressed data, max compression, from Unix, original s |
| ookla-speedtest-1.2.0-linux-x86_64.tgz | 200 | 1106829 | `5690596c54ff9bed63fa3732f818a05dbc2db19ad36ed68f21ca5f64d5cfeeb7` | gzip compressed data, max compression, from Unix, original s |
| ookla-speedtest-1.2.0-macosx-universal.tgz | 200 | 1074443 | `c9f8192149ebc88f8699998cecab1ce144144045907ece6f53cf50877f4de66f` | gzip compressed data, max compression, from Unix, original s |
| ookla-speedtest-1.2.0-win64.zip | 200 | 974003 | `13e3d888b845d301a556419e31f14ab9bff57e3f06089ef2fd3bdc9ba6841efa` | Zip archive data, made by v2.0, extract using at least v2.0, |
| ookla-speedtest-1.3.0-freebsd13-x86_64.pkg | 200 | 643584 | `2254c3596942155f6eda5c2ec4a060fef6a91ae0749e032c8acee94e149cef6c` | XZ compressed data, checksum CRC64 |
| ookla-speedtest-1.3.0-freebsd14-arm64.pkg | 200 | 598360 | `b3ca36ac30cb3d476bf0e330f931bde7e8c7f8880088eadacdbf97e09e7767ce` | XZ compressed data, checksum CRC64 |
| ookla-speedtest-1.3.0-freebsd14-x86_64.pkg | 200 | 644344 | `b63750582678543dce497dfb9a32df03076f4b43785886d90e4b385e990bf226` | XZ compressed data, checksum CRC64 |
| ookla-speedtest-1.3.0-freebsd15-arm64.pkg | 200 | 597596 | `b870220071ebf6758810fdbc34c47c30f3fe344b0f2b64813cd70b1ea5df22f8` | XZ compressed data, checksum CRC64 |
| ookla-speedtest-1.3.0-freebsd15-x86_64.pkg | 200 | 616236 | `1980e1b5f4d7e8bdfffe30c09a28cbffe688db653d97d871d10d41d4d6442efb` | XZ compressed data, checksum CRC64 |
| ookla-speedtest-1.3.0-linux-aarch64.tgz | 200 | 1031946 | `ef97c6f3c3717744e71ea986452599251c2f66105b84186fe7a364ebcb2279a6` | gzip compressed data, from Unix, original size modulo 2^32 2 |
| ookla-speedtest-1.3.0-linux-armel.tgz | 200 | 958400 | `674354a1a2dbb52a5d4d91391307ab03a4956ba1b7cb8bd822631ae228b8d364` | gzip compressed data, from Unix, original size modulo 2^32 2 |
| ookla-speedtest-1.3.0-linux-armhf.tgz | 200 | 955646 | `bc184230c0597b5c6c29c92d8087f517064697ee002d529143d6a65ed6fb373c` | gzip compressed data, from Unix, original size modulo 2^32 1 |
| ookla-speedtest-1.3.0-linux-i386.tgz | 200 | 1029122 | `97356b34b36f81a0bb943c199c138dc58f7b030dc7c5d0251ef7ef44c1e4b1a7` | gzip compressed data, from Unix, original size modulo 2^32 2 |
| ookla-speedtest-1.3.0-linux-x86_64.tgz | 200 | 1013225 | `e0ab79b62393c1d8950ac35cbf49385544b7bc515b6d2c354475dbccca055a7d` | gzip compressed data, from Unix, original size modulo 2^32 2 |
| ookla-speedtest-1.3.0-macosx-universal.tgz | 200 | 882760 | `e2ee51b79a87c7bea0ea2e601b262aa258dcc73cae984902d03b03bc2136637d` | gzip compressed data, from Unix, original size modulo 2^32 1 |
| ookla-speedtest-1.3.0-win64.zip | 200 | 1158798 | `6607af8f02d293e735b96d0eb25275f990bd28e8a847a3719d72decc9bf8f10f` | Zip archive data, made by v2.0, extract using at least v2.0, |

---

## 3. Full probe matrix (every URL + status)

| URL | Status | Size | Content-Type |
|---|---|---|---|
| https://install.speedtest.net/app/cli/ookla-speedtest-1.2.0-linux-x86_64.tgz | 200 | 1106829 | application/x-tar |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.2.0-linux-aarch64.tgz | 200 | 1082287 | application/x-tar |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.2.0-linux-arm64.tgz | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.2.0-win64.zip | 200 | 974003 | application/x-zip-compressed |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.2.0-win32.zip | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.2.0-macos.pkg | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.2.0-macos-x86_64.pkg | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.2.0-macos-universal.pkg | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.2.0-macos-arm64.pkg | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.3.0-linux-x86_64.tgz | 200 | 1013225 | application/x-tar |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.3.0-linux-aarch64.tgz | 200 | 1031946 | application/x-tar |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.3.0-linux-arm64.tgz | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.3.0-win64.zip | 200 | 1158798 | application/x-zip-compressed |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.3.0-win32.zip | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.3.0-macos.pkg | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.3.0-macos-x86_64.pkg | 403 | 263 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.3.0-macos-universal.pkg | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.3.0-macos-arm64.pkg | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.3.1-linux-x86_64.tgz | 403 | 263 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.3.1-linux-aarch64.tgz | 403 | 263 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.3.1-linux-arm64.tgz | 403 | 263 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.3.1-win64.zip | 403 | 263 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.3.1-win32.zip | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.3.1-macos.pkg | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.3.1-macos-x86_64.pkg | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.3.1-macos-universal.pkg | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.3.1-macos-arm64.pkg | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.4.0-linux-x86_64.tgz | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.4.0-linux-aarch64.tgz | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.4.0-linux-arm64.tgz | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.4.0-win64.zip | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.4.0-win32.zip | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.4.0-macos.pkg | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.4.0-macos-x86_64.pkg | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.4.0-macos-universal.pkg | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.4.0-macos-arm64.pkg | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-2.0.0-linux-x86_64.tgz | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-2.0.0-linux-aarch64.tgz | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-2.0.0-linux-arm64.tgz | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-2.0.0-win64.zip | 403 | 263 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-2.0.0-win32.zip | 403 | 263 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-2.0.0-macos.pkg | 403 | 263 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-2.0.0-macos-x86_64.pkg | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-2.0.0-macos-universal.pkg | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-2.0.0-macos-arm64.pkg | 403 | 263 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-3.6.0-linux-x86_64.tgz | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-3.6.0-linux-aarch64.tgz | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-3.6.0-linux-arm64.tgz | 403 | 263 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-3.6.0-win64.zip | 403 | 263 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-3.6.0-win32.zip | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-3.6.0-macos.pkg | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-3.6.0-macos-x86_64.pkg | 403 | 263 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-3.6.0-macos-universal.pkg | 403 | 263 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-3.6.0-macos-arm64.pkg | 403 | 243 | application/xml |
| https://www.speedtest.net/apps/cli | 200 | 76577 | text/html; charset=utf-8 |
| https://install.speedtest.net/app/cli/ | 403 | 263 | application/xml |
| https://install.speedtest.net/ | 403 | 263 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.2.0-macosx-universal.tgz | 200 | 1074443 | application/x-tar |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.2.0-macos.tgz | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.2.0-macos-universal.tgz | 403 | 263 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.2.0-macos-arm64.tgz | 403 | 263 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.2.0-freebsd13-x86_64.pkg | 200 | 638832 | binary/octet-stream |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.2.0-freebsd14-x86_64.pkg | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.2.0-freebsd14-arm64.pkg | 403 | 263 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.2.0-freebsd15-x86_64.pkg | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.2.0-freebsd15-arm64.pkg | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.2.0-linux-armel.tgz | 200 | 1040553 | application/x-tar |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.2.0-linux-armhf.tgz | 200 | 1039260 | application/x-tar |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.2.0-linux-i386.tgz | 200 | 1191626 | application/x-tar |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.3.0-macosx-universal.tgz | 200 | 882760 | application/x-tar |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.3.0-macos.tgz | 403 | 263 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.3.0-macos-universal.tgz | 403 | 263 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.3.0-macos-arm64.tgz | 403 | 263 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.3.0-freebsd13-x86_64.pkg | 200 | 643584 | binary/octet-stream |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.3.0-freebsd14-x86_64.pkg | 200 | 644344 | binary/octet-stream |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.3.0-freebsd14-arm64.pkg | 200 | 598360 | binary/octet-stream |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.3.0-freebsd15-x86_64.pkg | 200 | 616236 | binary/octet-stream |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.3.0-freebsd15-arm64.pkg | 200 | 597596 | binary/octet-stream |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.3.0-linux-armel.tgz | 200 | 958400 | application/x-tar |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.3.0-linux-armhf.tgz | 200 | 955646 | application/x-tar |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.3.0-linux-i386.tgz | 200 | 1029122 | application/x-tar |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.3.1-macosx-universal.tgz | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.3.1-macos.tgz | 403 | 263 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.3.1-macos-universal.tgz | 403 | 263 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.3.1-macos-arm64.tgz | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.3.1-freebsd13-x86_64.pkg | 403 | 263 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.3.1-freebsd14-x86_64.pkg | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.3.1-freebsd14-arm64.pkg | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.3.1-freebsd15-x86_64.pkg | 403 | 263 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.3.1-freebsd15-arm64.pkg | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.3.1-linux-armel.tgz | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.3.1-linux-armhf.tgz | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.3.1-linux-i386.tgz | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.4.0-macosx-universal.tgz | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.4.0-macos.tgz | 403 | 263 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.4.0-macos-universal.tgz | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.4.0-macos-arm64.tgz | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.4.0-freebsd13-x86_64.pkg | 403 | 263 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.4.0-freebsd14-x86_64.pkg | 403 | 263 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.4.0-freebsd14-arm64.pkg | 403 | 263 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.4.0-freebsd15-x86_64.pkg | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.4.0-freebsd15-arm64.pkg | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.4.0-linux-armel.tgz | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.4.0-linux-armhf.tgz | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-1.4.0-linux-i386.tgz | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-2.0.0-macosx-universal.tgz | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-2.0.0-macos.tgz | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-2.0.0-macos-universal.tgz | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-2.0.0-macos-arm64.tgz | 403 | 263 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-2.0.0-freebsd13-x86_64.pkg | 403 | 263 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-2.0.0-freebsd14-x86_64.pkg | 403 | 263 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-2.0.0-freebsd14-arm64.pkg | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-2.0.0-freebsd15-x86_64.pkg | 403 | 263 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-2.0.0-freebsd15-arm64.pkg | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-2.0.0-linux-armel.tgz | 403 | 263 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-2.0.0-linux-armhf.tgz | 403 | 263 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-2.0.0-linux-i386.tgz | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-3.6.0-macosx-universal.tgz | 403 | 263 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-3.6.0-macos.tgz | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-3.6.0-macos-universal.tgz | 403 | 263 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-3.6.0-macos-arm64.tgz | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-3.6.0-freebsd13-x86_64.pkg | 403 | 263 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-3.6.0-freebsd14-x86_64.pkg | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-3.6.0-freebsd14-arm64.pkg | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-3.6.0-freebsd15-x86_64.pkg | 403 | 263 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-3.6.0-freebsd15-arm64.pkg | 403 | 263 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-3.6.0-linux-armel.tgz | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-3.6.0-linux-armhf.tgz | 403 | 243 | application/xml |
| https://install.speedtest.net/app/cli/ookla-speedtest-3.6.0-linux-i386.tgz | 403 | 243 | application/xml |

---

## 4. Raw evidence files (kept in this work dir)

- `probe/matrix.tsv` — all 129 probes with status/size/content-type/final URL/time.
- `probe/matrix-probe.sh`, `probe/matrix-probe-round2.sh` — probe scripts (resumable).
- `probe/speedtest-apps-cli.html` — official CLI page HTML.
- `probe/dirprobe-*.html` — 403 directory-listing bodies.
- `probe/bodies/*.body` — one body per non-200 URL (AccessDenied XML).
- `downloads/` — the 20 artifacts (kept).
- `extracted/` — extracted archive members.
- `sweeps/strings-<ver>-<platform>.txt` — `strings -t x -n 4` output for all 20 binaries (raw evidence).
- `sweeps/answers-<ver>-<platform>.txt` — pattern-battery answers per binary (groups a–f).
- `sweeps/new-vs-baseline-<label>.txt` — unique-string diffs vs same-version linux-x86_64 (18 files).
- `probe/sweep.sh`, `probe/diffnew.sh` — sweep/diff scripts.
- `probe/key-offsets-*.txt` — per-platform key-offset tables (regenerable via the documented one-liners).
