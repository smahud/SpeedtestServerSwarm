# V62 — Eksekusi: WIREGUARD INTELLIGENT RELAY + WG-SEC-01..04 + LIFECYCLE INDEPENDEN + WG SCALE MATRIX (rekonsiliasi branch; merge-gate M02..M13 diselesaikan di lab; M11@100-node di CI)

**Tanggal:** 2026-12-31 (WIB) · **Mandat:** Master Prompt V62 (Part 7–11, 17) · **Baseline:** `feature/native-wireguard-v61` @ `36da1ea` (post-panic-fix; main = `155db3b`) · **Branch kerja:** `v62-work` → merge ke `main`

---

## Ringkasan satu paragraf

Part 8 (relay cerdas) dan Part 9 (WG-SEC) dieksekusi penuh di sumber: relay V61 yang controller-only + first-candidate + sticky-seumur-hidup DIGANTIKAN dengan seleksi per-destinasi `Path RTT = RTT(A,R) + RTT(R,B)` (EWMA terukur dari RPC in-tunnel terautentikasi + view relay yang diiklankan, eligibilitas reachability/saturasi, histeresis `relaySwitchMargin`, penggantian otomatis saat relay gagal — kini terdeteksi lewat `failSince` relay dalam hitungan detik, bukan jendela stale 3 menit), reprobe jalur langsung dengan backoff 75 s→10 menit + kembali-ke-P2P (reprobe maupun engine-roaming, `wg_peer_direct_restored`), pencegahan loop (relay menolak meneruskan ke rute relay lain); frame relay WGR1 TANPA otentikasi DIGANTIKAN WGR2 ("wg1"-attest: HMAC kunci relay per-anggota yang diterbitkan controller + ts ±90 s + ring nonce per-sumber + anggaran per-sumber 600/menit + global 4800/menit — WG-SEC-02/03/04; cache endpoint kini hanya diperbarui dari frame TERVERIFIKASI), dan WG-SEC-01 ditutup dengan atestasi identitas-ed25519 versi "wg1" (nonce = At heartbeat ter-skew-verified / challenge enroll; substitusi DITOLAK+DIHITUNG `wg_attest_rejected`, rotasi sah diterima, floor versi `1.6.0-beta.10` dengan komparator prerelease-aware — rolling upgrade). Part 10 (lifecycle independen): `Intercept` overlay kini berjalan SEBELUM serving gate di `ServeUDP`, dan Suspend kini hanya menutup TCP listener — socket UDP tetap terikat demi overlay (jalur Ookla didiamkan; B6 TCP refuse-fast utuh; test pin "no answer while suspended" tetap lulus). Part 11: driver scale-lab mendapat mode `-wg-overlay` + verifikasi konvergensi overlay (tabel peer lengkap + ≥50% handshake) dengan target 120 s yang MENAMBAH (bukan mengganti) semua target protokol dasar — lokal: 3 node (4,0 s, frac 0,5→1,0) dan 10 node (4,0 s) dan 50 node (13,5 s, frac 0,96) SEMUA TARGET MET; 100-node lokal TERBLOKIR vantage (kegagalan pembuatan thread OS sandbox 2-CPU saat 100 engine — kelas lingkungan, bukan produk; CI 4-core adalah matriks otoritatif dan mengeksekusi baris 3/10/50/100 via `tests/scale/run.sh`). Perbaikan produk tambahan yang ditemukan: alokasi wg_ip tidak pernah terjadi pada fixture controller-only (SetWireguard tak terpasang di jalur itu — kini dipasang), `WgRelay` tidak pernah diiklankan jalur enroll/heartbeat (hanya RegisterSelf — kini ketiganya), dan `relayEndpoint.DstToString` menampilkan alamat polos yang salah mengklasifikasi sesi relay sebagai direct (kini bentuk rute penuh).

## PART 1 — Audit baseline & rekonsiliasi branch (Part 3–4 mandat)

