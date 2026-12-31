package native

import (
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"
)

// registerSession records a session UUID (from HI <uuid>) with its source IP.
func (s *Server) registerSession(uuid string, remote net.Addr) {
	// V68: a session REGISTERED is a measurement session CREATED — the
	// real registry's earliest touch (the lanes keep touching it as
	// payload/probes flow).
	s.msessions.Touch(uuid)
	ip := stripPort(remote.String())
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.sessions[uuid]; !ok {
		if len(s.sessions) >= maxLossSessions {
			s.evictOldestLocked()
		}
		if s.perIP[ip] >= int64(s.cfg.PerIPSessionCap) {
			return // per-IP bound: refuse extra session
		}
		s.sessions[uuid] = &lossSession{uuid: uuid, ip: ip, last: time.Now()}
		s.perIP[ip]++
		s.ipOrder[ip] = append(s.ipOrder[ip], time.Now())
	}
}

// bindLossAnchor arms exact loss accounting for the UUID the LOSS TCP
// connection itself announced (V17 §5 / V16-02: the connection that sends
// INITPLOSS has already sent `HI <uuid>` — that UUID is the exact session
// identity for PLOSS, replacing latest-by-IP/global-latest heuristics).
func (s *Server) bindLossAnchor(uuid string, remote net.Addr) {
	ip := stripPort(remote.String())
	s.mu.Lock()
	defer s.mu.Unlock()
	sess, ok := s.sessions[uuid]
	if !ok {
		if len(s.sessions) >= maxLossSessions {
			s.evictOldestLocked()
		}
		if s.perIP[ip] >= int64(s.cfg.PerIPSessionCap) {
			return
		}
		sess = &lossSession{uuid: uuid, ip: ip, last: time.Now()}
		s.sessions[uuid] = sess
		s.perIP[ip]++
		s.ipOrder[ip] = append(s.ipOrder[ip], time.Now())
	}
	sess.mu.Lock()
	sess.armed = true
	sess.last = time.Now()
	sess.mu.Unlock()
}

// touchSession arms loss accounting for the latest session of this IP
// (LEGACY fallback only — used when a connection never announced a UUID).
func (s *Server) touchSession(remote net.Addr) {
	ip := stripPort(remote.String())
	s.mu.Lock()
	defer s.mu.Unlock()
	var latest *lossSession
	var latestLast time.Time
	for _, sess := range s.sessions {
		if sess.ip == ip {
			sess.mu.Lock()
			last := sess.last
			sess.mu.Unlock()
			if latest == nil || last.After(latestLast) {
				latest, latestLast = sess, last
			}
		}
	}
	if latest != nil {
		latest.mu.Lock()
		latest.armed = true
		latest.last = time.Now()
		latest.mu.Unlock()
	}
}

// sessionLossStats returns the LOCAL stats of the exact session UUID.
func (s *Server) sessionLossStats(uuid string) (count, dupes, maxSeq int64, ok bool) {
	s.mu.Lock()
	sess, has := s.sessions[uuid]
	s.mu.Unlock()
	if !has {
		return 0, 0, 0, false
	}
	sess.mu.Lock()
	defer sess.mu.Unlock()
	return sess.count, sess.dupes, sess.maxSeq, true
}

// mergedLossStats answers PLOSS for an exact session UUID: this worker's
// local accounting merged with the summaries other workers reported for
// the SAME UUID (metadata-only coordination, V17 §5; the RemoteLossLookup
// hook is wired by the daemon to the Swarm controller's aggregation). A
// missing/failed remote lookup degrades to local-only — never to a relay.
func (s *Server) mergedLossStats(uuid string) (count, dupes, maxSeq int64, remoteMerged bool) {
	count, dupes, maxSeq, _ = s.sessionLossStats(uuid)
	if s.cfg.RemoteLossLookup != nil {
		if rc, rd, rm, ok := s.cfg.RemoteLossLookup(uuid); ok {
			count += rc
			dupes += rd
			if rm > maxSeq {
				maxSeq = rm
			}
			remoteMerged = true
		}
	}
	return count, dupes, maxSeq, remoteMerged
}

