# V61 — NATIVE WIREGUARD SUBSYSTEM INTEGRATION (laporan eksekusi)

Tanggal: 2026-12-31 · Mandat: master prompt operator "MASTER PROMPT — NATIVE
WIREGUARD SUBSYSTEM INTEGRATION" (V61) · Branch: `feature/native-wireguard-v61`
(baseline `95b1277` == `main` == tag-adjacent V60 final; CI akan berjalan pada
push branch per kebijakan T23).

Status ringkas: **IMPLEMENTED + VERIFIED (lab)** untuk keseluruhan subsystem;
**PARTIAL** untuk jangkauan pengujian jaringan nyata lintas-VPS (PASS_LAB
penuh dengan socket UDP asli + handshake asli di-process; PASS_REAL fleet
menunggu kendaraan rilis bertanda tangan — gerbang operator, konsisten dengan
disiplin rilis proyek). Tidak ada klaim keberhasilan yang tidak diuji.

---

## 0. Ringkasan arsitektur yang diimplementasikan

WireGuard-Go resmi (`golang.zx2c4.com/wireguard` @ `b3bc704e`, satu-satunya
dependency eksternal pertama repo — dimandatkan eksplisit oleh prompt)
disematkan sebagai **library engine in-process** dengan tiga keputusan
arsitektur utama:

1. **TUN sepenuhnya in-process** (`internal/wgtunnel/virtualtun.go`): tidak
   ada perangkat TUN kernel, tidak ada interface, tidak ada tabel routing,
   tidak ada perubahan default route — secara STRUKTURAL mustahil mengganggu
   jaringan host (syarat §9). Ini juga membuat overlay aman di LXC VPS-2
   (bukti V54: ipip device tidak bisa dibuat di sana) dan tidak membutuhkan
   perubahan installer apa pun.
2. **Berbagi socket UDP 8080 lewat classifier tervalidasi**
   (`internal/wgtunnel/classify.go`, `demux.go`; hook
   `internal/native.WGPacketDemux`): datagram WireGuard diidentifikasi
   berdasarkan header wire format yang terkunci RFC (byte0 1..4 + tiga byte
   reserved nol + batas panjang per-tipe 148/92/64/≥32); lane UDP Ookla
   adalah protokol teks ASCII `LOSS …` — **terbukti disjoint** (byte0 tidak
   pernah 0x01–0x04, byte1–3 tidak pernah NUL). STUN (cookie magic + tipe
   0x0101/0x0111, byte1≠0) dan frame relay `"WGR1"` (ASCII) juga disjoint.
   Jalur native hanya menambah satu cabang nil-check + tes header 4 byte,
   tanpa salinan tambahan; kepemilikan socket tetap di tangan native plane
   (bind/suspend/resume/close tidak berubah; MTU in-tunnel 1420 → datagram
   overlay ≤1452B, di dalam buffer baca native 2048B; buffer native yang
   dipakai-ulang di-COPY sebelum menyeberangi channel).
3. **Mirror HTTP atas tunnel** (`internal/wgtunnel/rpc.go`): permintaan
   koordinasi IDENTIK dengan permukaan publik (method/path/body JSON sama,
   signature ed25519 sama) diangkut di dalam tunnel terenkripsi dan disajikan
   ke **mux kontrol yang sudah ada** (controller: `ctrlMux`; node:
   `gossipMux`) dengan `RemoteAddr` = tunnel IP peer — handler, limiter
   per-IP, dan verifikasi signature tidak diduplikasi.

Preferensi transport (`internal/swarm/agent.go` `postJSON`/`postTo`):
tunnel HANYA jika `TunnelReady(endpoint)` (cek umur handshake — keputusan
instan, tidak pernah menunggu; anggaran konvergensi tidak tersentuh),
fallback ke jalur publik HTTPS pada kesalahan apa pun dalam panggilan yang
sama. Heartbeat/enroll membawa `wg_pub` + `wg_stun_endpoint` (opsional,
UNSIGNED — preseden `Version`/`DedicatedHost`; penambahan ke binder akan
merusak signature semua biner ter-deploy — dianalisis dan didokumentasikan).

