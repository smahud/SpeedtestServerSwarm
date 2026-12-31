package native

import (
	"crypto/tls"
	"io"
	"net"
	"testing"
	"time"
)

// Config.TLSNextProto hands a connection over by negotiated ALPN protocol.
// The point of the test is the OTHER clients: whoever does not offer ALPN
// (the official CLI's NetGauge-in-TLS among them) must stay on the native
// lane even on a server that has a handler installed.
func TestTLSNextProtoLeavesOtherClientsAlone(t *testing.T) {
	cert := selfSignedCert(t, []string{"speedtest.test"})
	s, err := NewServer(Config{
		Ports:   []int{8080},
		TLSCert: &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12, NextProtos: []string{"h2", "http/1.1"}},
		TLSNextProto: map[string]func(*tls.Conn){"h2": func(c *tls.Conn) {
			io.WriteString(c, "handler")
			c.Close()
		}},
	})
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

	dial := func(protos []string) *tls.Conn {
		t.Helper()
		c, err := tls.Dial("tcp", ln.Addr().String(), &tls.Config{ServerName: "speedtest.test", InsecureSkipVerify: true, NextProtos: protos})
		if err != nil {
			t.Fatal(err)
		}
		c.SetDeadline(time.Now().Add(5 * time.Second))
		return c
	}

	c := dial([]string{"h2"})
	if b, _ := io.ReadAll(c); string(b) != "handler" {
		t.Fatalf("an h2 connection must reach the handler, got %q", b)
	}
	for name, protos := range map[string][]string{"no ALPN offered": nil, "http/1.1 only": {"http/1.1"}} {
		c := dial(protos)
		io.WriteString(c, "HI\n")
		b := make([]byte, 6)
		if _, err := io.ReadFull(c, b); err != nil || string(b) != "HELLO " {
			t.Fatalf("%s: native lane must answer HELLO, got %q (%v)", name, b, err)
		}
		c.Close()
	}
}
