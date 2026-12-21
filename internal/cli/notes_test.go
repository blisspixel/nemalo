package cli

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/blisspixel/nemalo/internal/library"
)

func writeCLIEPUBWithISBN(t *testing.T, dir, title, isbn string) string {
	t.Helper()
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	h, _ := z.CreateHeader(&zip.FileHeader{Name: "mimetype", Method: zip.Store})
	_, _ = h.Write([]byte("application/epub+zip"))
	files := map[string]string{
		"META-INF/container.xml": `<container xmlns="urn:oasis:names:tc:opendocument:xmlns:container"><rootfiles><rootfile full-path="book.opf" media-type="application/oebps-package+xml"/></rootfiles></container>`,
		"book.opf":               `<package xmlns="http://www.idpf.org/2007/opf"><metadata xmlns:dc="http://purl.org/dc/elements/1.1/" xmlns:opf="http://www.idpf.org/2007/opf"><dc:title>` + title + `</dc:title><dc:language>en</dc:language><dc:identifier opf:scheme="ISBN">` + isbn + `</dc:identifier></metadata><manifest><item id="c" href="chapter.xhtml" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="c"/></spine></package>`,
		"chapter.xhtml":          `<html xmlns="http://www.w3.org/1999/xhtml"><body><p>Hello open loan world.</p></body></html>`,
	}
	for name, body := range files {
		w, _ := z.Create(name)
		_, _ = w.Write([]byte(body))
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, "loan.epub")
	if err := os.WriteFile(p, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestCLINotesAndACSMProtectedLoanProof(t *testing.T) {
	lib := t.TempDir()
	if code, out, _ := execute(t, []string{"library", "init", lib}, nil); code != 0 {
		t.Fatal(code, out)
	}
	epub := writeCLIEPUBWithISBN(t, t.TempDir(), "Loan Book", "978-0-306-40615-7")
	code, out, _ := execute(t, []string{"library", "import", lib, epub, "--apply", "--json"}, nil)
	if code != 0 {
		t.Fatal(code, out)
	}
	var imp struct {
		Data library.ImportResult `json:"data"`
	}
	if err := json.Unmarshal([]byte(out), &imp); err != nil {
		t.Fatal(err)
	}

	// Bookmark and resume offline copy.
	if code, out, _ := execute(t, []string{"bookmark", "enable", lib}, nil); code != 0 {
		t.Fatal(code, out)
	}
	code, out, _ = execute(t, []string{"content", "read", lib, "--root", lib, "--asset", imp.Data.AssetID, "--max-bytes", "5", "--json"}, nil)
	if code != 0 {
		t.Fatal(code, out)
	}
	var readEnv struct {
		Data struct {
			Continuation string `json:"continuation"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(out), &readEnv); err != nil {
		t.Fatal(err)
	}
	if code, out, _ := execute(t, []string{"bookmark", "save", lib, "--asset", imp.Data.AssetID, "--cursor", readEnv.Data.Continuation}, nil); code != 0 {
		t.Fatal(code, out)
	}

	// Protected ACSM loan stub refuses cleanly with error_code unsupported.
	acsm := filepath.Join(t.TempDir(), "protected.acsm")
	if err := os.WriteFile(acsm, []byte(`<fulfillmentToken xmlns="http://ns.adobe.com/adept"><resourceItemInfo/></fulfillmentToken>`), 0o600); err != nil {
		t.Fatal(err)
	}
	code, out, _ = execute(t, []string{"library", "import", lib, acsm, "--apply", "--json"}, nil)
	if code != 1 || !strings.Contains(out, `"error_code":"unsupported"`) || !strings.Contains(out, "ACSM") {
		t.Fatal(code, out)
	}

	// Import corroborated notes export (preview -> apply --plan -> list -> remove).
	exportFile := filepath.Join(t.TempDir(), "libby-notes.json")
	if err := os.WriteFile(exportFile, []byte(`{"readingJourney":{"title":{"text":"Loan Book","isbn":"9780306406157"},"highlights":[{"quote":"Open loan world","note":"Good start"}]}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	notesFile := filepath.Join(t.TempDir(), "notes.json")

	code, out, _ = execute(t, []string{"notes", "import", "--input", exportFile, "--output", notesFile, lib, "--json"}, nil)
	if code != 0 {
		t.Fatal(code, out)
	}
	var prevEnv struct {
		Data library.NotesImportResult `json:"data"`
	}
	if err := json.Unmarshal([]byte(out), &prevEnv); err != nil || prevEnv.Data.Applied || prevEnv.Data.Batch.LinkConfidence != library.LinkConfidenceCorroborated {
		t.Fatal(code, out, err)
	}

	code, out, _ = execute(t, []string{"notes", "import", "--input", exportFile, "--output", notesFile, lib, "--apply", "--plan", prevEnv.Data.Plan}, nil)
	if code != 0 || !strings.Contains(out, "Notes imported") || !strings.Contains(out, imp.Data.AssetID) {
		t.Fatal(code, out)
	}

	code, out, _ = execute(t, []string{"notes", "list", notesFile, lib}, nil)
	if code != 0 || !strings.Contains(out, "held offline in library") || !strings.Contains(out, "Open loan world") {
		t.Fatal(code, out)
	}

	code, out, _ = execute(t, []string{"notes", "remove", notesFile, "--batch", prevEnv.Data.Batch.BatchID, "--json"}, nil)
	if code != 0 || !strings.Contains(out, `"total_batches":0`) {
		t.Fatal(code, out)
	}

	// Bookmark still resumes identically.
	code, out, _ = execute(t, []string{"bookmark", "resume", lib, "--asset", imp.Data.AssetID, "--json"}, nil)
	if code != 0 || !strings.Contains(out, `"status":"restored"`) {
		t.Fatal(code, out)
	}

	if code, out, _ := execute(t, []string{"help", "notes"}, nil); code != 0 || !strings.Contains(out, "notes import") {
		t.Fatal(code, out)
	}
}
