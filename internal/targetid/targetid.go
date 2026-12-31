// Package targetid implements the V64 Workstream A target-identity model:
// the DNS-bound, controller-SIGNED record that binds the official identity
// of a measurement target (an F-Node) to its live public address.
//
// The record answers ONE question with evidence: "which public IPv4 does
// the official hostname resolve to RIGHT NOW, is it actually serving the
// official TLS identity on the measurement port, and who audited that?"
//
// Security model (mirrors internal/routeplan — same envelope discipline):
//   - records are ed25519-signed by the Controller identity key and
//     verified against the SAME pinned trust anchor as membership snapshots
//     and route leases;
//   - a record is bound to exactly one NetworkID (a record signed for
//     another network never applies);
//   - a record carries a bounded life (ExpiresAt) AND a DNS freshness
//     bound: it is only trusted while now-DnsObservedAt stays inside the
//     observed TTL window (a record older than its own TTL can never
//     authorize serving an address that DNS may have already moved);
//   - resolver DISAGREEMENT (split-horizon / poisoning symptoms) is
//     recorded and fails the record CLOSED for serving purposes;
//   - every record carries a per-target monotonic Rev and a Nonce (replay
//     distinction), so a newer record supersedes and an older one never
//     resurrects.
//
// The record is METADATA ONLY: it never carries measurement payload, and
// it never authorizes anything by itself — the C-3' steering lease
// (routeplan.SteeringLease) binds a worker's serving authorization to a
// specific audited record revision.
package targetid

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"fmt"
	mathrand "math/rand/v2"
	"net"
	"os"
	"sort"
	"strings"
	"time"
)

// RecordVersion is the current target-identity record format version.
const RecordVersion = 1

// SkewSec is the clock-skew allowance (mirrors routeplan.LeaseSkewSec).
const SkewSec = 300

// DefaultTTLWindow bounds a record's DNS-freshness life when the observed
// DNS TTL is unusable (0/absurd): conservative, and a multiple of the
// default heartbeat cadence.
const DefaultTTLWindow = 300

// MinTTLWindow / MaxTTLWindow clamp the effective freshness window.
// V65-4.5C: the AUTHORITATIVE TTL is honored exactly when it is shorter —
// an operator-set 1-second zone TTL means a 1-second window, never a
// padded 60s claim that outlives the DNS truth (a stale address is never
// kept usable by a synthetic floor). The only floor is 1 second; the cap
// keeps no record claiming freshness for hours.
const (
	MinTTLWindow = 1
	MaxTTLWindow = 3600
)

// PublicResolvers are the independent recursive vantage points every
// resolution is cross-checked against, IN ADDITION to the host's own
// configured resolvers (split-horizon detection needs vantage diversity).
var PublicResolvers = []string{"1.1.1.1:53", "8.8.8.8:53", "9.9.9.9:53"}

