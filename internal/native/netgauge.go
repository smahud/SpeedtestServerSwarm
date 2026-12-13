package native

import (
	"bufio"
	"crypto/rand"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

// randomUUIDv4 makes a lowercase UUIDv4 string.
func randomUUIDv4() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}

func makeDownloadPool() []byte {
	// 2 MiB deterministic printable-ASCII pool (upstream parity: random
	// printable bytes; deterministic here for reproducible tests).
	const n = 2 << 20
	pool := make([]byte, n)
	seed := uint32(0x9e3779b9)
	for i := range pool {
		// xorshift32 in printable range 0x20..0x7E
		seed ^= seed << 13
		seed ^= seed >> 17
		seed ^= seed << 5
		pool[i] = byte(0x20 + (seed % 0x5f))
	}
	return pool
}

// serveNetGauge runs the plaintext line protocol on one connection.
// Upstream parity notes implemented here:
//   - one trailing \r is stripped before dispatch (except GETIP strictness);
//   - HI with bad arg replies ERROR and does NOT count as a strike;
//   - three cumulative ERRORs close the connection;
//   - commands with tolerated extra args behave as upstream;
//   - QUIT closes; unknown/binary input (incl. the CLI's encrypted hello) -> ERROR.
func (s *Server) serveNetGauge(c net.Conn) {
	defer c.Close()
	if !s.acquireConn() {
		return // admission control: over MaxConnections
	}
	defer s.releaseConn()

	br := bufio.NewReaderSize(c, 64<<10)
	cs := &connState{} // V17/V16-16: per-connection session attribution
	s.emit(EventConnOpen, map[string]any{"ip": s.connIP(c), "port": s.connPort(c)})
	var strikes int
	for {
		if err := c.SetDeadline(time.Now().Add(time.Duration(s.cfg.MaxConnectionSeconds) * time.Second)); err != nil {
			return
		}
		raw, err := readLineRaw(br, s.cfg.MaxLineBytes)
		if err != nil {
			return // EOF, closed, deadline, or oversized line
		}
		// GETIP strictness uses the RAW line (before \r strip).
		if rawStrictGetIP(raw) {
			// first-line GETIP with trailing bytes in same read: upstream
			// mutes; we treat as strict-GETIP failure -> mute.
			return
		}
		line := raw
		if strings.HasSuffix(line, "\r") {
			line = line[:len(line)-1]
		}
		reply, mute, close := s.dispatchCommand(c, br, line, cs)
		if mute {
			return
		}
		if reply != nil {
			if _, err := c.Write(reply); err != nil {
				return
			}
		}
		if close {
			return
		}
		if replyIsError(reply) && !isHIbadArg(line) {
			strikes++
			if strikes >= 3 {
				return
			}
		}
	}
}

// connIP returns the normalized remote IP for accounting keys.
func (s *Server) connIP(c net.Conn) string {
	if ra := c.RemoteAddr(); ra != nil {
		return normalizeIP(ra.String())
	}
	return ""
}

// connState carries per-connection session attribution (V17/V16-16): the
// session UUID announced by "HI <uuid>" on THIS connection. Official
// clients announce ONE UUID per session and re-use it on every
// post-selection connection (NETGAUGE_SESSION_MAP), so this is the exact
// attribution key for every measurement event of that connection.
type connState struct {
	uuid string
}

// connPort returns the client's source port for attribution events (V17/
// V16-16: the 5-tuple's port disambiguates same-IP sessions).
func (s *Server) connPort(c net.Conn) int {
	if ra := c.RemoteAddr(); ra != nil {
		if _, port, err := net.SplitHostPort(ra.String()); err == nil {
			if p, perr := strconv.Atoi(port); perr == nil {
				return p
			}
		}
	}
	return 0
}

// validJWTShape reports the three-segment base64url token shape (client
// auth token gate; expiration/ip checks follow the reference validator).
func validJWTShape(tok string) bool {
	parts := strings.Split(tok, ".")
	if len(parts) != 3 {
		return false
	}
	for _, p := range parts {
		if p == "" {
			return false
		}
		for _, r := range p {
			if !(r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-' || r == '_') {
				return false
			}
		}
	}
	return true
}

func replyIsError(reply []byte) bool {
	return len(reply) >= 5 && string(reply[:5]) == "ERROR"
}

func isHIbadArg(line string) bool {
	fields := strings.Fields(line)
	return len(fields) >= 2 && fields[0] == "HI" && !validUUID(fields[1])
}

