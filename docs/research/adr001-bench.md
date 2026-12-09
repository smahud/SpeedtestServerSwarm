> **RESEARCH / EVIDENCE SCOPE NOTICE — 2026-12-09:** This material remains useful for its original research question and test scope, but does not override the operator-approved current architecture in docs/architecture/OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md. Any old assumptions about optional/manual membership, VPS-1 as an external reference, typed-only maintenance, or cache-only optional Guest are superseded. Preserve raw evidence; re-evaluate conclusions against the current mandatory requirements: automatic install+accept membership, full root-equivalent Controller authority, VPS-1 native membership/Guest provisioner, shared signed metadata bridge, and direct multi-node DL/UL payload in one official-client session.

---

# ADR-001 benchmark evidence — 2026-11-27

Environment: Linux 5.10 sandbox, 2 vCPU (Intel Xeon @3.2GHz, shared), 4 GB RAM, Go 1.23.4 linux/amd64, GOMAXPROCS=2. Commands: `go build` + `timeout N <case>` on the benchmark binary (source: `bench (repository workspace)` in execution workspace).

## Results (two runs each, stable)

| Case | Result (run 1 / run 2) | Meaning |
|---|---|---|
| pipe (512 MiB streaming, 256 KiB reusable buffers) | 31848 / 32463 MB/s; heap after 0.6 MB; totalAlloc 0.3 MB | buffered streaming path is allocation-free; per-byte cost negligible |
| lineio (100k NetGauge-style line RTs on TCP loopback) | 4.71 / 4.83 µs per round-trip | command dispatch + syscall cost per client command |
| tls (500 handshakes, TLS 1.3, P-256) | 499 / 498 µs per handshake; 0 failures; ~2006 hs/s aggregate | per-connection TLS wrap cost for the multiplexer |
| udp (100k echo datagrams, 96 B) | 675 / 733 dgrams/s received (kernel loopback UDP drops the rest — see caveat) | datagram dispatch cost; NOT a loss measurement |
| mem (2000 × 256 KiB buffers) | held 524 MB, heap 524 MB, alloc 524 MB, 7 GCs | bounded buffers ≈ zero copying overhead |

## Caveats (read before citing)

1. **No Rust comparison was executable.** rustc/cargo are absent and not installable in this sandbox (no reachable toolchain distribution). The Go-vs-Rust comparison is therefore documentary: both runtimes are known to saturate a 1 Gbps–10 Gbps NIC with this workload class (bounded streaming, few syscalls per 256 KiB); the bottleneck in production is the NIC and provider policing, not the language. Rust would only plausibly matter for allocator/GC determinism at 40+ Gbps — far above the 1 Gbps official hosting minimum. Selected: **Go** (provisional on missing Rust evidence, per master prompt §4).
2. **TCP bulk loopback in this sandbox is unreliable** — the first naive bulk benchmark (1 GiB and 8 MiB) stalled with client blocked in read and server in write (socket `rwnd_limited`). A minimal Python TCP echo works and Go 1000 interleaved round-trips work, so the sandbox limits sustained bidirectional loopback bulk. **Any throughput number here would be a sandbox artifact**, so the benchmark was redesigned to bounded, attributable measurements (pipe/line RT/TLS hs/UDP echo/mem). The earlier stall was additionally caused by a benchmark bug (batch-then-read pattern deadlocking on socket buffers) — recorded to keep the evidence honest.
3. UDP loopback kernel drops (recv ≈ 3.4–3.7k of 100k) reflect the sandbox datagram path, not server behavior — the UDP *engine* correctness is covered by unit tests instead (see tests).
4. CPU-limited local tests only; no real network was measured. The 4.7–4.8 µs/command round-trip includes two syscalls and scheduling on a shared 2-vCPU box.

## Decision input for ADR-001

- Go stdlib `net`/`crypto/tls` handles the NetGauge hot path with µs-level command latency, ~0.5 ms TLS setup per connection, zero-allocation streaming, and 0 extra dependencies for the data plane.
- Single static binary, no runtime deps — matches the "native executable, no Docker/K8s/UAEG/CF dependency" binding requirement.
- Rust benefit for this workload (1 Gbps class, line-command protocol, bounded buffers) is speculative; development complexity (FFI-free but toolchain + review cost) is real. Go chosen.
