package ppath

import (
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"testing"
)

func TestSHA256String(t *testing.T) {
	p := New("testfile.txt")
	defer p.Remove()

	// Write test content to the file
	if err := p.WriteFile(testContent); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	// Calculate the expected SHA256 hash
	expectedHash := sha256.Sum256(testContent)
	expectedHashStr := hex.EncodeToString(expectedHash[:])

	// Get the SHA256 hash from the method
	hashStr, err := p.SHA256String()
	if err != nil {
		t.Fatalf("SHA256String: %v", err)
	}

	if hashStr != expectedHashStr {
		t.Errorf("expected %s, got %s", expectedHashStr, hashStr)
	}
}

func TestSHA1String(t *testing.T) {
	p := New("testfile.txt")
	defer p.Remove()

	// Write test content to the file
	if err := p.WriteFile(testContent); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	// Calculate the expected SHA1 hash
	expectedHash := sha1.Sum(testContent)
	expectedHashStr := hex.EncodeToString(expectedHash[:])

	// Get the SHA1 hash from the method
	hashStr, err := p.SHA1String()
	if err != nil {
		t.Fatalf("SHA1String: %v", err)
	}

	if hashStr != expectedHashStr {
		t.Errorf("expected %s, got %s", expectedHashStr, hashStr)
	}
}

func TestMD5String(t *testing.T) {
	p := New("testfile.txt")
	defer p.Remove()

	// Write test content to the file
	if err := p.WriteFile(testContent); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	// Calculate the expected MD5 hash
	expectedHash := md5.Sum(testContent)
	expectedHashStr := hex.EncodeToString(expectedHash[:])

	// Get the MD5 hash from the method
	hashStr, err := p.MD5String()
	if err != nil {
		t.Fatalf("MD5String: %v", err)
	}

	if hashStr != expectedHashStr {
		t.Errorf("expected %s, got %s", expectedHashStr, hashStr)
	}
}

func TestXXH64(t *testing.T) {
	p := New("testfile.txt")
	defer p.Remove()

	if err := p.WriteFile(testContent); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	hash, err := p.XXH64()
	if err != nil {
		t.Fatalf("XXH64: %v", err)
	}
	if len(hash) == 0 {
		t.Errorf("expected non-empty hash")
	}
}

func TestXXH64String(t *testing.T) {
	p := New("testfile.txt")
	defer p.Remove()

	if err := p.WriteFile(testContent); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	hashStr, err := p.XXH64String()
	if err != nil {
		t.Fatalf("XXH64String: %v", err)
	}
	if hashStr == "" {
		t.Errorf("expected non-empty hash string")
	}
	if len(hashStr) != 16 {
		t.Errorf("expected 16 character hash string, got %d", len(hashStr))
	}
}

func TestHashNonExistent(t *testing.T) {
	p := New(t.TempDir(), "missing.txt")
	if _, err := p.MD5(); err == nil {
		t.Error("expected error from MD5 on missing file")
	}
	if _, err := p.SHA1(); err == nil {
		t.Error("expected error from SHA1 on missing file")
	}
	if _, err := p.SHA256(); err == nil {
		t.Error("expected error from SHA256 on missing file")
	}
	if _, err := p.XXH64(); err == nil {
		t.Error("expected error from XXH64 on missing file")
	}
	if _, err := p.SHA256String(); err == nil {
		t.Error("expected error from SHA256String on missing file")
	}
}
