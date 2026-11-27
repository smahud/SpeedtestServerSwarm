# Test evidence — SpeedtestServerSwarm @ local workspace 2026-11-27

Go 1.23.4 linux/amd64, sandbox 2 vCPU / 4 GB. Commands run from repo root:

```
go build ./...            # PASS (exit 0)
go vet ./...              # PASS (no findings)
go test ./internal/... -count=1     # PASS — native 2.5s, swarm, control
go test ./internal/native -race     # PASS 4.5s
go test ./internal/swarm ./internal/control -race  # PASS
go test ./internal/native -fuzz FuzzNetGaugeCommands -fuzztime 30s  # PASS, 3917 execs, 0 failures
```

## Unit / differential coverage (all PASS)

| Test | Gate | What it locks (upstream-parity semantics) |
|---|---|---|
| TestHIHelloLine | N01 | `HI` → `HELLO 2.11 (2.11.5) 2026-06-04.1737.7d0993d` |
| TestHIBadArgNoStrike | N01 | `HI <bad>` → ERROR, does NOT count toward 3 strikes |
| TestThreeStrikes | N07 | 3rd cumulative ERROR closes the connection |
| TestGetIPStrict / TrailingMute | N02/N07 | strict `GETIP` → `YOURIP 127.0.0.1`; `GETIP <extra>` mutes |
| TestDownloadSizes | N02 | exact framing n=0..1000 (prefix truncation + trailing \n) |
| TestDownloadBadN | N02 | negative/non-numeric/missing → ERROR |
| TestUploadOKAndError | N02 | `UPLOAD 20` → `OK 20 <epoch-ms>`; `UPLOAD 0` → ERROR |
| TestQuitCloses | N01 | QUIT closes TCP |
| TestBinaryHelloIsError | N01 | encrypted-binary hello → ERROR (official CLI plaintext fallback trigger) |
| TestCRStrip | N01 | single trailing \r stripped |
| TestUDPLossRecvVerbatim | N02 | `LOSS 111 7 <uuid> 222` → **`RECV 7 222 [1 7 0]`** byte-exact |
| TestUDPFourFieldsNoReply | N02 | 4-field LOSS counted, no reply |
| TestOversizedLine | S01 | >1 MiB line closes (bounded memory) |
| TestMuxHTTPvsNetGauge | N02 | HTTP GET and NetGauge HI on the SAME port |
| TestAdmissionControl | P01 | MaxConnections=1 drops 2nd concurrent conn |
| TestHTTPParitySurface / MissingHost | N02 | /hi, /latency.txt, 404, minimal 500 on missing Host |
| TestTrustRejectsBadSignature | S01 | wrong-key signature rejected |
| TestManifestRollbackRejected / Expiry / ForeignNetwork | C03/S01 | rollback, same-revision conflict, expiry, foreign network |
| TestGossipConvergence | C04 | 2-member convergence + dedup + per-peer rate limit |
| TestHealthHysteresis | C06 | healthy only excludes offline/quarantined |
| TestIdentitySignVerify | S01 | ed25519 identity round-trip |
| TestEnrollAcceptedWithConsent | C01 | automatic join after consent, member visible |
| TestEnrollRejectedWithoutConsent / WrongConsentVersion / BadProof | C01/S01 | consent gates enforced |
| TestAuthRequired | S02 | bearer-auth 401 without token |

## Daemon smoke (live process, single binary)

- `HI` → `HELLO 2.11 (2.11.5) 2026-06-04.1737.7d0993d` ✔
- `GETIP` → `YOURIP 127.0.0.1` ✔
- `SERVERID` → `SERVERID 5368733d-8af0-4949-af9e-c433aed6964f` (fresh UUID) ✔
- `UPTIME` → `UPTIME 1` ✔, `PING x` → `PONG <epoch-ms>` ✔, `CAPABILITIES` ✔
- UDP: `LOSS 111 7 ABCDEF12-3456-7890-ABCD-EF1234567890 222` → `RECV 7 222 [1 7 0]` ✔
- HTTP on the same port: `GET /hi` → `hello 2.11 ...`, `/latency.txt` → `test=test`, `POST /upload` (12 B) → `size=12`, unknown path → 404 ✔

## Known deviations from upstream reference (documented, intentional)

1. WS/WSS multiplexing is NOT yet implemented in the Go port (upstream serves
   WS NetGauge on `/ws` with special HELLO/no-\n semantics). Gap recorded in
   docs/architecture/protocol-parity.md; WebSocket is only used by web clients,
   not the official CLI (CLI = raw TCP + UDP).
2. TLS-wrapped NetGauge is wired in the mux (first byte 0x16 → tls.Server)
   but not yet covered by an integration test with a real cert; scheduled.
3. DOWNLOAD streams unbounded n in upstream daemon; reference caps at
   0x7fffffff. We follow the cap (refusal behavior of the reference impl).
4. The upstream `307 host-redirect` and per-UA filter paths are not ported
   (they were part of the legacy hybrid edge-offload surface; not required
   for native CLI parity).

## NOT RUN / BLOCKED (honest gaps)

- Official Ookla CLI against the new daemon: BLOCKED in this sandbox (no
  authorized client environment). Upstream evidence shows the TS reference
  passed 3/3 CLI lab runs; the Go port locks byte-level parity via the tests
  above, but the CLI re-verification gate remains OPEN until run on VPS-0.
- Two-VPS live experiment (VPS-0 + VPS-1): NOT RUN (needs authorized window).
- Rust comparison benchmark: not executable (toolchain unavailable) — ADR-001
  records the limitation.
