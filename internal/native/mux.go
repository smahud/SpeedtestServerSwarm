package native

import (
	"bufio"
	"context"
	"crypto/tls"
	"sync/atomic"
	"errors"
	"fmt"
	"net"
	"strings"
	"time"
)

// ErrClosed is returned when ListenAndServe is called after Close.
var ErrClosed = errors.New("native: server closed")

// ListenAndServe binds all configured TCP ports (with the NetGauge/TLS/HTTP
// multiplexer) and one UDP responder per TCP port, then serves until Close.
func (s *Server) ListenAndServe(ctx context.Context) error {
	if err := s.initUUID(); err != nil {
		return err
	}
	go s.lossGC()
	for _, port := range s.cfg.Ports {
		addr := fmt.Sprintf(":%d", port)
		l, err := net.Listen("tcp", addr)
		if err != nil {
			s.closeAll()
			return fmt.Errorf("tcp bind %s: %w", addr, err)
		}
		s.listeners = append(s.listeners, l)
		uc, err := net.ListenPacket("udp", addr)
		if err != nil {
			s.closeAll()
			return fmt.Errorf("udp bind %s: %w", addr, err)
		}
		s.udps = append(s.udps, uc.(*net.UDPConn))
		go s.ServeUDP(uc.(*net.UDPConn))
		s.wg.Add(1)
		go s.acceptLoop(l)
	}
	<-ctx.Done()
	s.Close()
	return nil
}

func (s *Server) acceptLoop(l net.Listener) {
	defer s.wg.Done()
	for {
		c, err := l.Accept()
		if err != nil {
			select {
			case <-s.closed:
				return
			default:
			}
			if ne, ok := err.(net.Error); ok && ne.Temporary() {
				time.Sleep(10 * time.Millisecond)
				continue
			}
			return
		}
		go s.muxConn(c)
	}
}

// muxConn demultiplexes the first data bytes:
// 0x16 + TLS configured -> TLS-wrapped NetGauge; HTTP method prefix ->
// HTTP; otherwise plaintext NetGauge. (Upstream parity.)
func (s *Server) muxConn(c net.Conn) {
	tc := c.(*net.TCPConn)
	_ = tc.SetNoDelay(true)
	if s.cfg.MaxConnections > 0 && !s.acquireConn() {
		c.Close()
		return
	}
	defer s.releaseConn()

	br := bufio.NewReaderSize(c, 4096)
	first, err := br.Peek(1)
	if err != nil {
		c.Close()
		return
	}
	if first[0] == 0x16 && s.tlsConf != nil {
		tlsConn := tls.Server(c, s.tlsConf)
		if err := tlsConn.Handshake(); err != nil {
			tlsConn.Close()
			return
		}
		// after TLS, the same multiplexer applies to the plaintext stream
		s.muxPlain(tlsConn)
		return
	}
	s.muxPlain(bufioConn{c, br})
}

type bufioConn struct {
	net.Conn
	br *bufio.Reader
}

func (b bufioConn) Read(p []byte) (int, error) { return b.br.Read(p) }

// muxPlain handles a plaintext stream: HTTP method prefix -> HTTP handler;
// otherwise NetGauge engine. Peek must not block on short NetGauge lines
// ("HI\n" is only 3 bytes): peek one byte first, then use buffered data.
func (s *Server) muxPlain(c net.Conn) {
	br := bufio.NewReaderSize(c, 64<<10)
	head, err := peekAvailable(br, 8)
	if err != nil && len(head) == 0 {
		c.Close()
		return
	}
	if isHTTPMethod(head) {
		if s.cfg.HTTPHandler != nil {
			s.cfg.HTTPHandler(bufioConn{c, br})
		} else {
			c.Close()
		}
		return
	}
	s.serveNetGaugeReader(c, br)
}

// peekAvailable returns up to n bytes without blocking beyond the first
// byte: Peek(1) blocks until one byte arrives, then Buffered() tells how
// much more is already available without another read.
func peekAvailable(br *bufio.Reader, n int) ([]byte, error) {
	b, err := br.Peek(1)
	if err != nil {
		return b, err
	}
	avail := br.Buffered()
	if avail > n {
		avail = n
	}
	if avail <= 1 {
		return b, nil
	}
	return br.Peek(avail)
}

func isHTTPMethod(head []byte) bool {
	for _, m := range []string{"GET ", "POST ", "HEAD ", "PUT ", "DELETE ", "OPTIONS ", "PATCH ", "CONNECT "} {
		if len(head) >= len(m) && string(head[:len(m)]) == m {
			return true
		}
	}
	return false
}

// serveNetGaugeReader is serveNetGauge with a pre-buffered reader (bytes
// already consumed by the multiplexer are preserved).
func (s *Server) serveNetGaugeReader(c net.Conn, br *bufio.Reader) {
	defer c.Close()
	var strikes int
	for {
		if err := c.SetDeadline(time.Now().Add(time.Duration(s.cfg.MaxConnectionSeconds) * time.Second)); err != nil {
			return
		}
		raw, err := readLineRaw(br, s.cfg.MaxLineBytes)
		if err != nil {
			return
		}
		if strings.HasPrefix(raw, "GETIP") && raw != "GETIP" {
			return // strict GETIP: mute
		}
		line := raw
		if strings.HasSuffix(line, "\r") {
			line = line[:len(line)-1]
		}
		reply, mute, closeConn := s.dispatchCommand(c, br, line)
		if mute {
			return
		}
		if len(reply) > 0 {
			if _, err := c.Write(reply); err != nil {
				return
			}
		}
		if closeConn {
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

func (s *Server) acquireConn() bool {
	n := atomic.AddInt64(&s.conns, 1)
	if n > s.cfg.MaxConnections {
		atomic.AddInt64(&s.conns, -1)
		return false
	}
	return true
}

func (s *Server) releaseConn() { atomic.AddInt64(&s.conns, -1) }

func (s *Server) closeAll() {
	for _, l := range s.listeners {
		l.Close()
	}
	for _, u := range s.udps {
		u.Close()
	}
	close(s.closed)
}

// Close stops all listeners and UDP responders.
func (s *Server) Close() {
	s.closeMu.Lock()
	defer s.closeMu.Unlock()
	if !s.closeDone {
		s.closeDone = true
		close(s.closed)
	}
}

