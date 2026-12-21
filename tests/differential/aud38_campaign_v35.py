#!/usr/bin/env python3
"""AUD-38 V35 differential campaign — fresh RAW per-scenario primary data.

Mandate V35 §4.1 (2026-12-20): "Simpan data per skenario E1–E6 dan D1–D4
yang sebelumnya hanya diringkas." The V34 evidence file
(report/evidence/v34/aud38-ngp12-differential-raw.json) preserved only the
S1–S5 raw transcripts; the E/D scenario data existed only as summarized
findings. This campaign RE-RUNS the scenarios live against BOTH engines:

  reference : the pinned OoklaServer 2.11.5.2 build 2026-06-04.1737.7d0993d
              (sha256 f19e5ed2…, verified before start; the binary is
              fetched by the operator from the parent repo — NOT in this
              repo, NOT run by CI)
  candidate : the Go native engine (internal/native, the production data
              plane wired by cmd/speedtestserver) via cand_native

Scenarios (each recorded per engine with per-record receive stamps):
  S1 handshake line shape (HI/GETIP/CAPABILITIES/SERVERID/UPTIME/PING)
  E1 idle quiet stream (no bytes) — dur/4 close
  E2 attributed stream, dur=2000      — the ~15 s cap
  E3 attributed stream, dur=8000, interval=50 (clamped) — the ~15 s cap
  E4 late attribution t=10 s on a parallel connection — cap from start
  E5 in-stream commands discarded during the stats stream
  E6 parallel upload connections — per-UUID cumulative b attribution
  D1 first-burst swallow (~64 KiB, one-time per UUID) + second connection
     NOT re-swallowed
  D2 second UPLOAD on the same connection — ERROR
  D3 small first chunk swallowed + follow-up bytes

This is a LAB CAMPAIGN against our own daemon and the pinned reference
server binary; no official client is launched (AUD-44 unchanged), no
public internet measurement is performed, no host/DNS/network mutation.

Usage:
  python3 tests/differential/aud38_campaign_v35.py \
      --ref-bin /path/OoklaServer-linux-x86_64 \
      [--cand-bin /path/cand_native] \
      [--out report/evidence/v35/aud38-campaign]

--cand-bin defaults to `go run`-free usage: build first with
  go build -o /tmp/cand_native ./tests/differential/cand_native
"""
import argparse, hashlib, json, os, socket, subprocess, sys, time

try:
    from ngp12_probe import FramedReader  # same directory (V27 framed reader)
except Exception:  # pragma: no cover - direct invocation from repo root
    sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
    from ngp12_probe import FramedReader

REF_SHA256 = "f19e5ed240dc185bcaf6ca96e0fa40d5ee53e3a543f4c562082ac0d8d92f027a"
UUID = "AAAA55AA-0001-0002-0003-0000000000V5"  # placeholder replaced per scenario


def recv_records(sock, rd, deadline):
    """One bounded recv; returns ([(stamp, record)], terminal)."""
    remaining = deadline - time.monotonic()
    if remaining <= 0:
        return [], "timeout"
    sock.settimeout(remaining)
    try:
        chunk = sock.recv(65536)
    except socket.timeout:
        return [], "timeout"
    except ConnectionResetError:
        return [], "rst"
    if not chunk:
        return [], "eof"
    stamp = time.monotonic()
    return [(stamp, r.decode("utf-8", "replace")) for r in rd.feed(chunk)], None


class Peer:
    """A framed client to one engine."""

    def __init__(self, port, host="127.0.0.1"):
        self.sock = socket.create_connection((host, port), timeout=10)
        self.rd = FramedReader()
        self.pending = []
        self.start = time.monotonic()

    def send(self, data):
        self.sock.sendall(data)

    def line(self, deadline=None):
        """Read exactly one newline-terminated record."""
        if deadline is None:
            deadline = time.monotonic() + 10.0
        while not self.pending:
            records, term = recv_records(self.sock, self.rd, deadline)
            if term:
                return None, term
            self.pending.extend(records)
        return self.pending.pop(0)[1], None

    def records(self, deadline):
        """Drain coalesced records before another recv, preserving arrival time."""
        if self.pending:
            records, self.pending = self.pending, []
            return records, None
        return recv_records(self.sock, self.rd, deadline)

    def close(self):
        try:
            self.sock.close()
        except OSError:
            pass


