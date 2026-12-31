#!/usr/bin/env bash
# ============================================================================
# tests/v53/dsr-lab.sh — V53 C-3' node-controlled steering lab (tunnel + DSR)
# ----------------------------------------------------------------------------
# CONTRACT §0.7 (V9 owner decision) + operator V53 mandate (2026-12-28):
# ONE unmodified official client session's payload distributed across multiple
# physical nodes, with the TARGET node (VPS-1 role, the pinned identity
# endpoint) free to let OTHER swarm nodes act on its behalf. This lab
# validates candidate C-3' (docs/architecture/distributed-data-plane-research.md):
# NODE-CONTROLLED kernel steering on the ingress node itself — NOT provider
# fabric (V30 §2 leaves node-local firewall/NAT/socket/kernel steering IN
# scope; only provider-pass-through L4 was closed).
#
# Topology (Linux netns; official Ookla CLI 1.2.0.84, sha256-pinned,
# non-publishing; results.speedtest.net refused at loopback):
#
#                 tunnel paths (IPIP, MTU 1600)
#   client ---- ingress (VPS-1 role) --------- worker1 (VPS-0 role)
#     |            |  \----------------------- worker2 (VPS-2 role)
#     |            +-- NAT veth --> host (config/server-list fetch only)
#     +-- DIRECT DSR egress links worker1/worker2 --> client
#
#   - The client pins ONE endpoint (VIP:8080) — verified real-client
#     behavior; every TCP/UDP 5-tuple to the VIP is steered PER CONNECTION by
#     IPVS ON THE INGRESS NODE (rr) into IPIP tunnels, or delivered to the
#     ingress daemon itself (IPVS localnode) when the combination includes
#     role 1. Each worker TERMINATES and serves its connections DIRECTLY:
#     DL payload egresses the SERVING node's own NIC straight to the client
#     with the VIP source address (direct server return). There is NO relay
#     daemon anywhere: the ingress carries, at most, the client->VIP inbound
#     direction (UL payload + control/loss) — the documented C-3 asymmetry —
#     and ZERO client-bound DL payload when role 1 does not serve.
#   - Roles mirror the evaluator's fleet mapping: worker1=role 0 (VPS-0),
#     ingress=role 1 (VPS-1, the official identity host), worker2=role 2
#     (VPS-2). The attempt matrix walks the G3 combinations 01/12/02/012.
#
# Acceptance checks (evaluator floors; LAB labels only — the REAL-VPS pilot
# stays operator-gated because provider uRPF/egress filtering of the
# VIP-sourced worker egress MUST be verified per provider):
#   V53-A0   baseline session through pure tunnel+DSR (single worker) EXIT=0
#   V53-C01  combination 01: roles 0 AND 1 each >= 1MB DL AND >= 1MB UL
#   V53-C12  combination 12: roles 1 AND 2, same floors
#   V53-C02  combination 02: roles 0 AND 2, same floors, AND the coordinator
#            (role 1, ingress daemon) carries ZERO measurement payload —
#            evaluator gate.go row-02 semantics, server-side proven
#   V53-C012 combination 012: roles 0, 1 AND 2, same floors
#   V53-A4   loss coherence: distributed loss within the honest band of the
#            in-lab single-node baseline
#   V53-DLT  DL zero-transit proof: with role 1 absent from the combination,
#            the ingress's client-facing egress carries no DL payload
#   V53-NIC  per-node NIC counters recorded independently (workers bounded by
#            their own serving share + control/loss surface)
#   V53-UL   the documented asymmetry is RECORDED as evidence: the ingress
#            inbound carries the client->VIP direction (UL + control)
#   V53-RB   rollback: steering flushed -> single-node path serves again
#
# Modes (v9 lab discipline):
#   default             full lab (root + CAP_NET_ADMIN)
#   V53_LAB_SELFTEST=1  no-root: loopback daemon + official-CLI invocation +
#                       metrics/analysis plumbing only
#   V53_LAB_REQUIRE=1   privilege absence FAILS instead of skipping (CI)
#   V53_LAB_MAX_RR_RETRIES=N  rr-alignment re-attempt budget for the G3
#                       combination attempts (default 2; 0 disables). A floor
#                       miss with EXIT=0 is re-run under a SUFFIXED label
#                       (-r2, -r3); every run stays recorded in
#                       v53-attempts.jsonl (V58 — the V55b-disclosed C012
#                       degenerate rr-split class; never a threshold change).
#
# V60 EI-01..EI-06 evidence-integrity corrections (independent audit):
#   EI-01 every evidence block binds to the EXACT ACCEPTED attempt label
#        (ACCEPTED_LABEL from attempt_floors — never the first matching row);
#   EI-02 quantitative no-inflation reconciliation: client-measured DL bytes
#        vs independently measured per-node DL contributions under the frozen
#        evaluator's attribution tolerance semantics (attrDL 95–110%) — THE
#        inflation guard; the per-uuid accounting is RECORDED as the session
#        distribution signature (the metric uuid identifies the SESSION, so
#        cross-node spread is the lab's distribution mechanism, not
#        double-counting) and the UL leg as the C-3' documented per-hop
#        transit multiplier (semantically incomparable against
#        single-serving bytes — the audit's "never compare metrics with
#        different definitions" rule);
#   EI-03 the loss field is read from the CLI's real top-level `packetLoss`
#        key, and missing data is NOT_VERIFIED — never a positive PASS;
#   EI-04 C12 joins the loss-coverage loop (C01 C12 C02 C012);
#   EI-05 the DL zero-transit bound is derived (3MB control floor + 1%
#        transport term) and the recorded claim is scoped to the evidence;
#   EI-06 a per-combination reliability report accounts for EVERY attempt
#        (denominators, first-attempt verdict, accepted label, retries,
#        exact failure causes, per-direction contributions), and the
#        rr re-attempt class applies to exit-0 sessions only.
# Floors/thresholds/evaluator semantics are UNCHANGED (1MB both-directions
# per required role; the frozen evaluator remains the acceptance authority).
#
# Known real-world blockers (documented, never hidden):
#   - worker egress with the VIP source address requires the worker's
#     provider NOT to uRPF-filter spoofed sources — per-provider test,
#     operator-authorized (the C-3 "must be tested per provider" item);
#   - IPVS/ipip kernel modules on each VPS (operator-authorized host config);
#   - production loss-channel coherence across workers rides the EXISTING
#     swarm coordination (lossmeta gossip/peerloss, V27+) — this lab's
#     standalone daemons rely on per-connection session registration (V47
#     semantics) instead; the A4 band check is the lab-level guard.
# ============================================================================
set -uo pipefail

HERE="$(cd "$(dirname "$0")" && pwd)"
ROOT="$(cd "$HERE/../.." && pwd)"
LAB="${V53_LAB_DIR:-/tmp/v53-dsr-lab}"

VIP="198.51.100.100"                     # TEST-NET-2: never publicly routable
SERVER_ID="${V53_SERVER_ID:-66281}"      # speedtest.tuxsnet.id (Surabaya)
SERVER_HOST="${V53_SERVER_HOST:-speedtest.tuxsnet.id}"
CLI_SHA256="31f1124c5ab8acdae6b9fe1741e704df420f9f2e7d429679fabe62075453c051"
CLI_URL="https://raw.githubusercontent.com/smahud/SpeedtestServer/master/speedtest-cli_official/ookla-speedtest-1.2.0-linux-x86_64.tgz"
NS_C="v53c"; NS_I="v53i"; NS_N1="v53n1"; NS_N2="v53n2"

# addressing plan (all TEST-NET / rfc1918 lab space)
C_ADDR="10.99.0.2/30";      C_GW="10.99.0.1"        # client <-> ingress
I_W1="10.99.11.1/30";       W1_TUN="10.99.11.2/30"  # ingress -> worker1 tunnel
I_W2="10.99.21.1/30";       W2_TUN="10.99.21.2/30"  # ingress -> worker2 tunnel
C_D1="10.99.10.1/30";       W1_DSR="10.99.10.2/30"  # client <-> worker1 DIRECT
C_D2="10.99.20.1/30";       W2_DSR="10.99.20.2/30"  # client <-> worker2 DIRECT
HOST_NAT="10.99.254.1/30";  I_NAT="10.99.254.2/30"  # ingress -> host NAT

fail=0
ok()   { printf '  \033[32mPASS\033[0m %s\n' "$1"; }
bad()  { printf '  \033[31mFAIL\033[0m %s\n' "$1"; fail=1; printf '%s\n' "$1" >> "$LAB/faillog.txt" 2>/dev/null || true; }
note() { printf '  -- %s\n' "$1"; }
log()  { printf '[v53-dsr-lab] %s\n' "$*" >&2; }
SUM="${GITHUB_STEP_SUMMARY:-}"
sum() { # job-summary lines are readable on the run page WITHOUT login
  [ -n "$SUM" ] && printf '%s\n' "$*" >> "$SUM" || true
}

ANNOT_COUNT=0
annot() { # $1=title-word $2=message (single line; truncated) — public check-run
  [ "${FULL_MODE:-0}" = "1" ] || return 0
  ANNOT_COUNT=$((ANNOT_COUNT + 1))
  [ "$ANNOT_COUNT" -gt 16 ] && return 0
  local t="$1" m="${2:0:400}"
  t="${t//%/%25}"; t="${t//,/}"; t="${t//:/}"
  m="${m//%/%25}"; m="${m//$'\r'/}"; m="${m//$'\n'/ | }"
  printf '::error title=v53lab %s::%s\n' "$t" "$m"
}

have_privileges() {
  [ "$(id -u)" = "0" ] && ip netns add v53probe 2>/dev/null && ip netns del v53probe 2>/dev/null
}
if ! have_privileges; then
  if [ "${V53_LAB_REQUIRE:-}" = "1" ]; then
    echo "v53-dsr-lab: root/CAP_NET_ADMIN required (V53_LAB_REQUIRE=1) — FAILING"
    exit 1
  fi
  if [ "${V53_LAB_SELFTEST:-}" != "1" ]; then
    echo "v53-dsr-lab: no privileges — run with sudo for the full lab, or V53_LAB_SELFTEST=1"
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
  for _ in $(seq 1 120); do
    if $nsexec bash -c "(exec 3<>/dev/tcp/$addr/8080 && printf 'HI\n' >&3 && head -c 20 <&3)" 2>/dev/null | grep -q HELLO; then
      return 0
    fi
    sleep 0.5
  done
  return 1
}

