#!/usr/bin/env python3
"""
V52 Agent3 — OoklaServer reference probe client.
Exercises the FULL surface of a local OoklaServer 2.11.5.2 instance:
  (a) TCP plaintext NetGauge engine
  (b) HTTP on the same port (protocol sniffing multiplexer)
  (c) WebSocket /ws (handshake implemented in raw Python)
  (d) TLS variants of all of the above on the same port
Records exact request->response bytes as JSONL. Purely local lab.
"""
import socket, ssl, json, sys, time, hashlib, base64, os, struct

HOST = os.environ.get("PROBE_HOST", "127.0.0.1")
PORT = int(os.environ.get("PROBE_PORT", "8080"))
OUT  = os.environ.get("PROBE_OUT", "/home/z/my-project/work/v52/artifacts/agent3-server/probe_results.jsonl")
GUID = "a3f5d2e1-4b6c-4d8e-9f01-234567890abc"

results = []

def rec(surface, case, req_bytes, resp_bytes, note=""):
    try:
        req_repr = req_bytes.decode("utf-8", "backslashreplace")
    except Exception:
        req_repr = repr(req_bytes)
    resp_hex = resp_bytes.hex()
    if len(resp_hex) > 8192:
        resp_hex = resp_hex[:8192] + f"...(+{len(resp_hex)-8192} hexchars)"
    try:
        resp_repr = resp_bytes[:600].decode("utf-8", "backslashreplace")
    except Exception:
        resp_repr = repr(resp_bytes[:600])
    results.append({
        "surface": surface, "case": case,
        "req": req_repr, "req_len": len(req_bytes),
        "resp_len": len(resp_bytes), "resp_hex": resp_hex,
        "resp_repr": resp_repr, "note": note,
        "sha256_64": hashlib.sha256(resp_bytes).hexdigest()[:64] if resp_bytes else "",
    })
    print(f"[{surface}] {case}: {len(resp_bytes)}B -> {resp_repr[:120]!r}")

def recv_all(sock, timeout=2.0, mark=None, deadline=12.0, cap=8 * 1024 * 1024):
    """Read until per-recv timeout; global deadline and byte cap prevent
    unbounded-stream cases (e.g. DOWNLOAD -1) from hanging the probe."""
    sock.settimeout(timeout)
    buf = b""
    t0 = time.time()
    try:
        while True:
            if time.time() - t0 > deadline or len(buf) >= cap:
                break
            data = sock.recv(65536)
            if not data:
                break
            buf += data
            if mark and mark in buf and len(buf) > 65536:
                break
    except (socket.timeout, ssl.SSLError, ConnectionResetError, OSError):
        pass
    return buf

# ---------- TCP helpers ----------
def tcp_connect():
    s = socket.create_connection((HOST, PORT), timeout=5)
    return s

def tls_connect():
    ctx = ssl.SSLContext(ssl.PROTOCOL_TLS_CLIENT)
    ctx.check_hostname = False
    ctx.verify_mode = ssl.CERT_NONE
    ctx.minimum_version = ssl.TLSVersion.TLSv1_2
    raw = socket.create_connection((HOST, PORT), timeout=5)
    return ctx.wrap_socket(raw, server_hostname=HOST)

def engine_session(surface, steps, fresh_per_step=True, connect=tcp_connect):
    """Each step = (case, bytes_to_send, note). Fresh connection per step by default."""
    for case, payload, note in steps:
        try:
            s = connect()
            if payload is not None:
                s.sendall(payload)
            resp = recv_all(s, 2.5, cap=(1 << 22) if "-1" in case else (8 << 20))
            if len(resp) >= (1 << 22) and "-1" in case:
                note = "STREAMING: hit 4MiB probe cap, server kept sending"
            try: s.close()
            except Exception: pass
            rec(surface, case, payload if payload is not None else b"<connect-only>", resp, note)
        except Exception as e:
            rec(surface, case, payload if payload is not None else b"<connect-only>", b"", f"EXC:{e}")

