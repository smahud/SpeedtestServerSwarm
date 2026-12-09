> **BINDING OPERATOR CORRECTION — 2026-12-09:** Follow docs/architecture/OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md. Any conflicting historical procedure is superseded. Install + accept automatically makes the host a Swarm member without per-node approval; decline aborts. Controller has full root-equivalent administration authority over accepted members. VPS-0 is Controller + node; VPS-1 is official F-Node + node + initial Guest provisioner; VPS-2 and later installations auto-join. Guest is a shared signed metadata bridge, never a payload proxy or root administrator. Final data-plane acceptance is direct multi-physical-node DL and UL contribution to one official-client session using VPS-1's registered endpoint, with no single-node mandatory payload transit. This banner does not convert historical test evidence into a PASS; verify exact implementation and evidence separately.

---

> **Historical planning record — not the current deployment gate.** This 28 Nov 2026 checklist predates the V6 installer, V7 controller-locator requirements and the canonical Guest architecture. Do not execute its legacy `role=master`, `tools/trust.py` or deployment steps. Current VPS-0 status, safe prerequisites and authority boundaries are in [CURRENT_STATE.md](../context/CURRENT_STATE.md), [CONTRACT.md](../../CONTRACT.md) and [roles-and-authority.md](../architecture/roles-and-authority.md). VPS-0 must be revalidated read-only before any authorized change.

# VPS-0 Deployment Gate — Master Controller Rollout Criteria

**Status: GATED (not deployed) · Dibuat: 28 Nov 2026 · Pemilik keputusan: operator**

VPS-0 (speedtest.yapsidarussalam.or.id) direncanakan sebagai Master
Controller awal (enrollment + control API). Sesuai urutan fase master prompt
(fase 7: "Deploy lab on VPS-0 … dua-node") dan prinsip *evidence before
claims*, deploy VPS-0 hanya boleh terjadi setelah SEMUA gerbang berikut
lulus dan dicatat dalam `docs/research/test-evidence.md`.

## Gerbang (semua wajib PASS)

| # | Gerbang | Kriteria terukur | Status saat ini |
|---|---|---|---|
| G1 | Stabilitas VPS-1 ≥ 7 hari | `speedtestserver.service` aktif tanpa restart-crash ≥ 7×24 jam; battery 22/22 harian tanpa intervensi | **PENDING** (v0.3.1 di-deploy 28 Nov 2026 — jam-nol mulai dihitung dari deploy ini) |
| G2 | Gerbang klien resmi | CLI resmi Ookla 1.2.0.84 `EXIT=0` ≥ 2 run terhadap VPS-1, `persisted=false`, loss < 5% pada run berjeda ≥ 30 dtk | **PASS (28 Nov)** — 2 run EXIT=0 (DL 450–461 Mbps / UL 172–176 Mbps / loss 0.36%) |
| G3 | Keandalan lane | battery 22/22 + NetGauge-in-TLS + HTTPS + WS + direct-edge terverifikasi dari luar | **PASS (28 Nov)** |
| G4 | Auto-update teruji | 3 skenario (invalid-sig refuse / dead rollback / healthy update) exit-code benar; probe protokol HI→HELLO | **PASS (sandbox, 27 Nov)** — belum dijalankan di VPS-1 (timer belum diaktifkan) |
| G5 | Trust domain dev | tools/trust.py gen-root/manifest/enroll/verify; enroll e2e `accepted:true`; bad-key & bad-proof ditolak | **PASS (sandbox, 28 Nov)** |
| G6 | Rollback VPS-0 | backup OS + prosedur restore terdokumentasi & dicoba sebelum perubahan apa pun | PENDING (bagian perencanaan deploy VPS-0) |
| G7 | Persetujuan operator | pernyataan eksplisit operator untuk window deploy VPS-0 (perubahan host baru, non-disruptif untuk VPS-1) | PENDING |

## Yang TIDAK menunda deploy VPS-0

- Single-session multi-VPS aggregation: UNSUPPORTED untuk CLI resmi
  (feasibility P0 — CLI mem-pin satu endpoint, 0 permukaan redirect).
  Multi-user aggregation adalah kapabilitas nyata yang didukung swarm.
- Ookla host-acceptance resmi: gerbang TERPISAH milik operator (P02) —
  bukan prasyarat teknis deploy VPS-0, tapi tetap TIDAK BOLEH diklaim.

## Prosedur saat gate terbuka (ringkas)

1. `tools/trust.py gen-root` pada domain trust PRODUKSI di mesin operator
   (root key offline; hanya trust.json publik yang di-embed).
2. Deploy `speedtestserver` binary + unit `role=master` di VPS-0
   (port dari `OoklaServer.properties`-nya, 8080 wajib).
3. `tools/trust.py manifest` → umumkan manifest ke node (VPS-1) melalui
   jalur terpercaya; verifikasi signature di sisi node.
4. Node lama (VPS-1) tetap standalone + melayani trafik selama proses;
   kegagalan Master TIDAK memengaruhi data plane.
5. Setelah VPS-0 aktif: enroll node pertama, jalankan battery 22/22 ulang,
   catat bukti 3-sisi, baru anggap fase 7 selesai.
