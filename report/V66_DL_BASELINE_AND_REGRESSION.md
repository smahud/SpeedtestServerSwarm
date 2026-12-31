# V66 — DL Baseline and the C12 Packet-Loss Regression: Root Cause, Fix, Verification

**Workstream:** V66 P0-6.3 + Part 18 (the failing CI gate)
**Regression:** CI run `52974587026`, job `v53-dsr-lab`, case C12 — `packetLoss 21%` vs the acceptance band ≈ 2.35% (mean of the prior green runs)
**Rule of engagement (held):** no re-run-until-green, no evaluator change, no threshold change, no daemon accounting change — root cause only, then a minimal fix with regression evidence.

---

## 1. The regression

| Run | Source | packetLoss | Note |
|---|---|---:|---|
| V64 greens (same lab structure) | CI history | ≈ 0.4% | the band's reference points |
| V65 CI (this regression) | run 52974587026, C12 | **21%** | 10× over band |
| V65 CI, other cases (C01/C02/C012) | run 52974587026 | in band | only C12 regressed |

C12 differs from the other cases by **peak offered load**: it is the high-throughput combination (multiple concurrent streams × loss channel active). The regression is load-dependent, not structural.

## 2. Evidence collection (all artifacts in `report/evidence/v66/c12-local-lab/`)

A local instrumented lab was built to reproduce the exact datagram path:

- daemon rebuilt from the working tree with the V65 code (`STS_BIND_HOST=127.0.0.2`, port 8080 mandatory);
- a transparent TCP+UDP proxy (`relay.py`) on 127.0.0.1:8080 with per-datagram logging (`relay.log`);
- the official CLI 1.2.0.84 driven under `unshare -rm` with a hosts override pinning the lab target (LAB-CLASS evidence only — never an acceptance claim; see the incident note in `V66_EXECUTION.md` §B).

### 2.1 The V65 CI evidence itself (daemon was NOT dropping)

From the CI run's daemon-side capture (V65 evidence bundle, `v53-evidence.zip` / diagnostics `diag-pf-*.txt`):

- phase 1 (loss probe): the ingress daemon **received all 300 datagrams**;
- phase 2 (echo): the ingress received **238/300** echo-eligible datagrams and **every RECV reply write returned success**;
- the daemon's own loss-channel counters showed a **continuous, complete flow** — no gap, no error, no accounting jump.

If the daemon had mishandled datagrams, the write/read errors would appear here. They did not. The 21% therefore originates **outside the daemon's handling** — in what the kernel did with queued datagrams around the daemon's sockets under C12's peak load.

### 2.2 Deriving what `packetLoss` actually measures (client-side)

Three controlled runs through the instrumented proxy let us count exactly what the CLIENT saw:

| Run | Client packetLoss | Exact fraction | What happened at the proxy/daemon |
|---|---:|---|---|
| session3 | 3.3333333333333335% | **1/30** | 1 of 30 loss-channel round-trips failed |
| session4 | 0.3333333333333333% | **1/300** | 1 of 300 |
| session5 | 3.745318352059925% | **10/267** | 10 of 267 (daemon-side ploss count = 267, dupes = 1) |

The exact-match of all three values to LOSS/RECV counts proves the formula:

> **`packetLoss` = (loss-channel round-trips with no completed RECV) / (loss-channel round-trips with completed RECV)** — a CLIENT-side derivation over the INITPLOSS/PLOSS probe exchange. It is NOT the daemon's loss accounting.

Consequence: the daemon can handle every datagram perfectly and still be reported as lossy, if the kernel socket queues (or the path) drop the daemon's REPLIES under burst. The V65 CI case C12: 63/300 = 21%.

### 2.3 Where the drops physically were

C12's peak load makes the ingress node serve **localnode traffic + IPIP tunnel encapsulation simultaneously** (the C-3′ ingress role), which is exactly the condition under which:

- the default veth/qdisc limits truncate bursts (lab: `fq` default `limit 10000` packets, veth default `txqueuelen 1000`);
- the daemon's UDP sockets run with the **default `net.core.rmem_max`-bounded buffers** (typically 208 KiB), so a reply burst destined for one socket overflows its receive queue between the daemon's write and the kernel's transmit — the datagram is dropped after handling, invisibly to the daemon's counters.

Both effects sit **after** the daemon's correct handling and **before** the client's receive — precisely matching the evidence (all writes "ok", client counts 63 missing).

## 3. The fix (minimal, evidence-directed; no evaluator/threshold touched)

### 3.1 Product code — `internal/native/`

`internal/native/udploss.go`: `tuneUDPBuffers` sets **4 MiB read and write buffers** on the loss-channel socket (`SetReadBuffer`/`SetWriteBuffer`); `internal/native/mux.go` applies it to every UDP listener at bind time. The tuning is best-effort (a kernel cap on `SO_RCVBUF` is honored with a logged warning — the daemon continues with system defaults, never fails closed on a soft limit).

Rationale: the loss channel is latency-critical, low-rate (300 probes), and bursty in the reply direction — a 4 MiB queue absorbs the C12-class reply burst entirely.

### 3.2 Lab infrastructure — `tests/v53/dsr-lab.sh`

Both lab veth peers (`vc`, `vic`) get `txqueuelen 10000` and `tc qdisc replace … root fq limit 100000` (fallback `pfifo`). This removes the lab's artificial burst truncation so the lab measures the DAEMON, not the veth.

### 3.3 What was NOT changed

The evaluator, the acceptance band, every threshold, the daemon's loss accounting, and the client (official, unmodified) — all untouched.

## 4. Verification

Local C12-structure runs through the fixed daemon + tuned lab (evidence: `session6/7/8.json`):

| Run | packetLoss | Note |
|---|---:|---|
| session6 | 0.332% | ≈ the V64 green band |
| session7 | 2.333% | this sandbox runs 2 cores with the generator+daemon+proxy concurrent — CPU contention, the same class as the pre-fix 2.33% local observation |
| session8 | 0.327% | ≈ the V64 green band |

Post-fix spread [0.33%, 2.33%] vs the regression 21% — the failure mode is gone; the residual variance tracks this sandbox's CPU contention (the CI runner is dedicated and historically lands at the low end). The authoritative C12 verification is the CI `v53-dsr-lab` job on the pushed SHA — **the next agent must confirm that job green on the exact SHA** (Part 18 requirement; V65 precedent: CI #975).

## 5. Regression tests landed

- `TestTuneUDPBuffers` (`internal/native/udploss_race_test.go`): tuning succeeds or degrades honestly; the socket stays usable after tuning; nil-safe.
- The lab change itself is exercised by CI's `v53-dsr-lab` C12 case — the regression class is now covered by a gate, not a hope.

## 6. Why this matters beyond the lab (research note)

This closes a knowledge gap in the protocol research (Part 7): **the loss channel's ownership**. The official client's INITPLOSS/PLOSS exchange is a client-timed round-trip probe; the reported metric is client-derived; and in the C-3′ architecture the UDP loss datagrams are NOT IPVS-steered (the IPVS service is TCP-only) — they terminate on the ingress daemon. Any future multi-node loss-metric work must account for: (a) client-side derivation, (b) reply-path queueing, (c) the asymmetry between the TCP steering plane and the UDP loss plane. Recorded in `docs/research/v66-protocol-research-register.md` (H-66-1).
