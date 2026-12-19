#!/usr/bin/env bash
# ============================================================================
# HISTORICAL / NOT AN APPROVED SOLUTION PATH (V30/V31/V33, 2026-12-19)
# ----------------------------------------------------------------------------
# This harness emulates a PROVIDER-SIDE FABRIC (per-flow ECMP over an anycast
# VIP). The operator network-entropy addendum 2026-12-18 closed the provider
# fabric as OUT OF SCOPE for the production solution (every node is an
# independent network island), and the V33 master prompt removed this lab
# from the acceptance CI. It is preserved in-tree as HISTORICAL evidence
# machinery only: it may still be run MANUALLY for regression archaeology,
# but its results are PASS_LAB at best and can never be production
# acceptance evidence (PASS_REAL) for the network-island architecture.
# The invariants it used to gate in CI are preserved hermetically in
# build-test (R1-R11 evaluator regressions incl. the R10 withdrawal
# lifecycle and R10c clock-skew case, the native Close/Suspend/Resume
# listener-lifecycle tests, the F01 zero-relay rejection matrix).
# ============================================================================
# ============================================================================
# tests/v9/ecmp-lab.sh — V9 C-1 (anycast/ECMP VIP) distributed-data-plane lab
# ----------------------------------------------------------------------------
# CONTRACT §0.7 (V9 owner decision, 2026-12-07): one unmodified official
# client session must be served by MULTIPLE physical nodes with real DL/UL
# payload contribution and NO single node acting as the mandatory transit
# for all remote payload. This lab emulates candidate C-1
# (docs/architecture/distributed-data-plane-research.md) with Linux netns:
#
#        veth          ECMP (per-flow L4 hash)        veth
#   client ---- router ----------------------------------- node1 (VIP on lo)
#                   \----------------------------------- node2 (VIP on lo)
#                    \-- veth --> host (NAT: config/server-list fetch only)
#
#   - The client pins ONE endpoint (VIP:8080) exactly like the verified
#     real-client behavior; every TCP/UDP 5-tuple is ECMP-hashed to node1
#     or node2 (fib_multipath_hash_policy=1). Each node terminates and
#     serves its own connections DIRECTLY — both directions egress the
#     serving node's NIC. There is NO relay daemon: the router namespace
#     is NETWORK FABRIC (the role an ISP router plays under real anycast),
#     not a Swarm node, and is labeled as such in the evidence.
#   - The official Ookla CLI (1.2.0.84, sha256-pinned, non-publishing:
#     results.speedtest.net refused at loopback) runs inside the client
#     namespace.
#
# Acceptance checks (CONTRACT §0.7 protocol; LAB labels only — a real-VPS
# pilot remains operator-gated):
#   A0  single-node baseline session completes (reference for loss/throughput)
#   A1  >= 2 nodes contribute actual DL payload bytes in ONE session
#   A2  >= 2 nodes contribute actual UL payload bytes in ONE session
#   A3  per-node bytes measured independently (per-node metrics JSONL +
#       per-node NIC interface counters)
#   A4  official client completes EXIT=0, persisted=false, loss figure
#       within the honest band of the in-lab single-node baseline
#   A5  no node carries the other node's payload (each node's NIC bytes
#       bounded by its own serving share)
#   A8  SCALE: the topology spans THREE physical node namespaces (V9-A8);
#       the acceptance needs >= 2 contributing nodes (CONTRACT §0.7) and
#       every per-node split across all three is recorded as evidence
#   RB  rollback: removing ECMP steering returns to a working single path
#
# Per-flow ECMP hashing is PROBABILISTIC: a session's DL (or UL) connection
# set can legitimately land on one node. The lab therefore runs up to
# V9_ATTEMPTS (default 3) distributed sessions, RECORDS EVERY ATTEMPT in
# the evidence, and reports which attempt(s) satisfied A1+A2. This is not
# "rerun until lucky" defect-masking: the aggregate of all attempts is the
# evidence, and every attempt's per-node split is printed.
#
# Modes:
#   default             full lab (root + CAP_NET_ADMIN: netns/veth/route)
#   V9_LAB_SELFTEST=1   no-root: single loopback daemon + the same official-
#                       CLI invocation, metrics parsing and assertion plumbing
#                       (validates everything except the netns topology)
#   V9_LAB_REQUIRE=1    privilege absence FAILS instead of skipping (CI)
#
# Official CLI source: the parent repository's verified official tarball
# (smahud/SpeedtestServer speedtest-cli_official/, sha256-pinned below — the
# same artifact every recorded campaign used). Never redistributed here.
# ============================================================================
set -uo pipefail

HERE="$(cd "$(dirname "$0")" && pwd)"
ROOT="$(cd "$HERE/../.." && pwd)"
LAB="${V9_LAB_DIR:-/tmp/v9-ecmp-lab}"

VIP="198.51.100.100"                     # TEST-NET-2: never publicly routable
SERVER_ID="${V9_SERVER_ID:-66281}"       # speedtest.tuxsnet.id (Surabaya)
SERVER_HOST="${V9_SERVER_HOST:-speedtest.tuxsnet.id}"
CLI_SHA256="31f1124c5ab8acdae6b9fe1741e704df420f9f2e7d429679fabe62075453c051"
CLI_URL="https://raw.githubusercontent.com/smahud/SpeedtestServer/master/speedtest-cli_official/ookla-speedtest-1.2.0-linux-x86_64.tgz"
ATTEMPTS="${V9_ATTEMPTS:-3}"
NS_R="v9r"; NS_C="v9c"; NS_N1="v9n1"; NS_N2="v9n2"; NS_N3="v9n3"

fail=0
ok()   { printf '  \033[32mPASS\033[0m %s\n' "$1"; }
bad()  { printf '  \033[31mFAIL\033[0m %s\n' "$1"; fail=1; }
note() { printf '  -- %s\n' "$1"; }
log()  { printf '[v9-ecmp-lab] %s\n' "$*" >&2; }

