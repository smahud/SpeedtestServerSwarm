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
	ip := stripPort(remote.String())
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.sessions[uuid]; !ok {
		if len(s.sessions) >= maxLossSessions {
			s.evictOldestLocked()
		}
		if s.perIP[ip] >= maxSessionsPerIP {
			return // per-IP bound: refuse extra session
		}
		s.sessions[uuid] = &lossSession{uuid: uuid, ip: ip, last: time.Now()}
		s.perIP[ip]++
		s.ipOrder[ip] = append(s.ipOrder[ip], time.Now())
	}
}

// touchSession arms loss accounting for the latest session of this IP.
func (s *Server) touchSession(remote net.Addr) {
	ip := stripPort(remote.String())
	s.mu.Lock()
	defer s.mu.Unlock()
	var latest *lossSession
	for _, sess := range s.sessions {
		if sess.ip == ip {
			if latest == nil || sess.last.After(latest.last) {
				latest = sess
			}
		}
	}
	if latest != nil {
		latest.last = time.Now()
	}
}

// latestLossStats returns (count, dupes, maxSeq) of the most recently active session.
func (s *Server) latestLossStats() (int64, int64, int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var latest *lossSession
	for _, sess := range s.sessions {
		if latest == nil || sess.last.After(latest.last) {
			latest = sess
		}
	}
	if latest == nil {
		return 0, 0, 0
	}
	latest.mu.Lock()
	defer latest.mu.Unlock()
	return latest.count, latest.dupes, latest.maxSeq
}

// armLossSession arms loss accounting for the EXACT session UUID carried
// by the loss TCP connection (V17/V16-02): official clients announce the
// same UUID on the loss connection and in every UDP datagram, so the
// binding is exact — replacing the latest-by-IP heuristic that
// mis-attributed concurrent same-IP sessions (session collision class).
// A spoofed arming from a different IP than the session owner is ignored.
func (s *Server) armLossSession(uuid string, remote net.Addr) {
	if uuid == "" {
		s.touchSession(remote)
		return
	}
	ip := stripPort(remote.String())
	s.mu.Lock()
	defer s.mu.Unlock()
	if sess, ok := s.sessions[uuid]; ok {
		if sess.ip != ip {
			return // spoof guard: only the session owner may arm it
		}
		sess.last = time.Now()
		return
	}
	if len(s.sessions) >= maxLossSessions {
		s.evictOldestLocked()
	}
	if s.perIP[ip] >= maxSessionsPerIP {
		return
	}
	s.sessions[uuid] = &lossSession{uuid: uuid, ip: ip, last: time.Now()}
	s.perIP[ip]++
	s.ipOrder[ip] = append(s.ipOrder[ip], time.Now())
}

// lossStatsFor returns (count, dupes, maxSeq) of the EXACT session (V17/
// V16-02); an empty uuid falls back to the legacy global-latest behavior.
func (s *Server) lossStatsFor(uuid string) (int64, int64, int64) {
	if uuid == "" {
		return s.latestLossStats()
	}
	s.mu.Lock()
	sess, ok := s.sessions[uuid]
	s.mu.Unlock()
	if !ok {
		return 0, 0, 0
	}
	sess.mu.Lock()
	defer sess.mu.Unlock()
	return sess.count, sess.dupes, sess.maxSeq
}

func (s *Server) evictOldestLocked() {
	var oldestKey string
	var oldest time.Time
	first := true
	for k, sess := range s.sessions {
		if first || sess.last.Before(oldest) {
			oldestKey, oldest, first = k, sess.last, false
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

// ServeUDP answers UDP loss datagrams on one socket (upstream parity):
//
//	"LOSS <timer> <seq> <uuid>"                -> counted, no reply
//	"LOSS <timer> <seq> <uuid> <clientTimer>"  -> "RECV <seq> <clientTimer> [<count> <seq> <dupes>]\n"
//
// Sessions auto-register from client UUIDs; datagrams from a different IP
// than the session owner are dropped (anti-spoof). Invalid UUID or wrong
// field count: silently dropped.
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
		line := strings.TrimRight(string(buf[:n]), "\n")
		fields := strings.Fields(line)
		// V17 (V16-02): loss events are attributed with the session UUID
		// and source port — and are emitted ONLY for VALID datagrams (the
		// old pre-validation emission counted malformed/spoofed traffic as
		// loss-channel evidence). Malformed datagrams get their own
		// negative-event so the evidence stream stays honest.
		if !(len(fields) == 4 || len(fields) == 5) || fields[0] != "LOSS" || !validUUID(fields[3]) {
			s.emit(EventUdpLossInvalid, map[string]any{"ip": addr.IP.String(), "port": addr.Port, "bytes": n, "fields": len(fields)})
			continue
		}
		s.emit(EventUdpLoss, map[string]any{
			"ip": addr.IP.String(), "port": addr.Port, "uuid": fields[3],
			"seq": fields[2], "bytes": n, "echo": len(fields) == 5,
		})
		if len(fields) == 4 {
			s.udpCount(fields[2], fields[3], addr.IP.String())
		} else {
			count, dupes, _ := s.udpCount(fields[2], fields[3], addr.IP.String())
			out := fmt.Sprintf("RECV %s %s [%d %s %d]\n", fields[2], fields[4], count, fields[2], dupes)
			// V17 (V16-02): the RECV send outcome is RECORDED — an "echo"
			// event proves nothing unless the reply actually left the socket.
			if _, werr := conn.WriteToUDP([]byte(out), addr); werr != nil {
				s.emit(EventUdpRecv, map[string]any{"ip": addr.IP.String(), "port": addr.Port, "uuid": fields[3], "seq": fields[2], "sent": false, "error": werr.Error()})
			} else {
				s.emit(EventUdpRecv, map[string]any{"ip": addr.IP.String(), "port": addr.Port, "uuid": fields[3], "seq": fields[2], "sent": true})
			}
		}
	}
}

// udpCount updates loss counters for a session UUID from source ip and
// returns (count, dupes, maxSeq).
func (s *Server) udpCount(seqStr, uuid, ip string) (count, dupes, maxSeq int64) {
	seq, _ := strconv.ParseInt(seqStr, 10, 64)
	s.mu.Lock()
	sess, ok := s.sessions[uuid]
	if !ok {
		if len(s.sessions) < maxLossSessions && s.perIP[ip] < maxSessionsPerIP {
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
			if now.Sub(sess.last) > lossGCAfter {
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
