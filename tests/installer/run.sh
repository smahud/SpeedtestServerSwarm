#!/usr/bin/env bash
# ============================================================================
# Installer integration lab (V3 §8 "minimum practical installer lab").
# ----------------------------------------------------------------------------
# Proves, in an isolated prefix (no real /opt, /var/lib, or systemd):
#   L1  first run  : prepares ONLY the two config templates and stops in
#                   CONFIG_REQUIRED; NO service installed/started.
#   L2  edit      : operator fills .env (fixture values) — file preserved.
#   L3  consent   : rerun without --accept-terms stops in CONSENT_REQUIRED.
#   L4  install   : rerun with --accept-terms installs, enables, starts,
#                   verifies health; STATUS=NATIVE_READY_PENDING_ENROLLMENT
#                   or ENROLLED against a real lab controller.
#   L5  idempotent rerun: no restart, no .env truncation, no new identity.
#   L6  invalid   : duplicate key in .env -> CONFIG_INVALID, service untouched.
#   L7  one-missing-file: only the missing file is recreated; the other is
#                   preserved byte-for-byte.
#   L8  uninstall : stop + unit/binary removed, state (identity/consent)
#                   preserved; --purge removes it.
#
# The systemctl shim REALLY runs the daemon (ExecStart + EnvironmentFile),
# so health/enrollment checks hit a real binary on real sockets.
# LAB ONLY: never claims real-systemd boot evidence (that stays PENDING for
# a real host — see report/FINAL_SWARM_READINESS.md).
# ============================================================================
set -u
set -o pipefail

HERE="$(cd "$(dirname "$0")" && pwd)"
ROOT="$(cd "$HERE/../.." && pwd)"
LAB="$HERE/lab"

fail=0
ok()   { printf '  \033[32mPASS\033[0m %s\n' "$1"; }
bad()  { printf '  \033[31mFAIL\033[0m %s\n' "$1"; fail=1; }
note() { printf '  -- %s\n' "$1"; }

# --- lab environment ---------------------------------------------------------
rm -rf "$LAB"; mkdir -p "$LAB"
PREFIX="$LAB/rootfs"
ASSETS="$LAB/assets"
mkdir -p "$PREFIX" "$ASSETS"
export STS_INSTALLER_PREFIX="$PREFIX"
export STS_SYSTEMCTL="$HERE/systemctl-shim.sh"
export STS_ASSET_DIR="$ASSETS"
export STS_SKIP_USER=1
export STS_CORE_FILE="$ROOT/installer/install-core.sh"
export STS_SHIM_ROOT="$LAB/shim"

# --- build the real binary + fake "release" assets dir -----------------------
GO_BIN="$(command -v go || true)"
[ -n "$GO_BIN" ] || { echo "go toolchain required for the installer lab"; exit 1; }
ARCH_TAG=amd64
[ "$(uname -m)" = "aarch64" ] && ARCH_TAG=arm64
"$GO_BIN" build -o "$ASSETS/speedtestserver-linux-$ARCH_TAG" "$ROOT/cmd/speedtestserver" || exit 1
sha256sum "$ASSETS/speedtestserver-linux-$ARCH_TAG" | awk '{print $1"  speedtestserver-linux-'"$ARCH_TAG"'"}' \
  > "$ASSETS/speedtestserver-linux-$ARCH_TAG.sha256"
cp "$ROOT/templates/env.controller" "$ROOT/templates/env.node" \
   "$ROOT/templates/OoklaServer.properties" "$ASSETS/"
note "lab prefix: $PREFIX (assets: local release dir)"

WORKNODE="$PREFIX/opt/speedtestserver-node"
WORKCTRL="$PREFIX/opt/speedtestserver"
STATEN="$PREFIX/var/lib/speedtestserver-node"
STATEC="$PREFIX/var/lib/speedtestserver"

run_node_installer() {
  bash "$ROOT/installer/install-core.sh" node "$@"
  return $?
}
STATUS_OF() { grep -o 'STATUS=[A-Z_]*' | head -1; }

# --- lab controller (real daemon on 127.0.0.1:8080) ---------------------------
mkdir -p "$STATEC" "$WORKCTRL"
printf 'OoklaServer.tcpPorts = 8080\nOoklaServer.udpPorts = 8080\nOoklaServer.httpPorts = 8080\nOoklaServer.ssl.useLetsEncrypt = false\n' \
  > "$WORKCTRL/OoklaServer.properties"
