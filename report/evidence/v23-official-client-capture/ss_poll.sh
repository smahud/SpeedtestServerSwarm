#!/bin/bash
# ss_poll.sh — V23 Phase C client-side connection capture.
# Polls ss at a fixed interval for TCP and UDP sockets toward the target,
# writing one CSV-ish line per socket sighting to OUT. Fields:
#   ts|fam|state|local|peer|process
# Runs until killed (SIGTERM). No root needed: sockets of our own child
# processes carry process info; foreign sockets list without -p details.
OUT="$1"; TARGET="$2"; INTERVAL="${3:-0.1}"
: > "$OUT"
while true; do
  ts=$(date +%s.%N)
  ss -tnpH "dst $TARGET" 2>/dev/null | awk -v ts="$ts" -F' ' '
    { proc=""; for(i=6;i<=NF;i++) proc=proc" "$i;
      print ts"|tcp|"$1"|"$4"|"$5"|"proc }' >> "$OUT"
  ss -unpH "dst $TARGET" 2>/dev/null | awk -v ts="$ts" -F' ' '
    { proc=""; for(i=4;i<=NF;i++) proc=proc" "$i;
      print ts"|udp|"$1"|"$3"|"proc }' >> "$OUT"
  sleep "$INTERVAL"
done
