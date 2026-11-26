package ppath

import (
	"bytes"
	"errors"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
)

func TestIsRegular(t *testing.T) {
	p := New("testfile.txt")
	os.WriteFile(p.String(), []byte("test"), 0o644)
	if !p.IsRegular() {
		t.Errorf("expected path to be a regular file")
	}
	os.Remove(p.String())
}

func TestIsDir(t *testing.T) {
	p := New("testdir")
	os.Mkdir(p.String(), 0o755)
	if !p.IsDir() {
		t.Errorf("expected path to be a directory")
	}
	os.Remove(p.String())
}

func TestIsSymlink(t *testing.T) {
	p := New("testdir")
	if err := os.Mkdir(p.String(), 0o755); err != nil {
		t.Errorf("os.Mkdir: %v", err)
	}
	symlink := New("symlink")
	if err := os.Symlink(p.String(), symlink.String()); err != nil {
		t.Errorf("os.Symlink: %v", err)
	}
	if !symlink.IsSymlink() {
		t.Errorf("expected path to be a symlink")
	}
	os.Remove(p.String())
	os.Remove(symlink.String())
}

func TestIsDev(t *testing.T) {
	// This test is platform dependent and might not work on all systems.
	// It is generally difficult to create a device file in a cross-platform manner.
	// Therefore, this test is more of a placeholder to illustrate the usage.
	// On Unix-like systems, you might need root privileges to create a device file.
	if runtime.GOOS == "windows" {
		t.Skip("skipping test on Windows systems")
	}

	// Example of a device file on Unix-like systems (this will not work on Windows)
	devPath := New("/dev/null")
	if !devPath.IsDev() {
		t.Errorf("expected /dev/null to be a device file")
	}
}

func TestIsExist(t *testing.T) {
	p := New(t.TempDir(), "testfile.txt")
	if err := p.WriteFile([]byte("test")); err != nil {
		t.Errorf("WriteFile: %v", err)
	}
	if !p.IsExist() {
		t.Errorf("expected path to exist")
	}
}

func TestGlob(t *testing.T) {
	tempDir := t.TempDir()
	p := New(tempDir)

	f1 := p.Join("file1.txt")
	f2 := p.Join("file2.txt")
	f3 := p.Join("file3.go")
	subDir := p.Join("sub")
	f4 := subDir.Join("file4.txt")

	if err := subDir.MkdirIfNotExist(); err != nil {
		t.Fatalf("failed to create subdir: %v", err)
	}
	for _, f := range []Path{f1, f2, f3, f4} {
		if err := f.WriteFile([]byte("test")); err != nil {
			t.Fatalf("failed to write test file: %v", err)
		}
	}

	t.Run("matching files in root directory", func(t *testing.T) {
		matches, err := p.Glob("*.txt")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(matches) != 2 {
			t.Fatalf("expected 2 matches, got %d", len(matches))
		}
		if !slices.Contains(matches, f1) || !slices.Contains(matches, f2) {
			t.Errorf("expected %v and %v in matches, got %v", f1, f2, matches)
		}
	})

	t.Run("matching with multiple parts", func(t *testing.T) {
		matches, err := p.Glob("sub", "*.txt")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(matches) != 1 || matches[0] != f4 {
			t.Errorf("expected [%v], got %v", f4, matches)
		}
	})

	t.Run("no matches returns empty slice", func(t *testing.T) {
		matches, err := p.Glob("*.md")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(matches) != 0 {
			t.Errorf("expected 0 matches, got %d", len(matches))
		}
	})

	t.Run("glob without arguments on pattern path", func(t *testing.T) {
		matches, err := p.Join("*.go").Glob[string]()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(matches) != 1 || matches[0] != f3 {
			t.Errorf("expected [%v], got %v", f3, matches)
		}
	})

	t.Run("generic type constraint", func(t *testing.T) {
		type customString string
		matches, err := p.Glob(customString("*.go"))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(matches) != 1 || matches[0] != f3 {
			t.Errorf("expected [%v], got %v", f3, matches)
		}
	})

	t.Run("invalid pattern returns error", func(t *testing.T) {
		_, err := p.Glob("[")
		if err == nil {
			t.Errorf("expected error for invalid glob pattern, got nil")
		}
	})
}

func TestSameFile(t *testing.T) {
	tempDir := t.TempDir()
	p := New(tempDir)

	f1 := p.Join("file1.txt")
	f2 := p.Join("file2.txt")
	subDir := p.Join("sub")
	f1Alias := subDir.Join("..", "file1.txt")

	if err := subDir.MkdirIfNotExist(); err != nil {
		t.Fatalf("failed to create subdir: %v", err)
	}
	if err := f1.WriteFile([]byte("hello")); err != nil {
		t.Fatalf("failed to write f1: %v", err)
	}
	if err := f2.WriteFile([]byte("world")); err != nil {
		t.Fatalf("failed to write f2: %v", err)
	}

	t.Run("identical path", func(t *testing.T) {
		if !f1.SameFile(f1) {
			t.Errorf("expected %v to be same file as itself", f1)
		}
	})

	t.Run("different paths resolving to same file", func(t *testing.T) {
		if !f1.SameFile(f1Alias) {
			t.Errorf("expected %v and %v to be recognized as same file", f1, f1Alias)
		}
		if !f1Alias.SameFile(f1) {
			t.Errorf("expected %v and %v to be recognized as same file", f1Alias, f1)
		}
	})

	t.Run("different files", func(t *testing.T) {
		if f1.SameFile(f2) {
			t.Errorf("expected %v and %v to be different files", f1, f2)
		}
	})

	t.Run("non-existent paths", func(t *testing.T) {
		nonExistent := p.Join("does_not_exist.txt")
		if f1.SameFile(nonExistent) {
			t.Errorf("expected existing and non-existing to return false")
		}
		if nonExistent.SameFile(f1) {
			t.Errorf("expected non-existing and existing to return false")
		}
		if nonExistent.SameFile(nonExistent) {
			t.Errorf("expected non-existing paths to return false")
		}
	})

	t.Run("symlink to file", func(t *testing.T) {
		symlink := p.Join("symlink_to_f1.txt")
		if err := os.Symlink(f1.String(), symlink.String()); err != nil {
			t.Skipf("symlinks not supported: %v", err)
		}
		if !f1.SameFile(symlink) {
			t.Errorf("expected file %v and symlink %v to report same file", f1, symlink)
		}
	})
}

func TestAbs(t *testing.T) {
	p := New(".")
	abs, err := p.Abs()
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	expected, _ := filepath.Abs(".")
	if abs.String() != expected {
		t.Errorf("expected %s, got %s", expected, abs.String())
	}
}

func TestRemove(t *testing.T) {
	p := New("testdir")
	os.Mkdir(p.String(), 0o755)
	err := p.Remove()
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if p.IsExist() {
		t.Errorf("expected directory to be deleted")
	}
}

func TestSize(t *testing.T) {
	p := New("testfile.txt")
	os.WriteFile(p.String(), []byte("test"), 0o644)
	expected := int64(4)
	size, err := p.Size()
	if err != nil || size != expected {
		t.Errorf("expected %d, got %d, error: %v", expected, size, err)
	}
	os.Remove(p.String())
}

func TestWalk(t *testing.T) {
	p := New("testdir")
	os.Mkdir(p.String(), 0o755)
	os.WriteFile(p.Join("file1.txt").String(), []byte("test"), 0o644)
	os.WriteFile(p.Join("file2.txt").String(), []byte("test"), 0o644)

	var files []string
	err := p.Walk(func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		files = append(files, path)
		return nil
	})
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	expectedFiles := []string{
		p.String(),
		p.Join("file1.txt").String(),
		p.Join("file2.txt").String(),
	}
	for _, ef := range expectedFiles {
		found := slices.Contains(files, ef)
		if !found {
			t.Errorf("expected file %s to be found", ef)
		}
	}

	os.RemoveAll(p.String())
}

