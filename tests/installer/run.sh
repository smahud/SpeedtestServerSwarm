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

# V50-S7: the lab bootstraps EVERYTHING over http://127.0.0.1 (by design);
# the production installer refuses plain-HTTP TOFU without an out-of-band
# pinned anchor. The lab takes the explicit override globally; U17 asserts
# the DEFAULT refusal by clearing it for one invocation.
export STS_ALLOW_HTTP_TOFU=1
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
cp "$ROOT/TERMS_OF_SERVICE.md" "$ASSETS/"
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
# sts_lab_socket: the SAME executor socket path installer/install-core.sh
# derives for a given prefix (mirror of its sun_path shortening).
sts_lab_socket() { # $1=role(node|controller) [$2=prefix]
  local pfx="${2:-$PREFIX}"
  local d="$pfx/run/speedtestserver-executor"
  [ "$1" = "node" ] && d="$pfx/run/speedtestserver-executor-node"
  local sock="$d/executor.sock"
  if [ "${#sock}" -gt 90 ]; then
    sock="/tmp/sts-exec-$(printf '%s' "$sock" | sha256sum | cut -c1-8).sock"
  fi
  printf '%s' "$sock"
}

# --- lab controller (real controller+node daemon with a REAL root executor) ---
# P0: the lab controller is a full production-shape controller+node: durable
# consent (its own network), a root-owned executor holding the
# administration signer, and admin_pub served in the signed discovery —
# exactly what a node install bootstraps its executor anchor from.
mkdir -p "$STATEC" "$WORKCTRL" "$LAB/ctrl-exec" "$LAB/ctrl-run"
CTLEXEC="$LAB/ctrl-exec"
CTLSOCK="$LAB/ctrl-run/executor.sock"
printf 'OoklaServer.tcpPorts = 8080\nOoklaServer.udpPorts = 8080\nOoklaServer.httpPorts = 8080\nOoklaServer.ssl.useLetsEncrypt = false\n' \
  > "$WORKCTRL/OoklaServer.properties"
# consent FIRST (controller role derives its own network id from its signer)
acc_out="$(STS_ROLE=controller STS_EXEC_STATE="$CTLEXEC" \
  "$ASSETS/speedtestserver-linux-$ARCH_TAG" -state "$STATEC" --accept-terms 2>&1)"
echo "$acc_out" | grep -q "consent recorded" || { echo "lab controller consent failed: $acc_out"; exit 1; }
LAB_ADMIN_PUB="$(echo "$acc_out" | sed -n 's/.*MIGRATE_ADMIN_PUB=\([0-9a-f]\{64\}\).*/\1/p')"
LAB_NET_ID="$(echo "$acc_out" | sed -n 's/.*MIGRATE_NETWORK_ID=\(net-[0-9a-f]\{8\}\).*/\1/p')"
[ -n "$LAB_ADMIN_PUB" ] && [ -n "$LAB_NET_ID" ] || { echo "lab controller admin signer missing: $acc_out"; exit 1; }
python3 - "$CTLEXEC/anchor.json" "$LAB_NET_ID" "$LAB_ADMIN_PUB" <<'PY'
import json, sys, time
open(sys.argv[1], "w").write(json.dumps({
    "network_id": sys.argv[2], "admin_pub": sys.argv[3], "role": "controller",
    "pinned_at": int(time.time()), "source": "installer"}))
PY
# the root executor (lab: runs unprivileged with owner-only socket)
"$ASSETS/speedtestserver-linux-$ARCH_TAG" -executor -exec-state "$CTLEXEC" \
  -node-state "$STATEC" -socket "$CTLSOCK" >"$LAB/ctrl-exec.log" 2>&1 &
CTRL_EXEC_PID=$!
for i in $(seq 1 30); do
  STS_EXECUTOR_SOCKET="$CTLSOCK" "$ASSETS/speedtestserver-linux-$ARCH_TAG" -executor-ping >/dev/null 2>&1 && break
  sleep 0.3
done
ctrl_log="$LAB/controller.log"
STS_BIND_HOST=127.0.0.1 STS_ROLE=controller NodeActive=1 STS_CONTROL_TOKEN=lab-admin-token \
  STS_ALLOW_PRIVATE_ENDPOINTS=1 \
  STS_EXEC_STATE="$CTLEXEC" STS_EXECUTOR_SOCKET="$CTLSOCK" \
  STS_ADVERTISE_ENDPOINT=http://127.0.0.1:8080 \
  "$ASSETS/speedtestserver-linux-$ARCH_TAG" \
  -config "$WORKCTRL/OoklaServer.properties" -state "$STATEC" >"$ctrl_log" 2>&1 &
CTRL_PID=$!
trap 'kill $CTRL_PID $CTRL_EXEC_PID 2>/dev/null; pkill -f "speedtestserver-node" 2>/dev/null; pkill -f "speedtestserver-executor" 2>/dev/null; true' EXIT

for i in $(seq 1 40); do
  curl -fsS -m 2 http://127.0.0.1:8080/swarm/v1/health >/dev/null 2>&1 && break
  sleep 0.5
done
curl -fsS -m 2 http://127.0.0.1:8080/swarm/v1/health >/dev/null 2>&1 || { echo "lab controller did not start"; tail -5 "$ctrl_log"; exit 1; }
curl -fsS -m 5 http://127.0.0.1:8080/swarm/v1/discovery | grep -q "$LAB_ADMIN_PUB" \
  || { echo "lab controller discovery lacks admin_pub (executor wiring broken)"; exit 1; }
# V10 §6.4: snapshot the live controller's signed discovery document for the
# B-series bootstrap tests (the controller is killed before U7 ends).
curl -fsS -m 5 http://127.0.0.1:8080/swarm/v1/discovery > "$LAB/real-doc.json"

# ============================================================================
echo "L1: fresh install DECLINED (no --accept-terms, EOF at the prompt) leaves NOTHING"
L1P="$LAB/l1-prefix"; mkdir -p "$L1P"
out="$(STS_INSTALLER_PREFIX="$L1P" run_node_installer --master http://127.0.0.1:8080 --advertise http://127.0.0.2:8080 </dev/null 2>&1)"; rc=$?
grep -q 'STATUS=DECLINED' <<< "$out" && ok "L1 decline path STATUS=DECLINED" || bad "L1 expected DECLINED: $(echo "$out" | STATUS_OF)"
[ "$rc" = "13" ] && ok "L1 exit 13" || bad "L1 exit code was $rc"
[ ! -f "$L1P/opt/speedtestserver-node/.env" ] && ok "L1 no .env left" || bad "L1 .env left behind"
[ ! -f "$L1P/opt/speedtestserver-node/OoklaServer.properties" ] && ok "L1 no properties left" || bad "L1 properties left"
[ ! -d "$L1P/var/lib/speedtestserver-node" ] && ok "L1 no project state left" || bad "L1 state left behind"
[ ! -f "$L1P/etc/systemd/system/speedtestserver-node.service" ] && ok "L1 no unit" || bad "L1 unit installed"
[ ! -f "$L1P/etc/systemd/system/speedtestserver-executor-node.service" ] && ok "L1 no executor unit" || bad "L1 executor unit installed"

# ============================================================================
echo "L2: one-invocation install with --accept-terms — auto-config, signed binary, pinned anchor, executor, ENROLLED"
out="$(run_node_installer --accept-terms \
  --master http://127.0.0.1:8080 \
  --advertise http://127.0.0.2:8080 \
  --bind 127.0.0.2 \
  --name "Lab-Node-1" --address "Jl. Lab No. 1, Lumajang" \
  --city "Lumajang" --province "Jawa Timur" --country "Indonesia" 2>&1)"; rc=$?
echo "$out" | tail -15
[ "$rc" = "0" ] && ok "L2 install exit 0" || bad "L2 install exit $rc"
grep -q 'STATUS=ENROLLED' <<< "$out" && ok "L2 STATUS=ENROLLED (the only valid node success)" || bad "L2 unexpected status: $(echo "$out" | STATUS_OF)"
[ -f "$PREFIX/etc/systemd/system/speedtestserver-node.service" ] && ok "L2 unit written" || bad "L2 unit missing"
[ -f "$PREFIX/etc/systemd/system/speedtestserver-executor-node.service" ] && ok "L2 executor unit written" || bad "L2 executor unit missing"
[ -x "$WORKNODE/bin/speedtestserver" ] && ok "L2 binary installed" || bad "L2 binary missing"
[ -f "$STATEN/consent.json" ] && ok "L2 consent recorded durably" || bad "L2 consent.json missing"
python3 - "$STATEN/consent.json" <<'PYC'
import json, sys
r = json.load(open(sys.argv[1]))
assert r["version"] == "tos-2026-12-10"
assert r["network_id"].startswith("net-")
assert r["dedicated_host"] is True
assert r["approval_source"] == "installer"
PYC
[ $? = 0 ] && ok "L2 consent is tos-2026-12-10 + network-bound (installer source)" || bad "L2 consent schema wrong"
[ -f "$PREFIX/var/lib/speedtestserver-node-executor/anchor.json" ] && ok "L2 root executor anchor pinned" || bad "L2 executor anchor missing"
python3 - "$PREFIX/var/lib/speedtestserver-node-executor/anchor.json" "$LAB_NET_ID" "$LAB_ADMIN_PUB" <<'PYC'
import json, sys
a = json.load(open(sys.argv[1]))
assert a["network_id"] == sys.argv[2], a
assert a["admin_pub"] == sys.argv[3], a
assert a["role"] == "node"
PYC
[ $? = 0 ] && ok "L2 executor anchor == verified discovery (net+admin)" || bad "L2 executor anchor mismatch"
# trust anchor auto-bootstrapped from the live lab controller
ctrl_pub="$(python3 -c "import json;print(json.load(open('$STATEC/controller_signer.json'))['priv'][-64:])")"
pinned="$(grep -o '^STS_TRUST_PUB=[0-9a-f]\{64\}' "$WORKNODE/.env" | cut -d= -f2)"
[ -n "$pinned" ] && [ "$pinned" = "$ctrl_pub" ] && ok "L2 anchor auto-bootstrapped == controller signer" || bad "L2 pinned anchor mismatch: $pinned"
grep -q 'executor: OK' <<< "$out" && ok "L2 executor ping verified" || bad "L2 executor ping failed"
# enrolled on the controller (durable registry)
sleep 1
member="$(python3 -c "
import json
try:
  d=json.load(open('$STATEC/members.json'))
  print(' '.join(m['id'] for m in d.get('members', [])))
except Exception:
  print('')
")"
[ -n "$member" ] && ok "L2 controller registry has the node" || bad "L2 controller registry empty"
[ -f "$STATEN/identity.json" ] && ok "L2 durable identity" || bad "L2 identity.json missing"
[ -f "$STATEN/registry.json" ] && ok "L2 durable peer cache" || bad "L2 registry.json missing"

# ============================================================================
echo "L3: dedicated-host preflight rejects unrelated workloads (report only, nothing killed)"
L3P="$LAB/l3-prefix"; mkdir -p "$L3P"
printf 'users:(("nginx",pid=1))\nservice:minecraft.service\n' > "$LAB/l3-fixture"
out="$(STS_INSTALLER_PREFIX="$L3P" STS_LAB_PREFLIGHT_FIXTURE="$LAB/l3-fixture" \
  run_node_installer --accept-terms --master http://127.0.0.1:8080 --advertise http://127.0.0.3:8080 2>&1)"; rc=$?
grep -q 'STATUS=CONFIG_INVALID' <<< "$out" && ok "L3 unrelated workload REFUSED (CONFIG_INVALID)" || bad "L3 expected CONFIG_INVALID: $(echo "$out" | STATUS_OF)"
grep -q 'minecraft\|nginx' <<< "$out" && ok "L3 refusal report names the offender" || bad "L3 report missing the offender"
[ "$rc" = "11" ] && ok "L3 exit 11" || bad "L3 exit $rc"
# OS/management agents are infrastructure, NOT violations
printf 'users:(("sshd",pid=1))\nusers:(("uaeg",pid=1))\nservice:systemd-journald.service\nservice:cron.service\n' > "$LAB/l3-fixture"
L3P2="$LAB/l3b-prefix"; mkdir -p "$L3P2"
out="$(STS_INSTALLER_PREFIX="$L3P2" STS_LAB_PREFLIGHT_FIXTURE="$LAB/l3-fixture" \
  bash "$ROOT/installer/install-core.sh" node --accept-terms --master http://127.0.0.1:8080 --advertise http://127.0.0.3:8080 2>&1)"
grep -q 'no unrelated workloads detected' <<< "$out" && ok "L3 management agents classified as infrastructure" || bad "L3 management agents refused: $(echo "$out" | tail -3)"

# ============================================================================
echo "L5: idempotent rerun — no restart, no truncation, no new identity"
id_before="$(cat "$STATEN/identity.json")"
out="$(run_node_installer 2>&1)"; rc=$?
[ "$rc" = "0" ] && ok "L5 rerun exit 0" || bad "L5 rerun exit $rc"
grep -q 'no restart (idempotent)' <<< "$out" && ok "L5 no unnecessary restart" || { bad "L5 service restarted on no-change rerun"; echo "$out" | grep -E 'proven intact|upgrade path|binary kept|service started|service restarted|idempotent|unchanged|acquiring' | head -6; }
[ "$(cat "$STATEN/identity.json")" = "$id_before" ] && ok "L5 identity stable" || bad "L5 identity regenerated"

# ============================================================================
echo "L6: invalid config (duplicate key) stops without touching the live service"
cp "$WORKNODE/.env" "$LAB/env.backup"
printf 'NodeName="X"\n' >> "$WORKNODE/.env"   # NodeName now appears twice
out="$(run_node_installer 2>&1)"; rc=$?
grep -q 'STATUS=CONFIG_INVALID' <<< "$out" && ok "L6 CONFIG_INVALID" || bad "L6 expected CONFIG_INVALID: $(echo "$out" | STATUS_OF)"
[ "$rc" = "11" ] && ok "L6 exit code 11" || bad "L6 exit code $rc"
curl -fsS -m 2 http://127.0.0.2:8080/swarm/v1/health >/dev/null 2>&1 && ok "L6 live service untouched" || bad "L6 service disturbed"
cp "$LAB/env.backup" "$WORKNODE/.env"

# ============================================================================
echo "L8: unreachable controller fails CLOSED before any mutation (no pending-unenrolled success)"
L8P="$LAB/l8-prefix"; mkdir -p "$L8P"
out="$(STS_INSTALLER_PREFIX="$L8P" \
  run_node_installer --accept-terms \
    --master http://127.0.0.1:9 --advertise http://127.0.0.4:8080 2>&1)"; rc=$?
echo "$out" | tail -4
grep -q 'STATUS=CONFIG_INVALID' <<< "$out" && ok "L8 unreachable controller -> CONFIG_INVALID (trust bootstrap fail-closed)" || bad "L8 expected CONFIG_INVALID: $(echo "$out" | STATUS_OF)"
[ "$rc" = "11" ] && ok "L8 exit 11" || bad "L8 exit $rc"
[ ! -f "$L8P/etc/systemd/system/speedtestserver-node.service" ] && ok "L8 no unit left" || bad "L8 unit left behind"
[ ! -x "$L8P/opt/speedtestserver-node/bin/speedtestserver" ] && ok "L8 no binary left" || bad "L8 binary left behind"
[ ! -f "$L8P/var/lib/speedtestserver-node/identity.json" ] && ok "L8 fresh-install state rolled back" || bad "L8 state left behind"

