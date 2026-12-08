package safeio

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
)

var (
	syncDirHookMu sync.RWMutex
	syncDirHook   func(string) error
)

// DirSyncSupported reports whether this platform flushes directory entries via
// fsync on directory descriptors (Linux and macOS). On Windows, directory sync
// is a no-op because FlushFileBuffers on directories requires elevated rights.
func DirSyncSupported() bool { return dirSyncSupported }

// SetSyncDirHook replaces directory syncing for tests and returns a restore
// function. Passing nil restores the platform implementation.
func SetSyncDirHook(fn func(string) error) func() {
	syncDirHookMu.Lock()
	prev := syncDirHook
	syncDirHook = fn
	syncDirHookMu.Unlock()
	return func() {
		syncDirHookMu.Lock()
		syncDirHook = prev
		syncDirHookMu.Unlock()
	}
}

func currentSyncDirHook() func(string) error {
	syncDirHookMu.RLock()
	fn := syncDirHook
	syncDirHookMu.RUnlock()
	return fn
}

// SyncDir flushes directory entries for root after a creating write or rename.
func SyncDir(root *os.Root) error {
	if root == nil {
		return nil
	}
	if fn := currentSyncDirHook(); fn != nil {
		return fn(root.Name())
	}
	return platformSyncDir(root)
}

// SyncSubdir flushes directory entries for a relative directory inside root.
func SyncSubdir(root *os.Root, rel string) error {
	if root == nil {
		return nil
	}
	clean := filepath.Clean(rel)
	if clean == "" || clean == "." {
		return SyncDir(root)
	}
	if fn := currentSyncDirHook(); fn != nil {
		return fn(filepath.Join(root.Name(), clean))
	}
	sub, err := OpenRootIn(root, clean)
	if err != nil {
		return err
	}
	defer sub.Close()
	return platformSyncDir(sub)
}

// SyncDirPath flushes directory entries for the named directory path.
func SyncDirPath(dir string) error {
	if dir == "" {
		return nil
	}
	if fn := currentSyncDirHook(); fn != nil {
		return fn(dir)
	}
	return platformSyncDirPath(dir)
}

// ResolveExistingPath resolves symlinks and Windows junctions for an existing
// path to its canonical physical path. On Windows, extended-length prefixes
// (\\?\ and \\?\UNC\) are normalized to standard Win32 form for consistent
// comparison.
func ResolveExistingPath(name string) (string, error) {
	resolved, err := resolvedRootPath(name)
	if err != nil {
		return "", err
	}
	return normalizeResolvedPath(resolved), nil
}

func normalizeResolvedPath(p string) string {
	if p == "" {
		return p
	}
	if runtime.GOOS == "windows" {
		if len(p) > 8 && strings.EqualFold(p[:8], `\\?\UNC\`) {
			p = `\\` + p[8:]
		} else if len(p) > 4 && p[:4] == `\\?\` {
			p = p[4:]
		}
	}
	return filepath.Clean(p)
}
