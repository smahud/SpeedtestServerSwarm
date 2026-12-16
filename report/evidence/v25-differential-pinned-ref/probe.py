#!/usr/bin/env python3
# Differential probe harness: reference OoklaServer 2.11.5.2 vs Go SpeedtestServerSwarm
# Cases: HEP-18 (Host validation) + NGP-12 (UPLOAD_STATS stream/close semantics)
# Usage: probe.py <port> <label> <certless|cert>  -> JSON on stdout
import socket, ssl, sys, time, json, hashlib, os

PORT = int(sys.argv[1])
LABEL = sys.argv[2]
MODE = sys.argv[3]  # certless | cert
HOST_MATCH = "speedtest.lumajangnetworks.my.id"
RESULTS = {"label": LABEL, "mode": MODE, "port": PORT, "cases": {}}

def raw_http(payload, timeout=6.0, use_tls=False):
    """Send raw bytes, read until close or timeout. Returns dict."""
    s = socket.create_connection(("127.0.0.1", PORT), timeout=timeout)
    try:
        if use_tls:
            ctx = ssl.SSLContext(ssl.PROTOCOL_TLS_CLIENT)
            ctx.check_hostname = False
            ctx.verify_mode = ssl.CERT_NONE
            s = ctx.wrap_socket(s)
        s.sendall(payload)
        s.settimeout(timeout)
        chunks = []
        try:
            while True:
                b = s.recv(65536)
                if not b:
                    return {"close": "eof", "data": b"".join(chunks).decode("utf-8", "replace")}
                chunks.append(b)
        except socket.timeout:
            return {"close": "timeout", "data": b"".join(chunks).decode("utf-8", "replace")}
        except ConnectionResetError:
            return {"close": "rst", "data": b"".join(chunks).decode("utf-8", "replace")}
    finally:
        try: s.close()
        except Exception: pass

def resp_summary(r):
    """Parse raw HTTP response into status/headers/first-line."""
    out = {"close": r["close"]}
    data = r["data"]
    if not data:
        out["empty"] = True
        return out
    head = data.split("\r\n\r\n", 1)
    lines = head[0].split("\r\n")
    out["status_line"] = lines[0] if lines else ""
    hdrs = {}
    for ln in lines[1:]:
        if ":" in ln:
            k, v = ln.split(":", 1)
            hdrs[k.strip().lower()] = v.strip()
    out["headers"] = hdrs
    out["body"] = head[1][:200] if len(head) > 1 else ""
    return out

def http_get(host_header, target="/getip", extra=""):
    if host_header is None:
        req = f"GET {target} HTTP/1.1\r\n{extra}\r\n"
    else:
        req = f"GET {target} HTTP/1.1\r\nHost: {host_header}\r\n{extra}\r\n"
    return resp_summary(raw_http(req.encode()))

# ---------- HEP-18 cases ----------
# A: missing Host, plain HTTP (mode-dependent behavior)
r = http_get(None, "/getip", extra="User-Agent: probe\r\nConnection: close\r\n")
RESULTS["cases"]["hep18_missing_host"] = r
# B: mismatched Host
r = http_get("evil.example.com", "/getip", extra="User-Agent: probe\r\nConnection: close\r\n")
RESULTS["cases"]["hep18_mismatched_host"] = r
# C: matching Host
r = http_get(HOST_MATCH, "/getip", extra="User-Agent: probe\r\nConnection: close\r\n")
RESULTS["cases"]["hep18_matching_host"] = r
# D: missing Host AND missing User-Agent
r = resp_summary(raw_http(f"GET /getip HTTP/1.1\r\n\r\n".encode()))
RESULTS["cases"]["hep18_missing_host_no_ua"] = r
# E: mismatched Host over the cert lane (https on same port; only meaningful in cert mode)
if MODE == "cert":
    ctx = ssl.SSLContext(ssl.PROTOCOL_TLS_CLIENT)
    ctx.check_hostname = False
    ctx.verify_mode = ssl.CERT_NONE
    s = socket.create_connection(("127.0.0.1", PORT), timeout=6)
    try:
        s = ctx.wrap_socket(s)
        s.sendall(b"GET /getip HTTP/1.1\r\nHost: evil.example.com\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n")
        s.settimeout(6)
        chunks = []
        try:
            while True:
                b = s.recv(65536)
                if not b: break
                chunks.append(b)
        except Exception: pass
        RESULTS["cases"]["hep18_mismatched_host_tls"] = resp_summary({"close": "eof", "data": b"".join(chunks).decode("utf-8", "replace")})
    except Exception as e:
        RESULTS["cases"]["hep18_mismatched_host_tls"] = {"error": str(e)}
    finally:
        try: s.close()
        except Exception: pass

