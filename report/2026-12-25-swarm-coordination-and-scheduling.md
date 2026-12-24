# 2026-12-25 — V42 — Koordinasi & penjadwalan Swarm: desain, bukti, dan pemisahan control/data plane

**Sesi:** V42 · **Metode:** audit sumber (`internal/swarm`,
`internal/control`, kawat daemon) + sintesis bukti register (uji unit
hijau matriks lokal; uji race hijau; bukti runtime fleet baca-saja
sesi ini — degraded-mode controller-outage). Mandat §6.3 dijawab
per-butir §2.

## 1. Inventaris mekanisme koordinasi (apa yang node SALING bisa)

| Mekanisme | Implementasi | Fungsi |
|---|---|---|
| Enrollment (challenge→join, retry backoff) | `agent.go` enrollLoop | masuk NetworkID; re-enroll pasca-restart |
| Heartbeat bertanda-tangan (seq durable serial, Binder ed25519) | `heartbeatOnce` (L920) | liveness + health jujur + kapasitas terukur + ringkasan loss per sesi + ack directive |
| Direktive pemeliharaan (pending-until-acked, supersede/expiry/audit — F28) | `control/api.go` + `queueDirectiveLocked` | kanal pengiriman tugas bertipe (drain/resume/restart/repair/route) |
| Penjadwal route-lease otomatis berbobot kapasitas | `routescheduler.go` (L97 scheduleRouteLocked) | controller-satunya otoritas lease; healthy+reachable+workerCapable → lease bertanda-tangan (WeightDL/UL bukti 0.1 Mbps); hilang eligibilitas → withdraw |
| P2P gossip anti-entropy (push-pull, dedup, rate-limited) | `gossip.go` GossipState + Gossiper | node bertukar snapshot membership TER-TANDA-TANGAN controller — berjalan di SEMUA state agen (outage controller tidak membekukan pengetahuan P2P) |
| Sensus P2P per-UUID (peer loss/upload census) | lossmeta.go + PeerCensus | pembanding guard F04; metadata saja |
| Merge metadata loss/upload antar-worker | RemoteLossLookup/RemoteUploadLookup (netgauge.go) | PLOSS/UPLOAD_STATS koheren lintas worker via heartbeat — METADATA, nol payload |
| Locator master (rev, guest locator) + bootstrap guest | `master_locator.json` + control/locator.go | penemuan kembali controller pasca-outage |
| Pemeliharaan keanggotaan (epoch, revoked, leave, sweep stale) | api.go + registry | konsistensi registry |
| Fail-fast lifecycle | StartSuspended/Suspend/Resume (mux.go) | drain durable = port tertutup sejak momen pertama |

## 2. Jawaban eksplisit pertanyaan mandat §6.3

| Pertanyaan | Jawaban + bukti |
|---|---|
| Membagikan kondisi kesehatan? | YA — selfHealth jujur (draining/degraded/healthy; healthy hanya bila enrolled DAN native Ready nyata — F29) dikirim setiap heartbeat; node lain menerima via snapshot bertanda-tangan (gossip). |
| Membagikan kapasitas aktual? | YA — CapacityDL/UL dari ThroughputTotals terukur nyata (counter atomik plane native) + WeightDL/UL pada lease; terlihat pada registry fleet (V36: kapasitas per node tercatat). |
| Membagikan serving eligibility? | YA — route lease applied+unexpired = ServingEligible; eligibility dihitung controller dari (health, reachable, workerCapable); AnnouncedForVIP(vip) membedakan "tidak ada peer yang seharusnya serving" vs "peer announced tapi nol-bagi" (guard F04 memakai ini). |
| Menyinkronkan membership? | YA — heartbeat membawa snapshot rev; gossip anti-entropy menyebar; stale-route sweep saat load; epoch/rev monoton. |
| Mengetahui node aktif/tidak aktif? | YA — heartbeat last_seen + reachable probe async (probeReachable) + self record controller (UpdateSelfCapacity → probe sama seperti member lain — F02 V18). |
| Mendeteksi node mulai overload? | YA sebagai metadata — heartbeat membawa kapasitas+health; TIDAK ada auto-shed saat ini selain drain manual (kebijakan auto-shed = item pasca bukti X1/P5, lihat laporan distribusi §D). |
| Mengatur pembagian pekerjaan yang benar-benar bisa dilaksanakan server? | YA pada objek yang sah: eligibilitas serving + bobot announcement + admission lokal (gate/port). TIDAK pada arah koneksi klien (RE-6 tertutup). |
| Menghindari double allocation? | YA pada kanal kendali: lease per-node tunggal (rev/supersede, satu pending directive per node, OpID penulis tunggal V16-23, rollback persist penuh V16-04). |
| Menghindari pekerjaan masuk ke node tidak sehat? | YA — scheduler withdraw saat eligibilitas hilang; drain → StartSuspended; gate F02 menolak semuanya; (bukti runtime sesi ini: node yang agent-nya `pending` TETAP melayani karena plane native sehat — perilaku desain, lihat bawah). |
| Melakukan recovery? | YA — enrollLoop backoff (terverifikasi runtime: loop retry masih hidup ±02:16 WIB saat controller down); resume-ack lifecycle test hijau; locator rev; membership recovery (V36: re-enroll epoch 35 setelah restart). |
| Tetap beroperasi saat Controller tidak tersedia? | **YA — BUKTI RUNTIME FISIK PERTAMA (V42-obs, baca-saja):** controller VPS-0 tidak terjangkau sejak ±22 Des; KEDUA node pekerja tetap melayani `/hello` 200, listener utuh, biner manifest-cocok; agen degraded ke `pending` dan loop retry tetap hidup; snapshot P2P bertahan di registry lokal. Ini persis degradasi yang didesain ("native service runs regardless"; START_HERE §2). |

