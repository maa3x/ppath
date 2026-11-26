package ppath

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/maa3x/errz"
)

type FileSystemType string

const (
	FAT           FileSystemType = "fat"
	ExFAT         FileSystemType = "exfat"
	NTFS          FileSystemType = "ntfs"
	HFS           FileSystemType = "hfs"
	APFS          FileSystemType = "apfs"
	LinuxExtended FileSystemType = "linux_extended"
	BTRFS         FileSystemType = "btrfs"
)

func parseFileSystemType(name string) FileSystemType {
	name = strings.ToLower(strings.TrimSpace(name))
	name = strings.TrimPrefix(name, "fuse.")
	name = strings.TrimPrefix(name, "fuseblk.")
	switch name {
	case "fat", "vfat", "fat12", "fat16", "fat32", "msdos", "msdosfs":
		return FAT
	case "exfat":
		return ExFAT
	case "ntfs", "ntfs3", "ntfs-3g":
		return NTFS
	case "hfs", "hfs+", "hfsplus":
		return HFS
	case "apfs":
		return APFS
	case "ext2", "ext3", "ext4":
		return LinuxExtended
	case "btrfs":
		return BTRFS
	default:
		return ""
	}
}

func (p Path) FileSystem() (FileSystemType, error) {
	return FileSystem(p)
}

func (p Path) Create() (*os.File, error) {
	if err := p.MakeParentDirIfNotExist(); err != nil {
		return nil, fmt.Errorf("create parent directory: %w", err)
	}

	f, err := os.OpenFile(string(p), os.O_RDWR|os.O_CREATE|os.O_EXCL, 0o666)
	if err != nil {
		if errors.Is(err, fs.ErrExist) {
			return nil, errz.E("already exists", err)
		}
		return nil, err
	}
	return f, nil
}

func (p Path) Open() (*os.File, error) {
	return p.OpenFile(os.O_RDONLY, 0)
}

func (p Path) OpenFile(flag int, perm os.FileMode) (*os.File, error) {
	if p.IsDir() {
		return nil, errz.E("can not open a directory")
	}
	if flag&os.O_CREATE != 0 {
		if err := p.MakeParentDirIfNotExist(); err != nil {
			return nil, fmt.Errorf("create parent directory: %w", err)
		}
	}
	return os.OpenFile(string(p), flag, perm)
}

func (p Path) OpenOrCreate() (*os.File, error) {
	return p.OpenFile(os.O_RDWR|os.O_CREATE, 0o644)
}

func (p Path) Remove() error {
	return os.RemoveAll(string(p))
}

func (p Path) Truncate() error {
	fi, err := p.Stat()
	if err != nil {
		return errz.E("unsupported target", err)
	}

	if fi.Mode().IsRegular() {
		if err := os.Truncate(string(p), 0); err != nil {
			return errz.E("truncate file", err)
		}
		return nil
	}

	if fi.IsDir() {
		entries, err := os.ReadDir(string(p))
		if err != nil {
			return errz.E(err, "read directory")
		}
		for _, entry := range entries {
			if err := os.RemoveAll(string(p.Join(entry.Name()))); err != nil {
				return errz.E(err, "delete directory entry")
			}
		}
		return nil
	}

	return errz.E("unsupported target")
}

func (p Path) Rename[T ~string](n T) error {
	if err := Path(n).MakeParentDirIfNotExist(); err != nil {
		return fmt.Errorf("create parent directory: %w", err)
	}
	return os.Rename(string(p), string(n))
}

func isSubdir(parent, child Path) bool {
	absParent, err := parent.Abs()
	if err != nil {
		return false
	}
	if resolved, err := filepath.EvalSymlinks(string(absParent)); err == nil {
		absParent = Path(resolved)
	}

	absChild, err := child.Abs()
	if err != nil {
		return false
	}
	var suffix []string
	cur := absChild
	for {
		if resolved, err := filepath.EvalSymlinks(string(cur)); err == nil {
			cur = Path(resolved)
			break
		}
		dir := cur.Dir()
		if dir == cur {
			break
		}
		suffix = append(suffix, string(cur.Base()))
		cur = dir
	}
	slices.Reverse(suffix)
	resolvedChild := cur.Join(suffix...)
	return resolvedChild.IsChildOf(absParent)
}

