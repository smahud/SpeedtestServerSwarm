package native

import (
	"bufio"
	"bytes"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"time"
)

// wsMagicGUID is the RFC 6455 handshake constant.
const wsMagicGUID = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"

// WSFrameLimitBytesDefault mirrors OoklaServer.websocket.frameSizeLimitBytes
// (official default 5242880; a frame above it resets the TCP connection —
// verified). The EFFECTIVE limit is per-server (Config.WSFrameLimitBytes,
// honored from the properties file since V20 — a configured non-default
// value is no longer silently ignored).
const WSFrameLimitBytesDefault = 5 * 1024 * 1024

// rawUploadFramePrefix is the 7-byte ASCII prefix that marks a WebSocket
// frame as RAW upload data ("UPLOAD "): counted by its full frame length,
// answered `OK <frame-length> <epoch-ms>` (verified 2026-11-27 on
// production OoklaServer 2.11.5/2.11.7 — the CLI size-command form does
// not exist over WS; a 9-byte "UPLOAD 50" frame is answered OK 9 <epoch>).
var rawUploadFramePrefix = []byte("UPLOAD ")

// serveNetGaugeWS runs the NetGauge command protocol over WebSocket frames
// after the HTTP upgrade (upstream parity: ONE command per frame — extra
// lines in a frame are discarded; QUIT replies ERROR and keeps the session;
// no three-strikes; oversized frame resets the connection; V20 additions:
// raw UPLOAD frames, framed binary DOWNLOAD, UPLOAD_STATS JSON stream).
func (s *Server) serveNetGaugeWS(c net.Conn, br *bufio.Reader, reqLine string) {
	defer c.Close()
	// V49-N3: bound the upgrade-header phase (the outer first-byte
	// deadline was cleared when the request line chunk arrived; without
	// this a client completing the request line but never finishing the
	// headers held the slot with no deadline). V49-N3b: cap the header
	// COUNT — the map previously grew without bound (each line also
	// bounded only by MaxLineBytes).
	if s.cfg.FirstByteSeconds > 0 {
		_ = c.SetReadDeadline(time.Now().Add(time.Duration(s.cfg.FirstByteSeconds) * time.Second))
	}
	wsMaxHandshakeHeaders := 256
	headers := make(map[string]string)
	headers["reqline"] = reqLine
	nHeaders := 0
	for {
		line, err := readLineRaw(br, s.cfg.MaxLineBytes)
		if err != nil {
			return
		}
		if line == "" || line == "\r" {
			break
		}
		nHeaders++
		if nHeaders > wsMaxHandshakeHeaders {
			return
		}
		l := line
		if strings.HasSuffix(l, "\r") {
			l = l[:len(l)-1]
		}
		if i := strings.Index(l, ":"); i > 0 {
			headers[strings.ToLower(strings.TrimSpace(l[:i]))] = strings.TrimSpace(l[i+1:])
		}
	}
	if !strings.EqualFold(headers["upgrade"], "websocket") {
		return // plain GET /ws: silent drop (parity)
	}
	// V24 differential (2026-12-15, official 2.11.5.2 lab, U-14 web-client
	// campaign): a WS upgrade WITHOUT a User-Agent header is dropped during
	// the handshake — no 101, the socket just closes (the client sees a
	// hangup). A header present with ANY value (including empty) is
	// accepted, and the Origin header is NOT validated on this lane.
	if _, ok := headers["user-agent"]; !ok {
		return
	}
	key := headers["sec-websocket-key"]
	accept := wsAcceptHash(key)
	// handshake headers complete: clear the handshake deadline before the
	// 101 write — the per-frame loop below manages its own deadlines.
	_ = c.SetDeadline(time.Time{})
	fmt.Fprintf(c, "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: %s\r\n\r\n", accept)

	remoteIP := ""
	if ra := c.RemoteAddr(); ra != nil {
		remoteIP = normalizeIP(ra.String())
	}
	// V49-N7 (double admission, 2026-12-27): this second RecordConnection
	// was redundant — BOTH entry paths (plain muxConn and the TLS lane via
	// muxPlain) already ran the per-IP admission BEFORE demultiplexing to
	// the WS lane, so every WS connection consumed TWO of the 500 per-IP
	// slots (effective WS cap 250/IP) and double-counted in the per-IP
	// stats. The admission decision (and its refusal event + RecordClose
	// balance) is owned by the multiplexer; the lane only records the
	// ws_open event.
	s.emit(EventWsOpen, map[string]any{"ip": remoteIP})
	cs := &connState{} // per-connection session identity (V17 exact correlation; V16-16 attribution)
	defer func() {
		// F04 guard: the WS lane REGISTERS the connection at HI (via
		// dispatchCommand's GuardRegisterConn); it must also LEAVE the
		// session's tracked set when the handler ends, exactly like the
		// TCP lane's defer (run 50210912285: leaked registrations kept
		// dead sessions "live" in the guard, which re-killed them every
		// rekill window for the rest of the run).
		if cs.uuid != "" {
			s.GuardUnregisterConn(cs.uuid, c)
		}
		// stop any active UPLOAD_STATS stream when the session ends (V27
		// §4.3: the terminal records the conn-end reason + observation)
		if cs.cancelStats != nil {
			cs.cancelStats("conn-end")
		}
	}()

	for {
		if err := c.SetDeadline(time.Now().Add(time.Duration(s.cfg.MaxConnectionSeconds) * time.Second)); err != nil {
			return
		}
		payload, opcode, fin, err := readWSFrame(c, s.wsFrameLimit)
		if err != nil {
			if err == errFrameTooBig {
				// verified: payload > frameSizeLimitBytes -> no reply, no close
				// frame, the TCP connection is RESET (ECONNRESET client-side).
				s.emit(EventWsOversize, map[string]any{"ip": remoteIP, "limit": s.wsFrameLimit})
				resetConn(c)
			}
			return
		}
		if opcode == 0x8 {
			// Close frame: the reference answers close 1000 whatever the
			// client's code was, then ends the connection (2026-12-31).
			_ = writeWSClose(c, 1000)
			return
		}
		if len(payload) == 0 {
			continue
		}
		// RAW UPLOAD FRAME (verified 2026-11-27, production): a frame whose
		// payload begins with the 7-byte ASCII prefix "UPLOAD " is upload
		// DATA counted by its full frame length — checked BEFORE the
		// one-command-per-frame rule so the random payload is never parsed
		// as a command line. The web client's WS upload lane sends exactly
		// these frames (binary payload, no newline).
		//
		// One message, one answer (2026-12-31 differential): browsers split
		// large messages into several frames, and the reference counts all of
		// them, whatever they contain, up to the one with FIN. The frame size
		// limit applies to each frame, not to the message.
		if bytes.HasPrefix(payload, rawUploadFramePrefix) {
			// V70 Phase 3 (F70-02): this validated raw frame is ONE
			// in-flight UL payload connection on the WS lane. The
			// per-connection handle is exactly-once (defect C) and ends
			// BEFORE the completion event (defect A).
			ulConn := s.msessions.PayloadBegin(cs.uuid, ActivityUpload)
			n := int64(len(payload))
			for !fin && err == nil {
				_ = c.SetDeadline(time.Now().Add(time.Duration(s.cfg.MaxConnectionSeconds) * time.Second))
				payload, _, fin, err = readWSFrame(c, s.wsFrameLimit)
				n += int64(len(payload))
			}
			ip, sport := connAttribution(c)
			s.uploadSessions.AddUploadBytes(cs.uuid, n)
			ev := map[string]any{
				"ip": ip, "port": sport, "uuid": cs.uuid,
				"bytes": n, "lane": "ws-raw-frame",
			}
			ulConn.End() // defect A: end bracket first, completion event after
			if err != nil {
				ev["error"] = true
				s.emit(EventUlInterrupted, ev)
				if err == errFrameTooBig {
					s.emit(EventWsOversize, map[string]any{"ip": remoteIP, "limit": s.wsFrameLimit})
					resetConn(c)
				}
				return
			}
			s.emit(EventUpload, ev)
			if err := writeWSFrame(c, []byte(fmt.Sprintf("OK %d %d\n", n, time.Now().UnixMilli()))); err != nil {
				return
			}
			continue
		}
		// V21 differential (F1d/F1c, 2026-12-15, official 2.11.5.2 + 2.11.7):
		// frame payload to command line with the OFFICIAL line rules:
		//   - first line only ("GETIP\nJUNK" -> GETIP)
		//   - a single-token command frame with one trailing \n strips it
		//     ("GETIP\n" -> GETIP; "CAPABILITIES\n" -> CAPABILITIES)
		//   - a multi-token frame keeps the trailing \n GLUED to the last
		//     argument token: the official's strict arg parsers (the HI
		//     uuid gate, the UPLOAD_STATS integers) reject it with ERROR
		//     ("HI <uuid>\n" -> ERROR, "UPLOAD_STATS 600 100\n" -> ERROR);
		//     its tolerant parsers (DOWNLOAD size, PING value) accept it.
		payloadLine := string(payload)
		glue := false
		if i := strings.IndexByte(payloadLine, '\n'); i >= 0 {
			if i == len(payloadLine)-1 {
				first := payloadLine[:i]
				if !strings.ContainsAny(first, " \t") {
					payloadLine = first // single-token: strip the newline
				} else {
					glue = true // trailing \n stays glued to the last arg
				}
			} else {
				payloadLine = payloadLine[:i] // first line only
			}
		}
		payloadLine = strings.TrimSuffix(payloadLine, "\r")
		if payloadLine == "" {
			// F1d: an empty command line ("\n" frame) answers ERROR - the
			// official does not silently ignore it.
			if err := writeWSFrame(c, []byte("ERROR\n")); err != nil {
				return
			}
			continue
		}
		if glue && (payloadLine == "UPLOAD_STATS" || strings.HasPrefix(payloadLine, "UPLOAD_STATS ") || payloadLine == "HI" || strings.HasPrefix(payloadLine, "HI ")) {
			// F1c: the official's strict argument parsers reject the
			// newline-glued last token with a plain ERROR (bad-arg class).
			if err := writeWSFrame(c, []byte("ERROR\n")); err != nil {
				return
			}
			continue
		}
		cmd := payloadLine
		// QUIT over WS: reply ERROR, session stays open (verified rev 4).
		if cmd == "QUIT" {
			writeWSFrame(c, []byte("ERROR\n"))
			continue
		}
		// DOWNLOAD over WS (V20): the payload is streamed as BINARY frames
		// (never the unframed TCP byte stream) and `DOWNLOAD 0` answers
		// ERROR instead of "\n" (verified 2026-11-27, production 2.11.5).
		if cmd == "DOWNLOAD" || strings.HasPrefix(cmd, "DOWNLOAD ") {
			if f := strings.Fields(cmd); len(f) == 2 {
				if n, perr := strconv.ParseInt(f[1], 10, 64); perr == nil && n >= 0 && n <= s.cfg.MaxDownloadBytes {
					if n == 0 {
						writeWSFrame(c, []byte("ERROR\n"))
						continue
					}
					t0 := time.Now()
					// V70 Phase 3 (F70-02): this validated command is ONE
					// in-flight DL payload connection on the WS lane. The
					// per-connection handle is exactly-once (defect C) and
					// ends BEFORE the completion event (defect A).
					dlConn := s.msessions.PayloadBegin(cs.uuid, ActivityDownload)
					var written int64
					ip, sport := connAttribution(c)
					if n <= wsSingleFrameMax {
						// V21 differential (F1e, 2026-12-15): the official streams the
						// WHOLE DOWNLOAD payload as ONE binary frame (observed single
						// frames for 10 KB / 300 KB / 1 MB). Above the bound the
						// payload is frame-split (official >1 MiB framing unobserved -
						// bounded memory, documented deviation).
						one := make([]byte, 0, n)
						written = s.sendDownloadTo(n, func(b []byte) bool {
							one = append(one, b...)
							// V47 product fix (audit finding): the WS-lane DOWNLOAD
							// must feed the per-session download registry exactly
							// like the TCP lane's write hook (netgauge.go), or the
							// F04 distribution-guard census and DownloadSummaries
							// stay blind to WS-lane download bytes.
							s.downloadSessions.AddBytes(cs.uuid, int64(len(b)))
							return true
						})
						if written >= n {
							if err := writeWSFrameBinary(c, one); err != nil {
								dlConn.End() // interrupted mid-answer: bracket ends before the completion event
								s.emit(EventDlInterrupted, map[string]any{
									"ip": ip, "port": sport, "uuid": cs.uuid,
									"bytes": written, "requested": n, "lane": "ws",
									"error": true, "elapsed_ms": time.Since(t0).Milliseconds(),
								})
								return
							}
						}
					} else {
						written = s.sendDownloadTo(n, func(b []byte) bool {
							if writeWSFrameBinary(c, b) != nil {
								return false
							}
							s.downloadSessions.AddBytes(cs.uuid, int64(len(b)))
							return true
						})
					}
					s.ipStats.RecordTransfer(ip, written, 0)
					ev := map[string]any{
						"ip": ip, "port": sport, "uuid": cs.uuid,
						"bytes": written, "requested": n, "lane": "ws",
						"elapsed_ms": time.Since(t0).Milliseconds(),
					}
					dlConn.End() // defect A: end bracket first, completion event after
					if written >= n {
						s.emit(EventDownload, ev)
					} else {
						ev["error"] = true
						s.emit(EventDlInterrupted, ev)
					}
					continue
				}
			}
			writeWSFrame(c, []byte("ERROR\n"))
			continue
		}
		// UPLOAD_STATS over WS (V20 web-client lane): the arg form streams
		// JSON text frames and closes with code 1000 (verified production
		// 2026-11-27); argless / no-session answers ERROR. Intercepted BEFORE
		// dispatch so the stream is framed and the close is a WS close frame.
		if cmd == "UPLOAD_STATS" || strings.HasPrefix(cmd, "UPLOAD_STATS ") {
			if f := strings.Fields(cmd); len(f) >= 3 {
				if dur, interval, idx, ok := parseUploadStatsArgs(f); ok && cs.uuid != "" {
					local, remote := connEndpoints(c)
					if s.startUploadStatsWS(cs, cs.uuid, dur, interval, idx, local, remote,
						func(l string) bool { return writeWSFrame(c, []byte(l+"\n")) == nil },
						func() { writeWSClose(c, 1000) }) {
						continue
					}
				}
			}
			writeWSFrame(c, []byte("ERROR\n"))
			continue
		}
		reply, mute, _ := s.dispatchCommand(c, br, cmd, cs)
		if mute {
			return
		}
		if len(reply) > 0 {
			if reply[len(reply)-1] == '\n' {
				// V21 differential (F1d, 2026-12-15): the official's WS reply
				// frames strip the trailing newline for HELLO, CAPABILITIES,
				// SERVERID and UPTIME; PONG/YOURIP/ERROR/OK and the
				// UPLOAD_STATS JSON lines keep it (F1d + production
				// transcripts 2026-11-26).
				r := string(reply)
				if strings.HasPrefix(r, "HELLO ") ||
					strings.HasPrefix(r, "CAPABILITIES") ||
					strings.HasPrefix(r, "SERVERID ") ||
					strings.HasPrefix(r, "UPTIME ") {
					reply = reply[:len(reply)-1]
				}
			}
			if err := writeWSFrame(c, reply); err != nil {
				return
			}
		}
	}
}