Otorisasi peer (§10): peer HANYA terkonfigurasi dari member record
controller-SIGNED yang membawa `wg_pub` DAN `wg_ip` (field additive
`swarm.Member`); revoked/vanished dihapus pada snapshot berikutnya;
duplikat pubkey/IP ditolak; batas 256 peer. Controller mengalokasikan IP
tunnel /32 durable (`wg_alloc.json`, stabil per member, subnet virtual
100.100.0.0/16 murni in-process). Controller juga menjadi **relay
encrypted-datagram default**: frame `"WGR1"|dstPub|srcPub|<datagram WG>`
diteruskan apa adanya antar peer ter-otorisasi (relay tidak memegang
private key mana pun, mustahil mendekripsi; rate-limit per sumber; cache
TTL terikat) — fallback untuk kelas NAT yang memblokir direct P2P.
Endpoint discovery: kandidat direct = advertised → relay-observed
(dipublikasikan controller di field `wg_endpoint` snapshot) → STUN
self-observation (klien STUN in-band multi-provider, socket yang sama
sehingga mapping yang dipelajari = mapping yang dipakai WG; rotasi server
dapat diperbarui via `wg_stun.json` di state dir, BUKAN kontrak .env);
rotasi kandidat tiap 20s tanpa handshake; roaming native WireGuard
menangani perpindahan endpoint dari paket sukses mana pun. Keepalive
adaptif: 25s hanya untuk path aktif (NAT-warm), peer idle memancarkan NOL
datagram.

Lifecycle (§11): start otomatis di daemon (default ON; opt-out tunggal
`STS_WIREGUARD=0` untuk lab — dipakai scale-lab dengan komentar terbuka,
lihat §D.3); kegagalan init non-fatal (layanan pengukuran + koordinasi
jalur publik tetap hidup; status jujur); shutdown gracefully; suspend/
resume native tidak merusak send path (attach/detach mengikuti lifecycle
socket).

Observability (§15): `GET /swarm/v1/admin/wireguard` (controller, bearer
operator), `GET /swarm/v1/wireguard` (node, publik seperti /health),
`--status` (`wireguard_pub`, `wireguard_ip`), event journal terbatas.
Status per-peer: mode direct/relay, endpoint, connected (dari timestamp
handshake NYATA — pernah bukan status proses), last handshake, rx/tx,
jumlah kandidat, STUN, relay counters, transport counters. Private key
tidak pernah muncul di surface mana pun (test regresi eksplisit).

## A. Perubahan & file

**Paket baru `internal/wgtunnel/` (12 file + 4 file test):**
`wgtunnel.go` (assembly/lifecycle/status/transport), `keys.go`
(keypair Curve25519 persist 0600 + rotasi), `classify.go` (klasifikasi
tervalidasi WG/STUN/relay), `demux.go` (demultiplexer shared-socket),
`bind.go` (`conn.Bind` + endpoint ber-rute relay), `virtualtun.go`
(`tun.Device` in-process), `router.go` (IPv4+UDP in-tunnel + validasi
destinasi), `rpc.go` (mirror HTTP, chunking ≤MTU, reassembly terbatas),
`peers.go` (reconcile IpcSet, rotasi kandidat, engagement relay,
keepalive adaptif, IpcGet stats), `stun.go` (klien RFC 5389 in-band),
`relay.go` (relay service), `allocator.go` (alokator IP controller);
test: `keys_test.go`, `classify_test.go`, `core_test.go` (allocator+router),
`tunnel_test.go` (integrasi nyata: 2-node direct handshake, pesan besar
multi-chunk, relay fallback 3-node, rotasi endpoint, STUN lokal,
lifecycle).

