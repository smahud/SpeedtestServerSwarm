package attempttimeline

// timeline_test.go — V35 §2 tests: the mandated phase order, explicit
// unknowns, endpoint known-before-contact vs post-response-first-use
// discrimination (and the "response cannot trigger a pre-existing
// connection" rule), two-sided merging, byte cross-checks and the
// synthetic banner. All fixtures are synthetic, clearly labeled.

import (
	"encoding/json"
	"strings"
	"testing"
)

func must(t *testing.T, b Bundle) *Result {
	t.Helper()
	r := Assemble(b)
	if len(r.Integrity) > 0 && t.Failed() {
		t.Logf("integrity: %v", r.Integrity)
	}
	return r
}

func rec(source, side, t, conn, event, host, dst string, a Activity, dl, ul *int64, pos int64) Record {
	return Record{Source: source, Side: side, T: t, Conn: conn, Event: event,
		Host: host, Dst: dst, Activity: a, DLBytes: dl, ULBytes: ul, Pos: pos}
}

func i64(v int64) *int64 { return &v }

// Happy path: candidates -> selection -> first contact -> additional
// connections -> download -> upload -> finalization.
func TestMandatedPhaseOrder(t *testing.T) {
	b := Bundle{
		Attempt: "a1", Client: ClientHeader{Version: "1.2.0.84", SelectionMode: "explicit", ServerID: 75239, ResultID: "r1"},
		ExpectedUUID: "u-1",
		Records: []Record{
			rec("cfg", "client", "2026-12-20T03:00:00Z", "", "server_list", "", "a.example:8080", ActDiscovery, nil, nil, 1),
			rec("cfg", "client", "2026-12-20T03:00:01Z", "", "server_list", "", "b.example:8080", ActDiscovery, nil, nil, 2),
			rec("probe", "client", "2026-12-20T03:00:02Z", "p1", "PING", "a.example-host", "a.example:8080", ActProbe, nil, nil, 3),
			rec("sel", "client", "2026-12-20T03:00:03Z", "", "selected", "", "a.example:8080", ActSelection, nil, nil, 4),
			rec("srv", "server", "2026-12-20T03:00:05Z", "c1", "conn_open", "vpsA", "a.example:8080", ActControl, nil, nil, 10),
			rec("cli", "client", "2026-12-20T03:00:05Z", "c1", "connect", "vpsA", "a.example:8080", ActControl, nil, nil, 10),
			rec("cli", "client", "2026-12-20T03:00:06Z", "c2", "connect", "vpsA", "a.example:8080", ActControl, nil, nil, 11),
			rec("srv", "server", "2026-12-20T03:00:07Z", "c2", "dl_done", "vpsA", "a.example:8080", ActMeasurementDL, i64(2_000_000), nil, 12),
			rec("srv", "server", "2026-12-20T03:00:08Z", "c2", "ul_done", "vpsA", "a.example:8080", ActMeasurementUL, nil, i64(1_500_000), 13),
			rec("cli", "client", "2026-12-20T03:00:09Z", "c3", "result", "", "", ActFinalization, nil, nil, 20),
		},
	}
	r := must(t, b)
	var phases []string
	for _, p := range r.Phases {
		phases = append(phases, p.Phase)
	}
	want := []string{"candidates", "selection", "first_contact", "in_session", "download_phase", "upload_phase", "finalization"}
	if len(phases) != len(want) {
		t.Fatalf("phases %v, want %v", phases, want)
	}
	for i := range want {
		if phases[i] != want[i] {
			t.Fatalf("phase %d = %q, want %q (chain %v)", i, phases[i], want[i], phases)
		}
	}
	if r.EndpointChain.Selected != "a.example:8080" {
		t.Fatalf("selected %q", r.EndpointChain.Selected)
	}
	if r.EndpointChain.FirstContact != "2026-12-20T03:00:05Z" {
		t.Fatalf("first contact %q", r.EndpointChain.FirstContact)
	}
	// Candidates must include BOTH list addresses.
	if len(r.EndpointChain.Candidates) != 2 {
		t.Fatalf("candidates %v", r.EndpointChain.Candidates)
	}
}

// An address NOT in the candidates, first used AFTER a server response:
// known_before_contact=false and causality is temporal-order-only.
func TestPostResponseAddressIsFlaggedNotProven(t *testing.T) {
	b := Bundle{
		Attempt: "a2",
		Records: []Record{
			rec("cfg", "client", "2026-12-20T03:00:00Z", "", "server_list", "", "a.example:8080", ActDiscovery, nil, nil, 1),
			rec("sel", "client", "2026-12-20T03:00:01Z", "", "selected", "", "a.example:8080", ActSelection, nil, nil, 2),
			rec("cli", "client", "2026-12-20T03:00:02Z", "c1", "connect", "vpsA", "a.example:8080", ActControl, nil, nil, 3),
			rec("srv", "server", "2026-12-20T03:00:03Z", "c1", "CAPABILITIES", "vpsA", "a.example:8080", ActResponse, nil, nil, 4),
			// NEW address first used after the response, not a candidate:
			rec("cli", "client", "2026-12-20T03:00:04Z", "c2", "connect", "vpsB", "b-never-seen.example:8080", ActControl, nil, nil, 5),
		},
	}
	r := must(t, b)
	for _, e := range r.Events {
		if e.Dst != nil && *e.Dst == "b-never-seen.example:8080" {
			if e.KnownBeforeContact == nil || *e.KnownBeforeContact {
				t.Fatalf("post-response address must have known_before_contact=false")
			}
			if !strings.Contains(e.CausalityNote, "temporal_order_only") {
				t.Fatalf("causality note must say temporal order only, got %q", e.CausalityNote)
			}
			return
		}
	}
	t.Fatal("event for the new address not found")
}

