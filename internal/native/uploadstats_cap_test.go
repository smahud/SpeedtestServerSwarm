package native

// uploadstats_cap_test.go — AUD-38 regression (V34 §6.2 differential,
// 2026-12-19): the pinned reference OoklaServer 2.11.5.2 (f19e5ed2…)
// CAPS an UPLOAD_STATS stream with attributed session bytes at ~15 s
// from stream start — measured clean closes at 15011–15016 ms across
// dur 2000/4000/8000 and a late-upload (t=10 s) variant, 151 samples
// (e=0..15000) for idx=0 — instead of running until the client
// disconnects. This test pins the cap on the real serving path.

import (
	"bufio"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func statsReadLine(t *testing.T, br *bufio.Reader) string {
	t.Helper()
	line, err := br.ReadString('\n')
	if err != nil {
		t.Fatalf("read line: %v", err)
	}
	return strings.TrimRight(line, "\n")
}

func TestUploadStatsStreamCap15s(t *testing.T) {
	port, _, stop := serveOne(t, nil)
	defer stop()
	uuid := "AAAABBBB-CCCC-DDDD-EEEE-FFFF00001111"

	// Production shape (official client): the upload connection
	// attributes session bytes BEFORE the stats stream opens.
	c2 := dialTo(t, port)
	defer c2.Close()
	br2 := bufio.NewReader(c2)
	c2.Write([]byte("HI " + uuid + "\n"))
	if got := statsReadLine(t, br2); !strings.HasPrefix(got, "HELLO ") {
		t.Fatalf("HELLO2 expected, got %q", got)
	}
	c2.Write([]byte("UPLOAD 150000\n"))
	c2.Write(make([]byte, 150000))
	if got := statsReadLine(t, br2); !strings.HasPrefix(got, "OK") {
		t.Fatalf("upload OK expected, got %q", got)
	}

	// stats connection (bytes already attributed -> immediate first line)
	c1 := dialTo(t, port)
	defer c1.Close()
	br := bufio.NewReader(c1)
	c1.Write([]byte("HI " + uuid + "\n"))
	if got := statsReadLine(t, br); !strings.HasPrefix(got, "HELLO ") {
		t.Fatalf("HELLO expected, got %q", got)
	}
	c1.Write([]byte("UPLOAD_STATS 4000 500\n"))
	if got := statsReadLine(t, br); got != `{"t":"u"}` {
		t.Fatalf("ack expected, got %q", got)
	}

	// read the stream until close; expect the cap at ~15 s
	c1.SetReadDeadline(time.Now().Add(18 * time.Second))
	samples := 0
	lastE := int64(-1)
	lastB := int64(-1)
	closed := false
	var closeAt time.Duration
	start := time.Now()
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
			I int64  `json:"i"`
			T string `json:"t"`
		}
		if jerr := json.Unmarshal([]byte(strings.TrimSpace(line)), &d); jerr != nil || d.T != "u" {
			continue
		}
		samples++
		lastE, lastB = d.E, d.B
	}
	if !closed {
		t.Fatalf("stream never closed within 18 s (samples=%d) — the ~15 s cap is missing (AUD-38)", samples)
	}
	// reference: 151 samples, e last=15000, clean close at 15011–15016 ms.
	// Tolerate scheduling jitter: close in [14.9, 16.5] s, samples >= 148.
	if closeAt < 14900*time.Millisecond || closeAt > 16500*time.Millisecond {
		t.Fatalf("close at %v outside the reference cap window [14.9s, 16.5s] (samples=%d)", closeAt, samples)
	}
	if samples < 148 {
		t.Fatalf("expected ~151 samples before the cap, got %d", samples)
	}
	if lastE != 15000 {
		t.Fatalf("last sample e=%d, want 15000 (idx=0, 100 ms steps)", lastE)
	}
	if lastB != 150000 {
		t.Fatalf("last sample b=%d, want the full attributed payload 150000", lastB)
	}
	t.Logf("cap: closed at %v with %d samples (reference: 15011–15016 ms, 151 samples)", closeAt, samples)
}

// TestUploadStatsIdleGraceUnchanged: the quiet-stream dur/4 close is NOT
// affected by the AUD-38 cap (idle streams never emit a sample; the cap
// only applies to emitting streams).
func TestUploadStatsIdleGraceUnchanged(t *testing.T) {
	port, _, stop := serveOne(t, nil)
	defer stop()
	uuid := "AAAABBBB-CCCC-DDDD-EEEE-FFFF00002222"
	c := dialTo(t, port)
	defer c.Close()
	br := bufio.NewReader(c)
	c.Write([]byte("HI " + uuid + "\n"))
	if got := statsReadLine(t, br); !strings.HasPrefix(got, "HELLO ") {
		t.Fatalf("HELLO expected, got %q", got)
	}
	c.Write([]byte("UPLOAD_STATS 4000 500\n"))
	if got := statsReadLine(t, br); got != `{"t":"u"}` {
		t.Fatalf("ack expected, got %q", got)
	}
	c.SetReadDeadline(time.Now().Add(3 * time.Second))
	start := time.Now()
	_, err := br.ReadString('\n')
	if err == nil {
		t.Fatal("idle stream must not emit samples")
	}
	el := time.Since(start)
	if el < 900*time.Millisecond || el > 1400*time.Millisecond {
		t.Fatalf("idle close at %v, want ~1000 ms (dur/4 of 4000)", el)
	}
}
