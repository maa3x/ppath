//go:build linux

package ppath

import (
	"strings"
	"testing"
)

func TestParseMountInfoFileSystem(t *testing.T) {
	mountInfo := strings.Join([]string{
		`24 0 8:1 / / rw,relatime shared:1 - ext4 /dev/sda1 rw`,
		`55 24 0:42 / /mnt/win\040drive rw,relatime shared:2 - fuse.ntfs-3g /dev/sdb1 rw`,
		`56 24 0:43 / /mnt/win\040drive2 rw,relatime shared:3 - fuse.exfat /dev/sdc1 rw`,
		`57 24 0:44 / /mnt/win_blk rw,relatime shared:4 - fuseblk.ntfs-3g /dev/sdd1 rw`,
		`58 24 0:45 / /mnt/exfat_blk rw,relatime shared:5 - fuseblk.exfat /dev/sde1 rw`,
	}, "\n")

	cases := []struct {
		target string
		want   FileSystemType
	}{
		{"/mnt/win drive/sub/file.txt", NTFS},
		{"/mnt/win drive", NTFS},
		{"/mnt/win drive2/file.txt", ExFAT},
		{"/mnt/win_blk/file.txt", NTFS},
		{"/mnt/exfat_blk/file.txt", ExFAT},
		{"/home/user", LinuxExtended},
	}

	for _, tc := range cases {
		if got := parseMountInfoFileSystem(strings.NewReader(mountInfo), tc.target); got != tc.want {
			t.Errorf("parseMountInfoFileSystem(%q) = %q, want %q", tc.target, got, tc.want)
		}
	}
}
