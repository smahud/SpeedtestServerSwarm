# SpeedtestServerSwarm

Native, cooperative speedtest server infrastructure in Go.

**What it is:** a fresh, independent implementation of an
OoklaServer-compatible native speedtest server plus a cooperative swarm
control plane. One static binary serves every role; nodes discover each
other, exchange signed policy and network intelligence, and converge on
signed releases — while every node remains a complete, standalone
speedtest endpoint.

**What it is not:** it is not a fork of, and shares no history with,
`smahud/SpeedtestServer` (that repository is a read-only reference). It does
not relay measurement payload through any controller, does not offload
payload to Cloudflare, and makes no claim of per-session bandwidth
aggregation — the official CLI pins one endpoint per test (see
`docs/architecture/feasibility.md` for the evidence-based verdict). The real
cooperative capability is **multi-user aggregate capacity** plus shared
network intelligence.

## Roles

| Role | What runs | Notes |
|---|---|---|
| `node` | native daemon + swarm agent | default for every install |
| `master` | node + control API (enrollment, signed manifest, policy) | initially one host; movable via signed manifest |
| `node+guest` | node + (optional) one CF Worker mirroring control-plane metadata | metadata only; never payload; optional |

## Quick start (Debian/Linux, amd64/arm64)

```
go build -o speedtestserver ./cmd/speedtestserver
sudo ./install.sh                 # installs to /opt/speedtestserver, systemd unit
sudo systemctl start speedtestserver
```

**Port policy (binding, inherited from the old repository):** the ONLY port
source is `OoklaServer.properties` — `OoklaServer.tcpPorts = 5060,8080` by
default, with **port 8080 mandatory** (fail-closed: the daemon refuses to
start without it) for every service need of the project. A test-only
`-ports` override exists but also enforces the 8080 rule.

Requirements: Linux (systemd), outbound HTTPS 443 for control/update
traffic, public 8080 TCP+UDP for the speedtest service (add 5060 for
full official-hosting port parity). No Docker/K8s/Cloudflare/UAEG required.

For the development sandbox: `go test ./...` (unit + race), then
`./speedtestserver -ports 8080` and verify with any NetGauge client —
`HI` → `HELLO ...`, `GETIP` → `YOURIP <ip>`.

## What's implemented (v0.1.0)

- NetGauge TCP line protocol with byte parity to the reference semantics
  (`docs/architecture/protocol-parity.md`), including DOWNLOAD/UPLOAD
  framing, PING/PONG, session UUIDs, three-strikes, strict GETIP.
- UDP loss responder (`LOSS`/`RECV` counting, anti-spoof, session bounds).
- First-byte multiplexer on one port: raw NetGauge / TLS-wrapped NetGauge /
  HTTP parity surface (`/hi`, `/latency.txt`, `crossdomain.xml`, `upload`,
  `randomNxN.jpg`, security headers).
- Swarm: ed25519 identity, signed policy + manifest verification (rollback /
  replay / expiry / foreign-network rejection), gossip anti-entropy with
  per-peer rate limits and dedup, membership registry with health states.
- Master control API: automatic enrollment after explicit consent,
  challenge/response identity proof, members list, signed manifest.
- Installer (idempotent, least-privilege systemd) and fail-closed signed
  auto-update with health check and rollback.

Known gaps (honest): WS/WSS NetGauge framing not yet ported; TLS-wrapped
NetGauge lacks a cert integration test; official-CLI battery not yet run
against the Go daemon (upstream TS reference passed it 3/3 in its lab).

## Repository layout

```
cmd/speedtestserver/     single native binary (all roles)
internal/native/         NetGauge engine, multiplexer, UDP loss
internal/httpapi/         HTTP parity surface
internal/swarm/          identity, trust, registry, gossip
internal/control/         master enrollment/policy API
installer/               install helpers
tests/                   fixtures and cross-package scenarios (growing)
docs/architecture/       ADRs, protocol parity, trust model, feasibility
docs/learning_module/    curated upstream learning + SOURCES.md
docs/operations/         runbooks, recovery, migration
```

## Security & participation

Read `TERMS_OF_SERVICE.md` before joining: hosts must be dedicated, consent
to telemetry and signed automatic updates, and accept revocable operator
administration. Report security issues per `SECURITY.md`. Root trust is an
offline operator key; no shared secret exists in this repository.

## License

MIT (see `LICENSE`). The OoklaServer protocol knowledge in
`docs/learning_module/` was derived from authorized observation of our own
deployments; no proprietary Ookla binaries or code are redistributed.
