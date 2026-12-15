package native

// V24 regression (2026-12-15, U-14 official web-client campaign): the real
// speedtest.net web client (speedtestJsEngine 3.1.3) was driven against a
// live v1.6.0-beta.2 node and FAILED in the latency stage — the engine's
// exact opening packet sequence over WSS is
//
//      HI <guid> -> GETIP -> CAPABILITIES -> "PING " (BARE, one trailing
//      space, NO argument) -> 5x "PING <ms>"
//
// and the daemon answered ERROR to the bare "PING " (the pre-V24 parser
// required a non-empty Fields argument). The pinned reference OoklaServer
// 2.11.5.2 (sha256 f19e5ed2…, run in an isolated lab) answers
// "PONG <epoch-ms>" — proven for "PING ", "PING  ", "PING 123" and the
// WS-glued "PING 123\n", while the SPACELESS "PING" and the tab-separated
// "PING\t123" answer ERROR (the official parser splits on SPACE ONLY).
// The same lab also proved the official DROPS a WS upgrade handshake that
// carries NO User-Agent header (no 101 — the socket closes), while a
// present-but-empty value is accepted.
//
// These tests lock all of that in.

import (
	"bufio"
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"net"
	"strings"
	"testing"
	"time"
)

// TestV24WebClientOpeningPingSequence replicates the exact web-client
// latency-stage message order and requires a full PONG round trip for the
// BARE opening "PING " — the precise failure that broke the real client.
func TestV24WebClientOpeningPingSequence(t *testing.T) {
	addr, stop := startWSServer(t)
	defer stop()

	w := dialWS(t, addr)
	defer w.close()

	w.send([]byte("HI 6f1f4a33-1111-2222-3333-444455556666"))
	if got := w.recv(); !bytes.HasPrefix(got, []byte("HELLO ")) {
		t.Fatalf("HI: %q", got)
	}
	w.send([]byte("GETIP"))
	if got := w.recv(); !bytes.HasPrefix(got, []byte("YOURIP ")) {
		t.Fatalf("GETIP: %q", got)
	}
	w.send([]byte("CAPABILITIES"))
	if got := w.recv(); !bytes.HasPrefix(got, []byte("CAPABILITIES ")) {
		t.Fatalf("CAPABILITIES: %q", got)
	}
	// THE U-14 regression: the bare opening ping (one trailing space).
	w.send([]byte("PING "))
	if got := w.recv(); !bytes.HasPrefix(got, []byte("PONG ")) {
		t.Fatalf("web client opening \"PING \" must answer PONG (official 2.11.5.2 parity); got %q", got)
	}
	for i := 0; i < 4; i++ {
		w.send([]byte("PING 123"))
		if got := w.recv(); !bytes.HasPrefix(got, []byte("PONG ")) {
			t.Fatalf("PING 123 #%d: %q", i, got)
		}
	}
}

// TestV24PingspaceSemantics locks the official SPACE-ONLY parsing table on
// the TCP NetGauge lane.
func TestV24PingSpaceSemanticsTCP(t *testing.T) {
	addr, stop := startWSServer(t)
	defer stop()

	c, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(5 * time.Second))
	br := bufio.NewReader(c)

	probe := func(line string) string {
		c.Write([]byte(line + "\n"))
		reply, err := br.ReadString('\n')
		if err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		return reply
	}

	if got := probe("HI"); !strings.HasPrefix(got, "HELLO ") {
		t.Fatalf("HI: %q", got)
	}
	cases := []struct {
		line string
		want string
	}{
		{"PING", "ERROR\n"},      // spaceless: ERROR (official parity)
		{"PING ", "PONG "},       // BARE argument: PONG — the web client's opening packet
		{"PING  ", "PONG "},      // extra spaces: PONG
		{"PING 123", "PONG "},    // value: PONG
		{"PING\t123", "ERROR\n"}, // TAB is NOT a separator (official: ERROR)
		{"PING 1 2", "PONG "},    // extra args after a space: PONG
		{"PING \t", "PONG "},     // space first, then tab: PONG
	}
	for _, tc := range cases {
		if got := probe(tc.line); !strings.HasPrefix(got, tc.want) {
			t.Fatalf("%q: want prefix %q got %q", tc.line, tc.want, got)
		}
	}
}

// TestV24WSUpgradeRequiresUserAgent proves the official handshake gate: a
// WS upgrade WITHOUT a User-Agent header is dropped (no 101 response, the
// socket closes); a present-but-EMPTY value is accepted.
func TestV24WSUpgradeRequiresUserAgent(t *testing.T) {
	addr, stop := startWSServer(t)
	defer stop()

	dial := func(extraHeader string) (string, error) {
		c, err := net.Dial("tcp", addr)
		if err != nil {
			return "", err
		}
		defer c.Close()
		c.SetDeadline(time.Now().Add(3 * time.Second))
		key := make([]byte, 16)
		rand.Read(key)
		req := "GET /ws HTTP/1.1\r\nHost: test\r\n" + extraHeader +
			"Upgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Key: " +
			base64.StdEncoding.EncodeToString(key) + "\r\nSec-WebSocket-Version: 13\r\n\r\n"
		if _, err := c.Write([]byte(req)); err != nil {
			return "", err
		}
		br := bufio.NewReader(c)
		c.SetReadDeadline(time.Now().Add(2 * time.Second))
		line, err := br.ReadString('\n')
		return line, err
	}

	// absent User-Agent: the connection is dropped with NO 101
	line, err := dial("")
	if err == nil && strings.Contains(line, "101") {
		t.Fatalf("WS upgrade WITHOUT User-Agent must be dropped (official parity); got %q", line)
	}

	// present-but-empty User-Agent: accepted (101)
	line, err = dial("User-Agent: \r\n")
	if err != nil || !strings.Contains(line, "101") {
		t.Fatalf("WS upgrade with present-but-empty User-Agent must be accepted; got %q err=%v", line, err)
	}
}