// latestLossStatsForIP returns (count, dupes, maxSeq) of the most recently
// active session FROM THE REQUESTING PEER'S OWN IP (LEGACY fallback for
// UUID-less connections).
//
// V49-N4 (cross-session leak, 2026-12-27): the previous global-latest
// scan answered a UUID-less PLOSS with ANOTHER client's loss numbers —
// any probe connection could read the counters of whichever session
// happened to be most recently active fleet-wide on that node, and the
// emitted event mode ("ip-latest-fallback") already described an
// IP-filtered semantic the code did not implement. The fallback now
// filters by the requesting connection's source IP (registerSession and
// peerIP share the same host normalization), so the degenerate legacy
// path can only ever observe the requester's own sessions.
func (s *Server) latestLossStatsForIP(ip string) (int64, int64, int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var latest *lossSession
	var latestLast time.Time
	for _, sess := range s.sessions {
		sess.mu.Lock()
		last, sip := sess.last, sess.ip
		sess.mu.Unlock()
		if sip != ip {
			continue
		}
		if latest == nil || last.After(latestLast) {
			latest, latestLast = sess, last
		}
	}
	if latest == nil {
		return 0, 0, 0
	}
	latest.mu.Lock()
	defer latest.mu.Unlock()
	return latest.count, latest.dupes, latest.maxSeq
}

// LossSummaries exports the per-session loss accounting snapshots for the
// swarm agent's heartbeat metadata (bounded; most recent first). This is
// the cross-worker coordination surface required by V17 §5 — READ-ONLY,
// metadata-only; no measurement payload ever moves through it.
func (s *Server) LossSummaries(limit int) []LossSummary {
	if limit <= 0 || limit > 64 {
		limit = 16
	}
	s.mu.Lock()
	list := make([]*lossSession, 0, len(s.sessions))
	for _, sess := range s.sessions {
		list = append(list, sess)
	}
	s.mu.Unlock()
	// F06 (audit 2026-12-16): snapshot `last` under the session's own
	// mutex — the previous sort read it unlocked while udpCount writes
	// it under sess.mu (race).
	lasts := make([]time.Time, len(list))
	for i, sess := range list {
		sess.mu.Lock()
		lasts[i] = sess.last
		sess.mu.Unlock()
	}
	// most recent first (insertion sort; the session set is bounded)
	for i := 1; i < len(list); i++ {
		cur, curLast := list[i], lasts[i]
		j := i - 1
		for j >= 0 && lasts[j].Before(curLast) {
			list[j+1], lasts[j+1] = list[j], lasts[j]
			j--
		}
		list[j+1], lasts[j+1] = cur, curLast
	}
	if len(list) > limit {
		list = list[:limit]
	}
	out := make([]LossSummary, 0, len(list))
	for _, sess := range list {
		sess.mu.Lock()
		out = append(out, LossSummary{
			UUID:   sess.uuid,
			IP:     sess.ip,
			Count:  sess.count,
			Dupes:  sess.dupes,
			MaxSeq: sess.maxSeq,
			Armed:  sess.armed,
			Last:   sess.last.Unix(),
		})
		sess.mu.Unlock()
	}
	return out
}

func (s *Server) evictOldestLocked() {
	var oldestKey string
	var oldest time.Time
	first := true
	for k, sess := range s.sessions {
		sess.mu.Lock()
		last := sess.last
		sess.mu.Unlock()
		if first || last.Before(oldest) {
			oldestKey, oldest, first = k, last, false
		}
	}
	if oldestKey != "" {
		sess := s.sessions[oldestKey]
		delete(s.sessions, oldestKey)
		if s.perIP[sess.ip] > 0 {
			s.perIP[sess.ip]--
		}
		if len(s.ipOrder[sess.ip]) > 0 {
			s.ipOrder[sess.ip] = s.ipOrder[sess.ip][1:]
		}
	}
}

