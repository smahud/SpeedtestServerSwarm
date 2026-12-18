// Package sessioneval is the single typed evaluator for v15-lab session
// evidence (audit 2026-12-16 R1–R11, master prompt Phase 1).
//
// ONE implementation, consumed by the lab judges through the
// cmd/sessioneval CLI, turns worker metrics JSONL windows plus the client
// report into a structured Result with a verdict:
//
//	PASS          every gate held on complete, integral evidence
//	FAILED        runtime rule violation (per-direction <min hosts on a
//	              payload session, attribution out of tolerance,
//	              post-withdraw NEW FLOW)
//	NOT_VERIFIED  evidence-integrity problem (parse errors, invalid
//	              values, gaps, unattributed payload, invalid client
//	              totals, expected session not found) — never a silent zero
//	MISSING       evidence file absent (missing evidence is NOT a measured
//	              zero) unless Config.AllowMissing
//
// Audit counterexample mapping:
//
//	R1   invalid client totals (zero/negative) => NOT_VERIFIED, never a
//	     100% match against a client that reported nothing
//	R2/R3 per-direction >= MinHostsPerDirection minimum; a union of one DL
//	     worker and one UL worker across directions is NOT a distribution
//	R4   mixed-UUID windows are grouped per UUID; interrupted bytes are
//	     reconciled separately (IntrBytes), never merged into done sums;
//	     ambiguity blocks judgment, it is never summed
//	R5   absent metrics file => MISSING; an empty-but-present file (or a
//	     window with no events after the offset) is a measured zero
//	R6   sessions are judged per UUID across workers — two single-host
//	     sessions never merge into a pass
//	R7   payload events (dl_done/ul_done) with an empty/missing uuid are
//	     unattributed payload => NOT_VERIFIED; control events with an
//	     empty uuid (conn_open, initploss/ploss no-session-error, udp_loss
//	     dropped-invalid-uuid) are classified control, allowed
//	R8   parse errors, truncated lines, offset beyond EOF => NOT_VERIFIED
//	     with file+offset, never silent zeros
//	R9   negative/non-integer/absurd bytes values and unknown event names
//	     => integrity violation; the offending line is preserved in the
//	     report and never aggregated
//	R10  withdraw support: conn_open after the withdraw offset is a NEW
//	     FLOW violation (FAILED); done bytes after withdraw on a worker
//	     that was serving the session before are DRAIN (DrainBytes,
//	     reported separately, not failed); done bytes after withdraw from
//	     a worker with NO pre-withdraw activity for the session are a NEW
//	     FLOW violation (FAILED); interrupted events post-withdraw are
//	     drain-class and stay in IntrBytes
//	R11  every session found in the window is judged and reported with
//	     per-worker byte tables; a client-success attempt fails if ANY
//	     payload session violates the minimum-hosts rule; retry semantics
//	     live in the caller (one Judge invocation = one attempt)
//
// Attribution uses the lab's existing tolerances (DL 95..110%, UL
// 90..115%) of the judged session's worker sums against the client
// totals; the sum of ALL sessions is reported so cross-session leakage
// stays visible. The per-direction numerator is done+drain+interrupted:
// the client counts real received bytes (including the trailing partial
// command units that close as dl_interrupted/ul_interrupted), and its
// upload total is the server-side {b} counter, which includes
// interrupted upload reads - comparing done-only sums against those
// totals undercounted ~5% per DL-serving host (run 50210912285: C1/F1
// red at 93.3-94.6% against a 95% floor; done+intr = 101.2-102.8%).
package sessioneval

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"regexp"
	"sort"
	"strings"
)

// Verdict is the outcome of one judge attempt.
type Verdict string

const (
	VerdictPass        Verdict = "PASS"
	VerdictFailed      Verdict = "FAILED"       // runtime rule violation (relay, <2 hosts/direction, post-withdraw new flow)
	VerdictNotVerified Verdict = "NOT_VERIFIED" // evidence integrity problem
	VerdictMissing     Verdict = "MISSING"      // evidence file absent
)

// WorkerInput identifies one worker's metrics window.
//
// NOTE the zero-value trap: WithdrawAfterOffset is a byte offset in the
// same coordinate space as Offset and -1 means "no withdrawal". The struct
// zero value 0 means "withdrawn at offset 0" (the whole window is
// post-withdraw), so callers building WorkerInput by hand MUST set
// WithdrawAfterOffset: -1 when the worker was not withdrawn. Worker IDs
// must be unique: identity is per WorkerInput.ID (two WorkerInputs may
// legitimately point at the SAME file with different offsets — a host
// running two data-plane processes — and both attribute independently).
type WorkerInput struct {
	ID                  string // worker identity (process label; unique per input)
	Host                string // OPTIONAL physical-host label; "" = same as ID (audit 2026-12-17 §2.2/§9: two processes on one physical host are ONE host)
	File                string // metrics JSONL path
	Offset              int64  // byte offset to start reading (window start)
	WithdrawAfterOffset int64  // events at/after this file offset are post-withdraw; -1 = no withdrawal
}

// hostLabel resolves the physical-host identity of a worker input.
// Identity for the >=MinHostsPerDirection minimum is per PHYSICAL host
// (operator decision #3 / §9: "Satu host dengan banyak proses tetap
// dihitung satu"): when callers do not supply a host label the worker ID
// remains the identity, preserving pre-V26 behavior for one-process-per-
// host topologies (the v15 lab).
func (w WorkerInput) hostLabel() string {
	if w.Host != "" {
		return w.Host
	}
	return w.ID
}

