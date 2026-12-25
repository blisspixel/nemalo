package content

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/blisspixel/nemalo/internal/assessment"
	"github.com/blisspixel/nemalo/internal/library"
	"github.com/blisspixel/nemalo/internal/pdftext"
	"github.com/blisspixel/nemalo/internal/pdftext/pdftest"
)

func benchEPUBRequest(tb testing.TB, units int, bodyBytes int) (Request, []byte, library.Asset, string) {
	tb.Helper()
	files := map[string]string{
		"META-INF/container.xml": `<container xmlns="urn:oasis:names:tc:opendocument:xmlns:container"><rootfiles><rootfile full-path="book.opf" media-type="application/oebps-package+xml"/></rootfiles></container>`,
	}
	pad := "Paragraph with benchmark text. "
	if bodyBytes > len(pad) {
		pad = strings.Repeat("word ", bodyBytes/5)
	}
	var manifest, spine strings.Builder
	for i := 0; i < units; i++ {
		name := fmt.Sprintf("unit%04d.xhtml", i)
		files[name] = fmt.Sprintf(`<html><body><p>Unit %04d %s</p></body></html>`, i, pad)
		fmt.Fprintf(&manifest, `<item id="u%d" href="%s" media-type="application/xhtml+xml"/>`, i, name)
		fmt.Fprintf(&spine, `<itemref idref="u%d"/>`, i)
	}
	files["book.opf"] = `<package xmlns="http://www.idpf.org/2007/opf"><metadata><title>Bench</title><language>en</language></metadata><manifest>` + manifest.String() + `</manifest><spine>` + spine.String() + `</spine></package>`
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	f, err := z.CreateHeader(&zip.FileHeader{Name: "mimetype", Method: zip.Store})
	if err != nil {
		tb.Fatal(err)
	}
	if _, err = f.Write([]byte("application/epub+zip")); err != nil {
		tb.Fatal(err)
	}
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		w, err := z.Create(name)
		if err != nil {
			tb.Fatal(err)
		}
		if _, err := w.Write([]byte(files[name])); err != nil {
			tb.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		tb.Fatal(err)
	}
	data := buf.Bytes()
	root := tb.TempDir()
	if err := os.WriteFile(filepath.Join(root, "book.epub"), data, 0o600); err != nil {
		tb.Fatal(err)
	}
	h := sha256.Sum256(data)
	hash := hex.EncodeToString(h[:])
	asset := library.Asset{ID: "sha256:" + hash, SHA256: hash, Bytes: int64(len(data)), Locations: []library.Location{{Path: "book.epub", CandidateKind: "ebook_candidate"}}}
	c := library.Catalog{SchemaVersion: 1, ID: "snapshot:" + strings.Repeat("1", 32), CreatedAt: time.Unix(1, 0).UTC(), RootHint: "unused", Complete: true, Assets: []library.Asset{asset}}
	cb, err := json.Marshal(c)
	if err != nil {
		tb.Fatal(err)
	}
	cat := filepath.Join(tb.TempDir(), "catalog.json")
	if err := os.WriteFile(cat, cb, 0o600); err != nil {
		tb.Fatal(err)
	}
	req := Request{SchemaVersion: 1, Catalog: cat, Root: root, AssetID: asset.ID, MaxBytes: 4096, Representation: "epub-text/2"}
	return req, data, asset, root
}

func benchPDFBytes(tb testing.TB, pages int) []byte {
	tb.Helper()
	texts := make([]string, pages)
	for i := range texts {
		texts[i] = fmt.Sprintf("Page %03d benchmark text body line.", i)
	}
	return pdftest.Pages("0 << /S /D >>", texts...)
}

func BenchmarkStageReadAssetEPUB400(b *testing.B) {
	_, _, asset, root := benchEPUBRequest(b, 400, 200)
	ctx := context.Background()
	for b.Loop() {
		data, status, err := readAsset(ctx, root, "book.epub", asset)
		if err != nil || len(data) == 0 || status != "" {
			b.Fatalf("readAsset: status=%q err=%v", status, err)
		}
	}
}

func BenchmarkStageVisitEPUB100(b *testing.B) {
	_, data, _, _ := benchEPUBRequest(b, 100, 200)
	ctx := context.Background()
	for b.Loop() {
		if _, err := assessment.VisitEPUB(ctx, bytes.NewReader(data), int64(len(data)), func(assessment.EPUBDocument) error { return nil }); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkStageVisitEPUB400(b *testing.B) {
	_, data, _, _ := benchEPUBRequest(b, 400, 200)
	ctx := context.Background()
	for b.Loop() {
		if _, err := assessment.VisitEPUB(ctx, bytes.NewReader(data), int64(len(data)), func(assessment.EPUBDocument) error { return nil }); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkStageLoadEPUBText100(b *testing.B) {
	req, _, _, _ := benchEPUBRequest(b, 100, 200)
	ctx := context.Background()
	for b.Loop() {
		res := Result{SchemaVersion: 1, Limitations: make([]string, 5)}
		docs, _, err := loadEPUBText(ctx, req, &res)
		if err != nil || len(docs) != 100 {
			b.Fatalf("loadEPUBText: docs=%d err=%v", len(docs), err)
		}
	}
}

func BenchmarkStageLoadEPUBText400(b *testing.B) {
	req, _, _, _ := benchEPUBRequest(b, 400, 200)
	ctx := context.Background()
	for b.Loop() {
		res := Result{SchemaVersion: 1, Limitations: make([]string, 5)}
		docs, _, err := loadEPUBText(ctx, req, &res)
		if err != nil || len(docs) != 400 {
			b.Fatalf("loadEPUBText: docs=%d err=%v", len(docs), err)
		}
	}
}

func BenchmarkStageViewTextV2_100(b *testing.B) {
	req, _, _, _ := benchEPUBRequest(b, 100, 200)
	res := Result{SchemaVersion: 1, Limitations: make([]string, 5)}
	docs, _, err := loadEPUBText(context.Background(), req, &res)
	if err != nil {
		b.Fatal(err)
	}
	for b.Loop() {
		v, err := viewTextV2(docs, 0)
		if err != nil || len(v.units) != 100 {
			b.Fatal(err)
		}
	}
}

func BenchmarkStageViewTextV2_400(b *testing.B) {
	req, _, _, _ := benchEPUBRequest(b, 400, 200)
	res := Result{SchemaVersion: 1, Limitations: make([]string, 5)}
	docs, _, err := loadEPUBText(context.Background(), req, &res)
	if err != nil {
		b.Fatal(err)
	}
	for b.Loop() {
		v, err := viewTextV2(docs, 0)
		if err != nil || len(v.units) != 400 {
			b.Fatal(err)
		}
	}
}

func BenchmarkStagePDFExtract50(b *testing.B) {
	data := benchPDFBytes(b, 50)
	ctx := context.Background()
	for b.Loop() {
		doc, err := pdftext.Extract(ctx, data, pdftext.Defaults())
		if err != nil || len(doc.Pages) != 50 {
			b.Fatal(err)
		}
	}
}

func BenchmarkStagePDFExtract500(b *testing.B) {
	data := benchPDFBytes(b, 500)
	ctx := context.Background()
	for b.Loop() {
		doc, err := pdftext.Extract(ctx, data, pdftext.Defaults())
		if err != nil || len(doc.Pages) != 500 {
			b.Fatal(err)
		}
	}
}