// errFrameTooBig marks a frame payload above the effective frame limit.
var errFrameTooBig = fmt.Errorf("websocket frame too big")

// wsSingleFrameMax bounds the single-frame WS DOWNLOAD assembly (V21 F1e:
// the official emits the whole payload as ONE binary frame - observed
// 10 KB/300 KB/1 MB single frames).
const wsSingleFrameMax = 16 << 20

func readWSFrame(c net.Conn, limit int) (payload []byte, opcode byte, fin bool, err error) {
	var hdr [2]byte
	if _, err := io.ReadFull(c, hdr[:]); err != nil {
		return nil, 0, false, err
	}
	fin = hdr[0]&0x80 != 0
	op := hdr[0] & 0x0f
	masked := hdr[1]&0x80 != 0
	plen := int64(hdr[1] & 0x7f)
	switch plen {
	case 126:
		var ext [2]byte
		if _, err := io.ReadFull(c, ext[:]); err != nil {
			return nil, 0, false, err
		}
		plen = int64(binary.BigEndian.Uint16(ext[:]))
	case 127:
		var ext [8]byte
		if _, err := io.ReadFull(c, ext[:]); err != nil {
			return nil, 0, false, err
		}
		plen = int64(binary.BigEndian.Uint64(ext[:]))
	}
	// V49-N1 (security, 2026-12-27): a 64-bit extended length with the high
	// bit set converts to a NEGATIVE int64 — it slipped past the old
	// `plen > int64(limit)` check (negative never exceeds the limit) and
	// reached make([]byte, plen), panicking the serving goroutine and
	// KILLING the whole daemon (no recover() on the path). Frame lengths
	// >= 2^63 are protocol garbage: reject them exactly like an oversized
	// frame (RST, no reply) instead of allocating.
	if plen < 0 || plen > int64(limit) {
		return nil, 0, false, errFrameTooBig
	}
	var mask [4]byte
	if masked {
		if _, err := io.ReadFull(c, mask[:]); err != nil {
			return nil, 0, false, err
		}
	}
	buf := make([]byte, plen)
	if plen > 0 {
		if _, err := io.ReadFull(c, buf); err != nil {
			return nil, 0, false, err
		}
	}
	if masked {
		for i := range buf {
			buf[i] ^= mask[i%4]
		}
	}
	return buf, op, fin, nil
}

