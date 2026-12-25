package httpapi

import (
        "testing"
        "time"

        "github.com/smahud/SpeedtestServerSwarm/internal/native"
)

// TestV45IncrementalUploadAttribution is the regression for the live
// web-engine upload defect found 2026-12-25 (U-14 live-lane rerun on the
// v1.6.0-beta.3 fleet): a POST body trickling slower than one UPLOAD_STATS
// tick must have its chunks attributed to the session registry
// INCREMENTALLY — before the POST completes — matching the production
// capture (V21 differential, 2026-11-26: the first stats line carries
// b=8192 pre-completion bytes). Completion-only attribution starves the
// WS upload-stats stream at its first tick (F2c-2117 idle-close) at real
// RTT and kills the current web engine's upload measurement (UL=0.00,
// observed live: 4 engine POSTs delivered data while 11 WS stats lanes
// idle-closed with lines:0).
func TestV45IncrementalUploadAttribution(t *testing.T) {
        reg := native.NewUploadSessionRegistry(0)
        o := baseOpts()
        o.UploadSessions = reg
        o.SlowUploadResponseMs = 2500
        c := serveConn(t, o)
        c.SetDeadline(time.Now().Add(5 * time.Second))

        guid := "1111aabb-2222-3333-4444-555566667777"
        declared := 200000
        // headers + FIRST body chunk only; the POST stays incomplete.
        c.Write([]byte("POST /upload?guid=" + guid + " HTTP/1.1\r\nHost: localhost\r\nUser-Agent: probe\r\nOrigin: https://www.speedtest.net\r\nContent-Type: application/octet-stream\r\nContent-Length: " + itoa(declared) + "\r\n\r\n"))
        c.Write([]byte("FIRST-CHUNK-BYTES-8192")) // 22 bytes

        // BEFORE the fix: the registry stayed 0 until the body completed —
        // the stats stream's first tick (50 ms) would idle-close. Now the
        // chunk must be attributed while the POST is still incomplete.
        deadline := time.Now().Add(600 * time.Millisecond)
        var seen int64
        for time.Now().Before(deadline) {
                if seen = reg.UploadBytes(guid); seen > 0 {
                        break
                }
                time.Sleep(10 * time.Millisecond)
        }
        if seen <= 0 {
                t.Fatalf("incremental attribution missing: registry still 0 while the POST body is in flight (the 2026-12-25 live defect class)")
        }
        if seen != 22 {
                t.Fatalf("attributed %d bytes; want exactly the 22 first-chunk bytes (no completion-time double count)", seen)
        }

        // finish the body; the registry total must equal the FULL body (no
        // double-counting from a completion-time attribute).
        rest := make([]byte, declared-22)
        c.Write(rest)
        // read the 200 reply (slow-upload window: 2500 ms > trickle, so the
        // full-body path replies normally)
        br := readLine(t, c)
        if want := "HTTP/1.1 200 OK"; len(br) < len(want) || br[:len(want)] != want {
                t.Fatalf("upload reply: %q", br)
        }
        totalDeadline := time.Now().Add(1500 * time.Millisecond)
        for time.Now().Before(totalDeadline) {
                if tot := reg.UploadBytes(guid); tot == int64(declared) {
                        return // PASS: incremental chunks + final bytes == declared
                } else if tot > int64(declared) {
                        t.Fatalf("registry over-counted: %d > declared %d (double count)", tot, declared)
                }
                time.Sleep(10 * time.Millisecond)
        }
        t.Fatalf("registry total never reached the declared %d (registry=%d)", declared, reg.UploadBytes(guid))
}

// readLine reads one \n-terminated line (tiny helper; bufio over the raw
// conn to avoid new imports in the roundtrip path).
func readLine(t *testing.T, c interface{ Read([]byte) (int, error) }) string {
        t.Helper()
        buf := make([]byte, 1)
        out := make([]byte, 0, 128)
        for len(out) < 4096 {
                n, err := c.Read(buf)
                if n > 0 {
                        out = append(out, buf[0])
                        if buf[0] == '\n' {
                                return string(out)
                        }
                }
                if err != nil {
                        return string(out)
                }
        }
        return string(out)
}