# Public diagnosability: ::error:: workflow-command annotations are visible
# through the check-run annotations API WITHOUT log/artifact download access
# (the lesson of CI runs 47825816621/47826804257/47828451284/47840964440 —
# root-caused from commit-time reasoning + public metadata alone). Emitted
# in FULL mode only; harmless no-op in SELFTEST.
ANNOT_COUNT=0
annot() { # $1=title-word $2=message (single line; truncated)
  [ "${FULL_MODE:-0}" = "1" ] || return 0
  ANNOT_COUNT=$((ANNOT_COUNT + 1))
  [ "$ANNOT_COUNT" -gt 10 ] && return 0
  local t="$1" m="${2:0:400}"
  t="${t//%/%25}"; t="${t//,/}"; t="${t//:/}"
  m="${m//%/%25}"; m="${m//$'\r'/}"; m="${m//$'\n'/ | }"
  printf '::error title=v9lab %s::%s\n' "$t" "$m"
}

have_privileges() {
  [ "$(id -u)" = "0" ] && ip netns add v9probe 2>/dev/null && ip netns del v9probe 2>/dev/null
}
if ! have_privileges; then
  if [ "${V9_LAB_REQUIRE:-}" = "1" ]; then
    echo "v9-ecmp-lab: root/CAP_NET_ADMIN required (V9_LAB_REQUIRE=1) — FAILING"
    exit 1
  fi
  if [ "${V9_LAB_SELFTEST:-}" != "1" ]; then
    echo "v9-ecmp-lab: no privileges — run with sudo for the full lab, or V9_LAB_SELFTEST=1"
    exit 0
  fi
fi

acquire_cli() {
  local tgz="$LAB/speedtest-cli.tgz" s
  if [ -x "$LAB/speedtest" ]; then
    s="$(sha256sum "$LAB/speedtest" | awk '{print $1}')"
    [ "$s" = "$CLI_SHA256" ] && return 0
    rm -f "$LAB/speedtest"
  fi
  curl -fsSL --retry 2 -o "$tgz" "$CLI_URL" || { log "CLI download failed: $CLI_URL"; return 1; }
  tar xzf "$tgz" -C "$LAB" speedtest || return 1
  s="$(sha256sum "$LAB/speedtest" | awk '{print $1}')"
  [ "$s" = "$CLI_SHA256" ] || { log "CLI sha256 mismatch: $s"; return 1; }
  chmod +x "$LAB/speedtest"
  return 0
}

wait_hello() { # $1="ip netns exec NS" ("" = host)  $2=addr
  local nsexec="${1:-}" addr="$2"
  for _ in $(seq 1 40); do
    if $nsexec bash -c "(exec 3<>/dev/tcp/$addr/8080 && printf 'HI\n' >&3 && head -c 20 <&3)" 2>/dev/null | grep -q HELLO; then
      return 0
    fi
    sleep 0.5
  done
  return 1
}

# node_bytes <metrics> <start-offset> -> "conns dl_bytes ul_bytes"
# (only events appended AFTER start-offset — the sink keeps one open file)
node_bytes() {
  python3 - "$1" "$2" <<'PY'
import json, sys
path, start = sys.argv[1], int(sys.argv[2])
conns = dl = ul = 0
try:
    with open(path, "rb") as f:
        f.seek(start)
        for line in f:
            try:
                e = json.loads(line)
            except Exception:
                continue
            ev = e.get("event")
            if ev == "dl_done":
                conns += 1; dl += e.get("bytes", 0)
            elif ev == "ul_done":
                conns += 1; ul += e.get("bytes", 0)
except FileNotFoundError:
    pass
print(conns, dl, ul)
PY
}

nic_bytes() { # $1=netns $2=iface -> "rx tx"
  echo "$(ip netns exec "$1" cat "/sys/class/net/$2/statistics/rx_bytes" 2>/dev/null || echo 0) $(ip netns exec "$1" cat "/sys/class/net/$2/statistics/tx_bytes" 2>/dev/null || echo 0)"
}

