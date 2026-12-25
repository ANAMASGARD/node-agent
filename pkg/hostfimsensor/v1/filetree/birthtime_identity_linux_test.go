//go:build linux

package filetree

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestBirthTimeRespectsSampledDeviceAndSymlinkPolicy(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "directory")
	require.NoError(t, os.Mkdir(dir, 0700))
	info, err := os.Lstat(dir)
	require.NoError(t, err)
	identity := info.Sys().(*syscall.Stat_t)
	bt := birthTime(dir, identity.Ino, uint64(identity.Dev), false)
	if bt.IsZero() {
		t.Skip("the filesystem does not report directory birth time")
	}

	t.Run("device changed", func(t *testing.T) {
		// A path changing to an object with the same inode on another device
		// must not merge the two objects' metadata.
		require.True(t, birthTime(dir, identity.Ino, uint64(identity.Dev)^1, false).IsZero())
	})
	t.Run("path replaced with symlink", func(t *testing.T) {
		// The original directory may have moved while its path was replaced by
		// a symlink to it. Respect the configured policy in that race.
		moved := filepath.Join(filepath.Dir(dir), "moved")
		require.NoError(t, os.Rename(dir, moved))
		require.NoError(t, os.Symlink(moved, dir))
		require.True(t, birthTime(dir, identity.Ino, uint64(identity.Dev), false).IsZero())
		require.Equal(t, bt, birthTime(dir, identity.Ino, uint64(identity.Dev), true))
	})
}
