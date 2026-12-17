#!/usr/bin/env python3
"""V27 differential-probe framing + live-peer self-test (audits 2026-12-17,
master prompt Phase 1 / SS2.1).

No network needed:
  * framing unit tests + a replay of the ARCHIVED pinned-reference capture
    (report/evidence/v25-differential-pinned-ref/ngp12_ref_full.json)
    through BOTH readers, so the case-E 101-vs-100 sample reconstruction
    stays a standing regression;
  * LIVE socketpair reproduction of the audit's probe defects: the pre-V27
    probe lost every sample when the connection stayed open (the stats
    loop was skipped by a stale close_kind and one stamp was assigned per
    batch) - the candidate must return the ack AND both samples in all
    four HI/UPLOAD x eof/timeout cases, with per-record receive stamps;
  * negative cases: wrong-verb ack, a sample record MERGED into the HELLO
    reply chunk, a hard reset with unread peer data, a forever-active
    stream bounded by the deadline, a truncated trailing record, and a
    5000-sample burst that must frame exactly once with no leftover.

Run from the repo root:

    python3 tests/differential/test_ngp12_probe.py
"""
import json, os, socket, sys, threading, time
from unittest.mock import patch

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from ngp12_probe import FramedReader, naive_ack_read, probe

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
EVIDENCE = os.path.join(ROOT, "report", "evidence",
                        "v25-differential-pinned-ref", "ngp12_ref_full.json")

failures = []


def check(name, cond, detail=""):
    if cond:
        print("PASS  %s" % name)
    else:
        failures.append(name)
        print("FAIL  %s%s" % (name, (" - " + detail) if detail else ""))


def test_chunked_framing():
    wire = (b'{"t":"u"}\n{"b":1,"e":0,"i":0,"t":"u"}\n'
            b'{"b":2,"e":100,"i":1,"t":"u"}\n')
    want = [b'{"t":"u"}', b'{"b":1,"e":0,"i":0,"t":"u"}',
            b'{"b":2,"e":100,"i":1,"t":"u"}']
    for size in (1, 2, 7, 31, 64, 4096, len(wire)):
        r = FramedReader()
        got = []
        for i in range(0, len(wire), size):
            got += r.feed(wire[i:i + size])
        check("framing preserves records at chunk size %d" % size, got == want,
              "got %r" % (got,))
        check("no leftover at chunk size %d" % size, r.close() == b"")


def test_truncated_record_flagged():
    r = FramedReader()
    got = r.feed(b'{"t":"u"}\n{"b":1,"e":0')
    check("complete records decoded before truncation", len(got) == 1)
    check("truncated tail exposed as leftover, never dropped",
          r.close() == b'{"b":1,"e":0')


def test_merged_ack_decomposition():
    chunks = [b'{"t":"u"}\n{"b":130976,"e":0,"i":0,"t":"u"}\n']
    ack, rest = naive_ack_read(chunks)
    check("naive ack read swallows the whole merged chunk", rest == [])
    check("naive ack column carries TWO records (the V25 case-E finding)",
          ack.count(b"\n") == 2)
    r = FramedReader()
    got = r.feed(chunks[0])
    check("framed ack is exactly the first record", got[0] == b'{"t":"u"}')
    check("framed reader keeps the swallowed sample in the stream", len(got) == 2)


