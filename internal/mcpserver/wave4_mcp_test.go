package mcpserver

import (
	"archive/zip"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/content"
	"github.com/blisspixel/nemalo/internal/library"
)

func TestMCPContentReadUnitsOptionAndCrossUnits(t *testing.T) {
	ctx := context.Background()
	lib, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := library.Initialize(ctx, lib); err != nil {
		t.Fatal(err)
	}
	chapters := make([]string, 40)
	for i := range chapters {
		chapters[i] = fmt.Sprintf("Chapter %02d body text with several words to span chunks cleanly.", i)
	}
	epub := writeChaptersEPUBForMCP(t, filepath.Join(t.TempDir(), "multi.epub"), chapters)
	imp, err := library.Import(ctx, library.ImportRequest{Library: lib, Source: epub, Apply: true})
	if err != nil {
		t.Fatal(err)
	}
	s := connect(t, app.Service{}, Options{Scopes: []string{lib}})

	// Capabilities reports budgets.
	_, capEnv := call(t, s, "content_capabilities", map[string]any{})
	capRaw, _ := json.Marshal(capEnv["data"])
	if !strings.Contains(string(capRaw), `"max_epub_units"`) {
		t.Fatalf("expected budgets in content_capabilities: %s", string(capRaw))
	}

	// Default includes all 40 units.
	_, allEnv := call(t, s, "content_read", map[string]any{"catalog": lib, "root": lib, "asset": imp.AssetID, "unit": 0, "max_bytes": 100})
	allBytes, _ := json.Marshal(allEnv["data"])
	var allRes content.Result
	_ = json.Unmarshal(allBytes, &allRes)
	if len(allRes.Units) != 40 {
		t.Fatalf("default units=%d, want 40", len(allRes.Units))
	}

	// include_units: false omits units.
	_, noneEnv := call(t, s, "content_read", map[string]any{"catalog": lib, "root": lib, "asset": imp.AssetID, "unit": 0, "max_bytes": 100, "include_units": false})
	noneBytes, _ := json.Marshal(noneEnv["data"])
	var noneRes content.Result
	_ = json.Unmarshal(noneBytes, &noneRes)
	if len(noneRes.Units) != 0 || len(noneBytes) >= len(allBytes)/2 {
		t.Fatalf("include_units=false did not shrink payload: units=%d none=%d all=%d", len(noneRes.Units), len(noneBytes), len(allBytes))
	}

	// cross_units + units=selected returns multiple spanned units and only those units.
	_, crossEnv := call(t, s, "content_read", map[string]any{"catalog": lib, "root": lib, "asset": imp.AssetID, "unit": 0, "max_bytes": 500, "cross_units": true, "units": "selected", "end_at": "break"})
	crossBytes, _ := json.Marshal(crossEnv["data"])
	var crossRes content.Result
	_ = json.Unmarshal(crossBytes, &crossRes)
	if len(crossRes.Ranges) < 3 || len(crossRes.Units) != len(crossRes.Ranges) {
		t.Fatalf("cross_units + selected failed: ranges=%d units=%d text=%d", len(crossRes.Ranges), len(crossRes.Units), len(crossRes.Text))
	}
}

func writeChaptersEPUBForMCP(t *testing.T, path string, chapters []string) string {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	add := func(name string, body []byte, store bool) {
		var w interface{ Write([]byte) (int, error) }
		var err error
		if store {
			w, err = zw.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Store})
		} else {
			w, err = zw.Create(name)
		}
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(body); err != nil {
			t.Fatal(err)
		}
	}
	add("mimetype", []byte("application/epub+zip"), true)
	add("META-INF/container.xml", []byte(`<?xml version="1.0"?><container version="1.0" xmlns="urn:oasis:names:tc:opendocument:xmlns:container"><rootfiles><rootfile full-path="book.opf" media-type="application/oebps-package+xml"/></rootfiles></container>`), false)
	var manifest, spine strings.Builder
	for i, ch := range chapters {
		id := "u" + strconv.Itoa(i)
		name := id + ".xhtml"
		manifest.WriteString(`<item id="` + id + `" href="` + name + `" media-type="application/xhtml+xml"/>`)
		spine.WriteString(`<itemref idref="` + id + `"/>`)
		add(name, []byte(`<html xmlns="http://www.w3.org/1999/xhtml"><body><p>`+ch+`</p></body></html>`), false)
	}
	add("book.opf", []byte(`<?xml version="1.0"?><package xmlns="http://www.idpf.org/2007/opf" version="3.0"><metadata xmlns:dc="http://purl.org/dc/elements/1.1/"><dc:title>Book</dc:title><dc:language>en</dc:language></metadata><manifest>`+manifest.String()+`</manifest><spine>`+spine.String()+`</spine></package>`), false)
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	return path
}
