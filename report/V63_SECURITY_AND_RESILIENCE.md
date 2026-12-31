# V63 SECURITY AND RESILIENCE — PHASE 5 (2026-12-31)

Eksekusi Part 5 + Part 7 (audit WG) + Part 8 (VPS0) + Part 10 (S0) mandat V63.

## 1. Audit ulang dua temuan V62 (Part 7) — pada HEAD 944d3a2

### Temuan 1 — WGR2 relay key dibagikan ke seluruh anggota via signed snapshot

**MASIH BERLAKU (diverifikasi ulang, kutipan kode):** `Member.WgRelayKey`
(`wg_rkey`, internal/swarm/swarm.go:77) berada DI DALAM payload snapshot yang
ditandatangani controller (`signedSnapshotLocked` → `signJSON`, api.go:1855-1901)
dan didistribusikan ke SETIAP anggota (enroll/heartbeat/sync/gossip); setiap
peer memasang kunci relay SETIAP anggota lain sebagai kunci verifikasi HMAC
frame-nya (`wgSpecsFromMembers` cmd/speedtestserver/wireguard.go:135-137 →
PeerSpec.RelayKey). Eksposur: kunci HMAC 32-byte per-anggota (bukan kunci
privat WG — tidak pernah keluar node; bukan kemampuan dekripsi). Implikasi:
anggota mana pun dapat MEMFORGE frame relay atas nama anggota lain
(HMAC valid + ts/nonce segar lolos WG-SEC-02) → roaming-cache poisoning relay
+ injeksi frame. WG-SEC-01 (attest wg1) menutup jalur node→controller;
temuan ini adalah celah member-vs-member yang berbeda.

**Desain perbaikan (lengkap, teraudit — implementasi = slice kode berikutnya):**
kunci tanda-tangan ASIMETRIS (WGR3): setiap node membuat pasangan ed25519
relay-sign lokal (disiplin wg_identity.json; privat tidak pernah keluar);
pub aditif `omitempty` menunggangi record ter-tanda-tangan (aman by-construction
seperti `wg_pub`); wire `"WGR3" | src | dst | ts | nonce | sig[64]` menggantikan
HMAC[32]; verifikasi = ed25519 terhadap pub snapshot; window kesegaran + nonce
ring TETAP (signature tidak menghentikan replay). Kompatibilitas rolling:
demux menerima kedua format selama transisi (pilih mode dari field record
peer), `wg_rkey` dihapus setelah floor versi; probe liveness tidak terdampak
(in-tunnel RPC); P0-C sealing tersedia sebagai varian simetris owner-only
bila dipertahankan. **Tidak diimplementasikan sesi ini** — perubahan wire
multi-komponen dengan rolling-upgrade; prioritas DL/UL dijaga (Part 7:
"jangan biarkan hardening menggeser distribusi").

### Temuan 2 — relay-view via HTTP publik tanpa transport terautentikasi

**MASIH BERLAKU + bug fungsional baru ditemukan:** `refreshRelayViews`
(wgtunnel.go:465-515) melakukan `http.Client.Get("http://" + endpoint +
"/swarm/v1/wireguard")` — plaintext, tanpa auth, ke route publik. Ekposur:
pembelokan input seleksi relay (RTT/load) oleh on-path attacker + enumerasi
topologi. **Bug fungsional:** endpoint anggota berformat `https://host:8080`
(validEndpointPolicy mensyaratkan skema) sehingga konkatenasi menghasilkan
`http://https://…` — fetch ini kemungkinan TIDAK PERNAH berhasil di produksi
(view relay selalu kosong; relay men-skor via rttUnknownPen saja). Nol
coverage test jalur fetch (audit).

**FIXED SESI INI (kode + test):** fetch dipindah ke **in-tunnel RPC**
(`s.rpc.Call(ip, GET, /swarm/v1/wireguard)`) — terautentikasi by-construction
(tunnel-IP↔pubkey dari snapshot); respons caller-matched (replay tidak bisa
mendarat); **`issued_at`** baru pada Status ditolak bila lebih tua dari TTL
view (V63 "freshness"); issued_at==0 (peer versi lama) diterima demi rolling
upgrade; **tanpa fallback plain-HTTP** (relay tanpa handshake segar memang
tidak eligible). Helper `PeerTunnelIPByNode`; guard pingInFlight; jitter.
Test baru: 2 unit decode (fresh/stale/zero/garbage) + 1 integrasi 3-node
NYATA (A menarik view B in-tunnel; RTT(B→C) terbukti sampai). Suite wgtunnel
penuh hijau (+race).

