package control

import (
	"context"
	"encoding/json"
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
//     ID mismatch) are detected and marked, never silently resolved.
//
// Security posture (V59 Part 18):
//
//   - The verification target is a FIXED official platform endpoint; the
//     queried hostname derives from the member's enrollment-bound
//     endpoint (binder-protected). No arbitrary member-supplied URL is
//     ever fetched (no SSRF surface).
//   - Bounded work: one serial lookup per due member per tick, 10s
//     timeout, failure backoff, NO queries on the heartbeat path.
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
	Enabled  bool          // engine armed (controller role only in production)
	Interval time.Duration // re-verify cadence per member (default 30m)
}

// DefaultNodeIntelInterval is the conservative default cadence.
const DefaultNodeIntelInterval = 30 * time.Minute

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

// NewPlatformHTTP builds the fixed production lookup.
func NewPlatformHTTP() *PlatformHTTP {
	return &PlatformHTTP{
		Base: "https://cli.speedtest.net/api/cli/config",
		UA:   "speedtest-cli/1.3.0.102",
		Client: &http.Client{
			Timeout: 10 * time.Second,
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
	LastVerifiedAt int64  `json:"last_verified_at,omitempty"`
	LastCheckedAt  int64  `json:"last_checked_at,omitempty"`
	CheckNote      string `json:"check_note,omitempty"`
	// EligibilityBasis is the honest derived view (V59 5.3/11.3): the
	// swarm distribution mechanism does not exist yet, so this is
	// informational admission state, never a scheduling decision.
	EligibilityBasis string `json:"eligibility_basis,omitempty"`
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

// StartNodeIntel runs the classification/registration verification loop.
// One bounded pass per tick; intentional stop on ctx Done. All lookups
// happen OUTSIDE the registry lock (SSRF-free fixed target, 10s timeout).
func (a *APIServer) StartNodeIntel(ctx context.Context, lookup PlatformLookup) {
	go func() {
		t := time.NewTicker(a.intel.Interval)
		defer t.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-t.C:
				a.nodeIntelTick(ctx, lookup)
			}
		}
	}()
}

// nodeIntelTick performs one bounded verification pass.
func (a *APIServer) nodeIntelTick(ctx context.Context, lookup PlatformLookup) {
	a.nodeIntelTickAt(ctx, lookup, time.Now())
}

// nodeIntelTickAt is the clock-injectable tick (tests drive cadence
// deterministically). One bounded pass at the given instant, then the
// cross-member duplicate-Server-ID scan.
func (a *APIServer) nodeIntelTickAt(ctx context.Context, lookup PlatformLookup, now time.Time) {
	type job struct {
		nodeID   string
		hostname string
	}
	a.mu.Lock()
	jobs := make([]job, 0, len(a.members))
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
			jobs = append(jobs, job{nodeID: id, hostname: hostnameOfEndpoint(m.Endpoint)})
		}
	}
	a.mu.Unlock()
	if len(jobs) == 0 {
		a.markDuplicateServerIDs()
		return
	}
	sort.Slice(jobs, func(i, j int) bool { return jobs[i].nodeID < jobs[j].nodeID })
	for _, j := range jobs {
		if ctx.Err() != nil {
			return
		}
		a.verifyOne(ctx, lookup, j.nodeID, j.hostname, now)
	}
	a.markDuplicateServerIDs()
}

// markDuplicateServerIDs scans the whole record set for two members
// claiming the same official Server ID and marks EVERY holder conflict
// (order-independent — within one tick, the first-verified record cannot
// see the second's future claim). MUST NOT be called with a.mu held.
func (a *APIServer) markDuplicateServerIDs() {
	a.mu.Lock()
	owners := map[string][]string{} // serverID -> nodeIDs
	for id, rec := range a.classRecs {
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
		_ = a.saveClassifications()
	}
	a.mu.Unlock()
}

