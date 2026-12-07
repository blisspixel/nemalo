//go:build !linux && !darwin && !windows

package safeio

import "os"

const dirSyncSupported = false

func platformSyncDir(*os.Root) error   { return nil }
func platformSyncDirPath(string) error { return nil }
