package native

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"strings"
	"testing"
	"time"
)

// Differential 2026-12-31 against the pinned reference OoklaServer 2.11.5.2
// (f19e5ed2…), report/evidence/g3-web-handoff-2026-12-31/ws-differential/:
// Chromium-based browsers split every large WebSocket message into several
// frames (RFC 6455 5.4). The reference counts the whole message and answers
// once. Answering per frame made the official web client on Microsoft Edge,
// which uploads over WebSocket and counts one packet per answer, report about
// 2.4 times the real upload speed.

func (w *wsClient) sendFrame(fin bool, op byte, payload []byte) {
	h := []byte{op, 0x80 | 127, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0} // zero mask
	if fin {
		h[0] |= 0x80
	}
	binary.BigEndian.PutUint64(h[2:10], uint64(len(payload)))
	w.c.Write(append(h, payload...))
}

func startWSServerWith(t *testing.T, cfg Config) (*Server, string) {
	t.Helper()
	cfg.Ports = []int{8080}
	s, err := NewServer(cfg)
	if err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	s.listeners = append(s.listeners, ln)
	s.wg.Add(1)
	go s.acceptLoop(ln)
	return s, ln.Addr().String()
}

func TestWSUploadSplitIntoFramesIsOneUpload(t *testing.T) {
	const uuid = "3f2b7c1e-5d8a-4c1b-9b1e-0a1b2c3d4e5f"
	sink := &memSink{}
	s, addr := startWSServerWith(t, Config{MetricsSink: sink})
	w := dialWS(t, addr)
	defer w.close()
	w.send([]byte("HI " + uuid))
	if got := string(w.recv()); !strings.HasPrefix(got, "HELLO ") {
		t.Fatalf("HI -> %q", got)
	}
	msg := append([]byte("UPLOAD "), bytes.Repeat([]byte("PING 1\n"), 14284)...) // 99995 bytes; the rest must never be read as commands
	for i := 0; i < 4; i++ {
		op := byte(0)
		if i == 0 {
			op = 2
		}
		w.sendFrame(i == 3, op, msg[i*len(msg)/4:(i+1)*len(msg)/4])
	}
	if got, want := string(w.recv()), fmt.Sprintf("OK %d ", len(msg)); !strings.HasPrefix(got, want) {
		t.Fatalf("want one answer for the whole message, %q…, got %q", want, got)
	}
	w.send([]byte("CAPABILITIES"))
	if got := string(w.recv()); !strings.HasPrefix(got, "CAPABILITIES") {
		t.Fatalf("nothing may be answered in between, got %q", got)
	}
	if got := s.uploadSessions.UploadBytes(uuid); got != int64(len(msg)) {
		t.Fatalf("session total %d, want %d", got, len(msg))
	}
	evs := sink.find(EventUpload)
	if len(evs) != 1 || evs[0]["bytes"] != int64(len(msg)) {
		t.Fatalf("want one ul_done with %d bytes, got %v", len(msg), evs)
	}
}

