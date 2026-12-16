package native

// capacity.go — the capacity-measurement surface retained after the V8
// distributor removal (F01 relay removal, audit 2026-12-16; the heartbeat
// capacity fields still need REAL measured throughput from the native
// plane's cumulative byte counters — never a fabricated number).

// ThroughputTotals returns the cumulative measurement bytes this daemon
// has served from its own native plane (atomic send/receive counters).
// Moved from distributor.go (F01 relay removal; the capacity measurement
// is retained per the master-prompt mandate — only the relay transit path
// was removed). This feeds the swarm heartbeat capacity fields.
func (s *Server) ThroughputTotals() (dl, ul int64) {
	return s.Counters()
}
