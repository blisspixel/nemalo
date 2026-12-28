package app

import (
	"strings"
	"testing"
)

// FuzzEvidenceReference verifies canonical v1 and v2 evidence token parsing
// never panics, is deterministic, and rejects malformed or non-canonical tokens.
func FuzzEvidenceReference(f *testing.F) {
	v1 := encodeEvidenceReference(evidenceReference{
		SchemaVersion:    1,
		AssetID:          "sha256:" + strings.Repeat("a", 64),
		LibraryID:        "library:" + strings.Repeat("1", 32),
		HoldingSHA256:    strings.Repeat("b", 64),
		MetadataSHA256:   strings.Repeat("c", 64),
		Extractor:        "nemalo.epub.text/2",
		RepresentationID: "sha256:" + strings.Repeat("d", 64),
		RetrievalSHA256:  strings.Repeat("e", 64),
	})
	v2 := encodeEvidenceReference(evidenceReference{
		SchemaVersion:    2,
		AssetID:          "sha256:" + strings.Repeat("0", 64),
		LibraryID:        "library:" + strings.Repeat("f", 32),
		HoldingSHA256:    strings.Repeat("1", 64),
		MetadataSHA256:   strings.Repeat("2", 64),
		Extractor:        "nemalo.pdf.text/1",
		RepresentationID: "sha256:" + strings.Repeat("3", 64),
		RetrievalSHA256:  strings.Repeat("4", 64),
	})
	f.Add(v1)
	f.Add(v2)
	v3, err := parseEvidenceReference(v2)
	if err != nil {
		f.Fatal(err)
	}
	v3.SchemaVersion = 3
	f.Add(encodeEvidenceReference(v3))
	f.Add(v2 + "==")
	f.Add(v2[:len(v2)-3])
	f.Add("nemaloevidence2:{}")
	f.Add("nemaloevidence3:" + strings.TrimPrefix(v2, "nemaloevidence2:"))
	f.Add(strings.Repeat("a", 2100))

	f.Fuzz(func(t *testing.T, token string) {
		first, err1 := parseEvidenceReference(token)
		second, err2 := parseEvidenceReference(token)
		if (err1 == nil) != (err2 == nil) {
			t.Fatalf("non-deterministic parse error: %v vs %v", err1, err2)
		}
		if err1 != nil {
			return
		}
		if first != second {
			t.Fatalf("non-deterministic struct: %+v vs %+v", first, second)
		}
		if first.SchemaVersion != 1 && first.SchemaVersion != 2 && first.SchemaVersion != 3 {
			t.Fatalf("unexpected schema_version %d", first.SchemaVersion)
		}
		if roundTrip := encodeEvidenceReference(first); roundTrip != token {
			t.Fatalf("accepted non-canonical token: got %q roundTrip %q", token, roundTrip)
		}
	})
}
