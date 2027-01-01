#!/usr/bin/env bash
# LAB ONLY — the ONE-MACHINE variant of tests/web-handoff/run.sh for
# environments WITHOUT root network namespaces and /dev/net/tun (e.g. the
# agent sandbox): the same mechanism (307 handoff, cross-origin CORS,
# per-UUID attribution, the project's own evaluator) reproduced with all
# "nodes" as loopback aliases on 127.0.0.2/.3/.4 and the browser driven
# inside a mount namespace whose /etc/hosts pins the lab names.
#
# Honest class: MECHANISM-LEVEL reproduction, one machine, no WAN
# emulator, no physical separation — the canonical multi-machine evidence
# is the g3 branch's run.sh (see report/evidence/g3-web-handoff-2026-12-31)
# and this loopback lab's results are recorded with class "LAB-LOOPBACK".
#
#   ./run-loopback.sh <client> <combination>...
#
#   client       chromium | edge | mobile | firefox | webkit | netgauge
#   combination  base (no handoff, the dispatcher serves alone) | 1 | 01 | 02 | 012
#
# Environment: OUT (default /tmp/web-handoff-loopback), TAG, NODE_8080 base.
# Needs: user namespaces (unshare -rm), Go, Node + the client/node_modules
# of the canonical lab, python3, openssl. No root, no /dev/net/tun, no
# network egress for the browser (names pinned to loopback).
set -euo pipefail
here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
root=$(cd "$here/../.." && pwd)
out=${OUT:-/tmp/web-handoff-loopback}
client=${1:?client}
shift
[ $# -gt 0 ] || { echo "usage: run-loopback.sh <client> <combination>..." >&2; exit 2; }
command -v unshare >/dev/null || { echo "unshare required" >&2; exit 2; }
unshare -rm true 2>/dev/null || { echo "unprivileged user namespaces not available here" >&2; exit 2; }

ep=speedtest.lumajangnetworks.my.id        # registered hostname of server 75239 (the dispatcher)
node1=node1.lumajangnetworks.my.id         # the dispatcher's OWN payload hostname
node0=speedtest.yapsidarussalam.or.id      # VPS-0
node2=kudus.an-group.my.id                 # VPS-2
# one machine, three nodes: the native planes are loopback ALIASES
# (127.0.0.2/.3/.4:8080) and each node's metadata listener gets its own
# loopback port (the canonical lab separates them by namespace instead).

mkdir -p "$out/bin" "$out/certs" "$out/etc/ssl/certs" "$out/runs"
(cd "$here/labnode" && go build -o "$out/bin/labnode" .)
(cd "$root" && go build -o "$out/bin/sessioneval" ./cmd/sessioneval)

# Throwaway CA and certificates, valid for this lab only (same recipe as
# the canonical run.sh).
if [ ! -e "$out/certs/spki.txt" ]; then
  cd "$out/certs"
  openssl ecparam -name prime256v1 -genkey -noout -out ca.key
  openssl req -x509 -new -key ca.key -days 30 -subj "/CN=web-handoff loopback lab CA" -addext keyUsage=critical,keyCertSign -out ca.crt
  openssl ecparam -name prime256v1 -genkey -noout -out leaf.key
  issue() { # file, hostnames...
    local f=$1 h san=""
    shift
    for h in "$@"; do san="$san,DNS:$h"; done
    openssl req -new -key leaf.key -subj "/CN=$1" -out "$f.csr"
    openssl x509 -req -in "$f.csr" -CA ca.crt -CAkey ca.key -CAcreateserial -days 30 -out "$f.crt" \
      -extfile <(printf 'subjectAltName=%s\nextendedKeyUsage=serverAuth\nauthorityKeyIdentifier=keyid\n' "${san#,}") 2>/dev/null
  }
  issue vps1 "$ep"
  issue node1 "$node1"
  issue vps0 "$node0"
  issue vps2 "$node2"
  issue www www.speedtest.net speedtest.net r.cdnst.net b.cdnst.net
  openssl pkey -in leaf.key -pubout -outform der | openssl dgst -sha256 -binary | base64 > spki.txt
  cd - > /dev/null
fi

# The client-visible /etc: lab names (no DNS), lab CA trusted, no proxy.
cat > "$out/etc/hosts" <<H
127.0.0.1 localhost www.speedtest.net speedtest.net r.cdnst.net b.cdnst.net
127.0.0.2 $ep $node1
127.0.0.3 $node0
127.0.0.4 $node2
H
echo "nameserver 127.0.0.1" > "$out/etc/resolv.conf"
cat /etc/ssl/certs/ca-certificates.crt "$out/certs/ca.crt" > "$out/etc/ssl/certs/ca-certificates.crt"

# Everything below runs inside ONE mount namespace with that /etc — the
# browsers, the stub, and the replay client all resolve the lab names only.
# Nothing in it can reach the real internet names, and no /etc/hosts edit
# is visible outside the wrapper (the V66 incident class cannot recur).
runin() { # out-dir, cwd, command...
  local o=$1 c=$2; shift 2
  unshare -rm bash -c '
    set -euo pipefail
    mount --bind "$1/etc/hosts" /etc/hosts
    mount --bind "$1/etc/resolv.conf" /etc/resolv.conf
    mount --bind "$1/etc/ssl/certs/ca-certificates.crt" /etc/ssl/certs/ca-certificates.crt
    cd "$2"
    shift 2
    exec "$@"
  ' _ "$o" "$c" "$@"
}

pids=()
cleanup() { [ ${#pids[@]} -eq 0 ] || kill "${pids[@]}" 2>/dev/null || true; pids=(); }
trap cleanup EXIT

run_one() {
  local combo=$1 run targets="" dispatch=() status=0
  run="$client-$combo${TAG:+-$TAG}"
  local d="$out/runs/$run"
  rm -rf "$d"
  mkdir -p "$d"
  [[ $combo == *1* ]] && targets="$targets,https://$node1:8080=1"
  [[ $combo == *0* ]] && targets="$targets,https://$node0:8080=1"
  [[ $combo == *2* ]] && targets="$targets,https://$node2:8080=1"
  if [ "$combo" != base ]; then
    dispatch=(-dispatch-host "$ep" -payload-cert "$out/certs/node1.crt" -targets "${targets#,}"
      -peers 127.0.0.3:18082,127.0.0.4:18083 -peer-refresh 50ms)
  fi

  # The nodes bind loopback aliases directly (no namespaces needed) and
  # the metadata channel rides plain loopback HTTP (per-node ports: one
  # machine, no namespace separation).
  "$out/bin/labnode" -bind 127.0.0.2 -cert "$out/certs/vps1.crt" -key "$out/certs/leaf.key" -metrics "$d/vps1.jsonl" -meta :18081 "${dispatch[@]}" > "$d/vps1.log" 2>&1 & pids+=($!)
  "$out/bin/labnode" -bind 127.0.0.3 -cert "$out/certs/vps0.crt" -key "$out/certs/leaf.key" -metrics "$d/vps0.jsonl" -meta :18082 > "$d/vps0.log" 2>&1 & pids+=($!)
  "$out/bin/labnode" -bind 127.0.0.4 -cert "$out/certs/vps2.crt" -key "$out/certs/leaf.key" -metrics "$d/vps2.jsonl" -meta :18083 > "$d/vps2.log" 2>&1 & pids+=($!)
  sleep 1.5

  # The stub (archived official page) and the client run INSIDE the mount
  # namespace so their name resolution is the lab's only.
  runin "$out" "$here/client" node stub-loopback.js "$out/certs" "$d/www.log" > "$d/stub.log" 2>&1 & pids+=($!)
  sleep 1
  touch "$d/www.log"

  if [ "$client" = netgauge ]; then
    version=replay
    LAB_CLIENT_IP=127.0.0.1 runin "$out" "$here/client" timeout 120 python3 netgauge.py "$ep" > "$d/netgauge.json" 2> "$d/client.log" || status=$?
  else
    runin "$out" "$here/client" timeout 170 node web-loopback.js "$client" "$d" "$out/certs" > "$d/client.log" 2>&1 || status=$?
    version=$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["browser"])' "$d/client.json")
  fi

  kill -9 "${pids[@]}" 2>/dev/null || true
  wait "${pids[@]}" 2>/dev/null || true
  pids=()
  # V70 P0.7 harness fix: the stub runs inside a `unshare -rm` wrapper, so
  # killing the captured PID kills only the WRAPPER — the node process
  # survives as an orphan, keeps holding 127.0.0.1:8443, and the NEXT
  # combo's stub dies on EADDRINUSE while its pages are silently served
  # by THIS run's leftover stub (www.log of the next run stays empty ->
  # false "client exit 1"). Kill the real node by its unique argv pattern.
  pkill -9 -f "stub-loopback.js $out/certs" 2>/dev/null || true
  # ... then wait for the port to actually free before the next run starts
  # its own stub (a live leftover stub would serve the NEXT run's pages
  # into THIS run's www.log)
  for _ in $(seq 1 40); do
    python3 -c "import socket,sys
try:
    s=socket.create_connection(('127.0.0.1',8443),0.3); s.close(); sys.exit(1)
except Exception: sys.exit(0)" && break
    sleep 0.5
  done
  touch "$d"/vps{0,1,2}.jsonl
  # no WAN emulator on one machine: byte triad = client result + per-node
  # metrics (the third source of the canonical lab does not exist here)
  printf '{}' > "$d/wan.json"
  local commit
  commit=$(git -C "$root" rev-parse HEAD)$(git -C "$root" diff --quiet HEAD -- cmd internal tests/web-handoff || echo "-dirty")
  printf '{"run":"%s","client":"%s","client_version":"%s","combination":"%s","commit":"%s","rtt":"loopback","mbps_per_node":0,"class":"LAB-LOOPBACK"}\n' \
    "$run" "$client" "$version" "$combo" "$commit" > "$d/run.json"
  python3 "$here/tools/report.py" judge "$d" "$out/bin/sessioneval"
  [ "$status" = 0 ] || echo "note: client exit $status, see $d" >&2
}

for combo in "$@"; do run_one "$combo"; done
