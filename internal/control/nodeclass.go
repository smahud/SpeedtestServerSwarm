package control

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/smahud/SpeedtestServerSwarm/internal/durable"
)

// V59 Part 5 — VERIFIED NODE INTELLIGENCE. The controller's runtime node
// classification + official-registration verification subsystem.
// V60 Part 14 — NI-01..NI-10 hardening (audit corrections; the engine's
// verified surface, lifecycle rules and security posture are preserved):
//
//   - NI-01: a signed HEARTBEAT endpoint change now invalidates verification
//     currency and forces a re-verification exactly like a re-enrollment
//     (previously only the enroll path did).
//   - NI-02: asynchronous verification results are bound to the member +
//     endpoint generation that initiated them: a member that left, was
//     revoked, or changed endpoints mid-lookup can no longer receive (or be
//     restored by) a stale result.
//   - NI-03: a hostname match alone never grants platform-verified F-Node
//     status any more — the grant additionally requires the member endpoint
//     to present a CA-valid TLS identity covering the platform-listed
//     hostname (ownership binding); a completed TLS handshake for a
//     DIFFERENT name is marked conflict (positive counter-evidence).
//   - NI-04: source failures enrich the honest note with the as-of semantics
//     of the retained facts (historical vs current).
//   - NI-05: an endpoint transition to an IP literal no longer ERASES a
//     previously verified classification — the class and evidence are
//     retained with the reduced verification capability recorded honestly.
//   - NI-06: every classification persistence failure is captured in
//     intelErr and exposed on the operator intel-status route; verifyOne
//     rolls back its in-memory mutation when its durable write fails;
//     orphaned records (no live member) no longer conflict-mark live members
//     and are surfaced in intel-status.
//   - NI-07: the platform response is validated harder — redirects are
//     refused (never followed), a listing entry with a malformed/empty
//     Server ID is treated as an inconclusive response (never as
//     unregistered-or-verified), the listed host port is compared with the
//     enrolled endpoint port, and stored strings are bounded.
//   - NI-08: the verification pass is bounded by a time budget, measured
//     (pass duration / job counts / probe volumes recorded in intel-stats),
//     and the O(N²) per-member cross-scan was removed (the order-independent
//     per-pass duplicate scan remains the single conflict authority).
//
// Canonical model (operator node-model addendum 2026-12-29 §3.7–3.12, the
// V59 Part 5 matrix):
//
//   - Classification (F/STC/H/E) is SEPARATE from administrative role,
//     membership, registration, reachability, health and eligibility.
//     Classification NEVER grants authority (no roleGrants, no admin
//     surface, no scheduling priority).
//   - F-Node  = official Ookla registration (Server ID, listed host).
//   - STC/H   = operator-declared intent (never inferred from silence).
//   - E-Node  = historical external classification only; never assigned,
//     never eligible, never scheduled.
//   - "Pending" is a VERIFICATION STATE, not a fifth classification: an
//     undeclared member without platform evidence keeps Class="" and the
//     product reports it honestly as pending verification.
//
// Lifecycle rules (V59 5.8 / node-model §3.10, hardened by the V56 incident):
//
//   - A temporary external-API failure NEVER revokes a confirmed class —
//     the record keeps the last verified facts and records
//     source_unavailable truthfully.
//   - A platform listing that disappears does NOT demote an
//     operator-confirmed F-Node; a platform-verified (not operator
//     confirmed) one transitions to stale (evidence no longer
//     reproduced) while keeping its class.
//   - Conflicts (duplicate Server ID claims, declared-vs-platform Server
//     ID mismatch, TLS identity contradiction, listed-port mismatch) are
//     detected and marked, never silently resolved.
//
// Security posture (V59 Part 18, unchanged):
//
//   - The verification target is a FIXED official platform endpoint; the
//     queried hostname derives from the member's enrollment-bound
//     endpoint (binder-protected). No arbitrary member-supplied URL is
//     ever fetched (no SSRF surface). The TLS identity probe targets the
//     member's own ADMISSION-VALIDATED endpoint through the same resolved
//     private-range dial guard as probeReachable.
//   - Bounded work: one serial platform lookup + one TLS probe per due
//     member per tick, 10s/5s timeouts, failure backoff, a per-pass time
//     budget, NO queries on the heartbeat path.
//   - The full record set is operator-only (admin routes, wrap() auth);
//     it never enters Member/gossip/snapshots, so signed-snapshot
//     compatibility is untouched by construction.

// Canonical node classes (never a fifth class for "unknown").
const (
	ClassFNode = "fnode" // Functional Node — official Ookla registration
	ClassSTC   = "stc"   // Speedtest Test Client Node (operator-declared)
	ClassHNode = "hnode" // Helper Node (operator-declared)
	ClassENode = "enode" // Edge Node — historical, never auto-assigned
)

// ValidClasses is the closed classification set.
var ValidClasses = map[string]bool{
	ClassFNode: true, ClassSTC: true, ClassHNode: true, ClassENode: true,
}

// Classification verification states (V59 5.8).
const (
	ClsStateVerified = "verified"           // platform evidence currently reproduced
	ClsStateOperator = "operator_confirmed" // operator declaration stands (no demotion on external gaps)
	ClsStatePending  = "pending"            // not yet classifiable; NEVER a class
	ClsStateStale    = "stale"              // previously platform-verified; listing no longer reproduced
	ClsStateConflict = "conflict"           // contradictory evidence; operator disposition required
	ClsStateSrcFail  = "source_unavailable" // verification source unreachable; facts retained
)

