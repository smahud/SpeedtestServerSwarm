package sessioneval

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Fixture vocabulary. Every case below is an audit counterexample R1–R11
// (audit 2026-12-16, master prompt Phase 1) reproduced as a red-then-green
// regression: under the OLD lab judges each of these was wrongly accepted
// (or silently mis-summed); Judge must reject or reconcile each one.
const (
	uuidA     = "aaaaaaaa-1111-2222-3333-444444444444"
	uuidB     = "bbbbbbbb-1111-2222-3333-444444444444"
	uuidStale = "eeeeeeee-1111-2222-3333-444444444444"
)

// tmpMetrics writes lines to a fresh metrics file and returns the path
// plus ends, where ends[i] is the byte offset just AFTER line i (the start
// offset of line i+1) — withdraw points and window offsets come from there.
func tmpMetrics(t *testing.T, lines ...string) (path string, ends []int64) {
	t.Helper()
	path = filepath.Join(t.TempDir(), "metrics.jsonl")
	var b strings.Builder
	var off int64
	for _, ln := range lines {
		b.WriteString(ln)
		b.WriteByte('\n')
		off += int64(len(ln)) + 1
		ends = append(ends, off)
	}
	if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	return path, ends
}

// evLine is a byte-carrying event in the data-plane shape
// (internal/native/netgauge.go): {"ts","event","uuid","bytes",...}.
func evLine(ev, uuid string, bytes int64) string {
	b, _ := json.Marshal(map[string]any{
		"ts": "2026-12-16T12:00:00Z", "event": ev, "uuid": uuid, "bytes": bytes,
	})
	return string(b)
}

// connOpen matches the data-plane shape: NO uuid field (mux.go).
func connOpen() string {
	return `{"ts":"2026-12-16T12:00:00Z","event":"conn_open","ip":"10.99.0.2","port":51234}`
}

// connOpenBackdated is a post-withdraw conn_open whose TIMESTAMP predates
// the withdrawal marker (V33 Phase 1: clock-skew / late-event hermetic
// case). Classification authority is the FILE OFFSET, never the wall
// clock — a skewed or backdated timestamp cannot hide a new flow.
func connOpenBackdated() string {
	return `{"ts":"2026-12-16T11:00:00Z","event":"conn_open","ip":"10.99.3.2","port":52728}`
}

func initplossNoSession() string {
	return `{"ts":"2026-12-16T12:00:00Z","event":"initploss","uuid":"","ip":"10.99.0.2","port":51234,"mode":"no-session-error"}`
}

// wi is a plain (non-withdrawn) worker input. WithdrawAfterOffset MUST be
// -1: the zero value would mean "withdrawn at offset 0".
func wi(id, file string) WorkerInput {
	return WorkerInput{ID: id, File: file, Offset: 0, WithdrawAfterOffset: -1}
}

func wiAt(id, file string, offset, withdraw int64) WorkerInput {
	return WorkerInput{ID: id, File: file, Offset: offset, WithdrawAfterOffset: withdraw}
}

func sessionByUUID(t *testing.T, res Result, uuid string) SessionResult {
	t.Helper()
	for _, s := range res.Sessions {
		if s.UUID == uuid {
			return s
		}
	}
	t.Fatalf("session %s not found among %d sessions", uuid, len(res.Sessions))
	return SessionResult{}
}

func joined(res Result) string { return strings.Join(res.Reasons, "\n") }

// R1: a zero/negative/missing client total is INVALID input, not a 100%
// match (old judge_attribution: pct() returned 100.0 for a <=0
// denominator and passed node sums against a client that reported
// nothing).
func TestR1InvalidClientTotalsNotVerified(t *testing.T) {
	cases := []struct {
		name   string
		dl, ul int64
	}{
		{"zero dl", 0, 4000002},
		{"zero ul", 4000002, 0},
		{"negative dl", -5, 4000002},
		{"negative ul", 4000002, -5},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w1, _ := tmpMetrics(t, evLine("dl_done", uuidA, 2000001), evLine("ul_done", uuidA, 2000001))
			w2, _ := tmpMetrics(t, evLine("dl_done", uuidA, 2000001), evLine("ul_done", uuidA, 2000001))
			res := Judge(Config{}, ClientInput{DLBytes: tc.dl, ULBytes: tc.ul, ExitCode: 0},
				[]WorkerInput{wi("w1", w1), wi("w2", w2)})
			if res.Verdict != VerdictNotVerified {
				t.Fatalf("verdict = %s, want NOT_VERIFIED (client dl=%d ul=%d)", res.Verdict, tc.dl, tc.ul)
			}
			if res.AttrDL == 100 || res.AttrUL == 100 {
				t.Fatalf("attribution must never claim a 100%% match: attr=%v/%v", res.AttrDL, res.AttrUL)
			}
			if !strings.Contains(joined(res), "(R1)") {
				t.Fatalf("reasons must name R1: %v", res.Reasons)
			}
		})
	}
}

