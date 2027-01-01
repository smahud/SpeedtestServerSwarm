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
set -u
cd "$(dirname "$0")"
ROOT=$(cd ../.. && pwd)
export PATH=/tmp/gotool/go/bin:$PATH

mkdir -p /tmp/elab/runs
python3 profiles.py --out /tmp/elab/profiles.json

# V70 P0.7: rebuild whenever any source file is newer than the binary
# (stale-binary reuse made invisible by an mtime-only check is a defect)
BIN=/tmp/elab/speedtestserver
STALE=0
if [ ! -x "$BIN" ]; then STALE=1
else
  [ -n "$(find "$ROOT" -name '*.go' -newer "$BIN" -not -path '*/node_modules/*' 2>/dev/null | head -1)" ] && STALE=1
fi
if [ "$STALE" = "1" ]; then
  go build -o "$BIN" "$ROOT/cmd/speedtestserver" || exit 1
  echo "daemon rebuilt: $(sha256sum "$BIN" | cut -c1-16)..."
fi

INFRA=${*:-"1 2 3 5 10 20"}
[ "${INFRA_FULL:-0}" = "1" ] && INFRA="$INFRA 50 100"
DAEMON_SCALES=${DAEMON_SCALES:-"3 5"}
FAULTS_ON=${FAULTS:-1}
SHARED_ON=${SHARED:-1}
CTRL_ON=${CONTROLLER:-1}

for S in $INFRA; do
  echo "== infra scale $S =="
  timeout 900 unshare -rmn python3 lab.py run --scale "$S" --mode infra 2>&1 | grep -E "^verify|^RUN|Error" || true
done

for S in $DAEMON_SCALES; do
  echo "== daemon scale $S =="
  timeout 900 unshare -rmn python3 lab.py run --scale "$S" --mode daemon --bench --bench-mb 8 2>&1 | grep -E "^verify|^bench|^RUN|Error" || true
done

if [ "$FAULTS_ON" = "1" ]; then
  for ft in link_down oneway_drop daemon_kill rate_collapse loss_burst udp_silent; do
    echo "== fault $ft =="
    MODE=infra
    case "$ft" in rate_collapse|loss_burst) MODE=daemon;; esac   # V70: throughput faults measured
    timeout 600 unshare -rmn python3 lab.py run --scale 5 --mode $MODE --fault "$ft@P003" 2>&1 | grep -E "^fault|^fault-bench|^RUN|Error" || true
  done
fi

if [ "$SHARED_ON" = "1" ]; then
  echo "== shared-ISP bottleneck bench (all 6 nodes behind isp 1) =="
  timeout 900 unshare -rmn python3 lab.py run --scale 6 --mode daemon --isp-override 1 --bench --bench-mb 16 2>&1 | grep -E "^verify|^bench|^RUN|Error" || true
fi

if [ "$CTRL_ON" = "1" ]; then
  echo "== control-plane join (daemon, controller) =="
  timeout 900 unshare -rmn python3 lab.py run --scale 5 --mode daemon --controller 2>&1 | grep -E "^verify|^RUN|members|Error" || true
fi

python3 lab.py summarize 2>/dev/null || true
echo "done — results in /tmp/elab/runs/"
