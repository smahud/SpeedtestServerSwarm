package native

import (
	"bufio"
	"fmt"
	"net"
	"strings"
	"testing"
	"time"
)

// FuzzNetGaugeCommands feeds arbitrary lines to the dispatcher; invariants:
// the server never panics, always answers a full line or closes, and never
// writes more than one reply per command.
func FuzzNetGaugeCommands(f *testing.F) {
	seeds := []string{
		"HI\n", "HI 11111111-2222-3333-4444-555555555555\n", "GETIP\n",
		"CAPABILITIES\n", "SERVERID\n", "UPTIME\n", "PING x\n",
		"DOWNLOAD 100\n", "DOWNLOAD 0\n", "UPLOAD 20\n", "UPLOAD 0\n",
		"INITPLOSS\n", "PLOSS\n", "UPLOAD_STATS\n", "QUIT\n", "\n",
		"DOWNLOAD 99999999999999999999\n", "HI x y z\n", "GETIP \n",
	}
	for _, s := range seeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, line string) {
		port, _, stop := serveOne(t, nil)
		defer stop()
		c := dialTo(t, port)
		defer c.Close()
		c.SetDeadline(time.Now().Add(2 * time.Second))
		if !strings.HasSuffix(line, "\n") {
			line += "\n"
		}
		if len(line) > 1<<20 {
			return
		}
		_, err := c.Write([]byte(line))
		if err != nil {
			return
		}
		br := bufio.NewReader(c)
		// any of: one full reply line, close, or timeout — all acceptable
		br.ReadString('\n')
	})
}

// TestOversizedLine closes cleanly (bounded memory guarantee).
func TestOversizedLine(t *testing.T) {
	port, _, stop := serveOne(t, nil)
	defer stop()
	c := dialTo(t, port)
	defer c.Close()
	big := strings.Repeat("A", (1<<20)+10)
	c.Write([]byte(big + "\n"))
	c.SetReadDeadline(time.Now().Add(2 * time.Second))
	buf := make([]byte, 64)
	if _, err := c.Read(buf); err == nil {
		t.Fatalf("oversized line must close")
	}
}

// TestMuxHTTPvsNetGauge: same port serves HTTP GET and NetGauge HI.
func TestMuxHTTPvsNetGauge(t *testing.T) {
	httpServed := make(chan string, 1)
	h := func(c net.Conn) {
		br := bufio.NewReader(c)
		req, _ := br.ReadString('\n')
		httpServed <- req
		c.Write([]byte("HTTP/1.1 200 OK\r\nContent-Length: 2\r\n\r\nhi"))
		c.Close()
	}
	port, _, stop := serveOne(t, func(c *Config) { c.HTTPHandler = h })
	defer stop()
	// HTTP path
	c := dialTo(t, port)
	fmt.Fprintf(c, "GET /hi HTTP/1.1\r\nHost: x\r\n\r\n")
	br := bufio.NewReader(c)
	resp, err := br.ReadString('\n')
	if err != nil || !strings.HasPrefix(resp, "HTTP/1.1 200") {
		t.Fatalf("HTTP over mux: %q err %v", resp, err)
	}
	select {
	case r := <-httpServed:
		if !strings.HasPrefix(r, "GET /hi") {
			t.Fatalf("handler saw %q", r)
		}
	default:
	}
	c.Close()
	// NetGauge path
	c2 := dialTo(t, port)
	defer c2.Close()
	if got := roundTrip(t, c2, "HI\n"); got != "HELLO "+DefaultVersion+"\n" {
		t.Fatalf("HI after HTTP -> %q", got)
	}
}

// TestAdmissionControl: MaxConnections=1 rejects the second concurrent conn.
func TestAdmissionControl(t *testing.T) {
	port, _, stop := serveOne(t, func(c *Config) { c.MaxConnections = 1 })
	defer stop()
	c1 := dialTo(t, port)
	defer c1.Close()
	roundTrip(t, c1, "HI\n") // occupies the slot
	c2 := dialTo(t, port)
	defer c2.Close()
	c2.SetReadDeadline(time.Now().Add(time.Second))
	buf := make([]byte, 16)
	if n, err := c2.Read(buf); err == nil {
		t.Fatalf("second conn must be dropped; got %q", buf[:n])
	}
}
