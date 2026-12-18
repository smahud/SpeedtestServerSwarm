package native

// distributionguard.go — F04 runtime distribution enforcement (V27
// continuation; opt-in via Config.DistributionGuard, wired from
// STS_DISTRIBUTION_GUARD=1).
//
// PROBLEM (run 50147658770, commit cf22887, D1 attempt 1): per-flow ECMP
// hashing is probabilistic — the official client's four parallel download
// connections can ALL land on one worker, and a client-SUCCESSFUL session
// served by a single host violates the per-direction >=2-hosts acceptance
// (operator decision #3 / Constitution K §12.4). The V26 all-attempts rule
// keeps every client-successful violation standing, so the product must
// prevent the client from SUCCEEDING on an under-distributed session in the
// first place (F04: "penegakan runtime — mencegah sesi sukses
// terkonsentrasi").
//
// MECHANISM (metadata only; Constitution §7.4):
//   - every DOWNLOAD/UPLOAD byte is attributed per session UUID (the upload
//     registry already does; downloads now count progressively through the
//     sendDownloadTo write hook — a requested count is never assumed);
//   - a bounded background tick inspects each session whose LOCAL bytes
//     exceed GuardMinBytes and asks the wired census callback for the
//     PEERS' live per-UUID view (the daemon wires this to the agent's
//     signed P2P /swarm/v1/peerloss round — controller-independent, so the
//     guard works DURING a controller outage);
//   - a session is CONCENTRATED only when the census is COMPLETE (every
//     healthy node-peer answered), at least one answering peer holds an
//     APPLIED fabric lease, and the summed peer share is zero in that
//     direction. Three consecutive concentrated ticks close every
//     connection of the UUID (the client fails; the acceptance lab retries
//     on fresh flows whose hash re-rolls);
//   - anything less — incomplete census, no announced peer, shares present,
//     bytes below the threshold — is an honest fail-open (the evaluator
//     still judges the recorded evidence; the guard never manufactures a
//     violation by killing a healthy distributed session).
//
// Fail-open cases verified against the lab topology: A0/RB single-path
// sessions (no announced peer answers), F1/M1 outages (survivors carry
// shares), L1/L2 UDP probes (below the byte threshold), and a broken
// metadata channel (incomplete census). The kill is debounced and
// rate-limited per UUID (guardRekillWindow) so a reconnecting client with
// the same UUID cannot be killed in a tight loop.

import (
	"net"
	"time"
)

const (
	// guardTickEvery bounds the census cadence per active session.
	guardTickEvery = time.Second
	// guardKillTicks is the number of CONSECUTIVE concentrated ticks
	// required before the guard closes the session (debounce against a
	// momentarily stale or slow peer answer).
	guardKillTicks = 3
	// guardDefaultMinBytes is the default per-direction local byte
	// threshold before a session becomes guard-eligible (32 MiB — the
	// official client's UPLOAD/UPLOAD_STATS command granularity observed
	// on the wire is exactly 32 MiB, so anything smaller is probe noise).
	guardDefaultMinBytes = 32 << 20
	// guardRekillWindow suppresses repeat kills of the same UUID: after a
	// kill the client either fails (its connections are gone) or
	// reconnects with fresh flows; an immediate re-kill adds nothing.
	guardRekillWindow = 10 * time.Second
)

// GuardCensus is the merged per-UUID view of PEER workers returned by the
// wired census callback (signed P2P answers; metadata only).
type GuardCensus struct {
	Peers     int   // peers that answered
	Announced int   // answers from peers holding an applied fabric lease
	DL        int64 // summed peer download bytes for the UUID
	UL        int64 // summed peer upload bytes for the UUID
	Complete  bool  // every healthy node-peer answered
}

// StartDistributionGuard launches the bounded guard loop (no-op unless
// Config.DistributionGuard). The loop stops with the server (s.closed) and
// never blocks a measurement handler: the census callback is expected to be
// asynchronous upstream (the daemon wires the agent's bounded P2P round).
func (s *Server) StartDistributionGuard() {
	if s == nil || !s.cfg.DistributionGuard {
		return
	}
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		t := time.NewTicker(guardTickEvery)
		defer t.Stop()
		for {
			select {
			case <-s.closed:
				return
			case <-t.C:
				s.guardTick()
			}
		}
	}()
}

// GuardRegisterConn records c as serving the session uuid (called when the
// connection announces its identity via "HI <uuid>"). Unregistered by
// GuardUnregisterConn when the connection ends.
func (s *Server) GuardRegisterConn(uuid string, c net.Conn) {
	if s == nil || !s.cfg.DistributionGuard || uuid == "" || c == nil {
		return
	}
	s.guardMu.Lock()
	defer s.guardMu.Unlock()
	if s.guardConns == nil {
		s.guardConns = map[string]map[net.Conn]struct{}{}
	}
	if s.guardConns[uuid] == nil {
		s.guardConns[uuid] = map[net.Conn]struct{}{}
	}
	s.guardConns[uuid][c] = struct{}{}
}