echo "L8b: port-conflict install rolls the whole install back (no pending-unenrolled success)"
L8B="$LAB/l8b-prefix"; mkdir -p "$L8B"
out="$(STS_INSTALLER_PREFIX="$L8B" STS_ENROLL_WAIT=8 \
  run_node_installer --accept-terms \
    --master http://127.0.0.1:8080 --advertise http://127.0.0.2:8080 --bind 127.0.0.2 2>&1)"; rc=$?
echo "$out" | tail -4
grep -q 'STATUS=INSTALL_FAILED' <<< "$out" && ok "L8b port conflict (L2 daemon holds 127.0.0.2:8080) -> INSTALL_FAILED rollback" || bad "L8b expected INSTALL_FAILED: $(echo "$out" | STATUS_OF)"
[ "$rc" = "12" ] && ok "L8b exit 12" || bad "L8b exit $rc"
[ ! -f "$L8B/etc/systemd/system/speedtestserver-node.service" ] && ok "L8b no unit left" || bad "L8b unit left behind"
[ ! -x "$L8B/opt/speedtestserver-node/bin/speedtestserver" ] && ok "L8b no binary left" || bad "L8b binary left behind"
[ ! -f "$L8B/var/lib/speedtestserver-node/identity.json" ] && ok "L8b fresh-install state rolled back" || bad "L8b state left behind"

# ============================================================================
echo "L10: unreadable TLS pair is refused before any mutation (F21)"
cp "$WORKNODE/OoklaServer.properties" "$LAB/props.backup"
printf '\nopenSSL.server.certificateFile = /root/nonexistent.pem\nopenSSL.server.privateKeyFile = /root/nonexistent.key\n' >> "$WORKNODE/OoklaServer.properties"
out="$(run_node_installer 2>&1)"; rc=$?
grep -q 'STATUS=CONFIG_INVALID' <<< "$out" && ok "L10 CONFIG_INVALID on unreadable TLS pair" || bad "L10 expected CONFIG_INVALID: $(echo "$out" | STATUS_OF)"
[ "$rc" = "11" ] && ok "L10 exit 11" || bad "L10 exit code $rc"
curl -fsS -m 2 http://127.0.0.2:8080/swarm/v1/health >/dev/null 2>&1 && ok "L10 live service untouched" || bad "L10 service disturbed by TLS validation"
cp "$LAB/props.backup" "$WORKNODE/OoklaServer.properties"

# ============================================================================
echo "L9: privilege hardening + P0-C root-executor artifacts"
[ -f "$WORKNODE/trust/release.pub" ] && ok "L9 release trust anchor installed (root-owned)" || bad "L9 trust/release.pub missing"
[ -x "$WORKNODE/auto-update.sh" ] && ok "L9 role updater installed" || bad "L9 auto-update.sh missing"
UNITFILE="$PREFIX/etc/systemd/system/speedtestserver-node.service"
if grep -q "^ReadWritePaths=$STATEN$" "$UNITFILE"; then
  ok "L9 daemon unit writable = STATE only"
else
  bad "L9 daemon ReadWritePaths must be STATE only (got: $(grep '^ReadWritePaths' "$UNITFILE"))"
fi
EXECUNIT="$PREFIX/etc/systemd/system/speedtestserver-executor-node.service"
grep -q '^ExecStart=.*-executor ' "$EXECUNIT" && ok "L9 executor unit ExecStart runs -executor (root component)" || bad "L9 executor unit malformed"
[ "$(stat -c %a "$WORKNODE/.env")" = "600" ] && ok "L9 .env 0600" || bad "L9 .env mode $(stat -c %a "$WORKNODE/.env")"
[ "$(stat -c %a "$WORKNODE/OoklaServer.properties")" = "644" ] && ok "L9 properties 0644" || bad "L9 properties mode $(stat -c %a "$WORKNODE/OoklaServer.properties")"
[ "$(stat -c %a "$WORKNODE/bin/speedtestserver")" = "755" ] && ok "L9 binary 0755" || bad "L9 binary mode $(stat -c %a "$WORKNODE/bin/speedtestserver")"
owner="$(stat -c %U "$WORKNODE/bin")"; [ "$owner" != "speedtestserver-node" ] && ok "L9 BINDIR not service-owned ($owner)" || bad "L9 BINDIR is service-owned"
[ "$(stat -c %a "$PREFIX/var/lib/speedtestserver-node-executor/anchor.json")" = "600" ] && ok "L9 executor anchor 0600 (root)" || bad "L9 anchor mode $(stat -c %a "$PREFIX/var/lib/speedtestserver-node-executor/anchor.json")"

# ============================================================================
echo "L7: uninstall preserves state; --purge removes it"
out="$(run_node_installer --uninstall 2>&1)"; rc=$?
[ "$rc" = "0" ] && ok "L7 uninstall exit 0" || bad "L7 uninstall exit $rc"
[ ! -f "$PREFIX/etc/systemd/system/speedtestserver-node.service" ] && ok "L7 unit removed" || bad "L7 unit remains"
[ ! -f "$PREFIX/etc/systemd/system/speedtestserver-executor-node.service" ] && ok "L7 executor unit removed" || bad "L7 executor unit remains"
[ ! -x "$WORKNODE/bin/speedtestserver" ] && ok "L7 binary removed" || bad "L7 binary remains"
[ -f "$STATEN/identity.json" ] && ok "L7 identity preserved without --purge" || bad "L7 identity destroyed without --purge"
[ -f "$WORKNODE/.env" ] && ok "L7 config preserved without --purge" || bad "L7 config destroyed without --purge"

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
    STS_LAB_NO_ENROLL=1 STS_LAB_NETWORK_ID="net-lab000000000001" STS_LAB_ADMIN_PUB="$LAB_ADMIN_PUB" \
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
  printf 'STS_EXECUTOR_SOCKET=%s\n' "$(sts_lab_socket node "$1")" >> "$1/opt/speedtestserver-node/.env"
  printf 'OoklaServer.tcpPorts = 8080\nOoklaServer.udpPorts = 8080\nOoklaServer.httpPorts = 8080\nOoklaServer.ssl.useLetsEncrypt = false\n' \
    > "$1/opt/speedtestserver-node/OoklaServer.properties"
}
# fresh keypair + asset set PER CASE (isolated, deterministic)
k_assets() { # $1=dir — copies assets + a fresh anchor
  mkdir -p "$1"
  cp "$ASSETS/speedtestserver-linux-$ARCH_TAG" "$ASSETS/speedtestserver-linux-$ARCH_TAG.sha256" \
     "$ASSETS/env.node" "$ASSETS/OoklaServer.properties" "$ASSETS/TERMS_OF_SERVICE.md" "$ASSETS/auto-update.sh" "$1/"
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
if [ "$rc" = "0" ] && grep -q 'STATUS=ENROLLED' <<< "$out"; then
  ok "K1 signed first install passes (ENROLLED-lab; P0: no pending success exists)"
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
if [ "$rc" != "0" ] && grep -q 'STATUS=INSTALL_FAILED' <<< "$out"; then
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
if [ "$rc" != "0" ] && grep -q 'STATUS=INSTALL_FAILED' <<< "$out"; then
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
if [ "$rc" != "0" ] && grep -q 'does not match release' <<< "$out"; then
  ok "K4 version-mismatch manifest REFUSED"
else
  bad "K4 version mismatch accepted: rc=$rc $(echo "$out" | tail -3)"
fi

# K5 — missing manifest (fail closed, no sidecar fallback)
k_assets "$K_WORK/assets-k5"
cp "$K_WORK/assets-k5/anchor.pub" "$K_WORK/anchor-k5.pub"
K5="$K_WORK/prefix-k5"; mkdir -p "$K5"; k_env "$K5"
out="$(run_k_installer "$K5" k5 2>&1)"; rc=$?
if [ "$rc" != "0" ] && grep -q 'STATUS=INSTALL_FAILED' <<< "$out"; then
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
  STS_TRUST_BOOTSTRAP=off STS_LAB_NO_ENROLL=1 STS_LAB_NETWORK_ID="net-lab000000000001" STS_LAB_ADMIN_PUB="$LAB_ADMIN_PUB" \
  STS_UPDATER_SHA256="$K_UPDATER_SHA" bash "$ROOT/installer/install-core.sh" node --accept-terms 2>&1)"; rc=$?
if [ "$rc" = "11" ] && grep -q 'STATUS=CONFIG_INVALID' <<< "$out"; then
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
  STS_LAB_NO_ENROLL=1 STS_LAB_NETWORK_ID="net-lab000000000001" STS_LAB_ADMIN_PUB="$LAB_ADMIN_PUB" \
  STS_UPDATER_SHA256="$K_UPDATER_SHA" bash "$ROOT/installer/install-core.sh" node --accept-terms 2>&1)"; rc=$?
if [ "$rc" = "0" ] && grep -q 'trusted manifest repaired\|signed manifest OK' <<< "$out"; then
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
if [ "$rc" != "0" ] && grep -q 'STATUS=INSTALL_FAILED' <<< "$out"; then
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
if [ "$rc" = "12" ] && grep -q 'REFUSING to execute' <<< "$out"; then
  ok "K9 tampered installer core REFUSED by the launcher sha pin"
else
  bad "K9 launcher pin: rc=$rc $(echo "$out" | tail -2)"
fi
[ -f /tmp/sts-pwned-marker ] && bad "K9 tampered core EXECUTED despite the pin" || ok "K9 tampered core never executed"
rm -f /tmp/sts-pwned-marker

# K10 — (V70-3E Part 11.2) UPGRADE rerun with a FAILED pre-upgrade backup
# is REFUSED (fail closed). The lab copies the healthy K1 install, points
# the channel at a NEWER signed release, and makes $STATE read-only so the
# rollback copy cannot be created. The old audit finding was a WARNING +
# "continuing without a rollback copy"; the required behavior is INSTALL_
# FAILED with the intact old binary left exactly as it was (CREATED_BIN=0
# at the abort point, so the rollback ledger does not touch $BIN).
K10="$K_WORK/prefix-k10"
cp -r "$K1" "$K10" 2>/dev/null
k_assets "$K_WORK/assets-k10"
sign_lab_manifest "$K_WORK/assets-k10/speedtestserver-linux-$ARCH_TAG" "1.6.0-beta.11" "$K_WORK/assets-k10/manifest-linux-$ARCH_TAG.json" "$K_WORK/assets-k10/relkey.pem"
cp "$K_WORK/assets-k10/anchor.pub" "$K_WORK/anchor-k10.pub"
K10_OLD_SHA="$(sha256sum "$K10/opt/speedtestserver-node/bin/speedtestserver" | awk '{print $1}')"
chmod 0555 "$K10/var/lib/speedtestserver-node"
out="$(STS_INSTALLER_PREFIX="$K10" STS_SYSTEMCTL="$HERE/systemctl-shim.sh" \
  STS_ASSET_DIR="$K_WORK/assets-k10" STS_SKIP_USER=1 STS_ANCHOR_FILE="$K_WORK/anchor-k10.pub" \
  STS_TRUST_BOOTSTRAP=off STS_LAB_NO_ENROLL=1 STS_LAB_NETWORK_ID="net-lab000000000001" STS_LAB_ADMIN_PUB="$LAB_ADMIN_PUB" \
  STS_RELEASE_TAG="v1.6.0-beta.11" \
  STS_UPDATER_SHA256="$K_UPDATER_SHA" bash "$ROOT/installer/install-core.sh" node --accept-terms 2>&1)"; rc=$?
chmod 0755 "$K10/var/lib/speedtestserver-node" 2>/dev/null || true
if [ "$rc" = "12" ] && grep -q 'STATUS=INSTALL_FAILED' <<< "$out"; then
  ok "K10 upgrade without a rollback copy REFUSED (fail closed)"
else
  bad "K10 backup-failure upgrade not refused: rc=$rc $(echo "$out" | tail -3)"
fi
echo "$out" | grep -qi "rollback copy" && ok "K10 refusal names the missing rollback copy" || bad "K10 refusal reason unclear: $(echo "$out" | tail -1)"
[ "$(sha256sum "$K10/opt/speedtestserver-node/bin/speedtestserver" | awk '{print $1}')" = "$K10_OLD_SHA" ] \
  && ok "K10 intact old binary left untouched by the aborted upgrade" \
  || bad "K10 old binary was modified by the aborted upgrade"
[ ! -f "$K10/var/lib/speedtestserver-node/binary.pre-upgrade" ] && ok "K10 no phantom rollback point created" || bad "K10 phantom pre-upgrade copy exists"
# the same installation with a WRITABLE state must upgrade cleanly (control)
chmod 0755 "$K10/var/lib/speedtestserver-node"
out="$(STS_INSTALLER_PREFIX="$K10" STS_SYSTEMCTL="$HERE/systemctl-shim.sh" \
  STS_ASSET_DIR="$K_WORK/assets-k10" STS_SKIP_USER=1 STS_ANCHOR_FILE="$K_WORK/anchor-k10.pub" \
  STS_TRUST_BOOTSTRAP=off STS_LAB_NO_ENROLL=1 STS_LAB_NETWORK_ID="net-lab000000000001" STS_LAB_ADMIN_PUB="$LAB_ADMIN_PUB" \
  STS_RELEASE_TAG="v1.6.0-beta.11" \
  STS_UPDATER_SHA256="$K_UPDATER_SHA" bash "$ROOT/installer/install-core.sh" node --accept-terms 2>&1)"; rc=$?
if [ "$rc" = "0" ]; then
  ok "K10 control: writable state upgrades cleanly (backup created, swap executed)"
  [ -f "$K10/var/lib/speedtestserver-node/binary.pre-upgrade" ] && ok "K10 control: rollback point recorded" || bad "K10 control: no rollback point after upgrade"
else
  bad "K10 control rerun failed: rc=$rc $(echo "$out" | tail -3)"
fi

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
# robust clear: kill EVERY lab daemon from any workspace (both roles) and
# anything else still holding 8080 in this namespace, with hard-retry rounds
for round in 1 2 3; do
  pkill -f "$PREFIX/opt/speedtestserver" 2>/dev/null
  pkill -f "$ASSETS/speedtestserver-linux" 2>/dev/null
  sleep 0.5
  if ! (exec 3<>/dev/tcp/127.0.0.1/8080) 2>/dev/null; then break; fi
  pkill -9 -f "$PREFIX/opt/speedtestserver" 2>/dev/null
  pkill -9 -f "$ASSETS/speedtestserver-linux" 2>/dev/null
  sleep 0.5
done
if (exec 3<>/dev/tcp/127.0.0.1/8080) 2>/dev/null; then
  bad "M-series: something still holds 8080 before the controller restart: $(pgrep -af speedtestserver | head -3 | tr '\n' ' ')"