// ClientInput is the client-side report for one attempt.
type ClientInput struct {
	ResultID  string
	DLBytes   int64
	ULBytes   int64
	ExitCode  int
	Persisted bool
	// PersistedMissing marks a client report whose persisted value was
	// ABSENT (not False) — the wrapper's old `[ "$p" = "True" ] && echo
	// true || echo false` collapsed missing/wrong-typed into false (audit
	// 2026-12-17 §2.3). On a client-successful attempt an unknown
	// persisted value blocks the verdict at NOT_VERIFIED.
	PersistedMissing bool
	// PersistedInvalid carries a wrong-typed persisted value (e.g. the
	// string "yes", a number). Same NOT_VERIFIED rule as missing.
	PersistedInvalid string
}

// Config parameterizes Judge. Zero values fall back to the lab defaults
// (MinHostsPerDirection 2, MinBytesPerHost 1_000_000).
type Config struct {
	MinHostsPerDirection int   // default 2
	MinBytesPerHost      int64 // default 1_000_000 (the lab's payload threshold)
	AllowMissing         bool
	ExpectedUUID         string // optional: when set, the judged session must be this UUID (R6 identity linkage); every OTHER session found is still reported
}

// Integrity collects every evidence-integrity problem found while reading
// the worker windows. Any entry (except MissingFiles) blocks the verdict
// at NOT_VERIFIED: a problem is always reported with file and offset,
// never silently zeroed.
type Integrity struct {
	ParseErrors         []string // "file:offset: reason"
	UnattributedPayload int      // payload events with empty uuid (R7)
	InvalidValues       []string // negative/absurd bytes, unknown event names (R9)
	UnclassifiedEvents  int
	Gaps                []string // offset beyond EOF etc. (R8)
	MissingFiles        []string
}

// Violated reports whether this record holds an evidence-integrity problem
// (R7/R8/R9). Missing files are deliberately NOT included: absence is a
// distinct verdict (MISSING), not an integrity violation.
func (i Integrity) Violated() bool {
	return len(i.ParseErrors) > 0 || len(i.InvalidValues) > 0 || len(i.Gaps) > 0 ||
		i.UnattributedPayload > 0 || i.UnclassifiedEvents > 0
}

// SessionResult is the per-session record. ALL sessions found in the
// window are reported (R11), ordered by total done bytes.
//
// DLHosts/ULHosts list workers whose PRE-WITHDRAW done bytes for this
// session reached MinBytesPerHost; post-withdraw service on a withdrawn
// worker is drain or new-flow (R10) and never qualifies a host as a
// distribution contributor.
type SessionResult struct {
	UUID                 string
	DLHosts              []string // workers with pre-withdraw dl_done bytes >= MinBytesPerHost
	ULHosts              []string // workers with pre-withdraw ul_done bytes >= MinBytesPerHost
	PerWorker            map[string]WorkerStats
	IntrBytes            map[string]int64 // interrupted (drain-class) bytes per worker
	DrainBytes           map[string]int64 // post-withdraw done bytes on pre-withdraw connections
	PostWithdrawNewFlows int              // conn_open or fresh payload after withdraw (R10)
}

// WorkerStats is one worker's contribution to one session. Conns is always
// 0 here: conn_open carries no uuid and is worker-level, not
// session-attributable (raw conn counts are reported by the nodebytes
// subcommand). DL/UL include drain bytes (real served bytes that must
// reconcile against client totals); host qualification is pre-withdraw
// only (see SessionResult).
//
// IntrDL/IntrUL split the interrupted (drain-class) bytes by direction
// (V27, run 50210912285): the official client counts REAL received bytes —
// including the trailing partial 32 MiB command units of every connection
// that closes mid-command — so the honest attribution numerator is
// done+drain+interrupted per direction, never done-only (done-only
// undercounted ~5% per DL-serving host and failed C1/F1 attempts at
// 93.3–94.6% against a 95% floor).
type WorkerStats struct {
	Conns, DL, UL, UDPEvents, UDPBytes, Intr int64
	IntrDL, IntrUL                           int64
}

// Result is the structured verdict for one attempt. Retry semantics live
// in the caller: one Judge invocation = one attempt; write Result to a
// JSON evidence file for the audit trail.
type Result struct {
	Verdict   Verdict
	Integrity Integrity
	Sessions  []SessionResult // ALL sessions, ordered by total bytes desc
	AttrDL    float64         // attribution percentages (dominant session)
	AttrUL    float64
	Client    ClientInput
	Reasons   []string // human-readable, ordered
}

const (
	defaultMinHosts       = 2
	defaultMinBytes       = 1_000_000
	maxSaneBytes    int64 = 1 << 53

	// Lab attribution tolerances (judge_attribution parity).
	attrDLMin, attrDLMax = 95.0, 110.0
	attrULMin, attrULMax = 90.0, 115.0
)

// uuidShapeRE is the accepted session-uuid shape: "" (control) or a
// canonical 8-4-4-4-12 hexadecimal UUID (case-insensitive on the wire,
// normalized to lowercase before aggregation). Anything else — including
// the 36-dash string the pre-V26 shape `^[0-9a-fA-F-]{36}$` accepted, or
// a 36-char hex string with no dashes — is an invalid value (R9; audit
// 2026-12-17 §2.2).
var uuidShapeRE = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// canonUUID normalizes a validated UUID to its canonical (lowercase)
// form so the same session logged with different letter cases by two
// workers aggregates into ONE session, and an -expect-uuid pin matches
// case-insensitively (audit 2026-12-17 §2.2: "bandingkan UUID dalam
// bentuk kanonik").
func canonUUID(u string) string { return strings.ToLower(u) }

type eventClass int

const (
	classPayload     eventClass = iota // dl_done, ul_done
	classInterrupted                   // dl_interrupted, ul_interrupted
	classUDP                           // udp_loss (control-counting, never in host sets)
	classControl                       // conn_open, initploss, ploss, upload_stats_done, ...
)

