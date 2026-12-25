#!/usr/bin/env python3
"""v47_mock.py — V47 NetGauge mock node (full-hello capture instrument).

Derived from netgauge_mock_v45.py (V45 evidence harness, protocol behavior
unchanged) with ONE V47 addition demanded by MASTER PROMPT V47 PART 4.3:

  the `HI <uuid> <JWT>` 3-token client-auth form is now captured IN FULL —
  uuid argument, JWT token, and raw hello line — to file, so the session
  identity semantics of the official client can be established from the
  wire instead of inferred (V45/V46 recorded jwt_len only; the uuid
  argument was never captured).

Everything else (protocol behavior, gate/mute/throttle controls) is the
V45 instrument unchanged so official-client parity results remain
comparable across sessions.
"""
import argparse
import json
import os
import re
import socket
import sys
import threading
import time
import uuid as uuid_mod

HELLO = "HELLO 2.11 (2.11.5) 2026-06-04.1737.7d0993d"
POOL = bytes(((i * 7 + 13) % 0x5F) + 0x20 for i in range(2 * 1024 * 1024))
POOL_LEN = len(POOL)
UUID_RE = re.compile(r"^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}"
                     r"-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$")
JWT_CHARS = set("ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_")


def uuid_shaped(s):
    return bool(UUID_RE.match(s))


def jwt_shaped(tok):
    parts = tok.split(".")
    if len(parts) != 3:
        return False
    for p in parts:
        if not p:
            return False
        if not set(p) <= JWT_CHARS:
            return False
    return True


