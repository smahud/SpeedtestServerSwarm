package control

// workerqual.go — V66 P0-04: PAIR-SPECIFIC WORKER QUALIFICATION.
//
// V65's dynamic registry admission (worker-capable role + healthy +
// reachable + not the target) answered ONE question: "is this member a
// plausible worker AT ALL?" It conflated everything into a single boolean
// and was direction-blind, client-blind and transport-blind. The V66
// mandate requires qualification keyed on the FIVE-AXIS pair:
//
//	TARGET × WORKER × DIRECTION × CLIENT_FAMILY × TRANSPORT
//
// with the concerns SEPARATED (each leg evaluated and recorded on its
// own — never "online ⇒ allowed"):
//
//   - Membership           — the worker is in the controller-SIGNED registry
//                            (not an allow-listed ghost, not revoked).
//   - Classification        — the node-intelligence record is not in
//                            CONFLICT (contradictory platform evidence
//                            requires operator disposition first).
//   - Health               — the member self-reports healthy.
//   - Reachability         — the controller has verified the member's
//                            endpoint externally reachable.
//   - Measurement          — DIRECTION-SPECIFIC measured capacity evidence
//                            exists (DL capacity for a DL lease, UL
//                            capacity for a UL lease) — and is FRESH.
//   - Direct-client        — the member is not draining (operator-issued
//                            load-shed signal) — a direct-client serving
//                            authority requires a member that is actually
//                            accepting new work.
//   - Provider restriction— classification conflict / draining are the
//                            recorded restriction signals today; a node
//                            under either is not qualified.
//   - TLS identity         — the PAIR's target identity carries an intact,
//                            unexpired served certificate (the client
//                            pins the target's TLS-visible identity).
//   - DL eligibility       — a DL serving authority can exist for this
//                            pair (lease-backed, the V65-8.2 form).
//   - UL eligibility       — a UL serving authority for this pair: the
//                            official client's UL stream terminates at the
//                            target's resolved address, so worker-side UL
//                            authority needs a client-side mechanism that
//                            is NOT YET PROVEN — the leg fails closed with
//                            the honest reason (a per-pair status, not a
//                            universal no-go; see the V66 UL research).
//   - Current capacity     — the measured direction capacity is materially
//                            above zero (weight-bearing evidence, not just
//                            "a number exists").
//   - Actual session load  — the capability evidence itself is fresh (the
//                            member's LAST heartbeat carrying it is within
//                            the freshness window; stale evidence never
//                            qualifies a worker).
//
// Client-family axis: qualification evidence exists ONLY for the official
// CLI family today (the V66 lab: official speedtest CLI 1.2.0.84 through
// the C-3′ path). Every other family (web / android / ios / desktop) fails
// closed with the "no qualification evidence" reason — honest, revisit
// per family as evidence lands (Part 8), never a universal no-go.
//
// Transport axis: the verdict records the transport the lease would carry
// (fou-ipip | vxlan | direct — all research-only under P0-05; the config
// gate STS_C3_RESEARCH=1 is enforced separately at startup, and the
// verdict re-records the research posture for the audit surface).

import (
	"fmt"
	"sort"
	"strings"

	"github.com/smahud/SpeedtestServerSwarm/internal/routeplan"
	"github.com/smahud/SpeedtestServerSwarm/internal/swarm"
	"github.com/smahud/SpeedtestServerSwarm/internal/targetid"
)

// Qualification directions (the DIRECTION axis).
const (
	QualDirectionDL = "dl"
	QualDirectionUL = "ul"
)

// QualClientFamilies is the CLIENT_FAMILY axis: the families the
// qualification matrix is defined over.
var QualClientFamilies = []string{"cli", "web", "android", "ios", "desktop"}

// qualifiedClientFamilies maps a client family to the qualification
// evidence note that makes it eligible. A family absent from this map has
// NO qualification evidence and fails closed.
var qualifiedClientFamilies = map[string]string{
	"cli": "official CLI family (V66 lab: official speedtest CLI 1.2.0.84 over the C-3' path)",
}

