//go:build darwin || linux

package ppath

import (
	"archive/zip"
	"syscall"
	"testing"
)

func TestWriteZipArchiveSkipsFIFO(t *testing.T) {
	tmp := New(t.TempDir())
	srcDir := tmp.Join("src")
	if err := srcDir.MkdirIfNotExist(); err != nil {
		t.Fatalf("MkdirIfNotExist: %v", err)
	}
	if err := srcDir.Join("ok.txt").WriteFile([]byte("ok")); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	fifo := srcDir.Join("pipe")
	if err := syscall.Mkfifo(fifo.String(), 0o600); err != nil {
		t.Skipf("mkfifo not supported: %v", err)
	}

	zipDst := tmp.Join("out.zip")
	if err := srcDir.WriteZipArchive(zipDst); err != nil {
		t.Fatalf("WriteZipArchive: %v", err)
	}

	r, err := zip.OpenReader(zipDst.String())
	if err != nil {
		t.Fatalf("zip.OpenReader: %v", err)
	}
	defer r.Close()

	if len(r.File) != 1 || r.File[0].Name != "ok.txt" {
		t.Fatalf("expected only [ok.txt], got %d entries", len(r.File))
	}

	if err := fifo.WriteZipArchive(tmp.Join("fifo.zip")); err == nil {
		t.Error("expected error when archiving top-level FIFO")
	}
}