func TestReadFile(t *testing.T) {
	p := New("testfile.txt")
	if err := p.WriteFile(testContent); err != nil {
		t.Errorf("WriteFile: %v", err)
	}

	content, err := p.ReadFile()
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !bytes.Equal(content, testContent) {
		t.Errorf("expected %s, got %s", testContent, content)
	}

	os.Remove(p.String())
}

func TestMkdirIfNotExist(t *testing.T) {
	p := New("testdir")

	// Ensure the directory does not exist before the test
	if p.IsExist() {
		p.Remove()
	}

	// Test creating a new directory
	err := p.MkdirIfNotExist()
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !p.IsDir() {
		t.Errorf("expected path to be a directory")
	}

	// Test calling MkdirIfNotExist on an existing directory
	err = p.MkdirIfNotExist()
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	// Test calling MkdirIfNotExist on a path that exists but is not a directory
	filePath := p.Join("testfile.txt")
	err = filePath.WriteFile([]byte("test"))
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	err = filePath.MkdirIfNotExist()
	if err == nil {
		t.Errorf("expected error, got nil")
	}

	// Clean up
	p.Remove()
}

func TestSizeX(t *testing.T) {
	p := New("testfile.txt")
	if err := p.WriteFile(testContent); err != nil {
		t.Errorf("WriteFile: %v", err)
	}
	defer p.Remove()

	expected := int64(len(testContent))
	size := p.SizeX()
	if size != expected {
		t.Errorf("expected %d, got %d", expected, size)
	}
}

func TestIsWritable(t *testing.T) {
	t.Run("NonExistentPath", func(t *testing.T) {
		p := New("nonexistentfile.txt")
		if p.IsWritable() {
			t.Errorf("expected path to be non-writable")
		}
	})

	t.Run("WritableFile", func(t *testing.T) {
		p := New("writablefile.txt")
		if err := p.WriteFile(testContent); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}
		defer p.Remove()

		if !p.IsWritable() {
			t.Errorf("expected path to be writable")
		}
	})

	t.Run("NonWritableFile", func(t *testing.T) {
		if runtime.GOOS != "windows" && os.Geteuid() == 0 {
			t.Skip("skipping permission test as root")
		}
		p := New("nonwritablefile.txt")
		if err := p.WriteFile(testContent); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}
		defer p.Remove()

		if err := os.Chmod(p.String(), 0o444); err != nil {
			t.Fatalf("Chmod: %v", err)
		}

		if p.IsWritable() {
			t.Errorf("expected path to be non-writable")
		}
	})

	t.Run("WritableDirectory", func(t *testing.T) {
		p := New("writabledir")
		if err := p.MkdirIfNotExist(); err != nil {
			t.Fatalf("MkdirIfNotExist: %v", err)
		}
		defer p.Remove()

		if !p.IsWritable() {
			t.Errorf("expected path to be writable")
		}
	})

	t.Run("NonWritableDirectory", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("chmod does not restrict directory writes on Windows")
		}
		if os.Geteuid() == 0 {
			t.Skip("skipping permission test as root")
		}
		p := New("nonwritabledir")
		if err := p.MkdirIfNotExist(); err != nil {
			t.Fatalf("MkdirIfNotExist: %v", err)
		}
		defer p.Remove()

		if err := os.Chmod(p.String(), 0o555); err != nil {
			t.Fatalf("Chmod: %v", err)
		}

		if p.IsWritable() {
			t.Errorf("expected path to be non-writable")
		}
	})
}

func TestOpenFile(t *testing.T) {
	p := New("testfile.txt")
	defer p.Remove()

	// Test creating a new file
	f, err := p.OpenFile(os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		t.Fatalf("OpenFile: %v", err)
	}
	f.Close()

	if !p.IsExist() {
		t.Errorf("expected file to be created")
	}

	// Test opening an existing file for reading and writing
	f, err = p.OpenFile(os.O_RDWR, 0o644)
	if err != nil {
		t.Fatalf("OpenFile: %v", err)
	}
	f.Close()

	// Test opening a non-existent file without create flag
	nonExistentFile := New("nonexistentfile.txt")
	_, err = nonExistentFile.OpenFile(os.O_RDWR, 0o644)
	if err == nil {
		t.Errorf("expected error, got nil")
	}
}

func TestThisFile(t *testing.T) {
	// Test that SourceFile returns the correct path of the current file
	expected := WD().Join("fs_test.go").String()
	log.Println(ThisFile())
	sourceFile := ThisFile().String()
	if sourceFile != expected {
		t.Errorf("expected %s, got %s", expected, sourceFile)
	}
}

func TestWD(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("os.Getwd: %v", err)
	}

	p := WD()
	if p.String() != wd {
		t.Errorf("expected %s, got %s", wd, p.String())
	}
}

func TestReadDir(t *testing.T) {
	// Test reading a directory with files
	dir := New("testdir")
	if err := dir.MkdirIfNotExist(); err != nil {
		t.Fatalf("MkdirIfNotExist: %v", err)
	}
	defer dir.Remove()

	file1 := dir.Join("file1.txt")
	if err := file1.WriteFile(testContent); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	file2 := dir.Join("file2.txt")
	if err := file2.WriteFile(testContent); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	entries, err := dir.ReadDir()
	if err != nil {
		t.Fatalf("ReadDir: %v", err)
	}

	expectedEntries := map[string]bool{
		"file1.txt": true,
		"file2.txt": true,
	}

	for _, entry := range entries {
		if _, ok := expectedEntries[entry.Name()]; !ok {
			t.Errorf("unexpected entry: %s", entry.Name())
		}
		delete(expectedEntries, entry.Name())
	}

	if len(expectedEntries) != 0 {
		t.Errorf("missing entries: %v", expectedEntries)
	}

	// Test reading a non-directory path
	file := New("testfile.txt")
	if err := file.WriteFile(testContent); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	defer file.Remove()

	_, err = file.ReadDir()
	if err == nil {
		t.Errorf("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "not a directory") {
		t.Errorf("expected 'not a directory' error, got %v", err)
	}
}

func TestRename(t *testing.T) {
	t.Run("RenameFile", func(t *testing.T) {
		src := New("srcfile.txt")
		dst := New("dstfile.txt")
		if err := src.WriteFile(testContent); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}
		defer src.Remove()
		defer dst.Remove()

		if err := src.Rename(dst.String()); err != nil {
			t.Fatalf("Rename: %v", err)
		}

		if src.IsExist() {
			t.Errorf("expected source file to be renamed")
		}
		if !dst.IsExist() {
			t.Errorf("expected destination file to exist")
		}

		dstContent, err := dst.ReadFile()
		if err != nil {
			t.Fatalf("ReadFile: %v", err)
		}
		if !bytes.Equal(dstContent, testContent) {
			t.Errorf("expected %s, got %s", testContent, dstContent)
		}
	})

	t.Run("RenameFileToDirectory", func(t *testing.T) {
		src := New("srcfile.txt")
		dstDir := New("dstdir")
		dst := dstDir.Join("srcfile.txt")
		if err := src.WriteFile(testContent); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}
		defer src.Remove()
		defer dstDir.Remove()

		if err := src.Rename(dst.String()); err != nil {
			t.Fatalf("Rename: %v", err)
		}

		if src.IsExist() {
			t.Errorf("expected source file to be renamed")
		}
		if !dst.IsExist() {
			t.Errorf("expected destination file to exist")
		}

		dstContent, err := dst.ReadFile()
		if err != nil {
			t.Fatalf("ReadFile: %v", err)
		}
		if !bytes.Equal(dstContent, testContent) {
			t.Errorf("expected %s, got %s", testContent, dstContent)
		}
	})

	t.Run("RenameDirectory", func(t *testing.T) {
		srcDir := New("srcdir")
		dstDir := New("dstdir")
		if err := srcDir.MkdirIfNotExist(); err != nil {
			t.Fatalf("MkdirIfNotExist: %v", err)
		}
		defer srcDir.Remove()
		defer dstDir.Remove()

		srcFile := srcDir.Join("file.txt")
		if err := srcFile.WriteFile(testContent); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}

		if err := srcDir.Rename(dstDir.String()); err != nil {
			t.Fatalf("Rename: %v", err)
		}

		if srcDir.IsExist() {
			t.Errorf("expected source directory to be renamed")
		}
		if !dstDir.IsExist() {
			t.Errorf("expected destination directory to exist")
		}

		dstFile := dstDir.Join("file.txt")
		dstContent, err := dstFile.ReadFile()
		if err != nil {
			t.Fatalf("ReadFile: %v", err)
		}
		if !bytes.Equal(dstContent, testContent) {
			t.Errorf("expected %s, got %s", testContent, dstContent)
		}
	})
}

