package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/smahud/SpeedtestServerSwarm/internal/sessioneval"
)

func fixture(t *testing.T, lines ...string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "metrics.jsonl")
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func evLine(ev, uuid string, bytes int64) string {
	b, _ := json.Marshal(map[string]any{"ts": "x", "event": ev, "uuid": uuid, "bytes": bytes})
	return string(b)
}

func connOpen() string {
	return `{"ts":"x","event":"conn_open","ip":"10.99.0.2","port":51234}`
}

const uuidA = "aaaaaaaa-1111-2222-3333-444444444444"

func TestParseWorkerSpec(t *testing.T) {
	cases := []struct {
		name    string
		spec    string
		want    sessioneval.WorkerInput
		wantErr bool
	}{
		{name: "full", spec: "id=w1,file=m.jsonl,offset=123,withdraw=456",
			want: sessioneval.WorkerInput{ID: "w1", File: "m.jsonl", Offset: 123, WithdrawAfterOffset: 456}},
		{name: "minimal defaults", spec: "id=w2,file=m.jsonl",
			want: sessioneval.WorkerInput{ID: "w2", File: "m.jsonl", Offset: 0, WithdrawAfterOffset: -1}},
		{name: "withdraw -1 explicit", spec: "id=w3,file=m.jsonl,offset=7,withdraw=-1",
			want: sessioneval.WorkerInput{ID: "w3", File: "m.jsonl", Offset: 7, WithdrawAfterOffset: -1}},
		{name: "missing id", spec: "file=m.jsonl", wantErr: true},
		{name: "missing file", spec: "id=w1", wantErr: true},
		{name: "bad offset", spec: "id=w1,file=m.jsonl,offset=abc", wantErr: true},
		{name: "negative offset", spec: "id=w1,file=m.jsonl,offset=-5", wantErr: true},
		{name: "bad withdraw", spec: "id=w1,file=m.jsonl,withdraw=-9", wantErr: true},
		{name: "unknown key", spec: "id=w1,file=m.jsonl,path=x", wantErr: true},
		{name: "duplicate key", spec: "id=w1,id=w2,file=m.jsonl", wantErr: true},
		{name: "no equals", spec: "id=w1,m.jsonl", wantErr: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseWorkerSpec(tc.spec)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("parseWorkerSpec(%q) = %+v, want error", tc.spec, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseWorkerSpec(%q): %v", tc.spec, err)
			}
			if got != tc.want {
				t.Fatalf("parseWorkerSpec(%q) = %+v, want %+v", tc.spec, got, tc.want)
			}
		})
	}
}

func TestRunUsageErrors(t *testing.T) {
	var out, errb bytes.Buffer
	if code := run(nil, &out, &errb); code != 3 {
		t.Fatalf("no args: code = %d, want 3", code)
	}
	out.Reset()
	errb.Reset()
	if code := run([]string{"bogus"}, &out, &errb); code != 3 {
		t.Fatalf("unknown subcommand: code = %d, want 3", code)
	}
	errb.Reset()
	if code := run([]string{"judge"}, &out, &errb); code != 3 {
		t.Fatalf("judge without -worker: code = %d, want 3", code)
	}
}