// R1 positive control: exact reconciliation on valid totals passes.
func TestR1ExactReconciliationPasses(t *testing.T) {
	w1, _ := tmpMetrics(t, evLine("dl_done", uuidA, 2000001), evLine("ul_done", uuidA, 2000001))
	w2, _ := tmpMetrics(t, evLine("dl_done", uuidA, 2000001), evLine("ul_done", uuidA, 2000001))
	res := Judge(Config{}, ClientInput{ResultID: "r-1", DLBytes: 4000002, ULBytes: 4000002, ExitCode: 0},
		[]WorkerInput{wi("w1", w1), wi("w2", w2)})
	if res.Verdict != VerdictPass {
		t.Fatalf("verdict = %s, want PASS; reasons: %v", res.Verdict, res.Reasons)
	}
	if res.AttrDL != 100 || res.AttrUL != 100 {
		t.Fatalf("attribution = %v/%v, want 100/100", res.AttrDL, res.AttrUL)
	}
}

// R2: a union of one DL worker and one UL worker across directions is NOT
// a distribution (old C1 union gate: dl OR ul per worker, union>=2 → PASS).
func TestR2UnionAcrossDirectionsIsNotADistribution(t *testing.T) {
	w1, _ := tmpMetrics(t, evLine("dl_done", uuidA, 2500000))
	w2, _ := tmpMetrics(t, evLine("ul_done", uuidA, 2500000))
	res := Judge(Config{}, ClientInput{DLBytes: 2500000, ULBytes: 2500000, ExitCode: 0},
		[]WorkerInput{wi("w1", w1), wi("w2", w2)})
	if res.Verdict != VerdictFailed {
		t.Fatalf("verdict = %s, want FAILED (union is not a distribution)", res.Verdict)
	}
	j := joined(res)
	if !strings.Contains(j, "DL contributors 1 (<2): [w1]") || !strings.Contains(j, "UL contributors 1 (<2): [w2]") {
		t.Fatalf("reasons must record the per-direction shortfalls: %v", res.Reasons)
	}
}

// R3: DL-only survivors with a client-success attempt FAIL (old F1
// survivor gate never checked UL).
func TestR3DLOnlySurvivorsFail(t *testing.T) {
	w1, _ := tmpMetrics(t, evLine("dl_done", uuidA, 2500000))
	w2, _ := tmpMetrics(t, evLine("dl_done", uuidA, 2500000))
	res := Judge(Config{}, ClientInput{DLBytes: 5000000, ULBytes: 1500000, ExitCode: 0},
		[]WorkerInput{wi("w1", w1), wi("w2", w2)})
	if res.Verdict != VerdictFailed {
		t.Fatalf("verdict = %s, want FAILED (0 UL contributors)", res.Verdict)
	}
	if !strings.Contains(joined(res), "UL contributors 0 (<2): []") {
		t.Fatalf("reasons must record the UL shortfall: %v", res.Reasons)
	}
}

// R4: a mixed-UUID window is grouped per UUID; interrupted bytes are
// reconciled separately and never merged into done sums. Each session is
// judged on its own hosts (both are single-host → FAILED), and with a
// uuid filter the pinned session is judged while the other is still
// REPORTED.
func TestR4MixedUUIDWindowSessionsSeparated(t *testing.T) {
	w1, _ := tmpMetrics(t,
		evLine("dl_done", uuidA, 2000001),
		evLine("dl_interrupted", uuidA, 4000003))
	w2, _ := tmpMetrics(t, evLine("ul_done", uuidB, 3000002))
	client := ClientInput{DLBytes: 2000001, ULBytes: 3000002, ExitCode: 0}
	workers := []WorkerInput{wi("w1", w1), wi("w2", w2)}

	res := Judge(Config{}, client, workers)
	if res.Verdict != VerdictFailed {
		t.Fatalf("verdict = %s, want FAILED (each session single-host)", res.Verdict)
	}
	if len(res.Sessions) != 2 {
		t.Fatalf("sessions = %d, want 2 (A and B)", len(res.Sessions))
	}
	if res.Sessions[0].UUID != uuidB {
		t.Fatalf("sessions must be ordered by total bytes desc; got %s first", res.Sessions[0].UUID)
	}
	sa := sessionByUUID(t, res, uuidA)
	if sa.IntrBytes["w1"] != 4000003 {
		t.Fatalf("IntrBytes[w1] = %d, want 4000003 (interrupted bytes visible)", sa.IntrBytes["w1"])
	}
	if sa.PerWorker["w1"].DL != 2000001 {
		t.Fatalf("PerWorker[w1].DL = %d, want 2000001 (interrupted bytes never merged into done sums)",
			sa.PerWorker["w1"].DL)
	}
	if sa.PerWorker["w1"].Intr != 4000003 {
		t.Fatalf("PerWorker[w1].Intr = %d, want 4000003", sa.PerWorker["w1"].Intr)
	}

	// With a uuid filter: A is judged, B is still reported.
	filtered := Judge(Config{ExpectedUUID: uuidA}, client, workers)
	if filtered.Verdict != VerdictFailed {
		t.Fatalf("filtered verdict = %s, want FAILED (A: DL contributors 1, UL 0)", filtered.Verdict)
	}
	if len(filtered.Sessions) != 2 {
		t.Fatalf("filtered sessions = %d, want 2 (B still reported)", len(filtered.Sessions))
	}
}

