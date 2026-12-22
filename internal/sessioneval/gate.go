package sessioneval

// gate.go — V35 §4.4 release-gate aggregate (mandate 2026-12-20): one
// evaluator that reduces a full BETA_READY decision package ("gate
// bundle") to the G1..G6 verdict with JSON output and a nonzero exit for
// every condition other than a complete PASS.
//
// Design rules carried from the mandate (V35 §4.4/§4.5 and the V34 §8
// gate table):
//
//   - every evidence item is BOUND: to the candidate SHA, to a physical
//     host mapping, to a run/permission record, to a verified manifest
//     digest, and to ACTUAL evaluator output (a sessioneval judge
//     Result JSON on disk — a file that merely says "PASS" is rejected
//     by re-deriving the per-direction physical-host sets from the
//     Result itself);
//   - explicit physical-host mapping and explicit UUID per attempt:
//     the UUID must be consistent INSIDE one attempt, and sessions from
//     different attempts may never be merged or reused for another row;
//   - judge thresholds must be DECLARED and not below the contract floor
//     (min 2 physical hosts per direction, min 1_000_000 bytes per host);
//   - four §7 physical combinations (01, 12, 02, 012) must each be
//     covered by a fully valid, non-synthetic attempt whose physical
//     host set matches the combination label;
//   - V37 §6: every REQUIRED role of the combination must qualify as a
//     direct host in BOTH directions (required is a subset of dl AND of
//     ul — a 2-of-3 split across directions on row 012 is a failure,
//     not a pass);
//   - V37 §6 row 02: the coordinator (fleet role 1, the official
//     identity host) must be DECLARED in the attempt host map and must
//     carry zero measurement payload (coordinator_payload_bytes == 0);
//   - a nonpublishing mechanism must be OFFICIAL and applicable for the
//     exact client version+mode; a published/persisted attempt result is
//     a violation, an unknown persisted value is NOT_VERIFIED;
//   - evidence ages out (EvidenceTime older than MaxAge => expired);
//   - statuses other than full PASS exit nonzero (NO_GO=1,
//     NOT_VERIFIED=2), exactly like the judge subcommand.
//
// The gate CANNOT grant deployments by itself (V34 §8): PASS here is a
// precondition report, not an authorization.

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// Gate status values.
const (
	GatePass        = "PASS"
	GateFail        = "FAIL"
	GateNotVerified = "NOT_VERIFIED"
)

// Contract floors (CONTRACT §0.7 / V34 §8 gate table): lowering these
// below the evaluator inputs is a violation, never a pass.
const (
	GateFloorMinHosts    = 2
	GateFloorMinBytes    = int64(1_000_000)
	gateCombinationCount = 4
)

var (
	sha1RE   = regexp.MustCompile(`^[0-9a-fA-F]{40}$`)
	sha256RE = regexp.MustCompile(`^[0-9a-fA-F]{64}$`)
	uuidRE   = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

	// combinations maps the §7 matrix labels to the expected physical
	// fleet roles. The role letters are matched against the bundle's
	// host-role table (GateBundle.Hosts).
	combinations = map[string]string{
		"01": "01", "12": "12", "02": "02", "012": "012",
	}
)

// GateCandidate is the release candidate every evidence row is bound to.
type GateCandidate struct {
	SHA     string `json:"sha"`     // commit SHA the RC was built from
	Version string `json:"version"` // RC label (informational)
	// Digests maps architecture -> sha256 of the released binary
	// (both amd64 and arm64 are required by CONTRACT §14.3).
	Digests map[string]string `json:"digests"`
	// Manifest carries the verified signed release manifest digest.
	Manifest GateManifest `json:"manifest"`
	// CI is the exact-SHA CI run evidence.
	CI GateCI `json:"ci"`
	// InstallerLab/UpdaterLab are the installer/updater lab verdicts for
	// this RC ("PASS" required).
	InstallerLab string `json:"installer_lab"`
	UpdaterLab   string `json:"updater_lab"`
}

// GateManifest is the signed-manifest verification record.
type GateManifest struct {
	Verified bool   `json:"verified"` // signature actually verified
	Digest   string `json:"digest"`   // sha256 of the manifest
}

// GateCI is the exact-SHA CI evidence for the candidate.
type GateCI struct {
	URL        string `json:"url"`
	SHA        string `json:"sha"`        // must equal Candidate.SHA
	Conclusion string `json:"conclusion"` // "success" required
}

