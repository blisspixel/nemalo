package release

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"io"
	"os"
	"testing"
)

func TestExtractRoundTripKeepsTheExecutableOnly(t *testing.T) {
	payload := []byte("native executable fixture")
	for _, target := range Targets {
		t.Run(target.OS+"_"+target.Arch, func(t *testing.T) {
			dir := t.TempDir()
			art, err := Archive(dir, "0.1.0-alpha.1", target, payload, []byte("license"), []byte("notices"))
			if err != nil {
				t.Fatal(err)
			}
			archive, err := os.ReadFile(dir + string(os.PathSeparator) + art.Name)
			if err != nil {
				t.Fatal(err)
			}
			got, err := ExtractBinary(archive, target.OS)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != string(payload) {
				t.Fatalf("executable bytes %q", got)
			}
		})
	}
}

func TestAssetNamesTheInstallerArchive(t *testing.T) {
	name, member, err := Asset("v0.1.0-alpha.32", "windows", "amd64")
	if err != nil || name != "nemalo_0.1.0-alpha.32_windows_amd64.zip" || member != "nemalo.exe" {
		t.Fatal(name, member, err)
	}
	name, member, err = Asset("0.1.0-alpha.32", "linux", "arm64")
	if err != nil || name != "nemalo_0.1.0-alpha.32_linux_arm64.tar.gz" || member != "nemalo" {
		t.Fatal(name, member, err)
	}
	if _, _, err := Asset("0.1.0", "freebsd", "amd64"); err == nil {
		t.Fatal("accepted an unpublished platform")
	}
	if _, _, err := Asset("latest", "linux", "amd64"); err == nil {
		t.Fatal("accepted a word")
	}
}

func TestExtractRejectsUnsafeMembers(t *testing.T) {
	payload := []byte("binary")
	good := tarGz(t, []tar.Header{
		{Name: "LICENSE", Mode: 0644, Size: 0, Typeflag: tar.TypeReg},
		{Name: "nemalo", Mode: 0755, Size: int64(len(payload)), Typeflag: tar.TypeReg},
	}, payload)
	got, err := ExtractBinary(good, "linux")
	if err != nil || string(got) != string(payload) {
		t.Fatal(err, got)
	}
	cases := []struct {
		name string
		goos string
		body []byte
	}{
		{"empty", "linux", nil},
		{"not gzip", "linux", []byte("nope")},
		{"not zip", "windows", []byte("nope")},
		{"path", "linux", tarGz(t, []tar.Header{{Name: "./nemalo", Mode: 0755, Size: int64(len(payload)), Typeflag: tar.TypeReg}}, payload)},
		{"link", "linux", tarGz(t, []tar.Header{{Name: "nemalo", Typeflag: tar.TypeSymlink, Linkname: "other"}}, nil)},
		{"empty executable", "linux", tarGz(t, []tar.Header{{Name: "nemalo", Mode: 0755, Size: 0, Typeflag: tar.TypeReg}}, nil)},
		{"two executables", "linux", tarGz(t, []tar.Header{{Name: "nemalo", Mode: 0755, Size: int64(len(payload)), Typeflag: tar.TypeReg}, {Name: "nemalo", Mode: 0755, Size: int64(len(payload)), Typeflag: tar.TypeReg}}, append(append([]byte{}, payload...), payload...))},
		{"too large", "linux", tarHeaderOnly(t, tar.Header{Name: "nemalo", Mode: 0755, Size: maxMember + 1, Typeflag: tar.TypeReg})},
		{"zip link", "windows", zipWith(t, "nemalo.exe", os.ModeSymlink|0644, []byte("other"))},
		{"zip path", "windows", zipWith(t, "dir/nemalo.exe", 0755, payload)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := ExtractBinary(tc.body, tc.goos); err == nil {
				t.Fatal("accepted", tc.name)
			}
		})
	}
}

func TestReadMemberBounds(t *testing.T) {
	if _, err := readMember(bytes.NewReader([]byte("ab")), 4); err == nil {
		t.Fatal("short member accepted")
	}
	if _, err := readMember(io.MultiReader(bytes.NewReader([]byte("ab")), bytes.NewReader([]byte("c"))), 2); err == nil {
		t.Fatal("long member accepted")
	}
	got, err := readMember(bytes.NewReader([]byte("ab")), 2)
	if err != nil || string(got) != "ab" {
		t.Fatal(err, got)
	}
}

func TestExtractRejectsExcessiveEntryCount(t *testing.T) {
	headers := make([]tar.Header, maxArchiveEntries+1)
	for i := range headers {
		headers[i] = tar.Header{Name: "empty", Mode: 0644, Size: 0, Typeflag: tar.TypeReg}
	}
	archive := tarGz(t, headers, nil)
	if _, err := ExtractBinary(archive, "linux"); err == nil {
		t.Fatal("tar archive with >1024 entries was accepted")
	}
}

func tarHeaderOnly(t *testing.T, header tar.Header) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	if err := tw.WriteHeader(&header); err != nil {
		t.Fatal(err)
	}
	if err := gz.Flush(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func tarGz(t *testing.T, headers []tar.Header, payload []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	offset := 0
	for _, header := range headers {
		if err := tw.WriteHeader(&header); err != nil {
			t.Fatal(err)
		}
		if header.Size <= 0 {
			continue
		}
		n := int(header.Size)
		if offset+n > len(payload) {
			continue
		}
		if _, err := tw.Write(payload[offset : offset+n]); err != nil {
			t.Fatal(err)
		}
		offset += n
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func zipWith(t *testing.T, name string, mode os.FileMode, payload []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	h := &zip.FileHeader{Name: name, Method: zip.Store}
	h.SetMode(mode)
	w, err := zw.CreateHeader(h)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write(payload); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}
