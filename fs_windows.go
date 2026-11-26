//go:build windows

package ppath

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"time"

	"golang.org/x/sys/windows"
)

func isCrossDeviceErr(err error) bool {
	return errors.Is(err, windows.ERROR_NOT_SAME_DEVICE)
}

func getTimes(path string) (created, modified, accessed time.Time) {
	info, err := os.Stat(path)
	if err != nil {
		return created, modified, accessed
	}
	modified = info.ModTime()
	created = modified
	if data, ok := info.Sys().(*syscall.Win32FileAttributeData); ok {
		created = time.Unix(0, data.CreationTime.Nanoseconds())
		modified = time.Unix(0, data.LastWriteTime.Nanoseconds())
		accessed = time.Unix(0, data.LastAccessTime.Nanoseconds())
	}
	return created, modified, accessed
}

func diskUsage(path string) (Usage, error) {
	fi, err := os.Stat(path)
	if err != nil {
		return Usage{}, fmt.Errorf("stat %s: %w", path, err)
	}
	dir := path
	if !fi.IsDir() {
		dir = filepath.Dir(path)
	}
	ptr, err := windows.UTF16PtrFromString(dir)
	if err != nil {
		return Usage{}, fmt.Errorf("encode path %s: %w", dir, err)
	}

	var freeBytesAvailable, totalNumberOfBytes, totalNumberOfFreeBytes uint64
	if err := windows.GetDiskFreeSpaceEx(ptr, &freeBytesAvailable, &totalNumberOfBytes, &totalNumberOfFreeBytes); err != nil {
		return Usage{}, fmt.Errorf("get disk free space for %s: %w", path, err)
	}

	var used uint64
	if totalNumberOfBytes >= totalNumberOfFreeBytes {
		used = totalNumberOfBytes - totalNumberOfFreeBytes
	}

	var usedPercent float64
	if totalNumberOfBytes > 0 {
		usedPercent = float64(used) / float64(totalNumberOfBytes) * 100.0
	}

	return Usage{
		Total:       totalNumberOfBytes,
		Used:        used,
		Free:        freeBytesAvailable,
		UsedPercent: usedPercent,
	}, nil
}

func FileSystem[T ~string](dir T) (FileSystemType, error) {
	if _, err := os.Stat(string(dir)); err != nil {
		return "", err
	}

	abs, err := filepath.Abs(string(dir))
	if err != nil {
		return "", err
	}

	rootPath := filepath.VolumeName(abs) + "\\"
	if absPtr, err := windows.UTF16PtrFromString(abs); err == nil {
		var volBuf [windows.MAX_PATH + 1]uint16
		if err := windows.GetVolumePathName(absPtr, &volBuf[0], uint32(len(volBuf))); err == nil {
			if resolved := windows.UTF16ToString(volBuf[:]); resolved != "" {
				rootPath = resolved
			}
		}
	}

	root, err := windows.UTF16PtrFromString(rootPath)
	if err != nil {
		return "", err
	}

	var buf [windows.MAX_PATH + 1]uint16
	if err := windows.GetVolumeInformation(root, nil, 0, nil, nil, nil, &buf[0], uint32(len(buf))); err != nil {
		return "", err
	}

	return parseFileSystemType(windows.UTF16ToString(buf[:])), nil
}