// NodeIntelConfig bounds the verification engine.
type NodeIntelConfig struct {
	Enabled    bool          // engine armed (controller role only in production)
	Interval   time.Duration // re-verify cadence per member (default 30m)
	PassBudget time.Duration // hard per-pass wall-clock budget (default 15m; 0 = the default)
}

// DefaultNodeIntelInterval is the conservative default cadence.
const DefaultNodeIntelInterval = 30 * time.Minute

// DefaultIntelPassBudget bounds one verification pass (NI-08): remaining
// due members simply stay due for the next tick — work is bounded, never
// piled up.
const DefaultIntelPassBudget = 15 * time.Minute

// ClassRecord is one member's node-intelligence record. Durable in
// classifications.json (operator-only surface; NOT gossip-safe data).
type ClassRecord struct {
	NodeID   string `json:"node_id"`
	Class    string `json:"class,omitempty"` // fnode|stc|hnode|enode ("" = pending)
	State    string `json:"state"`           // one of ClsState*
	ServerID string `json:"server_id,omitempty"`
	Sponsor  string `json:"sponsor,omitempty"`
	RegHost  string `json:"reg_host,omitempty"` // platform-listed host (host[:port])
	Listed   bool   `json:"listed,omitempty"`   // platform listing currently reproduced

	// TLS identity evidence (NI-03): the endpoint's TLS handshake succeeded
	// with a CA-valid certificate covering the endpoint hostname.
	TLSVerified  bool  `json:"tls_verified,omitempty"`
	TLSNotAfter  int64 `json:"tls_not_after,omitempty"`
	TLSCheckedAt int64 `json:"tls_checked_at,omitempty"`

	// Operator declaration (authoritative intent; evidence still gathered).
	DeclaredClass    string `json:"declared_class,omitempty"`
	DeclaredServerID string `json:"declared_server_id,omitempty"`
	DeclaredAt       int64  `json:"declared_at,omitempty"`

	LastVerifiedAt int64  `json:"last_verified_at,omitempty"` // last time platform evidence reproduced
	LastCheckedAt  int64  `json:"last_checked_at,omitempty"`
	NextCheckAt    int64  `json:"next_check_at,omitempty"` // now + interval (with failure backoff)
	FailCount      int    `json:"fail_count,omitempty"`
	CheckNote      string `json:"check_note,omitempty"` // bounded honest note (128)

	// forceCheck is in-memory only: set on enrollment/declaration to
	// trigger the next-tick verification without waiting the interval.
	forceCheck bool `json:"-"`
}

// classFile is the durable form (classifications.json).
type classFile struct {
	Records  map[string]*ClassRecord `json:"records"`
	Revision int64                   `json:"revision"`
}

// PlatformServer is one entry of the official platform listing.
type PlatformServer struct {
	ID             string `json:"id"`
	Host           string `json:"host"`
	Name           string `json:"name,omitempty"`
	Sponsor        string `json:"sponsor,omitempty"`
	HostFunctional string `json:"host_functional,omitempty"`
}

// PlatformLookup looks up the official platform listing for a hostname.
type PlatformLookup interface {
	LookupServer(ctx context.Context, hostname string) ([]PlatformServer, error)
}

// PlatformHTTP is the production lookup: a fixed-endpoint passive GET of
// the official client-config API filtered by serverhost=<fqdn> — the same
// deterministic, read-only form ratified for evidence in V55c/V56.
// The base URL is a compile-time constant (never member-controlled); the
// hostname is derived from the enrollment-bound endpoint only.
type PlatformHTTP struct {
	Base   string
	UA     string
	Client *http.Client
}

// NewPlatformHTTP builds the fixed production lookup (NI-07: redirects are
// refused — the official config API is a direct 200 endpoint, and a 3xx is
// treated as a source failure, never followed).
func NewPlatformHTTP() *PlatformHTTP {
	return &PlatformHTTP{
		Base: "https://cli.speedtest.net/api/cli/config",
		UA:   "speedtest-cli/1.3.0.102",
		Client: &http.Client{
			Timeout: 10 * time.Second,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				return http.ErrUseLastResponse // NI-07: never follow redirects
			},
			Transport: &http.Transport{
				MaxIdleConns:      2,
				IdleConnTimeout:   30 * time.Second,
				DisableKeepAlives: false,
			},
		},
	}
}