// classifyEvent maps an event name to its class. The known vocabulary is
// the data plane's full emit set (internal/native/metrics.go): payload,
// interrupted, udp_loss and control kinds. An unknown name is reported as
// unknown (R9: integrity violation, never aggregated).
func classifyEvent(ev string) (eventClass, bool) {
	switch ev {
	case "dl_done", "ul_done":
		return classPayload, true
	case "dl_interrupted", "ul_interrupted":
		return classInterrupted, true
	case "udp_loss":
		return classUDP, true
	case "conn_open", "conn_close", "conn_refused", "http_req", "tls_handshake",
		"ws_open", "ws_frame_oversize", "initploss", "ploss", "upload_stats_done",
		"serving_gate", "distribution_guard":
		return classControl, true
	}
	return classControl, false
}

// carriesBytes reports whether an event class must carry a bytes value.
func carriesBytes(c eventClass) bool {
	return c == classPayload || c == classInterrupted || c == classUDP
}

// rawEvent is the wire shape of one metrics line. Event and UUID are
// pointers so an ABSENT field is distinguishable from an empty string (the
// lab's uuid filter keeps uuid-less events, e.g. conn_open).
type rawEvent struct {
	Event *string         `json:"event"`
	UUID  *string         `json:"uuid"`
	Bytes json.RawMessage `json:"bytes"`
}

// parseBytesField validates the bytes field of a byte-carrying event:
// present, a JSON number, an integer, 0 <= v <= 1<<53 (R9).
func parseBytesField(raw json.RawMessage) (int64, bool, string) {
	if len(raw) == 0 {
		return 0, false, "missing bytes field"
	}
	if string(raw) == "null" {
		return 0, false, "bytes is null (missing value)"
	}
	var n json.Number
	if err := json.Unmarshal(raw, &n); err != nil {
		return 0, false, fmt.Sprintf("bytes is not a JSON number: %s", truncLine(string(raw)))
	}
	if i, err := n.Int64(); err == nil {
		if i < 0 {
			return 0, false, fmt.Sprintf("negative bytes value %d", i)
		}
		if i > maxSaneBytes {
			return 0, false, fmt.Sprintf("absurd bytes value %d (> %d)", i, maxSaneBytes)
		}
		return i, true, ""
	}
	if f, err := n.Float64(); err == nil {
		if f != math.Trunc(f) {
			return 0, false, fmt.Sprintf("bytes is not an integer: %s", n.String())
		}
		return 0, false, fmt.Sprintf("bytes value out of int64 range: %s", n.String())
	}
	return 0, false, fmt.Sprintf("bytes is not a valid number: %s", n.String())
}

// truncLine bounds a preserved raw line in a report entry.
func truncLine(s string) string {
	if len(s) <= 512 {
		return s
	}
	return s[:512] + "...(truncated)"
}

func uuid8(u string) string {
	if len(u) > 8 {
		return u[:8]
	}
	return u
}

// sessionAcc accumulates one session's evidence across all workers.
type sessionAcc struct {
	uuid      string
	preDL     map[string]int64 // pre-withdraw done bytes per worker
	preUL     map[string]int64
	drainDL   map[string]int64 // post-withdraw done bytes (pre-active worker)
	drainUL   map[string]int64
	intr      map[string]int64 // interrupted bytes per worker (any withdraw phase)
	intrDL    map[string]int64 // interrupted bytes split by direction (V27 attribution)
	intrUL    map[string]int64
	udpEvents map[string]int64 // udp_loss with this session uuid
	udpBytes  map[string]int64
	newFlows  int
}

// servedBefore reports whether the worker was serving THIS session before
// the withdraw point: any pre-withdraw done or interrupted payload event
// for this uuid (an interrupted event implies a connection that
// pre-dates the interrupt).
func (s *sessionAcc) servedBefore(worker string) bool {
	return s.preDL[worker] > 0 || s.preUL[worker] > 0 || s.intr[worker] > 0
}

// doneTotal is the aggregated done payload (used for session ordering).
func (s *sessionAcc) doneTotal() int64 {
	var t int64
	for _, v := range s.preDL {
		t += v
	}
	for _, v := range s.preUL {
		t += v
	}
	return t
}

type parseStat struct {
	count    int
	firstOff int64
}

type newFlowEvent struct {
	worker string
	off    int64
	ev     string
	uuid   string
	bytes  int64
}

type drainEvent struct {
	worker string
	uuid   string
	off    int64
	bytes  int64
}

type judgeState struct {
	cfg             Config
	integ           Integrity
	sessions        map[string]*sessionAcc
	workerParse     map[string]parseStat
	workerInval     map[string]parseStat
	workerHosts     map[string]string // worker ID -> physical-host label (audit 2026-12-17 §2.2)
	connNewFlows    map[string]int    // post-withdraw conn_open per worker (no uuid: unattributable)
	connNewFirst    map[string]int64  // first offset per worker
	payloadNewFlows []newFlowEvent
	drains          []drainEvent
	missingWorkers  map[string]bool
	missing         bool
}

func (st *judgeState) session(uuid string) *sessionAcc {
	s, ok := st.sessions[uuid]
	if !ok {
		s = &sessionAcc{
			uuid:      uuid,
			preDL:     map[string]int64{},
			preUL:     map[string]int64{},
			drainDL:   map[string]int64{},
			drainUL:   map[string]int64{},
			intr:      map[string]int64{},
			intrDL:    map[string]int64{},
			intrUL:    map[string]int64{},
			udpEvents: map[string]int64{},
			udpBytes:  map[string]int64{},
		}
		st.sessions[uuid] = s
	}
	return s
}

func (st *judgeState) addParse(w WorkerInput, off int64, reason string) {
	st.integ.ParseErrors = append(st.integ.ParseErrors, fmt.Sprintf("%s:%d: %s", w.File, off, reason))
	ps := st.workerParse[w.ID]
	ps.count++
	if ps.count == 1 {
		ps.firstOff = off
	}
	st.workerParse[w.ID] = ps
}

