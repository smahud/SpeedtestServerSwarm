#!/bin/bash
# ============================================================================
# SpeedtestServerSwarm auto-update — V4 Phase B (F19) role-aware updater
# ----------------------------------------------------------------------------
# Closes F19: this is the ONE updater for BOTH install layouts:
#   controller: /opt/speedtestserver/bin/speedtestserver      (speedtestserver.service)
#   node      : /opt/speedtestserver-node/bin/speedtestserver (speedtestserver-node.service)
#
# CHAIN OF TRUST (F20 substrate):
#   manifest.json {version, arch, sha256, url, signature} — the signature is
#   ed25519 over the canonical JSON {"arch","sha256","url","version"} and is
#   verified with openssl against the per-role trust anchor
#   $WORKDIR/trust/release.pub (root-owned, installed by the installer).
#   NO trust anchor → refuse. Bad signature → refuse (keep last-known-good).
#   The binary sha256 must match the manifest; the manifest arch must match
#   this host (amd64/arm64 binding).
#
# ANTI-ROLLBACK (monotonic): an OLDER signed version is refused; equal is a
# no-op. Operator-approved RECOVERY downgrade is explicit and separate:
# STS_ALLOW_ROLLBACK=1 (documented; never set by this script).
#
# TRANSACTIONAL SWAP with crash recovery (journal $STATE/update.txn):
#   staged → (stop) → swapped → probe → committed. A rerun after a crash
#   completes or rolls the journal back before doing anything else. Failure
#   at ANY point restores the last-known-good binary and restarts it.
#
# ROLE-AWARE FUNCTIONAL PROBE (F19): controller-only is verified by the
# control-plane health route only (a native HI probe would fail by design);
# a node is verified by BOTH the health route and the native HI→HELLO
# protocol probe.
#
# Single-flight: a second concurrent run exits cleanly (flock).
# The updater never touches unrelated services, UAEG, or the firewall.
# ============================================================================
set -u
set -o pipefail

PREFIX="${STS_INSTALLER_PREFIX:-}"          # lab relocation of ALL paths
SYSTEMCTL="${STS_SYSTEMCTL:-systemctl}"
MANIFEST_URL="${STS_MANIFEST_URL:-}"        # per-arch signed manifest URL
STS_GITHUB_TOKEN="${STS_GITHUB_TOKEN:-}"     # private-repo asset access (optional)
STS_ALLOW_ROLLBACK="${STS_ALLOW_ROLLBACK:-0}"

ARCH="$(uname -m)"
case "$ARCH" in
  x86_64) ARCH_TAG="amd64" ;;
  aarch64|arm64) ARCH_TAG="arm64" ;;
  *) echo "auto-update: unsupported architecture $ARCH (builds: amd64, arm64)" >&2; exit 1 ;;
esac

command -v openssl >/dev/null 2>&1 || { echo "auto-update: openssl required" >&2; exit 1; }
command -v python3 >/dev/null 2>&1 || { echo "auto-update: python3 required" >&2; exit 1; }

[ -n "$MANIFEST_URL" ] || { echo "auto-update: STS_MANIFEST_URL unset — nothing to do"; exit 0; }

LOCK_DIR="${PREFIX}/run"
mkdir -p "$LOCK_DIR" 2>/dev/null || LOCK_DIR="/run"
LOCK="$LOCK_DIR/speedtestserver-update.lock"
exec 9>"$LOCK" || { echo "auto-update: cannot open lock" >&2; exit 1; }
flock -n 9 || { echo "auto-update: another update in flight — skipping"; exit 0; }

GH_CURL_ARGS=()
if [ -n "$STS_GITHUB_TOKEN" ]; then GH_CURL_ARGS=(-H "Authorization: Bearer $STS_GITHUB_TOKEN"); fi

TMP="$(mktemp -d)" || exit 1
trap 'rm -rf "$TMP"' EXIT

