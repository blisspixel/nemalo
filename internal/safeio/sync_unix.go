//go:build linux || darwin

package safeio

import (
	"errors"
	"os"
)

const dirSyncSupported = true

func platformSyncDir(root *os.Root) error {
	f, err := root.OpenFile(".", directoryFlags, 0)
	if err != nil {
		return err
	}
	syncErr := f.Sync()
	closeErr := f.Close()
	return errors.Join(syncErr, closeErr)
}

func platformSyncDirPath(dir string) error {
	f, err := os.OpenFile(dir, directoryFlags, 0)
	if err != nil {
		return err
	}
	syncErr := f.Sync()
	closeErr := f.Close()
	return errors.Join(syncErr, closeErr)
}