def wait_port(port, timeout=30.0):
    end = time.monotonic() + timeout
    while time.monotonic() < end:
        try:
            c = socket.create_connection(("127.0.0.1", port), timeout=1.0)
            c.close()
            return True
        except OSError:
            time.sleep(0.25)
    return False


def hi(p, uuid):
    p.send(b"HI " + uuid.encode() + b"\n")
    hello, _ = p.line()
    return hello


def upload(p, uuid, n, payload=None, pause=0.0):
    p.send(b"UPLOAD %d\n" % n)
    if pause:
        time.sleep(pause)
    p.send(payload if payload is not None else b"x" * n)
    reply, _ = p.line(deadline=time.monotonic() + 10.0)
    return reply


def stats_open(p, uuid, dur, interval, deadline_s=None):
    p.send(b"UPLOAD_STATS %d %d\n" % (dur, interval))
    ack, _ = p.line(deadline=time.monotonic() + 5.0)
    return ack


def read_stream(p, wait_s, start=None):
    """Read the stats window to terminal; per-record stamps from stream start."""
    if start is None:
        start = p.pending[0][0] if p.pending else time.monotonic()
    deadline = time.monotonic() + wait_s
    samples, terminal, close_ms = [], None, None
    last_stamp = None
    while True:
        recs, term = p.records(deadline)
        for stamp, r in recs:
            samples.append({"t_ms": round((stamp - start) * 1000, 3), "raw": r})
            last_stamp = stamp
        if term:
            terminal = term
            close_ms = round((time.monotonic() - start) * 1000, 3)
            break
        if not recs:
            continue
    return {"samples": samples, "n_samples": len(samples),
            "close_ms": close_ms, "close_kind": terminal,
            "leftover": p.rd.close() and p.rd.leftover[:200] or ""}


def scenario_S1(port, uuid):
    p = Peer(port)
    out = {}
    hi_line = hi(p, uuid)
    out["hello"] = hi_line
    for cmd in (b"GETIP\n", b"CAPABILITIES\n", b"SERVERID\n", b"UPTIME\n"):
        p.send(cmd)
        r, _ = p.line()
        out[cmd.decode().strip().lower()] = r
    p.send(b"PING 1797673700148\n")
    r, _ = p.line()
    out["pong"] = r
    p.close()
    return out


def scenario_E1(port, uuid):
    """Idle quiet stream (no attributed bytes): dur/4 close."""
    p = Peer(port)
    hi(p, uuid)
    ack = stats_open(p, uuid, 4000, 500)
    stream = read_stream(p, 4.0 / 4 + 6.0)
    p.close()
    return {"hello": None, "ack": ack, **stream}


def preload(port, uuid, n):
    p = Peer(port)
    hi(p, uuid)
    reply = upload(p, uuid, n)
    return p, reply


def scenario_E2(port, uuid, dur=2000, interval=200):
    p2, ok = preload(port, uuid, 150000)
    p = Peer(port)
    hi(p, uuid)
    ack = stats_open(p, uuid, dur, interval)
    stream = read_stream(p, 15.0 + 6.0)
    p.close(); p2.close()
    return {"upload_reply": ok, "ack": ack, **stream}


def scenario_E3(port, uuid):
    # interval=50 -> clamped to 100 ms steps; cap from stream start.
    return scenario_E2(port, uuid, dur=8000, interval=50)


