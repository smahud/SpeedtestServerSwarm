package wgtunnel

import (
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"
)

// stunClient is a minimal RFC 5389/8489 Binding client that runs IN-BAND on
// the shared UDP 8080 socket — the SAME socket WireGuard uses, so the
// server-reflexive address it learns is exactly the NAT mapping WireGuard
// traffic will use (this is what makes the observation useful for peer
// endpoint discovery). It has no dependency on any single STUN provider: a
// rotating list of servers is queried one per round, and the list is
// refreshable at runtime (UpdateServers) plus durable-overridable
// (wg_stun.json in the state dir — NOT a .env contract).
type stunClient struct {
	mu       sync.Mutex
	servers  []string // "host:port" STUN endpoints
	rotate   int
	pending  map[[12]byte]chan stunResult
	demux    *udpDemux
	lastOK   *stunObservation
	lastTry  time.Time
	lastErr  string
	interval time.Duration // cadence between discovery rounds
	timeout  time.Duration // per-request timeout
}

// stunResult is one resolved mapping.
type stunResult struct {
	addr *net.UDPAddr
	err  error
}

// stunObservation is the cached self-observation (what the public side sees
// for this node's UDP 8080 socket).
type stunObservation struct {
	Server     string    `json:"server"`
	MappedAddr string    `json:"mapped_addr"` // "ip:port"
	ObservedAt time.Time `json:"observed_at"`
}

// DefaultSTUNServers is the built-in rotation: multiple independent
// providers so no single server is a dependency (V61 §8). Public STUN on
// port 3478 only — no extra inbound port is ever opened.
var DefaultSTUNServers = []string{
	"stun.cloudflare.com:3478",
	"stun.l.google.com:19302",
	"stun1.l.google.com:19302",
	"global.stun.twilio.com:3478",
}

// newSTUNClient builds the client. servers may be empty → the default list.
func newSTUNClient(demux *udpDemux, servers []string) *stunClient {
	if len(servers) == 0 {
		servers = append([]string(nil), DefaultSTUNServers...)
	}
	return &stunClient{
		servers:  servers,
		pending:  map[[12]byte]chan stunResult{},
		demux:    demux,
		interval: 5 * time.Minute,
		timeout:  3 * time.Second,
	}
}

// UpdateServers replaces the server rotation at runtime.
func (s *stunClient) UpdateServers(servers []string) {
	if len(servers) == 0 {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.servers = append([]string(nil), servers...)
	s.rotate = 0
}

// LastObservation returns the cached mapped address (nil before the first
// success).
func (s *stunClient) LastObservation() *stunObservation {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.lastOK == nil {
		return nil
	}
	cp := *s.lastOK
	return &cp
}

// inbound is called by the demux for every classified STUN response.
func (s *stunClient) inbound(p inPacket) {
	var txid [12]byte
	copy(txid[:], p.data[8:20])
	s.mu.Lock()
	ch, ok := s.pending[txid]
	if ok {
		delete(s.pending, txid)
	}
	s.mu.Unlock()
	if !ok {
		return // unsolicited STUN: drop
	}
	ch <- stunResult{addr: parseSTUNMappedAddress(p.data)}
}

// resolve performs one Binding request/response against the next server in
// the rotation and returns the mapped address. Requests leave through the
// shared native socket.
func (s *stunClient) resolve() (*net.UDPAddr, string, error) {
	s.mu.Lock()
	if len(s.servers) == 0 {
		s.mu.Unlock()
		return nil, "", fmt.Errorf("wgtunnel: stun: no servers configured")
	}
	server := s.servers[s.rotate%len(s.servers)]
	s.rotate++
	var txid [12]byte
	if _, err := rand.Read(txid[:]); err != nil {
		s.mu.Unlock()
		return nil, server, err
	}
	ch := make(chan stunResult, 1)
	s.pending[txid] = ch
	s.mu.Unlock()

	defer func() {
		s.mu.Lock()
		delete(s.pending, txid)
		s.mu.Unlock()
	}()

	// Binding request: type 0x0001, length 0, magic cookie, txid.
	req := make([]byte, 20)
	binary.BigEndian.PutUint16(req[0:2], 0x0001)
	binary.BigEndian.PutUint16(req[2:4], 0)
	binary.BigEndian.PutUint32(req[4:8], stunMagicCookie)
	copy(req[8:20], txid[:])

	addr, err := net.ResolveUDPAddr("udp", server)
	if err != nil {
		return nil, server, err
	}
	if err := s.demux.send(req, addr); err != nil {
		return nil, server, fmt.Errorf("wgtunnel: stun send: %w", err)
	}
	select {
	case r := <-ch:
		if r.addr == nil {
			return nil, server, fmt.Errorf("wgtunnel: stun: no XOR-MAPPED-ADDRESS in response from %s", server)
		}
		return r.addr, server, nil
	case <-time.After(s.timeout):
		return nil, server, fmt.Errorf("wgtunnel: stun: timeout querying %s", server)
	}
}

// observe runs one discovery round and caches the result.
func (s *stunClient) observe() {
	addr, server, err := s.resolve()
	s.mu.Lock()
	s.lastTry = time.Now()
	if err != nil {
		s.lastErr = err.Error()
	} else {
		s.lastErr = ""
		s.lastOK = &stunObservation{Server: server, MappedAddr: addr.String(), ObservedAt: time.Now()}
	}
	s.mu.Unlock()
}

// loop runs the bounded discovery cadence (one server per round; the
// rotation spreads load and avoids single-provider dependency).
func (s *stunClient) loop(stop <-chan struct{}) {
	t := time.NewTicker(s.interval)
	defer t.Stop()
	s.observe() // first observation immediately at startup
	for {
		select {
		case <-stop:
			return
		case <-t.C:
			s.observe()
		}
	}
}

// status returns the client's observability snapshot (never any secret).
func (s *stunClient) status() (servers []string, last *stunObservation, lastErr string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.servers...), s.lastOK, s.lastErr
}

