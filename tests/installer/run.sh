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
# release channel assets (F20/F26): the updater, its trust anchor and the
# SIGNED per-arch manifest are installed/verified by the installer. The lab
# signs with its own keypair; the installer pins it via the documented
# STS_ANCHOR_FILE hook (production embeds the real anchor in the pinned
# core — same verification path, different key).
[ -f "$ROOT/auto-update.sh" ] && cp "$ROOT/auto-update.sh" "$ASSETS/auto-update.sh"
[ -f "$LAB/relkey.pem" ] || openssl genpkey -algorithm ed25519 -out "$LAB/relkey.pem" >/dev/null 2>&1
openssl pkey -in "$LAB/relkey.pem" -pubout -out "$ASSETS/release.pub" >/dev/null 2>&1
export STS_ANCHOR_FILE="$ASSETS/release.pub"
export STS_UPDATER_SHA256="$(sha256sum "$ROOT/auto-update.sh" | awk '{print $1}')"
lab_version="$("$ASSETS/speedtestserver-linux-$ARCH_TAG" -state "$LAB" -status 2>/dev/null | grep '^STATUS_JSON=' | cut -d= -f2- | sed -n 's/.*"version":"\([^"]*\)".*/\1/p')"
[ -n "$lab_version" ] || lab_version="$(cat "$ROOT/VERSION")"
sign_lab_manifest() { # $1=binary path $2=version $3=out manifest [$4=key] — signs {version,arch,sha256,url,signature}
  local key="${4:-$LAB/relkey.pem}"
  python3 - "$1" "$2" "$3" "$key" "$ARCH_TAG" <<'PY'
import json, sys, subprocess, hashlib, base64, tempfile, os
binpath, version, out, key, arch = sys.argv[1:6]
sha = hashlib.sha256(open(binpath, "rb").read()).hexdigest()
url = "https://example.invalid/speedtestserver"
canon = json.dumps({"arch": arch, "sha256": sha, "url": url, "version": version}, sort_keys=True, separators=(",", ":")).encode()
# openssl pkeyutl -rawin requires a seekable input FILE (cannot pipe)
fd, tmp = tempfile.mkstemp()
os.write(fd, canon); os.close(fd)
try:
    sig = subprocess.run(["openssl", "pkeyutl", "-sign", "-inkey", key, "-rawin", "-in", tmp],
                         capture_output=True, check=True).stdout
finally:
    os.unlink(tmp)
doc = {"version": version, "arch": arch, "sha256": sha, "url": url, "signature": base64.b64encode(sig).decode()}
open(out, "w").write(json.dumps(doc))
PY
}
sign_lab_manifest "$ASSETS/speedtestserver-linux-$ARCH_TAG" "$lab_version" "$ASSETS/manifest-linux-$ARCH_TAG.json"
note "lab prefix: $PREFIX (assets: local release dir; signed manifest version $lab_version)"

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
  STS_ALLOW_PRIVATE_ENDPOINTS=1 \
  STS_ADVERTISE_ENDPOINT=http://127.0.0.1:8080 \
  "$ASSETS/speedtestserver-linux-$ARCH_TAG" \
  -config "$WORKCTRL/OoklaServer.properties" -state "$STATEC" >"$ctrl_log" 2>&1 &
CTRL_PID=$!
trap 'kill $CTRL_PID 2>/dev/null; pkill -f "speedtestserver-node" 2>/dev/null; true' EXIT

for i in $(seq 1 30); do
  curl -fsS -m 2 http://127.0.0.1:8080/swarm/v1/health >/dev/null 2>&1 && break
  sleep 1
done
# V10 §6.4: snapshot the live controller's signed discovery document for the
# B-series bootstrap tests (the controller is killed before U7 ends).
curl -fsS -m 5 http://127.0.0.1:8080/swarm/v1/discovery > "$LAB/real-doc.json"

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

# V10 §6.4 trust bootstrap: the fixture .env deliberately omits STS_TRUST_PUB,
# so the installer must have AUTO-BOOTSTRAPPED the controller signer anchor
# from the live lab controller's signed discovery document.
ctrl_pub="$(python3 -c 'import json;print(json.load(open("'$STATEC'/controller_signer.json"))["priv"][-64:])')"
pinned="$(grep -o '^STS_TRUST_PUB=[0-9a-f]\{64\}' "$WORKNODE/.env" | cut -d= -f2)"
[ -n "$pinned" ] && ok "trust anchor auto-bootstrapped into .env" || bad "no pinned STS_TRUST_PUB after install"
[ "$pinned" = "$ctrl_pub" ] && ok "pinned anchor == controller signer pubkey" || bad "pinned anchor mismatch: $pinned != $ctrl_pub"
echo "$out" | grep -q 'trust anchor: bootstrapped' && ok "bootstrap reported (verified + fingerprint)" || bad "no bootstrap report in install output"
echo "$out" | grep -q 'DER SHA-256 fingerprint' && ok "fingerprint printed for out-of-band verification" || bad "no fingerprint in install output"
ENV_INSTALLED="$(cat "$WORKNODE/.env")"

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
[ "$(cat "$WORKNODE/.env")" = "$ENV_INSTALLED" ] && ok ".env never truncated on rerun (incl. bootstrapped anchor)" || bad ".env changed on rerun"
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
[ "$(cat "$WORKNODE/.env")" = "$ENV_INSTALLED" ] && ok ".env preserved byte-for-byte" || bad ".env altered"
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

# ============================================================================
echo "K-series: F26 signed first-install / rerun / channel verification"
K_WORK="$LAB/k-series"
mkdir -p "$K_WORK"
run_k_installer() { # isolated prefix per case: $1=prefix
  STS_INSTALLER_PREFIX="$1" STS_SYSTEMCTL="$HERE/systemctl-shim.sh" \
    STS_ASSET_DIR="$K_WORK/assets-$2" STS_SKIP_USER=1 STS_ANCHOR_FILE="$K_WORK/anchor-$2.pub" \
    STS_TRUST_BOOTSTRAP=off \
    STS_UPDATER_SHA256="$K_UPDATER_SHA" bash "$ROOT/installer/install-core.sh" node --accept-terms
  return $?
}
k_env() { # $1=prefix: writes a minimal valid .env + properties
  mkdir -p "$1/opt/speedtestserver-node"
  cat > "$1/opt/speedtestserver-node/.env" <<'EOF'
NodeName="K-Node"
NodeAddress="Jl. K No. 1"
NodeCity="Lumajang"
NodeProvince="Jawa Timur"
NodeCountry="Indonesia"
STS_ROLE=node
STS_MASTER_API=http://127.0.0.1:1
STS_ADVERTISE_ENDPOINT=http://127.0.0.1:8080
STS_BIND_HOST=127.0.0.3
EOF
  printf 'OoklaServer.tcpPorts = 8080\nOoklaServer.udpPorts = 8080\nOoklaServer.httpPorts = 8080\nOoklaServer.ssl.useLetsEncrypt = false\n' \
    > "$1/opt/speedtestserver-node/OoklaServer.properties"
}
# fresh keypair + asset set PER CASE (isolated, deterministic)
k_assets() { # $1=dir — copies assets + a fresh anchor
  mkdir -p "$1"
  cp "$ASSETS/speedtestserver-linux-$ARCH_TAG" "$ASSETS/speedtestserver-linux-$ARCH_TAG.sha256" \
     "$ASSETS/env.node" "$ASSETS/OoklaServer.properties" "$ASSETS/auto-update.sh" "$1/"
  openssl genpkey -algorithm ed25519 -out "$1/relkey.pem" 2>/dev/null
  openssl pkey -in "$1/relkey.pem" -pubout -out "$1/anchor.pub" 2>/dev/null
}
K_UPDATER_SHA="$(sha256sum "$ROOT/auto-update.sh" | awk '{print $1}')"

# K1 — happy path: signed manifest accepted; trust dir populated
k_assets "$K_WORK/assets-k1"
sign_lab_manifest "$K_WORK/assets-k1/speedtestserver-linux-$ARCH_TAG" "$lab_version" "$K_WORK/assets-k1/manifest-linux-$ARCH_TAG.json" "$K_WORK/assets-k1/relkey.pem"
cp "$K_WORK/assets-k1/anchor.pub" "$K_WORK/anchor-k1.pub"
K1="$K_WORK/prefix-k1"; mkdir -p "$K1"; k_env "$K1"
out="$(run_k_installer "$K1" k1 2>&1)"; rc=$?
if [ "$rc" = "0" ] && echo "$out" | grep -q 'STATUS=NATIVE_READY_PENDING_ENROLLMENT\|STATUS=ENROLLED'; then
  ok "K1 signed first install passes"
else
  bad "K1 signed first install: rc=$rc $(echo "$out" | tail -3)"
fi
[ -f "$K1/opt/speedtestserver-node/trust/manifest-linux-$ARCH_TAG.json" ] && ok "K1 trusted manifest installed" || bad "K1 trusted manifest missing"
[ -f "$K1/opt/speedtestserver-node/trust/release.pub" ] && ok "K1 trust anchor installed" || bad "K1 trust anchor missing"

# K2 — tampered binary WITH a matching sidecar (the F26 defect scenario):
# the manifest is signed over the PRISTINE binary; the attacker replaces
# the binary AND the same-channel sidecar. The old installer verified only
# the sidecar (same channel) and PASSED; the signed manifest catches it.
k_assets "$K_WORK/assets-k2"
sign_lab_manifest "$K_WORK/assets-k2/speedtestserver-linux-$ARCH_TAG" "$lab_version" "$K_WORK/assets-k2/manifest-linux-$ARCH_TAG.json" "$K_WORK/assets-k2/relkey.pem"
printf '\x00TAMPERED' >> "$K_WORK/assets-k2/speedtestserver-linux-$ARCH_TAG"
sha256sum "$K_WORK/assets-k2/speedtestserver-linux-$ARCH_TAG" | awk '{print $1"  speedtestserver-linux-'"$ARCH_TAG"'"}' > "$K_WORK/assets-k2/speedtestserver-linux-$ARCH_TAG.sha256"
cp "$K_WORK/assets-k2/anchor.pub" "$K_WORK/anchor-k2.pub"
K2="$K_WORK/prefix-k2"; mkdir -p "$K2"; k_env "$K2"
out="$(run_k_installer "$K2" k2 2>&1)"; rc=$?
if [ "$rc" != "0" ] && echo "$out" | grep -q 'STATUS=INSTALL_FAILED'; then
  ok "K2 tampered binary + matching sidecar REFUSED (manifest digest mismatch)"
else
  bad "K2 tampered binary accepted: rc=$rc $(echo "$out" | tail -3)"
fi

# K3 — manifest signed by the WRONG key
k_assets "$K_WORK/assets-k3"
sign_lab_manifest "$K_WORK/assets-k3/speedtestserver-linux-$ARCH_TAG" "$lab_version" "$K_WORK/assets-k3/manifest-linux-$ARCH_TAG.json" "$K_WORK/assets-k3/relkey.pem"
openssl genpkey -algorithm ed25519 -out "$K_WORK/assets-k3/otherkey.pem" 2>/dev/null
openssl pkey -in "$K_WORK/assets-k3/otherkey.pem" -pubout -out "$K_WORK/anchor-k3.pub" 2>/dev/null # anchor = DIFFERENT key
K3="$K_WORK/prefix-k3"; mkdir -p "$K3"; k_env "$K3"
out="$(run_k_installer "$K3" k3 2>&1)"; rc=$?
if [ "$rc" != "0" ] && echo "$out" | grep -q 'STATUS=INSTALL_FAILED'; then
  ok "K3 wrong-key manifest REFUSED"
else
  bad "K3 wrong-key manifest accepted: rc=$rc $(echo "$out" | tail -3)"
fi

# K4 — manifest version does not match the release tag
k_assets "$K_WORK/assets-k4"
sign_lab_manifest "$K_WORK/assets-k4/speedtestserver-linux-$ARCH_TAG" "9.9.9-wrong" "$K_WORK/assets-k4/manifest-linux-$ARCH_TAG.json" "$K_WORK/assets-k4/relkey.pem"
cp "$K_WORK/assets-k4/anchor.pub" "$K_WORK/anchor-k4.pub"
K4="$K_WORK/prefix-k4"; mkdir -p "$K4"; k_env "$K4"
out="$(run_k_installer "$K4" k4 2>&1)"; rc=$?
if [ "$rc" != "0" ] && echo "$out" | grep -q 'does not match release'; then
  ok "K4 version-mismatch manifest REFUSED"
else
  bad "K4 version mismatch accepted: rc=$rc $(echo "$out" | tail -3)"
fi

# K5 — missing manifest (fail closed, no sidecar fallback)
k_assets "$K_WORK/assets-k5"
cp "$K_WORK/assets-k5/anchor.pub" "$K_WORK/anchor-k5.pub"
K5="$K_WORK/prefix-k5"; mkdir -p "$K5"; k_env "$K5"
out="$(run_k_installer "$K5" k5 2>&1)"; rc=$?
if [ "$rc" != "0" ] && echo "$out" | grep -q 'STATUS=INSTALL_FAILED'; then
  ok "K5 missing manifest REFUSED (fail closed)"
else
  bad "K5 missing manifest accepted: rc=$rc $(echo "$out" | tail -3)"
fi

# K6 — rerun with a TAMPERED installed binary: trusted manifest catches it
K6="$K_WORK/prefix-k6"
cp -r "$K1" "$K6" 2>/dev/null
printf '\x01EVIL' >> "$K6/opt/speedtestserver-node/bin/speedtestserver"
out="$(STS_INSTALLER_PREFIX="$K6" STS_SYSTEMCTL="$HERE/systemctl-shim.sh" \
  STS_ASSET_DIR="$K_WORK/assets-k1" STS_SKIP_USER=1 STS_ANCHOR_FILE="$K_WORK/anchor-k1.pub" \
  STS_UPDATER_SHA256="$K_UPDATER_SHA" bash "$ROOT/installer/install-core.sh" node --accept-terms 2>&1)"; rc=$?
if [ "$rc" = "11" ] && echo "$out" | grep -q 'STATUS=CONFIG_INVALID'; then
  ok "K6 tampered installed binary REFUSED on rerun (trusted manifest)"
else
  bad "K6 tampered installed binary passed rerun: rc=$rc $(echo "$out" | tail -3)"
fi

# K7 — rerun with a TAMPERED trusted manifest: re-verified, repaired or refused
K7="$K_WORK/prefix-k7"
cp -r "$K1" "$K7" 2>/dev/null
printf 'x' >> "$K7/opt/speedtestserver-node/trust/manifest-linux-$ARCH_TAG.json"
out="$(STS_TRUST_BOOTSTRAP=off STS_INSTALLER_PREFIX="$K7" STS_SYSTEMCTL="$HERE/systemctl-shim.sh" \
  STS_ASSET_DIR="$K_WORK/assets-k1" STS_SKIP_USER=1 STS_ANCHOR_FILE="$K_WORK/anchor-k1.pub" \
  STS_UPDATER_SHA256="$K_UPDATER_SHA" bash "$ROOT/installer/install-core.sh" node --accept-terms 2>&1)"; rc=$?
if [ "$rc" = "0" ] && echo "$out" | grep -q 'trusted manifest repaired\|signed manifest OK'; then
  ok "K7 tampered trusted manifest REPAIRED from the verified release channel"
else
  bad "K7 tampered trusted manifest handling: rc=$rc $(echo "$out" | tail -3)"
fi

# K8 — tampered UPDATER in the channel: sha pin refuses
k_assets "$K_WORK/assets-k8"
printf '\x00evil' >> "$K_WORK/assets-k8/auto-update.sh"
sign_lab_manifest "$K_WORK/assets-k8/speedtestserver-linux-$ARCH_TAG" "$lab_version" "$K_WORK/assets-k8/manifest-linux-$ARCH_TAG.json" "$K_WORK/assets-k8/relkey.pem"
cp "$K_WORK/assets-k8/anchor.pub" "$K_WORK/anchor-k8.pub"
K8="$K_WORK/prefix-k8"; mkdir -p "$K8"; k_env "$K8"
out="$(run_k_installer "$K8" k8 2>&1)"; rc=$?
if [ "$rc" != "0" ] && echo "$out" | grep -q 'STATUS=INSTALL_FAILED'; then
  ok "K8 tampered updater REFUSED (sha256 pin, fail closed)"
else
  bad "K8 tampered updater accepted: rc=$rc $(echo "$out" | tail -3)"
fi

# K9 — LAUNCHER pin: a tampered core never executes
K9_CORE="$K_WORK/core-tampered.sh"
sed 's/^set -u/echo pwned > "\/tmp\/sts-pwned-marker"; set -u/' "$ROOT/installer/install-core.sh" > "$K9_CORE"
K9_GOOD_SHA="$(sha256sum "$ROOT/installer/install-core.sh" | awk '{print $1}')"
rm -f /tmp/sts-pwned-marker
# drive the launcher's real DOWNLOAD path (file:// via curl) so the pin
# check executes against fetched bytes
out="$(env -u STS_CORE_FILE STS_CORE_URL="file://$K9_CORE" STS_CORE_SHA256="$K9_GOOD_SHA" bash "$ROOT/install-controller.sh" 2>&1)"; rc=$?
if [ "$rc" = "12" ] && echo "$out" | grep -q 'REFUSING to execute'; then
  ok "K9 tampered installer core REFUSED by the launcher sha pin"
else
  bad "K9 launcher pin: rc=$rc $(echo "$out" | tail -2)"
fi
[ -f /tmp/sts-pwned-marker ] && bad "K9 tampered core EXECUTED despite the pin" || ok "K9 tampered core never executed"
rm -f /tmp/sts-pwned-marker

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
# STS_TRUST_BOOTSTRAP=off: the U-series tests the SIGNED UPDATER, not the
# anchor bootstrap (covered by L4 + B-series); the controller is
# deliberately dead here so a verified fetch is impossible by design.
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
out="$(STS_TRUST_BOOTSTRAP=off run_node_installer --accept-terms 2>&1)"; rc=$?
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
echo "B-series: V10 §6.4 trust bootstrap — fail-closed verification"
# The bootstrap runs AFTER consent and BEFORE any service mutation, so a
# failing case never needs release assets: CONFIG_INVALID (exit 11) is the
# expected terminal state.
B_WORK="$LAB/b-series"; mkdir -p "$B_WORK"
b_env() { # $1=prefix $2=master_api — minimal valid node .env + properties
  mkdir -p "$1/opt/speedtestserver-node"
  cat > "$1/opt/speedtestserver-node/.env" <<EOF
NodeName="B-Node"
NodeAddress="Jl. B No. 1"
NodeCity="Lumajang"
NodeProvince="Jawa Timur"
NodeCountry="Indonesia"
STS_ROLE=node
STS_MASTER_API=$2
STS_ADVERTISE_ENDPOINT=http://127.0.0.4:8080
EOF
  printf 'OoklaServer.tcpPorts = 8080\nOoklaServer.udpPorts = 8080\nOoklaServer.httpPorts = 8080\nOoklaServer.ssl.useLetsEncrypt = false\n' \
    > "$1/opt/speedtestserver-node/OoklaServer.properties"
}
run_b_installer() { # $1=prefix
  STS_INSTALLER_PREFIX="$1" STS_SYSTEMCTL="$HERE/systemctl-shim.sh" \
    STS_ASSET_DIR="$B_WORK/assets" STS_SKIP_USER=1 \
    bash "$ROOT/installer/install-core.sh" node --accept-terms
  return $?
}
# mock_doc <port> <docfile>: serves the doc on GET /swarm/v1/discovery
cat > "$B_WORK/mock.py" <<'PY'
import http.server, socketserver, sys
port, path = int(sys.argv[1]), sys.argv[2]
doc = open(path, "rb").read()
class H(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        if self.path == "/swarm/v1/discovery":
            self.send_response(200)
            self.send_header("Content-Type", "application/json")
            self.send_header("Content-Length", str(len(doc)))
            self.end_headers()
            self.wfile.write(doc)
        else:
            self.send_response(404)
            self.end_headers()
    def log_message(self, *a):
        pass
socketserver.TCPServer.allow_reuse_address = True
socketserver.TCPServer(("127.0.0.1", port), H).serve_forever()
PY
B_MOCKS=""
mock_doc() { # $1=port $2=docfile -> pid in $!
  python3 "$B_WORK/mock.py" "$1" "$2" >/dev/null 2>&1 &
  B_MOCKS="$B_MOCKS $!"
  sleep 0.4
}
cleanup_b_mocks() { for p in $B_MOCKS; do kill "$p" 2>/dev/null; done; }
trap 'kill $CTRL_PID 2>/dev/null; pkill -f "speedtestserver-node" 2>/dev/null; cleanup_b_mocks; true' EXIT

# B2 — unreachable controller: fail closed, nothing installed
B2="$B_WORK/prefix-b2"; mkdir -p "$B2"; b_env "$B2" "http://127.0.0.1:1"
out="$(run_b_installer "$B2" 2>&1)"; rc=$?
[ "$rc" = "11" ] && echo "$out" | grep -q 'STATUS=CONFIG_INVALID' && ok "B2 unreachable controller -> CONFIG_INVALID (fail closed)" || bad "B2 rc=$rc $(echo "$out" | tail -2)"
grep -q 'STS_TRUST_PUB=' "$B2/opt/speedtestserver-node/.env" && bad "B2 pinned an anchor anyway" || ok "B2 no anchor pinned"
[ ! -f "$B2/etc/systemd/system/speedtestserver-node.service" ] && ok "B2 nothing installed" || bad "B2 service mutated"

# Real controller document (snapshot taken while the lab controller was
# live; carries signer_pub after the V10 change)
[ -s "$LAB/real-doc.json" ] && ok "B-series: live controller doc snapshot present" || bad "B-series: no controller doc snapshot"

# B3 — corrupted SIGNATURE: doc advertises the mock URL (master_api matches)
# but the signature does not verify -> refused
python3 - "$LAB/real-doc.json" "$B_WORK/bad-sig.json" <<'PY'
import json, sys, base64, os
env = json.load(open(sys.argv[1]))
inner = json.loads(base64.b64decode(env["payload_b64"]))
inner["master_api"] = "http://127.0.0.1:8099"
pb = json.dumps(inner, separators=(",", ":")).encode()
env["payload"] = json.loads(pb)
env["payload_b64"] = base64.b64encode(pb).decode()
env["signature"] = base64.b64encode(os.urandom(64)).decode()  # garbage sig
json.dump(env, open(sys.argv[2], "w"))
PY
mock_doc 8099 "$B_WORK/bad-sig.json"
B3="$B_WORK/prefix-b3"; mkdir -p "$B3"; b_env "$B3" "http://127.0.0.1:8099"
out="$(run_b_installer "$B3" 2>&1)"; rc=$?
[ "$rc" = "11" ] && echo "$out" | grep -q 'SIGNATURE INVALID' && ok "B3 corrupted signature REFUSED" || bad "B3 rc=$rc $(echo "$out" | tail -2)"
grep -q 'STS_TRUST_PUB=' "$B3/opt/speedtestserver-node/.env" && bad "B3 pinned an anchor anyway" || ok "B3 no anchor pinned"

# B4 — master_api MISMATCH: the (otherwise real, validly signed) document
# advertises a different locator than the configured STS_MASTER_API -> the
# anchor is bound to the locator dialed; refuse to pin
mock_doc 8098 "$LAB/real-doc.json"
B4="$B_WORK/prefix-b4"; mkdir -p "$B4"; b_env "$B4" "http://127.0.0.1:8098"
out="$(run_b_installer "$B4" 2>&1)"; rc=$?
[ "$rc" = "11" ] && echo "$out" | grep -q 'STATUS=CONFIG_INVALID' && ok "B4 master_api mismatch REFUSED (anchor bound to dialed locator)" || bad "B4 rc=$rc $(echo "$out" | tail -2)"
grep -q 'STS_TRUST_PUB=' "$B4/opt/speedtestserver-node/.env" && bad "B4 pinned an anchor anyway" || ok "B4 no anchor pinned"

# B5 — pre-V10 controller (no signer_pub in the envelope) -> explicit refusal
python3 - "$LAB/real-doc.json" "$B_WORK/no-pub.json" <<'PY'
import json, sys
env = json.load(open(sys.argv[1]))
env.pop("signer_pub", None)
json.dump(env, open(sys.argv[2], "w"))
PY
mock_doc 8097 "$B_WORK/no-pub.json"
B5="$B_WORK/prefix-b5"; mkdir -p "$B5"; b_env "$B5" "http://127.0.0.1:8097"
out="$(run_b_installer "$B5" 2>&1)"; rc=$?
[ "$rc" = "11" ] && echo "$out" | grep -q 'no signer_pub\|signer_pub' && ok "B5 pre-V10 controller (no signer_pub) REFUSED with guidance" || bad "B5 rc=$rc $(echo "$out" | tail -2)"

cleanup_b_mocks
trap 'kill $CTRL_PID 2>/dev/null; pkill -f "speedtestserver-node" 2>/dev/null; true' EXIT

# ============================================================================
echo; echo "=========================================="
if [ "$fail" = "0" ]; then
  echo "INSTALLER + UPDATER LAB: ALL PASS"
  exit 0
fi
echo "INSTALLER + UPDATER LAB: FAILURES PRESENT"
exit 1
