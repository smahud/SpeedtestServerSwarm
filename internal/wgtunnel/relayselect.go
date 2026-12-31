package wgtunnel

import (
	"sort"
	"time"
)

// relayselect.go — V62 Part 8: INTELLIGENT relay selection (replaces the V61
// first-candidate + controller-only design).
//
// Design (mandate-literal):
//
//	Path RTT = RTT(A,R) + RTT(R,B)
//
// A node A choosing a relay R for destination B scores every ELIGIBLE
// relay-capable member by the measured RTT of both legs and picks the best.
// RTT(A,R) comes from THIS node's authenticated in-tunnel RPC EWMA (the
// actual coordination path — never ICMP). RTT(R,B) comes from the relay's
// advertised per-peer view (fetched lazily, TTL-bounded, over the SAME
// authenticated in-tunnel RPC — V63: never plain HTTP; the server stamps
// issued_at and stale views are refused). Unknown legs carry a small
// uncertainty penalty so known-good paths win, but a never-measured relay
// is still selectable (the handshake itself measures it from then on).
//
// Selection is per-DESTINATION (not one global relay), re-selected only on
// FAILURE (a working relay is never replaced for a small RTT delta —
// mandate hysteresis), with relay health monitoring, automatic replacement,
// automatic return to direct P2P (bounded reprobe with backoff), loop
// prevention (a relay never forwards into another relay route), and a
// per-node resource budget (frame rate + cache bounds).

const (
	rttEwmaAlpha    = 0.25             // smoothing per observation
	rttFreshFor     = 10 * time.Minute // an EWMA older than this is unknown
	rttUnknownPen   = 20.0             // ms penalty per unmeasured leg
	relayViewTTL    = 5 * time.Minute  // relay-view cache entry lifetime
	relayViewEvery  = 2 * time.Minute  // lazy re-fetch cadence per relay peer
	relaySaturated  = 0.80             // fraction of the frame budget that marks a relay saturated
	relayReprobeMin = 75 * time.Second // base direct-path reprobe interval in relay mode
	relayReprobeMax = 10 * time.Minute // reprobe backoff cap

	// V62 fast relay failover: the authenticated in-tunnel liveness probe
	// that rides the ACTUAL coordination path (the mandate's app-level
	// ping, never ICMP). Only IN-USE relays are probed; two consecutive
	// failures mark the relay dead, which triggers replacement at the next
	// policy pass instead of waiting out the 3-minute handshake staleness
	// window (residual freshness would otherwise mask the death).
	relayProbeTimeout  = 3 * time.Second
	relayProbeFailsMax = 2
)

// rttEwma is one exponentially-smoothed RTT observation series (ms).
type rttEwma struct {
	val float64
	at  time.Time
}

// rttTracker keeps per-peer RTT EWMA series (goroutine-safe via the peer
// manager lock; methods here assume the caller holds it).
type rttTracker struct {
	m map[[KeyLen]byte]rttEwma
}

func newRTTTracker() *rttTracker { return &rttTracker{m: map[[KeyLen]byte]rttEwma{}} }

// observe records one round-trip observation for a peer.
func (t *rttTracker) observe(pub [KeyLen]byte, d time.Duration) {
	if d <= 0 || d > 30*time.Second {
		return // absurd samples are dropped (clock jumps, profiling noise)
	}
	cur, ok := t.m[pub]
	v := float64(d.Microseconds()) / 1000.0
	if !ok || time.Since(cur.at) > rttFreshFor {
		t.m[pub] = rttEwma{val: v, at: time.Now()}
		return
	}
	cur.val = cur.val*(1-rttEwmaAlpha) + v*rttEwmaAlpha
	cur.at = time.Now()
	t.m[pub] = cur
}

// value returns the current EWMA in ms (-1 when unknown/stale).
func (t *rttTracker) value(pub [KeyLen]byte) float64 {
	e, ok := t.m[pub]
	if !ok || time.Since(e.at) > rttFreshFor {
		return -1
	}
	return e.val
}

// relayView is one relay peer's advertised RTT view (its per-peer EWMA in
// ms), fetched from its authenticated status surface.
type relayView struct {
	peers map[[KeyLen]byte]float64
	at    time.Time
	// the relay's self-reported frame load (fraction of its budget)
	load float64
}

// relayScore is one candidate's evaluated score (observability).
type relayScore struct {
	PubHex string  `json:"pub_hex"`
	NodeID string  `json:"node_id"`
	RTT_AR float64 `json:"rtt_a_r_ms"`
	RTT_RB float64 `json:"rtt_r_b_ms"`
	Score  float64 `json:"score_ms"`
	Chosen bool    `json:"chosen"`
	Reason string  `json:"reason,omitempty"`
}