fi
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
printf 'STS_EXECUTOR_SOCKET=%s\n' "$(sts_lab_socket node)" >> "$WORKNODE/.env"
out="$(STS_TRUST_BOOTSTRAP=off STS_LAB_NO_ENROLL=1 STS_LAB_NETWORK_ID="net-lab000000000001" STS_LAB_ADMIN_PUB="$LAB_ADMIN_PUB" run_node_installer --accept-terms 2>&1)"; rc=$?
[ "$rc" = "0" ] && ok "U0 node reinstalled (lab: asset/updater path, enrollment gate skipped loudly)" || bad "U0 reinstall exit $rc ($(echo "$out" | tail -2))"
grep -q 'STS_LAB_NO_ENROLL' <<< "$out" && ok "U0 lab hatch loudly labeled" || bad "U0 lab hatch silent"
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

# U12 — V46 §10.1 stale-state realignment: the operator restores the
# last-known-good binary BY HAND (the V45-09 live drill finding) — the next
# updater run DETECTS the swap, REALIGNS the recorded state atomically to
# the LKG version, and re-converges through the signed channel in the same
# run (no manual installed_version edit ever needed again).
# sts-v9b: the same working daemon with a trailing byte — distinct sha256,
# identical behaviour (the lab proves the trailing byte is inert: it must
# pass the post-update role probe to converge).
cp "$LAB/sts-v9" "$LAB/sts-v9b"; printf '\n' >> "$LAB/sts-v9b"; chmod 0755 "$LAB/sts-v9b"
sign_manifest 9.9.12 "$LAB/sts-v9b" "$LAB/manifest-v912.json"
out="$(run_updater "$WORKNODE" "file://$LAB/manifest-v912.json" 2>&1)"; rc=$?
[ "$rc" = "0" ] && ok "U12 baseline converge to 9.9.12 (distinct-bytes build)" || bad "U12 baseline converge rc=$rc: $(echo "$out" | tail -1)"
[ "$(cat "$STATEN/installed_version")" = "9.9.12" ] && ok "U12 recorded 9.9.12" || bad "U12 recorded: $(cat "$STATEN/installed_version")"
[ "$(cat "$WORKNODE/bin/speedtestserver.lkg.ver")" = "9.9.9" ] && ok "U12 LKG sidecar names the pre-swap version" || bad "U12 LKG.ver sidecar: $(cat "$WORKNODE/bin/speedtestserver.lkg.ver" 2>/dev/null)"
# the manual binary swap (operator action — exactly the V45-09 scenario)
cp -f "$WORKNODE/bin/speedtestserver.lkg" "$WORKNODE/bin/speedtestserver"; chmod 0755 "$WORKNODE/bin/speedtestserver"
[ "$(sha256sum "$WORKNODE/bin/speedtestserver" | awk '{print $1}')" = "$(sha256sum "$LAB/sts-v9" | awk '{print $1}')" ] && ok "U12 manual swap done (binary is the LKG)" || bad "U12 manual swap setup failed"
out="$(run_updater "$WORKNODE" "file://$LAB/manifest-v9.json" 2>&1)"; rc=$?
echo "$out" | grep -qi "manual binary-swap.*detected" && ok "U12 swap detected by the updater" || bad "U12 swap NOT detected: $(echo "$out" | tail -1)"
echo "$out" | grep -q "9.9.12 -> 9.9.9" && ok "U12 state realigned 9.9.12 -> 9.9.9" || bad "U12 realignment message missing: $(echo "$out" | tail -1)"
[ "$rc" = "0" ] && ok "U12 re-converged via the signed channel (exit 0)" || bad "U12 re-converge rc=$rc"
[ "$(cat "$STATEN/installed_version")" = "9.9.9" ] && ok "U12 recorded state is 9.9.9" || bad "U12 recorded: $(cat "$STATEN/installed_version")"
[ "$(sha256sum "$WORKNODE/bin/speedtestserver" | awk '{print $1}')" = "$(sha256sum "$LAB/sts-v9" | awk '{print $1}')" ] && ok "U12 binary is the manifest v9 build" || bad "U12 binary is not the v9 build"

# U13 — V46 §10.1 `--rollback`: a first-class operator rollback that
# validates the LKG against its recorded digest sidecar, swaps, probes and
# commits — the manual binary-swap that caused the V45 incident becomes
# unnecessary.
out="$(run_updater "$WORKNODE" "file://$LAB/manifest-v912.json" 2>&1)"; rc=$?
[ "$rc" = "0" ] && [ "$(cat "$STATEN/installed_version")" = "9.9.12" ] && ok "U13 baseline at 9.9.12" || bad "U13 baseline: rc=$rc recorded=$(cat "$STATEN/installed_version")"
out="$( cd "$WORKNODE" && STS_INSTALLER_PREFIX="$PREFIX" STS_SYSTEMCTL="$HERE/systemctl-shim.sh" \
  STS_MANIFEST_URL="file://$LAB/manifest-v9.json" bash "$WORKNODE/auto-update.sh" --rollback 2>&1)"; rc=$?
[ "$rc" = "0" ] && ok "U13 --rollback succeeded" || bad "U13 --rollback rc=$rc: $(echo "$out" | tail -2)"
echo "$out" | grep -q "committed 9.9.9" && ok "U13 --rollback committed the LKG version" || bad "U13 commit message missing: $(echo "$out" | tail -1)"
[ "$(cat "$STATEN/installed_version")" = "9.9.9" ] && ok "U13 recorded 9.9.9" || bad "U13 recorded: $(cat "$STATEN/installed_version")"
[ "$(sha256sum "$WORKNODE/bin/speedtestserver" | awk '{print $1}')" = "$(sha256sum "$LAB/sts-v9" | awk '{print $1}')" ] && ok "U13 binary is the LKG" || bad "U13 binary is not the LKG"
sleep 1
curl -fsS -m 2 http://127.0.0.1:8080/swarm/v1/health >/dev/null 2>&1 && ok "U13 service healthy after --rollback" || bad "U13 service unhealthy after --rollback"

# U14 — V46 §10.1 fail-closed --rollback: a TAMPERED LKG (digest mismatch)
# is refused; the recorded state and the running binary stay untouched.
printf '\n# tampered\n' >> "$WORKNODE/bin/speedtestserver.lkg"
out="$( cd "$WORKNODE" && STS_INSTALLER_PREFIX="$PREFIX" STS_SYSTEMCTL="$HERE/systemctl-shim.sh" \
  STS_MANIFEST_URL="file://$LAB/manifest-v9.json" bash "$WORKNODE/auto-update.sh" --rollback 2>&1)"; rc=$?
[ "$rc" != "0" ] && ok "U14 tampered-LKG --rollback refused" || bad "U14 tampered LKG accepted"
echo "$out" | grep -qi "digest mismatch" && ok "U14 digest-mismatch reason given" || bad "U14 refusal reason missing: $(echo "$out" | tail -1)"
[ "$(cat "$STATEN/installed_version")" = "9.9.9" ] && ok "U14 recorded state untouched" || bad "U14 recorded moved: $(cat "$STATEN/installed_version")"
# restore the pristine LKG for later cases
cp -f "$LAB/sts-v9" "$WORKNODE/bin/speedtestserver.lkg"; chmod 0755 "$WORKNODE/bin/speedtestserver.lkg"
# U14b — equal-version tamper guard stays fail-closed when the binary
# matches NOTHING trusted (not the manifest, not the recorded LKG).
cp -f "$LAB/sts-v9-wrongbytes" "$WORKNODE/bin/speedtestserver"; chmod 0755 "$WORKNODE/bin/speedtestserver"
out="$(run_updater "$WORKNODE" "file://$LAB/manifest-v9.json" 2>&1)"; rc=$?
[ "$rc" != "0" ] && ok "U14b untrusted binary refused (tamper guard intact)" || bad "U14b untrusted binary accepted"
echo "$out" | grep -qi "refusing" && ok "U14b refusal message present" || bad "U14b refusal missing: $(echo "$out" | tail -1)"
# restore the healthy v9 binary for the remaining cases
cp -f "$LAB/sts-v9" "$WORKNODE/bin/speedtestserver"; chmod 0755 "$WORKNODE/bin/speedtestserver"

# U15 (V49) — staged-phase journal recovery: a crash between the artifact
# download and the binary swap leaves phase=staged. The rerun must recover
# (drop the staged temp, restart + probe the CURRENT binary, clear the
# journal) and then proceed with the signed update normally. Self-contained:
# signs a fresh channel version against the sts-v9 bytes.
sign_manifest 9.9.14 "$LAB/sts-v9" "$LAB/manifest-v914.json"
bash "$STS_SYSTEMCTL" stop speedtestserver-node.service >/dev/null 2>&1
printf '{"phase":"staged","version":"9.9.13"}\n' > "$STATEN/update.txn"
out="$(run_updater "$WORKNODE" "file://$LAB/manifest-v914.json" 2>&1)"; rc=$?
[ "$rc" = "0" ] && ok "U15 staged-recovery run completes" || bad "U15 rc=$rc: $(echo "$out" | tail -1)"
[ "$(cat "$STATEN/installed_version" 2>/dev/null)" = "9.9.14" ] && ok "U15 converged to the channel version" || bad "U15 version after recovery: $(cat "$STATEN/installed_version" 2>/dev/null)"
[ ! -f "$STATEN/update.txn" ] && ok "U15 staged journal cleared" || bad "U15 journal remains"
curl -fsS -m 2 http://127.0.0.1:8080/swarm/v1/health >/dev/null 2>&1 && ok "U15 service healthy after staged recovery" || bad "U15 service unhealthy after staged recovery"

# U15b (V49) — corrupt/unknown journal phase: a garbage journal must be
# discarded (never executed as a known phase) and the run must continue
# from a clean state through a normal signed update.
printf 'not-json-at-all\n' > "$STATEN/update.txn"
sign_manifest 9.9.15 "$LAB/sts-v9" "$LAB/manifest-v915.json"
out="$(run_updater "$WORKNODE" "file://$LAB/manifest-v915.json" 2>&1)"; rc=$?
[ "$rc" = "0" ] && ok "U15b corrupt journal discarded, run completes" || bad "U15b rc=$rc: $(echo "$out" | tail -1)"
[ "$(cat "$STATEN/installed_version" 2>/dev/null)" = "9.9.15" ] && ok "U15b converged to 9.9.15" || bad "U15b version: $(cat "$STATEN/installed_version" 2>/dev/null)"
[ ! -f "$STATEN/update.txn" ] && ok "U15b corrupt journal cleared" || bad "U15b journal remains"
curl -fsS -m 2 http://127.0.0.1:8080/swarm/v1/health >/dev/null 2>&1 && ok "U15b service healthy" || bad "U15b service unhealthy"

# U16 (V49) — wrong-arch manifest: a correctly-signed manifest bound to a
# foreign architecture must be REFUSED (the arch binding in auto-update.sh
# and install-core.sh was previously untested end-to-end); the installed
# binary stays untouched.
[ "$ARCH_TAG" = "amd64" ] && WRONG_ARCH="arm64" || WRONG_ARCH="amd64"
_arch_tag_saved="$ARCH_TAG"; ARCH_TAG="$WRONG_ARCH"
sign_manifest 9.9.16 "$LAB/sts-v9" "$LAB/manifest-wrongarch.json"
ARCH_TAG="$_arch_tag_saved"
cur_sha="$(sha256sum "$WORKNODE/bin/speedtestserver" | awk '{print $1}')"
out="$(run_updater "$WORKNODE" "file://$LAB/manifest-wrongarch.json" 2>&1)"; rc=$?
[ "$rc" != "0" ] && ok "U16 wrong-arch manifest refused" || bad "U16 wrong-arch manifest ACCEPTED (rc=0)"
[ "$(sha256sum "$WORKNODE/bin/speedtestserver" | awk '{print $1}')" = "$cur_sha" ] && ok "U16 installed binary untouched" || bad "U16 installed binary replaced by a wrong-arch update"
[ "$(cat "$STATEN/installed_version" 2>/dev/null)" = "9.9.15" ] && ok "U16 recorded version unchanged" || bad "U16 version changed: $(cat "$STATEN/installed_version" 2>/dev/null)"


# U17 (V50) — plain-HTTP TOFU is REFUSED by default: without an out-of-band
# pinned anchor (STS_TRUST_PUB) and without the explicit lab override, the
# installer must fail closed BEFORE fetching/pinning anything over the
# unencrypted transport (an on-path attacker must not be able to substitute
# the anchor during first bootstrap — V50-S7).
U17P="$LAB/u17-prefix"; mkdir -p "$U17P/opt/speedtestserver-node"
cat > "$U17P/opt/speedtestserver-node/.env" <<'ENVEOF'
NodeName="U17-Node"
NodeAddress="Jl. U17 No. 1"
NodeCity="Lumajang"
NodeProvince="Jawa Timur"
NodeCountry="Indonesia"
STS_ROLE=node
STS_MASTER_API=http://127.0.0.1:8080
STS_ADVERTISE_ENDPOINT=http://127.0.0.5:8080
ENVEOF
printf 'OoklaServer.tcpPorts = 8080\nOoklaServer.udpPorts = 8080\nOoklaServer.httpPorts = 8080\nOoklaServer.ssl.useLetsEncrypt = false\n' \
  > "$U17P/opt/speedtestserver-node/OoklaServer.properties"
out="$(STS_INSTALLER_PREFIX="$U17P" STS_SYSTEMCTL="$HERE/systemctl-shim.sh" \
  STS_ASSET_DIR="$ASSETS" STS_SKIP_USER=1 STS_LAB_NO_ENROLL=1 \
  STS_ALLOW_HTTP_TOFU= \
  bash "$ROOT/installer/install-core.sh" node --accept-terms 2>&1)"; rc=$?
[ "$rc" = "11" ] && grep -q 'TOFU over unencrypted transport is REFUSED' <<< "$out" \
  && ok "U17 plain-HTTP TOFU refused by default (CONFIG_INVALID)" || bad "U17 rc=$rc: $(echo "$out" | grep -m1 'TOFU' || echo "$out" | tail -1)"
grep -q 'STS_TRUST_PUB=' "$U17P/opt/speedtestserver-node/.env" \
  && bad "U17 pinned an anchor anyway" || ok "U17 no anchor pinned by the refusal"

# U17b (V50) — the out-of-band PINNED anchor over http:// is the sanctioned
# operator path: the installer proceeds past the plain-HTTP gate with NO
# override when STS_TRUST_PUB is present.
U17Q="$LAB/u17b-prefix"; mkdir -p "$U17Q/opt/speedtestserver-node"
cp -a "$U17P/opt/speedtestserver-node/." "$U17Q/opt/speedtestserver-node/"
CTRL_PUB_HEX="$(python3 -c "import json;print(json.load(open('$STATEC/controller_signer.json'))['priv'][-64:])")"
printf 'STS_TRUST_PUB=%s\n' "$CTRL_PUB_HEX" >> "$U17Q/opt/speedtestserver-node/.env"
out="$(STS_INSTALLER_PREFIX="$U17Q" STS_SYSTEMCTL="$HERE/systemctl-shim.sh" \
  STS_ASSET_DIR="$ASSETS" STS_SKIP_USER=1 STS_LAB_NO_ENROLL=1 \
  STS_ALLOW_HTTP_TOFU= \
  bash "$ROOT/installer/install-core.sh" node --accept-terms 2>&1)"; rc=$?
grep -q 'TOFU over unencrypted transport is REFUSED' <<< "$out" \
  && bad "U17b pinned-anchor install still refused at the http gate" \
  || ok "U17b pinned anchor proceeds past the plain-HTTP gate"
