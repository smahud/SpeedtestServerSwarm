#!/bin/bash
# x46-gate.sh — V46 admission-window instrument (node-side).
# Blocks NEW connection establishment to the measurement port (8080)
# while leaving ESTABLISHED flows untouched, and drains the provider
# edge's pre-opened half-open backend pool.
#
# usage: x46-gate.sh on|off|check|drain [logfile]
set -u
LOG="${2:-/tmp/x46-gate.log}"
# V46 instrument finding (X4b-v7): the bare-ACK rule ALSO matches PSH+ACK
# payload/ACK packets of ESTABLISHED flows (PSH is not in the tcp-flags
# mask), which stalls and aborts live sessions. REMOVED. The admission
# window is: SYN drop (R0) + continuous half-open pool drain. Established
# flows carry no SYN and are never matched by R0.
R0="-p tcp --dport 8080 --syn -j DROP"
R1=""  # retired (X4b-v7 instrument defect; kept for the off/check no-ops)

log() { echo "$(date -u +%FT%TZ) $1" >> "$LOG"; }

case "${1:-}" in
on)
  ok=1
  iptables -I INPUT 1 $R0 || ok=0
  ss -K state syn-recv dport = :8080 >/dev/null 2>&1
  # continuous drain: reap any half-open pool entry that forms during the
  # window (pre-window stragglers + edge restock attempts blocked by R0)
  ( for i in $(seq 1 200); do ss -K state syn-recv dport = :8080 >/dev/null 2>&1; sleep 0.2; done ) >/dev/null 2>&1 &
  if [ "$ok" = 1 ]; then log "gate_on_rules_inserted_pool_drained"; else log "gate_on_FAILED"; fi
  iptables -C INPUT $R0 >/dev/null 2>&1 && echo "R0:PRESENT" || echo "R0:MISSING"
  ;;
off)
  iptables -D INPUT $R0 >/dev/null 2>&1 && echo "R0:removed" || echo "R0:absent"
  pkill -f "x46-drain-loop" >/dev/null 2>&1 || true
  log "gate_off"
  ;;
check)
  iptables -C INPUT $R0 >/dev/null 2>&1 && echo "R0:PRESENT" || echo "R0:ABSENT"
  echo "syn_recv_now: $(ss -tn state syn-recv '( dport = :8080 )' | tail -n +2 | wc -l)"
  ;;
drain)
  n=$(ss -tn state syn-recv '( dport = :8080 )' | tail -n +2 | wc -l)
  ss -K state syn-recv dport = :8080 >/dev/null 2>&1
  log "pool_drained n=$n"
  echo "drained=$n"
  ;;
*)
  echo "usage: $0 on|off|check|drain [log]"; exit 64 ;;
esac