// R4c: control events with an empty uuid (conn_open, initploss
// no-session-error, udp_loss dropped-invalid-uuid) must NOT fabricate
// ambiguity — a clean PASS must stay possible.
func TestR4cControlEventsWithEmptyUUIDDoNotFabricateAmbiguity(t *testing.T) {
	w1, _ := tmpMetrics(t,
		connOpen(),
		initplossNoSession(),
		evLine("udp_loss", "", 1400),
		evLine("udp_loss", uuidA, 600),
		evLine("dl_done", uuidA, 2000001),
		evLine("ul_done", uuidA, 2000001))
	w2, _ := tmpMetrics(t, evLine("dl_done", uuidA, 2000001), evLine("ul_done", uuidA, 2000001))
	res := Judge(Config{}, ClientInput{DLBytes: 4000002, ULBytes: 4000002, ExitCode: 0},
		[]WorkerInput{wi("w1", w1), wi("w2", w2)})
	if res.Verdict != VerdictPass {
		t.Fatalf("verdict = %s, want PASS; reasons: %v", res.Verdict, res.Reasons)
	}
	if res.Integrity.UnattributedPayload != 0 {
		t.Fatalf("UnattributedPayload = %d, want 0 (control events are not payload)", res.Integrity.UnattributedPayload)
	}
	sa := sessionByUUID(t, res, uuidA)
	if sa.PerWorker["w1"].UDPEvents != 1 || sa.PerWorker["w1"].UDPBytes != 600 {
		t.Fatalf("session-attributed udp stats = %d/%d, want 1/600 (valid-uuid udp_loss counted, never in host sets)",
			sa.PerWorker["w1"].UDPEvents, sa.PerWorker["w1"].UDPBytes)
	}
	if len(sa.DLHosts) != 2 || len(sa.ULHosts) != 2 {
		t.Fatalf("hosts = %v/%v, want 2/2", sa.DLHosts, sa.ULHosts)
	}
}

// R4d: a trailing ul_interrupted from a stale session beside the live
// one: the live session is judged, the stale session is REPORTED with
// zero done bytes, and nothing fails because of it.
func TestR4dTrailingInterruptedStaleSessionReported(t *testing.T) {
	w1, _ := tmpMetrics(t,
		evLine("dl_done", uuidA, 2000001),
		evLine("ul_done", uuidA, 2000001),
		evLine("ul_interrupted", uuidStale, 12345))
	w2, _ := tmpMetrics(t, evLine("dl_done", uuidA, 2000001), evLine("ul_done", uuidA, 2000001))
	res := Judge(Config{}, ClientInput{DLBytes: 4000002, ULBytes: 4000002, ExitCode: 0},
		[]WorkerInput{wi("w1", w1), wi("w2", w2)})
	if res.Verdict != VerdictPass {
		t.Fatalf("verdict = %s, want PASS (stale interrupted session adds no failure); reasons: %v",
			res.Verdict, res.Reasons)
	}
	if len(res.Sessions) != 2 {
		t.Fatalf("sessions = %d, want 2 (stale session reported)", len(res.Sessions))
	}
	stale := sessionByUUID(t, res, uuidStale)
	if stale.IntrBytes["w1"] != 12345 {
		t.Fatalf("stale IntrBytes[w1] = %d, want 12345", stale.IntrBytes["w1"])
	}
	if stale.PerWorker["w1"].UL != 0 || stale.PerWorker["w1"].DL != 0 {
		t.Fatalf("stale session must have zero done bytes, got %+v", stale.PerWorker["w1"])
	}
}

// R5: an absent metrics file is MISSING evidence, not a measured zero; an
// empty-but-present file IS a measured zero and is judged normally;
// AllowMissing proceeds on the remaining evidence with the absence
// recorded.
func TestR5MissingVersusEmptyFile(t *testing.T) {
	t.Run("absent file is MISSING", func(t *testing.T) {
		w1, _ := tmpMetrics(t, evLine("dl_done", uuidA, 2000001), evLine("ul_done", uuidA, 2000001))
		absent := filepath.Join(t.TempDir(), "does-not-exist.jsonl")
		res := Judge(Config{}, ClientInput{DLBytes: 4000002, ULBytes: 4000002, ExitCode: 0},
			[]WorkerInput{wi("w1", w1), wi("w2", absent)})
		if res.Verdict != VerdictMissing {
			t.Fatalf("verdict = %s, want MISSING", res.Verdict)
		}
		if len(res.Integrity.MissingFiles) != 1 || !strings.Contains(res.Integrity.MissingFiles[0], "w2") {
			t.Fatalf("MissingFiles = %v, want the absent worker entry", res.Integrity.MissingFiles)
		}
	})
	t.Run("empty file is a measured zero and is judged", func(t *testing.T) {
		empty, _ := tmpMetrics(t) // present, zero bytes
		res := Judge(Config{}, ClientInput{DLBytes: 2000001, ULBytes: 2000001, ExitCode: 0},
			[]WorkerInput{wi("w1", empty)})
		if res.Verdict != VerdictFailed {
			t.Fatalf("verdict = %s, want FAILED (measured zero judged: 0%% attribution, not MISSING/NOT_VERIFIED)",
				res.Verdict)
		}
		if res.AttrDL != 0 || res.AttrUL != 0 {
			t.Fatalf("attr = %v/%v, want 0/0", res.AttrDL, res.AttrUL)
		}
	})
	t.Run("allow-missing judges on remaining evidence", func(t *testing.T) {
		w1, _ := tmpMetrics(t, evLine("dl_done", uuidA, 2000001), evLine("ul_done", uuidA, 2000001))
		w3, _ := tmpMetrics(t, evLine("dl_done", uuidA, 2000001), evLine("ul_done", uuidA, 2000001))
		absent := filepath.Join(t.TempDir(), "does-not-exist.jsonl")
		res := Judge(Config{AllowMissing: true}, ClientInput{DLBytes: 4000002, ULBytes: 4000002, ExitCode: 0},
			[]WorkerInput{wi("w1", w1), wi("w2", absent), wi("w3", w3)})
		if res.Verdict != VerdictPass {
			t.Fatalf("verdict = %s, want PASS; reasons: %v", res.Verdict, res.Reasons)
		}
		if len(res.Integrity.MissingFiles) != 1 {
			t.Fatalf("MissingFiles = %v, want the absence recorded", res.Integrity.MissingFiles)
		}
	})
}

