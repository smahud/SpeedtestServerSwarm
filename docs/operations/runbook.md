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
