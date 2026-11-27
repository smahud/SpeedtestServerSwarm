# ADR-001: Implementation language — Go (selected)

Date: 2026-11-27 · Status: Accepted (provisional on missing Rust evidence)

## Context

The Swarm daemon needs: TCP/UDP line-protocol handling with per-connection
state, a first-byte protocol multiplexer, TLS, ed25519 signing/verification,
concurrent connections at 1–10 Gbps, a single-binary deployment story with
no runtime dependency (binding operator decision: "no required Docker,
Kubernetes, UAEG or Cloudflare dependency"), and an installer that ships one
static executable. The master prompt §4 requires a controlled Go/Rust
comparison or a documented provisional choice.

## Evidence (see ../../evidence/adr001-bench.md for raw numbers)

- Executed: Go 1.23.4 micro-benchmarks on the hot path primitives —
  buffered streaming (31.8–32.5 GB/s in-memory), NetGauge line round-trips
  (4.7–4.8 µs/cmd), TLS 1.3 handshake (~0.5 ms, ~2000/s aggregate), bounded
  buffers = zero allocation growth, GC negligible.
- Not executable: Rust/tokio comparison (rustc/cargo absent in the sandbox,
  no reachable toolchain). Sandbox caveat: bulk TCP loopback is unreliable
  here, so throughput numbers are attributable only to the runtime, not to
  network I/O; recorded honestly.

## Decision

**Go**, for the native daemon, swarm agent, master API, and installer
helpers. TypeScript remains acceptable for the optional Cloudflare Guest
Worker (control-plane only), consistent with the binding decision table.

Rationale beyond the measured numbers:

1. stdlib covers 100% of the data plane (net, net/http, crypto/tls,
   crypto/ed25519) — zero third-party dependencies in v0.1.0, which is a
   meaningful security property for a public open enrollment codebase.
2. Single static binary + cross-compile (amd64/arm64) matches the
   one-command installer requirement.
3. GC with bounded buffers: the DOWNLOAD/UPLOAD paths are allocation-free
   after setup; GC pauses are not on the measurement path (measured 0 GCs
   during 512 MiB streaming).
4. Rust's plausible advantage (allocator determinism, no-GC latency at
   40+ Gbps) exceeds the 1 Gbps official hosting minimum by an order of
   magnitude and does not justify the development-complexity delta now.
   A switch remains possible if evidence emerges (hard technical
   requirement), per the master prompt's change criterion.

## Consequences

- One implementation, no dual stack. Rust is NOT introduced for branding.
- No unsafe networking, no custom crypto: stdlib primitives only.
- Language uniformity is not forced onto the CF Guest Worker (TypeScript).
