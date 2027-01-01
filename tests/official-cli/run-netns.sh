#!/usr/bin/env bash
# tests/official-cli/run-netns.sh — the V68 ISOLATED official-CLI lab runner.
#
# V67's wrapper isolated the HOSTNAME resolution (mount-ns /etc/hosts) but
# the client still reached the real platform over the network for its
# configuration document — the V68 mandate (§3.6) closed that class:
# network egress itself must be impossible except the lab.
#
# This runner creates a REAL network namespace (unshare -rmn):
#   - only `lo` exists (default-deny egress BY CONSTRUCTION — no route,
#     no veth, nothing to the outside);
#   - /etc/hosts pins: the platform domains (cli.speedtest.net,
#     results.speedtest.net, www.speedtest.net, c.speedtest.net,
#     speedtest.net) -> 127.0.0.1 (the lab's own config service) and the
#     LAB-OWNED measurement hostname -> 127.0.0.2 (the lab daemon);
#   - the lab config service (lab/configserver.py) answers the ONE
#     endpoint the CLI needs (GET /api/cli/config — discovered 2027-01-01,
#     see report/V68_OFFICIAL_CLIENT_RESEARCH.md) with the archived
#     document whose servers list contains ONLY a project-owned entry
#     (id 999001, host lab-speedtest.local) — NO third-party server
#     identity is borrowed (V67's defect, also closed);
#   - result publication is refused (503) by the same service;
#   - the measurement target is the project daemon on 127.0.0.2:8080;
#   - after the run the output JSON is verified: server id/host must be
#     the lab pin, result must be unpublished — else REFUSED (exit 4).
#
# usage: run-netns.sh [-o <evidence-dir>] [-- <extra speedtest args>]
# Environment: CLI_BIN, CLI_SHA256 (defaults: the V68-pinned official
# 1.3.0.102), LAB_TARGET_IP (127.0.0.2).
set -euo pipefail
here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
root=$(cd "$here/../.." && pwd)

CLI_BIN=${CLI_BIN:-/tmp/v68/cli/speedtest}
CLI_SHA256=${CLI_SHA256:-84645c4e3daa44787ede1dc8225abcbbbc71b42703634a1dea3bf1bf1b63442f}
LAB_TARGET_IP=${LAB_TARGET_IP:-127.0.0.2}
LAB_SERVER_ID=999001
LAB_HOSTNAME=lab-speedtest.local

out=""
while [ $# -gt 0 ]; do
  case "$1" in
    -o) out=$2; shift 2 ;;
    --) shift; break ;;
    *) echo "usage: run-netns.sh [-o dir] [-- args]" >&2; exit 2 ;;
  esac
done
[ -f "$CLI_BIN" ] || { echo "official-cli: CLI_BIN $CLI_BIN missing" >&2; exit 2; }
got_sha=$(sha256sum "$CLI_BIN" | awk '{print $1}')
[ "$got_sha" = "$CLI_SHA256" ] || { echo "official-cli: REFUSED — binary sha256 mismatch ($got_sha)" >&2; exit 3; }

[ -n "$out" ] || out=$(mktemp -d -t official-cli-netns-XXXXXX)
mkdir -p "$out"
ts=$(date -u +%Y%m%dT%H%M%SZ)
work=$out/lab-$ts
mkdir -p "$work/certs" "$work/state"

# ---- throwaway CA + certificates (same recipe as the canonical labs) ----
cd "$work/certs"
openssl ecparam -name prime256v1 -genkey -noout -out ca.key
openssl req -x509 -new -key ca.key -days 30 -subj "/CN=official-cli netns lab CA" -addext keyUsage=critical,keyCertSign -out ca.crt
openssl ecparam -name prime256v1 -genkey -noout -out leaf.key
openssl req -new -key leaf.key -subj "/CN=cli.speedtest.net" -out config.csr
openssl x509 -req -in config.csr -CA ca.crt -CAkey ca.key -CAcreateserial -days 30 -out config.crt \
  -extfile <(printf 'subjectAltName=DNS:cli.speedtest.net,DNS:www.speedtest.net,DNS:speedtest.net,DNS:c.speedtest.net,DNS:results.speedtest.net\nextendedKeyUsage=serverAuth\n') 2>/dev/null
openssl req -new -key leaf.key -subj "/CN=lab-speedtest.local" -out target.csr
openssl x509 -req -in target.csr -CA ca.crt -CAkey ca.key -CAcreateserial -days 30 -out target.crt \
  -extfile <(printf 'subjectAltName=DNS:lab-speedtest.local,DNS:node0.local,DNS:node1.local,DNS:node2.local\nextendedKeyUsage=serverAuth\n') 2>/dev/null
cd - > /dev/null

