# Handoff klien web lewat HTTP 307

**Status:** USULAN. Terbukti di lab, belum dipasang di produk, belum diizinkan di produksi.
**Branch:** `g3/web-handoff-307`.
**Bentuk konkret dari:** SAED, untuk keluarga klien web
([addendum 18 Desember §4](../context/OPERATOR_DECISION_ADDENDUM_2026-12-18_NETWORK_ENTROPY.md),
[server-advertised-endpoint-delegation.md](server-advertised-endpoint-delegation.md)).

Bacaan terkait: [laporan analisis](../../report/2026-12-31-g3-web-handoff-analysis.md) ·
[matriks semua klien](../research/all-client-distribution-matrix.md) ·
[bukti](../../report/evidence/g3-web-handoff-2026-12-31/README.md) ·
[lab](../../tests/web-handoff/README.md) ·
[keputusan operator](../context/OPERATOR_DECISION_ADDENDUM_2026-12-31_ALL_CLIENTS.md)

## 1. Ringkasan

Server terdaftar (VPS-1, Server ID 75239) menjawab `GET /download` dan `POST /upload`
dari halaman speedtest.net dengan `307 Temporary Redirect`. Alamat tujuannya adalah
hostname anggota swarm. Browser lalu membuka koneksi sendiri ke node itu. VPS-1 tidak
menerima, menyimpan, atau meneruskan payload yang dilayani node lain.

```
   browser, halaman resmi speedtest.net, tidak diubah
      |
      |  1. GET /download, POST /upload            jawaban: 307 + Location
      v
   VPS-1  speedtest.lumajangnetworks.my.id:8080    jalur dispatch, HTTP/2, tanpa payload
      .
      .   2. browser membuka koneksi sendiri; payload langsung, dua arah
      +--> VPS-1  <hostname node VPS-1>:8080       jalur payload, HTTP/1.1
      +--> VPS-0  speedtest.yapsidarussalam.or.id:8080
      +--> VPS-2  kudus.an-group.my.id:8080

   antar-node hanya metadata: UUID sesi dan hitungan byte
```

Mesin web resmi tetap mencatat satu sesi, satu server (75239), satu UUID.

## 2. Aturan proyek dan cara desain ini memenuhinya

| Aturan | Pemenuhan |
|---|---|
| Klien resmi tanpa modifikasi (CONTRACT §0.7) | Mengikuti 307 adalah perilaku bawaan browser, di bawah kode mesin Ookla |
| Tanpa relay, proxy, atau tunnel payload, termasuk satu arah (V34 §2, V55-05) | Setiap byte payload berjalan antara browser dan node yang melayani. Diukur per pasangan mesin, bukan diasumsikan |
| Tanpa DNS, BGP, anycast, NAT steering, MITM (addendum 18 Desember, V34 §2) | Tiap node memakai hostname, IP, dan sertifikatnya sendiri |
| Tanpa delay PONG, error palsu, atau penambahan trafik (V34 §2) | 307 adalah jawaban yang benar, bukan error. Upload wajib lewat HTTP/2 dengan jendela kecil (§3.3); tanpa itu isi upload terkirim dua kali |
| Hanya port 8080 (V55-03) | Dua jalur dibedakan lewat SNI di port yang sama |
| Klien tidak perlu token baru (V34 §5.4) | Sesi dikenali dari `guid` yang memang dikirim mesin web |
| `SPEEDTESTSERVER_EDGE_URL` tetap CONFIG_INVALID, tanpa payload lewat Cloudflare | Tidak disentuh. Tujuan handoff hanya anggota swarm bertanda tangan |
| Batas evaluator dan empat kombinasi tidak berubah (CONTRACT §0.7) | Tidak disentuh |

Yang masih memerlukan keputusan operator ada di §6.

## 3. Perilaku di kabel

### 3.1 Dua jalur di satu port

| | Jalur dispatch | Jalur payload |
|---|---|---|
| Hostname (SNI) | hostname terdaftar | hostname node itu sendiri |
| ALPN | `h2`, `http/1.1` | tidak ditawarkan, HTTP/1.1 |
| Isi | `/hello`, `/hi`, `/getip`, `/capabilities`, `/ping`, 307 untuk payload | `/download`, `/upload` |
| Klien tanpa ALPN (CLI, aplikasi) | jalur native, tidak berubah | jalur native, tidak berubah |

**Sertifikat jalur payload tidak boleh mencakup hostname terdaftar.** Browser
menggabungkan dua hostname ke satu koneksi HTTP/2 bila sertifikat dan IP-nya sama. Di lab
hal itu membuat kombinasi 012 hanya mencapai dua node. Sertifikat wildcard memicu masalah
yang sama.

WebSocket (`/ws`) tetap memakai koneksi HTTP/1.1 terpisah, karena server tidak
mengumumkan extended CONNECT. Ping, loaded latency, dan `UPLOAD_STATS` tetap ke VPS-1.