# ---------- NGP-12 cases (TCP NetGauge lane) ----------
UUID = "66666666-7777-4888-9999-555555555555"

def ng_connect():
    s = socket.create_connection(("127.0.0.1", PORT), timeout=8)
    s.settimeout(8)
    return s

def ng_roundtrip(s, line):
    s.sendall(line.encode())
    buf = b""
    while not buf.endswith(b"\n"):
        b = s.recv(4096)
        if not b:
            break
        buf += b
    return buf.decode("utf-8", "replace").strip()

def upload_stats_tcp(with_session=True, dur=2000, interval=200, idx=0, upload_bytes=0, grace=4.0):
    """Open TCP NG lane, optional HI, UPLOAD_STATS; observe full lifecycle."""
    s = ng_connect()
    case = {}
    try:
        if with_session:
            hello = ng_roundtrip(s, f"HI {UUID}\n")
            case["hello"] = hello
        # optionally push some upload bytes first via UPLOAD command on same conn
        if upload_bytes > 0:
            payload = b"X" * upload_bytes
            s.sendall(b"UPLOAD %d\n" % upload_bytes)
            # command line counted: send n bytes minus the line? NGP-15: reads n bytes incl. command line
            # command line is "UPLOAD <n>\n" (len 9+len digits); remainder from payload
            line_len = len(b"UPLOAD %d\n" % upload_bytes)
            rest = upload_bytes - line_len
            if rest > 0:
                s.sendall(payload[:rest])
            up = b""
            s.settimeout(8)
            while not up.endswith(b"\n"):
                b = s.recv(4096)
                if not b: break
                up += b
            case["upload_reply"] = up.decode("utf-8", "replace").strip()
        s.sendall(f"UPLOAD_STATS {dur} {interval} {idx}\n".encode())
        # read ack
        s.settimeout(8)
        ack = b""
        while not ack.endswith(b"\n"):
            b = s.recv(4096)
            if not b: break
            ack += b
        case["ack"] = ack.decode("utf-8", "replace").strip()
        # read stream until close or grace timeout beyond dur
        lines = []
        t0 = time.monotonic()
        deadline = t0 + dur / 1000.0 + grace
        s.settimeout(0.5)
        close_kind = None
        first_line_at = None
        while time.monotonic() < deadline:
            try:
                b = s.recv(4096)
            except socket.timeout:
                continue
            except ConnectionResetError:
                close_kind = "rst"
                break
            if not b:
                close_kind = "eof"
                break
            if first_line_at is None:
                first_line_at = time.monotonic() - t0
            text = b.decode("utf-8", "replace")
            for ln in text.split("\n"):
                if ln.strip():
                    lines.append(ln.strip())
        case["lines"] = lines[:20]
        case["line_count"] = len(lines)
        case["first_line_after_s"] = round(first_line_at, 3) if first_line_at else None
        case["close_kind"] = close_kind
        case["close_after_s"] = round(time.monotonic() - t0, 3)
        # post-close probe: is the socket really at EOF?
        if close_kind is None:
            s.settimeout(1.0)
            try:
                b = s.recv(4096)
                case["post_probe"] = "eof" if not b else ("data:" + b[:40].decode("utf-8", "replace"))
            except socket.timeout:
                case["post_probe"] = "still-open-timeout"
            except ConnectionResetError:
                case["post_probe"] = "rst"
    except Exception as e:
        case["error"] = f"{type(e).__name__}: {e}"
    finally:
        try: s.close()
        except Exception: pass
    return case

# T1: with session, no upload traffic (quiet)
RESULTS["cases"]["ngp12_tcp_session_quiet"] = upload_stats_tcp(True, dur=2000, interval=200)
# T2: with session + upload traffic
RESULTS["cases"]["ngp12_tcp_session_upload"] = upload_stats_tcp(True, dur=2000, interval=200, upload_bytes=200000)
# T3: without session
RESULTS["cases"]["ngp12_tcp_no_session"] = upload_stats_tcp(False, dur=1000, interval=100)
# T4: argless form
s = ng_connect()
try:
    hello = ng_roundtrip(s, f"HI {UUID}\n")
    rep = ng_roundtrip(s, "UPLOAD_STATS\n")
    RESULTS["cases"]["ngp12_tcp_argless"] = {"hello": hello, "reply": rep}
    s.close()
