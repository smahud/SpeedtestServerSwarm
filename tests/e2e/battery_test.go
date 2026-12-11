package e2e

// Battery E2E: simulates the official CLI's plaintext-fallback flow against
// a full daemon (ports from OoklaServer.properties): handshake (HI/GETIP/
// CAPABILITIES/SERVERID/UPTIME), latency (PING), DOWNLOAD (byte-exact count),
// UPLOAD (inclusive-length accounting), three-strikes, UDP loss (init +
// loaded-latency + PLOSS), and the HTTP surface (/, /hi, /latency.txt,
// crossdomain.xml, random image, upload.php) — all over the SAME port,
// verifying the multiplexer parity end-to-end.

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Ports honor the binding port policy: 8080 mandatory (tested here with
// the full official default list 5060,8080 to mirror production).

func netGaugeCmd(t *testing.T, addr, cmd string) string {
	t.Helper()
	c, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatalf("dial %s: %v", addr, err)
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(5 * time.Second))
	if _, err := c.Write([]byte(cmd + "\n")); err != nil {
		t.Fatal(err)
	}
	br := bufio.NewReader(c)
	line, err := br.ReadString('\n')
	if err != nil {
		t.Fatalf("read reply for %q: %v", cmd, err)
	}
	return strings.TrimRight(line, "\n")
}

