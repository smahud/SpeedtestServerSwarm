package sessioneval

import (
	"os"
	"strings"
	"testing"
)

// openAppend opens a metrics file for appending (truncated-tail fixture).
func openAppend(path, tail string) (*os.File, error) {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, err
	}
	if _, err := f.WriteString(tail); err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}

// V26 hardening regressions (audit 2026-12-17, master prompt Phase 1 §2.2
// and §2.3). Each case is a NEW negative test beyond the R1–R11 battery:
// the pre-V26 evaluator accepted a 36-dash "uuid", split one canonical
// session across letter cases, counted two processes on one physical host
// as two hosts, and could not distinguish an absent persisted value from
// false.

// §2.2: the old uuidShapeRE `^[0-9a-fA-F-]{36}$` accepted the 36-dash
// string (and any 36-char hex run without dashes). Those are NOT session
// identities: they must be invalid values (R9) blocking the verdict, never
// aggregation keys.
func TestV26MalformedUUIDShapesRejected(t *testing.T) {
	bad := []string{
		"------------------------------------",  // 36 dashes (the exact audit counterexample)
		"aaaaaaaa111122223333444444444444",      // 32 hex, no dashes
		"aaaaaaaa-1111-2222-3333-44444444444",   // 13-char last group
		"aaaaaaaa-1111-2222-3333-4444444444",    // 11-char last group
		"aaaaaaaaa-1111-2222-3333-444444444444", // 9-char first group
		"aaaaaaaa-111-2222-3333-444444444444",   // 3-char second group
		"aaaaaaaa-1111-2222-3333-44444444444x",  // non-hex tail
	}
	for _, u := range bad {
		w1, _ := tmpMetrics(t, evLine("dl_done", u, 2000000))
		res := Judge(Config{}, ClientInput{DLBytes: 2000000, ULBytes: 1000000, ExitCode: 0},
			[]WorkerInput{wi("w1", w1)})
		if res.Verdict != VerdictNotVerified {
			t.Fatalf("uuid %q must be malformed (NOT_VERIFIED), got %s", u, res.Verdict)
		}
		if len(res.Integrity.InvalidValues) == 0 {
			t.Fatalf("uuid %q must produce an InvalidValues entry", u)
		}
	}
	// control events with a malformed uuid are equally invalid (never a
	// silent pass-through), and payload with one is ALSO unattributed.
}

// §2.2 "perbedaan huruf besar/kecil": the same UUID logged in different
// letter cases by two workers is ONE canonical session; the -expect-uuid
// pin matches case-insensitively.
func TestV26CanonicalCaseInsensitiveUUID(t *testing.T) {
	lower := "aaaaaaaa-1111-2222-3333-444444444444"
	upper := "AAAAAAAA-1111-2222-3333-444444444444"
	w1, _ := tmpMetrics(t,
		evLine("dl_done", upper, 2000000),
		evLine("ul_done", upper, 1000000),
	)
	w2, _ := tmpMetrics(t,
		evLine("dl_done", lower, 2000000),
		evLine("ul_done", lower, 1000000),
	)
	res := Judge(Config{}, ClientInput{DLBytes: 4000000, ULBytes: 2000000, ExitCode: 0},
		[]WorkerInput{wi("w1", w1), wi("w2", w2)})
	if len(res.Sessions) != 1 {
		t.Fatalf("mixed-case same UUID must aggregate into ONE session, got %d: %+v",
			len(res.Sessions), res.Sessions)
	}
	if res.Sessions[0].UUID != lower {
		t.Fatalf("session UUID must be canonical (lowercase) %s, got %s", lower, res.Sessions[0].UUID)
	}
	if len(res.Sessions[0].DLHosts) != 2 || len(res.Sessions[0].ULHosts) != 2 {
		t.Fatalf("both workers must qualify: dl=%v ul=%v", res.Sessions[0].DLHosts, res.Sessions[0].ULHosts)
	}
	if res.Verdict != VerdictPass {
		t.Fatalf("canonical merge must PASS, got %s: %s", res.Verdict, joined(res))
	}
	// the pin matches case-insensitively
	res = Judge(Config{ExpectedUUID: upper}, ClientInput{DLBytes: 4000000, ULBytes: 2000000, ExitCode: 0},
		[]WorkerInput{wi("w1", w1), wi("w2", w2)})
	if res.Verdict != VerdictPass {
		t.Fatalf("uppercase -expect-uuid must match the canonical session, got %s: %s", res.Verdict, joined(res))
	}
}