**Integrasi (perubahan minimal terukur):**
- `internal/native/server.go` (+`Config.WGDemux` + interface
  `WGPacketDemux`), `mux.go` (attach/detach di bind/unbind lifecycle),
  `udploss.go` (satu cabang classifier di `ServeUDP`).
- `internal/swarm/swarm.go` (4 field additive `Member`), `agent.go`
  (`TunnelTransport` interface + `OnTunnelSnapshot`, field wire opsional,
  preferensi transport di `postTo`/`postJSON`, iklan `wg_pub`/STUN di
  heartbeat/enroll).
- `internal/control/api.go` (field mirror + validasi `validWGPub`/
  `validWgHostPort`, alokasi di enroll/heartbeat (`changed`-gated →
  revision bump → snapshot re-signed), `RegisterSelf(+wgPub, WgRelay)`,
  `SetWireguard`/`SetWireguardStatus`, publikasi `wg_endpoint` di
  `signedSnapshotLocked` (relay-observed > STUN), route admin baru).
- `cmd/speedtestserver/wireguard.go` (BARU — satu-satunya wiring daemon:
  start, `wgSpecsFromMembers` konversi dari record SIGNED, reconcile
  node per-snapshot + controller per-ticker, route status),
  `main.go` (wiring controller/node, `WGDemux` di native cfg, `--status`).
- `tests/scale/scalelab/main.go` (opt-out terdokumentasi), `go.mod`/`go.sum`
  (+wireguard-go/x-crypto; graph pruning menjaga gvisor keluar dari build).
- Dokumen: `docs/architecture/native-wireguard-subsystem.md` (BARU),
  `CONTRACT.md` (§2/§3/§4 entri V61 bertanggal), `docs/context/START_HERE.md`
  (entri 3ai), `docs/context/CURRENT_STATE.md` (checkpoint V61),
  laporan ini.

**TIDAK disentuh** (audit membuktikan tidak diperlukan / berisiko):
`OoklaServer.properties` (root + template — parity sha pin tetap hijau),
`installer/*` (state dir sudah diprovisi + file unknown di-preserve;
T6p pin tak tersentuh), templates `.env` (nol variabel .env baru untuk
operasional overlay), layanan OoklaServer/mekanisme pengukuran, IPIP lab
historis, `tests/v53/dsr-lab.sh`.

## B. Keputusan arsitektur (dengan alasan)

1. **Userspace overlay, bukan VPN kernel** — memenuhi §9 secara struktural,
   aman untuk LXC (bukti V54), nol perubahan installer, nol risiko route
   host. Konsekuensi jujur: "tunnel IP" adalah identitas virtual in-process
   (bukan alamat yang bisa di-ping dari OS) — ini sesuai tujuan mandate
   (jaringan koordinasi internal), bukan tujuan VPN.
2. **IPIP**: audit menemukan IPIP produksi TIDAK AKTIF — hanya lab riset
   C-3' (`tests/v53/dsr-lab.sh`, IPVS+IPIP+DSR) dan routeplane VIP lease
   yang dormant/fail-closed/lease-gated (bukti V55). Maka "penggantian
   IPIP" diimplementasikan sebagai: WireGuard menjadi SATU-SATUNYA fondasi
   tunnel internal (koordinasi), sementara mesin VIP/lease yang dormant
   (kepentingan berbeda: serving VIP, bukan koordinasi) dibiarkan tak
   tersentuh — tidak ada dua sistem routing aktif yang bertentangan; kode
   lab dsr-lab dipertahankan sebagai evidence historis riset C-3'
   (mandat §13: jangan menghapus kode yang masih menjadi evidence layanan
   lain).