func (st *judgeState) addInvalid(w WorkerInput, off int64, entry string) {
	st.integ.InvalidValues = append(st.integ.InvalidValues, entry)
	vs := st.workerInval[w.ID]
	vs.count++
	if vs.count == 1 {
		vs.firstOff = off
	}
	st.workerInval[w.ID] = vs
}

// readWorker reads one worker's window from Offset to EOF. Every problem
// is reported with file and byte offset; reading never aborts early.
func (st *judgeState) readWorker(w WorkerInput) {
	if st.workerHosts == nil {
		st.workerHosts = map[string]string{}
	}
	st.workerHosts[w.ID] = w.hostLabel()
	fi, err := os.Stat(w.File)
	if err != nil {
		if os.IsNotExist(err) {
			st.integ.MissingFiles = append(st.integ.MissingFiles,
				fmt.Sprintf("worker %s: %s (absent)", w.ID, w.File))
			st.missingWorkers[w.ID] = true
			if !st.cfg.AllowMissing {
				st.missing = true
			}
			return
		}
		st.integ.Gaps = append(st.integ.Gaps, fmt.Sprintf("%s:0: cannot stat file: %v", w.File, err))
		return
	}
	if w.Offset < 0 {
		st.integ.Gaps = append(st.integ.Gaps, fmt.Sprintf("%s:%d: negative start offset", w.File, w.Offset))
		return
	}
	if w.Offset > fi.Size() {
		st.integ.Gaps = append(st.integ.Gaps,
			fmt.Sprintf("%s:%d: start offset beyond EOF (file size %d)", w.File, w.Offset, fi.Size()))
		return
	}
	f, err := os.Open(w.File)
	if err != nil {
		st.integ.Gaps = append(st.integ.Gaps, fmt.Sprintf("%s:0: cannot open file: %v", w.File, err))
		return
	}
	defer f.Close()
	if _, err := f.Seek(w.Offset, io.SeekStart); err != nil {
		st.integ.Gaps = append(st.integ.Gaps, fmt.Sprintf("%s:%d: seek failed: %v", w.File, w.Offset, err))
		return
	}
	r := bufio.NewReader(f)
	off := w.Offset
	for {
		line, rerr := r.ReadBytes('\n')
		if len(line) == 0 {
			if rerr != nil {
				break
			}
			continue
		}
		lineStart := off
		off += int64(len(line))
		st.processLine(w, lineStart, strings.TrimRight(string(line), "\r\n"))
		if rerr != nil {
			break // EOF: the partial final line was processed (and flagged)
		}
	}
}

// processLine classifies and validates one metrics line. Violations are
// recorded and the line is skipped; a bad value is never aggregated.
func (st *judgeState) processLine(w WorkerInput, off int64, raw string) {
	var e rawEvent
	if err := json.Unmarshal([]byte(raw), &e); err != nil {
		st.addParse(w, off, fmt.Sprintf("json decode failed: %v; line: %s", err, truncLine(raw)))
		return
	}
	ev := ""
	if e.Event != nil {
		ev = *e.Event
	}
	class, known := classifyEvent(ev)
	if !known {
		st.addInvalid(w, off, fmt.Sprintf("%s:%d: unknown event name %q; line: %s",
			w.File, off, truncLine(ev), truncLine(raw)))
		st.integ.UnclassifiedEvents++
		return
	}
	uuid := ""
	if e.UUID != nil {
		uuid = *e.UUID
	}
	if uuid != "" && !uuidShapeRE.MatchString(uuid) {
		st.addInvalid(w, off, fmt.Sprintf("%s:%d: malformed uuid %q (event %s); line: %s",
			w.File, off, truncLine(uuid), ev, truncLine(raw)))
		if class == classPayload {
			st.integ.UnattributedPayload++
		}
		return
	}
	uuid = canonUUID(uuid) // canonical form: one session regardless of letter case
	if class == classPayload && uuid == "" {
		// R7: payload without session identity can never be attributed —
		// block judgment; do not sum the bytes anywhere.
		st.integ.UnattributedPayload++
		return
	}
	var bytes int64
	if carriesBytes(class) {
		v, ok, reason := parseBytesField(e.Bytes)
		if !ok {
			st.addInvalid(w, off, fmt.Sprintf("%s:%d: %s (event %s); line: %s",
				w.File, off, reason, ev, truncLine(raw)))
			return
		}
		bytes = v
	}
	st.aggregate(w, off, class, ev, uuid, bytes)
}

// aggregate folds one valid event into the session tables. Post-withdraw
// events on a withdrawn worker follow the R10 rules.
func (st *judgeState) aggregate(w WorkerInput, off int64, class eventClass, ev, uuid string, bytes int64) {
	post := w.WithdrawAfterOffset >= 0 && off >= w.WithdrawAfterOffset
	switch class {
	case classControl:
		// conn_open carries no uuid: worker-level control. Post-withdraw a
		// NEW connection on a withdrawn worker is a new-flow violation.
		if ev == "conn_open" && post {
			st.connNewFlows[w.ID]++
			if _, seen := st.connNewFirst[w.ID]; !seen {
				st.connNewFirst[w.ID] = off
			}
		}
		return
	case classPayload:
		s := st.session(uuid)
		if post {
			if s.servedBefore(w.ID) {
				// DRAIN: the worker was serving this session before the
				// withdrawal; reported separately, never a failure by
				// itself, never silently dropped.
				if ev == "dl_done" {
					s.drainDL[w.ID] += bytes
				} else {
					s.drainUL[w.ID] += bytes
				}
				st.drains = append(st.drains, drainEvent{worker: w.ID, uuid: uuid, off: off, bytes: bytes})
			} else {
				// NEW FLOW: fresh payload on a withdrawn worker with no
				// pre-withdraw activity for this session.
				s.newFlows++
				st.payloadNewFlows = append(st.payloadNewFlows,
					newFlowEvent{worker: w.ID, off: off, ev: ev, uuid: uuid, bytes: bytes})
			}
			return
		}
		if ev == "dl_done" {
			s.preDL[w.ID] += bytes
		} else {
			s.preUL[w.ID] += bytes
		}
	case classInterrupted:
		s := st.session(uuid)
		s.intr[w.ID] += bytes
		if ev == "dl_interrupted" {
			s.intrDL[w.ID] += bytes
		} else {
			s.intrUL[w.ID] += bytes
		}
	case classUDP:
		if uuid == "" {
			// no-session udp_loss (dropped-invalid-uuid): control, allowed,
			// not session-attributable (R4c).
			return
		}
		s := st.session(uuid)
		s.udpEvents[w.ID]++
		s.udpBytes[w.ID] += bytes
	}
}

