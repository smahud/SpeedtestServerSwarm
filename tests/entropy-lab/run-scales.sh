#!/usr/bin/env bash
# tests/entropy-lab/run-scales.sh — V69 Workstream D: the scale matrix (Part 9.7)
#
# Each scale runs inside its own throwaway `unshare -rmn` parent, so every
# run is isolated and always cleaned up (namespaces die with the parent).
#
# usage: run-scales.sh [infra-scales]    (default: 1 2 3 5 10 20)
#        INFRA_FULL=1 ... adds 50 and 100 (resource-heavier)
#        DAEMON_SCALES="3 5 10"          daemon-mode layer-3 runs
#        FAULTS=1                        fault matrix on scale 3
#        SHARED=1                        shared-ISP bottleneck bench
#        CONTROLLER=1                    control-plane join test
#
# V70 Phase 3 (F70-15): FAIL-CLOSED. Every lab invocation's real exit
# status decides the script's exit status — the grep filters are DISPLAY
# ONLY (`set -o pipefail` + exit-code capture), timeouts (124), crashes
# and run_error records are failures, and a summarize crash fails the
# run too. The verdict is never green because a pipe swallowed an error.
set -euo pipefail
cd "$(dirname "$0")"
ROOT=$(cd ../.. && pwd)
export PATH=/tmp/gotool/go/bin:$PATH

FAIL=0
run_lab () {
  # run_lab <label> <timeout-secs> <args...> — display-filtered, exit-status-honest
  # (V70 Phase 3 / F70-15: the grep is DISPLAY ONLY; the lab process's own
  # exit status — including timeout 124, crashes and recorded run_error —
  # decides failure. Failures are collected and surfaced at the end.)
  local label="$1"; shift
  local tmo="$1"; shift
  echo "== $label =="
  set +e
  timeout "$tmo" unshare -rmn python3 lab.py "$@" 2>&1 | grep -E "$LAB_GREP"
  local ps0="${PIPESTATUS[0]}"
  set -e
  if [ "$ps0" != "0" ]; then
    echo "FAIL: $label (lab exit status $ps0)" >&2
    FAIL=1
  fi
}

mkdir -p /tmp/elab/runs
python3 profiles.py --out /tmp/elab/profiles.json

# V70 Phase 3 CORRECTIVE (P0.7, audit defect 9.2): exact clean-source
# provenance REPLACES the mtime-only staleness check. A binary is reused
# ONLY when its recorded provenance (binary digest + source SHA) matches
# the exact CLEAN HEAD; a dirty tree or an unproven/stale binary fails
# closed. The sidecar (<bin>.prov) is written by THIS runner at build time
# and independently verified by lab.py before any evidence run.
BIN=/tmp/elab/speedtestserver
PROV="$BIN.prov"
SRC_SHA=$(git -C "$ROOT" rev-parse HEAD) || exit 1
if [ -n "$(git -C "$ROOT" status --porcelain)" ]; then
  echo "provenance fail-closed: dirty working tree — commit or clean before evidence runs" >&2
  exit 1
fi
REUSE=0
if [ -x "$BIN" ] && [ -f "$PROV" ]; then
  BIN_SHA=$(sha256sum "$BIN" | cut -d' ' -f1)
  PS=$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1])).get("source_sha",""))' "$PROV" 2>/dev/null)
  PB=$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1])).get("binary_sha256",""))' "$PROV" 2>/dev/null)
  if [ "$PS" = "$SRC_SHA" ] && [ "$PB" = "$BIN_SHA" ]; then REUSE=1; fi
fi
if [ "$REUSE" != "1" ]; then
  go build -o "$BIN" "$ROOT/cmd/speedtestserver" || exit 1
  printf '{"source_sha":"%s","binary_sha256":"%s","built_at":%s}\n' \
    "$SRC_SHA" "$(sha256sum "$BIN" | cut -d' ' -f1)" "$(date +%s)" > "$PROV"
  echo "daemon rebuilt from clean HEAD ${SRC_SHA:0:16}: $(sha256sum "$BIN" | cut -c1-16)..."
fi

INFRA=${*:-"1 2 3 5 10 20"}
[ "${INFRA_FULL:-0}" = "1" ] && INFRA="$INFRA 50 100"
DAEMON_SCALES=${DAEMON_SCALES:-"3 5"}
FAULTS_ON=${FAULTS:-1}
SHARED_ON=${SHARED:-1}
CTRL_ON=${CONTROLLER:-1}

LAB_GREP='^verify|^RUN|Error'

for S in $INFRA; do
  run_lab "infra scale $S" 900 run --scale "$S" --mode infra
done

for S in $DAEMON_SCALES; do
  LAB_GREP='^verify|^bench|^RUN|Error' run_lab "daemon scale $S" 900 run --scale "$S" --mode daemon --bench --bench-mb 8
done

if [ "$FAULTS_ON" = "1" ]; then
  for ft in link_down oneway_drop daemon_kill rate_collapse loss_burst udp_silent; do
    MODE=infra
    case "$ft" in rate_collapse|loss_burst) MODE=daemon;; esac   # V70: throughput faults measured
    LAB_GREP='^fault|^fault-bench|^RUN|Error' run_lab "fault $ft" 600 run --scale 5 --mode $MODE --fault "$ft@P003"
  done
fi

if [ "$SHARED_ON" = "1" ]; then
  LAB_GREP='^verify|^bench|^RUN|Error' run_lab "shared-ISP bottleneck bench (all 6 nodes behind isp 1)" 900 \
    run --scale 6 --mode daemon --isp-override 1 --bench --bench-mb 16
fi

if [ "$CTRL_ON" = "1" ]; then
  LAB_GREP='^verify|^RUN|members|Error' run_lab "control-plane join (daemon, controller)" 900 \
    run --scale 5 --mode daemon --controller
fi

# summarize: a crash here is a failure too (its stderr is evidence, not noise)
if ! python3 lab.py summarize; then
  echo "FAIL: summarize exited nonzero" >&2
  FAIL=1
fi

if [ "$FAIL" = "1" ]; then
  echo "SCALE MATRIX: FAIL (see the FAIL lines above; results in /tmp/elab/runs/)" >&2
  exit 1
fi
echo "done — results in /tmp/elab/runs/"
