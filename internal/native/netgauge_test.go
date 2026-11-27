package native

import (
	"bufio"
	"fmt"
	"net"
	"strconv"
	"testing"
	"time"
)

var _ = fmt.Sprintf

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

func readFull(br *bufio.Reader, buf []byte) (int, error) {
	total := 0
	for total < len(buf) {
		n, err := br.Read(buf[total:])
		total += n
		if err != nil {
			return total, err
		}
	}
	return total, nil
}

// serveOne starts a server on an ephemeral port using a custom config.
func serveOne(t *testing.T, mutate func(*Config)) (int, *Server, func()) {
	t.Helper()
	cfg := Config{}
	if mutate != nil {
		mutate(&cfg)
	}
	s, err := NewServer(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.initUUID(); err != nil {
		t.Fatal(err)
	}
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	s.listeners = append(s.listeners, ln)
	s.wg.Add(1)
	go s.acceptLoop(ln)
	return port, s, func() { ln.Close() }
}

func dialTo(t *testing.T, port int) net.Conn {
	t.Helper()
	c, err := net.Dial("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func roundTrip(t *testing.T, c net.Conn, send string) string {
	t.Helper()
	if _, err := c.Write([]byte(send)); err != nil {
		t.Fatalf("write %q: %v", send, err)
	}
	br := bufio.NewReader(c)
	line, err := br.ReadString('\n')
	if err != nil {
		t.Fatalf("read after %q: %v", send, err)
	}
	return line
}

func TestHIHelloLine(t *testing.T) {
	port, _, stop := serveOne(t, nil)
	defer stop()
	c := dialTo(t, port)
	defer c.Close()
	if got := roundTrip(t, c, "HI\n"); got != "HELLO "+DefaultVersion+"\n" {
		t.Fatalf("HI -> %q", got)
	}
}

func TestHIBadArgNoStrike(t *testing.T) {
	port, _, stop := serveOne(t, nil)
	defer stop()
	c := dialTo(t, port)
	defer c.Close()
	if got := roundTrip(t, c, "HI not-a-uuid\n"); got != "ERROR\n" {
		t.Fatalf("HI bad -> %q", got)
	}
	// HI-bad-arg must NOT count as a strike: still responsive after.
	if got := roundTrip(t, c, "CAPABILITIES\n"); got != "CAPABILITIES SERVER_HOST_AUTH UPLOAD_STATS\n" {
		t.Fatalf("after HI bad: %q", got)
	}
}

func TestThreeStrikes(t *testing.T) {
	port, _, stop := serveOne(t, nil)
	defer stop()
	c := dialTo(t, port)
	defer c.Close()
	roundTrip(t, c, "BOGUS1\n") // strike 1
	roundTrip(t, c, "BOGUS2\n") // strike 2
	roundTrip(t, c, "BOGUS3\n") // strike 3 -> close
	// connection must be closed by server after the third ERROR
	c.SetReadDeadline(time.Now().Add(time.Second))
	buf := make([]byte, 16)
	if _, err := c.Read(buf); err == nil {
		t.Fatalf("expected close after 3 strikes")
	}
}

func TestGetIPStrict(t *testing.T) {
	port, _, stop := serveOne(t, nil)
	defer stop()
	c := dialTo(t, port)
	defer c.Close()
	if got := roundTrip(t, c, "GETIP\n"); got != "YOURIP 127.0.0.1\n" {
		t.Fatalf("GETIP -> %q", got)
	}
}

func TestGetIPTrailingMute(t *testing.T) {
	port, _, stop := serveOne(t, nil)
	defer stop()
	c := dialTo(t, port)
	defer c.Close()
	if _, err := c.Write([]byte("GETIP extra\n")); err != nil {
		t.Fatal(err)
	}
	c.SetReadDeadline(time.Now().Add(300 * time.Millisecond))
	buf := make([]byte, 32)
	if n, err := c.Read(buf); err == nil {
		t.Fatalf("GETIP extra must mute; got %q", buf[:n])
	}
}

func TestDownloadSizes(t *testing.T) {
	port, _, stop := serveOne(t, nil)
	defer stop()
	for _, n := range []int64{0, 1, 5, 9, 10, 1000} {
		c := dialTo(t, port)
		br := bufio.NewReader(c)
		fmt.Fprintf(c, "DOWNLOAD %d\n", n)
		want := make([]byte, n)
		switch {
		case n == 0:
			b, err := br.ReadByte()
			if err != nil || b != '\n' {
				t.Fatalf("n=0: got %v err %v", b, err)
			}
		default:
			if _, err := readFull(br, want); err != nil {
				t.Fatalf("n=%d: %v", n, err)
			}
			if want[n-1] != '\n' {
				t.Fatalf("n=%d: last byte %q", n, want[n-1])
			}
			prefix := "DOWNLOAD "
			plen := int64(len(prefix))
			if plen > n-1 {
				plen = n - 1
			}
			for i := int64(0); i < plen; i++ {
				if want[i] != prefix[i] {
					t.Fatalf("n=%d prefix[%d]=%q", n, i, want[i])
				}
			}
		}
		c.Close()
	}
}

func TestUploadOKAndError(t *testing.T) {
	port, _, stop := serveOne(t, nil)
	defer stop()
	c := dialTo(t, port)
	defer c.Close()
	fmt.Fprintf(c, "UPLOAD 20\n")
	c.Write([]byte("0123456789"))
	br := bufio.NewReader(c)
	line, err := br.ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	if line[:3] != "OK " {
		t.Fatalf("UPLOAD 20 -> %q", line)
	}
	if got := roundTrip(t, c, "UPLOAD 0\n"); got != "ERROR\n" {
		t.Fatalf("UPLOAD 0 -> %q", got)
	}
}

func TestQuitCloses(t *testing.T) {
	port, _, stop := serveOne(t, nil)
	defer stop()
	c := dialTo(t, port)
	defer c.Close()
	fmt.Fprintf(c, "QUIT\n")
	c.SetReadDeadline(time.Now().Add(time.Second))
	buf := make([]byte, 16)
	if _, err := c.Read(buf); err == nil {
		t.Fatalf("QUIT must close")
	}
}

func TestBinaryHelloIsError(t *testing.T) {
	port, _, stop := serveOne(t, nil)
	defer stop()
	c := dialTo(t, port)
	defer c.Close()
	c.Write([]byte{0x00, 0x01, 0x02, '\n'})
	br := bufio.NewReader(c)
	line, err := br.ReadString('\n')
	if err != nil {
		t.Fatal(err)
	}
	if line != "ERROR\n" {
		t.Fatalf("binary -> %q", line)
	}
}

func TestCRStrip(t *testing.T) {
	port, _, stop := serveOne(t, nil)
	defer stop()
	c := dialTo(t, port)
	defer c.Close()
	if got := roundTrip(t, c, "HI\r\n"); got != "HELLO "+DefaultVersion+"\n" {
		t.Fatalf("HI\\r\\n -> %q", got)
	}
}

func udpPair(t *testing.T) (*net.UDPConn, *net.UDPConn) {
	t.Helper()
	a, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	b, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	return a.(*net.UDPConn), b.(*net.UDPConn)
}

func TestUDPLossRecvVerbatim(t *testing.T) {
	// upstream-verified: "LOSS 111 7 <uuid> 222\n" -> "RECV 7 222 [1 7 0]\n"
	s, err := NewServer(Config{})
	if err != nil {
		t.Fatal(err)
	}
	uuid := "ABCDEF12-3456-7890-ABCD-EF1234567890"
	// register the session from the client address first
	s.registerSession(uuid, &net.UDPAddr{IP: net.ParseIP("127.0.0.1"), Port: 5555})
	c, cl := udpPair(t)
	defer c.Close()
	defer cl.Close()
	go s.ServeUDP(c)
	msg := []byte("LOSS 111 7 " + uuid + " 222\n")
	if _, err := cl.WriteToUDP(msg, c.LocalAddr().(*net.UDPAddr)); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 128)
	n, err := c2read(cl, buf)
	if err != nil {
		t.Fatal(err)
	}
	got := string(buf[:n])
	if got != "RECV 7 222 [1 7 0]\n" {
		t.Fatalf("got %q", got)
	}
}

func c2read(c *net.UDPConn, buf []byte) (int, error) {
	c.SetReadDeadline(time.Now().Add(2 * time.Second))
	n, _, err := c.ReadFromUDP(buf)
	return n, err
}

func TestUDPFourFieldsNoReply(t *testing.T) {
	s, _ := NewServer(Config{})
	uuid := "ABCDEF12-3456-7890-ABCD-EF1234567890"
	s.registerSession(uuid, &net.UDPAddr{IP: net.ParseIP("127.0.0.1"), Port: 5555})
	c, cl := udpPair(t)
	defer c.Close()
	defer cl.Close()
	go s.ServeUDP(c)
	msg := []byte("LOSS 111 7 " + uuid + "\n")
	cl.WriteToUDP(msg, c.LocalAddr().(*net.UDPAddr))
	cl.SetReadDeadline(time.Now().Add(300 * time.Millisecond))
	buf := make([]byte, 64)
	if n, _, err := cl.ReadFromUDP(buf); err == nil {
		t.Fatalf("4-field LOSS must not reply; got %q", buf[:n])
	}
}
