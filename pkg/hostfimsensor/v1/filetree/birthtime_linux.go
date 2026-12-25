package filetree

import (
	"time"

	"golang.org/x/sys/unix"
)

// birthTime returns the creation time only if the lookup still describes the
// object sampled by the earlier stat. Otherwise, the identity is unknown.
func birthTime(path string, inode, device uint64, followSymlinks bool) time.Time {
	var stat unix.Statx_t
	flags := unix.AT_NO_AUTOMOUNT
	if !followSymlinks {
		flags |= unix.AT_SYMLINK_NOFOLLOW
	}
	err := unix.Statx(unix.AT_FDCWD, path, flags, unix.STATX_BTIME|unix.STATX_INO, &stat)
	if err != nil || stat.Mask&(unix.STATX_BTIME|unix.STATX_INO) != unix.STATX_BTIME|unix.STATX_INO ||
		stat.Ino != inode || unix.Mkdev(stat.Dev_major, stat.Dev_minor) != device {
		return time.Time{}
	}
	return time.Unix(stat.Btime.Sec, int64(stat.Btime.Nsec))
}