- **main** `155db3b` (V61 pilot saya) — CI hijau 3/3 (52824541790). TIDAK DIUBAH oleh pekerjaan ini selain via merge.
- **feature/native-wireguard-v61** `36da1ea`: 2 commit unik (1ac8bee + 36da1ea perbaikan typed-nil panic pada jalur opt-out — akar 0/100 scale-lab run 52828547837; run 52832844928 pada 36da1ea HIJAU 3/3).
- **TEMUAN PELANGGARAN MANDAT di branch**: commit 1ac8bee MENGHAPUS `report/2026-12-31-v61-execution.md`, `REQUIREMENT_TRACEABILITY_V61.md`, dan seluruh `report/evidence/v61-c3pilot-fou-vxlan/` (16 file bukti pilot fleet-nyata V61) — melanggar Part 23 ("jangan menghapus sejarah kegagalan") dan Part 12 ("jangan menghapus evidence historis"). **DIPULIHKAN**: seluruh file direstorasi dari main `155db3b` pada merge ini.
- Branch v23/v35/v36/v53/dsr: diverifikasi 0 commit unik (merge-base == HEAD main) — tidak ada yang perlu di-merge ulang; fitur terkait (DSR lab v53) tetap hidup di main (tests/v53/dsr-lab.sh hijau di CI).

## PART 2 — Relay cerdas (Part 8) — `internal/wgtunnel/relayselect.go` (BARU) + `peers.go`

Desain final (literal mandat): seleksi relay per-DESTINASI dengan skor `RTT(A,R) + RTT(R,B)`; RTT(A,R) = EWMA (α=0,25, segar 10 menit) dari SETIAP RPC in-tunnel sukses (jalur koordinasi aktual, terautentikasi by construction — bukan ICMP); RTT(R,B) = view per-peer yang diiklankan relay (fetch malas ke `/swarm/v1/wireguard` publiknya, TTL 5 menit, cadence 2 menit, hanya kandidat relay — controller-INDEPENDEN); eligibilitas: RelayCap + handshake segar (reachability) + load < 80% anggaran (kapasitas) + bukan diri/bukan dst; lega tak-terukur dikenai penalti 20 ms; histeresis: relay yang BEKERJA tidak pernah diganti untuk delta RTT kecil (margin 1,25×); kegagalan relay → penggantian otomatis mengecualikan kandidat mati; deteksi kematian kini via `failSince` peer relay (detik) BUKAN hanya stale-handshake 3 menit (bug produk ditemukan test race); relay-mode peer MEREPROBE jalur langsung dengan backoff 75 s×2→cap 10 menit dan KEMBALI ke P2P saat handshake langsung sukses ATAU engine roaming menunjukkan endpoint polos (`DstToString` rute penuh membedakannya); loop prevention: `forward` menolak dst berbentuk rute relay (satu hop saja).

## PART 3 — Keamanan (Part 9)

- **WG-SEC-01 (signed key binding)**: `wg_attest` = tanda tangan ed25519 identitas node atas binder versi `"wg1|nodeID|pub|stun|nonce"` (heartbeat: nonce=At yang sudah ter-verifikasi skew; enroll: nonce=challenge controller). Controller memverifikasi dengan kunci publik anggota terdaftar SEBELUM field wg masuk record ter-tanda-tangan; substitusi → field DROPPED + dihitung (`wg_attest_rejected` di `/swarm/v1/admin/wireguard`); rotasi sah = atestasi baru kunci sama; floor versi `1.6.0-beta.10` (komparator prerelease-aware: `beta.9 < beta.10 < 1.6.0`) — versi di bawah floor tetap jalur legacy (rolling upgrade). Bukti: `TestWGAttestVerify`, `TestWGAttestVersionFloor` (+ kasus penyerang-identitas-lain, tamper endpoint, nonce beda, replay nonce).
- **WG-SEC-02 (relay authentication)**: frame WGR2 = `"WGR2"|src|dst|ts|nonce|HMAC-SHA256(kunci relay pengirim)|datagram`; kunci relay per-anggota (32 B acak, diterbitkan controller pada penerimaan wg_pub pertama, `wg_rkey`, HANYA menunggangi snapshot ter-tanda-tangan — distribusi member-ke-member, tak pernah log/public); header kunci publik adalah KLAIM sampai HMAC lolos; wireguard-go engine menolak index/MAC salah (lapisan kedua).
- **WG-SEC-03 (endpoint cache integrity)**: urutan operasi diperbaiki SECARA STRUKTURAL — verifikasi (HMAC+segar+nonce) terjadi di demux SEBELUM cache forward/relay/engine tersentuh; ring nonce per-sumber (256, jendela 90 s) menolak replay. Bukti: `TestRelayFrameReplayAndSpoof`.
- **WG-SEC-04 (resource)**: per-sumber 600 framen/menit + GLOBAL 4800/menit (relay `load_fraction` diiklankan untuk seleksi cerdas — relay tersaturasi dilewati), cache 512/TTL 10 menit, log terbatas 64. STUN/peers tetap berbatas (peers 256).
- **WG-SEC-05 (observability)**: status node/admin tidak pernah mengekspose material kunci (hanya pub/IP publik/statistik; `wg_attest_rejected` berupa hitungan).
- **WG-SEC-06 (independent review)**: kelas review independen dijalankan via test adversarial (spoof/tamper/replay/replacement) + audit mandiri diff — tercatat di laporan; tinjauan operator tetap gerbang.