// R6: sessions are judged per UUID across workers — two single-host
// sessions never merge into a pass even though the worker totals look
// "distributed".
func TestR6PerSessionDistributionAcrossWorkers(t *testing.T) {
	w1, _ := tmpMetrics(t, evLine("dl_done", uuidA, 2000001), evLine("ul_done", uuidA, 2000001))
	w2, _ := tmpMetrics(t, evLine("dl_done", uuidB, 2000001), evLine("ul_done", uuidB, 2000001))
	res := Judge(Config{}, ClientInput{DLBytes: 4000002, ULBytes: 4000002, ExitCode: 0},
		[]WorkerInput{wi("w1", w1), wi("w2", w2)})
	if res.Verdict != VerdictFailed {
		t.Fatalf("verdict = %s, want FAILED (each session single-host)", res.Verdict)
	}
	for _, u := range []string{uuidA, uuidB} {
		s := sessionByUUID(t, res, u)
		if len(s.DLHosts) != 1 || len(s.ULHosts) != 1 {
			t.Fatalf("session %s hosts = %v/%v, want 1/1 (no cross-UUID merging)", u, s.DLHosts, s.ULHosts)
		}
	}
}

// R7: a payload event (dl_done) with an empty uuid beside a valid session
// is unattributed payload — NOT_VERIFIED, and its bytes are never summed.
func TestR7UnattributedPayloadBlocksJudgment(t *testing.T) {
	w1, _ := tmpMetrics(t,
		evLine("dl_done", uuidA, 2000001),
		evLine("ul_done", uuidA, 2000001),
		evLine("dl_done", "", 999999))
	w2, _ := tmpMetrics(t, evLine("dl_done", uuidA, 2000001), evLine("ul_done", uuidA, 2000001))
	res := Judge(Config{}, ClientInput{DLBytes: 4000002, ULBytes: 4000002, ExitCode: 0},
		[]WorkerInput{wi("w1", w1), wi("w2", w2)})
	if res.Verdict != VerdictNotVerified {
		t.Fatalf("verdict = %s, want NOT_VERIFIED", res.Verdict)
	}
	if res.Integrity.UnattributedPayload != 1 {
		t.Fatalf("UnattributedPayload = %d, want 1", res.Integrity.UnattributedPayload)
	}
	if got := sessionByUUID(t, res, uuidA).PerWorker["w1"].DL; got != 2000001 {
		t.Fatalf("PerWorker[w1].DL = %d, want 2000001 (unattributed bytes never summed)", got)
	}
}

// R8: parse errors (corrupted/truncated lines) and offset-beyond-EOF gaps
// are integrity violations → NOT_VERIFIED with file+offset, never silent
// zeros.
func TestR8ParseErrorsAndGapsAreNotVerified(t *testing.T) {
	t.Run("corrupted line", func(t *testing.T) {
		w1, _ := tmpMetrics(t,
			evLine("dl_done", uuidA, 2000001),
			`{"ts":"2026-12-16T","event":"dl_do`, // truncated line
			evLine("ul_done", uuidA, 2000001))
		w2, _ := tmpMetrics(t, evLine("dl_done", uuidA, 2000001), evLine("ul_done", uuidA, 2000001))
		res := Judge(Config{}, ClientInput{DLBytes: 4000002, ULBytes: 4000002, ExitCode: 0},
			[]WorkerInput{wi("w1", w1), wi("w2", w2)})
		if res.Verdict != VerdictNotVerified {
			t.Fatalf("verdict = %s, want NOT_VERIFIED", res.Verdict)
		}
		if len(res.Integrity.ParseErrors) != 1 {
			t.Fatalf("ParseErrors = %v, want 1 entry", res.Integrity.ParseErrors)
		}
		if !strings.Contains(res.Integrity.ParseErrors[0], w1) ||
			!strings.Contains(res.Integrity.ParseErrors[0], "json decode failed") {
			t.Fatalf("parse error entry must carry file+offset+reason: %s", res.Integrity.ParseErrors[0])
		}
		if !strings.Contains(joined(res), "parse errors: 1") {
			t.Fatalf("reasons must summarize the parse errors: %v", res.Reasons)
		}
	})
	t.Run("offset beyond EOF", func(t *testing.T) {
		w1, _ := tmpMetrics(t, evLine("dl_done", uuidA, 2000001), evLine("ul_done", uuidA, 2000001))
		res := Judge(Config{}, ClientInput{DLBytes: 2000001, ULBytes: 2000001, ExitCode: 0},
			[]WorkerInput{wiAt("w1", w1, 999999, -1)})
		if res.Verdict != VerdictNotVerified {
			t.Fatalf("verdict = %s, want NOT_VERIFIED", res.Verdict)
		}
		if len(res.Integrity.Gaps) != 1 || !strings.Contains(res.Integrity.Gaps[0], "beyond EOF") {
			t.Fatalf("Gaps = %v, want one beyond-EOF entry", res.Integrity.Gaps)
		}
	})
}

