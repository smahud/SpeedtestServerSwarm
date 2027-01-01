#!/usr/bin/env python3
"""tests/entropy-lab/probe.py — external-client reachability probe.

Runs INSIDE the external client namespace (started by lab.py via nsenter)
and validates the Part 3 common infrastructure contract for every node:
public TCP 8080 reachable and answering, public UDP 8080 echoing.
Writes results.json (shared filesystem). Layer-1 evidence only.
"""
import json, socket, sys, time
from concurrent.futures import ThreadPoolExecutor

targets = json.load(open(sys.argv[1]))
out = sys.argv[2]

def probe_one(t):
    r = {"pid": t["pid"], "addr": t["addr"], "tcp": None, "udp": None,
         "tcp_ms": None, "udp_ms": None, "tcp6": None}
    # UDP 8080 (echo) FIRST — this warms the bridge ARP entry through the
    # shaped path so the TCP handshake that follows is not lost to a cold
    # ARP resolution racing the probe timeout; retries absorb netem loss.
    t0 = time.time()
    try:
        u = socket.socket(socket.AF_INET, socket.SOCK_DGRAM)
        u.settimeout(t.get("timeout", 4))
        r["udp"] = False
        for _ in range(3):
            u.sendto(b"ELAB-PING", (t["addr"], 8080))
            try:
                data, _ = u.recvfrom(2048)
                r["udp"] = data == b"ELAB-PING"
                break
            except socket.timeout:
                continue
        u.close()
    except Exception as e:
        r["udp"] = "%s" % type(e).__name__
    r["udp_ms"] = round((time.time() - t0) * 1000, 2)
    # TCP 8080. Layer-1 listener: send-then-read banner. Real daemon
    # (http=true): the HTTP lane answers any request — /ping.
    t0 = time.time()
    try:
        s = socket.create_connection((t["addr"], 8080), timeout=t.get("timeout", 6))
        s.settimeout(t.get("timeout", 6))
        if t.get("http"):
            s.sendall(b"GET /ping HTTP/1.0\r\nHost: elab\r\n\r\n")
            banner = s.recv(256)
            r["tcp"] = len(banner) > 0 and (b"HTTP/" in banner or b"PONG" in banner or b"\n" in banner)
        else:
            s.sendall(b"ELAB-HELLO\n")
            banner = s.recv(64)
            r["tcp"] = banner.startswith(b"ELAB")
        s.close()
    except Exception as e:
        r["tcp"] = "%s" % type(e).__name__
    r["tcp_ms"] = round((time.time() - t0) * 1000, 2)
    # IPv6 (dual-stack listener; infra mode, direct attach only)
    if t.get("addr6"):
        try:
            s6 = socket.create_connection((t["addr6"], 8080), timeout=2)
            s6.settimeout(2)
            s6.sendall(b"ELAB-HELLO\n")
            b6 = s6.recv(64)
            r["tcp6"] = b6.startswith(b"ELAB")
            s6.close()
        except Exception as e:
            r["tcp6"] = "%s" % type(e).__name__
    return r

with ThreadPoolExecutor(max_workers=min(16, len(targets) or 1)) as ex:
    res = list(ex.map(probe_one, targets))
json.dump({"t": time.time(), "results": res}, open(out, "w"), indent=1)
ok = sum(1 for r in res if r["tcp"] is True and r["udp"] is True)
print("probe: %d/%d nodes TCP+UDP OK" % (ok, len(res)))