// §2.2 "dua proses pada host fisik sama" / §9 "Satu host dengan banyak
// proses tetap dihitung satu": two data-plane processes (two WorkerInputs)
// on ONE physical host (shared host= label) are ONE distribution host — a
// session served by both processes of a single machine still violates
// MinHostsPerDirection=2.
func TestV26TwoProcessesOnePhysicalHostIsOneHost(t *testing.T) {
	u := "aaaaaaaa-1111-2222-3333-444444444444"
	proc1, _ := tmpMetrics(t,
		evLine("dl_done", u, 2000000),
		evLine("ul_done", u, 1000000),
	)
	proc2, _ := tmpMetrics(t,
		evLine("dl_done", u, 2000000),
		evLine("ul_done", u, 1000000),
	)
	// two processes, both on physical host "vps0"
	w := []WorkerInput{
		{ID: "vps0-proc1", Host: "vps0", File: proc1, Offset: 0, WithdrawAfterOffset: -1},
		{ID: "vps0-proc2", Host: "vps0", File: proc2, Offset: 0, WithdrawAfterOffset: -1},
	}
	res := Judge(Config{}, ClientInput{DLBytes: 4000000, ULBytes: 2000000, ExitCode: 0}, w)
	s := sessionByUUID(t, res, u)
	if len(s.DLHosts) != 1 || len(s.ULHosts) != 1 {
		t.Fatalf("two processes on one host must qualify as ONE host: dl=%v ul=%v", s.DLHosts, s.ULHosts)
	}
	if s.DLHosts[0] != "vps0" || s.ULHosts[0] != "vps0" {
		t.Fatalf("host label must be the physical host, got %v/%v", s.DLHosts, s.ULHosts)
	}
	if res.Verdict != VerdictFailed {
		t.Fatalf("one physical host per direction must FAIL the min-hosts gate, got %s: %s", res.Verdict, joined(res))
	}
	// control: the SAME topology without host labels keeps the
	// pre-V26 one-worker-ID-one-host behavior (two hosts) and passes —
	// the label is what binds processes to a machine.
	w2 := []WorkerInput{wi("vps0-proc1", proc1), wi("vps0-proc2", proc2)}
	res2 := Judge(Config{}, ClientInput{DLBytes: 4000000, ULBytes: 2000000, ExitCode: 0}, w2)
	if res2.Verdict != VerdictPass {
		t.Fatalf("no-label control must keep pre-V26 behavior (PASS), got %s: %s", res2.Verdict, joined(res2))
	}
}

// §2.3 "persisted hilang": an ABSENT persisted value on a
// client-successful attempt is NOT false — the non-publishing property
// cannot be verified, so the verdict is NOT_VERIFIED.
func TestV26PersistedMissingBlocksClientSuccess(t *testing.T) {
	u := "aaaaaaaa-1111-2222-3333-444444444444"
	w1, _ := tmpMetrics(t, evLine("dl_done", u, 2000000), evLine("ul_done", u, 1000000))
	w2, _ := tmpMetrics(t, evLine("dl_done", u, 2000000), evLine("ul_done", u, 1000000))
	res := Judge(Config{}, ClientInput{
		DLBytes: 4000000, ULBytes: 2000000, ExitCode: 0, PersistedMissing: true,
	}, []WorkerInput{wi("w1", w1), wi("w2", w2)})
	if res.Verdict != VerdictNotVerified {
		t.Fatalf("persisted missing on exit=0 must be NOT_VERIFIED, got %s", res.Verdict)
	}
	if !strings.Contains(joined(res), "persisted value UNKNOWN") {
		t.Fatalf("the reason must name the unknown persisted value: %s", joined(res))
	}
}

// §2.3 "salah tipe": a wrong-typed persisted value is equally blocking.
func TestV26PersistedWrongTypeBlocksClientSuccess(t *testing.T) {
	u := "aaaaaaaa-1111-2222-3333-444444444444"
	w1, _ := tmpMetrics(t, evLine("dl_done", u, 2000000), evLine("ul_done", u, 1000000))
	w2, _ := tmpMetrics(t, evLine("dl_done", u, 2000000), evLine("ul_done", u, 1000000))
	res := Judge(Config{}, ClientInput{
		DLBytes: 4000000, ULBytes: 2000000, ExitCode: 0, PersistedInvalid: "yes",
	}, []WorkerInput{wi("w1", w1), wi("w2", w2)})
	if res.Verdict != VerdictNotVerified {
		t.Fatalf("persisted wrong-typed on exit=0 must be NOT_VERIFIED, got %s", res.Verdict)
	}
	if !strings.Contains(joined(res), `wrong-typed value "yes"`) {
		t.Fatalf("the reason must carry the wrong-typed value: %s", joined(res))
	}
}

