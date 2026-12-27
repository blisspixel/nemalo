package discovery

import (
	"encoding/json"
	"testing"
)

func FuzzProviderParsers(f *testing.F) {
	f.Add([]byte(`<feed xmlns="http://www.w3.org/2005/Atom" xmlns:opensearch="http://a9.com/-/spec/opensearch/1.1/"><opensearch:totalResults>1</opensearch:totalResults><entry><id>http://arxiv.org/abs/2101.00001v1</id><title>Sample</title></entry></feed>`))
	f.Add([]byte(`{"books":[{"id":"1","title":"Sample","language":"English","sections":[{"section_number":"1","title":"Ch 1","playtime":"60","readers":[]}]}]}`))
	f.Add([]byte(`{"pmcid":"PMC123","version":1,"title":"Sample","is_pmc_openaccess":true,"license_code":"CC BY"}`))
	f.Add([]byte(`[{"uuid":"00000000-0000-0000-0000-000000000000","name":"book.pdf","type":"bitstream","bundleName":"ORIGINAL","mimeType":"application/pdf","sizeBytes":123,"retrieveLink":"/rest/bitstreams/00000000-0000-0000-0000-000000000000/retrieve"}]`))
	f.Add([]byte(`[{"key":"dc.rights","value":"CC BY 4.0"},{"key":"dc.identifier.isbn","value":"9780000000001"}]`))

	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 128<<10 {
			return
		}
		_, _, _ = parseArxivFeed(data, "arxiv:2101.00001")
		_, _ = parseLibriVox(data, "1")
		_, _ = parsePMCMetadata(data)

		var streams []oapenBitstream
		if json.Unmarshal(data, &streams) == nil && len(streams) <= 64 {
			_, _ = oapenFiles(streams, true)
			_, _ = oapenFiles(streams, false)
		}
		var meta []oapenMeta
		if json.Unmarshal(data, &meta) == nil && len(meta) <= 128 {
			_ = oapenRights(meta)
			_ = oapenItemLicenses(meta)
			_ = oapenFileLicenses(meta)
			_ = oapenIdentifiers(meta)
		}
	})
}