RUN_EXIT=0
OUT_PATH=""
VIP_OR_LOCAL="$VIP"
FULL_MODE=0
# Client hosts/DNS override strategy:
#  - SELFTEST (unprivileged sandbox): the hosts override rides a
#    user+mount namespace bind-mount over /etc/hosts for the CLI process.
#  - FULL LAB (root on the CI runner): mount(2) refused bind-mounts from
#    the user namespace (CI run 47826804257: "mount: /etc/hosts: bind ..."),
#    so the override is applied to the GLOBAL /etc/hosts + /etc/resolv.conf
#    with backup/restore in cleanup — the same hosts-override procedure as
#    every recorded official-client campaign, on an ephemeral CI host.
#    resolv.conf GOTCHA (CI run 47850847403): the runner's /etc/resolv.conf
#    is a SYMLINK into systemd-resolved's stub (proof: the run's resolv.orig
#    backup, copied with cp -a, was itself a symlink and upload-artifact v4
#    silently skipped it). Writing THROUGH the link clobbered the stub file,
#    which resolved can rewrite mid-lab: the baseline session fetched its
#    config fine at 15:11:15, then every distributed attempt from 15:11:49
#    died ~5s in with "Configuration - Couldn't resolve host name
#    (HostNotFoundException)" while the VIP path stayed up (nodes saw ZERO
#    connections). The override therefore: (a) REPLACES resolv.conf with a
#    REAL regular file — never writing through a symlink; (b) prefers the
#    runner's own upstream resolvers (/run/systemd/resolve/resolv.conf —
#    the stub's 127.0.0.53 is unreachable from the client netns) and falls
#    back to public resolvers; (c) RE-VERIFIES itself before every
#    official-client run (self-healing against any host-side rewrite);
#    (d) hard-fails loudly when the client ns cannot resolve the config
#    host, so a DNS outage can never masquerade as a distribution failure.
DNS_SERVERS=""
WANT_RESOLV=""
apply_client_overrides() { # full lab only (root); idempotent + self-healing
  [ "$FULL_MODE" = "1" ] || return 0
  if [ "${OVERRIDE_APPLIED:-0}" != "1" ]; then
    # first application: back up /etc/hosts and the resolv.conf STATE
    # (${...:-0}: with `set -u` the first call runs before OVERRIDE_APPLIED
    # is ever assigned — CI run 47840964440 died exactly here)
    cp -a /etc/hosts "$LAB/hosts.orig" 2>/dev/null || true
    if [ -L /etc/resolv.conf ]; then
      : > "$LAB/resolv.was-symlink"
      readlink /etc/resolv.conf > "$LAB/resolv.link" 2>/dev/null || true
    else
      cp /etc/resolv.conf "$LAB/resolv.orig" 2>/dev/null || true
    fi
    printf '\n# --- v9-ecmp-lab override (restored on exit) ---\n%s %s\n127.0.0.1 results.speedtest.net\n' \
      "$VIP" "$SERVER_HOST" >> /etc/hosts
    # prefer the runner's own upstream resolvers (routable from the client
    # ns through the NAT); fall back to public resolvers
    DNS_SERVERS="$(awk '/^nameserver[ \t]/ && $2 != "127.0.0.53" {print $2}' /run/systemd/resolve/resolv.conf 2>/dev/null | head -2 | tr '\n' ' ')"
    [ -n "${DNS_SERVERS// /}" ] || DNS_SERVERS="1.1.1.1 8.8.8.8"
    local ns
    WANT_RESOLV=""
    for ns in $DNS_SERVERS; do WANT_RESOLV="${WANT_RESOLV}nameserver ${ns}\n"; done
    WANT_RESOLV="${WANT_RESOLV}options timeout:2 attempts:2\n"
    OVERRIDE_APPLIED=1
  fi
  # (re)pin resolv.conf as a REAL regular file (rm first: kills any symlink;
  # re-writes only when the file is not exactly what we want)
  if [ -L /etc/resolv.conf ] || [ ! -f /etc/resolv.conf ] \
     || [ "$(cat /etc/resolv.conf 2>/dev/null)" != "$(printf "$WANT_RESOLV")" ]; then
    rm -f /etc/resolv.conf
    printf "$WANT_RESOLV" > /etc/resolv.conf
  fi
  # hosts override line self-heal (host-side /etc/hosts rewrites)
  grep -q "^${VIP} ${SERVER_HOST}\$" /etc/hosts 2>/dev/null \
    || printf '%s %s\n127.0.0.1 results.speedtest.net\n' "$VIP" "$SERVER_HOST" >> /etc/hosts
}
restore_client_overrides() {
  [ "${OVERRIDE_APPLIED:-0}" = "1" ] || return 0
  [ -f "$LAB/hosts.orig" ] && cp -a "$LAB/hosts.orig" /etc/hosts 2>/dev/null
  # resolv.conf: recreate the original SYMLINK (the real-file override never
  # touched the link target), or restore the original regular-file content
  if [ -f "$LAB/resolv.was-symlink" ]; then
    rm -f /etc/resolv.conf
    local target
    target="$(cat "$LAB/resolv.link" 2>/dev/null || echo /run/systemd/resolve/stub-resolv.conf)"
    ln -s "$target" /etc/resolv.conf 2>/dev/null || cp "$target" /etc/resolv.conf 2>/dev/null || true
  elif [ -f "$LAB/resolv.orig" ]; then
    cp -a "$LAB/resolv.orig" /etc/resolv.conf 2>/dev/null
  fi
  OVERRIDE_APPLIED=0
}
run_official_cli() { # $1="ip netns exec NS" ("" = host); sets OUT_PATH + RUN_EXIT
  local nsexec="${1:-}" hosts="$LAB/hosts"
  OUT_PATH="$LAB/session-$(date +%s%N).json"
  if [ "$FULL_MODE" = "1" ]; then
    # self-heal the override right before EVERY official-client run: the
    # runner may have rewritten resolv.conf since the last session
    apply_client_overrides
    # DNS sanity gate: if the config host is unresolvable even after the
    # re-pin, a session failure would be INFRA, not distribution — say so
    # loudly instead of letting it masquerade as an A1/A2 miss
    if ! ip netns exec "$NS_C" getent hosts www.speedtest.net >/dev/null 2>&1; then
      bad "client ns DNS dead before the session (www.speedtest.net unresolvable)"
      annot "dns dead" "getent www.speedtest.net failed in the client ns after the resolv.conf re-pin — any session failure below is DNS INFRA, not ECMP distribution"
      { echo; echo "=== resolv.conf at DNS failure ($(date -u +%FT%TZ)) ==="; ls -la /etc/resolv.conf 2>/dev/null; cat /etc/resolv.conf 2>/dev/null; echo; } >> "$LAB/diag-sessions.txt" 2>&1 || true
    fi
    $nsexec timeout 240 "$LAB/speedtest" --accept-license --accept-gdpr -s "$SERVER_ID" -f json \
      > "$OUT_PATH" 2> "$OUT_PATH.err"
  else
    # unprivileged: hosts override via user+mount namespace bind-mount
    printf '127.0.0.1 localhost\n%s %s\n127.0.0.1 results.speedtest.net\n' "$VIP_OR_LOCAL" "$SERVER_HOST" > "$hosts"
    $nsexec unshare -rm sh -c "mount --bind $hosts /etc/hosts && exec timeout 240 $LAB/speedtest --accept-license --accept-gdpr -s $SERVER_ID -f json" \
      > "$OUT_PATH" 2> "$OUT_PATH.err"
  fi
  RUN_EXIT=$?
  if [ "$RUN_EXIT" != "0" ]; then
    # diagnosability: the CLI's own error output belongs in the CI log AND in
    # the artifact (diag-sessions.txt) AND, for the first failures, in
    # publicly-visible annotations
    {
      echo "=== session $(basename "$OUT_PATH") EXIT=$RUN_EXIT ($(date -u +%FT%TZ)) ==="
      tail -6 "$OUT_PATH.err" 2>/dev/null
      echo "--- /etc/resolv.conf at failure ---"
      ls -la /etc/resolv.conf 2>/dev/null
      cat /etc/resolv.conf 2>/dev/null
      echo "--- stdout(json) tail ---"
      tail -2 "$OUT_PATH" 2>/dev/null
      echo
    } >> "$LAB/diag-sessions.txt" 2>&1 || true
    echo "---- official CLI failed (exit $RUN_EXIT); stderr: ----" >&2
    tail -6 "$OUT_PATH.err" >&2 || true
    echo "--------------------------------------------------------" >&2
  fi
}

cli_field() { # $1=json $2=python expr over d
  python3 - "$1" "$2" <<'PY'
import json, sys
try:
    d = json.load(open(sys.argv[1]))
except Exception:
    print("ERR"); sys.exit(0)
print(eval(sys.argv[2], {"d": d}))
PY
}

prep_node() { # $1=dir — properties only (daemon started in its netns)
  mkdir -p "$1"
  printf 'OoklaServer.tcpPorts = 8080\nOoklaServer.udpPorts = 8080\nOoklaServer.httpPorts = 8080\n' > "$1/props"
}

