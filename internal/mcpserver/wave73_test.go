package mcpserver

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/jobs"
	"github.com/blisspixel/nemalo/internal/library"
)

func TestWave73AcquisitionStartRejectsLibraryOutput(t *testing.T) {
	lib := t.TempDir()
	if _, err := library.Initialize(context.Background(), lib); err != nil {
		t.Fatal(err)
	}
	store, err := jobs.Open(filepath.Join(t.TempDir(), "jobs"), 2, 4)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close(); _ = store.Wait(context.Background()) })

	service := app.Service{
		Scanner:   cleanScanner{},
		Providers: map[string]app.Searcher{"archive": archiveStub{body: "%PDF-1.7\n%%EOF"}},
	}
	s := connect(t, service, Options{
		Scopes:  []string{lib},
		Write:   true,
		Network: true,
		Jobs:    store,
		Version: "test",
	})

	for _, badOut := range []string{
		filepath.Join(lib, "dl"),
		filepath.Join(lib, ".nemalo", "dl"),
	} {
		res, _ := call(t, s, "acquisition_start", map[string]any{
			"source_id": "archive:demo",
			"file":      "paper.pdf",
			"output":    badOut,
		})
		if !res.IsError {
			t.Fatalf("expected acquisition_start to reject library output %q", badOut)
		}
		if _, statErr := os.Stat(badOut); !errors.Is(statErr, os.ErrNotExist) {
			t.Fatalf("expected rejected output %q not to be created, statErr=%v", badOut, statErr)
		}
	}
}
