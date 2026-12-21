package library

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/blisspixel/nemalo/internal/safeio"
)

func libraryControlRoots(libraryDir string) ([]string, error) {
	if libraryDir == "" {
		return nil, nil
	}
	absLib, err := filepath.Abs(libraryDir)
	if err != nil {
		return nil, err
	}
	roots := []string{absLib}
	if resolved, err := safeio.ResolveExistingPath(absLib); err == nil && resolved != absLib {
		roots = append(roots, resolved)
	}
	return roots, nil
}

func pathInLibraryProtected(roots []string, target string) bool {
	for _, root := range roots {
		if safeio.Contains(filepath.Join(root, ".nemalo"), target) ||
			safeio.Contains(filepath.Join(root, "assets"), target) ||
			safeio.Contains(filepath.Join(root, "cleanup"), target) {
			return true
		}
	}
	return false
}

// validSingleLineText accepts non-empty valid UTF-8 up to max bytes without any
// C0/C1/DEL control runes or Unicode Cf format/bidi override characters.
func validSingleLineText(value string, max int) bool {
	if value == "" || len(value) > max || !utf8.ValidString(value) {
		return false
	}
	return strings.IndexFunc(value, func(r rune) bool {
		return unicode.IsControl(r) || unicode.Is(unicode.Cf, r)
	}) < 0
}

// validMultiLineText accepts valid UTF-8 up to max bytes allowing line breaks
// and tabs, while rejecting all other control and Unicode Cf bidi characters.
func validMultiLineText(value string, max int) bool {
	if len(value) > max || !utf8.ValidString(value) {
		return false
	}
	return strings.IndexFunc(value, func(r rune) bool {
		if r == '\n' || r == '\r' || r == '\t' {
			return false
		}
		return unicode.IsControl(r) || unicode.Is(unicode.Cf, r)
	}) < 0
}

// validateOutsideLibraryControl refuses any user-owned file path inside a
// library's .nemalo control directory, stored assets, or cleanup holding area,
// or via a symlink/reparse point.
func validateOutsideLibraryControl(filePath, libraryDir, label string) (string, error) {
	if filePath == "" {
		return "", fmt.Errorf("%s requires a file path", label)
	}
	absOut, err := filepath.Abs(filePath)
	if err != nil {
		return "", err
	}
	if safeio.HasElement(absOut, ".nemalo") {
		return "", fmt.Errorf("%s must stay outside .nemalo", label)
	}
	roots, err := libraryControlRoots(libraryDir)
	if err != nil {
		return "", err
	}
	if pathInLibraryProtected(roots, absOut) {
		return "", fmt.Errorf("%s must stay outside the library control, assets, and cleanup directories", label)
	}
	if info, err := safeio.Lstat(absOut); err == nil {
		if info.Mode()&os.ModeSymlink != 0 || info.IsDir() || !info.Mode().IsRegular() {
			return "", fmt.Errorf("%s must be a regular file, not a directory or link", label)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	return absOut, nil
}

func checkResolvedUserParent(resolvedParent, libraryDir, label string) error {
	if safeio.HasElement(resolvedParent, ".nemalo") {
		return fmt.Errorf("%s must stay outside .nemalo", label)
	}
	roots, err := libraryControlRoots(libraryDir)
	if err != nil {
		return err
	}
	if pathInLibraryProtected(roots, resolvedParent) {
		return fmt.Errorf("%s must stay outside the library control, assets, and cleanup directories", label)
	}
	return nil
}

func readUserJSONBytes(ctx context.Context, filePath, libraryDir, label string, maxBytes int64) (string, []byte, error) {
	if err := ctx.Err(); err != nil {
		return "", nil, err
	}
	abs, err := validateOutsideLibraryControl(filePath, libraryDir, label)
	if err != nil {
		return "", nil, err
	}
	parent, base := filepath.Dir(abs), filepath.Base(abs)
	if base == "." || base == ".." || strings.Contains(base, "\x00") {
		return "", nil, fmt.Errorf("%s requires a file name", label)
	}
	root, _, err := safeio.OpenResolvedRootChecked(parent, func(resolved string) error {
		return checkResolvedUserParent(resolved, libraryDir, label)
	})
	if err != nil {
		return "", nil, err
	}
	defer root.Close()
	info, err := root.Lstat(base)
	if err != nil {
		return "", nil, err
	}
	if !info.Mode().IsRegular() || info.Size() < 2 || info.Size() > maxBytes {
		return "", nil, fmt.Errorf("%s must be a regular JSON file of at most %d bytes", label, maxBytes)
	}
	f, err := safeio.OpenRegular(root, base, info, os.O_RDONLY)
	if err != nil {
		return "", nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(importReader{ctx, f}, maxBytes+1))
	if err != nil {
		return "", nil, err
	}
	if int64(len(data)) != info.Size() || int64(len(data)) > maxBytes || !utf8.Valid(data) {
		return "", nil, fmt.Errorf("%s is unreadable, changed while reading, or invalid UTF-8", label)
	}
	if err := uniqueKeys(data); err != nil {
		return "", nil, fmt.Errorf("%s contains duplicate JSON keys", label)
	}
	return abs, data, nil
}

func decodeStrictJSON(data []byte, dst any, label string) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return fmt.Errorf("%s is malformed JSON: %w", label, err)
	}
	var extra any
	if err := dec.Decode(&extra); !errors.Is(err, io.EOF) {
		return fmt.Errorf("%s contains trailing data after the JSON value", label)
	}
	return nil
}

