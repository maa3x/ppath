//go:build windows

package ppath

import (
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
		return 0, windows.ERROR_ABANDONED_WAIT_0
	}
	return windows.CreateFile(
		pointer,
		windows.GENERIC_READ,
		windows.FILE_SHARE_READ,
		nil,
		windows.OPEN_EXISTING,
		windows.FILE_ATTRIBUTE_NORMAL,
		0,
	)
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
