package tui

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/library"
)

func TestStateInitializationReviewAndDispatch(t *testing.T) {
	root := t.TempDir()
	m := newModel(context.Background(), app.New())
	m.Update(tea.KeyPressMsg{Code: '9', Mod: tea.ModAlt})
	if m.mode != "state" {
		t.Fatal("direct state navigation unavailable")
	}
	m.Update(key(tea.KeyF7))
	if m.confirmRoot != "" {
		t.Fatal("empty root entered write review")
	}
	m.input.SetValue(root)
	_, cmd := m.Update(key(tea.KeyEnter))
	if cmd == nil {
		t.Fatal("status unavailable")
	}
	m.Update(cmd())
	if !strings.Contains(m.report, "not initialized") {
		t.Fatal("status hidden", m.report)
	}
	previous := m.report
	m.Update(key(tea.KeyF7))
	if m.confirmRoot != root || !strings.Contains(m.report, "Explicit root: "+root+"\n") || !strings.Contains(m.report, "journal.jsonl") {
		t.Fatal("review lost explicit scope", m.report)
	}
	for _, keyMsg := range []tea.KeyPressMsg{{Code: 'x', Text: "x"}, {Code: '1', Mod: tea.ModAlt}, {Code: tea.KeyTab}, {Code: tea.KeyF6}} {
		m.Update(keyMsg)
	}
	if m.mode != "state" || m.input.Value() != root {
		t.Fatal("review scope changed")
	}
	m.Update(key(tea.KeyPgDown))
	m.Update(key(tea.KeyPgUp))
	if _, err := os.Stat(filepath.Join(root, ".nemalo")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("review mutated root")
	}
	m.Update(key(tea.KeyEscape))
	if m.confirmRoot != "" || m.report != previous || !m.input.Focused() {
		t.Fatal("cancel lost previous state")
	}
	m.Update(key(tea.KeyF7))
	_, cmd = m.Update(key(tea.KeyEnter))
	if cmd == nil || !m.busy || m.confirmRoot != "" {
		t.Fatal("confirmed initialization not dispatched")
	}
	if _, err := os.Stat(filepath.Join(root, ".nemalo")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("write happened outside service command")
	}
	m.Update(cmd())
	if m.busy || !strings.Contains(m.report, "Control state: initialized") || !strings.Contains(m.report, "Content was not imported") {
		t.Fatal("initialization evidence missing", m.report)
	}
	if !m.input.Focused() {
		t.Fatal("completed modal operation left editing disabled")
	}
	_, cmd = m.Update(key(tea.KeyEnter))
	m.Update(cmd())
	if !strings.Contains(m.report, "Journal records: 2") {
		t.Fatal("status not routed to shared state")
	}
	m.Update(key(tea.KeyF7))
	_, cmd = m.Update(key(tea.KeyEnter))
	m.Update(key(tea.KeyEscape))
	if m.busy || !m.input.Focused() {
		t.Fatal("cancelled modal operation left editing disabled")
	}
	m.Update(cmd()) // The cancelled generation cannot replace the current state.
}