func TestCopy(t *testing.T) {
	t.Run("CopyFile", func(t *testing.T) {
		src := New("srcfile.txt")
		dst := New("dstfile.txt")
		if err := src.WriteFile(testContent); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}
		defer src.Remove()
		defer dst.Remove()

		if err := src.Copy(dst); err != nil {
			t.Fatalf("Copy: %v", err)
		}

		if !dst.IsExist() {
			t.Errorf("expected destination file to exist")
		}

		dstContent, err := dst.ReadFile()
		if err != nil {
			t.Fatalf("ReadFile: %v", err)
		}
		if !bytes.Equal(dstContent, testContent) {
			t.Errorf("expected %s, got %s", testContent, dstContent)
		}
	})

	t.Run("CopyFileToDirectory", func(t *testing.T) {
		src := New("srcfile.txt")
		if err := src.WriteFile(testContent); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}
		defer src.Remove()

		dstDir := New("dstdir")
		defer dstDir.Remove()
		dst := dstDir.Join("srcfile.txt")
		if err := src.Copy(dst); err != nil {
			t.Fatalf("Copy: %v", err)
		}

		if !dst.IsExist() {
			t.Errorf("expected destination file to exist")
		}

		dstContent, err := dst.ReadFile()
		if err != nil {
			t.Fatalf("ReadFile: %v", err)
		}
		if !bytes.Equal(dstContent, testContent) {
			t.Errorf("expected %s, got %s", testContent, dstContent)
		}
	})

	t.Run("CopyDirectory", func(t *testing.T) {
		srcDir := New("srcdir")
		dstDir := New("dstdir")
		if err := srcDir.MkdirIfNotExist(); err != nil {
			t.Fatalf("MkdirIfNotExist: %v", err)
		}
		defer srcDir.Remove()
		defer dstDir.Remove()

		srcFile := srcDir.Join("file.txt")
		if err := srcFile.WriteFile(testContent); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}

		if err := srcDir.Copy(dstDir); err != nil {
			t.Fatalf("Copy: %v", err)
		}

		if !dstDir.IsExist() {
			t.Errorf("expected destination directory to exist")
		}

		dstFile := dstDir.Join("file.txt")
		dstContent, err := dstFile.ReadFile()
		if err != nil {
			t.Fatalf("ReadFile: %v", err)
		}
		if !bytes.Equal(dstContent, testContent) {
			t.Errorf("expected %s, got %s", testContent, dstContent)
		}
	})
}

func TestMove(t *testing.T) {
	t.Run("MoveFile", func(t *testing.T) {
		src := New("srcfile.txt")
		dst := New("dstfile.txt")
		if err := src.WriteFile(testContent); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}
		defer src.Remove()
		defer dst.Remove()

		if err := src.Move(dst); err != nil {
			t.Fatalf("Move: %v", err)
		}

		if src.IsExist() {
			t.Errorf("expected source file to be moved")
		}
		if !dst.IsExist() {
			t.Errorf("expected destination file to exist")
		}

		dstContent, err := dst.ReadFile()
		if err != nil {
			t.Fatalf("ReadFile: %v", err)
		}
		if !bytes.Equal(dstContent, testContent) {
			t.Errorf("expected %s, got %s", testContent, dstContent)
		}
	})

	t.Run("MoveFileToDirectory", func(t *testing.T) {
		src := New("srcfile.txt")
		dstDir := New("dstdir")
		dst := dstDir.Join("srcfile.txt")
		if err := src.WriteFile(testContent); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}
		defer src.Remove()
		defer dstDir.Remove()

		if err := src.Move(dst); err != nil {
			t.Fatalf("Move: %v", err)
		}

		if src.IsExist() {
			t.Errorf("expected source file to be moved")
		}
		if !dst.IsExist() {
			t.Errorf("expected destination file to exist")
		}

		dstContent, err := dst.ReadFile()
		if err != nil {
			t.Fatalf("ReadFile: %v", err)
		}
		if !bytes.Equal(dstContent, testContent) {
			t.Errorf("expected %s, got %s", testContent, dstContent)
		}
	})

	t.Run("MoveDirectory", func(t *testing.T) {
		srcDir := New("srcdir")
		dstDir := New("dstdir")
		if err := srcDir.MkdirIfNotExist(); err != nil {
			t.Fatalf("MkdirIfNotExist: %v", err)
		}
		defer srcDir.Remove()
		defer dstDir.Remove()

		srcFile := srcDir.Join("file.txt")
		if err := srcFile.WriteFile(testContent); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}

		if err := srcDir.Move(dstDir); err != nil {
			t.Fatalf("Move: %v", err)
		}

		if srcDir.IsExist() {
			t.Errorf("expected source directory to be moved")
		}
		if !dstDir.IsExist() {
			t.Errorf("expected destination directory to exist")
		}

		dstFile := dstDir.Join("file.txt")
		dstContent, err := dstFile.ReadFile()
		if err != nil {
			t.Fatalf("ReadFile: %v", err)
		}
		if !bytes.Equal(dstContent, testContent) {
			t.Errorf("expected %s, got %s", testContent, dstContent)
		}
	})

	t.Run("MoveNonExistentFile", func(t *testing.T) {
		src := New("nonexistentfile.txt")
		dst := New("dstfile.txt")

		err := src.Move(dst)
		if err == nil {
			t.Errorf("expected error, got nil")
		}
		if !strings.Contains(err.Error(), "source file does not exist") {
			t.Errorf("expected 'source file does not exist' error, got %v", err)
		}
	})
}

func TestOpenOrCreate(t *testing.T) {
	p := New("testfile.txt")
	defer p.Remove()

	// Test creating a new file
	f, err := p.OpenOrCreate()
	if err != nil {
		t.Fatalf("OpenOrCreate: %v", err)
	}
	f.Close()

	if !p.IsExist() {
		t.Errorf("expected file to be created")
	}

	// Test opening an existing file for reading and writing
	f, err = p.OpenOrCreate()
	if err != nil {
		t.Fatalf("OpenOrCreate: %v", err)
	}
	f.Close()

	// Test writing to the file
	content := []byte("test content")
	if err := p.WriteFile(content); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	// Test reading from the file
	readContent, err := p.ReadFile()
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if !bytes.Equal(readContent, content) {
		t.Errorf("expected %s, got %s", content, readContent)
	}
}