// §2.3, the other side: a FAIL-CLOSED client attempt (exit != 0) with an
// absent persisted value is judged on evidence and behavior only — the
// unknown persisted flag must NOT turn a fail-closed attempt into
// NOT_VERIFIED (the client never reports a result it did not finish).
func TestV26PersistedMissingDoesNotBlockFailClosedAttempt(t *testing.T) {
	u := "aaaaaaaa-1111-2222-3333-444444444444"
	w1, _ := tmpMetrics(t, evLine("dl_done", u, 2000000), evLine("ul_done", u, 1000000))
	w2, _ := tmpMetrics(t, evLine("dl_done", u, 2000000), evLine("ul_done", u, 1000000))
	res := Judge(Config{}, ClientInput{
		DLBytes: 4000000, ULBytes: 2000000, ExitCode: 1, PersistedMissing: true,
	}, []WorkerInput{wi("w1", w1), wi("w2", w2)})
	if res.Verdict != VerdictPass {
		t.Fatalf("fail-closed attempt with unknown persisted must be judged on evidence (PASS here), got %s: %s",
			res.Verdict, joined(res))
	}
}

// §2.2 "dua klien NAT": two concurrent client sessions (two UUIDs behind
// one shared NAT) are each judged; a client-successful attempt fails when
// ANY payload session violates the per-direction minimum, even when the
// dominant session is clean.
func TestV26TwoNATClientsEachSessionJudged(t *testing.T) {
	uA := "aaaaaaaa-1111-2222-3333-444444444444"
	uB := "bbbbbbbb-1111-2222-3333-444444444444"
	// session A (dominant): clean 2-host distribution
	w1, _ := tmpMetrics(t,
		evLine("dl_done", uA, 3000000), evLine("ul_done", uA, 1500000),
		evLine("dl_done", uB, 2000000),
	)
	w2, _ := tmpMetrics(t,
		evLine("dl_done", uA, 3000000), evLine("ul_done", uA, 1500000),
	)
	// session B: DL on both workers but UL on NEITHER → UL contributors 0
	// (a second NAT'd client whose upload never spread).
	res := Judge(Config{}, ClientInput{DLBytes: 8000000, ULBytes: 3000000, ExitCode: 0},
		[]WorkerInput{wi("w1", w1), wi("w2", w2)})
	if res.Verdict != VerdictFailed {
		t.Fatalf("session B (UL contributors 0) must fail the client-successful attempt, got %s: %s",
			res.Verdict, joined(res))
	}
	if !strings.Contains(joined(res), "bbbbbbbb") || !strings.Contains(joined(res), "UL contributors 0") {
		t.Fatalf("the violation must name session B and its zero UL contributors: %s", joined(res))
	}
	// pin to session A: A is enforced, B is still REPORTED but the
	// R11 any-payload-session rule applies to the pinned judgement —
	// with the pin, only session A is enforced (R6), and A is clean.
	resPin := Judge(Config{ExpectedUUID: uA}, ClientInput{DLBytes: 6000000, ULBytes: 3000000, ExitCode: 0},
		[]WorkerInput{wi("w1", w1), wi("w2", w2)})
	if resPin.Verdict != VerdictPass {
		t.Fatalf("pinned clean session A must PASS (R6), got %s: %s", resPin.Verdict, joined(resPin))
	}
}

// §3 / Phase 1 "JSON terpotong": a truncated JSON line (no trailing
// newline / cut payload) is a parse error that blocks at NOT_VERIFIED —
// never a silently skipped line. (R8 exists for parse errors; this pins
// the specific truncated-tail shape.)
func TestV26TruncatedJSONLineBlocksJudgment(t *testing.T) {
	u := "aaaaaaaa-1111-2222-3333-444444444444"
	w1, _ := tmpMetrics(t,
		evLine("dl_done", u, 2000000),
		evLine("ul_done", u, 1000000),
	)
	// append a truncated line (no newline, invalid JSON tail)
	f, err := openAppend(w1, `{"ts":"2026-12-17T00:00:00Z","event":"dl_do`)
	if err != nil {
		t.Fatal(err)
	}
	f.Close()
	res := Judge(Config{}, ClientInput{DLBytes: 4000000, ULBytes: 2000000, ExitCode: 0},
		[]WorkerInput{wi("w1", w1), wi("w2", w1)})
	if res.Verdict != VerdictNotVerified {
		t.Fatalf("truncated JSON tail must block at NOT_VERIFIED, got %s", res.Verdict)
	}
	if len(res.Integrity.ParseErrors) == 0 {
		t.Fatal("the truncated tail must be recorded as a parse error")
	}
}