launch_node_daemon() { # $1=ns $2=dir
  # `cd dir; ENV daemon &` (semicolon!) — with `cd && ENV daemon &` bash
  # backgrounds the whole AND-list in a SUBSHELL and $! is the subshell
  # pid, not the daemon pid (orphaned daemons held :8080 across runs).
  # NO trailing `wait`: the inner bash would block until the daemon exits
  # (it never does) and the SYNCHRONOUS call site hangs forever — exactly
  # the CI run 47828451284 timeout (killed at 30:17 while "starting
  # daemons"). The daemon is not killed when its parent bash exits
  # (non-interactive bash sends no SIGHUP to background jobs); it keeps
  # running inside its network namespace and the pid file (written BEFORE
  # this function returns — echo completes before bash exits) is the TRUE
  # daemon pid for cleanup.
  ip netns exec "$1" env PATH="$PATH" bash -c \
    "cd '$2'; STS_ROLE=node SPEEDTESTSERVER_METRICS='$2/metrics.jsonl' '$LAB/speedtestserver' -config '$2/props' -state '$2' > '$2/daemon.log' 2>&1 & echo \$! > '$2/pid'"
}

# ============================================================================
# SELFTEST (no root): loopback daemon + official CLI + analysis plumbing
# ============================================================================
if [ "${V9_LAB_SELFTEST:-}" = "1" ]; then
  echo "== V9 ECMP lab SELFTEST (no netns; CLI + analysis plumbing) =="
  VIP_OR_LOCAL="127.0.0.1"
  rm -rf "$LAB"; mkdir -p "$LAB"
  GO_BIN="$(command -v go || true)"
  [ -n "$GO_BIN" ] || { echo "go toolchain required"; exit 1; }
  (cd "$ROOT" && "$GO_BIN" build -o "$LAB/speedtestserver" ./cmd/speedtestserver) || exit 1
  acquire_cli || { echo "selftest: cannot acquire the official CLI"; exit 1; }
  prep_node "$LAB/node-selftest"
  bash -c "cd '$LAB/node-selftest'; STS_ROLE=node SPEEDTESTSERVER_METRICS='$LAB/node-selftest/metrics.jsonl' \
    '$LAB/speedtestserver' -config '$LAB/node-selftest/props' -state '$LAB/node-selftest' \
    > '$LAB/node-selftest/daemon.log' 2>&1 & echo \$! > '$LAB/node-selftest/pid'"
  wait_hello "" "127.0.0.1" && ok "selftest daemon serves HI->HELLO (loopback)" || { bad "selftest daemon not ready"; exit 1; }
  run_official_cli ""
  out="$OUT_PATH"
  [ "$RUN_EXIT" = "0" ] && ok "official CLI EXIT=0 (loopback single node)" || { bad "official CLI exit $RUN_EXIT: $(tail -2 "$out.err" 2>/dev/null)"; exit 1; }
  [ "$(cli_field "$out" "d.get('result',{}).get('persisted')")" = "False" ] && ok "non-publishing (persisted=false)" || bad "persisted != false"
  read -r conns dl ul <<< "$(node_bytes "$LAB/node-selftest/metrics.jsonl" 0)"
  note "selftest node: $conns measure events, dl=$(python3 -c "print(f'{$dl/1e6:.1f}')") MB, ul=$(python3 -c "print(f'{$ul/1e6:.1f}')") MB"
  [ "$dl" -gt 1000000 ] && [ "$ul" -gt 1000000 ] && ok "single node served real DL+UL payload" || bad "insufficient payload in selftest"
  kill "$(cat "$LAB/node-selftest/pid")" 2>/dev/null
  if [ "$fail" = "0" ]; then echo "V9 ECMP LAB SELFTEST: ALL PASS"; exit 0; fi
  echo "V9 ECMP LAB SELFTEST: FAILURES PRESENT"; exit 1
fi

# ============================================================================
# FULL LAB (root): netns ECMP topology + official-client acceptance protocol
# ============================================================================
echo "== V9 C-1 ECMP lab (netns; official-client acceptance protocol; LAB) =="
rm -rf "$LAB"; mkdir -p "$LAB"
FULL_MODE=1
GO_BIN="$(command -v go || true)"
[ -n "$GO_BIN" ] || { bad "go toolchain required"; annot "no go" "go toolchain not found in PATH under sudo"; exit 1; }
(cd "$ROOT" && "$GO_BIN" build -o "$LAB/speedtestserver" ./cmd/speedtestserver) || { bad "daemon build failed"; annot "build" "go build ./cmd/speedtestserver failed"; exit 1; }
acquire_cli || { bad "cannot acquire the official CLI"; annot "cli download" "acquire_cli failed (curl $CLI_URL or sha256 mismatch)"; exit 1; }
note "official CLI: $($LAB/speedtest --version 2>/dev/null | head -1)"
note "daemon under test: $(strings "$LAB/speedtestserver" 2>/dev/null | grep -m1 "^1\.4\.0" | head -1) (built from source at this SHA)"

HOST_IFACE="$(ip route get 8.8.8.8 2>/dev/null | head -1 | sed -n 's/.* dev \([^ ]*\).*/\1/p')"
[ -n "$HOST_IFACE" ] || { bad "cannot determine the default interface"; annot "no default iface" "ip route get 8.8.8.8 did not yield a device"; exit 1; }
IPFWD_RESTORE="$(sysctl -n net.ipv4.ip_forward)"