func TestCreate(t *testing.T) {
	t.Run("CreateNewFile", func(t *testing.T) {
		p := New("testfile.txt")
		defer p.Remove()

		f, err := p.Create()
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		f.Close()

		if !p.IsExist() {
			t.Errorf("expected file to be created")
		}
	})

	t.Run("CreateExistingFile", func(t *testing.T) {
		p := New("testfile.txt")
		defer p.Remove()

		// Create the file first
		f, err := p.Create()
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		f.Close()

		// Try to create the file again
		_, err = p.Create()
		if err == nil {
			t.Errorf("expected error, got nil")
		}
		if !strings.Contains(err.Error(), "already exists") {
			t.Errorf("expected 'already exists' error, got %v", err)
		}
	})

	t.Run("CreateInNonExistentDirectory", func(t *testing.T) {
		p := New("nonexistentdir", "testfile.txt")
		defer p.Dir().Remove()

		f, err := p.Create()
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		f.Close()

		if !p.IsExist() {
			t.Errorf("expected file to be created")
		}
		if !p.Dir().IsExist() {
			t.Errorf("expected parent directory to be created")
		}
	})
}

func TestUsage(t *testing.T) {
	// Test Usage on an existing directory
	t.Run("ExistingDirectory", func(t *testing.T) {
		p := New(".")
		usage, err := p.Usage()
		if err != nil {
			t.Fatalf("Usage: %v", err)
		}
		if usage.Total == 0 {
			t.Errorf("expected non-zero total usage")
		}
		if usage.Free == 0 {
			t.Errorf("expected non-zero free usage")
		}
		if usage.Used == 0 {
			t.Errorf("expected non-zero used usage")
		}
		if usage.UsedPercent == 0 {
			t.Errorf("expected non-zero used percent")
		}
	})

	// Test Usage on a non-existent path
	t.Run("NonExistentPath", func(t *testing.T) {
		p := New("nonexistentpath")
		_, err := p.Usage()
		if err == nil {
			t.Errorf("expected error, got nil")
		}
	})
}

func TestMergeMove_SourceDoesNotExist(t *testing.T) {
	src := New("nonexistent.txt")
	dst := New("dst.txt")
	err := src.MergeMove(dst)
	if err == nil {
		t.Fatal("expected error for non-existent source, got nil")
	}
}

func TestMergeMove_MoveFileToNonExistentDst(t *testing.T) {
	// Create a temporary file as source
	tempDir := t.TempDir()
	srcPath := New(filepath.Join(tempDir, "src.txt"))
	dstPath := New(filepath.Join(tempDir, "dst.txt"))

	// Write some content to the source file
	if err := srcPath.WriteFile([]byte("merge move test")); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	// Ensure destination does not exist
	os.Remove(dstPath.String())

	// Call MergeMove, should perform a rename
	if err := srcPath.MergeMove(dstPath); err != nil {
		t.Fatalf("MergeMove: %v", err)
	}

	// Source should no longer exist and destination file should now exist
	if srcPath.Exists() {
		t.Errorf("expected source file to be moved (non-existent)")
	}
	if !dstPath.Exists() {
		t.Errorf("expected destination file to exist")
	}
}

func TestMergeMove_MoveFileToExistingDirectory(t *testing.T) {
	// Create a temporary file as source and a directory as destination
	tempDir := t.TempDir()
	srcPath := New(filepath.Join(tempDir, "src.txt"))
	dstDir := New(filepath.Join(tempDir, "destDir"))

	// Write content to the source file
	if err := srcPath.WriteFile([]byte("file to dir")); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	// Create the destination directory
	if err := dstDir.MkdirIfNotExist(); err != nil {
		t.Fatalf("MkdirIfNotExist: %v", err)
	}

	// Call MergeMove; it should move src file inside dst directory
	if err := srcPath.MergeMove(dstDir); err != nil {
		t.Fatalf("MergeMove: %v", err)
	}

	// The moved file should now be at dstDir joined with base name of srcPath.
	movedFile := dstDir.Join(srcPath.Base())
	if srcPath.Exists() {
		t.Errorf("expected source file to be moved")
	}
	if !movedFile.Exists() {
		t.Errorf("expected moved file (%s) to exist", movedFile.String())
	}
}

func TestMergeMove_MoveFileToExistingFile(t *testing.T) {
	tempDir := t.TempDir()
	// Create a source and destination file paths
	srcPath := New(filepath.Join(tempDir, "src.txt"))
	dstPath := New(filepath.Join(tempDir, "dst.txt"))

	// Write different contents to source and destination
	srcContent := []byte("source content")
	dstContent := []byte("old destination")

	if err := srcPath.WriteFile(srcContent); err != nil {
		t.Fatalf("WriteFile src: %v", err)
	}
	if err := dstPath.WriteFile(dstContent); err != nil {
		t.Fatalf("WriteFile dst: %v", err)
	}

	// Call MergeMove: it should delete the destination and rename the source to dstPath.
	if err := srcPath.MergeMove(dstPath); err != nil {
		t.Fatalf("MergeMove: %v", err)
	}

	// Source should not exist, and destination should have source content.
	if srcPath.Exists() {
		t.Errorf("expected source file to be moved")
	}
	if !dstPath.Exists() {
		t.Errorf("expected destination file to exist")
	}
	result, err := dstPath.ReadFile()
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if !bytes.Equal(result, srcContent) {
		t.Errorf("expected destination file content %q, got %q", srcContent, result)
	}
}

func TestMergeMove_MergeMoveDirectory(t *testing.T) {
	tempDir := t.TempDir()
	// Create source directory with multiple files
	srcDir := New(filepath.Join(tempDir, "srcDir"))
	if err := srcDir.MkdirIfNotExist(); err != nil {
		t.Fatalf("MkdirIfNotExist srcDir: %v", err)
	}

	// Create a couple of files inside source directory
	file1 := srcDir.Join("file1.txt")
	file2 := srcDir.Join("file2.txt")
	if err := file1.WriteFile([]byte("content1")); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if err := file2.WriteFile([]byte("content2")); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	// Create destination directory where the merge will occur; it already exists
	dstDir := New(filepath.Join(tempDir, "dstDir"))
	if err := dstDir.MkdirIfNotExist(); err != nil {
		t.Fatalf("MkdirIfNotExist dstDir: %v", err)
	}

	// MergeMove srcDir to dstDir; expect the files to be moved into dstDir
	if err := srcDir.MergeMove(dstDir); err != nil {
		t.Fatalf("MergeMove: %v", err)
	}

	// Source directory should be deleted.
	if srcDir.Exists() {
		t.Errorf("expected source directory to be deleted")
	}

	// Files should now exist in dstDir.
	movedFile1 := dstDir.Join("file1.txt")
	movedFile2 := dstDir.Join("file2.txt")
	if !movedFile1.Exists() {
		t.Errorf("expected file1.txt to exist in destination")
	}
	if !movedFile2.Exists() {
		t.Errorf("expected file2.txt to exist in destination")
	}

	// Verify contents
	content1, _ := movedFile1.ReadFile()
	if string(content1) != "content1" {
		t.Errorf("expected content1, got %s", content1)
	}
	content2, _ := movedFile2.ReadFile()
	if string(content2) != "content2" {
		t.Errorf("expected content2, got %s", content2)
	}
}

func TestMergeMove_DirectoryToNonDirectory(t *testing.T) {
	// Create source directory with one file
	tempDir := t.TempDir()
	srcDir := New(filepath.Join(tempDir, "srcDir"))
	if err := srcDir.MkdirIfNotExist(); err != nil {
		t.Fatalf("MkdirIfNotExist: %v", err)
	}
	srcFile := srcDir.Join("file.txt")
	if err := srcFile.WriteFile([]byte("content")); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	// Create a destination regular file
	dstFile := New(filepath.Join(tempDir, "dstFile.txt"))
	if err := dstFile.WriteFile([]byte("dst content")); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	// Attempting to merge move a directory into a non-directory should error.
	err := srcDir.MergeMove(dstFile)
	if err == nil {
		t.Fatal("expected error when merging directory to non-directory, got nil")
	}
}

