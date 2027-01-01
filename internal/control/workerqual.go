package control

// workerqual.go — V67 7.1 CORRECTED pair-specific worker qualification.
//
// The V66 version of this file was audited by the V67 mandate and found to
// misrepresent four legs' semantics:
//
//   - ProviderOK was only ClassificationOK && DirectClientOK (a derived
//     boolean, not its own evidence);
//   - "SessionLoadOK" measured LastSeen freshness — NOT actual session load;
//   - ReachabilityOK presented the controller-side HTTP probe as if it were
//     client-reachability evidence (a client never talks to the controller's
//     vantage);
//   - CapacityDL/UL are the EWMA of MEASURED THROUGHPUT (the node's current
//     load — see cmd/speedtestserver capacityTracker), not spare capacity:
//     V66 used them as capability evidence, which INVERTS the truth (a busy
//     node looked MORE qualified, an idle capable node looked UNqualified).
//
// V67 semantics:
//
//   1. Every leg carries an honest tri-state: PASS / FAIL / UNKNOWN.
//      UNKNOWN is never silently turned into PASS ("Jangan mengubah UNKNOWN
//      menjadi PASS hanya agar worker terlihat eligible").
//   2. Which legs are REQUIRED depends on the ASSIGNMENT CLASS — what the
//      authorization is FOR:
//        - "c3-research": the operator-acknowledged research posture
//          (STS_C3_RESEARCH=1). The proven C-3′ lab path issues leases to
//          IDLE workers (C01/C12/C02/C012 are green that way), so serving
//          proof is recorded, not required; traffic arrives via steering,
//          so direct-client reachability is not consulted.
//        - "native-direct": a worker that the client connects to DIRECTLY
//          (the V67 target mechanism class). This class REQUIRES positive
//          evidence for direct_client_reachability, direction_capability,
//          session_load and headroom — and today every one of those legs is
//          UNKNOWN or FAIL, so every native-direct cell fails closed with
//          the honest reason (no native-assignment evidence channel exists
//          in the product yet; the web-handoff 307 mechanism is lab-proven
//          but unwired — see docs/architecture/web-handoff-307.md).
//   3. The distinction matrix the mandate demands, one named leg each:
//        target_identity, authorization, classification, health,
//        controller_reachability (renamed from "reachability" — it is the
//        controller's own probe), direct_client_reachability,
//        direction_capability, session_load (the REAL one: armed
//        measurement sessions reported by the heartbeat), headroom (spare
//        capacity = provisioned limit − current load: UNKNOWN without a
//        provisioned limit), provider_restriction, evidence_freshness,
//        client_family, transport.
//   4. Load preference: the verdict records the measured load and the
//        armed-session count so a future scheduler can send work to the
//        LEAST loaded node; nothing here ever rewards being busy.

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
	"cli": "official CLI family (V66 lab: official speedtest CLI 1.2.0.84 over the C-3' research path)",
}

// Assignment classes (which legs are REQUIRED).
const (
	// QualClassC3Research — the operator-acknowledged research posture.
	QualClassC3Research = "c3-research"
	// QualClassNativeDirect — a worker the official client connects to
	// DIRECTLY (the production target class; fails closed today).
	QualClassNativeDirect = "native-direct"
)

// Leg statuses.
const (
	LegPass    = "pass"
	LegFail    = "fail"
	LegUnknown = "unknown"
)

// qualEvidenceFreshSec bounds how old the worker's capability evidence
// (last heartbeat) may be: 10 missed 30s heartbeats.
const qualEvidenceFreshSec int64 = 300

// capEvidenceFreshSec (V70 Phase 3, F70-09) bounds how old the LINK
// CAPACITY estimate's corroboration may be for the headroom leg to treat
// it as fresh evidence. Capacity is a slower-moving property than load:
// the peak follower itself decays with a multi-hour memory, and a
// capability recently demonstrated stays trustworthy far longer than a
// 30 s heartbeat cadence. 6 h keeps the freshness window inside the
// estimate's own decay horizon (an idle estimate decays to ~24 % by then)
// — beyond it the leg honestly reads STALE (UNKNOWN-class), never PASS.
const capEvidenceFreshSec int64 = 6 * 3600

// dirWord is a display helper for direction-specific leg messages.
func dirWord(direction string) string {
	if direction == QualDirectionUL {
		return "upload"
	}
	return "download"
}