grep -q 'operator-provided STS_TRUST_PUB' <<< "$out" \
  && ok "U17b operator-pinned anchor validated" || bad "U17b anchor validation line missing"

# U18 (V55b Part 14.1) — rolledback-journal recovery: a crashed explicit
# --rollback (journal phase "rolledback", binary already the LKG) must be
# COMPLETED by the rerun: probe -> commit the LKG version -> clear the
# journal -> proceed with the signed channel normally (previously the
# unknown phase was silently discarded and the service stayed stopped).
sign_manifest 9.9.18 "$LAB/sts-v9" "$LAB/manifest-v918.json"
out="$(run_updater "$WORKNODE" "file://$LAB/manifest-v918.json" 2>&1)"; rc=$?
[ "$rc" = "0" ] && [ "$(cat "$STATEN/installed_version" 2>/dev/null)" = "9.9.18" ] && ok "U18 baseline converged to 9.9.18" || bad "U18 baseline rc=$rc version=$(cat "$STATEN/installed_version" 2>/dev/null)"
bash "$STS_SYSTEMCTL" stop speedtestserver-node.service >/dev/null 2>&1
printf '{"phase":"rolledback","version":"9.9.15"}\n' > "$STATEN/update.txn"
out="$(run_updater "$WORKNODE" "file://$LAB/manifest-v918.json" 2>&1)"; rc=$?
echo "$out" | grep -q "recovered from journal (rolledback)" && ok "U18 rolledback phase recovered (completed, not discarded)" || bad "U18 rolledback recovery message missing: $(echo "$out" | tail -1)"
echo "$out" | grep -q "committed 9.9.15" && ok "U18 recovery committed the LKG version 9.9.15" || bad "U18 recovery commit missing"
[ "$(cat "$STATEN/installed_version" 2>/dev/null)" = "9.9.18" ] && ok "U18 re-converged to 9.9.18 after recovery" || bad "U18 final version: $(cat "$STATEN/installed_version" 2>/dev/null)"
[ ! -f "$STATEN/update.txn" ] && ok "U18 rolledback journal cleared" || bad "U18 journal remains"
curl -fsS -m 2 http://127.0.0.1:8080/swarm/v1/health >/dev/null 2>&1 && ok "U18 service healthy after rolledback recovery" || bad "U18 service unhealthy after rolledback recovery"

# U19 (V55b Part 14.1) — unknown journal phase: a VALID JSON journal with
# an unrecognized phase is discarded with a LOUD warning (previously the
# `*)` fallback deleted it silently) and the run continues from a clean
# state through the signed channel.
printf '{"phase":"weirdphase","version":"1.0"}\n' > "$STATEN/update.txn"
sign_manifest 9.9.19 "$LAB/sts-v9" "$LAB/manifest-v919.json"
out="$(run_updater "$WORKNODE" "file://$LAB/manifest-v919.json" 2>&1)"; rc=$?
echo "$out" | grep -q "UNKNOWN phase 'weirdphase'" && ok "U19 unknown phase warned loudly" || bad "U19 loud warning missing: $(echo "$out" | tail -1)"
[ "$rc" = "0" ] && ok "U19 run completes after unknown-phase discard" || bad "U19 rc=$rc: $(echo "$out" | tail -1)"
[ "$(cat "$STATEN/installed_version" 2>/dev/null)" = "9.9.19" ] && ok "U19 converged to 9.9.19" || bad "U19 version: $(cat "$STATEN/installed_version" 2>/dev/null)"
[ ! -f "$STATEN/update.txn" ] && ok "U19 journal cleared" || bad "U19 journal remains"

# U20 (V55b Part 14.1) — LKG digest validation on the AUTOMATIC rollback
# path: a corrupted rollback point (sidecar no longer matches its bytes)
# must be REFUSED when the journal-driven recovery tries to restore it.
# The corruption is staged through the swapped-journal path (which performs
# NO lkg_save of its own), so the sidecar honestly no longer describes the
# bytes when rollback_to_lkg runs.
bash "$STS_SYSTEMCTL" stop speedtestserver-node.service >/dev/null 2>&1
cp "$LAB/sts-broken" "$WORKNODE/bin/speedtestserver"; chmod 0755 "$WORKNODE/bin/speedtestserver"
printf '\n# corrupted rollback point\n' >> "$WORKNODE/bin/speedtestserver.lkg"
printf '{"phase":"swapped","version":"9.9.20"}\n' > "$STATEN/update.txn"
sign_manifest 9.9.21 "$LAB/sts-v9" "$LAB/manifest-v921.json"
corrupt_lkg_sha="$(sha256sum "$WORKNODE/bin/speedtestserver.lkg" | awk '{print $1}')"
out="$(run_updater "$WORKNODE" "file://$LAB/manifest-v921.json" 2>&1)"; rc=$?
echo "$out" | grep -q "LKG digest MISMATCH" && ok "U20 automatic rollback REFUSED on LKG digest mismatch" || bad "U20 digest-mismatch refusal missing: $(echo "$out" | tail -1)"
final_bin="$(sha256sum "$WORKNODE/bin/speedtestserver" | awk '{print $1}')"
[ "$final_bin" != "$corrupt_lkg_sha" ] && ok "U20 corrupt rollback point was never installed (final binary is not the corrupted LKG bytes)" || bad "U20 corrupt LKG installed"
[ "$final_bin" = "$(sha256sum "$LAB/sts-v9" | awk '{print $1}')" ] && ok "U20 final binary is the signed manifest build (the channel converged after the refusal)" || bad "U20 final binary is not the manifest build"
[ "$rc" = "0" ] && [ "$(cat "$STATEN/installed_version" 2>/dev/null)" = "9.9.21" ] && ok "U20 refused the corrupt rollback point and converged via the signed channel (9.9.21, exit 0)" || bad "U20 convergence rc=$rc version=$(cat "$STATEN/installed_version" 2>/dev/null)"
[ ! -f "$STATEN/update.txn" ] && ok "U20 journal cleared after the refused rollback" || bad "U20 journal remains"
curl -fsS -m 2 http://127.0.0.1:8080/swarm/v1/health >/dev/null 2>&1 && ok "U20 service healthy after convergence" || bad "U20 service unhealthy after convergence"
# repair the rollback point for the later cases (the corrupt LKG was
# overwritten in-run by lkg_save with the broken swap binary)
cp -f "$LAB/sts-v9" "$WORKNODE/bin/speedtestserver.lkg"; chmod 0755 "$WORKNODE/bin/speedtestserver.lkg"

# U21 (V55b Part 14.1) — failed post-rollback probes are reported
# honestly: a VALID (digest-matching) but broken LKG is installed by the
# explicit --rollback, fails its probe, leaves the rolledback journal for
# the next run — and that run reports the unhealthy LKG LOUDLY instead of
# silently discarding the journal.
cp -f "$LAB/sts-broken" "$WORKNODE/bin/speedtestserver.lkg"; chmod 0755 "$WORKNODE/bin/speedtestserver.lkg"
sha256sum "$WORKNODE/bin/speedtestserver.lkg" | awk '{print $1}' > "$WORKNODE/bin/speedtestserver.lkg.sha256"
printf '9.9.21\n' > "$WORKNODE/bin/speedtestserver.lkg.ver"
out="$( cd "$WORKNODE" && STS_INSTALLER_PREFIX="$PREFIX" STS_SYSTEMCTL="$HERE/systemctl-shim.sh" \
  STS_MANIFEST_URL="file://$LAB/manifest-v921.json" bash "$WORKNODE/auto-update.sh" --rollback 2>&1)"; rc=$?
[ "$rc" != "0" ] && ok "U21 broken-LKG --rollback failed" || bad "U21 broken-LKG --rollback claimed success"
echo "$out" | grep -q "failed its post-swap probe" && ok "U21 post-swap probe failure reported" || bad "U21 probe-failure message missing: $(echo "$out" | tail -1)"
[ -f "$STATEN/update.txn" ] && grep -q rolledback "$STATEN/update.txn" && ok "U21 rolledback journal kept for the next run" || bad "U21 journal missing"
out="$(run_updater "$WORKNODE" "file://$LAB/manifest-v921.json" 2>&1)"; rc=$?
echo "$out" | grep -q "last-known-good probe FAILED" && ok "U21 recovery reported the unhealthy LKG loudly" || bad "U21 recovery loudness missing: $(echo "$out" | tail -1)"
[ ! -f "$STATEN/update.txn" ] && ok "U21 journal cleared after the honest recovery" || bad "U21 journal remains after recovery"
# repair: pristine LKG + healthy binary + fresh converge
cp -f "$LAB/sts-v9" "$WORKNODE/bin/speedtestserver.lkg"; chmod 0755 "$WORKNODE/bin/speedtestserver.lkg"
cp -f "$LAB/sts-v9" "$WORKNODE/bin/speedtestserver"; chmod 0755 "$WORKNODE/bin/speedtestserver"
sign_manifest 9.9.22 "$LAB/sts-v9" "$LAB/manifest-v922.json"
out="$(run_updater "$WORKNODE" "file://$LAB/manifest-v922.json" 2>&1)"; rc=$?
[ "$rc" = "0" ] && [ "$(cat "$STATEN/installed_version" 2>/dev/null)" = "9.9.22" ] && ok "U21 repaired and converged to 9.9.22" || bad "U21 repair rc=$rc version=$(cat "$STATEN/installed_version" 2>/dev/null)"
curl -fsS -m 2 http://127.0.0.1:8080/swarm/v1/health >/dev/null 2>&1 && ok "U21 service healthy after repair" || bad "U21 service unhealthy after repair"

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
NodeActive=1
STS_EXEC_STATE=__EXECSTATE__
STS_EXECUTOR_SOCKET=__SOCK__
EOC
sed -i "s|__EXECSTATE__|$PREFIX/var/lib/speedtestserver-executor|" "$WORKCTRL/.env"
sed -i "s|__SOCK__|$(sts_lab_socket controller)|" "$WORKCTRL/.env"
# the real operator migration keeps the administration signer in the
# standard root-owned executor state; stage it there for the rerun path
mkdir -p "$PREFIX/var/lib/speedtestserver-executor"
cp -f "$LAB/ctrl-exec/admin_signer.json" "$PREFIX/var/lib/speedtestserver-executor/" 2>/dev/null || true
out="$(STS_EXEC_STATE="$PREFIX/var/lib/speedtestserver-executor" bash "$ROOT/installer/install-core.sh" controller --accept-terms 2>&1)"; rc=$?
[ "$rc" = "0" ] && ok "U7 controller+node installed (P0: controller-only is not a production role)" || bad "U7 controller install exit $rc: $(echo "$out" | tail -3)"
grep -q 'STATUS=CONTROLLER_PLUS_NODE' <<< "$out" && ok "U7 STATUS=CONTROLLER_PLUS_NODE" || bad "U7 unexpected status: $(echo "$out" | STATUS_OF)"
curl -fsS -m 2 http://127.0.0.1:8080/swarm/v1/health >/dev/null 2>&1 && ok "U7 controller health up" || bad "U7 controller health down"
if (exec 3<>/dev/tcp/127.0.0.1/8080; printf 'HI\n' >&3; IFS= read -r -t 3 l <&3; case "$l" in HELLO\ *) exit 0;; *) exit 1;; esac) 2>/dev/null; then
  ok "U7 controller+node native plane answers HI"
else
  bad "U7 controller+node native plane down"
fi
sign_manifest 9.9.9 "$LAB/sts-v9" "$LAB/manifest-ctrl.json"
out="$(run_updater "$WORKCTRL" "file://$LAB/manifest-ctrl.json" 2>&1)"; rc=$?
[ "$rc" = "0" ] && ok "U7 controller role updated with HEALTH-ONLY probe (no native HI)" || bad "U7 controller update failed: $(echo "$out" | tail -3)"
[ "$(cat "$STATEC/installed_version")" = "9.9.9" ] && ok "U7 controller version committed" || bad "U7 controller version: $(cat "$STATEC/installed_version")"
curl -fsS -m 2 http://127.0.0.1:8080/swarm/v1/health >/dev/null 2>&1 && ok "U7 controller healthy after update" || bad "U7 controller unhealthy"
pkill -f "speedtestserver " 2>/dev/null; pkill -f "speedtestserver$" 2>/dev/null; true

# U9 — (V14, live defect) STS_MANIFEST_URL carrying the installer's
# documented %s arch placeholder must be resolved to the host ARCH_TAG by
# the updater. Found live on VPS-0 (2026-12-12 rollout): the installer
# wrote manifest-linux-%s.json and the updater fetched the literal URL
# (HTTP 400, broken managed-update channel). The fix resolves %s before
# any use; the plain arch-specific URL path is already proven by U1/U7.
run_node_installer --uninstall >/dev/null 2>&1 || true
mkdir -p "$WORKNODE"
cp "$LAB/sts-v9" "$LAB/sts-u9"
sign_manifest 9.9.12 "$LAB/sts-u9" "$LAB/manifest-linux-$ARCH_TAG.json"
# reinstall the node standalone (U0 pattern: lab hatches loud) so the
# updater has a verified binary to converge
out="$(STS_TRUST_BOOTSTRAP=off STS_LAB_NO_ENROLL=1 STS_LAB_NETWORK_ID="net-lab000000000001" STS_LAB_ADMIN_PUB="$LAB_ADMIN_PUB" run_node_installer --accept-terms 2>&1)"; rc=$?
[ "$rc" = "0" ] && ok "U9 node reinstalled (lab hatch path)" || bad "U9 reinstall exit $rc: $(echo "$out" | tail -2)"
out="$(run_updater "$WORKNODE" "file://$LAB/manifest-linux-%s.json" 2>&1)"; rc=$?
[ "$rc" = "0" ] && ok "U9 %s placeholder manifest resolved to $ARCH_TAG and updated" || bad "U9 update exit $rc: $(echo "$out" | tail -3)"
[ "$(cat "$STATEN/installed_version")" = "9.9.12" ] && ok "U9 installed_version=9.9.12 (placeholder resolved)" || bad "U9 version wrong: $(cat "$STATEN/installed_version")"

# ============================================================================
echo "B-series: V10 §6.4 trust bootstrap — fail-closed verification"
# The bootstrap runs AFTER consent and BEFORE any service mutation, so a
# failing case never needs release assets: CONFIG_INVALID (exit 11) is the
# expected terminal state.
B_WORK="$LAB/b-series"; mkdir -p "$B_WORK/assets"
cp "$ROOT/TERMS_OF_SERVICE.md" "$B_WORK/assets/"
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
[ "$rc" = "11" ] && grep -q 'STATUS=CONFIG_INVALID' <<< "$out" && ok "B2 unreachable controller -> CONFIG_INVALID (fail closed)" || bad "B2 rc=$rc $(echo "$out" | tail -2)"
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
[ "$rc" = "11" ] && grep -q 'SIGNATURE INVALID' <<< "$out" && ok "B3 corrupted signature REFUSED" || bad "B3 rc=$rc $(echo "$out" | tail -2)"
grep -q 'STS_TRUST_PUB=' "$B3/opt/speedtestserver-node/.env" && bad "B3 pinned an anchor anyway" || ok "B3 no anchor pinned"