func copyFile(src, dst Path, perm os.FileMode) (retErr error) {
	srcFile, err := src.Open()
	if err != nil {
		return fmt.Errorf("open source file %s: %w", src, err)
	}
	defer srcFile.Close()

	if perm == 0 {
		srcInfo, err := srcFile.Stat()
		if err != nil {
			return fmt.Errorf("stat source file %s: %w", src, err)
		}
		perm = srcInfo.Mode().Perm()
	}

	f, err := dst.OpenFile(os.O_WRONLY|os.O_CREATE|os.O_TRUNC, perm)
	if err != nil {
		return fmt.Errorf("open destination file %s: %w", dst, err)
	}
	defer func() {
		if closeErr := f.Close(); closeErr != nil && retErr == nil {
			retErr = fmt.Errorf("close destination file %s: %w", dst, closeErr)
		}
	}()

	if err := f.Chmod(perm); err != nil {
		return fmt.Errorf("chmod destination file %s: %w", dst, err)
	}
	if _, err := io.Copy(f, srcFile); err != nil {
		return fmt.Errorf("copy %s to %s: %w", src, dst, err)
	}
	return nil
}

// Copy copies a file or directory from p to dst.
// If p and dst refer to the same file or directory, Copy is a no-op.
func (p Path) Copy[T ~string](dst T) error {
	srcInfo, err := p.Stat()
	if err != nil {
		return fmt.Errorf("stat source %s: %w", p, err)
	}

	dp := Path(dst)
	if srcInfo.IsDir() {
		if p.SameFile(dp) {
			return nil
		}
		if isSubdir(p, dp) {
			return fmt.Errorf("cannot copy directory %s into its own subdirectory %s", p, dp)
		}
		if dpInfo, err := dp.Stat(); err == nil && !dpInfo.IsDir() {
			return errz.E("destination exists and is not a directory")
		}
		if err := os.MkdirAll(string(dp), srcInfo.Mode().Perm()); err != nil {
			return fmt.Errorf("create destination directory %s: %w", dp, err)
		}

		walkRoot := p
		if p.IsSymlink() {
			if resolved, err := filepath.EvalSymlinks(string(p)); err == nil {
				walkRoot = Path(resolved)
			}
		}

		err := filepath.WalkDir(string(walkRoot), func(path string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if path == string(walkRoot) {
				return nil
			}
			rel, err := walkRoot.Rel(path)
			if err != nil {
				return err
			}
			target := dp.Join(rel)

			if d.Type()&fs.ModeSymlink != 0 {
				linkTarget, err := os.Readlink(path)
				if err != nil {
					return err
				}
				if err := os.Remove(string(target)); err != nil && !errors.Is(err, fs.ErrNotExist) {
					return err
				}
				return os.Symlink(linkTarget, string(target))
			}

			info, err := d.Info()
			if err != nil {
				return err
			}
			if d.IsDir() {
				return os.MkdirAll(string(target), info.Mode().Perm())
			}
			if d.Type().IsRegular() {
				return copyFile(Path(path), target, info.Mode().Perm())
			}
			return nil
		})
		if err != nil {
			return fmt.Errorf("copy directory %s to %s: %w", p, dp, err)
		}
		return nil
	}

	if dp.IsDir() {
		dp = dp.Join(p.Base())
	}
	if p.SameFile(dp) {
		return nil
	}
	return copyFile(p, dp, srcInfo.Mode().Perm())
}

// MergeMove moves a file or directory from path p to dst.
//   - If dst doesn't exist: performs a straight move
//   - If p is a file and dst is a directory: moves p into dst
//   - If p is a file and dst is a file: replaces dst with p
//   - If p is a directory and dst is a directory: recursively merges contents
func (p Path) MergeMove[T ~string](dst T) error {
	srcInfo, err := os.Lstat(string(p))
	if err != nil {
		return errz.E(err, "source file does not exist")
	}

	dstP := Path(dst)
	dstInfo, dstErr := os.Lstat(string(dstP))
	if errors.Is(dstErr, fs.ErrNotExist) {
		if srcInfo.IsDir() && isSubdir(p, dstP) {
			return errz.E("cannot move directory into its own subdirectory")
		}
		return moveEntry(p, dstP, srcInfo)
	}
	if dstErr != nil {
		return errz.E(dstErr, "stat destination")
	}

	if os.SameFile(srcInfo, dstInfo) {
		return nil
	}

	if srcInfo.Mode().IsRegular() || srcInfo.Mode()&fs.ModeSymlink != 0 {
		return p.mergeMoveEntry(dstP, srcInfo, dstInfo)
	}

	if !srcInfo.IsDir() {
		return errz.E("source must be a regular file, symlink, or directory")
	}
	if !dstInfo.IsDir() {
		return errz.E("destination is not a directory")
	}
	if isSubdir(p, dstP) {
		return errz.E("cannot move directory into its own subdirectory")
	}

	entries, err := os.ReadDir(string(p))
	if err != nil {
		return errz.E(err, "reading directory entries")
	}
	for i := range entries {
		entryName := entries[i].Name()
		srcPath := p.Join(entryName)
		dstPath := dstP.Join(entryName)
		if err := srcPath.MergeMove(dstPath); err != nil {
			return errz.E(err, "move file", "name", entryName)
		}
	}

	return os.Remove(string(p))
}

