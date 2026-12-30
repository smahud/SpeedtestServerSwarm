package wgtunnel

import (
	"net"
	"sync"
	"time"
)

// relaySvc is the relay-capable side of the encrypted-datagram relay (the
// controller enables it by default; any relay-capable member can serve).
//
// TRUST MODEL: the relay forwards OPAQUE WireGuard datagrams inside "WGR1"
// frames. It never holds either peer's private key and never decrypts
// anything — it is a packet pusher, not a proxy. It only forwards when BOTH
// public keys in the frame are members of the controller-AUTHORIZED peer set
// (the same signed-snapshot authorization as the data path), and it rate
// limits per source key so an abusive peer cannot flood the relay.
//
// ENDPOINT LEARNING: every frame carries the sender's public key
// (srcPub); the relay records srcPub → observed UDP source address in a
// bounded, TTL'd roaming cache. That cache is the reverse path for answers
// and is also exported to the controller's snapshot logic (controller-
// observed WG endpoints) — a NAT-fronted peer becomes reachable THROUGH the
// relay the moment it sends its first frame, which is exactly the
// symmetric-NAT fallback story of V61 §8.
type relaySvc struct {
	demux *udpDemux
	self  [KeyLen]byte

	mu    sync.Mutex
	cache map[[KeyLen]byte]relayCacheEntry // srcPub -> last observed address
	auth  map[[KeyLen]byte]bool            // authorized public keys (signed snapshot)
	last  [][KeyLen]byte                   // bounded recent forward log (diagnostics)

	// per-source rate limit (frames per minute)
	rateMu    sync.Mutex
	rate      map[[KeyLen]byte][]time.Time
	maxPerMin int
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
)

func newRelaySvc(demux *udpDemux, self [KeyLen]byte) *relaySvc {
	return &relaySvc{
		demux:     demux,
		self:      self,
		cache:     map[[KeyLen]byte]relayCacheEntry{},
		rate:      map[[KeyLen]byte][]time.Time{},
		maxPerMin: relayRatePerMin,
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

// forward handles one inbound relay frame addressed to ANOTHER peer
// (dst != self). The frame is forwarded AS-IS (it already carries the
// destination public key — the receiving peer's demux unwraps it).
func (r *relaySvc) forward(dst, src [KeyLen]byte, frame []byte, from *net.UDPAddr, epLook func([KeyLen]byte) *net.UDPAddr) {
	// learn the sender's external address (bounded cache)
	r.mu.Lock()
	r.cache[src] = relayCacheEntry{addr: from, at: time.Now()}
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
	authOK := r.auth[dst] && r.auth[src]
	r.mu.Unlock()

	if !authOK {
		r.demux.nRelayDrop.Add(1)
		return
	}
	if !r.rateOK(src) {
		r.demux.nRelayDrop.Add(1)
		return
	}

	dstAddr := r.LookupEndpoint(dst, epLook)
	if dstAddr == nil {
		r.demux.nRelayDrop.Add(1)
		return
	}
	if err := r.demux.send(frame, dstAddr); err != nil {
		r.demux.nRelayDrop.Add(1)
		return
	}
	r.demux.nRelayFwd.Add(1)
	r.mu.Lock()
	r.last = append(r.last, dst)
	if len(r.last) > relayRecentLogMax {
		r.last = r.last[len(r.last)-relayRecentLogMax:]
	}
	r.mu.Unlock()
}

// LookupEndpoint resolves the best current UDP address for a peer public
// key: (1) this relay's fresh roaming cache (frames seen recently),
// (2) the caller-supplied lookup (peer manager's configured/advertised
// endpoints + device roaming).
func (r *relaySvc) LookupEndpoint(pub [KeyLen]byte, epLook func([KeyLen]byte) *net.UDPAddr) *net.UDPAddr {
	r.mu.Lock()
	e, ok := r.cache[pub]
	r.mu.Unlock()
	if ok && time.Since(e.at) <= relayCacheTTL {
		cp := *e.addr
		return &cp
	}
	if epLook != nil {
		if a := epLook(pub); a != nil {
			return a
		}
	}
	return nil
}

// ObservedEndpoint returns the relay-observed address for a public key
// (controller-side endpoint discovery for NAT-fronted peers; nil when not
// recently seen).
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

// snapshot returns relay diagnostics (no addresses of OTHER peers beyond
// what the signed snapshot already authorizes — counts and recency only).
func (r *relaySvc) snapshot() (fwd int64, drop int64, cacheLen, authLen int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.demux.nRelayFwd.Load(), r.demux.nRelayDrop.Load(), len(r.cache), len(r.auth)
}
