package jobs

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/blisspixel/nemalo/internal/safeio"
)

func open(t *testing.T, running, pending int) (*Store, string) {
	t.Helper()
	dir := t.TempDir()
	s, err := Open(dir, running, pending)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close(); _ = s.Wait(context.Background()) })
	return s, dir
}

func waitFinal(t *testing.T, s *Store, id string) Job {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		j, err := s.Get(id)
		if err != nil {
			t.Fatal(err)
		}
		if final(j.Status) {
			return j
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("job did not finish")
	return Job{}
}

func TestJobsRecordResultsFailuresAndPanics(t *testing.T) {
	s, _ := open(t, 2, 4)
	ok, err := s.Start("demo", map[string]string{"a": "b"}, func(ctx context.Context, report func(Progress)) (any, error) {
		report(Progress{Phase: "transfer", Done: 1, Total: 2, Unit: "bytes"})
		return map[string]int{"n": 3}, nil
	})
	if err != nil || ok.Status != Queued && ok.Status != Running && ok.Status != Succeeded || ok.Kind != "demo" || !strings.HasPrefix(ok.ID, "job:") {
		t.Fatal(ok, err)
	}
	j := waitFinal(t, s, ok.ID)
	if j.Status != Succeeded || asJSON(j.Result) != `{"n":3}` || asJSON(j.Request) != `{"a":"b"}` || j.Progress == nil || j.Progress.Done != 1 {
		t.Fatalf("%+v", j)
	}
	bad, _ := s.Start("demo", nil, func(context.Context, func(Progress)) (any, error) {
		return map[string]string{"partial": "yes"}, errors.New("source refused")
	})
	if j := waitFinal(t, s, bad.ID); j.Status != Failed || j.Error != "source refused" || asJSON(j.Result) != `{"partial":"yes"}` {
		t.Fatalf("%+v", j)
	}
	boom, _ := s.Start("demo", nil, func(context.Context, func(Progress)) (any, error) { panic("bug") })
	if j := waitFinal(t, s, boom.ID); j.Status != Failed || !strings.Contains(j.Error, "unexpectedly") {
		t.Fatalf("%+v", j)
	}
	list, err := s.List()
	if err != nil || len(list) != 3 {
		t.Fatal(len(list), err)
	}
	if _, err := s.Get("job:nope"); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
}

// Jobs beyond the running slots wait; beyond the queue they are refused.
// Cancelling a queued or running job records cancelled.
func TestJobsQueueCancelAndRefuseWhenFull(t *testing.T) {
	s, _ := open(t, 1, 1)
	release := make(chan struct{})
	// Release the fixture before open's Wait cleanup, even if an assertion fails.
	t.Cleanup(func() { close(release) })
	block := func(ctx context.Context, _ func(Progress)) (any, error) {
		select {
		case <-release:
			return nil, nil
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	started := make(chan struct{})
	first, err := s.Start("demo", nil, func(ctx context.Context, report func(Progress)) (any, error) {
		close(started)
		return block(ctx, report)
	})
	if err != nil {
		t.Fatal(err)
	}
	waitStarted(t, started)
	second, err := s.Start("demo", nil, block)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.Start("demo", nil, block); !errors.Is(err, ErrBusy) {
		t.Fatal("a third job was accepted", err)
	}
	if j, _ := s.Get(second.ID); j.Status != Queued || j.Owner != "this_process" {
		t.Fatalf("second %+v", j)
	}
	if _, err := s.Cancel(second.ID); err != nil {
		t.Fatal(err)
	}
	if j := waitFinal(t, s, second.ID); j.Status != Cancelled {
		t.Fatalf("queued cancel %+v", j)
	}
	if _, err := s.Cancel(first.ID); err != nil {
		t.Fatal(err)
	}
	if j := waitFinal(t, s, first.ID); j.Status != Cancelled {
		t.Fatalf("running cancel %+v", j)
	}
	if _, err := s.Cancel(first.ID); err == nil {
		t.Fatal("a finished job was cancelled again")
	}
	s.Close()
	if _, err := s.Start("demo", nil, block); err == nil {
		t.Fatal("a closing store started a job")
	}
}

// A slot is occupied only once the callback starts, independent of goroutine
// scheduling. Starting two jobs does not promise which callback runs first.
func waitStarted(t *testing.T, started <-chan struct{}) {
	t.Helper()
	select {
	case <-started:
	case <-time.After(10 * time.Second):
		t.Fatal("job callback did not start")
	}
}

// A job whose process ended is recorded as interrupted by the next reader; one
// whose lock another process holds is reported as running there.
func TestJobsOfAnEndedProcessAreInterrupted(t *testing.T) {
	dir := t.TempDir()
	id := "job:" + strings.Repeat("ab", 16)
	line, _ := json.Marshal(record{SchemaVersion: 1, Event: Queued, At: time.Now().UTC().Format(time.RFC3339Nano), Kind: "acquire", Request: json.RawMessage(`{}`)})
	running, _ := json.Marshal(record{SchemaVersion: 1, Event: Running, At: time.Now().UTC().Format(time.RFC3339Nano)})
	if err := os.WriteFile(filepath.Join(dir, fileID(id)+".jsonl"), append(append(append(line, '\n'), running...), []byte("\n{\"torn")...), 0o600); err != nil {
		t.Fatal(err)
	}
	lockPath := filepath.Join(dir, fileID(id)+".lock")
	holder, err := os.OpenFile(lockPath, os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	if err := safeio.TryLock(holder, true); err != nil {
		t.Fatal(err)
	}
	s, err := Open(dir, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	if j, err := s.Get(id); err != nil || j.Status != Running || j.Owner != "another_process" {
		t.Fatalf("held %+v %v", j, err)
	}
	if j, err := s.Cancel(id); err != nil || !strings.Contains(j.Detail, "cancel requested") {
		t.Fatal(j, err)
	}
	if _, err := os.Stat(filepath.Join(dir, fileID(id)+".cancel")); err != nil {
		t.Fatal("no cancel marker", err)
	}
	_ = safeio.Unlock(holder)
	_ = holder.Close()
	j, err := s.Get(id)
	if err != nil || j.Status != Interrupted || !strings.Contains(j.Detail, "ended") {
		t.Fatalf("released %+v %v", j, err)
	}
	// A second reader sees the same final state, recorded once.
	if again, _ := s.Get(id); again.Status != Interrupted || again.Updated != j.Updated {
		t.Fatalf("again %+v", again)
	}
}

func TestOpenRemovesOldFinishedJobsAndRejectsBadFolders(t *testing.T) {
	if _, err := Open("relative", 1, 0); err == nil {
		t.Fatal("relative folder accepted")
	}
	dir := t.TempDir()
	id := "job:" + strings.Repeat("cd", 16)
	old := time.Now().Add(-40 * 24 * time.Hour).UTC().Format(time.RFC3339Nano)
	var lines []byte
	for _, r := range []record{{SchemaVersion: 1, Event: Queued, At: old, Kind: "x", Request: json.RawMessage(`{}`)}, {SchemaVersion: 1, Event: "finished", At: old, Status: Succeeded}} {
		b, _ := json.Marshal(r)
		lines = append(append(lines, b...), '\n')
	}
	path := filepath.Join(dir, fileID(id)+".jsonl")
	if err := os.WriteFile(path, lines, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Open(dir, 1, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("an old finished job was kept")
	}
}

func asJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

// Another process cancels a job through a marker the owner polls for, and
// jobs queued when the server closes do not start.
func TestJobsCancelAcrossProcessesAndDoNotStartAfterClose(t *testing.T) {
	dir := t.TempDir()
	owner, err := Open(dir, 1, 4)
	if err != nil {
		t.Fatal(err)
	}
	release := make(chan struct{})
	t.Cleanup(func() {
		close(release)
		owner.Close()
		_ = owner.Wait(context.Background())
	})
	other, err := Open(dir, 1, 4)
	if err != nil {
		t.Fatal(err)
	}
	block := func(ctx context.Context, _ func(Progress)) (any, error) {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-release:
			return nil, nil
		}
	}
	started := make(chan struct{})
	running, err := owner.Start("demo", nil, func(ctx context.Context, report func(Progress)) (any, error) {
		close(started)
		return block(ctx, report)
	})
	if err != nil {
		t.Fatal(err)
	}
	waitStarted(t, started)
	queued, err := owner.Start("demo", nil, block)
	if err != nil {
		t.Fatal(err)
	}
	owner.Close()
	if j, err := other.Cancel(running.ID); err != nil || j.Owner != "another_process" {
		t.Fatal(j, err)
	}
	if j := waitFinal(t, owner, running.ID); j.Status != Cancelled {
		t.Fatalf("%+v", j)
	}
	if j := waitFinal(t, owner, queued.ID); j.Status != Cancelled || !strings.Contains(j.Detail, "closed") {
		t.Fatalf("%+v", j)
	}
	_ = owner.Wait(context.Background())
}

// Work that returned success is recorded as succeeded even if a cancel came
// at the end; a failure after a cancel keeps its own error.
func TestALateCancelDoesNotHideSuccess(t *testing.T) {
	s, _ := open(t, 1, 0)
	started, finish := make(chan struct{}), make(chan struct{})
	j, _ := s.Start("demo", nil, func(ctx context.Context, _ func(Progress)) (any, error) {
		close(started)
		<-finish
		return map[string]bool{"complete": true}, nil
	})
	<-started
	if _, err := s.Cancel(j.ID); err != nil {
		t.Fatal(err)
	}
	close(finish)
	if got := waitFinal(t, s, j.ID); got.Status != Succeeded {
		t.Fatalf("%+v", got)
	}
}

// A journal line with a field this build does not know is refused, not read
// with the field dropped; only a torn final line is tolerated (decision 0098).
func TestJournalLinesWithUnknownFieldsAreRefused(t *testing.T) {
	at := time.Now().UTC().Format(time.RFC3339Nano)
	queued, _ := json.Marshal(record{SchemaVersion: 1, Event: Queued, At: at, Kind: "acquire", Request: json.RawMessage(`{}`)})
	future := []byte(`{"schema_version":1,"event":"running","at":"` + at + `","future":true}`)
	running, _ := json.Marshal(record{SchemaVersion: 1, Event: Running, At: at})
	for name, tc := range map[string]struct {
		lines [][]byte
		torn  bool // no newline after the last line, as after a crash mid-write
		ok    bool
	}{
		"unknown field mid-journal":        {[][]byte{queued, future, running}, false, false},
		"trailing data mid-journal":        {[][]byte{queued, append(append([]byte{}, running...), []byte(` {}`)...), running}, false, false},
		"complete line with unknown field": {[][]byte{queued, future}, false, false},
		"torn final line":                  {[][]byte{queued, future[:20]}, true, true},
		"current fields only":              {[][]byte{queued, running}, false, true},
	} {
		dir := t.TempDir()
		id := "job:" + strings.Repeat("cd", 16)
		data := bytes.Join(tc.lines, []byte("\n"))
		if !tc.torn {
			data = append(data, '\n')
		}
		if err := os.WriteFile(filepath.Join(dir, fileID(id)+".jsonl"), data, 0o600); err != nil {
			t.Fatal(err)
		}
		s, err := Open(dir, 1, 0)
		if err != nil {
			t.Fatal(err)
		}
		_, err = s.Get(id)
		if (err == nil) != tc.ok {
			t.Errorf("%s: %v", name, err)
		}
		s.Close()
	}
}

// An older matching job stays visible when newer jobs do not match, and the
// limit then keeps the newest matches rather than the oldest.
func TestListMatchingAppliesThePredicateBeforeTheLimit(t *testing.T) {
	s, dir := open(t, 1, 1)
	base := time.Date(2026, 11, 8, 12, 0, 0, 0, time.UTC)
	write := func(n int, kind string, at time.Time) string {
		t.Helper()
		id := fmt.Sprintf("job:%032x", n)
		req, err := json.Marshal(map[string]string{"kind": kind})
		if err != nil {
			t.Fatal(err)
		}
		queued, err := json.Marshal(record{SchemaVersion: 1, Event: Queued, At: at.Format(time.RFC3339Nano), Kind: kind, Request: req})
		if err != nil {
			t.Fatal(err)
		}
		done, err := json.Marshal(record{SchemaVersion: 1, Event: "finished", At: at.Add(time.Second).Format(time.RFC3339Nano), Status: Succeeded})
		if err != nil {
			t.Fatal(err)
		}
		body := append(append(queued, '\n'), done...)
		body = append(body, '\n')
		if err := os.WriteFile(filepath.Join(dir, fileID(id)+".jsonl"), body, 0o600); err != nil {
			t.Fatal(err)
		}
		return id
	}
	keep := write(1, "keep", base)
	for n := 2; n <= 101; n++ {
		write(n, "drop", base.Add(time.Duration(n)*time.Minute))
	}
	match := func(j Job) bool { return j.Kind == "keep" }
	got, err := s.ListMatching(match)
	if err != nil || len(got) != 1 || got[0].ID != keep {
		t.Fatalf("older match hidden: %+v %v", got, err)
	}
	plain, err := s.List()
	if err != nil || len(plain) != maxListed {
		t.Fatal(len(plain), err)
	}
	for _, j := range plain {
		if j.ID == keep || j.Kind != "drop" {
			t.Fatalf("unfiltered list hid a newer job for the old match: %+v", j)
		}
	}
	for n := 102; n <= 221; n++ {
		write(n, "keep", base.Add(time.Duration(n)*time.Minute))
	}
	got, err = s.ListMatching(match)
	if err != nil || len(got) != maxListed || got[len(got)-1].ID == keep {
		t.Fatalf("newest matches: %d %v", len(got), err)
	}
	for i := 1; i < len(got); i++ {
		if got[i].Created > got[i-1].Created {
			t.Fatalf("order %s then %s", got[i-1].Created, got[i].Created)
		}
	}
	none, err := s.ListMatching(func(Job) bool { return false })
	if err != nil || none == nil || len(none) != 0 {
		t.Fatalf("empty match: %#v %v", none, err)
	}
}

func TestTwoStoresShareOneUnfinishedBound(t *testing.T) {
	dir := t.TempDir()
	a, err := Open(dir, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	b, err := Open(dir, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		a.Close()
		b.Close()
		_ = a.Wait(context.Background())
		_ = b.Wait(context.Background())
	})
	release := make(chan struct{})
	t.Cleanup(func() {
		select {
		case <-release:
		default:
			close(release)
		}
	})
	block := func(ctx context.Context, _ func(Progress)) (any, error) {
		select {
		case <-release:
			return nil, nil
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	first, err := a.Start("demo", map[string]int{"n": 1}, block)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.Start("demo", map[string]int{"n": 2}, block); err != nil {
		t.Fatal(err)
	}
	if _, err := a.Start("demo", map[string]int{"n": 3}, block); !errors.Is(err, ErrBusy) {
		t.Fatal("a third unfinished job was accepted", err)
	}
	if _, err := a.Cancel(first.ID); err != nil {
		t.Fatal(err)
	}
	if j := waitFinal(t, a, first.ID); j.Status != Cancelled {
		t.Fatal(j)
	}
	if _, err := b.Start("demo", map[string]int{"n": 4}, block); err != nil {
		t.Fatal("cancelling a job did not release shared capacity", err)
	}
}

func TestUnreadableJobCapacityRefusesTheStart(t *testing.T) {
	s, dir := open(t, 1, 0)
	name := strings.Repeat("ab", 16) + ".jsonl"
	if err := os.WriteFile(filepath.Join(dir, name), []byte("{not json\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	journals := func() int {
		t.Helper()
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatal(err)
		}
		n := 0
		for _, e := range entries {
			if strings.HasSuffix(e.Name(), ".jsonl") {
				n++
			}
		}
		return n
	}
	before := journals()
	_, err := s.Start("demo", nil, func(context.Context, func(Progress)) (any, error) { return nil, nil })
	if !errors.Is(err, errCapacity) || journals() != before {
		t.Fatal(err, journals(), before)
	}
}

// TestJobAdmissionRaceHelper is a child of TestSharedAdmissionIsOneSlotAcrossProcesses.
// It does nothing unless that parent sets NEMALO_JOB_ADMISSION.
func TestJobAdmissionRaceHelper(t *testing.T) {
	dir := os.Getenv("NEMALO_JOB_ADMISSION")
	if dir == "" {
		return
	}
	s, err := Open(dir, 1, 0)
	if err != nil {
		marker("error")
		t.Fatal(err)
	}
	_, err = s.Start("hold", map[string]int{"n": 1}, func(ctx context.Context, _ func(Progress)) (any, error) {
		<-ctx.Done()
		return nil, ctx.Err()
	})
	if errors.Is(err, ErrBusy) {
		marker("busy")
		return
	}
	if err != nil {
		marker("error")
		t.Fatal(err)
	}
	marker("started")
	select {}
}

func TestSharedAdmissionIsOneSlotAcrossProcesses(t *testing.T) {
	dir := t.TempDir()
	var wg sync.WaitGroup
	lines := make([]string, 2)
	errs := make([]string, 2)
	stderrs := make([]*bytes.Buffer, 2)
	cmds := make([]*exec.Cmd, 2)
	for i := range lines {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			exe, err := os.Executable()
			if err != nil {
				errs[i] = err.Error()
				return
			}
			cmd := exec.Command(exe, "-test.run=^TestJobAdmissionRaceHelper$", "-test.count=1")
			cmd.Env = append(os.Environ(), "NEMALO_JOB_ADMISSION="+dir)
			stdout, err := cmd.StdoutPipe()
			if err != nil {
				errs[i] = err.Error()
				return
			}
			stderrs[i] = &bytes.Buffer{}
			cmd.Stderr = stderrs[i]
			if err := cmd.Start(); err != nil {
				errs[i] = err.Error()
				return
			}
			cmds[i] = cmd
			// Leave the process running. Open records a dead owner's job as
			// interrupted, which frees the slot, so killing the winner before
			// the other child answers lets both start.
			lines[i] = readMarker(stdout)
		}(i)
	}
	wg.Wait()
	for _, cmd := range cmds {
		if cmd != nil && cmd.Process != nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	}
	for i, line := range lines {
		if errs[i] != "" {
			t.Fatal(errs[i])
		}
		stderr := ""
		if stderrs[i] != nil {
			stderr = stderrs[i].String()
		}
		if line != "started" && line != "busy" {
			t.Fatalf("marker %q stderr %s", line, stderr)
		}
	}
	got := map[string]int{}
	for _, line := range lines {
		got[line]++
	}
	if got["started"] != 1 || got["busy"] != 1 {
		t.Fatal(lines)
	}
}

// marker writes one word to the process standard output, past the testing
// package's capture, so a parent can read it before this process exits.
func marker(word string) {
	_, _ = syscall.Write(syscall.Stdout, []byte(word+"\n"))
}

func TestRepeatedCancelAddsOneJournalLine(t *testing.T) {
	s, dir := open(t, 1, 1)
	started, release := make(chan struct{}), make(chan struct{})
	job, err := s.Start("demo", map[string]string{}, func(ctx context.Context, _ func(Progress)) (any, error) {
		close(started)
		<-release
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return nil, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-started:
	case <-time.After(5 * time.Second):
		t.Fatal("job did not start")
	}
	for i := 0; i < 1000; i++ {
		if _, err := s.Cancel(job.ID); err != nil {
			t.Fatal(i, err)
		}
	}
	if n := countEvents(t, filepath.Join(dir, fileID(job.ID)+".jsonl"), "cancel_requested"); n != 1 {
		t.Fatal(n)
	}
	close(release)
	if j := waitFinal(t, s, job.ID); j.Status != Cancelled {
		t.Fatal(j.Status)
	}
}

func TestFullProgressJournalStaysReadable(t *testing.T) {
	s, dir := open(t, 1, 0)
	id := "job:" + strings.Repeat("ab", 16)
	if err := s.append(id, record{Event: Queued, Kind: "demo", Request: json.RawMessage(`{}`)}, true); err != nil {
		t.Fatal(err)
	}
	if err := s.append(id, record{Event: Running}, false); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < maxProgress; i++ {
		if err := s.append(id, record{Event: "progress", Progress: &Progress{Phase: "transfer", Done: int64(i), Total: maxProgress, Unit: "bytes"}}, false); err != nil {
			t.Fatal(i, err)
		}
	}
	if err := s.append(id, record{Event: "cancel_requested"}, false); err != nil || s.append(id, record{Event: "cancel_requested"}, false) != nil {
		t.Fatal(err)
	}
	if err := s.append(id, record{Event: "finished", Status: Succeeded}, true); err != nil {
		t.Fatal(err)
	}
	name := filepath.Join(dir, fileID(id)+".jsonl")
	if n := countEvents(t, name, "cancel_requested"); n != 1 {
		t.Fatal("cancels", n)
	}
	if n := countEvents(t, name, "progress"); n != maxProgress {
		t.Fatal("progress", n)
	}
	if _, err := s.read(id); err != nil {
		t.Fatal(err)
	}
	seen := 0
	obs, err := Observe(context.Background(), dir, func(j JournalJob, integrity string) error {
		if j.ID != id || integrity != "complete" || j.Status != Succeeded || j.Progress == nil || j.Progress.Done != maxProgress-1 {
			t.Fatalf("%+v %s", j.Progress, integrity)
		}
		seen++
		return nil
	})
	if err != nil || seen != 1 || !obs.Complete || len(obs.Problems) != 0 {
		t.Fatal(err, seen, obs)
	}
}

func countEvents(t *testing.T, name, event string) int {
	t.Helper()
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, line := range bytes.Split(data, []byte{'\n'}) {
		var probe struct {
			Event string `json:"event"`
		}
		if json.Unmarshal(line, &probe) == nil && probe.Event == event {
			n++
		}
	}
	return n
}

func readMarker(r io.Reader) string {
	done := make(chan string, 1)
	go func() {
		sc := bufio.NewScanner(r)
		if sc.Scan() {
			done <- sc.Text()
			return
		}
		done <- ""
	}()
	select {
	case line := <-done:
		return line
	case <-time.After(20 * time.Second):
		return ""
	}
}