func moveEntry(src, dst Path, srcInfo fs.FileInfo) error {
	if err := dst.MakeParentDirIfNotExist(); err != nil {
		return errz.E(err, "create parent directory")
	}
	err := os.Rename(string(src), string(dst))
	if err == nil {
		return nil
	}
	if !isCrossDeviceErr(err) {
		return errz.E(err, "rename file")
	}

	if srcInfo.Mode()&fs.ModeSymlink != 0 {
		target, err := os.Readlink(string(src))
		if err != nil {
			return errz.E(err, "read symlink")
		}
		if err := os.Symlink(target, string(dst)); err != nil {
			return errz.E(err, "create symlink")
		}
		if err := os.Remove(string(src)); err != nil {
			return errz.E(err, "remove source symlink")
		}
		return nil
	}

	if err := src.Copy(dst); err != nil {
		return errz.E(err, "cross-device copy")
	}
	if err := src.Remove(); err != nil {
		return errz.E(err, "remove source")
	}
	return nil
}

func (p Path) mergeMoveEntry(dstP Path, srcInfo, dstInfo fs.FileInfo) error {
	if dstInfo.IsDir() {
		return p.MergeMove(dstP.Join(p.Base()))
	}
	if !dstInfo.Mode().IsRegular() && dstInfo.Mode()&fs.ModeSymlink == 0 {
		return errz.E("destination is not a regular file")
	}

	err := os.Rename(string(p), string(dstP))
	if err == nil {
		return nil
	}
	if !isCrossDeviceErr(err) {
		return errz.E(err, "rename file")
	}

	tmp := dstP.Dir().Join(applyMask(".mergemove-*"))
	if srcInfo.Mode()&fs.ModeSymlink != 0 {
		target, err := os.Readlink(string(p))
		if err != nil {
			return errz.E(err, "read symlink")
		}
		if err := os.Symlink(target, string(tmp)); err != nil {
			return errz.E(err, "stage symlink")
		}
	} else {
		if err := copyFile(p, tmp, srcInfo.Mode().Perm()); err != nil {
			_ = tmp.Remove()
			return errz.E(err, "stage file")
		}
	}

	if err := os.Rename(string(tmp), string(dstP)); err != nil {
		_ = tmp.Remove()
		return errz.E(err, "replace destination")
	}
	if err := os.Remove(string(p)); err != nil {
		return errz.E(err, "remove source")
	}
	return nil
}

// Move moves a file or directory from p to dst, falling back to Copy+Remove on cross-device (EXDEV) errors.
func (p Path) Move[T ~string](dst T) error {
	srcInfo, err := os.Lstat(string(p))
	if err != nil {
		return errz.E("source file does not exist: " + string(p))
	}

	dstP := Path(dst)
	if dstInfo, err := os.Lstat(string(dstP)); err == nil && os.SameFile(srcInfo, dstInfo) {
		return nil
	}
	if srcInfo.IsDir() && isSubdir(p, dstP) {
		return fmt.Errorf("cannot move directory %s into its own subdirectory %s", p, dstP)
	}

	if err := dstP.MakeParentDirIfNotExist(); err != nil {
		return fmt.Errorf("make parent directory for %s: %w", dst, err)
	}

	err = os.Rename(string(p), string(dstP))
	if err == nil {
		return nil
	}
	if !isCrossDeviceErr(err) {
		return fmt.Errorf("move %s to %s: %w", p, dst, err)
	}

	if srcInfo.Mode()&fs.ModeSymlink != 0 {
		target, err := os.Readlink(string(p))
		if err != nil {
			return fmt.Errorf("read symlink %s: %w", p, err)
		}
		if err := os.Symlink(target, string(dstP)); err != nil {
			return fmt.Errorf("create symlink %s: %w", dstP, err)
		}
		if err := os.Remove(string(p)); err != nil {
			return fmt.Errorf("remove source symlink %s: %w", p, err)
		}
		return nil
	}

	if err := p.Copy(dst); err != nil {
		return fmt.Errorf("cross-device copy %s to %s: %w", p, dst, err)
	}
	if err := p.Remove(); err != nil {
		return fmt.Errorf("remove source after cross-device copy %s: %w", p, err)
	}
	return nil
}

