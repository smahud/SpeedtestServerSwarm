#!/usr/bin/env python3
"""V52 Agent3 — mux-edge battery: protocol classifier edge cases on the engine port.
Findings from interactive probing, recorded as structured JSONL (OBSERVED)."""
import socket, time, json, os

HOST, PORT = "127.0.0.1", 8080
OUT = "/home/z/my-project/work/v52/artifacts/agent3-server/probe_results_mux_edges.jsonl"
results = []

def probe(case, writes, wait=3.0, gap=0.3):
    s = socket.create_connection((HOST, PORT), timeout=6)
    buf = b""
    for w in writes:
        s.sendall(w)
        time.sleep(gap)
        s.settimeout(wait)
        try:
            while True:
                d = s.recv(65536)
                if not d:
                    buf += b"<CLOSED>"
                    break
                buf += d
        except socket.timeout:
            pass
    results.append({"case": case, "writes": [w.decode('latin1') for w in writes],
                    "resp": buf.decode('latin1'), "resp_len": len(buf)})
    print(f"{case}: {buf[:120]!r}")
    try: s.close()
    except Exception: pass

# single-line normal ops (baseline)
probe("M01 GETIP single line", [b"GETIP\n"], wait=1.5)
probe("M02 PING single line", [b"PING 3\n"], wait=1.5)
# multi-line chunks, non-HTTP-method prefix
probe("M03 PING+GETIP one write", [b"PING 3\nGETIP\n"])
probe("M04 FOO+BAR one write", [b"FOO\nBAR\n"])
probe("M05 A+B+C three strikes", [b"A\nB\nC\n"])
# GET-prefixed engine command + extra bytes in same chunk
probe("M06 GETIP+trailing-byte", [b"GETIP\nX"])
probe("M07 GETIP+X+newline -> HTTP400", [b"GETIP\nX", b"\n"])
probe("M08 GETIP+GETIP one write", [b"GETIP\nGETIP\n"])
probe("M09 GETIP+PING one write", [b"GETIP\nPING 3\n"])
probe("M10 GETIP extra-arg then blank", [b"GETIP extra\n", b"\n"])
# HTTP method words + garbage
probe("M11 HEAD+X+nl", [b"HEAD\nX\n"])
probe("M12 POST+X+nl", [b"POST\nX\n"])
probe("M13 OPTIONS+X+nl", [b"OPTIONS\nX\n"])
probe("M14 GET+X+nl", [b"GET\nX\n"])
# upload bulk-after-command (real client behavior)
probe("M15 UPLOAD+data one write", [b"UPLOAD 20\n" + b"d" * 10], wait=1.5)
# GETIP then second write later (recovery)
probe("M16 GETIP then later GETIP", [b"GETIP\n", b"GETIP\n"], wait=1.5)

with open(OUT, "w") as f:
    for r in results:
        f.write(json.dumps(r) + "\n")
print(f"\n== wrote {len(results)} mux-edge cases to {OUT}")