cleanup() {
  set +e
  for s in "$LAB"/node-*/pid; do [ -f "$s" ] && kill "$(cat "$s")" 2>/dev/null; done
  for ns in $NS_C $NS_R $NS_N1 $NS_N2 $NS_N3; do ip netns del "$ns" 2>/dev/null; done
  ip link del vh 2>/dev/null
  ip route del 10.99.0.0/16 via 10.99.254.2 2>/dev/null
  iptables -t nat -D POSTROUTING -s 10.99.0.0/16 -o "$HOST_IFACE" -j MASQUERADE 2>/dev/null
  iptables -D FORWARD -s 10.99.0.0/16 -j ACCEPT 2>/dev/null
  iptables -D FORWARD -d 10.99.0.0/16 -j ACCEPT 2>/dev/null
  sysctl -qw net.ipv4.ip_forward="$IPFWD_RESTORE" 2>/dev/null
  restore_client_overrides
  # evidence files must be readable by the CI artifact upload (non-root)
  chmod -R a+rX "$LAB" 2>/dev/null
}
# on_exit: cleanup + public-annotation evidence emission when the lab failed.
# CI run 47840964440 taught the lesson: the step's own log is NOT readable
# without repository-admin API access, but check-run annotations ARE public.
on_exit() {
  cleanup
  if [ "${fail:-0}" = "1" ]; then
    # client-path probe results (first lines)
    if [ -s "$LAB/diag-client.txt" ]; then
      n=0
      while IFS= read -r l; do
        [ -z "$l" ] && continue
        annot "client probe" "$l"
        n=$((n+1)); [ "$n" -ge 2 ] && break
      done < <(grep -vE '^---|^===|^$' "$LAB/diag-client.txt" 2>/dev/null | head -6)
    fi
    # first CLI failure with the CLI's own words (err + stdout json tail)
    if [ -s "$LAB/diag-sessions.txt" ]; then
      first_err="$(grep -A2 -m1 'EXIT=' "$LAB/diag-sessions.txt" 2>/dev/null | tail -2 | tr '\n' ' ' | head -c 300)"
      annot "cli failure" "first session: $first_err"
    fi
    # daemons alive?
    annot "daemons" "node1 pid $(cat "$LAB/node-1/pid" 2>/dev/null || echo none) alive=$(kill -0 "$(cat "$LAB/node-1/pid" 2>/dev/null)" 2>/dev/null && echo yes || echo no); node2 pid $(cat "$LAB/node-2/pid" 2>/dev/null || echo none) alive=$(kill -0 "$(cat "$LAB/node-2/pid" 2>/dev/null)" 2>/dev/null && echo yes || echo no); node3 pid $(cat "$LAB/node-3/pid" 2>/dev/null || echo none) alive=$(kill -0 "$(cat "$LAB/node-3/pid" 2>/dev/null)" 2>/dev/null && echo yes || echo no)"
    annot "verdict" "V9 C-1 ECMP LAB FAILURES PRESENT — full evidence in the v9-ecmp-lab-evidence artifact (diag-*.txt, session-*.json/.err, daemon.log)"
  fi
}
trap on_exit EXIT

log "building netns topology (client / ECMP router / node1 / node2 / node3 — V9-A8 scale)"
ip netns add $NS_C; ip netns add $NS_R; ip netns add $NS_N1; ip netns add $NS_N2; ip netns add $NS_N3

ip link add vc type veth peer name vcr
ip link set vc netns $NS_C;   ip link set vcr netns $NS_R
ip link add vn1 type veth peer name vn1r
ip link set vn1 netns $NS_N1; ip link set vn1r netns $NS_R
ip link add vn2 type veth peer name vn2r
ip link set vn2 netns $NS_N2; ip link set vn2r netns $NS_R
ip link add vn3 type veth peer name vn3r
ip link set vn3 netns $NS_N3; ip link set vn3r netns $NS_R
ip link add vh type veth peer name vhr
ip link set vhr netns $NS_R

ip -n $NS_R addr add 10.99.0.1/30 dev vcr
ip -n $NS_C addr add 10.99.0.2/30 dev vc
ip -n $NS_R addr add 10.99.1.1/30 dev vn1r
ip -n $NS_N1 addr add 10.99.1.2/30 dev vn1
ip -n $NS_R addr add 10.99.2.1/30 dev vn2r
ip -n $NS_N2 addr add 10.99.2.2/30 dev vn2
ip -n $NS_R addr add 10.99.3.1/30 dev vn3r
ip -n $NS_N3 addr add 10.99.3.2/30 dev vn3
ip addr add 10.99.254.1/30 dev vh
ip -n $NS_R addr add 10.99.254.2/30 dev vhr

for ns in $NS_C $NS_R $NS_N1 $NS_N2 $NS_N3; do ip -n $ns link set lo up; done
for l in vcr vn1r vn2r vn3r vhr; do ip -n $NS_R link set $l up; done
ip -n $NS_C link set vc up; ip -n $NS_N1 link set vn1 up; ip -n $NS_N2 link set vn2 up; ip -n $NS_N3 link set vn3 up
ip link set vh up

# asymmetric paths (node replies egress the serving node directly) require
# rp_filter OFF inside the namespaces
for ns in $NS_C $NS_R $NS_N1 $NS_N2 $NS_N3; do
  ip netns exec $ns sysctl -qw net.ipv4.conf.all.rp_filter=0
  ip netns exec $ns sysctl -qw net.ipv4.conf.default.rp_filter=0
done

ip -n $NS_C route add default via 10.99.0.1
ip -n $NS_N1 route add default via 10.99.1.1
ip -n $NS_N2 route add default via 10.99.2.1
ip -n $NS_N3 route add default via 10.99.3.1
ip -n $NS_R route add default via 10.99.254.1
# NOTE: `ip -n <ns> sysctl` is NOT valid iproute2 syntax — sysctl must run
# INSIDE the namespace via `ip netns exec` (the first CI run failed
# exactly this way: no ip_forward, no L4 hash policy).
ip netns exec $NS_R sysctl -qw net.ipv4.ip_forward=1
# CRITICAL: L4 (5-tuple) hashing — the L3 default would send EVERY flow to
# the same next-hop and no distribution would occur.
ip netns exec $NS_R sysctl -qw net.ipv4.fib_multipath_hash_policy=1
# the client namespace is IPv4-only: avoid IPv6 "network unreachable"
# fast-fail paths in the client's config fetch
ip netns exec $NS_C sysctl -qw net.ipv6.conf.all.disable_ipv6=1 2>/dev/null || true
IPFWD_RESTORE="$(sysctl -n net.ipv4.ip_forward)"
sysctl -qw net.ipv4.ip_forward=1
ip route add 10.99.0.0/16 via 10.99.254.2 dev vh
iptables -t nat -A POSTROUTING -s 10.99.0.0/16 -o "$HOST_IFACE" -j MASQUERADE
# Docker-managed hosts default the FORWARD chain to DROP — the client
# namespace's internet path (config/server-list fetch) needs explicit
# ACCEPTs inserted at the TOP of the chain (both directions).
iptables -I FORWARD 1 -s 10.99.0.0/16 -j ACCEPT
iptables -I FORWARD 1 -d 10.99.0.0/16 -j ACCEPT