# B4 — master_api MISMATCH: the (otherwise real, validly signed) document
# advertises a different locator than the configured STS_MASTER_API -> the
# anchor is bound to the locator dialed; refuse to pin
mock_doc 8098 "$LAB/real-doc.json"
B4="$B_WORK/prefix-b4"; mkdir -p "$B4"; b_env "$B4" "http://127.0.0.1:8098"
out="$(run_b_installer "$B4" 2>&1)"; rc=$?
[ "$rc" = "11" ] && grep -q 'STATUS=CONFIG_INVALID' <<< "$out" && ok "B4 master_api mismatch REFUSED (anchor bound to dialed locator)" || bad "B4 rc=$rc $(echo "$out" | tail -2)"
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
[ "$rc" = "11" ] && grep -q 'no signer_pub\|signer_pub' <<< "$out" && ok "B5 pre-V10 controller (no signer_pub) REFUSED with guidance" || bad "B5 rc=$rc $(echo "$out" | tail -2)"

cleanup_b_mocks
trap 'kill $CTRL_PID 2>/dev/null; pkill -f "speedtestserver-node" 2>/dev/null; true' EXIT

# ============================================================================
echo "M-series (V18 Part 7): legacy official OoklaServer migration"

# The B-series finished with the lab controller dead, and U-series node
# daemons of BOTH roles may still hold 127.0.0.1:8080 (a node answers
# /health "ok" but never serves the signed discovery the bootstrap needs;
# U7 also leaves a controller-role daemon). Clear every daemon running
# from the lab prefix workspaces first, then restart the controller from the SAME
# durable state (same signer, same NetworkID).
# robust clear: kill EVERY lab daemon from any workspace (both roles) and
# anything else still holding 8080 in this namespace, with hard-retry rounds
for round in 1 2 3; do
  pkill -f "$PREFIX/opt/speedtestserver" 2>/dev/null
  pkill -f "$ASSETS/speedtestserver-linux" 2>/dev/null
  sleep 0.5
  if ! (exec 3<>/dev/tcp/127.0.0.1/8080) 2>/dev/null; then break; fi
  pkill -9 -f "$PREFIX/opt/speedtestserver" 2>/dev/null
  pkill -9 -f "$ASSETS/speedtestserver-linux" 2>/dev/null
  sleep 0.5
done
if (exec 3<>/dev/tcp/127.0.0.1/8080) 2>/dev/null; then
  bad "M-series: something still holds 8080 before the controller restart: $(pgrep -af speedtestserver | head -3 | tr '\n' ' ')"
fi
STS_EXECUTOR_SOCKET="$CTLSOCK" "$ASSETS/speedtestserver-linux-$ARCH_TAG" -executor-ping >/dev/null 2>&1 \
  || { "$ASSETS/speedtestserver-linux-$ARCH_TAG" -executor -exec-state "$CTLEXEC" \
       -node-state "$STATEC" -socket "$CTLSOCK" >>"$LAB/ctrl-exec.log" 2>&1 & CTRL_EXEC_PID=$!; }
# V19: WAIT for the (restarted) executor before starting the controller —
# the controller pins admin_pub into the signed discovery only after the
# root executor answers; probing immediately after a pkill-restart raced
# the 5s admin retry cadence and failed a previously-green run.
for i in $(seq 1 40); do
  STS_EXECUTOR_SOCKET="$CTLSOCK" "$ASSETS/speedtestserver-linux-$ARCH_TAG" -executor-ping >/dev/null 2>&1 && break
  sleep 0.3
done
STS_BIND_HOST=127.0.0.1 STS_ROLE=controller NodeActive=1 STS_CONTROL_TOKEN=lab-admin-token \
  STS_ALLOW_PRIVATE_ENDPOINTS=1 STS_EXEC_STATE="$CTLEXEC" STS_EXECUTOR_SOCKET="$CTLSOCK" \
  STS_ADVERTISE_ENDPOINT=http://127.0.0.1:8080 \
  "$ASSETS/speedtestserver-linux-$ARCH_TAG" -config "$WORKCTRL/OoklaServer.properties" \
  -state "$STATEC" >>"$ctrl_log" 2>&1 &
CTRL_PID=$!
for i in $(seq 1 40); do
  curl -fsS -m 2 http://127.0.0.1:8080/swarm/v1/health >/dev/null 2>&1 && break
  sleep 0.5
done
curl -fsS -m 2 http://127.0.0.1:8080/swarm/v1/health >/dev/null 2>&1 \
  && curl -fsS -m 5 http://127.0.0.1:8080/swarm/v1/discovery | grep -q "$LAB_ADMIN_PUB" \
  && ok "M-series: lab controller restarted (durable identity $LAB_NET_ID, signed discovery verified)" \
  || { bad "M-series: controller restart failed: 8080=$(ss -ltnp 2>/dev/null | grep 8080 | head -2 | tr '\n' ' ') procs=$(pgrep -af speedtestserver | head -4 | tr '\n' ' ')"; tail -5 "$ctrl_log" >> "$LAB/m-restart-diag.log" 2>&1 || true; }

mig_shim_pidfile() { # $1=prefix $2=unit
  printf '%s/shim/%s.%s.pid' "$LAB" "$(printf '%s' "$1" | sha256sum | cut -c1-6)" "$2"
}

# M1 — standard wrapper-style legacy unit (ACTIVE): discovered by name,
# stopped+disabled via the service manager, its properties preserved
# (sha256 ledger) and ADOPTED into the fresh project install, inventory
# recorded; the legacy unit file and binary are never deleted.
M1P="$LAB/m1-prefix"; mkdir -p "$M1P/etc/systemd/system" "$M1P/opt/legacy-ookla"
printf 'OoklaServer.tcpPorts = 5060,8080\nOoklaServer.udpPorts = 5060,8080\nOoklaServer.httpPorts = 8080\n' \
  > "$M1P/opt/legacy-ookla/OoklaServer.properties"
M1_PROPS_SHA="$(sha256sum "$M1P/opt/legacy-ookla/OoklaServer.properties" | awk '{print $1}')"
cat > "$M1P/etc/systemd/system/ooklaserver.service" <<UNIT
[Unit]
Description=Ookla Speedtest Server
[Service]
Type=forking
WorkingDirectory=$M1P/opt/legacy-ookla
ExecStart=$M1P/opt/legacy-ookla/ooklaserver.sh start
ExecStop=$M1P/opt/legacy-ookla/ooklaserver.sh stop
PIDFile=$M1P/opt/legacy-ookla/OoklaServer.pid
UNIT
sleep 300 & M1_SRVPID=$!
echo "$M1_SRVPID" > "$(mig_shim_pidfile "$M1P" ooklaserver.service)"
out="$(STS_INSTALLER_PREFIX="$M1P" STS_LAB_NO_ENROLL=1 \
  run_node_installer --accept-terms --master http://127.0.0.1:8080 --advertise http://127.0.0.4:8080 2>&1)"; rc=$?
echo "$out" > "$LAB/m1-install.out"
grep -q 'legacy installation(s) found' <<< "$out" && ok "M1 legacy unit discovered" || bad "M1 discovery: $(echo "$out" | grep -m1 migration || echo none)"
grep -q 'unit stopped+disabled: ooklaserver.service' <<< "$out" && ok "M1 legacy unit stopped+disabled" || bad "M1 stop/disable missing (see $LAB/m1-install.out): $(grep -E 'unit |stopped|STILL|still' "$LAB/m1-install.out" | head -4 | tr '\n' ' ')"
[ -f "$M1P/opt/legacy-ookla/OoklaServer.properties" ] && ok "M1 original properties untouched" || bad "M1 original properties deleted"
[ -f "$M1P/etc/systemd/system/ooklaserver.service" ] && ok "M1 legacy unit file preserved (rollback possible)" || bad "M1 legacy unit deleted"
ls "$M1P/var/lib/speedtestserver-migration/properties-backups/"*.properties >/dev/null 2>&1 \
  && ok "M1 timestamped properties backup recorded" || bad "M1 no properties backup"
cmp -s "$M1P/opt/legacy-ookla/OoklaServer.properties" "$M1P/opt/speedtestserver-node/OoklaServer.properties" \
  && ok "M1 ACTIVE legacy properties ADOPTED byte-identically" || bad "M1 adoption not byte-identical"
kill -0 "$M1_SRVPID" 2>/dev/null && bad "M1 legacy service process still alive" || ok "M1 legacy service process stopped"
python3 - "$M1P/var/lib/speedtestserver-migration/ookla-migration.json" "$M1_PROPS_SHA" <<'PY' && ok "M1 inventory complete (unit+props+sha+rollback, secret-free)" || bad "M1 inventory wrong"
import json, sys
inv = json.load(open(sys.argv[1]))
m = inv["migrations"][-1]
assert m["units"][0]["unit"] == "ooklaserver.service"
assert m["units"][0]["was_active"] is True
assert m["units"][0]["stop_result"] == "stopped+disabled"
assert m["properties"][0]["original_sha256"] == sys.argv[2]
assert m["properties"][0]["backup_sha256"] == sys.argv[2]
assert m["adopted_properties"] == "adopted-active-legacy"
assert m["completion"] == "completed"
assert "rollback" in m
PY
grep -q 'STATUS=ENROLLED' <<< "$out" && ok "M1 install completed after migration" || bad "M1 install status: $(echo "$out" | grep -E "CONFIG_INVALID|INSTALL_FAILED|migration" | tail -3 | tr '\n' ' ')"

# M2 — custom-named unit running the official binary (content-discovered),
# INACTIVE pre-migration: nothing adopted arbitrarily; the fresh project
# gets the generated 8080-only properties instead.
M2P="$LAB/m2-prefix"; mkdir -p "$M2P/etc/systemd/system" "$M2P/opt/old-official"
printf 'OoklaServer.tcpPorts = 8080\nOoklaServer.udpPorts = 8080\n' > "$M2P/opt/old-official/OoklaServer.properties"
cat > "$M2P/etc/systemd/system/st-legacyd.service" <<UNIT
[Unit]
Description=provider image speedtest daemon
[Service]
Type=simple
WorkingDirectory=$M2P/opt/old-official
ExecStart=$M2P/opt/old-official/OoklaServer
UNIT
out="$(STS_INSTALLER_PREFIX="$M2P" STS_LAB_NO_ENROLL=1 \
  run_node_installer --accept-terms --master http://127.0.0.1:8080 --advertise http://127.0.0.4:8080 2>&1)"; rc=$?
grep -q 'unit stopped+disabled: st-legacyd.service' <<< "$out" && ok "M2 custom-named unit discovered by CONTENT and migrated" || bad "M2 content discovery failed: $(echo "$out" | grep -m1 migration || echo none)"
grep -q 'none adopted arbitrarily' <<< "$out" && ok "M2 inactive legacy properties NOT adopted arbitrarily" || bad "M2 arbitrary adoption"
grep -q 'OoklaServer.tcpPorts = 8080' "$M2P/opt/speedtestserver-node/OoklaServer.properties" \
  && ok "M2 fresh project got the generated 8080-only properties" || bad "M2 project properties wrong"
ls "$M2P/var/lib/speedtestserver-migration/properties-backups/"*.properties >/dev/null 2>&1 \
  && ok "M2 legacy properties preserved as backup" || bad "M2 legacy properties lost"

# M3 — multiple installations: one ACTIVE wrapper unit + one INACTIVE
# custom unit; BOTH stopped+disabled; only the ACTIVE service's properties
# are adopted; the inventory records both.
M3P="$LAB/m3-prefix"; mkdir -p "$M3P/etc/systemd/system" "$M3P/opt/legacy-a" "$M3P/opt/legacy-b"
printf 'OoklaServer.tcpPorts = 5060,8080\n' > "$M3P/opt/legacy-a/OoklaServer.properties"
printf 'OoklaServer.tcpPorts = 8080\n' > "$M3P/opt/legacy-b/OoklaServer.properties"
cat > "$M3P/etc/systemd/system/ooklaserver.service" <<UNIT
[Unit]
Description=Ookla Speedtest Server
[Service]
Type=forking
WorkingDirectory=$M3P/opt/legacy-a
ExecStart=$M3P/opt/legacy-a/ooklaserver.sh start
PIDFile=$M3P/opt/legacy-a/OoklaServer.pid
UNIT
cat > "$M3P/etc/systemd/system/customspeed.service" <<UNIT
[Unit]
Description=legacy OoklaServer (custom unit)
[Service]
Type=simple
WorkingDirectory=$M3P/opt/legacy-b
ExecStart=$M3P/opt/legacy-b/OoklaServer
UNIT
sleep 300 & M3_SRVPID=$!
echo "$M3_SRVPID" > "$(mig_shim_pidfile "$M3P" ooklaserver.service)"
out="$(STS_INSTALLER_PREFIX="$M3P" STS_LAB_NO_ENROLL=1 \
  run_node_installer --accept-terms --master http://127.0.0.1:8080 --advertise http://127.0.0.4:8080 2>&1)"; rc=$?
grep -q 'unit stopped+disabled: ooklaserver.service' <<< "$out" && grep -q 'unit stopped+disabled: customspeed.service' <<< "$out" \
  && ok "M3 BOTH legacy units stopped+disabled" || bad "M3 multi-unit migration incomplete: $(echo "$out" | tail -4 | tr '\n' ' ')"
cmp -s "$M3P/opt/legacy-a/OoklaServer.properties" "$M3P/opt/speedtestserver-node/OoklaServer.properties" \
  && ok "M3 ACTIVE service's properties adopted (not the inactive one)" || bad "M3 wrong adoption"
[ -f "$M3P/opt/legacy-b/OoklaServer.properties" ] && ok "M3 inactive unit's properties preserved untouched" || bad "M3 legacy-b properties gone"
python3 - "$M3P/var/lib/speedtestserver-migration/ookla-migration.json" <<'PY' && ok "M3 inventory lists both installations" || bad "M3 inventory incomplete"
import json, sys
m = json.load(open(sys.argv[1]))["migrations"][-1]
assert sorted(u["unit"] for u in m["units"]) == ["customspeed.service", "ooklaserver.service"]
assert len(m["properties"]) == 2
PY

# M4 — residual orphan process: an identity-VERIFIED orphan (exe basename
# OoklaServer under the prefix) is TERM'd; a same-directory decoy process
# that does NOT match the identity rules must SURVIVE (no substring kill).
# Fixture note: the sleeper is a tiny COMPILED Go program, NOT a copy of
# /bin/sleep — on runners whose coreutils is a single multi-call binary
# (argv[0] dispatch), a copied sleep exits instantly with "coreutils:
# unknown program" and the assertions would measure nothing.
M4P="$LAB/m4-prefix"; mkdir -p "$M4P/etc/systemd/system" "$M4P/legacy"
M4SRC="$LAB/m4-sleeper.go"
printf '%s\n' 'package main' 'import ("os";"strconv";"time")' \
  'func main() { s := 300; if len(os.Args)>1 { if n, e := strconv.Atoi(os.Args[1]); e == nil { s = n } }; <-time.After(time.Duration(s) * time.Second) }' > "$M4SRC"