def engine_stream(surface, steps, connect=tcp_connect):
    """One connection, sequential steps, record response after each step."""
    s = connect()
    for case, payload, note in steps:
        try:
            if payload is not None:
                s.sendall(payload)
            resp = recv_all(s, 2.0)
            rec(surface, case, payload if payload is not None else b"<none>", resp, note)
        except Exception as e:
            rec(surface, case, payload if payload is not None else b"<none>", b"", f"EXC:{e}")
            try: s.close()
            except Exception: pass
            s = connect()
    try: s.close()
    except Exception: pass

# ---------- TCP engine case list ----------
def engine_cases(guid):
    return [
        ("T01 HI bare",            b"HI\n",                                  ""),
        ("T02 HI+guid",            b"HI " + guid.encode() + b"\n",            ""),
        ("T03 HI bad-arg",         b"HI not-a-uuid\n",                       ""),
        ("T04 HI 3+tokens",        b"HI " + guid.encode() + b" extra junk\n", ""),
        ("T05 GETIP",             b"GETIP\n",                                ""),
        ("T06 GETIP extra-arg",    b"GETIP extra\n",                          ""),
        ("T07 CAPABILITIES",       b"CAPABILITIES\n",                         ""),
        ("T08 PING arg",           b"PING 1\n",                               ""),
        ("T09 PING bare",          b"PING\n",                                 ""),
        ("T10 SERVERID",           b"SERVERID\n",                             ""),
        ("T11 UPTIME",             b"UPTIME\n",                               ""),
        ("T12 INITPLOSS",          b"INITPLOSS\n",                            ""),
        ("T13 PLOSS",              b"PLOSS\n",                                ""),
        ("T14 UPLOAD_STATS bare",  b"UPLOAD_STATS\n",                         ""),
        ("T15 UPLOAD_STATS args",  b"UPLOAD_STATS 1 10 0\n",                   ""),
        ("T16 DOWNLOAD 100",       b"DOWNLOAD 100\n",                         ""),
        ("T17 DOWNLOAD 0",         b"DOWNLOAD 0\n",                           ""),
        ("T18 DOWNLOAD -1",        b"DOWNLOAD -1\n",                          ""),
        ("T19 DOWNLOAD abc",       b"DOWNLOAD abc\n",                         ""),
        ("T20 UPLOAD 64",          b"UPLOAD 64\n" + b"A" * 32 + b"\n",         "cmd line=10B + 32B data"),
        ("T21 UPLOAD 4 (n<len)",   b"UPLOAD 4\n",                              "n < lineLen"),
        ("T22 QUIT",               b"QUIT\n",                                 ""),
        ("T23 BYE",                b"BYE\n",                                  ""),
        ("T24 unknown cmd",        b"FOOBAR\n",                               ""),
        ("T25 empty line",         b"\n",                                     ""),
        ("T26 garbage binary",     bytes(range(0, 64)),                       ""),
        ("T27 immediate close",    None,                                      "send nothing, close"),
        ("T28 CR-stripped HI",     b"HI\r\n",                                 ""),
        ("T29 hi lowercase",       b"hi\n",                                   ""),
        ("T30 GETIP then close",   b"GETIP\n",                                ""),
    ]

def engine_upload_session(surface, guid, connect=tcp_connect):
    """Realistic upload flow: HI, then UPLOAD <n> with exactly n bytes total."""
    try:
        s = connect()
        s.sendall(b"HI " + guid.encode() + b"\n")
        r1 = recv_all(s, 1.5)
        rec(surface, "U01 session HI", b"HI " + guid.encode() + b"\n", r1, "")
        # UPLOAD 100000: command line is 13 bytes -> send 99987 data bytes
        s.sendall(b"UPLOAD 100000\n" + b"Z" * 99987)
        r2 = recv_all(s, 2.5)
        rec(surface, "U02 UPLOAD 100000", b"UPLOAD 100000\n" + b"Z" * 99987, r2, "engine upload lane")
        s.sendall(b"UPLOAD_STATS 1 10 0\n")
        r3 = recv_all(s, 3.0)
        rec(surface, "U03 UPLOAD_STATS after upload", b"UPLOAD_STATS 1 10 0\n", r3, "")
        s.sendall(b"QUIT\n")
        r4 = recv_all(s, 1.5)
        rec(surface, "U04 QUIT", b"QUIT\n", r4, "")
        s.close()
    except Exception as e:
        rec(surface, "U-upload-session", b"", b"", f"EXC:{e}")

