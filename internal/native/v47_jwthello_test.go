package native

// V47 client-auth hello (3-token `HI <uuid> <JWT>`) differential tests.
//
// Evidence base (pinned reference OoklaServer 2.11.5.2,
// report/evidence/v47-re-hello-differential/):
//   - E5 M1: the reference REGISTERS THE SESSION from the 3-token form
//     (INITPLOSS answers OK immediately after the hello; without any HI
//     it answers ERROR — the F3 session gate). The async signature
//     validation may later retract the session on the reference; the
//     offline native performs no signature validation (documented
//     deviation) so its registration is unconditional.
//   - E1: the official CLI 1.3.0.102 sends the session UUID (uppercase
//     form of the client result id) as token 1 on every TCP measurement
//     connection — registering it restores TCP-path attribution
//     (the V46-09 gap).
//   - T03 / E6c boundary: a token that does not PARSE as a client JWT
//     (garbage, or charset-valid-but-not-JSON shapes like "a.b.c") ->
//     "Disconnect Exception: JWT parsing failed" -> close, no reply; an
//     EMPTY signature segment is accepted (E6c S5).
//   - E6b: a malformed UUID argument -> ERROR (not a strike), mirroring
//     the 2-token arm.

import (
	"bufio"
	"encoding/base64"
	"fmt"
	"io"
	"net"
	"os"
	"strings"
	"testing"
	"time"
)

func b64url(raw string) string {
	return base64.RawURLEncoding.EncodeToString([]byte(raw))
}

// fakeClientJWT builds a structurally valid client JWT (JSON header +
// JSON claims + free-form signature) with the E1 claim shape.
func fakeClientJWT(guid string) string {
	header := `{"alg":"RS256","kid":"ServerTokenDev-0","typ":"JWT"}`
	claims := fmt.Sprintf(
		`{"aud":"ookla-server","data":{"app":"speedtest","guid":%q,`+
			`"ip":"203.0.113.7","ua":"test"},"exp":4102444800,`+
			`"iat":1600000000,"iss":"ookla"}`, guid)
	return b64url(header) + "." + b64url(claims) + "." +
		b64url("sig")
}

const v47Session = "D1886D3B-0A1B-4C2D-9E3F-112233445566"

func TestV47JWTHelloRegistersSession(t *testing.T) {
	port, s, stop := serveOne(t, nil)
	defer stop()
	defer s.Close()

	c := dialTo(t, port)
	defer c.Close()

	got := roundTrip(t, c, "HI "+v47Session+" "+fakeClientJWT(v47Session)+"\n")
	if !strings.HasPrefix(got, "HELLO ") {
		t.Fatalf("3-token JWT hello: want HELLO, got %q", got)
	}
	// The session must now be registered on this connection: INITPLOSS
	// answers OK (the F3 session gate — reference parity, E5 M1).
	if got := roundTrip(t, c, "INITPLOSS\n"); got != "OK\n" {
		t.Fatalf("INITPLOSS after JWT hello: want OK, got %q", got)
	}
	// GETIP still served on the same connection.
	if got := roundTrip(t, c, "GETIP\n"); !strings.HasPrefix(got, "YOURIP ") {
		t.Fatalf("GETIP after JWT hello: want YOURIP, got %q", got)
	}
}

func TestV47JWTHelloAttributionEvents(t *testing.T) {
	// Payload events after a 3-token JWT hello must carry the announced
	// session UUID (the V46-09 attribution gap closure).
	dir := t.TempDir()
	sink, err := NewJSONLSink(dir+"/m.jsonl", 64<<20)
	if err != nil {
		t.Fatal(err)
	}
	port, s, stop := serveOne(t, func(cfg *Config) {
		cfg.MetricsSink = sink
	})
	defer stop()
	defer s.Close()

	c := dialTo(t, port)
	c.SetDeadline(time.Now().Add(5 * time.Second))
	br := bufio.NewReader(c)
	writeLine(t, c, "HI "+v47Session+" "+fakeClientJWT(v47Session)+"\n")
	readLine(t, br)
	writeLine(t, c, "DOWNLOAD 1000\n")
	// consume the exactly-1000-byte download payload
	dl := make([]byte, 1000)
	if _, err := io.ReadFull(br, dl); err != nil {
		t.Fatalf("read download payload: %v", err)
	}
	if !strings.HasPrefix(string(dl), "DOWNLOAD ") {
		t.Fatalf("download payload prefix: %q", dl[:16])
	}
	// UPLOAD n semantics: n bytes INCLUSIVE of the "UPLOAD 64\n" command
	// line, so exactly n-len(line) payload bytes follow.
	writeLine(t, c, "UPLOAD 64\n"+strings.Repeat("U", 64-len("UPLOAD 64\n")))
	readLine(t, br)
	time.Sleep(200 * time.Millisecond)
	c.Close()
	sink.Close()

	data, err := os.ReadFile(dir + "/m.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	var dlDone, ulDone int
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		if !strings.HasPrefix(line, "{") {
			continue
		}
		if strings.Contains(line, `"event":"dl_done"`) {
			dlDone++
			if !strings.Contains(line, `"uuid":"`+v47Session+`"`) {
				t.Fatalf("dl_done without the announced session uuid: %s", line)
			}
		}
		if strings.Contains(line, `"event":"ul_done"`) {
			ulDone++
			if !strings.Contains(line, `"uuid":"`+v47Session+`"`) {
				t.Fatalf("ul_done without the announced session uuid: %s", line)
			}
		}
	}
	if dlDone == 0 || ulDone == 0 {
		t.Fatalf("payload events missing (dl_done=%d ul_done=%d)\n%s", dlDone, ulDone, data)
	}
}

