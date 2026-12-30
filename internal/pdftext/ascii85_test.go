package pdftext

import (
	"bytes"
	"compress/zlib"
	"context"
	"encoding/ascii85"
	"errors"
	"strings"
	"testing"
)

func encode85(b []byte) []byte {
	dst := make([]byte, ascii85.MaxEncodedLen(len(b)))
	n := ascii85.Encode(dst, b)
	return append(dst[:n], '~', '>')
}

func TestASCII85PDFGroupsAndWhitespace(t *testing.T) {
	for _, src := range [][]byte{nil, {0, 0, 0, 0}, {255}, {255, 255}, {255, 255, 255}, {255, 255, 255, 255}, []byte("hello world!"), []byte("end  ")} {
		data := encode85(src)
		var spaced []byte
		for _, c := range data[:len(data)-2] {
			spaced = append(spaced, c, ' ', '\t', 0, '\r', '\f', '\n')
		}
		spaced = append(spaced, '~', '>', 0, '\n')
		got, err := decodeASCII85(t.Context(), spaced, int64(len(src)))
		if err != nil || !bytes.Equal(src, got) {
			t.Fatalf("%q: %x, %v", data, got, err)
		}
		if len(src) > 0 {
			if got, err = decodeASCII85(t.Context(), data, int64(len(src))-1); !errors.Is(err, ErrBudget) || got != nil {
				t.Fatalf("limit: %x, %v", got, err)
			}
		}
	}
	for _, raw := range []string{"", "z", "!~>", "!z~>", "zz~", "z~ >", "zz~!", "z~>x", "z~>~>", "z\v~>", "z\x01~>", "uuuuu~>", "s8W-\"~>", "uu~>", "!!!!!y~>", "<~z~>"} {
		if got, err := decodeASCII85(t.Context(), []byte(raw), 99); !errors.Is(err, errFilter) || got != nil {
			t.Errorf("accepted %q: %x, %v", raw, got, err)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := decodeASCII85(ctx, []byte("z~>"), 4); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestASCII85FilterBoundaries(t *testing.T) {
	deflate := func(raw []byte) []byte {
		var b bytes.Buffer
		w := zlib.NewWriter(&b)
		if _, err := w.Write(raw); err != nil {
			t.Fatal(err)
		}
		if err := w.Close(); err != nil {
			t.Fatal(err)
		}
		return b.Bytes()
	}
	const ops = "BT /F1 10 Tf (Probe) Tj ET"
	page := func(filters string, b []byte) []byte {
		return build("<< /Type /Catalog /Pages 2 0 R >>", "<< /Type /Pages /Kids [3 0 R] /Count 1 >>", "<< /Type /Page /Parent 2 0 R /Resources << /Font << /F1 4 0 R >> >> /Contents 5 0 R >>", helvetica, stream("/Filter "+filters, string(b)))
	}
	good := encode85([]byte(ops))
	zip := deflate([]byte(ops))
	for _, tc := range []struct {
		filters string
		data    []byte
		valid   bool
	}{
		{"/ASCII85Decode", good, true},
		{"[/ASCII85Decode /FlateDecode] /DecodeParms [null << /Predictor 1 >>]", encode85(zip), true},
		{"[/FlateDecode /ASCII85Decode]", deflate(good), true},
		{"[/ASCII85Decode /FlateDecode]", encode85(append(bytes.Clone(zip), 'x')), false},
		{"[/FlateDecode /ASCII85Decode]", deflate(append(bytes.Clone(good), '!')), false},
		{"[/ASCII85Decode /FlateDecode] /DecodeParms [null << /Predictor 12 >>]", encode85(zip), false},
		{"[/ASCII85Decode /Unknown]", good, false},
		{"/ASCII85Decode", good[:len(good)-2], false},
	} {
		p := extract(t, page(tc.filters, tc.data)).Pages[0]
		if tc.valid && (p.Text != "Probe" || len(p.Gaps) > 0) || !tc.valid && (p.Text != "" || !strings.Contains(gapKinds(p), "unreadable_content")) {
			t.Errorf("%s %q: %+v", tc.filters, tc.data, p)
		}
	}
	limits := Defaults()
	limits.StreamBytes = 100
	bomb := deflate(append(bytes.Repeat([]byte(" "), 200), good...))
	if _, err := Extract(t.Context(), page("[/FlateDecode /ASCII85Decode]", bomb), limits); !errors.Is(err, ErrBudget) {
		t.Fatalf("intermediate limit: %v", err)
	}
	limits.TotalStreamBytes = int64(len(good) + len(ops) - 1)
	if _, err := Extract(t.Context(), page("/ASCII85Decode", good), limits); !errors.Is(err, ErrBudget) {
		t.Fatalf("total: %v", err)
	}
}

func FuzzPDFASCII85(f *testing.F) {
	f.Add([]byte("Range probe 17"))
	f.Add([]byte{0, 0, 0, 0, 255, 255, 255})
	f.Add([]byte("~>"))
	f.Fuzz(func(t *testing.T, raw []byte) {
		if len(raw) > 64<<10 {
			return
		}
		encoded := encode85(raw)
		got, err := decodeASCII85(t.Context(), encoded, int64(len(raw)))
		if err != nil || !bytes.Equal(raw, got) {
			t.Fatalf("round trip %d bytes: %v", len(raw), err)
		}
		if got, err = decodeASCII85(t.Context(), append(encoded, 'x'), int64(len(raw))); err == nil || got != nil {
			t.Fatal("trailing data accepted")
		}
		if got, err = decodeASCII85(t.Context(), raw, 4096); len(got) > 4096 || err != nil && got != nil {
			t.Fatal("output limit or partial data")
		}
	})
}

func TestASCII85StreamUsesExactSection(t *testing.T) {
	const ops = "BT /F1 10 Tf (Probe) Tj ET"
	encoded := string(encode85([]byte(ops)))
	for _, tc := range []struct {
		name     string
		cipher   bool
		boundary string
		valid    bool
	}{
		{"plain", false, "\nendstream", true},
		{"CRLF", false, "\r\nendstream", true},
		{"short length", false, "Xendstream", false},
		{"wrong keyword", false, "\nendstreamX", false},
		{"encrypted", true, "\nendstream", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			obj := strings.TrimSuffix(stream("/Filter /ASCII85Decode", encoded), "\nendstream") + tc.boundary
			body := build("<< /Type /Catalog /Pages 2 0 R >>", "<< /Type /Pages /Kids [3 0 R] /Count 1 >>", "<< /Type /Page /Parent 2 0 R /Contents 4 0 R >>", obj)
			r, src, err := open(t.Context(), body)
			if err != nil {
				t.Fatal(err)
			}
			v, err := r.GetObject(4)
			if err != nil {
				t.Fatal(err)
			}
			src.encrypted = tc.cipher
			start, ok := streamOffset(v)
			if !ok || !bytes.HasPrefix(body[start:], []byte(encoded)) {
				t.Fatal("parser stream offset changed")
			}
			got, err := newExtractor(t.Context(), Defaults(), src).stream(v)
			if tc.valid && (err != nil || string(got) != ops) || !tc.valid && (err == nil || got != nil) {
				t.Fatalf("got %q, %v", got, err)
			}
		})
	}
}

func TestASCII85ToUnicodeDocumentBudget(t *testing.T) {
	const cmap = "1 begincodespacerange <00> <FF> endcodespacerange 1 beginbfchar <41> <005A> endbfchar"
	const ops = "BT /F1 10 Tf (A) Tj ET"
	encoded := string(encode85([]byte(cmap)))
	twice := string(encode85([]byte(encoded)))
	for _, tc := range []struct {
		name, filter, body string
		overhead           int
	}{
		{"plain", "", cmap, 0},
		{"encoded", "/Filter /ASCII85Decode", encoded, len(encoded)},
		{"chain", "/Filter [/ASCII85Decode /ASCII85Decode]", twice, len(twice) + len(encoded)},
	} {
		data := build(
			"<< /Type /Catalog /Pages 2 0 R >>",
			"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
			"<< /Type /Page /Parent 2 0 R /Resources << /Font << /F1 4 0 R >> >> /Contents 6 0 R >>",
			"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding /ToUnicode 5 0 R >>",
			stream(tc.filter, tc.body), stream("", ops))
		for _, layout := range []bool{false, true} {
			read := Extract
			if layout {
				read = ExtractLayout
			}
			limits := Defaults()
			total := int64(len(ops) + len(cmap) + tc.overhead)
			limits.TotalStreamBytes = total
			if doc, err := read(t.Context(), data, limits); err != nil || len(doc.Pages) != 1 || doc.Pages[0].Text != "Z" {
				t.Fatalf("%s layout=%t exact: %+v %v", tc.name, layout, doc, err)
			}
			for _, short := range []int{1, len(cmap) + 1} {
				limits.TotalStreamBytes = total - int64(short)
				if doc, err := read(t.Context(), data, limits); !errors.Is(err, ErrBudget) || len(doc.Pages) != 0 {
					t.Fatalf("%s layout=%t short=%d: %+v %v", tc.name, layout, short, doc, err)
				}
			}
		}
	}
}