// The response cannot be the trigger when the connection already
// existed before it.
func TestResponseCannotTriggerPreExistingConnection(t *testing.T) {
	b := Bundle{
		Attempt: "a3",
		Records: []Record{
			rec("cli", "client", "2026-12-20T03:00:02Z", "c1", "connect", "vpsA", "a.example:8080", ActControl, nil, nil, 1),
			rec("cli", "client", "2026-12-20T03:00:02Z", "c2", "connect", "vpsB", "x.example:8080", ActControl, nil, nil, 2),
			// response arrives on c1 AFTER c2 already existed:
			rec("srv", "server", "2026-12-20T03:00:03Z", "c1", "CAPABILITIES", "vpsA", "a.example:8080", ActResponse, nil, nil, 3),
		},
	}
	r := must(t, b)
	for _, e := range r.Events {
		if e.Dst != nil && *e.Dst == "x.example:8080" && e.Conn == "c2" {
			if !strings.Contains(e.CausalityNote, "response_not_trigger") {
				t.Fatalf("want response_not_trigger note, got %q", e.CausalityNote)
			}
			return
		}
	}
	t.Fatal("c2 event not found")
}

// Two-sided merging: the same connection observed by client and server
// merges into ONE event carrying both source positions.
func TestTwoSidedMerge(t *testing.T) {
	b := Bundle{
		Attempt: "a4",
		Records: []Record{
			rec("cli", "client", "2026-12-20T03:00:02Z", "c1", "connect", "vpsA", "a.example:8080", ActControl, nil, nil, 1),
			rec("srv", "server", "2026-12-20T03:00:02Z", "c1", "conn_open", "vpsA", "a.example:8080", ActControl, nil, nil, 5),
		},
	}
	r := must(t, b)
	if len(r.Events) != 1 {
		t.Fatalf("two-sided observations must merge to one event, got %d", len(r.Events))
	}
	if len(r.Events[0].Sources) != 2 {
		t.Fatalf("merged event must carry both source positions, got %v", r.Events[0].Sources)
	}
	if r.TwoSided != 1 || r.Unilateral != 0 {
		t.Fatalf("two_sided=%d unilateral=%d", r.TwoSided, r.Unilateral)
	}
}

// Unknown values stay explicit; byte mismatches are reported, not fixed.
func TestUnknownsExplicitAndMismatchReported(t *testing.T) {
	b := Bundle{
		Attempt: "a5", ExpectedUUID: "u-5",
		Records: []Record{
			rec("cli", "client", "2026-12-20T03:00:02Z", "c1", "connect", "vpsA", "a.example:8080", ActControl, nil, nil, 1),
			rec("srv", "server", "2026-12-20T03:00:03Z", "c1", "dl_done", "vpsA", "a.example:8080", ActMeasurementDL, i64(1_000_000), nil, 2),
			rec("cli", "client", "2026-12-20T03:00:03Z", "c1", "dl_done_cli", "vpsA", "a.example:8080", ActMeasurementDL, i64(1_100_000), nil, 9),
		},
	}
	r := must(t, b)
	foundMismatch := false
	for _, m := range r.Integrity {
		if strings.Contains(m, "mismatch") {
			foundMismatch = true
		}
	}
	if !foundMismatch {
		t.Fatalf("byte mismatch must be reported: %v", r.Integrity)
	}
	if len(r.Unknowns) == 0 {
		t.Fatalf("absent uuid on connection events must be listed as unknown")
	}
	for _, e := range r.Events {
		if e.UUID != nil {
			t.Fatalf("uuid must stay null (unknown), got %q", *e.UUID)
		}
	}
}

// Synthetic bundles are banner-marked and never presented as observations.
func TestSyntheticBanner(t *testing.T) {
	b := Bundle{Attempt: "a6", Synthetic: true, Records: []Record{
		rec("syn", "client", "2026-12-20T03:00:02Z", "c1", "connect", "vpsA", "a.example:8080", ActControl, nil, nil, 1),
	}}
	r := must(t, b)
	if !strings.Contains(r.Banner, "SYNTHETIC") {
		t.Fatalf("banner %q", r.Banner)
	}
	// JSON round trip keeps the banner.
	out, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), "SYNTHETIC") {
		t.Fatal("banner must survive JSON")
	}
}

// Probe connections before the first contact do not move the phase and
// mark their addresses known-before-contact.
func TestProbeAddressesKnownBeforeContact(t *testing.T) {
	b := Bundle{
		Attempt: "a7",
		Records: []Record{
			rec("cli", "client", "2026-12-20T03:00:00Z", "p1", "PING", "vpsA", "a.example:8080", ActProbe, nil, nil, 1),
			rec("cli", "client", "2026-12-20T03:00:02Z", "c1", "connect", "vpsA", "a.example:8080", ActControl, nil, nil, 2),
		},
	}
	r := must(t, b)
	for _, e := range r.Events {
		if e.Dst != nil && *e.Dst == "a.example:8080" && e.Activity == ActControl {
			if e.KnownBeforeContact == nil || !*e.KnownBeforeContact {
				t.Fatal("probed address must be known before first contact")
			}
		}
	}
	for _, a := range r.EndpointChain.Addresses {
		if a.Addr == "a.example:8080" && !a.KnownBeforeContact {
			t.Fatalf("address usage must record known_before_contact for the probed address: %+v", a)
		}
	}
}