def test_archived_replay():
    if not os.path.exists(EVIDENCE):
        print("FATAL: archived evidence missing: %s" % EVIDENCE)
        sys.exit(2)
    data = json.load(open(EVIDENCE))
    expect = {"A": 81, "B": 0, "C": 91, "D": 81, "E": 101}
    check("archived capture has five cases", len(data) == 5, "got %d" % len(data))
    for k, x in sorted(data.items()):
        frames = x["ack"].splitlines() + [line for _, line in x["all_lines"]]
        wire = ("\n".join(frames) + "\n").encode()
        r = FramedReader()
        got = []
        for i in range(0, len(wire), 7):  # arbitrary re-chunking
            got += r.feed(wire[i:i + 7])
        check("%s: framing is chunk-agnostic" % k[:1], len(got) == len(frames))
        check("%s: framed sample count == %d" % (k[:1], expect[k[0]]),
              len(got) - 1 == expect[k[0]],
              "got %d" % (len(got) - 1))
        if k[0] == "E":
            check("E: archived ack column carried two records",
                  len(x["ack"].splitlines()) == 2)
            check("E: naive stream count 100 vs framed 101 (pre-V26 undercount)",
                  len(x["all_lines"]) == 100 and len(got) - 1 == 101)
        if k[0] == "B":
            check("B: archived close was early EOF", x["close_kind"] == "eof")


# ---- live socketpair peers (V27, audit SS2.1) ------------------------------
# The probe's own command sequence exercised against a real (local)
# socketpair peer: socket.create_connection is patched, everything else
# in probe() runs unmodified. Peers follow the audit's scripts.

UUID1 = "00000000-0000-4000-8000-000000000001"


def _peer_four_cases(b, n, close):
    """The audit's reproduction script: HI / optional UPLOAD 100 /
    UPLOAD_STATS, then ack + one complete sample + a sample split across
    TWO chunks (25 ms apart), then close or stay open."""
    with b, b.makefile("rb") as r:
        assert r.readline().startswith(b"HI ")
        b.sendall(b"HELLO 2.11\n")
        if n:
            line = r.readline()
            assert line == b"UPLOAD 100\n"
            r.read(n - len(line))
            b.sendall(b"OK 100 0\n")
        assert r.readline().startswith(b"UPLOAD_STATS ")
        b.sendall(b'{"t":"u"}\n{"i":0,"b":1}\n{"i":')
        time.sleep(0.025)
        b.sendall(b'1,"b":2}\n')
        if not close:
            time.sleep(0.15)


def _trial(n, close):
    """One probe run against a live socketpair peer; returns probe output."""
    a, b = socket.socketpair()
    t = threading.Thread(target=_peer_four_cases, args=(b, n, close))
    t.start()
    try:
        with patch.object(socket, "create_connection", return_value=a):
            o = probe("lab", 0, UUID1, upload_n=n, wait_s=0.09)
    finally:
        t.join(5)
    return o, not t.is_alive()


def test_probe_live_peer_reproduction():
    """The four audit cases: ack + TWO samples everywhere, EOF vs timeout
    classified, per-record receive stamps, strict reply validation, and the
    full acceptance checklist (one t=u ack object, sample structure and
    types, time frame, i order, terminal class, empty leftover)."""
    for n in (0, 100):
        for close in (True, False):
            o, peer_done = _trial(n, close)
            tag = "n=%d close=%s" % (n, close)
            check("%s: peer thread exited cleanly" % tag, peer_done)
            check("%s: ack is exactly one t=u object" % tag, o["ack"] == '{"t":"u"}')
            check("%s: HELLO reply validated" % tag, o["hello"] == ["HELLO 2.11"])
            if n:
                check("%s: UPLOAD reply validated" % tag, o["upload_reply"] == ["OK 100 0"])
            check("%s: sample count == 2" % tag, o["sample_count"] == 2,
                  "got %d" % o["sample_count"])
            check("%s: terminal is %s" % (tag, "eof" if close else "timeout"),
                  o["close_kind"] == ("eof" if close else "timeout"),
                  "got %r" % o["close_kind"])
            check("%s: per-record receive stamps differ" % tag,
                  o["samples"][0][0] < o["samples"][1][0],
                  "stamps %r" % [s[0] for s in o["samples"]])
            ok_samples = True
            for _ts, line in o["samples"]:
                try:
                    d = json.loads(line)
                except Exception:
                    ok_samples = False
                    break
                if not (isinstance(d, dict) and isinstance(d.get("i"), int)
                        and isinstance(d.get("b"), int)):
                    ok_samples = False
                    break
            check("%s: every sample is a typed i/b object" % tag, ok_samples)
            check("%s: sample i order is 0,1" % tag,
                  [json.loads(s[1])["i"] for s in o["samples"]] == [0, 1])
            check("%s: stamps within the observation window" % tag,
                  all(0.0 <= s[0] <= 0.09 + 0.5 for s in o["samples"]))
            check("%s: no truncated leftover" % tag, o["truncated_leftover"] == "")