// Record is the controller-signed, DNS-bound identity of ONE official
// measurement target. Field semantics:
//
//	NodeID / ServerID / Hostname — the official identity triple: the
//	  swarm NodeID of the target node, its Ookla platform Server ID and
//	  its REGISTERED public hostname (what clients resolve and what the
//	  platform listing returns; never an IP literal);
//	IPv4 / Port — the resolved public IPv4 of that hostname and the
//	  measurement port the daemon serves;
//	TlsSHA256 / TlsNotAfter / TlsSANs — the SERVED leaf certificate
//	  identity observed by a full-verification TLS probe;
//	DnsTTL / DnsObservedAt / DnsResolvers — the DNS evidence: observed
//	  TTL, observation timestamp, and which resolvers agreed;
//	DnsSplitHorizon — resolvers DISAGREED (fail-closed for serving);
//	Reachable — the TCP+TLS probe succeeded against IPv4:Port with
//	  ServerName=Hostname under full verification.
type Record struct {
	Version         int      `json:"version"`              // RecordVersion
	NetworkID       string   `json:"network_id"`           // binding: exactly the swarm NetworkID
	NodeID          string   `json:"node_id"`              // swarm NodeID of the target node
	ServerID        string   `json:"server_id,omitempty"`  // official Ookla Server ID ("16143")
	Hostname        string   `json:"hostname"`             // registered FQDN (lowercase)
	Port            int      `json:"port"`                 // measurement port (8080)
	IPv4            string   `json:"ipv4"`                 // resolved public IPv4 (dotted quad)
	TlsSHA256       string   `json:"tls_sha256,omitempty"` // hex sha256 of the served leaf cert
	TlsNotAfter     int64    `json:"tls_not_after,omitempty"`
	TlsSANs         []string `json:"tls_sans,omitempty"`
	DnsTTL          int      `json:"dns_ttl"`
	DnsObservedAt   int64    `json:"dns_observed_at"` // unix seconds
	DnsResolvers    []string `json:"dns_resolvers"`   // resolvers that returned the address
	DnsSplitHorizon bool     `json:"dns_split_horizon,omitempty"`
	DnsQuorum       bool     `json:"dns_quorum,omitempty"`
	DnsMultiA       bool     `json:"dns_multi_a,omitempty"`  // V66 P0-03: the name carries >1 address
	DnsAllIPv4      []string `json:"dns_all_ipv4,omitempty"` // V66 P0-03: the complete consensus set (sorted)
	Reachable       bool     `json:"reachable"`
	Rev             int64    `json:"rev"`        // per-target monotonic record revision
	IssuedAt        int64    `json:"issued_at"`  // unix seconds
	ExpiresAt       int64    `json:"expires_at"` // unix seconds; expiry fails closed
	Nonce           string   `json:"nonce"`      // 16 hex; distinguishes same-rev reissues
	Note            string   `json:"note,omitempty"`
}

// Canonical returns the deterministic byte encoding that is signed.
func (r Record) Canonical() []byte {
	b, _ := json.Marshal(r)
	return b
}

// Digest returns the hex sha256 of the canonical encoding — the audit
// binding a steering lease carries.
func (r Record) Digest() string {
	sum := sha256.Sum256(r.Canonical())
	return hex.EncodeToString(sum[:])
}

// Validate checks the record's own coherence (not the signature).
func (r Record) Validate() error {
	if r.Version != RecordVersion {
		return fmt.Errorf("target identity: unsupported version %d", r.Version)
	}
	if err := ValidateHostname(r.Hostname); err != nil {
		return err
	}
	ip := net.ParseIP(strings.TrimSpace(r.IPv4))
	if ip == nil || ip.To4() == nil {
		return fmt.Errorf("target identity: %q is not an IPv4 address", r.IPv4)
	}
	v4 := ip.To4()
	if v4.IsLoopback() || v4.IsMulticast() || v4.IsLinkLocalUnicast() || v4.IsUnspecified() || v4.Equal(net.IPv4bcast) ||
		v4.IsPrivate() || v4.IsUnspecified() {
		return fmt.Errorf("target identity: %q is not a global unicast address", r.IPv4)
	}
	if r.Port < 1 || r.Port > 65535 {
		return fmt.Errorf("target identity: port %d out of bounds", r.Port)
	}
	if r.NodeID == "" {
		return fmt.Errorf("target identity: node_id missing")
	}
	if r.ServerID != "" {
		if len(r.ServerID) > 16 {
			return fmt.Errorf("target identity: server id too long")
		}
		for _, c := range r.ServerID {
			if c < '0' || c > '9' {
				return fmt.Errorf("target identity: server id %q must be the numeric Ookla Server ID", r.ServerID)
			}
		}
	}
	if r.NetworkID == "" {
		return fmt.Errorf("target identity: network_id missing")
	}
	if r.IssuedAt <= 0 || r.ExpiresAt <= r.IssuedAt {
		return fmt.Errorf("target identity: bad issued/expiry window (%d..%d)", r.IssuedAt, r.ExpiresAt)
	}
	if r.Nonce == "" || len(r.Nonce) > 64 {
		return fmt.Errorf("target identity: nonce missing or oversized")
	}
	if r.DnsObservedAt <= 0 || r.DnsTTL < 0 {
		return fmt.Errorf("target identity: dns observation incomplete (observed_at %d, ttl %d)", r.DnsObservedAt, r.DnsTTL)
	}
	for _, san := range r.TlsSANs {
		if len(san) > 253 {
			return fmt.Errorf("target identity: tls SAN too long")
		}
	}
	return nil
}