// LookupServer performs the passive platform query for one hostname.
func (p *PlatformHTTP) LookupServer(ctx context.Context, hostname string) ([]PlatformServer, error) {
	u := p.Base + "?serverhost=" + url.QueryEscape(hostname)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", p.UA)
	req.Header.Set("Accept", "application/json")
	resp, err := p.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("platform config API: HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	var parsed struct {
		Servers []PlatformServer `json:"servers"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, fmt.Errorf("platform config parse: %w", err)
	}
	return parsed.Servers, nil
}

// ---- TLS identity probe (NI-03) ----

// TLSEvidence is the bounded identity probe result for one member
// endpoint. It is evidence about the CURRENT endpoint only and must be
// applied generation-bound (NI-02) like the platform lookup.
type TLSEvidence struct {
	Skipped     bool  // no probe performed (no hostname / no prober)
	Verified    bool  // CA-valid handshake AND certificate covers the endpoint hostname
	NotAfter    int64 // certificate NotAfter (unix seconds; 0 = unknown)
	OtherName   bool  // a COMPLETED handshake presented a certificate that does NOT cover the endpoint hostname (identity contradiction)
	Unreachable bool  // no TLS handshake completed at all (network class)
	Note        string
}

// TLSProber captures endpoint TLS identity evidence.
type TLSProber interface {
	ProbeTLS(ctx context.Context, endpoint string) TLSEvidence
}

// TLSDialProber is the production TLS identity prober: a bounded TLS
// handshake to the member's ADMISSION-VALIDATED endpoint with the same
// resolved-address private-range dial guard as probeReachable. The
// handshake runs with system roots and ServerName = the endpoint hostname,
// so success proves a CA-signed certificate covering that hostname.
type TLSDialProber struct {
	AllowPrivate bool
	Timeout      time.Duration
}

// NewTLSDialProber builds the production prober (Timeout<=0 → 5s).
func NewTLSDialProber(allowPrivate bool, timeout time.Duration) *TLSDialProber {
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	return &TLSDialProber{AllowPrivate: allowPrivate, Timeout: timeout}
}

// ProbeTLS performs the bounded identity probe for one endpoint.
func (p *TLSDialProber) ProbeTLS(ctx context.Context, endpoint string) TLSEvidence {
	u, err := url.Parse(strings.TrimSpace(endpoint))
	if err != nil || u.Scheme != "https" {
		// No TLS surface (http:// endpoint or unparsable): honest absence of
		// evidence — never an error, never a contradiction.
		return TLSEvidence{Skipped: true, Note: "no TLS surface (non-https endpoint)"}
	}
	host := u.Hostname()
	if host == "" || netParseIP(host) {
		return TLSEvidence{Skipped: true, Note: "no DNS hostname to bind a TLS identity"}
	}
	port := u.Port()
	if port == "" {
		port = "443"
	}
	raw, err := (&net.Dialer{Timeout: p.Timeout}).DialContext(ctx, "tcp", net.JoinHostPort(host, port))
	if err != nil {
		return TLSEvidence{Unreachable: true, Note: "tls probe dial failed: " + boundedErrText(err)}
	}
	defer raw.Close()
	if !p.AllowPrivate {
		// SSRF guard, post-connection (no TOCTOU): the ACTUAL resolved
		// address the controller is talking to must be public — the same
		// protection probeReachable enforces on member endpoints.
		if raddr, ok := raw.RemoteAddr().(*net.TCPAddr); ok && !ipIsPublic(raddr.IP) {
			return TLSEvidence{Unreachable: true, Note: "tls probe refused: connected to non-public address (SSRF guard)"}
		}
	}
	conf := &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12} // system roots, full verification
	conn := tls.Client(raw, conf)
	_ = conn.SetDeadline(time.Now().Add(p.Timeout))
	if err := conn.HandshakeContext(ctx); err != nil {
		// Distinguish a completed-handshake identity contradiction (a
		// certificate was presented but does not cover this hostname) from
		// reachability failures — only the former is counter-evidence.
		var hErr x509.HostnameError
		if errors.As(err, &hErr) {
			return TLSEvidence{OtherName: true, Note: "endpoint presents a TLS certificate for a different identity"}
		}
		return TLSEvidence{Unreachable: true, Note: "tls handshake did not complete: " + boundedErrText(err)}
	}
	certs := conn.ConnectionState().PeerCertificates
	if len(certs) == 0 {
		return TLSEvidence{Unreachable: true, Note: "tls peer presented no certificate"}
	}
	// Handshake succeeded → the chain validated against system roots AND
	// the SAN/CN covers ServerName (ownership proof for this hostname).
	return TLSEvidence{Verified: true, NotAfter: certs[0].NotAfter.Unix(), Note: "endpoint TLS identity verified"}
}

func boundedErrText(err error) string {
	s := err.Error()
	if len(s) > 64 {
		s = s[:64]
	}
	return s
}

// nodeIntelSnapshot is the merged admin view of one member.
type NodeIntelView struct {
	NodeID         string `json:"node_id"`
	Name           string `json:"name,omitempty"`
	Role           string `json:"role"` // administrative role — separate axis
	Endpoint       string `json:"endpoint"`
	Health         string `json:"health"` // membership/health axis
	Reachable      bool   `json:"reachable"`
	LastSeen       string `json:"last_seen,omitempty"`
	Version        string `json:"version,omitempty"`
	Class          string `json:"class,omitempty"`
	State          string `json:"state"`
	ServerID       string `json:"server_id,omitempty"`
	Sponsor        string `json:"sponsor,omitempty"`
	RegHost        string `json:"reg_host,omitempty"`
	Listed         bool   `json:"listed,omitempty"`
	Declared       string `json:"declared_class,omitempty"`
	TLSVerified    bool   `json:"tls_verified,omitempty"`
	TLSNotAfter    int64  `json:"tls_not_after,omitempty"`
	TLSCheckedAt   int64  `json:"tls_checked_at,omitempty"`
	LastVerifiedAt int64  `json:"last_verified_at,omitempty"`
	LastCheckedAt  int64  `json:"last_checked_at,omitempty"`
	CheckNote      string `json:"check_note,omitempty"`
	// EligibilityBasis is the honest derived view (V59 5.3/11.3): the
	// swarm distribution mechanism does not exist yet, so this is
	// informational admission state, never a scheduling decision.
	EligibilityBasis string `json:"eligibility_basis,omitempty"`
}

// nodeIntelStats is the bounded in-memory measurement of the engine's own
// cost (NI-08): pass duration, job counts, skip reasons and external
// request volumes, surfaced on the operator intel-status route.
type nodeIntelStats struct {
	LastPassAt        int64 `json:"last_pass_at,omitempty"`         // unix
	LastPassMillis    int64 `json:"last_pass_millis,omitempty"`     // wall-clock duration of the last pass
	LastPassJobs      int   `json:"last_pass_jobs,omitempty"`       // due members verified
	LastPassStaleSkip  int   `json:"last_pass_stale_skips,omitempty"` // NI-02 generation-bind discards
	LastPassBudgetHit bool  `json:"last_pass_budget_hit,omitempty"`  // NI-08 pass budget exhausted
	LastPassLookups   int64 `json:"last_pass_lookups,omitempty"`    // platform lookups performed
	LastPassTLSProbes int64 `json:"last_pass_tls_probes,omitempty"` // TLS identity probes performed
}

// IntelStatus is the operator-facing engine health view (NI-06): the last
// persistence error, record census, orphans and pass measurements.
type IntelStatus struct {
	IntelError    string          `json:"intel_error,omitempty"` // last classifications.json persistence failure
	Revision      int64           `json:"revision"`
	Records       int             `json:"records"`
	OrphanRecords []string        `json:"orphan_node_ids,omitempty"` // durable records with no live member
	Pass          nodeIntelStats  `json:"pass"`
	Enabled       bool            `json:"enabled"`
	Interval      string          `json:"interval,omitempty"`
}

// eligibilityBasis computes the conservative, evidence-based admission
// view. E-Node/guest: never. Pending/unknown: not yet eligible (honest).
// Confirmed classes: candidate when membership-healthy+reachable — the
// actual serving eligibility remains bound to the future compliant
// distribution mechanism (Part 11 defers scheduler wiring until then).
func eligibilityBasis(class, state, health string, reachable bool) string {
	switch {
	case class == "":
		return "not_eligible_pending_class"
	case class == ClassENode:
		return "not_eligible_enode_never"
	case state == ClsStateConflict:
		return "not_eligible_conflict"
	case health != "healthy":
		return "not_eligible_health_" + health
	case !reachable:
		// Reachable is the controller's OWN externally probed verdict; an
		// unprobed member is honestly not-yet-eligible, never assumed.
		return "not_eligible_reachability_unprobed"
	default:
		return "assistance_candidate"
	}
}

// hostnameOfEndpoint extracts the DNS hostname of an https endpoint. An
// IP-literal endpoint has no registration surface (official listings are
// hostname-keyed) — returned empty.
func hostnameOfEndpoint(endpoint string) string {
	u, err := url.Parse(strings.TrimSpace(endpoint))
	if err != nil {
		return ""
	}
	host := u.Hostname()
	if host == "" {
		return ""
	}
	if netParseIP(host) {
		return "" // IP literal: nothing to verify on a hostname-keyed listing
	}
	return strings.ToLower(host)
}

// portOfEndpoint extracts the explicit port of an endpoint URL ("" if none).
func portOfEndpoint(endpoint string) string {
	u, err := url.Parse(strings.TrimSpace(endpoint))
	if err != nil {
		return ""
	}
	return u.Port()
}

// validServerID reports whether a platform Server ID is well-formed
// (NI-07): non-empty, digits, bounded length.
func validServerID(id string) bool {
	id = strings.TrimSpace(id)
	if id == "" || len(id) > 16 {
		return false
	}
	for _, r := range id {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// ---- engine ----

// SetNodeIntelInterval sets the engine cadence (must be called before
// StartNodeIntel).
func (a *APIServer) SetNodeIntelInterval(d time.Duration) {
	if d <= 0 {
		return
	}
	a.mu.Lock()
	a.intel.Interval = d
	a.mu.Unlock()
}

// SetIntelPassBudget bounds one verification pass (must be called before
// StartNodeIntel; <=0 keeps the default).
func (a *APIServer) SetIntelPassBudget(d time.Duration) {
	if d <= 0 {
		return
	}
	a.mu.Lock()
	a.intel.PassBudget = d
	a.mu.Unlock()
}

// StartNodeIntel runs the classification/registration verification loop.
// One bounded pass per tick; intentional stop on ctx Done. All lookups and
// TLS probes happen OUTSIDE the registry lock (fixed targets, bounded
// timeouts, per-pass budget).
func (a *APIServer) StartNodeIntel(ctx context.Context, lookup PlatformLookup, prober TLSProber) {
	go func() {
		interval := func() time.Duration {
			a.mu.Lock()
			defer a.mu.Unlock()
			return a.intel.Interval
		}()
		t := time.NewTicker(interval)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				a.nodeIntelTick(ctx, lookup, prober)
			}
		}
	}()
}

// nodeIntelTick performs one bounded verification pass.
func (a *APIServer) nodeIntelTick(ctx context.Context, lookup PlatformLookup, prober TLSProber) {
	a.nodeIntelTickAt(ctx, lookup, prober, time.Now())
}

// intelJob is one due member's verification work, captured WITH the member
// generation (endpoint) it belongs to (NI-02).
type intelJob struct {
	nodeID   string
	hostname string
	endpoint string
}

// nodeIntelTickAt is the clock-injectable tick (tests drive cadence
// deterministically). One bounded pass at the given instant, then the
// cross-member duplicate-Server-ID scan.
func (a *APIServer) nodeIntelTickAt(ctx context.Context, lookup PlatformLookup, prober TLSProber, now time.Time) {
	passStart := time.Now()
	stats := nodeIntelStats{LastPassAt: now.Unix()}
	a.mu.Lock()
	jobs := make([]intelJob, 0, len(a.members))
	for id, m := range a.members {
		rec := a.classRecs[id]
		if rec == nil {
			// New/rejoining member never seen by the engine: pending
			// record (V59 5.5 automatic discovery) + immediate check.
			rec = &ClassRecord{NodeID: id, State: ClsStatePending}
			a.classRecs[id] = rec
		}
		due := rec.NextCheckAt == 0 || now.Unix() >= rec.NextCheckAt || rec.forceCheck
		if m.Health == "revoked" {
			continue // tombstones never re-verified
		}
		if due {
			rec.forceCheck = false
			jobs = append(jobs, intelJob{nodeID: id, hostname: hostnameOfEndpoint(m.Endpoint), endpoint: m.Endpoint})
		}
	}
	budget := a.intel.PassBudget
	if budget <= 0 {
		budget = DefaultIntelPassBudget
	}
	a.mu.Unlock()
	sort.Slice(jobs, func(i, j int) bool { return jobs[i].nodeID < jobs[j].nodeID })
	stats.LastPassJobs = len(jobs)
	for _, j := range jobs {
		if ctx.Err() != nil {
			break
		}
		// NI-08: hard per-pass budget — remaining members stay due.
		if time.Since(passStart) > budget {
			stats.LastPassBudgetHit = true
			break
		}
		if a.verifyOne(ctx, lookup, prober, j, now) {
			stats.LastPassLookups++
			if j.hostname != "" {
				stats.LastPassTLSProbes++
			}
		} else {
			stats.LastPassStaleSkip++
		}
	}
	a.markDuplicateServerIDs()
	stats.LastPassMillis = time.Since(passStart).Milliseconds()
	a.mu.Lock()
	a.intelStats = stats
	a.mu.Unlock()
}

// markDuplicateServerIDs scans the live-member record set for two members
// claiming the same official Server ID and marks EVERY holder conflict
// (order-independent — within one tick, the first-verified record cannot
// see the second's future claim). Orphaned records (no live member) are
// EXCLUDED from conflict marking (NI-06: they are invisible in the admin
// view and must not conflict-mark live members) — they are surfaced
// separately on intel-status instead. MUST NOT be called with a.mu held.
func (a *APIServer) markDuplicateServerIDs() {
	a.mu.Lock()
	owners := map[string][]string{} // serverID -> nodeIDs (live members only)
	for id, rec := range a.classRecs {
		if m, ok := a.members[id]; !ok || m.Health == "revoked" {
			continue
		}
		if rec.ServerID != "" {
			owners[rec.ServerID] = append(owners[rec.ServerID], id)
		}
	}
	dirty := false
	for sid, ids := range owners {
		if len(ids) > 1 {
			for _, id := range ids {
				rec := a.classRecs[id]
				if rec.State != ClsStateConflict {
					rec.State = ClsStateConflict
					rec.CheckNote = boundNote("server id " + sid + " claimed by " + strconv.Itoa(len(ids)) + " members")
					dirty = true
				}
			}
		}
	}
	if dirty {
		a.classRev++
		if err := a.saveClassifications(); err != nil {
			a.intelErr = err // NI-06: fail-visible, operator-surfaced
		} else {
			a.intelErr = nil
		}
	}
	a.mu.Unlock()
}

// verifyOne verifies one member: the platform lookup and the TLS identity
// probe run OUTSIDE the registry lock; the state machine below runs under
// it; persistence is fail-visible with transactional rollback (NI-06).
// Returns true when the evidence was APPLIED, false when the result was
// discarded as a stale generation (NI-02).
func (a *APIServer) verifyOne(ctx context.Context, lookup PlatformLookup, prober TLSProber, j intelJob, now time.Time) bool {
	var servers []PlatformServer
	var err error
	if lookup != nil && j.hostname != "" {
		servers, err = lookup.LookupServer(ctx, j.hostname)
	} // hostname == "" is NOT a source failure: the no-hostname branch of
	// the state machine below reports it honestly without any lookup.
	tlsEv := TLSEvidence{Skipped: true}
	if prober != nil && j.hostname != "" {
		tlsEv = prober.ProbeTLS(ctx, j.endpoint)
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	// NI-02: generation binding. The member must still exist, be live, and
	// advertise the SAME endpoint the evidence was gathered for. A leave,
	// revocation or endpoint change mid-lookup discards the result — it
	// can neither restore a deleted record nor attach old evidence to a
	// new endpoint (the endpoint-change hook already scheduled the fresh
	// verification).
	cur, ok := a.members[j.nodeID]
	if !ok || cur.Health == "revoked" || cur.Endpoint != j.endpoint {
		return false
	}
	var prev *ClassRecord
	if rec := a.classRecs[j.nodeID]; rec != nil {
		c := *rec
		prev = &c
	}
	prevRev := a.classRev
	a.applyVerification(j.nodeID, j.hostname, servers, err, tlsEv, now)
	if serr := a.saveClassifications(); serr != nil {
		// NI-06: transactional rollback of this record's mutation — the
		// durable state is authoritative; the next pass retries.
		a.intelErr = serr
		if prev != nil {
			a.classRecs[j.nodeID] = prev
		} else {
			delete(a.classRecs, j.nodeID)
		}
		a.classRev = prevRev
		return true
	}
	a.intelErr = nil
	return true
}

// applyVerification is the classification state machine. MUST be called
// with a.mu held. tlsEv carries the endpoint's TLS identity evidence for
// THIS generation (NI-03); endpointPort is the enrolled endpoint's port
// for the NI-07 listed-port comparison.
func (a *APIServer) applyVerification(nodeID, hostname string, servers []PlatformServer, err error, tlsEv TLSEvidence, now time.Time) {
	rec := a.classRecs[nodeID]
	if rec == nil {
		rec = &ClassRecord{NodeID: nodeID, State: ClsStatePending}
		a.classRecs[nodeID] = rec
	}
	rec.LastCheckedAt = now.Unix()
	// TLS identity evidence (current generation only).
	if !tlsEv.Skipped {
		rec.TLSCheckedAt = now.Unix()
		rec.TLSVerified = tlsEv.Verified
		if tlsEv.NotAfter > 0 {
			rec.TLSNotAfter = tlsEv.NotAfter
		}
	}
	// cadence with honest failure backoff (bounded 4x interval)
	backoff := a.intel.Interval * time.Duration(1+minInt(rec.FailCount, 3))
	rec.NextCheckAt = now.Add(backoff).Unix()
	a.classRev++
	if err != nil {
		rec.FailCount++
		// NI-04: the retained facts are historical — the note says so.
		rec.CheckNote = boundNote("verification source unavailable (facts as of " + asOfStamp(rec) + "): " + boundedErrText(err))
		if rec.State != ClsStateConflict {
			rec.State = ClsStateSrcFail // facts (class/serverID/lastVerified) retained
		}
		return
	}
	rec.FailCount = 0

	// Match the listing entry for this member's own hostname.
	var match *PlatformServer
	hostHits := 0
	malformedID := false
	for i := range servers {
		if hostname != "" && hostnameOfPlatformHost(servers[i].Host) == hostname {
			hostHits++
			if !validServerID(servers[i].ID) {
				malformedID = true // NI-07: an ID-less/invalid entry is inconclusive
				continue
			}
			if match == nil {
				s := servers[i]
				match = &s
			}
		}
	}
	switch {
	case hostname == "":
		// IP-literal or unparsable endpoint: nothing to verify on a
		// hostname-keyed listing; operator declaration stands, otherwise
		// pending. Never a fabricated class. NI-05: a PREVIOUSLY VERIFIED
		// classification is retained (with its evidence) — only the
		// current verification capability is honestly reduced.
		rec.Listed = false
		switch {
		case rec.DeclaredClass != "":
			rec.Class, rec.State = rec.DeclaredClass, ClsStateOperator
			rec.CheckNote = boundNote("endpoint has no DNS hostname; operator declaration stands")
		case rec.Class == ClassFNode:
			rec.State = ClsStatePending
			rec.CheckNote = boundNote("endpoint has no DNS hostname to verify; previously verified class retained as historical evidence")
		default:
			rec.Class, rec.State = "", ClsStatePending
			rec.CheckNote = boundNote("endpoint has no DNS hostname to verify")
		}
	case hostHits > 1:
		rec.CheckNote = boundNote("multiple listing entries match this hostname")
		rec.State = ClsStateConflict
	case malformedID && match == nil:
		// NI-07: the response carried a matching entry whose Server ID is
		// empty/malformed — inconclusive, never proof of anything.
		rec.FailCount++
		rec.CheckNote = boundNote("listing entry matched but its server id is malformed/absent (inconclusive response; facts as of " + asOfStamp(rec) + ")")
		if rec.State != ClsStateConflict {
			rec.State = ClsStateSrcFail
		}
	case match == nil:
		// No listing for this member's hostname.
		rec.Listed = false
		switch {
		case rec.DeclaredClass != "":
			// Operator-confirmed class stands (node-model §3.10: no
			// demotion from a listing absence / external gap).
			rec.Class = rec.DeclaredClass
			rec.State = ClsStateOperator
			rec.CheckNote = boundNote("operator-declared; no current platform listing for this host")
		case rec.Class == ClassFNode:
			// Platform-verified earlier, listing no longer reproduced:
			// keep the class, mark the evidence stale (honest).
			rec.State = ClsStateStale
			rec.CheckNote = boundNote("previously verified listing no longer reproduced")
		default:
			// Undeclared + unlisted: pending — NEVER default H-Node.
			rec.Class = ""
			rec.State = ClsStatePending
			rec.CheckNote = boundNote("no platform listing and no operator declaration")
		}
	default:
		// Listing reproduced for this member's own hostname.
		rec.Listed = true
		rec.ServerID = match.ID
		rec.Sponsor = boundedField(match.Sponsor, 128)
		rec.RegHost = boundedField(match.Host, 256)
		rec.LastVerifiedAt = now.Unix()
		rec.CheckNote = boundNote("platform listing reproduced")
		if match.HostFunctional == "0" {
			rec.CheckNote = boundNote("platform listing reproduced (host_functional=0 — platform marks the host nonfunctional)")
		}
		// NI-07: the listed host port must match the enrolled endpoint port
		// (when the listing carries one) — a different port means the
		// member is not serving on the registered endpoint.
		if _, lport, lerr := net.SplitHostPort(match.Host); lerr == nil {
			if eport := portOfEndpoint(curEndpointOf(a, nodeID)); eport != "" && eport != lport {
				rec.State = ClsStateConflict
				rec.CheckNote = boundNote("listed host port " + lport + " != enrolled endpoint port " + eport)
				return
			}
		}
		switch {
		case rec.DeclaredClass != "" && rec.DeclaredClass != ClassFNode:
			// STC/H with a live registration = promotion evidence
			// recorded; the transition stays operator-confirmed (node
			// model: genuine external approval required).
			rec.Class = rec.DeclaredClass
			rec.State = ClsStateOperator
			rec.CheckNote = boundNote("operator-declared class; platform listing found — promotion evidence recorded, operator confirmation required")
		case rec.DeclaredClass == ClassFNode && rec.DeclaredServerID != "" && rec.DeclaredServerID != match.ID:
			rec.Class = rec.DeclaredClass
			rec.State = ClsStateConflict
			rec.CheckNote = boundNote("declared server id " + rec.DeclaredServerID + " != platform " + match.ID)
		case tlsEv.OtherName:
			// NI-03: the endpoint presented a TLS certificate for a
			// DIFFERENT identity than the platform-listed hostname —
			// positive counter-evidence; marked, operator dispositions.
			rec.State = ClsStateConflict
			rec.CheckNote = boundNote("endpoint TLS identity does not cover the platform-listed hostname")
		default:
			rec.Class = ClassFNode
			switch {
			case rec.DeclaredClass == ClassFNode:
				rec.State = ClsStateOperator
			case tlsEv.Verified:
				// NI-03: hostname match + CA-valid TLS identity covering the
				// hostname = the ownership binding holds.
				rec.State = ClsStateVerified // platform-sourced auto discovery
			default:
				// NI-03: hostname match ALONE never grants verified status.
				rec.State = ClsStatePending
				note := "platform listing reproduced but endpoint TLS identity unverified"
				if !tlsEv.Skipped && tlsEv.Note != "" {
					note += " (" + tlsEv.Note + ")"
				}
				rec.CheckNote = boundNote(note)
			}
		}
	}
}

// asOfStamp renders the as-of semantics for retained historical facts
// (NI-04): "last verified <RFC3339>" or "never".
func asOfStamp(rec *ClassRecord) string {
	if rec.LastVerifiedAt == 0 {
		return "never"
	}
	return time.Unix(rec.LastVerifiedAt, 0).UTC().Format(time.RFC3339)
}

// curEndpointOf reads the member's current endpoint (a.mu held).
func curEndpointOf(a *APIServer, nodeID string) string {
	if m, ok := a.members[nodeID]; ok {
		return m.Endpoint
	}
	return ""
}

// onEndpointChangeLocked (NI-01/NI-05) is invoked whenever a member's
// advertised endpoint MOVES (signed heartbeat update or re-enrollment):
// the platform/TLS evidence on file was gathered for the OLD endpoint, so
// a platform-verified record honestly drops to pending until the engine
// re-verifies the NEW endpoint. Class, registration evidence and operator
// declarations are RETAINED (never erased); conflict states stand. The
// forced re-verification runs on the next engine tick (never on the
// heartbeat hot path). MUST be called with a.mu held.
func (a *APIServer) onEndpointChangeLocked(nodeID string) {
	rec := a.classRecs[nodeID]
	if rec == nil {
		return
	}
	rec.forceCheck = true
	rec.TLSVerified = false // the TLS evidence belongs to the old endpoint
	rec.TLSNotAfter = 0
	if rec.State == ClsStateVerified || rec.State == ClsStateStale {
		rec.State = ClsStatePending
		rec.CheckNote = boundNote("endpoint changed; previously verified evidence retained, re-verification scheduled")
	}
	a.classRev++
	if err := a.saveClassifications(); err != nil {
		a.intelErr = err // NI-06: fail-visible, operator-surfaced
	}
}

// DeclareClassification records the operator declaration (admin route).
// class must be a member of ValidClasses or "" (clear the declaration).
func (a *APIServer) DeclareClassification(nodeID, class, serverID string) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	if _, ok := a.members[nodeID]; !ok {
		return fmt.Errorf("unknown member %s", shortID(nodeID))
	}
	if class != "" && !ValidClasses[class] {
		return fmt.Errorf("invalid class %q (fnode|stc|hnode|enode)", class)
	}
	rec := a.classRecs[nodeID]
	if rec == nil {
		rec = &ClassRecord{NodeID: nodeID, State: ClsStatePending}
		a.classRecs[nodeID] = rec
	}
	if class == "" {
		// declaration cleared; platform evidence may still stand
		rec.DeclaredClass, rec.DeclaredServerID, rec.DeclaredAt = "", "", 0
		if rec.State == ClsStateOperator {
			rec.State = ClsStatePending
		}
		rec.CheckNote = boundNote("operator declaration cleared")
	} else {
		rec.DeclaredClass = class
		rec.DeclaredServerID = strings.TrimSpace(serverID)
		rec.DeclaredAt = time.Now().Unix()
		rec.Class = class // operator intent stands immediately…
		rec.State = ClsStateOperator
		rec.forceCheck = true // …and evidence is re-verified on the next tick
		rec.CheckNote = boundNote("operator declaration recorded")
	}
	a.classRev++
	if err := a.saveClassifications(); err != nil {
		a.intelErr = err
		return err
	}
	a.intelErr = nil
	return nil
}

// NodeIntelViews merges membership + classification for the operator.
// Must NOT be called with a.mu held.
func (a *APIServer) NodeIntelViews() []NodeIntelView {
	a.mu.Lock()
	defer a.mu.Unlock()
	views := make([]NodeIntelView, 0, len(a.members))
	for id, m := range a.members {
		rec := a.classRecs[id]
		if rec == nil {
			rec = &ClassRecord{NodeID: id, State: ClsStatePending}
		}
		v := NodeIntelView{
			NodeID: id, Name: m.Name, Role: m.Role, Endpoint: m.Endpoint,
			Health: m.Health, Reachable: m.Reachable,
			LastSeen: m.LastSeen.UTC().Format(time.RFC3339), Version: m.Version,
			Class: rec.Class, State: rec.State, ServerID: rec.ServerID,
			Sponsor: rec.Sponsor, RegHost: rec.RegHost, Listed: rec.Listed,
			Declared: rec.DeclaredClass, TLSVerified: rec.TLSVerified,
			TLSNotAfter: rec.TLSNotAfter, TLSCheckedAt: rec.TLSCheckedAt,
			LastVerifiedAt: rec.LastVerifiedAt, LastCheckedAt: rec.LastCheckedAt, CheckNote: rec.CheckNote,
		}
		v.EligibilityBasis = eligibilityBasis(rec.Class, rec.State, m.Health, m.Reachable)
		views = append(views, v)
	}
	sort.Slice(views, func(i, j int) bool { return views[i].NodeID < views[j].NodeID })
	return views
}

// IntelStatusSnapshot returns the operator engine-health view (NI-06/NI-08):
// the last persistence error, record census, orphaned records and the
// measured cost of the last verification pass. Must NOT be called with
// a.mu held.
func (a *APIServer) IntelStatusSnapshot() IntelStatus {
	a.mu.Lock()
	defer a.mu.Unlock()
	st := IntelStatus{
		Revision: a.classRev,
		Records:  len(a.classRecs),
		Pass:     a.intelStats,
		Enabled:  a.intel.Enabled,
		Interval: a.intel.Interval.String(),
	}
	if a.intelErr != nil {
		st.IntelError = a.intelErr.Error()
	}
	for id, rec := range a.classRecs {
		if m, ok := a.members[id]; !ok || m.Health == "revoked" {
			if rec.ServerID != "" || rec.Class != "" {
				st.OrphanRecords = append(st.OrphanRecords, shortID(id)+"("+rec.Class+";"+rec.ServerID+")")
			} else {
				st.OrphanRecords = append(st.OrphanRecords, shortID(id))
			}
		}
	}
	sort.Strings(st.OrphanRecords)
	return st
}

// ---- handlers ----

// handleAdminNodeIntel (operator auth): the runtime node-intelligence
// inventory — classification, official registration evidence, health and
// the derived eligibility basis, per member.
func (a *APIServer) handleAdminNodeIntel(w http.ResponseWriter, r *http.Request) {
	jsonResp(w, a.NodeIntelViews())
}

// handleAdminIntelStatus (operator auth, NI-06): the node-intelligence
// engine's OWN health — last persistence error, census, orphaned records
// and the measured cost of the last verification pass.
func (a *APIServer) handleAdminIntelStatus(w http.ResponseWriter, r *http.Request) {
	jsonResp(w, a.IntelStatusSnapshot())
}

// handleAdminClassify (operator auth): record/clear a classification
// declaration. PUT {"node_id":..., "class":"fnode|stc|hnode|enode",
// "server_id":"75239"} — class "" clears the declaration.
func (a *APIServer) handleAdminClassify(w http.ResponseWriter, r *http.Request) {
	var req struct {
		NodeID   string `json:"node_id"`
		Class    string `json:"class"`
		ServerID string `json:"server_id,omitempty"`
	}
	body, err := io.ReadAll(io.LimitReader(r.Body, 4096))
	if err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	if err := json.Unmarshal(body, &req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	if req.NodeID == "" {
		http.Error(w, "node_id required", http.StatusBadRequest)
		return
	}
	if err := a.DeclareClassification(req.NodeID, strings.TrimSpace(req.Class), strings.TrimSpace(req.ServerID)); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---- persistence ----

func (a *APIServer) classPath() string { return filepath.Join(a.stateDir, "classifications.json") }

// saveClassifications must be called with a.mu held (fail-visible rule).
func (a *APIServer) saveClassifications() error {
	if a.stateDir == "" {
		return nil
	}
	f := classFile{Records: a.classRecs, Revision: a.classRev}
	b, err := json.MarshalIndent(f, "", " ")
	if err != nil {
		return err
	}
	if err := durable.WriteFileAtomic(a.classPath(), b, 0o600); err != nil {
		return fmt.Errorf("write classifications.json: %w", err)
	}
	return nil
}

func (a *APIServer) loadClassifications() error {
	b, err := os.ReadFile(a.classPath())
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read %s: %w", a.classPath(), err)
	}
	var f classFile
	if err := json.Unmarshal(b, &f); err != nil {
		return fmt.Errorf("corrupt %s: %w", a.classPath(), err)
	}
	for id, rec := range f.Records {
		if rec == nil {
			continue
		}
		rec.forceCheck = false // never persisted; always reset on load
		a.classRecs[id] = rec
	}
	a.classRev = f.Revision
	return nil
}

// ---- small helpers ----

func boundNote(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 128 {
		return s[:128]
	}
	return s
}

// boundedField bounds a stored platform string (NI-07).
func boundedField(s string, n int) string {
	s = strings.TrimSpace(s)
	if len(s) > n {
		return s[:n]
	}
	return s
}

func shortID(id string) string {
	if len(id) > 12 {
		return id[:12]
	}
	return id
}

func hostnameOfPlatformHost(host string) string {
	if h, _, err := net.SplitHostPort(host); err == nil {
		return strings.ToLower(h)
	}
	return strings.ToLower(host)
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// netParseIP reports whether host is an IP literal.
func netParseIP(host string) bool {
	return net.ParseIP(host) != nil
}
