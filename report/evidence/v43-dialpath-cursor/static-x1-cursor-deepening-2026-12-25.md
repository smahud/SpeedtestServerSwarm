# V43 static deep-dive — mesin dial 1.3.0.102: kursor dua-famili, cache DNS per-famili, dan rantai advance ke alamat berikutnya (2026-12-25)

Class: STATIC-OBSERVED. Pinned binary `84645c4e3daa44787ede1dc8225abcbb
bc71b42703634a1dea3bf1bf1b63442f` (CLI 1.3.0.102) dan `31f1124c5ab8acdae
6b9fe1741e704df420f9f2e7d429679fabe62075453c051` (CLI 1.2.0.84),
keduanya diverifikasi segar dari kanal resmi (tarball sha256 ==
SHA256SUMS V40: `5690596c…`/`e0ab79b6…`), **nol eksekusi biner klien**
(hanya curl-download + sha256 + strings/objdump/readelf — disiplin
AUD-36/44 dipegang). Lingkungan: GNU objdump (Binutils) 2.44. Listing
objdump penuh 1.3.0.102 (388.340 baris) dibuat dan dicerna sesi ini —
sha256 `2a8a8fb9529bb268face9ac91972f9effd1782fdf42c3def03cba352ee4a
edad` (tidak dikomit; hanya ekserp fungsi kunci yang dilampirkan:
[dialsetup_107dfe-108a37.disasm.txt](dialsetup_107dfe-108a37.disasm.txt),
sha256 `1d249c250ea6a4f10a6957896cfc82b49b06978ba4c87bd728f32f0aacc176
01`).

