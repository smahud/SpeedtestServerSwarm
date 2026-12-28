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
# V46 §10.1 ROLLBACK STATE CONSISTENCY (this block closes the V45-09 live
# drill finding "manual binary-swap rollback leaves installed_version stale
# and the updater refuses to converge"):
#   * every LKG save ALSO records the LKG's version and sha256 sidecars
#     ("$LKG.ver", "$LKG.sha256") so the rollback state is self-describing;
#   * commit_version is ATOMIC (tmp + rename);
#   * a manually-rolled-back install (on-disk binary == LKG bytes while the
#     recorded version is newer) is DETECTED, the recorded state is
#     realigned ATOMICALLY to the LKG version, and the SAME run re-converges
#     through the normal signed channel — the V45 "penyelarasan state"
#     recovery is now automatic, never a manual edit;
#   * rollback_to_lkg also realigns installed_version from the sidecar
#     (no-op in the failure path where it was never committed);
#   * an explicit `--rollback` subcommand gives the operator a first-class
#     rollback: validates the LKG against its recorded digest, swaps,
#     probes, and commits the LKG version atomically — the manual
#     binary-swap that caused the V45 incident becomes unnecessary;
#   * a binary that matches NOTHING trusted is still REFUSED (tamper
#     guard unchanged, fail-closed).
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

# ---- strict SemVer 2.0.0 precedence (F27) -----------------------------------
# `sort -V` is NOT SemVer: it sorts "1.4.0" BEFORE "1.4.0-beta.1" (wrong:
# a prerelease has LOWER precedence than its release). These functions
# implement the spec exactly: numeric core fields, prerelease < release,
# numeric prerelease identifiers compared numerically (and lower than
# alphanumeric ones), ASCII lexical order for alphanumeric identifiers,
# shorter identifier set < longer when all preceding are equal, build
# metadata IGNORED for precedence. Malformed versions are REJECTED (nonzero
# exit) — never silently compared.
semver_re='^([0-9]+)\.([0-9]+)\.([0-9]+)(-([0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*))?(\+[0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*)?$'

# semver_split V maj min pat pre — splits V (build metadata stripped) into
# the four globals named by args 2-5. Rejects malformed versions and
# numeric identifiers with leading zeros (SemVer 2.0.0 §9).
semver_split() {
  local v="$1"
  [[ "$v" =~ $semver_re ]] || return 2
  local maj="${BASH_REMATCH[1]}" min="${BASH_REMATCH[2]}" pat="${BASH_REMATCH[3]}" pre="${BASH_REMATCH[5]}"
  local n
  for n in "$maj" "$min" "$pat"; do
    [[ "$n" =~ ^0[0-9] ]] && return 2   # no leading zeros in core fields
  done
  if [ -n "$pre" ]; then
    local id
    local IFS='.'
    for id in $pre; do
      [ -n "$id" ] || return 2          # no empty identifier ("..", leading/trailing dot)
      if [[ "$id" =~ ^[0-9]+$ ]]; then
        [[ "$id" =~ ^0[0-9] ]] && return 2  # numeric prerelease ids: no leading zeros
      elif [[ ! "$id" =~ ^[0-9A-Za-z-]+$ ]]; then
        return 2
      fi
    done
  fi
  printf -v "$2" '%s' "$maj"
  printf -v "$3" '%s' "$min"
  printf -v "$4" '%s' "$pat"
  printf -v "$5" '%s' "$pre"
}

# semver_id_class ID → 0 numeric | 1 alphanumeric (numeric sorts lower)
semver_id_class() { [[ "$1" =~ ^[0-9]+$ ]] && echo 0 || echo 1; }

