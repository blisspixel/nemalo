package discovery

import "testing"

func TestWave70OpenAlexLicenseAndURLHardening(t *testing.T) {
	for _, bad := range []string{
		"cc-by-revoked",
		"cc-by-all-rights-reserved",
		"gpl-violation",
		"https://creativecommons.org/licenses/by-evil.example/foo",
		"https://creativecommons.org/publicdomain/custom",
		"https://creativecommons.org/licenses/by/4.0/extra",
	} {
		if RecognizedOpenLicense(bad) {
			t.Fatalf("expected %q rejected by RecognizedOpenLicense", bad)
		}
	}
	for _, good := range []string{
		"cc-by",
		"cc-by-4.0",
		"cc-by-nc-sa-3.0",
		"cc0-1.0",
		"https://creativecommons.org/licenses/by/4.0/",
		"https://creativecommons.org/publicdomain/zero/1.0/",
		"mit",
		"apache-2.0",
	} {
		if !RecognizedOpenLicense(good) {
			t.Fatalf("expected %q accepted by RecognizedOpenLicense", good)
		}
	}
	if ValidOpenAlexOAURL("https://zenodo.org:/records/1/files/paper.pdf") {
		t.Fatal("expected trailing empty port colon URL rejected")
	}
}