class Node:
    def __init__(self, args):
        self.node_id = args.id
        self.addr = (args.host, args.port)
        self.log_path = args.log
        self.gate = args.gate
        self.mute = args.mute
        self.dl_rate = args.dl_rate
        self.capture_dir = args.capture_hello
        self.start = time.time()
        u = uuid_mod.uuid5(uuid_mod.NAMESPACE_DNS, f"mock-node-{args.id}")
        self.server_uuid = str(u)
        self.lock = threading.Lock()
        self.sessions = {}
        self.listener = None
        self.gate_closed = False
        self.udp_stop = threading.Event()

    def ev(self, kind, **kw):
        rec = {"t": round(time.time(), 3), "node": self.node_id, "ev": kind}
        rec.update(kw)
        with self.lock:
            with open(self.log_path, "a") as f:
                f.write(json.dumps(rec, separators=(",", ":")) + "\n")

    def capture_hello(self, kind, uuid_arg, jwt, raw_line):
        """V47: persist the full 3-token hello for offline analysis."""
        if not self.capture_dir:
            return
        os.makedirs(self.capture_dir, exist_ok=True)
        name = re.sub(r"[^A-Za-z0-9_.-]", "_", f"{kind}_{uuid_arg}")
        path = os.path.join(self.capture_dir, name + ".txt")
        with self.lock:
            with open(path, "a") as f:
                f.write(json.dumps({
                    "t": round(time.time(), 3),
                    "node": self.node_id,
                    "kind": kind,
                    "uuid_arg": uuid_arg,
                    "jwt_len": len(jwt),
                    "jwt": jwt,
                    "raw_line": raw_line,
                }) + "\n")

    # ---------------- TCP listener ----------------

    def _bind_listener(self):
        s = socket.socket(socket.AF_INET, socket.SOCK_STREAM)
        s.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
        s.bind(self.addr)
        s.listen(64)
        s.settimeout(0.25)
        return s

    def _gate_state(self):
        if not self.gate:
            return None
        try:
            with open(self.gate) as f:
                content = f.read().strip().lower()
        except FileNotFoundError:
            return None
        except OSError:
            return "closed"
        if content == "open":
            return "open"
        return "closed"

    def serve(self):
        self.listener = self._bind_listener()
        self.ev("listening", addr=f"{self.addr[0]}:{self.addr[1]}",
                mute=self.mute, gate=self.gate)
        while True:
            state = self._gate_state()
            if state is None:
                pass
            elif state == "closed" and not self.gate_closed:
                try:
                    self.listener.close()
                except OSError:
                    pass
                self.gate_closed = True
                self.ev("gate_closed",
                        note="listener closed; established connections continue")
            elif state == "open" and self.gate_closed:
                try:
                    self.listener.close()
                except OSError:
                    pass
                self.listener = self._bind_listener()
                self.gate_closed = False
                self.ev("gate_reopened",
                        note="listener re-created; new connections accepted")
            if self.gate_closed:
                time.sleep(0.1)
                continue
            try:
                conn, peer = self.listener.accept()
            except socket.timeout:
                continue
            except OSError:
                break
            threading.Thread(target=self.handle_conn, args=(conn, peer),
                             daemon=True).start()
        while not self.udp_stop.is_set():
            time.sleep(0.2)

    # ---------------- per-connection handler ----------------

    def handle_conn(self, conn, peer):
        conn.settimeout(None)
        peer_s = f"{peer[0]}:{peer[1]}"
        self.ev("conn_open", peer=peer_s)
        buf = b""
        error_count = 0
        muted = False
        session = None
        pre_session = True
        dl_bytes = ul_bytes = 0
        saw_binary_hello = False
        try:
            while True:
                data = conn.recv(65536)
                if not data:
                    break
                buf += data
                if not saw_binary_hello and b"\n" not in buf and buf and (
                        buf[0] < 0x09 or 0x0b <= buf[0] <= 0x1f or buf[0] >= 0x7f):
                    saw_binary_hello = True
                    self.ev("binary_hello_error", peer=peer_s)
                    try:
                        conn.sendall(b"ERROR\n")
                    except OSError:
                        break
                    buf = b""
                    continue
                if muted:
                    continue
                if pre_session and b"\n" in buf:
                    first, rest = buf.split(b"\n", 1)
                    if first == b"GETIP" and rest:
                        muted = True
                        self.ev("pre_session_getip_gate", peer=peer_s)
                        continue
                while b"\n" in buf:
                    line, buf = buf.split(b"\n", 1)
                    raw = line
                    disp = raw[:-1] if raw.endswith(b"\r") else raw
                    text = disp.decode("utf-8", "replace")
                    verb = text.split(" ", 1)[0]
                    args_str = text[len(verb):].strip(" ")
                    args = args_str.split(" ") if args_str else []

                    if self.mute:
                        continue

                    reply = None
                    close = False
                    no_reply = False

                    if verb == "HI":
                        if not args:
                            reply = HELLO + "\n"
                        elif uuid_shaped(args[0]):
                            if len(args) >= 2:
                                if jwt_shaped(args[1]):
                                    # V45 daemon parity behavior (unchanged):
                                    # JWT-shaped token -> HELLO, no session.
                                    # V47 ADDITION: capture uuid+JWT in full.
                                    reply = HELLO + "\n"
                                    self.ev("hi_jwt", peer=peer_s,
                                            session=args[0],
                                            jwt_len=len(args[1]))
                                    self.capture_hello("hi_jwt", args[0],
                                                       args[1], text)
                                else:
                                    self.ev("hi_jwt_gate_close", peer=peer_s)
                                    close = True
                                    no_reply = True
                            else:
                                session = args[0].lower()
                                self.sessions.setdefault(
                                    session, {"count": 0, "dupes": 0, "maxseq": -1})
                                pre_session = False
                                reply = HELLO + "\n"
                                self.ev("hi", peer=peer_s, session=session)
                        else:
                            reply = "ERROR\n"
                            self.ev("hi_bad_uuid", peer=peer_s)

                    elif verb == "GETIP" or raw.startswith(b"GETIP"):
                        if raw == b"GETIP":
                            reply = f"YOURIP {peer[0]}\n"
                        else:
                            muted = True
                            self.ev("getip_muted", peer=peer_s)
                            no_reply = True

                    elif verb == "CAPABILITIES":
                        reply = "CAPABILITIES SERVER_HOST_AUTH UPLOAD_STATS\n"

                    elif verb == "SERVERID":
                        reply = f"SERVERID {self.server_uuid}\n"

                    elif verb == "UPTIME":
                        reply = f"UPTIME {int(time.time() - self.start)}\n"

                    elif verb == "PING":
                        if not args:
                            reply = "ERROR\n"
                            error_count += 1
                        else:
                            reply = f"PONG {int(time.time() * 1000)}\n"

                    elif verb == "INITPLOSS":
                        if session is None:
                            reply = "ERROR\n"
                            error_count += 1
                            self.ev("initploss_no_session", peer=peer_s)
                        else:
                            reply = "OK\n"
                            self.ev("initploss", peer=peer_s, session=session)

                    elif verb == "PLOSS":
                        s = self.sessions.get(session)
                        if s:
                            reply = (f"PLOSS {s['count']} {s['dupes']} "
                                     f"{s['maxseq']}\n")
                        else:
                            reply = "PLOSS 0 0 0\n"

                    elif verb == "UPLOAD_STATS":
                        reply = "ERROR\n"  # daemon parity (rev 4 [V])
                        error_count += 1

                    elif verb == "DOWNLOAD":
                        n = None
                        if args:
                            try:
                                n = int(args[0])
                            except ValueError:
                                n = None
                        if n is None or n < 0:
                            reply = "ERROR\n"
                            error_count += 1
                        else:
                            if n == 0:
                                payload = b"\n"
                            elif n < 10:
                                payload = b"DOWNLOAD "[:max(0, n - 1)] + b"\n"
                            else:
                                body_len = n - len(b"DOWNLOAD ") - 1
                                body = bytearray()
                                while len(body) < body_len:
                                    take = min(POOL_LEN, body_len - len(body))
                                    body += POOL[:take]
                                payload = b"DOWNLOAD " + bytes(body) + b"\n"
                            if self.dl_rate:
                                sent = 0
                                chunk = 256 * 1024
                                t0 = time.time()
                                while sent < len(payload):
                                    take = min(chunk, len(payload) - sent)
                                    conn.sendall(payload[sent:sent + take])
                                    sent += take
                                    want = sent / (self.dl_rate * 1_000_000)
                                    now = time.time() - t0
                                    if want > now:
                                        time.sleep(want - now)
                            else:
                                conn.sendall(payload)
                            dl_bytes += len(payload)
                            self.ev("download", peer=peer_s, n=n, session=session,
                                    dl_bytes_total=dl_bytes)

                    elif verb == "UPLOAD":
                        n = None
                        if args:
                            try:
                                n = int(args[0])
                            except ValueError:
                                n = None
                        if n is None or n < 0:
                            no_reply = True
                        else:
                            cmdline_len = len(disp) + 1
                            if n < cmdline_len:
                                reply = "ERROR\n"
                                error_count += 1
                            else:
                                need = n - cmdline_len
                                while len(buf) < need:
                                    more = conn.recv(262144)
                                    if not more:
                                        return
                                    buf += more
                                buf = buf[need:]
                                ul_bytes += n
                                self.ev("upload", peer=peer_s, n=n, session=session,
                                        ul_bytes_total=ul_bytes)
                                reply = f"OK {n} {int(time.time() * 1000)}\n"

                    elif verb == "QUIT":
                        close = True
                        no_reply = True

                    else:
                        reply = "ERROR\n"
                        error_count += 1

                    if not no_reply and reply is not None:
                        conn.sendall(reply.encode())
                    if error_count >= 3:
                        self.ev("three_strikes_close", peer=peer_s)
                        break
                    if close:
                        break
                if error_count >= 3 or close:
                    break
        except (ConnectionResetError, BrokenPipeError, OSError) as e:
            self.ev("conn_err", peer=peer_s, err=str(e))
        finally:
            try:
                conn.close()
            except OSError:
                pass
            self.ev("conn_close", peer=peer_s, session=session,
                    dl_bytes=dl_bytes, ul_bytes=ul_bytes)

    # ---------------- UDP loss protocol ----------------

    def serve_udp(self):
        s = socket.socket(socket.AF_INET, socket.SOCK_DGRAM)
        s.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
        s.bind(self.addr)
        s.settimeout(0.25)
        self.ev("udp_listening", addr=f"{self.addr[0]}:{self.addr[1]}")
        while not self.udp_stop.is_set():
            try:
                data, peer = s.recvfrom(2048)
            except socket.timeout:
                continue
            except OSError:
                break
            text = data.decode("utf-8", "replace").strip()
            parts = text.split(" ")
            if parts[0] != "LOSS" or len(parts) < 4:
                continue
            timer, seq, su = parts[1], parts[2], parts[3].lower()
            su_raw = parts[3]
            loaded = len(parts) >= 5
            st = self.sessions.setdefault(
                su, {"count": 0, "dupes": 0, "maxseq": -1})
            try:
                seqi = int(seq)
            except ValueError:
                continue
            st["count"] += 1
            st["maxseq"] = max(st["maxseq"], seqi)
            self.ev("udp_loss", peer=f"{peer[0]}:{peer[1]}", session=su,
                    uuid_raw=su_raw, seq=seqi, loaded=loaded)
            if loaded:
                resp = (f"RECV {seq} {timer} {st['count']} {st['maxseq']} "
                        f"{st['dupes']}\n")
                try:
                    s.sendto(resp.encode(), peer)
                except OSError:
                    pass


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--id", required=True)
    ap.add_argument("--host", default="127.0.0.2")
    ap.add_argument("--port", type=int, default=8080)
    ap.add_argument("--log", required=True)
    ap.add_argument("--gate", default=None)
    ap.add_argument("--mute", action="store_true")
    ap.add_argument("--dl-rate", type=float, default=0.0)
    ap.add_argument("--capture-hello", default=None,
                    help="V47: directory to persist full 3-token hello "
                         "captures (uuid argument + JWT + raw line)")
    args = ap.parse_args()
    node = Node(args)
    threading.Thread(target=node.serve, daemon=True).start()
    threading.Thread(target=node.serve_udp, daemon=True).start()
    try:
        while True:
            time.sleep(0.5)
    except KeyboardInterrupt:
        node.udp_stop.set()
        print(f"[{args.id}] stopped", file=sys.stderr)


if __name__ == "__main__":
    main()
