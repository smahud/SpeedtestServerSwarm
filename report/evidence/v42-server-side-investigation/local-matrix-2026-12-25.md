# V42 evidence — Matriks uji lokal penuh (2026-12-25)

**Kelas:** RUNTIME-OBSERVED (matriks uji lokal pada pohon `02ebb245`;
lingkungan: Go 1.23.4 linux/amd64, sandbox segar). Nol mutasi host.

## 1. Build + vet

- `go build ./...` — BERSIH (nol error, nol output).
- `go vet ./...` — BERSIH.

## 2. `go test ./...` (penuh, tanpa race)

```
ok  cmd/sessioneval        0.008s
ok  cmd/speedtestserver    0.002s
ok  internal/admintask     0.004s
ok  internal/attempttimeline 0.001s
ok  internal/configfile    0.007s
ok  internal/consent       0.016s
ok  internal/control      2.877s
ok  internal/executor     0.456s
ok  internal/httpapi       18.010s
ok  internal/native        50.439s
ok  internal/preflight     0.001s
ok  internal/routeplan     0.003s
ok  internal/sessioneval   0.064s
ok  internal/swarm         32.712s
ok  tests/e2e              8.209s
```

Seluruh paket hijau (15 paket ber-uji + 4 paket tanpa berkas uji).

## 3. `go test -race` (paket inti)

```
ok  internal/native   55.146s
ok  internal/swarm    42.098s
ok  internal/control   4.043s
```

Nol data race pada ketiga paket inti (native / swarm / control).

## 4. Kesimpulan

Matriks lokal penuh + race hijau pada pohon baseline V41 — konsisten
dengan rantai CI hijau pada SHA yang sama (run #51644812745). Tidak ada
blok sisi source/test untuk pekerjaan lanjutan (konsisten dengan vonis
peta ketercapaian V40: "tidak ada blok sisi source/CI/installer").
