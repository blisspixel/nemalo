//go:build linux || darwin

package acquisition

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"syscall"

	"golang.org/x/sys/unix"
)

const lockNoFollowFlag = unix.O_NOFOLLOW

func lockDirName() string {
	return fmt.Sprintf("nemalo-acquire-locks-%d", os.Getuid())
}

func platformCheckLockOwner(info fs.FileInfo) error {
	st, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return errors.New("could not verify acquisition lock owner")
	}
	if int(st.Uid) != os.Getuid() {
		return errors.New("refusing acquisition lock not owned by the current user")
	}
	return nil
}
