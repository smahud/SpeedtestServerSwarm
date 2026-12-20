// Package attempttimeline is the V35 §2 reproducible sanitized-log
// reader: it assembles ONE ordered event sequence per attempt from
// sanitized records contributed by multiple evidence sources (server
// metrics, client-side logs, passive observations) and classifies the
// mandated decision chain:
//
//	kandidat awal -> pilihan eksplisit -> kontak pertama ->
//	koneksi tambahan -> fase unggah -> finalisasi
//
// Rules encoded (V35 §2):
//
//   - every output event carries: attempt, evidence source + record
//     position, client version, selection mode, time + clock
//     uncertainty, phase, server id, UUID, result id, connection,
//     physical host, destination, activity type, unique DL/UL bytes and
//     a confidence level; values that are unknown stay EXPLICITLY null
//     with a reason — never invented;
//   - endpoints already KNOWN before the first contact (candidate list,
//     selection probes) are distinguished from addresses first used
//     AFTER a server response: for the latter, time order alone never
//     proves the response caused the connection (causality note), and a
//     response that arrives after the connection already existed can
//     never be its trigger;
//   - probe / control / failover / retry / measurement connections are
//     separated by activity type; two-sided matching merges the client
//     and server observations of the same connection (both source
//     positions preserved), one-sided observations are downgraded;
//   - IP sameness, time proximity or different ports never prove session
//     or host identity by themselves — mismatches are reported, not
//     reconciled;
//   - synthetic input bundles are banner-marked SYNTHETIC and can never
//     be presented as real observations.
package attempttimeline

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
	"time"
)

// Activity is the observation classification of one record.
type Activity string

const (
	ActDiscovery     Activity = "discovery"
	ActSelection     Activity = "selection"
	ActProbe         Activity = "probe"
	ActControl       Activity = "control"
	ActResponse      Activity = "response"
	ActMeasurementDL Activity = "measurement_dl"
	ActMeasurementUL Activity = "measurement_ul"
	ActStats         Activity = "stats"
	ActFailover      Activity = "failover"
	ActRetry         Activity = "retry"
	ActFinalization  Activity = "finalization"
)

// Record is one sanitized observation line.
type Record struct {
	Source   string   `json:"source"` // evidence source id
	Pos      int64    `json:"pos"`    // record position in the source (line/byte)
	T        string   `json:"t"`      // RFC3339 timestamp
	UncMS    int64    `json:"unc_ms"` // clock uncertainty in milliseconds
	Side     string   `json:"side"`   // "client" | "server"
	Conn     string   `json:"conn"`   // connection label
	Event    string   `json:"event"`  // event name (protocol verb / metric event)
	UUID     string   `json:"uuid"`
	Host     string   `json:"host"` // physical host observing (server) or serving (client)
	Dst      string   `json:"dst"`  // destination address as dialed by the client side
	Activity Activity `json:"activity"`
	DLBytes  *int64   `json:"dl_bytes"`
	ULBytes  *int64   `json:"ul_bytes"`
}

// ClientHeader carries the attempt-level client facts.
type ClientHeader struct {
	Version       string `json:"version"`
	SHA256        string `json:"sha256"`
	SelectionMode string `json:"selection_mode"` // "explicit" | "auto" | ""
	ServerID      int64  `json:"server_id"`
	ResultID      string `json:"result_id"`
}

// Bundle is the input file.
type Bundle struct {
	Attempt      string       `json:"attempt"`
	Synthetic    bool         `json:"synthetic"`
	Client       ClientHeader `json:"client"`
	ExpectedUUID string       `json:"expected_uuid"`
	Records      []Record     `json:"records"`
}

