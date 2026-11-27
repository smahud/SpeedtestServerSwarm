#!/bin/bash
# SpeedtestServerSwarm installer — fail-closed, idempotent, no download-and-execute.
# Usage: sudo ./install.sh [--dry-run] [--uninstall]
set -euo pipefail

DRY=0; UNINSTALL=0; START=0
for a in "$@"; do
  case "$a" in
    --dry-run) DRY=1 ;;
    --uninstall) UNINSTALL=1 ;;
    --start) START=1 ;;
    *) echo "unknown flag: $a"; exit 2 ;;
  esac
done

PREFIX=/opt/speedtestserver
BIN_SRC="$(dirname "$0")/speedtestserver"
BIN_DST="$PREFIX/speedtestserver"
UNIT=/etc/systemd/system/speedtestserver.service
USER=speedtest

run() { if [ "$DRY" = 1 ]; then echo "[dry-run] $*"; else "$@"; fi; }

if [ "$UNINSTALL" = 1 ]; then
  echo "leave procedure: stop, disable, remove unit, remove binary+state"
  run systemctl stop speedtestserver 2>/dev/null || true
  run systemctl disable speedtestserver 2>/dev/null || true
  run rm -f "$UNIT"
  run rm -rf "$PREFIX"
  echo "uninstalled (local identity removed; to formally leave the swarm the node announces LEAVE to peers/master if reachable)"
  exit 0
fi

[ "$(id -u)" = 0 ] || { echo "run as root (sudo)"; exit 1; }
[ -x "$BIN_SRC" ] || { echo "missing $BIN_SRC — build with: go build -o speedtestserver ./cmd/speedtestserver"; exit 1; }

run mkdir -p "$PREFIX"
run useradd -r -s /usr/sbin/nologin "$USER" 2>/dev/null || true
run install -m 0755 -o "$USER" "$BIN_SRC" "$BIN_DST"
run install -m 0644 /dev/null "$PREFIX/speedtestserver.env"
run mkdir -p /var/lib/speedtestserver
run chown "$USER" /var/lib/speedtestserver 2>/dev/null || true
# OoklaServer.properties = single port source (default 5060,8080; 8080 mandatory)
if [ ! -f "$PREFIX/OoklaServer.properties" ]; then
  cat > /tmp/ookla.props <<'PROPS'
# OoklaServer.properties — SpeedtestServerSwarm (single port source)
OoklaServer.tcpPorts = 5060,8080
OoklaServer.udpPorts = 5060,8080
OoklaServer.httpPorts = 8080
PROPS
  run install -m 0644 /tmp/ookla.props "$PREFIX/OoklaServer.properties"
fi

cat > /tmp/sts.unit <<EOF
[Unit]
Description=SpeedtestServerSwarm native daemon
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
User=$USER
ExecStart=$BIN_DST -config $PREFIX/OoklaServer.properties
Restart=on-failure
RestartSec=5
# least privilege: no new privileges, protect home/system
NoNewPrivileges=true
ProtectHome=true
ProtectSystem=strict
ReadWritePaths=/var/lib/speedtestserver
PrivateTmp=true
LimitNOFILE=65536
EnvironmentFile=-$PREFIX/speedtestserver.env

[Install]
WantedBy=multi-user.target
EOF
run install -m 0644 /tmp/sts.unit "$UNIT"
run systemctl daemon-reload
run systemctl enable speedtestserver
if [ "$START" = "1" ] && [ "$DRY" = "0" ]; then
  systemctl start speedtestserver
  sleep 2
  if systemctl is-active --quiet speedtestserver; then
    echo "started and active (ports from OoklaServer.properties: 5060,8080)"
  else
    echo "start failed — check journalctl -u speedtestserver"; exit 1
  fi
fi
echo "installed. start with: systemctl start speedtestserver (or re-run with --start)"
echo "NOTE for official Ookla hosting parity also open/serve 5060: set ports=8080,5060"
