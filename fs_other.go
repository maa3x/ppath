//go:build !darwin && !linux && !windows

package ppath

import (
	"os"
	"time"

	"github.com/maa3x/errz"
)

func getTimes(path string) (created, modified, accessed time.Time) {
	info, err := os.Stat(path)
	if err != nil {
		return created, modified, accessed
	}
	modified = info.ModTime()
	return modified, modified, accessed
}

// FileSystem returns the filesystem type for dir.
func FileSystem[T ~string](dir T) (FileSystemType, error) {
	return "", errz.E("unsupported build target")
}

func diskUsage(path string) (Usage, error) {
	return Usage{}, errz.E("unsupported build target")
}