// GuardUnregisterConn drops c from the session's connection set.
func (s *Server) GuardUnregisterConn(uuid string, c net.Conn) {
	if s == nil || uuid == "" || c == nil {
		return
	}
	s.guardMu.Lock()
	defer s.guardMu.Unlock()
	if m := s.guardConns[uuid]; m != nil {
		delete(m, c)
		if len(m) == 0 {
			delete(s.guardConns, uuid)
			delete(s.guardHits, uuid)
		}
	}
}

// guardActive returns the uuid -> {dl,ul} snapshot of guard-eligible
// sessions: local bytes at or above the per-direction threshold AND at
// least one LIVE registered connection. Liveness matters: the byte
// registries are cumulative for the daemon's whole life, so a session
// that ENDED concentrated (e.g. the single-path A0 baseline) must never
// be re-judged against the CURRENT peer set — a dead session can no
// longer succeed, so killing it is meaningless noise (observed as
// posthumous distribution_guard events on the green run 50179881582).
func (s *Server) guardActive() map[string][2]int64 {
	min := s.cfg.GuardMinBytes
	if min <= 0 {
		min = guardDefaultMinBytes
	}
	s.guardMu.Lock()
	live := make([]string, 0, len(s.guardConns))
	for uuid, conns := range s.guardConns {
		if len(conns) > 0 {
			live = append(live, uuid)
		}
	}
	s.guardMu.Unlock()
	out := map[string][2]int64{}
	for _, uuid := range live {
		var e [2]int64
		if s.downloadSessions != nil {
			e[0] = s.downloadSessions.Bytes(uuid)
		}
		if s.uploadSessions != nil {
			e[1] = s.uploadSessions.UploadBytes(uuid)
		}
		if e[0] >= min || e[1] >= min {
			out[uuid] = e
		}
	}
	return out
}

// guardTick runs one census pass over the guard-eligible sessions.
func (s *Server) guardTick() {
	if s.cfg.RemoteGuardCensus == nil {
		return
	}
	now := time.Now()
	for uuid, local := range s.guardActive() {
		cen, ok := s.cfg.RemoteGuardCensus(uuid)
		if !ok || !cen.Complete || cen.Announced < 1 {
			s.guardResetHits(uuid)
			continue // fail-open: no provable peer set or incomplete census
		}
		dlConc := local[0] > 0 && cen.DL == 0
		ulConc := local[1] > 0 && cen.UL == 0
		if !dlConc && !ulConc {
			s.guardResetHits(uuid)
			continue // distributed (or the direction is not locally active)
		}
		s.guardMu.Lock()
		s.guardHits[uuid]++
		hits := s.guardHits[uuid]
		lastKill := s.guardKilled[uuid]
		s.guardMu.Unlock()
		if hits < guardKillTicks || now.Sub(lastKill) < guardRekillWindow {
			continue
		}
		s.guardKillSession(uuid, local, cen, dlConc, ulConc)
	}
}

// guardResetHits clears the consecutive-concentration counter.
func (s *Server) guardResetHits(uuid string) {
	s.guardMu.Lock()
	defer s.guardMu.Unlock()
	delete(s.guardHits, uuid)
}

// guardKillSession closes every connection of the concentrated session and
// records the distribution_guard event (the evidence the evaluator and the
// lab report against).
func (s *Server) guardKillSession(uuid string, local [2]int64, cen GuardCensus, dlConc, ulConc bool) {
	s.guardMu.Lock()
	conns := s.guardConns[uuid]
	list := make([]net.Conn, 0, len(conns))
	for c := range conns {
		list = append(list, c)
	}
	s.guardKilled[uuid] = time.Now()
	s.guardHits[uuid] = 0
	// V27 (run 50210912285): purge the session's registered connection
	// set after the kill. Every listed connection is now CLOSED — but a
	// serving goroutine that never returns (a write blocked on a
	// stalled peer) holds its deferred unregister hostage, and the WS
	// lane's pre-V27 leak never unregistered at all. A stale entry
	// pins a DEAD session "live" in guardActive, and the guard
	// re-killed six such sessions every rekill window (10 s) for the
	// rest of the run — pure census and event noise. A reconnecting
	// client re-registers at HI, so live sessions stay tracked.
	delete(s.guardConns, uuid)
	s.guardMu.Unlock()
	for _, c := range list {
		_ = c.Close() // safe concurrently; the serving goroutines observe EOF
	}
	reason := "concentrated-dl"
	if dlConc && ulConc {
		reason = "concentrated-dl+ul"
	} else if ulConc {
		reason = "concentrated-ul"
	}
	s.emit(EventDistributionGuard, map[string]any{
		"uuid": uuid, "reason": reason,
		"local_dl": local[0], "local_ul": local[1],
		"peer_dl": cen.DL, "peer_ul": cen.UL,
		"peers": cen.Peers, "announced_peers": cen.Announced,
		"connections": len(list),
	})
}
