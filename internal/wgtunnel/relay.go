package wgtunnel

import (
	"crypto/rand"
	"encoding/binary"
	"net"
	"sync"
	"time"
)

// nextRelayNonce produces a per-frame random nonce (replay defense).
func nextRelayNonce() uint64 {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return binary.BigEndian.Uint64(b[:])
}

// relaySvc is the relay-capable side of the authenticated encrypted-datagram
// relay (V62: EVERY eligible member runs it; the V61 controller-only design
// is gone).
//
// TRUST MODEL (WG-SEC-02): frames arrive PRE-VERIFIED (the demux checked
// the sender's HMAC + freshness + nonce before any routing decision), so
// the cache update below is authenticated BY CONSTRUCTION (WG-SEC-03's
// unauthenticated-cache-update defect is structurally closed: a spoofed
// srcPub cannot produce a valid HMAC without the member's controller-issued
// relay key, which never leaves the signed-snapshot distribution). The
// relay forwards OPAQUE WireGuard datagrams; it never holds either peer's
// private key and never decrypts anything.
//
// LOOP PREVENTION: a frame is forwarded only to a PLAIN UDP address — a
// destination resolved to another relay ROUTE ("host:port/<hex>") is
// dropped (a relay must never feed another relay route; single-hop only,
// per the mandate's one-best-intermediary rule).
//
// RESOURCE BUDGET (WG-SEC-04): per-source rate limit, a global frame
// budget, bounded caches, and a bounded recent-forward log. The budget is
// sized so coordination traffic fits comfortably while an abusive peer
// cannot starve the node's measurement or control planes.
type relaySvc struct {
	demux *udpDemux
	self  [KeyLen]byte

	mu    sync.Mutex
	cache map[[KeyLen]byte]relayCacheEntry // srcPub -> last observed (authenticated) address
	auth  map[[KeyLen]byte]bool            // authorized public keys (signed snapshot)
	last  [][KeyLen]byte                   // bounded recent forward log (diagnostics)

	// per-source rate limit (frames per minute)
	rateMu    sync.Mutex
	rate      map[[KeyLen]byte][]time.Time
	maxPerMin int

	// global frame budget (all sources combined; WG-SEC-04)
	globMu     sync.Mutex
	globWindow []time.Time
	globPerMin int
}

type relayCacheEntry struct {
	addr *net.UDPAddr
	at   time.Time
}

const (
	relayCacheTTL     = 10 * time.Minute
	relayCacheMax     = 512
	relayAuthMax      = 512
	relayRatePerMin   = 600 // matches the node gossip limiter class (V50-S4)
	relayRecentLogMax = 64
	relayGlobalPerMin = 4800 // 8× per-source class — headroom for a busy fleet
)

func newRelaySvc(demux *udpDemux, self [KeyLen]byte) *relaySvc {
	return &relaySvc{
		demux:      demux,
		self:       self,
		cache:      map[[KeyLen]byte]relayCacheEntry{},
		rate:       map[[KeyLen]byte][]time.Time{},
		maxPerMin:  relayRatePerMin,
		globPerMin: relayGlobalPerMin,
	}
}

// setAuthorized replaces the authorized public key set (called from peer
// reconciliation — the SAME controller-signed authorization as the data
// plane; a key outside the set is never forwarded).
func (r *relaySvc) setAuthorized(pubs [][KeyLen]byte) {
	set := make(map[[KeyLen]byte]bool, len(pubs))
	for _, p := range pubs {
		set[p] = true
	}
	r.mu.Lock()
	r.auth = set
	r.mu.Unlock()
}

