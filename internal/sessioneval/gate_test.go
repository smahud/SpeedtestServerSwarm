package sessioneval

// gate_test.go — V35 §4.5 mandatory negative-test matrix for the G1..G6
// aggregate gate: empty data, changed hash, expired/wrong-SHA evidence,
// two processes on one machine, wrong pair, only three combinations,
// single direction, probe-only, failover, one-way transit, synthetic
// evidence, published results, mixed/reused UUID, PASS label without
// evidence, lowered thresholds — every one must keep the gate nonzero
// (NOT PASS). The happy path builds REAL evaluator output via Judge.
// V37 §6 additions: per-direction required-role coverage on 012 (DL 0+1
// vs UL 1+2 must FAIL), row-02 coordinator zero-payload (declared AND
// payload-free), one-byte-below-floor host, host swap after the frozen
// snapshot.

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// gateFixture builds a real two-worker judge Result on disk and returns
// the GateAttempt referencing it. roles: two distinct physical hosts.
type gateFixtureOpts struct {
	attempt     string
	combination string
	roles       [2]string // e.g. {"vps0","vps2"} physical labels
	uuid        string
	// per-worker byte asymmetries for negative variants:
	w2ULBytes int64 // 0 -> same as w1
	w2DLBytes int64 // 0 -> same as w1
	// drop payload on w2 entirely (probe-only on w2)
	w2ProbeOnly bool
}

