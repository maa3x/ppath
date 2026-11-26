package ppath

import (
	"archive/zip"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/maa3x/errz"
)

func (p Path) WriteZipArchive[T ~string](zipFilePath T) (retErr error) {
	if !p.Exists() {
		return errz.E("src directory does not exist")
	}

	zipFile, err := Path(zipFilePath).Create()
	if err != nil {
		return errz.E("create zip file", err)
	}
	defer func() {
		hadErr := retErr != nil
		if err := zipFile.Close(); err != nil && retErr == nil {
			retErr = errz.E("close zip file", err)
		}
		if hadErr {
			retErr = errz.Join(retErr, Path(zipFilePath).Remove())
		}
	}()

	return p.ZipWriteTo(zipFile)
}

func (p Path) ZipWriteTo(w io.Writer) (retErr error) {
	if !p.Exists() {
		return errz.E("path does not exist")
	}

	var destInfo fs.FileInfo
	if f, ok := w.(interface{ Stat() (fs.FileInfo, error) }); ok {
		destInfo, _ = f.Stat()
	}

	archive := zip.NewWriter(w)
	defer func() {
		if err := archive.Close(); err != nil && retErr == nil {
			retErr = errz.E("close zip writer", err)
		}
	}()

	return p.WriteToZipWriter(archive, destInfo)
}

func (p Path) WriteToZipWriter(zw *zip.Writer, destInfo fs.FileInfo) error {
	if !p.IsDir() {
		stat, err := p.Stat()
		if err != nil {
			return errz.E("read file stat", err)
		}
		if destInfo != nil && os.SameFile(stat, destInfo) {
			return nil
		}
		header, err := zip.FileInfoHeader(stat)
		if err != nil {
			return errz.E("create zip header from file info", err)
		}

		return p.writeFileToZip(p.Base(), zw, header)
	}

	walkErr := p.Walk(func(path string, d fs.DirEntry, itemErr error) error {
		if itemErr != nil {
			return errz.E("walk item error", itemErr)
		}
		if path == string(p) {
			return nil
		}

		info, err := d.Info()
		if err != nil {
			return errz.E("get file info", err)
		}
		if destInfo != nil && os.SameFile(info, destInfo) {
			return nil
		}

		relPath, err := p.Rel(path)
		if err != nil {
			return errz.E("calculate relative path", err)
		}

		header, err := zip.FileInfoHeader(info)
		if err != nil {
			return errz.E("create zip header from file info", err)
		}

		if d.IsDir() {
			header.Name = relPath.ToSlash() + "/"
			if _, err := zw.CreateHeader(header); err != nil {
				return errz.E("create zip directory header", err)
			}
			return nil
		}

		return Path(path).writeFileToZip(relPath, zw, header)
	})
	if walkErr != nil {
		return errz.E("walk directory for zip archive", walkErr)
	}

	return nil
}

func (p Path) writeFileToZip[T ~string](relPath T, archive *zip.Writer, header *zip.FileHeader) error {
	header.Method = zip.Deflate
	header.Name = filepath.ToSlash(string(relPath))
	w, err := archive.CreateHeader(header)
	if err != nil {
		return errz.E("create zip file header", err)
	}
	if _, err := p.WriteTo(w); err != nil {
		return errz.E("write file content to zip", err)
	}
	return nil
}
