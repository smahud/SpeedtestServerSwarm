#!/usr/bin/env bash
# ============================================================================
# F23 scale lab — 100 REAL daemon instances + 1000-identity stress.
# ----------------------------------------------------------------------------
# Runs the scalelab driver (real processes, real sockets on loopback
# aliases; the sandbox/controller needs no extra privileges because the
# whole 127.0.0.0/8 is local). Targets (V5 §4/F23):
#   convergence <= 120s for 100 members (p50/p95/p99 reported)
#   recovery    <= 300s (controller restart -> every node enrolled again)
#   native throughput regression <= 5% vs matched standalone baseline
# Resource metrics: RSS per daemon, total, state disk.
# Evidence JSON is copied into report/ by the caller (see evidence report).
# ============================================================================
set -u
set -o pipefail
HERE="$(cd "$(dirname "$0")" && pwd)"
ROOT="$(cd "$HERE/../.." && pwd)"
WORK="${STS_SCALE_WORK:-$(mktemp -d -t sts-scale-XXXXXX)}"
REPORT="${STS_SCALE_REPORT:-$WORK/scale-report.json}"

GO_BIN="$(command -v go || true)"
[ -n "$GO_BIN" ] || { echo "scale: go toolchain required"; exit 1; }
echo "scale lab: building daemon + driver (CGO_ENABLED=0 — the RELEASE build
configuration: the pure-Go resolver avoids the cgo thread pool, which
matters at 100 concurrent daemons on a thread-budgeted sandbox)"
CGO_ENABLED=0 "$GO_BIN" build -o "$WORK/speedtestserver" "$ROOT/cmd/speedtestserver" || exit 1
CGO_ENABLED=0 "$GO_BIN" build -o "$WORK/scalelab" "$ROOT/tests/scale/scalelab" || exit 1

echo "scale lab: workdir $WORK"
"$WORK/scalelab" -bin "$WORK/speedtestserver" -work "$WORK" -nodes "${STS_SCALE_NODES:-100}" -report "$REPORT"
rc=$?
echo "scale lab: report at $REPORT (rc=$rc)"
# NOTE (V62 post-closeout audit): the previous unconditional `exit $rc` here
# made the WG matrix below UNREACHABLE dead code — every CI run labelled
# "scale-lab success" had actually executed only the WG-off baseline
# (scale-report.json wg_overlay:false). The gate M11 was therefore never
# exercised. Fixed: fail-fast preserved (baseline failure exits immediately),
# success falls through so the WG rows actually run; any WG row failure fails
# the script; final exit code aggregates (0 only if every row passed).
if [ "$rc" != "0" ]; then
  exit "$rc"
fi

# ============================================================================
# V62 Part 11 — WireGuard-enabled scale matrix (3/10/50/100).
# The baseline above measures the pre-V61 control-plane contract with the
# overlay OFF (fixed CPU budget). These rows run the SAME lab protocol with
# the overlay ON in every daemon (controller included) and verify OVERLAY
# convergence (peer tables + >=50% live handshakes) within the same 120s
# target. Thresholds are never weakened: every target of the base protocol
# must ALSO pass in every WG row (conv/recovery/regression/locator + WG).
# Relay failure / direct-path recovery / return-to-P2P are covered by the
# dedicated wgtunnel regression suite (TestRelayFailoverAndReplacement,
# TestTunnelRelayFallback, TestOverlaySurvivesServingSuspension).
# ============================================================================
WG_MATRIX="${STS_SCALE_WG_MATRIX:-3 10 50 100}"
if [ "${STS_SCALE_WG:-1}" = "1" ]; then
  for N in $WG_MATRIX; do
    WREPORT="$WORK/scale-report-wg-$N.json"
    echo "scale lab (wg-overlay ON): $N nodes"
    "$WORK/scalelab" -bin "$WORK/speedtestserver" -work "$WORK/wg-$N" -nodes "$N" -wg-overlay -report "$WREPORT"
    rc=$?
    cp "$WREPORT" "$ROOT/report/2026-12-31-scale-wg-$N.json" 2>/dev/null || true
    if [ "$rc" != "0" ]; then
      echo "scale lab (wg-overlay $N): FAILED (rc=$rc)"
      exit "$rc"
    fi
  done
fi
exit 0