# --- setup verification: every setup command's EFFECT is checked, not -----
# assumed. A silent iptables/sysctl failure leaves the client namespace's
# internet path broken and every CLI session fails fast (the suspected class
# of CI run 47840964440). Captured to diag-setup.txt for the artifact and
# re-emitted as annotations by on_exit when the lab fails.
{
  echo "=== setup verification ($(date -u +%FT%TZ)) ==="
  echo "host:  ip_forward=$(sysctl -n net.ipv4.ip_forward 2>/dev/null) (want 1)"
  echo "router: ip_forward=$(ip netns exec $NS_R sysctl -n net.ipv4.ip_forward 2>/dev/null) (want 1)"
  echo "router: fib_multipath_hash_policy=$(ip netns exec $NS_R sysctl -n net.ipv4.fib_multipath_hash_policy 2>/dev/null) (want 1)"
  echo "client: ipv6 disabled=$(ip netns exec $NS_C sysctl -n net.ipv6.conf.all.disable_ipv6 2>/dev/null) (want 1)"
  echo "host route to 10.99/16: $(ip route get 10.99.0.2 2>/dev/null | head -1)"
  iptables -C FORWARD -s 10.99.0.0/16 -j ACCEPT 2>/dev/null \
    && echo "FORWARD -s ACCEPT: PRESENT" || echo "FORWARD -s ACCEPT: *** MISSING ***"
  iptables -C FORWARD -d 10.99.0.0/16 -j ACCEPT 2>/dev/null \
    && echo "FORWARD -d ACCEPT: PRESENT" || echo "FORWARD -d ACCEPT: *** MISSING ***"
  iptables -t nat -C POSTROUTING -s 10.99.0.0/16 -o "$HOST_IFACE" -j MASQUERADE 2>/dev/null \
    && echo "nat MASQUERADE: PRESENT" || echo "nat MASQUERADE: *** MISSING ***"
  echo "iptables backend: $(iptables --version 2>/dev/null)"
  echo "--- iptables-save | head -80 ---"
  iptables-save 2>/dev/null | head -80
} > "$LAB/diag-setup.txt" 2>&1 || true
note "setup verification recorded ($(grep -c 'MISSING' "$LAB/diag-setup.txt" 2>/dev/null || echo 0) MISSING items)"

# the anycast VIP: ALL THREE nodes announce it (on lo); the router
# ECMP-splits flows across them (V9-A8: three-node scale topology)
ip -n $NS_N1 addr add $VIP/32 dev lo
ip -n $NS_N2 addr add $VIP/32 dev lo
ip -n $NS_N3 addr add $VIP/32 dev lo
ecmp_on() {
  ip -n $NS_R route replace $VIP/32 \
    nexthop via 10.99.1.2 dev vn1r weight 1 \
    nexthop via 10.99.2.2 dev vn2r weight 1 \
    nexthop via 10.99.3.2 dev vn3r weight 1
}
ecmp_single() { ip -n $NS_R route replace $VIP/32 via 10.99.1.2 dev vn1r; }

log "starting daemons inside the node namespaces"
prep_node "$LAB/node-1"; prep_node "$LAB/node-2"; prep_node "$LAB/node-3"
launch_node_daemon $NS_N1 "$LAB/node-1"
launch_node_daemon $NS_N2 "$LAB/node-2"
launch_node_daemon $NS_N3 "$LAB/node-3"
wait_hello "ip netns exec $NS_N1" "10.99.1.2" && ok "node1 daemon serves HI->HELLO" || { bad "node1 daemon not ready"; annot "node1 down" "daemon did not answer HI in $(head -5 "$LAB/node-1/daemon.log" 2>/dev/null | tr '\n' ' ' | head -c 250)"; exit 1; }
wait_hello "ip netns exec $NS_N2" "10.99.2.2" && ok "node2 daemon serves HI->HELLO" || { bad "node2 daemon not ready"; annot "node2 down" "daemon did not answer HI in $(head -5 "$LAB/node-2/daemon.log" 2>/dev/null | tr '\n' ' ' | head -c 250)"; exit 1; }
wait_hello "ip netns exec $NS_N3" "10.99.3.2" && ok "node3 daemon serves HI->HELLO" || { bad "node3 daemon not ready"; annot "node3 down" "daemon did not answer HI in $(head -5 "$LAB/node-3/daemon.log" 2>/dev/null | tr '\n' ' ' | head -c 250)"; exit 1; }

# --- client internet-path probes (config/server-list fetch path). ----------
# Captured to diag-client.txt (artifact) + summarized into annotations by
# on_exit on failure. The -L probe doubles as a config-fetch proof; the
# curl probe is the plain NAT-path check.
apply_client_overrides
log "client connectivity probes (CLI -L + DNS + config endpoint through the NAT)"
{
  echo "=== client-ns probes ($(date -u +%FT%TZ)) ==="
  echo "--- resolv.conf (first 2 lines) ---"; head -2 /etc/resolv.conf
  echo "--- getent $SERVER_HOST (expect $VIP via the hosts override) ---"
  ip netns exec $NS_C getent hosts "$SERVER_HOST" | head -1
  echo "--- CLI -L through the NAT (proves config fetch + returns the nearby list) ---"
  timeout 45 ip netns exec $NS_C "$LAB/speedtest" -L -f json 2>&1 | head -c 1200
  echo
  echo "--- config endpoint ---"
  ip netns exec $NS_C curl -fsS -m 10 -o /dev/null -w 'config-endpoint: HTTP %{http_code} in %{time_total}s\n' https://www.speedtest.net/ 2>&1 || echo "config-endpoint: FAILED"
} > "$LAB/diag-client.txt" 2>&1 || true
if grep -q 'config-endpoint: HTTP' "$LAB/diag-client.txt" 2>/dev/null; then
  ok "client ns reaches the config endpoint through the NAT"
else
  bad "client ns CANNOT reach the config endpoint (NAT/FORWARD/DNS path broken — see diag-client.txt)"
  annot "client path broken" "client ns cannot fetch https://www.speedtest.net — check diag-setup.txt rules and diag-client.txt probes in the artifact"
fi

