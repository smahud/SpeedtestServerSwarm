package main

import (
	"bytes"
	"strings"
	"testing"
)

// V27 CLI strictness regressions (audit 2026-12-17, master prompt §2.2):
// the judge CLI had zero-value defaults on MANDATORY fields — an unsupplied
// -client-exit became "client success", and an unsupplied persisted value
// became "false" (verified non-publishing). Both are now usage/verdict
// blockers; every non-publishing attempt must carry an explicit false.

func TestV27JudgeRequiresClientExit(t *testing.T) {
	w1 := fixture(t, evLine("dl_done", uuidA, 2000001), evLine("ul_done", uuidA, 2000001))
	var out, errb bytes.Buffer
	code := run([]string{"judge",
		"-worker", "id=w1,file=" + w1,
		"-client-dl", "2000001", "-client-ul", "2000001",
		// NO -client-exit: a mandatory field with no zero default
	}, &out, &errb)
	if code != 3 {
		t.Fatalf("judge without -client-exit: code = %d, want 3 (usage error)", code)
	}
	if !strings.Contains(errb.String(), "-client-exit") {
		t.Fatalf("stderr must name the mandatory flag: %s", errb.String())
	}
}

func TestV27JudgePersistedExplicitRequired(t *testing.T) {
	w1 := fixture(t, evLine("dl_done", uuidA, 2000001), evLine("ul_done", uuidA, 2000001))
	w2 := fixture(t, evLine("dl_done", uuidA, 2000001), evLine("ul_done", uuidA, 2000001))
	var out, errb bytes.Buffer
	code := run([]string{"judge",
		"-worker", "id=w1,file=" + w1, "-worker", "id=w2,file=" + w2,
		"-client-dl", "4000002", "-client-ul", "4000002", "-client-exit", "0",
		// NO persisted flag: the value is UNKNOWN, never false
	}, &out, &errb)
	if code != 2 {
		t.Fatalf("judge without a persisted value: code = %d, want 2 (NOT_VERIFIED)", code)
	}
	if !strings.Contains(out.String(), "persisted value UNKNOWN") {
		t.Fatalf("summary must carry the unknown persisted reason: %s", out.String())
	}
}

func TestV27JudgePersistedTrueIsPublishing(t *testing.T) {
	w1 := fixture(t, evLine("dl_done", uuidA, 2000001), evLine("ul_done", uuidA, 2000001))
	w2 := fixture(t, evLine("dl_done", uuidA, 2000001), evLine("ul_done", uuidA, 2000001))
	var out, errb bytes.Buffer
	code := run([]string{"judge",
		"-worker", "id=w1,file=" + w1, "-worker", "id=w2,file=" + w2,
		"-client-dl", "4000002", "-client-ul", "4000002", "-client-exit", "0",
		"-client-persisted-raw", "true",
	}, &out, &errb)
	if code != 2 {
		t.Fatalf("judge with persisted=true: code = %d, want 2 (NOT_VERIFIED — PUBLISHING run)", code)
	}
	if !strings.Contains(out.String(), "PUBLISHING") {
		t.Fatalf("summary must name the publishing run: %s", out.String())
	}
}

func TestV27JudgePersistedRawWrongTypeBlocks(t *testing.T) {
	w1 := fixture(t, evLine("dl_done", uuidA, 2000001), evLine("ul_done", uuidA, 2000001))
	w2 := fixture(t, evLine("dl_done", uuidA, 2000001), evLine("ul_done", uuidA, 2000001))
	var out, errb bytes.Buffer
	// the shell wrapper forwards the STRING "False" (from a wrong-typed
	// client report) as invalid:str — never as false
	code := run([]string{"judge",
		"-worker", "id=w1,file=" + w1, "-worker", "id=w2,file=" + w2,
		"-client-dl", "4000002", "-client-ul", "4000002", "-client-exit", "0",
		"-client-persisted-raw", "invalid:str",
	}, &out, &errb)
	if code != 2 {
		t.Fatalf("judge with a wrong-typed persisted value: code = %d, want 2 (NOT_VERIFIED)", code)
	}
	if !strings.Contains(out.String(), "wrong-typed") {
		t.Fatalf("summary must name the wrong type: %s", out.String())
	}
}

func TestV27JudgePersistedExplicitFalsePasses(t *testing.T) {
	w1 := fixture(t, evLine("dl_done", uuidA, 2000001), evLine("ul_done", uuidA, 2000001))
	w2 := fixture(t, evLine("dl_done", uuidA, 2000001), evLine("ul_done", uuidA, 2000001))
	var out, errb bytes.Buffer
	code := run([]string{"judge",
		"-worker", "id=w1,file=" + w1, "-worker", "id=w2,file=" + w2,
		"-client-dl", "4000002", "-client-ul", "4000002", "-client-exit", "0",
		"-client-persisted-raw", "false",
	}, &out, &errb)
	if code != 0 {
		t.Fatalf("explicit persisted=false: code = %d, want 0 (PASS); stderr: %s", code, errb.String())
	}
}
