#!/usr/bin/env python3
"""V26 differential-probe framing self-test (audit 2026-12-17, master prompt Phase 1).

No network needed: framing unit tests + a replay of the ARCHIVED
pinned-reference capture (report/evidence/v25-differential-pinned-ref/
ngp12_ref_full.json) through BOTH readers, so the case-E 101-vs-100 sample
reconstruction stays a standing regression. Run from the repo root:

    python3 tests/differential/test_ngp12_probe.py
"""
import json, os, sys

sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
from ngp12_probe import FramedReader, naive_ack_read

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


def main():
    test_chunked_framing()
    test_truncated_record_flagged()
    test_merged_ack_decomposition()
    test_archived_replay()
    if failures:
        print("\nNGP12 PROBE SELF-TEST: %d FAILURE(S)" % len(failures))
        return 1
    print("\nNGP12 PROBE SELF-TEST: ALL PASS")
    return 0


if __name__ == "__main__":
    sys.exit(main())
