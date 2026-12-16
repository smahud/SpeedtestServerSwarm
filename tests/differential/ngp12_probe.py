#!/usr/bin/env python3
"""NGP-12 UPLOAD_STATS differential probe - framed-reader edition (V26).

The pre-V26 probe (report/evidence/v25-differential-pinned-ref/ngp12_full.py,
frozen evidence) read the ack with `while not ack.endswith(b"\\n"): ack += recv()`
and then received the stats stream separately. TCP does not preserve read
boundaries:

  * the ack read could swallow zero or more stats records - archived case E
    carries TWO JSON records in its ack column ({"t":"u"} plus the
    b=130976 i=0 sample), so the old parser undercounted the stream (100
    counted vs 101 records actually on the wire);
  * a truncated trailing record (no newline) was invisible.

This module is the corrected harness for FUTURE pinned-reference
differentials: ONE reader per socket, delimiter-based record framing with
a leftover buffer, per-record recv timestamps, the ack defined as exactly
the FIRST record, and explicit close classification. The archived evidence
stays frozen; run test_ngp12_probe.py to replay it through both readers.
"""
import argparse, json, socket, sys, time


class FramedReader:
    """One-reader record framing over a stream socket.

    feed() returns the COMPLETE newline-terminated records decoded from
    this chunk; a possibly-incomplete trailing record is retained as the
    buffer. close() exposes that leftover - a non-empty leftover is a
    truncated record, never a silently dropped one.
    """

    def __init__(self):
        self.buf = b""
        self.leftover = b""

    def feed(self, chunk):
        self.buf += chunk
        records = []
        while b"\n" in self.buf:
            line, self.buf = self.buf.split(b"\n", 1)
            records.append(line)
        return records

    def close(self):
        self.leftover = self.buf
        self.buf = b""
        return self.leftover


def naive_ack_read(chunks):
    """Simulates the pre-V26 ack read (`while not ack.endswith(b"\\n")`).

    Returns (ack_bytes, remaining_chunks). Whatever records arrive merged
    into the first newline-terminated chunk land in the ack and are LOST
    to the stream counter - the exact V25 case-E undercount mechanism.
    """
    ack = b""
    rest = list(chunks)
    while rest:
        c = rest.pop(0)
        ack += c
        if ack.endswith(b"\n"):
            break
    return ack, rest


def probe(host, port, uuid, upload_n=0, dur_ms=2000, interval_ms=200, idx=0, wait_s=None):
    """One NGP-12 TCP probe session with framed reads.

    Mirrors the archived ngp12_full.py command sequence (HI / optional
    UPLOAD pre-load / UPLOAD_STATS) but reads EVERYTHING through one
    FramedReader: ack == records[0], samples == records[1:].
    """
    s = socket.create_connection((host, port), timeout=10)
    out = {"uuid": uuid, "upload_n": upload_n, "dur_ms": dur_ms,
           "interval_ms": interval_ms, "idx": idx}
    try:
        rd = FramedReader()

        def read_records(timeout_s):
            s.settimeout(timeout_s)
            got = []
            try:
                while True:
                    chunk = s.recv(65536)
                    if not chunk:
                        out["close_kind"] = "eof"
                        break
                    got += rd.feed(chunk)
            except socket.timeout:
                out["close_kind"] = "timeout"
            except ConnectionResetError:
                out["close_kind"] = "rst"
            return got

        s.sendall(("HI %s\n" % uuid).encode())
        hello = read_records(5)
        out["hello"] = [r.decode("utf-8", "replace") for r in hello]
        out["ack_hello"] = bool(hello)

        if upload_n:
            cmd = b"UPLOAD %d\n" % upload_n
            s.sendall(cmd)
            if upload_n > len(cmd):
                s.sendall(b"X" * (upload_n - len(cmd)))
            up = read_records(5)
            out["upload_reply"] = [r.decode("utf-8", "replace") for r in up]

        t0 = time.monotonic()
        s.sendall(("UPLOAD_STATS %d %d %d\n" % (dur_ms, interval_ms, idx)).encode())
        wait = wait_s if wait_s is not None else dur_ms / 1000.0 + 6.0
        records = []
        while time.monotonic() - t0 < wait and out.get("close_kind") is None:
            chunk_deadline = max(0.05, wait - (time.monotonic() - t0))
            got = read_records(chunk_deadline)
            now = round(time.monotonic() - t0, 3)
            for r in got:
                records.append([now, r.decode("utf-8", "replace")])
        out["close_kind"] = out.get("close_kind") or "open"
        out["records"] = records
        out["ack"] = records[0][1] if records else None
        out["samples"] = records[1:]
        out["sample_count"] = len(records) - 1 if records else 0
        out["first_sample_delay_s"] = records[1][0] if len(records) > 1 else None
        out["truncated_leftover"] = rd.close().decode("utf-8", "replace")
        return out
    finally:
        s.close()


def main(argv=None):
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument("host"); ap.add_argument("port", type=int)
    ap.add_argument("--uuid", default="00000000-0000-4000-8000-000000000000")
    ap.add_argument("--upload", type=int, default=0)
    ap.add_argument("--dur", type=int, default=2000)
    ap.add_argument("--interval", type=int, default=200)
    ap.add_argument("--idx", type=int, default=0)
    ap.add_argument("--wait", type=float, default=None)
    ap.add_argument("--out", default="")
    a = ap.parse_args(argv)
    res = probe(a.host, a.port, a.uuid, a.upload, a.dur, a.interval, a.idx, a.wait)
    if a.out:
        json.dump(res, open(a.out, "w"), indent=1)
    json.dump(res, sys.stdout, indent=1)
    print()
    return 0


if __name__ == "__main__":
    sys.exit(main())