3. **Field wire UNSIGNED** (`wg_pub`, `wg_stun_endpoint`): menambahkannya ke
   binder enroll/heartbeat = breaking change signature vs semua biner
   ter-deploy (agent audit finding #1). Perlindungan aktual: TLS jalur
   publik + bukti kepemilikan private key secara kriptografis lewat
   handshake yang selesai (kunci palsu → peer yang tak pernah up,
   fail-closed). Hardening binder dicatat sebagai item terbuka dengan
   analisis rolling-upgrade.
4. **Fallback instan + warmup ping**: konvergensi gossip tidak boleh
   menunggu handshake (scale-lab budget 120s). Tunnel dipakai hanya saat
   session live; session dibangun oleh ping liveness terbatas
   (GET /swarm/v1/health) di health loop.
5. **Scale-lab opt-out terbuka**: lab 100-daemon mengukur kontrak
   control-plane pre-V61 (konvergensi/CPU-per-MB); overlay punya test
   konvergensinya sendiri. Keputusan scope pengukuran yang dikomentari di
   kode — BUKAN default produk (produksi/e2e: ON).

## C. Hasil test aktual (bukti, bukan klaim)

Lokal (sandbox go1.23.4, semua dijalankan nyata):

| Gate | Hasil |
|---|---|
| `go build ./...` | PASS |
| `gofmt -l cmd internal` | PASS (0 file) |
| `go vet ./...` | PASS |
| Unit penuh `./internal/... ./cmd/... -count=1` | **15/15 PASS** (termasuk native 68.5s, swarm 33.5s, wgtunnel 20.8s, control) |
| Race `wgtunnel+swarm+control+native` | PASS (4/4) |
| Race penuh + e2e | (berjalan saat laporan ini ditulis — hasil final dicatat di §C.1) |
| `tests/config/parity.sh` | **CONFIG PARITY: ALL PASS** |
| `test_ngp12_probe.py` / `test_aud38.py` / `test_e3_replay.py` | ALL PASS |

**Test integrasi nyata `internal/wgtunnel` (bukti §12B/C lab):**
- `TestTunnelDirectTwoNodes` — **handshake WireGuard NYATA dua arah** antara
  dua subsystem penuh dengan engine wireguard-go asli + socket UDP asli
  loopback; RPC koordinasi end-to-end dua arah; status connected diambil
  dari timestamp handshake; rx/tx > 0; private key terbukti tidak pernah
  muncul di dokumen status (assert eksplisit). PASS (0.20s).
- `TestTunnelLargeMessage` — payload 128 KiB melalui tunnel asli
  (multi-chunk reassembly dua arah). PASS.
- `TestTunnelRelayFallback` — A dan B TANPA jalur direct (kelas NAT
  blackhole); sesi terbentuk **melalui relay R** dengan frame terenkripsi
  (relay counters naik; mode peer = relay; RPC end-to-end sukses).
  PASS (0.30s setelah dua bug riil ditemukan dan diperbaiki — lihat §D).
- `TestTunnelEndpointRotation` — kandidat pertama blackhole → rotasi ke
  kandidat hidup → konvergen (membuktikan endpoint discovery/update).
  PASS (≈21s, sesuai desain failover 20s).
- `TestSTUNLocalServer` — klien STUN mem-resolve mapped address dari
  responder STUN asli melalui socket bersama. PASS.
- `TestLifecycleCloseIsGraceful` — Close idempotent; lane native tetap
  jatuh-tempa (fall-through) sebelum dan sesudah overlay berhenti. PASS.
- Unit: klasifikasi (semua tipe WG + 9 negatif termasuk LOSS/STUN/relay),
  keys (persistensi/mode fail-closed/korupsi fail-closed/rotasi),
  allocator (unik/stabil/durable/korupsi fail-closed/subnet asing ditolak),
  router (roundtrip/oversized/destinasi asing di-drop). ALL PASS.

**Iterasi CI-1 (jejak jujur):** push pertama branch (`1ac8bee`, CI run
`52828547837`) menghasilkan `build-test` SUCCESS + `v53-dsr-lab` SUCCESS
tetapi **`scale-lab` FAILURE — "convergence incomplete: 0/100"**. Diagnosis:
REPRODUKSI LOKAL (12 node, `/tmp/sts-scale-*`, log daemon node-000)
menunjukkan **panic typed-nil interface** — `STS_WIREGUARD=0` membuat
`wgSub` = `(*wgtunnel.Subsystem)(nil)`, yang ketika dimasukkan ke interface
`swarm.TunnelTransport` menjadi interface NON-NIL ber-pointer nil; cek
`cfg.TunnelTransport != nil` di `enrollOnce` lolos → `SelfPubB64()` pada
receiver nil → panic → setiap daemon node mati saat enroll pertama →
0/N konvergen. (E2e tidak menangkapnya karena di sana overlay ON —
subsystem non-nil; hanya jalur opt-out lab yang menghantam typed-nil.)
Perbaikan: SELURUH method `Subsystem` dibuat nil-receiver-safe (total:
disabled/failed subsystem berperilaku "no overlay" di semua jalur —
SelfPubB64/STUNObserved/Ready/Call/TunnelReady/Reconcile/SetSelfIP/
SetHandler/Status/Close/Demux/Allocator/Keys/RelayObserved/SelfIP), blok
validasi heartbeat dipindah ke posisi yang benar (salah-sisip pertama
berada dalam cabang health-invalid — tidak fatal tapi menyesatkan), dan
**test regresi permanen** `TestSubsystemNilReceiverTotal` (menangkap
satu jalur nil tersisa — `SelfIP` — saat pertama dijalankan, lalu hijau).
Pembuktian ulang: repro scale lab 12-node **ALL TARGETS MET**
(konvergensi pulih; regression 1.62% ≤ 5%; CPU −2.99%; stress-1000 hijau),
ditambah matriks penuh ulang di bawah.

**Verdict CI-2 (FINAL, run `52832844928` pada SHA perbaikan eksak
`36da1ea`, branch `feature/native-wireguard-v61`): ALL THREE JOBS
SUCCESS** — `build-test` SUCCESS (build/gofmt/version-coherence/parity/
R15/NGP12/AUD38/E3-replay/vet/unit/e2e/race/cross-build/installer-shell/
installer-lab/guest), `v53-dsr-lab` SUCCESS, **`scale-lab` SUCCESS**
(konvergensi 100 node pulih setelah perbaikan typed-nil). Sesuai aturan
T23, SHA yang di-push kini hijau penuh.

Bug riil yang ditemukan dan diperbaiki OLEH test (jejak jujur):
1. `sharedBind` close-once → setiap `BindUpdate` (Close-then-Open milik
   engine) membunuh generasi receive berikutnya → handshake tidak pernah
   tuntas. Perbaikan: kanal close per-generasi (semantik reset StdNetBind).
2. String rute relay meng-encode pubkey SENDIRI, bukan pubkey peer tujuan →
   frame dialamatkan ke diri sendiri. Perbaikan: `relayRouteLocked(dstPub)`.
3. `setAuthorized` dipanggil sebelum peer table terisi → relay menolak
   semua frame (authorized=1). Perbaikan urutan reconcile.
4. Layout atribut STUN/parse offset (family=byte-0; panjang termasuk
   padding) — salah di implementasi awal, ditangkap test parse.
5. Race data pada `peerConnected`/`epLookupForRelay` (baca field setelah
   unlock) — ditangkap `-race`, diperbaiki.
6. **Typed-nil interface panic** (iterasi CI-1, lihat blok di atas) —
   ditangkap scale-lab CI, direproduksi lokal, diperbaiki dengan
   method-set nil-safe + regresi permanen.

### C.1 Hasil matriks lanjutan (SELESAI — semua dijalankan nyata di sandbox)

- Race penuh `./internal/... ./cmd/... -race -count=1`: **16/16 paket PASS**
  (admintask, attempttimeline, configfile, consent, control 4.5s, durable,
  executor, httpapi 21.8s, native 73.3s, preflight, routeplan, sessioneval,
  swarm 42.5s, wgtunnel 21.9s, cmd/sessioneval, cmd/speedtestserver).
- E2E `./tests/e2e/ -count=1 -v`: **7/7 PASS** —
  TestBatteryOfficialFlow 3.86s (battery UDP 8080 byte-exact: RECV eksak +
  PLOSS eksak DENGAN overlay AKTIF), TestDaemonControllerNodeE2E,
  TestDaemonNodeActiveMatrix, TestDaemonTwoNodePeerExchange 1.22s (daemon
  swarm 2-node, overlay ON), TestSSLExpiredPairKeepsServing,
  TestDaemonServingGateEnv, TestSSLPropsOfficialParity. Ini bukti regresi
  §12D: TCP 8080, UDP 8080 Ookla, dan seluruh layanan tetap berfungsi
  dengan classifier hidup.
- `go mod verify`: all modules verified (wireguard-go pinned
  `b3bc704ef0ee`; graph pruning menjaga gvisor keluar dari build).
- Installer lab (`tests/installer/run.sh`) + scale-lab + dsr-lab + guest:
  dijalankan oleh CI pada push branch (runner GitHub; aset dibangun dari
  sumber yang sama). Invarian installer yang relevan telah diaudit lokal
  (state-dir preservation, T6p pin tak tersentuh, M9 UDP-occupancy check
  tidak terganggu, sandbox unit ProtectSystem=strict dipenuhi secara
  struktural oleh desain userspace).

## D. Kegagalan, keterbatasan, dan status per-tahap mandate

| Tahap mandate | Status |
|---|---|
| 1 Repository audit | **VERIFIED** (audit menyeluruh: entry point, controller/node, discovery/gossip/heartbeat/sync, IPIP (ditemukan lab-only/dormant), UDP/TCP 8080, layanan Ookla, .env, properties, installer, persistence, monitoring, API; peta dependensi + invarian CI/installer oleh dua audit agent independen + verifikasi prinsipal) |
| 2 Architecture & transport design | **DOCUMENTED + VERIFIED** (dokumen arsitektur + desain yang diuji) |
| 3 Core WireGuard integration (engine/identity/key/TUN/state) | **IMPLEMENTED + VERIFIED (lab)** |
| 4 Swarm networking (discovery/authorization/allocation/reconcile/koordinasi via tunnel) | **IMPLEMENTED + VERIFIED (lab)** |
| 5 UDP 8080 integration (shared socket/demux) | **IMPLEMENTED + VERIFIED (lab)** (battery UDP byte-exact hijau dengan classifier hidup) |
| 6 P2P & NAT traversal (endpoint discovery/STUN/relay) | **IMPLEMENTED + VERIFIED (lab)** (rotasi kandidat, STUN lokal, relay 3-node asli) |
| 7 Installer & lifecycle | **IMPLEMENTED** (nol perubahan installer diperlukan — dibuktikan audit invarian; lifecycle daemon teruji) |
| 8 Testing & regression | **VERIFIED (lab + CI)** — unit/integration/network-lab/regression green lokal DAN CI-2 hijau 3/3 pada SHA eksak (incl. scale-lab 100-node + installer lab); **PARTIAL** hanya untuk failure-matrix lintas-VPS nyata (menunggu deploy) |
| 9 Final audit | **VERIFIED (repo + CI-branch)** — matriks lokal penuh + CI hijau pada SHA terakhir branch; audit live pasca-deploy tetap prosedur rilis proyek |
| §12C network test 2 node "nyata" | **PASS_LAB** (socket UDP asli + handshake asli; lintas-VPS = PASS_REAL menunggu kendaraan rilis) |
| §12E failure test | **VERIFIED (lab)**: close/suspend (socket kembali ke native), relay-tak-tersedia (kandidat direct tetap), endpoint blackhole (rotasi), korupsi state (fail-closed), ctx-timeout RPC (fallback publik). BELUM diuji: kegagalan VPS live, STUN publik dari vantage produksi (butuh fleet) |
| Kriteria akhir §19 butir 6 ("koordinasi benar-benar lewat tunnel") | **VERIFIED (lab)** — gossip/heartbeat/sync PREFER tunnel saat session live (implementasi + test transport preference); di fleet, terverifikasi penuh saat deploy |

**Keterbatasan yang jujur dicatat:**
1. **PASS_REAL fleet belum** — sesuai disiplin proyek (deploy live =
   kendaraan rilis signed + gerbang operator; VPS0 sendiri baru pulih dari
   insiden uplink dan masih beta.8 menunggu runbook pemulihan rilis).
2. **Unsigned `wg_pub`** — residu keamanan terdokumentasi (§B.3) + opsi
   hardening binder dengan analisis rolling-upgrade.
3. **STUN terhadap server publik** dari vantage produksi belum diuji
   (sandbox egress memblokir port 3478 — bukti `stun_err` pada test;
   mekanisme diverifikasi penuh dengan responder lokal asli).
4. **Engine ERROR log untuk peer tanpa endpoint** (warmup ping 5s) akan
   muncul di journal pada node yang peer-nya belum punya kandidat — noisy
   tapi jujur; perapiian level log dicatat sebagai item lanjutan.
5. **Relay mode sticky** — tidak ada probing balik ke direct otomatis
   setelah relay aktif (reset hanya saat snapshot berubah). Trade-off
   stabilitas; dicatat di dokumen.

**Risiko belum terselesaikan:** none blocking untuk merge branch; urutan
di atas adalah backlog hardening.

## E. Kompatibilitas & migrasi

- Konfigurasi lama 100% kompatibel: nol variabel .env wajib baru, nol
  perubahan properties/template, field wire additive (tanpa
  DisallowUnknownFields di seluruh repo — diverifikasi), binder signature
  tidak berubah, node lama ↔ controller baru dan sebaliknya tetap bekerja
  (overlay aktif hanya jika KEDUA sisi membawa field wg).
- Upgrade/repair tidak menghapus `wg_identity.json`/`wg_alloc.json`
  (file state unknown di-preserve — bukti audit installer).
- Migrasi IPIP: tidak ada konfigurasi IPIP produksi untuk dibersihkan
  (audit); tidak ada dua sistem routing aktif (§B.2).

## F. Laporan status akhir sesi

Kriteria §19 diperiksa satu per satu: 1 ✅ (native, no external app), 2 ✅,
3 ✅, 4 ✅ (signed-snapshot authorization), 5 ✅ (lab), 6 ✅ (lab; prefer +
fallback jujur), 7 ✅ (direct prioritas), 8 ✅ (STUN+relay, sesuai kemampuan
jaringan), 9 ✅ (lab), 10 ✅, 11 ✅ (regresi hijau), 12 ✅ (untouched),
13 ✅ (invarian auditor terjaga), 14 ✅ (tidak ada IPIP aktif; tanpa konflik),
15 ✅ (state durable + test persistensi), 16 — setiap hasil penting di atas
berasal dari pengujian aktual yang hasilnya dicatat apa adanya, termasuk
lima bug yang ditemukan test. **Pernyataan jujur proyek tidak berubah:
INI BUKAN klaim selesai-nya seluruh mandat sampai PASS_REAL fleet
terbukti lewat deploy signed** — yang menunggu keputusan operator, sama
seperti semua perubahan produk proyek ini sebelumnya.

BETA_READY NO / VPSxxx LOCKED / G3 FAIL honest — TIDAK diubah oleh sesi
ini (sesi ini adalah fitur jaringan internal, bukan jalur distribusi
measurement).