// forward handles one INBOUND relay frame addressed to ANOTHER peer
// (dst != self). The frame arrived VERIFIED (demux HMAC check) and is
// forwarded AS-IS (it already carries the destination public key — the
// receiving peer's demux unwraps it after its own verification).
func (r *relaySvc) forward(f relayFrame, frame []byte, from *net.UDPAddr) {
	// authenticated roaming observation (safe by construction: the frame
	// carried a valid HMAC under the SENDER's key)
	r.mu.Lock()
	r.cache[f.src] = relayCacheEntry{addr: from, at: time.Now()}
	if len(r.cache) > relayCacheMax {
		// prune expired entries; if still full, drop the oldest
		now := time.Now()
		for k, e := range r.cache {
			if now.Sub(e.at) > relayCacheTTL {
				delete(r.cache, k)
			}
		}
		if len(r.cache) > relayCacheMax {
			var oldestKey [KeyLen]byte
			var oldest time.Time
			first := true
			for k, e := range r.cache {
				if first || e.at.Before(oldest) {
					oldestKey, oldest, first = k, e.at, false
				}
			}
			delete(r.cache, oldestKey)
		}
	}
	authOK := r.auth[f.dst] && r.auth[f.src]
	r.mu.Unlock()

	if !authOK {
		r.demux.nRelayDrop.Add(1)
		return
	}
	if !r.rateOK(f.src) || !r.globalRateOK() {
		r.demux.nRelayDrop.Add(1)
		return
	}

	dstAddr := r.LookupEndpoint(f.dst)
	if dstAddr == nil {
		r.demux.nRelayDrop.Add(1)
		return
	}
	// LOOP PREVENTION: never forward into another relay route (a route
	// string would chain relays; the frame must reach a real peer socket).
	if dstAddrStr := dstAddr.String(); len(dstAddrStr) > 0 && routeAddrIndex(dstAddrStr) >= 0 {
		r.demux.nRelayDrop.Add(1)
		return
	}
	if err := r.demux.send(frame, dstAddr); err != nil {
		r.demux.nRelayDrop.Add(1)
		return
	}
	r.demux.nRelayFwd.Add(1)
	r.mu.Lock()
	r.last = append(r.last, f.dst)
	if len(r.last) > relayRecentLogMax {
		r.last = r.last[len(r.last)-relayRecentLogMax:]
	}
	r.mu.Unlock()
}

// routeAddrIndex reports the index of the relay-route separator '/' in an
// endpoint address string (-1 when it is a plain address).
func routeAddrIndex(s string) int {
	for i := 0; i < len(s); i++ {
		if s[i] == '/' {
			return i
		}
	}
	return -1
}

// LookupEndpoint resolves the best current UDP address for a peer public
// key: (1) this relay's fresh roaming cache (authenticated frames seen
// recently), (2) the peer manager's configured/advertised endpoints
// (PLAIN addresses only — route strings are loop risks and are filtered).
func (r *relaySvc) LookupEndpoint(pub [KeyLen]byte) *net.UDPAddr {
	r.mu.Lock()
	e, ok := r.cache[pub]
	r.mu.Unlock()
	if ok && time.Since(e.at) <= relayCacheTTL {
		cp := *e.addr
		return &cp
	}
	if r.demux.relayEPLook != nil {
		if a := r.demux.relayEPLook(pub); a != nil {
			return a
		}
	}
	return nil
}

// ObservedEndpoint returns the relay-observed address for a public key
// (endpoint discovery for NAT-fronted peers; nil when not recently seen).
func (r *relaySvc) ObservedEndpoint(pub [KeyLen]byte) *net.UDPAddr {
	r.mu.Lock()
	e, ok := r.cache[pub]
	r.mu.Unlock()
	if !ok || time.Since(e.at) > relayCacheTTL {
		return nil
	}
	cp := *e.addr
	return &cp
}

// rateOK applies the per-source-key frame limit (sliding one-minute window).
func (r *relaySvc) rateOK(src [KeyLen]byte) bool {
	now := time.Now()
	r.rateMu.Lock()
	defer r.rateMu.Unlock()
	w := r.rate[src]
	cutoff := now.Add(-time.Minute)
	keep := w[:0]
	for _, t := range w {
		if t.After(cutoff) {
			keep = append(keep, t)
		}
	}
	if len(keep) >= r.maxPerMin {
		r.rate[src] = keep
		return false
	}
	r.rate[src] = append(keep, now)
	return true
}

// globalRateOK applies the all-sources frame budget (WG-SEC-04).
func (r *relaySvc) globalRateOK() bool {
	now := time.Now()
	r.globMu.Lock()
	defer r.globMu.Unlock()
	cutoff := now.Add(-time.Minute)
	keep := r.globWindow[:0]
	for _, t := range r.globWindow {
		if t.After(cutoff) {
			keep = append(keep, t)
		}
	}
	if len(keep) >= r.globPerMin {
		r.globWindow = keep
		return false
	}
	r.globWindow = append(keep, now)
	return true
}

// loadFraction reports the relay's current global-budget utilization
// (0..1; advertised in the status surface for intelligent selection).
func (r *relaySvc) loadFraction() float64 {
	now := time.Now()
	r.globMu.Lock()
	defer r.globMu.Unlock()
	n := 0
	for _, t := range r.globWindow {
		if t.After(now.Add(-time.Minute)) {
			n++
		}
	}
	if r.globPerMin <= 0 {
		return 1
	}
	f := float64(n) / float64(r.globPerMin)
	if f > 1 {
		f = 1
	}
	return f
}

// snapshot returns relay diagnostics (counts and recency only).
func (r *relaySvc) snapshot() (fwd int64, drop int64, cacheLen, authLen int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.demux.nRelayFwd.Load(), r.demux.nRelayDrop.Load(), len(r.cache), len(r.auth)
}
