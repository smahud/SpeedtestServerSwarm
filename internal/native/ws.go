package native

import (
	"bufio"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"io"
	"net"
	"strings"
	"time"
)

// wsMagicGUID is the RFC 6455 handshake constant.
const wsMagicGUID = "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"

// WSFrameLimitBytes mirrors OoklaServer.websocket.frameSizeLimitBytes
// (default 5 MiB; a frame above it resets the TCP connection — verified).
const WSFrameLimitBytes = 5 * 1024 * 1024

// serveNetGaugeWS runs the NetGauge command protocol over WebSocket frames
// after the HTTP upgrade (upstream parity: ONE command per frame — extra
// lines in a frame are discarded; QUIT replies ERROR and keeps the session;
// no three-strikes; oversized frame resets the connection).
func (s *Server) serveNetGaugeWS(c net.Conn, br *bufio.Reader, reqLine string) {
	defer c.Close()
	// minimal HTTP header parse for the upgrade request
	headers := make(map[string]string)
	headers["reqline"] = reqLine
	for {
		line, err := readLineRaw(br, s.cfg.MaxLineBytes)
		if err != nil {
			return
		}
		if line == "" || line == "\r" {
			break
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
	key := headers["sec-websocket-key"]
	accept := wsAcceptHash(key)
	fmt.Fprintf(c, "HTTP/1.1 101 Switching Protocols\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Accept: %s\r\n\r\n", accept)

	remoteIP := ""
	if ra := c.RemoteAddr(); ra != nil {
		remoteIP = normalizeIP(ra.String())
	}
	if allowed, reason := s.ipStats.RecordConnection(remoteIP); !allowed {
		s.emit(EventRefused, map[string]any{"ip": remoteIP, "reason": reason, "lane": "ws"})
		return
	}
	s.emit(EventWsOpen, map[string]any{"ip": remoteIP})
	defer s.ipStats.RecordClose(remoteIP)
	cs := &connState{} // per-connection session identity (V17 exact correlation; V16-16 attribution)

	for {
		if err := c.SetDeadline(time.Now().Add(time.Duration(s.cfg.MaxConnectionSeconds) * time.Second)); err != nil {
			return
		}
		payload, opcode, err := readWSFrame(c)
		if err != nil {
			if err == errFrameTooBig {
				// verified: payload > frameSizeLimitBytes -> no reply, no close
				// frame, the TCP connection is RESET (ECONNRESET client-side).
				s.emit(EventWsOversize, map[string]any{"ip": remoteIP, "limit": WSFrameLimitBytes})
				resetConn(c)
			}
			return
		}
		_ = opcode
		if len(payload) == 0 {
			continue
		}
		// one command per frame: take the FIRST line; frames without a
		// newline are complete commands by themselves (verified rev 4).
		cmd := string(payload)
		if i := strings.IndexByte(cmd, '\n'); i >= 0 {
			cmd = cmd[:i]
		}
		cmd = strings.TrimSuffix(cmd, "\r")
		if cmd == "" {
			continue
		}
		// QUIT over WS: reply ERROR, session stays open (verified rev 4).
		if cmd == "QUIT" {
			writeWSFrame(c, []byte("ERROR\n"))
			continue
		}
		reply, mute, _ := s.dispatchCommand(c, br, cmd, cs)
		if mute {
			return
		}
		if len(reply) > 0 {
			if err := writeWSFrame(c, reply); err != nil {
				return
			}
		}
	}
}

// errFrameTooBig marks a frame payload above WSFrameLimitBytes.
var errFrameTooBig = fmt.Errorf("websocket frame too big")

func readWSFrame(c net.Conn) (payload []byte, opcode byte, err error) {
	var hdr [2]byte
	if _, err := io.ReadFull(c, hdr[:]); err != nil {
		return nil, 0, err
	}
	fin := hdr[0]&0x80 != 0
	_ = fin
	op := hdr[0] & 0x0f
	masked := hdr[1]&0x80 != 0
	plen := int64(hdr[1] & 0x7f)
	switch plen {
	case 126:
		var ext [2]byte
		if _, err := io.ReadFull(c, ext[:]); err != nil {
			return nil, 0, err
		}
		plen = int64(binary.BigEndian.Uint16(ext[:]))
	case 127:
		var ext [8]byte
		if _, err := io.ReadFull(c, ext[:]); err != nil {
			return nil, 0, err
		}
		plen = int64(binary.BigEndian.Uint64(ext[:]))
	}
	if plen > WSFrameLimitBytes {
		return nil, 0, errFrameTooBig
	}
	var mask [4]byte
	if masked {
		if _, err := io.ReadFull(c, mask[:]); err != nil {
			return nil, 0, err
		}
	}
	buf := make([]byte, plen)
	if plen > 0 {
		if _, err := io.ReadFull(c, buf); err != nil {
			return nil, 0, err
		}
	}
	if masked {
		for i := range buf {
			buf[i] ^= mask[i%4]
		}
	}
	return buf, op, nil
}

func writeWSFrame(c net.Conn, data []byte) error {
	hdr := []byte{0x81} // FIN + text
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
