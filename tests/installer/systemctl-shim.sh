#!/usr/bin/env bash
# ============================================================================
# systemctl shim for the installer integration lab (tests/installer).
# ----------------------------------------------------------------------------
# A minimal systemctl-compatible surface that REALLY launches the unit's
# ExecStart (with the EnvironmentFile), tracks it, and answers is-active /
# is-enabled / stop / disable / daemon-reload. This is how the installer
# lab proves enable/start/restart semantics without a real init system.
# The unit MUST contain ExecStart=... and EnvironmentFile=... to be started.
# ============================================================================
set -u
SHIM_ROOT="${STS_SHIM_ROOT:-/tmp/sts-systemctl-shim}"
mkdir -p "$SHIM_ROOT"

unit_file() { printf '%s/etc/systemd/system/%s' "${STS_INSTALLER_PREFIX:-}" "$1"; }

cmd="${1:-}"; shift || true
unit=""
for a in "$@"; do
  case "$a" in
    -*) ;;                 # flags (--quiet etc.) are skipped
    *) if [ -z "$unit" ]; then unit="$a"; fi ;;
  esac
done
# per-prefix keying: several isolated lab prefixes install the SAME unit
# names concurrently/sequentially; a shared pidfile made one prefix's
# restart kill another prefix's daemon (L5/L8b/K-series interference).
PFX_TAG="$(printf '%s' "${STS_INSTALLER_PREFIX:-}" | sha256sum | cut -c1-6)"
pidfile="$SHIM_ROOT/${PFX_TAG}.${unit:-unknown}.pid"

start_unit() {
  local uf; uf="$(unit_file "$unit")"
  [ -f "$uf" ] || { echo "unit not found: $unit" >&2; return 1; }
  local envf bin args
  envf="$(grep -m1 '^EnvironmentFile=' "$uf" | cut -d= -f2-)"
  exec_line="$(grep -m1 '^ExecStart=' "$uf" | cut -d= -f2-)"
  [ -n "$exec_line" ] || { echo "no ExecStart in $unit" >&2; return 1; }
  local envargs=()
  if [ -f "$envf" ]; then
    while IFS='=' read -r k v; do
      [ -n "$k" ] && envargs+=("$k=$v")
    done < <(grep -E '^[A-Za-z_][A-Za-z0-9_]*=' "$envf" | sed 's/^"//;s/"$//' | tr -d '"')
  fi
  # 9>&- : the daemon must NOT inherit the updater's lock fd (flock would
  # stay held by the long-lived daemon after the updater exits — observed in
  # the U-series lab; real systemd sanitizes fds, the shim must too).
  ( cd "$(dirname "$(unit_file "$unit")")/../.." 2>/dev/null || cd /
    exec env "${envargs[@]}" $exec_line ) 9>&- >>"$SHIM_ROOT/${PFX_TAG}.${unit}.log" 2>&1 &
  echo $! > "$pidfile"
  return 0
}

case "$cmd" in
  start|restart)
    # restart = stop (if any) then start, exactly like the real thing
    if [ -f "$pidfile" ] && kill -0 "$(cat "$pidfile")" 2>/dev/null; then
      kill "$(cat "$pidfile")" 2>/dev/null
      for i in 1 2 3 4 5 6 7 8 9 10; do kill -0 "$(cat "$pidfile")" 2>/dev/null || break; sleep 0.1; done
      kill -9 "$(cat "$pidfile")" 2>/dev/null || true
    fi
    start_unit
    echo "started (prefix-tag ${PFX_TAG}; restarts recorded: $(cat "$SHIM_ROOT/${unit}.restarts" 2>/dev/null || echo 0))"
    ;;
  stop)
    if [ -f "$pidfile" ]; then
      pid="$(cat "$pidfile")"
      kill "$pid" 2>/dev/null || true
      for i in 1 2 3 4 5 6 7 8 9 10; do kill -0 "$pid" 2>/dev/null || break; sleep 0.1; done
      kill -9 "$pid" 2>/dev/null || true
      rm -f "$pidfile"
    fi
    ;;
  is-active)
    if [ -f "$pidfile" ] && kill -0 "$(cat "$pidfile")" 2>/dev/null; then
      echo active; exit 0
    fi
    echo inactive; exit 3
    ;;
  is-enabled)
    # enabled state is a MARKER (like systemd's [Install] symlink), not the
    # bare unit-file existence — disable really removes it, so a post-disable
    # is-enabled check can prove the disable happened (V19 Part 8).
    [ -f "$(unit_file "$unit")" ] && [ -f "$SHIM_ROOT/${PFX_TAG}.${unit}.enabled" ] && echo enabled && exit 0
    echo disabled; exit 1
    ;;
  enable)
    mkdir -p "$SHIM_ROOT"
    : > "$SHIM_ROOT/${PFX_TAG}.${unit}.enabled"
    echo "enabled (recorded)"; exit 0
    ;;
  disable)
    # V19 Part 8 negative-test hook: STS_SHIM_DISABLE_FAIL lists units whose
    # disable must FAIL (marker kept) — the installer must then fail closed.
    case " ${STS_SHIM_DISABLE_FAIL:-} " in
      *" $unit "*) echo "shim: simulated disable failure for $unit" >&2; exit 1 ;;
    esac
    rm -f "$SHIM_ROOT/${PFX_TAG}.${unit}.enabled"
    exit 0
    ;;
  daemon-reload)
    exit 0
    ;;
  *)
    echo "shim: unsupported command: $cmd" >&2
    exit 1
    ;;
esac