func (p Path) MkdirIfNotExist() error {
	if !p.IsExist() {
		return os.MkdirAll(string(p), 0o755)
	}

	if !p.IsDir() {
		return errz.E("already exists but not a directory")
	}

	return nil
}

func (p Path) MakeParentDirIfNotExist() error {
	return p.Dir().MkdirIfNotExist()
}

func (p Path) ReadFile() ([]byte, error) {
	return os.ReadFile(string(p))
}

func (p Path) ReadJSON() (any, error) {
	f, err := os.Open(string(p))
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var v any
	err = json.NewDecoder(f).Decode(&v)
	if err != nil {
		return nil, err
	}
	return v, nil
}

// ReadFrom creates p and copies data from r into it.
func (p Path) ReadFrom(r io.Reader) (n int64, retErr error) {
	f, err := p.Create()
	if err != nil {
		return 0, fmt.Errorf("create %s: %w", p, err)
	}
	defer func() {
		if closeErr := f.Close(); closeErr != nil && retErr == nil {
			retErr = fmt.Errorf("close %s: %w", p, closeErr)
		}
	}()

	n, err = f.ReadFrom(r)
	if err != nil {
		return n, fmt.Errorf("read into %s: %w", p, err)
	}
	return n, nil
}

// ReadFromPath creates p and copies the contents of src into it.
// Unlike Copy, ReadFromPath fails if p already exists or if src is a directory.
func (p Path) ReadFromPath[T ~string](src T) (int64, error) {
	f, err := Path(src).Open()
	if err != nil {
		return 0, fmt.Errorf("open source %s: %w", src, err)
	}
	defer f.Close()

	return p.ReadFrom(f)
}

func (p Path) ReadDir() ([]fs.DirEntry, error) {
	fi, err := p.Stat()
	if err != nil {
		return nil, fmt.Errorf("read directory: %w", err)
	}
	if !fi.IsDir() {
		return nil, errz.E("not a directory")
	}

	entries, err := os.ReadDir(string(p))
	if err != nil {
		return nil, fmt.Errorf("read directory: %w", err)
	}
	return entries, nil
}

func (p Path) Glob[T ~string](parts ...T) ([]Path, error) {
	matches, err := filepath.Glob(string(p.Join(parts...)))
	if err != nil {
		return nil, err
	}

	paths := make([]Path, len(matches))
	for i := range matches {
		paths[i] = Path(matches[i])
	}
	return paths, nil
}

func (p Path) SameFile[T ~string](p2 T) bool {
	p1Info, err := p.Stat()
	if err != nil {
		return false
	}
	p2Info, err := Path(p2).Stat()
	if err != nil {
		return false
	}
	return os.SameFile(p1Info, p2Info)
}

func (p Path) WriteFile(data []byte) error {
	if p.IsDir() {
		return errz.E("can not write to a directory")
	}
	if err := p.MakeParentDirIfNotExist(); err != nil {
		return fmt.Errorf("create parent directory: %w", err)
	}
	return os.WriteFile(string(p), data, 0o644)
}

func (p Path) WriteTo(w io.Writer) (int64, error) {
	f, err := p.Open()
	if err != nil {
		return 0, err
	}
	defer f.Close()

	return f.WriteTo(w)
}

