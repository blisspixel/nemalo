package library

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/blisspixel/nemalo/internal/inventory"
	"github.com/blisspixel/nemalo/internal/safeio"
)

func TestDirectorySyncCalledOnJournalCreationAndPublishing(t *testing.T) {
	var mu sync.Mutex
	var synced []string
	restore := safeio.SetSyncDirHook(func(dir string) error {
		mu.Lock()
		synced = append(synced, dir)
		mu.Unlock()
		return nil
	})
	defer restore()

	dir := t.TempDir()
	lib := filepath.Join(dir, "lib")
	if err := os.Mkdir(lib, 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := Initialize(context.Background(), lib); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	initCalls := append([]string(nil), synced...)
	synced = nil
	mu.Unlock()
	if len(initCalls) < 3 {
		t.Fatalf("expected dir syncs during Initialize (.nemalo, lock, journal), got %v", initCalls)
	}

	srcDir := filepath.Join(dir, "src")
	if err := os.Mkdir(srcDir, 0o700); err != nil {
		t.Fatal(err)
	}
	epub := writeEPUB(t, srcDir)
	if _, err := Import(context.Background(), ImportRequest{Library: lib, Source: epub, Apply: true}); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	importCalls := append([]string(nil), synced...)
	synced = nil
	mu.Unlock()
	var controlPrefix string
	for _, p := range importCalls {
		slash := filepath.ToSlash(p)
		if idx := strings.Index(slash, "/assets/sha256/"); idx > 0 {
			controlPrefix = slash[:idx]
			break
		}
	}
	var sawControl bool
	for _, p := range importCalls {
		slash := filepath.ToSlash(p)
		if slash == controlPrefix || strings.HasSuffix(slash, "/.nemalo") {
			sawControl = true
		}
	}
	if controlPrefix == "" || !sawControl {
		t.Fatalf("expected dir sync on control and asset dir during Import, got %v", importCalls)
	}

	snapOut := filepath.Join(dir, "snap.json")
	snap, err := Build(context.Background(), srcDir, inventory.Defaults(), false)
	if err != nil {
		t.Fatal(err)
	}
	if err := Save(context.Background(), snapOut, &snap); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	snapCalls := append([]string(nil), synced...)
	mu.Unlock()
	if len(snapCalls) == 0 {
		t.Fatal("expected dir sync after snapshot publication")
	}
}
