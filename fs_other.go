//go:build !darwin && !linux && !windows

package ppath

import "github.com/maa3x/errz"

func FileSystem[T ~string](dir T) (FileSystemType, error) {
	return "", errz.E("unsupported build target")
}
