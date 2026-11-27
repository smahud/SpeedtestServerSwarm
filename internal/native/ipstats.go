package native

import (
	"net"
	"strings"
	"sync"
	"time"
)

// IpTrackingConfig mirrors OoklaServer.ipTracking.* (reference defaults from
// the daemon properties file, verified in the pinned reference):
//
//	OoklaServer.ipTracking.maxConnPerIp = 500
//	OoklaServer.ipTracking.gcIntervalMinutes = 5
//	OoklaServer.ipTracking.maxIdleAgeMinutes = 35
//	OoklaServer.ipTracking.slidingWindowBucketLengthMinutes = 5
//	OoklaServer.ipTracking.maxConnPerBucketPerIp = 20000
type IpTrackingConfig struct {
	MaxConnPerIp                int64
	GcIntervalMinutes           int64
	MaxIdleAgeMinutes           int64
	SlidingWindowBucketMinutes  int64
	MaxConnPerBucketPerIp       int64
}

// DefaultIpTracking returns the daemon's documented defaults.
func DefaultIpTracking() IpTrackingConfig {
	return IpTrackingConfig{
		MaxConnPerIp:               500,
		GcIntervalMinutes:          5,
		MaxIdleAgeMinutes:          35,
		SlidingWindowBucketMinutes: 5,
		MaxConnPerBucketPerIp:      20000,
	}
}

// IpStatsManager enforces per-IP connection admission (port of the
// reference IpStatsManager): a total per-IP cap plus a sliding-window
// rate limit per bucket. Refusals are connection-count based, exactly like
// the reference ("max_connections_exceeded" / "rate_limit_exceeded").
type IpStatsManager struct {
	cfg IpTrackingConfig

	mu    sync.Mutex
	stats map[string]*ipStats
}

type ipStats struct {
	total        int64
	bytesSent    int64
	bytesRecv    int64
	lastActivity time.Time
	buckets      map[int64]int64 // bucketIndex -> count
}

func NewIpStatsManager(cfg IpTrackingConfig) *IpStatsManager {
	if cfg.MaxConnPerIp <= 0 {
		cfg = DefaultIpTracking()
	}
	return &IpStatsManager{
		cfg:   cfg,
		stats: make(map[string]*ipStats),
	}
}

// RecordConnection reports whether a NEW connection from ip is admitted.
// Parity: total >= maxConnPerIp -> refuse; current bucket >= per-bucket cap
// -> refuse; otherwise increment both counters.
func (m *IpStatsManager) RecordConnection(ip string) (allowed bool, reason string) {
	if ip == "" {
		ip = "unknown"
	}
	now := time.Now()
	bucketLen := time.Duration(m.cfg.SlidingWindowBucketMinutes) * time.Minute

	m.mu.Lock()
	defer m.mu.Unlock()

	st, ok := m.stats[ip]
	if !ok {
		st = &ipStats{lastActivity: now, buckets: make(map[int64]int64)}
		m.stats[ip] = st
	}
	// drop buckets outside the sliding window (maxIdleAge horizon)
	window := time.Duration(m.cfg.MaxIdleAgeMinutes) * time.Minute
	cut := now.Add(-window)
	minIdx := bucketIndex(cut, bucketLen)
	for idx := range st.buckets {
		if idx < minIdx {
			delete(st.buckets, idx)
		}
	}

	if st.total >= m.cfg.MaxConnPerIp {
		return false, "max_connections_exceeded"
	}
	idx := bucketIndex(now, bucketLen)
	if st.buckets[idx] >= m.cfg.MaxConnPerBucketPerIp {
		return false, "rate_limit_exceeded"
	}
	st.total++
	st.buckets[idx]++
	st.lastActivity = now
	return true, ""
}

// RecordClose decrements the per-IP total on connection close.
func (m *IpStatsManager) RecordClose(ip string) {
	if ip == "" {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if st, ok := m.stats[ip]; ok {
		if st.total > 0 {
			st.total--
		}
		st.lastActivity = time.Now()
	}
}

// RecordTransfer accumulates per-IP byte counters (observability feed).
func (m *IpStatsManager) RecordTransfer(ip string, sent, recv int64) {
	if ip == "" {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if st, ok := m.stats[ip]; ok {
		st.bytesSent += sent
		st.bytesRecv += recv
		st.lastActivity = time.Now()
	}
}

// GC removes entries idle beyond MaxIdleAgeMinutes.
func (m *IpStatsManager) GC() {
	cut := time.Now().Add(-time.Duration(m.cfg.MaxIdleAgeMinutes) * time.Minute)
	m.mu.Lock()
	defer m.mu.Unlock()
	for ip, st := range m.stats {
		if st.lastActivity.Before(cut) {
			delete(m.stats, ip)
		}
	}
}

// Top returns the per-IP counters snapshot for observability.
func (m *IpStatsManager) Snapshot() map[string][3]int64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make(map[string][3]int64, len(m.stats))
	for ip, st := range m.stats {
		out[ip] = [3]int64{st.total, st.bytesSent, st.bytesRecv}
	}
	return out
}

func bucketIndex(t time.Time, bucketLen time.Duration) int64 {
	return t.UnixNano() / int64(bucketLen)
}

// normalizeIP strips the port and IPv4-mapped IPv6 prefix for keying.
func normalizeIP(remote string) string {
	if host, _, err := net.SplitHostPort(remote); err == nil {
		remote = host
	} else {
		remote = strings.Trim(remote, "[]")
	}
	if strings.HasPrefix(remote, "::ffff:") {
		remote = remote[7:]
	}
	return remote
}
