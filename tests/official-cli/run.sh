#!/usr/bin/env bash
# tests/official-cli/run.sh — THE sanctioned official-CLI test runner (V67 §8).
#
# There is exactly ONE way to run the official Ookla CLI in this project:
# through this wrapper. It exists because a bare diagnostic run in V66
# escaped its isolation wrapper, picked a real third-party server from the
# platform list, and PUBLISHED a result against it (the V64 incident class,
# twice repeated). This wrapper makes that class structurally impossible:
#
#   1. The MEASUREMENT endpoint is pinned by an /etc/hosts bind-mount inside
#      a mount namespace: the lab target's hostname resolves to the lab
#      address and nothing else the wrapper can control changes that.
#   2. The RESULT endpoint is sinkholed (results.speedtest.net -> 127.0.0.1
#      where nothing listens): publication cannot succeed.
#   3. The server is selected BY ID (-s <lab server id>): the target must
#      be a real platform-listed server whose identity the lab borrows.
#   4. The binary is hash-pinned: a different CLI build is refused.
#   5. AFTER the run the JSON output is PARSED and the server id AND the
#      resolved IP are CHECKED against the pin; any mismatch (or a
#      published result) => the run is recorded as REFUSED and exits
#      nonzero — never silently accepted.
#   6. Every run leaves full evidence: command, argv, binary hash, env,
#      hosts file, stdout, stderr, parsed result, timestamp.
#
# The platform's own configuration service is reachable as usual (read-only
# metadata, no measurement): the server-list fetch is how the CLI finds the
# borrowed identity. No other measurement endpoint can be reached because
# the hosts pin only names the lab target.
#
# usage: run.sh [-E lab.env] -o <evidence-out-dir> -- <extra speedtest args>
#   The wrapper ALWAYS adds: -s <server id> -f json --accept-license
#   --accept-gdpr (harmless if the build ignores them) and runs inside
#   unshare -rm with the bind-mounted /etc.
#   LAB-CLASS evidence only: never a PASS_REAL claim (Part 16 of the
#   operator's standing rules: real acceptance needs an external vantage
#   and the real fleet).
set -euo pipefail
here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
root=$(cd "$here/../.." && pwd)

# V70 Phase 3 (F70-20): this legacy lane retains REAL platform egress
# (the CLI reaches the platform's configuration service to resolve the
# borrowed server identity) — the V68 mandate closed that class by moving
# the default to run-netns.sh (zero platform contact, project-owned
# identity). The wrapper is therefore FAIL-CLOSED by default: it refuses
# to run unless the operator explicitly acknowledges the real-egress
# posture. This keeps the sanctioned lane available without leaving an
# unsafe path one command away.
if [ "${OFFICIAL_CLI_LEGACY_EGRESS:-}" != "I-ACKNOWLEDGE-REAL-PLATFORM-EGRESS" ]; then
  echo "REFUSED: run.sh is the legacy real-egress official-CLI lane (platform config service reachable," >&2
  echo "borrowed third-party identity). Use run-netns.sh — the netns-isolated, zero-platform-contact lane." >&2
  echo "To run this legacy lane anyway, set OFFICIAL_CLI_LEGACY_EGRESS=I-ACKNOWLEDGE-REAL-PLATFORM-EGRESS" >&2
  echo "(operator decision; every run still records full evidence and enforces the pins below)." >&2
  exit 3
fi

usage() { sed -n '6,12p' "$0" | sed 's/^# \{0,1\}//'; exit 2; }

lab_env="$here/lab.env"
out=""
while [ $# -gt 0 ]; do
  case "$1" in
    -E) lab_env=$2; shift 2 ;;
    -o) out=$2; shift 2 ;;
    --) shift; break ;;
    *) usage ;;
  esac