def engine_download_variants(surface, connect=tcp_connect):
    for n in [1000, 75000, 26214400]:
        try:
            s = connect()
            s.sendall(b"HI\n"); recv_all(s, 1.0)
            s.sendall(f"DOWNLOAD {n}\n".encode())
            resp = recv_all(s, 8.0, deadline=30, cap=n + 4096)
            rec(surface, f"D01 DOWNLOAD {n}", f"DOWNLOAD {n}\n".encode(), resp,
                f"expect {n} bytes")
            s.close()
        except Exception as e:
            rec(surface, f"D01 DOWNLOAD {n}", f"DOWNLOAD {n}\n".encode(), b"", f"EXC:{e}")

# ---------- HTTP ----------
def http_cases():
    return [
        ("GET /",                     "GET / HTTP/1.1\r\nHost: %s\r\nUser-Agent: hgo/1.0\r\nConnection: close\r\n\r\n"),
        ("GET /hello guid+nocache",   "GET /hello?guid=%s&nocache=v52lab HTTP/1.1\r\nHost: %s\r\nUser-Agent: hgo/1.0\r\nConnection: close\r\n\r\n"),
        ("GET /getip",                "GET /getip HTTP/1.1\r\nHost: %s\r\nUser-Agent: hgo/1.0\r\nConnection: close\r\n\r\n"),
        ("GET /capabilities",         "GET /capabilities HTTP/1.1\r\nHost: %s\r\nUser-Agent: hgo/1.0\r\nConnection: close\r\n\r\n"),
        ("GET /ping",                 "GET /ping?nocache=v52lab HTTP/1.1\r\nHost: %s\r\nUser-Agent: hgo/1.0\r\nConnection: close\r\n\r\n"),
        ("GET /download?size=1000",   "GET /download?size=1000&guid=%s HTTP/1.1\r\nHost: %s\r\nUser-Agent: hgo/1.0\r\nConnection: close\r\n\r\n"),
        ("POST /upload body",         "POST /upload HTTP/1.1\r\nHost: %s\r\nUser-Agent: hgo/1.0\r\nContent-Length: 2048\r\nConnection: close\r\n\r\n" + "U" * 2048),
        ("POST /upload?size=2048",    "POST /upload?guid=%s HTTP/1.1\r\nHost: %s\r\nUser-Agent: hgo/1.0\r\nContent-Length: 1024\r\nConnection: close\r\n\r\n" + "V" * 1024),
        ("GET /upload-stats",         "GET /upload-stats?dur=1&interval=10&index=0 HTTP/1.1\r\nHost: %s\r\nUser-Agent: hgo/1.0\r\nConnection: close\r\n\r\n"),
        ("GET /speedtest/latency.txt","GET /speedtest/latency.txt HTTP/1.1\r\nHost: %s\r\nUser-Agent: hgo/1.0\r\nConnection: close\r\n\r\n"),
        ("GET /latency.txt",          "GET /latency.txt HTTP/1.1\r\nHost: %s\r\nUser-Agent: hgo/1.0\r\nConnection: close\r\n\r\n"),
        ("POST /speedtest/upload.php","POST /speedtest/upload.php HTTP/1.1\r\nHost: %s\r\nUser-Agent: hgo/1.0\r\nContent-Length: 512\r\nConnection: close\r\n\r\n" + "W" * 512),
        ("GET /speedtest/random350x350.jpg", "GET /speedtest/random350x350.jpg HTTP/1.1\r\nHost: %s\r\nUser-Agent: hgo/1.0\r\nConnection: close\r\n\r\n"),
        ("GET /speedtest/crossdomain.xml",   "GET /speedtest/crossdomain.xml HTTP/1.1\r\nHost: %s\r\nUser-Agent: hgo/1.0\r\nConnection: close\r\n\r\n"),
        ("GET /crossdomain.xml",      "GET /crossdomain.xml HTTP/1.1\r\nHost: %s\r\nUser-Agent: hgo/1.0\r\nConnection: close\r\n\r\n"),
        ("HEAD /",                    "HEAD / HTTP/1.1\r\nHost: %s\r\nUser-Agent: hgo/1.0\r\nConnection: close\r\n\r\n"),
        ("GET unknown path",          "GET /definitely-not-a-path-xyz HTTP/1.1\r\nHost: %s\r\nUser-Agent: hgo/1.0\r\nConnection: close\r\n\r\n"),
        ("GET /hi",                   "GET /hi HTTP/1.1\r\nHost: %s\r\nUser-Agent: hgo/1.0\r\nConnection: close\r\n\r\n"),
        ("GET / no-Host",             "GET / HTTP/1.1\r\nUser-Agent: hgo/1.0\r\nConnection: close\r\n\r\n"),
        ("GET / wrong UA curl",       "GET /hello?guid=%s HTTP/1.1\r\nHost: %s\r\nUser-Agent: curl/7.68.0\r\nConnection: close\r\n\r\n"),
    ]