func writeWSFrame(c net.Conn, data []byte) error {
	return writeWSFrameOp(c, 0x1, data) // FIN + text
}

// writeWSFrameBinary writes one FIN BINARY frame (the DOWNLOAD payload lane
// — the framed twin of the TCP byte stream; verified upstream framing).
func writeWSFrameBinary(c net.Conn, data []byte) error {
	return writeWSFrameOp(c, 0x2, data) // FIN + binary
}

// writeWSClose sends a WS close frame with the given status code (opcode
// 0x8; UPLOAD_STATS streams close with code 1000 — verified production).
func writeWSClose(c net.Conn, code int) error {
	return writeWSFrameOp(c, 0x8, []byte{byte(code >> 8), byte(code)})
}

func writeWSFrameOp(c net.Conn, op byte, data []byte) error {
	hdr := []byte{0x80 | op} // FIN + op
	n := len(data)
	switch {
	case n < 126:
		hdr = append(hdr, byte(n))
	case n < 65536:
		hdr = append(hdr, 126, byte(n>>8), byte(n))
	default:
		hdr = append(hdr, 127)
		var ext [8]byte
		binary.BigEndian.PutUint64(ext[:], uint64(n))
		hdr = append(hdr, ext[:]...)
	}
	if _, err := c.Write(hdr); err != nil {
		return err
	}
	_, err := c.Write(data)
	return err
}

func wsAcceptHash(key string) string {
	h := sha1.New()
	h.Write([]byte(key + wsMagicGUID))
	return base64.StdEncoding.EncodeToString(h.Sum(nil))
}

// resetConn forcibly closes with RST semantics (SetLinger(0)).
func resetConn(c net.Conn) {
	if tc, ok := c.(*net.TCPConn); ok {
		tc.SetLinger(0)
	}
	c.Close()
}
