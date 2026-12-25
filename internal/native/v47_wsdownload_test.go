package native

// V47 product fix regression: the WS-lane DOWNLOAD must feed the
// per-session download registry (downloadSessions), exactly like the TCP
// lane's write hook (netgauge.go) — before V47 the F04 distribution-guard
// census and DownloadSummaries were blind to WS-lane download bytes
// (audit finding 2026-12-25, this session).

import (
	"bytes"
	"net"
	"testing"
	"time"
)

func TestV47WSDownloadFeedsSessionRegistry(t *testing.T) {
	s, err := NewServer(Config{Ports: []int{8080}})
	if err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	s.listeners = append(s.listeners, ln)
	s.wg.Add(1)
	go s.acceptLoop(ln)
	defer ln.Close()
	addr := ln.Addr().String()

	w := dialWS(t, addr)
	defer w.close()

	const sess = "D1886D3B-0A1B-4C2D-9E3F-112233445566"
	w.send([]byte("HI " + sess))
	if got := w.recv(); !bytes.HasPrefix(got, []byte("HELLO ")) {
		t.Fatalf("WS hello: %q", got)
	}
	// small single-frame download (under wsSingleFrameMax)
	w.send([]byte("DOWNLOAD 5000"))
	frame := w.recv()
	if len(frame) < 100 {
		t.Fatalf("WS DOWNLOAD frame too small: %d bytes", len(frame))
	}
	// the per-session registry must now carry the served bytes
	deadline := time.Now().Add(2 * time.Second)
	for {
		if s.downloadSessions.Bytes(sess) >= 5000 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("WS DOWNLOAD did not feed the session registry: got %d bytes, want >= 5000",
				s.downloadSessions.Bytes(sess))
		}
		time.Sleep(20 * time.Millisecond)
	}
}
