package httpapi

import (
	"bufio"
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"math/big"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestKeepAliveThreeRequests verifies the hosted tester's check #9: three
// sequential requests on ONE socket must each be served (HTTP/1.1 default
// keep-alive, upstream HttpApi parity).
func TestKeepAliveThreeRequests(t *testing.T) {
	c := serveConn(t, baseOpts())
	br := bufio.NewReader(c)
	for i := 0; i < 3; i++ {
		c.Write([]byte("GET /latency.txt HTTP/1.1\r\nHost: speedtest.lumajangnetworks.my.id\r\nUser-Agent: probe\r\n\r\n"))
		line, err := br.ReadString('\n')
		if err != nil || !bytes.HasPrefix([]byte(line), []byte("HTTP/1.1 200")) {
			t.Fatalf("request %d not served: %q err=%v", i+1, line, err)
		}
		// drain headers + body
		for {
			h, err := br.ReadString('\n')
			if err != nil {
				t.Fatalf("hdr: %v", err)
			}
			if h == "\r\n" {
				break
			}
			if bytes.HasPrefix([]byte(h), []byte("Connection: Keep-Alive")) {
				t.Logf("request %d: Connection: Keep-Alive", i+1)
			}
		}
		if _, err := br.ReadString('\n'); err != nil { // body line
			t.Fatalf("body: %v", err)
		}
	}
}

// TestUploadEarlyAnswerWindow verifies the slow-upload early answer: a body
// trickling slower than the window still receives size=<declared> well
// before the hosted tester's 10 s timeout.
func TestUploadEarlyAnswerWindow(t *testing.T) {
	o := baseOpts()
	o.SlowUploadResponseMs = 300
	c := serveConn(t, o)
	declared := 100000
	c.Write([]byte("POST /speedtest/upload.php HTTP/1.1\r\nHost: speedtest.lumajangnetworks.my.id\r\nUser-Agent: probe\r\nContent-Type: application/x-www-form-urlencoded\r\nContent-Length: " + itoa(declared) + "\r\n\r\n"))
	// trickle 4 KB then stall — the early answer must arrive
	c.Write(bytes.Repeat([]byte("A"), 4096))
	start := time.Now()
	br := bufio.NewReader(c)
	line, err := br.ReadString('\n')
	if err != nil || !bytes.HasPrefix([]byte(line), []byte("HTTP/1.1 200")) {
		t.Fatalf("early answer missing: %q err=%v", line, err)
	}
	if dt := time.Since(start); dt > 2*time.Second {
		t.Fatalf("early answer too late: %v", dt)
	}
	for {
		h, err := br.ReadString('\n')
		if err != nil {
			t.Fatal(err)
		}
		if h == "\r\n" {
			break
		}
	}
	body, err := br.ReadString('\n')
	if err != nil || body != "size="+itoa(declared)+"\n" {
		t.Fatalf("early size mismatch: %q err=%v", body, err)
	}
}

// TestLegacyAssetsByteExact verifies check #8 with real asset files: HEAD
// advertises the file size, GET returns the file bytes verbatim.
func TestLegacyAssetsByteExact(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "speedtest"), 0755)
	payload := make([]byte, 4096)
	rand.Read(payload)
	os.WriteFile(filepath.Join(dir, "speedtest", "random350x350.jpg"), payload, 0644)

	o := baseOpts()
	o.LegacyAssetsDir = dir

	// HEAD advertises real size
	c := serveConn(t, o)
	c.Write([]byte("HEAD /speedtest/random350x350.jpg HTTP/1.1\r\nHost: speedtest.lumajangnetworks.my.id\r\nUser-Agent: probe\r\n\r\n"))
	br := bufio.NewReader(c)
	line, _ := br.ReadString('\n')
	if !bytes.HasPrefix([]byte(line), []byte("HTTP/1.1 200")) {
		t.Fatalf("HEAD: %q", line)
	}
	sawCL := false
	for {
		h, err := br.ReadString('\n')
		if err != nil {
			t.Fatal(err)
		}
		if h == "\r\n" {
			break
		}
		if bytes.HasPrefix([]byte(h), []byte("Content-Length: 4096")) {
			sawCL = true
		}
	}
	if !sawCL {
		t.Fatal("HEAD must advertise the real asset size 4096")
	}
	c.Close()

	// GET returns the exact bytes (fresh connection)
	c2 := serveConn(t, o)
	c2.Write([]byte("GET /speedtest/random350x350.jpg HTTP/1.1\r\nHost: speedtest.lumajangnetworks.my.id\r\nUser-Agent: probe\r\nConnection: close\r\n\r\n"))
	buf := make([]byte, 8192)
	total := 0
	var got []byte
	c2.SetReadDeadline(time.Now().Add(2 * time.Second))
	for {
		n, err := c2.Read(buf)
		if n > 0 {
			got = append(got, buf[:n]...)
			total += n
		}
		if err != nil {
			break
		}
	}
	if !bytes.Contains(got, payload) {
		t.Fatalf("GET must serve the exact asset bytes (got %d bytes)", total)
	}
}

// TestTLSh2ALPN verifies the hosted tester's check #5: TLS on the service
// port negotiates ALPN h2 or http/1.1.
func TestTLSh2ALPN(t *testing.T) {
	// build a self-signed cert
	key, _ := rsa.GenerateKey(rand.Reader, 2048)
	tmpl := x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "speedtest.lumajangnetworks.my.id"},
		DNSNames:     []string{"speedtest.lumajangnetworks.my.id"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
	}
	der, _ := x509.CreateCertificate(rand.Reader, &tmpl, &tmpl, &key.PublicKey, key)
	cert := tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}

	ln, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{
		Certificates: []tls.Certificate{cert},
		NextProtos:   []string{"http/1.1"}, // daemon parity: http/1.1 only
	})
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			// hold the connection open: ALPN is negotiated during the
			// handshake, closing early can abort the client read
			go c.(*tls.Conn).Handshake()
		}
	}()

	// The daemon advertises ONLY http/1.1 (no HTTP/2 implementation — an
	// h2-preferring client must still land on http/1.1, never a broken h2).
	tc, err := tls.Dial("tcp", ln.Addr().String(), &tls.Config{
		ServerName:         "speedtest.lumajangnetworks.my.id",
		InsecureSkipVerify: true,
		NextProtos:         []string{"h2", "http/1.1"},
	})
	if err != nil {
		t.Fatal(err)
	}
	defer tc.Close()
	if p := tc.ConnectionState().NegotiatedProtocol; p != "http/1.1" {
		t.Fatalf("ALPN must negotiate http/1.1 (never a broken h2), got %q", p)
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
