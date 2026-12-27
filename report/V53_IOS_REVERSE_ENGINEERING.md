# V53 — iOS Reverse Engineering (Agent 3b)

**Document ID:** SSC-V53-IOSRE · **Tanggal:** 2026-12-28 · **Mandat:** V53 §7 (C2, C3)
**Objek:** aplikasi iOS resmi "Speedtest by Ookla".

## 1. Status artefak: BLOCKED (dengan rute yang presisi)

- Listing aktif: `apps.apple.com` id **300704847** (listing lama id300459362 sudah dihapus — pencarian mengembalikan 0; koreksi atas asumsi umum nama paket). Versi terkini yang terbaca dari listing: **7.1.4** (2026-12-08).
- IPA TIDAK dapat diunduh tanpa Apple ID + pembelian/pull lewat Apple Configurator 2 / iTunes pada macOS milik operator — TIDAK ada kanal pihak ketiga yang sah dicoba lebih jauh dari listing (bypass kredensial tidak dilakukan, konsisten §C3).
- Rute pembukaan sah (untuk operator): (a) akun Apple milik operator + macOS + Apple Configurator 2 → IPA ter-tanda-tangan untuk akun tersebut; (b) analisis statis strings `libookla*`/engine bundle di dalam IPA dengan metodologi identik Android (strings + kategorisasi vocabulary multi-server/endpoint); (c) capture trafik aplikasi milik sendiri untuk kanal config (bukan MITM produksi).

## 2. Yang DAPAT disimpulkan hari ini (tanpa biner)

1. Versi 7.1.x era yang sama dengan Android 7.1.6 → **plausibilitas tinggi bahwa engine iOS sekeluarga "SharedSuite"** (HYPOTHESIS kuat; TIDAK diklaim VERIFIED — inferensi lintas rilis, bukan bukti biner).
2. Release note publik (listing, dibuka langsung): **v7.0.0 "sunsetting the VPN feature and remotely disabling it on older versions"** — OBSERVED publik. Preseden remote-gating platform pada klien Apple: feature flag dikendalikan server-side oleh Ookla. Relevan: menunjukkan pola kendali platform atas behavior klien mobile di KEDUA toko.
3. Tidak ada dokumentasi publik resmi yang menyebut multi-server/endpooint-delegation pada iOS — TIDAK ADA bukti permukaan G3 khusus iOS hari ini; pertanyaan tetap terbuka sampai artefak tersedia (UNKNOWN).

## 3. Desain eksperimen siap-pakai saat artefak tersedia (agar sesi berikut tidak berulang dari nol)

1. Ambil IPA (rute §1); ekstrak Payload/*.app; `strings -t x` atas semua binary native (Framework/`*.dylib`/engine lib) + sweep kategori yang sama dengan V53 Android (`connectionStrategies`, RTTI strategi, `numServers`/`firstServerIndex`/`reconnectionStrategy`, scope, `resolveEndpoint*`, `serverFallback`, url2/url3/host2, HI/HELLO/…/protocol set, endpoint config: `sdk-api-router`/`api/cli/config`/`speedtestcustom`).
2. Bandingkan ABI/kekosakataan vs `libandroidsharedsuite.so` v7.1.6 dan `libooklasuite.dll` desktop → tabel paritas engine mobile.
3. Capture kanal config aplikasi milik operator (device lab, nonpublishing) → jawab "apakah payload config live mengirim connectionStrategies" untuk iOS.
4. Semua batas §C3: tanpa jailbreak, tanpa patch, tanpa biner termodifikasi sebagai bukti.

## 4. Vonis iOS (batas vonis V53 dijaga jujur)

**UNKNOWN/BLOCKED** — tidak ada klaim perilaku multi-endpoint iOS dibuat V53. Yang tercatat: versi terkini, rute akuisisi sah lengkap, preseden remote-gating platform (v7.0.0), dan protokol analisis siap pakai. iOS TIDAK mengubah vonis G3 pada kedua arah (tidak ada bukti mekanisme baru; tidak ada bukti ketiadaannya).
