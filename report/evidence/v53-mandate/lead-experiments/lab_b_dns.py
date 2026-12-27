#!/usr/bin/env python3
"""E-B: authoritative-ish DNS server answering A queries with TWO addresses,
rotating order per query, TTL=2s. Single-threaded UDP + TCP on 127.0.0.1:53."""
import socket, struct, threading, sys

HOST = b"labtest.example."
IPS = [b"\x0a\x00\x00\x02", b"\x0a\x00\x00\x03"]  # 10.0.0.2, 10.0.0.3
TTL = 2
rotate = {"i": 0}

def build_answer(q):
    import time; print(f"Q {time.time():.2f} qname={q[12:20]!r}", flush=True)
    # minimal DNS: echo question, answer A
    parts = q.split(b"\x00", 1)
    qdcount = struct.unpack("!H", q[4:6])[0]
    # header: id + flags
    ident = q[:2]
    # find end of qname (first 0)
    i = 12
    while q[i] != 0:
        i += 1 + q[i]
    end_q = i + 5  # null + qtype + qclass
    answer = bytearray(ident)
    answer += struct.pack("!HHHHH", 0x8180, qdcount, 1, 0, 0)
    answer += q[12:end_q]
    idx = rotate["i"]
    rotate["i"] += 1
    first, second = IPS[idx % 2], IPS[(idx + 1) % 2]
    for ip in (first, second):
        answer += b"\xc0\x0c"  # pointer to qname
        answer += struct.pack("!HHIH", 1, 1, TTL, 4)
        answer += ip
    return bytes(answer)

def serve_udp():
    s = socket.socket(socket.AF_INET, socket.SOCK_DGRAM)
    s.bind(("127.0.0.1", 53))
    while True:
        data, addr = s.recvfrom(512)
        try:
            s.sendto(build_answer(data), addr)
        except Exception as e:
            print("udp err", e, file=sys.stderr)

def serve_tcp():
    s = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
    s.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
    s.bind(("127.0.0.1", 53))
    s.listen(4)
    while True:
        c, addr = s.accept()
        try:
            ln = struct.unpack("!H", c.recv(2))[0]
            data = c.recv(ln)
            resp = build_answer(data)
            c.send(struct.pack("!H", len(resp)) + resp)
        except Exception:
            pass
        finally:
            c.close()

if __name__ == "__main__":
    threading.Thread(target=serve_tcp, daemon=True).start()
    print("dns up on 127.0.0.1:53 (rotate per query, TTL=2)")
    serve_udp()