// TTLWindow returns the effective DNS freshness window: the observed TTL
// clamped to [MinTTLWindow, MaxTTLWindow] (DefaultTTLWindow when the
// observed TTL carries no usable value).
func (r Record) TTLWindow() int64 {
	ttl := int64(r.DnsTTL)
	if ttl <= 0 {
		ttl = DefaultTTLWindow
	}
	if ttl < MinTTLWindow {
		ttl = MinTTLWindow
	}
	if ttl > MaxTTLWindow {
		ttl = MaxTTLWindow
	}
	return ttl
}

// DnsFresh reports whether the DNS observation is still inside its
// freshness window at time now (the resolved address has not possibly
// rotated underneath the record).
func (r Record) DnsFresh(now int64) bool {
	return now-r.DnsObservedAt <= r.TTLWindow()
}

// Expired reports whether the record is past its signed life (with the
// shared skew allowance).
func (r Record) Expired(now int64) bool {
	if r.ExpiresAt <= 0 {
		return true
	}
	return now-r.ExpiresAt > SkewSec
}

// ServingEligible is the closed serving gate over the identity itself:
// unexpired, DNS-fresh, resolver-consensus (no split-horizon flag AND
// quorum met), single-address (V66 P0-03: a MultiA name is never served —
// the official client pins ONE resolver-chosen address this controller
// cannot predict), official Server ID present, and a passing
// reachability+TLS probe. A target identity that fails ANY leg is not
// eligible to back a steering lease, no matter who signed it.
func (r Record) ServingEligible(now int64) error {
	if r.Expired(now) {
		return fmt.Errorf("target identity: expired (expires_at %d)", r.ExpiresAt)
	}
	if !r.DnsFresh(now) {
		return fmt.Errorf("target identity: dns observation stale (age %ds > window %ds)", now-r.DnsObservedAt, r.TTLWindow())
	}
	if r.DnsSplitHorizon {
		return fmt.Errorf("target identity: resolver disagreement recorded (split-horizon); serving refused")
	}
	if !r.DnsQuorum {
		return fmt.Errorf("target identity: resolver quorum not met (need >=2 agreeing vantages incl. one independent public resolver); serving refused")
	}
	if r.DnsMultiA {
		return fmt.Errorf("target identity: name carries multiple addresses %v (MultiA); the client pins one resolver-chosen address the controller cannot predict; serving refused", r.DnsAllIPv4)
	}
	if r.ServerID == "" {
		return fmt.Errorf("target identity: official Ookla Server ID missing; serving refused (V65-4.5A)")
	}
	for _, c := range r.ServerID {
		if c < '0' || c > '9' {
			return fmt.Errorf("target identity: server id %q is not the numeric Ookla Server ID; serving refused", r.ServerID)
		}
	}
	if !r.Reachable {
		return fmt.Errorf("target identity: reachability probe never passed; serving refused")
	}
	if r.TlsNotAfter > 0 && now > r.TlsNotAfter {
		return fmt.Errorf("target identity: served certificate expired at %d", r.TlsNotAfter)
	}
	return nil
}

// BoundTo verifies the record is addressed to this network.
func (r Record) BoundTo(networkID string) error {
	if r.NetworkID != networkID {
		return fmt.Errorf("target identity: bound to network %q, not this network", r.NetworkID)
	}
	return nil
}

// Envelope is the signed transport form (identical shape to
// routeplan.LeaseEnvelope — one envelope discipline across the control
// plane).
type Envelope struct {
	Payload []byte `json:"payload"` // canonical Record JSON
	Sig     []byte `json:"sig"`     // ed25519 signature over Payload
	KeyID   string `json:"key_id,omitempty"`
}

// SignRecord signs the canonical record with the controller's ed25519
// identity key.
func SignRecord(priv ed25519.PrivateKey, r Record) (Envelope, error) {
	if len(priv) != ed25519.PrivateKeySize {
		return Envelope{}, fmt.Errorf("target identity: signer key is not ed25519")
	}
	if err := r.Validate(); err != nil {
		return Envelope{}, err
	}
	payload := r.Canonical()
	return Envelope{
		Payload: payload,
		Sig:     ed25519.Sign(priv, payload),
		KeyID:   hex.EncodeToString(priv.Public().(ed25519.PublicKey)[:8]),
	}, nil
}