def _run_probe_with_peer(peer_fn, **kw):
    """Run probe() against a custom socketpair peer; returns (result,
    exception). The peer receives its socket end as its only argument."""
    a, b = socket.socketpair()
    t = threading.Thread(target=peer_fn, args=(b,), daemon=True)
    t.start()
    try:
        with patch.object(socket, "create_connection", return_value=a):
            o = probe("lab", 0, UUID1, **kw)
        return o, None
    except Exception as e:  # the probe's strict validations raise
        return None, e
    finally:
        t.join(5)


def test_probe_wrong_verb_ack():
    """A reply that is not the expected verb is rejected, never accepted
    as the ack."""
    def peer(b):
        with b, b.makefile("rb") as r:
            assert r.readline().startswith(b"HI ")
            b.sendall(b"NOPE\n")
            time.sleep(0.1)
    _o, err = _run_probe_with_peer(peer, wait_s=0.05)
    check("wrong-verb HELLO reply rejected (ValueError)",
          isinstance(err, ValueError), "got %r" % (err,))


def test_probe_merged_reply_rejected():
    """A stats record MERGED into the HELLO reply chunk is rejected by the
    strict one-record reply rule (the case-E wire shape may not appear on
    a reply boundary)."""
    def peer(b):
        with b, b.makefile("rb") as r:
            assert r.readline().startswith(b"HI ")
            b.sendall(b'HELLO 2.11\n{"t":"u"}\n')
            time.sleep(0.1)
    _o, err = _run_probe_with_peer(peer, wait_s=0.05)
    check("merged HELLO+sample reply rejected (ValueError)",
          isinstance(err, ValueError), "got %r" % (err,))


def test_probe_reset_terminal():
    """A peer that closes with UNREAD command bytes produces a hard reset
    (ECONNRESET), classified as close_kind='rst' - never 'eof' - and the
    already-received samples stay counted.

    The peer uses the RAW socket (a buffered makefile would read the
    UPLOAD_STATS command ahead into userspace and leave the KERNEL queue
    empty, turning the abort into a clean EOF) and MSG_PEEK to wait for
    the command WITHOUT consuming it, so close() happens with unread data
    still queued: the kernel aborts the connection.
    """
    def peer(b):
        line = b""
        while not line.endswith(b"\n"):
            line += b.recv(64)
        assert line.startswith(b"HI ")
        b.sendall(b"HELLO 2.11\n")
        # wait for the UPLOAD_STATS command without consuming it
        b.settimeout(5)
        b.recv(1, socket.MSG_PEEK)
        # the command now sits UNREAD in the kernel receive queue
        b.sendall(b'{"t":"u"}\n{"i":0,"b":1}\n')
        b.close()
    o, err = _run_probe_with_peer(peer, wait_s=0.3)
    if err is not None:
        failures.append("reset terminal: probe raised %r" % (err,))
        print("FAIL  reset terminal: probe raised %r" % (err,))
        return
    check("reset classified as close_kind='rst'", o["close_kind"] == "rst",
          "got %r" % o["close_kind"])
    check("samples received before the reset stay counted",
          o["sample_count"] == 1, "got %d" % o["sample_count"])