// qualEvidenceFreshSec bounds how old the worker's capability evidence
// (last heartbeat carrying capacity) may be: 10 missed 30s heartbeats —
// well past the health cadence, short of any plausible lease TTL.
const qualEvidenceFreshSec int64 = 300

// qualCapacityFloorMbps is the minimum measured capacity that counts as
// weight-bearing evidence for its direction (below this, NormalizeWeightDL
// would floor the weight anyway — but the leg says so honestly).
const qualCapacityFloorMbps = 1.0

// QualificationKey identifies ONE cell of the five-axis matrix.
type QualificationKey struct {
	TargetNodeID string `json:"target_node_id"`
	WorkerNodeID string `json:"worker_node_id"`
	Direction    string `json:"direction"`     // dl | ul
	ClientFamily string `json:"client_family"` // cli | web | android | ios | desktop
	Transport    string `json:"transport"`     // fou-ipip | vxlan | direct
}

// QualificationVerdict is the separated-leg evaluation of one matrix cell.
// Every leg is evaluated and recorded — a worker is never "just online".
type QualificationVerdict struct {
	Key        QualificationKey `json:"key"`
	Eligible   bool             `json:"eligible"`
	FailedLegs []string         `json:"failed_legs,omitempty"` // leg: reason (audit surface)

	MembershipOK     bool `json:"membership_ok"`
	ClassificationOK bool `json:"classification_ok"`
	HealthOK         bool `json:"health_ok"`
	ReachabilityOK   bool `json:"reachability_ok"`
	MeasurementOK    bool `json:"measurement_ok"`   // direction-specific capacity evidence
	DirectClientOK   bool `json:"direct_client_ok"` // not draining (accepting work)
	ProviderOK       bool `json:"provider_ok"`      // no restriction signal
	TLSIdentityOK    bool `json:"tls_identity_ok"`  // the PAIR's target TLS intact
	DLEligibleOK     bool `json:"dl_eligible_ok"`   // direction==dl: lease-backed authority exists
	ULEligibleOK     bool `json:"ul_eligible_ok"`   // direction==ul: client-side mechanism proven
	CapacityOK       bool `json:"capacity_ok"`      // measured capacity above floor
	SessionLoadOK    bool `json:"session_load_ok"`  // evidence fresh (recent heartbeat)
}

