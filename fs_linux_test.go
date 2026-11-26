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
	}, "\n")

	cases := []struct {
		target string
		want   FileSystemType
	}{
		{"/mnt/win drive/sub/file.txt", NTFS},
		{"/mnt/win drive", NTFS},
		{"/mnt/win drive2/file.txt", ExFAT},
		{"/home/user", LinuxExtended},
	}

	for _, tc := range cases {
		if got := parseMountInfoFileSystem(strings.NewReader(mountInfo), tc.target); got != tc.want {
			t.Errorf("parseMountInfoFileSystem(%q) = %q, want %q", tc.target, got, tc.want)
		}
	}
}