// GateClientEvidence is the per-attempt official-client provenance.
type GateClientEvidence struct {
	ResultID      string `json:"result_id"`
	ExitCode      int    `json:"exit_code"`
	Persisted     string `json:"persisted"`      // RAW value: "false"|"true"|"missing"|<other>
	ClientSHA256  string `json:"client_sha256"`  // digest of the client binary used
	ClientVersion string `json:"client_version"` // e.g. 1.2.0.84
	// Selection documents the explicit selection mode, e.g.
	// "explicit:75239" (auto-selection never satisfies the gate).
	Selection string `json:"selection"`
	// Nonpublishing: "official" (an official mechanism proven applicable
	// for this exact version+mode) or anything else (= refused).
	Nonpublishing string `json:"nonpublishing"`
}

// GateJudge binds one attempt to actual evaluator output.
type GateJudge struct {
	// ResultFile is the path to a sessioneval judge Result JSON produced
	// by the ACTUAL evaluator for this attempt (relative paths resolve
	// against the bundle directory).
	ResultFile string `json:"result_file"`
	// MinHosts/MinBytes are the judge thresholds used for the attempt;
	// they must be declared and must not be below the contract floor.
	MinHosts int   `json:"min_hosts"`
	MinBytes int64 `json:"min_bytes"`
	// Command is the exact reproduction command for the judge row.
	Command string `json:"command"`
}

// GateAttempt is one physical acceptance attempt row.
type GateAttempt struct {
	Attempt      string `json:"attempt"`       // row label (unique)
	Combination  string `json:"combination"`   // 01|12|02|012
	SHA          string `json:"sha"`           // evidence bound to this SHA
	Run          string `json:"run"`           // run/URL provenance
	Permission   string `json:"permission"`    // operator authorization record
	EvidenceTime string `json:"evidence_time"` // RFC3339, freshness-bounded
	Synthetic    bool   `json:"synthetic"`     // synthetic rows never satisfy a combination
	UUID         string `json:"uuid"`          // session UUID of THIS attempt
	// Hosts maps worker id -> physical host label; the label must exist
	// in GateBundle.Hosts (role mapping). Every contributing worker must
	// be mapped (V35 §4.4: "Wajibkan pemetaan host fisik ... eksplisit").
	Hosts  map[string]string  `json:"hosts"`
	Judge  GateJudge          `json:"judge"`
	Client GateClientEvidence `json:"client"`
}

// GateG1 carries the bundle-level client-integrity facts.
type GateG1 struct {
	IncidentsResolved  bool     `json:"incidents_resolved"`   // publication incidents handled
	PinnedClientSHA256 []string `json:"pinned_client_sha256"` // authentic client binaries
}

// GateG2 is the Sasaran A parity record.
type GateG2 struct {
	ParityStatus         string            `json:"parity_status"` // PASS required
	DifferentialEvidence []GateEvidenceRef `json:"differential_evidence"`
	// OpenAcceptanceItems must be empty (U-03/U-14/U-15-class items
	// block the gate).
	OpenAcceptanceItems []string `json:"open_acceptance_items"`
}

// GateEvidenceRef references inspectable primary evidence.
type GateEvidenceRef struct {
	Ref    string `json:"ref"`    // path or URL
	SHA256 string `json:"sha256"` // digest binding
}

// GateG4 is the resilience suite record.
type GateG4 struct {
	Security      string `json:"security"`
	Outage        string `json:"outage"`
	Recovery      string `json:"recovery"`
	Rejoin        string `json:"rejoin"`
	Rollback      string `json:"rollback"`
	NegativeTests string `json:"negative_tests"`
	// OpenBlockers must be empty (no open critical/high defects).
	OpenBlockers []string `json:"open_blockers"`
}

// GateG6 is the handover record.
type GateG6 struct {
	TraceabilityConsistent  bool `json:"traceability_consistent"`
	ReviewerPrimaryEvidence bool `json:"reviewer_primary_evidence"`
	RunbookVPSxxxComplete   bool `json:"runbook_vpsxxx_complete"`
	OperatorAcceptance      bool `json:"operator_acceptance"`
}