// R9: negative / absurd / non-integer bytes and unknown event names are
// integrity violations: the offending line is preserved in the report and
// never aggregated.
func TestR9InvalidValuesNeverAggregated(t *testing.T) {
	cases := []struct {
		name    string
		line    string
		wantSub string
	}{
		{"negative bytes", evLine("dl_done", uuidA, -1), "negative"},
		{"absurd bytes", evLine("dl_done", uuidA, 1<<54), "absurd"},
		{"non-integer bytes",
			fmt.Sprintf(`{"event":"dl_done","uuid":"%s","bytes":1.5}`, uuidA), "not an integer"},
		{"unknown event",
			fmt.Sprintf(`{"event":"teleport_done","uuid":"%s","bytes":123}`, uuidA), "teleport_done"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w1, _ := tmpMetrics(t, evLine("dl_done", uuidA, 2000001), tc.line)
			res := Judge(Config{}, ClientInput{DLBytes: 2000001, ULBytes: 2000001, ExitCode: 0},
				[]WorkerInput{wi("w1", w1)})
			if res.Verdict != VerdictNotVerified {
				t.Fatalf("verdict = %s, want NOT_VERIFIED", res.Verdict)
			}
			if len(res.Integrity.InvalidValues) != 1 {
				t.Fatalf("InvalidValues = %v, want 1 entry", res.Integrity.InvalidValues)
			}
			if !strings.Contains(res.Integrity.InvalidValues[0], tc.wantSub) {
				t.Fatalf("entry %q must contain %q (offending line preserved)", res.Integrity.InvalidValues[0], tc.wantSub)
			}
			if got := sessionByUUID(t, res, uuidA).PerWorker["w1"].DL; got != 2000001 {
				t.Fatalf("PerWorker[w1].DL = %d, want 2000001 (invalid value never aggregated)", got)
			}
			if tc.name == "unknown event" && res.Integrity.UnclassifiedEvents != 1 {
				t.Fatalf("UnclassifiedEvents = %d, want 1", res.Integrity.UnclassifiedEvents)
			}
		})
	}
}

// V27 continuation (F04): the classifyEvent vocabulary must mirror the
// data plane's FULL emit set (internal/native/metrics.go) — the F02
// serving_gate and the F04 distribution_guard are CONTROL events: their
// presence in a judged window is classified evidence, never an R9
// "unknown event" integrity violation.
func TestControlEventVocabularyIncludesGuardAndGate(t *testing.T) {
	w1, _ := tmpMetrics(t,
		connOpen(),
		evLine("dl_done", uuidA, 2000001),
		evLine("ul_done", uuidA, 2000001),
		`{"event":"serving_gate","ip":"10.99.0.2","reason":"no-lease"}`,
		fmt.Sprintf(`{"event":"distribution_guard","uuid":%q,"reason":"concentrated-dl","local_dl":4096,"peer_dl":0,"peers":2,"announced_peers":2,"connections":2}`, uuidA),
	)
	w3, _ := tmpMetrics(t, evLine("dl_done", uuidA, 2000001), evLine("ul_done", uuidA, 2000001))
	res := Judge(Config{}, ClientInput{DLBytes: 4000002, ULBytes: 4000002, ExitCode: 0},
		[]WorkerInput{wi("w1", w1), wi("w3", w3)})
	if res.Integrity.UnclassifiedEvents != 0 || len(res.Integrity.InvalidValues) != 0 {
		t.Fatalf("guard/gate events must stay classified: %+v", res.Integrity)
	}
	if res.Verdict != VerdictPass {
		t.Fatalf("verdict = %s, want PASS (control events never block judgment); reasons: %v",
			res.Verdict, res.Reasons)
	}
}

