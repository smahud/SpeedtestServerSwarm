#!/bin/bash
# SpeedtestServerSwarm installer — fail-closed, idempotent, no download-and-execute.
# Usage: sudo ./install.sh [--dry-run] [--uninstall]
set -euo pipefail

DRY=0; UNINSTALL=0; START=0; ROLE="node"; CONSENT=""
for a in "$@"; do
  case "$a" in
    --dry-run) DRY=1 ;;
    --uninstall) UNINSTALL=1 ;;
    --start) START=1 ;;
    --role=*) ROLE="${a#--role=}" ;;
    --consent=*) CONSENT="${a#--consent=}" ;;
    *) echo "unknown flag: $a"; exit 2 ;;
  esac
done
case "$ROLE" in node|master|node+guest) ;; *) echo "bad role: $ROLE (node|master|node+guest)"; exit 2 ;; esac

PREFIX=/opt/speedtestserver
BIN_SRC="$(dirname "$0")/speedtestserver"
BIN_DST="$PREFIX/speedtestserver"
UNIT=/etc/systemd/system/speedtestserver.service
USER=speedtest

run() { if [ "$DRY" = 1 ]; then echo "[dry-run] $*"; else "$@"; fi; }

if [ "$UNINSTALL" = 1 ]; then
  echo "leave procedure: announce LEAVE (best-effort), stop, disable, remove unit, remove binary+state"
  # best-effort authenticated leave announcement to the controller (if the
  # node is enrolled and reachable); failure never blocks local teardown.
  if [ -x "$BIN_DST" ] && [ -f "$PREFIX/OoklaServer.properties" ]; then
    "$BIN_DST" -config "$PREFIX/OoklaServer.properties" -leave 2>/dev/null || true
  fi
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
run install -m 0755 -o root -g root "$BIN_SRC" "$BIN_DST"
run install -m 0644 /dev/null "$PREFIX/speedtestserver.env"
run mkdir -p /var/lib/speedtestserver
run chown "$USER" /var/lib/speedtestserver 2>/dev/null || true
# dedicated-host ToS consent (explicit only, never inferred from sudo use):
# --consent=<tos-version> records acceptance; without it we only install
# standalone-native mode (no swarm enrollment is attempted).
CONSENT_FILE="$PREFIX/consent.txt"
if [ -n "$CONSENT" ] && [ "$DRY" = "0" ]; then
  printf 'tos_version=%s\naccepted_at=%s\ninstaller=%s\nrole=%s\n' \
    "$CONSENT" "$(date -u +%Y-%m-%dT%H:%M:%SZ)" "install.sh" "$ROLE" > "$CONSENT_FILE"
  chmod 0644 "$CONSENT_FILE"
fi

# NOTE (V18 port policy): this legacy local-build installer is retained for
# development use. The P0 production path is install-controller.sh /
# install-node.sh + installer/install-core.sh (one invocation, ToS, trust
# bootstrap, automatic enrollment). Port policy everywhere in this project:
# 8080 is the ONLY public serving port (V18 mandate Part 9); no 5060.
if [ ! -f "$PREFIX/OoklaServer.properties" ]; then
  cat > /tmp/ookla.props <<'PROPS'
# OoklaServer.properties — SpeedtestServerSwarm (single port source)
OoklaServer.tcpPorts = 8080
OoklaServer.udpPorts = 8080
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
ExecStart=$BIN_DST -config $PREFIX/OoklaServer.properties -role $ROLE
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
    echo "started and active (port from OoklaServer.properties: 8080)"
  else
    echo "start failed — check journalctl -u speedtestserver"; exit 1
  fi
fi
echo "installed. start with: systemctl start speedtestserver (or re-run with --start)"
echo "NOTE: the P0 production installers are install-controller.sh / install-node.sh (one invocation)."