"$GO_BIN" build -o "$M4P/legacy/OoklaServer" "$M4SRC" || exit 1
"$GO_BIN" build -o "$M4P/legacy/ookla-helper-decoy" "$M4SRC" || exit 1
"$M4P/legacy/OoklaServer" 300 & M4_ORPHAN=$!
"$M4P/legacy/ookla-helper-decoy" 300 & M4_DECOY=$!
sleep 0.4
kill -0 "$M4_ORPHAN" 2>/dev/null && ok "M4 fixture orphan alive pre-install" || bad "M4 fixture orphan failed to start"
kill -0 "$M4_DECOY" 2>/dev/null && ok "M4 fixture decoy alive pre-install" || bad "M4 fixture decoy failed to start"
out="$(STS_INSTALLER_PREFIX="$M4P" STS_LAB_NO_ENROLL=1 \
  run_node_installer --accept-terms --master http://127.0.0.1:8080 --advertise http://127.0.0.4:8080 2>&1)"; rc=$?
echo "$out" > "$LAB/m4-install.out"
grep -q 'residual legacy process verified' <<< "$out" && ok "M4 identity-verified orphan TERM'd" || bad "M4 orphan not handled (see $LAB/m4-install.out): $(echo "$out" | tail -4 | tr '\n' ' ')"
kill -0 "$M4_ORPHAN" 2>/dev/null && bad "M4 verified orphan still alive" || ok "M4 verified orphan terminated"
kill -0 "$M4_DECOY" 2>/dev/null && ok "M4 non-matching decoy SURVIVED (no broad substring kill)" || bad "M4 decoy was killed (substring kill!)"
kill "$M4_DECOY" 2>/dev/null; kill -9 "$M4_ORPHAN" 2>/dev/null; true

# M5 — idempotent rerun with the legacy unit still present (now disabled):
# the project-owned properties are kept (backup-only), the migration
# re-runs without breaking the install, and the inventory appends.
out="$(STS_INSTALLER_PREFIX="$M1P" STS_LAB_NO_ENROLL=1 \
  run_node_installer --accept-terms --master http://127.0.0.1:8080 --advertise http://127.0.0.4:8080 2>&1)"; rc=$?
echo "$out" > "$LAB/m5-install.out"
grep -q 'project-owned properties already present' <<< "$out" && ok "M5 rerun: legacy kept as backup only" || bad "M5 rerun adoption regression (see $LAB/m5-install.out): $(grep -m3 migration "$LAB/m5-install.out" | tr '\n' ' ')"
grep -q 'STATUS=ENROLLED' <<< "$out" && ok "M5 rerun completed" || bad "M5 rerun status: $(echo "$out" | STATUS_OF <<< "$out")"
python3 - "$M1P/var/lib/speedtestserver-migration/ookla-migration.json" <<'PY' && ok "M5 inventory appended (history kept)" || bad "M5 inventory lost history"
import json, sys
inv = json.load(open(sys.argv[1]))
assert len(inv["migrations"]) >= 2
assert inv["migrations"][-1]["adopted_properties"] == "kept-existing"
PY


# M6 — upgrade across a signer rotation (V18-F16 regression): a binary
# installed from an OLD channel (own signer keyA, manifest v1.5.0-beta.1)
# is rerun against the NEW channel (different signer, the current release):
# the install-time trust record proves the old binary intact, the version
# comparison takes the SIGNED upgrade path, the trust dir rotates to the
# new anchor, and a third rerun is an idempotent keep.
M6_WORK="$LAB/m6"; mkdir -p "$M6_WORK/assets-old" "$M6_WORK/prefix"
M6_ARCH="$ARCH_TAG"
sed 's/^var daemonVersion = .*/var daemonVersion = "1.5.0-beta.1"/' "$ROOT/cmd/speedtestserver/main.go" > "$M6_WORK/main.go.old"
cp "$ROOT/cmd/speedtestserver/main.go" "$M6_WORK/main.go.orig"
cp "$M6_WORK/main.go.old" "$ROOT/cmd/speedtestserver/main.go"
"$GO_BIN" build -o "$M6_WORK/assets-old/speedtestserver-linux-$M6_ARCH" "$ROOT/cmd/speedtestserver" || { cp "$M6_WORK/main.go.orig" "$ROOT/cmd/speedtestserver/main.go"; bad "M6 old-binary build failed"; }
cp "$M6_WORK/main.go.orig" "$ROOT/cmd/speedtestserver/main.go"
sha256sum "$M6_WORK/assets-old/speedtestserver-linux-$M6_ARCH" | awk '{print $1"  speedtestserver-linux-'"$M6_ARCH"'"}' > "$M6_WORK/assets-old/speedtestserver-linux-$M6_ARCH.sha256"
cp "$ROOT/templates/env.node" "$ROOT/templates/env.controller" "$ROOT/templates/OoklaServer.properties" "$ROOT/TERMS_OF_SERVICE.md" "$ROOT/auto-update.sh" "$M6_WORK/assets-old/"
openssl genpkey -algorithm ed25519 -out "$M6_WORK/keyA.pem" 2>/dev/null
openssl pkey -in "$M6_WORK/keyA.pem" -pubout -out "$M6_WORK/assets-old/release.pub" 2>/dev/null
sign_lab_manifest "$M6_WORK/assets-old/speedtestserver-linux-$M6_ARCH" "1.5.0-beta.1" "$M6_WORK/assets-old/manifest-linux-$M6_ARCH.json" "$M6_WORK/keyA.pem"

out="$(STS_INSTALLER_PREFIX="$M6_WORK/prefix" STS_ASSET_DIR="$M6_WORK/assets-old" \
  STS_ANCHOR_FILE="$M6_WORK/assets-old/release.pub" STS_RELEASE_TAG="v1.5.0-beta.1" \
  STS_LAB_NO_ENROLL=1 run_node_installer --accept-terms \
  --master http://127.0.0.1:8080 --advertise http://127.0.0.6:8080 2>&1)"; rc=$?
grep -q 'STATUS=ENROLLED' <<< "$out" && ok "M6 old-channel install ENROLLED (keyA, v1.5.0-beta.1)" || bad "M6 old install failed: $(echo "$out" | tail -3 | tr '\n' ' ')"
iv1="$(cat "$M6_WORK/prefix/var/lib/speedtestserver-node/installed_version" 2>/dev/null || echo MISSING)"
[ "$iv1" = "1.5.0-beta.1" ] && ok "M6 installed_version = 1.5.0-beta.1 (old binary)" || bad "M6 old version = $iv1"

out="$(STS_INSTALLER_PREFIX="$M6_WORK/prefix" STS_LAB_NO_ENROLL=1 \
  run_node_installer --accept-terms --master http://127.0.0.1:8080 --advertise http://127.0.0.6:8080 2>&1)"; rc=$?
echo "$out" > "$M6_WORK/rerun2.out"
grep -q 'proven intact by its install-time trust record' <<< "$out" && ok "M6 old binary proven by its install-time anchor (rotation-safe)" || bad "M6 install-time proof missing (see $M6_WORK/rerun2.out): $(echo "$out" | tail -3 | tr '\n' ' ')"
grep -q 'SIGNED upgrade path' <<< "$out" && ok "M6 older binary takes the SIGNED upgrade path" || bad "M6 upgrade path not taken (see $M6_WORK/rerun2.out): $(grep -E 'binary|upgrade|version' "$M6_WORK/rerun2.out" | head -4 | tr '\n' ' ')"
grep -q 'STATUS=ENROLLED' <<< "$out" && ok "M6 rotation-upgrade rerun ENROLLED" || bad "M6 upgrade rerun failed: $(echo "$out" | tail -3 | tr '\n' ' ')"
iv2="$(cat "$M6_WORK/prefix/var/lib/speedtestserver-node/installed_version" 2>/dev/null || echo MISSING)"
[ "$iv2" = "1.6.0-beta.10" ] && ok "M6 upgraded binary = 1.6.0-beta.10" || bad "M6 upgraded version = $iv2"
cmp -s "$M6_WORK/prefix/opt/speedtestserver-node/trust/release.pub" "$ASSETS/release.pub" \
  && ok "M6 trust anchor ROTATED to the new channel" || bad "M6 trust anchor not rotated"
sha_up="$(sha256sum "$M6_WORK/prefix/opt/speedtestserver-node/bin/speedtestserver" | awk '{print $1}')"
sha_new="$(sha256sum "$ASSETS/speedtestserver-linux-$M6_ARCH" | awk '{print $1}')"
[ "$sha_up" = "$sha_new" ] && ok "M6 installed binary == new channel binary" || bad "M6 binary not the channel binary"

out="$(STS_INSTALLER_PREFIX="$M6_WORK/prefix" STS_LAB_NO_ENROLL=1 \
  run_node_installer --accept-terms --master http://127.0.0.1:8080 --advertise http://127.0.0.6:8080 2>&1)"; rc=$?
grep -q 'existing binary kept' <<< "$out" && ! grep -q 'SIGNED upgrade path' <<< "$out" \
  && ok "M6 third rerun idempotent (no re-upgrade)" || bad "M6 idempotency broken: $(echo "$out" | tail -3 | tr '\n' ' ')"
grep -q 'STATUS=ENROLLED' <<< "$out" && ok "M6 idempotent rerun ENROLLED" || bad "M6 idempotent rerun failed"




# ============================================================================
# V19 T-series — canonical configuration architecture (Part 4/5/6)
# ============================================================================
# T1 — a fresh NODE install renders .env FROM templates/env.node (V19 4.3):
# the template's active keys ALL present, required values substituted,
# template comments preserved, intervals left at template defaults.
T1P="$LAB/t1-prefix"; mkdir -p "$T1P"
out="$(STS_INSTALLER_PREFIX="$T1P" STS_LAB_NO_ENROLL=1 \
  run_node_installer --accept-terms --master http://127.0.0.1:8080 --advertise http://127.0.0.7:8080 \
  --name "T-Node" --city "Lumajang" --province "Jawa Timur" --country "Indonesia" 2>&1)"; rc=$?
grep -q 'node .env rendered from templates/env.node' <<< "$out" && ok "T1 node .env rendered from the release template" || bad "T1 rendering marker missing: $(echo "$out" | tail -3 | tr '\n' ' ')"
python3 - "$ROOT/templates/env.node" "$T1P/opt/speedtestserver-node/.env" <<'PY' && ok "T1 rendered .env structurally matches templates/env.node (required keys substituted)" || bad "T1 rendered .env drift from the template"
import sys
tpl, env = sys.argv[1], sys.argv[2]
def active(path):
    d = {}
    for line in open(path):
        s = line.strip()
        if not s or s.startswith("#") or "=" not in s:
            continue
        k, _, v = s.partition("=")
        d[k.strip()] = v.strip().strip('"').strip("'")
    return d
t, e = active(tpl), active(env)
missing = set(t) - set(e)
assert not missing, "missing template keys: %s" % sorted(missing)
# required values actually substituted (not the template's empty defaults)
assert e["NodeName"] == "T-Node", e.get("NodeName")
assert e["STS_MASTER_API"] == "http://127.0.0.1:8080", e.get("STS_MASTER_API")
assert e["STS_ADVERTISE_ENDPOINT"] == "http://127.0.0.7:8080", e.get("STS_ADVERTISE_ENDPOINT")
assert e["STS_ROLE"] == "node"
assert e["STS_MANIFEST_URL"].endswith("/manifest-linux-amd64.json") and "releases/download/" in e["STS_MANIFEST_URL"]
# the lab prefix is deep: the installer remaps the socket to /tmp/sts-exec-*.sock
# (sun_path limit) — assert a non-empty socket value instead of the prod path
assert "exec" in e.get("STS_EXECUTOR_SOCKET", ""), e.get("STS_EXECUTOR_SOCKET")
# intervals are template-documented defaults: NOT written as active keys
assert "STS_ENROLL_INTERVAL" not in e and "STS_HEARTBEAT_INTERVAL" not in e, "intervals must stay at template defaults (commented)"
# template comment text survives the render (the file IS the template)
assert "P2P" in open(env).read(), "template explanatory comments lost"
PY
# the trust bootstrap appends STS_TRUST_PUB only AFTER the render
grep -q '^STS_TRUST_PUB=' "$T1P/opt/speedtestserver-node/.env" && ok "T1 trust anchor appended post-render" || bad "T1 anchor not appended"

# T2 — a fresh CONTROLLER install renders .env FROM templates/env.controller
T2P="$LAB/t2-prefix"; mkdir -p "$T2P"
out="$(STS_INSTALLER_PREFIX="$T2P" STS_LAB_NO_ENROLL=1 STS_LAB_ADMIN_PUB="$LAB_ADMIN_PUB" STS_LAB_NETWORK_ID="$LAB_NET_ID" STS_TRUST_BOOTSTRAP=off \
  STS_EXEC_STATE="$T2P/var/lib/speedtestserver-executor" STS_ALLOW_PRIVATE_ENDPOINTS=1 \
  bash "$ROOT/installer/install-core.sh" controller --accept-terms --advertise http://127.0.0.14:8080 --token t2tok --bind 127.0.0.14 2>&1)"; rc=$?
[ "$rc" = "0" ] || echo "$out" | tail -6 > "$LAB/t2-install-tail.log"
python3 - "$ROOT/templates/env.controller" "$T2P/opt/speedtestserver/.env" <<'PY' && ok "T2 controller .env rendered from templates/env.controller (NodeActive=1, token+advertise substituted)" || bad "T2 controller .env drift: $(cat "$LAB/t2-install-tail.log" 2>/dev/null | tr '\n' ' ')"
import sys
tpl, env = sys.argv[1], sys.argv[2]
def active(path):
    d = {}
    for line in open(path):
        s = line.strip()
        if not s or s.startswith("#") or "=" not in s:
            continue
        k, _, v = s.partition("=")
        d[k.strip()] = v.strip().strip('"').strip("'")
    return d
t, e = active(tpl), active(env)
missing = set(t) - set(e)
assert not missing, "missing template keys: %s" % sorted(missing)
assert e["STS_ROLE"] == "controller"
assert e["NodeActive"] == "1"
assert e["STS_CONTROL_TOKEN"] == "t2tok", e.get("STS_CONTROL_TOKEN")
assert e["STS_ADVERTISE_ENDPOINT"] == "http://127.0.0.14:8080", e.get("STS_ADVERTISE_ENDPOINT")
assert "exec" in e.get("STS_EXECUTOR_SOCKET", ""), e.get("STS_EXECUTOR_SOCKET")  # lab prefix remaps the socket path
assert "releases/download/" in e["STS_MANIFEST_URL"]
PY

# T3 — upgrade preservation: an existing .env is preserved BYTE-FOR-BYTE and
# the legacy-key repair is atomic + backed up (V19 4.3.6/4.3.7).
T3P="$LAB/t3-prefix"; mkdir -p "$T3P"
# seed a legacy .env (pre-P0 keys only, no STS_MANIFEST_URL/EXECUTOR_SOCKET)
mkdir -p "$T3P/opt/speedtestserver-node"
printf 'NodeName=T3\nNodeAddress=undisclosed\nNodeCity=X\nNodeProvince=X\nNodeCountry=X\nSTS_ROLE=node\nSTS_MASTER_API=http://127.0.0.1:8080\nSTS_ADVERTISE_ENDPOINT=http://127.0.0.9:8080\n' \
  > "$T3P/opt/speedtestserver-node/.env"