// VerifyRecord checks the envelope signature against the pinned controller
// public key and returns the parsed record (signature first; the caller
// then applies BoundTo/ServingEligible).
func VerifyRecord(pub ed25519.PublicKey, env Envelope) (Record, error) {
	var r Record
	if len(pub) != ed25519.PublicKeySize {
		return r, fmt.Errorf("target identity: anchor key is not ed25519")
	}
	if len(env.Payload) == 0 || len(env.Sig) != ed25519.SignatureSize {
		return r, fmt.Errorf("target identity: malformed envelope")
	}
	if !ed25519.Verify(pub, env.Payload, env.Sig) {
		return r, fmt.Errorf("target identity: signature verification failed")
	}
	if err := json.Unmarshal(env.Payload, &r); err != nil {
		return r, fmt.Errorf("target identity: unparseable payload")
	}
	if err := r.Validate(); err != nil {
		return r, err
	}
	return r, nil
}

// NewNonce returns a fresh 16-hex record nonce.
func NewNonce() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// ValidateHostname enforces the closed registered-hostname shape: a
// lowercase FQDN (letters, digits, hyphen segments, at least one dot, no
// IP literal, no underscore/wildcard/protocol).
func ValidateHostname(h string) error {
	h = strings.TrimSpace(h)
	if h == "" {
		return fmt.Errorf("target identity: hostname missing")
	}
	if len(h) > 253 {
		return fmt.Errorf("target identity: hostname too long")
	}
	if net.ParseIP(h) != nil {
		return fmt.Errorf("target identity: hostname must be the registered FQDN, not an IP literal")
	}
	if strings.ToLower(h) != h {
		return fmt.Errorf("target identity: hostname %q must be lowercase", h)
	}
	labels := strings.Split(h, ".")
	if len(labels) < 2 {
		return fmt.Errorf("target identity: hostname %q is not an FQDN", h)
	}
	for _, l := range labels {
		if l == "" || len(l) > 63 {
			return fmt.Errorf("target identity: bad label in hostname %q", h)
		}
		if !strings.HasPrefix(l, "-") && !strings.HasSuffix(l, "-") {
			continue
		}
		return fmt.Errorf("target identity: bad label in hostname %q", h)
	}
	return nil
}

// ---------------------------------------------------------------------------
// DNS resolution (raw wire queries: net.Resolver hides TTLs; the record's
// freshness bound NEEDS the TTL, so the query is implemented directly).

// Observation is one multi-vantage resolution result.
type Observation struct {
	Hostname     string
	IPv4         string
	AllIPv4      []string // V66 P0-03: the COMPLETE address set seen for the name (sorted)
	TTL          int      // minimum TTL across answers, chain hops and vantages (seconds)
	Resolvers    []string // resolvers that returned IPv4
	SplitHorizon bool     // vantages disagreed on the ADDRESS SET
	MultiA       bool     // the name legitimately carries MORE THAN ONE address (V66 P0-03)
	Quorum       bool     // >=2 agreeing vantages incl. >=1 independent public resolver (V65-4.5C)
	QueriedAt    int64
}