// QualificationKey identifies ONE cell of the five-axis matrix.
type QualificationKey struct {
	TargetNodeID string `json:"target_node_id"`
	WorkerNodeID string `json:"worker_node_id"`
	Direction    string `json:"direction"`     // dl | ul
	ClientFamily string `json:"client_family"` // cli | web | android | ios | desktop
	Transport    string `json:"transport"`     // fou-ipip | vxlan | direct
	// V67: the assignment class decides which legs are required.
	AssignmentClass string `json:"assignment_class"` // c3-research | native-direct
}

// QualificationLeg is one separated concern's honest tri-state.
type QualificationLeg struct {
	Status string `json:"status"`           // pass | fail | unknown
	Reason string `json:"reason,omitempty"` // audit surface (bounded below)
}

// QualificationVerdict is the separated-leg evaluation of one matrix cell.
type QualificationVerdict struct {
	Key        QualificationKey            `json:"key"`
	Eligible   bool                        `json:"eligible"`
	FailedLegs []string                    `json:"failed_legs,omitempty"` // required-leg failures: "leg: reason"
	Legs       map[string]QualificationLeg `json:"legs"`

	// recorded evidence (not gates by themselves — honest observations):
	LoadMbpsDL float64 `json:"load_mbps_dl,omitempty"` // measured throughput EWMA (LOAD, not capability)
	LoadMbpsUL float64 `json:"load_mbps_ul,omitempty"`
	// V70 P0.4: available (spare) capacity per direction = observed link
	// estimate − current load; present only when an estimate exists.
	HeadroomMbpsDL float64 `json:"headroom_mbps_dl,omitempty"`
	HeadroomMbpsUL float64 `json:"headroom_mbps_ul,omitempty"`
	ActiveSessions int     `json:"active_sessions,omitempty"` // armed measurement sessions at last heartbeat
}

// requiredLegs is the per-assignment-class required-leg set. Legs NOT in
// the set are still evaluated and recorded, but an UNKNOWN there informs
// instead of blocking (the mandate's fail-closed rule applies to
// assignments that REQUIRE the evidence).
func requiredLegs(assignmentClass string) map[string]bool {
	switch assignmentClass {
	case QualClassC3Research:
		// The proven lab path: leases issue to idle workers; payload
		// arrives via steering, so the client never needs to reach the
		// worker directly. Serving proof and headroom are recorded, not
		// required (research posture, operator-acknowledged).
		return map[string]bool{
			"target_identity": true, "authorization": true, "classification": true,
			"health": true, "controller_reachability": true, "provider_restriction": true,
			"evidence_freshness": true, "client_family": true, "transport": true,
			"serving_authority": true,
		}
	case QualClassNativeDirect:
		// The production target class: the client connects to the worker
		// DIRECTLY. Everything the V66 mandate listed as its own concern is
		// required here — including the legs that are UNKNOWN today (they
		// fail closed until an evidence channel exists).
		return map[string]bool{
			"target_identity": true, "authorization": true, "classification": true,
			"health": true, "controller_reachability": true, "direct_client_reachability": true,
			"direction_capability": true, "session_load": true, "headroom": true,
			"provider_restriction": true, "evidence_freshness": true, "client_family": true,
			"transport": true, "serving_authority": true,
		}
	}
	return nil // unknown class: nothing issues (fail closed at the caller)
}

