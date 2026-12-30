#!/usr/bin/env bash
# LAB ONLY: one real official client, three isolated "physical nodes", the web
# handoff of docs/architecture/web-handoff-307.md. See README.md.
#
#   sudo ./run.sh <client> <combination>...
#
#   client       chromium | edge | mobile | firefox | webkit | netgauge
#   combination  base (no handoff, VPS-1 alone) | 1 | 01 | 12 | 02 | 012
#
# Environment: OUT (default /tmp/web-handoff), TAG (suffix of the run name),
# RTT (60ms), MBPS (100, per node and direction), PEER_REFRESH (50ms).
set -euo pipefail
here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
root=$(cd "$here/../.." && pwd)
out=${OUT:-/tmp/web-handoff}
client=${1:?client}
shift
[ $# -gt 0 ] || { echo "usage: run.sh <client> <combination>..." >&2; exit 2; }
[ "$(id -u)" = 0 ] || { echo "run.sh needs root (network namespaces, tun)" >&2; exit 2; }

ep=speedtest.lumajangnetworks.my.id        # registered hostname of server 75239 (VPS-1)
node1=node1.lumajangnetworks.my.id         # VPS-1's own payload hostname (does not exist yet)
node0=speedtest.yapsidarussalam.or.id      # VPS-0
node2=kudus.an-group.my.id                 # VPS-2

mkdir -p "$out/bin" "$out/certs" "$out/etc/ssl/certs"
(cd "$here/labnode" && go build -o "$out/bin/labnode" .)
(cd "$here/wan" && go build -o "$out/bin/wan" .)
(cd "$root" && go build -o "$out/bin/sessioneval" ./cmd/sessioneval)

# Throwaway CA and certificates, valid for this lab only.
if [ ! -e "$out/certs/spki.txt" ]; then
  cd "$out/certs"
  openssl ecparam -name prime256v1 -genkey -noout -out ca.key
  openssl req -x509 -new -key ca.key -days 30 -subj "/CN=web-handoff lab CA" -addext keyUsage=critical,keyCertSign -out ca.crt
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

# What the client sees as /etc: lab names, no DNS, lab CA trusted.
cat > "$out/etc/hosts" <<H
127.0.0.1 localhost www.speedtest.net speedtest.net r.cdnst.net b.cdnst.net
203.0.113.1 $ep $node1
203.0.113.10 $node0
203.0.113.2 $node2
H
echo "nameserver 127.0.0.1" > "$out/etc/resolv.conf"
cat /etc/ssl/certs/ca-certificates.crt "$out/certs/ca.crt" > "$out/etc/ssl/certs/ca-certificates.crt"

unset HTTP_PROXY HTTPS_PROXY ALL_PROXY NO_PROXY http_proxy https_proxy all_proxy no_proxy
ns=(python3 "$here/tools/netns.py" exec) # an array, so that $! is the program itself
pids=()
cleanup() {
  [ ${#pids[@]} -eq 0 ] || kill "${pids[@]}" 2>/dev/null || true
  [ ${#pids[@]} -eq 0 ] || wait "${pids[@]}" 2>/dev/null || true
  pids=()
  python3 "$here/tools/netns.py" down
}
trap cleanup EXIT

run_one() {
  local combo=$1 run targets="" dispatch=() version status=0
  run="$client-$combo${TAG:+-$TAG}"
  local d="$out/runs/$run"
  rm -rf "$d"
  mkdir -p "$d"
  [[ $combo == *1* ]] && targets="$targets,https://$node1:8080=1"
  [[ $combo == *0* ]] && targets="$targets,https://$node0:8080=1"
  [[ $combo == *2* ]] && targets="$targets,https://$node2:8080=1"
  if [ "$combo" != base ]; then
    dispatch=(-dispatch-host "$ep" -payload-cert "$out/certs/node1.crt" -targets "${targets#,}"
      -peers 203.0.113.10:18080,203.0.113.2:18080 -peer-refresh "${PEER_REFRESH:-50ms}")
  fi

  python3 "$here/tools/netns.py" up
  local mbps=${MBPS:-100}
  "$out/bin/wan" -rtt "${RTT:-60ms}" -stats "$d/wan.json" \
    -ports "wh-cl=198.51.100.2=0,wh-n1=203.0.113.1=$mbps,wh-n0=203.0.113.10=$mbps,wh-n2=203.0.113.2=$mbps" 2> "$d/wan.log" &
  local wan=$!
  "${ns[@]}" wh-cl --etc "$out/etc" -- node "$here/client/stub.js" "$out/certs" "$d/www.log" > "$d/stub.log" 2>&1 & pids+=($!)
  node_up() { # namespace, address, name, extra flags...
    local space=$1 ip=$2 name=$3
    shift 3
    "${ns[@]}" "$space" -- "$out/bin/labnode" -bind "$ip" -cert "$out/certs/$name.crt" -key "$out/certs/leaf.key" -metrics "$d/$name.jsonl" "$@" > "$d/$name.log" 2>&1 &
    pids+=($!)
  }
  node_up wh-n1 203.0.113.1 vps1 "${dispatch[@]}"
  node_up wh-n0 203.0.113.10 vps0
  node_up wh-n2 203.0.113.2 vps2
  sleep 1.5
  touch "$d/www.log"

  if [ "$client" = netgauge ]; then
    version=replay
    "${ns[@]}" wh-cl --etc "$out/etc" -- timeout 120 python3 "$here/client/netgauge.py" "$ep" > "$d/netgauge.json" 2> "$d/client.log" || status=$?
  else
    "${ns[@]}" wh-cl --etc "$out/etc" -- timeout 170 node "$here/client/web.js" "$client" "$d" "$out/certs" > "$d/client.log" 2>&1 || status=$?
    version=$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["browser"])' "$d/client.json")
  fi

  kill "${pids[@]}" 2>/dev/null || true
  wait "${pids[@]}" 2>/dev/null || true
  pids=()
  kill "$wan"
  wait "$wan" 2>/dev/null || true
  python3 "$here/tools/netns.py" down
  touch "$d"/vps{0,1,2}.jsonl
  local commit
  commit=$(git -C "$root" rev-parse HEAD)$(git -C "$root" diff --quiet HEAD -- cmd internal tests/web-handoff || echo "-dirty")
  printf '{"run":"%s","client":"%s","client_version":"%s","combination":"%s","commit":"%s","rtt":"%s","mbps_per_node":%s,"class":"LAB"}\n' \
    "$run" "$client" "$version" "$combo" "$commit" "${RTT:-60ms}" "$mbps" > "$d/run.json"
  python3 "$here/tools/report.py" judge "$d" "$out/bin/sessioneval"
  [ "$status" = 0 ] || echo "note: client exit $status, see $d" >&2
}

for combo in "$@"; do run_one "$combo"; done
