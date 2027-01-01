#!/usr/bin/env python3
"""tests/entropy-lab/listener.py — layer-1 (infrastructure-only) node listener.

Binds TCP and UDP 0.0.0.0:8080 inside a node namespace and answers:
  TCP : accept, read whatever the client sends, reply "ELAB-OK\\n"
  UDP : echo the datagram back to the sender
That is exactly the "common infrastructure contract" surface of Part 3
(public TCP/UDP 8080) — no protocol semantics. Used for infra-only scale
runs where the real daemon is not required (Part 9.9 layer separation:
layer-1 results are NOT protocol or measurement evidence).
"""
import socket, sys, threading

NO_UDP = "--no-udp" in sys.argv  # fault profile: TCP fine, UDP 8080 dead

def tcp_loop():
    # dual-stack: one AF_INET6 socket serves both v4-mapped and v6 clients
    s = socket.socket(socket.AF_INET6, socket.SOCK_STREAM)
    s.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
    s.setsockopt(socket.IPPROTO_IPV6, socket.IPV6_V6ONLY, 0)
    s.bind(("::", 8080))
    s.listen(16)
    while True:
        c, a = s.accept()
        try:
            c.settimeout(5)
            c.recv(4096)
            c.sendall(b"ELAB-OK\n")
        except Exception:
            pass
        finally:
            c.close()

def udp_loop():
    s = socket.socket(socket.AF_INET6, socket.SOCK_DGRAM)
    s.setsockopt(socket.IPPROTO_IPV6, socket.IPV6_V6ONLY, 0)
    s.bind(("::", 8080))
    while True:
        data, addr = s.recvfrom(2048)
        s.sendto(data, addr)

threading.Thread(target=tcp_loop, daemon=True).start()
if not NO_UDP:
    udp_loop()
else:
    import time
    while True:
        time.sleep(3600)
