package content

import (
	"reflect"
	"testing"
)

// Compare the entire response except the units manifest. The delivered
// spine document can differ from both the entry order and its range end.
func checkNavigationUnits(t *testing.T, req Request, selected int) Result {
	t.Helper()
	full := mustGet(t, req)
	if len(full.Units) < 2 {
		t.Fatal("fixture must distinguish compact and full manifests")
	}
	for _, mode := range []string{"selected", "none", "all"} {
		req.UnitsMode = mode
		got := mustGet(t, req)
		want := full
		if mode != "all" {
			want.Units = nil
			if mode == "selected" && selected >= 0 {
				want.Units = []Unit{full.Units[selected]}
			}
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("%s %s: got %d units, want %d and otherwise identical results", req.Representation, mode, len(got.Units), len(want.Units))
		}
	}
	return full
}

func TestNavigationCompactUnitsFollowDeliveredSpineDocument(t *testing.T) {
	req := publishEPUB(t, chapterFiles())
	req.Unit = 2 // Beta begins in document 0 and continues into document 1.
	first := checkNavigationUnits(t, req, 0)
	if first.RangeEnd == nil || first.RangeEnd.Unit != 2 || first.Continuation == "" {
		t.Fatal("fixture lost the multi-document entry")
	}
	req.Cursor, req.Unit, req.Representation = first.Continuation, 0, ""
	checkNavigationUnits(t, req, 1)
}

func TestPageLabelCompactUnitsKeepEveryCandidate(t *testing.T) {
	req := pageRequest(t, pageFiles(pageListNav))
	req.Label = "2"
	dup := checkNavigationUnits(t, req, -1)
	if dup.Status != "ambiguous_label" || len(dup.PageLists) != 1 || len(dup.PageLists[0].Entries) != 2 {
		t.Fatal("fixture lost duplicate labels")
	}
	// The evidence path also preserves the original ambiguous response.
	req.UnitsMode = "none"
	opts := Options{PreserveNavigationManifest: true}
	if preserved, err := GetWithOptions(t.Context(), req, opts); err != nil || !reflect.DeepEqual(preserved, dup) {
		t.Fatal("ambiguous evidence changed", err)
	}
	req.UnitsMode = ""
	req.Label = ""
	for _, candidate := range dup.PageLists[0].Entries {
		req.Cursor = candidate.Reference
		checkNavigationUnits(t, req, 0)
	}
	req.Cursor, req.Label = "", "3"
	checkNavigationUnits(t, req, 1)
	req.UnitsMode = "none"
	if resolved, err := GetWithOptions(t.Context(), req, opts); err != nil || len(resolved.Units) != 0 || resolved.Locator == nil {
		t.Fatal("resolved page evidence lost compact mode", err)
	}
}
