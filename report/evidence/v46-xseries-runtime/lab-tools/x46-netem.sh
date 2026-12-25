#!/bin/bash
# x46-netem.sh — V46 X5 race instrument (node-side handshake pacing).
#
# Delays the node's TCP SYN-ACKs on the measurement port (sport 8080, SYN
# bit set) by DELAY ms +/- JITTER, forcing every NEW backend establishment
# (fresh edge dials AND on-demand pool backends) to complete late at the
# client. Established payload packets (no SYN flag) are never matched.
# A periodic half-open drain forces the provider edge to open on-demand
# backends instead of attaching already-completed pool entries.
#
# usage: x46-netem.sh on DELAY_MS JITTER_MS [LOG]
#        x46-netem.sh off [LOG]
#        x46-netem.sh status
set -u
LOG="${4:-/tmp/x46-netem.log}"
DEV=$(ip route get 1.1.1.1 2>/dev/null | head -1 | grep -oE 'dev [a-z0-9]+' | awk '{print $2}')

log() { echo "$(date -u +%FT%TZ) $1" >> "$LOG"; }

case "${1:-}" in
on)
  D="${2:?delay ms required}"; J="${3:-50}"
  tc qdisc replace dev "$DEV" root handle 1: prio bands 3 || { log "qdisc_replace_FAILED"; echo "FAILED:qdisc"; exit 1; }
  tc qdisc add dev "$DEV" parent 1:3 handle 30: netem delay "${D}ms" "${J}ms" distribution normal 2>/dev/null || \
    tc qdisc add dev "$DEV" parent 1:3 handle 30: netem delay "${D}ms" "${J}ms" || { log "netem_add_FAILED"; echo "FAILED:netem"; exit 1; }
  tc filter add dev "$DEV" protocol ip parent 1:0 prio 3 u32 \
    match ip protocol 6 0xff match ip sport 8080 0xffff \
    match u8 0x02 0x02 at 33 flowid 1:3 || { log "filter_add_FAILED"; echo "FAILED:filter"; exit 1; }
  # periodic half-open drain (forces on-demand backend establishment at the edge)
  ( for i in $(seq 1 400); do ss -K state syn-recv dport = :8080 >/dev/null 2>&1; sleep 0.15; done ) >/dev/null 2>&1 &
  log "netem_on delay=${D}ms jitter=${J}ms dev=$DEV"
  echo "NETEM:ON dev=$DEV delay=${D}ms jitter=${J}ms"
  tc qdisc show dev "$DEV" | head -3
  ;;
off)
  tc qdisc del dev "$DEV" root 2>/dev/null
  log "netem_off"
  echo "NETEM:OFF"
  tc qdisc show dev "$DEV" | head -2
  ;;
status)
  tc qdisc show dev "$DEV" | head -3
  tc filter show dev "$DEV" 2>/dev/null | head -3
  ;;
*)
  echo "usage: $0 on DELAY_MS JITTER_MS [log] | off [log] | status"; exit 64 ;;
esac
