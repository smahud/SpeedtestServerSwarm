package native

import (
	"bufio"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"log"
	"net"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

// ErrClosed is returned when ListenAndServe is called after Close.
var ErrClosed = errors.New("native: server closed")

// ListenAndServe binds all configured TCP ports (with the NetGauge/TLS/HTTP
// multiplexer) and the independent UDP responder set. TCP and UDP honor
// their OWN port lists (official OoklaServer.tcpPorts/udpPorts semantics;
// an empty UDPPorts falls back to the same set as TCP — the supported
// same-set configuration). Fail-closed: any bind failure aborts startup.
func (s *Server) ListenAndServe(ctx context.Context) error {
	if err := s.initUUID(); err != nil {
		return err
	}
	go s.lossGC()
	go s.ipStatsGC()
	s.msessions.StartPeriodicGC() // V70 P0.4: background session-registry sweeper
	if s.suspended {
		// V33 Phase 4 + V62 Part 10: start-suspended (durable drain restored
		// before the server was built). The MEASUREMENT ports are never
		// opened: TCP refuses from the first moment, not
		// accepted-then-idle (B6), and the UDP loss lane is gated closed.
		// The UDP SOCKET itself still binds when an overlay demux is wired
		// — the WireGuard coordination subsystem keeps its transport
		// through a measurement drain (the swarm network survives a node
		// that is temporarily not eligible to serve; the Ookla lane on
		// that socket stays dropped until Resume).
		if s.cfg.WGDemux != nil {
			s.closeMu.Lock()
			err := s.bindUDPLocked()
			s.closeMu.Unlock()
			if err != nil {
				s.Close()
				return err
			}
		}
		s.emit(EventServingGate, map[string]any{"allowed": false, "reason": "start-suspended:durable-drain"})
	} else {
		s.closeMu.Lock()
		err := s.bindAllLocked()
		s.closeMu.Unlock()
		if err != nil {
			s.Close()
			return err
		}
		// all TCP+UDP listeners bound: the native plane is READY (F29 signal)
		s.ready.Store(true)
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

// ipStatsGC prunes idle per-IP statistics at the configured
// ipTracking.gcIntervalMinutes (official default 5 minutes). The property
// was previously parsed and transported but the GC was never scheduled in
// production (V20 finding; now operational parity).
func (s *Server) ipStatsGC() {
	interval := s.cfg.IpTracking.GcIntervalMinutes
	if interval <= 0 {
		interval = 5
	}
	t := time.NewTicker(time.Duration(interval) * time.Minute)
	defer t.Stop()
	for {
		select {
		case <-s.closed:
			return
		case <-t.C:
			s.ipStats.GC()
		}
	}
}

// muxConn demultiplexes the first data bytes:
// 0x16 + TLS configured -> TLS-wrapped NetGauge; HTTP method prefix ->
// HTTP; otherwise plaintext NetGauge. (Upstream parity.)
func (s *Server) muxConn(c net.Conn) {
	// Remote endpoint FIRST — both the F02 serving gate and the per-IP
	// admission need it, and the gate decision must not depend on ANY
	// client input (nothing is read before the gate runs).
	remoteIP := ""
	remotePort := 0
	if ra := c.RemoteAddr(); ra != nil {
		remoteIP = normalizeIP(ra.String())
		if host, port, err := net.SplitHostPort(ra.String()); err == nil {
			remoteIP = host
			if p, err := strconv.Atoi(port); err == nil {
				remotePort = p
			}
		}
	}
	// F02 fail-closed serving gate: when wired, EVERY measurement entry
	// path on this listener (TLS/HTTP/WS/NetGauge — the gate runs before
	// the first read, so the lane never matters) is refused until the
	// callback reports allowed=true. The control plane stays alive; the
	// silent close mirrors the admission-refusal wire shape.
	if s.gate != nil {
		if ok, reason := s.gate(); !ok {
			s.emit(EventServingGate, map[string]any{"ip": remoteIP, "port": remotePort, "allowed": false, "reason": reason})
			c.Close()
			return
		}
	}
	tc := c.(*net.TCPConn)
	_ = tc.SetNoDelay(true)
	// per-IP admission (OoklaServer.ipTracking parity): refused conns die
	// silently like the reference (no reply on the wire).
	if allowed, reason := s.ipStats.RecordConnection(remoteIP); !allowed {
		s.emit(EventRefused, map[string]any{"ip": remoteIP, "port": remotePort, "reason": reason})
		c.Close()
		return
	}
	// V17 §12.1: connection-level attribution carries the full client
	// endpoint (ip+port) — the per-flow evidence key for acceptance.
	s.emit(EventConnOpen, map[string]any{"ip": remoteIP, "port": remotePort})
	defer func() {
		s.ipStats.RecordClose(remoteIP)
		s.emit(EventConnClose, map[string]any{"ip": remoteIP, "port": remotePort})
	}()
	if s.cfg.MaxConnections > 0 && !s.acquireConn() {
		c.Close()
		return
	}
	defer s.releaseConn()

	// Upstream parity (ServerCore.onFirst): decide from the FIRST read
	// chunk (one syscall) — TLS ClientHello byte, HTTP method head, else
	// NetGauge. The chunk is prepended to the stream for the next stage.
	//
	// V49-N3 (anti-slowloris): a read deadline bounds accept→first-byte;
	// without it a silent socket holds its MaxConnections slot forever
	// (no deadline existed before the per-lane loops, which only start
	// AFTER this read). Cleared right after the chunk arrives so the
	// per-lane MaxConnectionSeconds loop deadlines take over.
	if s.cfg.FirstByteSeconds > 0 {
		_ = c.SetReadDeadline(time.Now().Add(time.Duration(s.cfg.FirstByteSeconds) * time.Second))
	}
	buf := make([]byte, 4096)
	n, err := c.Read(buf)
	if err != nil || n == 0 {
		c.Close()
		return
	}
	_ = c.SetReadDeadline(time.Time{})
	first := buf[:n]
	if first[0] == 0x16 && s.tlsConf != nil {
		// the first read chunk IS the (start of the) ClientHello — replay it
		// into the TLS layer via MultiReader (upstream unshift parity).
		replayed := &replayConn{Conn: c, head: append([]byte(nil), first...)}
		tlsConn := tls.Server(replayed, s.tlsConf)
		// V49-N3: bound the handshake itself too (a stalled mid-handshake
		// client previously held the slot with no deadline at all).
		if s.cfg.FirstByteSeconds > 0 {
			_ = tlsConn.SetDeadline(time.Now().Add(time.Duration(s.cfg.FirstByteSeconds) * time.Second))
		}
		if err := tlsConn.Handshake(); err == nil {
			s.emit(EventTlsHand, map[string]any{"ip": remoteIP, "proto": tlsConn.ConnectionState().NegotiatedProtocol})
		}
		_ = tlsConn.SetDeadline(time.Time{})
		if h := s.cfg.TLSNextProto[tlsConn.ConnectionState().NegotiatedProtocol]; h != nil {
			h(tlsConn)
			return
		}
		// after TLS, the same multiplexer applies to the plaintext stream
		s.muxPlain(tlsConn)
		return
	}
	if isHTTPHead(first) {
		head := string(first)
		// WS upgrade to /ws: the native WebSocket lane (one command per
		// frame) — handled before the HTTP surface so the engine owns the
		// socket after the 101 handshake.
		if strings.HasPrefix(head, "GET /ws ") || strings.HasPrefix(head, "GET /ws?") {
			br := bufio.NewReaderSize(&prependConn{Conn: c, head: append([]byte(nil), first...)}, 64<<10)
			s.serveNetGaugeWS(c, br, head)
			return
		}
		if s.cfg.HTTPHandler != nil {
			s.cfg.HTTPHandler(&prependConn{Conn: c, head: first})
		} else {
			c.Close()
		}
		return
	}
	s.serveNetGaugeChunk(c, first)
}

type bufioConn struct {
	net.Conn
	br *bufio.Reader
}

func (b bufioConn) Read(p []byte) (int, error) { return b.br.Read(p) }

// Buffered exposes the pre-buffered reader so the HTTP handler can consume
// the request bytes the multiplexer already read (interface matching).
func (b bufioConn) Buffered() *bufio.Reader { return b.br }

// muxPlain handles the TLS-terminated plaintext stream: HTTP method head
// -> HTTP handler; otherwise NetGauge engine. The first chunk read drives
// the decision (upstream parity); the chunk is prepended via io.MultiReader.
func (s *Server) muxPlain(c net.Conn) {
	// V49-N3: the plaintext first chunk gets the same first-byte bound as
	// the outer lane (the TLS handshake deadline was just cleared).
	if s.cfg.FirstByteSeconds > 0 {
		_ = c.SetReadDeadline(time.Now().Add(time.Duration(s.cfg.FirstByteSeconds) * time.Second))
	}
	buf := make([]byte, 4096)
	n, err := c.Read(buf)
	if err != nil || n == 0 {
		c.Close()
		return
	}
	_ = c.SetReadDeadline(time.Time{})
	first := buf[:n]
	if isHTTPHead(first) {
		head := string(first)
		// WS upgrade to /ws: the native WebSocket lane (one command per
		// frame) — handled here, before the HTTP surface, so the engine
		// owns the socket after the 101 handshake.
		if strings.HasPrefix(head, "GET /ws ") || strings.HasPrefix(head, "GET /ws?") || strings.HasPrefix(head, "GET /ws HTTP") {
			br := bufio.NewReaderSize(&prependConn{Conn: c, head: append([]byte(nil), first...)}, 64<<10)
			s.serveNetGaugeWS(c, br, head)
			return
		}
		if s.cfg.HTTPHandler != nil {
			s.cfg.HTTPHandler(&prependConn{Conn: c, head: first})
		} else {
			c.Close()
		}
		return
	}
	s.serveNetGaugeChunk(c, first)
}

// prependConn wraps a conn whose first bytes were already read by the
// multiplexer; the remainder is read from the underlying conn.
type prependConn struct {
	net.Conn
	head []byte
}

// replayConn feeds already-read bytes back to a protocol layer that expects
// to consume them itself (e.g. crypto/tls reading the ClientHello).
type replayConn struct {
	net.Conn
	head []byte
}

func (r *replayConn) Read(b []byte) (int, error) {
	if len(r.head) > 0 {
		n := copy(b, r.head)
		r.head = r.head[n:]
		return n, nil
	}
	return r.Conn.Read(b)
}

func (p *prependConn) Read(b []byte) (int, error) {
	if len(p.head) > 0 {
		n := copy(b, p.head)
		p.head = p.head[n:]
		return n, nil
	}
	return p.Conn.Read(b)
}

// Buffered lets the httpapi handler take over the pending head bytes
// through the same interface the raw handler path uses.
func (p *prependConn) Buffered() *bufio.Reader { return bufio.NewReader(p) }

// isHTTPHead mirrors upstream isHttpHead: method + single space prefix.
func isHTTPHead(b []byte) bool {
	head := string(b[:min(len(b), 10)])
	for _, m := range []string{"GET", "POST", "HEAD", "PUT", "DELETE", "OPTIONS", "PATCH", "CONNECT"} {
		if strings.HasPrefix(head, m+" ") {
			return true
		}
	}
	return false
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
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

// serveNetGaugeChunk serves the NetGauge line protocol with the first
// multiplexer-read chunk prepended to the stream.
func (s *Server) serveNetGaugeChunk(c net.Conn, head []byte) {
	pc := &prependConn{Conn: c, head: append([]byte(nil), head...)}
	s.serveNetGaugeReader(pc, bufio.NewReaderSize(pc, 64<<10))
}

// serveNetGaugeReader is serveNetGauge with a pre-buffered reader (bytes
// already consumed by the multiplexer are preserved).
func (s *Server) serveNetGaugeReader(c net.Conn, br *bufio.Reader) {
	cs := connState{} // per-connection session identity (V17 exact correlation; AUD-35: probe-shape default removed with V33 steering)
	defer c.Close()
	// V49-N2 (guard leak, 2026-12-27): the LIVE TCP lane registers the
	// connection into the distribution guard at HI (dispatchCommand's
	// GuardRegisterConn) but never UNREGISTERED it — only the dead
	// serveNetGauge path and the WS lane carried the defer (run-50210912285
	// class). With STS_DISTRIBUTION_GUARD=1 every TCP HI connection leaked
	// a net.Conn into guardConns forever, pinning dead sessions "live" in
	// the guard census (memory growth + re-kill loops). Mirror the WS
	// lane's guard defer exactly.
	//
	// NOTE (deliberate difference from the WS lane): no cancelStats
	// "conn-end" here — the TCP UPLOAD_STATS stream goroutine self-
	// terminates on its own write failure and the V27-pinned terminal for
	// a mid-stream hangup is "client-close" (netgauge_v27_test.go:185);
	// a conn-end cancel would preempt that pinned observable.
	defer func() {
		if cs.uuid != "" {
			s.GuardUnregisterConn(cs.uuid, c)
		}
	}()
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
		reply, mute, closeConn := s.dispatchCommand(c, br, line, &cs)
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

// unbindLocked closes every currently-bound listener/UDP socket and
// forgets them. closeMu must be held.
func (s *Server) unbindLocked() {
	if s.cfg.WGDemux != nil {
		// V61: the overlay must stop SENDING through sockets that are
		// about to close (suspend/resume/shutdown coherence).
		for _, u := range s.udps {
			s.cfg.WGDemux.DetachUDP(u)
		}
	}
	for _, l := range s.listeners {
		l.Close()
	}
	for _, u := range s.udps {
		u.Close()
	}
	s.listeners = nil
	s.udps = nil
}

// unbindTCPLocked closes ONLY the TCP listeners (V62 Part 10: a measurement
// Suspend keeps the shared UDP socket — the WireGuard overlay keeps its
// coordination transport while the measurement lanes close). closeMu must
// be held.
func (s *Server) unbindTCPLocked() {
	for _, l := range s.listeners {
		l.Close()
	}
	s.listeners = nil
}

// bindTCPLocked binds every configured TCP port WITHOUT starting the
// accept loops (fail-closed on any collision; AUD-34: nothing SERVES
// before the FULL port set — TCP and UDP — is bound; the loops start in
// startAcceptLoopsLocked only after every bind succeeded).
// closeMu must be held.
func (s *Server) bindTCPLocked() error {
	for _, port := range s.cfg.Ports {
		addr := net.JoinHostPort(s.cfg.BindHost, strconv.Itoa(port))
		l, err := net.Listen("tcp", addr)
		if err != nil {
			// undo the partial bind: never leave a port open on failure
			for _, ol := range s.listeners {
				ol.Close()
			}
			s.listeners = nil
			return fmt.Errorf("tcp bind %s: %w", addr, err)
		}
		s.listeners = append(s.listeners, l)
	}
	return nil
}

// startAcceptLoopsLocked begins serving on every bound TCP listener (the
// caller binds FIRST, everything, then serves — AUD-34). closeMu must be
// held.
func (s *Server) startAcceptLoopsLocked() {
	for _, l := range s.listeners {
		s.wg.Add(1)
		go s.acceptLoop(l)
	}
}

// bindAllLocked binds every configured TCP and UDP port first, and only
// after the FULL set is bound does it start the accept loops and UDP
// responders (AUD-34, V34 §6.1: a collision on the LAST port must never
// leave the FIRST port accepting connections during the startup or
// resume window — "bind everything, then serve"). closeMu must be held.
// On error everything bound so far is closed again (fail-closed: never
// serve a partial port set) and nothing is recorded on the server.
func (s *Server) bindAllLocked() error {
	// AUD-34 (bind everything, then serve): the TCP sockets bind first
	// WITHOUT accept loops; the UDP sockets bind next; only when the FULL
	// set is bound do the loops start. A collision on ANY port leaves
	// nothing serving.
	if err := s.bindTCPLocked(); err != nil {
		return err
	}
	if err := s.bindUDPLocked(); err != nil {
		// fail-closed: never serve a partial set — undo the TCP binds
		for _, l := range s.listeners {
			l.Close()
		}
		s.listeners = nil
		return err
	}
	s.startAcceptLoopsLocked()
	return nil
}

// bindUDPLocked binds every configured UDP port (fail-closed) and starts
// the responder loops. V62 Part 10: separated from the TCP path so a
// measurement Suspend keeps the shared socket alive for the WireGuard
// overlay while the Ookla lane is gated. closeMu must be held.
func (s *Server) bindUDPLocked() error {
	udpPorts := s.cfg.UDPPorts
	if len(udpPorts) == 0 {
		udpPorts = s.cfg.Ports
	}
	var udps []*net.UDPConn
	var udpBound []int
	for _, port := range udpPorts {
		addr := net.JoinHostPort(s.cfg.BindHost, strconv.Itoa(port)) // V23 §3.1
		uc, err := net.ListenPacket("udp", addr)
		if err != nil {
			for _, u := range udps {
				u.Close()
			}
			return fmt.Errorf("udp bind %s: %w", addr, err)
		}
		c := uc.(*net.UDPConn)
		// V66 (P0-6.3 root cause, item "UDP socket queue"): deepen the loss
		// socket queues. The official client derives packetLoss from the
		// LOSS/RECV round-trip on this socket; under heavy serving load the
		// default ~212 KB buffers let loss datagrams and RECV replies drop
		// in the kernel queues — measured as 21% "packet loss" by the client
		// on the busiest lab combination (C12) while every datagram the
		// daemon HANDLED was accounted perfectly (evidence V66). Bigger
		// queues absorb the burst; the protocol, replies and accounting
		// are byte-for-byte unchanged (no evaluator/threshold touched).
		// Best-effort: an OS that clamps rmem_max/wmem_max simply keeps its
		// own bound (logged once, never fatal — serving is more important
		// than the buffer depth).
		if err := tuneUDPBuffers(c); err != nil {
			log.Printf("native: udp :%d buffer tuning: %v (continuing with system defaults)", port, err)
		}
		udps = append(udps, c)
		udpBound = append(udpBound, port)
	}
	for _, u := range udps {
		s.udps = append(s.udps, u)
	}
	if s.cfg.WGDemux != nil {
		// V61: share every bound UDP socket with the in-process WireGuard
		// engine (the demux itself only claims the WG port's datagrams).
		for i, u := range udps {
			s.cfg.WGDemux.AttachUDP(udpBound[i], u)
		}
	}
	for _, u := range udps {
		go s.ServeUDP(u)
	}
	return nil
}

// Suspend closes the MEASUREMENT listeners so new TCP connections are
// refused fast (RST) instead of accepted-then-idle (V33 Phase 4; B6/S4).
// V62 Part 10: the shared UDP socket STAYS BOUND for the WireGuard
// coordination overlay (the swarm network must survive a measurement
// drain) — the Ookla UDP lane on it is dropped while suspended (the
// loss-channel probe gets no answer, the B6-observable from the pinned
// test; coordination datagrams keep flowing). In-flight TCP handlers are
// per-connection goroutines: they keep draining and are NOT killed.
// Idempotent; a no-op when already suspended or closed.
func (s *Server) Suspend(reason string) {
	s.ready.Store(false) // F29: readiness is honest through suspension too
	s.closeMu.Lock()
	defer s.closeMu.Unlock()
	if s.closeDone || s.suspended {
		return
	}
	s.unbindTCPLocked()
	if s.cfg.WGDemux == nil {
		// no overlay to keep alive: close the UDP responders too (exact
		// pre-V62 behavior — the loss lane refuses with ICMP unreachable)
		for _, u := range s.udps {
			u.Close()
		}
		s.udps = nil
	}
	s.suspended = true
	s.emit(EventServingGate, map[string]any{"allowed": false, "reason": reason})
}

// IsSuspended reports the measurement-suspension state (V62 Part 10: the
// UDP responder loop drops the Ookla lane while suspended; the overlay's
// classifier ran BEFORE this check and keeps flowing).
func (s *Server) IsSuspended() bool {
	s.closeMu.Lock()
	defer s.closeMu.Unlock()
	return s.suspended
}

// Resume rebinds the measurement TCP listeners after a Suspend (V33 Phase
// 4): the CALLER owns the health preflight — Resume only performs the
// rebind, and reports bind failures instead of serving on a partial port
// set. The UDP socket is NOT rebound (it survived the suspension; V62).
// Idempotent; an error after Close.
func (s *Server) Resume() error {
	s.closeMu.Lock()
	defer s.closeMu.Unlock()
	if s.closeDone {
		return errors.New("native: server closed")
	}
	if !s.suspended {
		return nil
	}
	if err := s.bindTCPLocked(); err != nil {
		return err
	}
	s.startAcceptLoopsLocked()
	if len(s.udps) == 0 {
		// the UDP responders were closed (overlay absent at suspend time,
		// or a pre-V62 close): rebind them now
		if err := s.bindUDPLocked(); err != nil {
			for _, l := range s.listeners {
				l.Close()
			}
			s.listeners = nil
			return err
		}
	}
	s.suspended = false
	s.emit(EventServingGate, map[string]any{"allowed": true, "reason": "resume"})
	s.ready.Store(true) // F29: all listeners bound again
	return nil
}

// Close stops all listeners and UDP responders.
//
// F1 REGRESSION FIX (run 50393120119, v15-lab, 2026-12-18): Close
// previously closed only the `closed` channel — the TCP/UDP listeners
// stayed BOUND. The accept loops kept accepting NEW connections for
// the whole shutdown window (main.go lingers 50 ms after cancel), and
// the lab's R10 evaluator correctly flagged a post-SIGTERM conn_open
// from a peer (evidence: node-2 metrics offset 458448, source 10.99.3.2,
// +40 ms after SIGTERM, 371 µs lifetime, zero payload; artifact
// 17270145493). The listeners must actually CLOSE so new connections
// get RST immediately; in-flight handlers keep draining per-conn.
func (s *Server) Close() {
	s.ready.Store(false) // F29: readiness is honest through shutdown too
	s.closeMu.Lock()
	defer s.closeMu.Unlock()
	if !s.closeDone {
		s.closeDone = true
		s.unbindLocked()
		s.msessions.StopPeriodicGC() // V70 P0.4: stop the session-registry sweeper
		close(s.closed)
	}
}