// qualifyWorkerPairLocked evaluates one five-axis cell. Callers hold a.mu.
func (a *APIServer) qualifyWorkerPairLocked(now int64, target targetid.Record, workerNodeID string, m swarm.Member, direction, clientFamily, transport, assignmentClass string) QualificationVerdict {
	v := QualificationVerdict{
		Key: QualificationKey{
			TargetNodeID: target.NodeID, WorkerNodeID: workerNodeID,
			Direction: direction, ClientFamily: clientFamily, Transport: transport,
			AssignmentClass: assignmentClass,
		},
		Legs: map[string]QualificationLeg{},
	}
	v.LoadMbpsDL = m.CapacityDL
	v.LoadMbpsUL = m.CapacityUL
	v.ActiveSessions = m.ActiveSessions
	leg := func(name, status, reason string) {
		if len(reason) > 160 {
			reason = reason[:157] + "..." // bounded honest note
		}
		v.Legs[name] = QualificationLeg{Status: status, Reason: reason}
	}

	// --- target identity (the pair's target, not the worker) ---
	if target.TlsSHA256 != "" && target.TlsNotAfter > now {
		leg("target_identity", LegPass, "target identity TLS intact")
	} else {
		leg("target_identity", LegFail, "target identity TLS evidence missing or expired")
	}

	// --- authorization: signed-registry membership, worker-capable role,
	// not revoked, not the target itself, allow-list respected ---
	authOK := true
	authWhy := ""
	if _, ok := a.members[workerNodeID]; !ok {
		authOK, authWhy = false, "not a registry member"
	} else if m.Health == "revoked" {
		authOK, authWhy = false, "member revoked"
	}
	if workerNodeID == target.NodeID {
		authOK, authWhy = false, "the worker IS the target node"
	}
	if !workerCapable(m.Role) {
		authOK, authWhy = false, fmt.Sprintf("role %q cannot serve payload", m.Role)
	}
	if cfg := a.steerCfg; len(cfg.Workers) > 0 {
		listed := false
		for _, w := range cfg.Workers {
			if w == workerNodeID {
				listed = true
				break
			}
		}
		if !listed {
			authOK, authWhy = false, "not in the operator allow-list (STS_C3_WORKERS restricts)"
		}
	}
	if authOK {
		leg("authorization", LegPass, "registry member, worker-capable, not the target")
	} else {
		leg("authorization", LegFail, authWhy)
	}

	// --- classification: node-intelligence conflict is a provider-class
	// restriction; the classification itself NEVER grants authority ---
	if rec, ok := a.classRecs[workerNodeID]; ok && rec != nil && rec.State == ClsStateConflict {
		leg("classification", LegFail, "node-intelligence record in conflict (operator disposition required)")
	} else {
		leg("classification", LegPass, "no conflict recorded")
	}

	// --- health ---
	if m.Health == "healthy" {
		leg("health", LegPass, "member self-reports healthy")
	} else {
		leg("health", LegFail, fmt.Sprintf("member health %q", m.Health))
	}

	// --- controller_reachability: HONESTLY the controller's own probe ---
	if m.Reachable {
		leg("controller_reachability", LegPass, "controller-verified external reachability (from the controller's vantage)")
	} else {
		leg("controller_reachability", LegFail, "controller has not verified external reachability")
	}

	// --- direct_client_reachability: does a CLIENT (not the controller)
	// reach this worker's serving address? There is NO evidence channel
	// for this in the product today — honestly UNKNOWN, never PASS.
	leg("direct_client_reachability", LegUnknown, "no measurement-reachability evidence channel exists today (the controller probe is not client vantage); the web-handoff lab is the only mechanism-level evidence and it is unwired")

	// --- direction_capability: serving proof in THIS direction. The
	// EWMA>0 proves the node RECENTLY SERVED that direction (it is load
	// evidence that implies capability); an idle capable node has NO
	// evidence → UNKNOWN (never FAIL, never PASS-by-assumption). ---
	switch direction {
	case QualDirectionDL:
		if m.CapacityDL > 0 {
			leg("direction_capability", LegPass, "recently served DL (measured EWMA > 0)")
		} else {
			leg("direction_capability", LegUnknown, "no recent DL serving evidence (idle: the EWMA decays to 0; capability unproven, not disproven)")
		}
	case QualDirectionUL:
		if m.CapacityUL > 0 {
			leg("direction_capability", LegPass, "recently served UL (measured EWMA > 0)")
		} else {
			leg("direction_capability", LegUnknown, "no recent UL serving evidence (idle: the EWMA decays to 0; capability unproven, not disproven)")
		}
	default:
		leg("direction_capability", LegFail, fmt.Sprintf("unknown direction %q (want dl|ul)", direction))
	}

	// --- session_load: the REAL concurrent measurement-session count
	// (armed sessions reported by the heartbeat), plus its evidence age.
	// V70 Phase 3 (F70-05): the leg is DIRECTION-SPECIFIC — a DL
	// assignment consults the DL session count, an UL assignment the UL
	// count (a session count recorded only from a valid "msess2"
	// attestation; the total stays recorded on the verdict). This leg
	// passes when the load evidence is FRESH, is unknown when the node's
	// reports are stale or absent. ---
	loadAge := now - m.ActiveSessionsAt
	if m.ActiveSessionsAt > 0 && loadAge >= 0 && loadAge <= qualEvidenceFreshSec {
		if direction == QualDirectionUL {
			leg("session_load", LegPass, fmt.Sprintf("%d active UL payload session(s) at last heartbeat (%ds ago; total %d)", m.ActiveSessionsUL, loadAge, m.ActiveSessions))
		} else {
			leg("session_load", LegPass, fmt.Sprintf("%d active DL payload session(s) at last heartbeat (%ds ago; total %d)", m.ActiveSessionsDL, loadAge, m.ActiveSessions))
		}
	} else {
		leg("session_load", LegUnknown, "session-load evidence missing or stale (no recent armed-session report)")
	}

	// --- headroom: spare capacity for THIS assignment's direction.
	// V70 P0.4 + Phase 3 (F70-07/F70-08/F70-09): an estimate exists per
	// direction and is recorded ONLY from a valid "lcap2" attestation
	// (a legacy un-attested value never looks verified). The five
	// states are kept DISTINCT:
	//   KNOWN & AVAILABLE  — fresh corroborated estimate, spare > 0 (PASS)
	//   KNOWN, EXHAUSTED   — fresh corroborated estimate, spare <= 0
	//                        (FAIL: not ready for a NEW assignment)
	//   UNKNOWN            — no estimate for THIS direction (never the
	//                        other direction's — F70-07)
	//   STALE              — estimate present but its corroboration is
	//                        old (UNKNOWN-class: age out, never PASS)
	//   INVALID            — refused by the controller's attestation
	//                        gate (never recorded at all) ---
	var est, load float64
	var observedAt int64
	if direction == QualDirectionUL {
		est, load, observedAt = m.LinkCapacityUL, m.CapacityUL, m.LinkObservedUL
	} else {
		est, load, observedAt = m.LinkCapacityDL, m.CapacityDL, m.LinkObservedDL
	}
	switch {
	case est <= 0:
		leg("headroom", LegUnknown, fmt.Sprintf("no observed link-capacity estimate for THIS direction (%s): the node has not demonstrably moved %s payload, or predates the lcap2 attestation; spare capacity is unmeasurable", direction, dirWord(direction)))
	case observedAt <= 0:
		leg("headroom", LegUnknown, fmt.Sprintf("link estimate %.1f Mbps recorded WITHOUT a corroboration timestamp (pre-V70.3 record): freshness unknown, treated as stale", est))
	case now-observedAt > capEvidenceFreshSec:
		leg("headroom", LegUnknown, fmt.Sprintf("link estimate %.1f Mbps is STALE (last corroborated %ds ago > %ds window); a capability outlived by its evidence is not fresh proof", est, now-observedAt, capEvidenceFreshSec))
	default:
		// fresh, corroborated, direction-specific evidence
		h := est - load
		if h < 0 {
			h = 0
		}
		// V70 Phase 3 corrective (P0.4): ACTIVE RESERVATIONS reduce the
		// available headroom — capacity promised to sessions is not spare
		// capacity anymore. The reservation amount was claimed atomically
		// against this same attested evidence, so the verdict stays
		// consistent with what the ledger already promised.
		h -= a.reservations.Reserved(workerNodeID, direction)
		if h < 0 {
			h = 0
		}
		if direction == QualDirectionUL {
			v.HeadroomMbpsUL = h
		} else {
			v.HeadroomMbpsDL = h
		}
		if h <= 0 {
			leg("headroom", LegFail, fmt.Sprintf("KNOWN but EXHAUSTED: corroborated %s estimate %.1f Mbps (lower-bound observation, %ds ago) minus current load %.1f Mbps leaves no spare capacity", direction, est, now-observedAt, load))
		} else {
			leg("headroom", LegPass, fmt.Sprintf("corroborated %s estimate >= %.1f Mbps (lower-bound observation, %ds ago) minus load %.1f Mbps => spare %.1f Mbps", direction, est, now-observedAt, load, h))
		}
	}

	// --- provider_restriction: the recorded restriction signals (conflict,
	// draining) — its own leg now, not a derived boolean. ---
	switch {
	case m.Health == "draining":
		leg("provider_restriction", LegFail, "member is draining (operator load-shed)")
	default:
		leg("provider_restriction", LegPass, "no provider restriction signal recorded")
	}

	// --- evidence_freshness: the capability snapshot age. ---
	seenAge := now - m.LastSeen.Unix()
	if seenAge >= 0 && seenAge <= qualEvidenceFreshSec {
		leg("evidence_freshness", LegPass, fmt.Sprintf("last heartbeat %ds ago (within %ds)", seenAge, qualEvidenceFreshSec))
	} else {
		leg("evidence_freshness", LegFail, fmt.Sprintf("capability evidence stale (last heartbeat %ds ago > %ds window)", seenAge, qualEvidenceFreshSec))
	}

	// --- client_family: qualification evidence for THIS family. ---
	if _, ok := qualifiedClientFamilies[clientFamily]; ok {
		leg("client_family", LegPass, qualifiedClientFamilies[clientFamily])
	} else {
		leg("client_family", LegFail, fmt.Sprintf("no qualification evidence for client family %q", clientFamily))
	}

	// --- transport ---
	if routeplan.ValidSteerTransport(transport) {
		leg("transport", LegPass, "valid steer transport")
	} else {
		leg("transport", LegFail, fmt.Sprintf("transport %q is not a valid steer transport", transport))
	}

	// --- serving_authority: does THIS class actually grant the worker an
	// authority to serve payload in THIS direction? The C-3′ steering
	// lease is the DL serving authority (V65-8.2 — its weight follows the
	// DL capacity); there is NO lease-backed UL serving authority: the
	// official client's UL stream terminates at the address it pinned
	// (the ingress), so worker-side UL authority needs a client-side
	// mechanism that is not yet proven (V66/V67 honest state). The
	// native-direct class has no serving authority at all today. ---
	if assignmentClass == QualClassC3Research && direction == QualDirectionDL {
		leg("serving_authority", LegPass, "the C-3' steering lease is the DL serving authority (V65-8.2, research posture)")
	} else if assignmentClass == QualClassC3Research && direction == QualDirectionUL {
		leg("serving_authority", LegFail, "no lease-backed UL serving authority exists: the client's UL stream terminates at the pinned endpoint (the ingress); worker-side UL needs a client-side mechanism not yet proven")
	} else {
		leg("serving_authority", LegFail, "no native serving authority is wired in the product (web-handoff 307 is lab-proven only)")
	}

	// --- final eligibility: every REQUIRED leg passes. A required UNKNOWN
	// blocks (fail closed); a non-required UNKNOWN only informs. ---
	req := requiredLegs(assignmentClass)
	if req == nil {
		v.FailedLegs = append(v.FailedLegs, "assignment_class: unknown class "+assignmentClass)
		return v
	}
	for name, must := range req {
		if !must {
			continue
		}
		lg := v.Legs[name]
		if lg.Status != LegPass {
			v.FailedLegs = append(v.FailedLegs, name+": "+lg.Status+" — "+lg.Reason)
		}
	}
	v.Eligible = len(v.FailedLegs) == 0
	return v
}

