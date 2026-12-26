package library

import "testing"

func TestWave71UniqueKeysRejectsCaseFoldedDuplicatesAndTrailingData(t *testing.T) {
	for _, tc := range []struct {
		name string
		raw  string
		ok   bool
	}{
		{"valid_camelcase", `{"readingJourney":[{"bookmark":{"offset":1}}]}`, true},
		{"case_duplicate", `{"source":"a","Source":"b"}`, false},
		{"schema_case_duplicate", `{"schema_version":1,"Schema_Version":1}`, false},
		{"trailing_data", `{"source":"a"} {}`, false},
	} {
		err := uniqueKeys([]byte(tc.raw))
		if (err == nil) != tc.ok {
			t.Fatalf("%s: err=%v wantOK=%t", tc.name, err, tc.ok)
		}
	}
}