func TestBatteryOfficialFlow(t *testing.T) {
	// build the daemon binary first (harness-built, PATH-resolved toolchain)
	bin := daemonBin(t)
	dir := t.TempDir()
	props := filepath.Join(dir, "OoklaServer.properties")
	os.WriteFile(props, []byte(
		"OoklaServer.tcpPorts = 5060,8080\nOoklaServer.udpPorts = 5060,8080\nOoklaServer.httpPorts = 8080\nOoklaServer.allowedDomains = *.speedtest.net, *.ookla.com\n"), 0644)
	cmd := exec.Command(bin, "-config", props, "-state", dir)
	cmd.Dir = dir
	var logBuf strings.Builder
	cmd.Stdout = &logBuf
	cmd.Stderr = &logBuf
	if err := cmd.Start(); err != nil {
		t.Fatalf("start: %v", err)
	}
	stop := func() { cmd.Process.Kill(); cmd.Wait() }
	defer stop()
	addr := "127.0.0.1:8080"
	// Bounded readiness wait (flake fix; CI run 48838245985): with no custom
	// TLS pair configured the daemon generates a self-signed certificate at
	// startup — wall-clock unbounded keygen a fixed 400ms sleep cannot cover.
	// Dial-retry until the listener answers, then let the handshake checks
	// below verify the protocol surface.
	readyDeadline := time.Now().Add(20 * time.Second)
	for {
		c, err := net.DialTimeout("tcp", addr, time.Second)
		if err == nil {
			c.Close()
			break
		}
		if time.Now().After(readyDeadline) {
			t.Fatalf("daemon not ready on %s within 20s; daemon log:\n%s", addr, logBuf.String())
		}
		time.Sleep(100 * time.Millisecond)
	}

	// --- 1) handshake parity ---
	if r := netGaugeCmd(t, addr, "HI"); !strings.HasPrefix(r, "HELLO 2.11 (2.11.5) 2026-06-04") {
		t.Fatalf("HI: %q", r)
	}
	if r := netGaugeCmd(t, addr, "GETIP"); !strings.HasPrefix(r, "YOURIP 127.0.0.1") {
		t.Fatalf("GETIP: %q", r)
	}
	if r := netGaugeCmd(t, addr, "CAPABILITIES"); r != "CAPABILITIES SERVER_HOST_AUTH UPLOAD_STATS" {
		t.Fatalf("CAPABILITIES: %q", r)
	}
	if r := netGaugeCmd(t, addr, "SERVERID"); !strings.HasPrefix(r, "SERVERID ") || len(r) != len("SERVERID ")+36 {
		t.Fatalf("SERVERID: %q", r)
	}
	if r := netGaugeCmd(t, addr, "UPTIME"); !strings.HasPrefix(r, "UPTIME ") {
		t.Fatalf("UPTIME: %q", r)
	}

	// --- 2) latency: PING carries server epoch-ms ---
	pong := netGaugeCmd(t, addr, "PING 1")
	if !strings.HasPrefix(pong, "PONG ") {
		t.Fatalf("PING: %q", pong)
	}
	ms, err := strconv.ParseInt(strings.TrimPrefix(pong, "PONG "), 10, 64)
	if err != nil || ms < 1700000000000 {
		t.Fatalf("PONG timestamp not server epoch-ms: %q", pong)
	}

	// --- 3) DOWNLOAD byte-exact ---
	c, err := net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	c.SetDeadline(time.Now().Add(10 * time.Second))
	c.Write([]byte("DOWNLOAD 1000000\n"))
	want := 1000000
	got := 0
	buf := make([]byte, 64<<10)
	for got < want {
		n, err := c.Read(buf)
		got += n
		if err != nil && got < want {
			t.Fatalf("download short read after %d bytes: %v", got, err)
		}
		if n == 0 && got < want {
			t.Fatal("download stalled")
		}
	}
	if got != want {
		t.Fatalf("download got %d want %d", got, want)
	}
	c.Close()

	// --- 4) UPLOAD inclusive accounting ---
	c, err = net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	c.SetDeadline(time.Now().Add(10 * time.Second))
	upCmd := "UPLOAD 100000 15000 16\n"
	c.Write([]byte(upCmd))
	payload := 100000 - len(upCmd)
	chunk := strings.Repeat("u", min(4096, payload))
	for sent := 0; sent < payload; {
		k := payload - sent
		if k > len(chunk) {
			k = len(chunk)
		}
		if _, err := c.Write([]byte(chunk[:k])); err != nil {
			t.Fatal(err)
		}
		sent += k
	}
	br := bufio.NewReader(c)
	line, _ := br.ReadString('\n')
	if !strings.HasPrefix(line, "OK 100000 ") {
		t.Fatalf("UPLOAD reply: %q", line)
	}
	c.Close()

	// --- 5) UDP loss: init + loaded-latency + PLOSS ---
	uc, err := net.Dial("udp", addr)
	if err != nil {
		t.Fatal(err)
	}
	uc.SetDeadline(time.Now().Add(3 * time.Second))
	uuid := "AAAABBBB-CCCC-4DDD-EEEE-FFFF00001111"
	uc.Write([]byte(fmt.Sprintf("LOSS 111 7 %s 222\n", uuid)))
	var resp [256]byte
	n, err := uc.Read(resp[:])
	if err != nil {
		t.Fatalf("UDP RECV: %v", err)
	}
	if r := string(resp[:n]); !strings.HasPrefix(r, "RECV 7 222 ") {
		t.Fatalf("UDP RECV reply: %q", r)
	}
	// multi-datagram loss accounting: seq 1..5 all <= maxSeq(7) → dupes
	for i := 1; i <= 5; i++ {
		uc.Write([]byte(fmt.Sprintf("LOSS %d %d %s\n", 100+i, i, uuid)))
		time.Sleep(20 * time.Millisecond) // let the daemon's UDP loop keep up
	}
	if r := netGaugeCmd(t, addr, "PLOSS"); !strings.HasPrefix(r, "PLOSS 6 5 7") {
		t.Fatalf("PLOSS after 6 datagrams (count=6 dupes=5 maxseq=7): %q", r)
	}
	// ascending seq clears dupes only for NEW max
	uc.Write([]byte(fmt.Sprintf("LOSS %d %d %s\n", 200, 8, uuid)))
	time.Sleep(20 * time.Millisecond)
	if r := netGaugeCmd(t, addr, "PLOSS"); !strings.HasPrefix(r, "PLOSS 7 5 8") {
		t.Fatalf("PLOSS ascending: %q", r)
	}

	// --- 6) HTTP surface on the SAME port ---
	httpGet := func(req string) string {
		c, err := net.Dial("tcp", addr)
		if err != nil {
			t.Fatal(err)
		}
		c.SetDeadline(time.Now().Add(3 * time.Second))
		c.Write([]byte(req))
		var sb strings.Builder
		c.SetReadDeadline(time.Now().Add(500 * time.Millisecond))
		for {
			b := make([]byte, 2048)
			n, err := c.Read(b)
			sb.Write(b[:n])
			if err != nil || n == 0 {
				break
			}
			if sb.Len() > 100<<10 {
				break
			}
		}
		c.Close()
		return sb.String()
	}
	hostHdr := "Host: foo.speedtest.net\r\nUser-Agent: OoklaProbe\r\n"
	if r := httpGet("GET / HTTP/1.1\r\n" + hostHdr + "\r\n"); !strings.Contains(r, "It worked!") {
		t.Fatalf("HTTP / : %q", r[:min(100, len(r))])
	}
	if r := httpGet("GET /hi HTTP/1.1\r\n" + hostHdr + "\r\n"); !strings.Contains(r, "hello 2.11") {
		t.Fatalf("HTTP /hi: %q", r[:min(100, len(r))])
	}
	if r := httpGet("GET /latency.txt HTTP/1.1\r\n" + hostHdr + "\r\n"); !strings.Contains(r, "test=test") {
		t.Fatalf("latency.txt: %q", r[:min(100, len(r))])
	}
	if r := httpGet("GET /crossdomain.xml HTTP/1.1\r\n" + hostHdr + "\r\n"); !strings.Contains(r, "to-ports=\"5060,8080\"") {
		t.Fatalf("crossdomain: %q", r[:min(200, len(r))])
	}
	if r := httpGet("HEAD /speedtest/random350x350.jpg HTTP/1.1\r\n" + hostHdr + "\r\n"); !strings.Contains(r, "Content-Length: 245388") {
		t.Fatalf("random image: %q", r[:min(200, len(r))])
	}
	if r := httpGet("POST /upload.php HTTP/1.1\r\n" + hostHdr + "Content-Length: 5\r\n\r\nabcde"); !strings.Contains(r, "size=5") {
		t.Fatalf("upload.php: %q", r[:min(200, len(r))])
	}

	// --- 7) three strikes closes the connection ---
	c, err = net.Dial("tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	c.SetDeadline(time.Now().Add(3 * time.Second))
	for i := 0; i < 3; i++ {
		c.Write([]byte("GARBAGE\n"))
	}
	// read the three ERROR replies, then a 4th read must hit EOF/close
	br2 := bufio.NewReader(c)
	for i := 0; i < 3; i++ {
		line, err := br2.ReadString('\n')
		if err != nil || line != "ERROR\n" {
			t.Fatalf("strike %d reply = %q err=%v", i+1, line, err)
		}
	}
	c.SetReadDeadline(time.Now().Add(600 * time.Millisecond))
	one := make([]byte, 16)
	if n, err := c.Read(one); err == nil {
		t.Fatalf("connection should be closed after 3 strikes, got %q", one[:n])
	}
	c.Close()
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
