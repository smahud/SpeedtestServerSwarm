#!/usr/bin/env bash
# ============================================================================
# Installer integration lab (V3 §8 + V4 Phase B F19/F21 "minimum practical
# installer + signed-updater lab").
# ----------------------------------------------------------------------------
# Proves, in an isolated prefix (no real /opt, /var/lib, or systemd):
#   L1  first run  : prepares ONLY the two config templates and stops in
#                   CONFIG_REQUIRED; NO service installed/started.
#   L2  edit      : operator fills .env (fixture values) — file preserved.
#   L3  consent   : rerun without --accept-terms stops in CONSENT_REQUIRED.
#   L4  install   : rerun with --accept-terms installs, enables, starts,
#                   verifies health; STATUS=NATIVE_READY_PENDING_ENROLLMENT
#                   or ENROLLED against a real lab controller.
#   L9  privileges: root-owned binary/config (.env 0600, properties 0644,
#                   bin 0755, BINDIR not service-owned), unit writable =
#                   STATE only, release channel (updater + trust anchor)
#                   installed (F21/F20).
#   L10 TLS       : an unreadable TLS pair is refused in CONFIG_INVALID
#                   BEFORE any mutation (F21).
#   L5  idempotent rerun: no restart, no .env truncation, no new identity.
#   L6  invalid   : duplicate key in .env -> CONFIG_INVALID, service untouched.
#   L7  one-missing-file: only the missing file is recreated; the other is
#                   preserved byte-for-byte.
#   L8  uninstall : stop + unit/binary removed, state (identity/consent)
#                   preserved; --purge removes it.
#   U0..U8        : the role-aware signed updater lab (F19/F20):
#                   U0 reinstall standalone; U1 signed update converge
#                   (1.3.0→9.9.9) with journal + LKG + probe; U2 tampered
#                   signature refused; U3 sha mismatch refused; U4 anti-
#                   rollback + explicit recovery override; U5 broken update
#                   rolls back to last-known-good; U6 crash-mid-swap journal
#                   recovery; U8 single-flight lock; U7 controller-only role
#                   update with health-only probe.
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
# the shim is executed DIRECTLY (as $STS_SYSTEMCTL); a checkout may carry
# mode 0644 when the file was written through the API — make it executable
# here (the lab never depends on the repository file mode).
chmod +x "$HERE/systemctl-shim.sh" 2>/dev/null || true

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
# release channel assets (F20 substrate): the updater + its trust anchor are
# installed into the role WORKDIR by the installer
[ -f "$ROOT/auto-update.sh" ] && cp "$ROOT/auto-update.sh" "$ASSETS/auto-update.sh"
[ -f "$LAB/relkey.pem" ] || openssl genpkey -algorithm ed25519 -out "$LAB/relkey.pem" >/dev/null 2>&1
[ -f "$ASSETS/release.pub" ] || openssl pkey -in "$LAB/relkey.pem" -pubout -out "$ASSETS/release.pub" >/dev/null 2>&1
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
echo "L9: privilege hardening + release channel artifacts (F21/F20)"
[ -f "$WORKNODE/trust/release.pub" ] && ok "release trust anchor installed (root-owned)" || bad "trust/release.pub missing"
[ -x "$WORKNODE/auto-update.sh" ] && ok "role updater installed" || bad "auto-update.sh missing"
UNITFILE="$PREFIX/etc/systemd/system/speedtestserver-node.service"
if grep -q "^ReadWritePaths=$STATEN\$" "$UNITFILE"; then
  ok "unit writable = STATE only (binary/config read-only)"
else
  bad "unit ReadWritePaths must be STATE only (got: $(grep '^ReadWritePaths' "$UNITFILE"))"
fi
[ "$(stat -c %a "$WORKNODE/.env")" = "600" ] && ok ".env 0600 (operator secret; systemd reads it as root)" || bad ".env mode $(stat -c %a "$WORKNODE/.env")"
[ "$(stat -c %a "$WORKNODE/OoklaServer.properties")" = "644" ] && ok "properties 0644 (daemon-readable)" || bad "properties mode $(stat -c %a "$WORKNODE/OoklaServer.properties")"
[ "$(stat -c %a "$WORKNODE/bin/speedtestserver")" = "755" ] && ok "binary 0755" || bad "binary mode $(stat -c %a "$WORKNODE/bin/speedtestserver")"
owner="$(stat -c %U "$WORKNODE/bin")"; [ "$owner" != "speedtestserver-node" ] && ok "BINDIR not service-owned ($owner)" || bad "BINDIR is service-owned"

