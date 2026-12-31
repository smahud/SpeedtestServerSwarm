#!/usr/bin/env python3
"""WebSocket lane, one behaviour per line: pinned official server against ours.

Chromium-based browsers split every large WebSocket message into several frames
(RFC 6455 5.4). The official web engine counts one sent packet per answer, so
the number of answers per message decides the upload result it shows.

usage: ws_frames_probe.py official=<port> swarm=<port>     (loopback, see run.sh)
"""
import json
import random
import re
import socket
import struct
import sys
import time

UUID = "3f2b7c1e-5d8a-4c1b-9b1e-0a1b2c3d4e5f"
TEXT, BINARY, CONT, CLOSE, PING = 1, 2, 0, 8, 9


class WS:
    def __init__(self, port, path="/ws"):
        self.s = socket.create_connection(("127.0.0.1", port), 5)
        self.s.sendall((
            "GET %s HTTP/1.1\r\nHost: localhost:%d\r\nUser-Agent: Mozilla/5.0\r\nOrigin: https://www.speedtest.net\r\n"
            "Upgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==\r\nSec-WebSocket-Version: 13\r\n\r\n" % (path, port)).encode())
        self.b = b""
        while b"\r\n\r\n" not in self.b:
            self.b += self.s.recv(4096)
        self.b = self.b.split(b"\r\n\r\n", 1)[1]
        self.send(("HI " + UUID).encode(), TEXT)
        self.hello = self.answers(0.3)

    def send(self, payload, op, fin=True):
        n = len(payload)
        h = bytes([(0x80 if fin else 0) | op])
        h += bytes([0x80 | n]) if n < 126 else b"\xfe" + struct.pack(">H", n) if n < 65536 else b"\xff" + struct.pack(">Q", n)
        self.s.sendall(h + b"\0\0\0\0" + payload)

    def answers(self, wait=0.8):
        end, tail = time.time() + wait, []
        while time.time() < end:
            self.s.settimeout(max(0.01, end - time.time()))
            try:
                d = self.s.recv(65536)
            except socket.timeout:
                break
            except ConnectionResetError:
                tail = ["<reset>"]
                break
            if not d:
                tail = ["<end of connection>"]
                break
            self.b += d
        out = []
        while len(self.b) >= 2:
            n, p = self.b[1] & 127, 2
            if n == 126:
                n, p = struct.unpack(">H", self.b[2:4])[0], 4
            if len(self.b) < p + n:
                break
            op, body, self.b = self.b[0] & 15, self.b[p:p + n], self.b[p + n:]
            out.append("close %d" % struct.unpack(">H", body[:2]) if op == CLOSE else re.sub(r"\b\d{13}\b", "<ms>", body.decode("latin1").strip()))
        return out + tail


def upload(n):
    r = random.Random(1)
    return b"UPLOAD " + bytes(r.randrange(20, 120) for _ in range(n - 7))


def cases(port):
    data = upload(100_000)
    yield "hello on /ws", WS(port).hello
    try:
        yield "hello on /ws? (the URL the web engine uses)", WS(port, "/ws?").hello
    except OSError as e:
        yield "hello on /ws? (the URL the web engine uses)", [type(e).__name__]
    for parts in (1, 2, 4):
        w, k = WS(port), 100_000 // parts
        for i in range(parts):
            w.send(data[i * k:(i + 1) * k], CONT if i else BINARY, i == parts - 1)
        yield "upload of 100000 bytes in %d frame(s)" % parts, w.answers()
    w = WS(port)
    w.send(data[:50_000], BINARY, False)
    yield "first half of an upload only", w.answers()
    w.send(data[50_000:], CONT, True)
    yield "... then the second half", w.answers()
    w = WS(port)
    big = upload(3_000_000)
    w.send(big, BINARY, False)
    w.send(b"z" * 3_000_000, CONT, True)
    yield "6 MB upload in 2 frames (limit is 5 MiB per frame)", w.answers(2)
    w = WS(port)
    w.send(data[:50_000], BINARY, False)
    w.send(b"abc", PING, True)
    yield "ping frame inside an unfinished upload", w.answers()
    w = WS(port)
    w.send(struct.pack(">H", 1000), CLOSE)
    yield "close frame, code 1000", w.answers(1.5)
    w = WS(port)
    w.send(struct.pack(">H", 1001) + b"bye", CLOSE)
    yield "close frame, code 1001", w.answers(1.5)
    w = WS(port)
    w.send(b"PING", TEXT, False)
    w.send(b" 1", CONT, True)
    yield "text command split over 2 frames", w.answers()


if __name__ == "__main__":
    table = {}
    for arg in sys.argv[1:]:
        name, port = arg.split("=")
        for case, got in cases(int(port)):
            table.setdefault(case, {})[name] = json.dumps(got)
    for case, got in table.items():
        print("%-9s %s" % ("same" if len(set(got.values())) == 1 else "DIFFERENT", case))
        for name, answers in got.items():
            print("          %-9s %s" % (name, answers))