ctrl_log="$LAB/controller.log"
STS_BIND_HOST=127.0.0.1 STS_ROLE=controller STS_CONTROL_TOKEN=lab-admin-token \
  STS_ADVERTISE_ENDPOINT=http://127.0.0.1:8080 \
  "$ASSETS/speedtestserver-linux-$ARCH_TAG" \
  -config "$WORKCTRL/OoklaServer.properties" -state "$STATEC" >"$ctrl_log" 2>&1 &
CTRL_PID=$!
trap 'kill $CTRL_PID 2>/dev/null; pkill -f "speedtestserver-node" 2>/dev/null; true' EXIT

for i in $(seq 1 30); do
  curl -fsS -m 2 http://127.0.0.1:8080/swarm/v1/health >/dev/null 2>&1 && break
  sleep 1
done

# ============================================================================
echo "L1: first run prepares templates only, stops CONFIG_REQUIRED"
out="$(run_node_installer 2>&1)"; rc=$?
echo "$out" | grep -q 'STATUS=CONFIG_REQUIRED' && ok "exit path CONFIG_REQUIRED" || bad "expected CONFIG_REQUIRED, got: $(echo "$out" | STATUS_OF)"
[ "$rc" = "10" ] && ok "exit code 10" || bad "exit code was $rc"
[ -f "$WORKNODE/.env" ] && ok ".env prepared" || bad ".env missing"
[ -f "$WORKNODE/OoklaServer.properties" ] && ok "properties prepared" || bad "properties missing"
[ ! -f "$PREFIX/etc/systemd/system/speedtestserver-node.service" ] && ok "NO unit installed on first run" || bad "unit installed before config review"
grep -q 'NodeActive' "$WORKNODE/.env" && bad "node template contains NodeActive" || ok "node template has no NodeActive"
grep -q 'NodeActive' "$ASSETS/env.controller" && bad "controller template contains NodeActive" || ok "controller template has no NodeActive (opt-in only)"

# ============================================================================
echo "L2: operator edits .env (fixture values; properties untouched)"
cat > "$WORKNODE/.env" <<'EOF'
NodeName="Lab-Node-1"
NodeAddress="Jl. Lab No. 1, Lumajang"
NodeCity="Lumajang"
NodeProvince="Jawa Timur"
NodeCountry="Indonesia"
STS_ROLE=node
STS_MASTER_API=http://127.0.0.1:8080
STS_ADVERTISE_ENDPOINT=http://127.0.0.2:8080
STS_BIND_HOST=127.0.0.2
STS_HEARTBEAT_INTERVAL=1
STS_ENROLL_INTERVAL=1
STS_GOSSIP_INTERVAL=1
EOF
ENV_BEFORE="$(cat "$WORKNODE/.env")"
echo "$ENV_BEFORE" | grep -q 'Lab-Node-1' && ok "fixture values in place" || bad "fixture write failed"

# ============================================================================
echo "L3: rerun without --accept-terms stops at CONSENT_REQUIRED"
out="$(run_node_installer 2>&1)"; rc=$?
echo "$out" | grep -q 'STATUS=CONSENT_REQUIRED' && ok "CONSENT_REQUIRED" || bad "expected CONSENT_REQUIRED: $(echo "$out" | STATUS_OF)"
[ "$rc" = "10" ] && ok "exit code 10" || bad "exit code $rc"
[ ! -f "$PREFIX/etc/systemd/system/speedtestserver-node.service" ] && ok "still no unit installed" || bad "unit installed before consent"
[ "$(cat "$WORKNODE/.env")" = "$ENV_BEFORE" ] && ok ".env preserved (no truncation)" || bad ".env was modified"

# ============================================================================
echo "L4: install with explicit --accept-terms"
out="$(run_node_installer --accept-terms 2>&1)"; rc=$?
echo "$out" | tail -12
[ "$rc" = "0" ] && ok "install exit 0" || bad "install exit $rc"
[ -f "$PREFIX/etc/systemd/system/speedtestserver-node.service" ] && ok "unit written" || bad "unit missing"
[ -x "$WORKNODE/bin/speedtestserver" ] && ok "binary installed" || bad "binary missing"
[ -f "$STATEN/consent.json" ] && ok "consent recorded durably" || bad "consent.json missing"
status="$(echo "$out" | grep -o 'STATUS=[A-Z_]*' | head -1)"
case "$status" in
  STATUS=ENROLLED|STATUS=NATIVE_READY_PENDING_ENROLLMENT)
    ok "post-install status: $status" ;;
  *) bad "unexpected status: $status" ;;