// R10: withdraw support. conn_open after the withdraw offset is a NEW
// FLOW (FAILED); done bytes after withdraw on a pre-active worker are
// DRAIN (recorded, never a failure alone); done bytes after withdraw with
// no pre-withdraw activity are a NEW FLOW (FAILED).
func TestR10WithdrawRules(t *testing.T) {
	// w1 and w3 give the session a clean 2-host both-direction baseline so
	// the ONLY failure source is the withdrawn worker's behavior.
	baseline := func(t *testing.T) (string, string, ClientInput) {
		w1, _ := tmpMetrics(t, evLine("dl_done", uuidA, 2000001), evLine("ul_done", uuidA, 2000001))
		w3, _ := tmpMetrics(t, evLine("dl_done", uuidA, 2000001), evLine("ul_done", uuidA, 2000001))
		return w1, w3, ClientInput{DLBytes: 4000002, ULBytes: 4000002, ExitCode: 0}
	}

	t.Run("conn_open after withdraw is a new flow", func(t *testing.T) {
		w1, w3, client := baseline(t)
		w2, ends := tmpMetrics(t, connOpen(), connOpen())
		res := Judge(Config{}, client, []WorkerInput{
			wi("w1", w1), wiAt("w2", w2, 0, ends[0]), wi("w3", w3)})
		if res.Verdict != VerdictFailed {
			t.Fatalf("verdict = %s, want FAILED (post-withdraw conn_open)", res.Verdict)
		}
		if got := sessionByUUID(t, res, uuidA).PostWithdrawNewFlows; got != 1 {
			t.Fatalf("PostWithdrawNewFlows = %d, want 1", got)
		}
		if !strings.Contains(joined(res), "post-withdraw NEW FLOW on w2") {
			t.Fatalf("reasons must name the new flow: %v", res.Reasons)
		}
	})

	// V33 Phase 1 (run 50393120119 forensics, mandate §2.1 item 4): an
	// unattributable post-withdraw conn_open with a BACKDATED timestamp
	// (clock skew) is still a violation — the withdraw OFFSET is the
	// classification authority, a timestamp can never hide a new flow,
	// and the event is NEVER excluded by IP/source whitelisting (the
	// real event's source was a swarm peer, 10.99.3.2, not the client).
	t.Run("backdated conn_open after withdraw stays a violation", func(t *testing.T) {
		w1, w3, client := baseline(t)
		w2, ends := tmpMetrics(t, connOpen(), connOpenBackdated())
		res := Judge(Config{}, client, []WorkerInput{
			wi("w1", w1), wiAt("w2", w2, 0, ends[0]), wi("w3", w3)})
		if res.Verdict != VerdictFailed {
			t.Fatalf("verdict = %s, want FAILED (clock skew must not hide a post-withdraw new flow)", res.Verdict)
		}
		if got := sessionByUUID(t, res, uuidA).PostWithdrawNewFlows; got != 1 {
			t.Fatalf("PostWithdrawNewFlows = %d, want 1 (the backdated event is post-offset)", got)
		}
	})

	t.Run("drain on pre-withdraw service is reported, not failed", func(t *testing.T) {
		w1, w3, client := baseline(t)
		// w2 serves the session before the withdraw, then finishes one
		// download after it: DRAIN — client totals include the drained
		// bytes, so attribution still reconciles.
		w2, ends := tmpMetrics(t,
			evLine("dl_done", uuidA, 2000001),
			evLine("ul_done", uuidA, 2000001),
			evLine("dl_done", uuidA, 500000))
		// client totals = w1+w3 pre (4000002) + w2 pre (2000001) + the
		// 500000 drained by w2 — drained bytes are real served bytes.
		client.DLBytes = 6500003
		client.ULBytes = 6000003
		res := Judge(Config{}, client, []WorkerInput{
			wi("w1", w1), wiAt("w2", w2, 0, ends[1]), wi("w3", w3)})
		if res.Verdict != VerdictPass {
			t.Fatalf("verdict = %s, want PASS (drain alone is NOT a failure); reasons: %v",
				res.Verdict, res.Reasons)
		}
		sa := sessionByUUID(t, res, uuidA)
		if sa.DrainBytes["w2"] != 500000 {
			t.Fatalf("DrainBytes[w2] = %d, want 500000", sa.DrainBytes["w2"])
		}
		if !strings.Contains(joined(res), "drained 500000") {
			t.Fatalf("reasons must report the drain: %v", res.Reasons)
		}
		// w2 still qualifies as a host in BOTH directions through its
		// PRE-withdraw service (drain bytes never qualify a host).
		if len(sa.DLHosts) != 3 || len(sa.ULHosts) != 3 {
			t.Fatalf("hosts = %v/%v, want 3/3 (pre-withdraw qualification)", sa.DLHosts, sa.ULHosts)
		}
	})

	t.Run("fresh payload after withdraw is a new flow", func(t *testing.T) {
		w1, w3, client := baseline(t)
		// w2 has NO pre-withdraw activity for the session; its single
		// dl_done is entirely post-withdraw.
		w2, _ := tmpMetrics(t, evLine("dl_done", uuidA, 2000001))
		res := Judge(Config{}, client, []WorkerInput{
			wi("w1", w1), wiAt("w2", w2, 0, 0), wi("w3", w3)})
		if res.Verdict != VerdictFailed {
			t.Fatalf("verdict = %s, want FAILED (post-withdraw fresh payload)", res.Verdict)
		}
		sa := sessionByUUID(t, res, uuidA)
		if sa.PostWithdrawNewFlows != 1 {
			t.Fatalf("PostWithdrawNewFlows = %d, want 1", sa.PostWithdrawNewFlows)
		}
		if sa.PerWorker["w2"].DL != 0 {
			t.Fatalf("PerWorker[w2].DL = %d, want 0 (new-flow bytes never aggregated)", sa.PerWorker["w2"].DL)
		}
		if !strings.Contains(joined(res), "no pre-withdraw activity") {
			t.Fatalf("reasons must name the fresh payload: %v", res.Reasons)
		}
	})
}

