# V55b evidence — X7: the dual-stack (A + AAAA) family-split question (2026-12-29)

**Session:** SSC-V55 continuation ("lanjutan sampai selesai") · **Lane:** the RATIFIED
nonpublishing instrument class (P1 option (a), V45 addendum §1.1/§1.7): private user+mount
namespace `/etc/hosts` override on the project's OWN registered hostname
(`speedtest.lumajangnetworks.my.id`), `results.speedtest.net` refused at loopback,
`--ratify-aud44` gate enforced by the runner, `persisted=false` verified from the client's
own JSON in EVERY run. **Clients:** official Ookla CLI 1.3.0.102 (sha256
`84645c4e3daa44787ede1dc8225abcbbbc71b42703634a1dea3bf1bf1b63442f`) AND 1.2.0.84
(`31f1124c5ab8acdae6b9fe1741e704df420f9f2e7d429679fabe62075453c051`) — both verified
against the pins BEFORE launch (fail-closed). **Mocks:** `netgauge_mock_v55.py` — the
ratified V45 mock with a two-line family-aware bind (AF_INET6 when the host contains ':';
everything else byte-identical; the original V45 mock stays untouched in its evidence dir).

## The question (recorded as owed since V39 §3, never runtime-tested)

With the pinned hostname resolving to BOTH an IPv4 record (mock V4 on 127.0.0.2) and an
IPv6 record (mock V6 on ::1): does the official client split one session's measurement
connections across the two families/endpoints, or pin one family?

## Verdicts (7/7 runs EXIT=0, persisted=false)

| Run | Client | hosts (A/AAAA) | V4 mock | V6 mock | server_ip | Verdict |
|---|---|---|---|---|---|---|
| run-ctrl6 | 1.3.0.102 | AAAA only | — | all: 14 conns, 16.10 GB DL / 2.50 GB UL, 791 udp loss events | ::1 | **NEW runtime fact: a WHOLE official session completes over pure IPv6 (engine + TCP + the UDP loss channel)** — v6 was never exercised in the record before |
| run-ctrl4 | 1.3.0.102 | A only | all: 14 conns, 11.14 GB DL / 1.94 GB UL | — | 127.0.0.2 | single-family v4 control (the V45 baseline shape reproduced) |
| run-dual | 1.3.0.102 | A + AAAA | **ZERO connections** | all: 14 conns, 25.41 GB DL / 1.41 GB UL, 791 udp | ::1 | **PIN to one family — no split** |
| run-dual2 | 1.3.0.102 | A + AAAA (replication) | **ZERO connections** | all: 14 conns, 22.59 GB DL / 1.90 GB UL | ::1 | deterministic (2nd dual run) |
| run-flip | 1.3.0.102 | AAAA line FIRST, then A | **ZERO connections** | all: 14 conns, 17.89 GB DL / 1.92 GB UL | ::1 | hosts-order-independent pin |
| run-ctrl6-120 | 1.2.0.84 | AAAA only | — | all: 14 conns, 7.62 GB DL / 1.38 GB UL | ::1 | 1.2.0 also completes whole sessions over v6 |
| run-dual-120 | 1.2.0.84 | A + AAAA | **ZERO connections** | all: 14 conns, 14.18 GB DL / 1.82 GB UL | ::1 | 1.2.0 (old dialer, no happy-eyeballs layer) ALSO pins one family |

## Conclusions (evidence-labeled)

1. **DISPROVEN (runtime, both pinned clients): the dual-stack family race does NOT split
   one session across two endpoints.** When both families resolve, the client
   deterministically pins ONE family (IPv6 in every dual run — including with the hosts
   order flipped and on both client generations) and the other family's endpoint receives
   ZERO connections and ZERO payload. The X-series closure set (V45/V46: refusal,
   mid-session refusal, mid-session timeout, delay race) now includes the cross-family
   corner — the last recorded open behavioral variant for the multi-record corridor.
2. **CONFIRMED (runtime, both pinned clients): whole sessions over pure IPv6** — 14
   connections, full DL + UL payload, and the UDP loss channel (`udp_loss` events on the
   v6 mock's 8080) — a new runtime fact for the register (v6 had never been exercised).
3. **Operational corollary (placement, not distribution):** a published AAAA on a
   registered hostname becomes the PINNED endpoint for dual-stack official clients —
   a per-CLIENT placement lever in the same availability family as multi-A (B5/S3), never
   a per-session split.
4. Scope caveats (honest): the execution host has loopback + link-local IPv6 only (no
   global v6 — recorded in every analysis.json); the family PREFERENCE under a global-v6
   environment could differ, but the split-vs-pin question is answered (both single-family
   paths work end-to-end, and every dual run pinned a single family). A cross-family
   SYN-ACK DELAY race was not run (needs root netns netem; X5 already closed the v4
   delay-race class up to 2 s — noted as untested corner).

## Inventory

- `lab-tools/x7_runner.py` — the harness (instrument class = x46_runner.py; pins enforced;
  `--ratify-aud44` mandatory).
- `lab-tools/netgauge_mock_v55.py` — the ratified V45 NetGauge mock + family-aware bind.
- `run-*/` — per-run: `analysis.json` (per-node attribution + client JSON facts),
  `hosts.override`, `client-stdout.json` (the client's own output — persisted=false),
  `client-stderr.txt`, `mock-*.jsonl` (per-connection event logs).
- Client tarballs were downloaded fresh from the official channel this session and
  sha256-verified BEFORE any launch (tgz `e0ab79b6…` / `5690596c…`; binaries per the pins).
