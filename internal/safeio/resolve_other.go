//go:build !windows

package safeio

import "path/filepath"

func resolvedRootPath(name string) (string, error) {
	abs, err := filepath.Abs(name)
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(abs)
}