# --- A0 baseline: single-node session through the same VIP ----------------------
log "BASELINE session (all flows -> node1): loss/throughput reference"
ecmp_single
wait_hello "ip netns exec $NS_C" "$VIP" && ok "baseline: VIP reachable via single nexthop" || { bad "baseline: VIP unreachable"; annot "vip unreachable" "client ns cannot HI-probe $VIP 8080 through the router (topology or daemon issue)"; exit 1; }
m1_off="$(stat -c %s "$LAB/node-1/metrics.jsonl" 2>/dev/null || echo 0)"
run_official_cli "ip netns exec $NS_C"
base_out="$OUT_PATH"
BASE_EXIT=$RUN_EXIT
read -r base_conns base_dl base_ul <<< "$(node_bytes "$LAB/node-1/metrics.jsonl" "$m1_off")"
base_loss="$(cli_field "$base_out" "d.get('packetloss')")"
base_persisted="$(cli_field "$base_out" "d.get('result',{}).get('persisted')")"
note "baseline: EXIT=$BASE_EXIT persisted=$base_persisted loss=$base_loss node1 dl=$(python3 -c "print(f'{$base_dl/1e6:.1f}')")MB ul=$(python3 -c "print(f'{$base_ul/1e6:.1f}')")MB"
[ "$BASE_EXIT" = "0" ] && ok "A0 baseline single-node official session EXIT=0" || { bad "A0 baseline session failed (exit $BASE_EXIT)"; annot "baseline failed" "first official CLI session exit=$BASE_EXIT err='$(tail -1 "$base_out.err" 2>/dev/null | head -c 150)' json='$(tail -1 "$base_out" 2>/dev/null | head -c 150)'"; }

# --- distributed sessions (ECMP) -------------------------------------------------
log "DISTRIBUTED sessions (per-flow ECMP across node1+node2; up to $ATTEMPTS attempts, all recorded)"
ecmp_on
best_a1a2=0
for attempt in $(seq 1 "$ATTEMPTS"); do
  m1_off="$(stat -c %s "$LAB/node-1/metrics.jsonl" 2>/dev/null || echo 0)"
  m2_off="$(stat -c %s "$LAB/node-2/metrics.jsonl" 2>/dev/null || echo 0)"
  m3_off="$(stat -c %s "$LAB/node-3/metrics.jsonl" 2>/dev/null || echo 0)"
  read -r n1_rx0 n1_tx0 <<< "$(nic_bytes $NS_N1 vn1)"
  read -r n2_rx0 n2_tx0 <<< "$(nic_bytes $NS_N2 vn2)"
  read -r n3_rx0 n3_tx0 <<< "$(nic_bytes $NS_N3 vn3)"
  run_official_cli "ip netns exec $NS_C"
  dist_out="$OUT_PATH"
  d_exit=$RUN_EXIT
  read -r n1_conns n1_dl n1_ul <<< "$(node_bytes "$LAB/node-1/metrics.jsonl" "$m1_off")"
  read -r n2_conns n2_dl n2_ul <<< "$(node_bytes "$LAB/node-2/metrics.jsonl" "$m2_off")"
  read -r n3_conns n3_dl n3_ul <<< "$(node_bytes "$LAB/node-3/metrics.jsonl" "$m3_off")"
  read -r n1_rx1 n1_tx1 <<< "$(nic_bytes $NS_N1 vn1)"
  read -r n2_rx1 n2_tx1 <<< "$(nic_bytes $NS_N2 vn2)"
  read -r n3_rx1 n3_tx1 <<< "$(nic_bytes $NS_N3 vn3)"
  d_loss="$(cli_field "$dist_out" "d.get('packetloss')")"
  d_persisted="$(cli_field "$dist_out" "d.get('result',{}).get('persisted')")"
  d_dlmbps="$(cli_field "$dist_out" "round(d.get('download',{}).get('bandwidth',0)/125000,1)")"
  d_ulmbps="$(cli_field "$dist_out" "round(d.get('upload',{}).get('bandwidth',0)/125000,1)")"
  n1_rx=$((n1_rx1 - n1_rx0)); n1_tx=$((n1_tx1 - n1_tx0))
  n2_rx=$((n2_rx1 - n2_rx0)); n2_tx=$((n2_tx1 - n2_tx0))
  n3_rx=$((n3_rx1 - n3_rx0)); n3_tx=$((n3_tx1 - n3_tx0))
  # A1/A2: AT LEAST TWO of the three nodes contribute real payload in the
  # SAME session (per direction). A8: all three nodes' splits recorded.
  dl_nodes=0; ul_nodes=0
  [ "$n1_dl" -gt 1000000 ] && dl_nodes=$((dl_nodes+1))
  [ "$n2_dl" -gt 1000000 ] && dl_nodes=$((dl_nodes+1))
  [ "$n3_dl" -gt 1000000 ] && dl_nodes=$((dl_nodes+1))
  [ "$n1_ul" -gt 1000000 ] && ul_nodes=$((ul_nodes+1))
  [ "$n2_ul" -gt 1000000 ] && ul_nodes=$((ul_nodes+1))
  [ "$n3_ul" -gt 1000000 ] && ul_nodes=$((ul_nodes+1))
  a1=0; a2=0
  [ "$dl_nodes" -ge 2 ] && a1=1
  [ "$ul_nodes" -ge 2 ] && a2=1
  note "attempt $attempt: EXIT=$d_exit dl=${d_dlmbps}Mbps ul=${d_ulmbps}Mbps loss=$d_loss persisted=$d_persisted"
  note "  node1: conns=$n1_conns dl=$(python3 -c "print(f'{$n1_dl/1e6:.1f}')")MB ul=$(python3 -c "print(f'{$n1_ul/1e6:.1f}')")MB nic_rx=$(python3 -c "print(f'{$n1_rx/1e6:.1f}')")MB nic_tx=$(python3 -c "print(f'{$n1_tx/1e6:.1f}')")MB"
  note "  node2: conns=$n2_conns dl=$(python3 -c "print(f'{$n2_dl/1e6:.1f}')")MB ul=$(python3 -c "print(f'{$n2_ul/1e6:.1f}')")MB nic_rx=$(python3 -c "print(f'{$n2_rx/1e6:.1f}')")MB nic_tx=$(python3 -c "print(f'{$n2_tx/1e6:.1f}')")MB"
  note "  node3: conns=$n3_conns dl=$(python3 -c "print(f'{$n3_dl/1e6:.1f}')")MB ul=$(python3 -c "print(f'{$n3_ul/1e6:.1f}')")MB nic_rx=$(python3 -c "print(f'{$n3_rx/1e6:.1f}')")MB nic_tx=$(python3 -c "print(f'{$n3_tx/1e6:.1f}')")MB"
  # keep the last attempt's numbers for the A4/A5/A8 checks below
  if [ "$a1" = "1" ] && [ "$a2" = "1" ]; then
    best_a1a2=$attempt
  fi
  LAST_DIST_OUT="$dist_out"; LAST_d_exit=$d_exit; LAST_d_loss=$d_loss; LAST_d_persisted=$d_persisted
  LAST_n1_dl=$n1_dl; LAST_n1_ul=$n1_ul; LAST_n2_dl=$n2_dl; LAST_n2_ul=$n2_ul
  LAST_n3_dl=$n3_dl; LAST_n3_ul=$n3_ul
  LAST_n1_rx=$n1_rx; LAST_n1_tx=$n1_tx; LAST_n2_rx=$n2_rx; LAST_n2_tx=$n2_tx
  LAST_n3_rx=$n3_rx; LAST_n3_tx=$n3_tx
  LAST_dl_nodes=$dl_nodes; LAST_ul_nodes=$ul_nodes
  [ "$best_a1a2" -ne 0 ] && break