func stripPort(addr string) string {
	if host, _, err := net.SplitHostPort(addr); err == nil {
		return host
	}
	return addr
}

// peerPort returns the remote UDP/TCP port of an address (0 when absent).
func peerPort(addr net.Addr) int {
	if _, port, err := net.SplitHostPort(addr.String()); err == nil {
		if p, err := strconv.Atoi(port); err == nil {
			return p
		}
	}
	return 0
}

// udpLossBufferSize is the deep loss-socket queue budget (V66 P0-6.3:
// the "UDP socket queue" root-cause class). The official client derives
// its packetLoss figure from the LOSS/RECV round-trip on this socket;
// under heavy serving load the kernel defaults (~212 KB) drop both loss
// datagrams and RECV replies in the socket queues — measured as 21%
// "packet loss" by the official CLI on the busiest lab combination
// while every datagram the daemon handled was accounted perfectly. 4 MiB
// absorbs the burst without touching the protocol, the replies or the
// accounting (bounded, best-effort — the OS may clamp it further).
const udpLossBufferSize = 4 << 20

// tuneUDPBuffers deepens ONE UDP loss socket's queues. Best-effort by
// design: a host that clamps rmem_max/wmem_max keeps its own bound and
// the error is surfaced to the caller for a one-line log — serving
// continues with the system defaults (never fatal).
func tuneUDPBuffers(c *net.UDPConn) error {
	if c == nil {
		return nil
	}
	if err := c.SetReadBuffer(udpLossBufferSize); err != nil {
		return fmt.Errorf("read buffer: %w", err)
	}
	if err := c.SetWriteBuffer(udpLossBufferSize); err != nil {
		return fmt.Errorf("write buffer: %w", err)
	}
	return nil
}

// ServeUDP answers UDP loss datagrams on one socket (upstream parity)://
//
//	"LOSS <timer> <seq> <uuid>"                -> counted, no reply
//	"LOSS <timer> <seq> <uuid> <clientTimer>"  -> "RECV <seq> <clientTimer> [<count> <seq> <dupes>]\n"
//
// Sessions auto-register from client UUIDs; datagrams from a different IP
// than the session owner are dropped (anti-spoof). Invalid UUID or wrong
// field count: silently dropped.
//
// V17 §5/§12.1 attribution: every datagram emits a udp_loss event carrying
// the session UUID, source port, sequence number, echo classification and
// the RECV write result — the per-flow evidence the acceptance harness
// uses to prove which worker terminated each UDP flow and that every
// RECV answer came from the flow's own worker (never a relay).
func (s *Server) ServeUDP(conn *net.UDPConn) {
	buf := make([]byte, udpMaxDatagram)
	for {
		n, addr, err := conn.ReadFromUDP(buf)
		if err != nil {
			return
		}
		if n <= 0 || n > udpMaxDatagram {
			continue
		}
		// V62 Part 10 (independent subsystem lifecycle): the overlay's
		// classifier runs BEFORE the serving gate. WireGuard/STUN/relay
		// datagrams are COORDINATION, not measurement — a node that is
		// temporarily not eligible to serve measurement keeps its swarm
		// networking (the gate closes the Ookla lane below, unchanged:
		// gated measurement datagrams are still dropped).
		if s.cfg.WGDemux != nil && s.cfg.WGDemux.Intercept(buf[:n], addr) {
			continue
		}
		if s.gate != nil {
			if ok, _ := s.gate(); !ok {
				continue // F02: drop MEASUREMENT datagrams while gated (overlay above already flowed)
			}
		}
		if s.IsSuspended() {
			// V62 Part 10: the socket stays bound for the overlay through a
			// measurement suspension — the Ookla loss lane is closed (no
			// answer, the pinned B6-observable) while coordination flows.
			continue
		}
		line := strings.TrimRight(string(buf[:n]), "\n")
		fields := strings.Fields(line)
		if len(fields) != 4 && len(fields) != 5 {
			continue
		}
		if fields[0] != "LOSS" {
			continue
		}
		uuid := fields[3]
		seq := fields[2]
		echo := len(fields) == 5
		sport := 0
		ip := ""
		if addr != nil {
			sport = peerPort(addr)
			ip = addr.IP.String()
		}
		if !validUUID(uuid) {
			s.emit(EventUdpLoss, map[string]any{
				"ip": ip, "port": sport, "uuid": "", "seq": seq,
				"echo": echo, "recv": "dropped-invalid-uuid", "bytes": n,
			})
			continue
		}
		if !echo {
			s.udpCount(seq, uuid, ip)
			s.emit(EventUdpLoss, map[string]any{
				"ip": ip, "port": sport, "uuid": uuid, "seq": seq,
				"echo": false, "recv": "none", "bytes": n,
			})
			continue
		}
		count, dupes, _ := s.udpCount(seq, uuid, ip)
		out := fmt.Sprintf("RECV %s %s [%d %s %d]\n", seq, fields[4], count, seq, dupes)
		wn, werr := conn.WriteToUDP([]byte(out), addr)
		recv := "ok"
		if werr != nil {
			recv = "error:" + werr.Error()
		}
		s.emit(EventUdpLoss, map[string]any{
			"ip": ip, "port": sport, "uuid": uuid, "seq": seq,
			"echo": true, "recv": recv, "bytes": n, "recv_bytes": wn,
		})
	}
}