done
[ $# -ge 0 ] || usage

[ -r "$lab_env" ] || { echo "official-cli: lab env $lab_env missing (see lab.env.example)" >&2; exit 2; }
# shellcheck disable=SC1090
. "$lab_env"
: "${LAB_TARGET_HOSTNAME:?}" "${LAB_TARGET_SERVER_ID:?}" "${LAB_TARGET_IP:?}" \
  "${CLI_BIN:?}" "${CLI_SHA256:?}"

# 4. binary hash pin
got_sha=$(sha256sum "$CLI_BIN" | awk '{print $1}')
if [ "$got_sha" != "$CLI_SHA256" ]; then
  echo "official-cli: REFUSED — binary sha256 $got_sha != pinned $CLI_SHA256" >&2
  exit 3
fi

[ -n "$out" ] || out="$(mktemp -d -t official-cli-XXXXXX)"
mkdir -p "$out"
ts=$(date -u +%Y%m%dT%H%M%SZ)
iso=$(date -u +%Y-%m-%dT%H:%M:%SZ)

# 1+2. the isolated /etc: target pinned, results sinkholed
mkdir -p "$out/etc/ssl/certs"
cat > "$out/etc/hosts" <<H
127.0.0.1 localhost
${LAB_TARGET_IP} ${LAB_TARGET_HOSTNAME}
127.0.0.1 results.speedtest.net
H
# experiment hook: extra /etc/hosts lines, appended VERBATIM (e.g. a second
# A record for the multi-A failover experiment — the wrapper's post-run
# verification still demands server.id == the pin; server.ip is checked
# against LAB_TARGET_IP when there is exactly one address)
[ -n "${LAB_HOSTS_EXTRA:-}" ] && printf '%s\n' "$LAB_HOSTS_EXTRA" >> "$out/etc/hosts"
# the IP check can be relaxed for an experiment (LAB_VERIFY_IP=any): the
# server-ID + nonpublication checks ALWAYS stay enforced
[ -n "${LAB_VERIFY_IP:-}" ] || LAB_VERIFY_IP=$LAB_TARGET_IP
[ "$LAB_VERIFY_IP" = any ] && LAB_VERIFY_IP=""
cp /etc/resolv.conf "$out/etc/resolv.conf" 2>/dev/null || echo "nameserver 1.1.1.1" > "$out/etc/resolv.conf"
if [ -n "${LAB_CA_BUNDLE:-}" ] && [ -r "$LAB_CA_BUNDLE" ]; then
  cat /etc/ssl/certs/ca-certificates.crt "$LAB_CA_BUNDLE" > "$out/etc/ssl/certs/ca-certificates.crt"
else
  cp /etc/ssl/certs/ca-certificates.crt "$out/etc/ssl/certs/ca-certificates.crt"
fi

# extra args are allowed (e.g. -o <dir> for a second run), but the wrapper
# force-adds the selection and the machine-readable format it must parse.
argv=("$CLI_BIN" -s "$LAB_TARGET_SERVER_ID" -f json --accept-license --accept-gdpr "$@")

printf '%s\n' "command: ${argv[*]}" "binary_sha256: $got_sha" "timestamp: $iso" \
  "target_hostname: $LAB_TARGET_HOSTNAME" "target_server_id: $LAB_TARGET_SERVER_ID" "target_ip: $LAB_TARGET_IP" \
  "hosts_file:" "$(cat "$out/etc/hosts")" > "$out/$ts.meta"

# 3+5. run inside the namespace, capture everything
set +e
unshare -rm bash -c '
  set -euo pipefail
  mount --bind "$1/etc/hosts" /etc/hosts
  mount --bind "$1/etc/resolv.conf" /etc/resolv.conf
  mount --bind "$1/etc/ssl/certs/ca-certificates.crt" /etc/ssl/certs/ca-certificates.crt
  [ -n "${LAB_CA_BUNDLE:-}" ] && [ -r "$LAB_CA_BUNDLE" ] && exec "${@:2}" --ca-certificate /etc/ssl/certs/ca-certificates.crt || exec "${@:2}"
' _ "$out" "${argv[@]}" > "$out/$ts.stdout" 2> "$out/$ts.stderr"
rc=$?
set -e

# 5. post-run verification — the run is only accepted if the client
# actually measured the PINNED identity at the PINNED address.
verdict=REFUSED
note=""
if [ $rc -eq 0 ] && python3 - "$out/$ts.stdout" "$LAB_TARGET_SERVER_ID" "$LAB_VERIFY_IP" <<'PY'
import json, sys
try:
    d = json.load(open(sys.argv[1]))
except Exception:
    sys.exit(1)
srv = d.get("server") or {}
res = d.get("result") or {}
ok = str(srv.get("id")) == sys.argv[2]
if sys.argv[3]:
    ok = ok and srv.get("ip") == sys.argv[3]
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
  note="server-id/ip/persisted verification FAILED (see $ts.stdout)"
fi

printf '%s %s\n' "verdict: $verdict" "$note" >> "$out/$ts.meta"
echo "official-cli: $verdict — evidence $out/$ts.*"
[ "$verdict" = ACCEPTED ] || exit 4
exit 0