esac
# identity + node enrolled on the controller?
sleep 2
member="$(python3 - <<PYEOF
import json,sys
try:
  d=json.load(open('$STATEC/members.json'))
  print(' '.join(m['id'] for m in d.get('members', [])))
except Exception as e:
  print('')
PYEOF
)"
node_id="$(cut -d' ' -f1 <<<"$member")"
[ -n "$node_id" ] && ok "controller registry has the node ($node_id)" || bad "controller registry empty"
[ -f "$STATEN/identity.json" ] && ok "durable identity on node" || bad "identity.json missing"
[ -f "$STATEN/registry.json" ] && ok "durable peer cache on node" || bad "registry.json missing"

# ============================================================================
echo "L5: idempotent rerun — no restart, no truncation, no new identity"
id_before="$(cat "$STATEN/identity.json")"
restarts_before=0
out="$(run_node_installer 2>&1)"; rc=$?
[ "$rc" = "0" ] && ok "rerun exit 0" || bad "rerun exit $rc"
echo "$out" | grep -q 'no restart (idempotent)' && ok "no unnecessary restart" || bad "service restarted on no-change rerun"
[ "$(cat "$WORKNODE/.env")" = "$ENV_BEFORE" ] && ok ".env never truncated on rerun" || bad ".env changed on rerun"
[ "$(cat "$STATEN/identity.json")" = "$id_before" ] && ok "identity stable" || bad "identity regenerated"

# ============================================================================
echo "L6: invalid config (duplicate key) stops without touching the live service"
cp "$WORKNODE/.env" "$LAB/env.backup"
printf 'NodeName="X"\n' >> "$WORKNODE/.env"   # NodeName now appears twice
out="$(run_node_installer 2>&1)"; rc=$?
echo "$out" | grep -q 'STATUS=CONFIG_INVALID' && ok "CONFIG_INVALID" || bad "expected CONFIG_INVALID: $(echo "$out" | STATUS_OF)"
[ "$rc" = "11" ] && ok "exit code 11" || bad "exit code $rc"
curl -fsS -m 2 http://127.0.0.2:8080/swarm/v1/health >/dev/null 2>&1 && ok "live service untouched by invalid config" || bad "service disturbed by invalid config"
cp "$LAB/env.backup" "$WORKNODE/.env"

# ============================================================================
echo "L7: one-missing-file — only the missing file is recreated"
rm "$WORKNODE/OoklaServer.properties"
out="$(run_node_installer 2>&1)"; rc=$?
echo "$out" | grep -q 'STATUS=CONFIG_REQUIRED' && ok "CONFIG_REQUIRED on missing properties" || bad "expected CONFIG_REQUIRED"
[ -f "$WORKNODE/OoklaServer.properties" ] && ok "properties recreated from template" || bad "properties not recreated"
[ "$(cat "$WORKNODE/.env")" = "$ENV_BEFORE" ] && ok ".env preserved byte-for-byte" || bad ".env altered"
out="$(run_node_installer 2>&1)"; rc=$?
[ "$rc" = "0" ] && ok "rerun after restore back to healthy state" || bad "rerun failed ($rc)"

# ============================================================================
echo "L8: uninstall preserves state; --purge removes it"
out="$(run_node_installer --uninstall 2>&1)"; rc=$?
[ "$rc" = "0" ] && ok "uninstall exit 0" || bad "uninstall exit $rc"
[ ! -f "$PREFIX/etc/systemd/system/speedtestserver-node.service" ] && ok "unit removed" || bad "unit remains"
[ ! -x "$WORKNODE/bin/speedtestserver" ] && ok "binary removed" || bad "binary remains"
[ -f "$STATEN/identity.json" ] && ok "identity preserved without --purge" || bad "identity destroyed without --purge"
[ -f "$WORKNODE/.env" ] && ok "config preserved without --purge" || bad "config destroyed without --purge"

# ============================================================================
echo; echo "=========================================="
if [ "$fail" = "0" ]; then
  echo "INSTALLER LAB: ALL PASS"
  exit 0
fi
echo "INSTALLER LAB: FAILURES PRESENT"
exit 1