func TestReadJSON(t *testing.T) {
	t.Run("ReadValidJSONObject", func(t *testing.T) {
		p := New("testfile.json")
		defer p.Remove()

		jsonData := map[string]any{
			"name": "test",
			"age":  30,
		}
		if err := p.WriteJSON(jsonData); err != nil {
			t.Fatalf("WriteJSON: %v", err)
		}

		result, err := p.ReadJSON()
		if err != nil {
			t.Fatalf("ReadJSON: %v", err)
		}

		resultMap, ok := result.(map[string]any)
		if !ok {
			t.Fatalf("expected map[string]any, got %T", result)
		}

		if resultMap["name"] != "test" {
			t.Errorf("expected name=test, got %v", resultMap["name"])
		}
		if resultMap["age"].(float64) != 30 {
			t.Errorf("expected age=30, got %v", resultMap["age"])
		}
	})

	t.Run("ReadValidJSONArray", func(t *testing.T) {
		p := New("testfile.json")
		defer p.Remove()

		jsonData := []any{"item1", "item2", "item3"}
		if err := p.WriteJSON(jsonData); err != nil {
			t.Fatalf("WriteJSON: %v", err)
		}

		result, err := p.ReadJSON()
		if err != nil {
			t.Fatalf("ReadJSON: %v", err)
		}

		resultArray, ok := result.([]any)
		if !ok {
			t.Fatalf("expected []any, got %T", result)
		}

		if len(resultArray) != 3 {
			t.Errorf("expected 3 items, got %d", len(resultArray))
		}
	})

	t.Run("ReadInvalidJSON", func(t *testing.T) {
		p := New("testfile.json")
		defer p.Remove()

		if err := p.WriteFile([]byte("{invalid json}")); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}

		_, err := p.ReadJSON()
		if err == nil {
			t.Errorf("expected error for invalid JSON, got nil")
		}
	})

	t.Run("ReadNonExistentFile", func(t *testing.T) {
		p := New("nonexistent.json")

		_, err := p.ReadJSON()
		if err == nil {
			t.Errorf("expected error for non-existent file, got nil")
		}
	})

	t.Run("ReadEmptyJSON", func(t *testing.T) {
		p := New("testfile.json")
		defer p.Remove()

		if err := p.WriteFile([]byte("")); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}

		_, err := p.ReadJSON()
		if err == nil {
			t.Errorf("expected error for empty JSON, got nil")
		}
	})
}

func TestWriteJSON(t *testing.T) {
	t.Run("WriteJSONObject", func(t *testing.T) {
		p := New("testfile.json")
		defer p.Remove()

		jsonData := map[string]any{
			"name": "test",
			"age":  30,
		}

		if err := p.WriteJSON(jsonData); err != nil {
			t.Fatalf("WriteJSON: %v", err)
		}

		if !p.IsExist() {
			t.Errorf("expected file to exist")
		}

		content, err := p.ReadFile()
		if err != nil {
			t.Fatalf("ReadFile: %v", err)
		}

		if !strings.Contains(string(content), "name") {
			t.Errorf("expected JSON to contain 'name'")
		}
	})

	t.Run("WriteJSONToNonExistentDirectory", func(t *testing.T) {
		p := New("nonexistentdir", "testfile.json")
		defer p.Dir().Remove()

		jsonData := map[string]string{"key": "value"}
		if err := p.WriteJSON(jsonData); err != nil {
			t.Fatalf("WriteJSON: %v", err)
		}

		if !p.IsExist() {
			t.Errorf("expected file to exist")
		}
	})
}

func TestReadFrom(t *testing.T) {
	t.Run("ReadFromReader", func(t *testing.T) {
		p := New("testfile.txt")
		defer p.Remove()

		content := "test content from reader"
		reader := strings.NewReader(content)

		n, err := p.ReadFrom(reader)
		if err != nil {
			t.Fatalf("ReadFrom: %v", err)
		}

		if n != int64(len(content)) {
			t.Errorf("expected %d bytes written, got %d", len(content), n)
		}

		readContent, err := p.ReadFile()
		if err != nil {
			t.Fatalf("ReadFile: %v", err)
		}

		if string(readContent) != content {
			t.Errorf("expected %s, got %s", content, readContent)
		}
	})
}

func TestReadFromPath(t *testing.T) {
	t.Run("ReadFromExistingFile", func(t *testing.T) {
		src := New("srcfile.txt")
		dst := New("dstfile.txt")
		defer src.Remove()
		defer dst.Remove()

		if err := src.WriteFile(testContent); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}

		n, err := dst.ReadFromPath(src)
		if err != nil {
			t.Fatalf("ReadFromPath: %v", err)
		}

		if n != int64(len(testContent)) {
			t.Errorf("expected %d bytes, got %d", len(testContent), n)
		}

		dstContent, err := dst.ReadFile()
		if err != nil {
			t.Fatalf("ReadFile: %v", err)
		}

		if !bytes.Equal(dstContent, testContent) {
			t.Errorf("expected %s, got %s", testContent, dstContent)
		}
	})
}

func TestWriteTo(t *testing.T) {
	t.Run("WriteToWriter", func(t *testing.T) {
		p := New("testfile.txt")
		defer p.Remove()

		if err := p.WriteFile(testContent); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}

		var buf strings.Builder
		n, err := p.WriteTo(&buf)
		if err != nil {
			t.Fatalf("WriteTo: %v", err)
		}

		if n != int64(len(testContent)) {
			t.Errorf("expected %d bytes, got %d", len(testContent), n)
		}

		if buf.String() != string(testContent) {
			t.Errorf("expected %s, got %s", testContent, buf.String())
		}
	})
}

func TestWriteToPath(t *testing.T) {
	t.Run("WriteToNewFile", func(t *testing.T) {
		src := New("srcfile.txt")
		dst := New("dstfile.txt")
		defer src.Remove()
		defer dst.Remove()

		if err := src.WriteFile(testContent); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}

		if err := src.WriteToPath(dst); err != nil {
			t.Fatalf("WriteToPath: %v", err)
		}

		dstContent, err := dst.ReadFile()
		if err != nil {
			t.Fatalf("ReadFile: %v", err)
		}

		if !bytes.Equal(dstContent, testContent) {
			t.Errorf("expected %s, got %s", testContent, dstContent)
		}
	})
}

func TestTruncate(t *testing.T) {
	t.Run("TruncateFile", func(t *testing.T) {
		p := New("testfile.txt")
		defer p.Remove()

		if err := p.WriteFile(testContent); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}

		if err := p.Truncate(); err != nil {
			t.Fatalf("Truncate: %v", err)
		}

		size, err := p.Size()
		if err != nil {
			t.Fatalf("Size: %v", err)
		}

		if size != 0 {
			t.Errorf("expected size 0, got %d", size)
		}
	})

	t.Run("TruncateDirectory", func(t *testing.T) {
		dir := New("testdir")
		defer dir.Remove()

		if err := dir.MkdirIfNotExist(); err != nil {
			t.Fatalf("MkdirIfNotExist: %v", err)
		}

		file := dir.Join("file.txt")
		if err := file.WriteFile(testContent); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}

		if err := dir.Truncate(); err != nil {
			t.Fatalf("Truncate: %v", err)
		}

		if !dir.IsEmpty() {
			t.Errorf("expected directory to be empty")
		}
	})
}

