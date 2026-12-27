package jobs

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestWave73UnfinishedSkipsAlreadyFinalJournal(t *testing.T) {
	s, dir := open(t, 2, 2)
	id := "job:" + strings.Repeat("cd", 16)
	now := time.Now().UTC().Format(time.RFC3339Nano)

	var lines []byte
	for _, rec := range []record{
		{SchemaVersion: 1, Event: Queued, At: now, Kind: "demo", Request: json.RawMessage(`{}`)},
		{SchemaVersion: 1, Event: Running, At: now},
		{SchemaVersion: 1, Event: "finished", At: now, Status: Succeeded, Result: json.RawMessage(`{"ok":true}`)},
	} {
		b, err := json.Marshal(rec)
		if err != nil {
			t.Fatal(err)
		}
		lines = append(lines, b...)
		lines = append(lines, '\n')
	}
	jPath := filepath.Join(dir, fileID(id)+".jsonl")
	if err := os.WriteFile(jPath, lines, 0o600); err != nil {
		t.Fatal(err)
	}

	n, err := s.unfinished()
	if err != nil || n != 0 {
		t.Fatalf("expected 0 unfinished jobs, got n=%d err=%v", n, err)
	}
	got, err := s.Get(id)
	if err != nil || got.Status != Succeeded {
		t.Fatalf("expected final Succeeded job unchanged, got %+v err=%v", got, err)
	}
	after, err := os.ReadFile(jPath)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(after), "\n") != 3 {
		t.Fatalf("expected no extra line appended to final journal:\n%s", after)
	}

	// Verify rapid Start + List never marks finished jobs as Interrupted.
	for i := 0; i < 15; i++ {
		started, err := s.Start("demo", nil, func(context.Context, func(Progress)) (any, error) {
			return map[string]bool{"ok": true}, nil
		})
		if err != nil {
			t.Fatalf("iteration %d Start failed: %v", i, err)
		}
		final := waitFinal(t, s, started.ID)
		if final.Status != Succeeded {
			t.Fatalf("iteration %d expected Succeeded, got %s", i, final.Status)
		}
		if _, err := s.List(); err != nil {
			t.Fatal(err)
		}
		again, err := s.Get(started.ID)
		if err != nil || again.Status != Succeeded {
			t.Fatalf("iteration %d status changed after List: %+v err=%v", i, again, err)
		}
	}
}
