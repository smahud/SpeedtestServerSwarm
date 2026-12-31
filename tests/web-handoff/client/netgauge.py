#!/usr/bin/env python3
"""LAB ONLY. Replays the native protocol of the CLI and the apps (NetGauge, not
HTTP) against the registered hostname, over plain TCP and over TLS without
ALPN. It is NOT an official client: it only shows that a server with the web
handoff switched on still serves that lane completely and by itself. The real
CLI cannot run in here, its licence check needs a live answer from Ookla.
"""
import json
import os
import socket
import ssl
import sys
import threading
import time
import uuid

HOST, SECONDS, CONNECTIONS = sys.argv[1], 5, 4
GUID = str(uuid.uuid4())


class Conn:
    def __init__(self, tls):
        self.s = socket.create_connection((HOST, 8080), 5)
        self.s.settimeout(20)
        if tls:
            self.s = ssl.create_default_context(cafile="/etc/ssl/certs/ca-certificates.crt").wrap_socket(self.s, server_hostname=HOST)
        self.f = self.s.makefile("rb")
        assert self.ask("HI " + GUID).startswith("HELLO ")

    def ask(self, line):
        self.s.sendall(line.encode() + b"\n")
        return self.f.readline().decode().strip()

    def download(self, n):
        self.s.sendall(b"DOWNLOAD %d\n" % n)
        got = self.f.read(n)
        assert len(got) == n and got.startswith(b"DOWNLOAD ") and got.endswith(b"\n")
        return n

    def upload(self, n):
        head = b"UPLOAD %d 0\n" % n
        self.s.sendall(head + b"u" * (n - len(head)))
        assert self.f.readline().startswith(b"OK %d " % n)
        return n


def stage(verb, size, tls):
    moved, start = [], time.time()

    def work():
        c = Conn(tls)
        while time.time() - start < SECONDS:
            moved.append(getattr(c, verb)(size))

    threads = [threading.Thread(target=work) for _ in range(CONNECTIONS)]
    [t.start() for t in threads]
    [t.join() for t in threads]
    return sum(moved), time.time() - start


out = {"server": "75239", "uuid": GUID, "dl_bytes": 0, "ul_bytes": 0, "lanes": {}}
seconds = {"dl": 0, "ul": 0}
for tls in (False, True):
    c = Conn(tls)
    # the expected client address differs per harness: the canonical netns lab
    # pins 198.51.100.2, the one-machine loopback variant is 127.0.0.1
    expect_ip = os.environ.get("LAB_CLIENT_IP", "198.51.100.2")
    assert c.ask("PING 1").startswith("PONG ") and c.ask("GETIP").startswith("YOURIP " + expect_ip)
    lane = out["lanes"]["tls" if tls else "tcp"] = {}
    for key, verb in (("dl", "download"), ("ul", "upload")):
        n, t = stage(verb, 2_000_000, tls)
        lane[key + "_mbps"] = round(n * 8 / t / 1e6, 1)
        out[key + "_bytes"] += n
        seconds[key] += t
out["dl_mbps"], out["ul_mbps"] = (out[k + "_bytes"] * 8 / seconds[k] / 1e6 for k in ("dl", "ul"))
print(json.dumps(out))
