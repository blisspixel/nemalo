package safeio

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// Contains reports whether target is root or lies inside it. The paths are
// compared as given and through the longest existing prefix resolved by
// links. On Windows and macOS the path comparison ignores case. An existing
// ancestor of target is also compared with root by file identity. The
// directory itself is contained. A parent reached with .. is not.
func Contains(root, target string) bool {
	root = filepath.Clean(root)
	target = filepath.Clean(target)
	resolvedRoot := canonicalPath(root)
	resolvedTarget := canonicalPath(target)
	return withinFold(root, target) || withinFold(resolvedRoot, resolvedTarget) ||
		ancestorIs(root, target) || ancestorIs(resolvedRoot, resolvedTarget)
}

// WithinResolved is the strict allow-side containment check: it requires root
// to resolve to an existing path and reports whether target's canonical
// physical path (resolving symlinks and Windows NTFS junctions on its deepest
// existing prefix) lies inside that resolved root. Unlike Contains, it never
// ORs lexical containment.
func WithinResolved(root, target string) bool {
	resolvedRoot, err := ResolveExistingPath(filepath.Clean(root))
	if err != nil {
		return false
	}
	resolvedTarget := canonicalPath(filepath.Clean(target))
	return withinFold(resolvedRoot, resolvedTarget)
}

// HasElement reports whether path, or the longest existing prefix resolved
// through links, has a path element equal to element. On Windows and macOS
// that comparison ignores case.
func HasElement(path, element string) bool {
	if element == "" || element == "." || element == ".." {
		return false
	}
	return elementIs(path, element) || elementIs(canonicalPath(path), element)
}

func elementIs(path, element string) bool {
	path = filepath.Clean(path)
	for {
		if foldEqual(filepath.Base(path), element) {
			return true
		}
		parent := filepath.Dir(path)
		if parent == path {
			return false
		}
		path = parent
	}
}

func foldEqual(a, b string) bool {
	if runtime.GOOS == "windows" || runtime.GOOS == "darwin" {
		return strings.EqualFold(a, b)
	}
	return a == b
}

func withinFold(root, target string) bool {
	if runtime.GOOS == "windows" || runtime.GOOS == "darwin" {
		root, target = strings.ToLower(root), strings.ToLower(target)
	}
	rel, err := filepath.Rel(root, target)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// canonicalPath resolves the longest existing prefix of p through symlinks and
// Windows NTFS junctions and keeps any non-existent trailing components.
func canonicalPath(p string) string {
	p = normalizeResolvedPath(filepath.Clean(p))
	rest := ""
	for q := p; ; {
		if r, err := ResolveExistingPath(q); err == nil {
			if rest == "" {
				return r
			}
			return filepath.Join(r, rest)
		}
		parent := filepath.Dir(q)
		if parent == q {
			return p
		}
		rest = filepath.Join(filepath.Base(q), rest)
		q = parent
	}
}

func ancestorIs(root, p string) bool {
	ri, err := os.Stat(root)
	if err != nil {
		return false
	}
	for q := p; ; q = filepath.Dir(q) {
		if qi, err := os.Stat(q); err == nil && os.SameFile(ri, qi) {
			return true
		}
		if filepath.Dir(q) == q {
			return false
		}
	}
}
