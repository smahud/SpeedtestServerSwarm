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
		// V15 loss-channel attribution (mandate §12.1/§41/§43): every LOSS
		// datagram is attributed per node so the acceptance evidence can
		// prove WHICH worker terminated the client's loss channel (flow
		// affinity under per-flow ECMP hashing keeps the whole UDP flow on
		// exactly one worker; the event stream is that proof).
		s.emit(EventUdpLoss, map[string]any{
			"ip": addr.IP.String(), "bytes": n, "fields": len(fields),
			"echo": len(fields) == 5,
		})
		if len(fields) == 4 && fields[0] == "LOSS" {
			if !validUUID(fields[3]) {
				continue
			}
			s.udpCount(fields[2], fields[3], addr.IP.String())
		} else if len(fields) == 5 && fields[0] == "LOSS" {
			if !validUUID(fields[3]) {
				continue
			}
			count, dupes, _ := s.udpCount(fields[2], fields[3], addr.IP.String())
			out := fmt.Sprintf("RECV %s %s [%d %s %d]\n", fields[2], fields[4], count, fields[2], dupes)
			_, _ = conn.WriteToUDP([]byte(out), addr)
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