vip_one() { # $1="ip netns exec NS" ("" = host) $2=addr — single HI/HELLO shot
  $1 bash -c "(exec 3<>/dev/tcp/$2/8080 && printf 'HI\n' >&3 && head -c 20 <&3)" 2>/dev/null | grep -o HELLO | head -1
}

# node_bytes <metrics> <start-offset> -> "conns dl_bytes ul_bytes dl_uuids ul_uuids"
# EI-01/EI-02 (V60): the distinct metric uuids of the attempt window are
# collected PER DIRECTION — the DL set binds the duplicate-accounting
# inflation check (direct DSR leg), the UL set records the C-3' lab's
# documented per-hop transit signature separately (see the no-inflation
# block: UL bytes are counted at each hop of the half-duplex design).
node_bytes() {
  python3 - "$1" "$2" <<'PY'
import json, sys
path, start = sys.argv[1], int(sys.argv[2])
conns = dl = ul = 0
dlu, ulu = set(), set()
try:
    with open(path, "rb") as f:
        f.seek(start)
        for line in f:
            try:
                e = json.loads(line)
            except Exception:
                continue
            ev = e.get("event")
            u = e.get("uuid")
            if ev == "dl_done":
                conns += 1; dl += e.get("bytes", 0)
                if u: dlu.add(u)
            elif ev == "ul_done":
                conns += 1; ul += e.get("bytes", 0)
                if u: ulu.add(u)
except FileNotFoundError:
    pass
print(conns, dl, ul, ",".join(sorted(dlu)), ",".join(sorted(ulu)))
PY
}

nic_bytes() { # $1=netns $2=iface -> "rx tx"
  echo "$(ip netns exec "$1" cat "/sys/class/net/$2/statistics/rx_bytes" 2>/dev/null || echo 0) $(ip netns exec "$1" cat "/sys/class/net/$2/statistics/tx_bytes" 2>/dev/null || echo 0)"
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
  ip netns exec "$1" env PATH="$PATH" bash -c \
    "cd '$2'; STS_ROLE=node SPEEDTESTSERVER_METRICS='$2/metrics.jsonl' '$LAB/speedtestserver' -config '$2/props' -state '$2' > '$2/daemon.log' 2>&1 & echo \$! > '$2/pid'"
}

# ---------------------------------------------------------------------------
# client hosts/DNS override (v9-lab procedure, verbatim lessons)
# ---------------------------------------------------------------------------
DNS_SERVERS=""
WANT_RESOLV=""
OVERRIDE_APPLIED=0
apply_client_overrides() {
  [ "$FULL_MODE" = "1" ] || return 0
  if [ "$OVERRIDE_APPLIED" != "1" ]; then
    cp -a /etc/hosts "$LAB/hosts.orig" 2>/dev/null || true
    if [ -L /etc/resolv.conf ]; then
      : > "$LAB/resolv.was-symlink"
      readlink /etc/resolv.conf > "$LAB/resolv.link" 2>/dev/null || true
    else
      cp /etc/resolv.conf "$LAB/resolv.orig" 2>/dev/null || true
    fi
    printf '\n# --- v53-dsr-lab override (restored on exit) ---\n%s %s\n127.0.0.1 results.speedtest.net\n' \
      "$VIP" "$SERVER_HOST" >> /etc/hosts
    DNS_SERVERS="$(awk '/^nameserver[ \t]/ && $2 != "127.0.0.53" {print $2}' /run/systemd/resolve/resolv.conf 2>/dev/null | head -2 | tr '\n' ' ')"
    [ -n "${DNS_SERVERS// /}" ] || DNS_SERVERS="1.1.1.1 8.8.8.8"
    local ns
    WANT_RESOLV=""
    for ns in $DNS_SERVERS; do WANT_RESOLV="${WANT_RESOLV}nameserver ${ns}\n"; done
    WANT_RESOLV="${WANT_RESOLV}options timeout:2 attempts:2\n"
    OVERRIDE_APPLIED=1
  fi
  if [ -L /etc/resolv.conf ] || [ ! -f /etc/resolv.conf ] \
     || [ "$(cat /etc/resolv.conf 2>/dev/null)" != "$(printf "$WANT_RESOLV")" ]; then
    rm -f /etc/resolv.conf
    printf "$WANT_RESOLV" > /etc/resolv.conf
  fi
  grep -q "^${VIP} ${SERVER_HOST}\$" /etc/hosts 2>/dev/null \
    || printf '%s %s\n127.0.0.1 results.speedtest.net\n' "$VIP" "$SERVER_HOST" >> /etc/hosts
}
restore_client_overrides() {
  [ "$OVERRIDE_APPLIED" = "1" ] || return 0
  [ -f "$LAB/hosts.orig" ] && cp -a "$LAB/hosts.orig" /etc/hosts 2>/dev/null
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
    apply_client_overrides
    if ! ip netns exec "$NS_C" getent hosts www.speedtest.net >/dev/null 2>&1; then
      bad "client ns DNS dead before the session (www.speedtest.net unresolvable)"
      annot "dns dead" "getent www.speedtest.net failed in the client ns after the resolv.conf re-pin — INFRA, not distribution"
    fi
    $nsexec timeout 240 "$LAB/speedtest" --accept-license --accept-gdpr -s "$SERVER_ID" -f json \
      > "$OUT_PATH" 2> "$OUT_PATH.err"
  else
    printf '127.0.0.1 localhost\n%s %s\n127.0.0.1 results.speedtest.net\n' "$VIP_OR_LOCAL" "$SERVER_HOST" > "$hosts"
    $nsexec unshare -rm sh -c "mount --bind $hosts /etc/hosts && exec timeout 240 $LAB/speedtest --accept-license --accept-gdpr -s $SERVER_ID -f json" \
      > "$OUT_PATH" 2> "$OUT_PATH.err"
  fi
  RUN_EXIT=$?
  if [ "$RUN_EXIT" != "0" ]; then
    {
      echo "=== session $(basename "$OUT_PATH") EXIT=$RUN_EXIT ($(date -u +%FT%TZ)) ==="
      tail -6 "$OUT_PATH.err" 2>/dev/null
      echo "--- stdout(json) tail ---"
      tail -2 "$OUT_PATH" 2>/dev/null
      echo
    } >> "$LAB/diag-sessions.txt" 2>&1 || true
    echo "---- official CLI failed (exit $RUN_EXIT); stderr: ----" >&2
    tail -6 "$OUT_PATH.err" >&2 || true
    echo "--------------------------------------------------------" >&2
  fi
}

mb() { python3 -c "print(f'{$1/1e6:.1f}')"; }

# ============================================================================
# SELFTEST (no root): loopback daemon + official CLI + analysis plumbing
# ============================================================================
if [ "${V53_LAB_SELFTEST:-}" = "1" ]; then
  echo "== V53 DSR lab SELFTEST (no netns; CLI + analysis plumbing) =="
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
  note "selftest node: $conns measure events, dl=$(mb "$dl") MB, ul=$(mb "$ul") MB"
  [ "$dl" -gt 1000000 ] && [ "$ul" -gt 1000000 ] && ok "single node served real DL+UL payload" || bad "insufficient payload in selftest"
  kill "$(cat "$LAB/node-selftest/pid")" 2>/dev/null
  if [ "$fail" = "0" ]; then echo "V53 DSR LAB SELFTEST: ALL PASS"; exit 0; fi
  echo "V53 DSR LAB SELFTEST: FAILURES PRESENT"; exit 1
fi

# ============================================================================
# FULL LAB (root): netns DSR topology + official-client acceptance protocol
# ============================================================================
echo "== V53 C-3' DSR lab (netns; node-controlled steering; official client; LAB) =="
rm -rf "$LAB"; mkdir -p "$LAB"
FULL_MODE=1
GO_BIN="$(command -v go || true)"
[ -n "$GO_BIN" ] || { bad "go toolchain required"; annot "no go" "go toolchain not found in PATH under sudo"; exit 1; }
(cd "$ROOT" && "$GO_BIN" build -o "$LAB/speedtestserver" ./cmd/speedtestserver) || { bad "daemon build failed"; annot "build" "go build ./cmd/speedtestserver failed"; exit 1; }
acquire_cli || { bad "cannot acquire the official CLI"; annot "cli download" "acquire_cli failed (curl $CLI_URL or sha256 mismatch)"; exit 1; }
note "official CLI: $($LAB/speedtest --version 2>/dev/null | head -1)"
note "daemon under test: $(cat "$ROOT/VERSION" 2>/dev/null | tr -d '[:space:]') (built from source at this SHA)"

# --- kernel module preflight (IPVS + IPIP): fail LOUDLY, never silently ------
{
  echo "=== kernel preflight ($(date -u +%FT%TZ)) ==="
  echo "kernel: $(uname -r)"
  echo "ip_vs before: $(lsmod | grep -c '^ip_vs ')"
} > "$LAB/diag-setup.txt" 2>&1
if ! modprobe ip_vs 2>>"$LAB/diag-setup.txt"; then
  note "ip_vs module missing — installing runner kernel modules (ubuntu image split)"
  apt-get install -y "linux-modules-extra-$(uname -r)" >>"$LAB/diag-setup.txt" 2>&1 \
    || apt-get install -y "linux-modules-$(uname -r)" >>"$LAB/diag-setup.txt" 2>&1 || true
  depmod -a 2>>"$LAB/diag-setup.txt" || true
  modprobe ip_vs 2>>"$LAB/diag-setup.txt" || { bad "kernel module ip_vs unavailable"; annot "ip_vs" "modprobe ip_vs failed even after linux-modules install — see diag-setup.txt"; exit 1; }