func (st *judgeState) buildSessionResult(s *sessionAcc) SessionResult {
	sr := SessionResult{
		UUID:       s.uuid,
		PerWorker:  map[string]WorkerStats{},
		IntrBytes:  map[string]int64{},
		DrainBytes: map[string]int64{},
	}
	workers := map[string]bool{}
	for _, m := range []map[string]int64{s.preDL, s.preUL, s.drainDL, s.drainUL, s.intr, s.udpEvents, s.udpBytes} {
		for wk := range m {
			workers[wk] = true
		}
	}
	// Host sets are per PHYSICAL host label (audit 2026-12-17 §2.2/§9):
	// two data-plane processes on one machine (two WorkerInputs sharing a
	// host= label) qualify as ONE host for MinHostsPerDirection. Without a
	// host= label the worker ID is the host (pre-V26 behavior).
	dlHosts := map[string]bool{}
	ulHosts := map[string]bool{}
	for wk := range workers {
		sr.PerWorker[wk] = WorkerStats{
			DL:        s.preDL[wk] + s.drainDL[wk],
			UL:        s.preUL[wk] + s.drainUL[wk],
			Intr:      s.intr[wk],
			IntrDL:    s.intrDL[wk],
			IntrUL:    s.intrUL[wk],
			UDPEvents: s.udpEvents[wk],
			UDPBytes:  s.udpBytes[wk],
		}
		// Host qualification is PRE-WITHDRAW only: post-withdraw service
		// on a withdrawn worker is drain/new-flow (R10), never a
		// distribution contribution.
		if s.preDL[wk] >= st.cfg.MinBytesPerHost {
			dlHosts[st.workerHosts[wk]] = true
		}
		if s.preUL[wk] >= st.cfg.MinBytesPerHost {
			ulHosts[st.workerHosts[wk]] = true
		}
		if s.intr[wk] > 0 {
			sr.IntrBytes[wk] = s.intr[wk]
		}
		if d := s.drainDL[wk] + s.drainUL[wk]; d > 0 {
			sr.DrainBytes[wk] = d
		}
	}
	for h := range dlHosts {
		sr.DLHosts = append(sr.DLHosts, h)
	}
	for h := range ulHosts {
		sr.ULHosts = append(sr.ULHosts, h)
	}
	sort.Strings(sr.DLHosts)
	sort.Strings(sr.ULHosts)
	sr.PostWithdrawNewFlows = s.newFlows
	return sr
}

func sessionDoneBytes(s *SessionResult) int64 {
	var t int64
	for _, w := range s.PerWorker {
		t += w.DL + w.UL
	}
	return t
}