// GateBundle is the full decision package.
type GateBundle struct {
	Candidate GateCandidate `json:"candidate"`
	// Hosts maps physical host label -> fleet role letter
	// ("0"=VPS0, "1"=VPS1, "2"=VPS2).
	Hosts    map[string]string `json:"hosts"`
	Attempts []GateAttempt     `json:"attempts"`
	G1       GateG1            `json:"g1"`
	G2       GateG2            `json:"g2"`
	G4       GateG4            `json:"g4"`
	G6       GateG6            `json:"g6"`
}

// GateCheck is one gate's verdict block.
type GateCheck struct {
	Status  string   `json:"status"`
	Reasons []string `json:"reasons"`
}

// GateAttemptOutcome reports one attempt row evaluation.
type GateAttemptOutcome struct {
	Attempt      string   `json:"attempt"`
	Combination  string   `json:"combination"`
	UUID         string   `json:"uuid"`
	SHA          string   `json:"sha"`
	Run          string   `json:"run"`
	Permission   string   `json:"permission"`
	EvidenceTime string   `json:"evidence_time"`
	Synthetic    bool     `json:"synthetic"`
	Valid        bool     `json:"valid"`
	DLHosts      int      `json:"dl_physical_hosts"`
	ULHosts      int      `json:"ul_physical_hosts"`
	Reasons      []string `json:"reasons"`
}

// GateResult is the aggregate output.
type GateResult struct {
	Overall  string                `json:"overall"` // PASS | NO_GO | NOT_VERIFIED
	Gates    map[string]*GateCheck `json:"gates"`   // G1..G6
	Attempts []GateAttemptOutcome  `json:"attempts"`
	// Combinations reports per-label coverage.
	Combinations map[string]bool `json:"combinations_covered"`
	Reasons      []string        `json:"reasons"`
}

// GateOptions parameterizes the evaluation (time is injectable for tests).
type GateOptions struct {
	// MaxAge bounds EvidenceTime freshness (0 -> 336h default = 14 days).
	MaxAge time.Duration
	// Now is the evaluation clock (zero -> time.Now()).
	Now time.Time
	// TargetServerID is the official endpoint the client must select
	// explicitly (default 75239).
	TargetServerID int64
	// BaseDir resolves relative evidence paths ("" -> bundle dir).
	BaseDir string
}

// EvaluateGate reduces a GateBundle to the G1..G6 aggregate verdict.
func EvaluateGate(b GateBundle, opts GateOptions) *GateResult {
	if opts.MaxAge <= 0 {
		opts.MaxAge = 336 * time.Hour
	}
	if opts.Now.IsZero() {
		opts.Now = time.Now().UTC()
	}
	if opts.TargetServerID == 0 {
		opts.TargetServerID = 75239
	}
	res := &GateResult{
		Gates:        map[string]*GateCheck{},
		Combinations: map[string]bool{},
	}

	labels := map[string]bool{}
	results := map[string]bool{}
	uuidUse := map[string]string{} // canonical UUID -> attempt label
	fileUse := map[string]string{} // judge result file -> attempt label
	var g1, g2, g3, g4, g5, g6 *GateCheck

	// ---- attempt rows (G1 client-integrity facts + G3 matrix inputs) ----
	covered := map[string]bool{}
	for i := range b.Attempts {
		a := b.Attempts[i]
		out := GateAttemptOutcome{
			Attempt: a.Attempt, Combination: a.Combination, UUID: a.UUID,
			SHA: a.SHA, Run: a.Run, Permission: a.Permission,
			EvidenceTime: a.EvidenceTime, Synthetic: a.Synthetic,
		}
		if !a.Synthetic {
			label := strings.TrimSpace(a.Attempt)
			id := strings.TrimSpace(a.Client.ResultID)
			if label == "" || labels[label] {
				out.Reasons = append(out.Reasons, "client attempt label missing or reused")
			}
			if id == "" || results[id] {
				out.Reasons = append(out.Reasons, "client result ID missing or reused")
			}
			labels[label], results[id] = true, true
		}
		judge(a, &out, b, opts, uuidUse, fileUse)
		g1AttemptChecks(a, &out, b, opts)
		// Validity is derived from the evidence: a row is valid only
		// when judge() and the client-integrity checks produced NO
		// failure reasons at all.
		out.Valid = len(out.Reasons) == 0
		res.Attempts = append(res.Attempts, out)
		if out.Valid && !a.Synthetic {
			covered[a.Combination] = true
		}
	}
	for _, label := range []string{"01", "12", "02", "012"} {
		res.Combinations[label] = covered[label]
	}

	g1 = g1Aggregate(b, res)
	g2 = g2Aggregate(b)
	g3 = g3Aggregate(b, res, covered)
	g4 = g4Aggregate(b)
	g5 = g5Aggregate(b)
	g6 = g6Aggregate(b)

	res.Gates = map[string]*GateCheck{"G1": g1, "G2": g2, "G3": g3, "G4": g4, "G5": g5, "G6": g6}

	overall := GatePass
	for _, g := range []string{"G1", "G2", "G3", "G4", "G5", "G6"} {
		st := res.Gates[g].Status
		if st == GateNotVerified {
			overall = GateNotVerified // any integrity hole dominates
		} else if st != GatePass && overall == GatePass {
			overall = GateFail
		}
	}
	if overall == GateFail {
		overall = "NO_GO"
	}
	res.Overall = overall
	for g, c := range res.Gates {
		if c.Status != GatePass {
			res.Reasons = append(res.Reasons, fmt.Sprintf("%s %s: %s", g, c.Status, strings.Join(c.Reasons, "; ")))
		}
	}
	return res
}

