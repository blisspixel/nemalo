package release

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"os"
)

const (
	maxArchive        = 128 << 20
	maxMember         = 128 << 20
	maxExpanded       = 160 << 20
	maxArchiveEntries = 1024
)

// Asset is the archive file and the executable member for one target.
func Asset(version, goos, goarch string) (archive, member string, err error) {
	version = Bare(version)
	if !Valid(version) {
		return "", "", errors.New("invalid release version")
	}
	target := Target{goos, goarch}
	known := false
	for _, item := range Targets {
		known = known || item == target
	}
	if !known {
		return "", "", errors.New("no published archive for this platform")
	}
	member = "nemalo"
	ext := ".tar.gz"
	if goos == "windows" {
		member = "nemalo.exe"
		ext = ".zip"
	}
	return fmt.Sprintf("nemalo_%s_%s_%s%s", version, goos, goarch, ext), member, nil
}

// ExtractBinary returns the one regular executable member. Other members are
// counted toward the expanded budget and discarded. A link, a path, or a
// second copy of the executable is refused.
func ExtractBinary(archive []byte, goos string) ([]byte, error) {
	if len(archive) == 0 || len(archive) > maxArchive {
		return nil, errors.New("release archive has an unexpected size")
	}
	member := "nemalo"
	if goos == "windows" {
		member = "nemalo.exe"
		return extractZip(archive, member)
	}
	return extractTar(archive, member)
}

func extractTar(archive []byte, member string) ([]byte, error) {
	gz, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		return nil, errors.New("release archive is not a gzip tar")
	}
	defer gz.Close()
	lr := &io.LimitedReader{R: gz, N: maxExpanded + 1}
	tr := tar.NewReader(lr)
	var found []byte
	var used int64
	entries := 0
	for {
		header, err := tr.Next()
		if errors.Is(err, io.EOF) {
			if lr.N == 0 {
				return nil, errors.New("release archive expands too far")
			}
			break
		}
		if err != nil {
			if lr.N == 0 {
				return nil, errors.New("release archive expands too far")
			}
			return nil, errors.New("release archive is not a gzip tar")
		}
		entries++
		if entries > maxArchiveEntries {
			return nil, errors.New("release archive contains too many entries")
		}
		if header.Size < 0 || header.Size > maxMember || used > maxExpanded-header.Size {
			return nil, errors.New("release archive expands too far")
		}
		used += header.Size
		payload, err := readMember(tr, header.Size)
		if err != nil {
			return nil, err
		}
		if header.Name != member {
			continue
		}
		if header.Typeflag != tar.TypeReg {
			return nil, errors.New("release executable is not a regular file")
		}
		if len(payload) == 0 {
			return nil, errors.New("release executable is empty")
		}
		if found != nil {
			return nil, errors.New("release archive contains more than one executable")
		}
		found = payload
	}
	if found == nil {
		return nil, errors.New("release archive does not contain the executable")
	}
	return found, nil
}

func extractZip(archive []byte, member string) ([]byte, error) {
	reader, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		return nil, errors.New("release archive is not a zip")
	}
	if len(reader.File) > maxArchiveEntries {
		return nil, errors.New("release archive contains too many entries")
	}
	var found []byte
	var used uint64
	for _, file := range reader.File {
		if file.UncompressedSize64 > maxMember || used > maxExpanded-file.UncompressedSize64 {
			return nil, errors.New("release archive expands too far")
		}
		used += file.UncompressedSize64
		rc, err := file.Open()
		if err != nil {
			return nil, errors.New("release archive is not a zip")
		}
		payload, readErr := readMember(rc, int64(file.UncompressedSize64))
		closeErr := rc.Close()
		if err := errors.Join(readErr, closeErr); err != nil {
			return nil, err
		}
		if file.Name != member {
			continue
		}
		if file.FileInfo().Mode()&os.ModeSymlink != 0 || !file.FileInfo().Mode().IsRegular() {
			return nil, errors.New("release executable is not a regular file")
		}
		if len(payload) == 0 {
			return nil, errors.New("release executable is empty")
		}
		if found != nil {
			return nil, errors.New("release archive contains more than one executable")
		}
		found = payload
	}
	if found == nil {
		return nil, errors.New("release archive does not contain the executable")
	}
	return found, nil
}

func readMember(r io.Reader, size int64) ([]byte, error) {
	if size < 0 || size > maxMember {
		return nil, errors.New("release archive expands too far")
	}
	buf := make([]byte, size)
	if _, err := io.ReadFull(r, buf); err != nil {
		return nil, errors.New("release archive ended early")
	}
	extra := make([]byte, 1)
	if n, err := r.Read(extra); n > 0 || (err != nil && !errors.Is(err, io.EOF)) {
		if n > 0 {
			return nil, errors.New("release archive member is larger than it declared")
		}
		return nil, errors.New("release archive ended early")
	}
	return buf, nil
}