def test_probe_forever_stream_bounded():
    """A stream that never idles and never closes must still be bounded by
    the observation deadline (close_kind='timeout', no endless read); the
    peer thread then ends on its own once the probe closes the socket."""
    def peer(b):
        try:
            with b, b.makefile("rb") as r:
                assert r.readline().startswith(b"HI ")
                b.sendall(b"HELLO 2.11\n")
                assert r.readline().startswith(b"UPLOAD_STATS ")
                i = 0
                while True:
                    b.sendall(('{"i":%d,"b":1}\n' % i).encode())
                    i += 1
                    time.sleep(0.01)
        except (BrokenPipeError, ConnectionResetError, OSError):
            pass
    o, err = _run_probe_with_peer(peer, wait_s=0.12)
    if err is not None:
        failures.append("forever stream: probe raised %r" % (err,))
        print("FAIL  forever stream: probe raised %r" % (err,))
        return
    check("forever-active stream ends at the deadline (timeout)",
          o["close_kind"] == "timeout", "got %r" % o["close_kind"])
    check("samples collected from the active stream", o["sample_count"] >= 2,
          "got %d" % o["sample_count"])


def test_probe_truncated_tail():
    """A truncated FINAL record (no newline, then close) is exposed as
    truncated_leftover - never counted as a sample, never dropped."""
    def peer(b):
        with b, b.makefile("rb") as r:
            assert r.readline().startswith(b"HI ")
            b.sendall(b"HELLO 2.11\n")
            assert r.readline().startswith(b"UPLOAD_STATS ")
            b.sendall(b'{"t":"u"}\n{"i":0,"b":1}\n{"b":2')
            time.sleep(0.02)
    o, err = _run_probe_with_peer(peer, wait_s=0.3)
    if err is not None:
        failures.append("truncated tail: probe raised %r" % (err,))
        print("FAIL  truncated tail: probe raised %r" % (err,))
        return
    check("truncated tail classified eof", o["close_kind"] == "eof",
          "got %r" % o["close_kind"])
    check("only COMPLETE records counted as samples",
          o["sample_count"] == 1, "got %d" % o["sample_count"])
    check("truncated tail exposed in truncated_leftover",
          o["truncated_leftover"] == '{"b":2', "got %r" % o["truncated_leftover"])


def test_probe_burst_integrity():
    """A 5000-sample burst delivered in large chunks must frame EXACTLY
    once per record (no duplication, no loss, no unbounded reader buffer:
    complete records never accumulate in the framing buffer)."""
    N = 5000
    def peer(b):
        with b, b.makefile("rb") as r:
            assert r.readline().startswith(b"HI ")
            b.sendall(b"HELLO 2.11\n")
            assert r.readline().startswith(b"UPLOAD_STATS ")
            blob = [b'{"t":"u"}\n']
            for i in range(N):
                blob.append(('{"i":%d,"b":1}\n' % i).encode())
                if len(blob) == 100:
                    b.sendall(b"".join(blob))
                    blob = []
            if blob:
                b.sendall(b"".join(blob))
    o, err = _run_probe_with_peer(peer, wait_s=0.4)
    if err is not None:
        failures.append("burst: probe raised %r" % (err,))
        print("FAIL  burst: probe raised %r" % (err,))
        return
    check("burst: all %d samples framed exactly once" % N,
          o["sample_count"] == N, "got %d" % o["sample_count"])
    check("burst: no truncated leftover", o["truncated_leftover"] == "")
    ids = [json.loads(s[1])["i"] for s in o["samples"]]
    check("burst: sample order and identity preserved", ids == list(range(N)))


def main():
    test_chunked_framing()
    test_truncated_record_flagged()
    test_merged_ack_decomposition()
    test_archived_replay()
    test_probe_live_peer_reproduction()
    test_probe_wrong_verb_ack()
    test_probe_merged_reply_rejected()
    test_probe_reset_terminal()
    test_probe_forever_stream_bounded()
    test_probe_truncated_tail()
    test_probe_burst_integrity()
    if failures:
        print("\nNGP12 PROBE SELF-TEST: %d FAILURE(S)" % len(failures))
        return 1
    print("\nNGP12 PROBE SELF-TEST: ALL PASS")
    return 0


if __name__ == "__main__":
    sys.exit(main())