// judge evaluates one attempt row's judge-evidence binding and
// re-derives the physical-host facts from the ACTUAL Result on disk.
func judge(a GateAttempt, out *GateAttemptOutcome, b GateBundle, opts GateOptions, uuidUse, fileUse map[string]string) {
	fail := func(reason string) { out.Reasons = append(out.Reasons, reason) }

	if a.UUID == "" || !uuidRE.MatchString(a.UUID) {
		fail("attempt UUID missing/malformed")
		out.Valid = false
	}
	if a.Synthetic {
		// Synthetic rows are recorded honestly and never satisfy a
		// combination (V35 §4.5 "bukti sintetis").
		fail("synthetic evidence row: recorded, cannot satisfy a combination")
		out.Valid = false
	} else {
		if a.SHA == "" || !strings.EqualFold(a.SHA, b.Candidate.SHA) {
			fail(fmt.Sprintf("evidence SHA %q is not the candidate SHA (binding broken/changed hash)", a.SHA))
			out.Valid = false
		}
		if a.Run == "" {
			fail("run provenance missing")
			out.Valid = false
		}
		if a.Permission == "" {
			fail("operator permission record missing")
			out.Valid = false
		}
		if a.EvidenceTime == "" {
			fail("evidence_time missing (cannot bound freshness)")
			out.Valid = false
		} else {
			t, err := time.Parse(time.RFC3339, a.EvidenceTime)
			if err != nil {
				fail("evidence_time not RFC3339")
				out.Valid = false
			} else if opts.Now.Sub(t) > opts.MaxAge {
				fail(fmt.Sprintf("evidence expired (age %s > %s)", opts.Now.Sub(t).Round(time.Second), opts.MaxAge))
				out.Valid = false
			}
		}
	}

	// UUID reuse across rows (different sessions merged/reused).
	if a.UUID != "" {
		if prev, dup := uuidUse[canonUUID(a.UUID)]; dup && prev != a.Attempt {
			fail(fmt.Sprintf("session UUID reused across rows %q and %q", prev, a.Attempt))
			out.Valid = false
		}
		uuidUse[canonUUID(a.UUID)] = a.Attempt
	}

	// Threshold declaration and floor.
	if a.Judge.MinHosts == 0 || a.Judge.MinBytes == 0 {
		fail("judge thresholds not declared (min_hosts/min_bytes required)")
		out.Valid = false
	} else if a.Judge.MinHosts < GateFloorMinHosts || a.Judge.MinBytes < GateFloorMinBytes {
		fail(fmt.Sprintf("judge threshold lowered below the contract floor (min_hosts=%d min_bytes=%d)", a.Judge.MinHosts, a.Judge.MinBytes))
		out.Valid = false
	}
	if a.Judge.Command == "" {
		fail("judge reproduction command missing")
		out.Valid = false
	}

	// Actual evaluator output on disk.
	if a.Judge.ResultFile == "" {
		fail("judge result file missing (PASS label without evaluator evidence)")
		out.Valid = false
		return
	}
	if prev, dup := fileUse[a.Judge.ResultFile]; dup && prev != a.Attempt {
		fail(fmt.Sprintf("judge result file reused across rows %q and %q", prev, a.Attempt))
		out.Valid = false
	}
	fileUse[a.Judge.ResultFile] = a.Attempt

	path := a.Judge.ResultFile
	if !filepath.IsAbs(path) && opts.BaseDir != "" {
		path = filepath.Join(opts.BaseDir, path)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		fail(fmt.Sprintf("judge result unreadable: %v", err))
		out.Valid = false
		return
	}
	var jr Result
	if err := json.Unmarshal(raw, &jr); err != nil {
		fail("judge result is not a sessioneval Result JSON")
		out.Valid = false
		return
	}
	if jr.Verdict != VerdictPass {
		fail(fmt.Sprintf("judge verdict %q (actual evaluator output required)", jr.Verdict))
		out.Valid = false
	}
	// Find the expected session; any OTHER payload session in the same
	// window is contamination (one attempt = one session).
	var sess *SessionResult
	for i := range jr.Sessions {
		s := jr.Sessions[i]
		if canonUUID(s.UUID) == canonUUID(a.UUID) {
			sess = &jr.Sessions[i]
		}
	}
	if sess == nil {
		fail("expected UUID session not present in the judge result")
		out.Valid = false
	}
	for _, s := range jr.Sessions {
		if canonUUID(s.UUID) == canonUUID(a.UUID) {
			continue
		}
		for _, ws := range s.PerWorker {
			if ws.DL > 0 || ws.UL > 0 || ws.Intr > 0 {
				fail(fmt.Sprintf("second payload session %s in the attempt window (mixed sessions)", s.UUID))
				out.Valid = false
			}
		}
	}
	if sess == nil {
		return
	}

	// Re-derive distinct physical hosts per direction. The judge's
	// SessionResult already carries PHYSICAL host labels (the judge-time
	// host= labels — two processes on one machine collapsed to one label
	// there); the gate additionally requires every contributing physical
	// host to be DECLARED in the attempt's explicit host mapping.
	declared := map[string]bool{}
	for _, h := range a.Hosts {
		declared[h] = true
	}
	dl := map[string]bool{}
	ul := map[string]bool{}
	for _, h := range sess.DLHosts {
		if !declared[h] {
			fail(fmt.Sprintf("contributing physical host %q is not declared in the attempt's host mapping", h))
			out.Valid = false
			continue
		}
		dl[h] = true
	}
	for _, h := range sess.ULHosts {
		if !declared[h] {
			fail(fmt.Sprintf("contributing physical host %q is not declared in the attempt's host mapping", h))
			out.Valid = false
			continue
		}
		ul[h] = true
	}
	// Two processes on one machine are ONE physical host: the map key
	// is the physical label, so the count is already physical.
	out.DLHosts = len(dl)
	out.ULHosts = len(ul)
	if out.DLHosts < GateFloorMinHosts {
		fail(fmt.Sprintf("DL distinct physical hosts %d < %d", out.DLHosts, GateFloorMinHosts))
		out.Valid = false
	}
	if out.ULHosts < GateFloorMinHosts {
		fail(fmt.Sprintf("UL distinct physical hosts %d < %d (single-direction serving)", out.ULHosts, GateFloorMinHosts))
		out.Valid = false
	}

	// Combination label <-> physical role set.
	if _, ok := combinations[a.Combination]; !ok {
		fail(fmt.Sprintf("unknown combination label %q", a.Combination))
		out.Valid = false
	} else {
		want := map[byte]bool{}
		for i := 0; i < len(a.Combination); i++ {
			want[a.Combination[i]] = true
		}
		roleOf := func(label string) (byte, bool) {
			role, ok := b.Hosts[label]
			if !ok {
				fail(fmt.Sprintf("host %q has no fleet role mapping in bundle.hosts", label))
				out.Valid = false
				return 0, false
			}
			if role == "" || len(role) != 1 || role[0] < '0' || role[0] > '9' {
				fail(fmt.Sprintf("host %q role %q malformed (want one digit)", label, role))
				out.Valid = false
				return 0, false
			}
			return role[0], true
		}
		dlRoles, ulRoles := map[byte]bool{}, map[byte]bool{}
		got := map[byte]bool{}
		for label := range dl {
			if r, ok := roleOf(label); ok {
				dlRoles[r] = true
				got[r] = true
			}
		}
		for label := range ul {
			if r, ok := roleOf(label); ok {
				ulRoles[r] = true
				got[r] = true
			}
		}
		if len(got) != len(want) {
			fail(fmt.Sprintf("combination %q expects roles %s but the attempt's physical roles differ (wrong pair)", a.Combination, a.Combination))
			out.Valid = false
		} else {
			for r := range want {
				if !got[r] {
					fail(fmt.Sprintf("combination %q missing role %q in the physical host set", a.Combination, string(r)))
					out.Valid = false
				}
			}
		}
		// V37 §6: every required role must qualify as a direct host in
		// BOTH directions (required subset of dl AND required subset of
		// ul). A 012 row with DL on 0+1 and UL on 1+2 satisfies the union
		// and the old per-direction minimum, yet is not a three-of-three
		// both-direction session ("Dua dari tiga pada 012 ... gagal untuk
		// permintaan terbaru").
		for r := range want {
			if !dlRoles[r] {
				fail(fmt.Sprintf("combination %q: required role %q missing from the DL direction set (every required host must qualify in BOTH directions)", a.Combination, string(r)))
				out.Valid = false
			}
			if !ulRoles[r] {
				fail(fmt.Sprintf("combination %q: required role %q missing from the UL direction set (every required host must qualify in BOTH directions)", a.Combination, string(r)))
				out.Valid = false
			}
		}
		// V37 §6 row 02: the coordinator (fleet role 1, the official
		// identity host VPS1) must be DECLARED in the attempt's host
		// mapping and must carry ZERO measurement payload
		// (coordinator_payload_bytes == 0). An undeclared coordinator is
		// an unproven zero: fail-closed, never a silent pass.
		if a.Combination == "02" {
			coord := map[string]bool{}
			for label, role := range b.Hosts {
				if role == "1" {
					coord[label] = true
				}
			}
			declaredCoord := false
			for wid, host := range a.Hosts {
				if !coord[host] {
					continue
				}
				declaredCoord = true
				if ws, ok := sess.PerWorker[wid]; ok {
					if ws.DL > 0 || ws.UL > 0 || ws.Intr > 0 || ws.IntrDL > 0 || ws.IntrUL > 0 || ws.UDPBytes > 0 {
						fail(fmt.Sprintf("row 02: coordinator worker %q carries measurement payload (DL=%d UL=%d Intr=%d IntrDL=%d IntrUL=%d UDPBytes=%d); the coordinator must be payload-free", wid, ws.DL, ws.UL, ws.Intr, ws.IntrDL, ws.IntrUL, ws.UDPBytes))
						out.Valid = false
					}
				}
			}
			if !declaredCoord {
				fail("row 02: the coordinator host (fleet role 1) is not declared in the attempt's host mapping; zero-payload unproven (fail-closed)")
				out.Valid = false
			}
		}
	}
}