// parseSTUNMappedAddress extracts XOR-MAPPED-ADDRESS (0x0020) or
// MAPPED-ADDRESS (0x0001) from a Binding success response.
func parseSTUNMappedAddress(msg []byte) *net.UDPAddr {
	if !IsSTUNMessage(msg) {
		return nil
	}
	mlen := int(binary.BigEndian.Uint16(msg[2:4]))
	off := stunHeaderLen
	end := off + mlen
	if end > len(msg) {
		end = len(msg)
	}
	for off+4 <= end {
		attr := binary.BigEndian.Uint16(msg[off : off+2])
		alen := int(binary.BigEndian.Uint16(msg[off+2 : off+4]))
		pad := (4 - alen%4) % 4
		if off+4+alen > end {
			return nil // malformed attributes: refuse to guess
		}
		val := msg[off+4 : off+4+alen]
		switch attr {
		case 0x0020: // XOR-MAPPED-ADDRESS
			return parseStunXORMapped(val)
		case 0x0001: // MAPPED-ADDRESS (fallback for ancient servers)
			return parseStunMapped(val)
		}
		off += 4 + alen + pad
	}
	return nil
}

func parseStunXORMapped(v []byte) *net.UDPAddr {
	// RFC 5389 §15.2 value layout: family(1) + port(2) + address(4)
	if len(v) < 7 || v[0] != 0x01 { // family IPv4 only (the fleet is IPv4)
		return nil
	}
	xport := binary.BigEndian.Uint16(v[1:3]) ^ uint16(stunMagicCookie>>16)
	raw := binary.BigEndian.Uint32(v[3:7]) ^ stunMagicCookie
	ip := net.IPv4(byte(raw>>24), byte(raw>>16), byte(raw>>8), byte(raw))
	return &net.UDPAddr{IP: ip, Port: int(xport)}
}

func parseStunMapped(v []byte) *net.UDPAddr {
	if len(v) < 7 || v[0] != 0x01 {
		return nil
	}
	port := int(binary.BigEndian.Uint16(v[1:3]))
	ip := net.IPv4(v[3], v[4], v[5], v[6])
	return &net.UDPAddr{IP: ip, Port: port}
}

// NormalizeSTUNList parses a user/server list ("host:port, host:port"),
// validating every entry; empty → default list.
func NormalizeSTUNList(s string) ([]string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, nil
	}
	var out []string
	for _, part := range strings.Split(s, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		host, port, err := net.SplitHostPort(part)
		if err != nil || host == "" {
			return nil, fmt.Errorf("wgtunnel: bad STUN server %q (want host:port)", part)
		}
		if p, err := net.LookupPort("udp", port); err != nil || p < 1 || p > 65535 {
			return nil, fmt.Errorf("wgtunnel: bad STUN port in %q", part)
		}
		out = append(out, part)
	}
	return out, nil
}
