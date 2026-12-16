#!/usr/bin/env bash
# Differential lab: runs reference OoklaServer 2.11.5.2 and the Go daemon
# sequentially (different ports to dodge TIME_WAIT rebinding), probes both
# with the same suite, saves structured JSON.
set -uo pipefail
cd /home/z/work/difflab
REF=/home/z/work/ref-run/OoklaServer
GO=/home/z/work/gorun/speedtestserver
REFPORT=18080
GOPORT=18081
OUT=/home/z/work/difflab/results
mkdir -p "$OUT"

run_daemon () { # $1=ref|go  $2=certless|cert
  local bin="$REF"; local dir=/home/z/work/ref-run; local port=$REFPORT
  [ "$1" = "go" ] && { bin="$GO"; dir=/home/z/work/gorun; port=$GOPORT; }
  local ports="$port"
  if [ "$1" = "go" ]; then ports="8080,$port"; fi   # Go daemon: 8080 mandatory (CONTRACT §2)
  local certlines=""
  if [ "$2" = "cert" ]; then
    certlines="openSSL.server.certificateFile = /home/z/work/difflab/cert.pem
openSSL.server.privateKeyFile = /home/z/work/difflab/key.pem"
  fi
  cat > "$dir/OoklaServer.properties" <<EOF
OoklaServer.tcpPorts = $ports
OoklaServer.udpPorts = $ports
OoklaServer.openFirewall = false
OoklaServer.maxConnections = 100
OoklaServer.allowedDomains = speedtest.lumajangnetworks.my.id
OoklaServer.enableAutoUpdate = false
$certlines
EOF
  if [ "$1" = "go" ]; then
    (cd "$dir" && STS_ROLE=node STS_STATE_DIR="$dir/state" nohup "$bin" > daemon.log 2>&1 & echo $! > daemon.pid)
  else
    (cd "$dir" && nohup "$bin" > daemon.log 2>&1 & echo $! > daemon.pid)
  fi
  for i in $(seq 1 40); do
    if (exec 3<>/dev/tcp/127.0.0.1/$port) 2>/dev/null; then exec 3>&- 3<&-; return 0; fi
    sleep 0.5
  done
  echo "daemon $1 ($2) failed to listen on $port" >&2; return 1
}

stop_daemon () { # $1=ref|go
  local dir=/home/z/work/ref-run; local port=$REFPORT
  [ "$1" = "go" ] && { dir=/home/z/work/gorun; port=$GOPORT; }
  [ -f "$dir/daemon.pid" ] && kill "$(cat "$dir/daemon.pid")" 2>/dev/null
  sleep 1
  [ "$1" = "ref" ] && pkill -x OoklaServer 2>/dev/null
  [ "$1" = "go" ] && pkill -x speedtestserver 2>/dev/null
  for i in $(seq 1 20); do
    if ! (exec 3<>/dev/tcp/127.0.0.1/$port) 2>/dev/null; then exec 3>&- 3<&-; return 0; fi
    sleep 0.5
  done
  echo "port $port still busy after stop" >&2
  return 1
}

for mode in certless cert; do
  for impl in ref go; do
    port=$REFPORT; [ "$impl" = "go" ] && port=$GOPORT
    run_daemon "$impl" "$mode" || { stop_daemon "$impl"; continue; }
    python3 probe.py "$port" "$impl" "$mode" > "$OUT/${impl}_${mode}.json" 2> "$OUT/${impl}_${mode}.err"
    stop_daemon "$impl"
  done
done
echo "probes done"