def http_session(surface, cases, connect=tcp_connect):
    for case, tmpl in cases:
        # Templates use %s placeholders; fill by scanning left-to-right:
        # a placeholder right after "guid=" gets the GUID, all others get HOST.
        out, rest = [], tmpl
        while "%s" in rest:
            pre, rest = rest.split("%s", 1)
            out.append(pre)
            out.append(GUID if pre.endswith("guid=") else HOST)
        out.append(rest)
        req_bytes = "".join(out).encode()
        try:
            s = connect()
            s.sendall(req_bytes)
            resp = recv_all(s, 3.0)
            s.close()
            rec(surface, case, req_bytes, resp, "")
        except Exception as e:
            rec(surface, case, req_bytes, b"", f"EXC:{e}")

# ---------- WebSocket ----------
GUID_WS = base64.b64encode(os.urandom(16)).decode()

def ws_handshake(sock, path="/ws", extra_headers=None):
    key = base64.b64encode(os.urandom(16)).decode()
    hdrs = f"GET {path} HTTP/1.1\r\nHost: {HOST}:{PORT}\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Key: {key}\r\nSec-WebSocket-Version: 13\r\nUser-Agent: hgo/1.0\r\n"
    if extra_headers:
        hdrs += extra_headers
    hdrs += "\r\n"
    sock.sendall(hdrs.encode())
    buf = b""
    sock.settimeout(3)
    while b"\r\n\r\n" not in buf:
        d = sock.recv(4096)
        if not d: break
        buf += d
    return buf

def ws_send(sock, payload, opcode=0x1, fin=True):
    if isinstance(payload, str):
        payload = payload.encode()
    b1 = (0x80 if fin else 0) | opcode
    hdr = bytes([b1])
    n = len(payload)
    if n < 126:
        hdr += bytes([0x80 | n])
    elif n < 65536:
        hdr += bytes([0x80 | 126]) + struct.pack(">H", n)
    else:
        hdr += bytes([0x80 | 127]) + struct.pack(">Q", n)
    mask = os.urandom(4)
    masked = bytes(b ^ mask[i % 4] for i, b in enumerate(payload))
    sock.sendall(hdr + mask + masked)