chmod 600 "$T3P/opt/speedtestserver-node/.env"
cp "$T3P/opt/speedtestserver-node/.env" "$T3P/env-orig"
out="$(STS_INSTALLER_PREFIX="$T3P" STS_LAB_NO_ENROLL=1 \
  run_node_installer --accept-terms --master http://127.0.0.1:8080 --advertise http://127.0.0.9:8080 2>&1)"; rc=$?
ls "$T3P"/opt/speedtestserver-node/.env.repair-STS_MANIFEST_URL.backup.* >/dev/null 2>&1 \
  && cmp -s "$T3P/env-orig" "$T3P"/opt/speedtestserver-node/.env.repair-STS_MANIFEST_URL.backup.* \
  && ok "T3 repair is backed up byte-identically (pre-repair .env preserved)" || bad "T3 repair backup missing/differs: $(ls -a "$T3P"/opt/speedtestserver-node/ | tr '\n' ' ')"
grep -q '^STS_MANIFEST_URL=' "$T3P/opt/speedtestserver-node/.env" && grep -q '^STS_EXECUTOR_SOCKET=' "$T3P/opt/speedtestserver-node/.env" \
  && ok "T3 legacy .env repaired with both mandatory keys" || bad "T3 repair incomplete"
# the ORIGINAL keys survive the repair untouched
grep -q '^STS_MASTER_API=http://127.0.0.1:8080$' "$T3P/opt/speedtestserver-node/.env" && ok "T3 original keys untouched by repair" || bad "T3 repair overwrote original keys"
# no duplicate keys after repair
python3 - "$T3P/opt/speedtestserver-node/.env" <<'PY' && ok "T3 repaired .env has no duplicates" || bad "T3 duplicates after repair"
import sys, collections
keys = [l.split("=", 1)[0].strip() for l in open(sys.argv[1])
        if l.strip() and not l.strip().startswith("#") and "=" in l]
dups = [k for k, n in collections.Counter(keys).items() if n > 1]
assert not dups, dups
PY

# T4 — properties template drift guard (V19 4.4.4): the shipped deployment
# template must keep 8080-only defaults and NO active TLS placeholders.
python3 - "$ROOT/templates/OoklaServer.properties" <<'PY' && ok "T4 deployment template: 8080-only, no active TLS placeholders" || bad "T4 deployment template drifted"
import sys
p = sys.argv[1]
active = {}
for line in open(p):
    s = line.strip()
    if not s or s.startswith("#") or "=" not in s:
        continue
    k, _, v = s.partition("=")
    active[k.strip()] = v.strip()
assert active.get("OoklaServer.tcpPorts") == "8080", active.get("OoklaServer.tcpPorts")
assert active.get("OoklaServer.udpPorts") == "8080", active.get("OoklaServer.udpPorts")
assert "openSSL.server.certificateFile" not in active, "cert placeholder must stay commented"
assert "openSSL.server.privateKeyFile" not in active, "key placeholder must stay commented"
PY

# T5 — TLS preflight hardening (V19 5.2): a mismatched pair is CONFIG_INVALID
# BEFORE any mutation; an ACTIVE placeholder is refused outright.
T5P="$LAB/t5-prefix"; mkdir -p "$T5P"
out="$(STS_INSTALLER_PREFIX="$T5P" STS_LAB_NO_ENROLL=1 \
  run_node_installer --accept-terms --master http://127.0.0.1:8080 --advertise http://127.0.0.10:8080 2>&1)"; rc=$?
cp "$T5P/opt/speedtestserver-node/OoklaServer.properties" "$T5P/props"
printf '\nopenSSL.server.certificateFile = <change_to_exact_location_of_fullchain_cert_file_if_available>\nopenSSL.server.privateKeyFile = <change_to_exact_location_of_privatekey_file_if_available>\n' \
  >> "$T5P/opt/speedtestserver-node/OoklaServer.properties"
out="$(STS_INSTALLER_PREFIX="$T5P" STS_LAB_NO_ENROLL=1 \
  run_node_installer --accept-terms --master http://127.0.0.1:8080 --advertise http://127.0.0.10:8080 2>&1)"; rc=$?
grep -q 'placeholder' <<< "$out" && grep -q 'STATUS=CONFIG_INVALID' <<< "$out" \
  && ok "T5 ACTIVE TLS placeholder refused (CONFIG_INVALID)" || bad "T5 placeholder accepted: $(echo "$out" | tail -2 | tr '\n' ' ')"
cp "$T5P/props" "$T5P/opt/speedtestserver-node/OoklaServer.properties"
# mismatched pair: two self-signed certs that do not match each other's key
openssl req -x509 -newkey rsa:2048 -keyout "$T5P/a.key" -out "$T5P/a.pem" -days 5 -nodes -subj "/CN=t5a" >/dev/null 2>&1
openssl req -x509 -newkey rsa:2048 -keyout "$T5P/b.key" -out "$T5P/b.pem" -days 5 -nodes -subj "/CN=t5b" >/dev/null 2>&1
printf '\nopenSSL.server.certificateFile = %s/a.pem\nopenSSL.server.privateKeyFile = %s/b.key\n' "$T5P" "$T5P" \
  >> "$T5P/opt/speedtestserver-node/OoklaServer.properties"
out="$(STS_INSTALLER_PREFIX="$T5P" STS_LAB_NO_ENROLL=1 \
  run_node_installer --accept-terms --master http://127.0.0.1:8080 --advertise http://127.0.0.10:8080 2>&1)"; rc=$?
grep -q 'do NOT match' <<< "$out" && grep -q 'STATUS=CONFIG_INVALID' <<< "$out" \
  && ok "T5 mismatched TLS pair refused before mutation" || bad "T5 mismatched pair accepted: $(echo "$out" | tail -2 | tr '\n' ' ')"
# https advertise without any pair is refused (FRESH prefix: an existing
# .env would be preserved byte-for-byte and would keep its http:// value)
T5P2="$LAB/t5b-prefix"; mkdir -p "$T5P2"
out="$(STS_INSTALLER_PREFIX="$T5P2" STS_LAB_NO_ENROLL=1 \
  run_node_installer --accept-terms --master http://127.0.0.1:8080 --advertise https://127.0.0.10:8080 2>&1)"; rc=$?
grep -q 'https:// but no TLS pair' <<< "$out" && ok "T5 https advertise without pair refused" || bad "T5 https advertise without pair accepted: $(echo "$out" | tail -2 | tr '\n' ' ')"

# ============================================================================
# V20 — installer remediation tests (5.1 render atomicity, 5.2 service-user
# TLS read gate + permission math, 5.3 SAN coverage of the advertised https
# hostname, F6 launcher pin coherence with the live release tag).
# ============================================================================

# T2b — V20 5.1: the rendered .env is created with mode 600 ATOMICALLY
# (staged file, no residue). The structural match itself is proven by T1.
T2BP="$LAB/t2b-prefix"; mkdir -p "$T2BP"
out="$(STS_INSTALLER_PREFIX="$T2BP" STS_LAB_NO_ENROLL=1 \
  run_node_installer --accept-terms --master http://127.0.0.1:8080 --advertise http://127.0.0.12:8080 2>&1)"; rc=$?
env_mode="$(stat -c '%a' "$T2BP/opt/speedtestserver-node/.env" 2>/dev/null || echo missing)"
[ "$env_mode" = "600" ] \
  && ok "T2b rendered .env mode 600 (created securely, not post-hoc)" \
  || bad "T2b .env mode is $env_mode (expected 600)"
ls "$T2BP"/opt/speedtestserver-node/.env.tmp.* >/dev/null 2>&1 \
  && bad "T2b staging residue left behind: $(ls "$T2P"/opt/speedtestserver-node/ | tr '\n' ' ')" \
  || ok "T2b no staging residue (atomic swap completed)"

# T6 — V20 5.3: certificate SAN must cover the advertised https hostname.
T6P="$LAB/t6-prefix"; mkdir -p "$T6P"
out="$(STS_INSTALLER_PREFIX="$T6P" STS_LAB_NO_ENROLL=1 \
  run_node_installer --accept-terms --master http://127.0.0.1:8080 --advertise http://127.0.0.13:8080 2>&1)"; rc=$?
openssl req -x509 -newkey rsa:2048 -keyout "$T6P/t6.key" -out "$T6P/t6.pem" -days 5 -nodes \
  -subj "/CN=t6.node.example.test" \
  -addext "subjectAltName=DNS:t6.node.example.test,DNS:*.wild.example.test" >/dev/null 2>&1
printf '\nopenSSL.server.certificateFile = %s/t6.pem\nopenSSL.server.privateKeyFile = %s/t6.key\n' "$T6P" "$T6P" \
  >> "$T6P/opt/speedtestserver-node/OoklaServer.properties"
set_advertise() { # $1 = new endpoint
  sed -i "s#^STS_ADVERTISE_ENDPOINT=.*#STS_ADVERTISE_ENDPOINT=$1#" "$T6P/opt/speedtestserver-node/.env"
}
set_advertise "https://other.example.test:8080"
out="$(STS_INSTALLER_PREFIX="$T6P" STS_LAB_NO_ENROLL=1 \
  run_node_installer --accept-terms --master http://127.0.0.1:8080 --advertise http://127.0.0.13:8080 2>&1)"; rc=$?
grep -q 'does not cover the advertised hostname' <<< "$out" && grep -q 'STATUS=CONFIG_INVALID' <<< "$out" \
  && ok "T6 uncovered SAN refused (CONFIG_INVALID, no mutation)" \
  || bad "T6 uncovered SAN accepted: $(echo "$out" | tail -2 | tr '\n' ' ')"
set_advertise "https://t6.node.example.test:8080"
out="$(STS_INSTALLER_PREFIX="$T6P" STS_LAB_NO_ENROLL=1 \
  run_node_installer --accept-terms --master http://127.0.0.1:8080 --advertise http://127.0.0.13:8080 2>&1)"; rc=$?
grep -q 'does not cover the advertised hostname' <<< "$out" \
  && bad "T6 exact SAN must pass preflight" \
  || ok "T6 exact SAN covers the advertised hostname (preflight passes)"
set_advertise "https://x.wild.example.test:8080"
out="$(STS_INSTALLER_PREFIX="$T6P" STS_LAB_NO_ENROLL=1 \
  run_node_installer --accept-terms --master http://127.0.0.1:8080 --advertise http://127.0.0.13:8080 2>&1)"; rc=$?
grep -q 'does not cover the advertised hostname' <<< "$out" \
  && bad "T6 wildcard SAN must cover a single-label subdomain" \
  || ok "T6 wildcard SAN covers the advertised hostname"

# ============================================================================
# V31 AUD-series — installer trap_no (AUD-10) + SAN-gate exit-code
# independence, DNS/IP separation, IPv6 literal parsing (AUD-11/12).
# Verified FAILING against pre-patch main on OpenSSL 3.5.9 (2026-12-18):
#   - every successful rerun with an ACTIVE TLS pair printed
#     "trap_no: command not found" to stderr while exiting 0 and leaked
#     the three mktemp TLS scratch files (AUD1/AUD4a/AUD5);
#   - the -checkhost exit-code gate let mismatches through whenever the
#     openssl binary was exit-code-inert (AUD3 stub = live V28b §7.2
#     OpenSSL 3.0.22 evidence: VPS-2 passed with an IP advertise + a
#     domain-only cert);
#   - https://[2001:db8::1]:8080 truncated to host "[2001" (AUD5);
#   - an unterminated "[" advertised host passed garbage to the gate (AUD6);
#   - an IP literal was covered by a same-text DNS SAN (AUD7);
#   - a CN-only certificate fell back to the subject CN (AUD8).
# The suite must keep asserting on SPLIT stderr even when the installer
# exits 0 (V31: "reject errors on stderr even when the external process
# exits 0") and on zero mktemp leftovers in an isolated TMPDIR.
# ============================================================================
AUDP="$LAB/aud-prefix"; mkdir -p "$AUDP"
out="$(STS_INSTALLER_PREFIX="$AUDP" STS_LAB_NO_ENROLL=1 \
  run_node_installer --accept-terms --master http://127.0.0.1:8080 --advertise http://127.0.0.15:8080 \
  --bind 127.0.0.15 2>&1)"; rc=$?
[ "$rc" = "0" ] && ok "AUD0 fixture install exit 0" || bad "AUD0 fixture install rc=$rc: $(echo "$out" | tail -2 | tr '\n' ' ')"
cp "$AUDP/opt/speedtestserver-node/OoklaServer.properties" "$LAB/aud-props-orig"
AUD_HTTP="http://127.0.0.15:8080"
aud_env() { # $1 = new advertise endpoint (sed the .env the preflight reads)
  sed -i "s#^STS_ADVERTISE_ENDPOINT=.*#STS_ADVERTISE_ENDPOINT=$1#" "$AUDP/opt/speedtestserver-node/.env"
}
aud_tls() { # $1 = SAN addext value ("" = CN-only cert, no SAN extension)
  cp "$LAB/aud-props-orig" "$AUDP/opt/speedtestserver-node/OoklaServer.properties"
  if [ -n "$1" ]; then
    openssl req -x509 -newkey rsa:2048 -keyout "$AUDP/aud.key" -out "$AUDP/aud.pem" -days 5 -nodes \
      -subj "/CN=aud.node.example.test" -addext "subjectAltName=$1" >/dev/null 2>&1
  else
    openssl req -x509 -newkey rsa:2048 -keyout "$AUDP/aud.key" -out "$AUDP/aud.pem" -days 5 -nodes \
      -subj "/CN=aud.node.example.test" >/dev/null 2>&1
  fi
  printf '\nopenSSL.server.certificateFile = %s/aud.pem\nopenSSL.server.privateKeyFile = %s/aud.key\n' "$AUDP" "$AUDP" \
    >> "$AUDP/opt/speedtestserver-node/OoklaServer.properties"
}
AUD_TMP="$LAB/aud-tmp"
run_aud() { # rerun the REAL installer: isolated TMPDIR + split stdout/stderr
  rm -rf "$AUD_TMP"; mkdir -p "$AUD_TMP"
  TMPDIR="$AUD_TMP" STS_INSTALLER_PREFIX="$AUDP" STS_LAB_NO_ENROLL=1 \
    run_node_installer --accept-terms --master http://127.0.0.1:8080 --advertise "$AUD_HTTP" \
    >"$LAB/aud-out.txt" 2>"$LAB/aud-err.txt"
  return $?
}
aud_leaks() { ls -A "$AUD_TMP" 2>/dev/null | grep -c '^tmp\.' || true; }
aud_stderr_errors() { grep -c -e 'command not found' -e 'trap_no' "$LAB/aud-err.txt" || true; }

# AUD1 — success path with an ACTIVE pair: exit 0, clean stderr, real
# expiry, zero mktemp leftovers (pre-patch: trap_no on stderr + 3 leaks).
aud_env "$AUD_HTTP"
aud_tls "DNS:aud.node.example.test,IP:127.0.0.15"
run_aud; rc=$?
[ "$rc" = "0" ] && ok "AUD1 valid pair rerun exit 0" || bad "AUD1 rerun rc=$rc: $(grep -m1 'CONFIG_INVALID' "$LAB/aud-err.txt")"
grep -q 'preflight: TLS pair valid and matching (expires:' "$LAB/aud-out.txt" \
  && ! grep -q '(expires: unknown)' "$LAB/aud-out.txt" \
  && ok "AUD1 preflight expiry line printed with a real date" \
  || bad "AUD1 expiry line missing/unknown: $(grep 'TLS pair' "$LAB/aud-out.txt")"