// Judge evaluates one client attempt against the workers' metrics windows
// and returns the full structured result. It never returns an error:
// every problem (missing file, parse error, gap, invalid value) is
// carried in Result.Integrity and the verdict.
func Judge(cfg Config, client ClientInput, workers []WorkerInput) Result {
	if cfg.MinHostsPerDirection <= 0 {
		cfg.MinHostsPerDirection = defaultMinHosts
	}
	if cfg.MinBytesPerHost <= 0 {
		cfg.MinBytesPerHost = defaultMinBytes
	}
	// Canonical (lowercase) expected UUID: the pin matches the session
	// regardless of letter case (audit 2026-12-17 §2.2).
	cfg.ExpectedUUID = canonUUID(strings.TrimSpace(cfg.ExpectedUUID))

	st := &judgeState{
		cfg:            cfg,
		sessions:       map[string]*sessionAcc{},
		workerParse:    map[string]parseStat{},
		workerInval:    map[string]parseStat{},
		connNewFlows:   map[string]int{},
		connNewFirst:   map[string]int64{},
		missingWorkers: map[string]bool{},
	}
	for _, w := range workers {
		st.readWorker(w)
	}

	// Sessions ordered by total done bytes desc (uuid asc for determinism).
	uuids := make([]string, 0, len(st.sessions))
	for u := range st.sessions {
		uuids = append(uuids, u)
	}
	sort.Slice(uuids, func(i, j int) bool {
		a, b := st.sessions[uuids[i]], st.sessions[uuids[j]]
		ta, tb := a.doneTotal(), b.doneTotal()
		if ta != tb {
			return ta > tb
		}
		return uuids[i] < uuids[j]
	})
	sessions := make([]SessionResult, 0, len(uuids))
	for _, u := range uuids {
		sessions = append(sessions, st.buildSessionResult(st.sessions[u]))
	}

	res := Result{Verdict: VerdictPass, Integrity: st.integ, Sessions: sessions, Client: client}

	// R6: the pinned session must exist WITH payload in this window.
	expectedFound := true
	if cfg.ExpectedUUID != "" {
		expectedFound = false
		for i := range sessions {
			if sessions[i].UUID == cfg.ExpectedUUID && sessionDoneBytes(&sessions[i]) > 0 {
				expectedFound = true
				break
			}
		}
	}

	// The attribution subject: the pinned session when ExpectedUUID is
	// set, otherwise the dominant session (max dl+ul done bytes).
	subjectIdx := -1
	if cfg.ExpectedUUID != "" && expectedFound {
		for i := range sessions {
			if sessions[i].UUID == cfg.ExpectedUUID {
				subjectIdx = i
				break
			}
		}
	} else if cfg.ExpectedUUID == "" && len(sessions) > 0 {
		subjectIdx = 0
	}

	// Post-withdraw conn_open events are unattributable (no uuid): their
	// count is recorded on the attribution subject and always reported in
	// Reasons with worker and offset.
	if subjectIdx >= 0 {
		for _, n := range st.connNewFlows {
			sessions[subjectIdx].PostWithdrawNewFlows += n
		}
	}
	newFlowTotal := 0
	for i := range sessions {
		newFlowTotal += sessions[i].PostWithdrawNewFlows
	}

	// Client-success rules (R1/R2/R3/R6/R11 + attribution). A fail-closed
	// client (ExitCode != 0) is judged on evidence and behavior: the
	// distribution and attribution rules do not fail its attempt.
	var (
		r1Invalid              bool
		distributionViolations []string
		attrOut                bool
		sumDL, sumUL           int64
	)
	if client.ExitCode == 0 {
		if client.DLBytes <= 0 || client.ULBytes <= 0 {
			r1Invalid = true
		} else {
			for i := range sessions {
				s := &sessions[i]
				if sessionDoneBytes(s) <= 0 {
					continue // no payload: never a distribution subject (R4d)
				}
				if cfg.ExpectedUUID != "" && s.UUID != cfg.ExpectedUUID {
					continue // R6: with a pinned UUID only that session is enforced
				}
				if len(s.DLHosts) < cfg.MinHostsPerDirection {
					distributionViolations = append(distributionViolations, fmt.Sprintf(
						"session %s: DL contributors %d (<%d): %v",
						uuid8(s.UUID), len(s.DLHosts), cfg.MinHostsPerDirection, s.DLHosts))
				}
				if len(s.ULHosts) < cfg.MinHostsPerDirection {
					distributionViolations = append(distributionViolations, fmt.Sprintf(
						"session %s: UL contributors %d (<%d): %v",
						uuid8(s.UUID), len(s.ULHosts), cfg.MinHostsPerDirection, s.ULHosts))
				}
			}
			if subjectIdx >= 0 {
				// V27 (run 50210912285): the client counts REAL
				// received bytes - including the trailing partial
				// command units of every connection that closes
				// mid-command (dl_interrupted) - and its upload
				// total is the server-side {b} counter, which
				// counts every read byte including interrupted
				// uploads. The honest numerator is
				// done+drain+interrupted per direction; done-only
				// undercounted ~5% per DL-serving host (C1/F1
				// red at 93.3-94.6% vs a 95% floor).
				for _, wk := range sessions[subjectIdx].PerWorker {
					sumDL += wk.DL + wk.IntrDL
					sumUL += wk.UL + wk.IntrUL
				}
			}
			res.AttrDL = 100 * float64(sumDL) / float64(client.DLBytes)
			res.AttrUL = 100 * float64(sumUL) / float64(client.ULBytes)
			attrOut = res.AttrDL < attrDLMin || res.AttrDL > attrDLMax ||
				res.AttrUL < attrULMin || res.AttrUL > attrULMax
		}
	}

	// Audit 2026-12-17 §2.3: an unknown persisted value (absent from the
	// client report, or wrong-typed) on a client-successful attempt blocks
	// the verdict — the wrapper may no longer collapse missing into false.
	persistedUnknown := client.ExitCode == 0 && (client.PersistedMissing || client.PersistedInvalid != "")
	// V27 (audit 2026-12-17 §2.2): a client-successful PUBLISHING run
	// (persisted=true) can never be a non-publishing PASS — the attempt
	// itself is invalid and the caller's retries must halt.
	persistedPublished := client.ExitCode == 0 && client.Persisted

	// Verdict precedence: MISSING > NOT_VERIFIED > FAILED > PASS.
	switch {
	case st.missing && !cfg.AllowMissing:
		res.Verdict = VerdictMissing
	case st.integ.Violated() || !expectedFound || r1Invalid || persistedUnknown || persistedPublished:
		res.Verdict = VerdictNotVerified
	default:
		res.Verdict = VerdictPass
		if len(distributionViolations) > 0 || attrOut {
			res.Verdict = VerdictFailed
		}
		if newFlowTotal > 0 {
			// R10 NEW FLOW is a fabric violation regardless of client exit.
			res.Verdict = VerdictFailed
		}
	}

	res.Reasons = st.reasons(cfg, client, sessions, workers, expectedFound, r1Invalid,
		distributionViolations, sumDL, sumUL, attrOut)
	return res
}