## 2. Rekonsiliasi VPS0 Node Intelligence (Part 8.1) — DIEKSEKUSI

Lihat [V63_BASELINE_AUDIT.md](V63_BASELINE_AUDIT.md) §3. Hasil live:
`class:hnode / state:operator_confirmed` (deklarasi operator V57);
backup dibuat lebih dulu; VPS1/VPS2 tak tersentuh; VPS0 bukan F-Node.

## 3. Part 10 — S0 WebSocket fragmented-upload counting (cherry-pick)

- **Defek pada main (terkonfirmasi):** `readWSFrame` membuang FIN
  (ws.go:326-327 `_ = fin`); lane raw-upload menghitung PER FRAME dan menjawab
  per frame ⇒ pesan 1-logis-K-frame = K jawaban (1 OK + K-1 ERROR), registry
  hanya menerima byte frame pertama. Bukti diferensial pinned-reference
  (branch g3): 9 baris menyimpang — mis. 2-frame: referensi `["OK 100000"]`
  vs main `["OK 50000","ERROR"]`; 4-frame `["OK 25000","ERROR"×3]`; ping
  di tengah pesan: referensi `["OK 50003"]` vs main `["OK 50000","ERROR"]`;
  close-frame dijawab "ERROR" (Chromium melaporka koneksi gagal). Efek
  nyata: klien web Edge menghitung ~1 jawaban/paket ⇒ overcount throughput
  (lab branch: 235,4 Mbps vs referensi 49,7 Mbps).
- **Cherry-pick `adfe6b2` (slice S0 murni):** parent-nya byte-identik dengan
  main pada ws.go; NOL kode 307/handoff; berisi: propagasi FIN + loop
  akumulasi sampai FIN (limit per-frame tetap), close-frame → `writeWSClose
  1000`, jalur interrupted (`ul_interrupted` + `ws_frame_oversize` + RST),
  mux `/ws?` pada lane plain (paritas lane TLS), 4 test branch.
- **Regresi tambahan V63 (2 test baru):** interleave control frame — semantik
  REFERENSI (ping payload dihitung, FIN ping mengakhiri pesan: OK 50010 =
  7+50000+3; NGP-21 full-frame-length termasuk prefix `UPLOAD `); negative —
  N pesan terpisah TIDAK pernah digabung (N jawaban individual). Suite native
  penuh hijau (+race).
- **307/handoff TETAP OFF** (branch G3 tetap tertahan gerbang operator; tidak
  diaktifkan di fleet; tidak di-merge seluruhnya).

## 4. Temuan live baru + fix: atribusi `/download` web

Lihat [V63_DL_REAL_FLEET_EXECUTION.md](V63_DL_REAL_FLEET_EXECUTION.md) §3 —
murni observability (respons byte-identik), 2 test regresi, mengaktifkan
standar bukti per-sesi web dua arah pasca-rilis.

## 5. Resilience (ringkas, tidak berubah)

- Fungsi existing yang lulus dipertahankan: updater transaksional + LKG
  sidecars; installer lab; serving-gate B6; rollback dsr-lab; WG lifecycle
  independence; scale matrix CI asli (100-node).
-Concurrency/jitter discipline tetap (V62 learnings); tidak ada threshold
 evaluator yang disentuh.

## 6. Antrean keamanan pasca-sesi

1. **WGR3** (implementasi desain §1) — slice kode berikutnya, P0 keamanan WG.
2. Tinjauan keamanan independen WGR2/attest (WG-SEC-06) — operator gate.
3. Deployment kendaraan rilis berikutnya membawa: S0 + relay-view in-tunnel +
   atribusi /download + `enabled:false` NI (V60) + `stun_err` kosmetik —
   kandidat beta.11 (keputusan operator).