// WriteToPath creates target and writes the contents of p to it.
func (p Path) WriteToPath[T ~string](target T) (retErr error) {
	src, err := p.Open()
	if err != nil {
		return fmt.Errorf("open source %s: %w", p, err)
	}
	defer src.Close()

	f, err := Path(target).Create()
	if err != nil {
		return fmt.Errorf("create target %s: %w", target, err)
	}
	defer func() {
		if closeErr := f.Close(); closeErr != nil && retErr == nil {
			retErr = fmt.Errorf("close target %s: %w", target, closeErr)
		}
		if retErr != nil {
			_ = Path(target).Remove()
		}
	}()

	if _, err := src.WriteTo(f); err != nil {
		return fmt.Errorf("write %s to %s: %w", p, target, err)
	}
	return nil
}

// WriteJSON encodes v as JSON to p, creating or truncating the file.
func (p Path) WriteJSON(v any) (retErr error) {
	f, err := p.OpenFile(os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return errz.E(err, "open file "+string(p))
	}
	defer func() {
		if err := f.Close(); err != nil && retErr == nil {
			retErr = errz.E(err, "close file "+string(p))
		}
	}()

	if err := json.NewEncoder(f).Encode(v); err != nil {
		return errz.E(err, "encode json "+string(p))
	}
	return nil
}

// WriteIndentedJSON encodes v as indented JSON to p, creating or truncating the file.
func (p Path) WriteIndentedJSON(v any) (retErr error) {
	f, err := p.OpenFile(os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return errz.E(err, "open file "+string(p))
	}
	defer func() {
		if err := f.Close(); err != nil && retErr == nil {
			retErr = errz.E(err, "close file "+string(p))
		}
	}()

	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return errz.E(err, "encode json "+string(p))
	}
	return nil
}

func (p Path) Stat() (fs.FileInfo, error) {
	return os.Stat(string(p))
}

func (p Path) Times() (created, modified, accessed time.Time) {
	return getTimes(string(p))
}

func (p Path) Size() (int64, error) {
	fi, err := p.Stat()
	if err != nil {
		return 0, err
	}
	return fi.Size(), nil
}

func (p Path) SizeX() int64 {
	size, _ := p.Size()
	return size
}

// TotalSize returns the size of the file. For directories, it walks
// the directory tree without following symlinks and sums all entry sizes.
func (p Path) TotalSize() (int64, error) {
	fi, err := os.Lstat(string(p))
	if err != nil {
		return 0, fmt.Errorf("lstat %s: %w", p, err)
	}

	if !fi.IsDir() {
		return fi.Size(), nil
	}

	var total int64
	err = filepath.WalkDir(string(p), func(_ string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		info, infoErr := d.Info()
		if infoErr != nil {
			return infoErr
		}
		total += info.Size()
		return nil
	})
	if err != nil {
		return 0, fmt.Errorf("walk %s: %w", p, err)
	}

	return total, nil
}

// TotalSizeX is a convenience method that returns TotalSize() without error.
func (p Path) TotalSizeX() int64 {
	size, _ := p.TotalSize()
	return size
}

func (p Path) Walk(fn fs.WalkDirFunc) error {
	return filepath.WalkDir(string(p), fn)
}

// Usage holds filesystem disk usage statistics.
type Usage struct {
	Total       uint64
	Used        uint64
	Free        uint64
	UsedPercent float64
}

// Usage returns disk usage statistics for the filesystem containing p.
func (p Path) Usage() (Usage, error) {
	return diskUsage(string(p))
}

func (p Path) IsEqual[T ~string](target T) bool {
	if p == Path(target) {
		return true
	}
	if p.Clean() == Path(target).Clean() {
		return true
	}

	abs1, err := p.Abs()
	if err != nil {
		return false
	}
	ab2, err := Path(target).Abs()
	if err != nil {
		return false
	}

	return abs1 == ab2
}

func (p Path) IsRegular() bool {
	fi, err := p.Stat()
	if err != nil {
		return false
	}
	return fi.Mode().IsRegular()
}

func (p Path) IsDir() bool {
	fi, err := p.Stat()
	if err != nil {
		return false
	}
	return fi.IsDir()
}

func (p Path) IsSymlink() bool {
	fi, err := os.Lstat(string(p))
	if err != nil {
		return false
	}
	return fi.Mode()&fs.ModeSymlink != 0
}

func (p Path) IsDev() bool {
	fi, err := p.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&fs.ModeDevice != 0
}

// IsExist reports whether p exists on the filesystem.
func (p Path) IsExist() bool {
	_, err := p.Stat()
	return err == nil
}

// Exists is an alias for IsExist.
func (p Path) Exists() bool {
	return p.IsExist()
}

