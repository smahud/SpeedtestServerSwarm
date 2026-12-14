package native

import (
	"bufio"
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"net"
	"strings"
	"testing"
	"time"
)

// wsClient is a minimal masked-WebSocket test client.
type wsClient struct {
	c net.Conn
}

func dialWS(t *testing.T, addr string) *wsClient {
	t.Helper()
	c, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	c.SetDeadline(time.Now().Add(5 * time.Second))
	key := make([]byte, 16)
	rand.Read(key)
	req := "GET /ws HTTP/1.1\r\nHost: test\r\nUser-Agent: probe\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Key: " +
		base64.StdEncoding.EncodeToString(key) + "\r\nSec-WebSocket-Version: 13\r\n\r\n"
	if _, err := c.Write([]byte(req)); err != nil {
		t.Fatal(err)
	}
	br := bufio.NewReader(c)
	status, err := br.ReadString('\n')
	if err != nil || !strings.Contains(status, "101") {
		t.Fatalf("expected 101, got %q err=%v", status, err)
	}
	for {
		line, err := br.ReadString('\n')
		if err != nil {
			t.Fatal(err)
		}
		if line == "\r\n" {
			break
		}
	}
	return &wsClient{c: c}
}

func (w *wsClient) send(payload []byte) {
	var mask [4]byte
	rand.Read(mask[:])
	hdr := []byte{0x81}
	n := len(payload)
	switch {
	case n < 126:
		hdr = append(hdr, byte(0x80|n))
	case n < 65536:
		hdr = append(hdr, 0x80|126, byte(n>>8), byte(n))
	default:
		hdr = append(hdr, 0x80|127)
		var ext [8]byte
		binary.BigEndian.PutUint64(ext[:], uint64(n))
		hdr = append(hdr, ext[:]...)
	}
	masked := make([]byte, len(payload))
	for i, b := range payload {
		masked[i] = b ^ mask[i%4]
	}
	w.c.Write(hdr)
	w.c.Write(mask[:])
	w.c.Write(masked)
}

func (w *wsClient) recv() []byte {
	var hdr [2]byte
	if _, err := wsReadFull(w.c, hdr[:]); err != nil {
		return nil
	}
	n := int64(hdr[1] & 0x7f)
	switch n {
	case 126:
		var ext [2]byte
		wsReadFull(w.c, ext[:])
		n = int64(binary.BigEndian.Uint16(ext[:]))
	case 127:
		var ext [8]byte
		wsReadFull(w.c, ext[:])
		n = int64(binary.BigEndian.Uint64(ext[:]))
	}
	buf := make([]byte, n)
	wsReadFull(w.c, buf)
	return buf
}

// recvTimeout reads one frame with a bounded wait (nil on timeout/close).
func (w *wsClient) recvTimeout(d time.Duration) []byte {
	w.c.SetReadDeadline(time.Now().Add(d))
	defer w.c.SetReadDeadline(time.Time{})
	return w.recv()
}

func wsReadFull(c net.Conn, b []byte) (int, error) {
	total := 0
	for total < len(b) {
		n, err := c.Read(b[total:])
		if err != nil {
			return total, err
		}
		total += n
	}
	return total, nil
}

func (w *wsClient) close() { w.c.Close() }

func startWSServer(t *testing.T) (string, func()) {
	t.Helper()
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
	return ln.Addr().String(), func() { ln.Close() }
}

func TestWSCommands(t *testing.T) {
	addr, stop := startWSServer(t)
	defer stop()

	w := dialWS(t, addr)
	defer w.close()

	w.send([]byte("HI\n"))
	if got := w.recv(); !bytes.HasPrefix(got, []byte("HELLO ")) {
		t.Fatalf("WS HI: %q", got)
	}
	w.send([]byte("GETIP\n"))
	if got := w.recv(); !bytes.HasPrefix(got, []byte("YOURIP ")) {
		t.Fatalf("WS GETIP: %q", got)
	}

	// one command per frame: extra lines discarded
	w.send([]byte("HI\nGETIP\n"))
	if got := w.recv(); !bytes.HasPrefix(got, []byte("HELLO ")) {
		t.Fatalf("WS one-command-per-frame: %q", got)
	}

	// bare frame without newline is a complete command
	w.send([]byte("UPTIME"))
	if got := w.recv(); !bytes.HasPrefix(got, []byte("UPTIME ")) {
		t.Fatalf("WS bare frame UPTIME: %q", got)
	}

	// QUIT over WS: ERROR reply, session stays open
	w.send([]byte("QUIT\n"))
	if got := w.recv(); string(got) != "ERROR\n" {
		t.Fatalf("WS QUIT: %q", got)
	}
	w.send([]byte("UPTIME\n"))
	if got := w.recv(); !bytes.HasPrefix(got, []byte("UPTIME ")) {
		t.Fatalf("WS after QUIT still served: %q", got)
	}
}

func TestWSOversizedFrameRST(t *testing.T) {
	addr, stop := startWSServer(t)
	defer stop()

	w := dialWS(t, addr)
	defer w.close()
	w.c.SetDeadline(time.Now().Add(5 * time.Second))

	big := bytes.Repeat([]byte("x"), 5*1024*1024+1)
	w.send(big)
	// the server must reset: next read errors (or returns EOF immediately)
	w.c.SetReadDeadline(time.Now().Add(2 * time.Second))
	buf := make([]byte, 64)
	n, err := w.c.Read(buf)
	if err == nil && n > 0 && buf[0] != 0 {
		t.Fatalf("oversized frame must RST, got data %q", buf[:n])
	}
	// either RST (read error) or immediate EOF is acceptable evidence of reset
	t.Logf("oversized frame result: n=%d err=%v", n, err)
}