func TestIsEmpty(t *testing.T) {
	t.Run("EmptyFile", func(t *testing.T) {
		p := New("testfile.txt")
		defer p.Remove()

		if err := p.WriteFile([]byte("")); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}

		if !p.IsEmpty() {
			t.Errorf("expected file to be empty")
		}
	})

	t.Run("NonEmptyFile", func(t *testing.T) {
		p := New("testfile.txt")
		defer p.Remove()

		if err := p.WriteFile(testContent); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}

		if p.IsEmpty() {
			t.Errorf("expected file to be non-empty")
		}
	})

	t.Run("EmptyDirectory", func(t *testing.T) {
		dir := New("testdir")
		defer dir.Remove()

		if err := dir.MkdirIfNotExist(); err != nil {
			t.Fatalf("MkdirIfNotExist: %v", err)
		}

		if !dir.IsEmpty() {
			t.Errorf("expected directory to be empty")
		}
	})

	t.Run("NonEmptyDirectory", func(t *testing.T) {
		dir := New("testdir")
		defer dir.Remove()

		if err := dir.MkdirIfNotExist(); err != nil {
			t.Fatalf("MkdirIfNotExist: %v", err)
		}

		file := dir.Join("file.txt")
		if err := file.WriteFile(testContent); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}

		if dir.IsEmpty() {
			t.Errorf("expected directory to be non-empty")
		}
	})

	t.Run("NonExistentPath", func(t *testing.T) {
		p := New("nonexistent.txt")
		if !p.IsEmpty() {
			t.Errorf("expected non-existent path to be considered empty")
		}
	})
}

func TestTempFile(t *testing.T) {
	f, err := TempFile("testpattern-*.txt")
	if err != nil {
		t.Fatalf("TempFile: %v", err)
	}
	defer os.Remove(f.Name())
	defer f.Close()

	if !New(f.Name()).IsExist() {
		t.Errorf("expected temporary file to exist")
	}
}

func TestTempDir(t *testing.T) {
	p, err := TempDir("subdir-*", "nested")
	if err != nil {
		t.Fatalf("failed to create temp directory: %v", err)
	}
	defer p.Dir().Remove()

	if !p.Contains("subdir-") {
		t.Errorf("expected path to contain 'subdir-'")
	}
	if !p.Contains("nested") {
		t.Errorf("expected path to contain 'nested'")
	}
}

func TestTotalSize(t *testing.T) {
	// Test regular file
	t.Run("RegularFile", func(t *testing.T) {
		p := New("testfile_totalsize.txt")
		content := []byte("test content for size")
		if err := p.WriteFile(content); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}
		defer p.Remove()

		size, err := p.TotalSize()
		if err != nil {
			t.Fatalf("TotalSize() error: %v", err)
		}

		expected := int64(len(content))
		if size != expected {
			t.Errorf("expected %d, got %d", expected, size)
		}
	})

	// Test directory with files
	t.Run("DirectoryWithFiles", func(t *testing.T) {
		dir := New("testdir_totalsize")
		if err := dir.MkdirIfNotExist(); err != nil {
			t.Fatalf("MkdirIfNotExist: %v", err)
		}
		defer dir.Remove()

		// Create files in directory
		file1 := dir.Join("file1.txt")
		content1 := []byte("content1")
		if err := file1.WriteFile(content1); err != nil {
			t.Fatalf("WriteFile file1: %v", err)
		}

		file2 := dir.Join("file2.txt")
		content2 := []byte("content2 is longer")
		if err := file2.WriteFile(content2); err != nil {
			t.Fatalf("WriteFile file2: %v", err)
		}

		totalSize, err := dir.TotalSize()
		if err != nil {
			t.Fatalf("TotalSize() error: %v", err)
		}

		// Total should be dir size + file1 size + file2 size
		dirInfo, _ := dir.Stat()
		expectedMin := dirInfo.Size() + int64(len(content1)) + int64(len(content2))
		if totalSize < expectedMin {
			t.Errorf("expected at least %d, got %d", expectedMin, totalSize)
		}
	})

	// Test nested directory structure
	t.Run("NestedDirectories", func(t *testing.T) {
		dir := New("testdir_nested_totalsize")
		if err := dir.MkdirIfNotExist(); err != nil {
			t.Fatalf("MkdirIfNotExist: %v", err)
		}
		defer dir.Remove()

		// Create nested structure
		subdir := dir.Join("subdir")
		if err := subdir.MkdirIfNotExist(); err != nil {
			t.Fatalf("MkdirIfNotExist subdir: %v", err)
		}

		file1 := dir.Join("top.txt")
		content1 := []byte("top level")
		if err := file1.WriteFile(content1); err != nil {
			t.Fatalf("WriteFile top: %v", err)
		}

		file2 := subdir.Join("nested.txt")
		content2 := []byte("nested content")
		if err := file2.WriteFile(content2); err != nil {
			t.Fatalf("WriteFile nested: %v", err)
		}

		totalSize, err := dir.TotalSize()
		if err != nil {
			t.Fatalf("TotalSize() error: %v", err)
		}

		// Total should include both directories and both files
		dirInfo, _ := dir.Stat()
		subdirInfo, _ := subdir.Stat()
		expectedMin := dirInfo.Size() + subdirInfo.Size() + int64(len(content1)) + int64(len(content2))
		if totalSize < expectedMin {
			t.Errorf("expected at least %d, got %d", expectedMin, totalSize)
		}
	})
}

func TestTotalSizeX(t *testing.T) {
	dir := New("testdir_totalsizex")
	if err := dir.MkdirIfNotExist(); err != nil {
		t.Fatalf("MkdirIfNotExist: %v", err)
	}
	defer dir.Remove()

	file := dir.Join("test.txt")
	content := []byte("test content")
	if err := file.WriteFile(content); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	totalSize := dir.TotalSizeX()
	if totalSize == 0 {
		t.Error("expected non-zero total size")
	}

	// Should be at least the size of the file
	if totalSize < int64(len(content)) {
		t.Errorf("expected at least %d, got %d", int64(len(content)), totalSize)
	}
}

