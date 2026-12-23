package tui

import (
	"archive/zip"
	"bytes"
	"context"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/library"
	"github.com/blisspixel/nemalo/internal/present"
	"github.com/blisspixel/nemalo/internal/scanner"
)

type rlNoScan struct{ t *testing.T }

func (s rlNoScan) Scan(context.Context, string) scanner.Result {
	s.t.Fatal("read-only TUI view invoked antivirus scanner")
	return scanner.Result{}
}

func buildWave41EPUB(t *testing.T, dir, filename, title, isbn string) string {
	t.Helper()
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	for _, f := range []struct {
		name  string
		body  string
		store bool
	}{
		{"mimetype", "application/epub+zip", true},
		{"META-INF/container.xml", `<container xmlns="urn:oasis:names:tc:opendocument:xmlns:container"><rootfiles><rootfile full-path="book.opf" media-type="application/oebps-package+xml"/></rootfiles></container>`, false},
		{"book.opf", `<package xmlns="http://www.idpf.org/2007/opf" version="2.0"><metadata xmlns:dc="http://purl.org/dc/elements/1.1/" xmlns:opf="http://www.idpf.org/2007/opf"><dc:title>` + title + `</dc:title><dc:language>en</dc:language><dc:identifier opf:scheme="ISBN">` + isbn + `</dc:identifier></metadata><manifest><item id="c" href="c.xhtml" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="c"/></spine></package>`, false},
		{"c.xhtml", `<html xmlns="http://www.w3.org/1999/xhtml"><body><p>Synthetic text.</p></body></html>`, false},
	} {
		m := zip.Deflate
		if f.store {
			m = zip.Store
		}
		h, err := z.CreateHeader(&zip.FileHeader{Name: f.name, Method: m})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := h.Write([]byte(f.body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, filename)
	if err := os.WriteFile(p, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func snapshotDirBytes(t *testing.T, root string) map[string][]byte {
	t.Helper()
	out := map[string][]byte{}
	err := filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		if d.IsDir() {
			out["dir:"+rel] = nil
			return nil
		}
		b, readErr := os.ReadFile(p)
		if readErr != nil {
			return readErr
		}
		out[rel] = b
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func driveTUIKey(m *model, k string) {
	_, cmd := m.Update(keyPress(k))
	if m.busy && cmd != nil {
		m.Update(cmd())
	}
}

func TestWave41ReadingListAndNotesTUIViewsParityAndReadOnly(t *testing.T) {
	ctx := context.Background()
	lib := t.TempDir()
	if _, err := library.Initialize(ctx, lib); err != nil {
		t.Fatal(err)
	}
	svc := app.Service{Scanner: rlNoScan{t}}

	epubA := buildWave41EPUB(t, t.TempDir(), "a.epub", "Held Offline Book", "978-0-306-40615-7")
	heldA, err := svc.Import(ctx, library.ImportRequest{Library: lib, Source: epubA, Apply: true})
	if err != nil {
		t.Fatal(err)
	}
	epubB := buildWave41EPUB(t, t.TempDir(), "b.epub", "Other Book", "978-0-14-044913-6")
	heldB, err := svc.Import(ctx, library.ImportRequest{Library: lib, Source: epubB, Apply: true})
	if err != nil {
		t.Fatal(err)
	}

	userDir := t.TempDir()
	listPath := filepath.Join(userDir, "reading-list.json")
	if _, err := svc.ReadingListAdd(ctx, library.ReadingListAddRequest{
		Path:    listPath,
		Library: lib,
		Title:   "Held Offline Book",
		AssetID: heldA.AssetID,
		Note:    "Check ch 1",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ReadingListAdd(ctx, library.ReadingListAddRequest{
		Path:       listPath,
		Title:      "External Libby Handoff",
		Provider:   "libby",
		URL:        "https://share.libbyapp.com/title/999",
		Provenance: "Library card search",
	}); err != nil {
		t.Fatal(err)
	}

	notesPath := filepath.Join(userDir, "reading-notes.json")
	koInput := filepath.Join(t.TempDir(), "ko.json")
	if err := os.WriteFile(koInput, []byte(`{
  "title": "Held Offline Book",
  "author": "Ada Writer",
  "isbn": "9780306406157",
  "entries": [
    { "sort": "highlight", "time": 1700000000, "page": 10, "chapter": "Intro", "text": "Corroborated highlight text.", "note": "Good point" }
  ]
}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ImportNotes(ctx, library.NotesImportRequest{Input: koInput, Output: notesPath, Library: lib, Apply: true}); err != nil {
		t.Fatal(err)
	}
	unmatchedInput := filepath.Join(t.TempDir(), "unmatched.json")
	if err := os.WriteFile(unmatchedInput, []byte(`{
  "title": "Other Book Unmatched",
  "entries": [
    { "sort": "note", "page": 2, "note": "Unmatched standalone note" }
  ]
}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ImportNotes(ctx, library.NotesImportRequest{Input: unmatchedInput, Output: notesPath, Library: lib, Apply: true}); err != nil {
		t.Fatal(err)
	}
	_ = heldB

	libBefore := snapshotDirBytes(t, lib)
	userBefore := snapshotDirBytes(t, userDir)

	m := newModel(ctx, svc)
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	if cmd := m.configure(Options{Library: lib}); cmd != nil {
		m.Update(cmd())
	}

	// Keyboard Tab walks cleanly to readinglist and notes (after collections -> revisions).
	for i := 0; i < 30 && m.mode != "readinglist"; i++ {
		driveTUIKey(m, "tab")
	}
	if m.mode != "readinglist" {
		t.Fatalf("Tab navigation failed to reach readinglist; ended at %s", m.mode)
	}
	if m.secondary.Value() != lib {
		t.Fatalf("configure did not prefill library on readinglist: %q", m.secondary.Value())
	}
	m.input.SetValue(listPath)
	driveTUIKey(m, "enter")

	if len(m.entries) != 2 {
		t.Fatalf("expected 2 reading list entries, got %d (%s)", len(m.entries), m.status)
	}
	wantRL, err := svc.ReadingListStatus(ctx, listPath, lib)
	if err != nil {
		t.Fatal(err)
	}
	if m.report != present.ReadingListStatus(wantRL) {
		t.Fatalf("TUI readinglist report differs from CLI presenter:\nGOT:\n%s\nWANT:\n%s", m.report, present.ReadingListStatus(wantRL))
	}

	// Plain-text action states & details & F6 list focus & / filter.
	driveTUIKey(m, "f6")
	if !strings.Contains(m.entries[0].summary, "read offline") || !strings.Contains(m.entries[0].summary, "local held") {
		t.Fatalf("entry 0 summary missing plain-text read offline state: %q", m.entries[0].summary)
	}
	if !strings.Contains(m.entries[1].summary, "open in provider") || !strings.Contains(m.entries[1].summary, "availability unknown") {
		t.Fatalf("entry 1 summary missing plain-text provider handoff state: %q", m.entries[1].summary)
	}
	driveTUIKey(m, "enter")
	if !m.details || !strings.Contains(m.entries[0].detail, "Read offline") {
		t.Fatalf("detail view did not open or lacked status text")
	}
	driveTUIKey(m, "esc")
	driveTUIKey(m, "f5")
	if !m.evidence || !strings.Contains(m.View().Content, "External provider links") {
		t.Fatalf("F5 report view failed for readinglist")
	}
	driveTUIKey(m, "esc")

	// Offline filter narrows to Libby handoff.
	driveTUIKey(m, "/")
	for _, r := range "libby" {
		driveTUIKey(m, string(r))
	}
	driveTUIKey(m, "enter")
	if len(m.entries) != 1 || !strings.Contains(m.entries[0].title, "Libby") {
		t.Fatalf("offline filter unexpected: %+v", m.entries)
	}
	driveTUIKey(m, "f6") // Return to form fields cleanly.

	// Advance via Tab to notes step.
	driveTUIKey(m, "tab")
	if m.mode != "notes" {
		t.Fatalf("expected Tab after readinglist to reach notes, got %s", m.mode)
	}
	if m.secondary.Value() != lib {
		t.Fatalf("configure did not prefill library on notes: %q", m.secondary.Value())
	}
	m.input.SetValue(notesPath)
	driveTUIKey(m, "enter")

	if len(m.entries) != 2 {
		t.Fatalf("expected 2 note batch entries, got %d (%s)", len(m.entries), m.status)
	}
	wantNotes, err := svc.ListNotes(ctx, notesPath, lib)
	if err != nil {
		t.Fatal(err)
	}
	if m.report != present.NotesList(wantNotes) {
		t.Fatalf("TUI notes report differs from CLI presenter:\nGOT:\n%s\nWANT:\n%s", m.report, present.NotesList(wantNotes))
	}
	if !strings.Contains(m.entries[0].detail, "Corroborated (held offline)") || !strings.Contains(m.entries[0].detail, "Corroborated highlight text.") {
		t.Fatalf("notes batch 0 card missing corroborated marker or preview:\n%s", m.entries[0].detail)
	}
	if !strings.Contains(m.entries[1].summary, "unmatched") || !strings.Contains(m.entries[1].detail, "Unmatched standalone note") {
		t.Fatalf("notes batch 1 missing unmatched marker or preview:\n%q\n%s", m.entries[1].summary, m.entries[1].detail)
	}

	// Strict step ordering: readinglist and notes present cleanly via steps().
	if !slices.Contains(steps(), "readinglist") || !slices.Contains(steps(), "notes") {
		t.Fatalf("steps() missing readinglist/notes: %v", steps())
	}

	// Strict read-only invariant: zero bytes added, removed, or modified anywhere.
	if !reflect.DeepEqual(libBefore, snapshotDirBytes(t, lib)) {
		t.Fatal("TUI readinglist/notes mutated library directory")
	}
	if !reflect.DeepEqual(userBefore, snapshotDirBytes(t, userDir)) {
		t.Fatal("TUI readinglist/notes mutated reading list or notes JSON files")
	}
}