def scenario_E4(port, uuid):
    """Late attribution: bytes arrive on a PARALLEL connection at t=10 s."""
    p2, ok = preload(port, uuid, 100000)
    p = Peer(port)
    hi(p, uuid)
    ack = stats_open(p, uuid, 16000, 100)
    start = p.pending[0][0] if p.pending else time.monotonic()
    # read for 10 s in chunks, then upload from a third connection
    buf_samples = []
    deadline = start + 10.0
    while time.monotonic() < deadline:
        recs, term = p.records(deadline)
        for stamp, r in recs:
            buf_samples.append({"t_ms": round((stamp - start) * 1000, 3), "raw": r})
        if term:
            break
    p3 = Peer(port)
    hi(p3, uuid)
    late_reply = upload(p3, uuid, 100000)
    late_at_ms = round((time.monotonic() - start) * 1000, 3)
    stream = read_stream(p, 15.0 - 10.0 + 6.0, start=start)  # remaining window
    p.close(); p2.close(); p3.close()
    return {"upload_reply": ok, "late_upload_reply": late_reply,
            "late_at_ms": late_at_ms, "pre_samples": buf_samples,
            **stream}


def scenario_E5(port, uuid):
    """In-stream commands must be discarded silently during the stats stream."""
    p2, ok = preload(port, uuid, 150000)
    p = Peer(port)
    hi(p, uuid)
    ack = stats_open(p, uuid, 8000, 200)
    start = p.pending[0][0] if p.pending else time.monotonic()
    # read 2 s of samples, then send commands mid-stream
    deadline = start + 2.0
    pre = []
    while time.monotonic() < deadline:
        recs, term = p.records(deadline)
        for stamp, r in recs:
            pre.append(r)
        if term:
            break
    p.send(b"PING 123\n")
    p.send(b"UPLOAD_STATS 4000 500\n")
    p.send(b"GETIP\n")
    stream = read_stream(p, 15.0 + 6.0 - 2.0, start=start)
    p.close(); p2.close()
    return {"upload_reply": ok, "ack": ack, "pre_samples": pre, **stream}


def scenario_E6(port, uuid):
    """Parallel upload connections: per-UUID cumulative b attribution."""
    p2, ok1 = preload(port, uuid, 100000)
    p = Peer(port)
    hi(p, uuid)
    ack = stats_open(p, uuid, 8000, 200)
    start = p.pending[0][0] if p.pending else time.monotonic()
    deadline = start + 2.0
    pre = []
    while time.monotonic() < deadline:
        recs, term = p.records(deadline)
        pre.extend({"t_ms": round((ts - start) * 1000, 3), "raw": r}
                   for ts, r in recs)
        if term == "timeout":
            break
        if term:
            raise RuntimeError("E6 premature terminal: " + term)
    p3 = Peer(port)
    hi(p3, uuid)
    ok2 = upload(p3, uuid, 100000)
    stream = read_stream(p, 15.0 + 6.0 - 2.0, start=start)
    p.close(); p2.close(); p3.close()
    return {"upload1_reply": ok1, "upload2_reply": ok2, "ack": ack, "pre_samples": pre, **stream}


def b_values(stream):
    out = []
    for s in stream.get("samples", []):
        try:
            d = json.loads(s["raw"])
            out.append(d.get("b"))
        except Exception:
            out.append(None)
    return out


def scenario_D1(port, uuid):
    """First-burst swallow + second connection NOT re-swallowed."""
    p2, ok = preload(port, uuid, 200000)
    p = Peer(port)
    hi(p, uuid)
    ack = stats_open(p, uuid, 4000, 100)
    stream = read_stream(p, 3.0)  # a short observation window is enough
    b1 = b_values(stream)
    p3 = Peer(port)
    hi(p3, uuid)
    ok2 = upload(p3, uuid, 100000)
    stream2 = read_stream(p, 3.0)
    b2 = b_values(stream2)
    p.close(); p2.close(); p3.close()
    return {"upload1_reply": ok, "upload2_reply": ok2, "ack": ack,
            "b_after_first_burst": b1[-1] if b1 else None,
            "b_after_second_conn": b2[-1] if b2 else None,
            "swallowed_first_burst": (200000 - b1[-1]) if b1 and b1[-1] is not None else None,
            "swallowed_second_conn": (300000 - b2[-1]) if b2 and b2[-1] is not None else None,
            "stream1": stream, "stream2": stream2}