### 3.2 Download

`GET /download?size=…&guid=…` dijawab 307 ke node pelayan. Redirect ke origin lain
membuat browser mengirim `Origin: null`. Node pelayan harus menjawab
`Access-Control-Allow-Origin: null`, dan hanya untuk sesi yang didelegasikan kepadanya.

### 3.3 Upload

307 mempertahankan metode dan isi, jadi browser mengirim ulang `POST` ke node pelayan.
Agar isi itu tidak lebih dulu masuk ke VPS-1:

1. Jalur dispatch wajib HTTP/2. RFC 9113 §8.1 mengizinkan server menjawab sebelum isi
   permintaan selesai. Lewat HTTP/1.1 browser menghabiskan isi dulu: pada uji tanpa
   latensi, VPS-1 menerima 775 MB yang terbuang.
2. Jendela terima per stream 16 KB. Dengan bawaan Go, 14 sampai 15 MB awal upload tetap
   masuk ke VPS-1 pada kombinasi 02. Dengan 16 KB, seluruh kiriman klien ke VPS-1 tinggal
   0,4 MB per sesi di Chromium dan Firefox dan 1,3 MB di WebKit, termasuk header, ping,
   dan kontrol. Awal upload itu dibuang, bukan dilayani, tetapi harus dicatat terbuka.
3. Payload bagian VPS-1 sendiri lewat jalur payload, supaya tidak terkena jendela kecil
   itu.

### 3.4 Hitungan upload

Angka upload yang dilihat pengguna berasal dari `UPLOAD_STATS` di VPS-1. VPS-1 harus
menjumlahkan byte yang diterima node lain. Dengan refresh 50 ms di lab, evaluator membaca
102 sampai 108%. Dengan refresh 1 detik seperti cache produk sekarang
(`lossQueryCacheTTL`), kombinasi 02 pernah mencapai 114,5%, tepat di bawah batas evaluator
115%.

### 3.5 Hubungan dengan temuan V61 (edge penyedia VPS-1)

[V61](../../report/2026-12-31-v61-execution.md) membuktikan bahwa edge penyedia VPS-1
memutus setiap sesi yang balasannya datang dari jalur lain dengan alamat VPS-1. Itu
menutup C-3' di 75239 untuk kedua arah. **Handoff 307 tidak melewati jalur itu:** browser
membuka koneksi baru ke node pelayan, dan node menjawab dari alamatnya sendiri. Tidak ada
paket yang meminjam alamat VPS-1. Ini desain, belum diuji di fleet nyata.

Dua akibat untuk implementasi:

- Sesi harus dikenali dari `guid`, bukan IP klien. Edge itu mengganti alamat semua klien
  menjadi `.249`, jadi VPS-1 dan node pelayan melihat IP klien yang berbeda.
- Jendela HTTP/2 tetap membatasi awal upload walaupun edge menampung data TCP, karena
  pembatasnya ada di lapisan aplikasi.

## 4. Saat ada yang gagal

- **Tidak ada node pelayan yang sehat:** VPS-1 melayani sendiri di hostname terdaftar,
  persis seperti sekarang. Itu satu-satunya fallback. Tidak ada relay.
- **Node mati di tengah sesi:** VPS-2 dimatikan paksa di tengah download, sesi tetap
  selesai dengan dua node sisanya. Byte yang terpotong dicatat sebagai
  `dl_interrupted`, bukan dibulatkan.
- **Fitur dimatikan:** VPS-1 berhenti mengirim 307 pada permintaan berikutnya. Tidak ada
  keadaan yang tertinggal di klien, karena jawaban 307 memakai `Cache-Control: no-store`.

## 5. Irisan implementasi

Semua irisan bawaannya OFF. Kerjakan berurutan; tiap irisan boleh digabung sendiri.