// g1AttemptChecks folds per-attempt client-integrity facts into the row.
func g1AttemptChecks(a GateAttempt, out *GateAttemptOutcome, b GateBundle, opts GateOptions) {
	c := a.Client
	fail := func(reason string) { out.Reasons = append(out.Reasons, reason); out.Valid = false }
	switch c.Persisted {
	case "false":
		// explicit non-publishing: required
	case "true":
		fail("client persisted=true: the attempt PUBLISHED a result (violation)")
	case "missing", "":
		fail("client persisted value missing/unknown (preflight incomplete)")
	default:
		fail(fmt.Sprintf("client persisted value %q is wrong-typed", c.Persisted))
	}
	if c.ExitCode != 0 {
		fail(fmt.Sprintf("client exit code %d != 0", c.ExitCode))
	}
	if c.ResultID == "" {
		fail("client result id missing")
	}
	if c.ClientVersion == "" {
		fail("client version missing (authenticity unproven)")
	}
	if c.ClientSHA256 == "" {
		fail("client binary digest missing (provenance unproven)")
	} else {
		pinned := false
		for _, p := range b.G1.PinnedClientSHA256 {
			if strings.EqualFold(p, c.ClientSHA256) {
				pinned = true
			}
		}
		if !pinned {
			fail("client binary digest not in the pinned authentic set")
		}
	}
	if c.Selection != fmt.Sprintf("explicit:%d", opts.TargetServerID) {
		fail(fmt.Sprintf("selection %q is not the required explicit selection of server %d", c.Selection, opts.TargetServerID))
	}
	if c.Nonpublishing != "official" {
		fail(fmt.Sprintf("nonpublishing mechanism %q is not an official applicable mechanism", c.Nonpublishing))
	}
}