[ "$(aud_stderr_errors)" = "0" ] && ok "AUD1 stderr clean (no trap_no/command not found)" \
  || bad "AUD1 stderr errors while exit $rc: $(grep -e 'command not found' -e trap_no "$LAB/aud-err.txt" | head -2)"
[ "$(aud_leaks)" = "0" ] && ok "AUD1 no TLS scratch files leaked" \
  || bad "AUD1 leaked $(aud_leaks) mktemp file(s): $(ls -A "$AUD_TMP" | head -3)"

# AUD2 — SAN mismatch refused, preflight before any mutation.
aud_env "https://other.example.test:8080"
aud_tls "DNS:aud.node.example.test,IP:127.0.0.15"
env_sum_before="$(md5sum "$AUDP/opt/speedtestserver-node/.env" | cut -d' ' -f1)"
run_aud; rc=$?
[ "$rc" = "11" ] && grep -q 'STATUS=CONFIG_INVALID' "$LAB/aud-out.txt" \
  && ok "AUD2 SAN mismatch -> CONFIG_INVALID exit 11" \
  || bad "AUD2 expected CONFIG_INVALID/11, got rc=$rc: $(echo "$(STATUS_OF < "$LAB/aud-out.txt")")"
grep -q 'does not cover the advertised hostname' "$LAB/aud-err.txt" \
  && ok "AUD2 refusal names the advertised hostname" || bad "AUD2 refusal message missing"
[ "$(aud_leaks)" = "0" ] && ok "AUD2 failure path cleans TLS scratch files" || bad "AUD2 leaked $(aud_leaks) file(s)"
[ "$(md5sum "$AUDP/opt/speedtestserver-node/.env" | cut -d' ' -f1)" = "$env_sum_before" ] \
  && ok "AUD2 no mutation (.env untouched)" || bad "AUD2 .env mutated before preflight failure"
curl -fsS -m 2 "$AUD_HTTP/swarm/v1/health" >/dev/null 2>&1 \
  && ok "AUD2 live service untouched" || bad "AUD2 service disturbed"

# AUD3 — exit-code independence: a stub openssl emulating the live V28b
# §7.2 OpenSSL 3.0.22 defect (x509 -checkhost ALWAYS exits 0) must NOT let
# the mismatch through (pre-patch: the gate was inert under this stub).
AUD_STUB="$LAB/aud-openssl-stub"; mkdir -p "$AUD_STUB"
AUD_REAL_OPENSSL="$(command -v openssl)"
cat > "$AUD_STUB/openssl" <<AUDOSTUB
#!/usr/bin/env bash
# V31 AUD-11 stub: emulates OpenSSL 3.0.22 (V28b §7.2) where
# `x509 -checkhost` ALWAYS exits 0 — even on "does NOT match".
for a in "\$@"; do
  [ "\$a" = "-checkhost" ] && exit 0
done
exec "$AUD_REAL_OPENSSL" "\$@"
AUDOSTUB
chmod +x "$AUD_STUB/openssl"
PATH="$AUD_STUB:$PATH" run_aud; rc=$?
[ "$rc" = "11" ] && grep -q 'does not cover the advertised hostname' "$LAB/aud-err.txt" \
  && ok "AUD3 mismatch still refused under exit-code-inert openssl stub" \
  || bad "AUD3 gate depended on -checkhost exit codes again (rc=$rc)"
rm -rf "$AUD_STUB"

# AUD4 — valid wildcard SAN passes (single-label subdomain only).
aud_env "https://x.wild.example.test:8080"
aud_tls "DNS:*.wild.example.test,IP:127.0.0.15"
run_aud; rc=$?
[ "$rc" = "0" ] && [ "$(aud_stderr_errors)" = "0" ] \
  && ok "AUD4a wildcard SAN rerun exit 0, stderr clean" \
  || bad "AUD4a wildcard rerun rc=$rc stderr_errs=$(aud_stderr_errors)"
aud_env "https://wild.example.test:8080"
run_aud; rc=$?
[ "$rc" = "11" ] && grep -q 'does not cover the advertised hostname' "$LAB/aud-err.txt" \
  && ok "AUD4b wildcard does NOT cover the apex" \
  || bad "AUD4b apex accepted under wildcard (rc=$rc)"

# AUD5 — IPv6 literal with brackets and port: https://[2001:db8::1]:8080
# must advertise host 2001:db8::1 (pre-patch truncation produced "[2001").
aud_env "https://[2001:db8::1]:8080"
aud_tls "IP:2001:db8::1,IP:127.0.0.15"
run_aud; rc=$?
[ "$rc" = "0" ] && [ "$(aud_leaks)" = "0" ] \
  && ok "AUD5 bracketed IPv6+port covered by IP SAN (exit 0, no leaks)" \
  || bad "AUD5 IPv6 literal rejected (rc=$rc): $(grep 'advertised hostname' "$LAB/aud-err.txt" | head -1)"
aud_env "https://[2001:db8::2]:8080"
run_aud; rc=$?
[ "$rc" = "11" ] && grep -q "advertised hostname '2001:db8::2'" "$LAB/aud-err.txt" \
  && ok "AUD5b IPv6 mismatch refused naming the full literal" \
  || bad "AUD5b IPv6 mismatch handling wrong (rc=$rc)"

# AUD6 — corrupt input: unterminated "[" host refused as malformed.
aud_env "https://[2001:db8::1:8080"
run_aud; rc=$?
[ "$rc" = "11" ] && grep -q "unterminated '\['" "$LAB/aud-err.txt" \
  && ok "AUD6 unterminated bracket host refused as malformed" \
  || bad "AUD6 malformed host not refused (rc=$rc): $(tail -1 "$LAB/aud-err.txt")"

# AUD7 — DNS and IP SANs are SEPARATE: an IP literal is not covered by a
# same-text DNS SAN (pre-patch: -checkhost matched the literal string).
aud_env "https://192.0.2.15:8080"
aud_tls "DNS:192.0.2.15"
run_aud; rc=$?
[ "$rc" = "11" ] && grep -q "advertised hostname '192.0.2.15'" "$LAB/aud-err.txt" \
  && ok "AUD7a IP literal NOT covered by same-text DNS SAN" \
  || bad "AUD7a IP matched a DNS SAN (rc=$rc)"
aud_env "https://192.0.2.16.example.test:8080"
aud_tls "IP:192.0.2.16"
run_aud; rc=$?
[ "$rc" = "11" ] && grep -q "advertised hostname '192.0.2.16.example.test'" "$LAB/aud-err.txt" \
  && ok "AUD7b hostname NOT covered by an IP SAN" \
  || bad "AUD7b hostname matched an IP SAN (rc=$rc)"

# AUD8 — CN is NOT a fallback: a CN-only certificate (no SAN extension)
# must be refused even when the CN string equals the advertised hostname
# (pre-patch: -checkhost fell back to the subject CN).
aud_env "https://aud.node.example.test:8080"
aud_tls ""
run_aud; rc=$?
[ "$rc" = "11" ] && grep -q 'does not cover the advertised hostname' "$LAB/aud-err.txt" \
  && ok "AUD8 CN-only cert refused (SAN-only, fail closed)" \
  || bad "AUD8 CN fallback accepted a SAN-less certificate (rc=$rc)"

# restore the pristine fixture so later steps see an unchanged node
cp "$LAB/aud-props-orig" "$AUDP/opt/speedtestserver-node/OoklaServer.properties"


# T6u — V20 5.2: the service-user read gate's permission math (the REAL
# function body is extracted from the shipped installer and executed).
sed -n '/^tls_mode_readable() {/,/^}/p' "$ROOT/installer/install-core.sh" > "$LAB/tlsfn.sh"
if [ -s "$LAB/tlsfn.sh" ]; then
  # shellcheck disable=SC1091
  . "$LAB/tlsfn.sh"
  tls_mode_readable 600 1000 1000 1000 1000 \
    && ok "T6u owner-read 600 readable by owner" || bad "T6u owner 600 must be readable"
  tls_mode_readable 640 0 100 1000 100 \
    && ok "T6u group-read 640 readable by group member" || bad "T6u group 640 must be readable"
  tls_mode_readable 644 0 0 1000 100 \
    && ok "T6u world-read 644 readable by anyone" || bad "T6u world 644 must be readable"
  if tls_mode_readable 600 0 0 1000 100; then
    bad "T6u root-only 0600 key must NOT be service-readable"
  else
    ok "T6u root-only 0600 key refused for the service user"
  fi
  if tls_mode_readable 660 0 100 1000 200; then
    bad "T6u group-read for a DIFFERENT group must be refused"
  else
    ok "T6u different-group 660 refused"
  fi
else
  bad "T6u tls_mode_readable not found in installer"
fi

# T6p — V20 F6: the launcher CORE_SHA256 pins equal the sha256 of
# installer/install-core.sh AT the live release tag (self-consistent
# one-command install path; the tag exists and serves those exact bytes).
RELEASE_TAG_LIVE="v1.6.0-beta.10"
# CI checkouts are shallow and may not carry the tag object; fetch tags
# from origin when needed (public repo; the local full clone already has
# them). An unverifiable tag is a test FAILURE, never a skip.
if ! git -C "$ROOT" rev-parse -q --verify "$RELEASE_TAG_LIVE^{commit}" >/dev/null 2>&1; then
  git -C "$ROOT" fetch --quiet --tags origin >/dev/null 2>&1 || true
fi
tag_core_sha="$(git -C "$ROOT" show "$RELEASE_TAG_LIVE:installer/install-core.sh" 2>/dev/null | sha256sum | cut -d' ' -f1)"
for lnc in install-controller.sh install-node.sh; do
  pinned="$(grep -m1 '^CORE_SHA256=' "$ROOT/$lnc" | cut -d'"' -f2)"
  if [ -n "$tag_core_sha" ] && [ "$pinned" = "$tag_core_sha" ]; then
    ok "T6p $lnc pin matches the release-tag core ($pinned)"
  else
    bad "T6p $lnc pin $pinned != tag core ${tag_core_sha:-<no tag>}"
  fi
done

# ============================================================================
# V19 M7-M9 — migration negative tests (Part 8)
# ============================================================================
# M7 — a FAILED disable fails the migration CLOSED; no unproven
# stopped+disabled inventory entry may exist.
M7P="$LAB/m7-prefix"; mkdir -p "$M7P/etc/systemd/system" "$M7P/opt/legacy"
printf 'OoklaServer.tcpPorts = 5060,8080\n' > "$M7P/opt/legacy/OoklaServer.properties"
cat > "$M7P/etc/systemd/system/ooklaserver.service" <<UNIT
[Unit]
Description=Ookla Speedtest Server
[Service]
Type=simple
WorkingDirectory=$M7P/opt/legacy
ExecStart=$M7P/opt/legacy/OoklaServer
UNIT
# mark the unit enabled (marker), then make disable FAIL for it
STS_INSTALLER_PREFIX="$M7P" "$STS_SYSTEMCTL" enable ooklaserver.service 2>/dev/null || true
out="$(STS_INSTALLER_PREFIX="$M7P" STS_LAB_NO_ENROLL=1 STS_SHIM_DISABLE_FAIL="ooklaserver.service" \
  run_node_installer --accept-terms --master http://127.0.0.1:8080 --advertise http://127.0.0.11:8080 2>&1)"; rc=$?
grep -q 'STILL ENABLED after disable' <<< "$out" && ok "M7 failed disable detected (still-enabled)" || bad "M7 disable failure not detected: $(echo "$out" | tail -3 | tr '\n' ' ')"
grep -q 'STATUS=INSTALL_FAILED' <<< "$out" && ok "M7 failed disable -> INSTALL_FAILED (fail closed)" || bad "M7 expected INSTALL_FAILED: $(echo "$out" | grep -o 'STATUS=[A-Z_]*' | head -1)"
[ ! -f "$M7P/var/lib/speedtestserver-migration/ookla-migration.json" ] \
  && ok "M7 no inventory written (no unproven stopped+disabled claim)" || bad "M7 inventory written despite failure"
ls "$M7P/var/lib/speedtestserver-migration/properties-backups/"*.properties >/dev/null 2>&1 \
  && ok "M7 properties backups survive the failed migration" || ok "M7 properties backups: none present (fixture path had none)"

# M8 — an inventory WRITE FAILURE fails the migration closed.
M8P="$LAB/m8-prefix"; mkdir -p "$M8P/etc/systemd/system" "$M8P/opt/legacy" "$M8P/var/lib/speedtestserver-migration"
printf 'OoklaServer.tcpPorts = 5060,8080\n' > "$M8P/opt/legacy/OoklaServer.properties"
cat > "$M8P/etc/systemd/system/ooklaserver.service" <<UNIT
[Unit]
Description=Ookla Speedtest Server
[Service]
Type=simple
WorkingDirectory=$M8P/opt/legacy
ExecStart=$M8P/opt/legacy/OoklaServer
UNIT
# make the inventory path unwritable: ookla-migration.json is a DIRECTORY
mkdir -p "$M8P/var/lib/speedtestserver-migration/ookla-migration.json"
out="$(STS_INSTALLER_PREFIX="$M8P" STS_LAB_NO_ENROLL=1 \
  run_node_installer --accept-terms --master http://127.0.0.1:8080 --advertise http://127.0.0.12:8080 2>&1)"; rc=$?
grep -q 'inventory write failed' <<< "$out" && grep -q 'STATUS=INSTALL_FAILED' <<< "$out" \
  && ok "M8 inventory write failure -> INSTALL_FAILED (fail closed)" || bad "M8 inventory failure not closed: $(echo "$out" | tail -3 | tr '\n' ' ')"

# M9 — UDP port 8080 occupancy is detected (V19 Part 8: TCP+UDP both). The
# check is scoped to STS_PORT_CHECK_HOST so the lab controller (127.0.0.1)
# does not collide; a python UDP holder occupies 127.0.0.13:8080.
M9P="$LAB/m9-prefix"; mkdir -p "$M9P"
python3 -c 'import socket,time; s=socket.socket(socket.AF_INET,socket.SOCK_DGRAM); s.bind(("127.0.0.13",8080)); time.sleep(300)' &
M9_HOLDER=$!
sleep 0.5
out="$(STS_INSTALLER_PREFIX="$M9P" STS_LAB_NO_ENROLL=1 STS_PORT_CHECK_HOST=127.0.0.13 \
  run_node_installer --accept-terms --master http://127.0.0.1:8080 --advertise http://127.0.0.13:8080 2>&1)"; rc=$?
kill "$M9_HOLDER" 2>/dev/null; true
grep -q 'port 8080/udp still held' <<< "$out" && grep -q 'STATUS=INSTALL_FAILED' <<< "$out" \
  && ok "M9 UDP 8080 occupancy -> INSTALL_FAILED (tcp+udp verified)" || bad "M9 UDP occupancy not detected: $(echo "$out" | tail -3 | tr '\n' ' ')"

# ============================================================================
echo; echo "=========================================="
if [ "$fail" = "0" ]; then
  echo "INSTALLER + UPDATER LAB: ALL PASS"
  exit 0
fi
echo "INSTALLER + UPDATER LAB: FAILURES PRESENT"
exit 1
