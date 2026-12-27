# IOS STATUS — Speedtest by Ookla (official iOS client)
V53-A3 · labels: OBSERVED / VERIFIED / INFERRED / NOT-TESTED / BLOCKED

## 1. App identity correction (OBSERVED)

- The task brief's App Store ID **id300459362 is the LEGACY listing ("Speedtest.net Mobile")** — it is no longer on
  sale: `https://itunes.apple.com/lookup?id=300459362&country=us` returns `resultCount: 0` (saved:
  `html/itunes_lookup.json`), and the page `https://apps.apple.com/us/app/speedtest-by-ookla/id300459362` returns
  HTTP 404 (with desktop UA; an iPhone UA gets a 301 to the `itms-appss://` deep-link scheme).
- The **current** listing is **id300704847**, page `https://apps.apple.com/us/app/speedtest/id300704847` (HTTP 200,
  final URL `…/speedtest-by-ookla/id300704847`; saved: `html/appstore_current.html`).

## 2. Current version metadata (OBSERVED via iTunes lookup API, saved `html/itunes_lookup2.json`)

| Field | Value |
|---|---|
| trackName | Speedtest by Ookla |
| **version** | **7.1.4** |
| currentVersionReleaseDate | 2026-12-08 |
| bundleId | `com.ookla.speedtest` (the brief's assumed *Android* package is in fact the **iOS** bundle id) |
| sellerName | Ookla |
| fileSizeBytes | 167,698,432 (~160 MB) |
| minimumOsVersion | 15.0 |
| genres | Utilities, Reference |
| releaseNotes (7.1.4) | generic: "…Bug fixes…" — no server/connection behavior mentions |

## 3. Release-notes review (server-selection / connection / VPN relevance) — OBSERVED

Full version history v6.2.0→v7.1.4 parsed from the App Store page JSON (`html/appstore_current.html`):

- **v7.0.0 (2026-04-01) — the only connection-behavior-relevant note (OBSERVED):**
  "We're **sunsetting our VPN feature** with this release to focus on our core testing and monitoring services. We
  thank our VPN users for their support and remind you that **older app versions will no longer support this
  feature**." → the built-in VPN was REMOVED and **disabled server-side even for older clients** — direct evidence
  of server-controllable feature gating in the official mobile stack (relevant to V53's server-controllability
  question).
- v7.0.3 (2026-05-20): Siri Shortcuts can **trigger a Speedtest without opening the app**; Downdetector top-4
  outages shown during tests.
- v7.0.4 (2026-06-22): Downdetector favorites.
- v7.1.0 (2026-09-09): "Enhancements and support for upcoming pro features"; more Siri phrases.
- v7.1.2 (2026-10-21): iPhone Duo support.
- v7.1.3 / v7.1.4: bug fixes only.
- **No release note in the entire 6.2.0→7.1.4 range mentions multi-server testing, multi-connection testing, or
  server-selection changes** (OBSERVED absence). App description mentions "global server network" and "Measure ping
  at 3 stages: idle, download, and upload" (loaded-latency — consistent with the Android SharedSuite stage model,
  INFERRED parity).

Official marketing page `https://www.speedtest.net/apps/ios` (HTTP 200, saved `html/speedtestnet_ios.html`):
"Our app will **choose a local server for you or let you choose where you want to test to**" — user-facing manual
server selection exists (OBSERVED); no multi-endpoint claim.

## 4. IPA ANALYSIS — BLOCKED from this environment (precise route documentation)

Status: **BLOCKED**. What was NOT attempted and why:

- Direct IPA download from Apple requires an **authenticated Apple ID session** with the app "purchased" (even for
  free apps) — the download endpoints (apps.apple.com → itms-services, or Apple Configurator 2 / iTunes on macOS
  using the account's purchase record) validate per-account entitlements. No Apple credentials exist in this
  sandbox and none were created; credential workarounds (developer-cert tricks, signing services, "IPA dump"
  repos) were **explicitly not attempted** as they are outside the legitimate-acquisition policy of this mission.
- Third-party "IPA mirror" sites (ipa4fun, ipa-ocean, etc.) host re-signed or cracked binaries — excluded by mission
  constraints (no patched binaries; not a legitimate mirror of the official artifact).
- Result: no iOS binary artifact was acquired; **native-engine strings analysis for iOS remains BLOCKED** (same status
  as V52, but now with the precise legitimate route documented).

**Legitimate route for a follow-up agent (operator-owned assets only):**
1. On a Mac operated by the project owner: sign in to the Mac App Store / Apple Configurator 2 with the owner's
   Apple ID (free Apple ID is sufficient; the app is free in US store, id300704847).
2. Apple Configurator 2 → Devices → Add → Apps → download without installing → yields the genuine `.ipa`
   (FairPlay-encrypted payload; static strings analysis of Mach-O binaries works on the encrypted file only
   partially — the un-encrypted framework binaries inside the IPA are strings-analyzable; class-dump/strings on
   dSYM-less Mach-O gives the same strings-level scope as this Android analysis).
3. Alternatively `ipatool`-class tooling with the operator's OWN Apple ID performs the same authenticated
   purchase-download (legitimate use of one's own account).
4. Record sha256 of the .ipa and the embedded `Speedtest.app/…` Mach-O files; expect the same `SharedSuite`-family
   engine vocabulary to appear in a `lib…sharedsuite`-style framework or in the app's Swift layer (INFERRED from
   the 7.1.x version parity with Android 7.1.6 and shared telemetry schemas).

## 5. iOS conclusions for V53

- Current official iOS version **7.1.4** (2026-12-08); version line 7.1.x matches Android 7.1.6 era → same
  generation ("mobile4"/7.x) and almost certainly the same SharedSuite engine family on iOS (INFERRED; NOT-TESTED).
- **VPN feature removed AND remotely disabled for older versions (OBSERVED v7.0.0 notes)** — a concrete precedent of
  server-side control over official mobile-client behavior (supports the "server-controllable connection behavior"
  hypothesis at app-feature level).
- No public evidence of multi-server measurement UI/feature in iOS release notes (OBSERVED absence) — but absence
  of notes is weak evidence; engine-level capability can only be settled by the blocked IPA analysis.