def scenario_D2(port, uuid):
    p = Peer(port)
    hi(p, uuid)
    ok1 = upload(p, uuid, 1000)
    p.send(b"UPLOAD 1000\n")
    p.send(b"x" * 1000)
    reply, term = p.line(deadline=time.monotonic() + 5.0)
    p.close()
    return {"upload1_reply": ok1, "second_upload_reply": reply, "second_terminal": term}


def scenario_D3(port, uuid):
    """Small first chunk (100 B) + 500 ms pause + follow-up bytes."""
    p = Peer(port)
    hi(p, uuid)
    p.send(b"UPLOAD 1100\n")
    p.send(b"x" * 100)
    time.sleep(0.5)
    p.send(b"x" * 1000)
    ok, _ = p.line(deadline=time.monotonic() + 5.0)
    p2 = Peer(port)
    hi(p2, uuid)
    ack = stats_open(p2, uuid, 4000, 100)
    stream = read_stream(p2, 3.0)
    b1 = b_values(stream)
    p.close(); p2.close()
    return {"upload_reply": ok, "ack": ack,
            "b_attributed": b1[-1] if b1 else None,
            "swallowed": (1100 - b1[-1]) if b1 and b1[-1] is not None else None,
            "stream": stream}


def start_ref(bin_path, port, workdir):
    os.makedirs(workdir, exist_ok=True)
    props = os.path.join(workdir, "OoklaServer.properties")
    with open(props, "w") as f:
        f.write("OoklaServer.tcpPorts = %d\nOoklaServer.udpPorts = %d\n" % (port, port))
    dst = os.path.join(workdir, "OoklaServer")
    if not os.path.exists(dst):
        with open(bin_path, "rb") as src, open(dst, "wb") as out:
            while True:
                chunk = src.read(1 << 20)
                if not chunk:
                    break
                out.write(chunk)
        os.chmod(dst, 0o755)
    log = open(os.path.join(workdir, "ref.log"), "w")
    proc = subprocess.Popen([dst], cwd=workdir, stdout=log, stderr=subprocess.STDOUT,
                            start_new_session=True)
    return proc


