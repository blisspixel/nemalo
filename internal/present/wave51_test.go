package present

import (
	"strings"
	"testing"

	"github.com/blisspixel/nemalo/internal/acquisition"
	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/config"
	"github.com/blisspixel/nemalo/internal/content"
	"github.com/blisspixel/nemalo/internal/discovery"
	"github.com/blisspixel/nemalo/internal/library"
)

func TestWave51DoctorAndContentLabels(t *testing.T) {
	d := Doctor(app.Doctor{
		Platform: "linux/amd64",
		Go:       "go1.27.5",
		Config:   config.Config{Theme: "dark", Covers: "off"},
	})
	if !strings.Contains(d, "Theme: dark\n") || !strings.Contains(d, "Covers: off\n") || !strings.Contains(d, "Network: default (on)\n") {
		t.Fatalf("doctor missing theme/covers/network:\n%s", d)
	}
	off := false
	dOff := Doctor(app.Doctor{Config: config.Config{Network: &off}})
	if !strings.Contains(dOff, "Network: off\n") {
		t.Fatalf("doctor missing Network: off:\n%s", dOff)
	}
	on := true
	dOn := Doctor(app.Doctor{Config: config.Config{Network: &on}})
	if !strings.Contains(dOn, "Network: on\n") {
		t.Fatalf("doctor missing Network: on:\n%s", dOn)
	}

	c := Content(content.Result{
		Status:  "range_returned",
		Library: "/srv/lib",
		Evidence: &content.Evidence{
			Schema:   "nemalo-evidence/1",
			Kind:     "excerpt",
			Metadata: library.HoldingMetadata{LibraryID: "library:" + strings.Repeat("a", 32)},
		},
	})
	if strings.Count(c, "\nLibrary: ") != 1 || !strings.Contains(c, "\nLibrary ID: library:") {
		t.Fatalf("expected single Library and distinct Library ID label:\n%s", c)
	}
}

func TestWave51CollectionAcquireAndNextCommands(t *testing.T) {
	col := CollectionAcquire(app.CollectionAcquireResult{
		Status: library.CollectionStatusResult{
			Library:  "/srv/my lib",
			Held:     2,
			InReview: 3,
			Items:    make([]library.CollectionItemStatus, 5),
		},
		Intake:     "/srv/intake dir",
		PlanDigest: strings.Repeat("b", 64),
	})
	if !strings.Contains(col, "Items: 5 | held 2 | in review 3 | pending steps 0\n") {
		t.Fatalf("expected split held and in review counts:\n%s", col)
	}

	rest := Restore(library.RestoreResult{
		Library:   "/srv/lib one",
		CleanupID: "cleanup:" + strings.Repeat("1", 32),
		Restore:   1,
	})
	if !strings.Contains(rest, "Next: nemalo library restore '/srv/lib one' --cleanup cleanup:") || !strings.Contains(rest, " --apply") {
		t.Fatalf("expected runnable restore Next command:\n%s", rest)
	}

	nar := NarrationChange(library.NarrationResult{
		Library:   "/srv/lib",
		LibraryID: "library:" + strings.Repeat("2", 32),
		Action:    "retract",
		Plan:      strings.Repeat("c", 64),
		Statement: &library.NarrationDeclarationStatus{ID: "decl-1"},
	})
	if !strings.Contains(nar, "Next: nemalo library narration /srv/lib --retract decl-1 --apply --plan ") {
		t.Fatalf("expected runnable narration retract Next command:\n%s", nar)
	}

	ni := NotesImport(library.NotesImportResult{
		Input:  "/srv/in file.json",
		Output: "/srv/notes.json",
		Plan:   strings.Repeat("d", 64),
	})
	if !strings.Contains(ni, "Next: nemalo notes import --input '/srv/in file.json' --output /srv/notes.json --apply --plan ") {
		t.Fatalf("expected runnable notes import Next command:\n%s", ni)
	}

	ev := discovery.Evaluation{ID: "archive:book", Source: "archive"}
	if got := NextAfterEvaluation(ev, []acquisition.Alternative{{File: "book.m4b", Format: "m4b"}}); got != "Next: nemalo acquire archive:book --file book.m4b --output NEW_DIRECTORY\n" {
		t.Fatalf("expected m4b suggestion, got %q", got)
	}
	evRec := discovery.Evaluation{
		ID:         "archive:audio",
		Source:     "archive",
		Recordings: []discovery.Recording{{Format: "64kbps", Acquirable: true}},
	}
	if got := NextAfterEvaluation(evRec, []acquisition.Alternative{{File: "t01.mp3", Format: "mp3"}}); got != "Next: nemalo acquire archive:audio --recording 64kbps --output NEW_DIRECTORY\n" {
		t.Fatalf("expected recording suggestion, got %q", got)
	}
}