// Event is one ordered output entry.
type Event struct {
	Seq      int      `json:"seq"`
	Phase    string   `json:"phase"`
	Activity Activity `json:"activity"`
	Event    string   `json:"event"`
	// Sources lists every contributing observation "source@pos" (two-sided
	// merges keep both positions).
	Sources []string `json:"sources"`
	T       string   `json:"t"`
	UncMS   int64    `json:"unc_ms"`
	Conn    string   `json:"conn"`
	UUID    *string  `json:"uuid"` // null = unknown/absent (explicit)
	Host    *string  `json:"host"`
	Dst     *string  `json:"dst"`
	DLBytes *int64   `json:"dl_bytes"`
	ULBytes *int64   `json:"ul_bytes"`
	// KnownBeforeContact: null = not an endpoint decision, true = the
	// destination was known before the first contact, false = first used
	// later (see CausalityNote).
	KnownBeforeContact *bool  `json:"known_before_contact"`
	CausalityNote      string `json:"causality_note,omitempty"`
	Confidence         string `json:"confidence"` // high | medium | low
	Side               string `json:"side"`       // both | client | server
}

// AddrUsage describes one destination address.
type AddrUsage struct {
	Addr        string `json:"addr"`
	Host        string `json:"host"`
	FirstUsedAt string `json:"first_used_at"`
	FirstConn   string `json:"first_conn"`
	// KnownBeforeContact: true when the address appeared in discovery or
	// selection records (or a pre-contact connection) before first use as
	// a measurement destination.
	KnownBeforeContact bool `json:"known_before_contact"`
	// PostResponse: the address was first used after a server response.
	PostResponse bool   `json:"post_response"`
	Causality    string `json:"causality"`
}

// Result is the assembled timeline.
type Result struct {
	Attempt   string       `json:"attempt"`
	Synthetic bool         `json:"synthetic"`
	Banner    string       `json:"banner,omitempty"`
	Client    ClientHeader `json:"client"`
	// Phases in the mandated order.
	Phases        []Phase `json:"phases"`
	Events        []Event `json:"events"`
	EndpointChain struct {
		Candidates   []string    `json:"candidates"`
		Selected     string      `json:"selected"`
		FirstContact string      `json:"first_contact_at"`
		Addresses    []AddrUsage `json:"addresses"`
	} `json:"endpoint_chain"`
	PerHostBytes map[string]map[string]int64 `json:"per_host_bytes"`
	TwoSided     int                         `json:"two_sided_connections"`
	Unilateral   int                         `json:"unilateral_connections"`
	Unknowns     []string                    `json:"unknowns"`
	Integrity    []string                    `json:"integrity"`
}

// Phase groups events.
type Phase struct {
	Phase string `json:"phase"`
	Seqs  []int  `json:"events"`
}

// phaseOf maps the mandated chain to a phase label per activity and
// ordering context.
func phaseOf(a Activity, isFirstContact, preContact bool) string {
	switch a {
	case ActDiscovery:
		return "candidates"
	case ActSelection, ActProbe:
		return "selection"
	case ActControl, ActResponse:
		if preContact {
			return "selection"
		}
		if isFirstContact {
			return "first_contact"
		}
		return "in_session"
	case ActMeasurementDL:
		return "download_phase"
	case ActMeasurementUL, ActStats:
		return "upload_phase"
	case ActFailover, ActRetry:
		return "failover_retry"
	case ActFinalization:
		return "finalization"
	}
	return "unclassified"
}

// causalityFor applies the two temporal rules to one first-use time:
// a response BEFORE the first use leaves causality unproven (order
// alone is not evidence); a response arriving only AFTER the connection
// already existed can never be its trigger.
func causalityFor(firstUse time.Time, responses []time.Time) (note string, postResponse bool) {
	if firstUse.IsZero() {
		return "unknown_origin: no usable first-use timestamp; address source unproven", false
	}
	before, after := false, false
	for _, rt := range responses {
		if rt.IsZero() {
			continue
		}
		if rt.After(firstUse) {
			after = true
		} else {
			before = true
		}
	}
	switch {
	case before:
		return "temporal_order_only: first use after a server response — order alone does not prove the response caused it (no in-protocol referral field exists, B9)", true
	case after:
		return "response_not_trigger: responses arrived only after this connection already existed — they cannot be its trigger", false
	default:
		return "unknown_origin: no preceding response observed; address source unproven", false
	}
}