func writeUserJSONFile(ctx context.Context, filePath, libraryDir, label string, maxBytes int64, payload any) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	abs, err := validateOutsideLibraryControl(filePath, libraryDir, label)
	if err != nil {
		return "", err
	}
	parent, base := filepath.Dir(abs), filepath.Base(abs)
	if base == "." || base == ".." || strings.Contains(base, "\x00") || strings.HasPrefix(base, ".nemalo") {
		return "", fmt.Errorf("%s requires a valid file name outside .nemalo", label)
	}
	data, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		return "", err
	}
	data = append(data, '\n')
	if int64(len(data)) > maxBytes {
		return "", fmt.Errorf("%s exceeds maximum size of %d bytes", label, maxBytes)
	}
	root, _, err := safeio.OpenResolvedRootChecked(parent, func(resolved string) error {
		return checkResolvedUserParent(resolved, libraryDir, label)
	})
	if err != nil {
		return "", fmt.Errorf("%s directory: %w", label, err)
	}
	defer root.Close()
	if info, err := root.Lstat(base); err == nil {
		if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
			return "", fmt.Errorf("%s target must be a regular file, not a directory or link", label)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	if err := safeio.EnsureSpaceIn(root, int64(len(data))); err != nil {
		return "", err
	}
	var rnd [8]byte
	if _, err := rand.Read(rnd[:]); err != nil {
		return "", err
	}
	tmp := "nemalo-tmp-" + hex.EncodeToString(rnd[:]) + ".json"
	f, err := root.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return "", err
	}
	_, writeErr := f.Write(data)
	syncErr, closeErr := f.Sync(), f.Close()
	if err := errors.Join(writeErr, syncErr, closeErr); err != nil {
		_ = root.Remove(tmp)
		return "", err
	}
	if err := root.Rename(tmp, base); err != nil {
		_ = root.Remove(tmp)
		return "", err
	}
	if err := safeio.SyncDir(root); err != nil {
		return "", err
	}
	return abs, nil
}

func readLibraryHoldings(ctx context.Context, libraryDir, notInitDetail string) (absLib, libraryID string, lines []Holding, err error) {
	absLib, err = filepath.Abs(libraryDir)
	if err != nil {
		return "", "", nil, err
	}
	state, err := LibraryStatus(ctx, absLib)
	if err != nil {
		return "", "", nil, err
	}
	if state.Status != "initialized" {
		return "", "", nil, &NotInitialized{Directory: libraryDir, Detail: notInitDetail}
	}
	control, _, err := openControl(absLib, false)
	if err != nil {
		return "", "", nil, err
	}
	_, lines, err = lockedManaged(control, state.LibraryID)
	closeErr := control.close()
	if err != nil {
		return "", "", nil, errors.Join(err, closeErr)
	}
	if closeErr != nil {
		return "", "", nil, closeErr
	}
	return absLib, state.LibraryID, lines, nil
}
