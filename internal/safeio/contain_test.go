package safeio

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestContains(t *testing.T) {
	root := t.TempDir()
	child := filepath.Join(root, "child")
	if err := os.Mkdir(child, 0o700); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(child, "book.epub")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	outsideDir := t.TempDir()
	outside := filepath.Join(outsideDir, "other.epub")
	if err := os.WriteFile(outside, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name   string
		root   string
		target string
		want   bool
	}{
		{"child", root, file, true},
		{"folder itself", root, root, true},
		{"parent", root, filepath.Dir(root), false},
		{"dot dot", root, filepath.Join(root, ".."), false},
		{"sibling", root, outside, false},
	}
	flipped := flipOneLetter(root)
	if flipped != root {
		wantCase := runtime.GOOS == "windows" || runtime.GOOS == "darwin"
		cases = append(cases, struct {
			name   string
			root   string
			target string
			want   bool
		}{"case", root, filepath.Join(flipped, "child", "book.epub"), wantCase})
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := Contains(tc.root, tc.target); got != tc.want {
				t.Fatalf("Contains(%q, %q) = %v, want %v", tc.root, tc.target, got, tc.want)
			}
		})
	}

	linkDir := t.TempDir()
	link := filepath.Join(linkDir, "alias")
	if err := os.Symlink(file, link); err != nil {
		t.Log("symlink unavailable", err)
		return
	}
	if !Contains(root, link) {
		t.Fatal("symlink to a file inside the root was not contained")
	}
	dirLink := filepath.Join(linkDir, "dir")
	if err := os.Symlink(child, dirLink); err != nil {
		t.Fatal(err)
	}
	if !Contains(root, filepath.Join(dirLink, "book.epub")) {
		t.Fatal("path through a directory symlink was not contained")
	}
	if Contains(child, filepath.Join(dirLink, "..")) {
		t.Fatal("a parent reached through .. was contained")
	}
}

func TestHasElement(t *testing.T) {
	root := t.TempDir()
	control := filepath.Join(root, ".nemalo")
	if err := os.Mkdir(control, 0o700); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(control, "pkt")
	if !HasElement(file, ".nemalo") {
		t.Fatal("control element missed")
	}
	if HasElement(filepath.Join(root, "pkt"), ".nemalo") {
		t.Fatal("ordinary path reported as control")
	}
	if HasElement(file, "") || HasElement(file, ".") || HasElement(file, "..") {
		t.Fatal("empty element matched")
	}
	if runtime.GOOS == "windows" || runtime.GOOS == "darwin" {
		folded := filepath.Join(root, ".NEMALO", "pkt")
		if !HasElement(folded, ".nemalo") {
			t.Fatal("case-only control element missed")
		}
	}
	link := filepath.Join(t.TempDir(), "ctrl")
	if err := os.Symlink(control, link); err != nil {
		t.Log("symlink unavailable", err)
		return
	}
	if !HasElement(filepath.Join(link, "pkt"), ".nemalo") {
		t.Fatal("control directory reached through a link was missed")
	}
}

func flipOneLetter(path string) string {
	chars := []rune(path)
	for i, c := range chars {
		switch {
		case c >= 'a' && c <= 'z':
			chars[i] = c - 'a' + 'A'
			return string(chars)
		case c >= 'A' && c <= 'Z':
			chars[i] = c - 'A' + 'a'
			return string(chars)
		}
	}
	return path
}