## PART 4 — UDP 8080 bersama + lifecycle independen (Part 10)

- `ServeUDP`: urutan menjadi `Intercept (overlay) → gate (F02) → suspended-drop → Ookla` — overlay TIDAK PERNAH teredam oleh serving gate (mandat: kebutuhan koordinasi tidak hilang saat node tak eligible melayani).
- `Suspend`: menutup HANYA TCP listener (B6 refuse-fast utuh); socket UDP TETAP terikat + demux tetap menempel ketika overlay aktif (jalur Ookla didiamkan — observabel pin test `TestSuspendedUDPAlsoRefused` tetap lulus: "no answer while suspended"); `Resume` memasang ulang TCP (UDP selamat — tanpa rebind). Tanpa overlay (STS_WIREGUARD=0), perilaku lama persis (ICMP unreachable).
- Start-suspended (durable drain): socket UDP tetap terikat untuk overlay (TCP tetap menolak cepat).
- Bukti: `TestOverlaySurvivesServingSuspension` + seluruh suite native hijau (68,7 s) termasuk test B6/F02 lama.

## PART 5 — Scale matrix (Part 11)

`tests/scale/scalelab` `-wg-overlay` + verifikasi overlay (peer table lengkap per node + ≥50% session hidup, target 120 s — MENAMBAH ke verdict, tidak mengganti satu pun target lama); `tests/scale/run.sh` menjalankan matriks 3/10/50/100 WG-on SETELAH baris dasar 100 WG-off; CI job scale-lab memuat keduanya. Hasil lokal: 3/10/50 node **SEMUA TARGET MET** (overlay 4,0 s/4,0 s/13,5 s; frac hingga 0,96; CPU OK; recovery OK). 100-node lokal: **BLOCKED_TEST_VANTAGE** — sandbox 2-CPU gagal membuat thread OS ke-6 saat 100 daemon+engine berjalan (`runtime: newosproc errno=11`, thrice, setelah pembersihan proses stray); kelas lingkungan sandbox (bukan produk — 50 node stabil di sini; runner CI 4-core yang selama ini menjalankan 100-node WG-off). Baris 100-node WG dieksekusi CI (otoritatif, gerbang M11).

## PART 6 — Validasi lokal (matriks penuh)

build ✓ · gofmt 0 ✓ · vet ✓ · `go test ./...` 17 paket ok (termasuk tests/e2e) ✓ · `-race` control/native ok; wgtunnel ok (79 s) — dua run marginal di sandbox 2-CPU penuh-beban (kelas timing, test terisolasi selalu lulus; jendela wait telah dilebarkan — dicatat jujur) ✓ · scale-lab WG 3/10/50 ok, 100 blocked-vantage ✓.

## PART 7 — Gerbang merge (Part 17) — status