// Resolve performs the A-record lookup for hostname from the host's own
// configured resolvers PLUS the independent public vantage points, and
// fails closed on disagreement (split-horizon / poisoning symptoms) — the
// record keeps the disagreement visible for audit but is never serving-
// eligible. All vantages are queried with a per-vantage timeout; a vantage
// that cannot be reached is simply not part of the consensus (at least one
// answer is required, and ALL answers must agree). QUORUM (V65-4.5C): the
// consensus counts only when at least TWO distinct vantages agree AND at
// least one of them is an independent public resolver — one host's own
// resolver path is never independent network vantage, and below quorum the
// observation is not serving-eligible (fail closed, never padded).
//
// V66 P0-03 (multi-address handling): each vantage's answer is the FULL
// address SET (a legitimately round-robined zone returns the same set in
// different orders — comparing only the first record per vantage, as V64/
// V65 did, FALSE-POSITIVED split-horizon on such zones). Consensus is now
// SET equality across vantages. A consensus set with more than one
// address is recorded as MultiA: the official client pins ONE address (the
// resolver's first) that this controller cannot predict, so a MultiA name
// is NEVER serving-eligible (fail closed, honestly recorded — the operator
// moves the target to a single-address zone or pins the address).
func Resolve(ctx context.Context, hostname string) (*Observation, error) {
	if err := ValidateHostname(hostname); err != nil {
		return nil, err
	}
	servers := systemResolvers()
	// dedup (a system resolver that IS a public vantage answers once)
	seenSrv := map[string]bool{}
	dedup := servers[:0]
	for _, s := range append(servers, PublicResolvers...) {
		if !seenSrv[s] {
			seenSrv[s] = true
			dedup = append(dedup, s)
		}
	}
	servers = dedup
	publicSet := map[string]bool{}
	for _, p := range PublicResolvers {
		publicSet[p] = true
	}
	type answer struct {
		server string
		ips    []string
		ttl    int
	}
	var answers []answer
	var lastErr error
	for _, s := range servers {
		ips, ttl, err := queryA(ctx, s, hostname)
		if err != nil {
			lastErr = err
			continue
		}
		answers = append(answers, answer{server: s, ips: ips, ttl: ttl})
	}
	if len(answers) == 0 {
		return nil, fmt.Errorf("target identity: no resolver answered for %q (last: %v)", hostname, lastErr)
	}
	obs := &Observation{Hostname: hostname, QueriedAt: time.Now().Unix()}
	// consensus over the address SET each vantage returned (canonical:
	// dedup + sorted)
	key := func(ips []string) string {
		seen := map[string]bool{}
		var out []string
		for _, ip := range ips {
			if !seen[ip] {
				seen[ip] = true
				out = append(out, ip)
			}
		}
		sort.Strings(out)
		return strings.Join(out, ",")
	}
	setKey := ""
	union := map[string]bool{}
	publicAgree := false
	for _, a := range answers {
		k := key(a.ips)
		if setKey == "" {
			setKey = k
		} else if k != setKey {
			obs.SplitHorizon = true // vantages returned DIFFERENT sets
		}
		for _, ip := range a.ips {
			union[ip] = true
		}
		if publicSet[a.server] {
			publicAgree = true
		}
		if a.ttl > 0 && (obs.TTL == 0 || a.ttl < obs.TTL) {
			obs.TTL = a.ttl
		}
	}
	// the record's IPv4: the first address of the FIRST vantage's answer
	// (the client pin-first behavior mirrors the same resolver order; a
	// single-address consensus is deterministic, a multi-address one is
	// marked MultiA and never served).
	obs.IPv4 = answers[0].ips[0]
	for ip := range union {
		obs.AllIPv4 = append(obs.AllIPv4, ip)
	}
	sort.Strings(obs.AllIPv4)
	obs.MultiA = len(union) > 1
	obs.Quorum = len(answers) >= 2 && publicAgree && !obs.SplitHorizon
	var rs []string
	for _, a := range answers {
		rs = append(rs, a.server)
	}
	sort.Strings(rs)
	obs.Resolvers = rs
	return obs, nil
}

// systemResolvers reads /etc/resolv.conf nameservers (the host's own
// recursive path; empty when unparseable — the public vantages remain).
func systemResolvers() []string {
	b, err := readFileEtcResolv()
	if err != nil {
		return nil
	}
	var out []string
	for _, line := range strings.Split(string(b), "\n") {
		f := strings.Fields(line)
		if len(f) == 2 && f[0] == "nameserver" {
			ip := net.ParseIP(f[1])
			if ip == nil {
				continue
			}
			out = append(out, net.JoinHostPort(f[1], "53"))
		}
	}
	return out
}

