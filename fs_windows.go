//go:build windows

package ppath

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"golang.org/x/sys/windows"
)

func getTimes(path string) (created, modified, accessed time.Time) {
	handle, err := openHandle(path)
	if err != nil {
		return created, modified, accessed
	}
	defer windows.CloseHandle(handle)

	var cTime, aTime, wTime windows.Filetime
	err = windows.GetFileTime(handle, &cTime, &aTime, &wTime)
	if err != nil {
		return created, modified, accessed
	}
	return time.Unix(0, cTime.Nanoseconds()), time.Unix(0, wTime.Nanoseconds()), time.Unix(0, aTime.Nanoseconds())
}

func openHandle(path string) (windows.Handle, error) {
	pointer, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return 0, err
	}
	return windows.CreateFile(
		pointer,
		windows.GENERIC_READ,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil,
		windows.OPEN_EXISTING,
		windows.FILE_ATTRIBUTE_NORMAL|windows.FILE_FLAG_BACKUP_SEMANTICS,
		0,
	)
}

func diskUsage(path string) (Usage, error) {
	ptr, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return Usage{}, fmt.Errorf("encode path %s: %w", path, err)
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
