package release

import (
	"errors"
	"strings"
)

// validVersion checks strict SemVer 2.0.0 release tag syntax (without build
// metadata) with an optional leading v: MAJOR.MINOR.PATCH with no leading zeros
// on numeric identifiers, and optional dot-separated non-empty alphanumeric or
// hyphen prerelease identifiers with no leading zeros on purely numeric
// identifiers.
func validVersion(v string) bool {
	v = strings.TrimPrefix(v, "v")
	if v == "" {
		return false
	}
	core, pre, hasPre := strings.Cut(v, "-")
	parts := strings.Split(core, ".")
	if len(parts) != 3 {
		return false
	}
	for _, p := range parts {
		if !strictNumeric(p) {
			return false
		}
	}
	if !hasPre {
		return true
	}
	if pre == "" {
		return false
	}
	for _, id := range strings.Split(pre, ".") {
		if id == "" {
			return false
		}
		allDigits := true
		for i := 0; i < len(id); i++ {
			c := id[i]
			switch {
			case c >= '0' && c <= '9':
			case (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || c == '-':
				allDigits = false
			default:
				return false
			}
		}
		if allDigits && len(id) > 1 && id[0] == '0' {
			return false
		}
	}
	return true
}

func strictNumeric(s string) bool {
	if s == "" || (len(s) > 1 && s[0] == '0') {
		return false
	}
	return numeric(s)
}

// Compare reports whether a is newer than b. The result is positive when a is
// newer, negative when b is newer, and zero when they are the same release.
// A release without a prerelease is newer than the same numbers with one.
func Compare(a, b string) (int, error) {
	if !validVersion(a) || !validVersion(b) {
		return 0, errors.New("invalid release version")
	}
	return compare(a, b), nil
}

func compare(a, b string) int {
	ac, ap := splitVersion(a)
	bc, bp := splitVersion(b)
	as, bs := strings.Split(ac, "."), strings.Split(bc, ".")
	for i := 0; i < 3; i++ {
		left, right := "", ""
		if i < len(as) {
			left = as[i]
		}
		if i < len(bs) {
			right = bs[i]
		}
		if c := numcmp(left, right); c != 0 {
			return c
		}
	}
	if ap == "" && bp == "" {
		return 0
	}
	if ap == "" {
		return 1
	}
	if bp == "" {
		return -1
	}
	left, right := strings.Split(ap, "."), strings.Split(bp, ".")
	n := len(left)
	if len(right) < n {
		n = len(right)
	}
	for i := 0; i < n; i++ {
		c := 0
		leftNum, rightNum := numeric(left[i]), numeric(right[i])
		switch {
		case leftNum && rightNum:
			c = numcmp(left[i], right[i])
		case leftNum:
			c = -1
		case rightNum:
			c = 1
		case left[i] > right[i]:
			c = 1
		case left[i] < right[i]:
			c = -1
		}
		if c != 0 {
			return c
		}
	}
	if len(left) > len(right) {
		return 1
	}
	if len(left) < len(right) {
		return -1
	}
	return 0
}

func splitVersion(v string) (core, pre string) {
	v = strings.TrimPrefix(v, "v")
	core, pre, _ = strings.Cut(v, "-")
	return core, pre
}

func numeric(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func numcmp(a, b string) int {
	a = strings.TrimLeft(a, "0")
	b = strings.TrimLeft(b, "0")
	if a == "" {
		a = "0"
	}
	if b == "" {
		b = "0"
	}
	if len(a) != len(b) {
		if len(a) > len(b) {
			return 1
		}
		return -1
	}
	if a > b {
		return 1
	}
	if a < b {
		return -1
	}
	return 0
}

// Valid reports whether version is a strict SemVer 2.0.0 release tag.
func Valid(version string) bool {
	return validVersion(version)
}

// Bare removes one leading v.
func Bare(version string) string {
	return strings.TrimPrefix(version, "v")
}