# ---- role layout ------------------------------------------------------------
role_layout() {
  case "$1" in
    controller)
      WORKDIR="${PREFIX}/opt/speedtestserver"; STATE="${PREFIX}/var/lib/speedtestserver"
      UNIT="speedtestserver.service" ;;
    node)
      WORKDIR="${PREFIX}/opt/speedtestserver-node"; STATE="${PREFIX}/var/lib/speedtestserver-node"
      UNIT="speedtestserver-node.service" ;;
  esac
  BIN="$WORKDIR/bin/speedtestserver"
  TRUST="$WORKDIR/trust/release.pub"
  VERSION_FILE="$STATE/installed_version"   # single authority (V4 Phase B)
  JOURNAL="$STATE/update.txn"              # transaction journal
  LKG="$WORKDIR/bin/speedtestserver.lkg"
  NEW="$WORKDIR/bin/speedtestserver.new"
  # legacy (pre-V4) controller layout: binary directly in WORKDIR + VERSION file
  if [ ! -x "$BIN" ] && [ -x "$WORKDIR/speedtestserver" ]; then
    BIN="$WORKDIR/speedtestserver"
    LKG="$WORKDIR/speedtestserver.lkg"
    NEW="$WORKDIR/speedtestserver.new"
    [ -f "$WORKDIR/VERSION" ] && VERSION_FILE="$WORKDIR/VERSION"
  fi
}

# detect_role: script location first (updater is installed INTO the role
# WORKDIR by the installer), then explicit env, then unit presence.
detect_role() {
  local self
  self="$(cd "$(dirname "$0")" 2>/dev/null && pwd)"
  case "$self" in
    *speedtestserver-node*) echo node; return ;;
    *speedtestserver*)      echo controller; return ;;
  esac
  case "${STS_ROLE:-}" in
    controller|node) echo "$STS_ROLE"; return ;;
  esac
  if [ -f "${PREFIX}/etc/systemd/system/speedtestserver-node.service" ]; then
    echo node; return
  fi
  echo controller
}
ROLE="$(detect_role)"
role_layout "$ROLE"

