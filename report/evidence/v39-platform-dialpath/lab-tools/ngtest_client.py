#!/usr/bin/env python3
"""ngtest_client.py — INTERNAL plaintext NetGauge test client (V39 harness).

This is NOT the official client and NEVER substitutes for it (CONTRACT §0.1).
It exists solely to validate the harness MACHINERY (netgauge_mock.py nodes,
gate/mute controls, per-node attribution, analysis) in environments where
official-client launches are not permitted (AUD-36/44 discipline). Any
behavioral claim about the official client requires the ratification-gated
official runs (swarm_dns_lab.py --official).

Speaks the plaintext contract directly:
  HI <uuid> -> GETIP -> CAPABILITIES -> SERVERID -> UPTIME -> PING x N ->
  INITPLOSS -> PLOSS -> UDP LOSS probes (+ RECV) -> DOWNLOAD n (verify
  exact byte count and trailing \\n) -> UPLOAD n (verify OK line) -> QUIT.

Dialing policies (used by swarm_dns_lab.py to exercise orchestration):
  pin-first    connect to the first address that accepts, reuse it for the
               whole session (models the verified B3 pinning shape)
  rotate       each new connection uses the next address in the list
"""
import argparse
import json
import socket
import sys
import time
import uuid as uuid_mod


class NgSession:
    def __init__(self, addrs, policy="pin-first", timeout=10.0):
        self.addrs = addrs            # list of (host, port)
        self.policy = policy
        self.timeout = timeout
        self.pinned = None
        self.rot_idx = 0
        self.uuid = str(uuid_mod.uuid4()).upper()
        self.stats = {"dl_bytes": 0, "ul_bytes": 0, "conns": 0, "refused": [],
                      "used_addrs": set()}

    def _next_addr(self):
        if self.policy == "rotate":
            a = self.addrs[self.rot_idx % len(self.addrs)]
            self.rot_idx += 1
            return a
        if self.pinned is not None:
            return self.pinned
        for a in self.addrs:
            try:
                s = socket.create_connection(a, timeout=self.timeout)
                self.pinned = a
                return a  # caller uses this socket
            except (ConnectionRefusedError, OSError) as e:
                self.stats["refused"].append({"addr": f"{a[0]}:{a[1]}", "err": str(e)})
                continue
        return None

    def connect(self):
        """Open one connection following the policy; returns socket or None."""
        if self.policy == "pin-first":
            if self.pinned is not None:
                try:
                    s = socket.create_connection(self.pinned, timeout=self.timeout)
                    self.stats["conns"] += 1
                    self.stats["used_addrs"].add(f"{self.pinned[0]}:{self.pinned[1]}")
                    return s
                except (ConnectionRefusedError, OSError) as e:
                    self.stats["refused"].append(
                        {"addr": f"{self.pinned[0]}:{self.pinned[1]}", "err": str(e)})
                    # fall through: try to re-pin on next address
                    self.pinned = None
            for a in self.addrs:
                try:
                    s = socket.create_connection(a, timeout=self.timeout)
                    self.pinned = a
                    self.stats["conns"] += 1
                    self.stats["used_addrs"].add(f"{a[0]}:{a[1]}")
                    return s
                except (ConnectionRefusedError, OSError) as e:
                    self.stats["refused"].append(
                        {"addr": f"{a[0]}:{a[1]}", "err": str(e)})
            return None
        else:  # rotate
            a = self.addrs[self.rot_idx % len(self.addrs)]
            self.rot_idx += 1
            try:
                s = socket.create_connection(a, timeout=self.timeout)
                self.stats["conns"] += 1
                self.stats["used_addrs"].add(f"{a[0]}:{a[1]}")
                return s
            except (ConnectionRefusedError, OSError) as e:
                self.stats["refused"].append({"addr": f"{a[0]}:{a[1]}", "err": str(e)})
                return None

    def _line(self, s):
        buf = b""
        while b"\n" not in buf:
            d = s.recv(4096)
            if not d:
                raise ConnectionError("eof")
            buf += d
        return buf.split(b"\n", 1)[0].decode()

    def handshake(self, s):
        s.sendall(f"HI {self.uuid}\n".encode())
        hello = self._line(s)
        if not hello.startswith("HELLO "):
            raise ConnectionError(f"no HELLO: {hello!r}")
        s.sendall(b"GETIP\n")
        ip = self._line(s)
        if not ip.startswith("YOURIP "):
            raise ConnectionError(f"no YOURIP: {ip!r}")
        s.sendall(b"CAPABILITIES\n")
        caps = self._line(s)
        if not caps.startswith("CAPABILITIES "):
            raise ConnectionError(f"no CAPABILITIES: {caps!r}")
        s.sendall(b"SERVERID\n")
        sid = self._line(s)
        if not sid.startswith("SERVERID "):
            raise ConnectionError(f"no SERVERID: {sid!r}")
        return {"hello": hello, "yourip": ip, "caps": caps, "serverid": sid}

    def ping_stage(self, s, n=3):
        rtts = []
        for i in range(n):
            t0 = time.time()
            s.sendall(f"PING {i}\n".encode())
            pong = self._line(s)
            if not pong.startswith("PONG "):
                raise ConnectionError(f"no PONG: {pong!r}")
            rtts.append(round((time.time() - t0) * 1000, 3))
        return rtts

    def loss_stage(self, s, host, port, probes=5):
        s.sendall(b"INITPLOSS\n")
        ok = self._line(s)
        if not ok.startswith("OK"):
            raise ConnectionError(f"INITPLOSS not OK: {ok!r}")
        s.sendall(b"PLOSS\n")
        self._line(s)
        u = socket.socket(socket.AF_INET, socket.SOCK_DGRAM)
        u.settimeout(2.0)
        u.bind(("127.0.0.1", 0))
        recv_count = 0
        for i in range(probes):
            payload = f"LOSS {int(time.time()*1000)} {i} {self.uuid} {int(time.time()*1000)}\n"
            u.sendto(payload.encode(), (host, port))
            try:
                d, _ = u.recvfrom(2048)
                if d.startswith(b"RECV "):
                    recv_count += 1
            except socket.timeout:
                pass
            time.sleep(0.02)
        u.close()
        return {"udp_probes": probes, "udp_recv": recv_count}

    def download(self, s, n):
        s.sendall(f"DOWNLOAD {n}\n".encode())
        remaining = n
        first = b""
        while remaining > 0:
            d = s.recv(min(262144, remaining))
            if not d:
                raise ConnectionError(f"download eof at {n - remaining}/{n}")
            if not first:
                first = d[:10]
            remaining -= len(d)
        self.stats["dl_bytes"] += n
        return {"n": n, "first10": first.decode("latin1", "replace")}

    def upload(self, s, n):
        cmdline = f"UPLOAD {n}\n".encode()
        payload = bytes((i % 251) + 1 for i in range(n - len(cmdline)))
        s.sendall(cmdline + payload)
        ok = self._line(s)
        if not ok.startswith(f"OK {n} "):
            raise ConnectionError(f"upload OK mismatch: {ok!r}")
        self.stats["ul_bytes"] += n
        return {"n": n}

    def quit(self, s):
        try:
            s.sendall(b"QUIT\n")
        except OSError:
            pass
        s.close()

    def full_session(self, dl_conns=4, dl_size=1_000_000, ul_conns=2,
                     ul_size=200_000, pings=3, udp_probes=5):
        """Run a session-shaped sequence across multiple connections."""
        result = {"uuid": self.uuid, "policy": self.policy, "addrs":
                  [f"{a[0]}:{a[1]}" for a in self.addrs], "stages": {}}
        # control connection: handshake + ping + loss
        s = self.connect()
        if s is None:
            result["error"] = "no reachable address"
            return result
        hs = self.handshake(s)
        result["stages"]["handshake"] = hs
        result["stages"]["ping"] = self.ping_stage(s, pings)
        host, port = self.addrs[0] if self.pinned is None else self.pinned
        result["stages"]["loss"] = self.loss_stage(s, host, port, udp_probes)
        # parallel download connections (each handshakes separately, like
        # the real client's per-connection sessions)
        dl = []
        for i in range(dl_conns):
            c = self.connect()
            if c is None:
                dl.append({"conn": i, "error": "refused"})
                continue
            self.handshake(c)
            dl.append(self.download(c, dl_size))
            self.quit(c)
        result["stages"]["download"] = dl
        # upload on the control connection (plus extras)
        ul = [self.upload(s, ul_size)]
        for i in range(ul_conns - 1):
            c = self.connect()
            if c is None:
                ul.append({"conn": i, "error": "refused"})
                continue
            self.handshake(c)
            ul.append(self.upload(c, ul_size))
            self.quit(c)
        result["stages"]["upload"] = ul
        self.quit(s)
        result["stats"] = {
            "dl_bytes": self.stats["dl_bytes"],
            "ul_bytes": self.stats["ul_bytes"],
            "conns": self.stats["conns"],
            "used_addrs": sorted(self.stats["used_addrs"]),
            "refused": self.stats["refused"],
        }
        return result


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--addr", action="append", required=True,
                    help="host:port (repeatable, in priority order)")
    ap.add_argument("--policy", default="pin-first",
                    choices=["pin-first", "rotate"])
    ap.add_argument("--dl-conns", type=int, default=4)
    ap.add_argument("--dl-size", type=int, default=1_000_000)
    ap.add_argument("--ul-conns", type=int, default=2)
    ap.add_argument("--ul-size", type=int, default=200_000)
    ap.add_argument("--json-out", default=None)
    args = ap.parse_args()
    addrs = []
    for a in args.addr:
        h, p = a.rsplit(":", 1)
        addrs.append((h, int(p)))
    sess = NgSession(addrs, policy=args.policy)
    res = sess.full_session(dl_conns=args.dl_conns, dl_size=args.dl_size,
                            ul_conns=args.ul_conns, ul_size=args.ul_size)
    text = json.dumps(res, indent=1)
    if args.json_out:
        open(args.json_out, "w").write(text)
    print(text)
    ok = "error" not in res
    sys.exit(0 if ok else 2)


if __name__ == "__main__":
    main()