// g1Aggregate evaluates G1 (client integrity, permissions, nonpublishing).
func g1Aggregate(b GateBundle, res *GateResult) *GateCheck {
	c := &GateCheck{Status: GatePass}
	nv := func(r string) {
		c.Reasons = append(c.Reasons, r)
		if c.Status == GatePass {
			c.Status = GateNotVerified
		}
	}
	fail := func(r string) {
		c.Reasons = append(c.Reasons, r)
		if c.Status == GatePass {
			c.Status = GateFail
		}
	}

	if !b.G1.IncidentsResolved {
		nv("publication-incident handling not proven resolved")
	}
	if len(b.G1.PinnedClientSHA256) == 0 {
		nv("no pinned authentic client set")
	}
	real := 0
	for _, a := range res.Attempts {
		if !a.Synthetic {
			real++
		}
	}
	if real == 0 {
		nv("no non-synthetic attempt rows (no client-integrity evidence at all)")
	}
	// Per-row client-integrity reasons surface into G1 directly.
	clientPrefixes := []string{"client ", "selection ", "nonpublishing "}
	for _, a := range res.Attempts {
		if a.Synthetic {
			continue
		}
		for _, r := range a.Reasons {
			isClient := false
			for _, p := range clientPrefixes {
				if strings.HasPrefix(r, p) {
					isClient = true
				}
			}
			if !isClient {
				continue
			}
			entry := fmt.Sprintf("%s: %s", a.Attempt, r)
			if strings.Contains(r, "missing") || strings.Contains(r, "unproven") ||
				strings.Contains(r, "unknown") {
				nv(entry)
			} else {
				fail(entry)
			}
		}
	}
	return c
}

