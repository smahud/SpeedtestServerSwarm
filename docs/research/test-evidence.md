> **RESEARCH / EVIDENCE SCOPE NOTICE — 2026-12-09:** This material remains useful for its original research question and test scope, but does not override the operator-approved current architecture in docs/architecture/OPERATOR_ARCHITECTURE_AMENDMENT_2026-12-09.md. Any old assumptions about optional/manual membership, VPS-1 as an external reference, typed-only maintenance, or cache-only optional Guest are superseded. Preserve raw evidence; re-evaluate conclusions against the current mandatory requirements: automatic install+accept membership, full root-equivalent Controller authority, VPS-1 native membership/Guest provisioner, shared signed metadata bridge, and direct multi-node DL/UL payload in one official-client session.

---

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

## 2026-11-28 — P1–P3 execution + v1.0.0 (all PASS recorded same day)

- **P1a CLI gate**: official Ookla CLI 1.2.0.84 (sha 31f1124c…) vs the Go
  daemon: sandbox loopback EXIT=0 x2 (DL 89–99 Gbps, UL 45 Gbps loopback;
  interface lo delta 167 GB consistent with reported bytes); **VPS-1
  production EXIT=0 x3** (DL 450–487 Mbps, UL 124–195 Mbps, latency
  61–66 ms, loss 0.36–0.72% with ≥30 s spacing, persisted=false,
  result.url=null). Evidence: 3-sidi (CLI output + lo/eth0 counters + journal).
- **P1b TLS**: Lets Encrypt wildcard (*.lumajangnetworks.my.id) live on
  VPS-1; from the public internet: NetGauge-in-TLS (TLSv1.3, HI/GETIP/PING
  OK), HTTPS 200, plaintext NetGauge + plaintext HTTP on the same port;
  SAN host-check + 307-to-CN parity. Sandbox in-memory SAN suite too
  (TestNetGaugeInTLS). Two bugs fixed: ClientHello must be replayed into
  crypto/tls (handshake deadlock); host-check must use certificate SANs.
- **P2a ipTracking**: admission (maxConnPerIp), sliding-window bucket
  (rate_limit_exceeded), GC idle, per-IP byte accounting — 6 tests + e2e
  refusal test.
- **P2b**: HI third-token JWT-shape gate (malformed → silent disconnect);
  WS engine live: one-command-per-frame, bare-frame commands, QUIT→ERROR
  session kept, >5 MiB frame → TCP RST (ConnectionResetError observed).
- **P2c observability**: JSONL with rollover; VPS-1 live at
  /var/lib/speedtestserver/metrics.jsonl (191 events during CLI runs).
- **P2d auto-update**: 3 scenarios in harness: bad signature → refuse
  (exit 1), dead artifact → rollback (exit 1), healthy → update + HI probe
  (exit 0).
- **P3a DIRECT EDGE**: guest worker speedtestserver-guest
  .lumajangnetworks.workers.dev deployed (Free tier); node answers 307 on
  /download & /upload; 100 MiB from edge = 0.71 Gbps while VPS-1 eth0
  delta = 11.2 KB (control plane only) → DIRECT-EDGE-PROVEN.
- **P3b control plane**: /swarm/v1 live in daemon; enroll e2e
  accepted:true (ed25519 identity proof over nodeID); bad key / bad proof /
  no-consent all rejected; tools/trust.py operator toolset (dev trust
  domain).
- **install.sh --start**: fresh clone + verified binary → one command →
  service active (executed on VPS-1).
- **v1.0.0 deployed & verified**: battery 22/22, CLI EXIT=0 (481 Mbps DL),
  NetGauge-in-TLS HELLO, 10 MiB direct-edge from cloudflare.

## 2026-11-28 — host-tester parity (v1.1.0): 10/10 replica PASS from the public internet

- Root cause of the official speedtest.net host-tester failure: FOUR gaps
  vs the reference surface — (1) connections were closed after every
  request (no keep-alive, check #9), (2) no ALPN h2/http1.1 (check #5),
  (3) upload.php slow-upload early answer was not a real time window
  (check #7/max_upload), (4) the official http_legacy_fallback random*.jpg
  assets were not served byte-exact (check #8).
- Fixes: shouldKeepAlive (HTTP/1.1 default keep-alive, Connection:close /
  HTTP/1.0 semantics), tls NextProtos [h2,http/1.1], real 2.5 s
  SLOW_UPLOAD_RESPONSE_MS window answering size=<declared CL> for trickling
  bodies, OoklaServer.legacyAssetsDir serving the 10 official JPEGs
  byte-exact from /var/lib/speedtestserver/legacy (245,388–31,625,365 B,
  sha-verified), absent-Host -> 307 parity.
- scripts/hosttester_check.py replicates the official 10-check sequence;
  VPS-1 v1.1.0 from the public internet: **10/10 PASS** (check #7 at
  0.52 s / 1.34 s vs the tester's 10 s timeout; ALPN h2).
- Regression gates after v1.1.0: battery 22/22; official CLI EXIT=0
  (DL 221.8 Mbps / UL 91.5 Mbps / loss 0.39%, busy-hour WAN); NetGauge-in-
  TLS HELLO with ALPN h2; direct edge 10 MiB from cloudflare; /swarm/v1
  health ok. VPS-0: not deployed (gate G1 clock running; UAEG :3902 only).
