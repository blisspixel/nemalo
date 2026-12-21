package assessment

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestACSMProtectedLoanStubDetectedAndKeptInReview(t *testing.T) {
	ctx := context.Background()
	stub := `<?xml version="1.0" encoding="UTF-8"?>
<fulfillmentToken fulfillmentType="loan" xmlns="http://ns.adobe.com/adept">
  <distributor>urn:uuid:00000000-0000-0000-0000-000000000001</distributor>
  <resourceItemInfo>
    <metadata><dc:title xmlns:dc="http://purl.org/dc/elements/1.1/">Loaned Book</dc:title></metadata>
  </resourceItemInfo>
</fulfillmentToken>
`
	for _, name := range []string{"URLLink.acsm", "renamed.bin"} {
		path := filepath.Join(t.TempDir(), name)
		if err := os.WriteFile(path, []byte(stub), 0o600); err != nil {
			t.Fatal(err)
		}
		report, err := Check(ctx, path, Options{}, nil)
		if err == nil || report.DetectedFormat != "acsm" || report.Status != "needs_review" {
			t.Fatalf("%s: got status=%q format=%q err=%v", name, report.Status, report.DetectedFormat, err)
		}
		if report.Checks.Signature != "adobe_acsm_fulfillment_stub" || report.Checks.ContentReview != "protected_loan_stub_acsm" {
			t.Fatalf("%s: unexpected checks %+v", name, report.Checks)
		}
		if !slices.ContainsFunc(report.Findings, func(f string) bool {
			return len(f) > 0 && f[:23] == "protected_loan_stub_acs"
		}) {
			t.Fatalf("%s: missing protected_loan_stub_acsm finding in %+v", name, report.Findings)
		}
	}
}
