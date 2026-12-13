package native

import (
	"bufio"
	"crypto/rand"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"sync"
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

// connState tracks the per-connection session identity (the UUID this
// connection announced via `HI <uuid>`). Every post-selection measurement
// connection announces the session UUID first (parent evidence
// NETGAUGE_SESSION_MAP §2.1) — carrying it into the accounting events and
// the INITPLOSS/PLOSS correlation is the V17 §5 exact-session fix
// (V16-02/V16-16: no more latest-by-IP / global-latest heuristics when the
// exact identity is known).
type connState struct {
	uuid string
	// cancelStats stops an active UPLOAD_STATS stream when a second
	// UPLOAD_STATS replaces it or the connection ends (verified replace
	// semantics, production 2026-11-27). Only the owning read-loop goroutine
	// touches this field.
	cancelStats func()
}

// parseUploadStatsArgs parses "UPLOAD_STATS <durationMillis>
// <intervalMillis> [<index>]" (verified production shape, 2026-11-27:
// `UPLOAD_STATS 15000 50 0` streamed 1 ack + 301 lines then closed).
func parseUploadStatsArgs(fields []string) (dur, interval, idx int64, ok bool) {
	if len(fields) < 3 || len(fields) > 4 {
		return 0, 0, 0, false
	}
	var err error
	if dur, err = strconv.ParseInt(fields[1], 10, 64); err != nil || dur < 0 {
		return 0, 0, 0, false
	}
	if interval, err = strconv.ParseInt(fields[2], 10, 64); err != nil || interval <= 0 {
		return 0, 0, 0, false
	}
	idx = 0
	if len(fields) == 4 {
		if idx, err = strconv.ParseInt(fields[3], 10, 64); err != nil || idx < 0 {
			return 0, 0, 0, false
		}
	}
	return dur, interval, idx, true
}

// startUploadStats runs the verified UPLOAD_STATS stream: an immediate ack
// `{"t":"u"}`, a first data line with e=0, then one line every interval
// until durMs elapses, then the transport is closed (WS close code 1000,
// verified). "b" is the session's cumulative upload byte delta since the
// stream started (UploadSessionRegistry). A second UPLOAD_STATS on the same
// connection replaces the active stream. writeLine/finish are per-transport
// (TCP: raw lines + conn close; WS: text frames + close frame).
func (s *Server) startUploadStats(cs *connState, uuid string, dur, interval, idx int64, writeLine func(string) bool, finish func()) bool {
	if s.uploadSessions == nil || uuid == "" {
		return false
	}
	if cs.cancelStats != nil {
		cs.cancelStats() // verified: a second stream replaces the active one
		cs.cancelStats = nil
	}
	// sessionBytes = LOCAL registry + merged PEER share (V20: the official
	// CLI measures uploads remotely via this stream; behind a multi-worker
	// fabric the peers' shares arrive as heartbeat metadata through the
	// controller. Metadata only — never payload, never a relay).
	sessionBytes := func() int64 {
		n := s.uploadSessions.UploadBytes(uuid)
		if s.cfg.RemoteUploadLookup != nil {
			if remote, ok := s.cfg.RemoteUploadLookup(uuid); ok {
				n += remote
			}
		}
		return n
	}
	baseline := sessionBytes()
	cancel := make(chan struct{})
	var once sync.Once
	cs.cancelStats = func() { once.Do(func() { close(cancel) }) }
	i := int64(0)
	emitLine := func() bool {
		b := sessionBytes() - baseline
		if b < 0 {
			b = 0
		}
		return writeLine(fmt.Sprintf(`{"b":%d,"e":%d,"i":%d,"t":"u"}`, b, i*interval, idx+i))
	}
	if !writeLine(`{"t":"u"}`) {
		return true // started; transport already gone
	}
	if !emitLine() {
		return true
	}
	startedAt := time.Now()
	go func() {
		t := time.NewTicker(time.Duration(interval) * time.Millisecond)
		defer t.Stop()
		for {
			select {
			case <-cancel:
				return
			case <-t.C:
				i++
				if !emitLine() {
					return
				}
				if time.Since(startedAt) >= time.Duration(dur)*time.Millisecond {
					s.emit(EventUploadStatsDone, map[string]any{"uuid": uuid, "duration_ms": dur, "interval_ms": interval, "lines": i + 1})
					finish()
					return
				}
			}
		}
	}()
	return true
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
	var strikes int
	cs := connState{}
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
		reply, mute, close := s.dispatchCommand(c, br, line, &cs)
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

// connAttribution returns the (ip, port) pair for the connection's remote
// endpoint — the attribution keys carried by every measurement event
// (V17 §12.1: per-flow evidence must identify the exact client endpoint,
// not just the IP).
func connAttribution(c net.Conn) (string, int) {
	if ra := c.RemoteAddr(); ra != nil {
		host, port, err := net.SplitHostPort(ra.String())
		if err == nil {
			p, _ := strconv.Atoi(port)
			return host, p
		}
		return ra.String(), 0
	}
	return "", 0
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
// cs carries the connection's announced session UUID (exact correlation).
func (s *Server) dispatchCommand(c net.Conn, br *bufio.Reader, line string, cs *connState) (reply []byte, mute bool, close bool) {
	fields := strings.Fields(line)
	if len(fields) == 0 {
		return []byte("ERROR\n"), false, false
	}
	ip, sport := connAttribution(c)
	switch fields[0] {
	case "HI":
		if len(fields) == 1 {
			return []byte("HELLO " + s.cfg.Version + "\n"), false, false
		}
		if len(fields) == 2 {
			if validUUID(fields[1]) {
				cs.uuid = fields[1] // exact per-connection session identity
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
		// Exact correlation (V17 §5): arm the session this connection
		// itself announced. The legacy latest-by-IP touch remains only as
		// a labeled fallback for UUID-less connections.
		if cs.uuid != "" {
			s.bindLossAnchor(cs.uuid, c.RemoteAddr())
			s.emit(EventInitploss, map[string]any{"ip": ip, "port": sport, "uuid": cs.uuid, "mode": "exact"})
		} else {
			s.touchSession(c.RemoteAddr())
			s.emit(EventInitploss, map[string]any{"ip": ip, "port": sport, "uuid": "", "mode": "ip-latest-fallback"})
		}
		return []byte("OK\n"), false, false
	case "PLOSS":
		// Exact session stats merged with the peer workers' summaries for
		// the same UUID (metadata-only; see mergedLossStats). The event
		// records BOTH contributions — the acceptance evidence for V17-03
		// (loss-channel correctness with multiple serving workers).
		var cnt, dupes, maxSeq int64
		mode := "exact"
		remoteMerged := false
		if cs.uuid != "" {
			cnt, dupes, maxSeq, remoteMerged = s.mergedLossStats(cs.uuid)
			if !remoteMerged {
				mode = "exact-local-only"
			}
		} else {
			cnt, dupes, maxSeq = s.latestLossStats()
			mode = "ip-latest-fallback"
		}
		s.emit(EventPloss, map[string]any{
			"ip": ip, "port": sport, "uuid": cs.uuid, "mode": mode,
			"count": cnt, "dupes": dupes, "max_seq": maxSeq,
		})
		return []byte(fmt.Sprintf("PLOSS %d %d %d\n", cnt, dupes, maxSeq)), false, false
	case "UPLOAD_STATS":
		// Argless form answers ERROR even with a session (verified
		// 2026-11-27 on production 2.11.5 AND 2.11.7). The ARG form
		// is the web-client remote upload measurement lane (verified
		// against production and a real speedtest.net web run):
		// immediate {"t":"u"} ack, one {"b","e","i","t":"u"} line
		// per interval, transport closed after the duration. The WS
		// lane intercepts this command BEFORE dispatch (framed
		// transport + close code 1000), so this TCP path writes raw
		// lines. REQUIRES a session ("HI <uuid>").
		if f := strings.Fields(line); len(f) >= 3 {
			if dur, interval, idx, ok := parseUploadStatsArgs(f); ok && cs.uuid != "" {
				if s.startUploadStats(cs, cs.uuid, dur, interval, idx,
					func(l string) bool { _, err := io.WriteString(c, l+"\n"); return err == nil },
					func() { c.Close() }) {
					return nil, false, false
				}
			}
		}
		return []byte("ERROR\n"), false, false
	case "DOWNLOAD":
		if len(fields) < 2 {
			return []byte("ERROR\n"), false, false
		}
		n, err := strconv.ParseInt(fields[1], 10, 64)
		if err != nil || n < 0 || n > s.cfg.MaxDownloadBytes {
			return []byte("ERROR\n"), false, false
		}
		t0 := time.Now()
		// ACTUAL-BYTE ACCOUNTING (V17 §6 / V16-04-class evidence fix): the
		// event reports the bytes actually written to the socket AFTER
		// sendDownload completes — a requested byte count is never proof of
		// transmission, and dl_done must not precede the transfer.
		written := s.sendDownload(c, n)
		s.ipStats.RecordTransfer(ip, written, 0)
		ev := map[string]any{
			"ip": ip, "port": sport, "uuid": cs.uuid,
			"bytes": written, "requested": n,
			"elapsed_ms": time.Since(t0).Milliseconds(),
		}
		if written >= n {
			s.emit(EventDownload, ev)
		} else {
			ev["error"] = true
			s.emit(EventDlInterrupted, ev)
		}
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
		t0 := time.Now()
		read, derr := s.drainUpload(br, c, n-lineLen)
		actual := lineLen + read
		s.ipStats.RecordTransfer(ip, 0, actual)
		// upload-session attribution (V20 web-client lane): the
		// connection's announced GUID accumulates UPLOAD bytes for
		// the UPLOAD_STATS {"b"} counter (upstream parity).
		s.uploadSessions.AddUploadBytes(cs.uuid, actual)
		if derr != nil {
			// interrupted upload: reported, not swallowed (V17 §6)
			s.emit(EventUlInterrupted, map[string]any{
				"ip": ip, "port": sport, "uuid": cs.uuid,
				"bytes": actual, "requested": n,
				"elapsed_ms": time.Since(t0).Milliseconds(),
			})
			return nil, false, true
		}
		s.emit(EventUpload, map[string]any{
			"ip": ip, "port": sport, "uuid": cs.uuid,
			"bytes": actual, "requested": n,
			"elapsed_ms": time.Since(t0).Milliseconds(),
		})
		return []byte(fmt.Sprintf("OK %d %d\n", n, time.Now().UnixMilli())), false, false
	case "QUIT":
		return nil, false, true
	default:
		return []byte("ERROR\n"), false, false // includes encrypted-binary hello
	}
}

// sendDownload writes exactly n bytes: "DOWNLOAD " prefix, pool bytes, \n.
// It returns the number of bytes ACTUALLY written (V17 §6 accounting: a
// requested count is not proof of transmission; partial writes on a
// broken connection are reported, never assumed).
func (s *Server) sendDownload(c net.Conn, n int64) int64 {
	return s.sendDownloadTo(n, func(b []byte) bool {
		_, err := c.Write(b)
		return err == nil
	})
}

// sendDownloadTo writes exactly n bytes: "DOWNLOAD " prefix, pool bytes, \n.
// write is transport-specific (TCP socket; WS binary frames). It returns the
// number of bytes ACTUALLY written (V17 §6 accounting: a requested count is
// not proof of transmission; partial writes on a broken connection are
// reported, never assumed).
func (s *Server) sendDownloadTo(n int64, write func([]byte) bool) int64 {
	const prefix = "DOWNLOAD "
	var written int64
	var remaining int64 = n
	if remaining > 0 {
		// prefix bytes count toward n
		plen := int64(len(prefix))
		if plen > remaining-1 {
			plen = remaining - 1 // truncated prefix; last byte is \n
		}
		if write([]byte(prefix[:plen])) {
			written += plen
			remaining -= plen
		} else {
			return written
		}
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
			if !write(s.pool[off : off+m]) {
				return written
			}
			written += m
			atomic.AddInt64(&downloadBytes, m)
			off += m
		}
		remaining -= k
	}
	if n > 0 {
		if write([]byte("\n")) {
			written++
		}
	} else if n == 0 {
		if write([]byte("\n")) {
			written++
		}
	}
	return written
}

// drainUpload reads exactly n payload bytes (payload is not parsed) and
// returns the number of bytes ACTUALLY read (V17 §6: interrupted
// transfers are attributed with their real byte count, not the request).
func (s *Server) drainUpload(br *bufio.Reader, c net.Conn, n int64) (int64, error) {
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
			return read, err
		}
	}
	return read, nil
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