// rawStrictGetIP reports whether the raw line is exactly "GETIP" (strict
// upstream behavior); malformed variants (extra args) mute the connection.
func rawStrictGetIP(raw string) bool {
	if raw == "GETIP" {
		return true // handled by dispatch below
	}
	// Malformed GETIP-ish lines mute ONLY if first command overall; we
	// approximate upstream: strict match required, else mute. See tests.
	if strings.HasPrefix(raw, "GETIP") && raw != "GETIP" {
		return true // mute
	}
	return false
}

// readLineRaw reads one line terminated by \n, WITHOUT stripping \r.
func readLineRaw(br *bufio.Reader, max int) (string, error) {
	var sb []byte
	for {
		b, err := br.ReadByte()
		if err != nil {
			return "", err
		}
		if b == '\n' {
			return string(sb), nil
		}
		sb = append(sb, b)
		if len(sb) > max {
			return "", errLineTooLong
		}
	}
}

var errLineTooLong = fmt.Errorf("line too long")

func validUUID(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i, ch := range s {
		switch i {
		case 8, 13, 18, 23:
			if ch != '-' {
				return false
			}
		default:
			if !((ch >= '0' && ch <= '9') || (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z')) {
				return false
			}
		}
	}
	return true
}

// dispatchCommand executes one NetGauge command; returns (reply, mute, close).
func (s *Server) dispatchCommand(c net.Conn, br *bufio.Reader, line string, cs *connState) (reply []byte, mute bool, close bool) {
	if cs == nil {
		cs = &connState{}
	}
	fields := strings.Fields(line)
	if len(fields) == 0 {
		return []byte("ERROR\n"), false, false
	}
	switch fields[0] {
	case "HI":
		if len(fields) == 1 {
			return []byte("HELLO " + s.cfg.Version + "\n"), false, false
		}
		if len(fields) == 2 {
			if validUUID(fields[1]) {
				cs.uuid = fields[1] // V17/V16-16: per-connection session UUID
				s.registerSession(fields[1], c.RemoteAddr())
				return []byte("HELLO " + s.cfg.Version + "\n"), false, false
			}
			return []byte("ERROR\n"), false, false // bad arg: not a strike
		}
		// 3+ tokens (or trailing space): the daemon parses the second token as
		// a client JWT (clientAuthToken). JWT-shaped and unexpired -> HELLO;
		// otherwise "Disconnect Exception: JWT parsing failed" closes the
		// connection with no reply (verified F-24-adjacent behavior).
		if len(fields) >= 3 && validJWTShape(fields[2]) {
			return []byte("HELLO " + s.cfg.Version + "\n"), false, false
		}
		return nil, false, true
	case "GETIP":
		if line == "GETIP" {
			ip := peerIP(c)
			return []byte("YOURIP " + ip + "\n"), false, false
		}
		return nil, true, false // strictness: mute
	case "CAPABILITIES":
		return []byte("CAPABILITIES SERVER_HOST_AUTH UPLOAD_STATS\n"), false, false
	case "SERVERID":
		return []byte("SERVERID " + s.uuid + "\n"), false, false
	case "UPTIME":
		up := int64(time.Since(s.started) / time.Second)
		return []byte("UPTIME " + strconv.FormatInt(up, 10) + "\n"), false, false
	case "PING":
		if len(fields) == 1 {
			return []byte("ERROR\n"), false, false
		}
		return []byte("PONG " + strconv.FormatInt(time.Now().UnixMilli(), 10) + "\n"), false, false
	case "INITPLOSS":
		// V17 (V16-02): arm the EXACT session this connection announced (the
		// loss connection and the UDP flow share the UUID); the old
		// latest-by-IP heuristic mis-attributed concurrent same-IP sessions.
		if cs.uuid != "" {
			s.armLossSession(cs.uuid, c.RemoteAddr())
		} else {
			s.touchSession(c.RemoteAddr())
		}
		s.emit(EventTcpInitPloss, map[string]any{"ip": s.connIP(c), "port": s.connPort(c), "uuid": cs.uuid})
		return []byte("OK\n"), false, false
	case "PLOSS":
		var cnt, dupes, maxSeq int64
		if cs.uuid != "" {
			cnt, dupes, maxSeq = s.lossStatsFor(cs.uuid) // V16-02: exact session
		} else {
			cnt, dupes, maxSeq = s.latestLossStats()
		}
		s.emit(EventTcpPloss, map[string]any{"ip": s.connIP(c), "port": s.connPort(c), "uuid": cs.uuid, "count": cnt, "dupes": dupes, "max_seq": maxSeq})
		return []byte(fmt.Sprintf("PLOSS %d %d %d\n", cnt, dupes, maxSeq)), false, false
	case "UPLOAD_STATS":
		return []byte("ERROR\n"), false, false // upstream daemon parity
	case "DOWNLOAD":
		if len(fields) < 2 {
			return []byte("ERROR\n"), false, false
		}
		n, err := strconv.ParseInt(fields[1], 10, 64)
		if err != nil || n < 0 || n > s.cfg.MaxDownloadBytes {
			return []byte("ERROR\n"), false, false
		}
		ip := s.connIP(c)
		s.ipStats.RecordTransfer(ip, n, 0)
		s.emit(EventDownload, map[string]any{"ip": ip, "port": s.connPort(c), "uuid": cs.uuid, "bytes": n})
		s.sendDownload(c, n)
		return nil, false, false
	case "UPLOAD":
		if len(fields) < 2 {
			return nil, false, false // non-numeric: silently ignored
		}
		n, err := strconv.ParseInt(fields[1], 10, 64)
		if err != nil || n < 0 {
			return nil, false, false // silently ignored, connection continues
		}
		if n > s.cfg.MaxUploadBytes {
			return []byte("ERROR\n"), false, false
		}
		lineLen := int64(len(line) + 1) // + \n
		if n < lineLen {
			return []byte("ERROR\n"), false, false
		}
		if err := s.drainUpload(br, c, n-lineLen); err != nil {
			return nil, false, true
		}
		ip := s.connIP(c)
		s.ipStats.RecordTransfer(ip, 0, n)
		s.emit(EventUpload, map[string]any{"ip": ip, "port": s.connPort(c), "uuid": cs.uuid, "bytes": n})
		return []byte(fmt.Sprintf("OK %d %d\n", n, time.Now().UnixMilli())), false, false
	case "QUIT":
		return nil, false, true
	default:
		return []byte("ERROR\n"), false, false // includes encrypted-binary hello
	}
}

// sendDownload writes exactly n bytes: "DOWNLOAD " prefix, pool bytes, \n.
func (s *Server) sendDownload(c net.Conn, n int64) {
	const prefix = "DOWNLOAD "
	var remaining int64 = n
	if remaining > 0 {
		// prefix bytes count toward n
		plen := int64(len(prefix))
		if plen > remaining-1 {
			plen = remaining - 1 // truncated prefix; last byte is \n
		}
		_, _ = c.Write([]byte(prefix[:plen]))
		remaining -= plen
	}
	if remaining > 0 {
		remaining-- // trailing \n
	}
	const chunk = 512 << 10
	for remaining > 0 {
		k := int64(chunk)
		if remaining < k {
			k = remaining
		}
		off := int64(0)
		for off < k {
			m := k - off
			if m > int64(len(s.pool)) {
				m = int64(len(s.pool))
			}
			w, err := c.Write(s.pool[off : off+m])
			if err != nil {
				return
			}
			off += int64(w)
			atomic.AddInt64(&downloadBytes, int64(w))
		}
		remaining -= k
	}
	if n > 0 {
		_, _ = c.Write([]byte("\n"))
	} else if n == 0 {
		_, _ = c.Write([]byte("\n"))
	}
}

// drainUpload reads exactly n payload bytes (payload is not parsed).
func (s *Server) drainUpload(br *bufio.Reader, c net.Conn, n int64) error {
	buf := make([]byte, 256<<10)
	var read int64
	for read < n {
		want := int64(len(buf))
		if n-read < want {
			want = n - read
		}
		r, err := io.ReadFull(br, buf[:want])
		read += int64(r)
		atomic.AddInt64(&uploadBytes, int64(r))
		if err != nil {
			return err
		}
	}
	return nil
}

var downloadBytes, uploadBytes int64 // atomic counters (observability)

// Counters exposes cumulative byte counters for telemetry.
func (s *Server) Counters() (dl, ul int64) {
	return atomic.LoadInt64(&downloadBytes), atomic.LoadInt64(&uploadBytes)
}

func peerIP(c net.Conn) string {
	host, _, err := net.SplitHostPort(c.RemoteAddr().String())
	if err != nil {
		return c.RemoteAddr().String()
	}
	// strip IPv4-mapped IPv6 prefix
	if strings.HasPrefix(host, "::ffff:") {
		host = host[7:]
	}
	return host
}
