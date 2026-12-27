package release

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/blisspixel/nemalo/internal/safeio"
)

// Test hooks for injecting rename/link failures without altering normal paths.
var (
	replaceRename = os.Rename
	replaceLink   = os.Link
)

// PreviousPath is the one retained copy beside the executable.
func PreviousPath(target string) string {
	dir, base := filepath.Split(target)
	ext := filepath.Ext(base)
	stem := strings.TrimSuffix(base, ext)
	return filepath.Join(dir, stem+".previous"+ext)
}

func rollbackHoldingPath(target string) string {
	dir, base := filepath.Split(target)
	ext := filepath.Ext(base)
	stem := strings.TrimSuffix(base, ext)
	return filepath.Join(dir, stem+".rollback"+ext)
}

// Install replaces target with payload and keeps the previous regular file.
// On Unix, target is hard-linked (or copied) to previous and then replaced in
// one atomic rename followed by a directory sync, so target always resolves to
// an executable. On Windows, a running executable cannot be renamed over in one
// step, so target is moved to previous and the new file is renamed into place.
// A symlink target is refused; the caller resolves a link before calling.
func Install(target string, payload []byte) (previous string, err error) {
	previous, _, err = installWithWarning(target, payload)
	return previous, err
}

func installWithWarning(target string, payload []byte) (previous, warning string, err error) {
	if len(payload) == 0 || len(payload) > maxMember {
		return "", "", errors.New("replacement executable has an unexpected size")
	}
	info, err := os.Lstat(target)
	if err != nil {
		return "", "", err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return "", "", errors.New("the executable is not a regular file")
	}
	dir := filepath.Dir(target)
	temp, err := writeExclusive(dir, filepath.Base(target), payload)
	if err != nil {
		return "", "", err
	}
	previous = PreviousPath(target)
	if runtime.GOOS == "windows" {
		if err := installTwoStep(target, temp, previous); err != nil {
			return "", "", err
		}
		return previous, "", nil
	}
	return installAtomicWithWarning(target, temp, previous)
}

func installAtomic(target, temp, previous string) error {
	_, _, err := installAtomicWithWarning(target, temp, previous)
	return err
}

// installAtomicWithWarning preserves target at a staging backup before replacing target
// atomically, then swaps the staging backup into previous so an existing
// rollback copy is never lost on a failed install.
func installAtomicWithWarning(target, temp, previous string) (string, string, error) {
	prevInfo, err := os.Lstat(previous)
	prevExists := false
	if err == nil {
		if prevInfo.Mode()&os.ModeSymlink != 0 || !prevInfo.Mode().IsRegular() {
			_ = os.Remove(temp)
			return "", "", errors.New("the previous executable is not a regular file")
		}
		prevExists = true
	} else if !errors.Is(err, os.ErrNotExist) {
		_ = os.Remove(temp)
		return "", "", err
	}
	if !prevExists {
		if err := linkOrCopy(target, previous); err != nil {
			_ = os.Remove(temp)
			return "", "", err
		}
		if err := replaceRename(temp, target); err != nil {
			_ = os.Remove(temp)
			return "", "", err
		}
		return previous, "", safeio.SyncDirPath(filepath.Dir(target))
	}
	prevTemp := previous + ".new"
	if err := removeRegular(prevTemp); err != nil {
		_ = os.Remove(temp)
		return "", "", err
	}
	if err := linkOrCopy(target, prevTemp); err != nil {
		_ = os.Remove(temp)
		return "", "", err
	}
	if err := replaceRename(temp, target); err != nil {
		_ = os.Remove(temp)
		_ = os.Remove(prevTemp)
		return "", "", err
	}
	if err := replaceRename(prevTemp, previous); err != nil {
		warning := fmt.Sprintf("installed replacement executable, but could not move the displaced copy to %s; it remains at %s (%v)", previous, prevTemp, err)
		return prevTemp, warning, nil
	}
	return previous, "", safeio.SyncDirPath(filepath.Dir(target))
}