// qualifyWorkerPairLocked evaluates the five-axis cell. Callers hold a.mu.
// now is the decision unix seconds; target is the CURRENT target identity
// record (its TLS leg is part of the pair); m is the worker's registry
// member snapshot; direction/clientFamily/transport select the axes.
func (a *APIServer) qualifyWorkerPairLocked(now int64, target targetid.Record, workerNodeID string, m swarm.Member, direction, clientFamily, transport string) QualificationVerdict {
	v := QualificationVerdict{Key: QualificationKey{
		TargetNodeID: target.NodeID,
		WorkerNodeID: workerNodeID,
		Direction:    direction,
		ClientFamily: clientFamily,
		Transport:    transport,
	}}
	fail := func(leg, reason string) {
		v.FailedLegs = append(v.FailedLegs, leg+": "+reason)
	}

	// --- Membership: in the signed registry, not revoked, not a ghost. ---
	if _, ok := a.members[workerNodeID]; !ok {
		v.MembershipOK = false
		fail("membership", "not a registry member")
	} else {
		v.MembershipOK = true
		if m.Health == "revoked" {
			v.MembershipOK = false
			fail("membership", "member revoked")
		}
	}
	if workerNodeID == target.NodeID {
		v.MembershipOK = false
		fail("membership", "the worker IS the target node")
	}
	// the allow-list RESTRICTS (never expands): a listed node still passes
	// every leg, an unlisted eligible node is restricted out.
	if cfg := a.steerCfg; len(cfg.Workers) > 0 {
		listed := false
		for _, w := range cfg.Workers {
			if w == workerNodeID {
				listed = true
				break
			}
		}
		if !listed {
			v.MembershipOK = false
			fail("membership", "not in the operator allow-list (STS_C3_WORKERS restricts)")
		}
	}

	// --- Classification: node-intelligence conflict blocks serving. ---
	if rec, ok := a.classRecs[workerNodeID]; ok && rec != nil && rec.State == ClsStateConflict {
		v.ClassificationOK = false
		fail("classification", "node-intelligence record in conflict (operator disposition required)")
	} else {
		v.ClassificationOK = true
	}
	if !workerCapable(m.Role) {
		v.ClassificationOK = false
		fail("classification", fmt.Sprintf("role %q cannot serve payload", m.Role))
	}

	// --- Health: self-reported member state. ---
	if v.HealthOK = m.Health == "healthy"; !v.HealthOK {
		fail("health", fmt.Sprintf("member health %q", m.Health))
	}

	// --- Reachability: controller-verified external path. ---
	if v.ReachabilityOK = m.Reachable; !v.ReachabilityOK {
		fail("reachability", "controller has not verified external reachability")
	}

	// --- Direct-client: the member accepts new work (not draining). ---
	if v.DirectClientOK = m.Health != "draining"; !v.DirectClientOK {
		fail("direct-client", "member is draining (load-shed)")
	}

	// --- Provider restrictions: the recorded restriction signals. ---
	if v.ProviderOK = v.ClassificationOK && v.DirectClientOK; !v.ProviderOK {
		fail("provider", "classification conflict or draining restriction recorded")
	}

	// --- TLS identity: the PAIR's target carries an intact certificate. ---
	if v.TLSIdentityOK = target.TlsSHA256 != "" && target.TlsNotAfter > now; !v.TLSIdentityOK {
		fail("tls-identity", "target identity TLS evidence missing or expired")
	}

	// --- Session load / evidence freshness: the capability snapshot is
	// recent (capacity rides every heartbeat; a member that has not
	// heartbeat inside the window carries STALE evidence). ---
	seenFresh := now-m.LastSeen.Unix() >= 0 && now-m.LastSeen.Unix() <= qualEvidenceFreshSec
	if v.SessionLoadOK = seenFresh; !v.SessionLoadOK {
		fail("session-load", fmt.Sprintf("capability evidence stale (last heartbeat %ds ago > %ds window)", now-m.LastSeen.Unix(), qualEvidenceFreshSec))
	}

	// --- Measurement + capacity: DIRECTION-SPECIFIC evidence. ---
	switch direction {
	case QualDirectionDL:
		v.MeasurementOK = m.CapacityDL > 0
		if !v.MeasurementOK {
			fail("measurement", "no measured DL capacity evidence")
		}
		v.CapacityOK = m.CapacityDL >= qualCapacityFloorMbps
		if !v.CapacityOK {
			fail("capacity", fmt.Sprintf("measured DL capacity %.3f Mbps below the %.1f Mbps floor", m.CapacityDL, qualCapacityFloorMbps))
		}
	case QualDirectionUL:
		v.MeasurementOK = m.CapacityUL > 0
		if !v.MeasurementOK {
			fail("measurement", "no measured UL capacity evidence")
		}
		v.CapacityOK = m.CapacityUL >= qualCapacityFloorMbps
		if !v.CapacityOK {
			fail("capacity", fmt.Sprintf("measured UL capacity %.3f Mbps below the %.1f Mbps floor", m.CapacityUL, qualCapacityFloorMbps))
		}
	default:
		v.MeasurementOK = false
		v.CapacityOK = false
		fail("measurement", fmt.Sprintf("unknown direction %q (want dl|ul)", direction))
	}

	// --- DL / UL eligibility (the direction axis' serving-authority leg). ---
	switch direction {
	case QualDirectionDL:
		// the V65-8.2 form: a lease-backed DL serving authority exists.
		v.DLEligibleOK = v.MeasurementOK && v.CapacityOK
		if !v.DLEligibleOK {
			fail("dl-eligibility", "DL lease authority requires fresh above-floor DL capacity evidence")
		}
	case QualDirectionUL:
		// HONEST CURRENT STATE (per-pair, not a universal no-go): the
		// official client's UL stream terminates at the target's resolved
		// address; worker-side UL authority needs a client-side steering
		// mechanism that is not yet proven (V66 Part 8 research track).
		v.ULEligibleOK = false
		fail("ul-eligibility", "worker-side UL serving authority requires a client-side steering mechanism not yet proven (see V66 UL research)")
	}

	// --- Client family: qualification evidence must exist for THIS family. ---
	if note, ok := qualifiedClientFamilies[clientFamily]; ok {
		_ = note // evidence recorded; the family leg passes
	} else {
		fail("client-family", fmt.Sprintf("no qualification evidence for client family %q (C-3' steering is CLI-family-proven only)", clientFamily))
	}

	// --- Final eligibility: EVERY leg. ---
	v.Eligible = v.MembershipOK && v.ClassificationOK && v.HealthOK && v.ReachabilityOK &&
		v.MeasurementOK && v.DirectClientOK && v.ProviderOK && v.TLSIdentityOK &&
		(v.DLEligibleOK || v.ULEligibleOK) && v.CapacityOK && v.SessionLoadOK &&
		qualifiedClientFamilies[clientFamily] != "" && routeplan.ValidSteerTransport(transport)
	if !routeplan.ValidSteerTransport(transport) {
		fail("transport", fmt.Sprintf("transport %q is not a valid steer transport", transport))
	}
	return v
}

