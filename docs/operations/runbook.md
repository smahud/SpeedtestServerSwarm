# Operator runbook — install / update / leave / recovery

## Install (fresh node)

```
git clone https://github.com/smahud/SpeedtestServerSwarm
cd SpeedtestServerSwarm && go build -o speedtestserver ./cmd/speedtestserver
sudo ./install.sh            # idempotent; least-privilege systemd unit
sudo systemctl start speedtestserver
```

Ports come from `OoklaServer.properties` (default `5060,8080`; 8080
mandatory, fail-closed).

Verify (both ports must answer):

```
python3 - <<'PY'
import socket
for port in (5060, 8080):
    s = socket.create_connection(("YOURHOST", port), 3); s.settimeout(3)
    s.sendall(b"HI\n")
    print(port, "->", s.recv(128))
    s.close()
PY
```

→ each must reply `HELLO 2.11 ...`.

## Update (automatic, staged)

`auto-update.sh` converges each node to the newest SIGNED release:
fetch manifest → verify ed25519 (embedded trust anchor) + SHA-256 → swap
atomically → health check → rollback to last-known-good on failure. Nodes
stagger updates (jitter), never synchronized restarts. If a Master outage
coincides, nodes still verify releases through the repository + peer
announcements.

## Leave / uninstall

`sudo ./install.sh --uninstall` — stops and removes the service, unit, and
local identity. Announce departure to reachable peers; records expire by
staleness.

## Recovery

**Master unreachable:** fresh enrollments wait (retry with jitter). Old
nodes keep serving + cooperating via peers. Nothing breaks for users.

**Master relocation (signed manifest):** publish manifest rev+1 signed by
the master key; nodes verify through any reachable trusted path (discovery
DNS, peer gossip) and converge. Rollback/replay/conflict rejected in code.

**Trust rotation (planned cadence: yearly or on suspicion):** operator
signs a key-rotation manifest with the ROOT key offline; nodes accept the
new master key only via that manifest. Full compromise recovery (root
suspected): new network ID, new root anchor shipped in a signed release,
manual re-enrollment — see architecture.md "recovery" and SECURITY.md.

**Node crash/reboot:** systemd Restart=on-failure; identity persisted on
disk survives; membership recovers via gossip.

## Cloudflare Guest (optional, per contributing operator)

One Worker per operator account, metadata mirror ONLY. Failure mode is
graceful: native service and peer sync never depend on it. Never give the
Guest anything but public control-plane data; never route payload to it.

## 2026-11-28 — v1.1.1 ALPN fix + signed auto-update path

- v1.1.0 regression (fixed in v1.1.1): `NextProtos [h2, http/1.1]` offered
  h2 with no HTTP/2 implementation. Proof from the public internet: negotiate
  h2 on :8080, send the HTTP/2 preface, server answers NetGauge `ERROR\n`
  instead of a SETTINGS frame — h2-preferring clients (hosted tester /
  browsers) failed the HTTPS check. Parity: reference TLSSocket sets no
  ALPN callback; official Poco binary serves none → daemon advertises ONLY
  `http/1.1`. h2-preferring clients now land on http/1.1 and get 200 OK.
- Certificates verified from the public internet (strict, chain-validating):
  VPS-1 :8080 & :3902 — Let's Encrypt wildcard `*.lumajangnetworks.my.id`,
  chain complete, TLS 1.3, expires 2027-01-08; VPS-0 :3902 — Let's Encrypt
  `speedtest.yapsidarussalam.or.id`, expires 2027-02-25 (:8080 not yet
  deployed, operator gate G1–G7; :443 serves siakad, a different app).
- OoklaServer.properties parity audited against the official reference: all
  protocol-relevant keys supported (ports/domains/UA filter/ipTracking/
  clientAuthToken/websocket frame limit/verificationMode none implied/
  minimumTLSProtocol 1.2). `openSSL.server.certificateFile` accepts
  fullchain.pem (chain verified served complete). Tuning-only keys
  (workerThreadPool.*, metricTopIpCount, useIPv6/addresses) are Go-runtime
  equivalents (bind-all default matches official defaults).
- Signed auto-update path now exists: release v1.1.1 ships `manifest.json`
  (ed25519 signature over canonical {version,sha256,url}, verified by
  `auto-update.sh` against the embedded trust anchor `trust_release.pub`)
  — **operator one-liner to deploy v1.1.1 on VPS-1**:
  ```
  sudo STS_MANIFEST_URL=https://github.com/smahud/SpeedtestServerSwarm/releases/download/v1.1.1/manifest.json \
       STS_GITHUB_TOKEN=<repo-token> \
       /opt/speedtestserver/auto-update.sh
  ```
  Prereq (once): `sudo install -m0644 trust_release.pub /opt/speedtestserver/trust/release.pub`
  (token is REQUIRED while the repo is private — release assets 404 anonymously;
  fetch `trust_release.pub` from the same release assets)
  Health probe built in (HI→HELLO on :8080, rollback on failure).
