//go:build darwin

package ppath

import (
	"os"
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
		accessed = time.Unix(int64(stat.Atimespec.Sec), int64(stat.Atimespec.Nsec))
		if stat.Birthtimespec.Sec != 0 {
			created = time.Unix(int64(stat.Birthtimespec.Sec), int64(stat.Birthtimespec.Nsec))
		} else if stat.Ctimespec.Sec != 0 {
			created = time.Unix(int64(stat.Ctimespec.Sec), int64(stat.Ctimespec.Nsec))
		}
	}
	return created, modified, accessed
}

func FileSystem[T ~string](dir T) (FileSystemType, error) {
	var st unix.Statfs_t
	if err := unix.Statfs(string(dir), &st); err != nil {
		return "", err
	}

	return parseFileSystemType(unix.ByteSliceToString(st.Fstypename[:])), nil
}

func statfsBlockSize(st *unix.Statfs_t) uint64 {
	return uint64(st.Bsize)
}
