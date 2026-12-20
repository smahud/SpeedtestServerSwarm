package native

// uploadstats_cap_v35_test.go — V35 §4.1 (mandate 2026-12-20) additions
// to the AUD-38 regression family: the ~15 s stats-stream cap must hold
// WITH late attribution and WITH parallel upload connections of the same
// session UUID (fresh reference evidence for these variants is generated
// by tests/differential/aud38_campaign_v35.py against the pinned
// OoklaServer 2.11.5.2; this test pins the production path).

import (
	"bufio"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

// TestUploadStatsCapWithLateAndParallelAttribution: one stats stream,
// bytes attributed (a) before the stream opens, (b) late at t≈5 s on a
// second connection, (c) again at t≈7 s on a third connection. The
// stream must keep emitting (per-UUID cumulative b across connections),
// the final b must reach the full 200000, and the stream must still cap
// at ~15 s from stream start (reference window 15011–15016 ms).
func TestUploadStatsCapWithLateAndParallelAttribution(t *testing.T) {
	port, _, stop := serveOne(t, nil)
	defer stop()
	uuid := "AAAAC55A-0001-0002-0003-000000000005"

	// (a) pre-load 50000 bytes on the first upload connection.
	c2 := dialTo(t, port)
	defer c2.Close()
	br2 := bufio.NewReader(c2)
	c2.Write([]byte("HI " + uuid + "\n"))
	if got := statsReadLine(t, br2); !strings.HasPrefix(got, "HELLO ") {
		t.Fatalf("HELLO on c2 expected, got %q", got)
	}
	c2.Write([]byte("UPLOAD 50000\n"))
	c2.Write(make([]byte, 50000))
	if got := statsReadLine(t, br2); !strings.HasPrefix(got, "OK") {
		t.Fatalf("upload OK on c2 expected, got %q", got)
	}

	// stats stream on its own connection (bytes already attributed ->
	// immediate first line).
	c1 := dialTo(t, port)
	defer c1.Close()
	br := bufio.NewReader(c1)
	c1.Write([]byte("HI " + uuid + "\n"))
	if got := statsReadLine(t, br); !strings.HasPrefix(got, "HELLO ") {
		t.Fatalf("HELLO on c1 expected, got %q", got)
	}
	c1.Write([]byte("UPLOAD_STATS 16000 100\n"))
	if got := statsReadLine(t, br); got != `{"t":"u"}` {
		t.Fatalf("ack expected, got %q", got)
	}

	start := time.Now()

	// (b) late attribution at t≈5 s on a SECOND upload connection.
	c3 := dialTo(t, port)
	defer c3.Close()
	br3 := bufio.NewReader(c3)
	c3.Write([]byte("HI " + uuid + "\n"))
	if got := statsReadLine(t, br3); !strings.HasPrefix(got, "HELLO ") {
		t.Fatalf("HELLO on c3 expected, got %q", got)
	}
	go func() {
		time.Sleep(5 * time.Second)
		c3.Write([]byte("UPLOAD 100000\n"))
		c3.Write(make([]byte, 100000))
		statsReadLineQuiet(br3) // OK reply (best-effort; no assertion path)
	}()

	// (c) another parallel upload at t≈7 s on a THIRD connection.
	c4 := dialTo(t, port)
	defer c4.Close()
	br4 := bufio.NewReader(c4)
	c4.Write([]byte("HI " + uuid + "\n"))
	if got := statsReadLine(t, br4); !strings.HasPrefix(got, "HELLO ") {
		t.Fatalf("HELLO on c4 expected, got %q", got)
	}
	go func() {
		time.Sleep(7 * time.Second)
		c4.Write([]byte("UPLOAD 50000\n"))
		c4.Write(make([]byte, 50000))
		statsReadLineQuiet(br4)
	}()

	// Read the stream until close; expect the cap at ~15 s from start.
	c1.SetReadDeadline(time.Now().Add(18 * time.Second))
	samples := 0
	lastB := int64(-1)
	closed := false
	var closeAt time.Duration
	sawGrowth := false
	prevB := int64(0)
	firstB := int64(-1)
	for {
		line, err := br.ReadString('\n')
		if err != nil {
			closed = true
			closeAt = time.Since(start)
			break
		}
		var d struct {
			B int64  `json:"b"`
			E int64  `json:"e"`
			T string `json:"t"`
		}
		if jerr := json.Unmarshal([]byte(strings.TrimSpace(line)), &d); jerr != nil || d.T != "u" {
			continue
		}
		if firstB == -1 {
			firstB = d.B
		}
		if d.B > prevB {
			sawGrowth = true // late/parallel attribution merged into the stream
		}
		prevB = d.B
		lastB = d.B
		samples++
	}
	if !closed {
		t.Fatalf("stream never closed within 18 s — the ~15 s cap is missing under late/parallel attribution (samples=%d)", samples)
	}
	if closeAt < 14900*time.Millisecond || closeAt > 16500*time.Millisecond {
		t.Fatalf("close at %v outside the reference cap window [14.9s, 16.5s] (samples=%d)", closeAt, samples)
	}
	if firstB != 50000 {
		t.Fatalf("first sample b=%d, want the pre-attributed 50000", firstB)
	}
	if !sawGrowth {
		t.Fatal("the stream never grew: late/parallel attribution was not reflected in b")
	}
	if lastB != 200000 {
		t.Fatalf("last sample b=%d, want the full per-UUID cumulative 200000 (parallel attribution)", lastB)
	}
	t.Logf("cap under late+parallel attribution: closed at %v with %d samples, final b=%d (reference: 15011–15016 ms)", closeAt, samples, lastB)
}

// statsReadLineQuiet drains one reply line without failing the test
// (used on helper connections whose replies are not under assertion).
func statsReadLineQuiet(br *bufio.Reader) string {
	line, err := br.ReadString('\n')
	if err != nil {
		return ""
	}
	return strings.TrimRight(line, "\n")
}
