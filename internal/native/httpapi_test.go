package native

import (
	"bufio"
	"fmt"
	"net"
	"net/http"
	"strings"
	"testing"
)

// HTTP parity surface on the SAME port as NetGauge (via the multiplexer).
func TestHTTPParitySurface(t *testing.T) {
	h := func(c net.Conn) {
		br := bufio.NewReader(c)
		req, err := http.ReadRequest(br)
		if err != nil {
			c.Close()
			return
		}
		if req.Host == "" {
			c.Write([]byte("HTTP/1.1 500 Internal Server Error\r\nConnection: Close\r\n\r\n"))
			c.Close()
			return
		}
		switch req.URL.Path {
		case "/hi":
			c.Write([]byte("HTTP/1.1 200 OK\r\nContent-Type: text/plain; charset=UTF-8\r\nContent-Length: " + fmt.Sprint(len("hello "+DefaultVersion+"\n")) + "\r\n\r\nhello " + DefaultVersion + "\n"))
		case "/latency.txt":
			c.Write([]byte("HTTP/1.1 200 OK\r\nContent-Type: text/plain; charset=UTF-8\r\nContent-Length: 10\r\n\r\ntest=test\n"))
		default:
			c.Write([]byte("HTTP/1.1 404 Not Found\r\nConnection: Close\r\n\r\n"))
		}
		c.Close()
	}
	port, _, stop := serveOne(t, func(c *Config) { c.HTTPHandler = h })
	defer stop()

	get := func(path string) (status string, body string) {
		c := dialTo(t, port)
		defer c.Close()
		fmt.Fprintf(c, "GET %s HTTP/1.1\r\nHost: h\r\n\r\n", path)
		br := bufio.NewReader(c)
		line, _ := br.ReadString('\n')
		body, _ = br.ReadString(0)
		return strings.TrimSpace(line), body
	}
	if st, _ := get("/hi"); !strings.HasPrefix(st, "HTTP/1.1 200") {
		t.Fatalf("/hi -> %q", st)
	}
	if st, _ := get("/latency.txt"); !strings.HasPrefix(st, "HTTP/1.1 200") {
		t.Fatalf("/latency.txt -> %q", st)
	}
	if st, _ := get("/nope"); !strings.HasPrefix(st, "HTTP/1.1 404") {
		t.Fatalf("/nope -> %q", st)
	}
}

// Missing Host header -> minimal 500 (upstream parity)
func TestHTTPMissingHost(t *testing.T) {
	h := func(c net.Conn) {
		br := bufio.NewReader(c)
		req, err := http.ReadRequest(br)
		if err != nil || req.Host == "" {
			c.Write([]byte("HTTP/1.1 500 Internal Server Error\r\nConnection: Close\r\n\r\n"))
			c.Close()
			return
		}
		c.Close()
	}
	port, _, stop := serveOne(t, func(c *Config) { c.HTTPHandler = h })
	defer stop()
	c := dialTo(t, port)
	defer c.Close()
	fmt.Fprintf(c, "GET / HTTP/1.0\r\n\r\n") // HTTP/1.0, no Host
	br := bufio.NewReader(c)
	line, _ := br.ReadString('\n')
	if !strings.HasPrefix(line, "HTTP/1.1 500") {
		t.Fatalf("missing Host -> %q", line)
	}
}
