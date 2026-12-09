> **RESEARCH / EVIDENCE SCOPE NOTICE — 2026-12-09:** This material remains useful for its original research question and test scope, but does not override the operator-approved current architecture in docs/architecture/OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md. Any old assumptions about optional/manual membership, VPS-1 as an external reference, typed-only maintenance, or cache-only optional Guest are superseded. Preserve raw evidence; re-evaluate conclusions against the current mandatory requirements: automatic install+accept membership, full root-equivalent Controller authority, VPS-1 native membership/Guest provisioner, shared signed metadata bridge, and direct multi-node DL/UL payload in one official-client session.

---

# Research (new findings) — SpeedtestServerSwarm

This directory holds NEW research produced by this project only (upstream
material lives in learning_module/SOURCES.md's provenance map). Entries are
dated and environment-labeled.

## 2026-11-27 — ADR-001 benchmarks (execution sandbox, 2 vCPU)

- Buffered streaming 31.8–32.5 GB/s (in-memory, 512 MiB, 256 KiB reusable
  buffers; heap after 0.6 MB, totalAlloc 0.3 MB).
- NetGauge line RT 4.7–4.8 µs/command (TCP loopback).
- TLS 1.3 handshake ~0.5 ms (≈2000/s aggregate); P-256 in-memory cert.
- UDP loopback echo unreliable in sandbox (kernel drops) — correctness via
  unit tests instead (byte-exact LOSS/RECV verified on live sockets).
- Sandbox caveat: bulk TCP loopback stalls were a sandbox limitation +
  a benchmark bug (batch-then-read deadlock); both documented, neither
  affects the recorded numbers' validity for what they measure.
- Rust comparison not executable (no toolchain). Go selected; see
  `docs/architecture/ADR-001-language.md`.

## 2026-11-27 — P0 feasibility (from pinned upstream evidence + official policy)

- Official Ookla acceptance policy (fetched): ports 8080 AND 5060 required,
  ≥1 Gbps, no shaping — 8080-only is a lab constraint, not acceptance.
- CLI pins one endpoint; 0 HTTP requests in NetGauge runs → no redirect
  surface → single-session multi-VPS aggregation UNSUPPORTED for official
  clients. Multi-user aggregation = the only real cooperative capacity
  claim; see `docs/architecture/feasibility.md`.

## 2026-11-27 — UAEG management interface (authorized probe, both VPS)

- Both MCP endpoints reachable; UAEG v1.0.0 on uvicorn; JSON-RPC MCP
  2025-06-18; session header required after initialize.
- Toolset is a full root shell (shell_exec as root + PTY sessions + jobs).
  DECISION: remains external operator tooling only; the Swarm software has
  no UAEG integration, no embedded credentials, and no general remote-shell
  feature. Probe details stay in the private execution workspace.