| Irisan | Isi | Berkas | Selesai bila |
|---|---|---|---|
| **S0** (selesai di branch ini) | Pesan upload WebSocket yang terpecah dihitung sebagai satu. Memperbaiki hasil upload Microsoft Edge, berlaku juga tanpa handoff | `internal/native/ws.go`, `mux.go` | `ws_fragment_test.go` lulus; perilaku sama dengan referensi 2.11.5.2 |
| **S1** (hook siap, belum dipasang) | Catat `dl_done`/`ul_done` jalur web per UUID sesi: pasang `Options.WebEvent` ke `MetricsSink` | `cmd/speedtestserver/main.go`, dekat `httpapi.New` | Sesi web di satu node terbaca evaluator dengan UUID dan byte, bukan `sessions=0` |
| **S2** | Jalur dispatch HTTP/2 di hostname terdaftar dan jalur payload dengan sertifikat sendiri | `internal/native` (`TLSNextProto` siap), `cmd/speedtestserver/main.go` (`buildTLS`) | Kiriman klien ke VPS-1 pada kombinasi 02 di bawah 0,5% dari upload sesi, dan byte yang dibuang tercatat di metrik; regresi CLI dan WebSocket sama byte demi byte |
| **S3** | Delegasi bertanda tangan: VPS-1 memberi tahu node pelayan UUID sesi, penerbit, dan masa berlaku. Node menjawab `DelegatedSession` dari situ | `internal/swarm`, `internal/control/node_mux.go` | UUID yang tidak dikenal, kedaluwarsa, atau tidak bertanda tangan tidak pernah mendapat `Origin: null`; jumlah sesi dibatasi |
| **S4** | Pilih tujuan: hanya anggota sehat, hostname dan TLS terverifikasi, kapasitas sebagai bobot. Selain itu layani lokal | `internal/swarm`, `internal/control` | Node yang ditarik tidak lagi mendapat 307; tanpa kandidat, sesi tetap selesai di VPS-1 |
| **S5** | Hitungan upload lintas node yang lengkap dan cepat. VPS-0 kini dilewati `peerLossCandidates` karena perannya controller | `internal/swarm/lossmeta.go` | UL cocok dalam batas evaluator pada keempat kombinasi lewat kanal produk, bukan pengganti lab |
| **S6** | Cara nonpublishing untuk klien web pada node nyata | `tests/`, runbook | Bukti jaringan bahwa tidak ada hasil tersimpan (K4) |
| **S7** | Jalankan `tests/web-handoff` di CI sebagai job LAB tersendiri | `.github/workflows/ci.yml` | Empat kombinasi PASS di Chromium dan Firefox pada SHA kandidat |
| **S8** | Sesi nyata di fleet, urutan 12, 02, 01, 012 | laporan dan bukti | Keempat kombinasi PASS pada kandidat yang sama |

Catatan untuk pelaksana:

- **Versi Go.** Mengecilkan jendela HTTP/2 dengan pustaka standar memerlukan
  `http.HTTP2Config`, yang baru ada di Go 1.24. `go.mod` dan CI masih Go 1.23. Pilihannya
  menaikkan toolchain, atau menambah `golang.org/x/net/http2` dengan alasan tertulis
  (CONTRACT §0.5).
- **Urutan S8.** Mulai dari kombinasi 12: VPS-1 dan VPS-2 sudah `beta.9`, VPS-0 masih
  `beta.8` (Q-V61-3). VPS-0 berada di belakang router rumah dan IP publiknya berganti.
  Handoff memakai hostname, jadi yang perlu dijaga hanya DDNS dan TCP 8080. Listing 16143
  yang hilang (Q-V61-2) tidak memengaruhi peran VPS-2 sebagai node pelayan.
- **Hostname kedua.** VPS-1 perlu hostname node sendiri yang mengarah ke IP-nya, dengan
  sertifikat terpisah. Lab memakai nama contoh `node1.lumajangnetworks.my.id`.
- Dispatcher dan kanal metadata di `tests/web-handoff/labnode` adalah contoh perilaku,
  bukan kode untuk disalin: kanalnya HTTP biasa tanpa tanda tangan.

## 6. Keputusan yang masih terbuka

| Kode | Yang diputuskan | Keadaan |
|---|---|---|
| K1 | Sesi klien web resmi sah untuk G3 | Disetujui operator dengan syarat: berlaku untuk semua jenis klien tanpa pengecualian. Cara membaca syarat itu perlu ditegaskan, lihat [addendum](../context/OPERATOR_DECISION_ADDENDUM_2026-12-31_ALL_CLIENTS.md) |
| K2 | Endpoint terdaftar boleh menjawab 307 ke anggota swarm. Menyentuh pembekuan migrasi hybrid direct-edge (CONTRACT §9) dan aturan bahwa klien tidak diminta menggabungkan hostname (Constitution §1.16) | Belum disebut operator |
| K3 | ALPN `h2` di jalur web sebagai deviasi terdaftar dari paritas TLS V21 | Belum disebut operator |
| K4 | Cara nonpublishing untuk klien web (V45 P1 dan P4 hanya mencakup CLI) | Belum disebut operator |
| K5 | Konfirmasi Ookla bahwa payload server terdaftar boleh dilayani host lain (V55-07) | Belum ada |

Sampai K2 sampai K5 diputuskan, agen boleh mengerjakan kode dan lab dengan bawaan OFF,
dan tidak boleh menyalakannya di fleet.

## 7. Batas desain ini

- Tidak mengubah apa pun untuk CLI dan aplikasi. Keduanya tidak memakai HTTP saat
  mengukur, jadi tidak pernah melihat 307.
- Tidak membagi upload Microsoft Edge: mesin web memakai WebSocket di sana, dan browser
  tidak mengikuti redirect untuk WebSocket.
- Halaman di browser ponsel tidak punya tahap upload, jadi yang terbagi hanya download.
- Ping dan loaded latency diukur ke VPS-1, sementara bebannya di node lain. Angka loaded
  latency tetap mencerminkan antrean di sisi pengguna, tetapi tidak antrean di node lain.