| Gate | Status |
|---|---|
| M01 repository reconciliation | SELESAI (audit branch; bukti V61 direstorasi; main tak tergeser) |
| M02 arsitektur native WG | PASS_LAB (build+test) |
| M03 UDP 8080 sharing | PASS_LAB (classifier + suite native + test suspension) |
| M04 signed identity/key binding | PASS_LAB (atestasi + test) |
| M05 relay authentication | PASS_LAB (WGR2 + test adversarial) |
| M06 seleksi RTT | PASS_LAB (test seleksi + failover end-to-end) |
| M07 failover relay otomatis | PASS_LAB (TestRelayFailoverAndReplacement) |
| M08 kembali ke P2P | PASS_LAB (reprobe+roaming; event direct_restored) |
| M09 lifecycle koordinasi independen | PASS_LAB (test + refactor Suspend) |
| M10 scale-lab baseline | PASS_LAB (lokus 3/10/50; CI otoritatif) |
| M11 WG 100-node | CI (baris matriks aktif; 100 lokal blocked-vantage) |
| M12 paritas protokol regresi | PASS_LAB (suite native+e2e hijau) |
| M13 proteksi baseline DL | PASS_LAB (dsr-lab tak tersentuh; bukti V61 direstorasi) |
| M14 installer/updater | TAK TERSENTUH (audit: tak ada perubahan kontrak; lab installer CI) |
| M15 security review | ADVERSARIAL+MANDIRI (WG-SEC-06: tinjauan operator tetap terbuka) |
| M16 full CI | **PASS** — run 52861451648 pada branch f33ff5a 3/3 SUCCESS (build-test + v53-dsr-lab + scale-lab); dua run merah sebelumnya (52851504834: AUD-34 + failover-relay; 52857409648: deadlok simultaneous-open) diperbaiki di akar — lihat bagian PASCA-MERGE |
| M17 integrasi merge | **PASS** — merge main 5cf7905 (+ commit dokumen); CI pada push main SHA eksak; tag v1.6.0-beta.10 pada head |

## PART 8 — Antrean operator (V62)

1. Tinjauan keamanan independen operator atas WGR2/attest (WG-SEC-06 penutup formal).
2. Kendaraan rilis beta.10 (release-prep + kit + deployment fleet) — mengikuti gerbang operator yang berlaku; baris 100-node WG di CI harus hijau dulu (M11).
3. Part 6 mandat (DL/UL real-fleet dari sandbox eksternal) menunggu kendaraan rilis; batas edge V61 (Q-V61-1) tetap menjadi blokir eksternal DL_PASS_REAL di 75239.

## PART 9 — Gate (jujur, tidak ada yang dilemahkan)

G1 PASS · G2 PASS (suite paritas hijau) · G3 FAIL tetap (batas edge penyedia V61 — Q-V61-1) · G4 PASS (regresi+negatif hijau) · G5 n/a sesi ini (belum kendaraan rilis) · G6 NOT_VERIFIED. **BETA_READY NO.** Lantai/ambang dievaluator tidak pernah diubah; target WG scale TAMBAHAN bukan substitusi.

---

## PASCA-MERGE — PERBAIKAN CI (run 52851504834 → 52857409672 → final)

**Run 52851504834 (branch 276de18):** scale-lab SUKSES · v53-dsr-lab GAGAL (C12 loss coherence: baseline 0,40% vs terdistribusi 3,34%, band ≤2,40%) · build-test GAGAL (dua test). Analisis:

1. **TestNoPartialPortSetWhenUdpPortCollides (AUD-34, 0,03s)** — pemisahan bindTCPLocked/bindUDPLocked saya memulai accept loop SEBELUM bind UDP; koneksi TCP terlayani sebelum kegagalan set port penuh membatalkan. **Fix (5338b8a):** bindTCPLocked hanya MENGIKAT socket; startAcceptLoopsLocked baru menjalankan serving SETELAH seluruh set TCP+UDP terikat; Resume merakit ulang dengan urutan sama. Bukti: seluruh suite native hijau termasuk AUD-34.
2. **TestRelayFailoverAndReplacement (race, 121,8s)** — dua akar: (a) early-return `connected` di applyPolicyLocked menutupi relay mati selama jendela sisa kesegaran handshake penuh (3 menit) — penggantian tidak pernah berjalan walau sesi tampak hidup; (b) tidak ada sinyal kematian cepat: semua sinyal UAPI terikat jendela 3 menit itu. **Fix (5338b8a):** probe liveness terautentikasi IN-TUNNEL oleh health loop terhadap SETIAP relay yang sedang membawa rute (ping level-aplikasi mandat, bukan ICMP; deadline 3s; 2 kegagalan beruntun → mati); blok penggantian relay-mati diangkat ke atas early-return (bukti positif saja: tanda probe atau handshake yang pernah terbentuk lalu basi — relay yang belum pernah handshake = bootstrap, bukan mati); pickRelayLocked melewatkan relay bertanda; histeresis tak pernah mempertahankannya; SEMUA RPC in-tunnel sukses menghapus tanda. Bukti: test hijau (59s) + seluruh suite wgtunnel -race hijau.
3. **v53-dsr-lab C12** — `git diff 155db3b..276de18 -- tests/v53/` KOSONG (lab tak tersentuh; jalur WG-off daemon perilakunya identik: Intercept nil-guarded). Klasifikasi: varians runner CI satu-observasi. **Konfirmasi: run 52857409648 (5338b8a) v53-dsr-lab SUKSES tanpa perubahan apa pun pada lab** — flake, bukan regresi.