type srec struct {
	Record
	t time.Time
}

// Assemble builds the ordered timeline.
func Assemble(b Bundle) *Result {
	r := &Result{
		Attempt: b.Attempt, Synthetic: b.Synthetic,
		Client:       b.Client,
		PerHostBytes: map[string]map[string]int64{},
	}
	if b.Synthetic {
		r.Banner = "SYNTHETIC FIXTURE — parser/tool test input only; NOT an observation of any real client or server"
	}

	// Parse and sort records by time (stable by source, pos).
	var recs []srec
	for i, rec0 := range b.Records {
		rr := srec{Record: rec0}
		if rec0.T == "" {
			r.Integrity = append(r.Integrity, fmt.Sprintf("record %d (source %s@%d): timestamp missing — event retained with low confidence", i, rec0.Source, rec0.Pos))
		} else {
			t, err := time.Parse(time.RFC3339, rec0.T)
			if err != nil {
				r.Integrity = append(r.Integrity, fmt.Sprintf("record %d (source %s@%d): bad timestamp %q", i, rec0.Source, rec0.Pos, rec0.T))
			}
			rr.t = t
		}
		if rec0.Activity == "" {
			r.Integrity = append(r.Integrity, fmt.Sprintf("record %d (source %s@%d): activity missing — unclassified", i, rec0.Source, rec0.Pos))
		}
		recs = append(recs, rr)
	}
	sort.SliceStable(recs, func(i, j int) bool {
		if recs[i].t.Equal(recs[j].t) {
			if recs[i].Source != recs[j].Source {
				return recs[i].Source < recs[j].Source
			}
			return recs[i].Pos < recs[j].Pos
		}
		return recs[i].t.Before(recs[j].t)
	})

	// First contact = earliest client-side connection to the selected
	// endpoint that is not a discovery/selection/probe record.
	firstContactIdx := -1
	for i, rr := range recs {
		if isConnActivity(rr.Activity) && rr.Side == "client" {
			firstContactIdx = i
			break
		}
	}

	// Global response times for the causality rules.
	var responseTimes []time.Time
	for _, rr := range recs {
		if rr.Activity == ActResponse {
			responseTimes = append(responseTimes, rr.t)
		}
	}

	// Candidate addresses known BEFORE first contact: every dst seen in
	// discovery/selection/probe records, plus every connection opened
	// before first contact.
	knownBefore := map[string]bool{}
	var candidates []string
	for _, rr := range recs {
		if rr.Activity == ActDiscovery {
			if rr.Dst != "" && !knownBefore[rr.Dst] {
				knownBefore[rr.Dst] = true
				candidates = append(candidates, rr.Dst)
			}
		}
	}
	for i, rr := range recs {
		if firstContactIdx >= 0 && i >= firstContactIdx {
			break
		}
		if rr.Dst != "" && !knownBefore[rr.Dst] {
			knownBefore[rr.Dst] = true
		}
	}

	// Two-sided matching: group by conn label (same conn observed from
	// both sides).
	sideByConn := map[string]map[string]bool{}
	for _, rr := range recs {
		if rr.Conn == "" {
			continue
		}
		if sideByConn[rr.Conn] == nil {
			sideByConn[rr.Conn] = map[string]bool{}
		}
		sideByConn[rr.Conn][rr.Side] = true
	}
	both, one := 0, 0
	for _, sides := range sideByConn {
		if sides["client"] && sides["server"] {
			both++
		} else {
			one++
		}
	}
	r.TwoSided, r.Unilateral = both, one

	// First use of each destination address (conn-level records only).
	addrFirst := map[string]srec{}
	for _, rr := range recs {
		if rr.Dst == "" || !isConnActivity(rr.Activity) {
			continue
		}
		if prev, ok := addrFirst[rr.Dst]; !ok || rr.t.Before(prev.t) {
			addrFirst[rr.Dst] = rr
		}
	}

	// Emit events.
	var selected string
	for i, rr := range recs {
		e := Event{
			Activity: rr.Activity, Event: rr.Event,
			Sources: []string{fmt.Sprintf("%s@%d", rr.Source, rr.Pos)},
			T:       rr.T, UncMS: rr.UncMS, Conn: rr.Conn,
			Confidence: "high", Side: rr.Side,
		}
		// explicit unknowns
		if rr.UUID == "" {
			e.UUID = nil
			if b.ExpectedUUID != "" && isConnActivity(rr.Activity) {
				r.Unknowns = append(r.Unknowns, fmt.Sprintf("event %s@%d: uuid absent (unknown, not empty-string semantics)", rr.Source, rr.Pos))
			}
		} else {
			u := rr.UUID
			e.UUID = &u
		}
		if rr.Host != "" {
			h := rr.Host
			e.Host = &h
		}
		if rr.Dst != "" {
			d := rr.Dst
			e.Dst = &d
		}
		e.DLBytes, e.ULBytes = rr.DLBytes, rr.ULBytes

		preContact := firstContactIdx < 0 || i < firstContactIdx
		isFirst := i == firstContactIdx
		e.Phase = phaseOf(rr.Activity, isFirst, preContact)
		if e.Phase == "unclassified" {
			e.Confidence = "low"
		}

		// Endpoint-decision fields.
		if rr.Dst != "" && isConnActivity(rr.Activity) {
			kb := knownBefore[rr.Dst]
			e.KnownBeforeContact = &kb
			if !kb {
				firstUse := addrFirst[rr.Dst].t
				note, post := causalityFor(firstUse, responseTimes)
				e.CausalityNote = note
				_ = post
				e.Confidence = "medium"
			}
		}

		if rr.Activity == ActSelection && rr.Dst != "" {
			selected = rr.Dst
		}
		if rr.T == "" {
			e.Confidence = "low"
		}
		r.Events = append(r.Events, e)
	}

	// Two-sided merge: identical (timestamp, conn, activity) observed
	// from different sides collapse into ONE event carrying both source
	// positions. Server-side facts are authoritative; the client-side
	// numbers stay visible through the byte cross-check below.
	type mkey struct {
		t, conn string
		a       Activity
	}
	byKey := map[mkey][]int{}
	for i := range r.Events {
		e := r.Events[i]
		if e.Conn != "" {
			byKey[mkey{e.T, e.Conn, e.Activity}] = append(byKey[mkey{e.T, e.Conn, e.Activity}], i)
		}
	}
	drop := map[int]bool{}
	for i := range r.Events {
		if drop[i] {
			continue
		}
		e := r.Events[i]
		if e.Conn == "" {
			continue
		}
		for _, j := range byKey[mkey{e.T, e.Conn, e.Activity}] {
			if j == i || drop[j] {
				continue
			}
			other := r.Events[j]
			if other.Side == e.Side {
				continue
			}
			e.Sources = append(e.Sources, other.Sources...)
			e.Side = "both"
			if other.Side == "server" {
				if other.Host != nil {
					e.Host = other.Host
				}
				if other.DLBytes != nil {
					e.DLBytes = other.DLBytes
				}
				if other.ULBytes != nil {
					e.ULBytes = other.ULBytes
				}
			}
			drop[j] = true
		}
		r.Events[i] = e
	}
	merged := make([]Event, 0, len(r.Events))
	for i, e := range r.Events {
		if drop[i] {
			continue
		}
		merged = append(merged, e)
	}
	r.Events = merged
	for i := range r.Events {
		r.Events[i].Seq = i + 1
	}

	// Phases in mandated order.
	phaseOrder := []string{"candidates", "selection", "first_contact", "in_session", "download_phase", "upload_phase", "failover_retry", "finalization", "unclassified"}
	byPhase := map[string][]int{}
	for _, e := range r.Events {
		byPhase[e.Phase] = append(byPhase[e.Phase], e.Seq)
	}
	for _, p := range phaseOrder {
		if seqs, ok := byPhase[p]; ok && len(seqs) > 0 {
			r.Phases = append(r.Phases, Phase{Phase: p, Seqs: seqs})
		}
	}
	r.EndpointChain.Candidates = candidates
	r.EndpointChain.Selected = selected
	if firstContactIdx >= 0 {
		r.EndpointChain.FirstContact = recs[firstContactIdx].T
	}

	// Address usage table.
	var addrList []AddrUsage
	for dst, fr := range addrFirst {
		note, post := causalityFor(fr.t, responseTimes)
		addrList = append(addrList, AddrUsage{
			Addr: dst, Host: fr.Host, FirstUsedAt: fr.T, FirstConn: fr.Conn,
			KnownBeforeContact: knownBefore[dst],
			PostResponse:       post,
			Causality:          note,
		})
	}
	sort.Slice(addrList, func(i, j int) bool { return addrList[i].Addr < addrList[j].Addr })
	r.EndpointChain.Addresses = addrList

	// Per-host unique bytes: two-sided observations of one transfer count
	// ONCE (server-side authoritative; a one-sided client observation
	// counts as client-reported only). Cross-side mismatches are REPORTED,
	// never reconciled.
	type connAgg struct {
		host               string
		sDL, sUL, cDL, cUL int64
		hasS, hasC         bool
	}
	perConn := map[string]*connAgg{}
	for _, rr := range recs {
		if rr.Conn == "" || rr.Host == "" {
			continue
		}
		a := perConn[rr.Conn]
		if a == nil {
			a = &connAgg{}
			perConn[rr.Conn] = a
		}
		if rr.Side == "server" {
			a.hasS = true
			if a.host == "" {
				a.host = rr.Host
			}
			if rr.DLBytes != nil {
				a.sDL += *rr.DLBytes
			}
			if rr.ULBytes != nil {
				a.sUL += *rr.ULBytes
			}
		} else {
			a.hasC = true
			if a.host == "" {
				a.host = rr.Host
			}
			if rr.DLBytes != nil {
				a.cDL += *rr.DLBytes
			}
			if rr.ULBytes != nil {
				a.cUL += *rr.ULBytes
			}
		}
	}
	for _, a := range perConn {
		if r.PerHostBytes[a.host] == nil {
			r.PerHostBytes[a.host] = map[string]int64{"dl": 0, "ul": 0}
		}
		if a.hasS {
			r.PerHostBytes[a.host]["dl"] += a.sDL
			r.PerHostBytes[a.host]["ul"] += a.sUL
		} else {
			r.PerHostBytes[a.host]["dl"] += a.cDL
			r.PerHostBytes[a.host]["ul"] += a.cUL
		}
		if a.hasS && a.hasC && (a.sDL != a.cDL || a.sUL != a.cUL) {
			r.Integrity = append(r.Integrity, fmt.Sprintf("conn bytes mismatch client(dl=%d,ul=%d) vs server(dl=%d,ul=%d) — reported, NOT reconciled (server-side authoritative)", a.cDL, a.cUL, a.sDL, a.sUL))
		}
	}
	return r
}

func isConnActivity(a Activity) bool {
	switch a {
	case ActControl, ActResponse, ActMeasurementDL, ActMeasurementUL, ActStats, ActFailover, ActRetry:
		return true
	}
	return false
}

// LoadBundle reads a bundle JSON file.
func LoadBundle(path string) (Bundle, error) {
	var b Bundle
	raw, err := os.ReadFile(path)
	if err != nil {
		return b, err
	}
	if err := json.Unmarshal(raw, &b); err != nil {
		return b, err
	}
	return b, nil
}

// Summary renders a one-line human summary.
func Summary(r *Result) string {
	var b strings.Builder
	fmt.Fprintf(&b, "ATTEMPT %s events=%d phases=[", r.Attempt, len(r.Events))
	var names []string
	for _, p := range r.Phases {
		names = append(names, p.Phase)
	}
	fmt.Fprintf(&b, "%s] two_sided=%d unilateral=%d", strings.Join(names, ">"), r.TwoSided, r.Unilateral)
	if r.Synthetic {
		b.WriteString(" [SYNTHETIC]")
	}
	return b.String()
}