func TestParseFileSystemType(t *testing.T) {
	cases := []struct {
		input string
		want  FileSystemType
	}{
		{"fat", FAT},
		{"VFAT", FAT},
		{"fat12", FAT},
		{"fat16", FAT},
		{"fat32", FAT},
		{"msdos", FAT},
		{"msdosfs", FAT},
		{"exfat", ExFAT},
		{"exFAT", ExFAT},
		{"fuse.exfat", ExFAT},
		{"ntfs", NTFS},
		{"NTFS", NTFS},
		{"ntfs3", NTFS},
		{"ntfs-3g", NTFS},
		{"fuse.ntfs-3g", NTFS},
		{"fuseblk.ntfs-3g", NTFS},
		{"fuseblk.ntfs", NTFS},
		{"fuseblk.exfat", ExFAT},
		{"hfs", HFS},
		{"hfs+", HFS},
		{"hfsplus", HFS},
		{"apfs", APFS},
		{"APFS", APFS},
		{"ext2", LinuxExtended},
		{"ext3", LinuxExtended},
		{"ext4", LinuxExtended},
		{"btrfs", BTRFS},
		{"tmpfs", ""},
		{"", ""},
	}
	for _, tc := range cases {
		if got := parseFileSystemType(tc.input); got != tc.want {
			t.Errorf("parseFileSystemType(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}

func TestFileSystem(t *testing.T) {
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "probe.txt")
	if err := os.WriteFile(tmpFile, []byte("x"), 0o644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	t.Run("existing directory", func(t *testing.T) {
		got, err := FileSystem(tmpDir)
		if err != nil {
			t.Fatalf("FileSystem(%q): %v", tmpDir, err)
		}
		if runtime.GOOS == "darwin" && got != APFS && got != HFS {
			t.Errorf("expected apfs or hfs on darwin, got %q", got)
		}
		methodGot, err := New(tmpDir).FileSystem()
		if err != nil {
			t.Fatalf("Path.FileSystem(): %v", err)
		}
		if methodGot != got {
			t.Errorf("Path.FileSystem() = %q, FileSystem() = %q", methodGot, got)
		}
	})

	t.Run("existing file", func(t *testing.T) {
		got, err := FileSystem(tmpFile)
		if err != nil {
			t.Fatalf("FileSystem(%q): %v", tmpFile, err)
		}
		dirGot, err := FileSystem(tmpDir)
		if err != nil {
			t.Fatalf("FileSystem(%q): %v", tmpDir, err)
		}
		if got != dirGot {
			t.Errorf("file fs %q != dir fs %q", got, dirGot)
		}
	})

	t.Run("non-existent path", func(t *testing.T) {
		if _, err := FileSystem(filepath.Join(tmpDir, "does-not-exist")); err == nil {
			t.Error("expected error for non-existent path, got nil")
		}
	})

	t.Run("empty path", func(t *testing.T) {
		if _, err := FileSystem(""); err == nil {
			t.Error("expected error for empty path, got nil")
		}
	})
}

func TestCopySelfPreservesSource(t *testing.T) {
	tmpDir := New(t.TempDir())
	src := tmpDir.Join("self.txt")
	want := []byte("important data")
	if err := src.WriteFile(want); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	if err := src.Copy(src); err != nil {
		t.Fatalf("self-copy file: %v", err)
	}
	if err := src.Copy(tmpDir); err != nil {
		t.Fatalf("self-copy into parent dir: %v", err)
	}

	got, err := src.ReadFile()
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("self-copy modified file: got %q, want %q", got, want)
	}
}

func TestTotalSizeSymlinkCycle(t *testing.T) {
	tmpDir := New(t.TempDir())
	sub := tmpDir.Join("sub")
	if err := sub.MkdirIfNotExist(); err != nil {
		t.Fatalf("MkdirIfNotExist: %v", err)
	}
	f := sub.Join("a.txt")
	if err := f.WriteFile([]byte("12345")); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	cycle := sub.Join("loop")
	if err := os.Symlink(string(tmpDir), string(cycle)); err != nil {
		t.Skipf("symlink not supported: %v", err)
	}

	size, err := tmpDir.TotalSize()
	if err != nil {
		t.Fatalf("TotalSize: %v", err)
	}
	if size < 5 {
		t.Errorf("expected TotalSize >= 5, got %d", size)
	}
}

func TestTempFilePermissions(t *testing.T) {
	f, err := TempFile("perm-*.txt")
	if err != nil {
		t.Fatalf("TempFile: %v", err)
	}
	defer os.Remove(f.Name())
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		t.Fatalf("Stat: %v", err)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Errorf("expected 0600 permissions, got %o", info.Mode().Perm())
	}
}

func TestTempSecurityAndDefaults(t *testing.T) {
	t.Run("empty args produce unique child of TempDir", func(t *testing.T) {
		f, err := TempFile[string]()
		if err != nil {
			t.Fatalf("TempFile(): %v", err)
		}
		name := Path(f.Name())
		f.Close()
		defer name.Remove()

		if !name.IsChildOf(os.TempDir()) {
			t.Errorf("expected %q inside %q", name, os.TempDir())
		}

		d, err := TempDir[string]()
		if err != nil {
			t.Fatalf("TempDir(): %v", err)
		}
		defer d.Remove()

		if !d.IsChildOf(os.TempDir()) {
			t.Errorf("expected %q inside %q", d, os.TempDir())
		}
		if runtime.GOOS != "windows" {
			info, err := d.Stat()
			if err != nil {
				t.Fatalf("Stat: %v", err)
			}
			if info.Mode().Perm() != 0o700 {
				t.Errorf("expected 0700 dir permissions, got %o", info.Mode().Perm())
			}
		}
	})

	t.Run("traversal segments sanitized", func(t *testing.T) {
		p := Temp("..", "a/b", "c\\d")
		if !p.IsChildOf(os.TempDir()) {
			t.Errorf("expected %q to remain inside %q", p, os.TempDir())
		}
	})

	t.Run("TempDir fails on fixed collision", func(t *testing.T) {
		name := "fixed-collision-" + applyMask("*")
		p, err := TempDir(name)
		if err != nil {
			t.Fatalf("first TempDir: %v", err)
		}
		defer p.Remove()

		if _, err := TempDir(name); err == nil {
			t.Error("expected error on existing fixed TempDir")
		}
	})
}

func TestOpenDoesNotCreateParentDirs(t *testing.T) {
	tmp := New(t.TempDir())
	parent := tmp.Join("nonexistent_parent")
	missing := parent.Join("file.txt")

	if _, err := missing.Open(); err == nil {
		t.Fatal("expected Open on missing file to fail")
	}
	if parent.Exists() {
		t.Error("Open created missing parent directory")
	}

	if _, err := missing.OpenFile(os.O_RDONLY, 0); err == nil {
		t.Fatal("expected OpenFile(O_RDONLY) on missing file to fail")
	}
	if parent.Exists() {
		t.Error("OpenFile(O_RDONLY) created missing parent directory")
	}
}

func TestCreateAtomicAndBrokenSymlink(t *testing.T) {
	t.Run("rejects broken symlink without creating target", func(t *testing.T) {
		tmp := New(t.TempDir())
		target := tmp.Join("dangling_target.txt")
		link := tmp.Join("dangling_link.txt")
		if err := os.Symlink(target.String(), link.String()); err != nil {
			t.Skipf("symlinks not supported: %v", err)
		}

		if _, err := link.Create(); err == nil {
			t.Fatal("expected Create on broken symlink to fail")
		}
		if target.Exists() {
			t.Error("Create created the target of a broken symlink")
		}
	})

	t.Run("concurrent exclusive create allows only one winner", func(t *testing.T) {
		tmp := New(t.TempDir())
		p := tmp.Join("race.txt")
		const workers = 8
		var wg sync.WaitGroup
		errs := make(chan error, workers)

		for range workers {
			wg.Add(1)
			go func() {
				defer wg.Done()
				f, err := p.Create()
				if err == nil {
					f.Close()
				}
				errs <- err
			}()
		}
		wg.Wait()
		close(errs)

		successes := 0
		for err := range errs {
			if err == nil {
				successes++
			}
		}
		if successes != 1 {
			t.Errorf("expected exactly 1 Create winner, got %d", successes)
		}
	})
}

func TestTruncatePreservesDirAndSymlink(t *testing.T) {
	tmp := New(t.TempDir())
	dir := tmp.Join("dir")
	if err := os.Mkdir(dir.String(), 0o700); err != nil {
		t.Fatalf("Mkdir: %v", err)
	}
	if err := dir.Join("child.txt").WriteFile([]byte("abc")); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	beforeInfo, err := dir.Stat()
	if err != nil {
		t.Fatalf("Stat: %v", err)
	}

	if err := dir.Truncate(); err != nil {
		t.Fatalf("Truncate: %v", err)
	}
	afterInfo, err := dir.Stat()
	if err != nil {
		t.Fatalf("Stat after: %v", err)
	}
	if !os.SameFile(beforeInfo, afterInfo) {
		t.Error("Truncate replaced directory inode instead of clearing in place")
	}
	if runtime.GOOS != "windows" && afterInfo.Mode().Perm() != 0o700 {
		t.Errorf("expected 0700 perms preserved, got %o", afterInfo.Mode().Perm())
	}
	if !dir.IsEmpty() {
		t.Error("expected directory to be empty after Truncate")
	}

	// Symlink to directory should remain a symlink and empty target contents.
	targetDir := tmp.Join("target_dir")
	if err := targetDir.MkdirIfNotExist(); err != nil {
		t.Fatalf("MkdirIfNotExist: %v", err)
	}
	if err := targetDir.Join("x.txt").WriteFile([]byte("x")); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	sym := tmp.Join("sym_dir")
	if err := os.Symlink(targetDir.String(), sym.String()); err != nil {
		t.Skipf("symlinks not supported: %v", err)
	}
	if err := sym.Truncate(); err != nil {
		t.Fatalf("sym.Truncate: %v", err)
	}
	if !sym.IsSymlink() {
		t.Error("expected symlink to remain a symlink after Truncate")
	}
	if !targetDir.IsEmpty() {
		t.Error("expected symlink target directory to be empty")
	}
}

func TestCopyRegressions(t *testing.T) {
	t.Run("rejects copying directory into own subdirectory", func(t *testing.T) {
		tmp := New(t.TempDir())
		src := tmp.Join("src")
		if err := src.Join("a.txt").WriteFile([]byte("a")); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}
		if err := src.Copy(src.Join("sub")); err == nil {
			t.Error("expected error copying directory into its own subdirectory")
		}
	})

	t.Run("overwrites existing files in directory copy and preserves permissions", func(t *testing.T) {
		tmp := New(t.TempDir())
		src := tmp.Join("src")
		dst := tmp.Join("dst")
		srcFile := src.Join("script.sh")
		if err := srcFile.WriteFile([]byte("new")); err != nil {
			t.Fatalf("WriteFile src: %v", err)
		}
		if err := os.Chmod(srcFile.String(), 0o755); err != nil {
			t.Fatalf("Chmod: %v", err)
		}
		dstFile := dst.Join("script.sh")
		if err := dstFile.WriteFile([]byte("old")); err != nil {
			t.Fatalf("WriteFile dst: %v", err)
		}

		if err := src.Copy(dst); err != nil {
			t.Fatalf("Copy: %v", err)
		}
		got, err := dstFile.ReadFile()
		if err != nil {
			t.Fatalf("ReadFile: %v", err)
		}
		if string(got) != "new" {
			t.Errorf("expected overwritten content 'new', got %q", got)
		}
		if runtime.GOOS != "windows" {
			info, err := dstFile.Stat()
			if err != nil {
				t.Fatalf("Stat: %v", err)
			}
			if info.Mode().Perm() != 0o755 {
				t.Errorf("expected 0755 permissions, got %o", info.Mode().Perm())
			}
		}
	})
}

func TestMergeMoveRegressions(t *testing.T) {
	t.Run("self-move file is a no-op", func(t *testing.T) {
		tmp := New(t.TempDir())
		f := tmp.Join("f.txt")
		if err := f.WriteFile([]byte("keep")); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}
		if err := f.MergeMove(f); err != nil {
			t.Fatalf("MergeMove self: %v", err)
		}
		if err := f.MergeMove(tmp); err != nil {
			t.Fatalf("MergeMove into own parent: %v", err)
		}
		got, err := f.ReadFile()
		if err != nil || string(got) != "keep" {
			t.Fatalf("self MergeMove corrupted file: got %q, err=%v", got, err)
		}
	})

	t.Run("self-move directory is a no-op", func(t *testing.T) {
		tmp := New(t.TempDir())
		d := tmp.Join("d")
		f := d.Join("f.txt")
		if err := f.WriteFile([]byte("keep")); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}
		if err := d.MergeMove(d); err != nil {
			t.Fatalf("MergeMove dir self: %v", err)
		}
		alias := d.Join("..", "d")
		if err := d.MergeMove(alias); err != nil {
			t.Fatalf("MergeMove dir alias: %v", err)
		}
		got, err := f.ReadFile()
		if err != nil || string(got) != "keep" {
			t.Fatalf("self MergeMove corrupted dir: got %q, err=%v", got, err)
		}
	})

	t.Run("dir into own subdir fails without partial move", func(t *testing.T) {
		tmp := New(t.TempDir())
		d := tmp.Join("d")
		sibling := d.Join("a.txt")
		sub := d.Join("sub")
		if err := sibling.WriteFile([]byte("a")); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}
		if err := sub.MkdirIfNotExist(); err != nil {
			t.Fatalf("MkdirIfNotExist: %v", err)
		}
		if err := d.MergeMove(sub); err == nil {
			t.Fatal("expected error moving directory into its own subdirectory")
		}
		if !sibling.Exists() {
			t.Error("sibling file was moved despite invalid target")
		}
	})

	t.Run("dir with broken symlink merges cleanly", func(t *testing.T) {
		tmp := New(t.TempDir())
		src := tmp.Join("src")
		dst := tmp.Join("dst")
		if err := src.MkdirIfNotExist(); err != nil {
			t.Fatalf("MkdirIfNotExist: %v", err)
		}
		if err := dst.MkdirIfNotExist(); err != nil {
			t.Fatalf("MkdirIfNotExist: %v", err)
		}
		link := src.Join("broken")
		if err := os.Symlink("does-not-exist", link.String()); err != nil {
			t.Skipf("symlinks not supported: %v", err)
		}
		if err := src.MergeMove(dst); err != nil {
			t.Fatalf("MergeMove: %v", err)
		}
		if !dst.Join("broken").IsSymlink() {
			t.Error("expected broken symlink to be moved into dst")
		}
	})

	t.Run("symlink to directory moves as symlink", func(t *testing.T) {
		tmp := New(t.TempDir())
		target := tmp.Join("target")
		if err := target.Join("keep.txt").WriteFile([]byte("stay")); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}
		sym := tmp.Join("sym")
		if err := os.Symlink(target.String(), sym.String()); err != nil {
			t.Skipf("symlinks not supported: %v", err)
		}
		dst := tmp.Join("dst")
		if err := dst.MkdirIfNotExist(); err != nil {
			t.Fatalf("MkdirIfNotExist: %v", err)
		}
		if err := sym.MergeMove(dst); err != nil {
			t.Fatalf("MergeMove: %v", err)
		}
		if !dst.Join("sym").IsSymlink() {
			t.Error("expected moved entry to remain a symlink")
		}
		if !target.Join("keep.txt").Exists() {
			t.Error("target directory contents should not have been moved")
		}
	})
}