// queryA performs ONE raw UDP DNS A query against server (host:port),
// following CNAME referrals (bounded) inside the same vantage, and
// returns the FINAL hop's COMPLETE address set (V66 P0-03: every A record
// of the terminal name — a round-robined zone's set, not just the first
// record) and the MINIMUM TTL across the traversed chain. Bounded by ctx.
func queryA(ctx context.Context, server, hostname string) ([]string, int, error) {
	name := hostname
	minTTL := 0
	for hop := 0; hop < 5; hop++ { // CNAME chain bound (RFC 1035 resolver loop guard)
		ips, ttl, cname, err := queryAOnce(ctx, server, name)
		if err != nil {
			return nil, 0, err
		}
		if minTTL == 0 || (ttl > 0 && ttl < minTTL) {
			minTTL = ttl
		}
		if len(ips) > 0 {
			return ips, minTTL, nil
		}
		if cname == "" {
			return nil, minTTL, fmt.Errorf("dns: no A record at chain end for %q", hostname)
		}
		if err := ValidateHostname(cname); err != nil {
			return nil, 0, fmt.Errorf("dns: cname target %q: %v", cname, err)
		}
		name = cname
	}
	return nil, 0, fmt.Errorf("dns: cname chain too deep for %q", hostname)
}

// queryAOnce performs ONE exchange and returns the parsed answer.
func queryAOnce(ctx context.Context, server, hostname string) (ips []string, ttl int, cname string, err error) {
	deadline, ok := ctx.Deadline()
	if !ok {
		deadline = time.Now().Add(3 * time.Second)
	}
	q := buildQuery(hostname)
	var conn net.Conn
	if udpDialer != nil {
		conn, err = udpDialer(ctx, "udp", server)
	} else {
		d := net.Dialer{}
		conn, err = d.DialContext(ctx, "udp", server)
	}
	if err != nil {
		return nil, 0, "", err
	}
	defer conn.Close()
	_ = conn.SetDeadline(deadline)
	if _, err := conn.Write(q); err != nil {
		return nil, 0, "", err
	}
	buf := make([]byte, 1500)
	n, rerr := conn.Read(buf)
	if rerr != nil {
		return nil, 0, "", rerr
	}
	return parseA(buf[:n], q, hostname)
}

// buildQuery encodes a minimal recursive A question for hostname.
func buildQuery(hostname string) []byte {
	var b []byte
	id := uint16(mathrand.IntN(1 << 16)) // DNS transaction id, not a secret
	b = append(b, byte(id>>8), byte(id))
	b = append(b, 0x01, 0x00)                                     // RD=1
	b = append(b, 0x00, 0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00) // QD=1
	for _, label := range strings.Split(hostname, ".") {
		b = append(b, byte(len(label)))
		b = append(b, label...)
	}
	b = append(b, 0x00)
	b = append(b, 0x00, 0x01, 0x00, 0x01) // QTYPE=A, QCLASS=IN
	return b
}