def ws_recv(sock, timeout=2.5):
    sock.settimeout(timeout)
    frames = []
    try:
        while True:
            d = sock.recv(65536)
            if not d: break
            frames.append(d)
            if sum(len(f) for f in frames) > 200000: break
    except (socket.timeout, ssl.SSLError, OSError):
        pass
    return b"".join(frames)

def ws_parse(buf):
    """Parse concatenated server->client frames (unmasked)."""
    out = []
    i = 0
    while i + 2 <= len(buf):
        b1, b2 = buf[i], buf[i+1]
        fin = bool(b1 & 0x80); op = b1 & 0x0F
        n = b2 & 0x7F; off = 2
        if n == 126:
            if i + 4 > len(buf): break
            n = struct.unpack(">H", buf[i+2:i+4])[0]; off = 4
        elif n == 127:
            if i + 10 > len(buf): break
            n = struct.unpack(">Q", buf[i+2:i+10])[0]; off = 10
        if i + off + n > len(buf):
            out.append(("PARTIAL", op, buf[i:].hex())); break
        payload = buf[i+off:i+off+n]
        out.append(("FRAME", op, payload.hex() if op != 1 else payload.decode("utf-8", "backslashreplace")))
        i += off + n
    return out

def ws_session(surface, path, connect=tcp_connect, binary=False):
    try:
        s = connect()
        hs = ws_handshake(s, path)
        rec(surface, f"WS-handshake {path}", b"GET " + path.encode() + b" (upgrade)", hs, "HTTP/1.1 101 expected")
        if b"101" not in hs.split(b"\r\n")[0]:
            s.close(); return
        # leftover bytes after handshake?
        rest = hs.split(b"\r\n\r\n", 1)[1] if b"\r\n\r\n" in hs else b""
        if rest:
            rec(surface, f"WS-initial-server-push {path}", b"<auto>", rest, "bytes after 101 before any client frame")
        # server may auto-send HELLO frame; wait briefly
        first = ws_recv(s, 1.5)
        if first:
            rec(surface, f"WS-auto-first-frame {path}", b"<none>", first, str(ws_parse(first)))
        for case, payload in [
            ("WS HI framed",        "HI"),
            ("WS HI+guid framed",   "HI " + GUID),
            ("WS HI with newline",  "HI\n"),
            ("WS GETIP",            "GETIP"),
            ("WS CAPABILITIES",     "CAPABILITIES"),
            ("WS PING 1",           "PING 1"),
            ("WS DOWNLOAD 100",     "DOWNLOAD 100"),
            ("WS DOWNLOAD 0",       "DOWNLOAD 0"),
            ("WS UPLOAD 32",        "UPLOAD 32"),
            ("WS QUIT",             "QUIT"),
            ("WS unknown",          "FOOBAR"),
        ]:
            try:
                ws_send(s, payload, opcode=(2 if binary else 1))
                r = ws_recv(s, 2.0)
                rec(surface, f"{case} ({'binary' if binary else 'text'})", payload.encode(), r, str(ws_parse(r))[:400])
            except Exception as e:
                rec(surface, f"{case} ({'binary' if binary else 'text'})", payload.encode(), b"", f"EXC:{e}")
                try: s.close()
                except Exception: pass
                s = connect(); ws_handshake(s, path); ws_recv(s, 1.0)
        try: s.close()
        except Exception: pass
    except Exception as e:
        rec(surface, f"WS-session {path}", b"", b"", f"EXC:{e}")

