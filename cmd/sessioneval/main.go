// Command sessioneval is the CLI front for internal/sessioneval — the
// single typed v15-lab session evaluator (audit R1–R11, master prompt
// Phase 1). Dependency-free (standard library only).
//
// Subcommands:
//
//	sessioneval judge    evaluate one client attempt against worker windows
//	sessioneval nodebytes legacy node_bytes parity for the bash lab
//
// judge exit codes: 0 PASS, 1 FAILED, 2 NOT_VERIFIED, 3 usage/IO error,
// 4 MISSING. nodebytes exit codes: 0 ok, 1 MISSING, 3 usage/IO error,
// 5 integrity signal (parse errors / invalid values / unattributed
// payload / gaps encountered in the window).
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/smahud/SpeedtestServerSwarm/internal/sessioneval"
)

const usageText = `sessioneval - v15 session evidence evaluator (audit R1-R11)

usage:
  sessioneval judge -worker id=w1,file=metrics.jsonl[,offset=N][,withdraw=N][,host=LABEL] \
      [-worker id=w2,...] -client-dl N -client-ul N -client-exit N \
      [-client-result-id ID] [-client-persisted] [-client-persisted-raw true|false|missing|<other>] \
      [-min-hosts 2] [-min-bytes 1000000] [-expect-uuid UUID] [-allow-missing] [-json result.json]
  sessioneval nodebytes -file metrics.jsonl [-offset 0] [-uuid UUID]

judge exit codes:    0 PASS | 1 FAILED | 2 NOT_VERIFIED | 3 usage/IO | 4 MISSING
nodebytes exit codes: 0 ok | 1 MISSING | 3 usage/IO | 5 integrity signal

host= labels the PHYSICAL host of a worker process (two processes on one
machine share the label; the >=min-hosts minimum counts physical hosts).
-client-exit is MANDATORY (V27, audit 2026-12-17 §2.2): a zero-value default
on a mandatory field turns "not supplied" into "client success".
-client-persisted-raw carries the RAW client persisted value (true/false/
missing/<anything else is a wrong type>) and overrides -client-persisted;
when NEITHER persisted flag is supplied the value is UNKNOWN (not false):
on a client-successful attempt an unknown, wrong-typed or TRUE persisted
value blocks the verdict at NOT_VERIFIED (true is a PUBLISHING run — the
attempt is invalid and retries must halt).
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usageText)
		return 3
	}
	switch args[0] {
	case "judge":
		return cmdJudge(args[1:], stdout, stderr)
	case "nodebytes":
		return cmdNodeBytes(args[1:], stdout, stderr)
	default:
		fmt.Fprintf(stderr, "unknown subcommand %q\n", args[0])
		fmt.Fprint(stderr, usageText)
		return 3
	}
}

// workerList implements flag.Value for the repeatable -worker flag.
type workerList []sessioneval.WorkerInput

func (w *workerList) String() string { return "worker specs" }

func (w *workerList) Set(v string) error {
	wi, err := parseWorkerSpec(v)
	if err != nil {
		return err
	}
	*w = append(*w, wi)
	return nil
}

// parseWorkerSpec parses "id=worker1,file=metrics.jsonl,offset=123[,withdraw=456][,host=LABEL]".
func parseWorkerSpec(spec string) (sessioneval.WorkerInput, error) {
	var in sessioneval.WorkerInput
	in.WithdrawAfterOffset = -1
	seen := map[string]bool{}
	for _, kv := range strings.Split(spec, ",") {
		kv = strings.TrimSpace(kv)
		if kv == "" {
			continue
		}
		eq := strings.IndexByte(kv, '=')
		if eq < 0 {
			return in, fmt.Errorf("worker spec part %q: want key=value", kv)
		}
		k, v := kv[:eq], kv[eq+1:]
		if seen[k] {
			return in, fmt.Errorf("worker spec %q: duplicate key %q", spec, k)
		}
		seen[k] = true
		switch k {
		case "id":
			if v == "" {
				return in, fmt.Errorf("worker spec %q: empty id", spec)
			}
			in.ID = v
		case "host":
			// Physical-host label (audit 2026-12-17 §2.2/§9): two processes
			// on one machine share it; empty stays "" (= the worker ID).
			in.Host = v
		case "file":
			if v == "" {
				return in, fmt.Errorf("worker spec %q: empty file", spec)
			}
			in.File = v
		case "offset":
			n, err := strconv.ParseInt(v, 10, 64)
			if err != nil || n < 0 {
				return in, fmt.Errorf("worker spec %q: bad offset %q", spec, v)
			}
			in.Offset = n
		case "withdraw":
			n, err := strconv.ParseInt(v, 10, 64)
			if err != nil || n < -1 {
				return in, fmt.Errorf("worker spec %q: bad withdraw %q (want >=0 or -1)", spec, v)
			}
			in.WithdrawAfterOffset = n
		default:
			return in, fmt.Errorf("worker spec part %q: unknown key %q", kv, k)
		}
	}
	if in.ID == "" {
		return in, fmt.Errorf("worker spec %q: missing id=", spec)
	}
	if in.File == "" {
		return in, fmt.Errorf("worker spec %q: missing file=", spec)
	}
	return in, nil
}

func cmdJudge(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("sessioneval judge", flag.ContinueOnError)
	fs.SetOutput(stderr)
	var workers workerList
	fs.Var(&workers, "worker", `repeatable worker spec "id=NAME,file=PATH[,offset=N][,withdraw=N]"`)
	clientDL := fs.Int64("client-dl", 0, "client-reported download bytes")
	clientUL := fs.Int64("client-ul", 0, "client-reported upload bytes")
	clientExit := fs.Int("client-exit", 0, "client process exit code")
	resultID := fs.String("client-result-id", "", "client result id (evidence linkage)")
	persisted := fs.Bool("client-persisted", false, "client persisted flag")
	persistedRaw := fs.String("client-persisted-raw", "", "raw client persisted value: true|false|missing (anything else is a wrong type); overrides -client-persisted")
	minHosts := fs.Int("min-hosts", 2, "minimum contributing hosts per direction")
	minBytes := fs.Int64("min-bytes", 1000000, "minimum payload bytes for a host to count as a contributor")
	expectUUID := fs.String("expect-uuid", "", "expected session UUID (R6 identity linkage)")
	allowMissing := fs.Bool("allow-missing", false, "judge even when a worker metrics file is absent (recorded, never a zero)")
	jsonPath := fs.String("json", "", "write the full structured Result JSON to this path")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 3
	}
	if len(workers) == 0 {
		fmt.Fprintln(stderr, "judge requires at least one -worker spec")
		return 3
	}
	// V27 (audit 2026-12-17 §2.2): the client exit code is a MANDATORY field
	// with no zero-value default — an unsupplied exit code is a usage error,
	// never an implied "client success".
	exitSet := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "client-exit" {
			exitSet = true
		}
	})
	if !exitSet {
		fmt.Fprintln(stderr, "judge requires -client-exit (mandatory field, no zero-value default on client success)")
		return 3
	}

	cfg := sessioneval.Config{
		MinHostsPerDirection: *minHosts,
		MinBytesPerHost:      *minBytes,
		AllowMissing:         *allowMissing,
		ExpectedUUID:         *expectUUID,
	}
	client := sessioneval.ClientInput{
		ResultID:  *resultID,
		DLBytes:   *clientDL,
		ULBytes:   *clientUL,
		ExitCode:  *clientExit,
		Persisted: *persisted,
	}
	// Audit 2026-12-17 §2.3: carry the RAW persisted value through so the
	// judge can distinguish true / false / missing / wrong-typed instead of
	// the wrapper collapsing everything into a bool.
	// V27 (audit 2026-12-17 §2.2): persisted is EXPLICIT-only — when NEITHER
	// persisted flag was supplied the value is UNKNOWN (not false); a
	// non-publishing attempt must carry an explicit false.
	persistedSet := false
	fs.Visit(func(f *flag.Flag) {
		if f.Name == "client-persisted" || f.Name == "client-persisted-raw" {
			persistedSet = true
		}
	})
	switch strings.TrimSpace(*persistedRaw) {
	case "":
		// not supplied as raw: -client-persisted stands when EXPLICIT, else unknown
		if !persistedSet {
			client.PersistedMissing = true
		}
	case "true", "True", "TRUE", "1":
		client.Persisted = true
	case "false", "False", "FALSE", "0":
		client.Persisted = false
	case "missing", "None", "ERR":
		client.PersistedMissing = true
	default:
		client.PersistedMissing = false
		client.PersistedInvalid = *persistedRaw
	}
	res := sessioneval.Judge(cfg, client, workers)

	if *jsonPath != "" {
		b, err := json.MarshalIndent(res, "", "  ")
		if err == nil {
			err = os.WriteFile(*jsonPath, b, 0o644)
		}
		if err != nil {
			fmt.Fprintf(stderr, "write %s: %v\n", *jsonPath, err)
			return 3
		}
	}
	fmt.Fprintln(stdout, summaryLine(res))

	switch res.Verdict {
	case sessioneval.VerdictPass:
		return 0
	case sessioneval.VerdictFailed:
		return 1
	case sessioneval.VerdictNotVerified:
		return 2
	case sessioneval.VerdictMissing:
		return 4
	}
	fmt.Fprintf(stderr, "unknown verdict %q\n", res.Verdict)
	return 3
}

// summaryLine renders the one-line human summary:
//
//	EVAL <verdict> sessions=<n> <uuid8:dl=N,ul=N ...> attr=DL%/UL% <top reasons>
func summaryLine(res sessioneval.Result) string {
	var b strings.Builder
	fmt.Fprintf(&b, "EVAL %s sessions=%d", res.Verdict, len(res.Sessions))
	for _, s := range res.Sessions {
		fmt.Fprintf(&b, " %s:dl=%d,ul=%d", uuid8(s.UUID), len(s.DLHosts), len(s.ULHosts))
	}
	fmt.Fprintf(&b, " attr=%.1f%%/%.1f%%", res.AttrDL, res.AttrUL)
	if n := len(res.Reasons); n > 0 {
		top := res.Reasons
		if n > 2 {
			top = top[:2]
		}
		fmt.Fprintf(&b, " %s", strings.Join(top, "; "))
	}
	return b.String()
}

func uuid8(u string) string {
	if len(u) > 8 {
		return u[:8]
	}
	return u
}

func cmdNodeBytes(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("sessioneval nodebytes", flag.ContinueOnError)
	fs.SetOutput(stderr)
	file := fs.String("file", "", "metrics JSONL file")
	offset := fs.Int64("offset", 0, "byte offset to start reading (window start)")
	uuid := fs.String("uuid", "", "optional session UUID filter")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 3
	}
	if *file == "" {
		fmt.Fprintln(stderr, "nodebytes requires -file")
		return 3
	}

	stats, mixed, integ, missing := sessioneval.NodeBytes(*file, *offset, *uuid)
	if missing {
		fmt.Fprintln(stdout, "MISSING")
		return 1
	}
	m := int64(0)
	if mixed {
		m = 1
	}
	fmt.Fprintf(stdout, "%d %d %d %d %d %d %d\n",
		stats.Conns, stats.DL, stats.UL, stats.UDPEvents, stats.UDPBytes, stats.Intr, m)
	if integ.Violated() {
		// Integrity signal: the 7 fields are printed normally, but the
		// caller is told the window carries evidence problems (the bash
		// wrapper may choose to surface them).
		return 5
	}
	return 0
}