// parseA walks ONE validated DNS response and returns the resolved A
// record (with its TTL) or, when the answer section only carries a CNAME,
// the CNAME target for chain-following.
//
// V65-4.5C response validation (every check fail-closed):
//   - transaction ID matches the outstanding query (off-path/suffix
//     blind response rejected);
//   - QR=1, opcode=0, RCODE=0 (an error answer is not an address);
//   - QDCOUNT=1 and the QUESTION SECTION byte-identical to the query's
//     (question/answer matching — the response must answer OUR question);
//   - every accepted A record's OWNER name equals the queried name (or
//     the terminal CNAME target within the same message), its TYPE is A,
//     its CLASS is IN, and its RDLENGTH is exactly 4;
//   - CNAME answers' owner must equal the queried name and their target
//     must be a well-formed name.
func parseA(resp []byte, query []byte, hostname string) (ips []string, ttl int, cname string, err error) {
	if len(resp) < 12 {
		return nil, 0, "", fmt.Errorf("dns: short response")
	}
	// transaction id must match the outstanding query
	if resp[0] != query[0] || resp[1] != query[1] {
		return nil, 0, "", fmt.Errorf("dns: transaction id mismatch")
	}
	// header flags: QR=1, opcode=0, RCODE=0
	if resp[2]&0x80 == 0 {
		return nil, 0, "", fmt.Errorf("dns: not a response (QR=0)")
	}
	if resp[2]&0x78 != 0 {
		return nil, 0, "", fmt.Errorf("dns: unsupported opcode")
	}
	if resp[3]&0x0F != 0 {
		return nil, 0, "", fmt.Errorf("dns: rcode %d (server failure)", resp[3]&0x0F)
	}
	qd := int(resp[4])<<8 | int(resp[5])
	an := int(resp[6])<<8 | int(resp[7])
	if qd != 1 {
		return nil, 0, "", fmt.Errorf("dns: qdcount %d (want 1)", qd)
	}
	if an == 0 {
		return nil, 0, "", fmt.Errorf("dns: zero answers")
	}
	// the question section must be byte-identical to the query's own
	qEnd := 12
	_, o, perr := skipName(resp, qEnd)
	if perr != nil {
		return nil, 0, "", perr
	}
	qEnd = o + 4
	if qEnd > len(resp) {
		return nil, 0, "", fmt.Errorf("dns: question overruns")
	}
	if !bytesEqual(resp[12:qEnd], query[12:qEnd]) {
		return nil, 0, "", fmt.Errorf("dns: question section mismatch")
	}
	wantName := strings.ToLower(hostname)
	curName := wantName // the name the next accepted record must be owned by
	var lastCNAME string
	off := qEnd
	found := []string{} // V66 P0-03: EVERY A record of the terminal name
	seen := map[string]bool{}
	minSeen := 0 // minimum TTL across every accepted record in the chain
	for i := 0; i < an && off < len(resp); i++ {
		owner, o, perr := skipName(resp, off)
		if perr != nil {
			return nil, 0, "", perr
		}
		off = o
		if off+10 > len(resp) {
			return nil, 0, "", fmt.Errorf("dns: answer header overruns")
		}
		typ := int(resp[off])<<8 | int(resp[off+1])
		class := int(resp[off+2])<<8 | int(resp[off+3])
		ttl := int(resp[off+4])<<24 | int(resp[off+5])<<16 | int(resp[off+6])<<8 | int(resp[off+7])
		rdlen := int(resp[off+8])<<8 | int(resp[off+9])
		off += 10
		if off+rdlen > len(resp) {
			return nil, 0, "", fmt.Errorf("dns: rdata overruns")
		}
		ownerLower := strings.ToLower(owner)
		switch typ {
		case 5: // CNAME
			if ownerLower != curName {
				return nil, 0, "", fmt.Errorf("dns: cname owner %q does not match %q", owner, curName)
			}
			target, o2, perr := skipName(resp, off)
			if perr != nil || o2 != off+rdlen {
				return nil, 0, "", fmt.Errorf("dns: cname rdata malformed")
			}
			if target == "" {
				return nil, 0, "", fmt.Errorf("dns: cname target empty")
			}
			if minSeen == 0 || (ttl > 0 && ttl < minSeen) {
				minSeen = ttl
			}
			lastCNAME = strings.ToLower(target)
			curName = lastCNAME
		case 1: // A
			if class != 1 {
				return nil, 0, "", fmt.Errorf("dns: A record class %d (want IN)", class)
			}
			if rdlen != 4 {
				return nil, 0, "", fmt.Errorf("dns: A record rdlength %d (want 4)", rdlen)
			}
			if ownerLower != curName {
				return nil, 0, "", fmt.Errorf("dns: A record owner %q does not match %q", owner, curName)
			}
			if minSeen == 0 || (ttl > 0 && ttl < minSeen) {
				minSeen = ttl
			}
			ip := net.IP(resp[off : off+4]).String()
			if !seen[ip] {
				seen[ip] = true
				found = append(found, ip)
			}
		}
		off += rdlen
	}
	if len(found) > 0 {
		return found, minSeen, "", nil
	}
	if lastCNAME != "" {
		// CNAME present but no A in this message: follow the chain with a
		// fresh query for the target (bounded by queryA's hop loop); the
		// traversed CNAME TTL participates in the chain minimum.
		return nil, minSeen, lastCNAME, nil
	}
	return nil, 0, "", fmt.Errorf("dns: no A record in answers")
}