// reasons builds the ordered, self-sufficient human-readable report.
func (st *judgeState) reasons(cfg Config, client ClientInput, sessions []SessionResult,
	workers []WorkerInput, expectedFound, r1Invalid bool, distributionViolations []string,
	sumDL, sumUL int64, attrOut bool) []string {

	var rs []string
	add := func(format string, args ...any) { rs = append(rs, fmt.Sprintf(format, args...)) }

	// 1. Missing evidence (R5).
	for _, w := range workers {
		if !st.missingWorkers[w.ID] {
			continue
		}
		if cfg.AllowMissing {
			add("worker %s metrics file absent: %s (allow-missing: judged on remaining evidence, never a zero)", w.ID, w.File)
		} else {
			add("worker %s metrics file absent: %s (missing evidence is not a measured zero) (R5)", w.ID, w.File)
		}
	}
	// 2/3. Parse errors and invalid values, per worker (R8/R9).
	for _, w := range workers {
		if ps := st.workerParse[w.ID]; ps.count > 0 {
			add("worker %s metrics parse errors: %d (first at offset %d)", w.ID, ps.count, ps.firstOff)
		}
		if vs := st.workerInval[w.ID]; vs.count > 0 {
			add("worker %s invalid event values: %d (first at offset %d)", w.ID, vs.count, vs.firstOff)
		}
	}
	// 4. Gaps (R8).
	for _, g := range st.integ.Gaps {
		add("evidence gap: %s", g)
	}
	// 5. Unattributed payload (R7).
	if st.integ.UnattributedPayload > 0 {
		add("unattributed payload events: %d (dl_done/ul_done with empty uuid) - judgment blocked (R7)",
			st.integ.UnattributedPayload)
	}
	// 6. Unclassified events (R9).
	if st.integ.UnclassifiedEvents > 0 {
		add("unclassified events: %d (unknown event names, never aggregated) (R9)", st.integ.UnclassifiedEvents)
	}
	// 7. Expected-uuid linkage (R6).
	if cfg.ExpectedUUID != "" {
		if expectedFound {
			add("expected session %s found: distribution enforced on this session only, all other sessions reported (R6)", uuid8(cfg.ExpectedUUID))
		} else {
			add("expected session UUID %s not found in window (R6)", cfg.ExpectedUUID)
		}
	}
	// 8. Client report.
	if client.ExitCode == 0 {
		add("client exit=0 result=%s persisted=%t", client.ResultID, client.Persisted)
	} else {
		add("client exit=%d (fail-closed): distribution and attribution not enforced; judged on evidence and behavior (exit recorded)", client.ExitCode)
	}
	// 8b. Persisted value unknown (audit 2026-12-17 §2.3).
	if client.ExitCode == 0 && (client.PersistedMissing || client.PersistedInvalid != "") {
		why := "absent from the client report"
		if client.PersistedInvalid != "" {
			why = fmt.Sprintf("wrong-typed value %q", client.PersistedInvalid)
		}
		add("client persisted value UNKNOWN (%s): non-publishing cannot be verified — verdict blocked at NOT_VERIFIED", why)
	}
	// 8c. Persisted TRUE — a publishing run (V27, audit 2026-12-17 §2.2):
	// explicit true is NOT unknown, it is a PUBLISHING attempt; a
	// non-publishing lab attempt is invalid and retries must halt.
	if client.ExitCode == 0 && client.Persisted && !client.PersistedMissing && client.PersistedInvalid == "" {
		add("client persisted=true: PUBLISHING run — the non-publishing attempt is invalid, verdict blocked at NOT_VERIFIED and retries must halt (V27 §2.2)")
	}
	// 9. R1 invalid client totals.
	if r1Invalid {
		add("client-reported total invalid (dl=%d, ul=%d): cannot reconcile, never a 100%% match (R1)", client.DLBytes, client.ULBytes)
	}
	// 10. Distribution violations (R2/R3/R6/R11).
	rs = append(rs, distributionViolations...)
	// 11. Attribution (pinned or dominant session vs client totals).
	if client.ExitCode == 0 && !r1Invalid {
		who := "none"
		idx := -1
		if cfg.ExpectedUUID != "" && expectedFound {
			for i := range sessions {
				if sessions[i].UUID == cfg.ExpectedUUID {
					idx = i
					break
				}
			}
		} else if len(sessions) > 0 {
			idx = 0
		}
		if idx >= 0 {
			who = uuid8(sessions[idx].UUID)
		}
		status := "within tolerance"
		if attrOut {
			status = "OUT of tolerance"
		}
		add("attribution session %s: node DL %d vs client %d = %.1f%% (tolerance %.0f..%.0f%%); node UL %d vs client %d = %.1f%% (tolerance %.0f..%.0f%%) - %s",
			who, sumDL, client.DLBytes, 100*float64(sumDL)/float64(client.DLBytes), attrDLMin, attrDLMax,
			sumUL, client.ULBytes, 100*float64(sumUL)/float64(client.ULBytes), attrULMin, attrULMax, status)
	}
	// 12. All-sessions sums (cross-session leakage visible).
	if len(sessions) > 0 {
		var allDL, allUL int64
		for i := range sessions {
			for _, wk := range sessions[i].PerWorker {
				allDL += wk.DL
				allUL += wk.UL
			}
		}
		add("all-sessions done sums: dl=%d ul=%d across %d session(s) (cross-session leakage check)", allDL, allUL, len(sessions))
	}
	// 13. Drains (R10): reported separately, not a failure.
	type drainAgg struct {
		bytes    int64
		firstOff int64
	}
	drains := map[string]*drainAgg{}
	order := []string{}
	for _, d := range st.drains {
		k := d.worker + "\x00" + d.uuid
		a := drains[k]
		if a == nil {
			a = &drainAgg{firstOff: d.off}
			order = append(order, k)
		}
		a.bytes += d.bytes
		drains[k] = a
	}
	for _, k := range order {
		a := drains[k]
		parts := strings.SplitN(k, "\x00", 2)
		add("worker %s drained %d done bytes for session %s after withdraw (first at offset %d) (R10 drain: reported separately, not a failure)",
			parts[0], a.bytes, uuid8(parts[1]), a.firstOff)
	}
	// 14. Post-withdraw NEW FLOWs (R10): conn_open first, then payload.
	for worker, n := range st.connNewFlows {
		add("post-withdraw NEW FLOW on %s after offset %d: conn_open x%d (R10)", worker, st.connNewFirst[worker], n)
	}
	for _, nf := range st.payloadNewFlows {
		add("post-withdraw NEW FLOW on %s after offset %d: %s for session %s (%d bytes, no pre-withdraw activity on that worker) (R10)",
			nf.worker, nf.off, nf.ev, uuid8(nf.uuid), nf.bytes)
	}
	return rs
}

