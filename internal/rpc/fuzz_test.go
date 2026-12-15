package rpc

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/speech"
)

type fuzzSpeaker struct{}

func (fuzzSpeaker) Status() speech.Status {
	return speech.Status{Available: true, Engine: "fuzz-stub", Detail: "stub"}
}

func (fuzzSpeaker) Speak(context.Context, speech.Request) error {
	return nil
}

func FuzzRPCFramingAndDispatch(f *testing.F) {
	f.Add([]byte("{\"jsonrpc\":\"2.0\",\"id\":1,\"method\":\"system.hello\"}\n"))
	f.Add([]byte("{\"jsonrpc\":\"2.0\",\"id\":2,\"method\":\"theme.spec\"}\n"))
	f.Add([]byte("{\"jsonrpc\":\"2.0\",\"id\":3,\"method\":\"discovery.search\",\"params\":{\"source\":\"openlibrary\",\"query\":\"test\"}}\n"))
	f.Add([]byte("{\"jsonrpc\":\"2.0\",\"id\":4,\"method\":\"speech.speak\",\"params\":{\"text\":\"hello\",\"rate\":250}}\n"))
	f.Add([]byte("{\"jsonrpc\":\"2.0\",\"method\":\"system.hello\"}\n"))
	f.Add([]byte("not-json\n{\"jsonrpc\":\"1.0\",\"id\":5,\"method\":\"system.hello\"}\n"))
	f.Add([]byte("{\"jsonrpc\":\"2.0\",\"id\":6,\"method\":\"discovery.search\",\"params\":{\"unknown\":1}}\n"))

	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 64<<10 || bytes.Contains(bytes.ToLower(input), []byte("gutenberg")) {
			return
		}
		srv := New(Options{
			Service:        app.Service{Speaker: fuzzSpeaker{}},
			Version:        "0.1.0-fuzz",
			NetworkEnabled: false,
			Lookup: func(string) (string, error) {
				return "", errors.New("not found")
			},
		})
		// Keep fuzzing strictly hermetic by disabling filesystem-touching
		// handlers while exercising framing, dispatch, unknown-field decoding,
		// and offline refusal across arbitrary byte streams.
		safe := map[string]bool{
			"system.hello":       true,
			"theme.spec":         true,
			"doctor.report":      true,
			"discovery.search":   true,
			"discovery.evaluate": true,
			"acquisition.start":  true,
			"speech.status":      true,
			"speech.speak":       true,
		}
		for name := range srv.handlers {
			if !safe[name] {
				delete(srv.handlers, name)
			}
		}

		var out bytes.Buffer
		if err := srv.Serve(context.Background(), bytes.NewReader(input), &out); err != nil {
			t.Fatalf("Serve failed on fuzz input: %v", err)
		}

		sc := bufio.NewScanner(&out)
		sc.Buffer(make([]byte, 0, 4096), 4<<20)
		for sc.Scan() {
			line := sc.Bytes()
			var env struct {
				JSONRPC string          `json:"jsonrpc"`
				ID      json.RawMessage `json:"id"`
				Result  json.RawMessage `json:"result"`
				Error   *Error          `json:"error"`
			}
			if err := json.Unmarshal(line, &env); err != nil {
				t.Fatalf("Serve emitted invalid JSON %q: %v", string(line), err)
			}
			if env.JSONRPC != "2.0" {
				t.Fatalf("unexpected jsonrpc version %q", env.JSONRPC)
			}
			if len(env.Result) == 0 && env.Error == nil {
				t.Fatalf("response missing both result and error: %s", string(line))
			}
		}
		if err := sc.Err(); err != nil {
			t.Fatalf("scanner error: %v", err)
		}
	})
}