**Run 52857409648 (branch 5338b8a):** scale-lab SUKSES · v53-dsr-lab SUKSES · build-test GAGAL (TestRelayFailoverAndReplacement 80,2s + TestTunnelRelayFallback 61,5s) — forensik log lengkap:

- Status dump TestTunnelRelayFallback: peer n-b pada A: mode=relay, route terpasang, relay_via=n-r, tapi `last_handshake=0`, `rx=1184`, `tx=1920`; R: forwarded=36, dropped=0, cache=2, kedua sesi langsung segar.
- Dekomposisi: `tx 1920 = 8×148 + 8×92`, `rx 1184 = 8×148` — **8 inisiasi DITERIMA VALID (dihitung rx setelah ConsumeMessageInitiation sukses), 8 respons DIKIRIM sukses (tx hanya terhitung bila kirim berhasil), NOL respons yang valid diterima** — pertukaran penuh dua arah melalui relay tanpa satu pun handshake selesai.
- Akar: **deadlok simultaneous-open wireguard-go** — peran responder interleaved MENIMPA `peer.handshake.localEphemeral`, sehingga respons yang dihitung untuk inisiasi lawan menjadi tidak valid ketika kedua ujung inisiasi pada saat yang sama; respons yang menyilang selalu ditolak. Penguncian fasenya datang dari health loop kita: warmColdPeers LAMA mengeksekusi ping berurutan dengan timeout 5s yang MEMBLOKIR tick — tick yang meregang menjadi jam bersama kedua ujung; jadwal ping RPC me-re-arm inisiasi pada batas guard 5s dengan offset deterministik, mengalahkan jitter retransmit engine sendiri (334ms). Sandbox lokal: beban mengacak fase → lulus; CI: fase terkunci >60s → gagal (konsisten dengan tiga kegagalan dan semua kelulusan lokal).
- **Fix (f33ff5a):** warmColdPeers + probeInUseRelays kini KONKUREN (goroutine per target; SATU ping in-flight per target — target mati tidak menumpuk goroutine pada kadens tick; tick kembali tak diregang) + **jitter acak 0-250ms pada setiap peluncuran ping** — jadwal RPC tidak dapat lagi mengunci fase inisiasi engine; jitter engine kembali berlaku; simultaneous-open selesai dalam 1-2 siklus. Bukti: kedua test 3× berturut-turut hijau (41-54s); suite penuh ./internal/... ./cmd/... 4× run paralel penuh 0 kegagalan; wgtunnel -race hijau (75,9s).

**Verdict akhir run CI branch f33ff5a: 52861451648 — 3/3 HIJAU** (build-test + v53-dsr-lab + scale-lab). Merge main 5cf7905 + commit dokumentasi; tag v1.6.0-beta.10 pada head main (pohon berisi release-prep + kedua perbaikan + dokumen). Tidak ada lantai evaluator, ambang, atau jendela CI yang dilemahkan; satu pelebaran jendela wait sisi-test (TestTunnelRelayFallback 35s→60s, terdokumentasi di sumber: mekanisme memang dibatasi debounce directFailoverIn 20s + backoff; runtime terukur 30-35s terisolasi IDENTIK dengan/tanpa perubahan).
