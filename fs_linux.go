//go:build linux

package ppath

import (
	"bufio"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

func getTimes(path string) (created, modified, accessed time.Time) {
	info, err := os.Stat(path)
	if err != nil {
		return created, modified, accessed
	}
	modified = info.ModTime()
	created = modified

	if stat, ok := info.Sys().(*syscall.Stat_t); ok {
		accessed = time.Unix(int64(stat.Atim.Sec), int64(stat.Atim.Nsec))
		if stat.Ctim.Sec != 0 {
			created = time.Unix(int64(stat.Ctim.Sec), int64(stat.Ctim.Nsec))
		}
	}
	return created, modified, accessed
}

const (
	ntfsSBMagic       uint32 = 0x5346544e
	ntfs3SuperMagic   uint32 = 0x7366746e
	hfsSuperMagic     uint32 = 0x4244
	hfsPlusSuperMagic uint32 = 0x482b
)

func FileSystem[T ~string](dir T) (FileSystemType, error) {
	var st unix.Statfs_t
	if err := unix.Statfs(string(dir), &st); err != nil {
		return "", err
	}
	switch uint32(st.Type) {
	case unix.MSDOS_SUPER_MAGIC:
		return FAT, nil
	case unix.EXFAT_SUPER_MAGIC:
		return ExFAT, nil
	case unix.EXT4_SUPER_MAGIC:
		return LinuxExtended, nil
	case unix.BTRFS_SUPER_MAGIC:
		return BTRFS, nil
	case ntfsSBMagic, ntfs3SuperMagic:
		return NTFS, nil
	case hfsSuperMagic, hfsPlusSuperMagic:
		return HFS, nil
	case unix.FUSE_SUPER_MAGIC:
		return fuseFileSystemType(string(dir)), nil
	}
	return "", nil
}

func fuseFileSystemType(dir string) FileSystemType {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return ""
	}
	if resolved, err := filepath.EvalSymlinks(abs); err == nil {
		abs = resolved
	}
	f, err := os.Open("/proc/self/mountinfo")
	if err != nil {
		return ""
	}
	defer f.Close()
	return parseMountInfoFileSystem(f, abs)
}

func parseMountInfoFileSystem(r io.Reader, target string) FileSystemType {
	var bestLen int
	var bestType string
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		line := sc.Text()
		sep := strings.Index(line, " - ")
		if sep < 0 {
			continue
		}
		left := strings.Fields(line[:sep])
		right := strings.Fields(line[sep+3:])
		if len(left) < 5 || len(right) < 1 {
			continue
		}
		mp := unescapeMountPath(left[4])
		if !isMountPrefix(target, mp) {
			continue
		}
		if len(mp) >= bestLen {
			bestLen = len(mp)
			bestType = right[0]
		}
	}
	return parseFileSystemType(bestType)
}

func isMountPrefix(target, mountPoint string) bool {
	if mountPoint == "/" {
		return strings.HasPrefix(target, "/")
	}
	return target == mountPoint || strings.HasPrefix(target, mountPoint+"/")
}

var mountPathUnescaper = strings.NewReplacer(
	`\040`, " ",
	`\011`, "\t",
	`\012`, "\n",
	`\134`, `\`,
)

func unescapeMountPath(s string) string {
	return mountPathUnescaper.Replace(s)
}