except Exception as e:
    RESULTS["cases"]["ngp12_tcp_argless"] = {"error": str(e)}
    try: s.close()
    except Exception: pass
# T5: short duration no traffic (does it close early? F2c analog on TCP)
RESULTS["cases"]["ngp12_tcp_session_quiet_short"] = upload_stats_tcp(True, dur=600, interval=100)

# ---------- NGP-12 WS lane ----------
def ws_probe(dur=2000, interval=200, idx=0, with_session=True, upload_frame_bytes=0):
    """Minimal WS client: upgrade on /ws, then HI + UPLOAD_STATS in text frames."""
    case = {}
    try:
        s = socket.create_connection(("127.0.0.1", PORT), timeout=8)
        key = hashlib.sha1(os.urandom(16)).hexdigest()[:20]
        key = __import__("base64").b64encode(os.urandom(16)).decode()
        req = (f"GET /ws HTTP/1.1\r\nHost: {HOST_MATCH}\r\nUpgrade: websocket\r\n"
               f"Connection: Upgrade\r\nSec-WebSocket-Key: {key}\r\nSec-WebSocket-Version: 13\r\n"
               f"User-Agent: probe\r\n\r\n")
        s.sendall(req.encode())
        s.settimeout(8)
        handshake = b""
        while b"\r\n\r\n" not in handshake:
            b = s.recv(4096)
            if not b: break
            handshake += b
        case["handshake_status"] = handshake.split(b"\r\n")[0].decode("utf-8", "replace") if handshake else ""
        if b" 101 " not in handshake:
            case["error"] = "no 101"
            s.close()
            return case
        def send_frame(text):
            data = text.encode()
            mask = os.urandom(4)
            header = bytearray([0x81])
            n = len(data)
            if n < 126:
                header.append(0x80 | n)
            elif n < 65536:
                header.append(0x80 | 126); header += n.to_bytes(2, "big")
            else:
                header.append(0x80 | 127); header += n.to_bytes(8, "big")
            header += mask
            masked = bytes(b ^ mask[i % 4] for i, b in enumerate(data))
            s.sendall(bytes(header) + masked)
        def read_frame():
            hdr = s.recv(2)
            if len(hdr) < 2: return None, None
            fin_op = hdr[0]
            ln = hdr[1] & 0x7F
            if ln == 126:
                ln = int.from_bytes(s.recv(2), "big")
            elif ln == 127:
                ln = int.from_bytes(s.recv(8), "big")
            payload = b""
            while len(payload) < ln:
                b = s.recv(ln - len(payload))
                if not b: break
                payload += b
            return fin_op & 0x0F, payload
        if with_session:
            send_frame(f"HI {UUID}\n")
            op, p = read_frame()
            case["hello"] = (p or b"").decode("utf-8", "replace").strip()
        if upload_frame_bytes > 0:
            send_frame("UPLOAD %d\n" % (upload_frame_bytes + 8))
            send_frame("Y" * upload_frame_bytes)
        send_frame(f"UPLOAD_STATS {dur} {interval} {idx}\n")
        t0 = time.monotonic()
        frames = []
        close_code = None
        close_kind = None
        deadline = t0 + dur / 1000.0 + 4.0
        s.settimeout(0.5)
        while time.monotonic() < deadline:
            try:
                op, p = read_frame()
            except socket.timeout:
                continue
            except ConnectionResetError:
                close_kind = "rst"; break
            if op is None:
                close_kind = "eof"; break
            if op == 0x1:
                frames.append((round(time.monotonic() - t0, 3), (p or b"").decode("utf-8", "replace").strip()))
            elif op == 0x8:
                close_code = int.from_bytes((p or b"")[:2], "big") if len(p or b"") >= 2 else None
                close_kind = f"ws-close-{close_code}"
                break
        case["frames"] = frames[:20]
        case["frame_count"] = len(frames)
        case["close_kind"] = close_kind
        case["close_after_s"] = round(time.monotonic() - t0, 3)
    except Exception as e:
        case["error"] = f"{type(e).__name__}: {e}"
    return case

RESULTS["cases"]["ngp12_ws_session_quiet"] = ws_probe(dur=2000, interval=200)
RESULTS["cases"]["ngp12_ws_session_upload"] = ws_probe(dur=2000, interval=200, upload_frame_bytes=50000)

print(json.dumps(RESULTS, indent=1))