Lanjutan langsung register V40 §1 (yang berhenti pada "async callback
registration pattern … prevented full caller-side tracing"). Sesi ini
menutup celah itu dan menurunkan pertanyaan X1 menjadi SATU pivot
tertentutup.

## 1. Pola registrasi V40 terurai: tag string, bukan vtable misterius

- Slot `.data` `0x208e80` yang di-`lea` pada 0x10803f berisi pointer ke
  string **"HAPPY-EYEBALLS"** (.rodata 0x1ac5b5; tetangganya "HTTP-PROXY"
  0x1ac5c5, "HAPROXY" 0x1ac5d5 — tabel tag sumber-koneksi). Panggilan
  `call 0xe935f` pada 0x108065 adalah REGISTRASI KANDIDAT dengan tag,
  bukan indirect-call GOT: `0xe935f` mengalokasikan node 0x28 byte
  `{tag@0, next@8, obj@0x10}` dan mengembalikan node itu lewat out-param
  (exit 0x1b bila alokasi gagal).
- `0xe93a2` (konstruktor yang sama-sama terdaftar pada tabel preferensi
  famili 0x1fdc80 `{e93a2:3, e93a2:0x103, e947a:6, e947a:0x106}` — kode
  famili) mengalokasikan **rekaman percobaan 0x138 byte**: zero-init penuh,
  salinan kunci 0x24 byte (induk dari stack-arg), byte tipe pada `+0x134`,
  **`movl $-1,0x98(%rbx)`** (kandidat konstanta -1 pada medan +0x98 —
  medan yang sama yang dibaca mesin async pada `0x1065a0`), lalu
  merekamannya lewat `0xe935f` dengan tag kedua pada slot `0x208c00` →
  string **"TCP"** (.rodata 0x1a8284). Jadi dua tingkat registrasi:
  kandidat dial ditag "HAPPY-EYEBALLS", rekaman percobaan TCP 0x138-byte
  ditag "TCP".
- Tabel `.data` `0x208e00..0x208f00` adalah **tabel deskriptor mesin-keadaan
  protokol**: slot `0x208e00` → string "SETUP" (0x1a4ba8; tetangga
  "PROTOCONNECT"/"PROTOCONNECTING"/"DO"), slot `0x208e10` → fungsi
  0x10595a, **slot `0x208e18` → 0x107dfe (dial-setup)**, slot `0x208e98`
  → **0x10655e (async-wait)**. Dial-setup dan async-wait adalah dua
  handler keadaan pada mesin yang sama — dispatch virtual lewat slot
  (mengapa V40 tidak menemukan `call` langsung).

## 2. Walk cache DNS per-famili (0x104629) — semantik penuh terbuka

Signature: `walk(ctx@rdi, family@sil, key@rdx) → status`. Daftar tertaut
per-famili pada `ctx+0x138+8*family` (0x104642); node `{tag@0, next@8,
entry@0x10}`; **tag node = pointer ke string "DNS"** (slot `0x208d80` →
rodata 0x19f666 "DNS"); entry `{key@8, flags@0x24 (dipersyarangkan &3),
status int@0x10, result ptr@0}`. Loop (0x10464a): node tag cocok + kunci
cocok (komparator 0xcdfbe pada entry+8) + flags&3 → **langsung mengembalikan
status entry**: `result==NULL && status==0` → **0x51 "pending"** (0x10467f
cmove); `result!=NULL` → status apa adanya; node tak cocok → lanjut
`node->next`. Tidak-ditemukan → 2. **Entri yang gagal TIDAK dilewati untuk
mencari entri lain berkeys sama — statusnya yang dikembalikan seketika.**

Pemanggil utama (jalur NON-SOCKS): mesin async-wait 0x10655e pada
0x1065bc (`rdi=ctx(req+0x18), sil=family(req+0x20), rdx=key(ctx+0x58)`)
→ status di `r14d`. Cabang kritis 0x1065d5: **`cmp $0x51,%eax; jne
0x10748a`** — status bukan-pending (termasuk GAGAL) membuat mesin
keluar; hanya 0x51 yang melanjutkan penantian. (Pemanggil kedua 0xf856f
adalah jalur SOCKS5 — "SOCKS5 connect to %s:%u (remote resolved)" —
mesin cache yang sama dipakai lintas jalur.)

## 3. Loop percobaan koneksi + KURSOR ALAMAT dua-famili (inti baru sesi ini)

Mesin async-wait 0x10655e (0x1066fa–0x1067c3) memproses node percobaan
menunggu dari daftar `attempt-ctx+0x10`:

- `0x106474` = mulai-poll satu node (dispatch virtual `0xe95b0` →
  `jmp *0x18(%rax)`); hasil ditulis ke `node+0xc0`; **status 8 →
  `orb $0x4,0xd0(node)` = kelas "inconclusive"** (0x1064c5);
  status 0 + flag-out → bit terhubung 0x1 pada `node+0xd0`.
- Loop node (0x1066fa→0x1067de `mov (%r9),%r9` → next): kegagalan TIDAK
  menghentikan loop; pada 0x1067cb node ber-flag-0x4 dihitung ke counter
  `-0x118` (log **"happy eyeballs going, %u inconclusive"**, string
  0x1ac0c0-region); sukses → log **"connect attempt #%d successful"**
  (0x1ac0a1) dan node menjadi "current" (`attempt-ctx+0x18`).
- **Gerbang kursor (0x10683f): counter nonzero → jalur pemilihan alamat
  berikutnya menyala**: dua KURSOR per-famili hidup pada
  `attempt-ctx+0x20` dan `+0x38` — objek `{req@0, key@8, mode@0x10,
  ordinal@0x14}`:
  - `0x10652d` = peek "apakah masih ada hasil pada ordinal sekarang"
    (memanggil 0x10469d);
  - **`0x1064f8` = ambil hasil lalu `incl 0x14(%rbx)` — ordinal bertambah
    = ADVANCE KE ALAMAT BERIKUTNYA** (0x10469d = get/ensure entri hasil
    "DNS" untuk host:port+famili, dengan log **"get %uth result for
    %s:%u, family=%d, dns=%d"** string 0x1ab99e).
  - Pemilihan: kursor A (0x106933→0x10694a) → bila habis jatuh ke kursor
    B (0x10690f→0x106916); log label saat mengambil r14:
    **"check for next AAAA address: %s"** (0x1ac139) vs "found" (0x1a7c97
    "found" — region "Reject response exceeding limit…" adalah string
    tabel lain).
  - Kedua kursor habis → 0x1070c8: cek ulang "masih ada hasil baru?"
    (0x107119/0x107163) → bila benar-benar habis → 0x107359 → bila
    percobaan belum selesai → set keadaan 2 dan lanjut mesin; kehabisan
    waktu → **status 0x1c** ("Connection timeout after %ld ms", 0x1ac264)
    → keluar mesin.
  - Log pendukung mekanisme yang sama: **"happy eyeballs timeout expired,
    start next attempt"** (0x1ac0f6), **"HAPPY_EYEBALLS timeout due,
    re-evaluate"** (0x1ac284), "want to do more" (0x1ac129), "init ip
    ballers for transport %u" (0x1ac080-region), "happy eyeballs going,
    %u inconclusive" — SEMUA string 1.3.0.102.

## 4. Loop retry dial-setup (0x108985) — tuntas diterjemahkan

Hanya status **0x51** yang masuk loop (0x108989 `jne 0x108a26` =
non-pending langsung kembali ke pemanggil): counter `req+0x9`
ditambah, `cmp $0x5` (0x1089a3) → habis = **status 7**; log yang
menyala persis di cabang ini: **"retrying connect, %d. time"**
(0x1089d5, string 0x1ac59a); lalu `0xe9138` re-arm async-wait dan
putar balik ke 0x107e21. **Anggaran 6 = tunda-penyelesaian (pending),
BUKAN percobaan ulang penolakan** — dikuatkan pada level instruksi.

## 5. Wrapper koneksi 0x95c1e — baca ulang pada level instruksi

`connect()` virtual (0x95cbd via vtable impl) → hasil >= 0 → jalur
tersambung (0x961f5); `__errno_location` (0x95ccb) → errno 0 atau
EINPROGRESS(0x73) → lanjut-async (0x95d45); selain itu (termasuk
ECONNREFUSED) → objek error **"Connect failed"** (string 0x1a1360)
dibangun dan ditulis ke rekaman hasil (0x95d26-0x95d40) → **gagal-cepat
ke pemanggil** — konsisten dan mempertegas temuan V40, kini dengan rantai
penulisan hasil yang eksplisit.

## 6. DELTA LINTAS-VERSI (fakta baru): mesin ini TIDAK ADA pada 1.2.0.84

Pemindaian byte/strings pada pin 1.2.0.84 (`31f1124c…`): **nol kemunculan**
untuk seluruh label mesin dial 1.3.0 — "retrying connect", "check for
next AAAA", "happy eyeballs timeout expired", "HAPPY_EYEBALLS timeout
due", "connect attempt #", "inconclusive", "want to do more",
"HAPPY-EYEBALLS". Konsekuensi registrasi:

- Lapisan koneksi 1.3.0 **ditulis ulang secara substansial**; mesin
  Happy-Eyeballs + kursor dua-famili + cache DNS per-famili ini adalah
  **konstruksi 1.3.0-only**.
- Bukti wire S3/B5 (failover record pertama-ditolak → record berikutnya)
  berasal dari 1.2.0.84 pada lapisan koneksi LAMA — **tidak otomatis
  membawa ke 1.3.0**; di 1.2.0 kelas failover itu hidup TANPA mesin ini.
- Pada 1.3.0, resolver membatasi pertimbangan awal = 1 (V40: 0x9634e)
  namun DnsQueryRecorder mencatat daftar lengkap dan cache DNS per-famili
  menyimpan hasil per-ordinal ("dns=%d") — satu-satunya mekanisme
  multi-record pada 1.3.0 adalah jalur kursor ini (di ATAS limit
  resolver) — **X1 kini menjadi pertanyaan tunggal yang menentukan
  seluruh perilaku multi-A pada 1.3.0**.

## 7. Vonis statis jujur (X1/X2/X3 diperketat)

- **Mekanisme advance ke alamat berikutnya TERBUKTI ADA pada level
  instruksi** di dalam SATU orkestrasi dial (mesin async-wait): kursor
  ordinal + `incl`, get-berikutnya "dns=%d", label "check for next
  AAAA address", dipicu oleh counter percobaan tidak-kesimpulan/gagal.
- **Pivot terakhir yang menentukan X1 (satu-satunya yang tersisa):**
  pemetaan errno→status pada poll transport konkret (di balik dispatch
  virtual `*0x18(%rax)`): apakah ECONNREFUSED masuk kelas **status 8 /
  "inconclusive"** — yang MENYALAKAN jalur kursor → dial ke A-record
  BERIKUTNYA dalam sesi yang sama (X1 terkonfirmasi), atau masuk kelas
  gagal-cepat lain yang membuat mesin keluar (0x1065d5 `jne 0x10748a`)
  → status naik ke lapisan stage (X1 terbantahkan pada jalur ini).
  Kedua hasil tetap mungkin secara statis — sesi ini mempersempit ruang
  jawaban tepat ke tabel pemetaan itu.
- X2: sama dengan V40 — disposisi lapisan stage atas kegagalan dial.
- X3 (S1–S4 pada 1.3.0): delta lintas-versi §6 menegaskan kembali bahwa
  perilaku 1.2.0 yang ter-wire-bukti TIDAK membawa otomatis — uji
  runtime X3 tetap diperlukan (harness siap, P2 pasca P1).

**Observables baru untuk run pasca-ratifikasi (P2), seluruh dari
disassembly:** `check for next AAAA address: %s` · `happy eyeballs
going, %u inconclusive` · `happy eyeballs timeout expired, start next
attempt` · `HAPPY_EYEBALLS timeout due, re-evaluate` · `connect attempt
#%d successful` · `want to do more` · `get %uth result for %s:%u,
family=%d, dns=%d` · `retrying connect, %d. time` (V40) · `Resolved
address %d: %s` (V40) · `Connect failed` (V40) · `cf_setup_connect`
(V40).

## 8. Batas kejujuran / non-klaim

- Tidak ada klaim PASS tentang perilaku klien resmi: temuan ini
  STATIC-OBSERVED — prediksi/prior yang run X-series (pasca-ratifikasi
  P1) bebas mengonfirmasi atau menyangkalnya; tidak ada register
  tertutup yang dibuka ulang (kondisi pembuka tetap UNMET).
- Dispatch virtual (vtable+0x18) ke implementasi socket konkret belum
  dilacak sampai tabel pemetaan errno→status-nya — dicatat sebagai batas
  metode sesi ini; itu persis pivot §7.
- Analisis Linux 1.3.0.102 saja untuk temuan mesin dial (praktik V39:
  win64/macOS diperiksa lintas-platform pada level RTTI/konfigurasi,
  bukan tingkat instruksi ini).
- Nol eksekusi biner klien; nol peluncuran klien resmi (AUD-36/44);
  nol mutasi host/DNS/registrasi/fleet; tidak ada evaluator/ambang/
  dokumen-terkunci/RC yang disentuh.