func TestJudgeCmdVerdictExitCodes(t *testing.T) {
	serveBoth := func(t *testing.T) (string, string) {
		return fixture(t, evLine("dl_done", uuidA, 2000001), evLine("ul_done", uuidA, 2000001)),
			fixture(t, evLine("dl_done", uuidA, 2000001), evLine("ul_done", uuidA, 2000001))
	}

	t.Run("PASS exits 0 and writes json", func(t *testing.T) {
		w1, w2 := serveBoth(t)
		jsonPath := filepath.Join(t.TempDir(), "result.json")
		var out, errb bytes.Buffer
		code := run([]string{"judge",
			"-worker", "id=w1,file=" + w1, "-worker", "id=w2,file=" + w2,
			"-client-dl", "4000002", "-client-ul", "4000002", "-client-exit", "0",
			"-client-persisted-raw", "false",
			"-client-result-id", "r-42", "-json", jsonPath,
		}, &out, &errb)
		if code != 0 {
			t.Fatalf("code = %d, want 0; stderr: %s", code, errb.String())
		}
		line := out.String()
		if !strings.HasPrefix(line, "EVAL PASS sessions=1 ") || !strings.Contains(line, "aaaaaaaa:dl=2,ul=2") {
			t.Fatalf("summary line = %q", line)
		}
		if !strings.Contains(line, "attr=100.0%/100.0%") {
			t.Fatalf("summary line attr missing: %q", line)
		}
		b, err := os.ReadFile(jsonPath)
		if err != nil {
			t.Fatal(err)
		}
		var res sessioneval.Result
		if err := json.Unmarshal(b, &res); err != nil {
			t.Fatalf("json evidence not parseable: %v", err)
		}
		if res.Verdict != sessioneval.VerdictPass || len(res.Sessions) != 1 || res.Client.ResultID != "r-42" {
			t.Fatalf("json result = %+v", res)
		}
	})

	t.Run("FAILED exits 1 (union across directions)", func(t *testing.T) {
		w1 := fixture(t, evLine("dl_done", uuidA, 2500000))
		w2 := fixture(t, evLine("ul_done", uuidA, 2500000))
		var out, errb bytes.Buffer
		code := run([]string{"judge",
			"-worker", "id=w1,file=" + w1, "-worker", "id=w2,file=" + w2,
			"-client-dl", "2500000", "-client-ul", "2500000",
			"-client-exit", "0", "-client-persisted-raw", "false",
		}, &out, &errb)
		if code != 1 {
			t.Fatalf("code = %d, want 1; stderr: %s", code, errb.String())
		}
		if !strings.HasPrefix(out.String(), "EVAL FAILED sessions=1 ") {
			t.Fatalf("summary = %q", out.String())
		}
	})

	t.Run("NOT_VERIFIED exits 2 (invalid client totals)", func(t *testing.T) {
		w1, w2 := serveBoth(t)
		var out, errb bytes.Buffer
		code := run([]string{"judge",
			"-worker", "id=w1,file=" + w1, "-worker", "id=w2,file=" + w2,
			"-client-dl", "0", "-client-ul", "0",
			"-client-exit", "0", "-client-persisted-raw", "false",
		}, &out, &errb)
		if code != 2 {
			t.Fatalf("code = %d, want 2; stderr: %s", code, errb.String())
		}
	})

	t.Run("MISSING exits 4", func(t *testing.T) {
		w1, _ := serveBoth(t)
		absent := filepath.Join(t.TempDir(), "absent.jsonl")
		var out, errb bytes.Buffer
		code := run([]string{"judge",
			"-worker", "id=w1,file=" + w1, "-worker", "id=w2,file=" + absent,
			"-client-dl", "4000002", "-client-ul", "4000002",
			"-client-exit", "0", "-client-persisted-raw", "false",
		}, &out, &errb)
		if code != 4 {
			t.Fatalf("code = %d, want 4; stderr: %s", code, errb.String())
		}
	})

	t.Run("worker spec with withdraw and offset", func(t *testing.T) {
		w1, _ := serveBoth(t)
		var out, errb bytes.Buffer
		code := run([]string{"judge",
			"-worker", "id=w1,file=" + w1 + ",offset=0,withdraw=-1",
			"-client-dl", "4000002", "-client-ul", "4000002",
			"-client-exit", "0", "-client-persisted-raw", "false",
		}, &out, &errb)
		if code != 1 {
			t.Fatalf("code = %d, want 1 (single host); stderr: %s", code, errb.String())
		}
	})
}

func TestNodeBytesCmd(t *testing.T) {
	t.Run("legacy line, exit 0", func(t *testing.T) {
		file := fixture(t,
			connOpen(),
			evLine("dl_done", uuidA, 2000001),
			evLine("ul_done", uuidA, 3000002),
			evLine("udp_loss", "", 1400),
			evLine("dl_interrupted", uuidA, 4000003))
		var out, errb bytes.Buffer
		code := run([]string{"nodebytes", "-file", file}, &out, &errb)
		if code != 0 {
			t.Fatalf("code = %d, want 0; stderr: %s", code, errb.String())
		}
		if got, want := out.String(), "1 2000001 3000002 1 1400 4000003 0\n"; got != want {
			t.Fatalf("output = %q, want %q", got, want)
		}
	})

	t.Run("MISSING exits 1", func(t *testing.T) {
		var out, errb bytes.Buffer
		code := run([]string{"nodebytes", "-file",
			filepath.Join(t.TempDir(), "absent.jsonl")}, &out, &errb)
		if code != 1 {
			t.Fatalf("code = %d, want 1", code)
		}
		if out.String() != "MISSING\n" {
			t.Fatalf("output = %q, want MISSING", out.String())
		}
	})

	t.Run("integrity signal exits 5 with normal fields", func(t *testing.T) {
		file := fixture(t,
			evLine("dl_done", uuidA, 2000001),
			`{"ts":"x","event":"dl_do`)
		var out, errb bytes.Buffer
		code := run([]string{"nodebytes", "-file", file}, &out, &errb)
		if code != 5 {
			t.Fatalf("code = %d, want 5 (integrity signal); stderr: %s", code, errb.String())
		}
		if !strings.HasPrefix(out.String(), "0 2000001 0 0 0 0 0\n") {
			t.Fatalf("fields must print normally: %q", out.String())
		}
	})

	t.Run("unattributed payload exits 5", func(t *testing.T) {
		file := fixture(t, evLine("dl_done", "", 777))
		var out, errb bytes.Buffer
		code := run([]string{"nodebytes", "-file", file}, &out, &errb)
		if code != 5 {
			t.Fatalf("code = %d, want 5 (unattributed payload)", code)
		}
		if out.String() != "0 777 0 0 0 0 0\n" {
			t.Fatalf("output = %q", out.String())
		}
	})

	t.Run("uuid filter", func(t *testing.T) {
		uuidB := "bbbbbbbb-1111-2222-3333-444444444444"
		file := fixture(t,
			connOpen(),
			evLine("dl_done", uuidA, 2000001),
			evLine("dl_done", uuidB, 9000000))
		var out, errb bytes.Buffer
		code := run([]string{"nodebytes", "-file", file, "-uuid", uuidB}, &out, &errb)
		if code != 0 {
			t.Fatalf("code = %d, want 0; stderr: %s", code, errb.String())
		}
		if got, want := out.String(), "1 9000000 0 0 0 0 0\n"; got != want {
			t.Fatalf("output = %q, want %q", got, want)
		}
	})
}