func TestStateReviewLayoutAndQuit(t *testing.T) {
	m := newModel(context.Background(), app.New())
	m.switchMode("state")
	m.input.SetValue(filepath.Join(t.TempDir(), strings.Repeat("long folder ", 50)))
	for _, size := range [][2]int{{40, 20}, {80, 24}, {112, 38}} {
		m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		m.Update(key(tea.KeyF7))
		v := m.View().Content
		if lipgloss.Width(v) > size[0] || lipgloss.Height(v) > size[1] {
			t.Fatal("review overflow", size, lipgloss.Width(v), lipgloss.Height(v))
		}
		m.Update(key(tea.KeyF7))
		if m.confirmRoot != "" {
			t.Fatal("second F7 did not return")
		}
	}
	m.Update(key(tea.KeyF7))
	_, cmd := m.Update(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	if cmd == nil {
		t.Fatal("quit blocked by review")
	}
}

func TestStateImportReviewCancelAndApply(t *testing.T) {
	root := t.TempDir()
	if _, err := library.Initialize(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	source := writeStateEPUB(t, t.TempDir())
	m := newModel(context.Background(), app.New())
	m.switchMode("state")
	m.Update(key(tea.KeyF8))
	if m.confirmRoot != "" {
		t.Fatal("empty import entered review")
	}
	m.input.SetValue(root)
	m.Update(key(tea.KeyF8))
	if m.confirmRoot != "" {
		t.Fatal("missing source entered review")
	}
	m.secondary.SetValue(source)
	m.Update(key(tea.KeyF8))
	if m.confirmKind != "import" || m.confirmRoot != root || !strings.Contains(m.report, "Source: "+source+"\n") {
		t.Fatal("import review lost scope", m.report)
	}
	for _, size := range [][2]int{{40, 20}, {80, 24}} {
		m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		view := m.View().Content
		if lipgloss.Width(view) > size[0] || lipgloss.Height(view) > size[1] {
			t.Fatal("import review overflow", size, lipgloss.Width(view), lipgloss.Height(view))
		}
	}
	m.Update(key(tea.KeyF7))
	if m.confirmRoot != "" {
		t.Fatal("cancelled import stayed in review")
	}
	if _, err := os.Stat(filepath.Join(root, ".nemalo", "operations.jsonl")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("cancelled import wrote", err)
	}
	m.Update(key(tea.KeyF8))
	m.Update(key(tea.KeyEscape))
	m.Update(key(tea.KeyF8))
	m.Update(key(tea.KeyF8))
	if m.confirmRoot != "" {
		t.Fatal("second F8 did not return")
	}
	m.Update(key(tea.KeyF8))
	_, cmd := m.Update(key(tea.KeyEnter))
	if cmd == nil || !m.busy || m.confirmRoot != "" {
		t.Fatal("confirmed import not dispatched")
	}
	if _, err := os.Stat(filepath.Join(root, ".nemalo", "operations.jsonl")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("write happened outside service command")
	}
	m.Update(cmd())
	if m.busy || !strings.Contains(m.report, "Status: review") || !strings.Contains(m.report, "Title: Test") {
		t.Fatal("import evidence missing", m.report)
	}
}

func writeStateEPUB(t *testing.T, dir string) string {
	t.Helper()
	files := map[string]string{
		"mimetype":               "application/epub+zip",
		"META-INF/container.xml": `<container xmlns="urn:oasis:names:tc:opendocument:xmlns:container"><rootfiles><rootfile full-path="book.opf" media-type="application/oebps-package+xml"/></rootfiles></container>`,
		"book.opf":               `<package xmlns="http://www.idpf.org/2007/opf"><metadata xmlns:dc="http://purl.org/dc/elements/1.1/"><dc:title>Test</dc:title><dc:language>ja</dc:language></metadata><manifest><item id="c" href="chapter.xhtml" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="c"/></spine></package>`,
		"chapter.xhtml":          `<html xmlns="http://www.w3.org/1999/xhtml"><body><p>Hello</p></body></html>`,
	}
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	header, err := z.CreateHeader(&zip.FileHeader{Name: "mimetype", Method: zip.Store})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := header.Write([]byte(files["mimetype"])); err != nil {
		t.Fatal(err)
	}
	delete(files, "mimetype")
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		entry, err := z.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := entry.Write([]byte(files[name])); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "book.epub")
	if err := os.WriteFile(path, buf.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestStateRescanReviewCancelAndApply(t *testing.T) {
	root := t.TempDir()
	if _, err := library.Initialize(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	if r, err := library.Import(context.Background(), library.ImportRequest{Library: root, Source: writeStateEPUB(t, t.TempDir()), Apply: true}); err != nil || r.Reason != "unscanned" {
		t.Fatal(r, err)
	}
	m := newModel(context.Background(), app.Service{Scanner: tuiScanner("no_detections_reported")})
	m.switchMode("state")
	ctrlR := tea.KeyPressMsg{Code: 'r', Mod: tea.ModCtrl}
	m.Update(ctrlR)
	if m.confirmRoot != "" {
		t.Fatal("empty rescan entered review")
	}
	m.input.SetValue(root)
	m.Update(ctrlR)
	if m.confirmKind != "rescan" || !strings.Contains(m.report, "Rescan review holdings") {
		t.Fatal("missing rescan review", m.report)
	}
	m.Update(ctrlR)
	if m.confirmRoot != "" {
		t.Fatal("second Ctrl+R did not return")
	}
	before, err := os.ReadFile(filepath.Join(root, ".nemalo", "holdings.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	m.Update(ctrlR)
	_, cmd := m.Update(key(tea.KeyEnter))
	if cmd == nil || !m.busy {
		t.Fatal("confirmed rescan not dispatched")
	}
	if after, _ := os.ReadFile(filepath.Join(root, ".nemalo", "holdings.jsonl")); string(after) != string(before) {
		t.Fatal("rescan wrote outside the service command")
	}
	m.Update(cmd())
	if m.busy || !strings.Contains(m.report, "Promoted to checked: 1") {
		t.Fatal("rescan evidence missing", m.report)
	}
}

func TestStateImportOfAPlainFolderIngestsIt(t *testing.T) {
	root, folder := t.TempDir(), t.TempDir()
	if _, err := library.Initialize(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	writeStateEPUB(t, folder)
	m := newModel(context.Background(), app.New())
	m.switchMode("state")
	m.input.SetValue(root)
	m.secondary.SetValue(folder)
	m.Update(key(tea.KeyF8))
	if !strings.Contains(m.report, "A plain folder is ingested") {
		t.Fatal("review does not describe folder ingest", m.report)
	}
	_, cmd := m.Update(key(tea.KeyEnter))
	m.Update(cmd())
	if !strings.Contains(m.report, "Imported: 1") || !strings.Contains(m.report, "Ingest: complete") {
		t.Fatal("folder was not ingested", m.report)
	}
}

func TestStateCleanupPreviewsThenAppliesTheReviewedPlan(t *testing.T) {
	ctx := context.Background()
	root, folder := t.TempDir(), t.TempDir()
	if _, err := library.Initialize(ctx, root); err != nil {
		t.Fatal(err)
	}
	book := writeStateEPUB(t, folder)
	if _, err := library.Import(ctx, library.ImportRequest{Library: root, Source: book, Apply: true}); err != nil {
		t.Fatal(err)
	}
	m := newModel(ctx, app.Service{})
	m.switchMode("state")
	m.input.SetValue(root)
	if cmd := m.requestCleanup(); cmd != nil {
		t.Fatal("cleanup without a source folder")
	}
	m.secondary.SetValue(folder)
	_, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyF9})
	if cmd == nil {
		t.Fatal("F9 did not preview")
	}
	m.Update(cmd())
	if m.confirmKind != "cleanup" || m.cleanupDigest == "" || !strings.Contains(m.report, "Move: 1") || !strings.Contains(m.footer(), "move to holding") {
		t.Fatal("cleanup review", m.status, m.report)
	}
	if _, err := os.Stat(book); err != nil {
		t.Fatal("preview moved the source", err)
	}
	// Escape leaves everything in place.
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if m.confirmKind != "" || m.cleanupDigest != "" {
		t.Fatal("escape kept the review")
	}
	_, cmd = m.Update(tea.KeyPressMsg{Code: tea.KeyF9})
	m.Update(cmd())
	_, cmd = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("enter did not apply")
	}
	m.Update(cmd())
	if !strings.Contains(m.report, "Applied: moved 1") {
		t.Fatal("apply", m.status, m.report)
	}
	if _, err := os.Stat(book); !os.IsNotExist(err) {
		t.Fatal("source not moved")
	}
	// The source field now holds the cleanup ID, so F9 previews undoing it.
	if !strings.HasPrefix(m.secondary.Value(), "cleanup:") {
		t.Fatal("cleanup ID not offered", m.secondary.Value())
	}
	_, cmd = m.Update(tea.KeyPressMsg{Code: tea.KeyF9})
	m.Update(cmd())
	if m.confirmKind != "restore" || !strings.Contains(m.report, "Restore: 1") {
		t.Fatal("restore review", m.status, m.report)
	}
	_, cmd = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m.Update(cmd())
	if _, err := os.Stat(book); err != nil || !strings.Contains(m.report, "-> restored") {
		t.Fatal("restore", err, m.report)
	}
}

func TestAuditOfALibraryDirectoryRunsTheLibraryCheck(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	if _, err := library.Initialize(ctx, root); err != nil {
		t.Fatal(err)
	}
	if _, err := library.Import(ctx, library.ImportRequest{Library: root, Source: writeStateEPUB(t, t.TempDir()), Apply: true}); err != nil {
		t.Fatal(err)
	}
	m := newModel(ctx, app.Service{})
	m.switchMode("audit")
	m.input.SetValue(root)
	cmd := m.start(true)
	if cmd == nil {
		t.Fatal("library check not started without a root")
	}
	m.Update(cmd())
	if !strings.Contains(m.report, "Check: healthy") || !strings.Contains(m.report, "Nothing was changed.") {
		t.Fatal(m.status, m.report)
	}
}

// Ctrl+P with a cleanup ID previews a purge; Escape removes nothing, and Enter
// removes exactly the reviewed held copy while the library keeps its own.
func TestStatePurgePreviewsThenAppliesTheReviewedPlan(t *testing.T) {
	ctx := context.Background()
	root, folder := t.TempDir(), t.TempDir()
	if _, err := library.Initialize(ctx, root); err != nil {
		t.Fatal(err)
	}
	book := writeStateEPUB(t, folder)
	if _, err := library.Import(ctx, library.ImportRequest{Library: root, Source: book, Apply: true}); err != nil {
		t.Fatal(err)
	}
	plan, err := library.Cleanup(ctx, library.CleanupRequest{Library: root, Folder: folder})
	if err != nil {
		t.Fatal(err)
	}
	cleanup, err := library.Cleanup(ctx, library.CleanupRequest{Library: root, Folder: folder, Apply: plan.Digest})
	if err != nil {
		t.Fatal(err)
	}
	held := filepath.Join(cleanup.HoldingArea, "files", filepath.Base(book))
	m := newModel(ctx, app.Service{})
	m.switchMode("state")
	m.input.SetValue(root)
	m.secondary.SetValue(folder)
	if cmd := m.requestPurge(); cmd != nil || !strings.Contains(m.status, "cleanup ID") {
		t.Fatal("purge without a cleanup ID", m.status)
	}
	m.secondary.SetValue(cleanup.CleanupID)
	_, cmd := m.Update(tea.KeyPressMsg{Code: 'p', Mod: tea.ModCtrl})
	if cmd == nil {
		t.Fatal("Ctrl+P did not preview")
	}
	m.Update(cmd())
	if m.confirmKind != "purge" || m.purgeDigest == "" || !strings.Contains(m.report, "Purge: 1") || !strings.Contains(m.footer(), "Enter purge") {
		t.Fatal("purge review", m.status, m.report)
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if _, err := os.Stat(held); err != nil || m.purgeDigest != "" {
		t.Fatal("escape removed or kept the plan", err)
	}
	_, cmd = m.Update(tea.KeyPressMsg{Code: 'p', Mod: tea.ModCtrl})
	m.Update(cmd())
	_, cmd = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m.Update(cmd())
	if _, err := os.Stat(held); !os.IsNotExist(err) || !strings.Contains(m.report, "-> purged") {
		t.Fatal("purge", err, m.report)
	}
	if check, err := library.CheckLibrary(ctx, root); err != nil || !check.Healthy || check.Verified != 1 {
		t.Fatal("the library's copy", check.Issues, err)
	}
}

func TestStateCompactPreviewsThenAppliesAndHomeJournalsLine(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	if _, err := library.Initialize(ctx, root); err != nil {
		t.Fatal(err)
	}
	if _, err := library.Import(ctx, library.ImportRequest{Library: root, Source: writeStateEPUB(t, t.TempDir()), Apply: true}); err != nil {
		t.Fatal(err)
	}
	m := newModel(ctx, app.Service{})
	m.switchMode("state")
	if cmd := m.requestCompact(); cmd != nil || !strings.Contains(m.status, "initialized library folder") {
		t.Fatal("compact without root", m.status)
	}
	m.input.SetValue(root)
	_, cmd := m.Update(tea.KeyPressMsg{Code: 'k', Mod: tea.ModCtrl})
	if cmd == nil {
		t.Fatal("Ctrl+K did not preview")
	}
	m.Update(cmd())
	if m.confirmKind != "compact" || m.compactDigest == "" || !strings.Contains(m.report, "v1 -> v2") || !strings.Contains(m.footer(), "Enter compact") {
		t.Fatalf("compact review unexpected: kind=%q footer=%q\n%s", m.confirmKind, m.footer(), m.report)
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if m.confirmKind != "" || m.compactDigest != "" {
		t.Fatal("escape did not clear compact plan")
	}
	_, cmd = m.Update(tea.KeyPressMsg{Code: 'k', Mod: tea.ModCtrl})
	m.Update(cmd())
	_, cmd = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if cmd == nil || !m.busy {
		t.Fatal("Enter did not apply compact")
	}
	m.Update(cmd())
	if m.busy || !strings.Contains(m.report, "Compacted") || !strings.Contains(m.report, "v1 -> v2") {
		t.Fatalf("compact apply output missing: %s", m.report)
	}
	line, warn := homeJournalsLine([]library.JournalUsage{
		{Name: "operations.jsonl", Bytes: 3774874, LimitBytes: 4194304, Percent: 90, Warning: true},
		{Name: "holdings.jsonl", Bytes: 592, LimitBytes: 8388608, Percent: 1},
	})
	if !warn || !strings.Contains(line, "schema v1") || !strings.Contains(line, "Ctrl+K") {
		t.Fatalf("expected v1 >=90%% warning line, got warn=%t %q", warn, line)
	}
	line2, warn2 := homeJournalsLine([]library.JournalUsage{
		{Name: "operations.jsonl", Bytes: 512, LimitBytes: 64 << 20, Percent: 0, EstimatedRemaining: 40000},
	})
	if warn2 || !strings.Contains(line2, "schema v2") || !strings.Contains(line2, "40000") {
		t.Fatalf("expected v2 healthy line, got warn=%t %q", warn2, line2)
	}
}
