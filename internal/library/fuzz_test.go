package library

import (
	"bytes"
	"testing"
)

func FuzzParseManagedJournalsV1V2(f *testing.F) {
	lib := "lib:1234567890abcdef1234567890abcdef"
	f.Add([]byte{}, []byte{}, lib)
	f.Add([]byte(`{"schema_version":1,"library_id":"`+lib+`","operation_id":"operation:1","sequence":1,"event":"import_intent","at":"2026-01-01T00:00:00Z","asset_id":"sha256:0000000000000000000000000000000000000000000000000000000000000000","format":"epub","bytes":10,"status":"review","reason":"unscanned","source":"/a.epub"}`+"\n"), []byte{}, lib)
	f.Add([]byte(`{"schema_version":2,"library_id":"`+lib+`","operation_id":"operation:1","sequence":1,"event":"checkpoint","at":"2026-01-01T00:00:00Z","holdings_count":0,"holdings_sha256":"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"}`+"\n"), []byte{}, lib)

	f.Fuzz(func(t *testing.T, ops, holds []byte, libraryID string) {
		if len(ops) > 64<<10 || len(holds) > 64<<10 || len(libraryID) > 128 {
			return
		}
		if len(ops) > 0 && ops[len(ops)-1] != '\n' {
			ops = append(bytes.Clone(ops), '\n')
		}
		if len(holds) > 0 && holds[len(holds)-1] != '\n' {
			holds = append(bytes.Clone(holds), '\n')
		}
		_, _, _ = parseManagedJournalsMax(ops, holds, libraryID, 1)
		_, _, _ = parseManagedJournalsMax(ops, holds, libraryID, 2)
		_, _ = parseOperationsMax(ops, libraryID, 2)
		_, _ = parseHoldingsMax(holds, libraryID, 2)
	})
}