// bytesEqual is the bounded helper for the question-section comparison.
func bytesEqual(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// skipName advances past a (possibly compressed) domain name, returning
// the name bytes and the offset AFTER the name in the message.
func skipName(msg []byte, off int) (string, int, error) {
	var sb strings.Builder
	jumps := 0
	end := -1
	for {
		if off >= len(msg) {
			return "", 0, fmt.Errorf("dns: name overruns")
		}
		l := int(msg[off])
		if l == 0 {
			off++
			if end == -1 {
				end = off
			}
			return sb.String(), end, nil
		}
		if l&0xC0 == 0xC0 { // compression pointer
			if off+2 > len(msg) {
				return "", 0, fmt.Errorf("dns: pointer overruns")
			}
			ptr := int(msg[off]&0x3F)<<8 | int(msg[off+1])
			if end == -1 {
				end = off + 2
			}
			off = ptr
			jumps++
			if jumps > 16 {
				return "", 0, fmt.Errorf("dns: pointer loop")
			}
			continue
		}
		if off+1+l > len(msg) {
			return "", 0, fmt.Errorf("dns: label overruns")
		}
		if sb.Len() > 0 {
			sb.WriteByte('.')
		}
		sb.Write(msg[off+1 : off+1+l])
		off += 1 + l
	}
}

// ---------------------------------------------------------------------------
// TLS identity probe (full verification — the same check an official
// client performing hostname verification would run).

// TlsIdentity is the observed serving identity.
type TlsIdentity struct {
	SHA256   string   // hex sha256 of the DER leaf
	NotAfter int64    // unix seconds
	SANs     []string // DNS SANs of the leaf
}

// ProbeTLS dials ip:port with SNI=hostname under FULL verification (system
// roots, TLS 1.2+) and captures the served leaf identity. This is the
// external-reachability + TLS-identity leg of the target identity: DNS
// alone never proves an address can serve.
func ProbeTLS(ctx context.Context, hostname, ip string, port int) (*TlsIdentity, error) {
	deadline, ok := ctx.Deadline()
	if !ok {
		deadline = time.Now().Add(5 * time.Second)
	}
	d := net.Dialer{Deadline: deadline}
	raw, err := d.DialContext(ctx, "tcp", net.JoinHostPort(ip, fmt.Sprint(port)))
	if err != nil {
		return nil, fmt.Errorf("target identity: tcp probe: %w", err)
	}
	defer raw.Close()
	cfg := &tls.Config{ServerName: hostname, MinVersion: tls.VersionTLS12}
	if tlsClient != nil {
		cfg = tlsClient(hostname)
	}
	c := tls.Client(raw, cfg)
	_ = c.SetDeadline(deadline)
	if err := c.HandshakeContext(ctx); err != nil {
		return nil, fmt.Errorf("target identity: tls handshake: %w", err)
	}
	certs := c.ConnectionState().PeerCertificates
	if len(certs) == 0 {
		return nil, fmt.Errorf("target identity: no peer certificate")
	}
	leaf := certs[0]
	der := make([]byte, len(leaf.Raw))
	copy(der, leaf.Raw)
	sum := sha256.Sum256(der)
	sans := append([]string(nil), leaf.DNSNames...)
	c.Close()
	return &TlsIdentity{
		SHA256:   hex.EncodeToString(sum[:]),
		NotAfter: leaf.NotAfter.Unix(),
		SANs:     sans,
	}, nil
}

// Observe runs the full target-identity observation for one hostname:
// multi-vantage DNS resolution + the TLS serving probe against the resolved
// address. It NEVER mutates anything; failures are evidence, and the
// caller decides record issuance from the returned observation.
func Observe(ctx context.Context, hostname string, port int) (*Observation, *TlsIdentity, error) {
	obs, err := Resolve(ctx, hostname)
	if err != nil {
		return obs, nil, err
	}
	tlsID, perr := ProbeTLS(ctx, hostname, obs.IPv4, port)
	if perr != nil {
		// The DNS observation stands (with Reachable=false semantics for the
		// caller); the probe failure is returned as the error so the caller
		// records an honest non-serving observation.
		return obs, nil, perr
	}
	return obs, tlsID, nil
}

// readFileEtcResolv is swappable for tests (same package).
var readFileEtcResolv = func() ([]byte, error) { return os.ReadFile("/etc/resolv.conf") }

// udpDialer / tlsClient are swappable for tests (same package); nil means
// the production dialer / full-verification config.
var (
	udpDialer func(ctx context.Context, network, addr string) (net.Conn, error)
	tlsClient func(hostname string) *tls.Config
)
