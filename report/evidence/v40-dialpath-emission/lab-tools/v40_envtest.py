#!/usr/bin/env python3
"""V40 environment capability test (T1-T4, V39 precedent).

T1: TCP listener accepts a local connection (no transparent interception)
T2: refused port gives ECONNREFUSED (fail-fast semantics observable)
T3: UDP listener receives a datagram
T4: dual A-record-style two-listener selection works (two ports, both reachable)
"""
import socket, sys, threading, time

results = {}

# T1: TCP listener
def t1():
    s = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
    s.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
    s.bind(("127.0.0.1", 0)); s.listen(1)
    port = s.getsockname()[1]
    c = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
    c.settimeout(3)
    try:
        c.connect(("127.0.0.1", port))
        conn, _ = s.accept()
        c.send(b"hello-v40"); data = conn.recv(64)
        results["T1_tcp_listener"] = "PASS" if data == b"hello-v40" else f"FAIL data={data!r}"
        conn.close()
    except Exception as e:
        results["T1_tcp_listener"] = f"FAIL {type(e).__name__}: {e}"
    finally:
        c.close(); s.close()

# T2: ECONNREFUSED on closed port
def t2():
    s = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
    s.bind(("127.0.0.1", 0)); port = s.getsockname()[1]; s.close()
    time.sleep(0.1)
    c = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
    c.settimeout(3)
    try:
        c.connect(("127.0.0.1", port))
        results["T2_refused"] = "FAIL connected unexpectedly"
    except ConnectionRefusedError:
        results["T2_econnrefused"] = "PASS"
    except Exception as e:
        results["T2_econnrefused"] = f"FAIL {type(e).__name__}: {e}"
    finally:
        c.close()

# T3: UDP listener
def t3():
    s = socket.socket(socket.AF_INET, socket.SOCK_DGRAM)
    s.bind(("127.0.0.1", 0)); port = s.getsockname()[1]
    c = socket.socket(socket.AF_INET, socket.SOCK_DGRAM)
    c.settimeout(3)
    try:
        c.sendto(b"udp-v40", ("127.0.0.1", port))
        data, _ = s.recvfrom(64)
        results["T3_udp_listener"] = "PASS" if data == b"udp-v40" else f"FAIL data={data!r}"
    except Exception as e:
        results["T3_udp_listener"] = f"FAIL {type(e).__name__}: {e}"
    finally:
        c.close(); s.close()

# T4: two simultaneous listeners (multi-node mock prerequisite)
def t4():
    listeners = []
    ports = []
    for i in range(2):
        s = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
        s.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
        s.bind(("127.0.0.1", 0)); s.listen(1)
        listeners.append(s); ports.append(s.getsockname()[1])
    ok = True
    try:
        for p in ports:
            c = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
            c.settimeout(3)
            c.connect(("127.0.0.1", p))
            conn, _ = [l for l in listeners if l.getsockname()[1] == p][0].accept()
            c.send(b"x"); conn.recv(16)
            c.close(); conn.close()
    except Exception as e:
        ok = False
        results["T4_two_listeners"] = f"FAIL {type(e).__name__}: {e}"
    if ok:
        results["T4_two_listeners"] = "PASS"
    for s in listeners: s.close()

t1(); t2(); t3(); t4()
allpass = all(v == "PASS" for v in results.values())
for k, v in sorted(results.items()):
    print(f"{k}: {v}")
print("ENVIRONMENT_CAPABILITY:", "ALL_PASS" if allpass else "LIMITED")
sys.exit(0 if allpass else 1)