// pickRelayLocked selects the best relay for reaching dstPub, excluding
// `exclude` (the current failed relay during failover). Caller holds m.mu.
//
// Eligibility (mandate Part 8): membership+identity = configured from the
// controller-SIGNED snapshot (the peer table itself); reachability = a
// fresh handshake with the relay; capacity = the relay's advertised frame
// load under the saturation threshold; dst and self are never candidates.
// A relay whose own advertised view says it cannot reach dst is skipped
// when alternatives exist (its RTT_RB is unknown → penalty, and a NEGATIVE
// reachability mark disqualifies).
func (m *peerManager) pickRelayLocked(dstPub [KeyLen]byte, exclude [KeyLen]byte) [KeyLen]byte {
	if dstPub == ([KeyLen]byte{}) {
		return [KeyLen]byte{}
	}
	type cand struct {
		pub   [KeyLen]byte
		score float64
		st    *peerState
	}
	var cands []cand
	for pub, st := range m.peers {
		if !st.spec.RelayCap {
			continue
		}
		if pub == dstPub || pub == m.selfPub || pub == exclude {
			continue
		}
		// reachability: a relay we cannot even handshake with cannot carry
		// our frames — fail-closed (the health loop warms relay peers, so
		// this only filters genuinely unreachable ones).
		if time.Since(st.lastHandshake) > handshakeFreshFor {
			continue
		}
		// fast-failover state: a relay whose liveness probe failed is not a
		// candidate until it recovers (a successful in-tunnel RPC clears it)
		if st.relayProbeDead {
			continue
		}
		// capacity: skip saturated relays when any alternative exists.
		saturated := false
		if v, ok := m.relayViews[pub]; ok && time.Since(v.at) <= relayViewTTL && v.load >= relaySaturated {
			saturated = true
		}
		if saturated {
			continue
		}
		ar := m.rtt.value(pub)
		score := 0.0
		if ar < 0 {
			score += rttUnknownPen
		} else {
			score += ar
		}
		if v, ok := m.relayViews[pub]; ok && time.Since(v.at) <= relayViewTTL {
			if rb, ok := v.peers[dstPub]; ok && rb >= 0 {
				score += rb
			} else {
				score += rttUnknownPen // relay knows it CANNOT currently reach dst
				continue               // disqualify: a relay with no live path to dst is useless
			}
		} else {
			score += rttUnknownPen // unmeasured leg: penalty, still selectable
		}
		cands = append(cands, cand{pub: pub, score: score, st: st})
	}
	if len(cands) == 0 {
		return [KeyLen]byte{}
	}
	// stable ordering before the score comparison so ties are deterministic
	sort.Slice(cands, func(i, j int) bool {
		if cands[i].score != cands[j].score {
			return cands[i].score < cands[j].score
		}
		return cands[i].st.spec.NodeID < cands[j].st.spec.NodeID
	})
	best := cands[0]
	// hysteresis: keep the CURRENT relay unless it is excluded (failed) or
	// the best candidate is decisively better (a working relay is never
	// replaced for a small delta — mandate Part 8). A probe-dead current
	// relay is never kept — hysteresis protects WORKING relays only.
	if cur, ok := m.peers[m.relayFor[dstPub]]; ok && m.relayFor[dstPub] != exclude && m.relayFor[dstPub] != best.pub {
		if time.Since(cur.lastHandshake) < handshakeFreshFor && !cur.relayProbeDead {
			if curScore := m.scoreRelayLocked(m.relayFor[dstPub], dstPub); curScore >= 0 && best.score > curScore*relaySwitchMargin {
				return m.relayFor[dstPub]
			}
		}
	}
	return best.pub
}

// relaySwitchMargin is the relative improvement required to move a WORKING
// relay (hysteresis; 1.25 = the new relay must be 25% faster).
const relaySwitchMargin = 1.25

// scoreRelayLocked evaluates one relay's current path score for dst
// (-1 = not eligible right now). Caller holds m.mu.
func (m *peerManager) scoreRelayLocked(pub [KeyLen]byte, dstPub [KeyLen]byte) float64 {
	st, ok := m.peers[pub]
	if !ok || !st.spec.RelayCap || pub == dstPub || pub == m.selfPub {
		return -1
	}
	if time.Since(st.lastHandshake) > handshakeFreshFor {
		return -1
	}
	score := 0.0
	if ar := m.rtt.value(pub); ar >= 0 {
		score += ar
	} else {
		score += rttUnknownPen
	}
	if v, ok := m.relayViews[pub]; ok && time.Since(v.at) <= relayViewTTL {
		if rb, ok := v.peers[dstPub]; ok && rb >= 0 {
			score += rb
		} else {
			return -1
		}
	} else {
		score += rttUnknownPen
	}
	return score
}

// setRelayViewLocked stores one relay peer's advertised view (caller holds m.mu).
func (m *peerManager) setRelayViewLocked(pub [KeyLen]byte, peers map[[KeyLen]byte]float64, load float64) {
	if peers == nil {
		peers = map[[KeyLen]byte]float64{}
	}
	m.relayViews[pub] = relayView{peers: peers, at: time.Now(), load: load}
}

// relayScoresLocked renders the current selection table for observability.
func (m *peerManager) relayScoresLocked(dstPub [KeyLen]byte) []relayScore {
	var out []relayScore
	for pub, st := range m.peers {
		if !st.spec.RelayCap || pub == dstPub {
			continue
		}
		s := relayScore{PubHex: fmtHex8(pub), NodeID: st.spec.NodeID}
		s.RTT_AR = m.rtt.value(pub)
		if v, ok := m.relayViews[pub]; ok && time.Since(v.at) <= relayViewTTL {
			if rb, ok := v.peers[dstPub]; ok {
				s.RTT_RB = rb
			}
		}
		if time.Since(st.lastHandshake) > handshakeFreshFor {
			s.Reason = "no-fresh-handshake"
			out = append(out, s)
			continue
		}
		s.Score = s.RTT_AR
		if s.RTT_AR < 0 {
			s.Score = rttUnknownPen
		}
		if s.RTT_RB >= 0 {
			s.Score += s.RTT_RB
		} else {
			s.Score += rttUnknownPen
		}
		if m.relayFor[dstPub] == pub {
			s.Chosen = true
		}
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Score != out[j].Score {
			return out[i].Score < out[j].Score
		}
		return out[i].NodeID < out[j].NodeID
	})
	return out
}
