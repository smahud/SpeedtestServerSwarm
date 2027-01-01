# PROPOSED operator decision addendum — BINARY-ONLY PRODUCTION DEPLOYMENT (V70-3E, 2027-01-02)

> Status: **DRAFT untuk keputusan operator — belum LOCKED.** Dokumen ini
> disiapkan sesuai mandat V70-3E Part 22.10 tanpa mengubah otoritas
> sebelumnya. Penguncian formal hanya berlaku setelah persetujuan eksplisit
> operator.

## Usulan keputusan

Seluruh node produksi (termasuk Controller) tidak boleh menjadi build
environment untuk project ini. Jalur satu-satunya:

    install runtime dependencies → download signed executable →
    verify → install → start → auto-enroll → ready

## Hasil audit jalur (sesi V70-3E, main `2d5dfb6` + koreksi sesi ini)

| Jalur produksi | Build? | Temuan |
|---|---|---|
| `install-node.sh` / `install-controller.sh` | TIDAK | launcher ber-pin sha256 → unduh `install-core.sh` terverifikasi; tanpa kompilasi |
| `installer/install-core.sh` | TIDAK | biner diunduh + diverifikasi terhadap manifest Ed25519 ter-tanda-tangan + sidecar; tanpa `go build`/`git clone`/compiler-install |
| `auto-update.sh` | TIDAK | signed update + LKG rollback + anti-rollback + single-flight; tanpa fallback build |
| `installer/guest-provision.sh` | TIDAK (worker CF) | deploy Guest Worker via API Cloudflare (jalur discovery, bukan daemon) |
| `tools/build-release.sh` | YA — disengaja | jalur build EKSTERNAL (developer/CI), deterministik + ter-tanda-tangan; tidak dijalankan pada node produksi |
| `install.sh` | YA — dev wrapper | mengharapkan biner hasil build lokal; **bukan** jalur produksi; bagian README "Building and testing" berlabel developer |

Defect nyata ditemukan & ditutup sesi ini: installer dapat melanjutkan
upgrade meski salinan rollback gagal dibuat (WARN + continue) — kini
**fail-closed** (INSTALL_FAILED; biner lama dibiarkan utuh); regresi K10
menutupnya (dua arah: state read-only → ditolak; state writable → upgrade
bersih + rollback point tercatat).

## Ruang lingkup larangan yang diusulkan (node produksi)

`go build` / `go install` project, resolusi modul Go, kompilasi GCC/Make
project, checkout sumber untuk build, fallback build lokal, unit/race/scale
test berat sebagai bagian instalasi, pembuatan artifact rilis, penandatanganan
dengan kunci privat rilis. Berlaku untuk installer, updater, workflow
maintenance Controller terkait deployment, repair/bootstrap script, dan
jalur instalasi legacy. Developer/build environment tetak boleh menjalankan
kompilasi dan test (CI/build eksternal).

## Kunci penandatanganan rilis

Tetap OFFLINE di tangan operator (kit keypair #4). Kunci privat tidak
pernah berada di node produksi maupun repository. Sesi ini tidak
menerbitkan kandidat rilis dari main (perubahan main = hardening installer
+ dokumen; S4 tetap di branch — lihat laporan eksekusi); penerbitan rilis
berikutnya mengikuti kanonik: build eksternal → tanda tangan → publikasi
dengan otorisasi rollout operator.

## Yang dibutuhkan operator untuk mengunci

1. Setujui/ubah draft ini → status LOCKED mengikuti pola addendum
   sebelumnya.
2. Konsol provider untuk RCA VPS1 (laporan terpisah sesi ini).
3. Keputusan K2–K5 (tetap prasyarat produksi lane web delegasi).
