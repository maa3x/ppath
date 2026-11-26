package ppath

import (
	"archive/zip"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/maa3x/errz"
)

// WriteZipArchive creates a zip archive at zipFilePath containing p (and its contents if p is a directory).
func (p Path) WriteZipArchive[T ~string](zipFilePath T) (retErr error) {
	if !p.Exists() {
		return errz.E("source does not exist: " + string(p))
	}

	zipFile, err := Path(zipFilePath).Create()
	if err != nil {
		return errz.E("create zip file "+string(zipFilePath), err)
	}
	defer func() {
		if err := zipFile.Close(); err != nil && retErr == nil {
			retErr = errz.E("close zip file "+string(zipFilePath), err)
		}
		if retErr != nil {
			retErr = errz.Join(retErr, Path(zipFilePath).Remove())
		}
	}()

	return p.ZipWriteTo(zipFile)
}

// ZipWriteTo writes p (and its contents if p is a directory) as a zip archive to w.
func (p Path) ZipWriteTo(w io.Writer) (retErr error) {
	if !p.Exists() {
		return errz.E("path does not exist: " + string(p))
	}

	var destInfo fs.FileInfo
	if f, ok := w.(interface{ Stat() (fs.FileInfo, error) }); ok {
		destInfo, _ = f.Stat()
	}

	archive := zip.NewWriter(w)
	defer func() {
		if err := archive.Close(); err != nil && retErr == nil {
			retErr = errz.E("close zip writer for "+string(p), err)
		}
	}()

	return p.WriteToZipWriter(archive, destInfo)
}

// WriteToZipWriter writes p (and its contents if p is a directory) into zw, skipping any entry matching destInfo.
// Symlinks encountered during directory traversal are stored as symlink entries rather than followed.
func (p Path) WriteToZipWriter(zw *zip.Writer, destInfo fs.FileInfo) error {
	if !p.IsDir() {
		stat, err := p.Stat()
		if err != nil {
			return errz.E("read file stat "+string(p), err)
		}
		if !stat.Mode().IsRegular() {
			return errz.E("unsupported file type " + string(p))
		}
		if destInfo != nil && os.SameFile(stat, destInfo) {
			return nil
		}
		header, err := zip.FileInfoHeader(stat)
		if err != nil {
			return errz.E("create zip header from file info "+string(p), err)
		}

		return p.writeFileToZip(p.Base(), zw, header)
	}

	walkRoot := p
	if p.IsSymlink() {
		resolved, err := filepath.EvalSymlinks(string(p))
		if err != nil {
			return errz.E("resolve symlink "+string(p), err)
		}
		walkRoot = Path(resolved)
	}

	walkErr := walkRoot.Walk(func(path string, d fs.DirEntry, itemErr error) error {
		if itemErr != nil {
			return errz.E("walk item error "+path, itemErr)
		}
		if path == string(walkRoot) {
			return nil
		}

		info, err := d.Info()
		if err != nil {
			return errz.E("get file info "+path, err)
		}
		if destInfo != nil && os.SameFile(info, destInfo) {
			return nil
		}

		relPath, err := walkRoot.Rel(path)
		if err != nil {
			return errz.E("calculate relative path "+path, err)
		}

		header, err := zip.FileInfoHeader(info)
		if err != nil {
			return errz.E("create zip header from file info "+path, err)
		}

		if d.Type()&fs.ModeSymlink != 0 {
			target, err := os.Readlink(path)
			if err != nil {
				return errz.E("read symlink target "+path, err)
			}
			header.Name = relPath.ToSlash()
			w, err := zw.CreateHeader(header)
			if err != nil {
				return errz.E("create zip symlink header "+path, err)
			}
			if _, err := io.WriteString(w, target); err != nil {
				return errz.E("write symlink target to zip "+path, err)
			}
			return nil
		}

		if d.IsDir() {
			header.Name = relPath.ToSlash() + "/"
			if _, err := zw.CreateHeader(header); err != nil {
				return errz.E("create zip directory header "+path, err)
			}
			return nil
		}

		if !info.Mode().IsRegular() {
			return nil
		}

		return Path(path).writeFileToZip(relPath, zw, header)
	})
	if walkErr != nil {
		return errz.E("walk directory for zip archive "+string(p), walkErr)
	}

	return nil
}

func (p Path) writeFileToZip[T ~string](relPath T, archive *zip.Writer, header *zip.FileHeader) error {
	header.Method = zip.Deflate
	header.Name = filepath.ToSlash(string(relPath))
	w, err := archive.CreateHeader(header)
	if err != nil {
		return errz.E("create zip file header "+string(p), err)
	}
	if _, err := p.WriteTo(w); err != nil {
		return errz.E("write file content to zip "+string(p), err)
	}
	return nil
}