// udpCount updates loss counters for a session UUID from source ip and
// returns (count, dupes, maxSeq).
func (s *Server) udpCount(seqStr, uuid, ip string) (count, dupes, maxSeq int64) {
	seq, _ := strconv.ParseInt(seqStr, 10, 64)
	s.mu.Lock()
	sess, ok := s.sessions[uuid]
	if !ok {
		if len(s.sessions) < maxLossSessions && s.perIP[ip] < int64(s.cfg.PerIPSessionCap) {
			sess = &lossSession{uuid: uuid, ip: ip, last: time.Now()}
			s.sessions[uuid] = sess
			s.perIP[ip]++
			s.ipOrder[ip] = append(s.ipOrder[ip], time.Now())
		}
	}
	if sess == nil {
		s.mu.Unlock()
		return 0, 0, 0
	}
	if sess.ip != ip {
		s.mu.Unlock() // spoof guard
		return 0, 0, 0
	}
	s.mu.Unlock()
	// V68: an armed loss probe flowing IS session activity — touch the
	// REAL measurement-session registry (activity, not loss accounting,
	// is what the registry records; see sessions.go).
	s.msessions.Touch(sess.uuid)
	sess.mu.Lock()
	defer sess.mu.Unlock()
	sess.count++
	sess.last = time.Now()
	if seq <= sess.maxSeq {
		sess.dupes++
	} else {
		sess.maxSeq = seq
	}
	return sess.count, sess.dupes, sess.maxSeq
}

// GC periodically expires idle sessions.
func (s *Server) lossGC() {
	for {
		time.Sleep(60 * time.Second)
		select {
		case <-s.closed:
			return
		default:
		}
		s.mu.Lock()
		now := time.Now()
		for uuid, sess := range s.sessions {
			// F06 (audit 2026-12-16): read sess.last under the session's
			// own mutex (udpCount writes it under sess.mu).
			sess.mu.Lock()
			last := sess.last
			sess.mu.Unlock()
			if now.Sub(last) > lossGCAfter {
				delete(s.sessions, uuid)
				if s.perIP[sess.ip] > 0 {
					s.perIP[sess.ip]--
				}
				if len(s.ipOrder[sess.ip]) > 0 {
					s.ipOrder[sess.ip] = s.ipOrder[sess.ip][1:]
				}
			}
		}
		s.mu.Unlock()
	}
}
