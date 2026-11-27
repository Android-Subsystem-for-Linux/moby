//go:build android

package daemon

import "os"

// On Android, an app process cannot mount tmpfs on the host; back a shareable
// /dev/shm with a regular directory under the container's 0710 mounts root and
// apply 1777 so non-root guest processes can create POSIX shared memory files.
func mountShm(shmPath string, _ int64, _ string, _, _ int) error {
	return os.Chmod(shmPath, os.ModePerm|os.ModeSticky)
}