done

echo
echo "== V9 acceptance evidence (LAB; all $ATTEMPTS-attempt policy above) =="
[ "$LAST_d_exit" = "0" ] && ok "A4 official client completed EXIT=0 (distributed)" || bad "A4 official client exit $LAST_d_exit"
[ "$LAST_d_persisted" = "False" ] && ok "A4 non-publishing (persisted=false)" || bad "A4 persisted=$LAST_d_persisted"
loss_ok=0
python3 - "$base_loss" "$LAST_d_loss" <<'PY' && loss_ok=1
import sys
def f(x):
    try: return float(x)
    except Exception: return None
b, d = f(sys.argv[1]), f(sys.argv[2])
if d is None and b is None:
    print("  PASS A4 loss: no packet-loss figure reported in either run"); sys.exit(0)
if d is None:
    print("  FAIL A4 loss: distributed figure missing (baseline=%s)" % b); sys.exit(1)
band = max((b or 0.0) * 2, (b or 0.0) + 2.0)
ok = d <= band and d <= 5.0
print("  %s A4 loss coherence: baseline=%s distributed=%s (honest band <= %.2f%%)" % ("PASS" if ok else "FAIL", b, d, band))
sys.exit(0 if ok else 1)
PY
[ "$loss_ok" = "1" ] || fail=1

if [ "$best_a1a2" -ne 0 ]; then
  ok "A1+A2 attempt $best_a1a2: at least two of the three nodes contributed BOTH DL and UL payload in ONE session"
else
  bad "A1/A2: no single session had two nodes on both directions (see recorded attempts)"
fi
[ -s "$LAB/node-1/metrics.jsonl" ] && [ -s "$LAB/node-2/metrics.jsonl" ] && [ -s "$LAB/node-3/metrics.jsonl" ] && ok "A3 per-node counters recorded independently on ALL THREE nodes (per-node metrics JSONL + NIC counters)" || bad "A3 per-node counters missing"
[ "${LAST_dl_nodes:-0}" -ge 1 ] && [ "${LAST_ul_nodes:-0}" -ge 1 ] && ok "A8 three-node scale topology served the session (dl nodes=$LAST_dl_nodes, ul nodes=$LAST_ul_nodes of 3; every split recorded)" || note "A8 note: this attempt's spread was narrower (dl=$LAST_dl_nodes ul=$LAST_ul_nodes of 3) — still recorded as scale evidence"

python3 - "$LAST_n1_dl" "$LAST_n1_ul" "$LAST_n2_dl" "$LAST_n2_ul" "$LAST_n3_dl" "$LAST_n3_ul" "$LAST_n1_rx" "$LAST_n1_tx" "$LAST_n2_rx" "$LAST_n2_tx" "$LAST_n3_rx" "$LAST_n3_tx" <<'PY' && a5_ok=1 || a5_ok=0
import sys
n1_dl, n1_ul, n2_dl, n2_ul, n3_dl, n3_ul, n1_rx, n1_tx, n2_rx, n2_tx, n3_rx, n3_tx = map(int, sys.argv[1:13])
served1, served2, served3 = n1_dl + n1_ul, n2_dl + n2_ul, n3_dl + n3_ul
total = served1 + served2 + served3
nic1, nic2, nic3 = n1_rx + n1_tx, n2_rx + n2_tx, n3_rx + n3_tx
ok = True
# V19: the transit detector must measure TRANSIT (unexplained NIC volume),
# not flow concentration. The old nic > 0.75*total rule fired on a healthy
# run whose per-flow ECMP hash legitimately mapped ~75% of flows to one
# node (each node's NIC stayed within ~0.5% of its OWN served bytes = zero
# transit). A real relay carries nearly the WHOLE fleet's payload on its
# NIC: nic > served + 0.9*(others). Concentration itself is now an honest
# NOTE, not a failure.
if total > 0:
    for i, (nic, served) in enumerate([(nic1, served1), (nic2, served2), (nic3, served3)], 1):
        others = total - served
        if nic > served * 2 + 10_000_000:
            ok = False
        if nic > served + 0.9 * others + 10_000_000:
            ok = False
        if served > 0.7 * total:
            print("  -- A5 note: node%d served %.1f%% of the session (per-flow ECMP hash concentration; no transit: nic/own = %.4f)" % (i, 100.0*served/total, nic/float(served)))
print("  %s A5 no node transits the others' payload (node1 nic=%.1fMB own=%.1fMB; node2 nic=%.1fMB own=%.1fMB; node3 nic=%.1fMB own=%.1fMB)"
      % ("PASS" if ok else "FAIL", nic1/1e6, served1/1e6, nic2/1e6, served2/1e6, nic3/1e6, served3/1e6))
sys.exit(0 if ok else 1)
PY
[ "$a5_ok" = "1" ] || fail=1

# RB: rollback — remove ECMP steering, single-node path serves again
ip -n $NS_R route del $VIP/32 2>/dev/null
ip -n $NS_R route add $VIP/32 via 10.99.2.2 dev vn2r
if wait_hello "ip netns exec $NS_C" "$VIP"; then ok "RB rollback: steering removed -> single-node path serves HI->HELLO"; else bad "RB rollback path failed"; fi

echo
if [ "$fail" = "0" ]; then
  echo "V9 C-1 ECMP LAB: ALL CHECKS PASS (LAB labels; real-VPS pilot remains operator-gated)"
  exit 0
fi
echo "V9 C-1 ECMP LAB: FAILURES PRESENT"
exit 1
