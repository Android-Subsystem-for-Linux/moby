//go:build !windows && !android

package daemon

import (
	"fmt"
	"os"
	"strconv"

	"github.com/opencontainers/selinux/go-selinux/label"
	"golang.org/x/sys/unix"
)

func mountShm(shmPath string, shmSize int64, mountLabel string, uid, gid int) error {
	shmproperty := "mode=1777,size=" + strconv.FormatInt(shmSize, 10)
	if err := unix.Mount("shm", shmPath, "tmpfs", uintptr(unix.MS_NOEXEC|unix.MS_NOSUID|unix.MS_NODEV), label.FormatMountLabel(shmproperty, mountLabel)); err != nil {
		return fmt.Errorf("mounting shm tmpfs: %s", err)
	}
	if err := os.Chown(shmPath, uid, gid); err != nil {
		return err
	}
	return nil
}
