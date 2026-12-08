package acquisition

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/blisspixel/nemalo/internal/safeio"
)

type outputLockedError struct{}

func (outputLockedError) Error() string {
	return "another acquisition is writing this output folder; wait for it to finish or stop it first"
}

func (outputLockedError) Unwrap() error { return safeio.ErrLocked }

// Test hooks for verifying ownership checks across platforms.
var (
	lockOwnerCheck = platformCheckLockOwner
	lockDirBase    = os.TempDir
)

// lockOutput holds an operating system lock named by the canonical resolved
// identity of the output folder, inside a per-user 0700 subfolder of the
// temporary directory. Two acquisitions reaching one folder through symlinks,
// junctions, or case aliases take the same lock. A lock directory or file not
// owned by the current user is refused.
func lockOutput(output string) (func(), error) {
	key, err := canonicalLockKey(output)
	if err != nil {
		return nil, err
	}
	dir, err := ensureLockDir(lockDirBase())
	if err != nil {
		return nil, fmt.Errorf("prepare acquisition lock directory: %w", err)
	}
	root, err := safeio.OpenRoot(dir)
	if err != nil {
		return nil, fmt.Errorf("open acquisition lock directory: %w", err)
	}
	defer root.Close()
	dirInfo, err := root.Stat(".")
	if err != nil {
		return nil, fmt.Errorf("inspect opened acquisition lock directory: %w", err)
	}
	if err := lockOwnerCheck(dirInfo); err != nil {
		return nil, err
	}
	if runtime.GOOS != "windows" && dirInfo.Mode().Perm()&0o077 != 0 {
		return nil, errors.New("acquisition lock directory is accessible to other users")
	}

	sum := sha256.Sum256([]byte(key))
	name := "nemalo-acquire-" + hex.EncodeToString(sum[:16]) + ".lock"
	if info, statErr := root.Lstat(name); statErr == nil {
		if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
			return nil, errors.New("refusing non-regular acquisition lock file")
		}
		if err := lockOwnerCheck(info); err != nil {
			return nil, err
		}
	} else if !errors.Is(statErr, os.ErrNotExist) {
		return nil, fmt.Errorf("inspect acquisition lock file: %w", statErr)
	}

	f, err := root.OpenFile(name, os.O_RDWR|os.O_CREATE|lockNoFollowFlag, 0o600)
	if err != nil {
		return nil, fmt.Errorf("lock the output folder: %w", err)
	}
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		_ = f.Close()
		return nil, errors.Join(err, errors.New("refusing non-regular acquisition lock file"))
	}
	if err := lockOwnerCheck(info); err != nil {
		_ = f.Close()
		return nil, err
	}
	if err := safeio.TryLock(f, true); err != nil {
		_ = f.Close()
		if errors.Is(err, safeio.ErrLocked) {
			return nil, outputLockedError{}
		}
		return nil, err
	}
	return func() { _ = safeio.Unlock(f); _ = f.Close() }, nil
}

func ensureLockDir(base string) (string, error) {
	dir := filepath.Join(base, lockDirName())
	if err := os.Mkdir(dir, 0o700); err != nil && !errors.Is(err, os.ErrExist) {
		return "", err
	}
	info, err := safeio.Lstat(dir)
	if err != nil {
		return "", err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return "", errors.New("acquisition lock directory must be a real directory, not a link")
	}
	if err := lockOwnerCheck(info); err != nil {
		return "", err
	}
	if runtime.GOOS != "windows" && info.Mode().Perm()&0o077 != 0 {
		return "", errors.New("acquisition lock directory is accessible to other users")
	}
	return dir, nil
}

// canonicalLockKey resolves symlinks and junctions on the deepest existing
// ancestor of output, joins any non-existent trailing components, and folds
// case on case-insensitive platforms so aliases of one output directory map to
// the same lock file.
func canonicalLockKey(output string) (string, error) {
	abs, err := filepath.Abs(output)
	if err != nil {
		return "", err
	}
	cur := filepath.Clean(abs)
	var tail []string
	for {
		resolved, err := safeio.ResolveExistingPath(cur)
		if err == nil {
			parts := make([]string, 0, len(tail)+1)
			parts = append(parts, filepath.Clean(resolved))
			for i := len(tail) - 1; i >= 0; i-- {
				parts = append(parts, tail[i])
			}
			key := filepath.Clean(filepath.Join(parts...))
			if runtime.GOOS == "windows" || runtime.GOOS == "darwin" {
				key = strings.ToLower(key)
			}
			return key, nil
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			key := filepath.Clean(abs)
			if runtime.GOOS == "windows" || runtime.GOOS == "darwin" {
				key = strings.ToLower(key)
			}
			return key, nil
		}
		tail = append(tail, filepath.Base(cur))
		cur = parent
	}
}

var _ fs.FileInfo = (fs.FileInfo)(nil)
