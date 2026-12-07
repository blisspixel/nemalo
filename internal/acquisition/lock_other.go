//go:build !linux && !darwin && !windows

package acquisition

import "io/fs"

const lockNoFollowFlag = 0

func lockDirName() string { return "nemalo-acquire-locks" }

func platformCheckLockOwner(fs.FileInfo) error { return nil }