# semver_pre_cmp PRE1 PRE2 → echo -1|0|1 (prerelease precedence; empty
# prerelease is HIGHER than any non-empty one per spec)
semver_pre_cmp() {
  local a="$1" b="$2"
  if [ "$a" = "$b" ]; then echo 0; return 0; fi
  if [ -z "$a" ] && [ -n "$b" ]; then echo 1; return 0; fi
  if [ -n "$a" ] && [ -z "$b" ]; then echo -1; return 0; fi
  local ia=() ib=() x
  local IFS='.'
  for x in $a; do ia+=("$x"); done
  for x in $b; do ib+=("$x"); done
  local i len=${#ia[@]}; [ ${#ib[@]} -lt "$len" ] && len=${#ib[@]}
  local ca cb na nb
  for ((i=0; i<len; i++)); do
    if [ "${ia[$i]}" = "${ib[$i]}" ]; then continue; fi
    ca="$(semver_id_class "${ia[$i]}")"; cb="$(semver_id_class "${ib[$i]}")"
    if [ "$ca" -ne "$cb" ]; then       # numeric (0) < alphanumeric (1)
      [ "$ca" -lt "$cb" ] && echo -1 || echo 1
      return 0
    fi
    if [ "$ca" = "0" ]; then           # both numeric: numeric comparison
      na=$((10#${ia[$i]})); nb=$((10#${ib[$i]}))
      [ "$na" -lt "$nb" ] && echo -1 || echo 1
      return 0
    fi
    # both alphanumeric: lexical ASCII
    [[ "${ia[$i]}" < "${ib[$i]}" ]] && echo -1 || echo 1
    return 0
  done
  # all shared positions equal: the SHORTER set has lower precedence
  [ ${#ia[@]} -lt ${#ib[@]} ] && echo -1 || echo 1
}

# semver_cmp A B → echo -1|0|1 (A precedes B / equal / A is newer). Malformed
# input → exit 2 (fail closed; caller must refuse, never guess).
semver_cmp() {
  local a1 a2 a3 a4 b1 b2 b3 b4
  semver_split "$1" a1 a2 a3 a4 || { echo "auto-update: malformed SemVer $1" >&2; return 2; }
  semver_split "$2" b1 b2 b3 b4 || { echo "auto-update: malformed SemVer $2" >&2; return 2; }
  local f
  for f in 1 2 3; do
    local av bv
    eval "av=\$a$f; bv=\$b$f"
    if [ "$av" != "$bv" ]; then
      [ "$av" -lt "$bv" ] && echo -1 || echo 1
      return 0
    fi
  done
  semver_pre_cmp "$a4" "$b4"
}

# test hook (documented; used by tests/installer/semver_test.sh only)
if [ "${1:-}" = "--semver-cmp" ] && [ $# -eq 3 ]; then
  semver_cmp "$2" "$3"
  exit $?
fi
# same hook for validity alone
if [ "${1:-}" = "--semver-valid" ] && [ $# -eq 2 ]; then
  semver_split "$2" _mj _mn _pt _pr >/dev/null 2>&1 && echo valid || echo invalid
  exit 0
fi

ARCH="$(uname -m)"
case "$ARCH" in
  x86_64) ARCH_TAG="amd64" ;;
  aarch64|arm64) ARCH_TAG="arm64" ;;
  *) echo "auto-update: unsupported architecture $ARCH (builds: amd64, arm64)" >&2; exit 1 ;;
esac

# Arch placeholder support: STS_MANIFEST_URL may carry a literal %s (the
# documented .env convention written by the installer); resolve it to this
# host's ARCH_TAG before any use. A full arch-specific URL passes through
# unchanged (no %s present).
MANIFEST_URL="${MANIFEST_URL//%s/$ARCH_TAG}"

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
    # V49-U2 (D6): --max-time bounds the download — a stalled CDN
    # connection previously hung the updater indefinitely while it held
    # the flock (the oneshot update service has no TimeoutStartSec).
    *)        curl -fsSL --retry 2 --max-time 300 --connect-timeout 15 "${GH_CURL_ARGS[@]}" "$src" -o "$dest" ;;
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
# fsync_path (V50-S5): power-loss durability for one file/dir. Best-effort
# on filesystems that reject file syncs.
fsync_path() { sync "$1" 2>/dev/null || sync -d "$1" 2>/dev/null || true; }
# fsync_dir (V55b Part 14.1 "transaction durability"): the RENAME that
# installs a state file is durable only after its containing directory is
# synced — a file-level fsync alone can lose the rename on power loss.
fsync_dir() { local d; d="$(dirname "$1" 2>/dev/null)"; [ -n "$d" ] && sync "$d" 2>/dev/null || true; }
journal_write() { # $1=phase $2=version
  # V50-S5: fsync before rename (power-loss durability) + root ownership of
  # the update-critical journal. Write/rename failures REMAIN failures
  # (V49-U2 fail-closed semantics preserved); fsync/chown are best-effort.
  printf '{"phase":"%s","version":"%s"}\n' "$1" "$2" > "$JOURNAL.tmp" 2>/dev/null || return 1
  fsync_path "$JOURNAL.tmp"
  mv -f "$JOURNAL.tmp" "$JOURNAL" 2>/dev/null || return 1
  fsync_path "$JOURNAL"
  fsync_dir "$JOURNAL"
  chown root:root "$JOURNAL" 2>/dev/null || true
  return 0
}

commit_version() { # $1=version — the single authority after a proven update.
  # V46 §10.1: ATOMIC state commit — write to a same-directory temp file
  # and rename over the target, so a crash mid-write can never leave a
  # truncated/partial version file (the reader either sees the old or the
  # new value, never garbage).
  # V50-S5: fsync (power-loss durability) + ROOT ownership — the daemon
  # user can read but never modify the anti-rollback authority. Write/rename
  # failures remain failures; fsync/chown are best-effort.
  printf '%s\n' "$1" > "${VERSION_FILE}.tmp" 2>/dev/null || return 1
  fsync_path "${VERSION_FILE}.tmp"
  mv -f "${VERSION_FILE}.tmp" "$VERSION_FILE" 2>/dev/null || return 1
  fsync_path "$VERSION_FILE"
  fsync_dir "$VERSION_FILE"
  chown root:root "$VERSION_FILE" 2>/dev/null || true
  chmod 0644 "$VERSION_FILE" 2>/dev/null || true
  return 0
}

# commit_state_digest: the digest sidecar of the COMMITTED state — the
# sha256 of the binary that the recorded version was proven with (V46
# §10.1). This is what makes the manual-swap detection precise: a re-tagged
# re-release of the SAME bytes under a new version records the same digest
# and must NOT be mistaken for a manual rollback (the lab's sts-v9 case).
commit_state_digest() { # $1=sha256 of the committed binary
  printf '%s\n' "$1" > "${VERSION_FILE}.sha256.tmp" 2>/dev/null || return 1
  fsync_path "${VERSION_FILE}.sha256.tmp"
  mv -f "${VERSION_FILE}.sha256.tmp" "$VERSION_FILE.sha256" 2>/dev/null || return 1
  fsync_path "$VERSION_FILE.sha256"
  fsync_dir "$VERSION_FILE.sha256"
  chown root:root "$VERSION_FILE.sha256" 2>/dev/null || true
  chmod 0644 "$VERSION_FILE.sha256" 2>/dev/null || true
  return 0
}
committed_digest() { cat "$VERSION_FILE.sha256" 2>/dev/null; }

# lkg_version / lkg_digest: the recorded identity of the last-known-good
# binary, written next to it whenever it is saved (V46 §10.1). A fleet whose
# LKG predates the sidecars reports empty values — the consumers treat
# that as "unknown" and keep the fail-closed behaviour.
lkg_version() { cat "$LKG.ver"   2>/dev/null; }
lkg_digest()  { cat "$LKG.sha256" 2>/dev/null; }

# lkg_save: record the LKG binary together with its version + digest
# sidecars. Callers pass the version the CURRENT (pre-swap) committed binary
# is known to be — that is what the LKG becomes when it is saved.
# V55b (Part 14.1 "LKG save failures"): every step is now CHECKED — a
# partial/failed save returns non-zero and the caller aborts the update
# BEFORE the swap (a later rollback must never restore a half-recorded or
# stale rollback point). Sidecars are fsynced, dir-synced and root-owned
# (the same anti-rollback authority discipline as the journal).
lkg_save() { # $1=version of the binary being recorded as LKG
  cp -f "$BIN" "$LKG" 2>/dev/null || cat "$BIN" > "$LKG" 2>/dev/null || return 1
  fsync_path "$LKG" # V50-S5: power-loss durability of the rollback point
  chmod 0755 "$LKG" 2>/dev/null
  local d
  d="$(sha256sum "$LKG" 2>/dev/null | awk '{print $1}')"
  [ -n "$d" ] || return 1
  printf '%s\n' "$d" > "${LKG}.sha256.tmp" 2>/dev/null || return 1
  fsync_path "${LKG}.sha256.tmp"
  mv -f "${LKG}.sha256.tmp" "$LKG.sha256" 2>/dev/null || return 1
  fsync_path "$LKG.sha256"
  printf '%s\n' "$1" > "${LKG}.ver.tmp" 2>/dev/null || return 1
  fsync_path "${LKG}.ver.tmp"
  mv -f "${LKG}.ver.tmp" "$LKG.ver" 2>/dev/null || return 1
  fsync_path "$LKG.ver"
  fsync_dir "$LKG"
  chown root:root "$LKG" "$LKG.sha256" "$LKG.ver" 2>/dev/null || true
  return 0
}

# rollback_to_lkg: restore the last-known-good binary and restart it.
# V55b (Part 14.1 "LKG digest validation on automatic rollback" + "failed
# post-rollback probes"): the AUTOMATIC path now validates the LKG against
# its recorded digest sidecar BEFORE overwriting the current binary (the
# explicit --rollback subcommand always did) — a corrupt LKG is refused,
# never installed. A missing sidecar (a pre-V46 LKG) restores with a loud
# "unverified" label (legacy behavior preserved, now visible). After the
# restart the restored binary is PROBED and the outcome is reported
# honestly — "rolled back" is claimed only after the probe passes.
rollback_to_lkg() { # restore the last-known-good binary and restart it
  if [ -f "$LKG" ]; then
    local lv ld actual_lkg
    lv="$(lkg_version)"; ld="$(lkg_digest)"
    actual_lkg="$(sha256sum "$LKG" 2>/dev/null | awk '{print $1}')"
    if [ -n "$ld" ] && [ "$actual_lkg" != "$ld" ]; then
      echo "auto-update: LKG digest MISMATCH on the automatic rollback path (recorded $ld, on-disk $actual_lkg) — refusing to install it; keeping the current binary and restarting it (reinstall to repair)" >&2
      svc start "$UNIT" 2>/dev/null || true
      rm -f "$JOURNAL" 2>/dev/null
      return 1
    fi
    if [ -z "$ld" ]; then
      echo "auto-update: LKG has no digest sidecar (pre-V46 rollback point) — restoring UNVERIFIED" >&2
    fi
    svc stop "$UNIT"
    cp -f "$LKG" "$BIN" 2>/dev/null || cat "$LKG" > "$BIN" 2>/dev/null
    chmod 0755 "$BIN" 2>/dev/null
    fsync_path "$BIN"
    svc start "$UNIT"
    if probe_role; then
      echo "auto-update: rolled back to last-known-good binary ($LKG) — post-rollback probe PASSED" >&2
    else
      echo "auto-update: rolled back to last-known-good binary ($LKG) — WARNING: post-rollback probe FAILED (the LKG itself may be bad — reinstall to repair)" >&2
    fi
    # V46 §10.1: keep the RECORDED state consistent with the restored
    # binary. In the failure path the recorded version was never committed
    # (it already names the LKG) so this is a no-op; in any other path it
    # heals the "restored binary ≠ recorded version" split atomically.
    if [ -n "$lv" ] && semver_split "$lv" _rj _rn _rp _rpre >/dev/null 2>&1; then
      if [ "$(cat "$VERSION_FILE" 2>/dev/null)" != "$lv" ]; then
        commit_version "$lv"
        echo "auto-update: recorded state realigned to last-known-good version $lv" >&2
      fi
      commit_state_digest "$(sha256sum "$BIN" 2>/dev/null | awk '{print $1}')"
    fi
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
        commit_state_digest "$(sha256sum "$BIN" 2>/dev/null | awk '{print $1}')"
        rm -f "$JOURNAL" 2>/dev/null
        echo "auto-update: recovered from journal (swapped) — probed healthy, committed $jver"
      else
        echo "auto-update: journal recovery — swapped binary unhealthy, restoring LKG" >&2
        rollback_to_lkg
      fi
      ;;
    rolledback)
      # V55b (Part 14.1 "recovery of the rolledback journal phase"): an
      # explicit --rollback (which journals its intent BEFORE the swap)
      # crashed before completing. The on-disk binary should already be the
      # LKG — complete by evidence: probe; healthy -> commit the LKG
      # version; unhealthy -> restart the service, report loudly, and let
      # the next run's stale-state detection/manifest flow converge. The
      # journal is never silently discarded and the service is never left
      # stopped by a deleted journal.
      svc restart "$UNIT"
      if probe_role; then
        [ -n "$jver" ] && commit_version "$jver"
        commit_state_digest "$(sha256sum "$BIN" 2>/dev/null | awk '{print $1}')"
        rm -f "$JOURNAL" 2>/dev/null
        echo "auto-update: recovered from journal (rolledback) — last-known-good probed healthy, committed $jver"
      else
        rm -f "$JOURNAL" 2>/dev/null
        echo "auto-update: journal recovery (rolledback) — last-known-good probe FAILED; service restarted but may be unhealthy (reinstall to repair)" >&2
      fi
      ;;
    *)
      echo "auto-update: journal recovery — UNKNOWN phase '$phase' (journal discarded; the on-disk state is authoritative and the stale-state detection below re-runs)" >&2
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
  # F27: the manifest version must be VALID SemVer before any comparison —
  # a malformed version can never reach the precedence logic.
  if ! semver_split "$MF_VERSION" _vmj _vmn _vpt _vpre >/dev/null 2>&1; then
    echo "auto-update: manifest version '$MF_VERSION' is not valid SemVer — refusing" >&2
    return 2
  fi
  if [ "$MF_ARCH" != "$ARCH_TAG" ]; then
    echo "auto-update: manifest arch $MF_ARCH does not match this host ($ARCH_TAG) — refusing" >&2
    return 2
  fi
  return 0
}

# ver_newer A B: strict SemVer precedence (F27) — A is strictly newer than B.
# Malformed versions are rejected upstream (verify_manifest validates
# MF_VERSION; the installed version file is validated here) — a malformed
# value can never be treated as "newer" by guesswork.
ver_newer() { # $1 newer than $2 (SemVer 2.0.0; NOT sort -V)
  local r
  r="$(semver_cmp "$1" "$2")" || return 2
  [ "$r" = "1" ]
}

# ---- main sequence ----------------------------------------------------------
# First-class operator subcommand (V46 §10.1): `--rollback` validates the
# last-known-good binary against its recorded digest sidecar, swaps it in,
# probes, and commits the LKG version atomically — the manual binary-swap
# that caused the V45 live-drill finding becomes unnecessary.
if [ "${1:-}" = "--rollback" ]; then
  [ -x "$BIN" ] || { echo "auto-update: no installed binary at $BIN — refusing" >&2; exit 1; }
  if [ ! -f "$LKG" ]; then
    echo "auto-update: --rollback: no last-known-good binary recorded — refusing" >&2
    exit 1
  fi
  lv="$(lkg_version)"; ld="$(lkg_digest)"
  if [ -z "$lv" ] || [ -z "$ld" ]; then
    echo "auto-update: --rollback: LKG sidecars missing (version/digest unknown; predates V46 §10.1) — refusing (fail-closed; converge via a signed manifest instead)" >&2
    exit 1
  fi
  actual_lkg="$(sha256sum "$LKG" 2>/dev/null | awk '{print $1}')"
  if [ "$actual_lkg" != "$ld" ]; then
    echo "auto-update: --rollback: LKG digest mismatch (recorded $ld, on-disk $actual_lkg) — refusing (fail-closed)" >&2
    exit 1
  fi
  cur_rb="$(cat "$VERSION_FILE" 2>/dev/null || echo none)"
  if [ "$cur_rb" != "$lv" ] && [ "$cur_rb" != "none" ] \
     && semver_split "$cur_rb" _rmj _rmn _rmpt _rpre >/dev/null 2>&1 \
     && ! ver_newer "$cur_rb" "$lv"; then
    if [ "${STS_ALLOW_ROLLBACK:-0}" != "1" ]; then
      echo "auto-update: --rollback: recorded $cur_rb is not newer than LKG $lv — nothing to roll back (use STS_ALLOW_ROLLBACK=1 to force)" >&2
      exit 0
    fi
    echo "auto-update: --rollback: operator-approved forced rollback $cur_rb -> $lv (STS_ALLOW_ROLLBACK=1)" >&2
  fi
  # V55b (Part 14.1 "explicit rollback pre-swap journaling"): journal the
  # intent BEFORE the swap, so a crash mid-swap is recovered by the
  # rolledback journal phase (probe -> commit) instead of depending solely
  # on the next run's stale-state detection.
  journal_write rolledback "$lv" || {
    echo "auto-update: --rollback: journal write failed — refusing (fail closed)" >&2
    exit 1
  }
  svc stop "$UNIT"
  install -m 0755 "$LKG" "$BIN" || {
    echo "auto-update: --rollback: install failed — attempting to keep service" >&2
    svc start "$UNIT"
    exit 1
  }
  fsync_path "$BIN"
  svc start "$UNIT"
  if ! probe_role; then
    echo "auto-update: --rollback: LKG failed its post-swap probe — the rolledback journal stays for the next run to recover" >&2
    exit 1
  fi
  # V55b (Part 14.1 "unchecked explicit rollback state commits"): the
  # commits are now CHECKED — a failed commit exits 1 with an honest
  # message instead of printing success (the journal is kept so the next
  # run re-commits idempotently).
  commit_version "$lv" || {
    echo "auto-update: --rollback: version commit FAILED — recorded state may be stale; journal kept for the next run" >&2
    exit 1
  }
  commit_state_digest "$ld" || {
    echo "auto-update: --rollback: digest commit FAILED — recorded state may be stale; journal kept for the next run" >&2
    exit 1
  }
  rm -f "$JOURNAL" 2>/dev/null
  echo "auto-update: --rollback: committed $lv (LKG digest verified, probe passed, commits verified)"
  exit 0
fi

[ -x "$BIN" ] || { echo "auto-update: no installed binary at $BIN — refusing (installer first)" >&2; exit 1; }

recover_journal

fetch "$MANIFEST_URL" "$TMP/manifest.json" || { echo "auto-update: manifest fetch failed — nothing changed" >&2; exit 1; }
verify_manifest "$TMP/manifest.json" || exit 1

cur="$(cat "$VERSION_FILE" 2>/dev/null || echo none)"
new="$MF_VERSION"
# F27: BOTH sides of the comparison must be valid SemVer. A malformed
# INSTALLED version is a corruption signal — refuse (fail closed) rather
# than guess a precedence. A malformed MANIFEST version was already
# refused by verify_manifest.
if [ "$cur" != "none" ]; then
  if ! semver_split "$cur" _cmj _cmn _cpt _cpre >/dev/null 2>&1; then
    echo "auto-update: installed version '$cur' is not valid SemVer — refusing (reinstall to repair; recovery downgrade requires STS_ALLOW_ROLLBACK=1 with a valid manifest)" >&2
    exit 1
  fi
fi
# V46 §10.1 STALE-STATE DETECTION (before any version comparison): a
# manually binary-swapped rollback (the V45-09 live drill finding — operator
# restores the last-known-good binary by hand while installed_version still
# names the newer, now-removed build) previously made the updater REFUSE to
# converge (anti-rollback) or run on a recorded state that no longer
# describes reality. Firing conditions (ALL must hold):
#   - the installed binary is byte-identical to the RECORDED last-known-good;
#   - the recorded version differs from the LKG sidecar version;
#   - the binary does NOT match the committed-state digest sidecar — a
#     re-tagged re-release of the SAME bytes under a new version DOES match
#     it and must never be mistaken for a rollback (the sts-v9 lab case);
#   - both versions are valid SemVer (a pre-sidecar fleet has no committed
#     digest: "unknown" fails open to the digest comparison only, which is
#     convergent — the realigned run re-converges through the signed channel).
# The recorded state is realigned ATOMICALLY to the LKG version and the SAME
# run continues through the normal signed channel below.
bin_now="$(sha256sum "$BIN" 2>/dev/null | awk '{print $1}')"
lkg_v="$(lkg_version)"; lkg_d="$(lkg_digest)"
committed_d="$(committed_digest)"
if [ -n "$lkg_v" ] && [ -n "$lkg_d" ] && [ -n "$bin_now" ] && [ "$bin_now" = "$lkg_d" ] \
   && [ "$cur" != "none" ] && [ "$cur" != "$lkg_v" ] \
   && { [ -z "$committed_d" ] || [ "$bin_now" != "$committed_d" ]; } \
   && semver_split "$cur" _smj _smn _smpt _spre >/dev/null 2>&1 \
   && semver_split "$lkg_v" _lmj _lmn _lmpt _lpre >/dev/null 2>&1; then
  echo "auto-update: manual binary-swap to the recorded last-known-good detected — realigning recorded state $cur -> $lkg_v (V46 §10.1)" >&2
  commit_version "$lkg_v"
  commit_state_digest "$bin_now"
  cur="$lkg_v"
fi

if [ "$cur" = "$new" ]; then
  # equal version: verify the installed binary still matches the signed
  # manifest digest (installed-version integrity, F27) — a no-op that
  # also DETECTS tampering instead of blindly trusting the version file.
  # A binary matching the COMMITTED-STATE digest sidecar is the binary the
  # recorded version was proven with (a same-version channel digest change
  # is a re-release, not tampering) — accepted as-is.
  actual_now="$(sha256sum "$BIN" 2>/dev/null | awk '{print $1}')"
  if [ -n "$actual_now" ] && [ "$actual_now" != "$MF_SHA" ]; then
    if [ -n "$committed_d" ] && [ "$actual_now" = "$committed_d" ]; then
      echo "auto-update: already at $new (binary matches the committed-state digest; manifest digest differs — channel re-release)"
      exit 0
    fi
    echo "auto-update: installed binary sha256 no longer matches the signed manifest for $new — refusing (tampered binary? reinstall — V46 state-realign check: binary sha=$actual_now lkg_sha=$lkg_d lkg_ver=$lkg_v committed_sha=$committed_d)" >&2
    exit 1
  fi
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

# V49-U2 (D5a): a failed journal write previously silenced the failure
# and the transaction continued WITHOUT its journal — crash recovery then
# had nothing to recover from. Fail closed instead.
if ! journal_write staged "$new"; then
  echo "auto-update: transaction journal write failed — refusing to continue unjournalled" >&2
  exit 1
fi

# swapped: stop → move current to LKG (with its V46 §10.1 sidecars) → place new binary
# V49-U2 (D7): a failed stop previously went UNDETECTED — the binary was
# replaced under the running process, the probe then blessed the OLD
# process, and the new version was committed for bytes not running
# (converging only on the next run). A stop failure now aborts BEFORE the
# swap: nothing has changed on disk yet (journal staged is removed; the
# service keeps serving the current binary).
if ! svc stop "$UNIT"; then
  echo "auto-update: service stop failed — aborting BEFORE the swap (binary unchanged)" >&2
  rm -f "$JOURNAL" 2>/dev/null
  svc start "$UNIT" 2>/dev/null || true
  exit 1
fi
# V55b (Part 14.1 "LKG save failures"): a failed LKG save previously went
# UNDETECTED — the swap proceeded and any later rollback would have
# restored a half-recorded or stale rollback point. Fail closed instead:
# abort BEFORE the swap (nothing changed on disk yet; the service keeps
# serving the current binary).
if ! lkg_save "$cur"; then
  echo "auto-update: last-known-good save FAILED — aborting BEFORE the swap (binary unchanged; rollback point kept as-is)" >&2
  rm -f "$JOURNAL" 2>/dev/null
  svc start "$UNIT" 2>/dev/null || true
  exit 1
fi
install -m 0755 "$TMP/sts.new" "$BIN" || {
  echo "auto-update: binary install failed — restoring last-known-good" >&2
  rollback_to_lkg
  exit 1
}
fsync_path "$BIN" # V50-S5: the swapped-in binary is on stable storage before the probe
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
# V49-U2 (D5b): commit write failures previously printed SUCCESS anyway and
# cleared the journal. A failed commit now KEEPS the journal and exits 1:
# the next run's swapped-phase recovery re-probes the healthy binary and
# re-commits idempotently (the designed convergence path), instead of the
# state silently diverging until the next update.
commit_ok=0
if commit_version "$new" && commit_state_digest "$actual"; then
  commit_ok=1
fi
if [ "$commit_ok" = "1" ]; then
  rm -f "$JOURNAL" 2>/dev/null
  echo "auto-update: committed $new (role=$ROLE, probe passed, last-known-good kept)"
  exit 0
else
  echo "auto-update: state commit FAILED (version/digest write) — journal kept; next run recovers via the swapped phase" >&2
  exit 1
fi
