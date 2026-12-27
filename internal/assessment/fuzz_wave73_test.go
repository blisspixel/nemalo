package assessment

import (
	"bytes"
	"context"
	"testing"
	"time"
)

func FuzzInspectPDFContainer(f *testing.F) {
	f.Add([]byte("%PDF-1.4\n1 0 obj\n<< /Type /Catalog /Pages 2 0 R >>\nendobj\n2 0 obj\n<< /Type /Pages /Kids [] /Count 0 >>\nendobj\ntrailer << /Size 3 /Root 1 0 R >>\n%%EOF\n"))
	f.Add([]byte("%PDF-1.7\n%"))
	f.Add([]byte("not a pdf"))

	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 256<<10 {
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_, _ = InspectContext(ctx, bytes.NewReader(data), int64(len(data)), "pdf")
	})
}