## 3. Pemisahan tegas control plane vs measurement data plane (mandat §6.3 akhir)

- **Control plane (boleh antar-node):** heartbeat (health/capasitas/loss
  metadata), snapshot membership bertanda-tangan, direktive, route
  lease, sensus P2P, locator, audit. Semua bermuatan METADATA.
- **Measurement data plane (TIDAK BOLEH transit node lain):** payload
  DOWNLOAD/UPLOAD/UDP-loss dilayani langsung oleh node pemilik koneksi.
  Dijamin oleh: (i) relay dihapus dari produk (F01; kunci
  `STS_DISTRIBUTOR*` = CONFIG_INVALID exit 78), (ii) fleet
  diverifikasi bersih (V36; bertahan reboot), (iii) guard F04 menutup
  sesi terkonsentrasi bila sensus membuktikan nol-bagi, (iv) merge
  lintas-worker untuk PLOSS/UPLOAD_STATS adalah metadata via heartbeat,
  bukan payload.
- Verifikasi sesi ini: journal node TIDAK memuat baris
  relay/distribution (V36 evidence tetap berlaku; probe baca-saja
  ulang menunjukkan banner startup bersih 2026-12-22/18 tanpa DATAPLANE).

## 4. Algoritma penjadwalan yang aktif hari ini + kejujuran

- Aktif: lease scheduler capacity-weighted (NormalizeWeight arah-lemah;
  penyegaran pada <½ TTL atau Δweight ≥2 langkah; supersede hanya bila
  keputusan berubah; pending non-route TIDAK ditimpa).
- Konsistensi/partisi: snapshot signature-verified (peer jahat tidak
  bisa menempa); F23 skip rev sama; gossip berjalan di semua state.
- Catatan jujur: dengan controller DOWN, lease baru tidak terbit;
  lease terapan habis via routeLeaseLoop (15 s) → serving gate akan
  gagal-tertutup untuk node yang memakai gate F02 — desain fail-closed
  yang benar; node fleet saat ini TIDAK memasang STS_SERVING_GATE
  (mode dev default) sehingga plane pengukuran tetap terbuka — pilihan
  konfigurasi operator yang sah dan tercatat.

## 5. Vonis

Mekanisme koordinasi Swarm pada baseline V41 **lengkap untuk seluruh
kebutuhan metadata** (health, kapasitas, eligibilitas, membership,
recovery, sensus, partition-tolerant gossip) dengan pemisahan
control/data plane yang bersih dan bukti runtime fisik baru untuk
ketahanan controller-outage. Yang tidak dimiliki koordinasi (dan tidak
boleh diklaim): kemampuan mengarahkan payload sesi klien — itu bukan
fungsi koordinasi melainkan fungsi protokol klien (lihat laporan
distribusi). Acceptance tidak berubah.