def split_scenarios(raw_path, out_dir):
    """Split raw.json into per-scenario files (ref+cand side by side):
    V35 §4.1 'Simpan data per skenario E1–E6 dan D1–D4'."""
    with open(raw_path) as f:
        d = json.load(f)
    os.makedirs(os.path.join(out_dir, "scenarios"), exist_ok=True)
    labels = sorted(set(list(d["scenarios"]["ref"]) + list(d["scenarios"]["cand"])))
    for label in labels:
        row = {
            "label": label,
            "ref": d["scenarios"]["ref"].get(label),
            "cand": d["scenarios"]["cand"].get(label),
            "reference": d["reference"],
            "candidate": d["candidate"],
        }
        p = os.path.join(out_dir, "scenarios", "%s.json" % label)
        with open(p, "w") as f:
            json.dump(row, f, indent=1)
        print("  wrote %s" % p)


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--ref-bin", required=False)
    ap.add_argument("--cand-bin", required=False)
    ap.add_argument("--ref-port", type=int, default=28081)
    ap.add_argument("--cand-port", type=int, default=38081)
    ap.add_argument("--out", required=True)
    ap.add_argument("--split-only", default="",
                    help="only split an existing raw.json into per-scenario files")
    args = ap.parse_args()

    if args.split_only:
        split_scenarios(args.split_only, args.out)
        return 0

    # Provenance gate: the reference binary must match the pinned digest.
    h = hashlib.sha256(open(args.ref_bin, "rb").read()).hexdigest()
    if h != REF_SHA256:
        print("REF REFUSED: sha256 %s != pinned %s" % (h, REF_SHA256), file=sys.stderr)
        sys.exit(2)
    print("ref provenance: sha256 %s (pinned 2.11.5.2 build 2026-06-04.1737.7d0993d) OK" % h[:16])

    ref = start_ref(args.ref_bin, args.ref_port, "/tmp/aud38v35-ref")
    cand = subprocess.Popen([args.cand_bin, "-port", str(args.cand_port)],
                            stdout=open("/tmp/aud38v35-cand.log", "w"),
                            stderr=subprocess.STDOUT, start_new_session=True)
    try:
        if not wait_port(args.ref_port) or not wait_port(args.cand_port):
            print("server start failure", file=sys.stderr)
            sys.exit(3)
        print("both engines listening (ref :%d, cand :%d)" % (args.ref_port, args.cand_port))

        def run_side(name, port):
            out = {}
            base = {"S1": lambda u: scenario_S1(port, u),
                    "E1": lambda u: scenario_E1(port, u),
                    "E2": lambda u: scenario_E2(port, u),
                    "E3": lambda u: scenario_E3(port, u),
                    "E4": lambda u: scenario_E4(port, u),
                    "E5": lambda u: scenario_E5(port, u),
                    "E6": lambda u: scenario_E6(port, u),
                    "D1": lambda u: scenario_D1(port, u),
                    "D2": lambda u: scenario_D2(port, u),
                    "D3": lambda u: scenario_D3(port, u)}
            # deterministic UNIQUE per-label UUIDs (sum-of-ordinals collides:
            # "E2" and "D3" both sum to 119 — a real bug found on the first
            # campaign run: E2's attributed bytes leaked into D3's session).
            label_ids = {"S1": 1001, "E1": 1101, "E2": 1201, "E3": 1301,
                         "E4": 1401, "E5": 1501, "E6": 1601,
                         "D1": 2001, "D2": 2101, "D3": 2201}
            for label, fn in base.items():
                uuid = "AAAA%04d-0001-0002-0003-000000000005" % label_ids[label]
                t0 = time.monotonic()
                try:
                    out[label] = {"uuid": uuid, "data": fn(uuid),
                                  "wall_s": round(time.monotonic() - t0, 2)}
                except Exception as e:  # keep going, record the failure
                    out[label] = {"uuid": uuid, "error": repr(e)}
                print("  %s %s: %s" % (name, label, "ok" if "error" not in out[label] else "ERROR"))
            return out

        t_start = time.time()
        result = {
            "tool": "tests/differential/aud38_campaign_v35.py",
            "started_utc": time.strftime("%Y-%m-%dT%H:%M:%SZ", time.gmtime()),
            "reference": {"binary": "OoklaServer-linux-x86_64", "sha256": h,
                          "version": "2.11.5.2 build 2026-06-04.1737.7d0993d (pinned)"},
            "candidate": {"binary": "cand_native (internal/native production engine)",
                          "repo_sha": os.environ.get("STS_V35_SHA", "unrecorded")},
            "scenarios": {"ref": run_side("ref", args.ref_port),
                          "cand": run_side("cand", args.cand_port)},
            "notes": "RAW per-scenario data; per-record t_ms are RECEIVE stamps "
                     "(receive boundaries, not peer send times). No official client "
                     "launched (AUD-44); lab loopback only.",
        }
        result["wall_s_total"] = round(time.time() - t_start, 1)
        os.makedirs(args.out, exist_ok=True)
        path = os.path.join(args.out, "raw.json")
        with open(path, "w") as f:
            json.dump(result, f, indent=1)
        print("wrote %s (%d bytes)" % (path, os.path.getsize(path)))
        split_scenarios(path, args.out)
    finally:
        for p in (ref, cand):
            try:
                os.killpg(os.getpgid(p.pid), 15)
            except Exception:
                try:
                    p.kill()
                except Exception:
                    pass
        # The reference binary daemonizes and may orphan itself out of the
        # process group; sweep by exact path (best effort).
        for pattern in ("/tmp/aud38v35-ref/OoklaServer", "cand_native"):
            try:
                subprocess.run(["pkill", "-f", pattern], timeout=5,
                               stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
            except Exception:
                pass
    return 0


if __name__ == "__main__":
    sys.exit(main())