func writeGateMetrics(t *testing.T, dir, name string, lines []string) string {
	t.Helper()
	p := filepath.Join(dir, name+".jsonl")
	var b strings.Builder
	for _, l := range lines {
		b.WriteString(l)
		b.WriteString("\n")
	}
	if err := os.WriteFile(p, []byte(b.String()), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

// buildRealJudgeResult runs the REAL evaluator (Judge) on synthetic
// worker windows and writes its Result JSON to disk.
func buildRealJudgeResult(t *testing.T, dir string, o gateFixtureOpts) (string, Result) {
	t.Helper()
	uuid := o.uuid
	if uuid == "" {
		uuid = "AAAA1AAA-1111-2222-3333-444455556666"
	}
	w1DL, w1UL := int64(2_000_000), int64(1_500_000)
	w2DL, w2UL := o.w2DLBytes, o.w2ULBytes
	if w2DL == 0 && !o.w2ProbeOnly {
		w2DL = 2_000_000
	}
	if w2UL == 0 && !o.w2ProbeOnly {
		w2UL = 1_500_000
	}
	f1 := writeGateMetrics(t, dir, o.attempt+"-w1", []string{
		`{"event":"conn_open"}`,
		fmt.Sprintf(`{"event":"dl_done","uuid":%q,"bytes":%d}`, uuid, w1DL),
		fmt.Sprintf(`{"event":"ul_done","uuid":%q,"bytes":%d}`, uuid, w1UL),
	})
	w2Lines := []string{`{"event":"conn_open"}`}
	if !o.w2ProbeOnly {
		w2Lines = append(w2Lines,
			fmt.Sprintf(`{"event":"dl_done","uuid":%q,"bytes":%d}`, uuid, w2DL),
			fmt.Sprintf(`{"event":"ul_done","uuid":%q,"bytes":%d}`, uuid, w2UL),
		)
	}
	f2 := writeGateMetrics(t, dir, o.attempt+"-w2", w2Lines)

	workers := []WorkerInput{
		{ID: "w1", Host: o.roles[0], File: f1, WithdrawAfterOffset: -1},
		{ID: "w2", Host: o.roles[1], File: f2, WithdrawAfterOffset: -1},
	}
	client := ClientInput{
		ResultID: "rid-" + o.attempt, DLBytes: w1DL + w2DL, ULBytes: w1UL + w2UL,
		ExitCode: 0, Persisted: false,
	}
	res := Judge(Config{}, client, workers)
	out := filepath.Join(dir, o.attempt+"-judge.json")
	b, err := json.MarshalIndent(res, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(out, b, 0o644); err != nil {
		t.Fatal(err)
	}
	return out, res
}

// happyBundle assembles a fully-PASS bundle with the four combinations,
// all backed by REAL judge results.
func happyBundle(t *testing.T, dir string) (GateBundle, map[string]string) {
	t.Helper()
	type combo struct {
		label string
		roles [2]string
	}
	combos := []combo{{"01", [2]string{"vps0", "vps1"}}, {"12", [2]string{"vps1", "vps2"}}}
	// 012: three hosts; worker windows distributed over vps0/vps1/vps2.
	hostRoles := map[string]string{"vps0": "0", "vps1": "1", "vps2": "2"}
	b := GateBundle{
		Candidate: GateCandidate{
			SHA:          strings.Repeat("a", 40),
			Version:      "1.6.0-beta.3-rc1",
			Digests:      map[string]string{"amd64": strings.Repeat("b", 64), "arm64": strings.Repeat("c", 64)},
			Manifest:     GateManifest{Verified: true, Digest: strings.Repeat("d", 64)},
			CI:           GateCI{URL: "https://example/ci/1", SHA: strings.Repeat("a", 40), Conclusion: "success"},
			InstallerLab: "PASS", UpdaterLab: "PASS",
		},
		Hosts: hostRoles,
		G1: GateG1{
			IncidentsResolved:  true,
			PinnedClientSHA256: []string{strings.Repeat("e", 64)},
		},
		G2: GateG2{
			ParityStatus: "PASS",
			DifferentialEvidence: []GateEvidenceRef{
				{Ref: "report/evidence/v35/aud38-campaign/raw.json", SHA256: strings.Repeat("f", 64)},
			},
			OpenAcceptanceItems: nil,
		},
		G4: GateG4{Security: "PASS", Outage: "PASS", Recovery: "PASS", Rejoin: "PASS", Rollback: "PASS", NegativeTests: "PASS"},
		G6: GateG6{TraceabilityConsistent: true, ReviewerPrimaryEvidence: true, RunbookVPSxxxComplete: true, OperatorAcceptance: true},
	}
	newAttempt := func(name, label string, roles [2]string, uuid string) GateAttempt {
		jf, _ := buildRealJudgeResult(t, dir, gateFixtureOpts{attempt: name, combination: label, roles: roles, uuid: uuid})
		return GateAttempt{
			Attempt: name, Combination: label,
			SHA: b.Candidate.SHA, Run: "https://example/run/" + name, Permission: "oprec-" + name,
			EvidenceTime: time.Now().UTC().Format(time.RFC3339),
			UUID:         uuid,
			Hosts:        map[string]string{"w1": roles[0], "w2": roles[1]},
			Judge: GateJudge{ResultFile: jf, MinHosts: 2, MinBytes: 1_000_000,
				Command: "sessioneval judge -worker ... -client-exit 0"},
			Client: GateClientEvidence{
				ResultID: "rid-" + name, ExitCode: 0, Persisted: "false",
				ClientSHA256:  strings.Repeat("e", 64),
				ClientVersion: "1.2.0.84", Selection: "explicit:75239", Nonpublishing: "official",
			},
		}
	}
	uuids := map[string]string{
		"01": "AAA10A01-0001-0001-0001-000000000001",
		"12": "AAA20A02-0002-0002-0002-000000000002",
		"02": "AAA30A03-0003-0003-0003-000000000003",
	}
	for _, c := range combos {
		b.Attempts = append(b.Attempts, newAttempt("a"+c.label, c.label, c.roles, uuids[c.label]))
	}
	// 02 (V37 §6): VPS0+VPS2 carry the payload; VPS1 (fleet role 1, the
	// official identity host) is DECLARED as the coordinator with a
	// zero-payload worker window — the gate must see it declared and
	// payload-free (coordinator_payload_bytes == 0).
	uuid02 := uuids["02"]
	g1 := writeGateMetrics(t, dir, "a02-w1", []string{
		`{"event":"conn_open"}`,
		fmt.Sprintf(`{"event":"dl_done","uuid":%q,"bytes":2000000}`, uuid02),
		fmt.Sprintf(`{"event":"ul_done","uuid":%q,"bytes":1500000}`, uuid02),
	})
	g2 := writeGateMetrics(t, dir, "a02-w2", []string{
		`{"event":"conn_open"}`,
		fmt.Sprintf(`{"event":"dl_done","uuid":%q,"bytes":2000000}`, uuid02),
		fmt.Sprintf(`{"event":"ul_done","uuid":%q,"bytes":1500000}`, uuid02),
	})
	gc := writeGateMetrics(t, dir, "a02-wc", []string{`{"event":"conn_open"}`})
	res02 := Judge(Config{}, ClientInput{ResultID: "rid-a02", DLBytes: 4_000_000, ULBytes: 3_000_000, ExitCode: 0, Persisted: false}, []WorkerInput{
		{ID: "w1", Host: "vps0", File: g1, WithdrawAfterOffset: -1},
		{ID: "w2", Host: "vps2", File: g2, WithdrawAfterOffset: -1},
		{ID: "wc", Host: "vps1", File: gc, WithdrawAfterOffset: -1},
	})
	if res02.Verdict != VerdictPass {
		t.Fatalf("02 fixture judge verdict %s: %+v", res02.Verdict, res02.Reasons)
	}
	jf02 := filepath.Join(dir, "a02-judge.json")
	if err := os.WriteFile(jf02, mustMarshal(res02), 0o644); err != nil {
		t.Fatal(err)
	}
	b.Attempts = append(b.Attempts, GateAttempt{
		Attempt: "a02", Combination: "02",
		SHA: b.Candidate.SHA, Run: "https://example/run/a02", Permission: "oprec-a02",
		EvidenceTime: time.Now().UTC().Format(time.RFC3339), UUID: uuid02,
		Hosts: map[string]string{"w1": "vps0", "w2": "vps2", "wc": "vps1"},
		Judge: GateJudge{ResultFile: jf02, MinHosts: 2, MinBytes: 1_000_000, Command: "sessioneval judge -worker ... -client-exit 0"},
		Client: GateClientEvidence{ResultID: "rid-a02", ExitCode: 0, Persisted: "false",
			ClientSHA256: strings.Repeat("e", 64), ClientVersion: "1.2.0.84",
			Selection: "explicit:75239", Nonpublishing: "official"},
	})
	// 012 with three hosts: build a real judge result over three workers.
	uuid := "AAA40A04-0004-0004-0004-000000000004"
	f1 := writeGateMetrics(t, dir, "a012-w1", []string{
		fmt.Sprintf(`{"event":"dl_done","uuid":%q,"bytes":2000000}`, uuid),
		fmt.Sprintf(`{"event":"ul_done","uuid":%q,"bytes":1500000}`, uuid),
	})
	f2 := writeGateMetrics(t, dir, "a012-w2", []string{
		fmt.Sprintf(`{"event":"dl_done","uuid":%q,"bytes":2000000}`, uuid),
		fmt.Sprintf(`{"event":"ul_done","uuid":%q,"bytes":1500000}`, uuid),
	})
	f3 := writeGateMetrics(t, dir, "a012-w3", []string{
		fmt.Sprintf(`{"event":"dl_done","uuid":%q,"bytes":2000000}`, uuid),
		fmt.Sprintf(`{"event":"ul_done","uuid":%q,"bytes":1500000}`, uuid),
	})
	workers := []WorkerInput{
		{ID: "w1", Host: "vps0", File: f1, WithdrawAfterOffset: -1},
		{ID: "w2", Host: "vps1", File: f2, WithdrawAfterOffset: -1},
		{ID: "w3", Host: "vps2", File: f3, WithdrawAfterOffset: -1},
	}
	res := Judge(Config{}, ClientInput{ResultID: "rid-a012", DLBytes: 6_000_000, ULBytes: 4_500_000, ExitCode: 0, Persisted: false}, workers)
	jf := filepath.Join(dir, "a012-judge.json")
	if res.Verdict != VerdictPass {
		t.Fatalf("012 fixture judge verdict %s: %+v", res.Verdict, res.Reasons)
	}
	if err := os.WriteFile(jf, mustMarshal(res), 0o644); err != nil {
		t.Fatal(err)
	}
	b.Attempts = append(b.Attempts, GateAttempt{
		Attempt: "a012", Combination: "012",
		SHA: b.Candidate.SHA, Run: "https://example/run/a012", Permission: "oprec-a012",
		EvidenceTime: time.Now().UTC().Format(time.RFC3339), UUID: uuid,
		Hosts: map[string]string{"w1": "vps0", "w2": "vps1", "w3": "vps2"},
		Judge: GateJudge{ResultFile: jf, MinHosts: 2, MinBytes: 1_000_000, Command: "sessioneval judge -worker ... -client-exit 0"},
		Client: GateClientEvidence{ResultID: "rid-a012", ExitCode: 0, Persisted: "false",
			ClientSHA256: strings.Repeat("e", 64), ClientVersion: "1.2.0.84",
			Selection: "explicit:75239", Nonpublishing: "official"},
	})
	return b, map[string]string{}
}

func mustMarshal(v any) []byte {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		panic(err)
	}
	return b
}

func gateOpts(t *testing.T, dir string) GateOptions {
	return GateOptions{Now: time.Now().UTC().Add(time.Minute), MaxAge: 336 * time.Hour, BaseDir: dir}
}

func TestGateHappyPathAllPass(t *testing.T) {
	dir := t.TempDir()
	b, _ := happyBundle(t, dir)
	res := EvaluateGate(b, gateOpts(t, dir))
	if res.Overall != GatePass {
		for _, a := range res.Attempts {
			t.Logf("attempt %s (%s) valid=%v dl=%d ul=%d reasons=%v", a.Attempt, a.Combination, a.Valid, a.DLHosts, a.ULHosts, a.Reasons)
		}
		t.Fatalf("overall %s, want PASS; gates=%v reasons=%v", res.Overall, res.Gates, res.Reasons)
	}
	for g, c := range res.Gates {
		if c.Status != GatePass {
			t.Fatalf("%s = %s (%v), want PASS", g, c.Status, c.Reasons)
		}
	}
}

// mutateBundle deep-copies a bundle and applies mutate to EVERY attempt row
// (tests filter by combination inside mutate).
func mutateBundle(t *testing.T, b GateBundle, mutate func(*GateAttempt)) GateBundle {
	raw, _ := json.Marshal(b)
	var c GateBundle
	if err := json.Unmarshal(raw, &c); err != nil {
		t.Fatal(err)
	}
	for i := range c.Attempts {
		mutate(&c.Attempts[i])
	}
	return c
}

// 1: empty data.
func TestGateEmptyBundleRefuses(t *testing.T) {
	dir := t.TempDir()
	b, _ := happyBundle(t, dir)
	b.Attempts = nil
	res := EvaluateGate(b, gateOpts(t, dir))
	if res.Overall == GatePass {
		t.Fatal("empty attempts must never PASS")
	}
	if res.Gates["G3"].Status == GatePass {
		t.Fatal("G3 must fail/not-verify with no attempt rows")
	}
}

// 2: changed hash (evidence SHA no longer the candidate SHA).
func TestGateChangedHashFails(t *testing.T) {
	dir := t.TempDir()
	b, _ := happyBundle(t, dir)
	c := mutateBundle(t, b, func(a *GateAttempt) { a.SHA = strings.Repeat("f", 40) })
	res := EvaluateGate(c, gateOpts(t, dir))
	if res.Overall == GatePass {
		t.Fatal("changed evidence hash must fail")
	}
	if res.Attempts[0].Valid {
		t.Fatal("row must be invalid")
	}
}

// 3a: expired evidence.
func TestGateExpiredEvidenceFails(t *testing.T) {
	dir := t.TempDir()
	b, _ := happyBundle(t, dir)
	old := time.Now().UTC().Add(-30 * 24 * time.Hour).Format(time.RFC3339)
	c := mutateBundle(t, b, func(a *GateAttempt) { a.EvidenceTime = old })
	res := EvaluateGate(c, gateOpts(t, dir))
	if res.Overall == GatePass {
		t.Fatal("expired evidence must fail")
	}
	if !strings.Contains(strings.Join(res.Attempts[0].Reasons, ";"), "expired") {
		t.Fatalf("expiry reason missing: %v", res.Attempts[0].Reasons)
	}
}

// 3b: wrong-SHA candidate digest (G5).
func TestGateWrongDigestShapeFails(t *testing.T) {
	dir := t.TempDir()
	b, _ := happyBundle(t, dir)
	b.Candidate.Digests["amd64"] = "not-a-sha"
	res := EvaluateGate(b, gateOpts(t, dir))
	if res.Gates["G5"].Status == GatePass {
		t.Fatal("malformed digest must not pass G5")
	}
}

// 4: two processes on one machine are ONE host.
func TestGateTwoProcessesOneMachineCountsOneHost(t *testing.T) {
	dir := t.TempDir()
	b, _ := happyBundle(t, dir)
	// Relabel the 02 row's second worker onto the first physical host.
	c := mutateBundle(t, b, func(a *GateAttempt) {
		if a.Combination == "02" {
			a.Hosts["w2"] = a.Hosts["w1"]
		}
	})
	res := EvaluateGate(c, gateOpts(t, dir))
	if res.Overall == GatePass {
		t.Fatal("two processes on one machine must not count as two hosts")
	}
	for _, a := range res.Attempts {
		if a.Combination == "02" && (a.DLHosts > 1 || a.ULHosts > 1) {
			t.Fatalf("physical host count must collapse to 1, got dl=%d ul=%d", a.DLHosts, a.ULHosts)
		}
	}
}

// 5: wrong pair (combination label vs physical roles).
func TestGateWrongPairFails(t *testing.T) {
	dir := t.TempDir()
	b, _ := happyBundle(t, dir)
	// The 12 row's hosts actually map to vps0+vps2 roles.
	c := mutateBundle(t, b, func(a *GateAttempt) {
		if a.Combination == "12" {
			a.Hosts["w1"] = "vps0" // w2 stays vps2
		}
	})
	res := EvaluateGate(c, gateOpts(t, dir))
	if res.Overall == GatePass {
		t.Fatal("wrong pair must fail")
	}
}

// 6: only three combinations.
func TestGateThreeCombinationsOnlyFails(t *testing.T) {
	dir := t.TempDir()
	b, _ := happyBundle(t, dir)
	var kept []GateAttempt
	for _, a := range b.Attempts {
		if a.Combination != "012" {
			kept = append(kept, a)
		}
	}
	b.Attempts = kept
	res := EvaluateGate(b, gateOpts(t, dir))
	if res.Overall == GatePass {
		t.Fatal("three of four combinations must fail")
	}
	if res.Combinations["012"] {
		t.Fatal("012 must be uncovered")
	}
}

// 7: single direction (UL only reaches one physical host) — REAL judge
// output with asymmetric upload bytes.
func TestGateSingleDirectionFails(t *testing.T) {
	dir := t.TempDir()
	b, _ := happyBundle(t, dir)
	// Rebuild the 12 row with w2 UL below the per-host floor.
	jf, _ := buildRealJudgeResult(t, dir, gateFixtureOpts{
		attempt: "a12-1dir", combination: "12",
		roles:     [2]string{"vps1", "vps2"},
		uuid:      "AAA20A02-0002-0002-0002-000000000002",
		w2ULBytes: 500_000, // below 1M floor -> only one UL host
	})
	c := mutateBundle(t, b, func(a *GateAttempt) {
		if a.Combination == "12" {
			a.Judge.ResultFile = jf
		}
	})
	res := EvaluateGate(c, gateOpts(t, dir))
	if res.Overall == GatePass {
		t.Fatal("single-direction serving must fail")
	}
	for _, a := range res.Attempts {
		if a.Combination == "12" && a.ULHosts > 1 {
			t.Fatalf("UL physical hosts want 1, got %d", a.ULHosts)
		}
	}
}

// 8: probe-only second worker (no payload on w2) — REAL judge verdict.
func TestGateProbeOnlyFails(t *testing.T) {
	dir := t.TempDir()
	b, _ := happyBundle(t, dir)
	jf, res := buildRealJudgeResult(t, dir, gateFixtureOpts{
		attempt: "a12-probe", combination: "12",
		roles:       [2]string{"vps1", "vps2"},
		uuid:        "AAA20A02-0002-0002-0002-000000000002",
		w2ProbeOnly: true,
	})
	if res.Verdict == VerdictPass {
		t.Fatalf("fixture: probe-only judge must not PASS (got %s)", res.Verdict)
	}
	c := mutateBundle(t, b, func(a *GateAttempt) {
		if a.Combination == "12" {
			a.Judge.ResultFile = jf
		}
	})
	res2 := EvaluateGate(c, gateOpts(t, dir))
	if res2.Overall == GatePass {
		t.Fatal("probe-only rows must fail the gate")
	}
}

// 9+10: failover without distribution and one-way transit are judge-level
// FAILED verdicts; the gate must reject rows carrying them.
func TestGateFailoverOrTransitJudgeVerdictRejected(t *testing.T) {
	dir := t.TempDir()
	b, _ := happyBundle(t, dir)
	jf, res := buildRealJudgeResult(t, dir, gateFixtureOpts{
		attempt: "a12-tr", combination: "12",
		roles: [2]string{"vps1", "vps2"},
		uuid:  "AAA20A02-0002-0002-0002-000000000002",
	})
	if res.Verdict != VerdictPass {
		t.Fatalf("fixture must start PASS, got %s", res.Verdict)
	}
	// Simulate the R10 one-way-transit record: post-withdraw new flows on
	// the otherwise-passing session (handcrafted mutation of REAL output).
	res.Sessions[0].PostWithdrawNewFlows = 1
	res.Verdict = VerdictFailed
	if err := os.WriteFile(jf, mustMarshal(res), 0o644); err != nil {
		t.Fatal(err)
	}
	c := mutateBundle(t, b, func(a *GateAttempt) {
		if a.Combination == "12" {
			a.Judge.ResultFile = jf
		}
	})
	out := EvaluateGate(c, gateOpts(t, dir))
	if out.Overall == GatePass {
		t.Fatal("transit/failover class verdicts must be rejected")
	}
}

// 11: synthetic-only evidence.
func TestGateSyntheticOnlyFails(t *testing.T) {
	dir := t.TempDir()
	b, _ := happyBundle(t, dir)
	for i := range b.Attempts {
		b.Attempts[i].Synthetic = true
	}
	res := EvaluateGate(b, gateOpts(t, dir))
	if res.Overall == GatePass {
		t.Fatal("synthetic-only evidence must never satisfy the matrix")
	}
}

// 12: published result (persisted true).
func TestGatePublishedResultFails(t *testing.T) {
	dir := t.TempDir()
	b, _ := happyBundle(t, dir)
	c := mutateBundle(t, b, func(a *GateAttempt) {
		a.Client.Persisted = "true"
	})
	res := EvaluateGate(c, gateOpts(t, dir))
	if res.Overall == GatePass {
		t.Fatal("published attempt must fail the gate")
	}
	if res.Gates["G1"].Status == GatePass {
		t.Fatal("G1 must flag the publication")
	}
}

// 13: mixed/reused UUID across rows.
func TestGateUUIDReusedAcrossRowsFails(t *testing.T) {
	dir := t.TempDir()
	b, _ := happyBundle(t, dir)
	shared := b.Attempts[0].UUID
	c := mutateBundle(t, b, func(a *GateAttempt) {
		a.UUID = shared // every row reuses row 1's session UUID
	})
	res := EvaluateGate(c, gateOpts(t, dir))
	if res.Overall == GatePass {
		t.Fatal("UUID reuse across rows must fail")
	}
}

// 13b: mixed sessions inside one attempt window (contamination).
func TestGateMixedSessionsInWindowNotVerified(t *testing.T) {
	dir := t.TempDir()
	b, _ := happyBundle(t, dir)
	// Rebuild a REAL result for the 02 row but inject a second payload
	// session into the same window first (that is what the judge would
	// report when two sessions share a window).
	jf, res := buildRealJudgeResult(t, dir, gateFixtureOpts{
		attempt: "a02-mixed", combination: "02",
		roles: [2]string{"vps0", "vps2"},
		uuid:  "AAA30A03-0003-0003-0003-000000000003",
	})
	// genuine second session in the same file set: append another UUID
	// payload to worker 1's window via a fresh real judge call is complex;
	// mutate the REAL result minimally (second session, bytes>0).
	other := SessionResult{
		UUID:      "BBBB0000-0000-0000-0000-000000000009",
		PerWorker: map[string]WorkerStats{"w1": {DL: 1_500_000}},
	}
	res.Sessions = append(res.Sessions, other)
	if err := os.WriteFile(jf, mustMarshal(res), 0o644); err != nil {
		t.Fatal(err)
	}
	c := mutateBundle(t, b, func(a *GateAttempt) {
		if a.Combination == "02" {
			a.Judge.ResultFile = jf
		}
	})
	out := EvaluateGate(c, gateOpts(t, dir))
	if out.Overall == GatePass {
		t.Fatal("mixed sessions in one attempt window must not verify")
	}
}

// 14a: PASS label without evaluator evidence (file missing).
func TestGateMissingJudgeFileNotVerified(t *testing.T) {
	dir := t.TempDir()
	b, _ := happyBundle(t, dir)
	c := mutateBundle(t, b, func(a *GateAttempt) {
		a.Judge.ResultFile = filepath.Join(dir, "does-not-exist.json")
	})
	res := EvaluateGate(c, gateOpts(t, dir))
	if res.Overall == GatePass {
		t.Fatal("missing judge evidence must not pass")
	}
}

// 14b: a file that merely SAYS PASS with no sessions/reasons at all.
func TestGateBarePassLabelRejected(t *testing.T) {
	dir := t.TempDir()
	b, _ := happyBundle(t, dir)
	fake := filepath.Join(dir, "fake.json")
	if err := os.WriteFile(fake, []byte(`{"Verdict":"PASS"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	c := mutateBundle(t, b, func(a *GateAttempt) {
		a.Judge.ResultFile = fake
	})
	res := EvaluateGate(c, gateOpts(t, dir))
	if res.Overall == GatePass {
		t.Fatal("bare PASS label must be rejected")
	}
}

// 15: lowered thresholds.
func TestGateLoweredThresholdRejected(t *testing.T) {
	dir := t.TempDir()
	b, _ := happyBundle(t, dir)
	c := mutateBundle(t, b, func(a *GateAttempt) {
		a.Judge.MinHosts = 1
		a.Judge.MinBytes = 500_000
	})
	res := EvaluateGate(c, gateOpts(t, dir))
	if res.Overall == GatePass {
		t.Fatal("lowered thresholds must be rejected")
	}
}

// 15b: thresholds not declared at all.
func TestGateUndeclaredThresholdRejected(t *testing.T) {
	dir := t.TempDir()
	b, _ := happyBundle(t, dir)
	c := mutateBundle(t, b, func(a *GateAttempt) {
		a.Judge.MinHosts = 0
		a.Judge.MinBytes = 0
	})
	res := EvaluateGate(c, gateOpts(t, dir))
	if res.Overall == GatePass {
		t.Fatal("undeclared thresholds must be rejected")
	}
}

// Bundle-level negatives (G1/G2/G4/G6).
func TestGateBundleLevelNegatives(t *testing.T) {
	dir := t.TempDir()
	b, _ := happyBundle(t, dir)
	opts := gateOpts(t, dir)

	b.G1.PinnedClientSHA256 = nil
	b.G1.IncidentsResolved = false
	if r := EvaluateGate(b, opts); r.Gates["G1"].Status == GatePass {
		t.Fatal("G1 must flag unpinned client set + unresolved incidents")
	}

	b2, _ := happyBundle(t, dir)
	b2.G2.ParityStatus = "PARTIAL"
	b2.G2.OpenAcceptanceItems = []string{"U-14", "U-15"}
	if r := EvaluateGate(b2, opts); r.Gates["G2"].Status != GateFail {
		t.Fatal("G2 must FAIL on partial parity + open items")
	}

	b3, _ := happyBundle(t, dir)
	b3.G4.Rejoin = ""
	b3.G4.OpenBlockers = []string{"AUD-02 critical"}
	if r := EvaluateGate(b3, opts); r.Gates["G4"].Status != GateFail {
		t.Fatal("G4 must FAIL on open blockers")
	}

	b4, _ := happyBundle(t, dir)
	b4.Candidate.CI.SHA = strings.Repeat("9", 40)
	if r := EvaluateGate(b4, opts); r.Gates["G5"].Status == GatePass {
		t.Fatal("G5 must flag CI not bound to the candidate SHA")
	}

	b5, _ := happyBundle(t, dir)
	b5.G6.OperatorAcceptance = false
	if r := EvaluateGate(b5, opts); r.Gates["G6"].Status == GatePass {
		t.Fatal("G6 must flag missing operator acceptance")
	}
}

func TestGateUniqueEvidenceKeys(t *testing.T) {
	for _, key := range []string{"label", "result"} {
		t.Run(key, func(t *testing.T) {
			dir := t.TempDir()
			b, _ := happyBundle(t, dir)
			if key == "label" {
				b.Attempts[1].Attempt = b.Attempts[0].Attempt
			} else {
				b.Attempts[1].Client.ResultID = b.Attempts[0].Client.ResultID
			}
			res := EvaluateGate(b, gateOpts(t, dir))
			if res.Overall == GatePass || res.Gates["G1"].Status == GatePass || res.Attempts[1].Valid {
				t.Fatalf("accepted reused %s", key)
			}
		})
	}
}

// 16 (V37 §6): 012 with DL served by 0+1 and UL served by 1+2 satisfies
// the union check and the per-direction minimum — it must FAIL because
// every required host must qualify in BOTH directions (three-of-three).
func TestGate012PartialPerDirectionCoverageFails(t *testing.T) {
	dir := t.TempDir()
	b, _ := happyBundle(t, dir)
	uuid := "AAA40A04-0004-0004-0004-000000000004"
	p1 := writeGateMetrics(t, dir, "p012-w1", []string{
		fmt.Sprintf(`{"event":"dl_done","uuid":%q,"bytes":2000000}`, uuid),
	})
	p2 := writeGateMetrics(t, dir, "p012-w2", []string{
		fmt.Sprintf(`{"event":"dl_done","uuid":%q,"bytes":2000000}`, uuid),
		fmt.Sprintf(`{"event":"ul_done","uuid":%q,"bytes":1500000}`, uuid),
	})
	p3 := writeGateMetrics(t, dir, "p012-w3", []string{
		fmt.Sprintf(`{"event":"ul_done","uuid":%q,"bytes":1500000}`, uuid),
	})
	res := Judge(Config{}, ClientInput{ResultID: "rid-p012", DLBytes: 4_000_000, ULBytes: 3_000_000, ExitCode: 0, Persisted: false}, []WorkerInput{
		{ID: "w1", Host: "vps0", File: p1, WithdrawAfterOffset: -1},
		{ID: "w2", Host: "vps1", File: p2, WithdrawAfterOffset: -1},
		{ID: "w3", Host: "vps2", File: p3, WithdrawAfterOffset: -1},
	})
	if res.Verdict != VerdictPass {
		t.Fatalf("fixture judge verdict %s (the judge itself passes 2-per-direction): %+v", res.Verdict, res.Reasons)
	}
	jf := filepath.Join(dir, "p012-judge.json")
	if err := os.WriteFile(jf, mustMarshal(res), 0o644); err != nil {
		t.Fatal(err)
	}
	c := mutateBundle(t, b, func(a *GateAttempt) {
		if a.Combination == "012" {
			a.Judge.ResultFile = jf
		}
	})
	out := EvaluateGate(c, gateOpts(t, dir))
	if out.Overall == GatePass {
		t.Fatal("012 with DL on 0+1 and UL on 1+2 must fail (V37: every required host must qualify in BOTH directions)")
	}
	for _, a := range out.Attempts {
		if a.Combination != "012" {
			continue
		}
		if a.Valid {
			t.Fatal("the partial-coverage 012 row must be invalid")
		}
		joined := strings.Join(a.Reasons, ";")
		if !strings.Contains(joined, "missing from the DL direction set") ||
			!strings.Contains(joined, "missing from the UL direction set") {
			t.Fatalf("per-direction coverage reasons missing: %v", a.Reasons)
		}
	}
}

// 17 (V37 §6): row 02 — the coordinator (fleet role 1) carrying ANY
// measurement payload (here a sub-floor 500_000-byte upload, invisible to
// the union and per-direction checks) must fail the row.
func TestGateRow02CoordinatorPayloadFails(t *testing.T) {
	dir := t.TempDir()
	b, _ := happyBundle(t, dir)
	uuid := "AAA30A03-0003-0003-0003-000000000003"
	q1 := writeGateMetrics(t, dir, "c02-w1", []string{
		fmt.Sprintf(`{"event":"dl_done","uuid":%q,"bytes":2000000}`, uuid),
		fmt.Sprintf(`{"event":"ul_done","uuid":%q,"bytes":1500000}`, uuid),
	})
	q2 := writeGateMetrics(t, dir, "c02-w2", []string{
		fmt.Sprintf(`{"event":"dl_done","uuid":%q,"bytes":2000000}`, uuid),
		fmt.Sprintf(`{"event":"ul_done","uuid":%q,"bytes":1500000}`, uuid),
	})
	qc := writeGateMetrics(t, dir, "c02-wc", []string{
		fmt.Sprintf(`{"event":"ul_done","uuid":%q,"bytes":500000}`, uuid),
	})
	res := Judge(Config{}, ClientInput{ResultID: "rid-c02", DLBytes: 4_000_000, ULBytes: 3_500_000, ExitCode: 0, Persisted: false}, []WorkerInput{
		{ID: "w1", Host: "vps0", File: q1, WithdrawAfterOffset: -1},
		{ID: "w2", Host: "vps2", File: q2, WithdrawAfterOffset: -1},
		{ID: "wc", Host: "vps1", File: qc, WithdrawAfterOffset: -1},
	})
	if res.Verdict != VerdictPass {
		t.Fatalf("fixture judge verdict %s (sub-floor coordinator bytes stay below qualification): %+v", res.Verdict, res.Reasons)
	}
	jf := filepath.Join(dir, "c02-judge.json")
	if err := os.WriteFile(jf, mustMarshal(res), 0o644); err != nil {
		t.Fatal(err)
	}
	c := mutateBundle(t, b, func(a *GateAttempt) {
		if a.Combination == "02" {
			a.Judge.ResultFile = jf
			a.Hosts["wc"] = "vps1"
		}
	})
	out := EvaluateGate(c, gateOpts(t, dir))
	if out.Overall == GatePass {
		t.Fatal("row 02 with coordinator payload must fail (coordinator_payload_bytes == 0)")
	}
	for _, a := range out.Attempts {
		if a.Combination == "02" && a.Valid {
			t.Fatalf("the coordinator-payload 02 row must be invalid: %v", a.Reasons)
		}
	}
}

// 18 (V37 §6): row 02 with the coordinator NOT declared at all — the
// zero-payload claim is unproven, fail-closed.
func TestGateRow02CoordinatorUndeclaredFails(t *testing.T) {
	dir := t.TempDir()
	b, _ := happyBundle(t, dir)
	c := mutateBundle(t, b, func(a *GateAttempt) {
		if a.Combination == "02" {
			delete(a.Hosts, "wc")
		}
	})
	out := EvaluateGate(c, gateOpts(t, dir))
	if out.Overall == GatePass {
		t.Fatal("row 02 without a declared coordinator must fail (zero-payload unproven)")
	}
	for _, a := range out.Attempts {
		if a.Combination != "02" {
			continue
		}
		if a.Valid {
			t.Fatalf("the undeclared-coordinator 02 row must be invalid: %v", a.Reasons)
		}
		if !strings.Contains(strings.Join(a.Reasons, ";"), "zero-payload unproven") {
			t.Fatalf("undeclared-coordinator reason missing: %v", a.Reasons)
		}
	}
}

// 19 (V37 §6): one host ONE BYTE below the per-direction floor
// (999_999 < 1_000_000) no longer qualifies — the attempt fails.
func TestGateHostOneByteBelowFloorFails(t *testing.T) {
	dir := t.TempDir()
	b, _ := happyBundle(t, dir)
	jf, res := buildRealJudgeResult(t, dir, gateFixtureOpts{
		attempt: "a12-1byte", combination: "12",
		roles:     [2]string{"vps1", "vps2"},
		uuid:      "AAA20A02-0002-0002-0002-000000000002",
		w2ULBytes: 999_999,
	})
	if res.Verdict == VerdictPass {
		t.Fatal("fixture: the judge must not pass a one-host UL direction")
	}
	c := mutateBundle(t, b, func(a *GateAttempt) {
		if a.Combination == "12" {
			a.Judge.ResultFile = jf
		}
	})
	out := EvaluateGate(c, gateOpts(t, dir))
	if out.Overall == GatePass {
		t.Fatal("a host one byte below the floor must fail the gate")
	}
	for _, a := range out.Attempts {
		if a.Combination == "12" && a.Valid {
			t.Fatalf("the one-byte-below row must be invalid: %v", a.Reasons)
		}
	}
}

// 20 (V37 §6): host swap after the frozen snapshot — the judge session is
// genuinely served by vps0+vps2 while the frozen attempt mapping still
// declares vps0+vps1; the undeclared contributing host must fail the row.
func TestGateHostSwapAfterSnapshotFails(t *testing.T) {
	dir := t.TempDir()
	b, _ := happyBundle(t, dir)
	jf, res := buildRealJudgeResult(t, dir, gateFixtureOpts{
		attempt: "a01-swap", combination: "01",
		roles: [2]string{"vps0", "vps2"},
		uuid:  "AAA10A01-0001-0001-0001-000000000001",
	})
	if res.Verdict != VerdictPass {
		t.Fatalf("fixture judge verdict %s (judge passes vps0+vps2 on its own): %+v", res.Verdict, res.Reasons)
	}
	c := mutateBundle(t, b, func(a *GateAttempt) {
		if a.Combination == "01" {
			// Hosts stay as frozen (w1->vps0, w2->vps1); the swapped-in
			// vps2 of the actual session is NOT declared.
			a.Judge.ResultFile = jf
		}
	})
	out := EvaluateGate(c, gateOpts(t, dir))
	if out.Overall == GatePass {
		t.Fatal("a host swapped in after the snapshot must fail the gate")
	}
	for _, a := range out.Attempts {
		if a.Combination != "01" {
			continue
		}
		if a.Valid {
			t.Fatalf("the host-swap row must be invalid: %v", a.Reasons)
		}
		if !strings.Contains(strings.Join(a.Reasons, ";"), "not declared in the attempt's host mapping") {
			t.Fatalf("undeclared-host reason missing: %v", a.Reasons)
		}
	}
}
