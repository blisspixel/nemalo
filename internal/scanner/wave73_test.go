package scanner

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
)

func TestWave73ScannerStatusAndFilenameContainment(t *testing.T) {
	// ClamAV exit 1 with no " FOUND" line stays incomplete rather than triggering quarantine/delete.
	a := Adapter{
		Resolve: func() (string, string, error) { return "clamav", "clamscan", nil },
		Run: func(_ context.Context, _ string, _ []string) (string, int, bool, error) {
			return "LibClamAV Error: failed to load database", 1, false, errors.New("exit 1")
		},
	}
	if r := a.Scan(context.Background(), "/tmp/book.epub"); r.Status != "incomplete" {
		t.Fatalf("expected ClamAV exit 1 without FOUND line to be incomplete, got %q", r.Status)
	}

	// Clean files inside directories named with error/warning/skipped stay clean.
	for _, kind := range []string{"clamav", "defender"} {
		file := filepath.Join(t.TempDir(), "error-warning-skipped", "book.epub")
		out := file + ": OK\nScanned files: 1\nInfected files: 0\n"
		if kind == "defender" {
			out = "Scanning " + file + " found no threats.\r\n"
		}
		adapter := Adapter{
			Resolve: func() (string, string, error) { return kind, "tool", nil },
			Run: func(_ context.Context, _ string, _ []string) (string, int, bool, error) {
				return out, 0, false, nil
			},
		}
		if r := adapter.Scan(context.Background(), file); r.Status != "no_detections_reported" {
			t.Fatalf("%s clean file with error/warning/skipped path returned %q (%+v)", kind, r.Status, r)
		}
	}

	// Bare "found no threats" without the summary line stays incomplete on Defender.
	bareDefender := Adapter{
		Resolve: func() (string, string, error) { return "defender", "MpCmdRun.exe", nil },
		Run: func(_ context.Context, _ string, _ []string) (string, int, bool, error) {
			return "C:\\found no threats\\sample.epub: skipped", 0, false, nil
		},
	}
	if r := bareDefender.Scan(context.Background(), "C:\\found no threats\\sample.epub"); r.Status != "incomplete" {
		t.Fatalf("expected unanchored Defender output to be incomplete, got %q", r.Status)
	}
}
