package app

import (
	"archive/zip"
	"bytes"
	"context"
	"slices"
	"testing"

	"github.com/blisspixel/nemalo/internal/content"
	"github.com/blisspixel/nemalo/internal/library"
)

func multiUnitMorganEPUB() []byte {
	files := map[string]string{
		"META-INF/container.xml": `<container xmlns="urn:oasis:names:tc:opendocument:xmlns:container"><rootfiles><rootfile full-path="book.opf" media-type="application/oebps-package+xml"/></rootfiles></container>`,
		"book.opf":               `<package xmlns="http://www.idpf.org/2007/opf"><metadata><title>Morgan Two</title><language>en</language></metadata><manifest><item id="u0" href="u0.xhtml" media-type="application/xhtml+xml"/><item id="u1" href="u1.xhtml" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="u0"/><itemref idref="u1"/></spine></package>`,
		"u0.xhtml":               `<html xmlns="http://www.w3.org/1999/xhtml"><body><p>First chapter by Morgan.</p></body></html>`,
		"u1.xhtml":               `<html xmlns="http://www.w3.org/1999/xhtml"><body><p>Second chapter by Morgan.</p></body></html>`,
	}
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	f, _ := z.CreateHeader(&zip.FileHeader{Name: "mimetype", Method: zip.Store})
	_, _ = f.Write([]byte("application/epub+zip"))
	for _, name := range []string{"META-INF/container.xml", "book.opf", "u0.xhtml", "u1.xhtml"} {
		w, _ := z.Create(name)
		_, _ = w.Write([]byte(files[name]))
	}
	_ = z.Close()
	return buf.Bytes()
}

func TestWave73SearchPassagesEmitsContinuationOnHitLimit(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	if _, err := library.Initialize(ctx, root); err != nil {
		t.Fatal(err)
	}
	held := holdAppBook(t, ctx, root, "two.epub", multiUnitMorganEPUB())
	if held.AssetID == "" {
		t.Fatal("expected imported asset ID")
	}
	s := Service{}
	p1, err := s.SearchPassages(ctx, PassageRequest{Library: root, Query: "Morgan", Limit: 1})
	if err != nil {
		t.Fatalf("first SearchPassages error: %v", err)
	}
	if len(p1.Hits) != 1 || p1.Continuation == "" || p1.Complete {
		t.Fatalf("expected 1 hit with continuation and Complete=false, got %+v", p1)
	}
	p2, err := s.SearchPassages(ctx, PassageRequest{Library: root, Query: "Morgan", Limit: 1, Continuation: p1.Continuation})
	if err != nil {
		t.Fatalf("second SearchPassages error: %v", err)
	}
	if len(p2.Hits) != 1 || p2.Hits[0].Unit != 1 {
		t.Fatalf("expected second page to hit unit 1, got %+v", p2.Hits)
	}
}

func TestWave73EvidenceCoverageReturnedUnitsPopulated(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	if _, err := library.Initialize(ctx, root); err != nil {
		t.Fatal(err)
	}
	held := holdAppBook(t, ctx, root, "two.epub", multiUnitMorganEPUB())
	out, err := Service{}.Content(ctx, content.Request{
		SchemaVersion:  1,
		Catalog:        root,
		Root:           root,
		AssetID:        held.AssetID,
		Representation: "epub-text/2",
		MaxBytes:       65536,
		CrossUnits:     true,
		Evidence:       true,
	})
	if err != nil {
		t.Fatalf("Content with Evidence failed: %v", err)
	}
	if out.Evidence == nil {
		t.Fatal("expected non-nil Evidence")
	}
	if !slices.Equal(out.Evidence.Coverage.ReturnedUnits, []int{0, 1}) {
		t.Fatalf("expected ReturnedUnits [0, 1], got %v", out.Evidence.Coverage.ReturnedUnits)
	}
}
