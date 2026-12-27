package staging

import "testing"

func FuzzParseSevenZipListingAndBlock(f *testing.F) {
	f.Add([]byte("Path = book.epub\nSize = 123\nPacked Size = 100\nEncrypted = -\nMethod = Deflate\n\nPath = book.epub\nSize = 123\nAttributes = .A...\n\n"))
	f.Add([]byte("Path = dir/link\nAttributes = l\nSize = 5\n\n"))

	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 128<<10 {
			return
		}
		_, _ = parseListing(data)
		_ = wholeBlock(data, "book.epub", 123)
		_, _ = archiveBlock(data)
	})
}