// verifyOne verifies one member: the platform lookup runs OUTSIDE the
// registry lock; the state machine below runs under it; persistence is
// fail-visible. Failure states retain prior verified facts (5.8).
func (a *APIServer) verifyOne(ctx context.Context, lookup PlatformLookup, nodeID, hostname string, now time.Time) {
	if lookup == nil {
		return
	}
	var servers []PlatformServer
	var err error
	if hostname != "" {
		servers, err = lookup.LookupServer(ctx, hostname)
	} // hostname == "" is NOT a source failure: the no-hostname branch of
	// the state machine below reports it honestly without any lookup.
	a.mu.Lock()
	a.applyVerification(nodeID, hostname, servers, err, now)
	if serr := a.saveClassifications(); serr != nil {
		// fail-visible (F04): the record stays live in memory; the next
		// successful save is durable again.
		a.intelErr = serr
	}
	a.mu.Unlock()
}

// applyVerification is the classification state machine. MUST be called
// with a.mu held.
func (a *APIServer) applyVerification(nodeID, hostname string, servers []PlatformServer, err error, now time.Time) {
	rec := a.classRecs[nodeID]
	if rec == nil {
		rec = &ClassRecord{NodeID: nodeID, State: ClsStatePending}
		a.classRecs[nodeID] = rec
	}
	rec.LastCheckedAt = now.Unix()
	// cadence with honest failure backoff (bounded 4x interval)
	backoff := a.intel.Interval * time.Duration(1+minInt(rec.FailCount, 3))
	rec.NextCheckAt = now.Add(backoff).Unix()
	a.classRev++
	if err != nil {
		rec.FailCount++
		rec.CheckNote = boundNote("verification source unavailable: " + err.Error())
		if rec.State != ClsStateConflict {
			rec.State = ClsStateSrcFail // facts (class/serverID/lastVerified) retained
		}
		return
	}
	rec.FailCount = 0

	// Match the listing entry for this member's own hostname.
	var match *PlatformServer
	hostHits := 0
	for i := range servers {
		if hostname != "" && hostnameOfPlatformHost(servers[i].Host) == hostname {
			hostHits++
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
		// pending. Never a fabricated class.
		rec.Listed = false
		if rec.DeclaredClass != "" {
			rec.Class, rec.State = rec.DeclaredClass, ClsStateOperator
			rec.CheckNote = boundNote("endpoint has no DNS hostname; operator declaration stands")
		} else {
			rec.Class, rec.State = "", ClsStatePending
			rec.CheckNote = boundNote("endpoint has no DNS hostname to verify")
		}
	case hostHits > 1:
		rec.CheckNote = boundNote("multiple listing entries match this hostname")
		rec.State = ClsStateConflict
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
		rec.Sponsor = match.Sponsor
		rec.RegHost = match.Host
		rec.LastVerifiedAt = now.Unix()
		rec.CheckNote = boundNote("platform listing reproduced")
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
		default:
			rec.Class = ClassFNode
			if rec.DeclaredClass == ClassFNode {
				rec.State = ClsStateOperator
			} else {
				rec.State = ClsStateVerified // platform-sourced auto discovery
			}
		}
	}
	// Cross-member conflict: another member already owns this Server ID.
	if rec.ServerID != "" {
		for id, other := range a.classRecs {
			if id != nodeID && other.ServerID == rec.ServerID {
				rec.State = ClsStateConflict
				rec.CheckNote = boundNote("server id " + rec.ServerID + " also claimed by " + shortID(id))
			}
		}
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
		return err
	}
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
			Declared: rec.DeclaredClass, LastVerifiedAt: rec.LastVerifiedAt,
			LastCheckedAt: rec.LastCheckedAt, CheckNote: rec.CheckNote,
		}
		v.EligibilityBasis = eligibilityBasis(rec.Class, rec.State, m.Health, m.Reachable)
		views = append(views, v)
	}
	sort.Slice(views, func(i, j int) bool { return views[i].NodeID < views[j].NodeID })
	return views
}

// ---- handlers ----

// handleAdminNodeIntel (operator auth): the runtime node-intelligence
// inventory — classification, official registration evidence, health and
// the derived eligibility basis, per member.
func (a *APIServer) handleAdminNodeIntel(w http.ResponseWriter, r *http.Request) {
	jsonResp(w, a.NodeIntelViews())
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