# ---- the isolated /etc (hosts: platform->local config svc, target->daemon) ----
cat > "$work/hosts" <<H
127.0.0.1 localhost cli.speedtest.net www.speedtest.net speedtest.net c.speedtest.net results.speedtest.net
${LAB_TARGET_IP} ${LAB_HOSTNAME}
H
echo "nameserver 127.0.0.1" > "$work/resolv.conf"

# ---- daemon properties (lab target identity, port 8080 only) ----
cat > "$work/props" <<P
OoklaServer.tcpPorts = 8080
OoklaServer.udpPorts = 8080
openSSL.server.certificateFile = $work/certs/target.crt
openSSL.server.privateKeyFile = $work/certs/leaf.key
P

printf '%s\n' "command: $CLI_BIN -s $LAB_SERVER_ID -f json --accept-license --accept-gdpr $*" \
  "binary_sha256: $got_sha" "timestamp: $(date -u +%Y-%m-%dT%H:%M:%SZ)" \
  "lab_server_id: $LAB_SERVER_ID" "lab_hostname: $LAB_HOSTNAME" "lab_target_ip: $LAB_TARGET_IP" \
  "isolation: network namespace (unshare -rmn), default-deny egress (lo only)" \
  "license: none (V69 4.2 - platform relay removed)" \
  "hosts_file:" "$(cat "$work/hosts")" > "$out/$ts.meta"

export PATH=/tmp/gotool/go/bin:$PATH
go build -o "$work/speedtestserver" "$root/cmd/speedtestserver"

# ---- run EVERYTHING inside the network namespace ----
# V69 §4.2: the license relay is REMOVED. The official client cannot pass
# its platform license validation from inside this isolated lab (the key
# is session-bound — see report/V68_LICENSE_RE.md), and intercepting the
# platform's configuration responses is not an authorized product path.
# This runner therefore documents the honest negative result
# (LICENSE_ERROR) without any platform contact. Authorized isolated
# official-client testing requires a platform-authorized facility.
set +e
unshare -rmn bash -c '
  set -euo pipefail
  work="$1"; out="$2"; ts="$3"; bin="$4"; labid="$5"; labhost="$6"; ip="$7"; extra="$8"
  mount --bind "$work/hosts" /etc/hosts
  mount --bind "$work/resolv.conf" /etc/resolv.conf
  ip link set lo up
  # the lab platform config service (127.0.0.1:443, TLS, logs its requests)
  LAB_CONFIG_LOG="$out/$ts.config.log" python3 "'"$here"'/lab/configserver.py" 443 "$work/certs/config.crt" "$work/certs/leaf.key" > "$out/$ts.config.err" 2>&1 &
  CFG=$!
  # the lab measurement daemon (LAB-OWNED identity, 127.0.0.2:8080)
  cd "$work/state"
  STS_ROLE=node STS_BIND_HOST="$ip" SPEEDTESTSERVER_METRICS="$out/$ts.metrics.jsonl" \
    "$work/speedtestserver" -config "$work/props" -state "$work/state" > "$out/$ts.daemon.log" 2>&1 &
  DAEMON=$!
  sleep 1.5
  set +e
  "$bin" -s "$labid" -f json --accept-license --accept-gdpr --ca-certificate "$work/certs/ca.crt" $extra \
    > "$out/$ts.stdout" 2> "$out/$ts.stderr"
  rc=$?
  set -e
  kill -9 $CFG $DAEMON 2>/dev/null || true
  wait $CFG $DAEMON 2>/dev/null || true
  exit $rc
' _ "$work" "$out" "$ts" "$CLI_BIN" "$LAB_SERVER_ID" "$LAB_HOSTNAME" "$LAB_TARGET_IP" "$*"
rc=$?
set -e

# ---- post-run verification: lab identity + unpublished result ----
verdict=REFUSED
note=""
if [ $rc -eq 0 ] && python3 - "$out/$ts.stdout" "$LAB_SERVER_ID" "$LAB_HOSTNAME" <<'PY'
import json, sys
try:
    d = json.load(open(sys.argv[1]))
except Exception:
    sys.exit(1)
srv = d.get("server") or {}
res = d.get("result") or {}
ok = str(srv.get("id")) == sys.argv[2] and sys.argv[3] in (srv.get("host") or "")
# V70 Phase 3 (F70-21): nonpublication must be EXPLICIT evidence — a
# MISSING "persisted" key is UNKNOWN, never false (V27 discipline:
# tests/v15/persisted_typed.py). The run is refused without positive
# persisted=false AND no url.
ok = ok and "persisted" in res and res["persisted"] is False and not res.get("url")
sys.exit(0 if ok else 1)
PY
then
  verdict=ACCEPTED
else
  note="lab server-id/host/persisted verification FAILED (rc=$rc; see $ts.stdout)"
fi
printf '%s %s\n' "verdict: $verdict" "$note" >> "$out/$ts.meta"
echo "official-cli-netns: $verdict — evidence $out/$ts.*"
[ "$verdict" = ACCEPTED ] || exit 4
exit 0