// R11: every session in the window is judged; a client-success attempt
// fails if ANY payload session violates the per-direction minimum, and all
// sessions are recorded with per-worker byte tables.
func TestR11EverySessionJudgedAnyViolationFails(t *testing.T) {
	w1, _ := tmpMetrics(t,
		evLine("dl_done", uuidA, 2000001),
		evLine("ul_done", uuidA, 2000001),
		evLine("dl_done", uuidB, 2000001))
	w2, _ := tmpMetrics(t, evLine("dl_done", uuidA, 2000001), evLine("ul_done", uuidA, 2000001))
	res := Judge(Config{}, ClientInput{DLBytes: 6000003, ULBytes: 4000002, ExitCode: 0},
		[]WorkerInput{wi("w1", w1), wi("w2", w2)})
	if res.Verdict != VerdictFailed {
		t.Fatalf("verdict = %s, want FAILED (session B violates the minimum)", res.Verdict)
	}
	j := joined(res)
	if !strings.Contains(j, "bbbbbbbb: DL contributors 1 (<2): [w1]") {
		t.Fatalf("reasons must record session B's violation: %v", res.Reasons)
	}
	if !strings.Contains(j, "all-sessions done sums: dl=6000003 ul=4000002 across 2 session(s)") {
		t.Fatalf("reasons must report the all-sessions sums: %v", res.Reasons)
	}
	// Per-worker byte tables exist for every session.
	for _, u := range []string{uuidA, uuidB} {
		s := sessionByUUID(t, res, u)
		if len(s.PerWorker) == 0 {
			t.Fatalf("session %s has no per-worker table", u)
		}
	}
}

// Multi-process-on-one-host: two WorkerInputs pointing at the SAME file
// with different offsets both attribute — identity is per WorkerInput.ID,
// never per file.
func TestMultiProcessSameFileIdentityPerWorkerID(t *testing.T) {
	file, ends := tmpMetrics(t,
		connOpen(),
		evLine("dl_done", uuidA, 1500000),
		evLine("ul_done", uuidA, 1500000),
		evLine("dl_done", uuidA, 1500000),
		evLine("ul_done", uuidA, 1500000))
	res := Judge(Config{}, ClientInput{DLBytes: 6000000, ULBytes: 6000000, ExitCode: 0},
		[]WorkerInput{wiAt("w1a", file, 0, -1), wiAt("w1b", file, ends[0], -1)})
	if res.Verdict != VerdictPass {
		t.Fatalf("verdict = %s, want PASS; reasons: %v", res.Verdict, res.Reasons)
	}
	sa := sessionByUUID(t, res, uuidA)
	want := []string{"w1a", "w1b"}
	if len(sa.DLHosts) != 2 || sa.DLHosts[0] != want[0] || sa.DLHosts[1] != want[1] {
		t.Fatalf("DLHosts = %v, want %v (identity per WorkerInput.ID)", sa.DLHosts, want)
	}
}

// Fail-closed client: a client that exited non-zero is judged on evidence
// and behavior — the distribution and attribution rules do not fail the
// attempt, and the exit code is recorded.
func TestFailClosedClientNotFailedOnDistribution(t *testing.T) {
	w1, _ := tmpMetrics(t, evLine("dl_done", uuidA, 2000001), evLine("ul_done", uuidA, 2000001))
	res := Judge(Config{}, ClientInput{DLBytes: 0, ULBytes: 0, ExitCode: 1},
		[]WorkerInput{wi("w1", w1)})
	if res.Verdict != VerdictPass {
		t.Fatalf("verdict = %s, want PASS (fail-closed client, single worker: no distribution rule)", res.Verdict)
	}
	if !strings.Contains(joined(res), "client exit=1") {
		t.Fatalf("reasons must record the client exit: %v", res.Reasons)
	}
}

// ExpectedUUID not present in the window: NOT_VERIFIED, R6 identity
// linkage failure.
func TestExpectedUUIDNotFound(t *testing.T) {
	w1, _ := tmpMetrics(t, evLine("dl_done", uuidA, 2000001), evLine("ul_done", uuidA, 2000001))
	w2, _ := tmpMetrics(t, evLine("dl_done", uuidA, 2000001), evLine("ul_done", uuidA, 2000001))
	res := Judge(Config{ExpectedUUID: uuidB}, ClientInput{DLBytes: 4000002, ULBytes: 4000002, ExitCode: 0},
		[]WorkerInput{wi("w1", w1), wi("w2", w2)})
	if res.Verdict != VerdictNotVerified {
		t.Fatalf("verdict = %s, want NOT_VERIFIED (expected UUID not in window)", res.Verdict)
	}
	if !strings.Contains(joined(res), "not found in window") {
		t.Fatalf("reasons must name the missing expected UUID: %v", res.Reasons)
	}
}

// NodeBytes: legacy node_bytes parity for the lab's 7-field line.
func TestNodeBytesLegacyParity(t *testing.T) {
	file, _ := tmpMetrics(t,
		connOpen(),
		evLine("dl_done", uuidA, 2000001),
		evLine("ul_done", uuidA, 3000002),
		evLine("udp_loss", "", 1400),
		evLine("dl_interrupted", uuidA, 4000003))

	stats, mixed, integ, missing := NodeBytes(file, 0, "")
	if missing || integ.Violated() {
		t.Fatalf("missing=%v integ=%v, want a clean window", missing, integ)
	}
	if stats.Conns != 1 || stats.DL != 2000001 || stats.UL != 3000002 ||
		stats.UDPEvents != 1 || stats.UDPBytes != 1400 || stats.Intr != 4000003 {
		t.Fatalf("stats = %+v, want conns=1 dl=2000001 ul=3000002 udp=1/1400 intr=4000003", stats)
	}
	if mixed {
		t.Fatalf("mixed = true, want false (one payload uuid)")
	}
}

