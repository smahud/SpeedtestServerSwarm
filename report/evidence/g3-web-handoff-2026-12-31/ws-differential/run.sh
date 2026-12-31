#!/usr/bin/env bash
# LAB ONLY. Runs the pinned official server and this repository's daemon on the
# loopback of a private network namespace and compares their WebSocket lanes.
# Needs root. usage: run.sh <OoklaServer 2.11.5.2 linux x86_64> <speedtestserver>
set -euo pipefail
here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
if [ "${3:-}" != inside ]; then
  echo "f19e5ed240dc185bcaf6ca96e0fa40d5ee53e3a543f4c562082ac0d8d92f027a  $1" | sha256sum -c --quiet
  exec unshare -n "${BASH_SOURCE[0]}" "$(realpath "$1")" "$(realpath "$2")" inside
fi
python3 -c 'import fcntl, socket, struct; fcntl.ioctl(socket.socket(), 0x8914, struct.pack("16sH14s", b"lo", 1, b""))' # lo up
work=$(mktemp -d)
mkdir "$work/ref" "$work/own"
install -m 755 "$1" "$work/ref/OoklaServer"
printf 'OoklaServer.%s\n' 'tcpPorts = 15061' 'udpPorts = 15061' 'useIPv6 = false' 'allowedDomains = *' 'enableAutoUpdate = false' > "$work/ref/OoklaServer.properties"
printf 'OoklaServer.%s\n' 'tcpPorts = 8080' 'udpPorts = 8080' 'httpPorts = 8080' 'useIPv6 = false' 'allowedDomains = *' > "$work/own/OoklaServer.properties"
(cd "$work/ref" && exec ./OoklaServer > log 2>&1) & ref=$!
(cd "$work/own" && STS_ROLE=node exec "$2" -config OoklaServer.properties -state state > log 2>&1) & own=$!
trap 'kill $ref $own 2>/dev/null; sleep 1; pkill -9 -f "$work/ref/OoklaServer" || true; rm -rf "$work"' EXIT
sleep 5
python3 "$here/ws_frames_probe.py" official=15061 swarm=8080
