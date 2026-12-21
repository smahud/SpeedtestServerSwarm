"""Offline framing regressions. No socket connections or binaries required."""
import time
import unittest
from unittest.mock import Mock, patch

import aud38_campaign_v35 as campaign


class Framing(unittest.TestCase):
    def peer(self, chunks):
        sock = Mock()
        sock.recv.side_effect = chunks
        with patch.object(campaign.socket, "create_connection", return_value=sock):
            return campaign.Peer(0)

    def test_fragmented_ack(self):
        p = self.peer([b'a', b'ck\n'])
        self.assertEqual(p.line(), ('ack', None))

    def test_combined_ack_and_sample(self):
        p = self.peer([b'ack\nfirst\nsec', b'ond\n', b''])
        self.assertEqual(p.line(), ('ack', None))
        result = campaign.read_stream(p, 1)
        self.assertEqual([s['raw'] for s in result['samples']], ['first', 'second'])
        self.assertEqual(result['close_kind'], 'eof')

    def test_coalesced_lines(self):
        p = self.peer([b'one\ntwo\n', b''])
        self.assertEqual(p.line(), ('one', None))
        self.assertEqual(p.line(), ('two', None))
        self.assertEqual(p.sock.recv.call_count, 1)

    def test_stream_clock(self):
        p = self.peer([b'first\n', b''])
        result = campaign.read_stream(p, 1, start=time.monotonic() - 2)
        self.assertGreaterEqual(result['samples'][0]['t_ms'], 1999)
        self.assertGreaterEqual(result['close_ms'], 1999)


if __name__ == '__main__':
    unittest.main()