fi
modprobe ip_vs_rr 2>>"$LAB/diag-setup.txt" || true
modprobe ipip 2>>"$LAB/diag-setup.txt" || { bad "kernel module ipip unavailable"; annot "ipip" "modprobe ipip failed — see diag-setup.txt"; exit 1; }
command -v ipvsadm >/dev/null 2>&1 || { apt-get install -y ipvsadm >>"$LAB/diag-setup.txt" 2>&1 || { bad "ipvsadm unavailable"; annot "ipvsadm" "apt-get install ipvsadm failed"; exit 1; }; }
{
  echo "ip_vs after: $(lsmod | grep -c '^ip_vs ')"
  echo "ip_vs_rr after: $(lsmod | grep -c '^ip_vs_rr ')"
  echo "ipip after: $(lsmod | grep -c '^ipip ')"
  echo "ipvsadm: $(ipvsadm --version 2>&1)"
} >> "$LAB/diag-setup.txt" 2>&1
note "kernel modules ready (ip_vs/ip_vs_rr/ipip) + ipvsadm present"

HOST_IFACE="$(ip route get 8.8.8.8 2>/dev/null | head -1 | sed -n 's/.* dev \([^ ]*\).*/\1/p')"
[ -n "$HOST_IFACE" ] || { bad "cannot determine the default interface"; annot "no default iface" "ip route get 8.8.8.8 did not yield a device"; exit 1; }
IPFWD_RESTORE="$(sysctl -n net.ipv4.ip_forward)"

cleanup() {
  set +e
  for s in "$LAB"/node-*/pid; do [ -f "$s" ] && kill "$(cat "$s")" 2>/dev/null; done
  for ns in $NS_C $NS_I $NS_N1 $NS_N2; do ip netns del "$ns" 2>/dev/null; done
  iptables -t nat -D POSTROUTING -s 10.99.0.0/16 -o "$HOST_IFACE" -j MASQUERADE 2>/dev/null
  iptables -D FORWARD -s 10.99.0.0/16 -j ACCEPT 2>/dev/null
  iptables -D FORWARD -d 10.99.0.0/16 -j ACCEPT 2>/dev/null
  sysctl -qw net.ipv4.ip_forward="$IPFWD_RESTORE" 2>/dev/null
  restore_client_overrides
  chmod -R a+rX "$LAB" 2>/dev/null
}
on_exit() {
  cleanup
  if [ "${fail:-0}" = "1" ]; then
    if [ -s "$LAB/diag-sessions.txt" ]; then
      first_err="$(grep -A2 -m1 'EXIT=' "$LAB/diag-sessions.txt" 2>/dev/null | tail -2 | tr '\n' ' ' | head -c 300)"
      annot "cli failure" "first session: $first_err"
    fi
    annot "verdict" "V53 C-3' DSR LAB FAILURES PRESENT — full evidence in the v53-dsr-lab-evidence artifact (diag-*.txt, session-*.json/.err, daemon.log, v53-attempts.jsonl)"
    # publish EVERY failed check as a public annotation (run-page readable)
    if [ -f "$LAB/faillog.txt" ]; then
      local _n=0 _line
      while IFS= read -r _line; do
        [ -n "$_line" ] || continue
        _n=$((_n + 1)); [ "$_n" -gt 12 ] && break
        annot "check" "$_line"
      done < "$LAB/faillog.txt"
    fi
  fi
  # attempts digest (public): one compact line per official client session
  if [ -n "${EVID:-}" ] && [ -s "$EVID" ]; then
    local _dig
    _dig="$(python3 - "$EVID" <<'PY'
import json, sys
try:
    rows = [json.loads(l) for l in open(sys.argv[1]) if l.strip()]
except Exception:
    rows = []
out = []
for e in rows:
    r1, r0, r2 = e["role1_ingress"], e["role0_worker1"], e["role2_worker2"]
    out.append('%s exit=%s dl=%s ul=%s r1=%s/%s r0=%s/%s r2=%s/%s' % (
        e["attempt"], e["exit"], e["download_mbps"], e["upload_mbps"],
        round(r1["dl"]/1e6, 1), round(r1["ul"]/1e6, 1),
        round(r0["dl"]/1e6, 1), round(r0["ul"]/1e6, 1),
        round(r2["dl"]/1e6, 1), round(r2["ul"]/1e6, 1)))
print(' || '.join(out)[:390])
PY
)"
    [ -n "$_dig" ] && annot "attempts" "$_dig"
  fi
  # step summary (public, no-login): verdict + attempts + diag tails
  if [ -n "$SUM" ]; then
    {
      echo "## V53 C-3' DSR lab ($(date -u +%FT%TZ))"
      if [ -s "$EVID" ]; then
        echo ""
        echo "| attempt | exit | persisted | loss | DL Mbps | UL Mbps | role1 dl/ul | role0 dl/ul | role2 dl/ul |"
        echo "|---|---|---|---|---|---|---|---|---|"
        python3 - "$EVID" <<'PY'
import json, sys
for line in open(sys.argv[1]):
    try: e = json.loads(line)
    except Exception: continue
    def mb(x): return "%.1f" % (x / 1e6)
    print("| %s | %s | %s | %s | %s | %s | %s/%s | %s/%s | %s/%s |" % (
        e["attempt"], e["exit"], e["persisted"], e["loss"], e["download_mbps"], e["upload_mbps"],
        mb(e["role1_ingress"]["dl"]), mb(e["role1_ingress"]["ul"]),
        mb(e["role0_worker1"]["dl"]), mb(e["role0_worker1"]["ul"]),
        mb(e["role2_worker2"]["dl"]), mb(e["role2_worker2"]["ul"])))
PY
      fi
      echo ""
      echo "Verdict: $([ "${fail:-0}" = "0" ] && echo "ALL CHECKS PASS (LAB)" || echo "FAILURES PRESENT")"
      echo ""
      echo "<details><summary>diag-setup.txt (tail)</summary>"
      echo ""
      echo '```'
      tail -30 "$LAB/diag-setup.txt" 2>/dev/null
      echo '```'
      echo "</details>"
      if [ -s "$LAB/diag-preflight.txt" ]; then
        echo "<details><summary>diag-preflight.txt</summary>"
        echo ""
        echo '```'
        cat "$LAB/diag-preflight.txt" 2>/dev/null
        echo '```'
        echo "</details>"
      fi
      if [ -s "$LAB/diag-ipvsadm.txt" ]; then
        echo "<details><summary>diag-ipvsadm.txt (tail)</summary>"
        echo ""
        echo '```'
        tail -12 "$LAB/diag-ipvsadm.txt" 2>/dev/null
        echo '```'
        echo "</details>"
      fi
      if [ -s "$LAB/diag-sessions.txt" ]; then
        echo "<details><summary>diag-sessions.txt (tail)</summary>"
        echo ""
        echo '```'
        tail -40 "$LAB/diag-sessions.txt" 2>/dev/null
        echo '```'
        echo "</details>"
      fi
    } >> "$SUM" 2>/dev/null || true
  fi
}
trap on_exit EXIT

log "building netns topology (client / ingress=VPS-1 role / worker1=VPS-0 role / worker2=VPS-2 role)"
ip netns add $NS_C; ip netns add $NS_I; ip netns add $NS_N1; ip netns add $NS_N2

# client <-> ingress (the pinned path; the ONLY route to the VIP)
ip link add vc type veth peer name vic
ip link set vc netns $NS_C; ip link set vic netns $NS_I
ip -n $NS_C addr add $C_ADDR dev vc
ip -n $NS_I addr add $C_GW/30 dev vic
# ingress <-> worker tunnel paths (IPIP needs +20B headroom: MTU 1600)
ip link add vi1 type veth peer name vn1i
ip link set vi1 netns $NS_I; ip link set vn1i netns $NS_N1
ip -n $NS_I link set vi1 mtu 1600; ip -n $NS_N1 link set vn1i mtu 1600
ip -n $NS_I addr add $I_W1 dev vi1
ip -n $NS_N1 addr add $W1_TUN dev vn1i
ip link add vi2 type veth peer name vn2i
ip link set vi2 netns $NS_I; ip link set vn2i netns $NS_N2
ip -n $NS_I link set vi2 mtu 1600; ip -n $NS_N2 link set vn2i mtu 1600
ip -n $NS_I addr add $I_W2 dev vi2
ip -n $NS_N2 addr add $W2_TUN dev vn2i
# worker <-> client DIRECT egress (the DSR return path — the "internet +
# worker provider" path of the real topology, LAB-INFRA role, labeled)
ip link add vd1 type veth peer name vn1d
ip link set vd1 netns $NS_C; ip link set vn1d netns $NS_N1
ip -n $NS_C addr add $C_D1 dev vd1
ip -n $NS_N1 addr add $W1_DSR dev vn1d
ip link add vd2 type veth peer name vn2d
ip link set vd2 netns $NS_C; ip link set vn2d netns $NS_N2
ip -n $NS_C addr add $C_D2 dev vd2
ip -n $NS_N2 addr add $W2_DSR dev vn2d
# ingress <-> host NAT (config/server-list fetch only — LAB INFRA)
ip link add vh type veth peer name vhr
ip link set vhr netns $NS_I
ip addr add $HOST_NAT dev vh
ip -n $NS_I addr add $I_NAT dev vhr

for ns in $NS_C $NS_I $NS_N1 $NS_N2; do ip -n $ns link set lo up; done
# client-side veth ends (vc/vd1/vd2) live in NS_C: raising them from the host
# ns silently failed ("Cannot find device") in every previous run, leaving the
# client links DOWN -> connected routes linkdown-skipped -> ENETUNREACH
for l in vc vd1 vd2; do ip -n $NS_C link set $l up; done
ip link set vh up
for l in vic vi1 vi2 vhr; do ip -n $NS_I link set $l up; done
for l in vn1i vn1d; do ip -n $NS_N1 link set $l up; done
for l in vn2i vn2d; do ip -n $NS_N2 link set $l up; done

# asymmetric return paths require rp_filter OFF everywhere (v9 lesson)
for ns in $NS_C $NS_I $NS_N1 $NS_N2; do
  ip netns exec $ns sysctl -qw net.ipv4.conf.all.rp_filter=0
  ip netns exec $ns sysctl -qw net.ipv4.conf.default.rp_filter=0
done

# V66 P0-6.3 (root cause, class "UDP socket queue" + "resource contention"):
# the official CLI derives packetLoss from the LOSS/RECV round-trip between
# the client and the INGRESS daemon. On the busiest combination (C12 — the
# ingress serving localnode traffic + tunnel encapsulation) the DEFAULT
# veth qdisc dropped RECV replies under burst: the client measured 21%
# while every datagram the daemon handled was accounted perfectly (V66
# evidence: flows continuous, every RECV write OK). This is LAB INFRA
# capacity tuning — the evaluator, its thresholds, the acceptance band and
# every check are UNTOUCHED: deep queues on the client<->ingress path (and
# deeper socket buffers, done in-code) let the round-trip survive the burst
# the measurement itself creates.
for l in vc vic; do
  ip link set $l txqueuelen 10000 2>/dev/null || true
