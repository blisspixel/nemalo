package library

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/blisspixel/nemalo/internal/assessment"
	"github.com/blisspixel/nemalo/internal/pdftext/pdftest"
	"github.com/blisspixel/nemalo/internal/safeio"
	"github.com/blisspixel/nemalo/internal/scanner"
)

func TestPlainFolderIsNotAnIntakePacket(t *testing.T) {
	ctx := context.Background()
	libraryRoot := t.TempDir()
	if _, err := Initialize(ctx, libraryRoot); err != nil {
		t.Fatal(err)
	}
	folder := t.TempDir()
	file := filepath.Join(folder, "1342.epub")
	if err := os.WriteFile(file, []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}
	_, err := Import(ctx, ImportRequest{Library: libraryRoot, Source: folder})
	var packet *NotAnIntakePacket
	if !errors.As(err, &packet) || packet.File != file || !strings.Contains(err.Error(), "receipt.json") {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, "notes.pdf"), []byte("%PDF"), 0600); err != nil {
		t.Fatal(err)
	}
	_, err = Import(ctx, ImportRequest{Library: libraryRoot, Source: folder})
	packet = nil
	if !errors.As(err, &packet) || packet.File != "" {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(folder, "notes.pdf")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, "receipt.json"), []byte("{"), 0600); err != nil {
		t.Fatal(err)
	}
	_, err = Import(ctx, ImportRequest{Library: libraryRoot, Source: folder})
	if err == nil || errors.As(err, &packet) || !strings.Contains(err.Error(), "content file") {
		t.Fatal(err)
	}
	empty := t.TempDir()
	if _, err := Import(ctx, ImportRequest{Library: empty, Source: file}); !errors.Is(err, ErrNeedsInit) {
		t.Fatal(err)
	}
}