// A connection that ends inside a message still accounts for what arrived.
func TestWSUploadCutShortIsInterrupted(t *testing.T) {
	sink := &memSink{}
	_, addr := startWSServerWith(t, Config{MetricsSink: sink})
	w := dialWS(t, addr)
	w.sendFrame(false, 2, append([]byte("UPLOAD "), make([]byte, 24993)...))
	w.sendFrame(false, 0, make([]byte, 25000))
	w.close()
	for i := 0; i < 300; i++ {
		if evs := sink.find(EventUlInterrupted); len(evs) == 1 {
			if evs[0]["bytes"] != int64(50000) || len(sink.find(EventUpload)) != 0 {
				t.Fatalf("want 50000 interrupted bytes and no ul_done, got %v", evs)
			}
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("no ul_interrupted event")
}

// The reference answers a close frame with close 1000 and ends the
// connection. An "ERROR" text after the browser's close frame is a protocol
// violation that Chromium reports as a failed connection.
func TestWSCloseFrameEndsTheConnection(t *testing.T) {
	_, addr := startWSServerWith(t, Config{})
	w := dialWS(t, addr)
	defer w.close()
	w.sendFrame(true, 8, []byte{0x03, 0xe9}) // 1001
	got, err := io.ReadAll(w.c)
	if want := []byte{0x88, 2, 0x03, 0xe8}; err != nil || !bytes.Equal(got, want) {
		t.Fatalf("want close 1000 and EOF, got %x (%v)", got, err)
	}
}

// V63 regression: an interleaved CONTROL frame inside an unfinished upload
// message follows the reference semantics recorded in the 2026-12-31
// differential — the ping payload IS counted and the ping's FIN ends the
// message; no pong is sent. The count is the FULL frame length (NGP-21:
// "UPLOAD " prefix included): 7 + 50000 + 3 = 50010.
func TestWSUploadInterleavedControlFrame(t *testing.T) {
	const uuid = "5c3d8e2f-7b4a-4d2c-8f3e-1b2c3d4e5f6a"
	sink := &memSink{}
	s, addr := startWSServerWith(t, Config{MetricsSink: sink})
	w := dialWS(t, addr)
	defer w.close()
	w.send([]byte("HI " + uuid))
	if got := string(w.recv()); !strings.HasPrefix(got, "HELLO ") {
		t.Fatalf("HI -> %q", got)
	}
	w.sendFrame(false, 2, append([]byte("UPLOAD "), make([]byte, 50000)...))
	w.sendFrame(true, 9, []byte("abc")) // ping, FIN — ends the message
	if got, want := string(w.recv()), "OK 50010 "; !strings.HasPrefix(got, want) {
		t.Fatalf("want %q…, got %q", want, got)
	}
	if got := s.uploadSessions.UploadBytes(uuid); got != 50010 {
		t.Fatalf("session total %d, want 50010", got)
	}
	evs := sink.find(EventUpload)
	if len(evs) != 1 || evs[0]["bytes"] != int64(50010) {
		t.Fatalf("want one ul_done with 50010 bytes, got %v", evs)
	}
}

// V63 negative regression: distinct un-fragmented messages must NEVER be
// coalesced — each one is answered and accounted individually.
func TestWSUploadSeparateMessagesCountedIndividually(t *testing.T) {
	const uuid = "6d4e9f3a-8c5b-4e3d-9a4f-2c3d4e5f6a7b"
	sink := &memSink{}
	s, addr := startWSServerWith(t, Config{MetricsSink: sink})
	w := dialWS(t, addr)
	defer w.close()
	w.send([]byte("HI " + uuid))
	if got := string(w.recv()); !strings.HasPrefix(got, "HELLO ") {
		t.Fatalf("HI -> %q", got)
	}
	sizes := []int{1000, 2000, 500, 3000}
	total := 0
	for _, sz := range sizes {
		w.sendFrame(true, 2, append([]byte("UPLOAD "), make([]byte, sz)...))
		want := fmt.Sprintf("OK %d ", sz+7) // "UPLOAD " prefix counts (NGP-21)

		if got := string(w.recv()); !strings.HasPrefix(got, want) {
			t.Fatalf("message %d: want %q…, got %q", sz, want, got)
		}
		total += sz + 7
	}
	if got := s.uploadSessions.UploadBytes(uuid); got != int64(total) {
		t.Fatalf("session total %d, want %d", got, total)
	}
	if evs := sink.find(EventUpload); len(evs) != len(sizes) {
		t.Fatalf("want %d ul_done events, got %d", len(sizes), len(evs))
	}
}

// The official web engine always writes the URL as "/ws?". The TLS lane knew
// that form, the plain lane did not.
func TestWSPlainUpgradeWithQuery(t *testing.T) {
	_, addr := startWSServerWith(t, Config{})
	c, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(5 * time.Second))
	io.WriteString(c, "GET /ws? HTTP/1.1\r\nHost: test\r\nUser-Agent: probe\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Key: dGhlIHNhbXBsZSBub25jZQ==\r\n\r\n")
	head := make([]byte, 0, 512)
	for !bytes.HasSuffix(head, []byte("\r\n\r\n")) {
		b := make([]byte, 1)
		if _, err := c.Read(b); err != nil {
			t.Fatalf("no upgrade answer: %q (%v)", head, err)
		}
		head = append(head, b[0])
	}
	w := &wsClient{c: c}
	w.send([]byte("HI"))
	if got := string(w.recv()); !strings.HasPrefix(got, "HELLO ") {
		t.Fatalf("HI -> %q after %q", got, head)
	}
}
