# V53 — Experiment Results (hasil eksperimen; record per eksperimen)

**Document ID:** SSC-V53-EXPRESULTS · **Tanggal:** 2026-12-28
**Semua bukti mentah + instrumen:** [evidence/v53-mandate/lead-experiments/](evidence/v53-mandate/lead-experiments/) + [agent1](evidence/v53-mandate/agent1-cli/) + [agent2](evidence/v53-mandate/agent2-web/) + [agent3](evidence/v53-mandate/agent3-mobile/).

## E-A — Browser multi-A spreading (H53-01; pasangan v2 ter-arsip 2026-12-28, audit independen)

- **Pertanyaan:** Apakah lapisan browser klien web resmi menyebarkan koneksi paralel lintas ≥2 A record dari satu hostname?
- **Mengapa mungkin berhasil:** engine web membuka hingga 24 koneksi XHR paralel; browser resolver mengembalikan daftar lengkap alamat (berbeda dari CLI yang pin-first terverifikasi).
- **Topologi lab:** Chromium 161 (playwright headless-shell, stock flags), user-namespace hosts-override (preseden V9/S-series), dua lab-server HTTP di 127.0.0.2/.3:8080 (log per koneksi append-mode + penanda RUN), 24 fetch paralel; CDP per-request diarsipkan ke JSON. Nonpublishing; nol produksi. *(Catatan instrumen: pasangan pertama hari yang sama tidak ter-arsip memadai — log server ter-truncate saat restart; audit independen menandainya; pasangan v2 di atas adalah bukti kanonis.)*
- **Hasil:** RUN 1 (urutan asli, .2 pertama) → **24/24 koneksi ke 127.0.0.2** (server log + `ea_v2_run1_cdp.json` identik; nol koneksi ke .3); RUN 2 (urutan di-swap, .3 pertama) → **24/24 ke 127.0.0.3** (nol ke .2).
- **Putusan:** **DISPROVEN** — lapisan browser pin-first. Limitasi: Chromium saja (Firefox/Safari NOT-TESTED); hosts-file statis (lihat E-B2 untuk TTL).

## E-B / E-B2 — TTL + rotasi DNS (H53-02)

- **Pertanyaan:** Apakah re-resolusi DNS (TTL pendek, urutan berputar) memindahkan pin node di TENGAH sesi, sehingga dua node menyumbang payload dalam satu sesi?
- **Lab:** netns terisolasi; DNS otoritatif sendiri (UDP+TCP :53, dua A: 10.0.0.2/10.0.0.3, urutan berputar per kueri, TTL=2 s); dua server lab `Connection: close`; 8 gelombang (±30 s) lalu 16 gelombang (±115 s) × 4 fetch.
- **Hasil (E-B, 30 s):** SEMUA 32 request ke 10.0.0.2; **kueri forward DNS: tepat 1** seluruh run.
- **Hasil (E-B2, >60 s; raw log terkurasi `lab-b-server.jsonl` + `lab_b_dns_run_long.log`):** kueri forward ke-2 muncul **+63,09 s** (t 1798408441,93 → 1798408505,02; clamp Chromium ≥60 s mengabaikan TTL=2 s); pin **berpindah menyeluruh** ke 10.0.0.3 tepat di gelombang 9 (gelombang 0–8 = 36 fetch → 10.0.0.2; gelombang 9–15 = 28 fetch → 10.0.0.3; tanpa campuran per koneksi).
- **Putusan:** **DISPROVEN sebagai jalur per-sesi** — window aktif sesi speedtest (±40 s) selalu dalam satu epoch resolusi; pin berpindah hanya antar-epoch. Limitasi: clamp 60 s diukur pada Chromium 161; perilaku resolver OS lain tidak diuji; rotasi urutan di DNS publik Cloudflare TIDAK diasumsikan (di-lab di-enforce untuk kasus terbaik).

## E-D — Sesi resmi www.speedtest.net mode auto (H52-01 fresh)