// g2Aggregate evaluates G2 (Sasaran A parity gates).
func g2Aggregate(b GateBundle) *GateCheck {
	c := &GateCheck{Status: GatePass}
	if b.G2.ParityStatus != GatePass {
		if b.G2.ParityStatus == "" {
			c.Status = GateNotVerified
			c.Reasons = append(c.Reasons, "parity status not declared")
		} else {
			c.Status = GateFail
			c.Reasons = append(c.Reasons, fmt.Sprintf("parity status %q", b.G2.ParityStatus))
		}
	}
	if len(b.G2.DifferentialEvidence) == 0 {
		c.Status = GateNotVerified
		c.Reasons = append(c.Reasons, "no inspectable differential evidence references")
	}
	for _, e := range b.G2.DifferentialEvidence {
		if e.Ref == "" || !sha256RE.MatchString(e.SHA256) {
			c.Status = GateNotVerified
			c.Reasons = append(c.Reasons, fmt.Sprintf("differential evidence %q missing ref or valid sha256", e.Ref))
		}
	}
	if len(b.G2.OpenAcceptanceItems) > 0 {
		c.Status = GateFail
		c.Reasons = append(c.Reasons, fmt.Sprintf("open Sasaran A acceptance items: %s", strings.Join(b.G2.OpenAcceptanceItems, ", ")))
	}
	return c
}

// g3Aggregate evaluates G3 (Sasaran B: four combinations, two directions,
// no relay/reuse/synthetic-only).
func g3Aggregate(b GateBundle, res *GateResult, covered map[string]bool) *GateCheck {
	c := &GateCheck{Status: GatePass}
	for _, label := range []string{"01", "12", "02", "012"} {
		if !covered[label] {
			c.Status = GateFail
			c.Reasons = append(c.Reasons, fmt.Sprintf("combination %q not covered by a fully valid non-synthetic attempt", label))
		}
	}
	if len(res.Attempts) == 0 {
		c.Status = GateNotVerified
		c.Reasons = append(c.Reasons, "no attempt rows at all (empty data)")
	}
	syntheticOnly := len(res.Attempts) > 0
	for _, a := range res.Attempts {
		if !a.Synthetic {
			syntheticOnly = false
		}
		for _, r := range a.Reasons {
			if strings.Contains(r, "expired") || strings.Contains(r, "unreadable") ||
				strings.Contains(r, "not a sessioneval") || strings.Contains(r, "missing") ||
				strings.Contains(r, "mixed sessions") || strings.Contains(r, "malformed") {
				if c.Status == GatePass {
					c.Status = GateNotVerified
				}
			}
		}
	}
	if syntheticOnly {
		c.Status = GateFail
		c.Reasons = append(c.Reasons, "synthetic-only evidence can never satisfy the matrix")
	}
	return c
}