func TestNodeBytesMixedAndFilter(t *testing.T) {
	file, _ := tmpMetrics(t,
		connOpen(),
		evLine("dl_done", uuidA, 2000001),
		evLine("ul_done", uuidA, 3000002),
		evLine("udp_loss", "", 1400),
		evLine("dl_interrupted", uuidA, 4000003),
		evLine("dl_done", uuidB, 9500000))

	// Unfiltered: both uuids counted -> mixed=1, B's bytes summed.
	stats, mixed, _, _ := NodeBytes(file, 0, "")
	if !mixed {
		t.Fatalf("mixed = false, want true (two payload uuids)")
	}
	if stats.DL != 2000001+9500000 {
		t.Fatalf("DL = %d, want %d", stats.DL, 2000001+9500000)
	}

	// Filtered to A: only A's events counted (conn_open kept — no uuid
	// field; empty-uuid udp_loss skipped, lab parity), mixed=0.
	fstats, fmixed, finteg, fmissing := NodeBytes(file, 0, uuidA)
	if fmissing || finteg.Violated() {
		t.Fatalf("missing=%v integ=%v, want clean", fmissing, finteg)
	}
	if fmixed {
		t.Fatalf("filtered mixed = true, want false")
	}
	if fstats.Conns != 1 || fstats.DL != 2000001 || fstats.UL != 3000002 ||
		fstats.UDPEvents != 0 || fstats.Intr != 4000003 {
		t.Fatalf("filtered stats = %+v, want conns=1 dl=2000001 ul=3000002 udp=0 intr=4000003", fstats)
	}
}

func TestNodeBytesUnattributedPayloadCounted(t *testing.T) {
	// Raw sums keep lab parity (empty-uuid payload bytes summed) but the
	// integrity signal is raised for the caller to surface.
	file, _ := tmpMetrics(t, evLine("dl_done", "", 777))
	stats, _, integ, missing := NodeBytes(file, 0, "")
	if missing {
		t.Fatal("missing = true, want false")
	}
	if stats.DL != 777 {
		t.Fatalf("DL = %d, want 777 (raw sums, lab parity)", stats.DL)
	}
	if integ.UnattributedPayload != 1 {
		t.Fatalf("UnattributedPayload = %d, want 1 (integrity signal)", integ.UnattributedPayload)
	}
}

func TestNodeBytesMissingAndGap(t *testing.T) {
	_, _, _, missing := NodeBytes(filepath.Join(t.TempDir(), "absent.jsonl"), 0, "")
	if !missing {
		t.Fatal("missing = false, want true for an absent file")
	}
	file, _ := tmpMetrics(t, evLine("dl_done", uuidA, 100))
	_, _, integ, _ := NodeBytes(file, 999999, "")
	if len(integ.Gaps) != 1 || !strings.Contains(integ.Gaps[0], "beyond EOF") {
		t.Fatalf("Gaps = %v, want one beyond-EOF entry", integ.Gaps)
	}
}

// V27 (run 50210912285): the official client counts REAL received bytes —
// including the trailing partial command units that close as
// dl_interrupted/ul_interrupted — and its upload total is the server-side
// {b} counter, which includes interrupted upload reads. The attribution
// numerator must therefore be done+interrupted per direction. Done-only
// sums failed real attempts at 93.3-94.6% against the 95% DL floor
// (C1 a1/a2, F1 a1); done+intr reconciled to 101.2-102.8%.
func TestAttrCountsInterruptedBytes(t *testing.T) {
	w1, _ := tmpMetrics(t,
		evLine("dl_done", uuidA, 32000000),
		evLine("ul_done", uuidA, 32000000),
		evLine("dl_interrupted", uuidA, 15000000),
		evLine("ul_interrupted", uuidA, 8000000))
	w2, _ := tmpMetrics(t,
		evLine("dl_done", uuidA, 32000000),
		evLine("ul_done", uuidA, 32000000))
	res := Judge(Config{}, ClientInput{ResultID: "r-attr", DLBytes: 79000000, ULBytes: 72000000, ExitCode: 0},
		[]WorkerInput{wi("w1", w1), wi("w2", w2)})
	if res.Verdict != VerdictPass {
		t.Fatalf("verdict = %s, want PASS; reasons: %v", res.Verdict, res.Reasons)
	}
	if res.AttrDL != 100 || res.AttrUL != 100 {
		t.Fatalf("attribution = %v/%v, want 100/100 (done+drain+interrupted)", res.AttrDL, res.AttrUL)
	}
	sa := sessionByUUID(t, res, uuidA)
	if sa.PerWorker["w1"].IntrDL != 15000000 || sa.PerWorker["w1"].IntrUL != 8000000 {
		t.Fatalf("IntrDL/IntrUL = %d/%d, want 15000000/8000000",
			sa.PerWorker["w1"].IntrDL, sa.PerWorker["w1"].IntrUL)
	}
	// done sums stay separate (R4b: interrupted never merged into done sums)
	if sa.PerWorker["w1"].DL != 32000000 || sa.PerWorker["w1"].UL != 32000000 {
		t.Fatalf("done sums = %d/%d, want 32000000/32000000",
			sa.PerWorker["w1"].DL, sa.PerWorker["w1"].UL)
	}
}