def engine_cases2(guid):
    """Follow-up cases: session-variants and arg edge cases."""
    return [
        ("F01 INITPLOSS after-session", b"HI " + guid.encode() + b"\nINITPLOSS\n", "session-gated per NGP-09"),
        ("F02 INITPLOSS args+session",  b"HI " + guid.encode() + b"\nINITPLOSS 1 2 3\n", "args unchecked?"),
        ("F03 UPLOAD 20 exact",          b"UPLOAD 20\n" + b"x" * 10, "line=10B + 10B data = 20"),
        ("F04 DOWNLOAD bare",           b"DOWNLOAD\n", "no size arg"),
        ("F05 DOWNLOAD overflow",       b"DOWNLOAD 99999999999999999999\n", "size overflow"),
        ("F06 DOWNLOAD 1000 extra-arg",  b"DOWNLOAD 1000 extra\n", "extra arg"),
        ("F07 three strikes",            b"A\nB\nC\n", "3 cumulative ERRORs -> close"),
        ("F08 HI twice",                 b"HI\nHI\n", "repeated greeting"),
        ("F09 PING 1 2",                 b"PING 1 2\n", "extra arg"),
        ("F10 CAPABILITIES extra",      b"CAPABILITIES extra\n", "extra arg"),
        ("F11 SERVERID extra",           b"SERVERID extra\n", "extra arg"),
        ("F12 GETIP+CAPABILITIES stream", b"GETIP\nCAPABILITIES\nPING 7\n", "pipelined commands one conn"),
    ]

def udp_probe(surface, connect=None):
    """UDP LOSS/RECV loss-testing lane."""
    import random
    guid = GUID
    cases = [
        ("UDP01 LOSS timer/seq",  f"LOSS 100 {i} {guid}\n".encode(), "seq=%d" % i)
        for i in range(1, 4)
    ] + [
        ("UDP04 LOSS clientTimer", f"LOSS 100 9 {guid} 555\n".encode(), "with clientTimer -> RECV?"),
        ("UDP05 LOSS malformed",   b"LOSS one two\n", ""),
        ("UDP06 garbage",         bytes(range(16)), ""),
        ("UDP07 HI over UDP",      b"HI\n", ""),
    ]
    s = socket.socket(socket.AF_INET, socket.SOCK_DGRAM)
    s.settimeout(1.5)
    for case, payload, note in cases:
        try:
            s.sendto(payload, (HOST, PORT))
            buf = b""
            try:
                buf, _ = s.recvfrom(65536)
            except socket.timeout:
                pass
            rec(surface, case, payload, buf, note or ("no-reply" if not buf else ""))
        except Exception as e:
            rec(surface, case, payload, b"", f"EXC:{e}")
    s.close()

# ---------- main ----------
def main():
    which = sys.argv[1] if len(sys.argv) > 1 else "all"
    if which in ("all", "tcp"):
        engine_session("TCP-plain", engine_cases(GUID))
        engine_upload_session("TCP-plain", GUID)
        engine_download_variants("TCP-plain")
    if which == "followup":
        engine_session("TCP-plain", engine_cases2(GUID))
        engine_session("TCP-TLS", engine_cases2(GUID), connect=tls_connect)
        udp_probe("UDP")
    if which in ("all", "ws2") or which == "all":
        pass
    if which in ("all", "tls"):
        engine_session("TCP-TLS", engine_cases(GUID), connect=tls_connect)
        engine_upload_session("TCP-TLS", GUID, connect=tls_connect)
    if which in ("all", "http"):
        http_session("HTTP-plain", http_cases())
        http_session("HTTPS-TLS", http_cases(), connect=tls_connect)
    if which in ("all", "ws"):
        ws_session("WS-plain", "/ws", tcp_connect)
        ws_session("WS-TLS", "/ws", tls_connect)
        ws_session("WS-plain", "/ws/upload", tcp_connect)
        ws_session("WS-plain-binary", "/ws", tcp_connect, binary=True)
    if which in ("all", "ws2") or which == "followup2":
        for p in ["/ws/download", "/ws/latency"]:
            ws_session("WS-plain", p, tcp_connect)
        ws_session("WS-plain", "/anything/else", tcp_connect)
    if which in ("all", "udp"):
        udp_probe("UDP")
    with open(OUT, "w") as f:
        for r in results:
            f.write(json.dumps(r) + "\n")
    print(f"\n== wrote {len(results)} cases to {OUT}")

if __name__ == "__main__":
    main()