func TestMoveBrokenSymlink(t *testing.T) {
	tmp := New(t.TempDir())
	src := tmp.Join("broken")
	dst := tmp.Join("moved_broken")
	if err := os.Symlink("missing-target", src.String()); err != nil {
		t.Skipf("symlinks not supported: %v", err)
	}
	if err := src.Move(dst); err != nil {
		t.Fatalf("Move broken symlink: %v", err)
	}
	if src.IsSymlink() {
		t.Error("source symlink should no longer exist")
	}
	if !dst.IsSymlink() {
		t.Error("destination symlink should exist")
	}
}

func TestWriteToPathNoOrphanOnError(t *testing.T) {
	tmp := New(t.TempDir())
	missing := tmp.Join("missing.txt")
	target := tmp.Join("out.txt")

	if err := missing.WriteToPath(target); err == nil {
		t.Fatal("expected error for missing source")
	}
	if target.Exists() {
		t.Error("WriteToPath left orphan target file when source was missing")
	}

	dir := tmp.Join("srcdir")
	if err := dir.MkdirIfNotExist(); err != nil {
		t.Fatalf("MkdirIfNotExist: %v", err)
	}
	if err := dir.WriteToPath(target); err == nil {
		t.Fatal("expected error when source is a directory")
	}
	if target.Exists() {
		t.Error("WriteToPath left orphan target file when source was a directory")
	}
}

func TestReadDirPropagatesNotExist(t *testing.T) {
	missing := New(t.TempDir(), "does-not-exist")
	_, err := missing.ReadDir()
	if err == nil {
		t.Fatal("expected error")
	}
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("expected fs.ErrNotExist, got %v", err)
	}
}