// g4Aggregate evaluates G4 (resilience suite).
func g4Aggregate(b GateBundle) *GateCheck {
	c := &GateCheck{Status: GatePass}
	for _, kv := range []struct{ name, v string }{
		{"security", b.G4.Security}, {"outage", b.G4.Outage},
		{"recovery", b.G4.Recovery}, {"rejoin", b.G4.Rejoin},
		{"rollback", b.G4.Rollback}, {"negative_tests", b.G4.NegativeTests},
	} {
		switch kv.v {
		case GatePass:
		case "":
			c.Status = GateNotVerified
			c.Reasons = append(c.Reasons, fmt.Sprintf("resilience %s: status missing", kv.name))
		default:
			c.Status = GateFail
			c.Reasons = append(c.Reasons, fmt.Sprintf("resilience %s: %s", kv.name, kv.v))
		}
	}
	if len(b.G4.OpenBlockers) > 0 {
		c.Status = GateFail
		c.Reasons = append(c.Reasons, fmt.Sprintf("open blockers: %s", strings.Join(b.G4.OpenBlockers, ", ")))
	}
	return c
}

// g5Aggregate evaluates G5 (candidate/artefacts/CI/installer).
func g5Aggregate(b GateBundle) *GateCheck {
	c := &GateCheck{Status: GatePass}
	nv := func(r string) {
		c.Reasons = append(c.Reasons, r)
		if c.Status == GatePass {
			c.Status = GateNotVerified
		}
	}
	fail := func(r string) {
		c.Reasons = append(c.Reasons, r)
		if c.Status == GatePass {
			c.Status = GateFail
		}
	}

	if !sha1RE.MatchString(b.Candidate.SHA) {
		nv("candidate SHA missing/malformed")
	}
	for _, arch := range []string{"amd64", "arm64"} {
		d, ok := b.Candidate.Digests[arch]
		if !ok || d == "" {
			nv(fmt.Sprintf("digest for %s missing", arch))
		} else if !sha256RE.MatchString(d) {
			nv(fmt.Sprintf("digest for %s malformed (wrong hash shape)", arch))
		}
	}
	if !b.Candidate.Manifest.Verified || !sha256RE.MatchString(b.Candidate.Manifest.Digest) {
		nv("signed release manifest not verified/absent")
	}
	if b.Candidate.CI.URL == "" {
		nv("CI run URL missing")
	}
	if b.Candidate.CI.SHA == "" || !strings.EqualFold(b.Candidate.CI.SHA, b.Candidate.SHA) {
		fail("CI run not bound to the candidate exact SHA")
	}
	if b.Candidate.CI.Conclusion != "success" {
		fail(fmt.Sprintf("CI conclusion %q", b.Candidate.CI.Conclusion))
	}
	if b.Candidate.InstallerLab != GatePass {
		if b.Candidate.InstallerLab == "" {
			nv("installer lab status missing")
		} else {
			fail(fmt.Sprintf("installer lab %q", b.Candidate.InstallerLab))
		}
	}
	if b.Candidate.UpdaterLab != GatePass {
		if b.Candidate.UpdaterLab == "" {
			nv("updater lab status missing")
		} else {
			fail(fmt.Sprintf("updater lab %q", b.Candidate.UpdaterLab))
		}
	}
	return c
}

// g6Aggregate evaluates G6 (handover).
func g6Aggregate(b GateBundle) *GateCheck {
	c := &GateCheck{Status: GatePass}
	nv := func(r string) {
		c.Reasons = append(c.Reasons, r)
		if c.Status == GatePass {
			c.Status = GateNotVerified
		}
	}
	if !b.G6.TraceabilityConsistent {
		nv("traceability not consistent with facts")
	}
	if !b.G6.ReviewerPrimaryEvidence {
		nv("reviewer has not checked primary evidence")
	}
	if !b.G6.RunbookVPSxxxComplete {
		nv("VPSxxx runbook incomplete")
	}
	if !b.G6.OperatorAcceptance {
		nv("operator acceptance missing")
	}
	return c
}