// DoesNotExist reports whether p does not exist on the filesystem.
func (p Path) DoesNotExist() bool {
	return !p.IsExist()
}

// IsWritable reports whether p is writable by creating a temporary file (for directories)
// or opening the file for writing (for regular files).
func (p Path) IsWritable() bool {
	if !p.IsExist() {
		return false
	}

	if p.IsDir() {
		f, err := os.CreateTemp(string(p), ".tmp_check_write-*")
		if err != nil {
			return false
		}
		name := f.Name()
		f.Close()
		os.Remove(name)
		return true
	}

	if !p.IsRegular() {
		return false
	}

	f, err := os.OpenFile(string(p), os.O_WRONLY, 0o600)
	if err != nil {
		return false
	}
	f.Close()
	return true
}

func (p Path) IsEmpty() bool {
	fi, err := p.Stat()
	if errors.Is(err, fs.ErrNotExist) {
		return true
	}
	if err != nil {
		return false
	}

	if fi.IsDir() {
		entries, err := os.ReadDir(string(p))
		if err != nil {
			return false
		}
		return len(entries) == 0
	}

	return fi.Size() == 0
}

const base32alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567"

func applyMask(in string) string {
	in = strings.ReplaceAll(in, string(os.PathSeparator), "_")
	in = strings.ReplaceAll(in, "/", "_")
	if in == "." || in == ".." {
		in = "_"
	}

	before, after, found := strings.CutLast(in, "*")
	if !found {
		return in
	}

	mask := make([]byte, 10)
	_, _ = rand.Read(mask)
	for i := range mask {
		mask[i] = base32alphabet[mask[i]%32]
	}
	return before + string(mask) + after
}

func tempParts[T ~string](parts []T) []string {
	normalized := make([]string, 0, len(parts))
	for i := range parts {
		if s := string(parts[i]); s != "" {
			normalized = append(normalized, applyMask(s))
		}
	}
	if len(normalized) == 0 {
		normalized = append(normalized, applyMask("*"))
	}
	return normalized
}

func hasWildcard[T ~string](parts []T) bool {
	hasNonEmpty := false
	for i := range parts {
		s := string(parts[i])
		if s == "" {
			continue
		}
		hasNonEmpty = true
		if strings.Contains(s, "*") {
			return true
		}
	}
	return !hasNonEmpty
}

// Temp creates new Path with platform's temp directory as prefix.
// If a part includes a "*", a random string replaces the last "*".
func Temp[T ~string](parts ...T) Path {
	return New(prepend(os.TempDir(), tempParts(parts))...)
}

func ensureTempParent(p Path) error {
	parent := p.Dir()
	if parent == Path(os.TempDir()).Clean() {
		return nil
	}
	return os.MkdirAll(string(parent), 0o700)
}

// TempFile creates and opens a new temporary file under the platform's temp directory
// with exclusive creation (O_CREATE|O_EXCL) and 0600 permissions.
func TempFile[T ~string](parts ...T) (*os.File, error) {
	attempts := 1
	if hasWildcard(parts) {
		attempts = 10
	}
	for i := range attempts {
		p := Temp(parts...)
		if err := ensureTempParent(p); err != nil {
			return nil, fmt.Errorf("create parent directory for %s: %w", p, err)
		}
		f, err := os.OpenFile(string(p), os.O_RDWR|os.O_CREATE|os.O_EXCL, 0o600)
		if err == nil {
			return f, nil
		}
		if errors.Is(err, fs.ErrExist) && i < attempts-1 {
			continue
		}
		return nil, fmt.Errorf("create temp file %s: %w", p, err)
	}
	return nil, errz.E("create temp file: exhausted attempts")
}

// TempDir creates new Path inside the platform's temporary directory, then creates the directory.
func TempDir[T ~string](parts ...T) (Path, error) {
	attempts := 1
	if hasWildcard(parts) {
		attempts = 10
	}
	for i := range attempts {
		p := Temp(parts...)
		if err := ensureTempParent(p); err != nil {
			return "", fmt.Errorf("create parent directory for %s: %w", p, err)
		}
		err := os.Mkdir(string(p), 0o700)
		if err == nil {
			return p, nil
		}
		if errors.Is(err, fs.ErrExist) && i < attempts-1 {
			continue
		}
		return "", fmt.Errorf("create temp dir %s: %w", p, err)
	}
	return "", errz.E("create temp dir: exhausted attempts")
}
