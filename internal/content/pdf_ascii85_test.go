package content

import (
	"encoding/ascii85"
	"testing"

	"github.com/blisspixel/nemalo/internal/pdftext/pdftest"
)

// Only the second page changes. A cursor from the unchanged first page
// must still identify the entire extraction that produced it.
func TestPDFASCII85ContinuationIdentity(t *testing.T) {
	const second = "BT /F1 14 Tf 18 42 Td (Range probe 17) Tj ET"
	buf := make([]byte, ascii85.MaxEncodedLen(len(second)))
	encoded := string(buf[:ascii85.Encode(buf, []byte(second))])
	for _, fixture := range []struct {
		name, filter, body string
		wasGap, nowGap     bool
	}{
		{"plain", "", second, false, false},
		{"terminated", "/Filter /ASCII85Decode", encoded + "~>", true, false},
		{"missing-marker", "/Filter /ASCII85Decode", encoded, false, true},
	} {
		data := pdftest.Build(
			"<< /Type /Catalog /Pages 2 0 R >>",
			"<< /Type /Pages /Kids [3 0 R 4 0 R] /Count 2 /Resources << /Font << /F1 5 0 R >> >> >>",
			"<< /Type /Page /Parent 2 0 R /Contents 6 0 R >>",
			"<< /Type /Page /Parent 2 0 R /Contents 7 0 R >>",
			"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>",
			pdftest.Stream("", "BT /F1 14 Tf 18 42 Td (First page) Tj ET"),
			pdftest.Stream(fixture.filter, fixture.body),
		)
		root, asset := importPDF(t, data)
		// Captured on 48d1e48. Representation IDs bind page texts, units and
		// gaps. Asset IDs separately distinguish the three encodings.
		for _, view := range []struct {
			rep, textID, gapID string
		}{
			{"pdf-text/1", "sha256:1ee55e4a977e3a9951845a7fcb3864c38975bdefd3646a9662033f3cb2434cc6", "sha256:06366289d505703fcbd7e6f8f985d1ce17771f0ff33de5425025f0d83e41f2f5"},
			{"pdf-layout/1", "sha256:cd606f0c5439be22eef260fdbd1e306d84e8a50d88bd70c15f44fcf04e161262", "sha256:b5eb16310f68c29172b5b982a5f9b072cea77c4b58d8366d7ca669d8e13e3d58"},
		} {
			t.Run(fixture.name+"/"+view.rep, func(t *testing.T) {
				req := Request{SchemaVersion: 1, Catalog: root, Root: root, AssetID: asset, MaxBytes: 4096, Representation: view.rep}
				first, err := Get(t.Context(), req)
				if err != nil || first.Text != "First page" || first.Continuation == "" {
					t.Fatalf("first page: %q, %v", first.Text, err)
				}
				token, err := parseCursor(first.Continuation)
				if err != nil || token.Unit != 1 || token.Offset != 0 || token.RepresentationID != first.RepresentationID {
					t.Fatalf("second-page cursor: %+v, %v", token, err)
				}
				token.RepresentationID = view.textID
				if fixture.wasGap {
					token.RepresentationID = view.gapID
				}
				req.Cursor = encodeCursor(token)
				if fixture.wasGap != fixture.nowGap {
					stale, err := Get(t.Context(), req)
					if err == nil || stale.Status != "stale_reference" || stale.Text != "" || stale.Locator != nil || stale.Continuation != "" || len(stale.Units)+len(stale.Gaps)+len(stale.Ranges) != 0 {
						t.Fatalf("old extraction cursor returned %+v, %v", stale, err)
					}
					req.Cursor = first.Continuation
				}
				got, err := Get(t.Context(), req)
				if err != nil || got.Locator == nil || got.Locator.Unit != 1 || got.Locator.Start != 0 || got.Locator.End != len(got.Text) || !got.EndOfSource || got.Continuation != "" {
					t.Fatalf("second page: %+v, %v", got, err)
				}
				if fixture.nowGap {
					if got.Text != "" || len(got.Gaps) != 1 || got.Gaps[0].Element != "unreadable_content" {
						t.Fatalf("missing marker should leave a located gap: %+v", got)
					}
				} else if got.RepresentationID != view.textID || got.Text != "Range probe 17" || len(got.Gaps) != 0 {
					t.Fatalf("lossless encoding changed the extracted view: %+v", got)
				}
			})
		}
	}
}
