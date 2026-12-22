#!/usr/bin/env python3
"""V37 section 4.2 - automatic archive replay regression for the E3
reference record (151 UPLOAD_STATS samples, OoklaServer 2.11.5.2 pinned
build, evidence report/evidence/v35/aud38-campaign/scenarios/E3.json).

The 151 archived raw sample lines are re-fed through the production
FramedReader (tests/differential/ngp12_probe.py - the same reader the
AUD38 campaign and the NGP-12 probe use) at FIFTEEN chunk sizes, from ONE
BYTE PER CHUNK up to the WHOLE RECORD AT ONCE. At every size the reader
must yield exactly the ack plus all 151 samples, in order, with no record
lost, none duplicated and no sample counted twice; a truncated trailing
record must surface as a non-empty leftover, never as a dropped or
phantom sample (V37 section 4.1: the reader must not lose records and
must not count the early samples twice).

The per-size run report printed on stdout records source, sample count,
first/last index and verdict per chunk size (mandate: "Simpan sumber,
jumlah, indeks dan hasil per ukuran").

Fully offline: no sockets, no daemons, no binaries, no client launches
(AUD-36/44 unchanged). The replay cannot recover samples that were never
recorded - it verifies the archived record only.
"""
import json
import os
import sys
import unittest

HERE = os.path.dirname(os.path.abspath(__file__))
sys.path.insert(0, HERE)

from ngp12_probe import FramedReader  # noqa: E402

E3 = os.path.join(HERE, "..", "..", "report", "evidence", "v35",
                  "aud38-campaign", "scenarios", "E3.json")

# V37 section 4.2: fifteen chunk sizes, 1 byte per chunk ... whole record.
CHUNK_SIZES = [1, 2, 4, 8, 16, 32, 64, 128, 256, 512, 1024, 2048, 4096,
               8192, None]


def load_e3():
    with open(E3, "r", encoding="utf-8") as fh:
        doc = json.load(fh)
    ref = doc["ref"]["data"]
    ack = ref["ack"]
    samples = [s["raw"] for s in ref["samples"]]
    stream = (ack + "\n").encode() + b"".join((s + "\n").encode()
                                               for s in samples)
    return ack, samples, stream


class E3ArchiveReplay(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        cls.ack, cls.samples, cls.stream = load_e3()
        if len(cls.samples) != 151:
            raise AssertionError(
                "archive drift: the E3 reference must carry 151 samples, "
                "got %d" % len(cls.samples))

    def replay(self, size):
        """Feed the archived record through one FramedReader in `size`-byte
        chunks (None = the whole record in one feed)."""
        rd = FramedReader()
        out = []
        if size is None:
            out.extend(rd.feed(self.stream))
        else:
            for i in range(0, len(self.stream), size):
                out.extend(rd.feed(self.stream[i:i + size]))
        leftover = rd.close()
        return out, leftover

    def test_151_samples_survive_every_chunk_size(self):
        """No record lost, none duplicated, order and content exact at
        every chunk size from 1 byte to the whole record at once."""
        for size in CHUNK_SIZES:
            with self.subTest(chunk_size=size):
                records, leftover = self.replay(size)
                self.assertEqual(leftover, b"")
                self.assertEqual(len(records), 1 + 151)
                self.assertEqual(records[0].decode(), self.ack)
                self.assertEqual([r.decode() for r in records[1:]],
                                 self.samples)

    def test_truncated_tail_is_leftover_not_loss(self):
        """EOF with a truncated final record: the incomplete tail surfaces
        as a non-empty leftover; every complete record before it
        survives."""
        rd = FramedReader()
        out = rd.feed(self.stream[:-9])
        leftover = rd.close()
        self.assertEqual(len(out), 1 + 150)
        self.assertNotEqual(leftover, b"")

    def test_first_samples_not_counted_twice(self):
        """The ack read may swallow early records (the V25 case-E class);
        the framed reader keeps each record exactly once across feed
        splits at every byte position around the ack/sample boundary."""
        boundary = len(self.ack) + 1  # first byte after the ack newline
        for cut in range(boundary, boundary + 40):
            with self.subTest(cut=cut):
                rd = FramedReader()
                out = rd.feed(self.stream[:cut])
                out.extend(rd.feed(self.stream[cut:]))
                leftover = rd.close()
                self.assertEqual(leftover, b"")
                self.assertEqual([r.decode() for r in out[1:]],
                                 self.samples)
                self.assertEqual(out[0].decode(), self.ack)


def report():
    ack, samples, stream = load_e3()
    print("source=report/evidence/v35/aud38-campaign/scenarios/E3.json")
    print("ack=%r samples=%d stream_bytes=%d" % (ack, len(samples),
                                                  len(stream)))
    failures = 0
    for size in CHUNK_SIZES:
        rd = FramedReader()
        n_feed = 0
        if size is None:
            out = rd.feed(stream)
            n_feed = 1
        else:
            out = []
            for i in range(0, len(stream), size):
                out.extend(rd.feed(stream[i:i + size]))
                n_feed += 1
        leftover = rd.close()
        ok = (len(out) == 1 + len(samples) and leftover == b"")
        first_idx = json.loads(out[1])["i"] if len(out) > 1 else None
        last_idx = json.loads(out[-1])["i"] if len(out) > 1 else None
        if not ok:
            failures += 1
        print("chunk=%-6s feeds=%-5d records=%3d first_idx=%s last_idx=%s"
              " leftover=%d %s" % (str(size), n_feed, len(out),
                                   first_idx, last_idx, len(leftover),
                                   "OK" if ok else "FAIL"))
    return failures


if __name__ == "__main__":
    rc = report()
    suite = unittest.defaultTestLoader.loadTestsFromTestCase(E3ArchiveReplay)
    res = unittest.TextTestRunner(verbosity=2).run(suite)
    sys.exit(1 if (rc or not res.wasSuccessful()) else 0)