// steerWorkerQualifiedDL is the scheduler's pair-specific DL qualification
// (P0-04 replaces the V65 single-boolean admission): the five-axis cell
// (target × worker × dl × cli × cfg.Transport) must pass EVERY separated
// leg. The verdict's failed legs are returned for the withdraw audit.
func (a *APIServer) steerWorkerQualifiedDLLocked(now int64, target targetid.Record, workerNodeID string, m swarm.Member) (bool, []string) {
	v := a.qualifyWorkerPairLocked(now, target, workerNodeID, m, QualDirectionDL, "cli", a.steerCfg.Transport)
	return v.Eligible, v.FailedLegs
}

// QualificationMatrixLocked returns the full verdict grid for the
// operator surface (and the V66 report): every member × both directions ×
// every client family under the CURRENT transport. Callers hold a.mu.
func (a *APIServer) QualificationMatrixLocked(now int64, target targetid.Record) []QualificationVerdict {
	var out []QualificationVerdict
	ids := make([]string, 0, len(a.members))
	for id := range a.members {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		m := a.members[id]
		for _, dir := range []string{QualDirectionDL, QualDirectionUL} {
			for _, fam := range QualClientFamilies {
				out = append(out, a.qualifyWorkerPairLocked(now, target, id, m, dir, fam, a.steerCfg.Transport))
			}
		}
	}
	return out
}

// FormatQualificationMatrix renders the matrix for operator reports (one
// line per cell: worker direction family transport eligible [failed legs]).
func FormatQualificationMatrix(vs []QualificationVerdict) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%-20s %-3s %-8s %-10s %-8s %s\n", "WORKER", "DIR", "FAMILY", "TRANSPORT", "ELIGIBLE", "FAILED LEGS")
	for _, v := range vs {
		fmt.Fprintf(&b, "%-20s %-3s %-8s %-10s %-8s %s\n",
			v.Key.WorkerNodeID, v.Key.Direction, v.Key.ClientFamily, v.Key.Transport,
			fmt.Sprintf("%v", v.Eligible), strings.Join(v.FailedLegs, "; "))
	}
	return b.String()
}
