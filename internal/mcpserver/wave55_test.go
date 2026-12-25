package mcpserver

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestWave55SuccessResultEscapesControls(t *testing.T) {
	env := Envelope[map[string]string]{
		SchemaVersion: 1,
		Tool:          "test",
		Data:          map[string]string{"text": "hi\u009b[2J\u202ebidi\x7fend"},
	}
	res, _, err := successResult(env)
	if err != nil {
		t.Fatal(err)
	}
	raw := string(res.StructuredContent.(json.RawMessage))
	for _, bad := range []string{"\u009b", "\u202e", "\x7f"} {
		if strings.Contains(raw, bad) {
			t.Fatalf("successResult leaked raw control %q in %q", bad, raw)
		}
	}
	if !strings.Contains(raw, `\u009b`) || !strings.Contains(raw, `\u202e`) || !strings.Contains(raw, `\u007f`) {
		t.Fatalf("expected escaped controls in %q", raw)
	}
}
