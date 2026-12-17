package sessioneval

import (
	"strings"
	"testing"
)

// V27 hardening regressions (audit 2026-12-17, master prompt §2.2). The
// pre-V27 evaluator accepted a client-successful PUBLISHING run
// (persisted=true) as a PASS: the lab mandate is non-publishing, so a true
// value invalidates the attempt itself, and the caller's retries must halt.

// §2.2 "True harus menghentikan percobaan nonpublishing": a
// client-successful attempt with persisted=true is blocked at
// NOT_VERIFIED with an explicit PUBLISHING reason — never a PASS, even on
// a perfectly distributed, perfectly attributed window.
func TestV27PersistedTrueBlocksClientSuccess(t *testing.T) {
	w1, _ := tmpMetrics(t, evLine("dl_done", uuidA, 2000001), evLine("ul_done", uuidA, 2000001))
	w2, _ := tmpMetrics(t, evLine("dl_done", uuidA, 2000001), evLine("ul_done", uuidA, 2000001))
	res := Judge(Config{}, ClientInput{
		DLBytes: 4000002, ULBytes: 4000002, ExitCode: 0, Persisted: true,
	}, []WorkerInput{wi("w1", w1), wi("w2", w2)})
	if res.Verdict != VerdictNotVerified {
		t.Fatalf("persisted=true on exit=0 must be NOT_VERIFIED (PUBLISHING run), got %s", res.Verdict)
	}
	if !strings.Contains(joined(res), "PUBLISHING") {
		t.Fatalf("the reason must name the publishing run: %s", joined(res))
	}
	if !strings.Contains(joined(res), "retries must halt") {
		t.Fatalf("the reason must order the retry halt: %s", joined(res))
	}
}

// §2.2: an explicit false is the ONLY persisted value a non-publishing
// client-successful attempt may carry to a PASS (positive control).
func TestV27PersistedExplicitFalseStillPasses(t *testing.T) {
	w1, _ := tmpMetrics(t, evLine("dl_done", uuidA, 2000001), evLine("ul_done", uuidA, 2000001))
	w2, _ := tmpMetrics(t, evLine("dl_done", uuidA, 2000001), evLine("ul_done", uuidA, 2000001))
	res := Judge(Config{}, ClientInput{
		DLBytes: 4000002, ULBytes: 4000002, ExitCode: 0, Persisted: false,
	}, []WorkerInput{wi("w1", w1), wi("w2", w2)})
	if res.Verdict != VerdictPass {
		t.Fatalf("explicit persisted=false must still PASS a clean window, got %s: %s", res.Verdict, joined(res))
	}
}

// §2.2: a fail-closed client (exit != 0) is judged on evidence and behavior
// only — persisted=true does not turn a fail-closed attempt's verdict into
// a failure (the publishing finding itself is the lab scanner's standing
// violation; the judge's job here is evidence and behavior).
func TestV27PersistedTrueDoesNotBlockFailClosedAttempt(t *testing.T) {
	w1, _ := tmpMetrics(t, evLine("dl_done", uuidA, 2000001), evLine("ul_done", uuidA, 2000001))
	w2, _ := tmpMetrics(t, evLine("dl_done", uuidA, 2000001), evLine("ul_done", uuidA, 2000001))
	res := Judge(Config{}, ClientInput{
		DLBytes: 4000002, ULBytes: 4000002, ExitCode: 2, Persisted: true,
	}, []WorkerInput{wi("w1", w1), wi("w2", w2)})
	if res.Verdict != VerdictPass {
		t.Fatalf("fail-closed attempt with persisted=true must be judged on evidence (PASS here), got %s: %s",
			res.Verdict, joined(res))
	}
	if !strings.Contains(joined(res), "exit=2") {
		t.Fatalf("the exit code must stay recorded: %s", joined(res))
	}
}
