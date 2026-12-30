# Bukti lab: handoff 307 untuk klien web resmi (G3)

Status: LAB. Bukan PASS_REAL, bukan kode produk, tidak untuk digabung langsung ke `main`.
Basis: SpeedtestServerSwarm commit 1419c20d50448a1b68f44308414df81e34e6ed90 (v1.6.0-beta.9).

## Isi

- `hasil/RINGKASAN.md`: semua run dalam satu tabel.
- `hasil/<run>/evaluator.json`: keluaran `sessioneval judge` dari repo, tanpa perubahan pada evaluator.
- `hasil/<run>/metrik-vps*.jsonl`: catatan byte tiap node. `trafik-jaringan.json`: byte per pasangan mesin di jaringan lab.
- `prototipe-lab-307.patch`: prototipe jalur web (`git apply` bersih di atas commit basis).
- `harness/`: driver browser, emulator jaringan, dan skrip penilaian.

## Yang diuji

Chromium 159.0.8154.112 menjalankan halaman dan bundle resmi speedtest.net dari arsip repo
(`report/evidence/v53-mandate/agent2-web/raw/`, SDK 3.1.3, sha256 bundle
3d1f6c24452be1841184e91f506c73d2430fc2138d4df1f9954631b69725939d). Server 75239 dipilih manual lewat antarmuka.
Klien dan tiga node berada di empat namespace jaringan terpisah tanpa rute ke internet.

Instrumen lab yang tidak boleh masuk produksi: sertifikat lab, aturan resolver Chromium, server halaman arsip,
dan penolakan simpan hasil (HTTP 503). Tidak ada hasil yang terkirim ke Ookla.

## Cara mengulang

1. Terapkan patch pada salinan repo, lalu `go build -o bin/labnode2 ./cmd/labnode` dan `go build -o bin/sessioneval ./cmd/sessioneval`.
2. Build emulator di `harness/wan`. Buat CA dan sertifikat lab sendiri; kunci tidak disertakan.
3. Skrip memakai jalur `/home/claude/lab` dan `/tmp/nsx.py`. Sesuaikan dengan mesin Anda.
4. Contoh kombinasi 02, desain akhir (argumen untuk node VPS-1):

       -h2 -h2win 16384 -h2sni speedtest.lumajangnetworks.my.id -cert2 <sertifikat hostname node VPS-1>
       -dl https://speedtest.yapsidarussalam.or.id:8080=1,https://kudus.an-group.my.id:8080=1
       -ul (sama seperti -dl)
       -peers 203.0.113.10:18080,203.0.113.2:18080

5. Nilai dengan `harness/judge.sh <run>`. Satu-satunya perubahan metrik: nama event lab `handoff` diganti `http_req`,
   event kontrol yang sudah dikenal evaluator.

## Catatan jujur

- Satu run awal kombinasi 012 pada desain akhir hanya mencapai dua node. Browser menggabungkan koneksi karena dua
  hostname VPS-1 memakai satu sertifikat. Data run itu tertimpa oleh run ulang dengan nama yang sama (`s012`).
- Hitungan upload antar-node memakai HTTP sederhana tanpa tanda tangan. Produk harus memakai kanal P2P bertanda tangan.
- `quic-go` di patch hanya untuk uji Alt-Svc (`alt*`). Handoff 307 tidak membutuhkannya.
- Tes `internal/httpapi`, `internal/sessioneval`, dan `cmd/sessioneval` lulus dengan prototipe. Di `internal/native` satu tes,
  `TestDialClassificationSeparatesRefusedFromTimeout`, gagal di mesin lab ini, dan gagal juga pada repo asli tanpa patch.