func TestManagedImportPublicationAuditAndResume(t *testing.T) {
	ctx := context.Background()
	libraryRoot := t.TempDir()
	if _, err := Import(ctx, ImportRequest{Library: libraryRoot, Source: filepath.Join(t.TempDir(), "book.epub"), Apply: true}); err == nil {
		t.Fatal("uninitialized library accepted")
	}
	if _, err := os.Stat(filepath.Join(libraryRoot, ".nemalo")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("import created control state")
	}
	if _, err := Initialize(ctx, libraryRoot); err != nil {
		t.Fatal(err)
	}
	initJournal, err := os.ReadFile(filepath.Join(libraryRoot, ".nemalo", journalName))
	if err != nil {
		t.Fatal(err)
	}
	source := writeEPUB(t, t.TempDir())
	original, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	preview, err := Import(ctx, ImportRequest{Library: libraryRoot, Source: source})
	if err != nil || preview.Applied || preview.Status != "review" || preview.Reason != "unscanned" || preview.Format != "epub" || preview.AssetID == "" {
		t.Fatal(preview, err)
	}
	if _, err := os.Stat(filepath.Join(libraryRoot, ".nemalo", operationsName)); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("preview wrote an operations journal")
	}
	stored, err := Import(ctx, ImportRequest{Library: libraryRoot, Source: source, Apply: true})
	if err != nil || !stored.Applied || stored.AlreadyHeld || stored.Status != "review" || stored.Reason != "unscanned" || stored.Titles[0] != "Test" || stored.Languages[0] != "ja" {
		t.Fatal(stored, err)
	}
	if got, err := os.ReadFile(source); err != nil || !bytes.Equal(got, original) {
		t.Fatal("source changed", err)
	}
	asset := filepath.Join(libraryRoot, filepath.FromSlash(stored.Path))
	if got, err := os.ReadFile(asset); err != nil || !bytes.Equal(got, original) {
		t.Fatal("stored bytes differ", err)
	}
	again, err := Import(ctx, ImportRequest{Library: libraryRoot, Source: source, Apply: true})
	if err != nil || !again.AlreadyHeld {
		t.Fatal(again, err)
	}
	ops, err := os.ReadFile(filepath.Join(libraryRoot, ".nemalo", operationsName))
	if err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(t.TempDir(), "copy.epub")
	if err := os.WriteFile(other, original, 0600); err != nil {
		t.Fatal(err)
	}
	linked, err := Import(ctx, ImportRequest{Library: libraryRoot, Source: other, Apply: true})
	if err != nil || linked.AlreadyHeld || linked.AssetID != stored.AssetID {
		t.Fatal(linked, err)
	}
	lines := strings.Split(strings.TrimSuffix(string(mustRead(t, filepath.Join(libraryRoot, ".nemalo", holdingsName))), "\n"), "\n")
	if len(lines) != 2 {
		t.Fatal(len(lines))
	}
	var latest Holding
	if err := json.Unmarshal([]byte(lines[1]), &latest); err != nil || len(latest.Sources) != 2 || latest.Status != "review" {
		t.Fatal(latest, err)
	}
	audit, err := AuditManaged(ctx, libraryRoot)
	if err == nil || audit.Assets != 1 || len(audit.Findings) != 1 || audit.Findings[0].Status != "review" {
		t.Fatal(audit, err)
	}
	checked, err := Import(ctx, ImportRequest{Library: libraryRoot, Source: source, Apply: true, Scan: true, Scanner: cleanScan{}})
	if err != nil || checked.Status != "checked" || checked.Reason != "checks_and_scan_recorded" || checked.AlreadyHeld {
		t.Fatal(checked, err)
	}
	if _, err := AuditManaged(ctx, libraryRoot); err != nil {
		t.Fatal(err)
	}
	kept, err := Import(ctx, ImportRequest{Library: libraryRoot, Source: source, Apply: true})
	if err != nil || !kept.AlreadyHeld || kept.Status != "checked" {
		t.Fatal("rescanless import downgraded a checked asset", kept, err)
	}
	pdf := filepath.Join(t.TempDir(), "paper.pdf")
	if err := os.WriteFile(pdf, []byte("%PDF-1.7\n%%EOF"), 0600); err != nil {
		t.Fatal(err)
	}
	paper, err := Import(ctx, ImportRequest{Library: libraryRoot, Source: pdf, Apply: true, Scan: true, Scanner: cleanScan{}})
	// A header and end marker alone have no page tree to walk: review.
	if err != nil || paper.Status != "review" || paper.Reason != "needs_review" || paper.Format != "pdf" {
		t.Fatal(paper, err)
	}
	if err := os.Remove(filepath.Join(libraryRoot, filepath.FromSlash(paper.Path))); err != nil {
		t.Fatal(err)
	}
	missing, err := AuditManaged(ctx, libraryRoot)
	if err == nil || missing.Findings[0].Status != "missing" {
		t.Fatal(missing, err)
	}
	packet := t.TempDir()
	packetFile := writeEPUBParagraph(t, packet, "Packet")
	if err := os.Rename(packetFile, filepath.Join(packet, "content.epub")); err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(filepath.Join(packet, "content.epub"))
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(body)
	receipt := map[string]any{"schema_version": 1, "complete": true, "status": "untrusted_intake", "final_url": "https://example.test/book.epub", "transfer": map[string]any{"bytes": len(body), "sha256": hex.EncodeToString(sum[:])}, "intent": map[string]any{"schema_version": 1, "request": map[string]any{"source_id": "archive:demo", "source_file": "book.epub"}, "selection": map[string]any{"rights_statements": []string{"Public domain in the USA."}, "declared_license_urls": []string{"https://example.test/rights"}}}}
	encoded, err := json.Marshal(receipt)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(packet, "receipt.json"), encoded, 0600); err != nil {
		t.Fatal(err)
	}
	imported, err := Import(ctx, ImportRequest{Library: libraryRoot, Source: packet, Apply: true})
	if err != nil || imported.SourceKind != "packet" || imported.AlreadyHeld || imported.Status != "review" || imported.Reason != "unscanned" {
		t.Fatal(imported, err)
	}
	var packetHolding Holding
	packetLines := strings.Split(strings.TrimSuffix(string(mustRead(t, filepath.Join(libraryRoot, ".nemalo", holdingsName))), "\n"), "\n")
	if err := json.Unmarshal([]byte(packetLines[len(packetLines)-1]), &packetHolding); err != nil || packetHolding.Status != "review" || packetHolding.ID == stored.AssetID {
		t.Fatal(packetHolding, err)
	}
	foundPacket := false
	for _, item := range packetHolding.Sources {
		if item.Kind == "packet" && item.SourceID == "archive:demo" && item.DeclaredURL == "https://example.test/book.epub" && len(item.DeclaredRights) == 1 && len(item.DeclaredLicenses) == 1 {
			foundPacket = true
		}
	}
	if !foundPacket {
		t.Fatal(packetHolding)
	}
	bad := bytes.Replace(encoded, []byte(hex.EncodeToString(sum[:])), []byte(strings.Repeat("ab", 32)), 1)
	if err := os.WriteFile(filepath.Join(packet, "receipt.json"), bad, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Import(ctx, ImportRequest{Library: libraryRoot, Source: packet, Apply: true}); err == nil || !strings.Contains(err.Error(), "receipt") {
		t.Fatal(err)
	}
	inside := filepath.Join(libraryRoot, "local.epub")
	if err := os.WriteFile(inside, original, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Import(ctx, ImportRequest{Library: libraryRoot, Source: inside, Apply: true}); err == nil {
		t.Fatal("source inside the library was imported")
	}
	if !bytes.Equal(initJournal, mustRead(t, filepath.Join(libraryRoot, ".nemalo", journalName))) {
		t.Fatal("import changed the initialization journal")
	}
	if _, err := Initialize(ctx, libraryRoot); err != nil {
		t.Fatal(err)
	}
	operations := filepath.Join(libraryRoot, ".nemalo", operationsName)
	preserved := mustRead(t, operations)
	preserved[20] ^= 0x1
	if err := os.WriteFile(operations, preserved, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := LibraryStatus(ctx, libraryRoot); !errors.Is(err, ErrStateReview) {
		t.Fatal(err)
	}
	if _, err := Import(ctx, ImportRequest{Library: libraryRoot, Source: source, Apply: true}); !errors.Is(err, ErrStateReview) {
		t.Fatal(err)
	}
	if !bytes.Equal(preserved, mustRead(t, operations)) {
		t.Fatal("corrupt operations journal was repaired")
	}
	_ = ops
}

func TestImportCrashRecovery(t *testing.T) {
	for _, stage := range []string{"intent", "copied", "linked", "recorded"} {
		t.Run(stage, func(t *testing.T) {
			ctx := context.Background()
			root := t.TempDir()
			if _, err := Initialize(ctx, root); err != nil {
				t.Fatal(err)
			}
			source := writeEPUB(t, t.TempDir())
			before, err := os.ReadFile(source)
			if err != nil {
				t.Fatal(err)
			}
			stop := errors.New("stop after " + stage)
			_, err = importLibrary(ctx, ImportRequest{Library: root, Source: source, Apply: true}, func(got string) error {
				if got == stage {
					return stop
				}
				return nil
			})
			if !errors.Is(err, stop) {
				t.Fatal(err)
			}
			if got, err := os.ReadFile(source); err != nil || !bytes.Equal(got, before) {
				t.Fatal("interrupted import changed the source", err)
			}
			done, err := Import(ctx, ImportRequest{Library: root, Source: source, Apply: true})
			if err != nil || !done.Applied || !done.Resumed || done.Status != "review" {
				t.Fatal(done, err)
			}
			if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(done.Path)+".partial")); !errors.Is(err, os.ErrNotExist) {
				t.Fatal("partial file remained", err)
			}
			if got, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(done.Path))); err != nil || !bytes.Equal(got, before) {
				t.Fatal("resumed bytes differ", err)
			}
		})
	}
}

