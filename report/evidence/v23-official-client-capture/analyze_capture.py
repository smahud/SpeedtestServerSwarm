#!/usr/bin/env python3
"""analyze_capture.py — V23 Phase C: summarize the ss-poll capture of one
official-client session into the connection/phase model.

Input: the poll log (ts|fam|state|local|peer|process lines).
Output: JSON summary printed to stdout:
  - distinct TCP peer endpoints + local port counts (connection count)
  - distinct UDP flows
  - TCP state timeline buckets (concurrency over time)
  - peak concurrent ESTAB TCP conns
  - per-state sighting counts (SYN-SENT sightings = dial attempts)
"""
import json
import sys
from collections import defaultdict


def main(path):
    tcp_flows = set()   # (local, peer)
    udp_flows = set()
    state_counts = defaultdict(int)
    tcp_proc = {}
    buckets = defaultdict(set)  # 100ms time bucket -> estab flows
    first_ts, last_ts = None, None
    with open(path) as f:
        for line in f:
            parts = line.rstrip("\n").split("|")
            if len(parts) < 5:
                continue
            ts, fam, state, local, peer = parts[0], parts[1], parts[2], parts[3], parts[4]
            proc = parts[5].strip() if len(parts) > 5 else ""
            if first_ts is None:
                first_ts = ts
            last_ts = ts
            if fam == "tcp":
                tcp_flows.add((local, peer))
                state_counts[state] += 1
                if proc and peer not in tcp_proc:
                    tcp_proc[peer] = proc
                if state == "ESTAB":
                    b = int(float(ts) * 10)
                    buckets[b].add((local, peer))
            elif fam == "udp":
                udp_flows.add((local, peer))
    peak = max((len(v) for v in buckets.values()), default=0)
    estab_hist = [len(buckets[b]) for b in sorted(buckets)]
    out = {
        "capture": {
            "first_ts": first_ts,
            "last_ts": last_ts,
            "duration_s": (float(last_ts) - float(first_ts)) if first_ts and last_ts else None,
        },
        "tcp": {
            "distinct_flows": len(tcp_flows),
            "flows": sorted(tcp_flows),
            "state_sightings": dict(state_counts),
            "peak_concurrent_estab": peak,
            "estab_concurrency_series": estab_hist,
            "sample_peer_process": tcp_proc,
        },
        "udp": {
            "distinct_flows": len(udp_flows),
            "flows": sorted(udp_flows),
        },
    }
    json.dump(out, sys.stdout, indent=2)
    print()


if __name__ == "__main__":
    main(sys.argv[1])
