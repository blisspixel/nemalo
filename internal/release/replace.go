package release

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// PreviousPath is the one retained copy beside the executable.
func PreviousPath(target string) string {
	dir, base := filepath.Split(target)
	ext := filepath.Ext(base)
	stem := strings.TrimSuffix(base, ext)
	return filepath.Join(dir, stem+".previous"+ext)
}

// Install replaces target with payload and keeps the previous regular file.
// The rename stays in target's directory. A symlink target is refused; the
// caller resolves a link before calling.
func Install(target string, payload []byte) (previous string, err error) {
	if len(payload) == 0 || len(payload) > maxMember {
		return "", errors.New("replacement executable has an unexpected size")
	}
	info, err := os.Lstat(target)
	if err != nil {
		return "", err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return "", errors.New("the executable is not a regular file")
	}
	dir := filepath.Dir(target)
	temp, err := writeExclusive(dir, filepath.Base(target), payload)
	if err != nil {
		return "", err
	}
	previous = PreviousPath(target)
	if err := removeRegular(previous); err != nil {
		_ = os.Remove(temp)
		return "", err
	}
	if err := os.Rename(target, previous); err != nil {
		_ = os.Remove(temp)
		return "", err
	}
	if err := os.Rename(temp, target); err != nil {
		if undo := os.Rename(previous, target); undo != nil {
			return "", errors.Join(err, undo)
		}
		_ = os.Remove(temp)
		return "", err
	}
	return previous, nil
}

// Rollback swaps target with the retained previous file. Doing it again
// returns to the bytes that were current.
func Rollback(target string) (previous string, err error) {
	info, err := os.Lstat(target)
	if err != nil {
		return "", err
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return "", errors.New("the executable is not a regular file")
	}
	previous = PreviousPath(target)
	old, err := os.Lstat(previous)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return "", errors.New("there is no previous executable beside this one")
		}
		return "", err
	}
	if old.Mode()&os.ModeSymlink != 0 || !old.Mode().IsRegular() {
		return "", errors.New("the previous executable is not a regular file")
	}
	dir, base := filepath.Split(target)
	ext := filepath.Ext(base)
	stem := strings.TrimSuffix(base, ext)
	holding := filepath.Join(dir, stem+".rollback"+ext)
	if err := removeRegular(holding); err != nil {
		return "", err
	}
	if err := os.Rename(target, holding); err != nil {
		return "", err
	}
	if err := os.Rename(previous, target); err != nil {
		if undo := os.Rename(holding, target); undo != nil {
			return "", errors.Join(err, undo)
		}
		return "", err
	}
	if err := os.Rename(holding, previous); err != nil {
		return "", err
	}
	return previous, nil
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
