package ppath

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/maa3x/errz"
	"github.com/shirou/gopsutil/v4/disk"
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
	if p.IsExist() {
		return nil, errz.E("already exists")
	}

	if err := p.MakeParentDirIfNotExist(); err != nil {
		return nil, fmt.Errorf("create parent directory: %w", err)
	}

	return os.Create(string(p))
}

func (p Path) Open() (*os.File, error) {
	return p.OpenFile(os.O_RDONLY, 0)
}

func (p Path) OpenFile(flag int, perm os.FileMode) (*os.File, error) {
	if p.IsDir() {
		return nil, errz.E("can not open a directory")
	}
	if err := p.MakeParentDirIfNotExist(); err != nil {
		return nil, fmt.Errorf("create parent directory: %w", err)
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
	if p.IsRegular() {
		if err := os.Truncate(string(p), 0); err != nil {
			return errz.E("truncate file", err)
		}
		return nil
	}

	if p.IsDir() {
		if err := p.Remove(); err != nil {
			return errz.E(err, "delete directory")
		}
		if err := p.MkdirIfNotExist(); err != nil {
			return errz.E("recreate directory", err)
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

func (p Path) Copy[T ~string](dst T) error {
	dp := Path(dst)
	if p.IsDir() {
		if err := dp.MkdirIfNotExist(); err != nil {
			return err
		}
		return os.CopyFS(string(dp), os.DirFS(string(p)))
	}

	src, err := p.Open()
	if err != nil {
		return fmt.Errorf("open source file: %w", err)
	}
	defer src.Close()

	if dp.IsDir() {
		dp = dp.Join(p.Base())
	}
	if err := dp.MakeParentDirIfNotExist(); err != nil {
		return fmt.Errorf("create parent directory: %w", err)
	}

	f, err := dp.OpenFile(os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()

	_, err = io.Copy(f, src)
	return err
}

// MergeMove moves a file or directory from path p to dst.
//   - If dst doesn't exist: performs a straight move
//   - If p is a file and dst is a directory: moves p into dst
//   - If p is a file and dst is a file: replaces dst with p
//   - If p is a directory and dst is a directory: recursively merges contents
func (p Path) MergeMove[T ~string](dst T) error {
	if !p.Exists() {
		return errz.E("source file does not exist")
	}

	dstP := Path(dst)
	if !dstP.Exists() {
		if err := dstP.MakeParentDirIfNotExist(); err != nil {
			return errz.E(err, "create parent directory")
		}
		if err := os.Rename(string(p), string(dstP)); err != nil {
			return errz.E(err, "rename file")
		}
		return nil
	}

	if p.IsRegular() {
		if dstP.IsDir() {
			dstP = dstP.Join(p.Base())
			if err := os.Rename(string(p), string(dstP)); err != nil {
				return errz.E(err, "rename file")
			}
			return nil
		}
		if !dstP.IsRegular() {
			return errz.E("destination is not a regular file")
		}

		if err := dstP.Remove(); err != nil {
			return errz.E(err, "delete old file")
		}
		if err := os.Rename(string(p), string(dstP)); err != nil {
			return errz.E(err, "rename file")
		}
		return nil
	}

	if !p.IsDir() {
		return errz.E("source must be a regular file or directory")
	}
	if !dstP.IsDir() {
		return errz.E("destination is not a directory")
	}

	entries, err := p.ReadDir()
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

	return p.Remove()
}

func (p Path) Move[T ~string](dst T) error {
	if !p.IsExist() {
		return errz.E("source file does not exist")
	}

	if err := Path(dst).MakeParentDirIfNotExist(); err != nil {
		return fmt.Errorf("make parent directory: %w", err)
	}

	return p.Rename(string(dst))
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
	return v, err
}

func (p Path) ReadFrom(r io.Reader) (int64, error) {
	f, err := p.Create()
	if err != nil {
		return 0, err
	}
	defer f.Close()

	return f.ReadFrom(r)
}

func (p Path) ReadFromPath[T ~string](src T) (int64, error) {
	f, err := Path(src).Open()
	if err != nil {
		return 0, err
	}
	defer f.Close()

	return p.ReadFrom(f)
}

func (p Path) ReadDir() ([]fs.DirEntry, error) {
	if !p.IsDir() {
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

func (p Path) WriteToPath[T ~string](target T) error {
	f, err := Path(target).Create()
	if err != nil {
		return err
	}
	defer f.Close()

	_, err = p.WriteTo(f)
	return err
}

func (p Path) WriteJSON(v any) error {
	f, err := p.OpenFile(os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return errz.E(err, "open file")
	}
	defer f.Close()

	return json.NewEncoder(f).Encode(v)
}

func (p Path) WriteIndentedJSON(v any) error {
	f, err := p.OpenFile(os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o644)
	if err != nil {
		return errz.E(err, "open file")
	}
	defer f.Close()

	enc := json.NewEncoder(f)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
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

// TotalSize returns the size of the file. For directories, it recursively
// calculates the total size including all entries.
func (p Path) TotalSize() (int64, error) {
	fi, err := p.Stat()
	if err != nil {
		return 0, err
	}

	// For regular files, return the file size
	if fi.Mode().IsRegular() {
		return fi.Size(), nil
	}

	if !fi.IsDir() {
		// For other types (symlinks, devices, etc.), return just the size
		return fi.Size(), nil
	}

	// For directories, calculate total size recursively
	total := fi.Size()

	entries, err := p.ReadDir()
	if err != nil {
		return 0, fmt.Errorf("read directory: %w", err)
	}

	for _, entry := range entries {
		entryPath := p.Join(entry.Name())
		size, err := entryPath.TotalSize()
		if err != nil {
			return 0, fmt.Errorf("get size of %s: %w", entry.Name(), err)
		}
		total += size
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

type Usage struct {
	Total       uint64
	Used        uint64
	Free        uint64
	UsedPercent float64
}

func (p Path) Usage() (u Usage, err error) {
	var s *disk.UsageStat
	if s, err = disk.Usage(string(p)); err != nil {
		return Usage{}, err
	}

	return Usage{
		Total:       s.Total,
		Used:        s.Used,
		Free:        s.Free,
		UsedPercent: s.UsedPercent,
	}, nil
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

func (p Path) IsExist() bool {
	_, err := p.Stat()
	return err == nil
}

func (p Path) Exists() bool {
	return p.IsExist()
}

func (p Path) DoesNotExist() bool {
	return !p.IsExist()
}

func (p Path) IsWritable() bool {
	if !p.IsExist() {
		return false
	}

	if p.IsDir() {
		tp := p.Join(".tmp_check_write")
		f, err := os.OpenFile(string(tp), os.O_WRONLY|os.O_CREATE, 0o600)
		if err != nil {
			return false
		}
		f.Close()
		tp.Remove()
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
	if p.DoesNotExist() {
		return true
	}

	if p.IsDir() {
		entries, err := p.ReadDir()
		if err != nil {
			return false
		}
		return len(entries) == 0
	}

	size, err := p.Size()
	if err != nil {
		return false
	}
	return size == 0
}

const base32alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567"

func applyMask(in string) string {
	if strings.ContainsRune(in, os.PathSeparator) {
		in = strings.ReplaceAll(in, string(os.PathSeparator), "_")
	}

	before, after, found := strings.CutLast(in, "*")
	if !found {
		return in
	}

	mask := make([]byte, 10)
	rand.Read(mask)
	for i := range mask {
		mask[i] = base32alphabet[mask[i]%32]
	}
	return before + string(mask) + after
}

// Temp creates new Path with platform's temp directory as prefix.
// If a part includes a "*", a random string replaces the last "*".
func Temp[T ~string](parts ...T) Path {
	normalized := make([]string, len(parts))
	for i := range parts {
		normalized[i] = applyMask(string(parts[i]))
	}

	return New(prepend(os.TempDir(), normalized)...)
}

func TempFile[T ~string](parts ...T) (*os.File, error) {
	return Temp(parts...).Create()
}

// TempDir creates new Path inside the platform's temporary directory. then creates the directory.
func TempDir[T ~string](parts ...T) (Path, error) {
	p := Temp(parts...)
	err := p.MkdirIfNotExist()
	return p, err
}
