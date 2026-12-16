package swarm

// merge_upload_test.go — F07 regression tests (audit 2026-12-16): the old
// heartbeat merge loop `break`ed once the report list hit the bound, so
// whether an EXISTING session's UploadBytes got updated depended on Go's
// randomized map iteration order. The merge must update every existing
// entry unconditionally and bound only NEW upload-only entries.

import (
	"fmt"
	"testing"
)

func TestMergeUploadBytesUpdatesAllExistingRegardlessOfOrder(t *testing.T) {
	// F07: 16 loss reports (at the bound) + one upload-only UUID + upload
	// entries for existing UUIDs — every existing entry must receive its
	// UploadBytes update no matter the map iteration order. The old
	// `break` dropped updates for whichever entries came after the
	// upload-only UUID in iteration order.
	base := make([]LossSessionReport, 16)
	uploads := map[string]int64{"upload-only-uuid": 700}
	for i := range base {
		id := fmt.Sprintf("loss-uuid-%02d", i)
		base[i] = LossSessionReport{UUID: id, Count: int64(i)}
		uploads[id] = int64(5000 + i)
	}
	for iter := 0; iter < 300; iter++ { // map order varies per iteration
		out := MergeUploadBytesIntoReports(append([]LossSessionReport(nil), base...), uploads, 16)
		// NOTE (audit 2026-12-16): the instructed test body expected 17
		// (16 loss + 1 upload-only), but the mandated helper bounds NEW
		// upload-only entries at the limit — with the 16 loss reports
		// already AT the 16-cap the upload-only entry is skipped by design
		// (TestMergeUploadBytesBoundHoldsForNewEntries locks that bound
		// semantics). The F07 regression point — every EXISTING entry
		// always receives its update regardless of map order — is what the
		// count must not mask: 16 reports, all updated.
		if len(out) != 16 {
			t.Fatalf("iteration %d: expected 16 reports (16 loss at the bound; the upload-only entry is correctly dropped), got %d", iter, len(out))
		}
		for i := range base {
			if out[i].UploadBytes != int64(5000+i) {
				t.Fatalf("iteration %d: report %d lost its UploadBytes update (got %d, want %d) — map-order dependent skip (F07)", iter, i, out[i].UploadBytes, 5000+i)
			}
		}
	}
	// the upload-only entry IS appended when there is room below the
	// bound, and existing updates still land (15 loss + 1 upload-only).
	base15 := append([]LossSessionReport(nil), base[:15]...)
	out15 := MergeUploadBytesIntoReports(base15, uploads, 16)
	if len(out15) != 16 {
		t.Fatalf("expected 16 reports (15 loss + 1 upload-only appended below the bound), got %d", len(out15))
	}
	for i := range base15 {
		if out15[i].UploadBytes != int64(5000+i) {
			t.Fatalf("below-bound report %d lost its UploadBytes update: got %d, want %d", i, out15[i].UploadBytes, 5000+i)
		}
	}
}

func TestMergeUploadBytesBoundHoldsForNewEntries(t *testing.T) {
	base := []LossSessionReport{{UUID: "a"}, {UUID: "b"}}
	uploads := map[string]int64{"a": 10, "new1": 1, "new2": 2, "new3": 3}
	out := MergeUploadBytesIntoReports(base, uploads, 3) // limit 3: a,b + ONE new
	if len(out) != 3 {
		t.Fatalf("limit must bound NEW entries only: got %d", len(out))
	}
	if out[0].UploadBytes != 10 {
		t.Fatalf("existing entry must be updated: %d", out[0].UploadBytes)
	}
}
