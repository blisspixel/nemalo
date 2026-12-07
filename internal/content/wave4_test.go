package content

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/blisspixel/nemalo/internal/assessment"
)

func TestMaxEPUBUnitsMatchesAssessmentAndCapabilities(t *testing.T) {
	if MaxEPUBUnits != assessment.MaxContentEPUBUnits {
		t.Fatalf("MaxEPUBUnits=%d != assessment.MaxContentEPUBUnits=%d", MaxEPUBUnits, assessment.MaxContentEPUBUnits)
	}
	caps := Available()
	if caps.Budgets == nil {
		t.Fatal("Capabilities.Budgets is nil")
	}
	if caps.Budgets.MaxEPUBUnits != MaxEPUBUnits || caps.Budgets.MaxTotalTextBytes != maxText || caps.Budgets.RequestDeadlineSeconds != 15 {
		t.Fatalf("unexpected budgets: %+v", caps.Budgets)
	}
}

func TestSixHundredUnitEPUBReadableAndCompactUnitsMode(t *testing.T) {
	chapters := make([]string, 600)
	for i := range chapters {
		chapters[i] = fmt.Sprintf("Chapter %03d has unique passage content for verification.", i)
	}
	base := fixture(t, chapters, nil)
	base.Representation = "epub-text/2"

	// 600-unit EPUB lists and reads cleanly.
	uReq := base
	uReq.UnitsOnly = true
	uRes, err := Get(context.Background(), uReq)
	if err != nil {
		t.Fatalf("600-unit EPUB units failed: %v", err)
	}
	if len(uRes.Units) != 600 {
		t.Fatalf("got %d units, want 600", len(uRes.Units))
	}

	// Measure JSON size for all vs selected vs none on a 600-unit book.
	allReq := base
	allReq.Unit, allReq.MaxBytes = 5, 1000
	allRes, err := Get(context.Background(), allReq)
	if err != nil {
		t.Fatal(err)
	}
	selReq := allReq
	selReq.UnitsMode = "selected"
	selRes, err := Get(context.Background(), selReq)
	if err != nil {
		t.Fatal(err)
	}
	noneReq := allReq
	noneReq.UnitsMode = "none"
	noneRes, err := Get(context.Background(), noneReq)
	if err != nil {
		t.Fatal(err)
	}

	allJSON, _ := json.Marshal(allRes)
	selJSON, _ := json.Marshal(selRes)
	noneJSON, _ := json.Marshal(noneRes)
	if len(allRes.Units) != 600 || len(selRes.Units) != 1 || selRes.Units[0].Index != 5 || len(noneRes.Units) != 0 {
		t.Fatalf("units counts: all=%d sel=%d none=%d", len(allRes.Units), len(selRes.Units), len(noneRes.Units))
	}
	if len(selJSON)*10 >= len(allJSON) || len(noneJSON)*10 >= len(allJSON) {
		t.Fatalf("expected >10x JSON reduction: all=%d sel=%d none=%d", len(allJSON), len(selJSON), len(noneJSON))
	}
}

func TestOverBudgetNamesBudgetLimitAndObserved(t *testing.T) {
	// Exceed MaxEPUBUnits (2048) with 2049 tiny spine documents.
	chapters := make([]string, MaxEPUBUnits+1)
	for i := range chapters {
		chapters[i] = "x"
	}
	base := fixture(t, chapters, nil)
	base.Representation = "epub-text/2"
	res, err := Get(context.Background(), base)
	if !errors.Is(err, errBudget) {
		t.Fatalf("got err=%v, want errBudget", err)
	}
	if res.Status != "budget_exceeded" || res.Budget == nil {
		t.Fatalf("expected budget_exceeded with Budget detail, got status=%q budget=%+v", res.Status, res.Budget)
	}
	if res.Budget.Budget != "units" || res.Budget.Limit != MaxEPUBUnits || res.Budget.Observed != MaxEPUBUnits+1 {
		t.Fatalf("unexpected BudgetDetail: %+v", res.Budget)
	}
	if !strings.Contains(err.Error(), "units") || !strings.Contains(err.Error(), fmt.Sprint(MaxEPUBUnits)) {
		t.Fatalf("error did not name budget and limit: %v", err)
	}
}

func TestCrossUnitContinuationCursorMaxBytesAndEndAtBreak(t *testing.T) {
	// 30 units of ~2.5 KB each -> one 64 KiB cross-unit read should pull ~25 units.
	chapters := make([]string, 30)
	para := strings.Repeat("The quick brown fox jumps over the lazy dog. ", 50)
	for i := range chapters {
		chapters[i] = fmt.Sprintf("Unit %02d.\n%s", i, para)
	}
	base := fixture(t, chapters, nil)
	base.Representation = "epub-text/2"

	// 1. Cross-unit read fills close to MaxBytes across multiple units.
	req := base
	req.Unit = 0
	req.MaxBytes = 20000
	req.MaxBytesExplicit = true
	req.CrossUnits = true
	req.UnitsMode = "selected"
	first, err := Get(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if len(first.Ranges) < 5 || len(first.Text) < 18000 || len(first.Text) > 20000 {
		t.Fatalf("cross-unit read got %d bytes over %d ranges", len(first.Text), len(first.Ranges))
	}
	if len(first.Units) != len(first.Ranges) {
		t.Fatalf("selected units count %d != ranges %d", len(first.Units), len(first.Ranges))
	}
	if first.Continuation == "" {
		t.Fatal("expected continuation cursor")
	}

	// 2. Cursor-only continuation inherits MaxBytes (20000) and CrossUnits without passing flags.
	cont := base
	cont.Unit = 0
	cont.Offset = 0
	cont.MaxBytes = 4096 // default when not explicitly passed
	cont.MaxBytesExplicit = false
	cont.CrossUnits = false
	cont.Cursor = first.Continuation
	second, err := Get(context.Background(), cont)
	if err != nil {
		t.Fatal(err)
	}
	if len(second.Text) < 18000 || len(second.Text) > 20000 {
		t.Fatalf("cursor-only continuation forgot max_bytes: got %d bytes", len(second.Text))
	}

	// 3. Explicit --max-bytes overrides cursor's carried size.
	override := cont
	override.MaxBytes = 500
	override.MaxBytesExplicit = true
	third, err := Get(context.Background(), override)
	if err != nil {
		t.Fatal(err)
	}
	if len(third.Text) > 500 {
		t.Fatalf("explicit max_bytes did not override cursor: got %d bytes", len(third.Text))
	}

	// 4. --end-at break avoids mid-word cuts.
	brk := base
	brk.Unit = 0
	brk.MaxBytes = 300
	brk.MaxBytesExplicit = true
	brk.EndAt = "break"
	cut, err := Get(context.Background(), brk)
	if err != nil {
		t.Fatal(err)
	}
	if len(cut.Text) == 0 || len(cut.Text) > 300 {
		t.Fatalf("unexpected cut length: %d", len(cut.Text))
	}
	lastByte := cut.Text[len(cut.Text)-1]
	if lastByte != ' ' && lastByte != '\n' && lastByte != '\t' {
		t.Fatalf("end-at break cut mid-word: tail=%q", cut.Text[max(0, len(cut.Text)-20):])
	}
}
