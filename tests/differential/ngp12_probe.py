#!/usr/bin/env python3
"""NGP-12 UPLOAD_STATS differential probe - framed-reader edition (V27).

The pre-V26 probe (report/evidence/v25-differential-pinned-ref/ngp12_full.py,
frozen evidence) read the ack with `while not ack.endswith(b"\\n"): ack += recv()`
and then received the stats stream separately. TCP does not preserve read
boundaries:

  * the ack read could swallow zero or more stats records - archived case E
    carries TWO JSON records in its ack column ({"t":"u"} plus the
    b=130976 i=0 sample), so the old parser undercounted the stream (100
    counted vs 101 records actually on the wire);
  * a truncated trailing record (no newline) was invisible.

The pre-V27 framed probe fixed the framing but kept two more defects the
2026-12-17 audit proved with a live socketpair peer (master prompt SS2.1):

  * a terminal status (close_kind) recorded during the HELLO/UPLOAD phase
    made the stats loop `while ... and close_kind is None` skip EVERYTHING -
    the probe returned an empty ack and zero samples while the connection
    was still open, and the peer then died on BrokenPipe;
  * one `now` stamp was assigned to the whole batch after the loop stopped,
    so every record of a merged chunk carried the SAME time.

This V27 edition reads through ONE FramedReader per socket with:

  * receive(deadline) - a single bounded recv per call; the recv TIMESTAMP
    (time.monotonic, taken right after recv returns) is the per-record
    observation bound attached to every record of that chunk - a receive
    boundary, NOT the peer's exact send time;
  * reply(prefix) - strict reply validation for HI/UPLOAD: exactly ONE
    complete record, nothing buffered behind it, the expected verb first;
  * an explicit terminal classification (eof | timeout | rst) for the
    stats window, always set, never inherited from an earlier phase;
  * a bounded stats window (deadline = wait_s or dur_ms/1000 + 6.0) - an
    active stream does not extend the observation window.

The archived evidence stays frozen; run test_ngp12_probe.py to replay it
through the reader AND to exercise the probe itself against a live
socketpair peer (the audit's four reproduction cases plus the negative
cases: invalid ack, RST, forever-active stream, truncated tail, burst).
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
    FramedReader: ack == records[0], samples == records[1:]. The HELLO and
    UPLOAD replies are validated STRICTLY (exactly one record, the
    expected verb); the stats window ends with an explicit terminal
    classification and per-record receive stamps.
    """
    s = socket.create_connection((host, port), timeout=10)
    out = {"uuid": uuid, "upload_n": upload_n, "dur_ms": dur_ms,
           "interval_ms": interval_ms, "idx": idx}
    try:
        rd = FramedReader()

        def receive(deadline):
            remaining = deadline - time.monotonic()
            if remaining <= 0:
                return [], "timeout"
            s.settimeout(remaining)
            try:
                chunk = s.recv(65536)
            except socket.timeout:
                return [], "timeout"
            except ConnectionResetError:
                return [], "rst"
            stamp = time.monotonic()
            if not chunk:
                return [], "eof"
            return [(stamp, x.decode("utf-8", "strict")) for x in rd.feed(chunk)], None

        def reply(prefix):
            deadline = time.monotonic() + 5
            while True:
                batch, end = receive(deadline)
                if end:
                    raise RuntimeError(f"{prefix} ended with {end}")
                if batch:
                    if len(batch) != 1 or rd.buf or batch[0][1].split()[:1] != [prefix]:
                        raise ValueError(f"unexpected {prefix} reply")
                    return [batch[0][1]]

        s.sendall(("HI %s\n" % uuid).encode())
        out["hello"] = reply("HELLO")
        out["ack_hello"] = True
        if upload_n:
            cmd = b"UPLOAD %d\n" % upload_n
            if upload_n < len(cmd):
                raise ValueError("invalid upload length")
            s.sendall(cmd)
            if upload_n > len(cmd):
                s.sendall(b"X" * (upload_n - len(cmd)))
            out["upload_reply"] = reply("OK")
            if out["upload_reply"][0].split()[1:2] != [str(upload_n)]:
                raise ValueError("unexpected upload length")
        t0 = time.monotonic()
        s.sendall(("UPLOAD_STATS %d %d %d\n" % (dur_ms, interval_ms, idx)).encode())
        deadline = t0 + (wait_s if wait_s is not None else dur_ms / 1000.0 + 6.0)
        records = []
        while True:
            batch, end = receive(deadline)
            records.extend([[round(ts - t0, 6), line] for ts, line in batch])
            if end:
                out["close_kind"] = end
                break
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
