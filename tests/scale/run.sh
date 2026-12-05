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
exit $rc