// steerWorkerQualifiedDLLocked is the scheduler's pair-specific DL
// qualification under the research assignment class (the scheduler only
// runs in the STS_C3_RESEARCH posture — P0-05). Failed required legs are
// returned for the withdraw audit.
func (a *APIServer) steerWorkerQualifiedDLLocked(now int64, target targetid.Record, workerNodeID string, m swarm.Member) (bool, []string) {
	v := a.qualifyWorkerPairLocked(now, target, workerNodeID, m, QualDirectionDL, "cli", a.steerCfg.Transport, QualClassC3Research)
	return v.Eligible, v.FailedLegs
}

// QualificationMatrixLocked returns the full verdict grid for the operator
// surface (and the V67 report): every member × both directions × every
// client family × BOTH assignment classes under the CURRENT transport.
// Callers hold a.mu.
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
				for _, class := range []string{QualClassC3Research, QualClassNativeDirect} {
					out = append(out, a.qualifyWorkerPairLocked(now, target, id, m, dir, fam, a.steerCfg.Transport, class))
				}
			}
		}
	}
	return out
}

// FormatQualificationMatrix renders the matrix for operator reports (one
// line per cell: worker direction family transport class eligible [failed
// legs]).
func FormatQualificationMatrix(vs []QualificationVerdict) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%-16s %-3s %-8s %-9s %-13s %-8s %s\n", "WORKER", "DIR", "FAMILY", "TRANSPORT", "CLASS", "ELIGIBLE", "FAILED LEGS")
	for _, v := range vs {
		fmt.Fprintf(&b, "%-16s %-3s %-8s %-9s %-13s %-8s %s\n",
			v.Key.WorkerNodeID, v.Key.Direction, v.Key.ClientFamily, v.Key.Transport,
			v.Key.AssignmentClass, fmt.Sprintf("%v", v.Eligible), strings.Join(v.FailedLegs, "; "))
	}
	return b.String()
}