func TestV47JWTHelloRejectPaths(t *testing.T) {
	cases := []struct {
		name string
		line string
		want string // "close" or the expected first reply
	}{
		{"garbage-token", "HI " + v47Session + " garbage\n", "close"},
		// E6c: charset-valid but not PARSEABLE as a client JWT (the
		// pre-V47 shape gate accepted this; the reference closes it).
		{"abc-shape", "HI " + v47Session + " a.b.c\n", "close"},
		{"aaa-bbb-ccc", "HI " + v47Session + " aaa.bbb.ccc\n", "close"},
		{"nonjson-claims", "HI " + v47Session + " " +
			b64url(`{"alg":"RS256","typ":"JWT"}`) + "." +
			b64url("notjson") + "." + b64url("s") + "\n", "close"},
		{"empty-claims", "HI " + v47Session + " " +
			b64url(`{"alg":"RS256","typ":"JWT"}`) + ".." + b64url("s") + "\n", "close"},
		// E6b: malformed UUID argument -> ERROR (not a strike).
		{"bad-uuid-arg", "HI notauuid " + fakeClientJWT(v47Session) + "\n", "ERROR\n"},
		// E6c S5: an EMPTY signature segment is accepted.
		{"empty-signature", "HI " + v47Session + " " +
			b64url(`{"alg":"RS256","typ":"JWT"}`) + "." +
			b64url(`{"iss":"ookla"}`) + ".\n", "HELLO "},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			port, s, stop := serveOne(t, nil)
			defer stop()
			defer s.Close()
			c := dialTo(t, port)
			defer c.Close()
			c.SetDeadline(time.Now().Add(3 * time.Second))
			if _, err := c.Write([]byte(tc.line)); err != nil {
				t.Fatalf("write: %v", err)
			}
			br := bufio.NewReader(c)
			buf := make([]byte, 256)
			n, err := br.Read(buf)
			if tc.want == "close" {
				if err == nil && n > 0 {
					t.Fatalf("want close/no-reply, got reply %q", buf[:n])
				}
				return
			}
			if err != nil {
				t.Fatalf("read: %v", err)
			}
			if !strings.HasPrefix(string(buf[:n]), tc.want) {
				t.Fatalf("want prefix %q, got %q", tc.want, buf[:n])
			}
		})
	}
}

func TestV47JWTHelloGuardAndLossCoherence(t *testing.T) {
	// The registered session must join the same loss registry key the
	// UDP channel uses: a UDP LOSS datagram for the SAME uuid (same wire
	// case — the reference registry is case-sensitive, E6 N2/N3) counts
	// into the session and PLOSS reports it.
	port, s, stop := serveOne(t, nil)
	defer stop()
	defer s.Close()

	c := dialTo(t, port)
	defer c.Close()
	if got := roundTrip(t, c, "HI "+v47Session+" "+fakeClientJWT(v47Session)+"\n"); !strings.HasPrefix(got, "HELLO ") {
		t.Fatalf("hello: %q", got)
	}
	if got := roundTrip(t, c, "INITPLOSS\n"); got != "OK\n" {
		t.Fatalf("INITPLOSS: %q", got)
	}

	// UDP datagram with the same (uppercase) uuid, served by the SAME
	// server instance (udpPair + ServeUDP, the TestUDPLossRecvVerbatim
	// pattern).
	uc, cl := udpPair(t)
	defer uc.Close()
	defer cl.Close()
	go s.ServeUDP(uc)
	msg := []byte("LOSS 150 1 " + v47Session + " 300\n")
	if _, err := cl.WriteToUDP(msg, uc.LocalAddr().(*net.UDPAddr)); err != nil {
		t.Fatal(err)
	}
	cl.SetReadDeadline(time.Now().Add(2 * time.Second))
	recv := make([]byte, 128)
	n, _, err := cl.ReadFromUDP(recv)
	if err != nil || n == 0 {
		t.Fatalf("RECV reply missing: %v", err)
	}
	if !strings.HasPrefix(string(recv[:n]), "RECV 1 300") {
		t.Fatalf("RECV reply wrong: %q", recv[:n])
	}
	if got := roundTrip(t, c, "PLOSS\n"); !strings.HasPrefix(got, "PLOSS 1 0 1") {
		t.Fatalf("PLOSS after same-case UDP datagram: want counts, got %q", got)
	}
}

func writeLine(t *testing.T, c net.Conn, s string) {
	t.Helper()
	if _, err := c.Write([]byte(s)); err != nil {
		t.Fatalf("write %q: %v", s, err)
	}
}

func readLine(t *testing.T, br *bufio.Reader) string {
	t.Helper()
	line, err := br.ReadString('\n')
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	return line
}