- **Prosedur:** Chromium stock headless, https://www.speedtest.net/, banner cookie diterima, GO diklik, sesi selesai ±40 s, publish normal `result/20072990416`. CDP Network capture aktif.
- **Hasil per-endpoint:** 4 server (4 IP): hkbn 21 conns/411,0 MB · fdcservers 30/692,9 MB · **gslnetworks 28/639,7 MB** · **hkt 14/202,4 MB**; total download 1,95 GB (1.946.044.881 B tercatat; 24/93 koneksi download tanpa `loadingFinished` tercatat — abort awal engine — total dari koneksi tercatat); 268 request ukur (93 download + 146 upload + 29 hello); **upload 146/146 request (73 preflight OPTIONS + 73 POST) ke hkbn (203.185.10.2) saja** — pemenang latensi.
- **Putusan:** H52-01 **CONFIRMED runtime segar** (round-robin DL multi-endpoint, satu GUID); H52-02 **REJECTED runtime** (upload single). Limitasi: byte upload POST tidak terukur via CDP encodedDataLength (body request tidak tercatat) — arah tujuan (host) tetap terekam untuk seluruh 146 request; klasifikasi per-arahan tetap valid.

## E-E — Sesi resmi single.speedtest.net (H52-06 runtime)

- **Prosedur:** idem, host single.
- **Hasil:** `hostSubdomain="single"` aktif; SELURUH sesi ke SATU server (50.7.251.4; hello 1.096 B + download 775.002.039 B + upload); 159 request; publish `single.speedtest.net/result/20072995990`.
- **Putusan:** mode koneksi tunggal dikendalikan platform via host — **RUNTIME VERIFIED**.

## E-F — Sesi resmi CLI ke node operator + rekonsiliasi server (H53-12)

- **Prosedur:** CLI resmi 1.3.0.102 (pin `84645c4e…`) `-s 75239 --accept-license --accept-gdpr -f json`, SATU sesi genuine (publish normal); read-only VPS-1 metrics via MCP; hasil disimpan TER-SANITASI.
- **Klien:** EXIT=0; dl 629.749.792 B/12,605 s; ul 163.030.575 B; latency 66,307 ms; loss 0,382%; GUID `4ac2606c-ba04-4e3e-9df3-83ecd0d23672`; server.ip 45.126.249.250.
- **Server (VPS-1):** 353 event di bawah UUID `4AC2606C-…` (identik GUID hasil, bentuk V47); 38 koneksi berbeda (36 TCP ukur + 2 port lane UDP loss); dl_done 224,0 MB + dl_interrupted 447,2 MB; ul_done 64,0 MB + ul_interrupted 101,1 MB; window 25,9 s.
- **Rekonsiliasi:** dl 671.217.952/629.749.792 = **1,066×**; ul 165.147.413/163.030.575 = **1,013×** (blok 32 MB penuh dihitung server termasuk interrupt tails + framing — kelas selisih sama dengan baris V46 X5 dan V47-continuation).
- **Putusan:** atribusi per-sesi per-node **PROVEN end-to-end di produksi** (kelas E7). BUKAN klaim G3 (satu node).

## Probe platform (kelas E1)

1. **A1-config-probe (CLI):** 200; kunci D5-class absent; message masih `warning`. Bukti: `lead-experiments/cli_config_fresh.json` (TER-SANITASI).
2. **L-winconfig (desktop):** `api/windows/config.php` 200 XML; geo-list 100 server; TANPA kunci strategi. Bukti: `winconfig_response.xml`.
3. **L-sdkcontract (mobile):** kueri field terpetakan (appName→platform→appVersion→deviceGuid→deviceModel); 301-no-Location + 404 = BLOCKED tanpa konteks device; bearer statis app tidak mengubah. Bukti: ringkasan di file ini + skrip `sdk_probe.py` di workspace (tidak dikurasi: mengandung alur penemuan token — nilai tidak direproduksi).
4. **A2-config-sdk:** 13 field utuh; clientAuth/guid hadir-diabaikan; x-cors-token absen; legacy API 200-langsung.

## Probe paritas & kanal

- **Fleet parity:** 3/3 node daemon sha identik `aa6128a3…`; /hello & /capabilities byte-identik. Bukti: output di record sesi lead.
- **Reference channel:** OoklaServer stable sha `ce180aa3…` == pin. Bukti: `ooklaserver_stable_sha256.txt`.
- **CLI artifact channel (129 URL):** 20×200 / 108×403; 1.3.0.102 tetap terbaru di semua platform. Bukti: `agent1-cli/probe/artifact-table.md`.