done
for ns_l in "$NS_C vc" "$NS_I vic"; do
  set -- $ns_l
  ip netns exec "$1" tc qdisc replace dev "$2" root fq limit 100000 2>/dev/null || \
    ip netns exec "$1" tc qdisc replace dev "$2" root pfifo limit 100000 2>/dev/null || true
done

ip -n $NS_C route add default via $C_GW
# worker DSR egress: default route DIRECT to the client (the real-world path:
# worker -> internet -> client, never through VPS-1)
ip -n $NS_N1 route add default via ${C_D1%%/*}
ip -n $NS_N2 route add default via ${C_D2%%/*}
# ingress: forward (IPVS + NAT)
ip netns exec $NS_I sysctl -qw net.ipv4.ip_forward=1
ip -n $NS_I route add default via 10.99.254.1
ip netns exec $NS_C sysctl -qw net.ipv6.conf.all.disable_ipv6=1 2>/dev/null || true
IPFWD_RESTORE="$(sysctl -n net.ipv4.ip_forward)"
sysctl -qw net.ipv4.ip_forward=1
ip route add 10.99.0.0/16 via 10.99.254.2 dev vh
iptables -t nat -A POSTROUTING -s 10.99.0.0/16 -o "$HOST_IFACE" -j MASQUERADE
iptables -I FORWARD 1 -s 10.99.0.0/16 -j ACCEPT
iptables -I FORWARD 1 -d 10.99.0.0/16 -j ACCEPT

# the VIP: the pinned identity endpoint lives on the INGRESS NODE (VPS-1 role)
ip -n $NS_I addr add $VIP/32 dev lo
# workers own the VIP address locally ONLY for serving (DSR: they REPLY with
# the VIP source; they never announce or route it)
ip -n $NS_N1 addr add $VIP/32 dev lo
ip -n $NS_N2 addr add $VIP/32 dev lo
# worker IPIP decap (tunl0 up in each worker netns)
ip netns exec $NS_N1 ip link add tunl0 type ipip 2>/dev/null || ip netns exec $NS_N1 ip link set tunl0 up
ip netns exec $NS_N1 ip link set tunl0 up 2>/dev/null || true
ip netns exec $NS_N2 ip link add tunl0 type ipip 2>/dev/null || true
ip netns exec $NS_N2 ip link set tunl0 up 2>/dev/null || true
# decap hardening: tunl0 is (re)created AFTER the rp_filter loop, so it did not
# inherit those sysctls — set them explicitly or the first decapped inner
# packet can be dropped by strict rp_filter on tunl0 itself
ip netns exec $NS_N1 sysctl -qw net.ipv4.conf.tunl0.rp_filter=0 net.ipv4.conf.tunl0.disable_policy=1 2>/dev/null || true
ip netns exec $NS_N2 sysctl -qw net.ipv4.conf.tunl0.rp_filter=0 net.ipv4.conf.tunl0.disable_policy=1 2>/dev/null || true
# source-address preservation for the UDP loss channel (TCP accepted sockets
# already reply from the connection's destination = VIP): worker-side SNAT is
# the node-controlled stand-in for "provider permits VIP-sourced egress"
ip netns exec $NS_N1 iptables -t nat -A POSTROUTING -o vn1d -p udp --sport 8080 -j SNAT --to-source "$VIP" 2>/dev/null || true
ip netns exec $NS_N2 iptables -t nat -A POSTROUTING -o vn2d -p udp --sport 8080 -j SNAT --to-source "$VIP" 2>/dev/null || true
# ingress localnode UDP replies (same source-address preservation, belt+braces)
ip netns exec $NS_I iptables -t nat -A POSTROUTING -o vic -p udp --sport 8080 -j SNAT --to-source "$VIP" 2>/dev/null || true

{
  echo "=== topology verification ($(date -u +%FT%TZ)) ==="
  echo "ingress: ip_forward=$(ip netns exec $NS_I sysctl -n net.ipv4.ip_forward 2>/dev/null) (want 1)"
  echo "ingress VIP: $(ip -n $NS_I addr show lo | grep $VIP || echo MISSING)"
  echo "worker1 VIP: $(ip -n $NS_N1 addr show lo | grep $VIP || echo MISSING)"
  echo "worker2 VIP: $(ip -n $NS_N2 addr show lo | grep $VIP || echo MISSING)"
  echo "worker1 tunl0: $(ip -n $NS_N1 link show tunl0 2>/dev/null | head -1 || echo MISSING)"
  echo "worker2 tunl0: $(ip -n $NS_N2 link show tunl0 2>/dev/null | head -1 || echo MISSING)"
  echo "worker1 route: $(ip -n $NS_N1 route show default)"
  echo "worker2 route: $(ip -n $NS_N2 route show default)"
  echo "tunnel mtu: vi1=$(ip -n $NS_I link show vi1 | grep -o 'mtu [0-9]*') vn1i=$(ip -n $NS_N1 link show vn1i | grep -o 'mtu [0-9]*') vi2=$(ip -n $NS_I link show vi2 | grep -o 'mtu [0-9]*')"
  echo "client routes: $(ip -n $NS_C route show | tr '\n' ' | ')"
  echo "nat MASQUERADE: $(iptables -t nat -C POSTROUTING -s 10.99.0.0/16 -o "$HOST_IFACE" -j MASQUERADE 2>/dev/null && echo PRESENT || echo MISSING)"
} >> "$LAB/diag-setup.txt" 2>&1
MISSING_COUNT="$(grep -c "MISSING" "$LAB/diag-setup.txt" 2>/dev/null)"
MISSING_COUNT="${MISSING_COUNT:-0}"
note "topology verification recorded ($MISSING_COUNT MISSING items)"

log "starting daemons inside the node namespaces"
prep_node "$LAB/node-ingress"; prep_node "$LAB/node-1"; prep_node "$LAB/node-2"
launch_node_daemon $NS_I "$LAB/node-ingress"
launch_node_daemon $NS_N1 "$LAB/node-1"
launch_node_daemon $NS_N2 "$LAB/node-2"
wait_hello "ip netns exec $NS_I" "$C_GW" && ok "ingress daemon (role 1) serves HI->HELLO" || { bad "ingress daemon not ready"; annot "ingress down" "daemon did not answer HI (log): $(head -15 "$LAB/node-ingress/daemon.log" 2>/dev/null | tr '\n' ' ' | head -c 250)"; exit 1; }
wait_hello "ip netns exec $NS_N1" "${W1_DSR%%/*}" && ok "worker1 daemon (role 0) serves HI->HELLO" || { bad "worker1 daemon not ready"; annot "worker1 down" "daemon did not answer HI (log): $(head -15 "$LAB/node-1/daemon.log" 2>/dev/null | tr '\n' ' ' | head -c 250)"; exit 1; }
wait_hello "ip netns exec $NS_N2" "${W2_DSR%%/*}" && ok "worker2 daemon (role 2) serves HI->HELLO" || { bad "worker2 daemon not ready"; annot "worker2 down" "daemon did not answer HI (log): $(head -15 "$LAB/node-2/daemon.log" 2>/dev/null | tr '\n' ' ' | head -c 250)"; exit 1; }

# --- steering control (node-controlled: IPVS lives ON the ingress node) ------
ipvs_reset() { # $@ = realserver specs ("L", "W1", "W2")
  ip netns exec $NS_I ipvsadm -C 2>/dev/null
  ip netns exec $NS_I ipvsadm -A -t "$VIP:8080" -s rr 2>/dev/null || { bad "ipvsadm service add failed"; annot "ipvsadm" "virtual service add failed — see diag-setup.txt"; exit 1; }
  local spec
  for spec in "$@"; do
    case "$spec" in
      L)  ip netns exec $NS_I ipvsadm -a -t "$VIP:8080" -r "$VIP" -g -w 1 2>>"$LAB/diag-ipvsadm.txt" \
            || { bad "ipvsadm -a localnode failed"; annot "ipvsadm-a-L" "localnode realserver add failed — see diag-ipvsadm.txt"; exit 1; } ;;   # localnode = role 1 serves
      W1) ip netns exec $NS_I ipvsadm -a -t "$VIP:8080" -r "${W1_TUN%%/*}" -i -w 1 2>>"$LAB/diag-ipvsadm.txt" \
            || { bad "ipvsadm -a W1 failed"; annot "ipvsadm-a-W1" "W1 IPIP realserver add failed — see diag-ipvsadm.txt"; exit 1; } ;;
      W2) ip netns exec $NS_I ipvsadm -a -t "$VIP:8080" -r "${W2_TUN%%/*}" -i -w 1 2>>"$LAB/diag-ipvsadm.txt" \
            || { bad "ipvsadm -a W2 failed"; annot "ipvsadm-a-W2" "W2 IPIP realserver add failed — see diag-ipvsadm.txt"; exit 1; } ;;
    esac
  done
  ip netns exec $NS_I ipvsadm -Ln >> "$LAB/diag-ipvsadm.txt" 2>&1
}

apply_client_overrides
log "client connectivity probes (CLI -L + DNS + config endpoint through the NAT)"
{
  echo "=== client-ns probes ($(date -u +%FT%TZ)) ==="
  echo "--- resolv.conf (first 2 lines) ---"; head -2 /etc/resolv.conf
  echo "--- getent $SERVER_HOST (expect $VIP via the hosts override) ---"
  ip netns exec $NS_C getent hosts "$SERVER_HOST" | head -1
  echo "--- CLI -L through the NAT ---"
  timeout 45 ip netns exec $NS_C "$LAB/speedtest" -L -f json 2>&1 | head -c 1200
  echo
  echo "--- config endpoint ---"
  ip netns exec $NS_C curl -fsS -m 10 -o /dev/null -w 'config-endpoint: HTTP %{http_code} in %{time_total}s\n' https://www.speedtest.net/ 2>&1 || echo "config-endpoint: FAILED"
} > "$LAB/diag-client.txt" 2>&1 || true
if grep -q "config-endpoint: HTTP" "$LAB/diag-client.txt" 2>/dev/null; then
  ok "client ns reaches the config endpoint through the NAT"
else
  bad "client ns CANNOT reach the config endpoint (NAT/FORWARD/DNS path broken — see diag-client.txt)"
  annot "client path broken" "client ns cannot fetch https://www.speedtest.net — check diag-setup.txt and diag-client.txt in the artifact"
fi

# ---------------------------------------------------------------------------
# attempt driver: one official session per G3 combination, floors applied
# per REQUIRED role (evaluator gate floors: >= 2 hosts, >= 1MB, both
# directions). Every attempt is recorded in v53-attempts.jsonl.
# ---------------------------------------------------------------------------
EVID="$LAB/v53-attempts.jsonl"
: > "$EVID"
BASE_LOSS=""

attempt() { # $1=label  $2...=realserver specs  — uses global LAST_* + returns via globals
  local label="$1"; shift
  local mI_off m1_off m2_off i_rx0 i_tx0 w1_rx0 w1_tx0 w2_rx0 w2_tx0
  log "attempt $label: realservers=[$*]"
  ipvs_reset "$@"
  read -r i_rx0 i_tx0 <<< "$(nic_bytes $NS_I vic)"
  read -r w1_rx0 w1_tx0 <<< "$(nic_bytes $NS_N1 vn1d)"
  read -r w2_rx0 w2_tx0 <<< "$(nic_bytes $NS_N2 vn2d)"
  mI_off="$(stat -c %s "$LAB/node-ingress/metrics.jsonl" 2>/dev/null || echo 0)"
  m1_off="$(stat -c %s "$LAB/node-1/metrics.jsonl" 2>/dev/null || echo 0)"
  m2_off="$(stat -c %s "$LAB/node-2/metrics.jsonl" 2>/dev/null || echo 0)"
  run_official_cli "ip netns exec $NS_C"
  local out="$OUT_PATH" exit_code=$RUN_EXIT
  local i_dlu i_ulu w1_dlu w1_ulu w2_dlu w2_ulu
  read -r i_conns i_dl i_ul i_dlu i_ulu <<< "$(node_bytes "$LAB/node-ingress/metrics.jsonl" "$mI_off")"
  read -r w1_conns w1_dl w1_ul w1_dlu w1_ulu <<< "$(node_bytes "$LAB/node-1/metrics.jsonl" "$m1_off")"
  read -r w2_conns w2_dl w2_ul w2_dlu w2_ulu <<< "$(node_bytes "$LAB/node-2/metrics.jsonl" "$m2_off")"
  local i_rx1 i_tx1 w1_rx1 w1_tx1 w2_rx1 w2_tx1
  read -r i_rx1 i_tx1 <<< "$(nic_bytes $NS_I vic)"
  read -r w1_rx1 w1_tx1 <<< "$(nic_bytes $NS_N1 vn1d)"
  read -r w2_rx1 w2_tx1 <<< "$(nic_bytes $NS_N2 vn2d)"
  # EI-03 (V60): the official CLI emits the packet-loss figure under the
  # TOP-LEVEL key `packetLoss` (real-capture verified, e.g. v45 live
  # evidence 0.383...); the old `packetloss` spelling silently read None on
  # every run. A missing/unparseable figure stays missing — it is NEVER a
  # positive figure (loss_band_check reports NOT_VERIFIED).
  # EI-02 (V60): client-measured bytes + per-direction elapsed are now
  # recorded for the quantitative reconciliation, and the result id pins
  # THIS attempt's session identity (the EI-01 accepted-attempt binding).
  local loss persisted dlmbps ulmbps rid dlb ulb dle ule
  loss="$(cli_field "$out" "d.get('packetLoss')")"
  persisted="$(cli_field "$out" "d.get('result',{}).get('persisted')")"
  rid="$(cli_field "$out" "d.get('result',{}).get('id')")"
  dlmbps="$(cli_field "$out" "round(d.get('download',{}).get('bandwidth',0)/125000,1)")"
  ulmbps="$(cli_field "$out" "round(d.get('upload',{}).get('bandwidth',0)/125000,1)")"
  dlb="$(cli_field "$out" "d.get('download',{}).get('bytes',0)")"
  ulb="$(cli_field "$out" "d.get('upload',{}).get('bytes',0)")"
  dle="$(cli_field "$out" "round(d.get('download',{}).get('elapsed',0),3)")"
  ule="$(cli_field "$out" "round(d.get('upload',{}).get('elapsed',0),3)")"
  # ingress client-facing NIC deltas (vc): TX carries the ingress's OWN
  # serving share only (+ control); RX carries the client->VIP direction
  # (UL payload + control/loss) — the documented C-3 asymmetry.
  local i_txd=$((i_tx1 - i_tx0)) i_rxd=$((i_rx1 - i_rx0))
  local w1_txd=$((w1_tx1 - w1_tx0)) w1_rxd=$((w1_rx1 - w1_rx0))
  local w2_txd=$((w2_tx1 - w2_tx0)) w2_rxd=$((w2_rx1 - w2_rx0))
  note "attempt $label: EXIT=$exit_code dl=${dlmbps}Mbps ul=${ulmbps}Mbps loss=$loss persisted=$persisted result=$rid"
  note "  role1/ingress: conns=$i_conns dl=$(mb "$i_dl")MB ul=$(mb "$i_ul")MB vc_tx=$(mb "$i_txd")MB vc_rx=$(mb "$i_rxd")MB"
  note "  role0/worker1: conns=$w1_conns dl=$(mb "$w1_dl")MB ul=$(mb "$w1_ul")MB dsr_tx=$(mb "$w1_txd")MB dsr_rx=$(mb "$w1_rxd")MB"
  note "  role2/worker2: conns=$w2_conns dl=$(mb "$w2_dl")MB ul=$(mb "$w2_ul")MB dsr_tx=$(mb "$w2_txd")MB dsr_rx=$(mb "$w2_rxd")MB"
  python3 - "$label" "$exit_code" "$persisted" "$loss" "$dlmbps" "$ulmbps" "$rid" "$dlb" "$ulb" "$dle" "$ule" \
    "$i_conns" "$i_dl" "$i_ul" "$i_txd" "$i_rxd" "$i_dlu" "$i_ulu" \
    "$w1_conns" "$w1_dl" "$w1_ul" "$w1_txd" "$w1_rxd" "$w1_dlu" "$w1_ulu" \
    "$w2_conns" "$w2_dl" "$w2_ul" "$w2_txd" "$w2_rxd" "$w2_dlu" "$w2_ulu" "$*" >> "$EVID" <<'PY'
import json, sys
label, exit_code, persisted, loss, dlmb, ulmb, rid, dlb, ulb, dle, ule = sys.argv[1:12]
# role metric groups: 5 ints + 2 uuid-csvs (dl,ul) each — argv[12:19], [19:26], [26:33]
i = list(map(int, sys.argv[12:17])) + [sys.argv[17], sys.argv[18]]
w1 = list(map(int, sys.argv[19:24])) + [sys.argv[24], sys.argv[25]]
w2 = list(map(int, sys.argv[26:31])) + [sys.argv[31], sys.argv[32]]
specs = sys.argv[33]
def uu(s):
    return [x for x in s.split(",") if x]
print(json.dumps({
  "attempt": label, "exit": int(exit_code), "persisted": persisted,
  "loss": loss, "download_mbps": dlmb, "upload_mbps": ulmb,
  "result_id": rid, "download_bytes": int(dlb), "upload_bytes": int(ulb),
  "download_elapsed": float(dle), "upload_elapsed": float(ule),
  "realservers": specs,
  "role1_ingress": {"conns": i[0], "dl": i[1], "ul": i[2], "vc_tx": i[3], "vc_rx": i[4], "dl_uuids": uu(i[5]), "ul_uuids": uu(i[6])},
  "role0_worker1": {"conns": w1[0], "dl": w1[1], "ul": w1[2], "dsr_tx": w1[3], "dsr_rx": w1[4], "dl_uuids": uu(w1[5]), "ul_uuids": uu(w1[6])},
  "role2_worker2": {"conns": w2[0], "dl": w2[1], "ul": w2[2], "dsr_tx": w2[3], "dsr_rx": w2[4], "dl_uuids": uu(w2[5]), "ul_uuids": uu(w2[6])},
}))
PY
  LAST_LABEL="$label"; LAST_OUT="$out"; LAST_EXIT="$exit_code"; LAST_PERSISTED="$persisted"; LAST_LOSS="$loss"
  LAST_i_dl="$i_dl"; LAST_i_ul="$i_ul"; LAST_i_txd="$i_txd"; LAST_i_rxd="$i_rxd"
  LAST_w1_dl="$w1_dl"; LAST_w1_ul="$w1_ul"; LAST_w2_dl="$w2_dl"; LAST_w2_ul="$w2_ul"
  LAST_w1_txd="$w1_txd"; LAST_w2_txd="$w2_txd"
}

floor_check() { # $1=name; remaining args = pairs "ROLE:dl:ul" for required roles
  local name="$1"; shift
  local pair ok_all=1
  for pair in "$@"; do
    local role="${pair%%:*}" bytes="${pair#*:}"
    local dl="${bytes%%:*}" ul="${bytes##*:}"
    if [ "$dl" -ge 1000000 ] && [ "$ul" -ge 1000000 ]; then
      note "$name: role $role floor OK (dl=$(mb "$dl")MB ul=$(mb "$ul")MB)"
    else
      bad "$name: role $role below the evaluator floor (dl=$(mb "$dl")MB ul=$(mb "$ul")MB — need >=1MB BOTH directions)"
      ok_all=0
    fi
  done
  [ "$ok_all" = "1" ] && ok "$name: every required role qualifies as a direct host in BOTH directions"
  return 0
}

# --- V58 rr-alignment re-attempt class (disclosed, bounded) -------------------
# The IPVS rr wheel is rebuilt per attempt (deterministic from slot 0), but the
# official client's per-connection traffic pattern is not (connection
# replacement timing): a rare alignment can leave a REQUIRED role with only-DL
# or only-UL payload in one session — the V55b-disclosed C012 degenerate
# rr-split CI flake (run 52406583594 attempt 1; green attempt 2, identical
# code). Hardening = the V55b-recorded candidate: when a session exits 0 but a
# required role misses the evaluator floor, re-run the SAME combination up to
# V53_LAB_MAX_RR_RETRIES times under a SUFFIXED label. Every run (failed and
# successful) stays recorded in v53-attempts.jsonl; usage is printed in the
# summary and annotated on the check run. Floors/thresholds are NEVER changed:
# after the budget is exhausted the miss is reported exactly as before.
MAX_RR_RETRIES="${V53_LAB_MAX_RR_RETRIES:-2}"
RR_RETRIES_USED=0
RR_RETRY_TRAIL=""
# EI-01 (V60): the exact label of the ACCEPTED attempt per combination — the
# identity every downstream evidence block (loss, no-inflation, reliability
# report) MUST bind to; "" means no attempt satisfied the floors this run.
declare -A ACCEPTED_LABEL

floor_roles() { # quiet probe; args = triples ROLE DL_VAR UL_VAR; rc 0 iff all qualify
  local role dlvar ulvar dl ul
  while [ "$#" -ge 3 ]; do
    role="$1" dlvar="$2" ulvar="$3"; shift 3
    dl="${!dlvar:-0}"; ul="${!ulvar:-0}"
    if [ "$dl" -ge 1000000 ] && [ "$ul" -ge 1000000 ]; then
      note "role $role floor OK (dl=$(mb "$dl")MB ul=$(mb "$ul")MB)"
    else
      note "role $role BELOW evaluator floor (dl=$(mb "$dl")MB ul=$(mb "$ul")MB — need >=1MB BOTH directions)"
      return 1
    fi
  done
  return 0
}

attempt_floors() { # $1=base label; realserver SPECS...; "--"; floor triples ROLE DL_VAR UL_VAR (LAST_* globals)
  local base="$1"; shift
  local specs=()
  while [ "$#" -gt 0 ] && [ "$1" != "--" ]; do specs+=("$1"); shift; done
  [ "$#" -gt 0 ] && shift  # drop the separator (arg-count safe under set -u)
  local label="$base" try=0
  attempt "$label" ${specs[@]+"${specs[@]}"}
  while ! floor_roles "$@"; do
    # EI-06 (V60): the V58 rr-alignment class is defined for sessions that
    # EXITED 0 — a client failure is recorded with its exact cause and is
    # NEVER papered over with floor re-attempts (header/comment mismatch
    # fixed by honoring the documented class).
    if [ "$LAST_EXIT" != "0" ]; then
      bad "V53-$base: client exit $LAST_EXIT with a required role below the floor (failure recorded with its cause; the rr re-attempt class covers exit-0 sessions only)"
      ACCEPTED_LABEL["$base"]=""
      return 0
    fi
    if [ "${V53_LAB_MAX_RR_RETRIES:-2}" -le "$try" ]; then
      bad "V53-$base: required role below the evaluator floor after $try rr-alignment re-attempt(s) (client exit=$LAST_EXIT; per-role detail above)"
      ACCEPTED_LABEL["$base"]=""
      return 0
    fi
    try=$((try + 1))
    RR_RETRIES_USED=$((RR_RETRIES_USED + 1))
    RR_RETRY_TRAIL="$RR_RETRY_TRAIL ${base}-r$((try + 1))"
    annot "rr-alignment re-attempt" "$base floor miss with EXIT=$LAST_EXIT — V55b rr-split class; disclosed re-attempt ${base}-r$((try + 1)) (every run recorded; no threshold change)"
    log "RE-ATTEMPT $base -> ${base}-r$((try + 1)) (rr-alignment class, disclosed per Part 18)"
    label="${base}-r$((try + 1))"
    attempt "$label" ${specs[@]+"${specs[@]}"}
  done
  # EI-01 (V60): the label that ACTUALLY satisfied the floors is exported —
  # downstream evidence binds to this exact attempt identity.
  ACCEPTED_LABEL["$base"]="$label"
  if [ "$try" -gt 0 ]; then
    ok "V53-$base: every required role qualifies in BOTH directions (after $try disclosed rr-alignment re-attempt(s):${RR_RETRY_TRAIL})"
  else
    ok "V53-$base: every required role qualifies as a direct host in BOTH directions"
  fi
  return 0
}

loss_band_check() { # $1=baseline_loss $2=distributed_loss $3=label
  # EI-03 (V60): absent data is NEVER a positive claim. Both figures present
  # -> the honest band; a missing baseline figure -> NOT_VERIFIED (the
  # `b or 0.0` default that fabricated a 0%-baseline band is gone); a missing
  # distributed figure -> NOT_VERIFIED; a missing row -> NOT_VERIFIED (the
  # reader prints nothing and the caller passes ""). NOT_VERIFIED does not
  # fail the run — it is recorded as NOT verified, never as PASS.
  python3 - "$1" "$2" "${3:-combo}" <<'PY'
import sys
def f(x):
    try:
        if x is None or x == "" or x == "None" or x == "ERR":
            return None
        return float(x)
    except Exception:
        return None
b, d, label = f(sys.argv[1]), f(sys.argv[2]), sys.argv[3]
if d is None and b is None:
    print("  NOT_VERIFIED loss coherence (%s): no packet-loss figure reported in either run (recorded — never claimed)" % label); sys.exit(2)
if b is None:
    print("  NOT_VERIFIED loss coherence (%s): baseline figure missing (distributed=%s) — band undefined without a baseline; not claimed" % (label, sys.argv[2])); sys.exit(2)
if d is None:
    print("  NOT_VERIFIED loss coherence (%s): distributed figure missing (baseline=%s) — recorded, not claimed" % (label, b)); sys.exit(2)
band = max(b * 2, b + 2.0)
ok = d <= band and d <= 5.0
print("  %s loss coherence (%s): baseline=%s distributed=%s (honest band <= %.2f%%)" % ("PASS" if ok else "FAIL", label, b, d, band))
sys.exit(0 if ok else 1)
PY
}

# --- V53-PF path preflight: isolate every hop BEFORE judging the lab ---------
# (run #913 digest: P1 tunnel-daemon=PASS, P2 ipip=PASS, but the client->
# ingress hop itself FAILED with IPVS conns=0 — so the v2 preflight captures
# daemon liveness, L3 ARP/ICMP, the EXACT TCP error text, and packet counters
# on BOTH ends of the client link, stdout only so the tcpdump banner cannot
# fake a capture)
log "PREFLIGHT: isolating the client->VIP steering chain hop by hop"
ipvs_reset W1
: > "$LAB/diag-preflight.txt"
{
  echo "=== v53-PF preflight ($(date -u +%FT%TZ)) ==="
  echo "--- ipvsadm -Ln (ingress, after ipvs_reset W1) ---"
  ip netns exec $NS_I ipvsadm -Ln 2>&1
  echo "--- ss -ltn ingress ---"
  ip netns exec $NS_I ss -ltn 2>/dev/null | head -8
  echo "--- ss -ltn worker1 ---"
  ip netns exec $NS_N1 ss -ltn 2>/dev/null | head -8
  echo "--- client vc addr/route ---"
  ip -n $NS_C addr show vc 2>&1 | grep -E 'inet|state' 
  ip -n $NS_C route 2>&1
  ip -n $NS_C route get "$VIP" 2>&1
  echo "--- ingress vic addr ---"
  ip -n $NS_I addr show vic 2>&1 | grep -E 'inet|state'
} >> "$LAB/diag-preflight.txt" 2>&1
# P1: ingress->worker1 over the tunnel path (regression canary)
PF_P1="$(vip_one "ip netns exec $NS_I" "${W1_TUN%%/*}")"
# P2: dedicated IPIP tunnel pair (kernel encap/decap proof, no IPVS)
ip netns exec $NS_I ip tunnel add pfip mode ipip local "${I_W1%%/*}" remote "${W1_TUN%%/*}" 2>>"$LAB/diag-preflight.txt" || true
ip netns exec $NS_N1 ip tunnel add pfip mode ipip local "${W1_TUN%%/*}" remote "${I_W1%%/*}" 2>>"$LAB/diag-preflight.txt" || true
ip -n $NS_I addr add 10.199.0.1/30 dev pfip 2>/dev/null || true
ip -n $NS_N1 addr add 10.199.0.2/30 dev pfip 2>/dev/null || true
ip -n $NS_I link set pfip up 2>/dev/null || true
ip -n $NS_N1 link set pfip up 2>/dev/null || true
PF_P2="$(ip netns exec $NS_I ping -c1 -W2 10.199.0.2 2>&1 | tail -1 | tr '\n' ' ' | head -c 90)"
ip netns exec $NS_I ip tunnel del pfip 2>/dev/null || true
ip netns exec $NS_N1 ip tunnel del pfip 2>/dev/null || true
# P0: ingress daemon liveness + listeners
IP_PID="$(cat "$LAB/node-ingress/pid" 2>/dev/null)"
if [ -n "$IP_PID" ] && kill -0 "$IP_PID" 2>/dev/null; then PF_ALIVE=alive; else PF_ALIVE=DEAD; fi
PF_SS="$(ip netns exec $NS_I ss -ltn 2>/dev/null | grep 8080 | head -2 | awk '{print $4}' | tr '\n' ';' | head -c 100)"
PF_SELFLO="$(vip_one "ip netns exec $NS_I" "127.0.0.1")"
PF_SELFVIC="$(vip_one "ip netns exec $NS_I" "${C_GW}")"
PF_DLOG="$(tail -3 "$LAB/node-ingress/daemon.log" 2>/dev/null | tr '\n' '|' | head -c 140)"
# P3: client L3 (ARP + ICMP) toward the ingress
PF_PING="$(ip netns exec $NS_C ping -c2 -W2 "$C_GW" 2>&1 | tail -2 | tr '\n' ' ' | head -c 120)"
# P4: client TCP connect + the EXACT error text (refused vs no-route vs timeout)
PF_TCPERR="$(timeout 8 ip netns exec $NS_C bash -c "exec 3<>/dev/tcp/$C_GW/8080" 2>&1 | head -1 | tr '\n' ' ' | head -c 90)"
# P5: packet counters on BOTH ends of the client link during the probe
ip netns exec $NS_C timeout 7 tcpdump -i vc -c 4 -nn 'arp or tcp port 8080' 2>/dev/null > "$LAB/diag-pf-vc.txt" &
VC_PID=$!
ip netns exec $NS_I timeout 7 tcpdump -i vic -c 4 -nn 'arp or tcp port 8080' 2>/dev/null > "$LAB/diag-pf-vic.txt" &
VIC_PID=$!
sleep 1
PF_TCPERR2="$(timeout 8 ip netns exec $NS_C bash -c "exec 3<>/dev/tcp/$C_GW/8080" 2>&1 | head -1 | tr '\n' ' ' | head -c 90)"
sleep 4
wait "$VC_PID" 2>/dev/null || true
wait "$VIC_PID" 2>/dev/null || true
PF_VC_PKTS="$(grep -cE '^[0-9]{2}:' "$LAB/diag-pf-vc.txt" 2>/dev/null)"
PF_VIC_PKTS="$(grep -cE '^[0-9]{2}:' "$LAB/diag-pf-vic.txt" 2>/dev/null)"
PF_VC_PKTS="${PF_VC_PKTS:-0}"; PF_VIC_PKTS="${PF_VIC_PKTS:-0}"
{
  echo "=== v53-PF digests ==="
  echo "P0 daemon: $PF_ALIVE ss=[$PF_SS] self-lo=${PF_SELFLO:-FAIL} self-vic=${PF_SELFVIC:-FAIL}"
  echo "P0 daemon.log tail: ${PF_DLOG:-<empty>}"
  echo "P1 tunnel-daemon: ${PF_P1:-FAIL}"
  echo "P2 ipip-dataplane: ${PF_P2:-FAIL}"
  echo "P3 cli-ping: ${PF_PING:-FAIL}"
  echo "P4 cli-tcperr: '${PF_TCPERR}' / '${PF_TCPERR2}'"
  echo "P5 pkts during probe: vc=$PF_VC_PKTS vic=$PF_VIC_PKTS"
} >> "$LAB/diag-preflight.txt"
if [ -n "$PF_SELFVIC" ] && [ -n "$PF_P1" ] && [ -n "$PF_P2" ] \
   && [ "${PF_VC_PKTS:-0}" -gt 0 ] 2>/dev/null; then
  printf '::notice title=v53lab preflight::daemon=%s self-lo=%s self-vic=%s P1=%s P2=%s ping=%s tcperr=%s pkts vc=%s vic=%s\n' \
    "$PF_ALIVE" "$PF_SELFLO" "$PF_SELFVIC" "$PF_P1" "$PF_P2" "${PF_PING:-FAIL}" "${PF_TCPERR2:-empty}" "$PF_VC_PKTS" "$PF_VIC_PKTS"
else
  annot "preflight" "daemon=$PF_ALIVE self-lo=${PF_SELFLO:-FAIL} self-vic=${PF_SELFVIC:-FAIL} | P1=${PF_P1:-FAIL} | P2=${PF_P2:-FAIL} | ping=${PF_PING:-FAIL} | tcperr='${PF_TCPERR}' | pkts vc=$PF_VC_PKTS vic=$PF_VIC_PKTS | dlog: $PF_DLOG"
fi
if [ -n "$SUM" ]; then
  { sum ""; sum "### V53-PF preflight digest"; sum '```'; tail -7 "$LAB/diag-preflight.txt"; sum '```'; } 2>/dev/null || true
fi

# --- V53-A0 baseline: single worker via pure tunnel+DSR ----------------------
log "BASELINE: single worker (role 0) via tunnel+DSR — loss/throughput reference + DSR path proof"
wait_hello "ip netns exec $NS_C" "$VIP" && ok "baseline: VIP reachable via the ingress steering (tunnel+DSR)" || { bad "baseline: VIP unreachable through the steering"; annot "vip unreachable" "client ns cannot HI-probe $VIP 8080 — see the V53-PF preflight digest above"; exit 1; }
attempt "A0-baseline" W1
BASE_LOSS="$LAST_LOSS"
[ "$LAST_EXIT" = "0" ] && ok "V53-A0 baseline official session EXIT=0 through pure tunnel+DSR" || { bad "V53-A0 baseline session failed (exit $LAST_EXIT)"; annot "baseline failed" "exit=$LAST_EXIT err='$(tail -1 "$LAST_OUT.err" 2>/dev/null | head -c 150)'"; }
[ "$LAST_PERSISTED" = "False" ] && ok "baseline non-publishing (persisted=false)" || bad "baseline persisted=$LAST_PERSISTED"

# --- combination attempts (evaluator matrix) ---------------------------------
log "COMBINATION attempts (evaluator G3 matrix semantics; every attempt recorded)"

attempt_floors "C01" L W1 -- 0 LAST_w1_dl LAST_w1_ul 1 LAST_i_dl LAST_i_ul
[ "$LAST_EXIT" = "0" ] || bad "C01: client exit $LAST_EXIT"

attempt_floors "C12" L W2 -- 2 LAST_w2_dl LAST_w2_ul 1 LAST_i_dl LAST_i_ul
[ "$LAST_EXIT" = "0" ] || bad "C12: client exit $LAST_EXIT"

attempt_floors "C02" W1 W2 -- 0 LAST_w1_dl LAST_w1_ul 2 LAST_w2_dl LAST_w2_ul
[ "$LAST_EXIT" = "0" ] || bad "C02: client exit $LAST_EXIT"
# coordinator payload-free (evaluator row-02 semantics, server-side proof)
if [ "${LAST_i_dl:-1}" -eq 0 ] && [ "${LAST_i_ul:-1}" -eq 0 ]; then
  ok "V53-C02-coordinator: the identity host (role 1) carried ZERO measurement payload while roles 0+2 served the session"
else
  bad "V53-C02-coordinator: role 1 carried payload (dl=$LAST_i_dl ul=$LAST_i_ul) — row-02 semantics violated"
fi
# DL zero-transit (EI-05, V60): the C02 row proves the DL leg egresses the
# workers directly. The bound is now DERIVED, not a flat allowance:
#   control/transport floor (handshakes, ARP/ICMP, loss-channel surface —
#   observed <=0.5MB in green runs) + 1% of the served DL sum (transport
#   overhead scaling). Genuine DL forwarding scales WITH the served sum and
#   breaks the 1% term; the old flat 5MB + 10% allowance could hide up to a
#   tenth of the payload — the recorded claim is narrowed to what the
#   evidence establishes, and the residual is printed, not assumed zero.
python3 - "$LAST_i_txd" "$LAST_w1_dl" "$LAST_w2_dl" <<'PY' && dlt_ok=1 || dlt_ok=0
import sys
vc_tx, w1_dl, w2_dl = map(int, sys.argv[1:4])
dl_total = w1_dl + w2_dl
ctrl_floor = 3_000_000                # control/transport class (see comment)
margin = int(0.01 * dl_total)         # 1% transport-overhead term
limit = ctrl_floor + margin
ok = vc_tx <= limit
print("  %s DL zero-transit: ingress vc_tx=%.1fMB vs workers' %.1fMB DL served directly (bound %.1fMB = 3MB control floor + 1%% transport; residual %.1fMB is the control/transport class, not DL payload — DL forwarding would scale with the served sum and break the bound)" % ("PASS" if ok else "FAIL", vc_tx/1e6, dl_total/1e6, limit/1e6, vc_tx/1e6))
sys.exit(0 if ok else 1)
PY
if [ "$dlt_ok" = "1" ]; then ok "V53-DLT: DL payload egresses ONLY the serving workers (no client-bound DL payload transit on the ingress within the derived control/transport bound; evidence recorded, claim scoped to the bound)"; else bad "V53-DLT: ingress client-facing egress exceeded the derived no-DL-transit bound"; fi
note "V53-UL asymmetry (recorded, by design): ingress vc_rx=$((LAST_i_rxd/1000000))MB inbound (client->VIP direction: UL payload + control/loss); C-3 is the documented HALF-DUPLEX intermediate, never presented as the §0.7 final form"

attempt_floors "C012" L W1 W2 -- 0 LAST_w1_dl LAST_w1_ul 2 LAST_w2_dl LAST_w2_ul 1 LAST_i_dl LAST_i_ul
[ "$LAST_EXIT" = "0" ] || bad "C012: client exit $LAST_EXIT"

# --- loss coherence across the distributed attempts (EI-04: C12 covered) ---
log "loss coherence (baseline vs distributed attempts; accepted rows only)"
NV_LOSS=0
for a in C01 C12 C02 C012; do
  acc="${ACCEPTED_LABEL[$a]:-}"
  if [ -z "$acc" ]; then
    # no attempt of this combination satisfied the floors this run: the
    # loss coherence of THIS combination is honestly NOT_VERIFIED (EI-03).
    loss_band_check "" "" "$a" || true
    NV_LOSS=$((NV_LOSS + 1))
    continue
  fi
  l="$(python3 - "$EVID" "$acc" <<'PY'
import json, sys
want = sys.argv[2]
for line in open(sys.argv[1]):
    try: e = json.loads(line)
    except Exception: continue
    if e.get("attempt", "") == want:
        print(e.get("loss", ""))
        break
PY
)"
  loss_band_check "$BASE_LOSS" "$l" "$a" || fail=1
done
if [ "$NV_LOSS" -gt 0 ]; then
  note "loss coherence: $NV_LOSS combination(s) NOT_VERIFIED (no floor-passing attempt this run — recorded, never claimed)"
fi

# --- no inflation (EI-01/EI-02, V60): QUANTITATIVE reconciliation, bound to
# --- the EXACT accepted attempt identity --------------------------------------
# The check now: (a) validates the row attempt_floors actually accepted
# (ACCEPTED_LABEL — never the first matching row), (b) reconciles the
# client-MEASURED bytes against the sum of independently measured per-node
# contributions in BOTH directions using the frozen evaluator's own
# attribution tolerance semantics (sessioneval attrDL 95–110%, attrUL
# 90–115% — reused, not re-invented), and (c) fails on duplicate session
# accounting (one uuid carrying payload on two nodes = transit/inflation
# class). Missing client figures -> NOT_VERIFIED (fail-closed for the
# evidence claim), never PASS.
C012_ACC="${ACCEPTED_LABEL[C012]:-}"
python3 - "$EVID" "$C012_ACC" <<'PY' || fail=1
import json, sys
want = sys.argv[2]
if not want:
    print("  NOT_VERIFIED no-inflation (C012): no floor-passing C012 attempt this run — evidence not claimed"); sys.exit(1)
e = None
for line in open(sys.argv[1]):
    try: r = json.loads(line)
    except Exception: continue
    if r.get("attempt", "") == want:
        e = r
if e is None:
    print("  NOT_VERIFIED no-inflation: accepted row %s missing from the evidence file" % want); sys.exit(1)
roles = ("role1_ingress", "role0_worker1", "role2_worker2")
served_dl = sum(e[k]["dl"] for k in roles)
served_ul = sum(e[k]["ul"] for k in roles)
cli_dl = e.get("download_bytes", 0)
cli_ul = e.get("upload_bytes", 0)
print("  no-inflation (accepted attempt %s, result=%s):" % (want, e.get("result_id") or "n/a"))
print("    per-node served: dl=%.1fMB ul=%.1fMB (ingress=%.1f/%.1f, worker1=%.1f/%.1f, worker2=%.1f/%.1f)" % (
    served_dl/1e6, served_ul/1e6,
    e["role1_ingress"]["dl"]/1e6, e["role1_ingress"]["ul"]/1e6,
    e["role0_worker1"]["dl"]/1e6, e["role0_worker1"]["ul"]/1e6,
    e["role2_worker2"]["dl"]/1e6, e["role2_worker2"]["ul"]/1e6))
if not cli_dl and not cli_ul:
    print("  NOT_VERIFIED no-inflation: client-measured bytes absent from the session JSON (recorded, not claimed)"); sys.exit(1)
print("    client-measured: dl=%.1fMB (%.1fs) ul=%.1fMB (%.1fs)" % (cli_dl/1e6, e.get("download_elapsed", 0), cli_ul/1e6, e.get("upload_elapsed", 0)))
ok = True
# DL reconciliation is SEMANTICALLY COMPARABLE in this topology: every DL
# byte is served once, DSR-direct (ingress own share + worker shares), so
# the evaluator's attribution band applies unchanged.
if cli_dl:
    ratio = served_dl / cli_dl if cli_dl else 0
    verdict = "PASS" if 0.95 <= ratio <= 1.10 else "FAIL"
    if verdict == "FAIL": ok = False
    print("    %s DL reconciliation: served/client = %.3f (evaluator attribution band 0.95–1.10)" % (verdict, ratio))
# UL is NOT semantically comparable here: the C-3' lab counts UL PER HOP
# (client -> ingress -> tunnel -> worker is the documented half-duplex
# transit design, V55-05 — never the §0.7 production form). The multiplier
# is RECORDED as the transit evidence, never compared against the
# single-serving band and never claimed as compliant.
if cli_ul:
    ratio = served_ul / cli_ul if cli_ul else 0
    print("    RECORDED UL per-hop accounting: served/client = %.3f (the C-3\' documented UL-transit multiplier — per-hop counting by design; the production form forbids this transit, so no single-serving band is applied)" % ratio)
# session-distribution accounting, PER DIRECTION (EI-02, third-iteration
# correction taught by the live lab): the metric uuid identifies the
# SESSION, not the connection — one session's DL connections spread across
# the serving nodes is the DISTRIBUTION the C-3' lab exists to prove
# (observed live: one uuid, two nodes, served/client DL ratio ~1.0 —
# different connections, no double-counted bytes). The inflation guard is
# the byte reconciliation above; the uuid spread below is recorded as the
# distribution signature, never a FAIL by itself.
# UL — the same-session overlap across nodes is additionally the EXPECTED
# transit signature of the documented half-duplex design (V55-05).
seen_dl, seen_ul = {}, {}
for k in roles:
    for u in e[k].get("dl_uuids", []):
        seen_dl.setdefault(u, []).append(k)
    for u in e[k].get("ul_uuids", []):
        seen_ul.setdefault(u, []).append(k)
spread_dl = [u for u, ks in seen_dl.items() if len(set(ks)) > 1]
spread_ul = [u for u, ks in seen_ul.items() if len(set(ks)) > 1]
print("    RECORDED DL session distribution: %d session uuid(s); %d served on more than one node (each connection terminates on exactly one node; the DL byte reconciliation guards against double-counting)" % (len(seen_dl), len(spread_dl)))
if spread_ul:
    print("    RECORDED UL transit signature: %d of %d session uuid(s) carry UL payload on more than one node — the documented C-3' per-hop UL design (the §0.7 production form forbids it; recorded, not claimed)" % (len(spread_ul), len(seen_ul)))
else:
    print("    note: no cross-node UL uuid overlap recorded this attempt")
sys.exit(0 if ok else 1)
PY

# --- EI-06 (V60): reliability report — every attempt accounted -----------------
# Per combination: the true denominator (ALL attempt rows incl. retries),
# first-attempt exit + floor verdict, the accepted label, retries used, the
# exact failure cause of every non-accepted attempt, and the accepted
# attempt's per-role per-direction contribution. Printed untruncated (the
# 390-char annotation digest never sees this table) and into the summary.
python3 - "$EVID" ${ACCEPTED_LABEL[C01]:+"C01=${ACCEPTED_LABEL[C01]}"} ${ACCEPTED_LABEL[C12]:+"C12=${ACCEPTED_LABEL[C12]}"} ${ACCEPTED_LABEL[C02]:+"C02=${ACCEPTED_LABEL[C02]}"} ${ACCEPTED_LABEL[C012]:+"C012=${ACCEPTED_LABEL[C012]}"} <<'PY'
import json, re, sys
acc = {}
for a in sys.argv[2:]:
    k, _, v = a.partition("=")
    acc[k] = v
rows = []
for line in open(sys.argv[1]):
    if not line.strip():
        continue
    try:
        rows.append(json.loads(line))
    except Exception:
        continue
FLOOR = 1_000_000
REQ = {"C01": [("role0_worker1", "role 0"), ("role1_ingress", "role 1")],
       "C12": [("role2_worker2", "role 2"), ("role1_ingress", "role 1")],
       "C02": [("role0_worker1", "role 0"), ("role2_worker2", "role 2")],
       "C012": [("role0_worker1", "role 0"), ("role2_worker2", "role 2"), ("role1_ingress", "role 1")]}
def role_floor_misses(e, base):
    out = []
    for key, name in REQ[base]:
        if e[key]["dl"] < FLOOR or e[key]["ul"] < FLOOR:
            out.append("%s below floor (dl=%.1fMB ul=%.1fMB)" % (name, e[key]["dl"]/1e6, e[key]["ul"]/1e6))
    return out
print("  reliability report (every attempt preserved in v53-attempts.jsonl):")
for base in ("C01", "C12", "C02", "C012"):
    pat = re.compile(r"^" + base + r"(-r[0-9]+)?$")
    rs = [e for e in rows if pat.match(e.get("attempt", ""))]
    acc_label = acc.get(base, "")
    if not rs:
        print("    %s: NO ATTEMPT ROWS (denominator 0 — recorded honestly)" % base)
        continue
    first = rs[0]
    parts = ["%s: attempts=%d (denominator includes every retry)" % (base, len(rs))]
    parts.append("first_attempt: exit=%s" % first.get("exit"))
    fa_misses = role_floor_misses(first, base)
    if first.get("exit") == 0 and not fa_misses:
        parts.append("first_attempt_floor=PASS")
    elif first.get("exit") != 0:
        parts.append("first_attempt_floor=N/A(client-exit-%s)" % first.get("exit"))
    else:
        parts.append("first_attempt_floor=MISS(%s)" % "; ".join(fa_misses))
    parts.append("accepted=%s" % (acc_label or "NONE"))
    parts.append("retries=%d" % (len(rs) - 1))
    for e in rs:
        if e.get("attempt") == acc_label:
            continue
        miss = role_floor_misses(e, base)
        cause = ("client exit=%s" % e.get("exit")) if e.get("exit") != 0 else "; ".join(miss or ["floor miss"])
        print("      non-accepted %s: cause=%s" % (e.get("attempt"), cause))
    a = next((e for e in rs if e.get("attempt") == acc_label), None)
    if a is not None:
        print("      accepted %s (result=%s): ingress dl=%.1fMB ul=%.1fMB | worker1 dl=%.1fMB ul=%.1fMB | worker2 dl=%.1fMB ul=%.1fMB" % (
            acc_label, a.get("result_id") or "n/a",
            a["role1_ingress"]["dl"]/1e6, a["role1_ingress"]["ul"]/1e6,
            a["role0_worker1"]["dl"]/1e6, a["role0_worker1"]["ul"]/1e6,
            a["role2_worker2"]["dl"]/1e6, a["role2_worker2"]["ul"]/1e6))
    print("    " + ", ".join(parts))
PY
if [ -n "$SUM" ]; then
  { sum ""; sum "### V60 EI-06 reliability report"; sum "see the run log (untruncated per-combination attempt accounting)"; } 2>/dev/null || true
fi

# --- V53-RB rollback ----------------------------------------------------------
log "ROLLBACK: flush steering -> classic single-node path must still serve"
ipvs_reset W1
if wait_hello "ip netns exec $NS_C" "$VIP"; then ok "V53-RB rollback: single-node path serves HI->HELLO after re-config"; else bad "V53-RB rollback path failed"; fi

echo
echo "== V53 acceptance evidence (LAB; C-3' node-controlled steering; real-VPS pilot operator-gated) =="
[ -s "$EVID" ] && ok "every attempt recorded in v53-attempts.jsonl ($(grep -c . "$EVID") rows)" || bad "attempt evidence missing"
if [ "$RR_RETRIES_USED" -gt 0 ]; then
  sum "v53-dsr-lab: rr-alignment re-attempt class used $RR_RETRIES_USED time(s):$RR_RETRY_TRAIL (disclosed per Part 18; every run recorded; no threshold change)"
  note "V58 rr re-attempts used:$RR_RETRY_TRAIL"
else
  sum "v53-dsr-lab: rr-alignment re-attempt class not needed this run"
fi
if [ "$fail" = "0" ]; then
  echo "V53 C-3' DSR LAB: ALL CHECKS PASS (LAB labels; provider uRPF verification + real-VPS pilot remain operator-gated)"
  exit 0
fi
echo "V53 C-3' DSR LAB: FAILURES PRESENT"
exit 1