# ---- transport --------------------------------------------------------------
fetch() { # $1=source(file://|path|URL) $2=dest — fails visibly
  local src="$1" dest="$2"
  case "$src" in
    file://*) cp "${src#file://}" "$dest" ;;
    /*)       cp "$src" "$dest" ;;
    *)        curl -fsSL --retry 2 "${GH_CURL_ARGS[@]}" "$src" -o "$dest" ;;
  esac
}

# env_kv: KEY=VALUE pairs from an .env file (DATA parsing, never sourced).
env_kv() {
  [ -f "$1" ] || return 0
  awk -F= '
    /^[[:space:]]*#/ || /^[[:space:]]*$/ { next }
    {
      k=$1; sub(/^[[:space:]]+/, "", k); sub(/[[:space:]]+$/, "", k)
      v=substr($0, index($0, "=") + 1)
      sub(/^[[:space:]]+/, "", v); sub(/[[:space:]]+$/, "", v)
      if (k == "" || index(k, " ") > 0) next
      if (v ~ /^".*"$/) { v = substr(v, 2, length(v) - 2) }
      print k "=" v
    }' "$1"
}

# bind_host: the host this role's daemon serves 8080 on (probe target).
bind_host() {
  local h="127.0.0.1"
  if [ -f "$WORKDIR/.env" ]; then
    h="$(env_kv "$WORKDIR/.env" | sed -n 's/^STS_BIND_HOST=//p' | head -1)"
    [ -n "$h" ] || h="127.0.0.1"
  fi
  printf '%s' "$h"
}

# ---- functional probes (role-aware, F19) ------------------------------------
probe_health() { # GET {bind}:8080/swarm/v1/health must answer "ok"
  local host; host="$(bind_host)"
  curl -fsS -m 5 "http://${host}:8080/swarm/v1/health" 2>/dev/null | grep -q '^ok$'
}

probe_native_hi() { # native protocol liveness: send "HI", expect "HELLO ..."
  local host; host="$(bind_host)"
  (
    exec 3<>"/dev/tcp/${host}/8080" || exit 1
    printf 'HI\n' >&3
    IFS= read -r -t 3 line <&3 || exit 1
    case "$line" in HELLO\ *) exit 0 ;; *) exit 1 ;; esac
  ) 2>/dev/null
}

probe_role() {
  # bounded retry: the daemon needs a moment to bind after (re)start
  local i
  for i in $(seq 1 20); do
    if probe_health; then
      if [ "$ROLE" != "node" ]; then return 0; fi
      if probe_native_hi; then return 0; fi
    fi
    sleep 0.5
  done
  return 1
}

svc() { "$SYSTEMCTL" "$@" 2>/dev/null; }

# ---- transaction journal ----------------------------------------------------
journal_write() { # $1=phase $2=version
  printf '{"phase":"%s","version":"%s"}\n' "$1" "$2" > "$JOURNAL.tmp" 2>/dev/null && \
    mv -f "$JOURNAL.tmp" "$JOURNAL" 2>/dev/null
}

commit_version() { # $1=version — the single authority after a proven update
  printf '%s\n' "$1" > "$VERSION_FILE" 2>/dev/null
}

rollback_to_lkg() { # restore the last-known-good binary and restart it
  if [ -f "$LKG" ]; then
    svc stop "$UNIT"
    cp -f "$LKG" "$BIN" 2>/dev/null || cat "$LKG" > "$BIN" 2>/dev/null
    chmod 0755 "$BIN" 2>/dev/null
    svc start "$UNIT"
    echo "auto-update: rolled back to last-known-good binary ($LKG)" >&2
  else
    echo "auto-update: no last-known-good binary to roll back to — service left stopped" >&2
    svc start "$UNIT"
  fi
  rm -f "$JOURNAL" 2>/dev/null
}

# recover_journal: a previous run crashed mid-transaction. Complete or roll it
# back BEFORE doing anything else (documented contract).
recover_journal() {
  [ -f "$JOURNAL" ] || return 0
  local phase jver
  phase="$(python3 -c 'import json,sys;print(json.load(open(sys.argv[1])).get("phase",""))' "$JOURNAL" 2>/dev/null)"
  jver="$(python3 -c 'import json,sys;print(json.load(open(sys.argv[1])).get("version",""))' "$JOURNAL" 2>/dev/null)"
  case "$phase" in
    staged)
      # crash between download and swap: discard the staged artifact; the
      # on-disk binary is normally still the old one — restart and prove it,
      # rolling back to the LKG if the crash caught a half-written swap.
      rm -f "$NEW" 2>/dev/null
      rm -f "$JOURNAL" 2>/dev/null
      svc restart "$UNIT"
      if probe_role; then
        echo "auto-update: recovered from journal (staged) — staged artifact discarded, service healthy"
      else
        echo "auto-update: journal recovery (staged) — binary unhealthy, restoring LKG" >&2
        rollback_to_lkg
      fi
      ;;
    swapped)
      # crash between swap and commit: the on-disk binary is already the NEW
      # one. Probe it: healthy → commit its version; unhealthy → restore LKG.
      svc restart "$UNIT"
      if probe_role; then
        [ -n "$jver" ] && commit_version "$jver"
        rm -f "$JOURNAL" 2>/dev/null
        echo "auto-update: recovered from journal (swapped) — probed healthy, committed $jver"
      else
        echo "auto-update: journal recovery — swapped binary unhealthy, restoring LKG" >&2
        rollback_to_lkg
      fi
      ;;
    *)
      rm -f "$JOURNAL" 2>/dev/null
      ;;
  esac
}

# ---- verify manifest (openssl ed25519, F20 substrate) ------------------------
# manifest.json: {"version","arch","sha256","url","signature"}; signature is
# ed25519 over canonical {"arch","sha256","url","version"} with the release
# key whose PUBLIC half is the installed trust anchor.
verify_manifest() { # $1=manifest path → sets MF_VERSION/MF_SHA/MF_URL, exit≠0 on refusal
  python3 - "$1" "$TMP/canon" "$TMP/sig" <<'PY' || return 2
import json, sys, base64
m = json.load(open(sys.argv[1]))
for k in ("version", "arch", "sha256", "url", "signature"):
    if not isinstance(m.get(k), str) or not m[k]:
        sys.exit(1)
canon = json.dumps({k: m[k] for k in ("arch", "sha256", "url", "version")},
                   sort_keys=True, separators=(",", ":")).encode()
open(sys.argv[2], "wb").write(canon)
open(sys.argv[3], "wb").write(base64.b64decode(m["signature"]))
PY
  [ -r "$TRUST" ] || { echo "auto-update: trust anchor missing ($TRUST) — refusing" >&2; return 2; }
  if ! openssl pkeyutl -verify -pubin -inkey "$TRUST" -rawin -in "$TMP/canon" -sigfile "$TMP/sig" >/dev/null 2>&1; then
    echo "auto-update: manifest SIGNATURE INVALID — refusing (keeping last-known-good)" >&2
    return 2
  fi
  MF_VERSION="$(python3 -c 'import json,sys;print(json.load(open(sys.argv[1]))["version"])' "$1")"
  MF_ARCH="$(python3 -c 'import json,sys;print(json.load(open(sys.argv[1]))["arch"])' "$1")"
  MF_SHA="$(python3 -c 'import json,sys;print(json.load(open(sys.argv[1]))["sha256"])' "$1")"
  MF_URL="$(python3 -c 'import json,sys;print(json.load(open(sys.argv[1]))["url"])' "$1")"
  if [ "$MF_ARCH" != "$ARCH_TAG" ]; then
    echo "auto-update: manifest arch $MF_ARCH does not match this host ($ARCH_TAG) — refusing" >&2
    return 2
  fi
  return 0
}

ver_newer() { # $1 newer than $2 (sort -V)
  [ "$1" != "$2" ] && [ "$(printf '%s\n%s\n' "$1" "$2" | sort -V | tail -1)" = "$1" ]
}

# ============================================================================
# main sequence
# ============================================================================
[ -x "$BIN" ] || { echo "auto-update: no installed binary at $BIN — refusing (installer first)" >&2; exit 1; }

recover_journal

fetch "$MANIFEST_URL" "$TMP/manifest.json" || { echo "auto-update: manifest fetch failed — nothing changed" >&2; exit 1; }
verify_manifest "$TMP/manifest.json" || exit 1

cur="$(cat "$VERSION_FILE" 2>/dev/null || echo none)"
new="$MF_VERSION"
if [ "$cur" = "$new" ]; then
  echo "auto-update: already at $new"
  exit 0
fi
if [ "$cur" != "none" ] && ! ver_newer "$new" "$cur"; then
  # monotonic anti-rollback: an OLDER signed version is refused. Explicit
  # operator-approved recovery downgrade: STS_ALLOW_ROLLBACK=1.
  if [ "$STS_ALLOW_ROLLBACK" != "1" ]; then
    echo "auto-update: rollback refused — $new is older than installed $cur (operator recovery: STS_ALLOW_ROLLBACK=1)" >&2
    exit 1
  fi
  echo "auto-update: operator-approved recovery downgrade $cur -> $new (STS_ALLOW_ROLLBACK=1)"
else
  echo "auto-update: converging $cur -> $new (staged: download, verify sha256, swap, probe, commit)"
fi

# staged: download + verify the artifact bytes against the signed manifest
fetch "$MF_URL" "$TMP/sts.new" || { echo "auto-update: artifact download failed — nothing changed" >&2; exit 1; }
actual="$(sha256sum "$TMP/sts.new" | awk '{print $1}')"
if [ "$actual" != "$MF_SHA" ]; then
  echo "auto-update: artifact sha256 mismatch (got ${actual}, manifest wants ${MF_SHA}) — refusing" >&2
  exit 1
fi
chmod 0755 "$TMP/sts.new"

journal_write staged "$new"

# swapped: stop → move current to LKG → place new binary
svc stop "$UNIT"
cp -f "$BIN" "$LKG" 2>/dev/null || cat "$BIN" > "$LKG" 2>/dev/null
chmod 0755 "$LKG" 2>/dev/null
install -m 0755 "$TMP/sts.new" "$BIN" || {
  echo "auto-update: binary install failed — restoring last-known-good" >&2
  rollback_to_lkg
  exit 1
}
journal_write swapped "$new"

# probe: the new binary must actually SERVE its role before it is committed
svc start "$UNIT"
if ! probe_role; then
  echo "auto-update: post-update functional probe FAILED ($ROLE) — rolling back to last-known-good" >&2
  rollback_to_lkg
  if probe_role; then
    echo "auto-update: last-known-good is healthy again"
  fi
  exit 1
fi

# committed: the version becomes real only after the probe proved the service
commit_version "$new"
rm -f "$JOURNAL" 2>/dev/null
echo "auto-update: committed $new (role=$ROLE, probe passed, last-known-good kept)"
exit 0