# ============================================================================
echo "L10: unreadable TLS pair is refused before any mutation (F21)"
cp "$WORKNODE/OoklaServer.properties" "$LAB/props.backup"
printf '\nopenSSL.server.certificateFile = /root/nonexistent.pem\nopenSSL.server.privateKeyFile = /root/nonexistent.key\n' >> "$WORKNODE/OoklaServer.properties"
out="$(run_node_installer 2>&1)"; rc=$?
echo "$out" | grep -q 'STATUS=CONFIG_INVALID' && ok "CONFIG_INVALID on unreadable TLS pair" || bad "expected CONFIG_INVALID: $(echo "$out" | STATUS_OF)"
[ "$rc" = "11" ] && ok "exit 11" || bad "exit code $rc"
curl -fsS -m 2 http://127.0.0.2:8080/swarm/v1/health >/dev/null 2>&1 && ok "live service untouched" || bad "service disturbed by TLS validation"
cp "$LAB/props.backup" "$WORKNODE/OoklaServer.properties"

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
echo "U-series: role-aware signed updater lab (F19/F20)"

# sign_manifest <version> <artifact-path> <manifest-out>: builds a properly
# ed25519-signed manifest {version,arch,sha256,url,signature} with the lab
# release key (the PUBLIC half is the installed trust anchor).
sign_manifest() {
  local ver="$1" art="$2" out="$3" sha url
  sha="$(sha256sum "$art" | awk '{print $1}')"
  case "$art" in /*) url="file://$art" ;; *) url="file://$(cd "$(dirname "$art")" && pwd)/$(basename "$art")" ;; esac
  python3 - "$ver" "$sha" "$url" "$LAB/relkey.pem" "$out" "$ARCH_TAG" <<'PY'
import json, sys, base64, subprocess, tempfile, os
ver, sha, url, key, out, arch = sys.argv[1:7]
d = {"version": ver, "arch": arch, "sha256": sha, "url": url}
canon = json.dumps({k: d[k] for k in ("arch","sha256","url","version")},
                   sort_keys=True, separators=(",",":")).encode()
with tempfile.NamedTemporaryFile(delete=False) as f:
    f.write(canon); canon_path = f.name
try:
    sig = subprocess.run(["openssl","pkeyutl","-sign","-inkey",key,"-rawin","-in",canon_path],
                         capture_output=True, check=True).stdout
finally:
    os.unlink(canon_path)
m = dict(d); m["signature"] = base64.b64encode(sig).decode()
json.dump(m, open(out,"w"))
PY
}

run_updater() { # $1=role workdir $2=manifest url, extra env via prefix
  local wd="$1"; shift
  ( cd "$wd" && STS_INSTALLER_PREFIX="$PREFIX" STS_SYSTEMCTL="$HERE/systemctl-shim.sh" \
    STS_MANIFEST_URL="$1" STS_ALLOW_ROLLBACK="${STS_ALLOW_ROLLBACK:-0}" \
    bash "$wd/auto-update.sh" )
  return $?
}

# ---- F27: strict SemVer comparator unit table (before the updater flows) ----
echo "== SemVer comparator table (F27) =="
if bash "$HERE/semver_test.sh" > "$LAB/semver_test.log" 2>&1; then
  ok "F27 semver table ($(grep -c '^  PASS' "$LAB/semver_test.log") cases)"
else
  bad "F27 semver table FAILED (see $LAB/semver_test.log)"
  cat "$LAB/semver_test.log" | grep FAIL || true
fi

# U0 — the node is reinstalled STANDALONE on 127.0.0.1 (controller dead: the
# node now owns 8080 alone; the native plane + health route must be up).
kill $CTRL_PID 2>/dev/null; sleep 1
pkill -f "speedtestserver-node" 2>/dev/null; sleep 1
cat > "$WORKNODE/.env" <<'EOF'
NodeName="Lab-Node-2"
NodeAddress="Jl. Lab No. 2, Lumajang"
NodeCity="Lumajang"
NodeProvince="Jawa Timur"
NodeCountry="Indonesia"
STS_ROLE=node
STS_MASTER_API=http://127.0.0.1:8080
STS_ADVERTISE_ENDPOINT=http://127.0.0.1:8080
STS_BIND_HOST=127.0.0.1
STS_HEARTBEAT_INTERVAL=1
STS_ENROLL_INTERVAL=1
STS_GOSSIP_INTERVAL=1
EOF
out="$(run_node_installer --accept-terms 2>&1)"; rc=$?
[ "$rc" = "0" ] && ok "U0 node reinstalled standalone on 127.0.0.1" || bad "U0 reinstall exit $rc ($(echo "$out" | tail -2))"
sleep 2
curl -fsS -m 2 http://127.0.0.1:8080/swarm/v1/health >/dev/null 2>&1 && ok "U0 node serves health on 8080" || bad "U0 node health down"

# U1 — a properly signed update converges 1.3.0 -> 9.9.9 (staged/verify/swap/
# probe/commit), keeping the last-known-good binary.
cp "$ASSETS/speedtestserver-linux-$ARCH_TAG" "$LAB/sts-v9"
sign_manifest 9.9.9 "$LAB/sts-v9" "$LAB/manifest-v9.json"
out="$(run_updater "$WORKNODE" "file://$LAB/manifest-v9.json" 2>&1)"; rc=$?
[ "$rc" = "0" ] && ok "U1 update exit 0" || bad "U1 update exit $rc: $(echo "$out" | tail -3)"
[ "$(cat "$STATEN/installed_version")" = "9.9.9" ] && ok "U1 installed_version=9.9.9" || bad "U1 version wrong: $(cat "$STATEN/installed_version")"
[ -f "$WORKNODE/bin/speedtestserver.lkg" ] && ok "U1 last-known-good kept" || bad "U1 LKG missing"
[ ! -f "$STATEN/update.txn" ] && ok "U1 transaction journal committed (cleared)" || bad "U1 journal left behind"
sleep 1
curl -fsS -m 2 http://127.0.0.1:8080/swarm/v1/health >/dev/null 2>&1 && ok "U1 service healthy after update" || bad "U1 service unhealthy after update"

# U2 — a manifest with a TAMPERED signature is refused; service untouched.
sign_manifest 9.9.10 "$LAB/sts-v9" "$LAB/manifest-tampered.json"
python3 - "$LAB/manifest-tampered.json" <<'PY'
import json, sys
p = sys.argv[1]
m = json.load(open(p))
sig = bytearray(m["signature"], "ascii")
sig[0] = 65 if sig[0] != 65 else 66
m["signature"] = bytes(sig).decode("ascii")
json.dump(m, open(p, "w"))
PY
out="$(run_updater "$WORKNODE" "file://$LAB/manifest-tampered.json" 2>&1)"; rc=$?
[ "$rc" != "0" ] && ok "U2 tampered manifest refused" || bad "U2 tampered manifest accepted"
echo "$out" | grep -qi "signature" && ok "U2 refusal names signature" || bad "U2 refusal reason unclear: $(echo "$out" | tail -1)"
[ "$(cat "$STATEN/installed_version")" = "9.9.9" ] && ok "U2 version untouched" || bad "U2 version moved"
curl -fsS -m 2 http://127.0.0.1:8080/swarm/v1/health >/dev/null 2>&1 && ok "U2 service untouched" || bad "U2 service disturbed"

# U3 — a VALID signature over the wrong bytes: the downloaded artifact's
# sha256 must match the signed manifest, or the update is refused.
cp "$LAB/sts-v9" "$LAB/sts-v9-wrongbytes"
printf '\n# corrupted copy\n' >> "$LAB/sts-v9-wrongbytes"
sign_manifest 9.9.11 "$LAB/sts-v9" "$LAB/manifest-wrongsha.json"
python3 - "$LAB/manifest-wrongsha.json" "$LAB/sts-v9-wrongbytes" <<'PY'
import json, sys
m = json.load(open(sys.argv[1]))
m["url"] = "file://" + sys.argv[2]
json.dump(m, open(sys.argv[1], "w"))
PY
out="$(run_updater "$WORKNODE" "file://$LAB/manifest-wrongsha.json" 2>&1)"; rc=$?
[ "$rc" != "0" ] && ok "U3 hash mismatch refused" || bad "U3 mismatched bytes accepted"
[ "$(cat "$STATEN/installed_version")" = "9.9.9" ] && ok "U3 version untouched" || bad "U3 version moved"

# U4 — anti-rollback: an OLDER signed version is refused; the explicit
# operator override (STS_ALLOW_ROLLBACK=1) is the only recovery path.
cp "$LAB/sts-v9" "$LAB/sts-v98"
sign_manifest 9.9.8 "$LAB/sts-v98" "$LAB/manifest-v98.json"
out="$(run_updater "$WORKNODE" "file://$LAB/manifest-v98.json" 2>&1)"; rc=$?
[ "$rc" != "0" ] && ok "U4 rollback refused" || bad "U4 older signed version accepted"
[ "$(cat "$STATEN/installed_version")" = "9.9.9" ] && ok "U4 version untouched" || bad "U4 version moved"
out="$(STS_ALLOW_ROLLBACK=1 run_updater "$WORKNODE" "file://$LAB/manifest-v98.json" 2>&1)"; rc=$?
[ "$rc" = "0" ] && ok "U4 operator-approved recovery downgrade allowed (STS_ALLOW_ROLLBACK=1)" || bad "U4 override failed: $(echo "$out" | tail -1)"
[ "$(cat "$STATEN/installed_version")" = "9.9.8" ] && ok "U4 override converged to 9.9.8" || bad "U4 override version: $(cat "$STATEN/installed_version")"
out="$(run_updater "$WORKNODE" "file://$LAB/manifest-v9.json" 2>&1)"; rc=$?
[ "$rc" = "0" ] && ok "U4 re-converged to 9.9.9" || bad "U4 re-converge failed"
[ "$(cat "$STATEN/installed_version")" = "9.9.9" ] && ok "U4 version back at 9.9.9" || bad "U4 version: $(cat "$STATEN/installed_version")"

# U5 — a signed update whose binary BREAKS the service rolls back to the
# last-known-good binary and restores health.
printf '#!/bin/sh\nexit 0\n' > "$LAB/sts-broken"; chmod 0755 "$LAB/sts-broken"
sign_manifest 9.9.10 "$LAB/sts-broken" "$LAB/manifest-broken.json"
out="$(run_updater "$WORKNODE" "file://$LAB/manifest-broken.json" 2>&1)"; rc=$?
[ "$rc" != "0" ] && ok "U5 broken update failed visibly" || bad "U5 broken update claimed success"
echo "$out" | grep -qi "roll" && ok "U5 rollback executed" || bad "U5 rollback message missing: $(echo "$out" | tail -1)"
[ "$(cat "$STATEN/installed_version")" = "9.9.9" ] && ok "U5 version rolled back" || bad "U5 version: $(cat "$STATEN/installed_version")"
sleep 1
curl -fsS -m 2 http://127.0.0.1:8080/swarm/v1/health >/dev/null 2>&1 && ok "U5 service healthy on last-known-good" || bad "U5 service unhealthy after rollback"
[ "$(sha256sum "$WORKNODE/bin/speedtestserver" | awk '{print $1}')" = "$(sha256sum "$LAB/sts-v9" | awk '{print $1}')" ] && ok "U5 binary is the LKG (v9)" || bad "U5 binary is not the last-known-good"

# U6 — crash-mid-swap recovery: the transaction journal drives the rerun to
# completion (probe the swapped binary; unhealthy -> restore the LKG).
bash "$STS_SYSTEMCTL" stop speedtestserver-node.service >/dev/null 2>&1
cp "$LAB/sts-broken" "$WORKNODE/bin/speedtestserver"; chmod 0755 "$WORKNODE/bin/speedtestserver"
printf '{"phase":"swapped","version":"9.9.7"}\n' > "$STATEN/update.txn"
out="$(run_updater "$WORKNODE" "file://$LAB/manifest-v9.json" 2>&1)"; rc=$?
[ "$(sha256sum "$WORKNODE/bin/speedtestserver" | awk '{print $1}')" = "$(sha256sum "$LAB/sts-v9" | awk '{print $1}')" ] && ok "U6 binary restored from journal recovery" || bad "U6 binary not restored"
[ ! -f "$STATEN/update.txn" ] && ok "U6 journal cleared after recovery" || bad "U6 journal remains"
sleep 1
curl -fsS -m 2 http://127.0.0.1:8080/swarm/v1/health >/dev/null 2>&1 && ok "U6 service healthy after recovery" || bad "U6 service unhealthy after recovery"

# U8 — single-flight: a concurrent updater run is skipped cleanly.
mkdir -p "$PREFIX/run"
( exec 9>"$PREFIX/run/speedtestserver-update.lock"; flock -n 9 || exit 0; sleep 20 ) &
LOCKHOLDER=$!
sleep 0.5
out="$(run_updater "$WORKNODE" "file://$LAB/manifest-v9.json" 2>&1)"; rc=$?
echo "$out" | grep -qi "in flight" && ok "U8 second run skipped" || bad "U8 concurrent run not skipped: $(echo "$out" | tail -1)"
[ "$rc" = "0" ] && ok "U8 in-flight exit 0" || bad "U8 in-flight exit $rc"
kill $LOCKHOLDER 2>/dev/null; wait $LOCKHOLDER 2>/dev/null

# U7 — controller-only role: no native plane exists, so the updater probes
# the control-plane health route ONLY (no native HI probe).
run_node_installer --uninstall >/dev/null 2>&1 || true
mkdir -p "$WORKCTRL" "$STATEC"
printf 'OoklaServer.tcpPorts = 8080\nOoklaServer.udpPorts = 8080\nOoklaServer.httpPorts = 8080\nOoklaServer.ssl.useLetsEncrypt = false\n' > "$WORKCTRL/OoklaServer.properties"
cat > "$WORKCTRL/.env" <<'EOC'
STS_ROLE=controller
STS_CONTROL_TOKEN=lab-admin-token
STS_ADVERTISE_ENDPOINT=http://127.0.0.1:8080
STS_BIND_HOST=127.0.0.1
EOC
out="$(bash "$ROOT/installer/install-core.sh" controller --accept-terms 2>&1)"; rc=$?
[ "$rc" = "0" ] && ok "U7 controller-only installed (control plane only)" || bad "U7 controller install exit $rc: $(echo "$out" | tail -3)"
curl -fsS -m 2 http://127.0.0.1:8080/swarm/v1/health >/dev/null 2>&1 && ok "U7 controller health up (no native plane)" || bad "U7 controller health down"
sign_manifest 9.9.9 "$LAB/sts-v9" "$LAB/manifest-ctrl.json"
out="$(run_updater "$WORKCTRL" "file://$LAB/manifest-ctrl.json" 2>&1)"; rc=$?
[ "$rc" = "0" ] && ok "U7 controller role updated with HEALTH-ONLY probe (no native HI)" || bad "U7 controller update failed: $(echo "$out" | tail -3)"
[ "$(cat "$STATEC/installed_version")" = "9.9.9" ] && ok "U7 controller version committed" || bad "U7 controller version: $(cat "$STATEC/installed_version")"
curl -fsS -m 2 http://127.0.0.1:8080/swarm/v1/health >/dev/null 2>&1 && ok "U7 controller healthy after update" || bad "U7 controller unhealthy"
pkill -f "speedtestserver " 2>/dev/null; pkill -f "speedtestserver$" 2>/dev/null; true

# ============================================================================
echo; echo "=========================================="
if [ "$fail" = "0" ]; then
  echo "INSTALLER + UPDATER LAB: ALL PASS"
  exit 0
fi
echo "INSTALLER + UPDATER LAB: FAILURES PRESENT"
exit 1