func TestImportRejectsABusyWriter(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	if _, err := Initialize(ctx, root); err != nil {
		t.Fatal(err)
	}
	source := writeEPUB(t, t.TempDir())
	started, release := make(chan struct{}), make(chan struct{})
	done := make(chan error, 1)
	go func() {
		_, err := importLibrary(ctx, ImportRequest{Library: root, Source: source, Apply: true}, func(stage string) error {
			if stage == "intent" {
				close(started)
				<-release
			}
			return nil
		})
		done <- err
	}()
	<-started
	if _, err := Import(ctx, ImportRequest{Library: root, Source: source, Apply: true}); !errors.Is(err, ErrBusy) {
		t.Fatal(err)
	}
	close(release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

func TestImportRejectsConflictSharedLinksAndBadParents(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	if _, err := Initialize(ctx, root); err != nil {
		t.Fatal(err)
	}
	source := writeEPUB(t, t.TempDir())
	stored, err := Import(ctx, ImportRequest{Library: root, Source: source, Apply: true})
	if err != nil {
		t.Fatal(err)
	}
	ops := filepath.Join(root, ".nemalo", operationsName)
	before := mustRead(t, ops)
	asset := filepath.Join(root, filepath.FromSlash(stored.Path))
	if err := os.Link(asset, asset+".alias"); err != nil {
		t.Fatal(err)
	}
	if _, err := Import(ctx, ImportRequest{Library: root, Source: source, Apply: true}); !errors.Is(err, errStoredObject) {
		t.Fatal(err)
	}
	if !bytes.Equal(before, mustRead(t, ops)) {
		t.Fatal("shared asset started another import")
	}
	if err := os.Remove(asset + ".alias"); err != nil {
		t.Fatal(err)
	}
	original := mustRead(t, asset)
	if err := os.WriteFile(asset, []byte("not-the-book"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Import(ctx, ImportRequest{Library: root, Source: source, Apply: true}); !errors.Is(err, errStoredObject) {
		t.Fatal(err)
	}
	if !bytes.Equal(before, mustRead(t, ops)) || !bytes.Equal([]byte("not-the-book"), mustRead(t, asset)) {
		t.Fatal("conflicting asset was replaced or journaled")
	}
	if err := os.WriteFile(asset, original, 0600); err != nil {
		t.Fatal(err)
	}
	blocked := t.TempDir()
	if _, err := Initialize(ctx, blocked); err != nil {
		t.Fatal(err)
	}
	parent := filepath.Join(blocked, "assets")
	if err := os.WriteFile(parent, []byte("file"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Import(ctx, ImportRequest{Library: blocked, Source: source, Apply: true}); !errors.Is(err, errStoredObject) {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(blocked, ".nemalo", operationsName)); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("store parent failure wrote an intent", err)
	}
	if !bytes.Equal([]byte("file"), mustRead(t, parent)) {
		t.Fatal("non-directory store parent changed")
	}
}

func TestImportDoesNotAdoptASharedPartial(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	if _, err := Initialize(ctx, root); err != nil {
		t.Fatal(err)
	}
	source := writeEPUB(t, t.TempDir())
	stop := errors.New("stop after copy")
	stopped, err := importLibrary(ctx, ImportRequest{Library: root, Source: source, Apply: true}, func(stage string) error {
		if stage == "copied" {
			return stop
		}
		return nil
	})
	if !errors.Is(err, stop) || stopped.Path == "" {
		t.Fatal(stopped, err)
	}
	partial := filepath.Join(root, filepath.FromSlash(stopped.Path)+".partial")
	if err := os.Link(partial, partial+".alias"); err != nil {
		t.Fatal(err)
	}
	if _, err := Import(ctx, ImportRequest{Library: root, Source: source, Apply: true}); !errors.Is(err, errStoredObject) {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(stopped.Path))); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("shared partial was linked into the store", err)
	}
}

func TestImportNamesScanGapsAndRejectsCraftedHoldings(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	if _, err := Initialize(ctx, root); err != nil {
		t.Fatal(err)
	}
	source := writeEPUB(t, t.TempDir())
	scanned, err := Import(ctx, ImportRequest{Library: root, Source: source, Apply: true, Scan: true, Scanner: statusScan{status: "findings"}})
	if err != nil || scanned.Status != "review" || scanned.Reason != "scan_findings" {
		t.Fatal(scanned, err)
	}
	other := filepath.Join(t.TempDir(), "again.epub")
	if err := os.WriteFile(other, mustRead(t, source), 0600); err != nil {
		t.Fatal(err)
	}
	unknown, err := Import(ctx, ImportRequest{Library: root, Source: other, Apply: true, Scan: true, Scanner: statusScan{status: "weird status"}})
	if err != nil || unknown.Reason != "scan_unrecognized" || unknown.Status != "review" {
		t.Fatal(unknown, err)
	}
	holdings := filepath.Join(root, ".nemalo", holdingsName)
	parts := strings.Split(strings.TrimSuffix(string(mustRead(t, holdings)), "\n"), "\n")
	var holding Holding
	if err := json.Unmarshal([]byte(parts[len(parts)-1]), &holding); err != nil {
		t.Fatal(err)
	}
	holding.Sources[0].DeclaredRights = []string{"a\nb"}
	encoded, err := json.Marshal(holding)
	if err != nil {
		t.Fatal(err)
	}
	parts[len(parts)-1] = string(encoded)
	rewritten := []byte(strings.Join(parts, "\n") + "\n")
	if err := os.WriteFile(holdings, rewritten, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := LibraryStatus(ctx, root); !errors.Is(err, ErrStateReview) {
		t.Fatal(err)
	}
	if !bytes.Equal(rewritten, mustRead(t, holdings)) {
		t.Fatal("crafted holding was repaired")
	}
}

func TestPackageIdentifiersDoNotMergeAssets(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	if _, err := Initialize(ctx, root); err != nil {
		t.Fatal(err)
	}
	meta := `<dc:identifier id="isbn" opf:scheme="ISBN">978-0-306-40615-7</dc:identifier><dc:identifier>https://doi.org/10.1000/182</dc:identifier><dc:identifier>https://openlibrary.org/works/OL1W</dc:identifier>`
	first := writeEPUBMetadata(t, t.TempDir(), "Alpha", meta)
	preview, err := Import(ctx, ImportRequest{Library: root, Source: first})
	if err != nil || preview.Applied || !preview.IdentitiesRecorded || len(preview.Identities) != 3 {
		t.Fatal(preview, err)
	}
	if _, err := os.Stat(filepath.Join(root, ".nemalo", operationsName)); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("preview wrote an operations journal", err)
	}
	stored, err := Import(ctx, ImportRequest{Library: root, Source: first, Apply: true})
	if err != nil || !stored.Applied || stored.AlreadyHeld {
		t.Fatal(stored, err)
	}
	roles := map[string]string{}
	for _, item := range stored.Identities {
		roles[item.Role] = item.ID
	}
	if roles["edition"] != "isbn:9780306406157" || roles["publication_version"] != "doi:10.1000/182" || roles["work"] != "openlibrary_work:OL1W" {
		t.Fatal(stored.Identities)
	}
	again, err := Import(ctx, ImportRequest{Library: root, Source: first, Apply: true})
	if err != nil || !again.AlreadyHeld {
		t.Fatal(again, err)
	}
	second := writeEPUBMetadata(t, t.TempDir(), "Beta", meta)
	other, err := Import(ctx, ImportRequest{Library: root, Source: second, Apply: true})
	if err != nil || other.AssetID == "" || other.AssetID == stored.AssetID || len(other.Identities) != len(stored.Identities) {
		t.Fatal(other, err)
	}
	for i := range stored.Identities {
		if other.Identities[i].ID != stored.Identities[i].ID || other.Identities[i].Role != stored.Identities[i].Role {
			t.Fatal("shared package identifiers were not kept on both assets", stored.Identities, other.Identities)
		}
	}
	plain := writeEPUB(t, t.TempDir())
	titleMatch, err := Import(ctx, ImportRequest{Library: root, Source: plain, Apply: true})
	if err != nil || !titleMatch.IdentitiesRecorded || len(titleMatch.Identities) != 0 || titleMatch.AssetID == stored.AssetID {
		t.Fatal(titleMatch, err)
	}
	pdf := filepath.Join(t.TempDir(), "paper.pdf")
	if err := os.WriteFile(pdf, []byte("%PDF-1.7\n%%EOF"), 0600); err != nil {
		t.Fatal(err)
	}
	paper, err := Import(ctx, ImportRequest{Library: root, Source: pdf, Apply: true})
	if err != nil || paper.IdentitiesRecorded || paper.Identities != nil || paper.Format != "pdf" {
		t.Fatal(paper, err)
	}
	holdings := filepath.Join(root, ".nemalo", holdingsName)
	parts := strings.Split(strings.TrimSuffix(string(mustRead(t, holdings)), "\n"), "\n")
	var holding Holding
	if err := json.Unmarshal([]byte(parts[0]), &holding); err != nil {
		t.Fatal(err)
	}
	holding.Identities[0].Role = "recording"
	encoded, err := json.Marshal(holding)
	if err != nil {
		t.Fatal(err)
	}
	parts[0] = string(encoded)
	rewritten := []byte(strings.Join(parts, "\n") + "\n")
	if err := os.WriteFile(holdings, rewritten, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := LibraryStatus(ctx, root); !errors.Is(err, ErrStateReview) {
		t.Fatal(err)
	}
	if !bytes.Equal(rewritten, mustRead(t, holdings)) {
		t.Fatal("crafted identity was repaired")
	}
}

func writeEPUBMetadata(t *testing.T, dir, paragraph, metadata string) string {
	t.Helper()
	files := map[string]string{
		"mimetype":               "application/epub+zip",
		"META-INF/container.xml": `<container xmlns="urn:oasis:names:tc:opendocument:xmlns:container"><rootfiles><rootfile full-path="book.opf" media-type="application/oebps-package+xml"/></rootfiles></container>`,
		"book.opf":               `<package xmlns="http://www.idpf.org/2007/opf" unique-identifier="isbn" xmlns:dc="http://purl.org/dc/elements/1.1/" xmlns:opf="http://www.idpf.org/2007/opf"><metadata><dc:title>Test</dc:title><dc:language>ja</dc:language>` + metadata + `</metadata><manifest><item id="c" href="chapter.xhtml" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="c"/></spine></package>`,
		"chapter.xhtml":          `<html xmlns="http://www.w3.org/1999/xhtml"><body><p>` + paragraph + `</p></body></html>`,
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

func TestSameImportSourceIsIdentityNotAnotherCaseName(t *testing.T) {
	dir := t.TempDir()
	lower := filepath.Join(dir, "book.epub")
	if err := os.WriteFile(lower, []byte("one"), 0600); err != nil {
		t.Fatal(err)
	}
	if !sameImportSource(lower, lower) {
		t.Fatal("same path differed")
	}
	upper := filepath.Join(dir, "BOOK.EPUB")
	if _, err := os.Lstat(upper); err != nil {
		if err := os.WriteFile(upper, []byte("two"), 0600); err != nil {
			t.Fatal(err)
		}
		if sameImportSource(lower, upper) {
			t.Fatal("different files matched")
		}
		return
	}
	if !sameImportSource(lower, upper) {
		t.Fatal("same file with different case did not match")
	}
}

type cleanScan struct{}

func (cleanScan) Scan(context.Context, string) scanner.Result {
	return scanner.Result{Status: "no_detections_reported", ExitCode: 0}
}

type statusScan struct{ status string }

func (s statusScan) Scan(context.Context, string) scanner.Result {
	return scanner.Result{Status: s.status, ExitCode: 1}
}

func writeEPUB(t *testing.T, dir string) string {
	t.Helper()
	return writeEPUBParagraph(t, dir, "Hello")
}

func writeEPUBParagraph(t *testing.T, dir, paragraph string) string {
	t.Helper()
	files := map[string]string{
		"mimetype":               "application/epub+zip",
		"META-INF/container.xml": `<container xmlns="urn:oasis:names:tc:opendocument:xmlns:container"><rootfiles><rootfile full-path="book.opf" media-type="application/oebps-package+xml"/></rootfiles></container>`,
		"book.opf":               `<package xmlns="http://www.idpf.org/2007/opf"><metadata xmlns:dc="http://purl.org/dc/elements/1.1/"><dc:title>Test</dc:title><dc:language>ja</dc:language></metadata><manifest><item id="c" href="chapter.xhtml" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="c"/></spine></package>`,
		"chapter.xhtml":          `<html xmlns="http://www.w3.org/1999/xhtml"><body><p>` + paragraph + `</p></body></html>`,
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
		body := files[name]
		entry, err := z.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := entry.Write([]byte(body)); err != nil {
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

func mustRead(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

var _ assessment.Scanner = cleanScan{}

func TestImportRefusesASourceReachedThroughALink(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	if _, err := Initialize(ctx, root); err != nil {
		t.Fatal(err)
	}
	direct := writeEPUB(t, root)
	if _, err := Import(ctx, ImportRequest{Library: root, Source: direct}); err == nil || !strings.Contains(err.Error(), "outside the library") {
		t.Fatal(err)
	}
	if state, err := LibraryStatus(ctx, root); err != nil || state.Status != "initialized" {
		t.Fatal(state, err)
	}
	alias := filepath.Join(t.TempDir(), "library")
	if err := os.Symlink(root, alias); err != nil {
		t.Skip("symlinks unavailable", err)
	}
	source := writeEPUBParagraph(t, alias, "Through a link")
	if _, err := Import(ctx, ImportRequest{Library: root, Source: source}); err == nil || !strings.Contains(err.Error(), "outside the library") {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, ".nemalo", operationsName)); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("linked source wrote an import", err)
	}
	if state, err := LibraryStatus(ctx, root); err != nil || state.Status != "initialized" {
		t.Fatal(state, err)
	}
	// Direct symlink to a file inside the library names the link and containment.
	insideLink := filepath.Join(t.TempDir(), "linked-inside.epub")
	if err := os.Symlink(direct, insideLink); err != nil {
		t.Skip("file symlinks unavailable", err)
	}
	if _, err := Import(ctx, ImportRequest{Library: root, Source: insideLink}); err == nil || !strings.Contains(err.Error(), "link") || !strings.Contains(err.Error(), "inside the library") {
		t.Fatalf("inside link error = %v, want link and inside the library", err)
	}
	// Direct symlink to a file outside the library names the link without blaming containment.
	outside := writeEPUBParagraph(t, t.TempDir(), "Outside")
	outsideLink := filepath.Join(t.TempDir(), "linked-outside.epub")
	if err := os.Symlink(outside, outsideLink); err != nil {
		t.Skip("file symlinks unavailable", err)
	}
	if _, err := Import(ctx, ImportRequest{Library: root, Source: outsideLink}); err == nil || !strings.Contains(err.Error(), "link") || strings.Contains(err.Error(), "inside the library") {
		t.Fatalf("outside link error = %v, want link refusal without inside the library", err)
	}
}

// An import that would not fit is refused before any journal entry or copy.
func TestImportRefusesWhatWouldNotFit(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	if _, err := Initialize(ctx, root); err != nil {
		t.Fatal(err)
	}
	before, _ := os.ReadFile(filepath.Join(root, ".nemalo", "journal.jsonl"))
	saved := safeio.FreeSpace
	safeio.FreeSpace = func(string, *os.Root) (int64, error) { return 1 << 20, nil }
	t.Cleanup(func() { safeio.FreeSpace = saved })
	if _, err := Import(ctx, ImportRequest{Library: root, Source: writeEPUB(t, t.TempDir()), Apply: true}); !errors.Is(err, safeio.ErrNoSpace) {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, ".nemalo", "operations.jsonl")); !os.IsNotExist(err) {
		t.Fatal("a refused import wrote an operation", err)
	}
	if after, _ := os.ReadFile(filepath.Join(root, ".nemalo", "journal.jsonl")); string(after) != string(before) {
		t.Fatal("journal changed")
	}
	_ = filepath.WalkDir(filepath.Join(root, "assets"), func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			t.Fatal("a refused import stored bytes", p)
		}
		return nil
	})
}

// A PDF is checked like an EPUB once its page tree was walked and its active
// content examined and empty; a script keeps it in review. A PDF held before
// that policy is assessed again by rescan.
func TestPDFCheckedPolicy(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	if _, err := Initialize(ctx, root); err != nil {
		t.Fatal(err)
	}
	write := func(name string, data []byte) string {
		p := filepath.Join(t.TempDir(), name)
		if err := os.WriteFile(p, data, 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	clean, err := Import(ctx, ImportRequest{Library: root, Source: write("paper.pdf", pdftest.Pages("", "Page one.")), Apply: true, Scan: true, Scanner: cleanScan{}})
	if err != nil || clean.Status != "checked" || clean.Reason != "checks_and_scan_recorded" {
		t.Fatal(clean.Status, clean.Reason, err)
	}
	script := pdftest.Build("<< /Type /Catalog /Pages 2 0 R /OpenAction << /S /JavaScript /JS (app.alert(1)) >> >>", "<< /Type /Pages /Kids [3 0 R] /Count 1 >>", "<< /Type /Page /Parent 2 0 R >>")
	active, err := Import(ctx, ImportRequest{Library: root, Source: write("active.pdf", script), Apply: true, Scan: true, Scanner: cleanScan{}})
	if err != nil || active.Status != "review" || !slices.Contains(active.Findings, "pdf_javascript") {
		t.Fatal(active.Status, active.Reason, active.Findings, err)
	}
	unscanned, err := Import(ctx, ImportRequest{Library: root, Source: write("later.pdf", pdftest.Pages("", "Later.")), Apply: true})
	if err != nil || unscanned.Status != "review" || unscanned.Reason != "unscanned" {
		t.Fatal(unscanned.Status, unscanned.Reason, err)
	}
	r, err := Rescan(ctx, RescanRequest{Library: root, Apply: true, Scanner: cleanScan{}})
	if err != nil || r.Promoted != 1 {
		t.Fatal(r, err)
	}
	if c, err := CheckLibrary(ctx, root); err != nil && c.Checked != 2 {
		t.Fatal(c, err)
	}
}

// A PDF held by an earlier version, when PDFs could not be checked, carries
// format_not_checked_for_publication; rescan assesses and promotes it.
func TestRescanPromotesAPDFHeldBeforeThePolicy(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	if _, err := Initialize(ctx, root); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(t.TempDir(), "old.pdf")
	if err := os.WriteFile(p, pdftest.Pages("", "Old."), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Import(ctx, ImportRequest{Library: root, Source: p, Apply: true}); err != nil {
		t.Fatal(err)
	}
	// This is a pre-binding library, not a modified current record whose
	// journal would correctly reject a different holding hash.
	rewriteImportOperations(t, root, func(event *operation) {
		event.ImportSourceSHA256, event.ImportHoldingSHA256 = "", ""
	})
	for _, name := range []string{operationsName, holdingsName} {
		file := filepath.Join(root, ".nemalo", name)
		b, _ := os.ReadFile(file)
		old := bytes.ReplaceAll(b, []byte(`"reason":"unscanned"`), []byte(`"reason":"format_not_checked_for_publication"`))
		if bytes.Equal(old, b) {
			t.Fatal("fixture did not record the old reason", name)
		}
		if err := os.WriteFile(file, old, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	r, err := Rescan(ctx, RescanRequest{Library: root, Apply: true, Scanner: cleanScan{}})
	if err != nil || r.Promoted != 1 || len(r.Skipped) != 0 {
		t.Fatal(r, err)
	}
}

// An MP3 whose frames were indexed without damage or truncation, with a
// clean scan, is checked; a damaged one stays in review.
func TestMP3CheckedPolicy(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	if _, err := Initialize(ctx, root); err != nil {
		t.Fatal(err)
	}
	write := func(name string, data []byte) string {
		p := filepath.Join(t.TempDir(), name)
		if err := os.WriteFile(p, data, 0o600); err != nil {
			t.Fatal(err)
		}
		return p
	}
	clean, err := Import(ctx, ImportRequest{Library: root, Source: write("track.mp3", mp3Track(60)), Apply: true, Scan: true, Scanner: cleanScan{}})
	if err != nil || clean.Status != "checked" || clean.Reason != "checks_and_scan_recorded" {
		t.Fatal(clean.Status, clean.Reason, clean.Findings, err)
	}
	damaged := append(append(mp3Track(20), bytes.Repeat([]byte{0x11}, 300)...), mp3Track(20)...)
	bad, err := Import(ctx, ImportRequest{Library: root, Source: write("damaged.mp3", damaged), Apply: true, Scan: true, Scanner: cleanScan{}})
	if err != nil || bad.Status != "review" || !slices.Contains(bad.Findings, "mp3_unindexed_regions_between_frames") {
		t.Fatal(bad.Status, bad.Reason, bad.Findings, err)
	}
}

// An apply that names a preview's plan writes only when the source and its
// assessment still give that plan; otherwise nothing is written.
func TestImportPlanBindsAnApplyToItsPreview(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	if _, err := Initialize(ctx, root); err != nil {
		t.Fatal(err)
	}
	source := writeEPUB(t, t.TempDir())
	preview, err := Import(ctx, ImportRequest{Library: root, Source: source})
	if err != nil || !validHash(preview.Plan) || preview.Applied {
		t.Fatal(preview.Plan, err)
	}
	again, _ := Import(ctx, ImportRequest{Library: root, Source: source})
	if again.Plan != preview.Plan {
		t.Fatal("a repeated preview gave another plan")
	}
	ops := filepath.Join(root, ".nemalo", operationsName)
	for name, req := range map[string]ImportRequest{
		"forged plan":         {Library: root, Source: source, Apply: true, Plan: strings.Repeat("0", 64)},
		"another scan choice": {Library: root, Source: source, Apply: true, Scan: true, Scanner: cleanScan{}, Plan: preview.Plan},
	} {
		if _, err := Import(ctx, req); !errors.Is(err, ErrPlanChanged) {
			t.Fatal(name, err)
		}
		if _, err := os.Stat(ops); !os.IsNotExist(err) {
			t.Fatal(name, "a refused plan wrote an operation")
		}
	}
	// The source changes after the preview.
	changed := writeEPUBMetadata(t, filepath.Dir(source), "Changed paragraph.", "")
	if changed != source {
		t.Fatal("fixture wrote another path", changed)
	}
	stale, err := Import(ctx, ImportRequest{Library: root, Source: source, Apply: true, Plan: preview.Plan})
	if !errors.Is(err, ErrPlanChanged) || stale.Plan != "" {
		t.Fatal("a changed source applied an old plan, or offered a new one", stale.Plan, err)
	}
	fresh, _ := Import(ctx, ImportRequest{Library: root, Source: source})
	done, err := Import(ctx, ImportRequest{Library: root, Source: source, Apply: true, Plan: fresh.Plan})
	if err != nil || !done.Applied || done.Plan != fresh.Plan {
		t.Fatal(done, err)
	}
}

// A language filter matches the declared base language across forms and
// counts the holdings that declare none, rather than dropping them unseen.
func TestHoldingsLanguageFilterMatchesBaseLanguages(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	if _, err := Initialize(ctx, root); err != nil {
		t.Fatal(err)
	}
	put := func(path string) {
		if _, err := Import(ctx, ImportRequest{Library: root, Source: path, Apply: true}); err != nil {
			t.Fatal(err)
		}
	}
	put(writeEPUBMetadata(t, t.TempDir(), "Japanese only.", ""))
	put(writeEPUBMetadata(t, t.TempDir(), "Also English.", "<dc:language>en-US</dc:language>"))
	track := filepath.Join(t.TempDir(), "track.mp3")
	if err := os.WriteFile(track, mp3Track(20), 0o600); err != nil {
		t.Fatal(err)
	}
	put(track)
	for want, total := range map[string]int{"eng": 1, "en": 1, "EN-gb": 1, "ja": 2, "jpn": 2, "fr": 0} {
		p, err := FindManagedFiltered(ctx, root, ManagedFilter{Format: "all", Status: "all", Language: want, Limit: 10})
		if err != nil || p.Total != total || p.LanguageUnknown != 1 || len(p.Holdings) != total {
			t.Fatal(want, p.Total, p.LanguageUnknown, err)
		}
	}
	if _, err := FindManagedFiltered(ctx, root, ManagedFilter{Format: "all", Status: "all", Language: "English", Limit: 10}); err == nil {
		t.Fatal("free text accepted as a language filter")
	}
	if p, err := FindManagedFiltered(ctx, root, ManagedFilter{Format: "all", Status: "all", Limit: 10}); err != nil || p.Total != 3 || p.LanguageUnknown != 0 || p.Language != "" {
		t.Fatal(p, err)
	}
}

func TestImportWriteOutcomeDistinguishesPreviewFirstApplyAndAlreadyHeldNoOp(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	if _, err := Initialize(ctx, root); err != nil {
		t.Fatal(err)
	}
	source := writeEPUB(t, t.TempDir())

	preview, err := Import(ctx, ImportRequest{Library: root, Source: source})
	if err != nil || preview.Applied || preview.WriteOutcome != ImportWritePreview || preview.Durability != importDurability() {
		t.Fatal(preview, err)
	}

	first, err := Import(ctx, ImportRequest{Library: root, Source: source, Apply: true})
	if err != nil || !first.Applied || first.AlreadyHeld || first.WriteOutcome != ImportWriteWritten || first.Durability != importDurability() {
		t.Fatal(first, err)
	}

	opsPath := filepath.Join(root, ".nemalo", operationsName)
	holdingsPath := filepath.Join(root, ".nemalo", holdingsName)
	opsBefore := mustRead(t, opsPath)
	holdingsBefore := mustRead(t, holdingsPath)
	storedPath := filepath.Join(root, filepath.FromSlash(first.Path))
	infoBefore, err := os.Stat(storedPath)
	if err != nil {
		t.Fatal(err)
	}

	repeat, err := Import(ctx, ImportRequest{Library: root, Source: source, Apply: true})
	if err != nil || !repeat.Applied || !repeat.AlreadyHeld || repeat.WriteOutcome != ImportWriteNoOpAlreadyHeld || repeat.Durability != importDurability() {
		t.Fatal(repeat, err)
	}
	if !bytes.Equal(opsBefore, mustRead(t, opsPath)) {
		t.Fatal("already-held repeat wrote to operations.jsonl")
	}
	if !bytes.Equal(holdingsBefore, mustRead(t, holdingsPath)) {
		t.Fatal("already-held repeat wrote to holdings.jsonl")
	}
	infoAfter, err := os.Stat(storedPath)
	if err != nil || infoAfter.Size() != infoBefore.Size() || !infoAfter.ModTime().Equal(infoBefore.ModTime()) {
		t.Fatal("already-held repeat modified stored object", infoAfter, err)
	}

	// Nonexclusive stored object (an interrupted copy/link holding a .partial
	// hard link to the final stored file) is rematerialized and reports written.
	partialLink := storedPath + ".partial"
	if err := os.Link(storedPath, partialLink); err != nil {
		t.Fatal(err)
	}
	remat, err := Import(ctx, ImportRequest{Library: root, Source: source, Apply: true})
	if err != nil || !remat.Applied || !remat.AlreadyHeld || remat.WriteOutcome != ImportWriteWritten {
		t.Fatal(remat, err)
	}
	if _, err := os.Stat(partialLink); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("rematerialization left .partial behind", err)
	}
	if !bytes.Equal(opsBefore, mustRead(t, opsPath)) || !bytes.Equal(holdingsBefore, mustRead(t, holdingsPath)) {
		t.Fatal("nonexclusive rematerialization rewrote journals")
	}
	rematStore, err := safeio.OpenRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	defer rematStore.Close()
	if links, err := regularLinkCount(rematStore, first.Path); err != nil || links != 1 {
		t.Fatal("rematerialized object is still nonexclusive", links, err)
	}

	failed, err := Import(ctx, ImportRequest{Library: root, Source: source, Apply: true, Plan: strings.Repeat("0", 64)})
	if !errors.Is(err, ErrPlanChanged) || failed.Applied || failed.WriteOutcome != ImportWriteNotCompleted {
		t.Fatal(failed, err)
	}
}