// NodeBytes computes the legacy node_bytes sums for ONE metrics file
// window: "conns dl ul udp_events udp_bytes intr mixed" (space-separated
// integers). It reports raw sums and does NOT judge (bytes below the
// distribution threshold are still summed; see Judge for the verdict).
//
// Semantics match the lab's node_bytes exactly:
//   - conns counts conn_open events; dl/ul sum dl_done/ul_done bytes;
//     udp_events/udp_bytes count udp_loss; intr sums dl_interrupted and
//     ul_interrupted bytes (reconciled separately, never merged into dl/ul)
//   - mixed is 1 when the counted window's dl_done/ul_done events span
//     more than one NON-EMPTY uuid (only completed payload events with a
//     uuid define session identity — control events and empty-uuid
//     interrupted events do not)
//   - uuidFilter, when non-empty, keeps only events of that session (an
//     event whose uuid FIELD is present and different is skipped;
//     uuid-less events such as conn_open are kept — lab parity)
//   - an absent file is reported via missing=true (absent evidence is NOT
//     a measured zero), never as zero sums
//
// Integrity violations encountered in the window (parse errors, invalid
// values, unattributed payload, gaps) are returned in integ — the legacy
// python silently summed or ignored such lines; this implementation
// records them and never aggregates an invalid value, so the caller can
// surface an integrity signal (CLI exit code 5).
func NodeBytes(file string, offset int64, uuidFilter string) (stats WorkerStats, mixed bool, integ Integrity, missing bool) {
	fi, err := os.Stat(file)
	if err != nil {
		if os.IsNotExist(err) {
			return WorkerStats{}, false, Integrity{MissingFiles: []string{fmt.Sprintf("%s (absent)", file)}}, true
		}
		return WorkerStats{}, false, Integrity{Gaps: []string{fmt.Sprintf("%s:0: cannot stat file: %v", file, err)}}, false
	}
	if offset < 0 {
		return WorkerStats{}, false, Integrity{Gaps: []string{fmt.Sprintf("%s:%d: negative start offset", file, offset)}}, false
	}
	if offset > fi.Size() {
		return WorkerStats{}, false, Integrity{Gaps: []string{fmt.Sprintf("%s:%d: start offset beyond EOF (file size %d)", file, offset, fi.Size())}}, false
	}
	f, err := os.Open(file)
	if err != nil {
		return WorkerStats{}, false, Integrity{Gaps: []string{fmt.Sprintf("%s:0: cannot open file: %v", file, err)}}, false
	}
	defer f.Close()
	if _, err := f.Seek(offset, io.SeekStart); err != nil {
		return WorkerStats{}, false, Integrity{Gaps: []string{fmt.Sprintf("%s:%d: seek failed: %v", file, offset, err)}}, false
	}

	uuids := map[string]bool{}
	r := bufio.NewReader(f)
	off := offset
	for {
		line, rerr := r.ReadBytes('\n')
		if len(line) == 0 {
			if rerr != nil {
				break
			}
			continue
		}
		lineStart := off
		off += int64(len(line))
		raw := strings.TrimRight(string(line), "\r\n")

		var e rawEvent
		if err := json.Unmarshal([]byte(raw), &e); err != nil {
			integ.ParseErrors = append(integ.ParseErrors, fmt.Sprintf("%s:%d: json decode failed: %v; line: %s",
				file, lineStart, err, truncLine(raw)))
			continue
		}
		ev := ""
		if e.Event != nil {
			ev = *e.Event
		}
		class, known := classifyEvent(ev)
		if !known {
			integ.InvalidValues = append(integ.InvalidValues, fmt.Sprintf("%s:%d: unknown event name %q; line: %s",
				file, lineStart, truncLine(ev), truncLine(raw)))
			integ.UnclassifiedEvents++
			continue
		}
		uuid := ""
		if e.UUID != nil {
			uuid = *e.UUID
		}
		if uuid != "" && !uuidShapeRE.MatchString(uuid) {
			integ.InvalidValues = append(integ.InvalidValues, fmt.Sprintf("%s:%d: malformed uuid %q (event %s); line: %s",
				file, lineStart, truncLine(uuid), ev, truncLine(raw)))
			if class == classPayload {
				integ.UnattributedPayload++
			}
			continue
		}
		if class == classPayload && uuid == "" {
			// Encountered in the window regardless of the filter (R7 signal).
			integ.UnattributedPayload++
		}
		var bytes int64
		if carriesBytes(class) {
			v, ok, reason := parseBytesField(e.Bytes)
			if !ok {
				integ.InvalidValues = append(integ.InvalidValues, fmt.Sprintf("%s:%d: %s (event %s); line: %s",
					file, lineStart, reason, ev, truncLine(raw)))
				continue
			}
			bytes = v
		}
		// Lab filter parity: skip an event whose uuid field is present and
		// different; uuid-less events (conn_open) are kept.
		if uuidFilter != "" && e.UUID != nil && uuid != uuidFilter {
			continue
		}
		switch class {
		case classPayload:
			if ev == "dl_done" {
				stats.DL += bytes
			} else {
				stats.UL += bytes
			}
			if uuid != "" {
				uuids[uuid] = true
			}
		case classInterrupted:
			stats.Intr += bytes
		case classUDP:
			stats.UDPEvents++
			stats.UDPBytes += bytes
		case classControl:
			if ev == "conn_open" {
				stats.Conns++
			}
		}
	}
	return stats, len(uuids) > 1, integ, false
}