// installTwoStep moves any existing previous copy aside before rotating target
// into previous and renaming temp into place. Used on Windows, where replacing
// a running executable in place is not permitted.
func installTwoStep(target, temp, previous string) error {
	heldPrev := ""
	if info, err := os.Lstat(previous); err == nil {
		if !info.Mode().IsRegular() {
			_ = os.Remove(temp)
			return errors.New("previous executable path is not a regular file")
		}
		heldPrev = previous + ".old"
		if err := removeRegular(heldPrev); err != nil {
			_ = os.Remove(temp)
			return err
		}
		if err := replaceRename(previous, heldPrev); err != nil {
			_ = os.Remove(temp)
			return err
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		_ = os.Remove(temp)
		return err
	}
	if err := replaceRename(target, previous); err != nil {
		if heldPrev != "" {
			_ = replaceRename(heldPrev, previous)
		}
		_ = os.Remove(temp)
		return err
	}
	if err := replaceRename(temp, target); err != nil {
		undo := replaceRename(previous, target)
		if undo == nil && heldPrev != "" {
			_ = replaceRename(heldPrev, previous)
		}
		if undo != nil {
			return errors.Join(err, undo)
		}
		_ = os.Remove(temp)
		return err
	}
	if heldPrev != "" {
		_ = removeRegular(heldPrev)
	}
	return safeio.SyncDirPath(filepath.Dir(target))
}

// Rollback swaps target with the retained previous file. Doing it again
// returns to the bytes that were current. If an earlier rollback swapped
// target but could not rename its holding file to previous, Rollback recovers
// that holding file so a subsequent rollback still works. Once target has been
// swapped, a failure moving the displaced copy into previous succeeds with a
// non-empty warning rather than reporting a failed rollback.
func Rollback(target string) (previous, warning string, err error) {
	info, err := os.Lstat(target)
	if err != nil {
		return "", "", err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return "", "", errors.New("the executable is not a regular file")
	}
	previous = PreviousPath(target)
	holding := rollbackHoldingPath(target)
	dir := filepath.Dir(target)
	old, err := os.Lstat(previous)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return "", "", err
		}
		// Recover a displaced copy left behind if a prior rollback's final
		// rename from holding to previous failed.
		held, holdErr := os.Lstat(holding)
		if holdErr != nil || held.Mode()&os.ModeSymlink != 0 || !held.Mode().IsRegular() {
			return "", "", errors.New("there is no previous executable beside this one")
		}
		if err := replaceRename(holding, previous); err != nil {
			return "", "", err
		}
		if err := safeio.SyncDirPath(dir); err != nil {
			return "", "", err
		}
		old, err = os.Lstat(previous)
		if err != nil {
			return "", "", err
		}
	}
	if old.Mode()&os.ModeSymlink != 0 || !old.Mode().IsRegular() {
		return "", "", errors.New("the previous executable is not a regular file")
	}
	if err := removeRegular(holding); err != nil {
		return "", "", err
	}
	if runtime.GOOS == "windows" {
		if err := replaceRename(target, holding); err != nil {
			return "", "", err
		}
		if err := replaceRename(previous, target); err != nil {
			if undo := replaceRename(holding, target); undo != nil {
				return "", "", errors.Join(err, undo)
			}
			return "", "", err
		}
	} else {
		if err := linkOrCopy(target, holding); err != nil {
			return "", "", err
		}
		if err := replaceRename(previous, target); err != nil {
			_ = os.Remove(holding)
			return "", "", err
		}
	}
	_ = safeio.SyncDirPath(dir)
	if err := replaceRename(holding, previous); err != nil {
		return holding, fmt.Sprintf("the executable was restored, but moving the displaced copy to %s failed (%v); it remains at %s for a later rollback", previous, err, holding), nil
	}
	if err := safeio.SyncDirPath(dir); err != nil {
		return previous, fmt.Sprintf("the executable was restored, but syncing %s failed (%v)", dir, err), nil
	}
	return previous, "", nil
}

func linkOrCopy(src, dst string) error {
	if err := replaceLink(src, dst); err == nil {
		return nil
	}
	raw, err := os.ReadFile(src)
	if err != nil {
		return err
	}
	tmp, err := writeExclusive(filepath.Dir(dst), filepath.Base(dst), raw)
	if err != nil {
		return err
	}
	if err := replaceRename(tmp, dst); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return nil
}

func writeExclusive(dir, base string, payload []byte) (string, error) {
	var nonce [8]byte
	if _, err := io.ReadFull(rand.Reader, nonce[:]); err != nil {
		return "", err
	}
	ext := filepath.Ext(base)
	stem := strings.TrimSuffix(base, ext)
	name := filepath.Join(dir, stem+".new-"+hex.EncodeToString(nonce[:])+ext)
	f, err := os.OpenFile(name, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o755)
	if err != nil {
		return "", err
	}
	n, writeErr := f.Write(payload)
	if writeErr == nil && n != len(payload) {
		writeErr = io.ErrShortWrite
	}
	err = errors.Join(writeErr, f.Sync(), f.Chmod(0o755), f.Close())
	if err != nil {
		_ = os.Remove(name)
		return "", err
	}
	return name, nil
}

func removeRegular(name string) error {
	info, err := os.Lstat(name)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return errors.New("the previous executable is not a regular file")
	}
	return os.Remove(name)
}
